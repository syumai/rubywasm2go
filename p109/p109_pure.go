package p109

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p99"
	"math"
	"unsafe"
)

func Fn229(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, a8, a9, h, aD, W int32
	var X, Y, Z, ba, bb, bc, bd, be, bf, bg, e, bh, bi, H, bj, aE int32
	var aa, bk, bl, bm, bn, bo, z, bp, bq, br, bs, bt, ab, ac, I, aF int32
	var aG, bu, bv, bw, bx, by, bz, bA, aH, bB, bC, ad, aI, bD, bE, bF int32
	var ae, af, bG, aJ, bH, bI, aK, bJ, bK, bL, bM, bN, bO, bP, A, bQ int32
	var bR, bS, aL, bT, c, bU, ag, aM, aN, bV, ah, u, r, v, f, bW int32
	var bX, aO, ai, g, bY, J, aj, ak, bZ, aP, b0, b1, aQ, b2, b3, q int32
	var w, aR, K, B, d, b4, al, am, b5, b6, an, b7, aS, L, C, b8 int32
	var ao, ap, b9, ca, aq, cb, aT, N, D, cc, ar, as, cd, ce, at, cf int32
	var aU, O, E, cg, au, av, ch, ci, aw, cj, aV, P, F, ck, ax, ay int32
	var cl, cm, az, cn, aW, Q, x, co, aA, aB, cp, cq, aC, cr, aX, R int32
	var G, cs, ct, cu, cv, S, T, U, V, cw, cx, cy, i, j, k, l int32
	var n, o, p, cz, cA, cB, cC, cD, cE, y, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, aY int64
	s = 0
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	h = l0
	aD = s
	W = s
	X = s
	Y = s
	Z = s
l:
	ba = m.G1
	if ba == 2 {
		goto m
	}
	e = s
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	H = aD
p:
	bj = m.G1
	aE = 0
	if base.B2i32(bj == aE)|base.B2i32(e == aE) != 0 {
		goto q
	}
	c = X
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	u = H
	r = W
	v = Y
	f = Z
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	ai = u
	g = v
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	ak = ai
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	aQ = ak
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	K = h
	B = aQ
	d = r
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	am = K
F:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
H:
	an = am
d:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	L = an
	C = B
J:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	ap = L
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	aq = ap
e:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	N = aq
	D = C
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	as = N
R:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	at = as
f:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	O = at
	E = D
V:
	cg = m.G1
	if cg == 0 {
		goto W
	}
	av = O
X:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	aw = av
g:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
	P = aw
	F = E
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	ay = P
ad:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
af:
	az = ay
h:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	Q = az
	x = F
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	aB = Q
aj:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	aC = aB
i:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	R = aC
	G = d
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
ap:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
b:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	S = R
	T = x
	U = G
	V = g
c:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 9) != 0 {
		goto as
	}
at:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	m.StepsLeft = b
	return
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = a4
	aD = a9
	W = a5
	X = a8
	Y = a6
	Z = a7
	goto l
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = p
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto n
o:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	H = bi
	goto p
q:
	aa = 0
	bk = m.G1
	if bk == 2 {
		goto av
	}
	ab = H
	ac = 48
	I = 17199632
	aF = aa
	aG = aa
aw:
	bu = m.G1
	if bu == 2 {
		goto ax
	}
	aH = aa
ay:
	bB = m.G1
	if bB == 0 {
		goto az
	}
	ae = aF
	af = aG
aA:
	bG = m.G1
	aJ = 0
	if base.B2i32(bG == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aB
	}
	aK = I
aC:
	bJ = m.G1
	if bJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bT = m.G1
	if bT == 1 {
		i = h
		j = H
		k = W
		l = X
		n = Y
		o = Z
		p = 0
		goto a
	}
	c = aL
	goto r
av:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = bp
	ac = bq
	I = br
	aF = bt
	aG = bs
	goto aw
aE:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ae
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	aL = 0
	goto j
ax:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aH = bA
	goto ay
az:
	bC = m.G0
	ad = bC - 16
	m.G0 = ad
	m.StepsLeft = b - 1
	aI = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aI
	bD = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+328)))
	ae = bF
	af = ad
	goto aA
aB:
	m.StepsLeft = b - 1
	bH = Fn5553(m, ae, ab, ac, I)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto aE
	}
	aK = bH
	goto aC
aD:
	m.G0 = af + 16
	aL = aK
	goto j
s:
	ag = c + 20
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = aM & 1
	if aN == 0 {
		goto aF
	}
	ah = ag
aG:
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = 1024
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 100
	u = base.B2i32(c == 0)
	r = ag
	v = aM
	f = aN
	goto t
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bV
	goto aG
u:
	if u != 0 {
		S = h
		T = u
		U = r
		V = v
		goto c
	}
	if c&3 != 0 {
		S = h
		T = u
		U = r
		V = v
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX&31 != 12 {
		S = h
		T = u
		U = r
		V = v
		goto c
	}
	aO = v & -2
	ai = aO
	g = aO
	goto v
w:
	J = ai
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17199632 {
		aQ = J
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if aj != 0 {
		J = aj
		goto aH
	}
	ak = aj
	goto x
y:
	m.StepsLeft = b - 1
	Fn5019(m, g, 17199632)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b0 = m.G1
	if b0 == aP {
		i = h
		j = ak
		k = r
		l = c
		n = g
		o = f
		p = aP
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if f == 0 {
		goto aI
	}
	q = r
aJ:
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cM
	aY = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aY
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	aR = base.I32_wrap_i64(aY)
	K = base.B2i32(aR == 0)
	B = aR
	d = q
	goto D
aI:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	q = b3
	goto aJ
E:
	if K != 0 {
		an = K
		goto d
	}
	al = B & 3
	if al != 0 {
		an = al
		goto d
	}
	am = al
	goto F
G:
	m.StepsLeft = b - 1
	Fn5546(m, c, B)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = am
		j = B
		k = d
		l = c
		n = g
		o = f
		p = 2
		goto a
	}
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = base.B2i32(aS == 0)
	C = aS
	goto J
K:
	if L != 0 {
		aq = L
		goto e
	}
	ao = C & 3
	if ao != 0 {
		aq = ao
		goto e
	}
	ap = ao
	goto L
M:
	m.StepsLeft = b - 1
	Fn5546(m, c, C)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		i = ap
		j = C
		k = d
		l = c
		n = g
		o = f
		p = 3
		goto a
	}
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = base.B2i32(aT == 0)
	D = aT
	goto P
Q:
	if N != 0 {
		at = N
		goto f
	}
	ar = D & 3
	if ar != 0 {
		at = ar
		goto f
	}
	as = ar
	goto R
S:
	m.StepsLeft = b - 1
	Fn5546(m, c, D)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = as
		j = D
		k = d
		l = c
		n = g
		o = f
		p = 4
		goto a
	}
	goto T
U:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = base.B2i32(aU == 0)
	E = aU
	goto V
W:
	if O != 0 {
		aw = O
		goto g
	}
	au = E & 3
	if au != 0 {
		aw = au
		goto g
	}
	av = au
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5546(m, c, E)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = av
		j = E
		k = d
		l = c
		n = g
		o = f
		p = 5
		goto a
	}
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = base.B2i32(aV == 0)
	F = aV
	goto ab
ac:
	if P != 0 {
		az = P
		goto h
	}
	ax = F & 3
	if ax != 0 {
		az = ax
		goto h
	}
	ay = ax
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5546(m, c, F)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = ay
		j = F
		k = d
		l = c
		n = g
		o = f
		p = 6
		goto a
	}
	goto af
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = base.B2i32(aW == 0)
	x = aW
	goto ah
ai:
	if Q != 0 {
		aC = Q
		goto i
	}
	aA = x & 3
	if aA != 0 {
		aC = aA
		goto i
	}
	aB = aA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5546(m, c, x)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = aB
		j = x
		k = d
		l = c
		n = g
		o = f
		p = 7
		goto a
	}
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	R = base.B2i32(aX == 0)
	G = aX
	goto an
ao:
	if R != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5546(m, c, G)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = R
		j = x
		k = G
		l = c
		n = g
		o = f
		p = 8
		goto a
	}
	goto b
ar:
	m.StepsLeft = b
	return
as:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16869803)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = S
		j = T
		k = U
		l = c
		n = V
		o = f
		p = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cI, cJ, cK, cL, cM, x, cN, cO, cP, cQ, cR, cS, y, ax, z int32
	var bd, be, Y, cT, cU, cV, cW, cX, cY, cZ, P, c0, c1, Z, bf, aa int32
	var Q, c2, bg, R, ay, c3, az, aA, g, bh, S, ab, e, ac, f, bi int32
	var aB, d, c, c4, ad, c5, ae, c6, bj, af, c7, aC, A, bk, bl, bm int32
	var bn, aD, bo, bp, bq, aE, br, bs, c8, T, aF, aG, h, bt, i, c9 int32
	var bu, da, aH, bv, bw, o, bx, p, U, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, db, bH, bI, B, C, j, aI, dc, ag, dd, ah, de, bJ, ai int32
	var df, aJ, D, bK, bL, bM, bN, aK, bO, bP, bQ, aL, bR, bS, dg, V int32
	var aM, aN, k, bT, l, dh, bU, di, aO, bV, bW, q, bX, r, W, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, dj, b7, b8, E, F, n, aP, dk int32
	var aQ, t, dl, aR, s, aS, aT, aU, b9, aj, ak, aV, ca, cb, cc, cd int32
	var ce, cf, cg, dm, ch, ci, dn, do, dp, dq, dr, ds, dt, cj, du, dv int32
	var dw, dx, dy, dz, dA, ck, dB, dC, G, aW, dD, cl, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, cm, dM, dN, dO, dP, dQ, dR, dS, aX, aY, dT, cn int32
	var dU, dV, dW, dX, dY, dZ, d0, co, d1, d2, d3, d4, d5, d6, d7, cp int32
	var d8, d9, H, aZ, ea, cq, eb, ec, ed, ee, ef, eg, eh, ei, cr, ej int32
	var ek, el, em, en, cs, eo, ep, a0, a1, a2, a3, a4, eq, ct, er, es int32
	var et, eu, ev, ew, ex, cu, ey, ez, eA, eB, eC, eD, eE, cv, eF, eG int32
	var I, a5, eH, cw, eI, eJ, eK, eL, eM, eN, eO, eP, cx, eQ, eR, eS int32
	var eT, eU, eV, eW, a6, a7, a8, a9, ba, eX, cy, eY, eZ, e0, e1, e2 int32
	var e3, e4, cz, e5, e6, e7, e8, e9, fa, fb, cA, fc, fd, J, bb, fe int32
	var cB, ff, fg, fh, fi, fj, fk, fl, fm, cC, fn, fo, fp, fq, fr, fs int32
	var ft, al, am, an, ao, ap, fu, cD, v, u, K, L, N, fv, X, cE int32
	var cF, bc, cG, aq, fw, ar, as, at, au, av, aw, fx, fy, fz, fA, fB int32
	var fC, O, fD, fE, fF int32
	var fG, cH int64
	_, _, _, _, _, _, _, _ = c9, da, dh, di, dE, eb, eI, ff
	w = 0
	cI = m.G1
	if cI == 2 {
		goto u
	}
	y = l1
	ax = w
	z = w
	bd = w
	be = w
	Y = w
v:
	cT = m.G1
	if cT == 2 {
		goto w
	}
	P = w
x:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	aa = bd
	Q = be
z:
	c2 = m.G1
	if c2|aa == 0 {
		goto A
	}
	dm = m.G1
	ch = 0
	if base.B2i32(dm == ch)|base.B2i32(P == ch) != 0 {
		goto B
	}
C:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	aX = ax
	aY = aa
E:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(P == 1) != 0 {
		goto F
	}
G:
	ep = m.G1
	if ep == 0 {
		goto H
	}
	a0 = y
	a1 = aX
	a2 = z
	a3 = aY
	a4 = Y
I:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(P == 2) != 0 {
		goto J
	}
K:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(P == 3) != 0 {
		goto N
	}
O:
	ft = m.G1
	if ft == 0 {
		goto P
	}
	al = a6
	am = a7
	an = a8
	ao = a9
	ap = ba
k:
	fu = m.G1
	if fu != 0 {
		goto Q
	}
	cD = 0
R:
	v = al
	u = am
	K = cD
	L = ao
	N = ap
e:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	cG = v
T:
	aq = cG
l:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 24
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = cN
	ax = cS
	z = cO
	bd = cR
	be = cP
	Y = cQ
	goto v
f:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aw
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = av
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 24
	m.StepsLeft = b
	return 0
w:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	P = cZ
	goto x
y:
	c1 = m.G0
	Z = c1 - 16
	m.G0 = Z
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	aa = base.B2i32(l0 == bf)
	Q = Z
	goto z
A:
	bg = base.B2i32(l2 == l3)
	if bg == 0 {
		goto V
	}
W:
	az = 0
	if y != 0 {
		goto X
	}
	g = az
Y:
	bh = 0
	if bg == bh {
		goto Z
	}
	ce = bh
	cf = az
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	cH = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cH
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	aq = 1
	goto l
V:
	R = 0
	ay = base.B2i32(l2 != R)
	c3 = base.B2i32(ay&base.B2i32(l3 != R) == R)
	if ay&base.B2i32(l3 != R) == R {
		aX = ay
		aY = c3
		goto E
	}
	goto W
X:
	m.StepsLeft = b - 1
	aA = Fn12628(m, 8)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		fG = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(aA))) = fG
		g = aA
		goto Y
	}
	aq = 0
	goto l
Z:
	S = 0
	m.StepsLeft = b - 1
	ab = Fn12628(m, 128)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto ab
	}
	e = ab
	ac = l2
	f = ab
	bi = z
	aB = ab + 128
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	if d == 0 {
		a0 = e
		a1 = f
		a2 = bi
		a3 = S
		a4 = g
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if c == 0 {
		a6 = e
		a7 = f
		a8 = c
		a9 = S
		ba = g
		goto M
	}
	if d&3 == 0 {
		A = d
		goto g
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c4 == 0 {
		goto ad
	}
	ad = d + 1
	if ad&3 == 0 {
		A = ad
		goto g
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c5 == 0 {
		T = ad
		goto h
	}
	ae = d + 2
	if ae&3 == 0 {
		A = ae
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c6 == 0 {
		T = ae
		goto h
	}
	bj = 3
	af = d + bj
	if af&bj == 0 {
		A = af
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c7 == 0 {
		T = af
		goto h
	}
	aC = d + 4
	if aC&3 != 0 {
		T = aC
		goto h
	}
	A = aC
g:
	bk = A - 5
	bl = A - 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 4
	bn = bk + bm
	aD = bl + bm
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = aD
		goto ae
	}
	bq = bn
	aE = aD
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = bq + br
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if c8 != 0 {
		bq = bs
		aE = aE + br
		goto af
	}
	T = bs
h:
	aF = T - d
ag:
	if aF != 0 {
		goto ah
	}
ai:
	j = 1
a:
	aI = j
o:
	if aI == 0 {
		al = e
		am = f
		an = c
		ao = S
		ap = g
		goto k
	}
	if c&3 == 0 {
		D = c
		goto i
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dc == 0 {
		goto aj
	}
	ag = c + 1
	if ag&3 == 0 {
		D = ag
		goto i
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dd == 0 {
		V = ag
		goto j
	}
	ah = c + 2
	if ah&3 == 0 {
		D = ah
		goto i
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if de == 0 {
		V = ah
		goto j
	}
	bJ = 3
	ai = c + bJ
	if ai&bJ == 0 {
		D = ai
		goto i
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if df == 0 {
		V = ai
		goto j
	}
	aJ = c + 4
	if aJ&3 != 0 {
		V = aJ
		goto j
	}
	D = aJ
i:
	bK = D - 5
	bL = D - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 4
	bN = bK + bM
	aK = bL + bM
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = -2139062144
	if (16843008-bO|bO)&bP == bP {
		bK = bN
		bL = aK
		goto ak
	}
	bQ = bN
	aL = aK
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 1
	bS = bQ + bR
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dg != 0 {
		bQ = bS
		aL = aL + bR
		goto al
	}
	V = bS
j:
	aM = V - c
am:
	if aM != 0 {
		goto an
	}
ao:
	n = 1
b:
	aP = n
p:
	if aP == 0 {
		al = e
		am = f
		an = c
		ao = S
		ap = g
		goto k
	}
	m.StepsLeft = b - 1
	dk = Fn12614(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = dk + 1
	m.StepsLeft = b - 1
	t = Fn12627(m, aQ)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto q
	}
	if aQ == 0 {
		goto q
	}
	base.MemoryCopy(m, t, d, aQ)
q:
	m.StepsLeft = b - 1
	dl = Fn12614(m, c)
	a = m.M
	b = m.StepsLeft
	aR = dl + 1
	m.StepsLeft = b - 1
	s = Fn12627(m, aR)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto r
	}
	if aR == 0 {
		goto r
	}
	base.MemoryCopy(m, s, c, aR)
r:
	if t == 0 {
		goto ap
	}
	if s == 0 {
		goto aq
	}
	if e == aB {
		goto ar
	}
	ak = e
	aV = f
	ca = aB
as:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	cb = 8
	cc = ak + cb
	cd = ac + cb
	if l3 != cd {
		e = cc
		ac = cd
		f = aV
		bi = s
		aB = ca
		goto ac
	}
	ce = cc
	cf = aV
	goto aa
ab:
	al = 0
	am = az
	an = z
	ao = S
	ap = g
	goto k
ad:
	aF = 0
	goto ag
ah:
	aG = d + aF
	h = d
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if bt < 0 {
		goto au
	}
	by = h + 1
	if uint32(by) <= uint32(aG) {
		C = by
		goto c
	}
	aI = 0
	goto o
c:
	if uint32(C) < uint32(aG) {
		h = C
		goto at
	}
	goto ai
av:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bz&192 != 128 {
		j = p
		goto a
	}
	bA = bx << 6
	if o == 2 {
		B = bA
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if bB&192 != 128 {
		j = p
		goto a
	}
	bC = (bz&63 | bA) << 6
	if o == 3 {
		B = bC
		goto m
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if bD&192 != 128 {
		j = p
		goto a
	}
	bE = (bB&63 | bC) << 6
	if o == 4 {
		B = bE
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bF&192 != 128 {
		j = p
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if bG&192 != 128 {
		j = p
		goto a
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	if -65 < db {
		j = p
		goto a
	}
	bH = 63
	bI = 6
	B = (bG&bH | (bF<<(uint(bI)%32)&4032 | (bD&bH|bE)<<12)) << (uint(bI) % 32)
m:
	if o != 2 {
		goto s
	}
	if uint32(B) <= 127 {
		goto s
	}
	C = U
	goto c
au:
	i = bt & 255
	if i&224 != 192 {
		goto aw
	}
	o = 2
	bx = i & 31
ax:
	p = 0
	U = h + o
	if uint32(aG) < uint32(U) {
		j = p
		goto a
	}
	if 2 <= uint32(o) {
		goto av
	}
	C = U
	goto c
aw:
	c9 = base.B2i32(i&248 == 240)
	if i&248 == 240 {
		goto ay
	}
	bu = 0
az:
	da = base.B2i32(i&240 == 224)
	if i&240 == 224 {
		goto aA
	}
	aH = bu
aB:
	if i&240 == 224 {
		goto aC
	}
	if i&248 == 240 {
		goto aD
	}
	bv = 0
aE:
	bw = bv
aF:
	if aH != 0 {
		o = aH
		bx = bw
		goto ax
	}
	aI = 0
	goto o
ay:
	bu = 4
	goto az
aA:
	aH = 3
	goto aB
aC:
	bw = i & 15
	goto aF
aD:
	bv = i & 7
	goto aE
s:
	if o != 3 {
		goto aG
	}
	if !(uint32(B) <= 2047) {
		C = U
		goto c
	}
aG:
	if o != 4 {
		j = p
		goto a
	}
	if uint32(B) < 65536 {
		j = p
		goto a
	}
	C = U
	goto c
aj:
	aM = 0
	goto am
an:
	aN = c + aM
	k = c
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if bT < 0 {
		goto aI
	}
	bY = k + 1
	if uint32(bY) <= uint32(aN) {
		F = bY
		goto d
	}
	aP = 0
	goto p
d:
	if uint32(F) < uint32(aN) {
		k = F
		goto aH
	}
	goto ao
aJ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bZ&192 != 128 {
		n = r
		goto b
	}
	b0 = bX << 6
	if q == 2 {
		E = b0
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if b1&192 != 128 {
		n = r
		goto b
	}
	b2 = (bZ&63 | b0) << 6
	if q == 3 {
		E = b2
		goto n
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if b3&192 != 128 {
		n = r
		goto b
	}
	b4 = (b1&63 | b2) << 6
	if q == 4 {
		E = b4
		goto n
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b5&192 != 128 {
		n = r
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if b6&192 != 128 {
		n = r
		goto b
	}
	dj = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	if -65 < dj {
		n = r
		goto b
	}
	b7 = 63
	b8 = 6
	E = (b6&b7 | (b5<<(uint(b8)%32)&4032 | (b3&b7|b4)<<12)) << (uint(b8) % 32)
n:
	if q != 2 {
		goto t
	}
	if uint32(E) <= 127 {
		goto t
	}
	F = W
	goto d
aI:
	l = bT & 255
	if l&224 != 192 {
		goto aK
	}
	q = 2
	bX = l & 31
aL:
	r = 0
	W = k + q
	if uint32(aN) < uint32(W) {
		n = r
		goto b
	}
	if 2 <= uint32(q) {
		goto aJ
	}
	F = W
	goto d
aK:
	dh = base.B2i32(l&248 == 240)
	if l&248 == 240 {
		goto aM
	}
	bU = 0
aN:
	di = base.B2i32(l&240 == 224)
	if l&240 == 224 {
		goto aO
	}
	aO = bU
aP:
	if l&240 == 224 {
		goto aQ
	}
	if l&248 == 240 {
		goto aR
	}
	bV = 0
aS:
	bW = bV
aT:
	if aO != 0 {
		q = aO
		bX = bW
		goto aL
	}
	aP = 0
	goto p
aM:
	bU = 4
	goto aN
aO:
	aO = 3
	goto aP
aQ:
	bW = l & 15
	goto aT
aR:
	bV = l & 7
	goto aS
t:
	if q != 3 {
		goto aU
	}
	if !(uint32(E) <= 2047) {
		F = W
		goto d
	}
aU:
	if q != 4 {
		n = r
		goto b
	}
	if uint32(E) < 65536 {
		n = r
		goto b
	}
	F = W
	goto d
ap:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
aq:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
ar:
	aS = e - f
	if 1073741822 < aS {
		goto aV
	}
	aT = 1
	aU = aS << (uint(aT) % 32)
	if uint32(aT) < uint32(aU) {
		goto aW
	}
	b9 = aT
aX:
	m.StepsLeft = b - 1
	aj = Fn12633(m, f, b9)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto aY
	}
	ak = aS + aj
	aV = aj
	ca = aU + aj
	goto as
aV:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
aW:
	b9 = aU
	goto aX
aY:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
B:
	ci = 0
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	cj = ci
a0:
	du = m.G1
	if du == 2 {
		goto a1
	}
	ck = ci
a2:
	dB = m.G1
	if dB == 0 {
		goto a3
	}
	aW = cj
a4:
	dD = m.G1
	cl = 0
	if base.B2i32(dD == cl)|base.B2i32(ck == cl) != 0 {
		goto a5
	}
a6:
	dG = m.G1
	if dG == 0 {
		goto a7
	}
a8:
	dR = m.G1
	if dR == 1 {
		ar = y
		as = ax
		at = z
		au = aa
		av = Y
		aw = 0
		goto f
	}
	goto C
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	cj = dt
	goto a0
a9:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + cm
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aW
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + cm
	goto a8
a1:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ck = dA
	goto a2
a3:
	dC = m.G0
	G = dC - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 720
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16865791
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16909946
	*(*int32)(unsafe.Add(a, uint32(G))) = 16789930
	aW = G
	goto a4
a5:
	m.StepsLeft = b - 1
	dE = Fn12569(m, 20085776, 17012994, aW)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a9
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cn = 0
	dU = m.G1
	if dU == 2 {
		goto ba
	}
	co = cn
bb:
	d1 = m.G1
	if d1 == 2 {
		goto bc
	}
	cp = cn
bd:
	d8 = m.G1
	if d8 == 0 {
		goto be
	}
	aZ = co
bf:
	ea = m.G1
	cq = 0
	if base.B2i32(ea == cq)|base.B2i32(cp == cq) != 0 {
		goto bg
	}
bh:
	ed = m.G1
	if ed == 0 {
		goto bi
	}
bj:
	cs = 1
	eo = m.G1
	if eo == cs {
		ar = y
		as = aX
		at = z
		au = aY
		av = Y
		aw = cs
		goto f
	}
	goto G
ba:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	co = d0
	goto bb
bk:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + cr
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aZ
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + cr
	goto bj
bc:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	cp = d7
	goto bd
be:
	d9 = m.G0
	H = d9 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 722
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 16865791
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 16909946
	*(*int32)(unsafe.Add(a, uint32(H))) = 16969382
	aZ = H
	goto bf
bg:
	m.StepsLeft = b - 1
	eb = Fn12569(m, 20085776, 17012994, aZ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bk
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ct = 0
	er = m.G1
	if er == 2 {
		goto bl
	}
	cu = ct
bm:
	ey = m.G1
	if ey == 2 {
		goto bn
	}
	cv = ct
bo:
	eF = m.G1
	if eF == 0 {
		goto bp
	}
	a5 = cu
bq:
	eH = m.G1
	cw = 0
	if base.B2i32(eH == cw)|base.B2i32(cv == cw) != 0 {
		goto br
	}
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
bu:
	eV = m.G1
	if eV == 1 {
		ar = a0
		as = a1
		at = a2
		au = a3
		av = a4
		aw = 2
		goto f
	}
	goto K
bl:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cu = ex
	goto bm
bv:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	cx = 4
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + cx
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a5
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + cx
	goto bu
bn:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	cv = eE
	goto bo
bp:
	eG = m.G0
	I = eG - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 738
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 16865791
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 16909946
	*(*int32)(unsafe.Add(a, uint32(I))) = 16881036
	a5 = I
	goto bq
br:
	m.StepsLeft = b - 1
	eI = Fn12569(m, 20085776, 17012994, a5)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bv
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cy = 0
	eY = m.G1
	if eY == 2 {
		goto bw
	}
	cz = cy
bx:
	e5 = m.G1
	if e5 == 2 {
		goto by
	}
	cA = cy
bz:
	fc = m.G1
	if fc == 0 {
		goto bA
	}
	bb = cz
bB:
	fe = m.G1
	cB = 0
	if base.B2i32(fe == cB)|base.B2i32(cA == cB) != 0 {
		goto bC
	}
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
bF:
	fs = m.G1
	if fs == 1 {
		ar = a6
		as = a7
		at = a8
		au = a9
		av = ba
		aw = 3
		goto f
	}
	goto O
bw:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cz = e4
	goto bx
bG:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + cC
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bb
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + cC
	goto bF
by:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cA = fb
	goto bz
bA:
	fd = m.G0
	J = fd - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 739
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 16865791
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 16909946
	*(*int32)(unsafe.Add(a, uint32(J))) = 16782222
	bb = J
	goto bB
bC:
	m.StepsLeft = b - 1
	ff = Fn12569(m, 20085776, 17012994, bb)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bG
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cD = an
	goto R
S:
	if N != 0 {
		goto bH
	}
bI:
	if v != u {
		goto bJ
	}
bK:
	if u != 0 {
		goto bL
	}
bM:
	if L != 0 {
		goto bN
	}
bO:
	bc = 0
	if K == bc {
		aq = bc
		goto l
	}
	m.StepsLeft = b - 1
	Fn12631(m, K)
	a = m.M
	b = m.StepsLeft
	cG = bc
	goto T
bH:
	m.StepsLeft = b - 1
	Fn12631(m, N)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	X = v - 8
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	if cF != 0 {
		goto bQ
	}
bR:
	if cE != 0 {
		goto bS
	}
bT:
	if X != u {
		X = X - 8
		goto bP
	}
	goto bK
bQ:
	m.StepsLeft = b - 1
	Fn12631(m, cF)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn12631(m, cE)
	a = m.M
	b = m.StepsLeft
	goto bT
bL:
	m.StepsLeft = b - 1
	Fn12631(m, u)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn12631(m, L)
	a = m.M
	b = m.StepsLeft
	goto bO
U:
	m.G0 = Q + 16
	m.StepsLeft = b
	return aq
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bY, bZ, b0, b1, b2, l, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, e, D, bo, Z, aa, bp, ab, aJ, f, g, cd, ce, cf, cg, ch int32
	var ci, cj, p, ck, cl, bq, O, q, cm, cn, aK, br, co, cp, cq, cr int32
	var k, ac, ad, h, c, i, cs, bs, ct, cu, aL, cv, ae, cw, cx, af int32
	var ag, cy, cz, bt, cA, ah, cB, cC, ai, aj, cD, cE, cF, ak, cG, bu int32
	var al, am, H, cH, cI, cJ, cK, bv, F, cL, bw, P, an, cM, cN, cO int32
	var cP, bx, I, cQ, by, cR, cS, cT, cU, cV, aM, cW, cX, d, bz, cY int32
	var cZ, c0, c1, c2, c3, c4, J, c5, aN, c6, c7, bA, bB, aO, c8, bC int32
	var c9, da, bD, db, dc, K, dd, de, bE, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, bF, do, dp, bG, dq, Q, R, dr, ds, dt, du, dv, dw, aP int32
	var dx, dy, dz, dA, dB, ao, dC, bH, bI, bJ, aQ, aR, dD, S, dE, dF int32
	var dG, dH, dI, T, dJ, dK, dL, dM, dN, U, L, bK, bL, aS, dO, dP int32
	var dQ, dR, dS, dT, dU, ap, dV, dW, bM, dX, dY, aT, E, dZ, aq, d0 int32
	var bN, d1, d2, ar, d3, d4, as, d5, d6, bO, d7, aU, d8, d9, ea, aV int32
	var aW, aX, eb, bP, ec, ed, ee, aY, aZ, a0, a1, a2, ef, eg, eh, ei int32
	var ej, ek, V, el, em, en, eo, ep, a3, eq, at, au, av, aw, ax, ay int32
	var er, es, et, a4, bQ, eu, bR, az, W, aA, aB, aC, aD, aE, aF, ev int32
	var aG, a5, a6, a7, a8, a9, ba, bb, bc, ew, ex, ey, ez, eA, eB, bd int32
	var eC, eD, eE, aH, be, bf, eF, eG, eH, eI, eJ, eK, eL, bg, eM, bS int32
	var eN, eO, bh, eP, bT, eQ, eR, bU, bV, eS, eT, eU, eV, eW, eX, bi int32
	var eY, eZ, e0, e1, e2, r, s, t, u, v, w, x, y, z, A, e3 int32
	var e4, e5, e6, e7, e8, n, e9, fa, fb int32
	var fc, j, fd, G, fe, ff, bj, bk, fg, bl, bm, bW, fh, X, N, o float64
	var bX, Y, aI, bn, B float64
	_ = ec
	C = 0
	bY = m.G1
	if bY == 2 {
		goto l
	}
	e = l0
	D = l1
	bo = l2
	Z = C
	aa = C
	j = float64(0)
	bp = C
	ab = C
	aJ = C
	f = C
	g = C
m:
	cd = m.G1
	if cd == 2 {
		goto n
	}
	p = C
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	O = bo
	q = bp
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	k = D
	ac = O
	ad = Z
	h = aa
	c = ab
	i = aJ
s:
	cs = m.G1
	bs = 0
	if base.B2i32(cs == bs)|base.B2i32(p == bs) != 0 {
		goto t
	}
	aL = ad
u:
	cv = m.G1
	if cv != 0 {
		goto v
	}
	ae = base.B2i32(aL&-3 == 0)
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	af = ac
	ag = ae
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
	ah = ag
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	ai = af
	aj = ah
C:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
	ak = aj
E:
	cG = m.G1
	if cG == 0 {
		goto F
	}
	al = e
	am = ai
	H = ak
G:
	cH = m.G1
	if cH|am != 0 {
		goto H
	}
	F = h >> 1
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	P = al
	an = h
K:
	cM = m.G1
	if cM|an != 0 {
		goto L
	}
	I = c >> 1
M:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(p == 5) != 0 {
		goto N
	}
	o = j
O:
	dB = m.G1
	if dB != 0 {
		goto P
	}
	ao = base.F64_ne(o, o)
Q:
	dC = m.G1
	if dC == 0 {
		goto R
	}
	aR = ao
S:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(p == 6) != 0 {
		goto T
	}
U:
	ep = m.G1
	if ep != 0 {
		goto V
	}
	bX = float64(0)
W:
	a3 = aR
	Y = bX
f:
	eq = m.G1
	if eq == 0 {
		goto X
	}
	at = a3
	au = H
	av = c
	aw = i
	ax = f
	ay = g
Y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(p == 7) != 0 {
		goto Z
	}
	a4 = at
aa:
	if a4 != 0 {
		goto ab
	}
	bQ = 0
ac:
	eu = m.G1
	if eu != 0 {
		goto ad
	}
	bR = bQ
ae:
	az = a4
	W = bR
	aA = au
	aB = I
	aI = Y
	aC = av
	aD = aw
	aE = ax
	aF = ay
d:
	ev = m.G1
	if ev == 0 {
		goto af
	}
	aG = az
	a5 = k
	a6 = W
	a7 = aA
	a8 = aB
	bn = aI
	a9 = aC
	ba = aD
	bb = aE
	bc = aF
g:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(p == 8) != 0 {
		goto ag
	}
ah:
	e2 = m.G1
	if e2 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
	b2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fc = *(*float64)(unsafe.Add(a, uint32(l)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = b3
	D = cc
	bo = b4
	Z = b5
	aa = b6
	j = fc
	bp = b7
	ab = b8
	aJ = b9
	f = ca
	g = cb
	goto m
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = A
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = z
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 48
	m.StepsLeft = b
	return 0
n:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	p = cj
	goto o
p:
	cl = m.G0
	bq = cl - 32
	m.G0 = bq
	O = base.B2i32(e < 3)
	q = bq
	goto q
r:
	if O != 0 {
		aG = e
		a5 = D
		a6 = O
		a7 = Z
		a8 = aa
		bn = j
		a9 = ab
		ba = aJ
		bb = f
		bc = g
		goto g
	}
	if e == 3 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aK = cn
	br = base.B2i32(e == 4)
ak:
	if br == 0 {
		aG = e
		a5 = D
		a6 = O
		a7 = Z
		a8 = aa
		bn = j
		a9 = ab
		ba = aK
		bb = f
		bc = g
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	k = cr
	ac = 0
	ad = cq
	h = cp
	c = co
	i = aK
	goto s
aj:
	aK = 2
	br = 1
	goto ak
t:
	m.StepsLeft = b - 1
	ct = Fn7537(m, k, ad)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		r = e
		s = k
		t = ac
		u = ad
		v = h
		B = j
		w = c
		x = i
		y = f
		z = g
		A = 0
		goto a
	}
	aL = ct
	goto u
v:
	ae = aL
	goto w
x:
	if ae != 0 {
		az = e
		W = ac
		aA = ae
		aB = h
		aI = j
		aC = c
		aD = i
		aE = f
		aF = g
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	af = 0
	ag = cx
	goto y
z:
	m.StepsLeft = b - 1
	cz = Fn7537(m, h, ag)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cA = m.G1
	if cA == bt {
		r = e
		s = k
		t = af
		u = ag
		v = h
		B = j
		w = c
		x = i
		y = f
		z = g
		A = bt
		goto a
	}
	ah = cz
	goto A
B:
	if ah&-3 == 0 {
		az = e
		W = af
		aA = ah
		aB = h
		aI = j
		aC = c
		aD = i
		aE = f
		aF = g
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = 0
	aj = cC
	goto C
D:
	m.StepsLeft = b - 1
	cE = Fn7537(m, c, aj)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = e
		s = k
		t = ai
		u = aj
		v = h
		B = j
		w = c
		x = i
		y = f
		z = g
		A = 2
		goto a
	}
	ak = cE
	goto E
F:
	bu = base.B2i32(ak&-3 == 0)
	if ak&-3 == 0 {
		az = e
		W = ai
		aA = bu
		aB = h
		aI = j
		aC = c
		aD = i
		aE = f
		aF = g
		goto d
	}
	al = base.B2i32(e == 3)
	am = base.B2i32(h&1 == 0)
	H = bu
	goto G
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(p == 3) != 0 {
		goto al
	}
	bv = am
am:
	F = bv
	goto I
al:
	m.StepsLeft = b - 1
	cJ = Fn7346(m, h)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		r = al
		s = k
		t = am
		u = H
		v = h
		B = j
		w = c
		x = i
		y = f
		z = g
		A = 3
		goto a
	}
	bv = cJ
	goto am
J:
	if al != 0 {
		goto an
	}
	bw = i
ao:
	P = bw
	an = base.B2i32(c&1 == 0)
	goto K
an:
	bw = 4598323
	goto ao
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(p == 4) != 0 {
		goto ap
	}
	bx = an
aq:
	I = bx
	goto M
ap:
	m.StepsLeft = b - 1
	cO = Fn7346(m, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		r = P
		s = k
		t = F
		u = H
		v = an
		B = j
		w = c
		x = i
		y = f
		z = g
		A = 4
		goto a
	}
	bx = cO
	goto aq
N:
	by = 0
	cR = m.G1
	if cR == 2 {
		goto ar
	}
	d = P
	bz = by
	G = float64(0)
as:
	cY = m.G1
	if cY == 2 {
		goto at
	}
	J = by
au:
	c5 = m.G1
	if c5 != 0 {
		goto av
	}
	aN = base.B2i32(d == 0)
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	aO = aN
ay:
	c8 = m.G1
	bC = 0
	if base.B2i32(c8 == bC)|base.B2i32(J == bC) != 0 {
		goto az
	}
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	bD = aO
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	K = bD
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
aG:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(J == 1) != 0 {
		goto aH
	}
	bj = G
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	bk = bj
aK:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(J == 2) != 0 {
		goto aL
	}
	bl = bk
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	bm = bl
aO:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(J == 3) != 0 {
		goto aP
	}
aQ:
	dm = m.G1
	if dm == 0 {
		goto aR
	}
	bW = bm
aS:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(J == 4) != 0 {
		goto aT
	}
	bG = d
aU:
	dq = m.G1
	if dq == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dA = m.G1
	if dA == 1 {
		r = P
		s = k
		t = F
		u = H
		v = I
		B = j
		w = c
		x = i
		y = f
		z = g
		A = 5
		goto a
	}
	o = N
	goto O
ar:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aM)))
	fd = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	d = cW
	bz = cX
	G = fd
	goto as
c:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = R
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = Q
	*(*float64)(unsafe.Add(a, uint32(aP)+8)) = X
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	N = float64(0)
	goto b
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	J = c4
	goto au
av:
	aN = bz
	goto aw
ax:
	if aN == 0 {
		goto aW
	}
aX:
	bA = 0
	bB = base.B2i32(d&1 == bA)
	if bB == bA {
		goto aY
	}
	aO = bB
	goto ay
aW:
	c7 = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		bD = c7
		goto aC
	}
	goto aX
aY:
	N = base.F64_convert_i32_s(d >> 1)
	goto b
az:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		Q = aO
		X = G
		R = 0
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	K = dc&31 - 4
	goto aE
aF:
	switch K {
	case 0:
		goto aZ
	case 1:
		bm = G
		goto aO
	default:
		bW = G
		goto aS
	case 6:
	case 11:
		bk = G
		goto aK
	}
	goto aG
aZ:
	fe = *(*float64)(unsafe.Add(a, uint32(d+12)))
	N = fe
	goto b
aH:
	m.StepsLeft = b - 1
	ff = Fn4176(m, d)
	a = m.M
	b = m.StepsLeft
	bE = 1
	df = m.G1
	if df == bE {
		Q = K
		X = G
		R = bE
		goto c
	}
	bj = ff
	goto aI
aJ:
	N = bj
	goto b
aL:
	m.StepsLeft = b - 1
	fg = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		Q = K
		X = bk
		R = 2
		goto c
	}
	bl = fg
	goto aM
aN:
	N = bl
	goto b
aP:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		Q = K
		X = bm
		R = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bF = 4
	m.StepsLeft = b - 1
	do = Fn7561(m, d, bF, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		Q = K
		X = bW
		R = bF
		goto c
	}
	bG = do
	goto aU
aV:
	fh = *(*float64)(unsafe.Add(a, uint32(bG+12)))
	N = fh
	goto b
P:
	ao = P
	goto Q
R:
	if ao != 0 {
		aQ = ao
		goto h
	}
	bH = base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bH != 0 {
		a3 = bH
		Y = o
		goto f
	}
	bI = base.F64_lt(o, float64(2.298874e+06))
	if bI != 0 {
		aQ = bI
		goto h
	}
	bJ = base.B2i32(base.F64_gt(o, float64(2.426355e+06)) == 0)
	if base.F64_gt(o, float64(2.426355e+06)) == 0 {
		a3 = bJ
		Y = o
		goto f
	}
	aQ = bJ
h:
	aR = aQ
	goto S
T:
	S = 0
	dE = m.G1
	if dE == 2 {
		goto a0
	}
	U = 16900131
	L = S
	bK = S
	bL = S
	aS = S
a1:
	dO = m.G1
	if dO == 2 {
		goto a2
	}
	ap = S
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	aT = bK
	E = bL
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	aq = aT
a7:
	d0 = m.G1
	bN = 0
	if base.B2i32(d0 == bN)|base.B2i32(ap == bN) != 0 {
		goto a8
	}
	ar = aq
a9:
	d3 = m.G1
	if d3 == 0 {
		goto ba
	}
	as = aS
bb:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ap == 1) != 0 {
		goto bc
	}
	aU = L
bd:
	d8 = m.G1
	if d8 == 0 {
		goto be
	}
	aV = U
	aW = aU
	aX = ar
bf:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ap == 2) != 0 {
		goto bg
	}
i:
	ee = m.G1
	if ee == 0 {
		goto bh
	}
j:
	eo = m.G1
	if eo == 1 {
		r = aR
		s = k
		t = F
		u = H
		v = I
		B = o
		w = c
		x = i
		y = f
		z = g
		A = 6
		goto a
	}
	goto U
a0:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 20
	dI = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = dJ
	L = dN
	bK = dK
	bL = dL
	aS = dM
	goto a1
e:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = a2
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a1
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	goto j
a2:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ap = dU
	goto a3
a4:
	dW = m.G0
	bM = dW - 16
	m.G0 = bM
	m.StepsLeft = b - 1
	dX = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aT = base.B2i32(dY&-3 == 0)
	E = bM
	goto a5
a6:
	if aT != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = L
	aq = E + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	d1 = Fn11036(m, aq)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aY = U
		aZ = L
		a0 = aq
		a1 = aS
		a2 = 0
		goto e
	}
	ar = d1
	goto a9
ba:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	as = d4
	goto bb
bc:
	m.StepsLeft = b - 1
	d6 = Fn4987(m, 0, ar, as, U, L)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d7 = m.G1
	if d7 == bO {
		aY = U
		aZ = L
		a0 = ar
		a1 = as
		a2 = bO
		goto e
	}
	aU = d6
	goto bd
be:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aU
	ea = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = d9
	aW = ea
	aX = E + 12
	goto bf
bg:
	bP = 1
	m.StepsLeft = b - 1
	ec = Fn10891(m, aV, aW, bP, aX)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bP {
		aY = aV
		aZ = aW
		a0 = aX
		a1 = as
		a2 = 2
		goto e
	}
	goto i
bh:
	m.G0 = E + 16
	goto j
V:
	bX = o
	goto W
X:
	at = q + 28
	au = q + 16
	av = q + 24
	aw = q + 20
	ax = q + 12
	ay = q + 8
	goto Y
Z:
	m.StepsLeft = b - 1
	es = Fn455(m, k, F, I, Y, at, av, aw, au, ax, ay)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		r = at
		s = k
		t = F
		u = au
		v = I
		B = Y
		w = av
		x = aw
		y = ax
		z = ay
		A = 7
		goto a
	}
	a4 = es
	goto aa
ab:
	bQ = 6
	goto ac
ad:
	bR = F
	goto ae
af:
	m.G0 = q + 32
	m.StepsLeft = b
	return W
ag:
	ex = m.G1
	if ex == 2 {
		goto bi
	}
	aH = aG
	be = 3
	bf = 4
bj:
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	bg = 0
bl:
	eM = m.G1
	bS = 0
	if base.B2i32(eM == bS)|base.B2i32(bg == bS) != 0 {
		goto bm
	}
	bh = aH
bn:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(bg == 1) != 0 {
		goto bo
	}
bp:
	eR = m.G1
	if eR == 0 {
		goto bq
	}
br:
	e1 = m.G1
	if e1 == 1 {
		r = aG
		s = a5
		t = a6
		u = a7
		v = a8
		B = bn
		w = a9
		x = ba
		y = bb
		z = bc
		A = 8
		goto a
	}
	goto ah
bi:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bd)))
	eD = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	aH = eC
	be = eD
	bf = eE
	goto bj
k:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bV
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bU
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bf
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	goto br
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bg = eL
	goto bl
bm:
	m.StepsLeft = b - 1
	eN = Fn10738(m, aH, be, bf)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bU = aH
		bV = 0
		goto k
	}
	bh = eN
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5150(m, bh)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eQ = m.G1
	if eQ == bT {
		bU = bh
		bV = bT
		goto k
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, k, br, bs, bt, bu, bv, b, l, N, O int32
	var P, bw, bx, by, bz, bA, bB, bC, n, bD, Q, bE, aC, bF, w, R int32
	var S, aD, bG, T, aE, U, aF, V, bH, bI, o, bJ, bK, aG, bL, bM int32
	var W, bN, X, p, Y, bO, bP, aH, aI, aJ, bQ, bR, aK, aL, bS, bT int32
	var aM, bU, x, Z, e, bV, aN, bW, bX, aa, bY, ab, bZ, aO, b0, f int32
	var j, b1, b2, aP, aQ, b3, b4, b5, aR, aS, aT, b6, aU, b7, b8, aV int32
	var aW, aX, b9, aY, ca, cb, y, q, cc, aZ, cd, ac, z, ce, A, B int32
	var r, a0, cf, ad, a1, ae, a2, af, cg, ch, s, ci, cj, a3, ck, cl int32
	var C, a4, cm, ag, a5, a6, a7, ah, ai, aj, cn, a8, D, co, cp, ak int32
	var cq, al, a9, ba, bb, cr, d, i, g, h, cs, t, ct, am, cu, cv int32
	var an, cw, bc, cx, ao, ap, cy, E, aq, ar, bd, cz, as, be, at, bf int32
	var au, cA, cB, u, cC, cD, bg, cE, cF, av, cG, F, bh, aw, bi, cH int32
	var ax, bj, cI, cJ, ay, cK, az, bk, cL, aA, aB, cM, bl, cN, G, H int32
	var I, J, K, cO, cP, cQ, cR, cS, cT, v, cU, cV, cW int32
	L = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	b = l0
	l = l1
	N = l2
	O = L
	P = L
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	n = L
k:
	bD = m.G1
	if bD != 0 {
		goto l
	}
	Q = base.B2i32(N == 0)
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	x = Q
	Z = O
	e = P
o:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(n == aN) != 0 {
		goto p
	}
	aa = Z
q:
	bY = m.G1
	if bY != 0 {
		goto r
	}
	ab = base.B2i32(aa == 0)
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	f = x
	j = ab
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	ac = f
	z = j
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	ah = ac
	ai = z
	aj = e
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ak = b
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	al = ak
	a9 = ah
	ba = ai
	bb = aj
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	d = al
	i = a9
	g = ba
	h = bb
a:
	cs = m.G1
	if cs != 0 {
		goto E
	}
	t = 0
F:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	an = g
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	ao = an
	ap = h
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	aw = t
	bi = ao
L:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	ay = d
N:
	cK = m.G1
	if cK == 0 {
		goto O
	}
	az = ay
	bk = aw
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
R:
	aA = az
	aB = bk
d:
	cM = m.G1
	if cM == 0 {
		goto S
	}
	bl = aA
T:
	cN = m.G1
	if cN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = br
	l = bv
	N = bs
	O = bt
	P = bu
	goto i
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = K
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = J
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	m.StepsLeft = c
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = bC
	goto k
l:
	Q = N
	goto m
n:
	if Q == 0 {
		goto V
	}
	aI = O
	aJ = P
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bQ == 10 {
		goto X
	}
	x = 0
	Z = aI
	e = aJ
	goto o
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == bF {
		goto Y
	}
	X = aC
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X + 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	Y = 0
	bO = base.B2i32(p < Y)
	if p < Y {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = p + bP
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	aI = p
	aJ = bO
	goto W
Y:
	w = b + 116
	R = b + 124
	S = b + 120
	aD = 0
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = bG - T
	if 1073741822 < aE {
		W = aD
		goto e
	}
	U = 1
	aF = aE << (uint(U) % 32)
	if uint32(aF) <= uint32(U) {
		goto ac
	}
	V = aF
ad:
	if T != 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	bI = Fn12627(m, V)
	a = m.M
	c = m.StepsLeft
	o = bI
af:
	if o == 0 {
		W = aD
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o + (bJ - bK)
	aG = 1
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o + (bL-bM)<<(uint(aG)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	W = aG
e:
	if W == 0 {
		bl = b
		goto T
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	X = bN
	goto Z
ac:
	V = U
	goto ad
ae:
	m.StepsLeft = c - 1
	bH = Fn12633(m, T, V)
	a = m.M
	c = m.StepsLeft
	o = bH
	goto af
aa:
	aH = Y
	goto ab
X:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aK = 4
	aL = bR - aK
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	bT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = bT - aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	m.StepsLeft = c
	return 1
p:
	m.StepsLeft = c - 1
	bW = Fn748(m, b)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		G = b
		H = x
		I = Z
		J = e
		K = 0
		goto b
	}
	aa = bW
	goto q
r:
	ab = aa
	goto s
t:
	if ab != 0 {
		aA = b
		aB = x
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aO
	j = b0 - 5
	goto u
v:
	switch j {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		d = b
		i = f
		g = j
		h = e
		goto a
	case 4:
		goto aj
	}
c:
	cc = base.B2i32(128 < uint32(q))
	if 128 < uint32(q) {
		d = b
		i = cc
		g = y
		h = e
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = aZ
	z = base.B2i32(aZ != cd)
	goto w
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = base.B2i32(aV-f < 112)
	if aV-f < 112 {
		d = b
		i = f
		g = aW
		h = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+56))
	b9 = base.B2i32(aX != 10)
	if aX != 10 {
		d = b
		i = b9
		g = aW
		h = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aY
	q = aY + (ca + cb)
	goto c
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = base.B2i32(aR-f < 112)
	if aR-f < 112 {
		d = b
		i = f
		g = aS
		h = e
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	b6 = base.B2i32(aT != 8)
	if aT != 8 {
		d = b
		i = b6
		g = aS
		h = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aU
	q = aU + (b7 + b8)
	goto c
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aP != 0 {
		d = b
		i = aP
		g = j
		h = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aQ
	q = aQ + (b3 + (b4 + b5))
	goto c
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = j
	q = b2
	goto c
x:
	if z == 0 {
		goto ak
	}
	ag = ac
	a5 = z
	a6 = e
al:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 15
	a7 = ag + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	ah = a7
	ai = a5
	aj = a6
	goto y
ak:
	A = b + 84
	B = b + 92
	r = b + 88
	a0 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = cf - ad
	if 1073741822 < a1 {
		C = a0
		goto f
	}
	ae = 1
	a2 = a1 << (uint(ae) % 32)
	if uint32(a2) <= uint32(ae) {
		goto am
	}
	af = a2
an:
	if ad != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	ch = Fn12627(m, af)
	a = m.M
	c = m.StepsLeft
	s = ch
ap:
	if s == 0 {
		C = a0
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s + (ci - cj)
	a3 = 1
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + (ck-cl)<<(uint(a3)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = s
	C = a3
f:
	a4 = base.B2i32(C == 0)
	if C == 0 {
		al = b
		a9 = B
		ba = a4
		bb = r
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = cm
	a5 = a4
	a6 = r
	goto al
am:
	af = ae
	goto an
ao:
	m.StepsLeft = c - 1
	cg = Fn12633(m, ad, af)
	a = m.M
	c = m.StepsLeft
	s = cg
	goto ap
z:
	a8 = 0
	D = 1
	m.StepsLeft = c - 1
	co = Fn747(m, b, l, a8, a8, D, D)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == D {
		G = b
		H = ah
		I = ai
		J = aj
		K = D
		goto b
	}
	ak = co
	goto A
B:
	m.StepsLeft = c
	return ak
D:
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	m.StepsLeft = c
	return 0
E:
	t = i
	goto F
G:
	am = 1
	m.StepsLeft = c - 1
	cu = Fn749(m, d, 16941936, am, 0, am)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == am {
		G = d
		H = t
		I = g
		J = h
		K = 2
		goto b
	}
	an = cu
	goto H
I:
	if an == 0 {
		aA = d
		aB = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ao = bc
	ap = base.B2i32(bc != cx)
	goto J
K:
	if ap == 0 {
		goto aq
	}
	F = ao
ar:
	*(*int32)(unsafe.Add(a, uint32(F))) = 16
	bh = F + 4
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bh
	aw = bh
	bi = F
	goto L
aq:
	E = d + 84
	aq = d + 92
	ar = d + 88
	bd = 0
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	be = cz - as
	if 1073741822 < be {
		av = bd
		goto g
	}
	at = 1
	bf = be << (uint(at) % 32)
	if uint32(bf) <= uint32(at) {
		goto as
	}
	au = bf
at:
	if as != 0 {
		goto au
	}
	m.StepsLeft = c - 1
	cB = Fn12627(m, au)
	a = m.M
	c = m.StepsLeft
	u = cB
av:
	if u == 0 {
		av = bd
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u + (cC - cD)
	bg = 1
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u + (cE-cF)<<(uint(bg)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	av = bg
g:
	if av == 0 {
		az = d
		bk = t
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = cG
	goto ar
as:
	au = at
	goto at
au:
	m.StepsLeft = c - 1
	cA = Fn12633(m, as, au)
	a = m.M
	c = m.StepsLeft
	u = cA
	goto av
M:
	ax = 0
	bj = 1
	m.StepsLeft = c - 1
	cI = Fn747(m, d, l, ax, ax, bj, ax)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == bj {
		G = d
		H = aw
		I = bi
		J = ap
		K = 3
		goto b
	}
	ay = cI
	goto N
O:
	m.StepsLeft = c
	return ay
Q:
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	goto R
S:
	m.StepsLeft = c
	return aB
U:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	m.StepsLeft = c
	return 0
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aF, b, aG, aH, o, h, s, d, Z, aa, ab, ac, aI, E, u, p int32
	var aJ, F, ad, G, aK, aL, i, aM, aN, aO, aP, aQ, aR, aS, aT, j int32
	var v, H, I, ae, aU, aV, aW, af, ag, ah, aX, ai, aY, e, aZ, a0 int32
	var aj, ak, J, al, a1, a2, am, a3, a4, K, t, L, w, N, an, x int32
	var ao, y, O, P, ap, Q, aq, z, ar, R, S, as, T, at, A, a5 int32
	var a6, f, au, a7, k, q, B, U, C, r, a8, V, av, W, a9, ba int32
	var l, bb, bc, bd, be, bf, bg, bh, bi, n, D, X, Y, aw, bj, bk int32
	var bl, ax, ay, az, bm, aA, bn, g, bo, aB int32
	var aC, aD, bp, bq, br, bs, bt, bu, bv, aE, bw, bx, by, bz, bA, bB int64
	aF = m.G0
	b = aF - 80
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aH < 0 {
		goto d
	}
	o = l0 + 144
	h = l0 + 136
	s = l0 + 140
	d = l0 + 148
	Z = l0 + 112
	aa = b + 52
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == aI {
		goto j
	}
	e = ac
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e + 40
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bs
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aj = a0 - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ak
	if 0 <= ak {
		goto i
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	al = J - 24
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J-20)))
	if a2 == 0 {
		goto e
	}
	am = J - 12
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780592
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16980506
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4
f:
	aB = 0
l:
	m.G0 = b + 80
	m.StepsLeft = c
	return aB
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != aJ {
		j = E
		v = p
		H = u
		goto g
	}
	if E != u {
		j = E
		v = p
		H = u
		goto g
	}
	F = 1
	ad = (u - p) << (uint(F) % 32)
	if uint32(ad) <= uint32(F) {
		goto n
	}
	G = ad
o:
	if p != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	aL = Fn12627(m, G)
	a = m.M
	c = m.StepsLeft
	i = aL
q:
	if i == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i + (aM - aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + (aO - aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i + (aQ-aR)<<1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	j = aS
	v = i
	H = aT
g:
	if j == H {
		goto s
	}
t:
	ai = 1
u:
	if ai == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aY
	goto k
n:
	G = F
	goto o
p:
	m.StepsLeft = c - 1
	aK = Fn12633(m, p, G)
	a = m.M
	c = m.StepsLeft
	i = aK
	goto q
r:
	ai = 0
	goto u
s:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == I {
		goto v
	}
	ae = j - I
	if ae != 0 {
		goto w
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	af = aV
	ag = aU
	ah = aW
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah - af + ag
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	goto t
v:
	af = j
	ag = v
	ah = j
	goto y
w:
	base.MemoryCopy(m, v, I, ae)
	goto x
e:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K
	t = 1
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + t
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + t
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if K <= base.I32_extend8_s(x) {
		y = t
		goto a
	}
	if x&224 == 192 {
		y = 2
		goto a
	}
	if x&240 == 224 {
		y = 3
		goto a
	}
	if x&248 == 240 {
		goto z
	}
	ao = 0
A:
	y = ao
a:
	O = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + O
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + O
	P = an + y
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - O
	ap = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= ap {
		z = t
		goto b
	}
	Q = ap & 255
	if Q&224 == 192 {
		z = 2
		goto b
	}
	if Q&240 == 224 {
		z = 3
		goto b
	}
	if Q&248 == 240 {
		goto B
	}
	aq = 0
C:
	z = aq
b:
	ar = l0 + 112
	R = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + R
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + R
	S = P + z
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - R
	as = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 <= as {
		A = 1
		goto c
	}
	T = as & 255
	if T&224 == 192 {
		A = 2
		goto c
	}
	if T&240 == 224 {
		A = 3
		goto c
	}
	if T&248 == 240 {
		goto D
	}
	at = 0
E:
	A = at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = S + A
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	bw = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bx
	f = l0 + 148
	au = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if au == a7 {
		goto F
	}
	g = au
G:
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 40
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	by = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bB
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bo
	aB = 1
	goto l
z:
	ao = 4
	goto A
B:
	aq = 4
	goto C
D:
	at = 4
	goto E
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
F:
	k = l0 + 136
	q = l0 + 144
	B = l0 + 140
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != a8 {
		n = U
		D = r
		X = C
		goto h
	}
	if U != C {
		n = U
		D = r
		X = C
		goto h
	}
	V = 1
	av = (C - r) << (uint(V) % 32)
	if uint32(av) <= uint32(V) {
		goto I
	}
	W = av
J:
	if r != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	ba = Fn12627(m, W)
	a = m.M
	c = m.StepsLeft
	l = ba
L:
	if l == 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l + (bb - bc)
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + (bd - be)
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l + (bf-bg)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bh
	D = l
	X = bi
h:
	if n == X {
		goto N
	}
O:
	aA = 1
P:
	if aA == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	g = bn
	goto G
I:
	W = V
	goto J
K:
	m.StepsLeft = c - 1
	a9 = Fn12633(m, r, W)
	a = m.M
	c = m.StepsLeft
	l = a9
	goto L
M:
	aA = 0
	goto P
N:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if n == Y {
		goto Q
	}
	aw = n - Y
	if aw != 0 {
		goto R
	}
S:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = bk
	ay = bj
	az = bl
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = az - ax + ay
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	goto O
Q:
	ax = n
	ay = D
	az = n
	goto T
R:
	base.MemoryCopy(m, D, Y, aw)
	goto S
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cP, cQ, cR, cS, cT, i, cU, cV, cW, cX, cY, cZ, c0, c1, c int32
	var A, j, bD, I, bE, bF, e, c2, c3, c4, c5, c6, c7, c8, f, c9 int32
	var da, bG, bH, ad, d, g, db, bI, bJ, ae, af, dc, dd, ag, ah, de int32
	var bK, bL, df, dg, dh, di, dj, aN, dk, dl, dm, ai, aO, aP, dn, do int32
	var dp, dq, dr, ds, dt, du, bM, bN, dv, dw, bO, dx, dy, dz, dA, dB int32
	var dC, dD, aQ, dE, dF, dG, bP, dH, aR, dI, dJ, aS, aj, dK, aT, dL int32
	var dM, dN, dO, dP, aU, dQ, dR, dS, aV, bQ, aW, dT, dU, dV, dW, dX int32
	var dY, dZ, ak, d0, d1, J, al, aX, d2, bR, bS, d3, d4, K, d5, am int32
	var d6, aY, aZ, d7, bT, d8, d9, u, ea, eb, ec, ed, ee, a0, ef, a1 int32
	var a2, a3, eg, eh, ei, ej, ek, el, a4, em, en, eo, bU, bV, ep, a5 int32
	var eq, v, h, a6, a7, er, bW, an, ao, es, a8, ap, et, aq, eu, bX int32
	var L, ar, N, ev, bY, ew, B, ex, ey, ez, eA, eB, O, eC, eD, eE int32
	var eF, eG, as, bZ, b0, b1, b2, eH, eI, eJ, eK, eL, eM, eN, at, eO int32
	var eP, b3, b4, b5, a9, eQ, eR, P, Q, R, au, eS, b6, av, eT, b7 int32
	var eU, eV, S, eW, b8, C, b9, eX, ca, aw, eY, eZ, cb, e0, D, e1 int32
	var ba, e2, ax, e3, e4, bb, e5, e6, cc, e7, bc, bd, be, bf, e8, e9 int32
	var fa, fb, fc, fd, T, fe, ff, fg, cd, fh, ce, bg, fi, ay, az, fj int32
	var fk, fl, U, fm, cf, bh, bi, fn, cg, fo, bj, V, bk, bl, bm, fp int32
	var ch, fq, fr, fs, ci, cj, ft, ck, bn, bo, bp, bq, br, fu, k, w int32
	var x, aA, y, E, fv, fw, cl, W, cm, cn, fx, F, fy, fz, fA, fB int32
	var fC, X, fD, fE, fF, fG, fH, aB, co, cp, cq, cr, fI, fJ, fK, fL int32
	var fM, fN, fO, aC, fP, fQ, cs, ct, cu, bs, fR, fS, Y, Z, aa, aD int32
	var fT, cv, aE, fU, cw, fV, fW, ab, fX, cx, G, cy, fY, cz, aF, fZ int32
	var f0, cA, f1, H, f2, bt, f3, aG, f4, f5, bu, f6, f7, cB, f8, bv int32
	var bw, bx, by, f9, ga, gb, gc, gd, ge, ac, gf, gg, gh, cC, gi, cD int32
	var aH, gj, cE, gk, gl, gm, gn, gp, bz, gq, gr, gs, bA, aI, cF, gt int32
	var gu, gv, gw, gx, gy, gz, cG, gA, gB, aJ, cH, gC, bB, aK, gD, cI int32
	var gE, gF, cJ, gG, gH, gI, gJ, gK, gL, gM, bC, gN, gO, gP, cK, gQ int32
	var aL, gR, gS, gT, cL, cM, gU, gV, gW, gX, cN, gY, cO, aM, gZ, l int32
	var n, o, p, q, r, s, g0, g1, g2, g3, g4, g5, t, g6, g7, g8 int32
	_ = gV
	z = 0
	cP = m.G1
	if cP == 2 {
		goto o
	}
	c = l0
	A = l1
	j = l2
	bD = z
	I = z
	bE = z
	bF = z
	e = z
p:
	c2 = m.G1
	if c2 == 2 {
		goto q
	}
	f = z
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	ad = bD
	d = bE
	g = bF
t:
	db = m.G1
	if db == 0 {
		goto u
	}
	ae = A
	af = ad
v:
	dc = m.G1
	if dc == 0 {
		goto w
	}
	ag = ae
	ah = I
x:
	de = m.G1
	bK = 0
	if base.B2i32(de == bK)|base.B2i32(f == bK) != 0 {
		goto y
	}
	aR = ag
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	aS = aR
	aj = ah
B:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	a5 = j
D:
	eq = m.G1
	if eq == 0 {
		goto E
	}
	v = aS
	h = a5
	a6 = af
	a7 = aj
g:
	er = m.G1
	if er == 0 {
		goto F
	}
	an = a6
	ao = a7
G:
	es = m.G1
	if es == 0 {
		goto H
	}
	L = v
	ar = an
	N = ao
I:
	ev = m.G1
	if ar != 0 {
		goto J
	}
	bY = 1
K:
	if bY != 0 {
		goto L
	}
	bg = h
M:
	fi = m.G1
	if fi == 0 {
		goto N
	}
	ay = bg
	az = ar
O:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	U = az
Q:
	fm = m.G1
	if fm == 0 {
		goto R
	}
	bh = ay
	bi = N
S:
	fn = m.G1
	if fn == 0 {
		goto T
	}
	bj = L
	V = bh
	bk = bi
	bl = g
	bm = e
U:
	fp = m.G1
	if V != 0 {
		goto V
	}
	ch = 1
W:
	if ch != 0 {
		goto X
	}
	cj = V
Y:
	ft = m.G1
	if ft != 0 {
		goto Z
	}
	ck = U
aa:
	bn = bj
	bo = ck
	bp = bk
	bq = bl
	br = bm
ab:
	fu = m.G1
	if fu == 0 {
		goto ac
	}
	k = bn
	w = bo
	x = U
	aA = bp
	y = bq
	E = br
b:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto ad
	}
	cl = -5
	if y&8 == 0 {
		aM = cl
		goto c
	}
	W = cl
	cm = base.B2i32(w != 2)
ae:
	if cm != 0 {
		goto af
	}
	cn = 1
ag:
	if cn != 0 {
		goto ah
	}
	aH = w
ai:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	aL = aH
ak:
	gR = m.G1
	gS = m.G1
	if gS != 0 {
		goto al
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	cL = base.B2i32(gT&4 == 0)
am:
	if cL != 0 {
		goto an
	}
	cM = 1
ao:
	if cM != 0 {
		goto ap
	}
aq:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
as:
	cN = W
at:
	gY = m.G1
	if gY != 0 {
		goto au
	}
	cO = 0
av:
	aM = cO
c:
	gZ = m.G1
	if gZ == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cU
	A = c1
	j = cV
	bD = cW
	I = cX
	bE = cY
	bF = cZ
	e = c0
	goto p
a:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = s
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 32
	m.StepsLeft = b
	return 0
q:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	f = c8
	goto r
s:
	da = m.G0
	bG = da - 32
	m.G0 = bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	ad = base.B2i32(bH&16 == 0)
	d = bG
	g = bH
	goto t
u:
	if ad != 0 {
		v = A
		h = j
		a6 = ad
		a7 = I
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+388))
	bJ = base.B2i32(bI != A)
	if bI != A {
		v = A
		h = j
		a6 = bJ
		a7 = I
		goto g
	}
	ae = base.B2i32(j != 2)
	af = bJ
	goto v
w:
	if ae != 0 {
		aS = ae
		aj = I
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = dd
	ah = 0
	goto x
y:
	bL = 0
	df = m.G1
	if df == 2 {
		goto ax
	}
	ai = 17014971
	aO = bL
	aP = ag
ay:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto az
	}
	bM = bL
aA:
	if base.B2i32(dn == 0)|base.B2i32(bM == 0) != 0 {
		goto aB
	}
	bO = ai
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		l = ag
		n = j
		o = af
		p = ah
		q = g
		r = e
		s = 0
		goto a
	}
	aR = bP
	goto z
ax:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ai = dk
	aO = dl
	aP = dm
	goto ay
aE:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bN
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	bP = 0
	goto h
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bM = du
	goto aA
aB:
	bN = 0
	m.StepsLeft = b - 1
	dv = Fn9883(m, ai, aO, aP, bN)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aE
	}
	bO = dv
	goto aC
aD:
	bP = bO
	goto h
A:
	m.StepsLeft = b - 1
	dJ = Fn9892(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = dJ
	aM = ah
	goto c
C:
	aT = 0
	dL = m.G1
	if dL == 2 {
		goto aF
	}
	aV = j
	bQ = aT
	aW = aT
aG:
	dT = m.G1
	if dT == 2 {
		goto aH
	}
	ak = aT
aI:
	d0 = m.G1
	if d0 == 0 {
		goto aJ
	}
	al = aV
	aX = bQ
aK:
	d2 = m.G1
	bR = 0
	if base.B2i32(d2 == bR)|base.B2i32(ak == bR) != 0 {
		goto aL
	}
	K = al
aM:
	d5 = m.G1
	if d5 != 0 {
		goto aN
	}
	am = base.B2i32(K&1 == 0)
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	aZ = K
aQ:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(ak == 1) != 0 {
		goto aR
	}
aS:
	d9 = m.G1
	if d9 == 0 {
		goto aT
	}
	u = aZ
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
aW:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ak == 2) != 0 {
		goto aX
	}
aY:
	ee = m.G1
	if ee == 0 {
		goto aZ
	}
	a0 = u
i:
	ef = m.G1
	if ef == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bV = 1
	ep = m.G1
	if ep == bV {
		l = aS
		n = j
		o = af
		p = aj
		q = g
		r = e
		s = bV
		goto a
	}
	a5 = bU
	goto D
aF:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	dR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = dQ
	bQ = dS
	aW = dR
	goto aG
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a3
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	bU = 0
	goto j
aH:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ak = dZ
	goto aI
aJ:
	d1 = m.G0
	J = d1 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	al = J + 8 | 1
	aX = J
	goto aK
aL:
	bS = 1
	m.StepsLeft = b - 1
	d3 = Fn9390(m, 20083416, al, bS)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bS {
		a1 = al
		a2 = aW
		a3 = 0
		goto d
	}
	K = d3
	goto aM
aN:
	am = aW
	goto aO
aP:
	if am != 0 {
		u = K
		goto aU
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K&-2)))
	if aY&255 == 14 {
		a0 = aY
		goto i
	}
	aZ = aY
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	bT = 1
	d8 = m.G1
	if d8 == bT {
		a1 = aZ
		a2 = am
		a3 = bT
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if u == 0 {
		goto k
	}
	if u&2 != 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if eb&31 == 20 {
		a0 = u
		goto i
	}
k:
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		a1 = u
		a2 = am
		a3 = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = aX + 16
	bU = a0
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = a5
	cN = aj
	goto at
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+372))
	an = base.B2i32(bW == 0)
	ao = bW
	goto G
H:
	if an != 0 {
		k = v
		w = h
		x = an
		aA = ao
		y = g
		E = e
		goto b
	}
	a8 = 2
	ap = *(*int32)(unsafe.Add(a, uint32(ao+v<<(uint(a8)%32)+516)))
	et = base.B2i32(ap == a8)
	if ap == a8 {
		k = v
		w = h
		x = et
		aA = ap
		y = g
		E = e
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn3937(m, ap, 1)
	a = m.M
	b = m.StepsLeft
	eu = base.B2i32(aq == 2)
	if aq == 2 {
		k = v
		w = h
		x = eu
		aA = aq
		y = g
		E = e
		goto b
	}
	bX = 2
	L = bX
	ar = base.B2i32(h != bX)
	N = aq
	goto I
J:
	bY = ev
	goto K
L:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 2) != 0 {
		goto a1
	}
	ce = h
a2:
	bg = ce
	goto M
a1:
	B = 0
	ex = m.G1
	if ex == 2 {
		goto a3
	}
	as = B
	bZ = B
	b0 = B
	b1 = B
	b2 = B
a4:
	eH = m.G1
	if eH == 2 {
		goto a5
	}
	at = B
a6:
	eO = m.G1
	if eO == 0 {
		goto a7
	}
	P = bZ
	Q = b0
	R = b1
	au = b2
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	av = as
ba:
	eT = m.G1
	b7 = 0
	if base.B2i32(eT == b7)|base.B2i32(at == b7) != 0 {
		goto bb
	}
	S = P
bc:
	eW = m.G1
	if eW == 0 {
		goto bd
	}
	C = av
	b9 = S
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	aw = b9
bg:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(at == 1) != 0 {
		goto bh
	}
	D = aw
bi:
	e1 = m.G1
	if e1 == 0 {
		goto bj
	}
	ba = Q
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(at == 2) != 0 {
		goto bl
	}
	bb = C
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
bo:
	cc = D
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		l = L
		n = h
		o = ar
		p = N
		q = g
		r = e
		s = 2
		goto a
	}
	ce = cd
	goto a2
a3:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 20
	eB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	eD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = eC
	bZ = eG
	b0 = eD
	b1 = eE
	b2 = eF
	goto a4
e:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bf
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bc
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = au
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	cd = 0
	goto l
a5:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	at = eN
	goto a6
a7:
	eP = m.G0
	b3 = eP - 16
	m.G0 = b3
	b4 = as + 17
	b5 = 24
	if uint32(b5) < uint32(b4) {
		goto br
	}
	a9 = b5
bs:
	m.StepsLeft = b - 1
	eQ = Fn5695(m, a9)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, _consts[4]))
	P = base.B2i32(eQ == 0)
	Q = a9
	R = b3
	au = eR
	goto a8
br:
	a9 = b4
	goto bs
a9:
	if P != 0 {
		C = as
		b9 = P
		goto be
	}
	m.StepsLeft = b - 1
	b6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b6
	av = b6
	goto ba
bb:
	m.StepsLeft = b - 1
	eU = Fn5541(m, av, au, 5, Q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bc = av
		bd = P
		be = Q
		bf = 0
		goto e
	}
	S = eU
	goto bc
bd:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(S+16))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(S+12))) = b8
	cc = S
	goto bp
bf:
	m.StepsLeft = b - 1
	ca = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ca
	aw = ca
	goto bg
bh:
	m.StepsLeft = b - 1
	eZ = Fn5541(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e0 = m.G1
	if e0 == cb {
		bc = C
		bd = aw
		be = Q
		bf = cb
		goto e
	}
	D = eZ
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(D+20))) = C
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 0
	ba = D + 16
	goto bk
bl:
	ax = 1
	m.StepsLeft = b - 1
	e3 = Fn5743(m, ax, C, ax, ax)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == ax {
		bc = C
		bd = D
		be = ba
		bf = 2
		goto e
	}
	bb = e3
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(e6)
	goto bo
bq:
	m.G0 = R + 16
	cd = cc
	goto l
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	ay = d + 20
	az = d + 12
	goto O
P:
	m.StepsLeft = b - 1
	fk = Fn5192(m, 1258, ay, az)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		l = L
		n = ay
		o = az
		p = N
		q = g
		r = e
		s = 3
		goto a
	}
	U = fk
	goto Q
R:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = cf
	bi = base.B2i32(cf == 0)
	goto S
T:
	if bi != 0 {
		cg = 0
		fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
		bj = 256
		V = base.B2i32(fo&4 == cg)
		bk = cg
		bl = 380
		bm = 356
		goto U
	}
	bn = L
	bo = bh
	bp = -6
	bq = 356
	br = 384
	goto ab
V:
	ch = fp
	goto W
X:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 4) != 0 {
		goto bt
	}
	ci = V
bu:
	cj = ci
	goto Y
bt:
	m.StepsLeft = b - 1
	fr = Fn7541(m, U)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		l = bj
		n = V
		o = U
		p = bk
		q = bl
		r = bm
		s = 4
		goto a
	}
	ci = fr
	goto bu
Z:
	ck = cj
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c+br))) = bo
	*(*int32)(unsafe.Add(a, uint32(c+bq))) = bn
	aM = bp
	goto c
ad:
	W = aA
	cm = x
	goto ae
af:
	cn = fv
	goto ag
ah:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 5) != 0 {
		goto bv
	}
	cD = w
bw:
	aH = cD
	goto ai
bv:
	F = 0
	fy = m.G1
	if fy == 2 {
		goto bx
	}
	aB = F
	co = F
	cp = F
	cq = F
	cr = F
by:
	fI = m.G1
	if fI == 2 {
		goto bz
	}
	aC = F
bA:
	fP = m.G1
	if fP == 0 {
		goto bB
	}
	Y = co
	Z = cp
	aa = cq
	aD = cr
bC:
	fT = m.G1
	if fT == 0 {
		goto bD
	}
	aE = aB
bE:
	fU = m.G1
	cw = 0
	if base.B2i32(fU == cw)|base.B2i32(aC == cw) != 0 {
		goto bF
	}
	ab = Y
bG:
	fX = m.G1
	if fX == 0 {
		goto bH
	}
	G = aE
	cy = ab
bI:
	fY = m.G1
	if fY == 0 {
		goto bJ
	}
	aF = cy
bK:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aC == 1) != 0 {
		goto bL
	}
	H = aF
bM:
	f2 = m.G1
	if f2 == 0 {
		goto bN
	}
	bt = Z
bO:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aC == 2) != 0 {
		goto bP
	}
	bu = G
bQ:
	f6 = m.G1
	if f6 == 0 {
		goto bR
	}
bS:
	cB = H
bT:
	f8 = m.G1
	if f8 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gi = m.G1
	if gi == 1 {
		l = k
		n = w
		o = x
		p = W
		q = y
		r = E
		s = 5
		goto a
	}
	cD = cC
	goto bw
bx:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 20
	fC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(X)))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(X)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aB = fD
	co = fH
	cp = fE
	cq = fF
	cr = fG
	goto by
f:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = by
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aD
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 20
	cC = 0
	goto m
bz:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aC = fO
	goto bA
bB:
	fQ = m.G0
	cs = fQ - 16
	m.G0 = cs
	ct = aB + 17
	cu = 24
	if uint32(cu) < uint32(ct) {
		goto bV
	}
	bs = cu
bW:
	m.StepsLeft = b - 1
	fR = Fn5695(m, bs)
	a = m.M
	b = m.StepsLeft
	fS = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.B2i32(fR == 0)
	Z = bs
	aa = cs
	aD = fS
	goto bC
bV:
	bs = ct
	goto bW
bD:
	if Y != 0 {
		G = aB
		cy = Y
		goto bI
	}
	m.StepsLeft = b - 1
	cv = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cv
	aE = cv
	goto bE
bF:
	m.StepsLeft = b - 1
	fV = Fn5541(m, aE, aD, 5, Z)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bv = aE
		bw = Y
		bx = Z
		by = 0
		goto f
	}
	ab = fV
	goto bG
bH:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+16))) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = cx
	cB = ab
	goto bT
bJ:
	m.StepsLeft = b - 1
	cz = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cz
	aF = cz
	goto bK
bL:
	m.StepsLeft = b - 1
	f0 = Fn5541(m, aF, aD, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cA = 1
	f1 = m.G1
	if f1 == cA {
		bv = G
		bw = aF
		bx = Z
		by = cA
		goto f
	}
	H = f0
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(H+20))) = G
	*(*int64)(unsafe.Add(a, uint32(H+12))) = 0
	bt = H + 16
	goto bO
bP:
	aG = 1
	m.StepsLeft = b - 1
	f4 = Fn5743(m, aG, G, aG, aG)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == aG {
		bv = G
		bw = H
		bx = bt
		by = 2
		goto f
	}
	bu = f4
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(f7)
	goto bS
bU:
	m.G0 = aa + 16
	cC = cB
	goto m
aj:
	cE = 0
	gk = m.G1
	if gk == 2 {
		goto bX
	}
	bA = k
	aI = aH
	cF = cE
bY:
	gt = m.G1
	if gt == 2 {
		goto bZ
	}
	cG = cE
b0:
	gA = m.G1
	if gA == 0 {
		goto b1
	}
	bB = bA
	aK = cF
b2:
	gD = m.G1
	cI = 0
	if base.B2i32(gD == cI)|base.B2i32(cG == cI) != 0 {
		goto b3
	}
	cJ = aI
b4:
	gG = m.G1
	if gG == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gQ = m.G1
	if gQ == 1 {
		l = k
		n = aH
		o = x
		p = W
		q = y
		r = E
		s = 6
		goto a
	}
	aL = cK
	goto ak
bX:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 12
	gp = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(bz)))
	gr = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = gq
	aI = gr
	cF = gs
	goto bY
b6:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aK
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	cK = 0
	goto n
bZ:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cG = gz
	goto b0
b1:
	gB = m.G0
	aJ = gB - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aI
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bA<<(uint(cH)%32) | cH
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	bB = gC
	aK = aJ
	goto b2
b3:
	m.StepsLeft = b - 1
	gE = Fn9824(m, bB, aK)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b6
	}
	cJ = gE
	goto b4
b5:
	m.G0 = aK + 16
	cK = cJ
	goto n
al:
	cL = k
	goto am
an:
	cM = gR
	goto ao
ap:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 7) != 0 {
		goto b7
	}
b8:
	goto aq
b7:
	m.StepsLeft = b - 1
	gV = Fn7541(m, aL)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		l = k
		n = aL
		o = x
		p = W
		q = y
		r = E
		s = 7
		goto a
	}
	goto b8
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = aL
	goto as
au:
	cO = cN
	goto av
aw:
	m.G0 = d + 32
	m.StepsLeft = b
	return aM
}
func Fn2399(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var h, l, ap, aq, ar, d, A, n, B, as, C, D, q, at, E, F int32
	var r, au, G, s, av, H, I, t, aw, J, K, u, ax, L, v, ay int32
	var N, O, P, w, az, Q, e, f, aA, aB, j, aC, x, o, R, y int32
	var S, c, z, T, U, V, W, X, Y, Z, aa, ab, aD, ac, i, ad int32
	var k, p, ae, af, ag, ah, ai, aj, ak, al, am, an, b, ao int64
	h = 0
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 45 {
		goto e
	}
	switch l - 43 {
	case 0:
		goto f
	default:
		x = l0
		o = l
		ae = k
	case 5:
		goto g
	}
h:
	if uint32((o-58)&255) < 246 {
		i = h
		goto c
	}
	if o&255 == 48 {
		goto i
	}
	c = x
	z = o
j:
	if 10 <= uint32((z-48)&255) {
		b = k
		goto a
	}
	af = base.I64_extend_i32_u(z) & 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((T-48)&255) {
		b = af
		goto a
	}
	ag = af*10 + base.I64_extend_i32_u(T)&15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((U-48)&255) {
		b = ag
		goto a
	}
	ah = ag*10 + base.I64_extend_i32_u(U)&15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((V-48)&255) {
		b = ah
		goto a
	}
	ai = ah*10 + base.I64_extend_i32_u(V)&15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((W-48)&255) {
		b = ai
		goto a
	}
	aj = ai*10 + base.I64_extend_i32_u(W)&15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((X-48)&255) {
		b = aj
		goto a
	}
	ak = aj*10 + base.I64_extend_i32_u(X)&15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((Y-48)&255) {
		b = ak
		goto a
	}
	al = ak*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((Z-48)&255) {
		b = al
		goto a
	}
	am = al*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((aa-48)&255) {
		b = am
		goto a
	}
	an = am*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((ab-48)&255) {
		b = an
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aD-48)&255) < 10 {
		i = h
		goto c
	}
	b = an*10 + base.I64_extend_i32_u(ab)&15
a:
	if 2147483647 < b+ae {
		i = h
		goto c
	}
	if l == 45 {
		goto k
	}
	ao = b
l:
	ac = base.I32_wrap_i64(ao)
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	i = 1
c:
	m.StepsLeft = g
	return i
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = j
	o = aC
	ae = p
	goto h
e:
	j = l0 + 1
	p = -1
	goto d
f:
	j = l0 + 1
	p = k
	goto d
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap|32 != 120 {
		j = l0
		p = k
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[7]))))
	if ar&8 == 0 {
		j = l0
		p = k
		goto d
	}
	d = l0
n:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	A = d + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if n == 48 {
		d = A
		goto n
	}
	B = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))))
	if as&8 == B {
		e = B
		f = h
		goto b
	}
	C = 1
	D = (int32(uint32(base.I32_extend8_s(n<<(uint(C)%32)))>>7)&9 + n) & 15
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))))
	if at&8 == 0 {
		e = D
		f = C
		goto b
	}
	E = 4
	F = (int32(uint32(base.I32_extend8_s(q<<1))>>7)&9+q)&15 | D<<(uint(E)%32)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))))
	if au&8 == 0 {
		goto o
	}
	G = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | F<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))))
	if av&8 == 0 {
		e = G
		f = 3
		goto b
	}
	H = 4
	I = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | G<<(uint(H)%32)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[7]))))
	if aw&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 7
	K = (int32(uint32(base.I32_extend8_s(t<<1))>>(uint(J)%32))&9+t)&15 | I<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))))
	if ax&8 == 0 {
		goto p
	}
	L = (int32(uint32(base.I32_extend8_s(u<<1))>>7)&9+u)&15 | K<<4
	ad = 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+ad))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))))
	if ay&ad == 0 {
		e = L
		f = 6
		goto b
	}
	N = 7
	O = 9
	P = (int32(uint32(base.I32_extend8_s(v<<1))>>(uint(N)%32))&O+v)&15 | L<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))))
	if az&8 == 0 {
		e = P
		f = N
		goto b
	}
	Q = P << 4
	if Q < 0 {
		i = h
		goto c
	}
	e = Q | (int32(uint32(base.I32_extend8_s(w<<1))>>7)&9+w)&15
	f = 8
b:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A+f+1))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[7]))))
	if aB&8 == 0 {
		ac = e
		goto m
	}
	i = h
	goto c
o:
	e = F
	f = 2
	goto b
p:
	e = K
	f = 5
	goto b
i:
	R = x
q:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	y = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S == 48 {
		R = y
		goto q
	}
	c = y
	z = S
	goto j
k:
	ao = 0 - b
	goto l
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, b, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, g, p, j, E, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, bF, bG, bH, bI, bJ, bK, bL int32
	var F, bM, bN, aw, ax, G, f, q, bO, bP, bQ, ay, az, aA, aB, bR int32
	var aC, H, aD, I, r, bS, aE, aF, aG, J, K, L, aH, aI, h, s int32
	var aJ, t, N, O, bT, bU, P, bV, bW, Q, u, aK, R, S, T, bX int32
	var aL, bY, bZ, U, b0, V, b1, aM, aN, v, aO, k, b2, W, aP, aQ int32
	var X, aR, Y, w, x, y, z, b3, aS, aT, aU, Z, A, l, aa, b4 int32
	var aV, B, b5, b6, aW, ab, ac, i, n, b7, C, b8, aX, b9, ca, aY int32
	var cb, aZ, ad, ae, af, a0, cc, a1, a2, a3, ag, a4, cd, a5, a6, ce int32
	var a7, ah, ai, cf, D, a8, a9, cg, ba, o, ch, bb, bc, bd, be, bf int32
	var bg, bh, bi, ci, cj, ck, cl, cm, cn, c, co, cp, cq int32
	e = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	g = l0
	p = l1
	j = l2
	E = e
	aj = e
	ak = e
	al = e
	am = e
	an = e
	ao = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
	au = e
	av = e
g:
	bF = m.G1
	if bF == 2 {
		goto h
	}
	F = e
i:
	bM = m.G1
	if bM == 0 {
		goto j
	}
	G = aj
	f = ak
	q = ap
k:
	bO = m.G1
	if bO == 0 {
		goto l
	}
	H = G
	aD = al
	I = am
	r = as
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	aG = H
	J = aq
	K = at
	L = au
o:
	aH = E
	aI = aG
	h = aD
	s = I
	aJ = an
	t = ao
	N = ar
	O = av
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bT = m.G1
	if bT == 0 {
		goto q
	}
	P = aI
r:
	bV = m.G1
	if bV|P == 0 {
		goto s
	}
	R = aH
	S = P
	T = aJ
t:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(F == aL) != 0 {
		goto u
	}
	U = R
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aM = S
	aN = T
x:
	v = U
	aO = aM
	k = aN
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	Y = v
	w = aO
	x = k
	y = N
	z = O
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	aS = w
	aT = s
	aU = t
C:
	Z = Y
	A = aS
	l = aT
	aa = aU
D:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	ac = Z
	i = l
	n = aa
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	C = ac
H:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 1) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		o = C
		goto a
	}
	aY = C
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	af = aY
	a0 = A
M:
	cc = m.G1
	if i != 0 {
		goto N
	}
	a1 = 1
O:
	if a1 == 0 {
		ah = af
		ai = i
		goto b
	}
	a2 = af
	a3 = a0
	ag = i
	a4 = n
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	a6 = a2
R:
	ce = m.G1
	if ce != 0 {
		goto S
	}
	a7 = 0
T:
	ah = a6
	ai = a7
b:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	D = ah
V:
	a8 = 1
	if uint32(D) <= uint32(a8) {
		goto W
	}
	a9 = D
X:
	cg = m.G1
	if cg != 0 {
		goto Y
	}
	ba = a9
Z:
	o = ba
a:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = bo
	p = bE
	j = bp
	E = bq
	aj = br
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = bw
	ap = bx
	aq = by
	ar = bz
	as = bA
	at = bB
	au = bC
	av = bD
	goto g
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = bi
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 68
	m.StepsLeft = d
	return 0
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	F = bL
	goto i
j:
	bN = m.G0
	aw = bN - 32
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	G = base.B2i32(ax == 0)
	f = aw
	q = ax
	goto k
l:
	if G == 0 {
		goto ab
	}
ac:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	o = ay
	goto a
d:
	az = 33
	aA = 12
	aB = int32(uint32(q+az) >> (uint(aA) % 32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+100))
	aC = int32(uint32(bR+az) >> (uint(aA) % 32))
	H = base.B2i32(uint32(aB) < uint32(aC))
	aD = aB
	I = 0
	r = aC
	goto m
ab:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+40)))
	if bP != 0 {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if bQ != 0 {
		goto d
	}
	goto ac
n:
	if H != 0 {
		ah = E
		ai = I
		goto b
	}
	aE = p * 383
	aF = aE & 8191
	aG = aE
	J = aF << 1
	K = f + 24
	L = aF
	goto o
q:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.B2i32(bU <= h)
	goto r
s:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	Q = bW + h<<2
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	aK = 0
	if u != 0 {
		v = aK
		aO = Q
		k = u
		goto y
	}
	R = aK
	S = Q
	T = u
	goto t
u:
	m.StepsLeft = d - 1
	bY = Fn2604(m, g, h, K)
	a = m.M
	d = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		bb = R
		bc = S
		bd = s
		be = T
		bf = t
		bg = N
		bh = O
		bi = 0
		goto c
	}
	U = bY
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = base.B2i32(V == 0)
	if V == 0 {
		D = U
		goto V
	}
	aM = b1
	aN = V
	goto x
z:
	W = k + 16384
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	if h == 0 {
		goto ad
	}
	aQ = k
	X = h<<12 - 34
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	if v != 0 {
		o = v
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(J+W))))
	Y = aR
	w = base.B2i32(aR == 0)
	x = aQ
	y = W
	z = X
	goto A
ad:
	aP = k + 136
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aP
	aQ = aP
	X = 0
	goto ae
B:
	if w != 0 {
		a2 = Y
		a3 = w
		ag = s
		a4 = t
		goto P
	}
	aS = L
	aT = 0
	aU = -8193
	goto C
E:
	aV = Z & 65535
	B = z + aV
	if uint32(q) < uint32(B) {
		ab = l
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(B) < uint32(b5) {
		ab = l
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x+(aV-1)&4095<<2)))
	if b6 == p {
		goto af
	}
	aW = l
ag:
	ab = aW
e:
	ac = B
	i = ab
	n = aa + 1
	goto F
af:
	aW = B
	goto ag
G:
	if n != 0 {
		aY = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 71931
	*(*int32)(unsafe.Add(a, uint32(f))) = 16839092
	C = 11
	goto H
I:
	m.StepsLeft = d - 1
	Fn2179(m, 11, 16914121, f)
	a = m.M
	d = m.StepsLeft
	aX = 1
	b9 = m.G1
	if b9 == aX {
		bb = C
		bc = A
		bd = i
		be = x
		bf = n
		bg = y
		bh = z
		bi = aX
		goto c
	}
	goto J
L:
	aZ = 1
	ad = (A + aZ) & 8191
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y+ad<<(uint(aZ)%32)))))
	if ae != 0 {
		Z = ae
		A = ad
		l = i
		aa = n
		goto D
	}
	af = ae
	a0 = ad
	goto M
N:
	a1 = cc
	goto O
Q:
	a5 = base.B2i32(r < h)
	if r < h {
		aH = a5
		aI = a3
		h = h - 1
		s = ag
		aJ = x
		t = a4
		N = y
		O = z
		goto p
	}
	a6 = a5
	goto R
S:
	a7 = ag
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	o = 0
	goto a
W:
	a9 = a8
	goto X
Y:
	ba = D
	goto Z
aa:
	m.G0 = f + 32
	m.StepsLeft = d
	return o
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a6, a7, a8, a9, ba, e, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var L, f, N, n, d, ay, az, O, P, bk, bl, bm, bn, bo, bp, bq int32
	var o, br, bs, aA, bt, af, c, bu, Q, bv, R, bw, aB, bx, by, S int32
	var bz, aC, aD, bA, bB, aE, bC, bD, bE, aF, aG, ag, aH, aI, aJ, ah int32
	var p, aK, aL, bF, aM, bG, T, U, q, bH, bI, aN, bJ, V, bK, aO int32
	var bL, bM, ai, j, bN, D, bO, bP, bQ, k, bR, aP, E, r, bS, bT int32
	var bU, bV, bW, bX, W, bY, X, aQ, aj, aR, aS, g, Y, Z, bZ, ak int32
	var b0, b1, b2, b3, b4, al, b5, b6, b7, h, aT, aU, b8, b9, ca, cb int32
	var cc, cd, ce, aa, cf, cg, ch, ab, s, ci, aV, aW, aX, aY, am, an int32
	var cj, aZ, ck, cl, ao, cm, t, ap, l, cn, co, ac, cp, cq, a0, cr int32
	var ad, a1, a2, cs, ct, a3, cu, aq, cv, ar, cw, cx, cy, a4, a5, cz int32
	var as, at, au, av, cA, cB, cC, cD, cE, cF, aw, cG, cH, cI, F, cJ int32
	var G, cK, cL, cM, cN, H, I, J, K, cO, u, cP, ae, cQ, cR, ax int32
	var cS, cT, cU, v, w, x, y, z, A, B, cV, cW, cX, cY, cZ, c0 int32
	var i, c1, c2, c3 int32
	C = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	L = l0
	f = l1
	N = l2
	n = l3
	d = l4
	ay = C
	az = C
	O = C
	P = C
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	o = C
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	af = ay
	c = az
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	Q = af
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	R = L
p:
	bw = m.G1
	aB = 0
	if base.B2i32(bw == aB)|base.B2i32(o == aB) != 0 {
		goto q
	}
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	S = R
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	aH = Q
	aI = O
	aJ = P
v:
	ah = S
	p = aH
	aK = aI
	aL = aJ
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	T = ah
	U = aK
	q = aL
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	V = T
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	ai = V
	j = U
C:
	bN = m.G1
	if bN == 0 {
		goto D
	}
	D = ai
E:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	k = D
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	E = f
	r = p
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
M:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
O:
	bV = m.G1
	if bV == 0 {
		goto P
	}
Q:
	bW = m.G1
	if bW == 0 {
		goto R
	}
	g = E
	Y = r
	Z = j
S:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 4) != 0 {
		goto T
	}
	G = k
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
W:
	H = G
	I = g
	J = Y
	K = Z
d:
	cO = m.G1
	if cO == 0 {
		goto X
	}
	ax = d
Y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto Z
	}
a:
	cU = m.G1
	if cU == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 36
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = bb
	f = bj
	N = bc
	n = bd
	d = be
	ay = bf
	az = bg
	O = bh
	P = bi
	goto h
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = b
	return
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = bq
	goto j
k:
	bs = m.G0
	aA = bs - 48
	m.G0 = aA
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	af = bt
	c = aA
	goto l
m:
	if af != 0 {
		goto a
	}
	Q = 0
	goto n
o:
	switch f {
	case 0:
	case 1:
		ah = L
		p = Q
		aK = O
		aL = P
		goto w
	default:
		S = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 75232
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16839092
	R = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, R)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		v = R
		w = f
		x = d
		y = Q
		z = O
		A = P
		B = 0
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	goto a
u:
	aC = 2
	aD = f - aC
	bA = *(*int32)(unsafe.Add(a, uint32(S)+40))
	bB = base.I32_div_u_s(bA, int32(5))
	aE = 1
	bC = base.I32_rem_u_s(aD, bB+aE)
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+36))
	aF = base.I32_div_u_s(bD, bE)
	aG = aD - bC
	if aF == aG+aE {
		goto ac
	}
	ag = aC
ad:
	aH = aG + ag
	aI = ag
	aJ = aF
	goto v
ac:
	ag = 3
	goto ad
x:
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+220))
	T = aM
	U = c + 44
	q = bG
	goto y
z:
	m.StepsLeft = b - 1
	bI = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, p, U, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bJ = m.G1
	if bJ == aN {
		v = T
		w = f
		x = d
		y = p
		z = U
		A = q
		B = aN
		goto b
	}
	V = bI
	goto A
B:
	if V == 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
		bL = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
		ai = aO
		j = base.B2i32(bM == 0)
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	goto a
D:
	if j != 0 {
		k = ai
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 75245
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16839092
	D = c + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, D)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		v = D
		w = f
		x = d
		y = p
		z = j
		A = q
		B = 2
		goto b
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	H = D
	I = f
	J = p
	K = j
	goto d
J:
	aP = (p ^ -1 + f) * 5
	E = aP
	r = base.B2i32(0 <= aP)
	goto K
L:
	if r != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75250
	*(*int32)(unsafe.Add(a, uint32(c))) = 16839092
	goto M
N:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = k
		w = E
		x = d
		y = r
		z = j
		A = q
		B = 3
		goto b
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	H = k
	I = E
	J = r
	K = j
	goto d
R:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = bX + E
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if N == bY {
		goto ae
	}
	aR = r
	aS = j
af:
	g = W
	Y = aR
	Z = aS
	goto S
ae:
	X = *(*int32)(unsafe.Add(a, uint32(W)+1))
	aQ = 16711935
	aj = base.I32_rotr(X&aQ, int32(8))
	if aj|base.I32_rotr(X, int32(24))&aQ == n {
		H = k
		I = W
		J = X
		K = aj
		goto d
	}
	aR = X
	aS = aj
	goto af
T:
	ak = 0
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	h = k
	aT = ak
	aU = ak
ah:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	aa = ak
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
	ab = aT
	s = aU
al:
	ci = m.G1
	if ci == 0 {
		goto am
	}
	am = ab
	an = s
an:
	cj = m.G1
	aZ = 0
	if base.B2i32(cj == aZ)|base.B2i32(aa == aZ) != 0 {
		goto ao
	}
	ao = h
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	t = ao
	ap = am
	l = an
f:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
	ac = ap
as:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto at
	}
	if ac != 0 {
		a5 = ac
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+156))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+168))
	ad = a0
	a1 = base.B2i32(uint32(a0) <= uint32(cr))
av:
	if a1 != 0 {
		goto aw
	}
	a2 = 1
ax:
	if a2 != 0 {
		goto ay
	}
	ar = t
az:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aa == 2) != 0 {
		goto aA
	}
	a4 = ad
aB:
	a5 = a4
au:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		v = k
		w = g
		x = d
		y = Y
		z = Z
		A = q
		B = 4
		goto b
	}
	G = F
	goto U
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	h = b5
	aT = b6
	aU = b7
	goto ah
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = av
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = au
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	F = 0
	goto c
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aa = ce
	goto aj
ak:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = base.B2i32(cg&4 == 0)
	s = ch
	goto al
am:
	if ab != 0 {
		t = h
		ap = ab
		l = s
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aX = base.B2i32(uint32(aV) < uint32(aW))
	if uint32(aV) < uint32(aW) {
		t = h
		ap = aX
		l = s
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+104))
	if aY != 0 {
		am = aX
		an = aY
		goto an
	}
	F = 0
	goto c
ao:
	m.StepsLeft = b - 1
	ck = Fn2285(m, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		as = h
		at = am
		au = an
		av = 0
		goto e
	}
	ao = ck
	goto ap
aq:
	F = ao
	goto c
ar:
	co = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ac = co
	goto as
at:
	ad = ac
	a1 = l
	goto av
aw:
	a2 = cp
	goto ax
ay:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
	aq = t
aE:
	cv = m.G1
	if cv == 0 {
		goto aF
	}
	ar = aq
	goto az
aD:
	m.StepsLeft = b - 1
	ct = Fn2286(m, t)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cu = m.G1
	if cu == a3 {
		as = t
		at = ad
		au = l
		av = a3
		goto e
	}
	aq = ct
	goto aE
aF:
	F = aq
	goto c
aA:
	m.StepsLeft = b - 1
	cx = Fn2287(m, ar)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		as = ar
		at = ad
		au = l
		av = 2
		goto e
	}
	a4 = cx
	goto aB
aC:
	F = a5
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		H = G
		I = g
		J = Y
		K = Z
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	cL = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cL)
	cM = int32(uint32(n) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cM)
	cN = int32(uint32(n) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cN)
	goto W
X:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if u == 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if cP&32 == 0 {
		ax = u
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+144))
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	*(*int32)(unsafe.Add(a, uint32(ae)+128)) = cR - 1
	goto a
Z:
	m.StepsLeft = b - 1
	Fn2247(m, ax)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		v = H
		w = I
		x = ax
		y = J
		z = K
		A = q
		B = 5
		goto b
	}
	goto a
aa:
	m.G0 = c + 48
	goto ab
}
func Fn2952(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, ay, az, aA, aB, aC, v, aD, aE, aF, aG, aH, d, b, e, Z int32
	var J, aI, aJ, aK, aL, aM, aN, aO, aa, aP, ab, K, l, aQ, aR, aS int32
	var ac, L, ad, f, aT, aU, N, aV, aW, aX, ae, af, aY, ag, aZ, a0 int32
	var O, a1, C, a2, a3, D, a4, w, ah, E, P, ai, a5, a6, F, Q int32
	var aj, a7, a8, x, a9, ba, bb, y, bc, bd, R, k, ak, be, al, am int32
	var S, bf, T, an, ao, G, U, ap, bg, bh, H, V, aq, bi, bj, ar int32
	var bk, bl, W, bm, bn, bo, n, o, bp, bq, as, at, au, av, aw, q int32
	var z, A, br, bs, r, s, t, u, bt, ax, g, h, i, j, bu, X int32
	var I, Y, bv, bw, bx, by, bz, bA, bB, bC, B, bD, bE, bF int32
	p = 0
	ay = m.G1
	if ay == 2 {
		goto n
	}
	d = l0
	b = l1
	e = p
	Z = p
	J = p
o:
	aI = m.G1
	if aI == 2 {
		goto p
	}
	aa = p
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	K = p
	l = Z
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	L = K
	ad = p
	f = J
u:
	aT = m.G1
	aU = m.G1
	if aU != 0 {
		goto v
	}
	switch ad {
	case 0, 34, 37:
		q = d
		z = b
		A = e
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 31, 32, 33, 35, 36:
		g = d
		h = b
		i = e
		j = f
		goto a
	case 15:
		x = d
		goto f
	case 26, 27, 28:
		n = d
		o = e
		goto d
	case 30:
		goto w
	default:
	}
	switch L - 45 {
	case 0, 1:
		y = d
		goto g
	default:
		g = d
		h = b
		i = e
		j = f
	case 15:
		D = d
		goto h
	case 27:
		q = d
		z = b
		A = e
		goto c
	}
a:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	X = g
	I = h
	Y = i
i:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = aD
	b = aE
	e = aH
	Z = aF
	J = aG
	goto o
z:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	m.StepsLeft = c
	return 0
p:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aa = aO
	goto q
r:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	K = base.B2i32(ab != 2)
	l = ab
	goto s
b:
	bt = m.G1
	if bt != 0 {
		goto A
	}
	ax = 2
B:
	g = r
	h = s
	i = t
	j = ax
	goto a
t:
	if K != 0 {
		goto C
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aR&1 != 0 {
		aS = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aS)
		r = d
		s = b
		t = e
		u = J
		goto b
	}
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	L = ac
	ad = ac - 142
	f = 0
	goto u
c:
	br = m.G1
	if br == 0 {
		goto D
	}
E:
	r = q
	s = z
	t = A
	u = f
	goto b
d:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	aw = b
G:
	q = n
	z = aw
	A = o
	goto c
g:
	bc = m.G1
	if bc == 0 {
		goto H
	}
	n = y
	o = e
	goto d
f:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	y = x
	goto g
h:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	x = D
	goto f
v:
	ae = L
K:
	if ae != 0 {
		goto L
	}
	af = 1
M:
	if af != 0 {
		goto N
	}
	C = d
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	D = C
	goto h
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N&16777216 != 0 {
		goto Q
	}
	if l&65534 == 4 {
		goto R
	}
	if N&1048576 != 0 {
		g = d
		h = b
		i = e
		j = f
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = base.B2i32(aX == 0)
	goto K
Q:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aV)
	r = d
	s = b
	t = e
	u = f
	goto b
R:
	aW = base.B2i32(l != 5)
	if l != 5 {
		g = aW
		h = b
		i = e
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N | 1073741824
	m.StepsLeft = c
	return 0
L:
	af = aT
	goto M
N:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(aa == ag) != 0 {
		goto S
	}
	O = d
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	C = O
	goto O
S:
	m.StepsLeft = c - 1
	aZ = Fn3238(m, d, b)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto z
	}
	O = aZ
	goto T
U:
	m.StepsLeft = c
	return O
P:
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+20)) = uint16(a3)
	r = C
	s = b
	t = e
	u = f
	goto b
J:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w&67110912 != 0 {
		n = D
		o = w
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = 0
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(E+ah))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[9]))))
	if P == ai {
		goto W
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[10]))))
	if a5 == a6 {
		goto j
	}
	F = 0
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(F+ah))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[11]))))
	if Q == aj {
		goto Y
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[10]))))
	if a7 != a8 {
		n = D
		o = w
		goto d
	}
Z:
	F = F + 1
	goto X
j:
	E = E + 1
	goto V
W:
	if P != 0 {
		goto j
	}
	X = 268435456
	I = b
	Y = w
	goto i
Y:
	if Q != 0 {
		goto Z
	}
	X = 536870912
	I = b
	Y = w
	goto i
I:
	switch l - 4 {
	case 0:
	case 1:
		goto aa
	default:
		g = x
		h = b
		i = e
		j = f
		goto a
	}
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(bb)
	r = x
	s = b
	t = e
	u = f
	goto b
aa:
	ba = 122
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	m.StepsLeft = c
	return 0
H:
	switch l - 4 {
	case 0, 1:
	case 2:
		goto ab
	default:
		g = y
		h = b
		i = e
		j = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if R == 0 {
		g = R
		h = b
		i = e
		j = f
		goto a
	}
	k = R
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ak&532480 == 0 {
		goto ad
	}
	if ak&524288 != 0 {
		goto ae
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al != 114 {
		T = al
		goto k
	}
	am = k + 12
af:
	S = *(*int32)(unsafe.Add(a, uint32(am)))
	if S != 0 {
		k = S
		goto ac
	}
	g = S
	h = b
	i = e
	j = f
	goto a
ab:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+20)) = uint16(bd)
	r = y
	s = b
	t = e
	u = f
	goto b
k:
	if T&255 == 60 {
		goto ag
	}
	W = T
ah:
	bm = base.B2i32(W&255 != 171)
	if W&255 != 171 {
		g = bm
		h = b
		i = e
		j = f
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bn)
	bo = 175
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bo)
	m.StepsLeft = c
	return 0
ad:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = bf
	goto k
ae:
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	am = be + 8
	goto af
ag:
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if an&67110912 != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = 0
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(G+ao))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))))
	if U == ap {
		goto aj
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[10]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[10]))))
	if bg == bh {
		goto l
	}
	H = 0
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H+ao))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[11]))))
	if V == aq {
		goto al
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[10]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[10]))))
	if bi != bj {
		goto e
	}
am:
	H = H + 1
	goto ak
an:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = bl
	goto ah
e:
	goto an
ao:
	bk = 171
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ar | an
	goto e
m:
	goto ao
l:
	G = G + 1
	goto ai
aj:
	if U != 0 {
		goto l
	}
	ar = 268435456
	goto m
al:
	if V != 0 {
		goto am
	}
	ar = 536870912
	goto m
F:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bq&32 != 0 {
		goto ap
	}
	if l != 3 {
		q = n
		z = b
		A = o
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(n)+24))
	av = base.B2i32(at == au)
	if at == au {
		g = n
		h = av
		i = o
		j = f
		goto a
	}
	aw = av
	goto G
ap:
	as = base.B2i32(l == 2)
	if l == 2 {
		q = n
		z = as
		A = o
		goto c
	}
	g = n
	h = as
	i = o
	j = f
	goto a
D:
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+20)) = uint16(bs)
	goto E
A:
	ax = u
	goto B
x:
	m.StepsLeft = c
	return j
y:
	bw = 171
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = X | Y
	m.StepsLeft = c
	return 1
}
func Fn2992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, d, l, ak int32
	var Q, al, am, aY, aZ, a0, a1, a2, a3, a4, n, a5, h, R, a6, S int32
	var a7, an, i, T, o, a8, ao, a9, ba, c, bb, U, V, bc, ap, p int32
	var v, q, aq, ar, bd, as, at, au, be, av, aw, ax, W, ay, j, w int32
	var bf, bg, f, az, X, aA, Y, Z, r, aB, bh, bi, aC, aD, x, aa int32
	var y, bj, bk, ab, aE, z, A, B, bl, s, ac, ad, bm, bn, bo, bp int32
	var bq, aF, aG, ae, C, af, ag, br, aH, bs, bt, t, u, D, E, bu int32
	var bv, F, bw, bx, G, by, bz, bA, ah, bB, bC, bD, bE, bF, aI, aJ int32
	var aK, aL, bG, bH, ai, bI, bJ, H, bK, I, J, K, L, N, O, P int32
	var bL, bM, bN, bO, bP, bQ, g, bR, bS, bT int32
	var bU, aM, aj int64
	_, _ = bC, bE
	k = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	d = l0
	l = l1
	ak = k
	Q = k
	al = k
	am = k
	aM = 0
j:
	aY = m.G1
	if aY == 2 {
		goto k
	}
	n = k
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	h = ak
	R = al
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	i = l
	T = R
	o = am
	aj = aM
p:
	a8 = m.G1
	ao = 0
	if base.B2i32(a8 == ao)|base.B2i32(n == ao) != 0 {
		goto q
	}
	c = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	W = i
	ay = h
	j = T
	w = o
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	ae = W
	C = ay
	af = j
	ag = w
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	t = ae
	u = C
	D = af
	E = ag
d:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	F = d
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
	G = F
C:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ah = t
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	aJ = G
G:
	aK = aJ
	aL = ah
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	ai = aK
J:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
L:
	H = u
b:
	bK = m.G1
	if bK == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	bU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aS
	l = aX
	ak = aT
	Q = aU
	al = aV
	am = aW
	aM = bU
	goto j
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return 0
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto l
m:
	h = -1
	R = base.B2i32(l == 0)
	goto n
o:
	if R != 0 {
		H = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = base.B2i32(S == 0)
	if S == 0 {
		H = h
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = an
	T = a7
	o = S
	aj = base.I64_extend_i32_u(an) + 1
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn2210(m, d, aj)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		I = d
		J = i
		K = h
		L = Q
		N = T
		O = o
		P = 0
		goto a
	}
	c = a9
	goto r
s:
	if c == 0 {
		H = h
		goto b
	}
	if i != 0 {
		goto N
	}
O:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[7]))))
	ap = base.B2i32(U <= bc)
	if ap == U {
		goto P
	}
	av = ap
	aw = o
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = base.B2i32(0 < ax)
	ay = av
	j = ax - 1
	w = aw
	goto t
N:
	base.MemoryCopy(m, c, o, i)
	goto O
P:
	if V == 91 {
		goto R
	}
	p = V
S:
	v = 1
	q = c
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	if aq == p {
		goto U
	}
	as = v
	at = aq
V:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(at)
	au = 1
	v = as + au
	q = q + au
	goto T
R:
	p = 93
	goto S
W:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(be)
	av = q
	aw = p
	goto Q
U:
	ar = v + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	if p != bd {
		goto W
	}
	as = ar
	at = p
	goto V
u:
	if W == 0 {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = j
	az = w
	X = bg + j<<4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if aA == 0 {
		aD = az
		goto e
	}
	Y = aA
	Z = c
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if r == aB {
		goto aa
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[10]))))
	if bh != bi {
		aD = r
		goto e
	}
ab:
	aC = 1
	Y = Y + aC
	Z = Z + aC
	goto Z
f:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bm) <= uint32(c) {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bn) <= uint32(c) {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(c) < uint32(bp) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
	m.StepsLeft = b
	return s
X:
	s = j
	ac = j
	ad = w
	goto f
ad:
	bl = base.B2i32(d == 0)
	if d == 0 {
		t = bl
		u = z
		D = A
		E = B
		goto d
	}
	s = z
	ac = A
	ad = B
	goto f
c:
	goto ad
e:
	if f != 0 {
		ab = aD
		goto h
	}
	x = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[12]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c))))
	if aa == y {
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[10]))))
	if bj != bk {
		ab = y
		goto h
	}
ag:
	x = x + 1
	goto ae
aa:
	if r != 0 {
		goto ab
	}
	z = f
	A = f
	B = r
	goto c
h:
	aE = f - 1
	if 0 < f {
		f = aE
		az = ab
		X = X - 16
		goto Y
	}
	z = -1
	A = aE
	B = ab
	goto c
af:
	if aa != 0 {
		goto ag
	}
	z = 0
	A = f
	B = y
	goto c
g:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		t = aG
		u = s
		D = ac
		E = ad
		goto d
	}
	ae = aG
	C = s
	af = ac
	ag = ad
	goto v
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return s
w:
	m.StepsLeft = b - 1
	Fn2185(m, d, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bs = m.G1
	if bs == aH {
		I = d
		J = ae
		K = C
		L = c
		N = af
		O = ag
		P = aH
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return C
z:
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	F = base.B2i32(bv == 0)
	goto A
B:
	if F != 0 {
		aK = F
		aL = t
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
	G = bx
	goto C
D:
	m.StepsLeft = b - 1
	bz = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		I = G
		J = t
		K = u
		L = c
		N = D
		O = E
		P = 2
		goto a
	}
	ah = bz
	goto E
F:
	bC = 20091080
	bD = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = bD - ah
	bE = 20091116
	bF = *(*int32)(unsafe.Add(a, _consts[16]))
	aI = bF - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aI
	aJ = aI
	goto G
I:
	bH = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = bH
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		I = ai
		J = aL
		K = u
		L = c
		N = D
		O = E
		P = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return H
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, aM, w, x, K, aN, aO, aP, aQ, aR, aS, aT, aU, b8 int32
	var b9, ca, cb, cc, cd, ce, B, cf, ae, cg, ch, af, aV, ci, aW, aX int32
	var aY, ag, ah, y, n, aZ, a0, a1, L, a2, a3, cj, a4, a5, a6, ck int32
	var r, C, D, N, O, cl, a7, cm, a8, ai, cn, co, t, cp, a9, ba int32
	var cq, aj, ak, cr, bb, cs, ct, al, am, bc, cu, bd, o, P, k, cv int32
	var be, c, an, bf, bg, cw, bh, cx, bi, bj, ao, z, cy, cz, bk, u int32
	var cA, bl, bm, ap, cB, bn, bo, bp, e, i, j, d, cC, cD, Q, cE int32
	var bq, cF, cG, cH, cI, cJ, aq, cK, cL, cM, R, E, ar, cN, cO, cP int32
	var cQ, cR, cS, cT, as, cU, br, cV, cW, p, cX, cY, bs, cZ, c0, c1 int32
	var c2, bt, bu, c3, c4, c5, c6, c7, c8, at, c9, da, db, au, dc, av int32
	var dd, v, de, aw, bv, bw, df, S, ax, dg, ay, dh, di, dj, dk, dl int32
	var F, dm, dn, do, dp, q, f, G, bx, dq, dr, ds, dt, du, dv, dw int32
	var T, dx, by, dy, s, bz, dz, dA, dB, dC, dD, bA, dE, dF, A, dG int32
	var bB, dH, bC, dI, dJ, dK, U, bD, dL, dM, dN, az, aA, dO, bE, H int32
	var dP, bF, aB, aC, aD, aE, dQ, dR, dS, dT, dU, dV, I, dW, dX, dY int32
	var aF, dZ, bG, V, bH, W, d0, X, aG, bI, d1, aH, bJ, bK, aI, bL int32
	var d2, bM, bN, aJ, bO, d3, aK, bP, d4, J, d5, Y, Z, aa, ab, ac int32
	var ad, d6, d7, d8, d9, ea, eb, h, ec, ed, ee int32
	var ef, bQ, aL int64
	l = 0
	bR = m.G1
	if bR == 2 {
		goto n
	}
	aM = l0
	w = l1
	x = l2
	K = l3
	aN = l
	aO = l
	aP = l
	aQ = l
	aR = l
	aS = l
	aT = l
	aU = l
o:
	b8 = m.G1
	if b8 == 2 {
		goto p
	}
	B = l
q:
	cf = m.G1
	if cf != 0 {
		goto r
	}
	ae = base.B2i32(x == 0)
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	aW = ae
	aX = aO
	aY = aQ
	ag = aR
	ah = aS
u:
	y = aM
	n = w
	aZ = aW
	a0 = aX
	a1 = aP
	L = aY
	a2 = aT
	a3 = aU
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto w
	}
	r = aZ
	C = a0
	D = a1
	N = a2
	O = a3
x:
	cl = m.G1
	if D != 0 {
		goto y
	}
	a7 = 1
z:
	if a7 != 0 {
		goto A
	}
	al = y
	am = C
	bc = D
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	o = al
	P = am
	k = bc
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	bo = r
	bp = P
F:
	e = o
	i = bo
	j = bp
	d = k
a:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	Q = n
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(B == 2) != 0 {
		goto I
	}
	av = Q
J:
	dd = m.G1
	if dd == 0 {
		V = av
		bH = i
		W = j
		goto K
	}
	v = av
L:
	de = m.G1
	if de == 0 {
		goto M
	}
	S = i
	ax = j
N:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(B == 3) != 0 {
		goto O
	}
	bG = v
P:
	V = bG
	bH = S
	W = ax
K:
	d0 = m.G1
	if d0 == 0 {
		goto Q
	}
	X = V
	aG = bH
	bI = W
R:
	d1 = m.G1
	if d1 == 0 {
		goto S
	}
	bK = bI
T:
	aI = X
	bL = bK
U:
	d2 = m.G1
	if d2 == 0 {
		goto V
	}
	bN = bL
W:
	aJ = aI
	bO = bN
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
Z:
	J = aJ
b:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 48
	bV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = bW
	w = b7
	x = bX
	K = bY
	aN = bZ
	aO = b0
	aP = b1
	aQ = b2
	aR = b3
	aS = b4
	aT = b5
	aU = b6
	goto o
c:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ad
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = O
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 48
	m.StepsLeft = b
	return 0
p:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	B = ce
	goto q
r:
	ae = aN
	goto s
t:
	if ae != 0 {
		J = w
		goto b
	}
	if w != 0 {
		goto ab
	}
	af = 0
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = base.B2i32(aV <= 0)
	if aV <= 0 {
		J = w
		goto b
	}
	aW = af
	aX = ci
	aY = 0
	ag = x + 8
	ah = af << 4
	goto u
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	af = ch
	goto ac
w:
	a4 = L << 4
	a5 = ag + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	r = ck
	C = a6
	D = base.B2i32(a6 == 0)
	N = a4
	O = a5
	goto x
y:
	a7 = cl
	goto z
A:
	cm = m.G1
	a8 = 0
	if base.B2i32(cm == a8)|base.B2i32(B == a8) != 0 {
		goto ad
	}
	t = D
ae:
	cp = m.G1
	if cp == 0 {
		goto af
	}
	aj = y
	ak = C
ag:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(B == 1) != 0 {
		goto ah
	}
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	al = aj
	am = ak
	bc = t
	goto B
ad:
	ai = 0
	m.StepsLeft = b - 1
	cn = Fn3013(m, r, C, ai, ai)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		Y = y
		Z = n
		aa = r
		ab = C
		ac = D
		ad = ai
		goto c
	}
	t = cn
	goto ae
af:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		o = y
		P = ba
		k = t
		goto D
	}
	cq = base.B2i32(t == 0)
	if t == 0 {
		J = n
		goto b
	}
	aj = cq
	ak = ba
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2186(m, r, t)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cs = m.G1
	if cs == bb {
		Y = aj
		Z = n
		aa = r
		ab = ak
		ac = t
		ad = bb
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b
	return n
C:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if bd != 0 {
		J = n
		goto b
	}
	e = al
	i = bd
	j = am
	d = 0
	goto a
E:
	be = base.B2i32(K == 0)
	if K == 0 {
		e = o
		i = be
		j = P
		d = k
		goto a
	}
	if k == 0 {
		goto ak
	}
	c = k
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an&532480 == 0 {
		goto h
	}
	bf = 0
	bg = base.B2i32(an&524288 == bf)
	if bg == bf {
		goto am
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cx = base.B2i32(bh != 114)
	if bh != 114 {
		goto h
	}
	bi = cx
	bj = c + 12
an:
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ao != 0 {
		c = ao
		goto al
	}
	e = o
	i = ao
	j = bi
	d = k
	goto a
ak:
	e = o
	i = be
	j = P
	d = 0
	goto a
h:
	z = c
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if cy&8 != 0 {
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch cz - 173 {
	case 0:
		goto ap
	case 1:
		bm = z
		goto j
	default:
		e = o
		i = c
		j = z
		d = k
		goto a
	}
am:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = bg
	bj = cw + 8
	goto an
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cB = 122
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cB)
	bn = an & -805308417
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bn
	bo = c
	bp = bn
	goto F
aq:
	e = o
	i = c
	j = ap
	d = k
	goto a
j:
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if ap != 0 {
		z = ap
		goto ao
	}
	goto aq
ap:
	bk = z
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if u == 0 {
		e = o
		i = c
		j = u
		d = k
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if cA&8 != 0 {
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bl == 173 {
		bk = u
		goto ar
	}
	if bl != 174 {
		e = o
		i = c
		j = u
		d = k
		goto a
	}
	bm = u
	goto j
G:
	if n != 0 {
		v = n
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = cD
	goto H
I:
	bq = 0
	cF = m.G1
	if cF == 2 {
		goto as
	}
	R = Q
	E = d
	ar = bq
at:
	cN = m.G1
	if cN == 2 {
		goto au
	}
	as = bq
av:
	cU = m.G1
	br = 0
	if base.B2i32(cU == br)|base.B2i32(as == br) != 0 {
		goto aw
	}
	p = ar
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
az:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(as == 1) != 0 {
		goto aA
	}
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
aD:
	c1 = m.G1
	if c1 == 0 {
		goto aE
	}
k:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		Y = e
		Z = Q
		aa = i
		ab = j
		ac = d
		ad = 2
		goto c
	}
	av = au
	goto J
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	R = cK
	E = cM
	ar = cL
	goto at
l:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bu
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bt
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	au = 0
	goto d
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	as = cT
	goto av
aw:
	m.StepsLeft = b - 1
	cV = Fn2210(m, R, 72)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		bt = ar
		bu = 0
		goto l
	}
	p = cV
	goto ax
ay:
	if p != 0 {
		goto aD
	}
	if E == 0 {
		goto k
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2186(m, R, E)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cZ = m.G1
	if cZ == bs {
		bt = p
		bu = bs
		goto l
	}
	goto aB
aC:
	au = p
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	goto k
aF:
	au = p
	goto d
M:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bw = base.B2i32(aw < bv)
	if aw < bv {
		X = v
		aG = aw
		bI = bw
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	S = df
	ax = bw
	goto N
O:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto aG
	}
	q = S
	f = v
	G = d
	bx = ay
	bQ = 0
aH:
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	T = ay
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
	s = bx
	bz = ay
aL:
	dz = m.G1
	if dz == 0 {
		goto aM
	}
	aL = bQ
aN:
	dD = m.G1
	bA = 0
	if base.B2i32(dD == bA)|base.B2i32(T == bA) != 0 {
		goto aO
	}
	A = s
aP:
	dG = m.G1
	if A != 0 {
		goto aQ
	}
	bB = 1
aR:
	if bB == 0 {
		H = A
		goto aS
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(T == 1) != 0 {
		goto aT
	}
aU:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto aV
	}
	U = base.B2i32(G == 0)
aW:
	if U != 0 {
		goto aX
	}
	bD = 1
aY:
	if bD != 0 {
		goto aZ
	}
a0:
	dN = m.G1
	if dN == 0 {
		goto a1
	}
	az = U
	aA = A
m:
	dO = m.G1
	if dO != 0 {
		goto a2
	}
	bE = az
a3:
	H = bE
aS:
	dP = m.G1
	if dP == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dZ = m.G1
	if dZ == 1 {
		Y = e
		Z = v
		aa = S
		ab = ax
		ac = d
		ad = 3
		goto c
	}
	bG = aF
	goto P
aG:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	dn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	do = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ef = *(*int64)(unsafe.Add(a, uint32(F)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = dm
	f = dp
	G = dn
	bx = do
	bQ = ef
	goto aH
f:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aE
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aD
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aL
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	aF = 0
	goto e
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	T = dw
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by << 1
	dy = *(*int32)(unsafe.Add(a, uint32(q)+380))
	s = by<<5 | 8
	bz = base.B2i32(uint32(dy) <= uint32(f))
	goto aL
aM:
	if bz != 0 {
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)+372))
	if uint32(dA) <= uint32(f) {
		goto a5
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+376))
	if uint32(f) < uint32(dB) {
		goto g
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(q)+334)))
	if uint32(s) <= uint32(dC) {
		az = f
		aA = s
		goto m
	}
g:
	aL = base.I64_extend_i32_u(s)
	goto aN
a5:
	if 129 <= uint32(s) {
		goto g
	}
	az = f
	aA = s
	goto m
aO:
	m.StepsLeft = b - 1
	dE = Fn2211(m, q, f, aL)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aC = f
		aD = s
		aE = 0
		goto f
	}
	A = dE
	goto aP
aQ:
	bB = dG
	goto aR
aT:
	m.StepsLeft = b - 1
	Fn2431(m, q, f)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dI = m.G1
	if dI == bC {
		aC = f
		aD = A
		aE = bC
		goto f
	}
	goto aU
aV:
	U = f
	goto aW
aX:
	bD = dJ
	goto aY
aZ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(T == 2) != 0 {
		goto a6
	}
a7:
	goto a0
a6:
	m.StepsLeft = b - 1
	Fn2186(m, q, G)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		aC = U
		aD = A
		aE = 2
		goto f
	}
	goto a7
a1:
	aF = 0
	goto e
a2:
	bE = aA
	goto a3
a4:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
	aB = H + bF<<4
	*(*int32)(unsafe.Add(a, uint32(aB+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aB+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = G
	aF = H
	goto e
Q:
	if V != 0 {
		aI = V
		bL = W
		goto U
	}
	aJ = 0
	bO = W
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
	aH = aG<<4 + X
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 0
	bJ = aH + 12
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = d
	bK = bJ
	goto T
V:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	*(*uint8)(unsafe.Add(a, uint32(N+(aI+ah)+16))) = uint8(bM)
	bN = bM
	goto W
Y:
	aK = L + 1
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	d4 = base.B2i32(aK < bP)
	if aK < bP {
		y = e
		n = aJ
		aZ = d4
		a0 = bO
		a1 = d
		L = aK
		a2 = N
		a3 = O
		goto v
	}
	goto Z
aa:
	m.StepsLeft = b
	return J
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bT, bU, bV, bW, bX, n, bY, bZ, b0, b1, b2, b3, f, aU, c int32
	var aV, az, g, b4, b5, b6, b7, b8, b9, ca, r, cb, aW, cc, ai, aj int32
	var cd, aX, ce, aY, aA, cf, cg, ch, ci, cj, ak, ck, cl, cm, cn, al int32
	var s, aZ, a0, co, cp, cq, cr, cs, ct, cu, aB, cv, cw, am, d, cx int32
	var cy, an, cz, a1, cA, a2, cB, cC, cD, cE, cF, a3, aC, cG, cH, S int32
	var cI, a4, cJ, cK, a5, cL, a6, cM, cN, a7, cO, a8, a9, aD, cP, cQ int32
	var cR, cS, ba, bb, bc, cT, cU, cV, cW, cX, cY, ao, cZ, c0, c1, ap int32
	var c2, aE, c3, aF, c4, c5, bd, j, c6, aG, c7, be, T, U, c8, c9 int32
	var bf, da, db, dc, bg, aH, dd, de, aq, df, h, k, aI, dg, dh, bh int32
	var V, di, dj, dk, dl, bi, bj, t, C, W, dm, dn, do, dp, bk, bl int32
	var bm, aJ, dq, aK, dr, aL, bn, ar, X, Y, ds, bo, bp, bq, as, at int32
	var dt, du, Z, dv, dw, dx, aa, dy, dz, br, dA, dB, dC, dD, dE, bs int32
	var dF, dG, D, aM, dH, dI, dJ, dK, dL, dM, dN, aN, dO, dP, bt, dQ int32
	var ab, bu, bv, dR, bw, dS, dT, dU, dV, dW, aO, dX, bx, dY, i, aP int32
	var dZ, d0, d1, d2, by, d3, bz, aQ, d4, bA, d5, d6, bB, bC, ac, d7 int32
	var bD, bE, bF, bG, d8, d9, ea, eb, ec, ed, bH, ee, ef, eg, eh, ei int32
	var u, v, w, x, ej, ek, aR, el, bI, em, en, E, F, G, H, I int32
	var J, K, eo, ep, eq, er, es, et, o, eu, ev, ew int32
	var bJ, ex, ey, l, e, L, ez, eA, bK, p, au, bL, N, ad, ae, af float64
	var av, aw, y, z, O, P float64
	var eB, aS, bM, ax, bN, q, eC, eD, bO, Q, aT, bP, bQ, ay, bR, A int64
	var ag, eE, bS, B, R int64
	_, _ = dl, em
	ah = 0
	bJ = float64(0)
	bT = m.G1
	if bT == 2 {
		goto m
	}
	f = l0
	aU = l1
	c = l2
	l = bJ
	aS = 0
	aV = ah
	az = ah
	g = ah
	e = bJ
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	r = ah
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	ai = aU
	aj = aV
r:
	cd = m.G1
	if ai != 0 {
		goto s
	}
	aX = 1
t:
	if aX != 0 {
		goto u
	}
	aF = aj
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	bd = aF
x:
	j = bd
y:
	c6 = m.G1
	if c6 != 0 {
		goto z
	}
	aG = base.B2i32(j == 0)
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	T = aG
	ax = aS
	U = az
C:
	c8 = m.G1
	if c8|U == 0 {
		goto D
	}
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	db = m.G1
	if db != 0 {
		goto G
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(T)+16)))
	bg = dc & 63
H:
	q = ax
	aH = bg
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	aq = aH
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	t = aq
	C = U
	W = g
M:
	dm = m.G1
	if dm == 0 {
		goto N
	}
O:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
	bK = l
Q:
	Q = q
	p = bK
g:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	aJ = t
	au = p
	aT = Q
h:
	dq = m.G1
	if dq != 0 {
		goto S
	}
	bP = base.I64_trunc_sat_f64_s(au)
	bQ = bP
	bL = base.F64_convert_i64_s(bP)
T:
	aK = aJ
	N = au
	ay = bQ
	ad = bL
i:
	dr = m.G1
	if dr != 0 {
		goto U
	}
	aL = base.F64_ne(N, ad)
	if aL != 0 {
		u = aL
		v = c
		y = N
		B = ay
		w = C
		x = W
		z = ad
		goto a
	}
	bn = aL
	bR = base.I64_trunc_sat_f64_s(N)
V:
	ar = bn
	ae = N
	X = C
	Y = W
	af = ad
	A = bR
f:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	bp = ar
X:
	bq = bp
	av = ae
	ag = A
	as = X
	at = Y
	aw = af
Y:
	dt = m.G1
	if dt == 0 {
		goto Z
	}
	Z = bq
aa:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(r == 3) != 0 {
		goto ab
	}
	aa = c
ac:
	dy = m.G1
	if dy == 0 {
		goto ad
	}
ae:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(r == 4) != 0 {
		goto af
	}
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	u = Z
	v = aa
	y = av
	B = ag
	w = as
	x = at
	z = aw
a:
	ej = m.G1
	if ej == 0 {
		goto ai
	}
	aR = f
aj:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(r == 5) != 0 {
		goto ak
	}
d:
	m.StepsLeft = b
	return
m:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ex = *(*float64)(unsafe.Add(a, uint32(n)+12))
	eB = *(*int64)(unsafe.Add(a, uint32(n)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ey = *(*float64)(unsafe.Add(a, uint32(n)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bY
	aU = b3
	c = bZ
	l = ex
	aS = eB
	aV = b0
	az = b1
	g = b2
	e = ey
	goto n
b:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = K
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = J
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = P
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 48
	m.StepsLeft = b
	return
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	r = ca
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(aW)+16)))
	ai = base.B2i32(cc < 0)
	aj = aW
	goto r
s:
	aX = cd
	goto t
u:
	ce = m.G1
	aY = 0
	if base.B2i32(ce == aY)|base.B2i32(r == aY) != 0 {
		goto al
	}
	aE = aj
am:
	c3 = m.G1
	if c3 == 0 {
		j = aE
		goto y
	}
	aF = aE
	goto v
al:
	aA = 0
	cf = m.G1
	if cf == 2 {
		goto an
	}
	al = f
	s = 16
	aZ = aA
	a0 = aA
ao:
	co = m.G1
	if co == 2 {
		goto ap
	}
	aB = aA
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	am = aZ
	d = a0
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	an = al
au:
	cz = m.G1
	if an != 0 {
		goto av
	}
	a1 = 1
aw:
	if a1 != 0 {
		goto ax
	}
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
j:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
	aC = an
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	S = am
aD:
	cI = m.G1
	if S != 0 {
		goto aE
	}
	a4 = 1
aF:
	if a4 != 0 {
		goto aG
	}
	a7 = S
aH:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	a9 = a7
aJ:
	aD = a9
aK:
	cP = m.G1
	if cP == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		E = f
		F = ai
		G = c
		O = l
		R = aS
		H = aj
		I = az
		J = g
		P = e
		K = 0
		goto b
	}
	aE = ap
	goto am
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ck
	s = cl
	aZ = cn
	a0 = cm
	goto ao
k:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bc
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	ap = 0
	goto e
ap:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aB = cu
	goto aq
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(0 < s)
	d = cw
	goto as
at:
	if am != 0 {
		aC = al
		goto aB
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	an = base.B2i32(cy&144 == 0)
	goto au
av:
	a1 = cz
	goto aw
ax:
	cA = m.G1
	a2 = 0
	if base.B2i32(cA == a2)|base.B2i32(aB == a2) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto j
	}
	goto ay
aM:
	m.StepsLeft = b - 1
	Fn2259(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ba = an
		bb = am
		bc = 0
		goto k
	}
	goto aN
az:
	cE = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cE)
	goto j
aA:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	ap = a3
	goto e
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = base.B2i32(s <= cH)
	goto aD
aE:
	a4 = cI
	goto aF
aG:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(aB == 1) != 0 {
		goto aO
	}
	a6 = S
aP:
	cM = m.G1
	if cM == 0 {
		goto aQ
	}
	a7 = a6
	goto aH
aO:
	m.StepsLeft = b - 1
	cK = Fn2255(m, d, s, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cL = m.G1
	if cL == a5 {
		ba = aC
		bb = S
		bc = a5
		goto k
	}
	a6 = cK
	goto aP
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = cN
	goto aK
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	a9 = a8
	goto aJ
aL:
	cQ = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if aD == 0 {
		goto aR
	}
	if s != 0 {
		goto aS
	}
aT:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = cS
	goto e
aR:
	ap = 0
	goto e
aS:
	base.MemoryFill(m, aD, int32(0), s)
	goto aT
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bd = c5
	goto x
z:
	aG = ai
	goto A
B:
	if aG != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(be)+16)))
	T = be
	ax = bM
	U = base.B2i32(int64(1)<<(uint(bM)%64)&1125899907104772 != 0)
	goto C
D:
	bN = ax & 63
	q = bN
	aH = base.I32_wrap_i64(bN)
	goto I
E:
	m.StepsLeft = b - 1
	Fn2401(m, T, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	da = m.G1
	if da == bf {
		E = f
		F = T
		G = c
		O = l
		R = ax
		H = j
		I = U
		J = g
		P = e
		K = bf
		goto b
	}
	goto F
G:
	bg = T
	goto H
J:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[18]))))
	aq = de - 1
	goto K
L:
	switch aq {
	case 0:
		goto aU
	case 1:
	default:
		u = aq
		v = c
		y = l
		B = q
		w = U
		x = g
		z = e
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+16)))
	t = bi
	C = bj
	W = base.B2i32(bj&8 == 0)
	goto M
aU:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if k&36 != 0 {
		goto aV
	}
	if k&8 != 0 {
		goto aW
	}
	if k&18 == 0 {
		u = h
		v = c
		y = l
		B = q
		w = k
		x = g
		z = e
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg == 0 {
		u = h
		v = c
		y = l
		B = q
		w = k
		x = g
		z = e
		goto a
	}
	dh = m.G0
	bh = 16
	V = dh - bh
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	dl = Fn2403(m, di, V+8, dj, dk)
	a = m.M
	b = m.StepsLeft
	eD = *(*int64)(unsafe.Add(a, uint32(V)+8))
	m.G0 = V + bh
	ar = h
	ae = l
	X = k
	Y = g
	af = e
	A = eD
	goto f
aV:
	eC = *(*int64)(unsafe.Add(a, uint32(h)))
	ar = h
	ae = l
	X = k
	Y = g
	af = e
	A = eC
	goto f
aW:
	L = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(L, float64(-9.223372036854775e+18)) != 0 {
		u = h
		v = c
		y = L
		B = q
		w = k
		x = g
		z = e
		goto a
	}
	aI = base.F64_gt(L, float64(9.223372036854775e+18))
	if aI != 0 {
		bq = aI
		av = L
		ag = 9223372036854775807
		as = k
		at = g
		aw = e
		goto Y
	}
	ar = aI
	ae = L
	X = k
	Y = g
	af = e
	A = base.I64_trunc_sat_f64_s(L)
	goto f
N:
	if W == 0 {
		goto aX
	}
	if C&36 != 0 {
		goto aY
	}
	if C&18 == 0 {
		goto aZ
	}
	goto O
aX:
	ez = *(*float64)(unsafe.Add(a, uint32(t)))
	Q = q
	p = ez
	goto g
aY:
	bO = *(*int64)(unsafe.Add(a, uint32(t)))
	Q = bO
	p = base.F64_convert_i64_s(bO)
	goto g
aZ:
	aJ = t
	au = float64(0)
	aT = q
	goto h
P:
	m.StepsLeft = b - 1
	eA = Fn2202(m, t)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		E = f
		F = t
		G = c
		O = l
		R = q
		H = j
		I = C
		J = W
		P = e
		K = 2
		goto b
	}
	bK = eA
	goto Q
R:
	bk = 0
	bl = base.B2i32(base.F64_lt(p, float64(-9.223372036854775e+18)) == bk)
	if bl == bk {
		aK = bl
		N = p
		ay = Q
		ad = float64(-9.223372036854776e+18)
		goto i
	}
	bm = base.B2i32(base.F64_gt(p, float64(9.223372036854775e+18)) == 0)
	if base.F64_gt(p, float64(9.223372036854775e+18)) == 0 {
		aJ = bm
		au = p
		aT = Q
		goto h
	}
	aK = bm
	N = p
	ay = Q
	ad = float64(9.223372036854776e+18)
	goto i
S:
	bQ = aT
	bL = e
	goto T
U:
	bn = aK
	bR = ay
	goto V
W:
	bo = base.B2i32(A <= 0)
	if A <= 0 {
		u = bo
		v = c
		y = ae
		B = A
		w = X
		x = Y
		z = af
		goto a
	}
	bp = bo
	goto X
Z:
	eE = *(*int64)(unsafe.Add(a, uint32(j)))
	bS = eE + 1
	*(*int64)(unsafe.Add(a, uint32(j))) = bS
	if ag != bS {
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = du
	goto aa
ab:
	m.StepsLeft = b - 1
	dw = Fn2339(m, Z)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		E = f
		F = Z
		G = c
		O = av
		R = ag
		H = j
		I = as
		J = at
		P = aw
		K = 3
		goto b
	}
	aa = dw
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	if aa != 0 {
		goto d
	}
	goto ae
af:
	br = 0
	dA = m.G1
	if dA == 2 {
		goto a0
	}
	D = f
	aM = br
a1:
	dH = m.G1
	if dH == 2 {
		goto a2
	}
	aN = br
a3:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto a4
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+17)))
	ab = bt
	bu = base.B2i32(dQ&144 == 0)
a5:
	if bu != 0 {
		goto a6
	}
	bv = 1
a7:
	if bv != 0 {
		goto a8
	}
a9:
	dV = m.G1
	if dV == 0 {
		goto ba
	}
bb:
	aO = ab
bc:
	dX = m.G1
	if dX == 0 {
		goto bd
	}
	i = D
	aP = aO
be:
	dZ = m.G1
	if dZ == 0 {
		goto bf
	}
	aQ = aP
bg:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aN == 1) != 0 {
		goto bh
	}
bi:
	d6 = m.G1
	if d6 == 0 {
		goto bj
	}
c:
	eh = m.G1
	if eh == 1 {
		E = f
		F = Z
		G = aa
		O = av
		R = ag
		H = j
		I = as
		J = at
		P = aw
		K = 4
		goto b
	}
	goto ag
a0:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	D = dF
	aM = dG
	goto a1
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bG
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto c
a2:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aN = dN
	goto a3
a4:
	ab = aM
	bu = aM
	goto a5
a6:
	bv = dO
	goto a7
a8:
	dR = m.G1
	bw = 0
	if base.B2i32(dR == bw)|base.B2i32(aN == bw) != 0 {
		goto bk
	}
bl:
	dT = m.G1
	if dT == 0 {
		goto bm
	}
	goto a9
bk:
	m.StepsLeft = b - 1
	Fn2259(m, ab)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = D
		bF = ab
		bG = 0
		goto l
	}
	goto bl
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = dU
	goto bc
ba:
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(dW)
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 7
	bx = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+83)))
	i = bx
	aP = dY
	goto be
bf:
	if aP != 0 {
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if d0 != 0 {
		goto c
	}
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < d2 {
		goto bn
	}
bo:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(by)
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = d3 + 1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bz == by {
		goto c
	}
	aQ = bz
	goto bg
bn:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bo
bh:
	m.StepsLeft = b - 1
	Fn2254(m, aQ, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d5 = m.G1
	if d5 == bA {
		bE = i
		bF = aQ
		bG = bA
		goto l
	}
	goto bi
bj:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = 7
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+164))
	if bC == 0 {
		goto c
	}
	ac = bC
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 7
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = d7 + 1
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+164))
	if bD != 0 {
		ac = bD
		goto bp
	}
	goto c
ah:
	m.StepsLeft = b
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = ek
	goto aj
ak:
	bI = 1
	m.StepsLeft = b - 1
	em = Fn2258(m, aR, 16829622, -1, bI, -1)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bI {
		E = aR
		F = u
		G = v
		O = y
		R = B
		H = j
		I = w
		J = x
		P = z
		K = 5
		goto b
	}
	goto d
	goto d
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, f int32
	var aZ, Q, a0, al, R, J, K, cd, ce, cf, cg, ch, ci, cj, j, ck int32
	var a1, cl, S, T, cm, a2, cn, a3, am, co, cp, cq, cr, cs, U, ct int32
	var cu, cv, cw, V, q, a4, a5, cx, cy, cz, cA, cB, cC, cD, an, cE int32
	var cF, W, d, cG, cH, X, cI, a6, cJ, a7, cK, cL, cM, cN, cO, a8 int32
	var ao, cP, cQ, L, cR, a9, cS, cT, ba, cU, bb, cV, cW, bc, cX, bd int32
	var be, ap, cY, cZ, c0, c1, bf, bg, bh, c2, c3, c4, c5, c6, c7, Y int32
	var c8, c9, da, Z, db, aq, dc, ar, dd, de, bi, b, df, as, dg, bj int32
	var h, aa, dh, bk, bl, at, ab, di, dj, dk, au, ac, av, aw, ax, ay int32
	var az, dl, aA, dm, dn, bm, ad, aB, aC, e, do, dp, dq, ae, dr, af int32
	var ds, bn, ag, dt, aD, C, bo, bp, bq, br, aE, bs, bt, bu, aF, bv int32
	var bw, du, N, aG, aH, aI, aJ, aK, aL, dv, bx, by, bz, bA, aM, k int32
	var l, n, o, dw, dx, p, dy, dz, dA, dB, bB, bC, dC, bD, dD, dE int32
	var dF, dG, dH, aN, dI, dJ, dK, D, aO, aP, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bE, bF, dT, dU, bG, dV, dW, dX, dY, dZ, d0, d1, d2, aQ int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, bH, ec, ed, ee, O, ef, bI int32
	var eg, bJ, eh, ei, ej, ek, el, aR, em, en, eo, E, aS, aT, ep, eq int32
	var er, es, et, eu, ev, ew, bK, bL, ex, ey, bM, ez, eA, eB, eC, eD int32
	var eE, eF, eG, aU, eH, eI, eJ, eK, eL, eM, eN, bN, eO, bO, bP, eP int32
	var eQ, ah, eR, eS, eT, aV, eU, eV, eW, eX, bQ, bR, eY, bS, eZ, e0 int32
	var e1, e2, e3, ai, e4, e5, e6, e7, r, aW, F, aX, e8, e9, fa, fb int32
	var fc, fd, fe, ff, bT, fg, fh, bU, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, aj, fr, fs, ft, fu, fv, fw, fx, fy, s, t, u, v, w, x int32
	var y, z, fz, fA, fB, fC, fD, fE, i, fF, fG, fH int32
	var fI, P, ak, fJ, G, bV, H, bW, fK, I, bX, bY, fL, bZ, aY, fM int64
	var fN, A int64
	B = 0
	b0 = m.G1
	if b0 == 2 {
		goto n
	}
	f = l0
	aZ = l1
	Q = l2
	a0 = B
	al = B
	P = 0
	R = B
	J = B
	K = B
o:
	cd = m.G1
	if cd == 2 {
		goto p
	}
	j = B
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	S = aZ
	T = a0
s:
	cm = m.G1
	if T != 0 {
		goto t
	}
	a2 = 1
u:
	if a2 != 0 {
		goto v
	}
	ar = S
w:
	dd = m.G1
	if dd == 0 {
		goto x
	}
	bi = ar
y:
	b = bi
z:
	df = m.G1
	if df != 0 {
		goto A
	}
	as = base.B2i32(b == 0)
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	h = as
	aa = al
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	at = aa
	ab = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	aw = at
	ax = ab
	ay = J
	az = K
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	bm = aw
J:
	ad = ax
	aB = ay
	aC = az
	e = bm
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	aH = h
	aI = e
	aJ = ad
	aK = aB
	aL = aC
f:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	by = aI
	bz = aK
	bA = aL
N:
	aM = aH
	k = by
	l = aJ
	n = bz
	o = bA
g:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	p = aM
P:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto Q
	}
	if p == 0 {
		goto R
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(ak) < 2 {
		H = ak
		goto e
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	G = ak
	bB = base.B2i32(uint64(ak) < uint64(fJ))
S:
	if bB != 0 {
		goto T
	}
	bC = 1
U:
	if bC != 0 {
		goto V
	}
W:
	d8 = m.G1
	if d8 == 0 {
		goto X
	}
Y:
	H = G
e:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
aa:
	eb = m.G1
	bH = 0
	if n&base.B2i32(eb == bH) == bH {
		goto ab
	}
	aV = f
	bY = H
ac:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto ad
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eX = 64
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(eX)
	fL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aY = bZ
	bQ = base.B2i32(uint64(bZ+1) < uint64(fL))
ae:
	if bQ != 0 {
		goto af
	}
	bR = 1
ag:
	if bR != 0 {
		goto ah
	}
ai:
	fw = m.G1
	if fw == 0 {
		goto aj
	}
h:
	m.StepsLeft = c
	return
n:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 40
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fI = *(*int64)(unsafe.Add(a, uint32(g)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b5
	aZ = cc
	Q = b6
	a0 = b7
	al = b8
	P = fI
	R = b9
	J = ca
	K = cb
	goto o
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = z
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = y
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 40
	m.StepsLeft = c
	return
p:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	j = cj
	goto q
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(a1)+16)))
	S = a1
	T = base.B2i32(cl < 0)
	goto s
t:
	a2 = cm
	goto u
v:
	cn = m.G1
	a3 = 0
	if base.B2i32(cn == a3)|base.B2i32(j == a3) != 0 {
		goto ak
	}
	aq = S
al:
	dc = m.G1
	if dc == 0 {
		b = aq
		goto z
	}
	ar = aq
	goto w
ak:
	am = 0
	co = m.G1
	if co == 2 {
		goto am
	}
	V = f
	q = 128
	a4 = am
	a5 = am
an:
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	an = am
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	W = a4
	d = a5
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	X = V
at:
	cI = m.G1
	if X != 0 {
		goto au
	}
	a6 = 1
av:
	if a6 != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
i:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	ao = X
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	L = W
aC:
	cR = m.G1
	if L != 0 {
		goto aD
	}
	a9 = 1
aE:
	if a9 != 0 {
		goto aF
	}
	bc = L
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	be = bc
aI:
	ap = be
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = m.G1
	if db == 1 {
		s = f
		t = S
		u = T
		v = al
		A = P
		w = R
		x = J
		y = K
		z = 0
		goto a
	}
	aq = Z
	goto al
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	cu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = ct
	q = cu
	a4 = cw
	a5 = cv
	goto an
j:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bh
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bg
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	Z = 0
	goto b
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	an = cD
	goto ap
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(0 < q)
	d = cF
	goto ar
as:
	if W != 0 {
		ao = V
		goto aA
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	X = base.B2i32(cH&144 == 0)
	goto at
au:
	a6 = cI
	goto av
aw:
	cJ = m.G1
	a7 = 0
	if base.B2i32(cJ == a7)|base.B2i32(an == a7) != 0 {
		goto aL
	}
aM:
	cL = m.G1
	if cL == 0 {
		goto i
	}
	goto ax
aL:
	m.StepsLeft = c - 1
	Fn2259(m, d)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		bf = X
		bg = W
		bh = 0
		goto j
	}
	goto aM
ay:
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cN)
	goto i
az:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	Z = a8
	goto b
aB:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = base.B2i32(q <= cQ)
	goto aC
aD:
	a9 = cR
	goto aE
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
	bb = L
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	bc = bb
	goto aG
aN:
	m.StepsLeft = c - 1
	cT = Fn2255(m, d, q, 0)
	a = m.M
	c = m.StepsLeft
	ba = 1
	cU = m.G1
	if cU == ba {
		bf = ao
		bg = L
		bh = ba
		goto j
	}
	bb = cT
	goto aO
aP:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = cW
	goto aJ
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	be = bd
	goto aI
aK:
	cZ = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if ap == 0 {
		goto aQ
	}
	if q != 0 {
		goto aR
	}
aS:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = c1
	goto b
aQ:
	Z = 0
	goto b
aR:
	base.MemoryFill(m, ap, int32(0), q)
	goto aS
x:
	de = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bi = de
	goto y
A:
	as = T
	goto B
C:
	if as != 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = bj
	aa = base.B2i32(bj == 0)
	goto D
E:
	if aa != 0 {
		aH = h
		aI = aa
		aJ = R
		aK = J
		aL = K
		goto f
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	bl = 514
	at = base.B2i32(bk&bl != bl)
	ab = bk
	goto F
G:
	if at != 0 {
		goto aT
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dj == 1 {
		dk = *(*int32)(unsafe.Add(a, uint32(h)+8))
		ad = ab
		aB = J
		aC = K
		e = dk
		goto K
	}
aT:
	au = 1
	ac = 0
	av = ab & au
	if av != 0 {
		aM = h
		k = ac
		l = av
		n = au
		o = ac
		goto g
	}
	aw = ac
	ax = av
	ay = au
	az = ac
	goto H
I:
	aA = 1
	m.StepsLeft = c - 1
	dm = Fn2203(m, h, aA)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == aA {
		s = f
		t = b
		u = h
		v = aw
		A = P
		w = ax
		x = ay
		y = az
		z = aA
		goto a
	}
	bm = dm
	goto J
L:
	dp = base.B2i32(e == 0)
	if e == 0 {
		aH = dp
		aI = e
		aJ = ad
		aK = aB
		aL = aC
		goto f
	}
	if e&3 == 0 {
		C = e
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dq == 0 {
		goto aU
	}
	ae = e + 1
	if ae&3 == 0 {
		C = ae
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dr == 0 {
		N = ae
		goto d
	}
	af = e + 2
	if af&3 == 0 {
		C = af
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ds == 0 {
		N = af
		goto d
	}
	bn = 3
	ag = e + bn
	if ag&bn == 0 {
		C = ag
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dt == 0 {
		N = ag
		goto d
	}
	aD = e + 4
	if aD&3 != 0 {
		N = aD
		goto d
	}
	C = aD
c:
	bo = C - 5
	bp = C - 4
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = 4
	br = bo + bq
	aE = bp + bq
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	bt = -2139062144
	if (16843008-bs|bs)&bt == bt {
		bo = br
		bp = aE
		goto aV
	}
	bu = br
	aF = aE
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = 1
	bw = bu + bv
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if du != 0 {
		bu = bw
		aF = aF + bv
		goto aW
	}
	N = bw
d:
	aG = N - e
aX:
	aM = aG
	k = e
	l = ad
	n = 0
	o = aG & 1073741823
	goto g
aU:
	aG = 0
	goto aX
M:
	bx = 0
	by = bx
	bz = 1
	bA = bx
	goto N
O:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = dx
	goto P
Q:
	G = P
	bB = l
	goto S
R:
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	dB = 31488
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(dB)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	H = P
	goto e
T:
	bC = dy
	goto U
V:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 2) != 0 {
		goto aY
	}
aZ:
	d7 = m.G1
	if d7 == 0 {
		H = G
		goto e
	}
	goto W
aY:
	bD = 0
	dD = m.G1
	if dD == 2 {
		goto a0
	}
	D = b
	aO = 44
	aP = bD
a1:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto a2
	}
	bE = bD
a3:
	if base.B2i32(dL == 0)|base.B2i32(bE == 0) != 0 {
		goto a4
	}
	bG = aP
a5:
	dV = m.G1
	if dV|bG == 0 {
		goto a6
	}
k:
	d6 = m.G1
	if d6 == 1 {
		s = f
		t = b
		u = p
		v = k
		A = G
		w = l
		x = n
		y = o
		z = 2
		goto a
	}
	goto aZ
a0:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	D = dI
	aO = dJ
	aP = dK
	goto a1
a7:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto k
a2:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bE = dS
	goto a3
a4:
	bF = 1
	m.StepsLeft = c - 1
	dT = Fn2874(m, D, bF)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == bF {
		goto a7
	}
	bG = dT
	goto a5
a6:
	bV = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bV + 1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*uint8)(unsafe.Add(a, uint32(dW+base.I32_wrap_i64(bV)))) = uint8(aO)
	goto k
X:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G + 1
	d9 = 44
	*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)+p))) = uint8(d9)
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto aa
ab:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 3) != 0 {
		goto a8
	}
a9:
	ee = m.G1
	if ee == 0 {
		goto ba
	}
	O = f
	I = H
bb:
	ef = m.G1
	if O != 0 {
		goto bc
	}
	bI = 1
bd:
	if bI != 0 {
		goto be
	}
bf:
	eM = m.G1
	if eM == 0 {
		goto bg
	}
	bO = O
bh:
	bP = bO
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	ah = bP
bk:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 5) != 0 {
		goto bl
	}
bm:
	eT = m.G1
	if eT == 0 {
		goto bn
	}
	aV = ah
	bY = I
	goto ac
a8:
	m.StepsLeft = c - 1
	Fn2883(m, b, k, o)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		s = f
		t = b
		u = p
		v = k
		A = H
		w = l
		x = n
		y = o
		z = 3
		goto a
	}
	goto a9
ba:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	O = base.B2i32(uint64(bW) < uint64(fK))
	I = bW
	goto bb
bc:
	bI = ef
	goto bd
be:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(j == 4) != 0 {
		goto bo
	}
bp:
	eL = m.G1
	if eL == 0 {
		bP = O
		goto bi
	}
	goto bf
bo:
	bJ = 0
	eh = m.G1
	if eh == 2 {
		goto bq
	}
	E = b
	aS = 58
	aT = bJ
br:
	ep = m.G1
	eq = m.G1
	if eq == 2 {
		goto bs
	}
	bK = bJ
bt:
	if base.B2i32(ep == 0)|base.B2i32(bK == 0) != 0 {
		goto bu
	}
	bM = aT
bv:
	ez = m.G1
	if ez|bM == 0 {
		goto bw
	}
l:
	eK = m.G1
	if eK == 1 {
		s = O
		t = b
		u = p
		v = k
		A = I
		w = l
		x = n
		y = o
		z = 4
		goto a
	}
	goto bp
bq:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	en = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	E = em
	aS = en
	aT = eo
	goto br
bx:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = E
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	goto l
bs:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bK = ew
	goto bt
bu:
	bL = 1
	m.StepsLeft = c - 1
	ex = Fn2874(m, E, bL)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == bL {
		goto bx
	}
	bM = ex
	goto bv
bw:
	bX = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bX + 1
	eA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*uint8)(unsafe.Add(a, uint32(eA+base.I32_wrap_i64(bX)))) = uint8(aS)
	goto l
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I + 1
	eN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = eN + base.I32_wrap_i64(I)
	eO = 58
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(eO)
	bO = bN
	goto bh
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ah = eQ
	goto bk
bl:
	m.StepsLeft = c - 1
	Fn3536(m, b, ah)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		s = ah
		t = b
		u = p
		v = k
		A = I
		w = l
		x = n
		y = o
		z = 5
		goto a
	}
	goto bm
bn:
	m.StepsLeft = c
	return
ad:
	aY = bY
	bQ = aV
	goto ae
af:
	bR = eU
	goto ag
ah:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(j == 6) != 0 {
		goto by
	}
bz:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
	goto ai
by:
	bS = 0
	eZ = m.G1
	if eZ == 2 {
		goto bB
	}
	r = b
	aW = 16939208
	F = 1
	aX = bS
bC:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bD
	}
	bT = bS
bE:
	if base.B2i32(e8 == 0)|base.B2i32(bT == 0) != 0 {
		goto bF
	}
	bU = aX
bG:
	fi = m.G1
	if fi|bU == 0 {
		goto bH
	}
m:
	fu = m.G1
	if fu == 1 {
		s = aV
		t = b
		u = p
		v = k
		A = aY
		w = l
		x = n
		y = o
		z = 6
		goto a
	}
	goto bz
bB:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	r = e4
	aW = e5
	F = e6
	aX = e7
	goto bC
bI:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto m
bD:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bT = ff
	goto bE
bF:
	m.StepsLeft = c - 1
	fg = Fn2874(m, r, F)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bI
	}
	bU = fg
	goto bG
bH:
	if F != 0 {
		goto bJ
	}
bK:
	fM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fM + base.I64_extend_i32_u(F)
	goto m
bJ:
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	base.MemoryCopy(m, fj+fk, aW, F)
	goto bK
bA:
	m.StepsLeft = c
	return
aj:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fy = 64
	*(*uint8)(unsafe.Add(a, uint32(fx+base.I32_wrap_i64(aY)))) = uint8(fy)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fN + 1
	goto h
}
func Fn3690(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, f, aj, ak int32
	var E, v, al, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7, am, a8, W int32
	var x, a9, ba, F, e, bb, bc, an, X, bd, ao, be, bf, h, bg, bh int32
	var y, bi, bj, bk, G, bl, ap, bm, aq, bn, z, bo, bp, Y, ar, as int32
	var at, H, bq, br, I, bs, bt, J, bu, bv, bw, Z, bx, by, au, bz int32
	var bA, av, aw, ax, ay, aa, bB, bC, K, bD, bE, bF, bG, bH, az, L int32
	var N, w, bI, bJ, bK, bL, ab, bM, O, bN, bO, P, bP, bQ, aA, bR int32
	var Q, bS, R, c, r, bT, aB, bU, bV, bW, A, bX, bY, bZ, S, b0 int32
	var ac, b1, b2, b3, b4, ad, b5, b6, b7, b8, b9, aC, ca, cb, d, T int32
	var cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, U, aE, cl, cm, aF, V int32
	var cn, aG, co, ae, af, ag, cp, aH, cq, cr, aI, cs, ct, cu, cv, cw int32
	var cx, cy, cz, aJ, cA, cB, cC, ah, cD, aK, B, cE, cF, i, j, k int32
	var l, n, cG, cH, cI, cJ, cK, cL, s, cM, cN, cO int32
	var cP, aL, p, C, cQ, aM, t, cR, aN, D, ai, o int64
	_, _ = by, bz
	u = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	f = l0
	aj = u
	ak = u
	E = u
	aL = 0
	v = u
	al = u
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	g = u
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	W = ak
	p = aL
	x = al
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	F = aj
	e = W
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	X = F
o:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(g == ao) != 0 {
		goto p
	}
	h = E
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	y = X
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	G = y
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	z = G
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	ar = z
	as = v
y:
	at = ar
	H = as
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	I = at
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	J = I
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	Z = J
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	aw = Z
	ax = H
H:
	ay = aw
	aa = ax
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	K = ay
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = K
O:
	L = az
	N = h
	w = aa
P:
	bI = m.G1
	if bI != 0 {
		goto Q
	}
	C = 0
R:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ab = L
T:
	bM = m.G1
	if bM != 0 {
		goto U
	}
	O = base.B2i32(ab != 100)
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	P = O
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	aM = C
Z:
	aA = P
	t = aM
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	R = aA
	c = e
	r = N
ac:
	bT = m.G1
	if R != 0 {
		goto ad
	}
	aB = 1
ae:
	if aB != 0 {
		goto af
	}
ag:
	bW = m.G1
	if bW != 0 {
		goto ah
	}
	A = 0
ai:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	S = w
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
	aK = A
ao:
	B = aK
	D = t
b:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
aq:
	ai = D
d:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cP = *(*int64)(unsafe.Add(a, uint32(q)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aT
	aj = aY
	ak = aU
	E = aV
	aL = cP
	v = aW
	al = aX
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = x
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 32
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
	g = a5
	goto i
j:
	a7 = m.G0
	am = a7 - 16
	m.G0 = am
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	W = a8
	p = 0
	x = am
	goto k
l:
	if W != 0 {
		ai = p
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+100))
	F = ba
	e = f + 100
	goto m
n:
	if F != 0 {
		L = F
		N = E
		w = v
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	X = an
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn2215(m, 16844635, x)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = X
		j = e
		k = E
		o = p
		l = v
		n = 0
		goto a
	}
	h = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	y = bh
	goto s
t:
	if y == 0 {
		goto as
	}
	if h != 0 {
		at = y
		H = v
		goto z
	}
	B = y
	D = 0
	goto b
at:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	G = bk
	goto u
as:
	if h != 0 {
		goto at
	}
	B = 7
	D = 0
	goto b
v:
	ap = 0
	m.StepsLeft = b - 1
	bm = Fn2241(m, G, h, -1, 165, ap, e, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bn = m.G1
	if bn == aq {
		i = G
		j = e
		k = h
		o = p
		l = v
		n = aq
		goto a
	}
	z = bm
	goto w
x:
	bp = base.B2i32(z == 1)
	if z == 1 {
		goto au
	}
	Y = z
av:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Y
	ar = Y
	as = bp
	goto y
au:
	Y = 11
	goto av
A:
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	I = base.B2i32(br == 0)
	goto B
C:
	if I != 0 {
		ay = I
		aa = H
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, _consts[14]))
	J = bt
	goto D
E:
	m.StepsLeft = b - 1
	bv = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		i = J
		j = e
		k = h
		o = p
		l = H
		n = 2
		goto a
	}
	Z = bv
	goto F
G:
	by = 20091080
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = au - Z
	bz = 20091116
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	av = bA - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = av
	aw = av
	ax = au
	goto H
J:
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	K = bC
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = K
		j = e
		k = h
		o = p
		l = aa
		n = 3
		goto a
	}
	goto M
N:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bG != 0 {
		ai = p
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	az = bH
	goto O
Q:
	C = p
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn2242(m, L)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = L
		j = e
		k = N
		o = C
		l = w
		n = 4
		goto a
	}
	ab = bK
	goto T
U:
	O = ab
	goto V
W:
	if O != 0 {
		aA = O
		t = C
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bO
	goto X
Y:
	m.StepsLeft = b - 1
	cQ = Fn2243(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = P
		j = e
		k = N
		o = C
		l = w
		n = 5
		goto a
	}
	aM = cQ
	goto Z
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(Q)))
		cR = *(*int64)(unsafe.Add(a, uint32(Q)+136))
		R = base.B2i32(cR <= 0)
		c = Q
		r = bS
		goto ac
	}
	B = 0
	D = t
	goto b
ad:
	aB = bT
	goto ae
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
ax:
	goto ag
aw:
	m.StepsLeft = b - 1
	Fn2251(m, r, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = R
		j = c
		k = r
		o = t
		l = w
		n = 6
		goto a
	}
	goto ax
ah:
	A = R
	goto ai
aj:
	m.StepsLeft = b - 1
	bY = Fn2252(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = A
		j = c
		k = r
		o = t
		l = w
		n = 7
		goto a
	}
	S = bY
	goto ak
al:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(b1)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	b2 = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	if S == ac {
		goto ay
	}
az:
	goto am
ay:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if b3 == 0 {
		B = A
		D = t
		goto b
	}
	goto az
an:
	ad = 0
	b5 = m.G1
	if b5 == 2 {
		goto aA
	}
	d = r
	T = S
aB:
	cc = m.G1
	if cc == 2 {
		goto aC
	}
	aD = ad
aD:
	cj = m.G1
	if cj == 0 {
		goto aE
	}
	U = ad
	aE = ad
aF:
	cl = m.G1
	if cl == 0 {
		goto aG
	}
	ag = T
aH:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(aD == aH) != 0 {
		goto aI
	}
aJ:
	cr = m.G1
	if cr == 0 {
		goto aK
	}
	aI = ag
aL:
	cs = m.G1
	if cs == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		i = A
		j = c
		k = r
		o = t
		l = S
		n = 8
		goto a
	}
	aK = ah
	goto ao
aA:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	cb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d = ca
	T = cb
	goto aB
aN:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ag
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	ah = 0
	goto c
aC:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto aD
aE:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	U = ck
	aE = base.B2i32(T == 3082)
	goto aF
aG:
	if aE|U&255 == 0 {
		aI = T
		goto aL
	}
	cm = base.B2i32(U&255 == 0)
	if U&255 == 0 {
		af = cm
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if aF != 0 {
		af = aF
		goto e
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = V
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(V)
	cn = *(*int32)(unsafe.Add(a, uint32(d)+328))
	aG = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aG
	if aG == V {
		goto aO
	}
	ae = V
aP:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ae)
	af = ae
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	ag = af
	goto aH
aO:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	ae = co
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn2262(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aN
	}
	goto aJ
aK:
	ah = 7
	goto c
aM:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ah = aI & ct
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	goto aq
ar:
	m.G0 = x + 16
	m.StepsLeft = b
	return ai
}
func Fn3753(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, h, c, as, n, bb int32
	var bc, bd, be, bf, bg, bh, o, bi, bj, bk, p, bl, at, bm, au, bn int32
	var bo, y, bp, av, z, bq, br, bs, aw, bt, A, bu, ax, ay, az, bv int32
	var U, d, bw, aA, bx, i, V, q, W, X, B, aB, aC, C, aD, Y int32
	var aE, aF, Z, aG, aa, r, s, ab, aH, ac, ad, j, aI, aJ, ae, af int32
	var t, u, aK, aL, aM, aN, aO, D, by, E, ag, bz, bA, F, bB, bC int32
	var bD, ah, bE, bF, bG, bH, bI, aP, aQ, aR, bJ, bK, ai, bL, bM, G int32
	var H, I, J, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var aS, bW, bX, aT, K, bY, l, v, aU, w, aj, L, ak, aV, al, e int64
	var am, N, an, aW, ao, aX, aY, aZ, a0, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, O, ap, f, x, a1, P, Q, aq, ar, R, S int64
	_, _ = bF, bH
	T = 0
	aS = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	h = l0
	c = l1
	aT = aS
	K = aS
	as = T
	n = T
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	o = T
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	l = aT
	p = as
l:
	bl = m.G1
	if p != 0 {
		goto m
	}
	at = 1
n:
	if at != 0 {
		goto o
	}
	z = p
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	v = l * 24
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	A = n
t:
	bu = m.G1
	if A != 0 {
		goto u
	}
	ax = 1
v:
	if ax == 0 {
		w = v
		U = z
		d = A
		goto w
	}
	aU = v
	ay = z
	az = A
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	w = aU
	U = ay
	d = az
w:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	E = h
	aq = l
	ar = w
	ag = U
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	F = E
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	ah = F
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	aQ = ah
G:
	aR = aQ
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	ai = aR
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
a:
	m.StepsLeft = b
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 32
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a7
	c = ba
	aT = bW
	K = bX
	as = a8
	n = a9
	goto h
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = bh
	goto j
k:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[19]))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = bY
	p = bk
	goto l
m:
	at = bl
	goto n
o:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(o == au) != 0 {
		goto L
	}
	y = p
M:
	bp = m.G1
	if y != 0 {
		goto N
	}
	av = 1
O:
	if av == 0 {
		aU = K
		ay = y
		az = n
		goto x
	}
	z = y
	goto p
L:
	m.StepsLeft = b - 1
	bn = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		G = h
		R = l
		S = K
		H = p
		I = n
		J = 0
		goto b
	}
	y = bn
	goto M
N:
	av = bp
	goto O
q:
	v = K
	goto r
s:
	m.StepsLeft = b - 1
	bs = Fn2194(m, v)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bt = m.G1
	if bt == aw {
		G = h
		R = l
		S = v
		H = z
		I = n
		J = aw
		goto b
	}
	A = bs
	goto t
u:
	ax = bu
	goto v
y:
	if l <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 7
	m.StepsLeft = b
	return
z:
	aA = base.I32_wrap_i64(w)
	if aA != 0 {
		goto P
	}
Q:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aj < 2 {
		P = aj
		Q = w
		D = U
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = bx
	ak = aj
	al = w
	W = d
	am = 1
	i = V
	L = ak
	aV = al
	q = W
	e = am
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < L {
		goto S
	}
	f = L
	x = aV
T:
	a1 = e << 1
	if a1 < f {
		V = q
		ak = f
		al = x
		W = i
		am = a1
		i = V
		L = ak
		aV = al
		q = W
		e = am
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q == aN {
		P = f
		Q = x
		D = i
		goto c
	}
	aO = base.I32_wrap_i64(f) * 24
	if aO == 0 {
		P = f
		Q = x
		D = i
		goto c
	}
	base.MemoryCopy(m, aN, q, aO)
	P = f
	Q = x
	D = i
c:
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	E = base.B2i32(by == 0)
	aq = P
	ar = Q
	ag = D
	goto A
P:
	base.MemoryFill(m, d, int32(0), aA)
	goto Q
S:
	N = L
	an = 0
	X = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = N - an
	if e < aW {
		goto V
	}
	ao = aW
W:
	aX = N - (base.I64_extend32_s(ao) + an)
	B = base.I32_wrap_i64(ao)
	aB = 0
	aC = base.B2i32(aB < B)
	if e < aX {
		goto X
	}
	aY = aX
Y:
	C = base.I32_wrap_i64(aY)
	aD = 0
	if base.B2i32(aC == aB)&base.B2i32(C <= aD) == aD {
		goto Z
	}
	O = N
aa:
	aM = X + base.I32_wrap_i64(e)<<1
	ap = base.I64_extend_i32_s(aM)
	if ap < O {
		N = O
		an = ap
		X = aM
		goto U
	}
	f = O
	x = ap
	goto T
V:
	ao = e
	goto W
X:
	aY = e
	goto Y
Z:
	Y = 0
	aE = 24
	aF = X * aE
	Z = i + aF
	aG = Z + B*aE
	aa = base.B2i32(Y < C)
	r = Y
	s = Y
	ab = aC
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 24
	ac = s * aH
	ad = r * aH
	j = ac + (aF + q + ad)
	if aa&1 == 0 {
		goto f
	}
	if ab&1 == 0 {
		goto d
	}
	aI = Z + ad
	aZ = *(*int64)(unsafe.Add(a, uint32(aI)))
	aJ = aG + ac
	a0 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if aZ < a0 {
		goto f
	}
	if aZ != a0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	if b0 < bZ {
		goto d
	}
f:
	ae = Z + ad
	b1 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b3
	t = r + 1
	u = s
ab:
	aK = base.B2i32(u < C)
	aL = base.B2i32(t < B)
	if t < B {
		aa = aK
		r = t
		s = u
		ab = aL
		goto e
	}
	if u < C {
		aa = aK
		r = t
		s = u
		ab = aL
		goto e
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = b7
	goto aa
d:
	af = aG + ac
	b4 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b6
	t = r
	u = s + 1
	goto ab
B:
	if E != 0 {
		aR = E
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	F = bA
	goto C
D:
	m.StepsLeft = b - 1
	bC = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		G = F
		R = aq
		S = ar
		H = ag
		I = d
		J = 2
		goto b
	}
	ah = bC
	goto E
F:
	bF = 20091080
	bG = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = bG - ah
	bH = 20091116
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	aP = bI - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aP
	aQ = aP
	goto G
I:
	bK = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = bK
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		G = ai
		R = aq
		S = ar
		H = ag
		I = d
		J = 3
		goto b
	}
	goto a
	goto a
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aY, aZ, a0, a1, a2, f, a3, a4, a5, a6, a7, a8, a9, ba, i int32
	var r, p, j, af, L, N, ag, bb, bc, bd, be, bf, bg, bh, q, bi int32
	var bj, O, ah, s, P, bk, ai, Q, bl, bm, bn, bo, bp, k, bq, br int32
	var bs, bt, bu, bv, R, t, u, v, aj, ak, bw, bx, by, bz, bA, bB int32
	var bC, S, bD, bE, T, al, bF, bG, bH, w, x, U, bI, am, an, bJ int32
	var bK, g, bL, bM, ao, y, z, V, bN, ap, aq, ar, bO, as, at, au int32
	var av, bP, aw, bQ, bR, ax, ay, az, aA, bS, bT, bU, bV, bW, bX, l int32
	var bY, bZ, b0, aB, b1, b, b2, aC, aD, W, aE, b3, X, aF, aG, b4 int32
	var b5, aH, A, B, n, b6, b7, aI, b8, b9, aJ, aK, C, Y, Z, ca int32
	var aL, cb, cc, cd, d, D, aa, ce, cf, cg, e, ch, aM, ab, ci, cj int32
	var ck, aN, ac, aO, aP, aQ, cl, aR, cm, aS, aT, cn, aU, co, cp, ad int32
	var ae, aV, cq, cr, cs, ct, aW, cu, aX, cv, E, F, G, H, I, J int32
	var K, cw, cx, cy, cz, cA, cB, h, cC, cD, cE int32
	o = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	i = l0
	r = l1
	p = l2
	j = l3
	af = o
	L = o
	N = o
	ag = o
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	q = o
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	s = af
	P = ag
o:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(q == ai) != 0 {
		goto p
	}
	b = r
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	A = s
	B = L
	n = N
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	C = i
	Y = p
	Z = A
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	d = C
	D = Y
	aa = Z
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	e = aa
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	ad = d
	ae = B
	aV = n
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
E:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
c:
	ct = m.G1
	if ct == 0 {
		goto G
	}
d:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = a3
	r = ba
	p = a4
	j = a5
	af = a6
	L = a7
	N = a8
	ag = a9
	goto k
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = K
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = P
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 32
	m.StepsLeft = c
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	q = bh
	goto m
n:
	bj = m.G0
	O = bj - 16
	m.G0 = O
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ah
	s = ah
	P = O
	goto o
p:
	Q = 0
	bl = m.G1
	if bl == 2 {
		goto I
	}
	R = s
	t = r
	u = 7
	v = 24
	aj = Q
	ak = Q
J:
	bw = m.G1
	if bw == 2 {
		goto K
	}
	S = Q
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	w = R
	x = aj
	U = ak
N:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(S == am) != 0 {
		goto O
	}
	g = w
P:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if g&3 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&31 != 26 {
		goto e
	}
	if y&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y & -131078
	aq = y
	ar = ao
R:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	as = aq
	at = ar
	au = base.B2i32(bO&64 == 0)
S:
	if au != 0 {
		goto T
	}
	av = 1
U:
	if av != 0 {
		goto V
	}
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = m.G1
	if b1 == 1 {
		E = i
		F = r
		G = p
		H = s
		I = L
		J = N
		K = 0
		goto a
	}
	b = aB
	goto q
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = bq
	t = bv
	u = br
	v = bs
	aj = bt
	ak = bu
	goto J
h:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aA
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aB = 0
	goto g
K:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	S = bC
	goto L
M:
	bE = m.G0
	T = bE - 16
	m.G0 = T
	al = 12
	bF = *(*int32)(unsafe.Add(a, uint32(R+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+al)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+328)))
	w = bH
	x = T
	U = T + al
	goto N
O:
	an = 1
	m.StepsLeft = c - 1
	bJ = Fn5539(m, w, t, u, an, v, U)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == an {
		ax = w
		ay = u
		az = v
		aA = 0
		goto h
	}
	g = bJ
	goto P
Q:
	as = u
	at = v
	au = t
	goto S
e:
	z = int32(uint32(ao-12) >> 2)
	V = 127
	bN = base.B2i32(uint32(z) < uint32(V))
	if uint32(z) < uint32(V) {
		goto Y
	}
	ap = V
Z:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ap<<19 | 1610612736
	aq = bN
	ar = z
	goto R
Y:
	ap = z
	goto Z
T:
	av = bL
	goto U
V:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(S == 1) != 0 {
		goto aa
	}
ab:
	goto W
aa:
	m.StepsLeft = c - 1
	Fn5540(m, g)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bQ = m.G1
	if bQ == aw {
		ax = g
		ay = as
		az = at
		aA = aw
		goto h
	}
	goto ab
X:
	m.G0 = x + 16
	aB = g
	goto g
r:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aC
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	aD = b & 3
	if b == aC {
		goto b
	}
	if aD != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 26 {
		goto b
	}
	if W&127002 == 53274 {
		goto b
	}
	if W&131072 != 0 {
		goto ac
	}
	aE = 1610612736
ad:
	X = aE
ae:
	aF = 66584576
	aG = base.B2i32(X&aF == aF)
	if aG == 0 {
		goto af
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+16))))
	aH = b5 - 12
ag:
	A = base.B2i32(uint32(int32(uint32(aH)>>2)) < uint32(j))
	B = aG
	n = aD
	goto s
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = b3
	goto ae
ac:
	aE = 1879048193
	goto ad
af:
	aH = int32(uint32(X)>>17) & 508
	goto ag
t:
	if A != 0 {
		d = i
		D = p
		aa = A
		goto y
	}
	if b == 0 {
		goto i
	}
	if n != 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 | 8192
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	b8 = base.B2i32(aI&32 == 0)
	if aI&32 == 0 {
		goto ah
	}
	aJ = i + 12
ai:
	aK = p << 2
	C = aJ + aK
	Y = aK
	Z = b8
	goto u
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aJ = b9
	goto ai
v:
	m.StepsLeft = c - 1
	Fn3911(m, b, 0, j, C, b)
	a = m.M
	c = m.StepsLeft
	aL = 1
	cb = m.G1
	if cb == aL {
		E = C
		F = b
		G = Y
		H = Z
		I = B
		J = n
		K = aL
		goto a
	}
	goto w
x:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cd&-4161537 | j<<15
	goto d
z:
	m.StepsLeft = c - 1
	cf = Fn3933(m, d)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		E = d
		F = b
		G = D
		H = aa
		I = B
		J = n
		K = 2
		goto a
	}
	e = cf
	goto A
B:
	aM = 0
	ab = base.B2i32(n == aM) & base.B2i32(b != aM)
	if ab != 0 {
		goto aj
	}
ak:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cj&32 != 0 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aN = ck
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aN
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = 8192
	aP = ac & aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ&aO != 0 {
		goto an
	}
	if aP != 0 {
		goto ao
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = cm
ap:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aS
aq:
	aT = e & 3
	if e == 0 {
		goto f
	}
	if aT != 0 {
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cn&8 != 0 {
		goto f
	}
	aU = e + 16
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
f:
	if ab != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	ad = aT
	ae = base.B2i32(e == 0)
	aV = ab
	goto C
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci & -4169729
	goto ak
al:
	aN = d + 12
	goto am
an:
	if aP != 0 {
		goto at
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = cl
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ&-4161537 | aR<<15
	goto aq
at:
	aR = int32(uint32(ac)>>15) & 127
	goto au
ao:
	aS = int32(uint32(ac)>>15) & 127
	goto ap
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp | 4096
	goto as
D:
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto c
	}
	goto E
F:
	m.StepsLeft = c - 1
	Fn5546(m, b, e)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		E = ad
		F = b
		G = D
		H = e
		I = ae
		J = aV
		K = 3
		goto a
	}
	goto c
G:
	aW = b + 20
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cu + D<<2
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aX&-4161537 | j<<15
	goto d
H:
	m.G0 = P + 16
	m.StepsLeft = c
	return b
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aZ, a0, a1, a2, a3, r, a4, a5, a6, a7, a8, a9, ba, n, c int32
	var d, aB, z, aC, e, bb, bc, bd, be, bf, bg, bh, f, bi, bj, aD int32
	var u, s, bk, ak, al, O, am, bl, aE, an, bm, aF, bn, bo, aG, P int32
	var v, A, bp, Q, bq, br, bs, aH, bt, aI, w, bu, aJ, B, x, bv int32
	var bw, bx, by, aK, C, bz, bA, R, bB, bC, bD, ao, bE, aL, S, o int32
	var D, bF, T, bG, bH, E, F, bI, bJ, bK, aM, G, bL, aN, bM, aO int32
	var U, p, q, bN, aP, bO, bP, ap, bQ, V, bR, bS, bT, bU, H, W int32
	var I, bV, bW, bX, aq, bY, aQ, J, K, bZ, aR, L, aS, b0, b1, b2 int32
	var b3, aT, X, b4, b5, Y, b6, b7, Z, N, aa, ab, ac, b8, ad, ar int32
	var as, at, au, b9, aU, ca, cb, cc, cd, ce, av, cf, cg, ch, ae, aw int32
	var ax, ci, cj, ck, cl, cm, cn, co, ay, cp, aV, cq, cr, az, cs, aW int32
	var ct, cu, aX, aY, cv, cw, cx, cy, cz, cA, aA, cB, cC, cD, cE, cF int32
	var af, ag, ah, ai, aj, cG, cH, cI, g, h, i, j, k, l, cJ, cK int32
	var cL, cM, cN, cO, t, cP, cQ, cR int32
	y = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	n = l0
	c = l1
	d = l2
	aB = y
	z = y
	aC = y
	e = y
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	f = y
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	u = aB
	s = aC
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	O = u
	am = z
l:
	bl = m.G1
	if O != 0 {
		goto m
	}
	aE = 1
n:
	an = 0
	bm = m.G1
	if base.B2i32(bm == an)|base.B2i32(f == an) != 0 {
		goto o
	}
	aF = an
p:
	if aF != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	P = n
	v = O
	A = am
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	Q = P
v:
	bq = m.G1
	if bq|Q != 0 {
		goto w
	}
	w = v >> 1
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	B = v
	x = A
z:
	bv = m.G1
	if bv|x == 0 {
		C = B >> 1
		goto A
	}
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aK = B
C:
	C = aK
A:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	R = c
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	ao = R
G:
	bE = m.G1
	if bE == 0 {
		Z = w
		N = ao
		aa = C
		ab = x
		ac = e
		goto b
	}
	aL = w
	S = ao
	o = C
	D = x
H:
	bF = m.G1
	if bF != 0 {
		goto I
	}
	T = base.B2i32(D == 0)
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	E = T
	F = S
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	bK = m.G1
	if bK == 0 {
		Z = E
		N = F
		aa = o
		ab = D
		ac = e
		goto b
	}
	aM = E
	G = F
O:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	U = aM
	p = D
	q = e
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	ap = U
S:
	bQ = m.G1
	if bQ != 0 {
		goto T
	}
	V = base.B2i32(ap == 0)
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	H = V
	W = G
	I = o
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
	aq = W
Y:
	bY = m.G1
	if bY == 0 {
		Z = H
		N = aq
		aa = I
		ab = p
		ac = q
		goto b
	}
	aQ = H
	J = aq
	K = I
Z:
	bZ = m.G1
	if bZ != 0 {
		goto aa
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	L = aR
	aS = base.B2i32(aR&1 == 0)
ab:
	b0 = m.G1
	if aS|b0 == 0 {
		goto ac
	}
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	aT = L
ae:
	X = aT
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	Y = J
ah:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
aj:
	Z = X
	N = Y
	aa = K
	ab = p
	ac = q
b:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	ad = Z
	ar = N
	as = aa
	at = ab
	au = ac
al:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	cF = m.G1
	if cF == 0 {
		goto ao
	}
	af = ad
	ag = ar
	ah = as
	ai = at
	aj = au
c:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	cI = m.G1
	if cI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = a4
	c = ba
	d = a5
	aB = a6
	z = a7
	aC = a8
	e = a9
	goto f
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = l
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	f = bh
	goto h
i:
	bj = m.G0
	aD = bj - 16
	m.G0 = aD
	u = base.B2i32(uint32(n-4) <= 4294967293)
	s = aD
	goto j
k:
	if u != 0 {
		ad = n
		ar = c
		as = u
		at = z
		au = e
		goto al
	}
	if d == 0 {
		af = n
		ag = c
		ah = u
		ai = z
		aj = e
		goto c
	}
	if d&3 != 0 {
		af = n
		ag = c
		ah = u
		ai = z
		aj = e
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = ak & 2048
	if al != 0 {
		af = n
		ag = c
		ah = ak
		ai = al
		aj = e
		goto c
	}
	O = base.B2i32(ak&16415 != 16389)
	am = al
	goto l
m:
	aE = bl
	goto n
o:
	aF = aE
	goto p
q:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = n
		h = c
		i = O
		j = am
		k = e
		l = 0
		goto a
	}
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	P = base.B2i32(n != 3)
	v = aG
	A = aG & 1
	goto t
u:
	if P != 0 {
		aL = P
		S = c
		o = v
		D = A
		goto H
	}
	Q = base.B2i32(A == 0)
	goto v
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	aI = Q
at:
	w = aI
	goto x
as:
	m.StepsLeft = b - 1
	bs = Fn7346(m, v)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bt = m.G1
	if bt == aH {
		g = Q
		h = c
		i = v
		j = A
		k = e
		l = aH
		goto a
	}
	aI = bs
	goto at
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = aJ
	x = base.B2i32(aJ&1 == 0)
	goto z
B:
	m.StepsLeft = b - 1
	bx = Fn7346(m, B)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = w
		h = c
		i = B
		j = x
		k = e
		l = 2
		goto a
	}
	aK = bx
	goto C
D:
	bA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = bA
	goto E
F:
	m.StepsLeft = b - 1
	bC = Fn4074(m, d, w, C, R)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		g = w
		h = R
		i = C
		j = x
		k = e
		l = 3
		goto a
	}
	ao = bC
	goto G
I:
	T = aL
	goto J
K:
	if T != 0 {
		aM = T
		G = S
		goto O
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S+4)))
	E = o >> 1
	F = bH
	goto L
M:
	m.StepsLeft = b - 1
	Fn3924(m, d, E, F)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = E
		h = F
		i = o
		j = D
		k = e
		l = 4
		goto a
	}
	goto N
P:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN&8192 != 0 {
		goto au
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aO = bM
av:
	U = aO
	p = s + 12
	q = s + 8
	goto Q
au:
	aO = int32(uint32(aN)>>15) & 127
	goto av
R:
	aP = 1
	m.StepsLeft = b - 1
	bO = Fn8495(m, o, p, q, U, aP)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aP {
		g = U
		h = G
		i = o
		j = p
		k = q
		l = 5
		goto a
	}
	ap = bO
	goto S
T:
	V = ap
	goto U
V:
	if V != 0 {
		aQ = V
		J = G
		K = o
		goto Z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(G+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bU
	W = bT
	I = bS
	goto W
X:
	m.StepsLeft = b - 1
	bW = Fn4074(m, d, H, I, W)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		g = H
		h = W
		i = I
		j = p
		k = q
		l = 6
		goto a
	}
	aq = bW
	goto Y
aa:
	L = aQ
	aS = K
	goto ab
ac:
	X = L >> 1
	goto af
ad:
	m.StepsLeft = b - 1
	b2 = Fn7346(m, L)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		g = L
		h = J
		i = K
		j = p
		k = q
		l = 7
		goto a
	}
	aT = b2
	goto ae
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Y = b5
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3924(m, d, X, Y)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		g = X
		h = Y
		i = K
		j = p
		k = q
		l = 8
		goto a
	}
	goto aj
ak:
	m.G0 = s + 16
	m.StepsLeft = b
	return N
am:
	aU = 2
	ca = m.G1
	if ca == aU {
		goto aw
	}
	ae = ad
	aw = aU
	ax = 3
ax:
	ci = m.G1
	if ci == 2 {
		goto ay
	}
	ay = 0
az:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(ay == aV) != 0 {
		goto aA
	}
	az = ae
aB:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ay == 1) != 0 {
		goto aC
	}
aD:
	cu = m.G1
	if cu == 0 {
		goto aE
	}
aF:
	cE = m.G1
	if cE == 1 {
		g = ad
		h = ar
		i = as
		j = at
		k = au
		l = 9
		goto a
	}
	goto an
aw:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	cg = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ae = cf
	aw = cg
	ax = ch
	goto ax
d:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aY
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aX
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	goto aF
ay:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ay = co
	goto az
aA:
	m.StepsLeft = b - 1
	cq = Fn10738(m, ae, aw, ax)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aX = ae
		aY = 0
		goto d
	}
	az = cq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5150(m, az)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ct = m.G1
	if ct == aW {
		aX = az
		aY = aW
		goto d
	}
	goto aD
aE:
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
	cH = m.G1
	if cH == 1 {
		g = af
		h = ag
		i = ah
		j = ai
		k = aj
		l = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4258(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, bC, aO, O, x int32
	var aP, n, aQ, bD, bE, bF, bG, bH, bI, bJ, c, bK, bL, aR, bM, bN int32
	var P, y, Q, bO, bP, aS, aT, R, bQ, bR, bS, bT, bU, s, bV, bW int32
	var bX, bY, bZ, b0, o, z, S, aU, aV, ao, b1, b2, b3, b4, b5, b6 int32
	var b7, A, b8, b9, aW, ca, cb, ap, t, cc, cd, T, ce, aX, cf, cg int32
	var B, ch, ci, C, cj, ck, aY, cl, U, cm, cn, co, aq, cp, cq, cr int32
	var V, W, X, Y, Z, cs, ct, cu, cv, cw, cx, u, cy, cz, cA, cB int32
	var cC, cD, cE, cF, D, cG, ar, cH, cI, cJ, cK, cL, as, cM, cN, cO int32
	var aa, at, au, cP, cQ, cR, cS, cT, cU, cV, cW, aZ, a0, cX, cY, a1 int32
	var cZ, c0, c1, c2, c3, c4, c5, av, c6, c7, c8, a2, a3, c9, d, da int32
	var db, dc, v, dd, de, df, dg, E, dh, aw, di, dj, dk, dl, dm, ax int32
	var dn, do, dp, ab, ay, az, dq, dr, ds, dt, du, dv, dw, dx, a4, a5 int32
	var dy, dz, a6, dA, dB, dC, dD, dE, dF, dG, aA, dH, dI, dJ, a7, dK int32
	var e, dL, dM, dN, F, dO, dP, dQ, dR, dS, G, H, dT, a8, dU, dV int32
	var dW, aB, dX, ac, dY, a9, dZ, d0, d1, d2, d3, ad, d4, d5, d6, d7 int32
	var ae, p, af, ba, d8, d9, ea, eb, ec, ed, ee, aC, ef, eg, bb, I int32
	var eh, bc, ei, ej, ek, el, aD, em, en, bd, aE, eo, aF, ep, eq, er int32
	var be, bf, bg, es, et, eu, ev, ew, ex, ag, ey, ez, eA, eB, eC, eD int32
	var eE, J, k, eF, bh, eG, eH, eI, aG, eJ, K, eK, bi, eL, eM, eN int32
	var eO, eP, ah, eQ, eR, eS, eT, ai, q, aj, bj, eU, eV, eW, eX, eY int32
	var eZ, e0, aH, e1, e2, bk, L, e3, bl, e4, e5, e6, e7, aI, e8, e9 int32
	var bm, aJ, fa, aK, fb, fc, fd, bn, bo, bp, fe, ff, fg, fh, fi, fj int32
	var ak, fk, fl, fm, fn, fo, fp, fq, N, fr, bq, aL, fs, ft, fu, al int32
	var fv, fw, fx, am, an, fy, fz, fA, br, fB, fC, fD, aM, aN, fE, fF int32
	var fG, fH, f, g, h, i, j, fI, fJ, fK, fL, fM, fN, w, fO, fP int32
	var fQ int32
	_, _, _ = ep, fb, fF
	l = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	aO = l
	O = l
	x = l
	aP = l
	n = l
	aQ = l
o:
	bD = m.G1
	if bD == 2 {
		goto p
	}
	c = l
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	P = aO
	y = aP
	Q = aQ
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
u:
	bP = m.G1
	aS = 0
	if base.B2i32(bP == aS)|base.B2i32(c == aS) != 0 {
		goto v
	}
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
d:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	D = P
z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 1) != 0 {
		goto A
	}
	d = O
B:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(c == 2) != 0 {
		goto C
	}
	v = x
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	E = D
F:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
	e = v
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(c == 4) != 0 {
		goto I
	}
	F = E
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	G = F
	H = n
L:
	dT = m.G1
	if G != 0 {
		goto M
	}
	a8 = 1
N:
	if a8 != 0 {
		goto O
	}
	ac = G
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
R:
	eC = m.G1
	if eC == 0 {
		goto S
	}
	J = ac
	k = H
T:
	eF = m.G1
	if J != 0 {
		goto U
	}
	bh = 1
V:
	if bh != 0 {
		goto W
	}
	K = J
X:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 8) != 0 {
		goto Y
	}
Z:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(c == 9) != 0 {
		goto aa
	}
	N = d
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	aL = K
ad:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 10) != 0 {
		goto ae
	}
	al = N
af:
	fv = m.G1
	if fv == 0 {
		goto ag
	}
	am = aL
	an = al
ah:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 11) != 0 {
		goto ai
	}
	br = am
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	aM = br
	aN = an
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(c == 12) != 0 {
		goto am
	}
an:
	fH = m.G1
	if fH == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = bx
	O = bC
	x = by
	aP = bz
	n = bA
	aQ = bB
	goto o
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = Q
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
	m.StepsLeft = b
	return
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	c = bJ
	goto q
r:
	bL = m.G0
	aR = bL - 16
	m.G0 = aR
	bM = *(*int32)(unsafe.Add(a, _consts[22]))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	P = bN
	y = aR
	Q = bM
	goto s
t:
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 19480576
	goto u
v:
	aT = 2
	R = 0
	bQ = m.G1
	if bQ == aT {
		goto aq
	}
	o = aT
	z = 16958197
	S = y
	aU = R
	aV = R
	ao = R
ar:
	b1 = m.G1
	if b1 == 2 {
		goto as
	}
	A = R
at:
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	ap = aU
	t = aV
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	T = ap
ax:
	ce = m.G1
	aX = 0
	if base.B2i32(ce == aX)|base.B2i32(A == aX) != 0 {
		goto ay
	}
	B = T
az:
	ch = m.G1
	if ch == 0 {
		goto aA
	}
	C = ao
aB:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(A == 1) != 0 {
		goto aC
	}
	U = z
aD:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(A == 2) != 0 {
		goto aE
	}
	aq = o
aF:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(A == 3) != 0 {
		goto aG
	}
c:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
e:
	cB = m.G1
	if cB == 1 {
		f = P
		g = O
		h = x
		i = n
		j = 0
		goto a
	}
	goto w
aq:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bV
	z = b0
	S = bW
	aU = bX
	aV = bY
	ao = bZ
	goto ar
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Z
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	goto e
as:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	A = b7
	goto at
au:
	b9 = m.G0
	aW = b9 - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	ca = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ap = base.B2i32(cb == 2)
	t = aW
	goto av
aw:
	if ap != 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, _consts[25]))
	if int32(uint32(cd)>>(uint(o)%32))&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S
	T = t + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	cf = Fn11036(m, T)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		V = o
		W = z
		X = T
		Y = ao
		Z = 0
		goto b
	}
	B = cf
	goto az
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(t)+12))
	C = ci
	goto aB
aC:
	m.StepsLeft = b - 1
	ck = Fn4987(m, 0, B, C, z, S)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cl = m.G1
	if cl == aY {
		V = o
		W = z
		X = B
		Y = C
		Z = aY
		goto b
	}
	U = ck
	goto aD
aE:
	m.StepsLeft = b - 1
	cn = Fn4993(m, o)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		V = o
		W = U
		X = B
		Y = C
		Z = 2
		goto b
	}
	aq = cn
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4992(m, U, aq)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		V = aq
		W = U
		X = B
		Y = C
		Z = 3
		goto b
	}
	goto c
aH:
	m.G0 = t + 16
	goto e
x:
	cD = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(cD)
	goto d
y:
	cF = *(*int32)(unsafe.Add(a, _consts[24]))
	D = cF
	goto z
A:
	ar = 0
	cH = m.G1
	if cH == 2 {
		goto aI
	}
	aa = ar
	at = ar
	au = D
aJ:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	aZ = ar
aL:
	if base.B2i32(cP == 0)|base.B2i32(aZ == 0) != 0 {
		goto aM
	}
	a1 = aa
aN:
	cZ = m.G1
	if cZ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	c9 = m.G1
	if c9 == a3 {
		f = D
		g = O
		h = x
		i = n
		j = a3
		goto a
	}
	d = a2
	goto B
aI:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	cN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aa = cM
	at = cN
	au = cO
	goto aJ
aP:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = a0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aa
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	a2 = 0
	goto f
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aZ = cW
	goto aL
aM:
	a0 = 0
	m.StepsLeft = b - 1
	cX = Fn7551(m, aa, at, au, a0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aP
	}
	a1 = cX
	goto aN
aO:
	a2 = a1
	goto f
C:
	m.StepsLeft = b - 1
	db = Fn4251(m, d)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		f = D
		g = d
		h = x
		i = n
		j = 2
		goto a
	}
	v = db
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(v+74))) = uint8(de)
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(v+72))) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, _consts[24]))
	E = dg
	goto F
G:
	aw = 0
	di = m.G1
	if di == 2 {
		goto aQ
	}
	ab = aw
	ay = aw
	az = E
aR:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aS
	}
	a4 = aw
aT:
	if base.B2i32(dq == 0)|base.B2i32(a4 == 0) != 0 {
		goto aU
	}
	a6 = ab
aV:
	dA = m.G1
	if dA == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		f = E
		g = d
		h = v
		i = n
		j = 3
		goto a
	}
	e = a7
	goto H
aQ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	do = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ab = dn
	ay = do
	az = dp
	goto aR
aX:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a5
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ab
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	a7 = 0
	goto g
aS:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a4 = dx
	goto aT
aU:
	a5 = 0
	m.StepsLeft = b - 1
	dy = Fn7551(m, ab, ay, az, a5)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aX
	}
	a6 = dy
	goto aV
aW:
	a7 = a6
	goto g
I:
	m.StepsLeft = b - 1
	dM = Fn4251(m, e)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = E
		g = d
		h = e
		i = n
		j = 4
		goto a
	}
	F = dM
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(F+74))) = uint8(dP)
	dQ = 256
	*(*uint16)(unsafe.Add(a, uint32(F+72))) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, _consts[24]))
	dS = *(*int32)(unsafe.Add(a, _consts[26]))
	G = dS
	H = dR
	goto L
M:
	a8 = dT
	goto N
O:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 5) != 0 {
		goto aY
	}
	aB = G
aZ:
	dX = m.G1
	if dX == 0 {
		goto a0
	}
a1:
	ac = aB
	goto P
aY:
	m.StepsLeft = b - 1
	dV = Fn9884(m, 16917507, 4)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		f = G
		g = d
		h = e
		i = H
		j = 5
		goto a
	}
	aB = dV
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, _consts[26])) = aB
	goto a1
Q:
	a9 = 0
	dZ = m.G1
	if dZ == 2 {
		goto a2
	}
	ae = H
	p = ac
	af = d
	ba = a9
a3:
	d8 = m.G1
	if d8 == 2 {
		goto a4
	}
	aC = a9
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	I = ba
a7:
	eh = m.G1
	bc = 0
	if base.B2i32(eh == bc)|base.B2i32(aC == bc) != 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
	aD = af
bb:
	em = m.G1
	if em == 0 {
		goto bc
	}
	aE = p
bd:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aC == 1) != 0 {
		goto be
	}
h:
	er = m.G1
	if er == 0 {
		goto bf
	}
i:
	eB = m.G1
	if eB == 1 {
		f = ac
		g = d
		h = e
		i = H
		j = 6
		goto a
	}
	goto R
a2:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 16
	d3 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = d4
	p = d5
	af = d6
	ba = d7
	goto a3
j:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bg
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = I
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	goto i
a4:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aC = ee
	goto a5
a6:
	eg = m.G0
	bb = eg - 16
	m.G0 = bb
	I = bb
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn10632(m, ae, p, af)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		be = p
		bf = af
		bg = 0
		goto j
	}
	goto a9
ba:
	ek = *(*int32)(unsafe.Add(a, _consts[22]))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+200))))
	aD = base.B2i32(el&1 == 0)
	goto bb
bc:
	if aD != 0 {
		goto h
	}
	if p&1 != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	en = Fn9892(m, p)
	a = m.M
	b = m.StepsLeft
	bd = en
bh:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bd
	aE = I + 12
	goto bd
bg:
	bd = p<<8 | 14
	goto bh
be:
	aF = 1
	m.StepsLeft = b - 1
	ep = Fn10856(m, ae, 2929, aF, aE)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == aF {
		be = aE
		bf = aD
		bg = aF
		goto j
	}
	goto h
bf:
	m.G0 = I + 16
	goto i
S:
	eD = *(*int32)(unsafe.Add(a, _consts[24]))
	eE = *(*int32)(unsafe.Add(a, _consts[27]))
	J = eE
	k = eD
	goto T
U:
	bh = eF
	goto V
W:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 7) != 0 {
		goto bi
	}
	aG = J
bj:
	eJ = m.G1
	if eJ == 0 {
		goto bk
	}
bl:
	K = aG
	goto X
bi:
	m.StepsLeft = b - 1
	eH = Fn9884(m, 16926077, 4)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		f = J
		g = d
		h = e
		i = k
		j = 7
		goto a
	}
	aG = eH
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[27])) = aG
	goto bl
Y:
	bi = 0
	eL = m.G1
	if eL == 2 {
		goto bm
	}
	ai = k
	q = K
	aj = e
	bj = bi
bn:
	eU = m.G1
	if eU == 2 {
		goto bo
	}
	aH = bi
bp:
	e1 = m.G1
	if e1 == 0 {
		goto bq
	}
	L = bj
br:
	e3 = m.G1
	bl = 0
	if base.B2i32(e3 == bl)|base.B2i32(aH == bl) != 0 {
		goto bs
	}
bt:
	e5 = m.G1
	if e5 == 0 {
		goto bu
	}
	aI = aj
bv:
	e8 = m.G1
	if e8 == 0 {
		goto bw
	}
	aJ = q
bx:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aH == 1) != 0 {
		goto by
	}
k:
	fd = m.G1
	if fd == 0 {
		goto bz
	}
l:
	fn = m.G1
	if fn == 1 {
		f = K
		g = d
		h = e
		i = k
		j = 8
		goto a
	}
	goto Z
bm:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	eR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = eQ
	q = eR
	aj = eS
	bj = eT
	goto bn
m:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bp
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = L
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	goto l
bo:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aH = e0
	goto bp
bq:
	e2 = m.G0
	bk = e2 - 16
	m.G0 = bk
	L = bk
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10632(m, ai, q, aj)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bn = q
		bo = aj
		bp = 0
		goto m
	}
	goto bt
bu:
	e6 = *(*int32)(unsafe.Add(a, _consts[22]))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+200))))
	aI = base.B2i32(e7&1 == 0)
	goto bv
bw:
	if aI != 0 {
		goto k
	}
	if q&1 != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	e9 = Fn9892(m, q)
	a = m.M
	b = m.StepsLeft
	bm = e9
bB:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bm
	aJ = L + 12
	goto bx
bA:
	bm = q<<8 | 14
	goto bB
by:
	aK = 1
	m.StepsLeft = b - 1
	fb = Fn10856(m, ai, 2929, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == aK {
		bn = aJ
		bo = aI
		bp = aK
		goto m
	}
	goto k
bz:
	m.G0 = L + 16
	goto l
aa:
	m.StepsLeft = b - 1
	fp = Fn4251(m, d)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = K
		g = d
		h = e
		i = k
		j = 9
		goto a
	}
	N = fp
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[28])) = N
	bq = Q + 228
	*(*int32)(unsafe.Add(a, uint32(bq))) = N
	aL = bq
	goto ad
ae:
	m.StepsLeft = b - 1
	ft = Fn4251(m, e)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = aL
		g = N
		h = e
		i = k
		j = 10
		goto a
	}
	al = ft
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[29])) = al
	*(*int32)(unsafe.Add(a, uint32(Q+232))) = al
	fw = *(*int32)(unsafe.Add(a, _consts[28]))
	fx = *(*int32)(unsafe.Add(a, _consts[30]))
	am = fx
	an = fw
	goto ah
ai:
	m.StepsLeft = b - 1
	fz = Fn4259(m, am, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		f = am
		g = an
		h = e
		i = k
		j = 11
		goto a
	}
	br = fz
	goto aj
ak:
	fC = *(*int32)(unsafe.Add(a, _consts[29]))
	fD = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = fD
	aN = fC
	goto al
am:
	m.StepsLeft = b - 1
	fF = Fn4259(m, aM, aN)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		f = aM
		g = aN
		h = e
		i = k
		j = 12
		goto a
	}
	goto an
ao:
	m.G0 = y + 16
	goto ap
}
func Fn4539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, aZ, d, c, ae int32
	var af, v, ag, a0, a1, a2, a3, a4, a5, a6, e, a7, a8, ah, a9, ai int32
	var aj, D, S, r, ba, bb, w, x, bc, ak, bd, al, be, bf, T, bg int32
	var E, bh, bi, bj, bk, bl, bm, am, bn, bo, F, U, bp, bq, br, bs int32
	var bt, bu, bv, bw, an, bx, by, ao, bz, bA, bB, bC, bD, bE, bF, ap int32
	var bG, bH, bI, aq, ar, bJ, f, bK, V, as, at, W, X, bL, bM, bN int32
	var au, G, n, H, bO, bP, av, aw, Y, I, bQ, bR, y, z, bS, ax int32
	var bT, bU, bV, Z, bW, J, bX, bY, bZ, b0, b1, b2, ay, b3, b4, K int32
	var aa, b5, b6, b7, b8, b9, ca, cb, cc, az, cd, ce, aA, cf, cg, ch int32
	var ci, cj, ck, cl, aB, cm, cn, co, aC, cp, o, cq, aD, aE, ab, cr int32
	var cs, ct, aF, p, A, cu, cv, cw, L, cx, cy, N, B, cz, cA, cB int32
	var O, cC, aG, cD, cE, C, cF, cG, aH, P, Q, ac, cH, cI, cJ, R int32
	var cK, aI, cL, cM, s, aJ, aK, cN, cO, aL, aM, aN, ad, cP, cQ, cR int32
	var aO, cS, g, h, i, j, k, l, cT, cU, cV, cW, cX, cY, t, cZ int32
	var c0, c1 int32
	u = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	d = l0
	c = l1
	ae = u
	af = u
	v = u
	ag = u
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	e = u
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	D = ae
	S = af
	r = ag
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	w = D
	x = S
o:
	bc = m.G1
	if w != 0 {
		goto p
	}
	ak = 1
q:
	if ak != 0 {
		goto r
	}
	E = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	f = E
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	W = x
	X = v
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	au = W
y:
	G = f
	n = au
	H = X
b:
	bO = m.G1
	if bO == 0 {
		goto z
	}
	Y = G
	I = H
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	y = Y
	z = I
C:
	bS = m.G1
	if z != 0 {
		goto D
	}
	ax = 1
E:
	if ax != 0 {
		goto F
	}
	J = z
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	o = J
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	ab = y
K:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aF = ab
M:
	p = aF
	A = o
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	L = n
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	N = L
	B = A
Q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	O = d
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	P = O
	Q = p
	ac = N
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	R = c
W:
	cK = m.G1
	if cK == 0 {
		goto X
	}
	aM = P
	aN = R
	ad = ac
Y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	aO = ad
ac:
	cS = m.G1
	if cS == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aU
	c = aZ
	ae = aV
	af = aW
	v = aX
	ag = aY
	goto i
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = l
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e = a6
	goto k
l:
	a8 = m.G0
	ah = a8 - 16
	m.G0 = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = 127
	aj = int32(uint32(a9)>>22) & ai
	D = base.B2i32(aj != ai)
	S = aj
	r = ah
	goto m
n:
	if D != 0 {
		G = D
		n = S
		H = v
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[32]))
	w = bb
	x = 0
	goto o
p:
	ak = bc
	goto q
r:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(e == al) != 0 {
		goto ae
	}
	T = w
af:
	bg = m.G1
	if bg == 0 {
		goto ag
	}
ah:
	E = T
	goto s
ae:
	m.StepsLeft = b - 1
	be = Fn9884(m, 16863147, 8)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		g = d
		h = c
		i = w
		j = x
		k = v
		l = 0
		goto a
	}
	T = be
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[32])) = T
	goto ah
t:
	bi = m.G1
	if bi == 2 {
		goto ai
	}
	F = d
	U = E
aj:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto ak
	}
	an = 0
al:
	if base.B2i32(bp == 0)|base.B2i32(an == 0) != 0 {
		goto am
	}
	ao = F
an:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bJ = m.G1
	if bJ == ar {
		g = d
		h = c
		i = E
		j = x
		k = v
		l = ar
		goto a
	}
	f = aq
	goto u
ai:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	bo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bn
	U = bo
	goto aj
ap:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = U
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aq = 0
	goto d
ak:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	an = bw
	goto al
am:
	m.StepsLeft = b - 1
	bx = Fn10580(m, F, U, 2)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ap
	}
	ao = bx
	goto an
ao:
	aq = ao
	goto d
v:
	V = base.B2i32(f == 2)
	if f == 2 {
		G = f
		n = x
		H = V
		goto b
	}
	as = 0
	at = base.B2i32(f&1 == as)
	if at != as {
		W = at
		X = V
		goto w
	}
	G = f
	n = f >> 1
	H = V
	goto b
x:
	m.StepsLeft = b - 1
	bM = Fn7346(m, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = d
		h = c
		i = f
		j = W
		k = X
		l = 2
		goto a
	}
	au = bM
	goto y
z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	av = 127
	aw = int32(uint32(bP)>>22) & av
	Y = aw
	I = base.B2i32(aw != av)
	goto A
B:
	if I != 0 {
		p = Y
		A = I
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
	y = 0
	z = bR
	goto C
D:
	ax = bS
	goto E
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	Z = z
ar:
	bW = m.G1
	if bW == 0 {
		goto as
	}
at:
	J = Z
	goto G
aq:
	m.StepsLeft = b - 1
	bU = Fn9884(m, 16863147, 8)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = d
		h = c
		i = y
		j = n
		k = z
		l = 3
		goto a
	}
	Z = bU
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[32])) = Z
	goto at
H:
	bY = m.G1
	if bY == 2 {
		goto au
	}
	K = c
	aa = J
av:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto aw
	}
	az = 0
ax:
	if base.B2i32(b5 == 0)|base.B2i32(az == 0) != 0 {
		goto ay
	}
	aA = K
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		g = d
		h = c
		i = y
		j = n
		k = J
		l = 4
		goto a
	}
	o = aC
	goto I
au:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	K = b3
	aa = b4
	goto av
aB:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = K
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	aC = 0
	goto e
aw:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto ax
ay:
	m.StepsLeft = b - 1
	cd = Fn10580(m, K, aa, 2)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aB
	}
	aA = cd
	goto az
aA:
	aC = aA
	goto e
J:
	if o == 2 {
		p = y
		A = o
		goto c
	}
	aD = 0
	aE = base.B2i32(o&1 == aD)
	if aE != aD {
		ab = aE
		goto K
	}
	p = o >> 1
	A = o
	goto c
L:
	m.StepsLeft = b - 1
	cs = Fn7346(m, o)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = d
		h = c
		i = ab
		j = n
		k = o
		l = 5
		goto a
	}
	aF = cs
	goto M
N:
	m.StepsLeft = b - 1
	cv = Fn4540(m, d, c, n, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = d
		h = c
		i = p
		j = n
		k = A
		l = 6
		goto a
	}
	L = cv
	goto O
P:
	if L != 0 {
		aO = L
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, _consts[31]))
	N = 0
	B = cy
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = d
		h = c
		i = p
		j = N
		k = B
		l = 7
		goto a
	}
	O = cA
	goto S
T:
	if O < 0 {
		C = N
		goto f
	}
	aG = O & 16777215
	cD = *(*int32)(unsafe.Add(a, _consts[33]))
	if cD <= aG {
		C = 0
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[34])))
	C = cE
f:
	cF = *(*int32)(unsafe.Add(a, _consts[35]))
	if cF != C {
		goto aC
	}
	aH = 16971649
aD:
	P = 0
	Q = aH
	ac = C
	goto U
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aH = cG
	goto aD
V:
	m.StepsLeft = b - 1
	cI = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = P
		h = c
		i = Q
		j = ac
		k = B
		l = 8
		goto a
	}
	R = cI
	goto W
X:
	if R < 0 {
		s = P
		goto g
	}
	aI = R & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[33]))
	if cL <= aI {
		s = 0
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[34])))
	s = cM
g:
	aJ = 16971649
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	cN = base.B2i32(aK == s)
	if aK == s {
		goto aE
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aL = cO
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	aM = s
	aN = aJ
	ad = cN
	goto Y
aE:
	aL = aJ
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16814928, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = aM
		h = aN
		i = Q
		j = ad
		k = B
		l = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.G0 = r + 16
	m.StepsLeft = b
	return aO
}
func Fn4565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, c, d, n int32
	var aH, aI, aJ, bG, bH, bI, bJ, bK, bL, bM, e, bN, bO, aK, ad, r int32
	var o, bP, H, bQ, aL, aM, bR, I, bS, aN, bT, f, aO, bU, ae, bV int32
	var bW, af, bX, bY, ag, J, ah, bZ, aP, b0, b1, aQ, s, p, b2, K int32
	var b3, b4, aR, b5, A, b6, b7, aS, v, ai, b8, b9, L, ca, N, cb int32
	var B, cc, cd, ce, cf, cg, O, ch, ci, cj, ck, P, aT, aU, aV, cl int32
	var cm, cn, co, cp, cq, cr, aW, cs, ct, aj, aX, aY, aZ, a0, a1, cu int32
	var Q, cv, a2, R, a3, S, cw, a4, cx, a5, a6, a7, a8, a9, cy, ak int32
	var al, cz, ba, am, cA, cB, cC, cD, cE, cF, cG, cH, T, cI, cJ, cK int32
	var cL, t, cM, C, cN, cO, an, cP, cQ, cR, cS, cT, ao, cU, cV, cW int32
	var U, ap, bb, cX, cY, cZ, c0, c1, c2, c3, bc, c4, c5, w, c6, bd int32
	var c7, c8, aq, c9, da, db, dc, dd, de, df, ar, dg, dh, di, be, dj int32
	var x, dk, dl, V, y, dm, bf, dn, do, dp, dq, dr, as, ds, dt, du int32
	var W, at, au, dv, dw, dx, dy, dz, dA, dB, dC, bg, dD, dE, bh, dF int32
	var dG, dH, dI, dJ, dK, dL, av, dM, dN, dO, bi, dP, aw, dQ, X, dR int32
	var ax, dS, bj, ay, az, bk, dT, D, dU, dV, Y, dW, dX, E, dY, dZ int32
	var d0, aA, d1, bl, Z, F, d2, d3, aa, d4, d5, d6, bm, aB, aC, aD int32
	var d7, d8, ab, bn, d9, bo, ea, eb, ec, ed, ee, ef, eg, aE, eh, ei int32
	var ej, ek, el, em, en, eo, bp, ep, eq, bq, er, es, et, eu, ev, ew int32
	var ex, br, ey, ez, eA, eB, eC, bs, eD, ac, eE, eF, aF, eG, eH, eI int32
	var eJ, eK, eL, q, eM, bt, eN, eO, aG, eP, bu, eQ, g, h, i, j int32
	var k, l, eR, eS, eT, eU, eV, eW, z, eX, eY, eZ int32
	_ = eH
	G = 0
	bv = m.G1
	if bv == 2 {
		goto o
	}
	c = l0
	d = l1
	n = l2
	aH = G
	aI = G
	aJ = G
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	e = G
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	ad = aH
	r = aI
	o = aJ
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	H = ad
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	J = H
	ah = r
x:
	bZ = m.G1
	aP = 0
	if base.B2i32(bZ == aP)|base.B2i32(e == aP) != 0 {
		goto y
	}
	aQ = J
z:
	s = aQ
	p = ah
b:
	b2 = m.G1
	if b2 != 0 {
		goto A
	}
	K = 0
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	A = p
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	aS = K
F:
	v = aS
	ai = A
e:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	L = ai
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	N = L
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
L:
	t = N
M:
	cM = m.G1
	if cM != 0 {
		goto N
	}
	C = base.B2i32(d != 2)
O:
	cN = m.G1
	if cN == 0 {
		goto P
	}
Q:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	x = C
S:
	dk = m.G1
	if dk == 0 {
		goto T
	}
	V = n
	y = v
U:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	aw = V
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	E = aw
Y:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	aA = x
aa:
	d1 = m.G1
	if d1 == 0 {
		aB = aA
		aC = E
		aD = y
		goto ab
	}
	bl = aA
	Z = E
	F = y
ac:
	d2 = m.G1
	if d2 == 0 {
		goto ad
	}
	aa = bl
ae:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	bm = aa
ag:
	aB = bm
	aC = Z
	aD = F
ab:
	d7 = m.G1
	d8 = m.G1
	if d8 != 0 {
		goto ah
	}
	ab = base.B2i32(c != 20109380)
ai:
	if ab != 0 {
		goto aj
	}
	bn = 1
ak:
	if bn != 0 {
		goto al
	}
am:
	eK = m.G1
	if eK == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
o:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bA
	d = bF
	n = bB
	aH = bC
	aI = bD
	aJ = bE
	goto p
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = l
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	m.StepsLeft = b
	return
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	e = bM
	goto r
s:
	bO = m.G0
	aK = bO - 16
	m.G0 = aK
	ad = 0
	r = base.B2i32(d == 2)
	o = aK
	goto t
u:
	if r != 0 {
		v = ad
		ai = r
		goto e
	}
	H = base.B2i32(d == 0)
	goto v
w:
	if H != 0 {
		s = H
		p = r
		goto b
	}
	aL = d & 3
	if aL != 0 {
		s = aL
		p = r
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = base.B2i32(aM&31 != 12)
	if aM&31 != 12 {
		s = bR
		p = r
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = base.B2i32(I&-2 != 19357584)
	if I&-2 != 19357584 {
		s = bS
		p = I
		goto b
	}
	aN = d + 20
	if I&1 == 0 {
		goto ap
	}
	f = aN
aq:
	aO = 0
	if f != 0 {
		goto ar
	}
	ae = aO
as:
	bV = *(*int32)(unsafe.Add(a, _consts[33]))
	if ae < bV {
		goto at
	}
	af = aO
au:
	bX = base.B2i32(af != f)
	if af != f {
		s = f
		p = bX
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ag = *(*int32)(unsafe.Add(a, uint32(bY&16777215<<4)+uint32(_consts[38])))
	if ag != 0 {
		s = f
		p = ag
		goto b
	}
	J = f
	ah = ag
	goto x
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = bT
	goto aq
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ae = bU & 16777215
	goto as
at:
	bW = *(*int32)(unsafe.Add(a, uint32(ae<<4)+uint32(_consts[34])))
	af = bW
	goto au
y:
	m.StepsLeft = b - 1
	b0 = Fn4503(m, J)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = c
		h = d
		i = n
		j = J
		k = ah
		l = 0
		goto a
	}
	aQ = b0
	goto z
A:
	K = s
	goto B
C:
	m.StepsLeft = b - 1
	b4 = Fn4508(m, d)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b5 = m.G1
	if b5 == aR {
		g = c
		h = d
		i = n
		j = K
		k = p
		l = aR
		goto a
	}
	A = b4
	goto D
E:
	if A == 0 {
		v = K
		ai = A
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A+68)))
	aS = b7 & 16777215
	goto F
G:
	b9 = *(*int32)(unsafe.Add(a, _consts[36]))
	L = b9
	goto H
I:
	if L != 0 {
		t = L
		goto M
	}
	N = o + 12
	goto J
K:
	B = 0
	cc = m.G1
	if cc == 2 {
		goto av
	}
	P = N
	aT = B
	aU = B
	aV = B
aw:
	cl = m.G1
	if cl == 2 {
		goto ax
	}
	aW = B
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	a2 = B
	R = aT
	a3 = aU
	S = aV
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	al = a3
aC:
	cz = m.G1
	ba = 0
	if base.B2i32(cz == ba)|base.B2i32(aW == ba) != 0 {
		goto aD
	}
f:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
g:
	cL = m.G1
	if cL == 1 {
		g = c
		h = d
		i = n
		j = v
		k = N
		l = 2
		goto a
	}
	goto L
av:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = ch
	aT = ck
	aU = ci
	aV = cj
	goto aw
aF:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = am
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto g
ax:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aW = cr
	goto ay
az:
	ct = m.G0
	aj = ct - 16
	m.G0 = aj
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	aY = *(*int32)(unsafe.Add(a, _consts[36]))
	if aY != 0 {
		Q = aY
		goto h
	}
	m.StepsLeft = b - 1
	aZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	if a1 == a0 {
		Q = a0
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	Q = cu
h:
	cv = *(*int32)(unsafe.Add(a, uint32(aX+44)))
	a2 = base.B2i32(Q != cv)
	R = aj
	a3 = Q
	S = aX
	goto aA
aB:
	if a2 == 0 {
		goto aG
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a6 != 0 {
		ak = a6
		goto i
	}
	m.StepsLeft = b - 1
	a7 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a7
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	if a9 == a8 {
		ak = a8
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	ak = cy
i:
	al = ak
	goto aC
aG:
	a4 = S + 48
	cx = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cx + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(P))) = a5
	goto f
aD:
	am = 0
	m.StepsLeft = b - 1
	Fn11375(m, al, S, am, am, P)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aF
	}
	goto f
aE:
	m.G0 = R + 16
	goto g
N:
	C = d
	goto O
P:
	if C != 0 {
		bl = C
		Z = n
		F = v
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967295
	goto Q
R:
	an = 0
	cP = m.G1
	if cP == 2 {
		goto aH
	}
	U = n
	ap = an
	bb = an
aI:
	cX = m.G1
	if cX == 2 {
		goto aJ
	}
	bc = an
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	w = bb
aM:
	c6 = m.G1
	bd = 0
	if base.B2i32(c6 == bd)|base.B2i32(bc == bd) != 0 {
		goto aN
	}
	aq = ap
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		g = c
		h = C
		i = n
		j = v
		k = t
		l = 3
		goto a
	}
	x = be
	goto S
aH:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	U = cU
	ap = cW
	bb = cV
	goto aI
aQ:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = U
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ap
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	be = 0
	goto j
aJ:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bc = c3
	goto aK
aL:
	m.StepsLeft = b - 1
	c5 = Fn12614(m, U)
	a = m.M
	b = m.StepsLeft
	w = c5 + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	c7 = Fn5715(m, w)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aQ
	}
	aq = c7
	goto aO
aP:
	if w == 0 {
		goto k
	}
	if w == 0 {
		goto k
	}
	base.MemoryCopy(m, aq, U, w)
k:
	be = aq
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	dl = *(*int32)(unsafe.Add(a, _consts[37]))
	V = dl
	y = o + 8
	goto U
V:
	bf = 0
	dn = m.G1
	if dn == 2 {
		goto aR
	}
	W = V
	at = y
	au = bf
aS:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aT
	}
	bg = bf
aU:
	if base.B2i32(dv == 0)|base.B2i32(bg == 0) != 0 {
		goto aV
	}
	bh = W
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dP = m.G1
	if dP == 1 {
		g = c
		h = x
		i = V
		j = y
		k = t
		l = 4
		goto a
	}
	aw = bi
	goto W
aR:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	du = *(*int32)(unsafe.Add(a, uint32(as)+8))
	W = ds
	at = dt
	au = du
	goto aS
aY:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bi = 0
	goto l
aT:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bg = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dD = Fn9336(m, W, at, au)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aY
	}
	bh = dD
	goto aW
aX:
	bi = bh
	goto l
X:
	if aw != 0 {
		goto aZ
	}
a0:
	dX = *(*int32)(unsafe.Add(a, _consts[37]))
	E = dX
	goto Y
aZ:
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dR = m.G0
	ax = dR - 16
	m.G0 = ax
	if X == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, _consts[22]))
	if dS != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn12630(m, X)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ax + 16
	goto a0
a1:
	bj = *(*int32)(unsafe.Add(a, _consts[36]))
	if bj == 0 {
		goto a2
	}
	D = bj
a3:
	if D == 0 {
		Y = D
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, _consts[39]))
	if dU != 0 {
		Y = D
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dV, X)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	dW = Fn5522(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dW, X)
	a = m.M
	b = m.StepsLeft
	goto d
a2:
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	az = 0
	if ay == az {
		Y = az
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bk == 0 {
		Y = az
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	D = dT
	goto a3
Z:
	m.StepsLeft = b - 1
	dZ = Fn9325(m, E, x, 2147483647)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = c
		h = x
		i = E
		j = y
		k = t
		l = 5
		goto a
	}
	aA = dZ
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[37]))
	aa = d3
	goto ae
af:
	m.StepsLeft = b - 1
	d5 = Fn9332(m, aa, Z, F, 2124)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = aa
		i = Z
		j = F
		k = t
		l = 6
		goto a
	}
	bm = d5
	goto ag
ah:
	ab = c
	goto ai
aj:
	bn = d7
	goto ak
al:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 7) != 0 {
		goto a4
	}
	ac = aB
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	aF = ab
a7:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 8) != 0 {
		goto a8
	}
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
bb:
	goto am
a4:
	bo = 0
	ea = m.G1
	if ea == 2 {
		goto bc
	}
	aE = bo
bd:
	eh = m.G1
	ei = m.G1
	if ei == 2 {
		goto be
	}
	bp = bo
bf:
	if base.B2i32(eh == 0)|base.B2i32(bp == 0) != 0 {
		goto bg
	}
	bq = aE
bh:
	er = m.G1
	if er == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eD = m.G1
	if eD == 1 {
		g = ab
		h = aB
		i = aC
		j = aD
		k = t
		l = 7
		goto a
	}
	ac = bs
	goto a5
bc:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aE = eg
	goto bd
bj:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + br
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = aE
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + br
	bs = 0
	goto m
be:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bp = eo
	goto bf
bg:
	m.StepsLeft = b - 1
	ep = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bj
	}
	bq = ep
	goto bh
bi:
	m.StepsLeft = b - 1
	es = Fn4500(m, bq)
	a = m.M
	b = m.StepsLeft
	bs = es
	goto m
a6:
	eF = *(*int32)(unsafe.Add(a, _consts[37]))
	aF = eF
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn9332(m, aF, 16848975, ac, 2124)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = aF
		h = ac
		i = aC
		j = aD
		k = t
		l = 8
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[40])) = ac
	goto bb
an:
	eL = *(*int32)(unsafe.Add(a, _consts[36]))
	if eL == 0 {
		goto bk
	}
bl:
	m.G0 = o + 16
	goto ao
bk:
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	eM = *(*int32)(unsafe.Add(a, uint32(q+184)))
	bt = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if eM != bt {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q+188)))
	eO = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if eN != eO {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9990(m, q, bt)
	a = m.M
	b = m.StepsLeft
n:
	aG = q + 48
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	bu = eP - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bu
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eQ == 0 {
		goto bm
	}
bn:
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto bn
}
func Fn4905(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, df, dg, dh, di, dj, x, dk, dl, dm, dn, do, dp, aP, ae, bD int32
	var bE, bF, c, dq, dr, ds, dt, du, dv, dw, d, dx, dy, bG, bH, y int32
	var n, af, dz, dA, J, z, dB, bI, dC, dD, dE, dF, dG, bJ, dH, dI int32
	var ag, aQ, dJ, dK, dL, dM, dN, dO, dP, dQ, bK, dR, dS, bL, dT, dU int32
	var dV, dW, dX, dY, dZ, bM, d0, d1, d2, bN, d3, s, d4, d5, d6, d7 int32
	var d8, d9, bO, ea, eb, ah, aR, ec, ed, ee, ef, eg, eh, ei, ej, bP int32
	var ek, el, bQ, em, en, eo, ep, eq, er, es, bR, et, eu, ev, bS, bT int32
	var ew, K, ex, ey, t, bU, ez, bV, eA, eB, eC, eD, eE, bW, eF, eG int32
	var L, bX, eH, eI, eJ, eK, eL, eM, eN, bY, eO, eP, aS, eQ, bZ, eR int32
	var eS, b0, eT, eU, eV, eW, eX, eY, eZ, b1, e0, e1, e2, b2, e3, b3 int32
	var ai, e4, e5, aj, e6, b4, e7, e8, e9, fa, fb, aT, fc, fd, fe, aU int32
	var aV, b5, ff, fg, fh, fi, fj, fk, fl, aW, fm, fn, N, fo, ak, al int32
	var fp, b6, fq, fr, b7, fs, am, ft, aX, fu, fv, b8, fw, b9, ca, fx int32
	var fy, fz, fA, fB, fC, aY, fD, fE, fF, cb, fG, u, fH, fI, an, fJ int32
	var fK, fL, fM, fN, fO, aZ, fP, fQ, fR, ao, a0, ap, fS, fT, fU, fV int32
	var fW, fX, fY, a1, fZ, cc, f0, f1, f2, cd, f3, f4, ce, f5, f6, f7 int32
	var f8, f9, ga, a2, gb, gc, gd, cf, ge, cg, gf, gg, aq, gh, gi, gj int32
	var gk, gl, gm, a3, gn, gp, gq, ar, a4, as, gr, gs, gt, gu, gv, gw int32
	var gx, a5, gy, ch, gz, gA, gB, ci, gC, gD, cj, gE, gF, gG, gH, gI int32
	var gJ, a6, gK, gL, gM, ck, gN, a7, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var a8, gW, gX, gY, gZ, g0, g1, g2, g3, cl, g4, g5, g6, g7, g8, g9 int32
	var ha, cm, hb, hc, hd, he, hf, hg, hh, p, e, cn, q, hi, hj, hk int32
	var hl, co, O, P, hm, cp, hn, at, ho, hp, hq, hr, hs, a9, ht, hu int32
	var hv, r, Q, cq, hw, hx, hy, hz, hA, hB, hC, au, hD, A, hE, hF int32
	var cr, cs, R, S, ct, hG, ba, cu, hH, cv, hI, hJ, hK, cw, hL, av int32
	var hM, cx, cy, T, U, hN, cz, hO, hP, cA, cB, cC, hQ, hR, bb, hS int32
	var hT, hU, bc, bd, be, bf, hV, hW, hX, hY, hZ, h0, bg, h1, h2, h3 int32
	var cD, h4, aw, h5, cE, cF, h6, h7, h8, bh, ax, B, h9, bi, bj, ia int32
	var ib, bk, ic, ay, id, az, ie, ig, ih, ii, ij, V, ik, il, im, in int32
	var io, C, bl, cG, cH, cI, ip, iq, ir, is, it, iu, iv, W, iw, ix int32
	var bm, iy, cJ, cK, iz, iA, cL, iB, aA, bn, bo, iC, cM, cN, iD, iE int32
	var v, iF, cO, iG, iH, iI, iJ, bp, iK, iL, iM, cP, iN, aB, aC, aD int32
	var iO, iP, iQ, iR, iS, iT, X, iU, iV, iW, cQ, iX, w, iY, aE, iZ int32
	var bq, br, i0, i1, bs, i2, cR, cS, cT, cU, cV, i3, cW, cX, i4, aF int32
	var aG, aH, i5, aI, i6, i7, i8, i9, ja, Y, jb, jc, jd, je, jf, o int32
	var bt, bu, Z, cY, jg, jh, ji, jj, jk, jl, jm, aa, jn, D, jo, jp int32
	var cZ, c0, c1, E, F, jq, bv, c2, jr, c3, js, jt, ju, c4, jv, aJ int32
	var aK, jw, jx, c5, jy, bw, jz, G, ab, ac, jA, jB, jC, c6, c7, c8 int32
	var jD, jE, bx, jF, jG, jH, aL, aM, aN, aO, jI, jJ, jK, jL, jM, jN int32
	var ad, jO, jP, jQ, c9, jR, by, jS, da, bz, bA, jT, db, bB, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, bC, j2, j3, j4, j5, j6, j7, j8, j9, dc int32
	var ka, kb, kc, kd, ke, kf, kg, dd, kh, ki, kj, kk, kl, km, kn, de int32
	var ko, f, g, h, i, j, k, l, kp, kq, kr, ks, kt, ku, H, kv int32
	var kw, kx int32
	_, _ = f2, gB
	I = 0
	df = m.G1
	if df == 2 {
		goto u
	}
	aP = l0
	ae = l1
	bD = I
	bE = I
	bF = I
	c = I
v:
	dq = m.G1
	if dq == 2 {
		goto w
	}
	d = I
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	y = bD
	n = bE
	af = bF
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	J = aP
	z = ae
B:
	dB = m.G1
	bI = 0
	if base.B2i32(dB == bI)|base.B2i32(d == bI) != 0 {
		goto C
	}
	s = af
D:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	K = J
F:
	ex = m.G1
	ey = m.G1
	if ey != 0 {
		goto G
	}
	t = base.B2i32(K == 2)
H:
	if t != 0 {
		goto I
	}
	bU = 1
J:
	if bU != 0 {
		goto K
	}
	ai = z
L:
	e4 = m.G1
	if e4 == 0 {
		goto M
	}
	aj = K
N:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	u = ai
P:
	fH = m.G1
	if fH == 0 {
		goto Q
	}
	an = aj
R:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	cg = an
T:
	gf = m.G1
	if gf == 0 {
		goto U
	}
	aq = cg
V:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	a7 = aq
X:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
Z:
	hh = m.G1
	if hh == 0 {
		goto aa
	}
	p = a7
	e = u
	cn = t
	q = s
ab:
	hi = m.G1
	if hi == 0 {
		goto ac
	}
	O = cn
	P = n
ad:
	hm = m.G1
	if O != 0 {
		goto ae
	}
	cp = 1
af:
	if cp != 0 {
		goto ag
	}
	cF = P
ah:
	h6 = m.G1
	if h6 == 0 {
		goto ai
	}
	ax = O
	B = cF
aj:
	h9 = m.G1
	if h9 == 0 {
		goto ak
	}
	bj = ax
al:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	bk = bj
g:
	ic = m.G1
	if ic != 0 {
		goto ao
	}
	ay = e + 12
ap:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
	w = B
ar:
	iY = m.G1
	if iY == 0 {
		goto as
	}
	aE = ay
at:
	iZ = m.G1
	if iZ == 0 {
		goto au
	}
	br = aE
av:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
ax:
	bs = br
h:
	i2 = m.G1
	if i2 == 0 {
		goto ay
	}
	cS = p
az:
	cT = cS
	cU = bs
	cV = w
aA:
	i3 = m.G1
	if i3 == 0 {
		goto aB
	}
	aF = cT
	aG = cU
	aH = cV
aC:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 11) != 0 {
		goto aD
	}
	by = aF
aE:
	jS = m.G1
	if jS == 0 {
		goto aF
	}
	bz = aG
	bA = c
aG:
	jT = m.G1
	if jT == 0 {
		goto aH
	}
	bB = by
aI:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 12) != 0 {
		goto aJ
	}
aK:
	kn = m.G1
	if kn == 0 {
		goto aL
	}
	de = bB
aM:
	ko = m.G1
	if ko == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 24
	dj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	do = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aP = dk
	ae = dp
	bD = dl
	bE = dm
	bF = dn
	c = do
	goto v
a:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = l
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 24
	m.StepsLeft = b
	return 0
w:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	d = dw
	goto x
y:
	dy = m.G0
	bG = dy - 16
	m.G0 = bG
	bH = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	y = base.B2i32(bH == 0)
	n = bH
	af = bG
	goto z
A:
	if y != 0 {
		p = aP
		e = ae
		cn = y
		q = af
		goto ab
	}
	dA = *(*int32)(unsafe.Add(a, _consts[41]))
	J = dA
	z = 2
	goto B
C:
	dC = m.G1
	if dC == 2 {
		goto aO
	}
	ag = n
	aQ = J
aP:
	dJ = m.G1
	dK = m.G1
	if dK == 2 {
		goto aQ
	}
	bK = 0
aR:
	if base.B2i32(dJ == 0)|base.B2i32(bK == 0) != 0 {
		goto aS
	}
	bL = ag
aT:
	dT = m.G1
	if dT == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		f = J
		g = z
		h = y
		i = n
		j = af
		k = c
		l = 0
		goto a
	}
	s = bN
	goto D
aO:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dI = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ag = dH
	aQ = dI
	goto aP
aV:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ag
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aQ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	bN = 0
	goto i
aQ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bK = dQ
	goto aR
aS:
	m.StepsLeft = b - 1
	dR = Fn10580(m, ag, aQ, 2)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aV
	}
	bL = dR
	goto aT
aU:
	bN = bL
	goto i
E:
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	ah = n
	aR = 3601
aX:
	ec = m.G1
	ed = m.G1
	if ed == 2 {
		goto aY
	}
	bP = 0
aZ:
	if base.B2i32(ec == 0)|base.B2i32(bP == 0) != 0 {
		goto a0
	}
	bQ = ah
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bT = 1
	ew = m.G1
	if ew == bT {
		f = J
		g = z
		h = y
		i = n
		j = s
		k = c
		l = bT
		goto a
	}
	K = bS
	goto F
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bO)))
	eb = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ah = ea
	aR = eb
	goto aX
a3:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ah
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aR
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	bS = 0
	goto j
aY:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bP = ej
	goto aZ
a0:
	m.StepsLeft = b - 1
	ek = Fn10580(m, ah, aR, 2)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a3
	}
	bQ = ek
	goto a1
a2:
	bS = bQ
	goto j
G:
	t = y
	goto H
I:
	bU = ex
	goto J
K:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 2) != 0 {
		goto a4
	}
	b3 = z
a5:
	ai = b3
	goto L
a4:
	bV = 0
	eA = m.G1
	if eA == 2 {
		goto a6
	}
	L = K
	bX = bV
a7:
	eH = m.G1
	if eH == 2 {
		goto a8
	}
	bY = bV
a9:
	eO = m.G1
	if eO == 0 {
		goto ba
	}
	aS = bX
bb:
	eQ = m.G1
	bZ = 0
	if base.B2i32(eQ == bZ)|base.B2i32(bY == bZ) != 0 {
		goto bc
	}
	b0 = L
bd:
	eT = m.G1
	if eT == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e3 = m.G1
	if e3 == 1 {
		f = K
		g = z
		h = t
		i = n
		j = s
		k = c
		l = 2
		goto a
	}
	b3 = b2
	goto a5
a6:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bW)))
	eG = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	L = eF
	bX = eG
	goto a7
bf:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = L
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aS
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 8
	b2 = 0
	goto k
a8:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bY = eN
	goto a9
ba:
	m.StepsLeft = b - 1
	eP = Fn7518(m, L)
	a = m.M
	b = m.StepsLeft
	aS = eP
	goto bb
bc:
	m.StepsLeft = b - 1
	eR = Fn9449(m, aS, L)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bf
	}
	b0 = eR
	goto bd
be:
	b2 = b0
	goto k
M:
	e5 = *(*int32)(unsafe.Add(a, _consts[42]))
	aj = e5
	goto N
O:
	b4 = 0
	e7 = m.G1
	if e7 == 2 {
		goto bg
	}
	aU = aj
	aV = ai
	b5 = b4
bh:
	ff = m.G1
	if ff == 2 {
		goto bi
	}
	aW = b4
bj:
	fm = m.G1
	if fm == 0 {
		goto bk
	}
	ak = aV
	al = b5
bl:
	fp = m.G1
	b6 = 0
	if base.B2i32(fp == b6)|base.B2i32(aW == b6) != 0 {
		goto bm
	}
	b7 = ak
bn:
	fs = m.G1
	if fs != 0 {
		goto bo
	}
	am = al + 8
bp:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aW == 1) != 0 {
		goto bq
	}
	b8 = am
br:
	fw = m.G1
	if fw == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fG = m.G1
	if fG == 1 {
		f = aj
		g = ai
		h = t
		i = n
		j = s
		k = c
		l = 3
		goto a
	}
	u = cb
	goto P
bg:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	fd = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = fc
	aV = fe
	b5 = fd
	goto bh
m:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = ca
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aU
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = al
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	cb = 0
	goto l
bi:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aW = fl
	goto bj
bk:
	fn = m.G0
	N = fn - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aV
	m.StepsLeft = b - 1
	fo = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fo
	ak = N + 8
	al = N
	goto bl
bm:
	m.StepsLeft = b - 1
	fq = Fn9506(m, ak)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		b9 = ak
		ca = 0
		goto m
	}
	b7 = fq
	goto bn
bo:
	am = b7
	goto bp
bq:
	aX = 1
	m.StepsLeft = b - 1
	fu = Fn7552(m, aX, am, aU)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == aX {
		b9 = am
		ca = aX
		goto m
	}
	b8 = fu
	goto br
bs:
	m.G0 = al + 16
	cb = b8
	goto l
Q:
	fI = *(*int32)(unsafe.Add(a, _consts[43]))
	an = fI
	goto R
S:
	fK = m.G1
	if fK == 2 {
		goto bt
	}
	ao = u
	a0 = an
	ap = n
bu:
	fS = m.G1
	if fS == 2 {
		goto bv
	}
	a1 = 0
bw:
	fZ = m.G1
	cc = 0
	if base.B2i32(fZ == cc)|base.B2i32(a1 == cc) != 0 {
		goto bx
	}
by:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(a1 == 1) != 0 {
		goto bz
	}
bA:
	f4 = m.G1
	if f4 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ge = m.G1
	if ge == 1 {
		f = an
		g = u
		h = t
		i = n
		j = s
		k = c
		l = 4
		goto a
	}
	cg = cf
	goto T
bt:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 12
	fO = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ao = fP
	a0 = fQ
	ap = fR
	goto bu
o:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = ce
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ap
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 12
	cf = 0
	goto n
bv:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	a1 = fY
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn10596(m, ao)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		ce = 0
		goto o
	}
	goto by
bz:
	m.StepsLeft = b - 1
	f2 = Fn10600(m, ao, a0, ap)
	a = m.M
	b = m.StepsLeft
	cd = 1
	f3 = m.G1
	if f3 == cd {
		ce = cd
		goto o
	}
	goto bA
bB:
	cf = ap
	goto n
U:
	gg = *(*int32)(unsafe.Add(a, _consts[41]))
	aq = gg
	goto V
W:
	gi = m.G1
	if gi == 2 {
		goto bC
	}
	ar = u
	a4 = aq
	as = s
bD:
	gr = m.G1
	if gr == 2 {
		goto bE
	}
	a5 = 0
bF:
	gy = m.G1
	ch = 0
	if base.B2i32(gy == ch)|base.B2i32(a5 == ch) != 0 {
		goto bG
	}
bH:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(a5 == 1) != 0 {
		goto bI
	}
bJ:
	gD = m.G1
	if gD == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gN = m.G1
	if gN == 1 {
		f = aq
		g = u
		h = t
		i = n
		j = s
		k = c
		l = 5
		goto a
	}
	a7 = ck
	goto X
bC:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 12
	gm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(a3)))
	gp = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ar = gn
	a4 = gp
	as = gq
	goto bD
q:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cj
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ar
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = as
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 12
	ck = 0
	goto p
bE:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	a5 = gx
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn10596(m, ar)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		cj = 0
		goto q
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	gB = Fn10600(m, ar, a4, as)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gC = m.G1
	if gC == ci {
		cj = ci
		goto q
	}
	goto bJ
bK:
	ck = as
	goto p
Y:
	gP = m.G1
	if gP == 2 {
		goto bL
	}
	a8 = u
bM:
	gW = m.G1
	gX = m.G1
	if gX == 2 {
		goto bN
	}
	cl = 0
bO:
	if base.B2i32(gW == 0)|base.B2i32(cl == 0) != 0 {
		goto bP
	}
bQ:
	g5 = m.G1
	if g5 == 0 {
		goto bR
	}
bS:
	hg = m.G1
	if hg == 1 {
		f = a7
		g = u
		h = t
		i = n
		j = s
		k = c
		l = 6
		goto a
	}
	goto Z
bL:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	a8 = gV
	goto bM
bT:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + cm
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = a8
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + cm
	goto bS
bN:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cl = g3
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5174(m, a8, 6, 10)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	hj = Fn11029(m)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(hj+24)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk+12)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = hl
	co = *(*int32)(unsafe.Add(a, uint32(e+12)))
	O = base.B2i32(co == 0)
	P = co
	goto ad
ae:
	cp = hm
	goto af
ag:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 7) != 0 {
		goto bU
	}
	aw = P
bV:
	h5 = m.G1
	if aw != 0 {
		goto bW
	}
	cE = 1
bX:
	if cE == 0 {
		cT = p
		cU = O
		cV = aw
		goto aA
	}
	cF = aw
	goto ah
bU:
	at = 0
	ho = m.G1
	if ho == 2 {
		goto bY
	}
	r = P
	Q = at
	cq = at
bZ:
	hw = m.G1
	if hw == 2 {
		goto b0
	}
	au = at
b1:
	hD = m.G1
	if hD != 0 {
		goto b2
	}
	A = base.B2i32(r == 0)
b3:
	hE = m.G1
	if hE == 0 {
		goto b4
	}
	R = Q
	S = A
	ct = at
b5:
	hG = m.G1
	if hG == 0 {
		goto b6
	}
b7:
	hH = m.G1
	cv = 0
	if base.B2i32(hH == cv)|base.B2i32(au == cv) != 0 {
		goto b8
	}
b9:
	hJ = m.G1
	if hJ == 0 {
		goto ca
	}
cb:
	hK = m.G1
	if hK == 0 {
		goto cc
	}
	T = R
	U = S
d:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(au == 1) != 0 {
		goto cd
	}
ce:
	hP = m.G1
	if hP == 0 {
		goto cf
	}
	cA = r
	cB = T
	cC = U
cg:
	hQ = m.G1
	if hQ == 0 {
		goto ch
	}
	bb = cA
ci:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(au == 2) != 0 {
		goto cj
	}
ck:
	hU = m.G1
	if hU == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h4 = m.G1
	if h4 == 1 {
		f = p
		g = e
		h = O
		i = P
		j = q
		k = c
		l = 7
		goto a
	}
	aw = cD
	goto bV
bY:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 12
	hs = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(a9)))
	hu = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	r = ht
	Q = hv
	cq = hu
	goto bZ
e:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bf
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bc
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bd
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 12
	cD = 0
	goto r
b0:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	au = hC
	goto b1
b2:
	A = cq
	goto b3
b4:
	if A != 0 {
		T = Q
		U = A
		goto d
	}
	if r&3 != 0 {
		T = Q
		U = A
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(r)))
	if hF&31 != 12 {
		T = Q
		U = A
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(r+16)))
	cs = cr & -2
	R = cr
	S = cs
	ct = cs
	goto b5
b6:
	ba = ct
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == 19357652 {
		goto cb
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ba+52)))
	if cu != 0 {
		ba = cu
		goto cm
	}
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5019(m, S, 19357652)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		bc = r
		bd = R
		be = S
		bf = 0
		goto e
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	cw = r + 20
	if R&1 == 0 {
		goto cn
	}
	av = cw
co:
	if av == 0 {
		cA = av
		cB = R
		cC = S
		goto cg
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[44]))))
	cx = 3
	if hM&cx != cx {
		goto cp
	}
	cy = 0
cq:
	cD = cy
	goto r
cn:
	hL = *(*int32)(unsafe.Add(a, uint32(cw)))
	av = hL
	goto co
cp:
	cy = 6
	goto cq
cd:
	m.StepsLeft = b - 1
	Fn5020(m, r, 16831487)
	a = m.M
	b = m.StepsLeft
	cz = 1
	hO = m.G1
	if hO == cz {
		bc = r
		bd = T
		be = U
		bf = cz
		goto e
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	hR = *(*int32)(unsafe.Add(a, _consts[45]))
	bb = hR
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4979(m, bb, 16831396, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		bc = bb
		bd = cB
		be = cC
		bf = 2
		goto e
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	cE = h5
	goto bX
ai:
	m.StepsLeft = b - 1
	h7 = Fn11029(m)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(h8+12)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bh
	ax = base.B2i32(bh == 0)
	B = bh
	goto aj
ak:
	if ax != 0 {
		bk = ax
		goto g
	}
	bi = B & 3
	if bi != 0 {
		bk = bi
		goto g
	}
	bj = bi
	goto al
am:
	m.StepsLeft = b - 1
	Fn5546(m, p, B)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		f = p
		g = e
		h = bj
		i = B
		j = q
		k = c
		l = 8
		goto a
	}
	goto an
ao:
	ay = bk
	goto ap
aq:
	az = 0
	ie = m.G1
	if ie == 2 {
		goto cr
	}
	C = 2409
	bl = p
	cG = az
	cH = az
	cI = az
cs:
	ip = m.G1
	if ip == 2 {
		goto ct
	}
	W = az
cu:
	iw = m.G1
	if iw == 0 {
		goto cv
	}
	aA = cG
	bn = cH
	bo = cI
cw:
	iC = m.G1
	cM = 0
	if base.B2i32(iC == cM)|base.B2i32(W == cM) != 0 {
		goto cx
	}
	v = aA
cy:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(W == 1) != 0 {
		goto cz
	}
cA:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(W == 2) != 0 {
		goto cB
	}
	bp = C
cC:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(W == 3) != 0 {
		goto cD
	}
	cP = v
cE:
	iN = m.G1
	if iN == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iX = m.G1
	if iX == 1 {
		f = p
		g = e
		h = ay
		i = B
		j = q
		k = c
		l = 9
		goto a
	}
	w = cQ
	goto ar
cr:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 20
	ij = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(V)))
	il = *(*int32)(unsafe.Add(a, uint32(V)+8))
	im = *(*int32)(unsafe.Add(a, uint32(V)+12))
	in = *(*int32)(unsafe.Add(a, uint32(V)+16))
	io = *(*int32)(unsafe.Add(a, uint32(V)+4))
	C = ik
	bl = io
	cG = il
	cH = im
	cI = in
	goto cs
b:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = aD
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bo
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 20
	cQ = 0
	goto s
ct:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	W = iv
	goto cu
cv:
	ix = m.G0
	bm = ix - 16
	m.G0 = bm
	iy = *(*int32)(unsafe.Add(a, _consts[46]))
	cJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if cJ != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	cK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cK
	iz = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+12)))
	cL = iA
cH:
	iB = *(*int32)(unsafe.Add(a, uint32(cL+328)))
	aA = iB
	bn = bm
	bo = iy
	goto cw
cG:
	cL = cJ
	goto cH
cx:
	cN = 0
	m.StepsLeft = b - 1
	iD = Fn5551(m, aA, bo, cN, 19357652)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		aB = C
		aC = aA
		aD = cN
		goto b
	}
	v = iD
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5557(m, v)
	a = m.M
	b = m.StepsLeft
	cO = 1
	iG = m.G1
	if iG == cO {
		aB = C
		aC = v
		aD = cO
		goto b
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	iI = Fn8039(m, C, bl)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		aB = C
		aC = v
		aD = 2
		goto b
	}
	bp = iI
	goto cC
cD:
	m.StepsLeft = b - 1
	iL = Fn4756(m, v, bp, 0, 6)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		aB = bp
		aC = v
		aD = 3
		goto b
	}
	cP = iL
	goto cE
cF:
	m.G0 = bn + 16
	cQ = cP
	goto s
as:
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	aE = base.B2i32(w == 0)
	goto at
au:
	if aE != 0 {
		bs = aE
		goto h
	}
	bq = w & 3
	if bq != 0 {
		bs = bq
		goto h
	}
	br = bq
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5546(m, p, w)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		f = p
		g = e
		h = br
		i = w
		j = q
		k = c
		l = 10
		goto a
	}
	goto ax
ay:
	cR = e + 20
	*(*int32)(unsafe.Add(a, uint32(cR))) = 10
	cS = cR
	goto az
aB:
	cW = 12
	cX = e + cW
	i4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	aF = i4
	aG = q + cW
	aH = cX
	goto aC
aD:
	aI = 0
	i6 = m.G1
	if i6 == 2 {
		goto cI
	}
	o = aF
	bt = 1
	bu = aG
	Z = aI
	cY = aI
cJ:
	jg = m.G1
	if jg == 2 {
		goto cK
	}
	aa = aI
cL:
	jn = m.G1
	if jn != 0 {
		goto cM
	}
	D = base.B2i32(o == 0)
cN:
	jo = m.G1
	if jo == 0 {
		goto cO
	}
	c1 = aI
	E = Z
	F = D
cP:
	jq = m.G1
	if jq == 0 {
		goto cQ
	}
cR:
	jr = m.G1
	c3 = 0
	if base.B2i32(jr == c3)|base.B2i32(aa == c3) != 0 {
		goto cS
	}
cT:
	jt = m.G1
	if jt == 0 {
		goto cU
	}
cV:
	ju = m.G1
	if ju == 0 {
		goto cW
	}
	aK = o
cX:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(aa == 1) != 0 {
		goto cY
	}
	bw = aK
cZ:
	jz = m.G1
	if jz == 0 {
		goto c0
	}
	G = bw
	ab = E
	ac = F
f:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(aa == 2) != 0 {
		goto c1
	}
c2:
	jC = m.G1
	if jC == 0 {
		goto c3
	}
	c6 = G
	c7 = ab
	c8 = ac
c4:
	jD = m.G1
	if jD == 0 {
		goto c5
	}
	bx = c6
c6:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(aa == 3) != 0 {
		goto c7
	}
c8:
	jH = m.G1
	if jH == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jR = m.G1
	if jR == 1 {
		f = aF
		g = e
		h = aG
		i = aH
		j = q
		k = c
		l = 11
		goto a
	}
	by = c9
	goto aE
cI:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 20
	ja = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(Y)))
	jc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	je = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	o = jb
	bt = jc
	bu = jd
	Z = jf
	cY = je
	goto cJ
c:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = aO
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aM
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 20
	c9 = 0
	goto t
cK:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	aa = jm
	goto cL
cM:
	D = cY
	goto cN
cO:
	if D != 0 {
		G = o
		ab = Z
		ac = D
		goto f
	}
	if o&3 != 0 {
		G = o
		ab = Z
		ac = D
		goto f
	}
	jp = *(*int32)(unsafe.Add(a, uint32(o)))
	if jp&31 != 12 {
		G = o
		ab = Z
		ac = D
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o+16)))
	c0 = cZ & -2
	c1 = c0
	E = cZ
	F = c0
	goto cP
cQ:
	bv = c1
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 19357652 {
		goto cV
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bv+52)))
	if c2 != 0 {
		bv = c2
		goto da
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5019(m, F, 19357652)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		aL = o
		aM = E
		aN = F
		aO = 0
		goto c
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	c4 = o + 20
	if E&1 == 0 {
		goto db
	}
	aJ = c4
dc:
	if aJ == 0 {
		c6 = aJ
		c7 = E
		c8 = F
		goto c4
	}
	aK = aJ
	goto cX
db:
	jv = *(*int32)(unsafe.Add(a, uint32(c4)))
	aJ = jv
	goto dc
cY:
	m.StepsLeft = b - 1
	jx = Fn4777(m, aK, bt, bu, 0)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	jy = m.G1
	if jy == c5 {
		aL = aK
		aM = E
		aN = F
		aO = c5
		goto c
	}
	bw = jx
	goto cZ
c0:
	c9 = bw
	goto t
c1:
	m.StepsLeft = b - 1
	Fn5020(m, G, 16831487)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		aL = G
		aM = ab
		aN = ac
		aO = 2
		goto c
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	jE = *(*int32)(unsafe.Add(a, _consts[45]))
	bx = jE
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn4979(m, bx, 16831396, 0)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		aL = bx
		aM = c7
		aN = c8
		aO = 3
		goto c
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	da = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bz = da
	bA = base.B2i32(da == 0)
	goto aG
aH:
	if bA != 0 {
		de = by
		goto aM
	}
	db = e + 20
	*(*int64)(unsafe.Add(a, uint32(db))) = 42949672970
	*(*int64)(unsafe.Add(a, uint32(aH))) = 8589934592
	bB = db
	goto aI
aJ:
	jV = m.G1
	if jV == 2 {
		goto dd
	}
	bC = bz
de:
	j2 = m.G1
	j3 = m.G1
	if j3 == 2 {
		goto df
	}
	dc = 0
dg:
	if base.B2i32(j2 == 0)|base.B2i32(dc == 0) != 0 {
		goto dh
	}
di:
	kb = m.G1
	if kb == 0 {
		goto dj
	}
dk:
	km = m.G1
	if km == 1 {
		f = bB
		g = e
		h = bz
		i = aH
		j = q
		k = bA
		l = 12
		goto a
	}
	goto aK
dd:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	bC = j1
	goto de
dl:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + dd
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = bC
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + dd
	goto dk
df:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	dc = j9
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn5174(m, bC, 6, 10)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		goto dl
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.G0 = q + 16
	m.StepsLeft = b
	return de
}
func Fn5141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, e, g, Q, h, l, C, i, R, at, au, av, aw int32
	var ax, a8, a9, ba, bb, bc, bd, be, j, bf, bg, aj, c, ak, bh, ay int32
	var D, bi, az, aA, bj, x, E, y, S, al, T, bk, bl, bm, bn, bo int32
	var bp, aB, aC, v, k, aD, aE, bq, aF, F, br, bs, bt, bu, bv, z int32
	var bw, bx, by, bz, bA, bB, A, w, am, aG, an, ao, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, aH, H, bL, aI, bM, bN, U, bO, aJ, I int32
	var J, bP, bQ, bR, bS, V, bT, ap, bU, bV, aK, bW, W, X, bX, bY int32
	var bZ, aq, b0, b1, ar, as, b2, aL, b3, b4, b5, Y, Z, aa, ab, ac int32
	var ad, b6, b7, b8, b9, ca, cb, B, cc, cd, ce, cf, cg, ch, ci, aM int32
	var cj, aN, K, ck, cl, cm, cn, ae, co, aO, cp, cq, cr, af, ag, cs int32
	var ct, cu, L, N, aP, ah, cv, cw, O, P, cx, cy, cz, cA, ai, cB int32
	var cC, cD, cE, cF, n, o, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, f, cM, cN, cO int32
	var cP, cQ, cR, cS int64
	_ = b3
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	e = l0
	g = l1
	Q = l2
	h = l3
	l = l4
	C = l5
	i = l6
	R = l7
	at = u
	au = u
	av = u
	aw = u
	ax = u
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	j = u
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	c = au
	ak = av
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	x = Q
	E = R
	y = at
	S = ak
	al = aw
	T = ax
o:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto p
	}
	if S != 0 {
		L = e
		N = l
		aP = S
		ah = al
		goto q
	}
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1831951131
	cP = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cP
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bo)
	cQ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cS
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bp)
	aB = 42
	aC = c
s:
	v = aC
	k = aB
	aD = base.B2i32(h != 2)
t:
	if aD != 0 {
		goto u
	}
	aE = 1
v:
	if aE != 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aN = v
z:
	K = aN
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	ae = e
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	af = ae
	ag = l
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	cu = m.G1
	if cu == 0 {
		goto c
	}
	L = af
	N = ag
	aP = K
	ah = k
q:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	O = i
	P = aP
M:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	ai = g
Q:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 7) != 0 {
		goto T
	}
c:
	cF = m.G1
	if cF == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 52
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e = aV
	g = aW
	Q = aX
	h = aY
	l = aZ
	C = a0
	i = a1
	R = a2
	at = a7
	au = a3
	av = a4
	aw = a5
	ax = a6
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 52
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	j = be
	goto k
l:
	bg = m.G0
	aj = bg + -64
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = 0
	c = aj
	ak = base.B2i32(e == 2)
	goto m
n:
	if ak != 0 {
		goto c
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	D = e + 4
d:
	bi = *(*int32)(unsafe.Add(a, _consts[55]))
	if Q == 10 {
		goto W
	}
	az = Q
X:
	if R != 0 {
		goto Y
	}
	aA = c + 56
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	x = az
	E = C & -3
	y = bi
	S = base.B2i32(i == 0)
	al = D
	T = aA
	goto o
e:
	switch e {
	case 0:
		D = 20116836
		goto d
	default:
	case 6:
		goto aa
	}
	if e&1 != 0 {
		goto ab
	}
	ay = 20118364
ac:
	D = ay
	goto d
aa:
	D = 20116832
	goto d
ab:
	ay = 20116764
	goto ac
W:
	az = 2
	goto X
Y:
	aA = R
	goto Z
p:
	v = S
	k = al
	aD = u
	goto t
r:
	aB = 35
	aC = 19359264
	goto s
u:
	aE = bk
	goto v
w:
	bq = m.G1
	aF = 0
	if base.B2i32(bq == aF)|base.B2i32(j == aF) != 0 {
		goto ad
	}
ae:
	cg = m.G1
	if cg == 0 {
		K = v
		goto A
	}
	goto x
ad:
	F = 0
	br = m.G1
	if br == 2 {
		goto af
	}
	A = v
	w = k
	am = F
	aG = F
	an = F
	ao = F
ag:
	bC = m.G1
	if bC == 2 {
		goto ah
	}
	G = F
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	H = aG
ak:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(G == aI) != 0 {
		goto al
	}
	U = am
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
	I = an
	J = ao
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	V = U
aq:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(G == 1) != 0 {
		goto ar
	}
	aK = A
as:
	bW = m.G1
	if bW == 0 {
		goto f
	}
	W = aK
	X = V
at:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 2) != 0 {
		goto au
	}
	aq = W
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
	ar = aq
	as = w
ax:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(G == 3) != 0 {
		goto ay
	}
f:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
g:
	cf = m.G1
	if cf == 1 {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = 0
		goto a
	}
	goto ae
af:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	by = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = bw
	w = bB
	am = bx
	aG = by
	an = bz
	ao = bA
	goto ag
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ad
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	goto g
ah:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	G = bI
	goto ai
aj:
	bK = m.G0
	aH = bK - 16
	m.G0 = aH
	H = aH
	goto ak
al:
	m.StepsLeft = b - 1
	bM = Fn8285(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Y = A
		Z = w
		aa = am
		ab = an
		ac = ao
		ad = 0
		goto b
	}
	U = bM
	goto am
an:
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	I = base.B2i32(U == aJ)
	J = aJ
	goto ao
ap:
	if I == 0 {
		goto aA
	}
aB:
	bS = *(*int32)(unsafe.Add(a, _consts[57]))
	V = bS
	goto aq
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if 0 <= bR {
		W = A
		X = U
		goto at
	}
	goto aB
ar:
	ap = 1
	m.StepsLeft = b - 1
	bU = Fn12575(m, A, ap, w, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ap {
		Y = A
		Z = w
		aa = V
		ab = I
		ac = J
		ad = ap
		goto b
	}
	aK = bU
	goto as
au:
	m.StepsLeft = b - 1
	bY = Fn9434(m, W, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Y = W
		Z = w
		aa = X
		ab = I
		ac = J
		ad = 2
		goto b
	}
	aq = bY
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aq
	b1 = *(*int32)(unsafe.Add(a, _consts[58]))
	ar = b1
	as = H + 12
	goto ax
ay:
	aL = 1
	m.StepsLeft = b - 1
	b3 = Fn10891(m, X, ar, aL, as)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aL {
		Y = ar
		Z = as
		aa = X
		ab = I
		ac = J
		ad = 3
		goto b
	}
	goto f
az:
	m.G0 = H + 16
	goto g
y:
	m.StepsLeft = b - 1
	ci = Fn9457(m, h, v, k)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cj = m.G1
	if cj == aM {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = aM
		goto a
	}
	aN = ci
	goto z
B:
	m.StepsLeft = b - 1
	Fn5142(m, e, h, l, C, i, y, T)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 2
		goto a
	}
	goto C
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = cn
	goto E
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn5143(m, ae, x, h, aO, y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aO {
		n = ae
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 3
		goto a
	}
	goto G
H:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	af = base.B2i32(E != 0)
	ag = cr
	goto I
J:
	m.StepsLeft = b - 1
	Fn5144(m, ag, x, g, h, af)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = af
		o = g
		p = ag
		q = i
		r = K
		s = k
		t = 4
		goto a
	}
	goto K
L:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = base.B2i32(E != 0)
	P = cw
	goto M
N:
	m.StepsLeft = b - 1
	Fn5144(m, P, x, g, h, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = L
		o = g
		p = N
		q = O
		r = P
		s = ah
		t = 5
		goto a
	}
	goto O
P:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = cA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5143(m, ai, x, h, 0, y)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 6
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5142(m, L, h, N, C, 0, y, T)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 7
		goto a
	}
	goto c
U:
	m.G0 = c - -64
	goto V
}
func Fn5270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bN, bO, bP, bQ, bR, w, bS, bT, bU, bV, bW, bX, c, aY, r int32
	var P, aZ, s, bY, bZ, b0, b1, b2, b3, b4, g, b5, b6, a0, Q, d int32
	var b7, a1, R, a2, B, S, b8, a3, am, b9, a4, ca, cb, T, cc, cd int32
	var ce, cf, cg, U, ch, ci, cj, ck, t, x, C, a5, cl, cm, cn, co int32
	var cp, cq, cr, an, cs, y, ct, cu, a6, a7, a8, V, W, cv, ao, a9 int32
	var cw, ba, cx, cy, cz, bb, cA, bc, X, Y, cB, cC, ap, cD, bd, cE int32
	var cF, be, bf, bg, bh, cG, cH, cI, cJ, cK, cL, Z, cM, cN, cO, bi int32
	var bj, cP, h, cQ, bk, cR, cS, bl, aq, bm, cT, bn, ar, as, bo, e int32
	var f, at, cU, cV, au, aa, cW, cX, cY, bp, cZ, av, bq, aw, br, ab int32
	var ax, ac, ay, c0, c1, c2, z, D, E, F, G, c3, c4, c5, az, aA int32
	var aB, aC, aD, c6, bs, c7, c8, c9, da, db, dc, dd, bt, de, df, dg int32
	var dh, di, dj, dk, bu, dl, dm, aE, dn, bv, bw, do, dp, dq, dr, ds int32
	var dt, du, bx, dv, dw, dx, dy, dz, dA, dB, aF, H, ad, ae, aG, dC int32
	var af, dD, aH, I, dE, aI, by, dF, dG, aJ, bz, dH, dI, aK, bA, dJ int32
	var dK, bB, ag, dL, aL, aM, ah, aN, dM, dN, dO, j, u, J, i, K int32
	var dP, bC, bD, dQ, aO, bE, dR, bF, dS, dT, bG, ai, bH, dU, bI, aP int32
	var bJ, dV, bK, bL, L, dW, bM, aj, N, O, dX, ak, dY, aQ, aR, dZ int32
	var d0, aS, d1, aT, d2, d3, al, d4, d5, d6, aU, aV, d7, d8, aW, aX int32
	var d9, ea, eb, k, l, n, o, p, q, ec, ed, ee, ef, eg, eh, A int32
	var ei, ej, ek int32
	v = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	c = l0
	aY = v
	r = v
	P = v
	aZ = v
	s = v
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	g = v
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	Q = aY
	d = aZ
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	B = Q
	S = P
q:
	b8 = m.G1
	if B != 0 {
		goto r
	}
	a3 = 1
s:
	am = 0
	b9 = m.G1
	if base.B2i32(b9 == am)|base.B2i32(g == am) != 0 {
		goto t
	}
	a4 = am
u:
	if a4 != 0 {
		goto v
	}
w:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	h = B
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	e = r
	f = S
	at = s
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	aa = at
C:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		j = c
		u = h
		J = e
		i = f
		K = aa
		goto b
	}
	bp = aa
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	ab = c
	ax = h
	ac = e
	ay = bp
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	z = ab
	D = ax
	E = ac
	F = f
	G = ay
c:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	az = z
	aA = D
	aB = E
	aC = F
	aD = G
O:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	aF = az
	H = aA
	ad = aB
	ae = aC
	aG = aD
S:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	ah = aF
	aN = H
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	j = ah
	u = aN
	J = ad
	i = ae
	K = aG
b:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	aj = u
	N = J
	O = K
Z:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	ak = aj
ab:
	dY = m.G1
	if dY == 0 {
		goto ac
	}
	aR = ak
ad:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
af:
	aS = aR
e:
	d1 = m.G1
	if d1 == 0 {
		goto ag
	}
	aT = aS
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	al = j
aj:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	d6 = m.G1
	if d6 == 0 {
		goto am
	}
	aU = al
	aV = aT
an:
	d7 = m.G1
	if d7 == 0 {
		goto ao
	}
	aW = aU
	aX = aV
ap:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
ar:
	eb = m.G1
	if eb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bS
	aY = bX
	r = bT
	P = bU
	aZ = bV
	s = bW
	goto k
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = q
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 24
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto m
n:
	b6 = m.G0
	a0 = b6 + -64
	m.G0 = a0
	Q = base.B2i32(c == 0)
	d = a0
	goto o
p:
	if Q != 0 {
		z = c
		D = Q
		E = r
		F = P
		G = s
		goto c
	}
	a1 = c & 3
	if a1 != 0 {
		z = c
		D = a1
		E = r
		F = P
		G = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = R & 2048
	if a2 != 0 {
		z = c
		D = a2
		E = r
		F = R
		G = s
		goto c
	}
	B = base.B2i32(R&16415 != 16389)
	S = R
	goto q
r:
	a3 = b8
	goto s
t:
	a4 = a3
	goto u
v:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = c
		l = B
		n = r
		o = S
		p = s
		q = 0
		goto a
	}
	goto w
x:
	T = 0
	cc = m.G1
	if cc == 2 {
		goto at
	}
	t = c
	x = 19359568
	C = T
	a5 = T
au:
	cl = m.G1
	if cl == 2 {
		goto av
	}
	an = T
aw:
	cs = m.G1
	if cs != 0 {
		goto ax
	}
	y = base.B2i32(t == 0)
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	a8 = T
	V = C
	W = y
aA:
	cv = m.G1
	if cv == 0 {
		goto aB
	}
aC:
	cw = m.G1
	ba = 0
	if base.B2i32(cw == ba)|base.B2i32(an == ba) != 0 {
		goto aD
	}
aE:
	cy = m.G1
	if cy == 0 {
		goto aF
	}
aG:
	cz = m.G1
	if cz == 0 {
		goto aH
	}
	X = V
	Y = W
d:
	cB = m.G1
	if cB == 0 {
		goto aI
	}
	ap = x
aJ:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(an == 1) != 0 {
		goto aK
	}
aL:
	cF = m.G1
	if cF == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = 1
	cP = m.G1
	if cP == bj {
		k = c
		l = B
		n = r
		o = S
		p = s
		q = bj
		goto a
	}
	h = bi
	goto y
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = ch
	x = ci
	C = ck
	a5 = cj
	goto au
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bh
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bf
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	bi = 0
	goto f
av:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	an = cr
	goto aw
ax:
	y = a5
	goto ay
az:
	if y != 0 {
		X = C
		Y = y
		goto d
	}
	if t&3 != 0 {
		X = C
		Y = y
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if cu&31 != 12 {
		X = C
		Y = y
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	a7 = a6 & -2
	a8 = a7
	V = a6
	W = a7
	goto aA
aB:
	ao = a8
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == ao {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if a9 != 0 {
		ao = a9
		goto aN
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5019(m, W, x)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		be = x
		bf = V
		bg = W
		bh = 0
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bb = t + 20
	if V&1 != 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cA
aP:
	bi = bc
	goto f
aO:
	bc = bb
	goto aP
aI:
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = cC
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5020(m, t, ap)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cE = m.G1
	if cE == bd {
		be = ap
		bf = X
		bg = Y
		bh = bd
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = base.B2i32(bk == 0)
	if bk == 0 {
		az = c
		aA = h
		aB = r
		aC = cR
		aD = s
		goto O
	}
	cS = m.G0
	bl = 16
	aq = cS - bl
	m.G0 = aq
	m.StepsLeft = b - 1
	bm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	cT = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	m.G0 = aq + bl
	ar = h + 8
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto aQ
	}
	bo = bn
aR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	e = bn
	f = as
	at = ar
	goto A
aQ:
	bo = as
	goto aR
B:
	if f != 0 {
		bp = at
		goto F
	}
	cV = base.B2i32(e == 0)
	if e == 0 {
		j = c
		u = h
		J = e
		i = f
		K = cV
		goto b
	}
	au = e & 3
	if au != 0 {
		j = c
		u = h
		J = e
		i = f
		K = au
		goto b
	}
	aa = au
	goto C
D:
	m.StepsLeft = b - 1
	Fn5546(m, c, e)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = c
		l = h
		n = e
		o = f
		p = aa
		q = 2
		goto a
	}
	goto E
G:
	av = base.B2i32(e == f)
	if e == f {
		j = c
		u = h
		J = e
		i = f
		K = av
		goto b
	}
	bq = h + 16
	aw = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = *(*int32)(unsafe.Add(a, _consts[59]))
	if aw != 0 {
		aF = c
		H = aw
		ad = br
		ae = f
		aG = av
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ab = d + 32
	ax = aw
	ac = br
	ay = av
	goto H
I:
	m.StepsLeft = b - 1
	Fn4979(m, ac, 16996173, ab)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = ab
		l = ax
		n = ac
		o = f
		p = ay
		q = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn5120(m, z)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		k = z
		l = D
		n = E
		o = F
		p = G
		q = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bs = 0
	c7 = m.G1
	if c7 == 2 {
		goto aS
	}
	bt = bs
aT:
	de = m.G1
	if de == 2 {
		goto aU
	}
	bu = bs
aV:
	dl = m.G1
	if dl == 0 {
		goto aW
	}
	aE = bt
aX:
	dn = m.G1
	bv = 0
	if base.B2i32(dn == bv)|base.B2i32(bu == bv) != 0 {
		goto aY
	}
aZ:
	dp = m.G1
	if dp == 0 {
		goto a0
	}
a1:
	dA = m.G1
	if dA == 1 {
		k = az
		l = aA
		n = aB
		o = aC
		p = aD
		q = 5
		goto a
	}
	goto Q
aS:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bt = dd
	goto aT
a2:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bw
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bx
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aE
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bx
	goto a1
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bu = dk
	goto aV
aW:
	dm = *(*int32)(unsafe.Add(a, _consts[59]))
	aE = dm
	goto aX
aY:
	bw = 0
	m.StepsLeft = b - 1
	Fn4979(m, aE, 16778589, bw)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto a2
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	af = 0
	dD = m.G0
	aH = dD - 16
	if 174 < uint32(H) {
		goto a3
	}
	I = H
a4:
	if I == 0 {
		aL = af
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(dE) <= uint32(I) {
		aL = af
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aI
	by = aI + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if dF&1 == 0 {
		goto a5
	}
	aJ = by
a6:
	bz = int32(uint32(I) >> 9)
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dH) <= uint32(bz) {
		ag = af
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(dI+bz<<2)))
	if aK == 0 {
		ag = af
		goto i
	}
	bA = aK + 20
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if dJ&1 == 0 {
		goto a7
	}
	bB = bA
a8:
	ag = bB + I&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aH + 12
	if ag == 0 {
		goto a9
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aL = dL
h:
	aM = aL
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	ah = d + 48
	aN = aM
	goto U
a3:
	I = int32(uint32(H) >> 4)
	goto a4
a5:
	dG = *(*int32)(unsafe.Add(a, uint32(by)))
	aJ = dG
	goto a6
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dK
	goto a8
a9:
	aM = 0
	goto ba
V:
	m.StepsLeft = b - 1
	Fn4979(m, ad, 16996321, ah)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = ah
		l = aN
		n = ad
		o = ae
		p = aG
		q = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bC = 16
	bD = u + bC
	dQ = m.G0
	aO = dQ - bC
	m.G0 = aO
	m.StepsLeft = b - 1
	bE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bE
	dR = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	bF = Fn10743(m, dR)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto bb
	}
	bG = 0
bc:
	m.G0 = aO + 16
	*(*int32)(unsafe.Add(a, uint32(bD))) = bG
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = bH
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = bH
	dU = m.G0
	bI = 16
	aP = dU - bI
	m.G0 = aP
	m.StepsLeft = b - 1
	bJ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bJ
	dV = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	bK = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	m.G0 = aP + bI
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bL = u + 8
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	dW = base.B2i32(bK == L)
	if bK == L {
		goto bd
	}
	bM = L
be:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	aj = L
	N = dW
	O = base.B2i32(L == 0)
	goto Z
bb:
	dS = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+32)))
	bG = dT
	goto bc
bd:
	bM = i
	goto be
aa:
	if O != 0 {
		aT = aj
		goto ah
	}
	if N == 0 {
		aU = j
		aV = aj
		goto an
	}
	ak = base.B2i32(i == 0)
	goto ab
ac:
	if ak != 0 {
		aS = ak
		goto e
	}
	aQ = i & 3
	if aQ != 0 {
		aS = aQ
		goto e
	}
	aR = aQ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5546(m, j, i)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		k = j
		l = aR
		n = N
		o = i
		p = O
		q = 7
		goto a
	}
	goto af
ag:
	m.G0 = d - -64
	m.StepsLeft = b
	return j
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	d3 = *(*int32)(unsafe.Add(a, _consts[59]))
	al = d3
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, al, 16873251, d)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = al
		l = aT
		n = N
		o = i
		p = O
		q = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aV
	d8 = *(*int32)(unsafe.Add(a, _consts[59]))
	aW = d8
	aX = d + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, aW, 16996205, aX)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = aW
		l = aX
		n = N
		o = i
		p = O
		q = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, da, db, dc, dd, de, a5, df, dg, dh, bP, l, ak, di, dj, dk int32
	var dl, dm, dn, do, d, dp, dq, al, c, bQ, dr, ds, dt, E, du, bR int32
	var dv, bS, dw, dx, a6, dy, F, dz, a7, dA, dB, dC, dD, dE, G, dF int32
	var dG, dH, dI, dJ, am, a8, a9, ba, bb, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bT, bU, dS, dT, bV, dU, dV, dW, dX, dY, dZ, d0, H, d1, d2 int32
	var d3, bW, bX, d4, bc, d5, an, d6, bd, d7, d8, d9, ea, eb, bY, ec int32
	var ed, ao, bZ, ee, ef, eg, eh, ei, ej, ek, b0, el, b1, p, b2, em int32
	var en, eo, b3, ep, eq, be, er, b4, es, et, eu, ev, ew, ex, ey, b5 int32
	var ez, eA, eB, b6, eC, b7, eD, eE, eF, b8, b9, ap, g, eG, aq, eH int32
	var eI, eJ, eK, eL, ar, eM, eN, eO, eP, e, ca, cb, I, eQ, eR, eS int32
	var eT, eU, eV, eW, v, eX, eY, cc, cd, as, bf, eZ, ce, bg, e0, cf int32
	var e1, e2, n, e3, at, e4, au, cg, ch, J, bh, e5, e6, ci, e7, K int32
	var e8, e9, fa, av, aw, fb, fc, fd, cj, q, w, x, y, fe, ff, fg int32
	var ax, fh, fi, fj, ck, fk, L, N, O, P, Q, fl, fm, fn, fo, fp int32
	var fq, ay, fr, fs, ft, cl, fu, bi, fv, cm, bj, fw, cn, fx, fy, R int32
	var fz, co, fA, fB, fC, bk, fD, az, fE, bl, fF, fG, fH, fI, fJ, S int32
	var fK, fL, fM, fN, fO, aA, bm, bn, bo, bp, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, cp, cq, fX, fY, cr, fZ, f0, f1, f2, f3, f4, f5, T, f6 int32
	var f7, f8, cs, f9, bq, ga, aB, gb, br, gc, gd, ge, gf, gg, ct, gh int32
	var gi, aC, cu, gj, gk, gl, gm, gn, gp, gq, cv, gr, cw, r, cx, gs int32
	var gt, gu, cy, gv, gw, bs, gx, cz, gy, gz, gA, gB, gC, gD, gE, cA int32
	var gF, gG, gH, cB, gI, cC, gJ, gK, cD, bt, aD, gL, aE, gM, gN, gO int32
	var gP, gQ, aF, gR, gS, gT, gU, f, cE, cF, U, gV, gW, gX, gY, gZ int32
	var g0, g1, z, g2, g3, cG, cH, aG, bu, g4, cI, bv, g5, cJ, g6, g7 int32
	var o, g8, aH, g9, aI, cK, cL, V, bw, ha, hb, cM, hc, W, hd, he int32
	var hf, aJ, aK, hg, hh, hi, cN, s, A, B, C, hj, hk, hl, aL, hm int32
	var hn, ho, cO, hp, X, Y, Z, aa, ab, hq, hr, hs, ht, hu, hv, aM int32
	var hw, hx, hy, cP, hz, D, hA, cQ, hB, hC, aN, hD, aO, hE, hF, hG int32
	var hH, hI, bx, hJ, hK, hL, ac, cR, cS, hM, hN, hO, hP, hQ, hR, hS int32
	var ad, hT, hU, cT, cU, t, cV, ae, hV, hW, hX, cW, hY, hZ, by, h0 int32
	var aP, h1, af, h2, h3, cX, h4, aQ, h5, cY, h6, aR, h7, h8, h9, bz int32
	var ia, bA, ib, ic, id, aS, aT, aU, ie, ig, ih, ii, ij, ik, bB, il int32
	var im, in, cZ, io, bC, ip, aV, iq, aW, ir, is, it, iu, iv, bD, iw int32
	var ix, iy, ag, c0, c1, iz, iA, iB, iC, iD, iE, iF, ah, iG, iH, c2 int32
	var c3, u, c4, ai, iI, iJ, iK, c5, iL, iM, bE, iN, aX, iO, aj, iP int32
	var iQ, c6, iR, aY, iS, c7, iT, aZ, iU, iV, iW, bF, iX, bG, iY, iZ int32
	var i0, a0, a1, a2, i1, i2, i3, i4, i5, i6, bH, i7, i8, i9, c8, ja int32
	var bI, jb, a3, jc, jd, je, bJ, jf, bK, jg, jh, ji, jj, a4, bL, bM int32
	var jk, jl, jm, c9, jn, h, i, j, k, jo, jp, jq, jr, js, jt, bN int32
	var ju, jv, jw int32
	bO = 0
	da = m.G1
	if da == 2 {
		goto v
	}
	bP = l0
	l = l1
	ak = l2
w:
	di = m.G1
	if di == 2 {
		goto x
	}
	d = bO
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	c = bP
	bQ = bO
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	E = ak
C:
	du = m.G1
	if E != 0 {
		goto D
	}
	bR = 1
E:
	if bR != 0 {
		goto F
	}
	F = E
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	bc = l
I:
	d5 = m.G1
	if d5 == 0 {
		goto J
	}
	an = bc
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	b7 = an
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	b8 = b7
	b9 = F
O:
	ap = b8
	g = b9
P:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bi = ap
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	bj = bi
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	R = bj
V:
	fz = m.G1
	if R != 0 {
		goto W
	}
	co = 1
X:
	if co != 0 {
		goto Y
	}
	az = R
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bq = az
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	aB = bq
ad:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cC = aB
af:
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	cD = g
ah:
	bt = cC
	aD = cD
ai:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	D = aD
ak:
	hA = m.G1
	if hA == 0 {
		goto al
	}
	aN = bt
am:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bC = aN
ao:
	ip = m.G1
	if ip == 0 {
		goto ap
	}
	aV = bC
aq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	bI = aV
as:
	jb = m.G1
	if jb == 0 {
		goto at
	}
	a3 = bI
au:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	bJ = a3
aw:
	jf = m.G1
	if jf != 0 {
		goto ax
	}
	bK = base.B2i32(0 <= bJ)
ay:
	jg = m.G1
	if jg == 0 {
		goto az
	}
	a4 = c
	bL = bK
	bM = D
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	jm = m.G1
	if jm == 0 {
		goto aD
	}
	c9 = a4
aE:
	jn = m.G1
	if jn == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	bP = df
	l = dg
	ak = dh
	goto w
a:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = k
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = h
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = j
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	m.StepsLeft = b
	return 0
x:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto y
z:
	dq = m.G0
	al = dq - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = l
	c = al
	bQ = base.B2i32(l == 0)
	goto A
B:
	if bQ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if ds&31 == 5 {
		ap = l
		g = ak
		goto P
	}
h:
	dt = *(*int32)(unsafe.Add(a, _consts[62]))
	E = dt
	goto C
D:
	bR = du
	goto E
F:
	dv = m.G1
	bS = 0
	if base.B2i32(dv == bS)|base.B2i32(d == bS) != 0 {
		goto aG
	}
	a6 = E
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
aJ:
	F = a6
	goto G
aG:
	m.StepsLeft = b - 1
	dw = Fn9884(m, 16857542, 7)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		h = c
		i = l
		j = E
		k = 0
		goto a
	}
	a6 = dw
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[62])) = a6
	goto aJ
H:
	a7 = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	am = l
	a8 = F
	a9 = a7
	ba = a7
	bb = l
aL:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aM
	}
	bT = a7
aN:
	if base.B2i32(dK == 0)|base.B2i32(bT == 0) != 0 {
		goto aO
	}
	bV = am
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	d4 = m.G1
	if d4 == bX {
		h = c
		i = l
		j = F
		k = bX
		goto a
	}
	bc = bW
	goto I
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = dF
	a8 = dG
	a9 = dH
	ba = dI
	bb = dJ
	goto aL
aR:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bW = 0
	goto i
aM:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bT = dR
	goto aN
aO:
	bU = 0
	m.StepsLeft = b - 1
	dS = Fn10787(m, am, a8, a9, ba, bb, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aR
	}
	bV = dS
	goto aP
aQ:
	bW = bV
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	an = c + 16
	goto K
L:
	bd = 0
	d7 = m.G1
	if d7 == 2 {
		goto aS
	}
	ao = an
	bZ = bd
aT:
	ee = m.G1
	if ee == 2 {
		goto aU
	}
	b0 = bd
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	p = bZ
	b2 = bd
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
aZ:
	eo = m.G1
	b3 = 0
	if base.B2i32(eo == b3)|base.B2i32(b0 == b3) != 0 {
		goto a0
	}
	be = p
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
a3:
	b4 = be
a4:
	es = m.G1
	if es == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		h = c
		i = an
		j = F
		k = 2
		goto a
	}
	b7 = b6
	goto M
aS:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bY)))
	ed = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ao = ec
	bZ = ed
	goto aT
a6:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ao
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	b6 = 0
	goto j
aU:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = ek
	goto aV
aW:
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = b1
	b2 = base.B2i32(b1 == 0)
	goto aX
aY:
	if b2 != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en&31 == 5 {
		b4 = p
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	ep = Fn7561(m, p, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a6
	}
	be = ep
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = be
	goto a3
a5:
	b6 = b4
	goto j
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = eF
	b9 = eE
	goto O
Q:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto a7
	}
	e = ap
	ca = aq
	cb = aq
	I = aq
a8:
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	v = aq
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	as = ca
	bf = cb
bc:
	eZ = m.G1
	if as != 0 {
		goto bd
	}
	ce = 1
be:
	bg = 0
	e0 = m.G1
	if base.B2i32(e0 == bg)|base.B2i32(v == bg) != 0 {
		goto bf
	}
	cf = bg
bg:
	if cf != 0 {
		goto bh
	}
	n = bf
bi:
	e3 = m.G1
	if e3 != 0 {
		goto bj
	}
	at = base.B2i32(n&-3 == 0)
bk:
	e4 = m.G1
	if e4 == 0 {
		goto bl
	}
	J = at
	bh = I
bm:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(v == 1) != 0 {
		goto bn
	}
	K = bh
bo:
	e8 = m.G1
	if e8 == 0 {
		goto bp
	}
	av = J
	aw = n
bq:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(v == 2) != 0 {
		goto br
	}
	cj = e
bs:
	q = cj
	w = av
	x = aw
	y = K
d:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(v == 3) != 0 {
		goto bt
	}
	ax = q
bu:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(v == 4) != 0 {
		goto bv
	}
	ck = ax
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		h = c
		i = ap
		j = g
		k = 3
		goto a
	}
	bi = cl
	goto R
a7:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e = eM
	ca = eP
	cb = eO
	I = eN
	goto a8
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = Q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cl = 0
	goto l
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	v = eW
	goto ba
bb:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = 127
	cd = int32(uint32(eY)>>22) & cc
	as = base.B2i32(cd != cc)
	bf = cd
	goto bc
bd:
	ce = eZ
	goto be
bf:
	cf = ce
	goto bg
bh:
	m.StepsLeft = b - 1
	e1 = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		L = e
		N = as
		O = bf
		P = I
		Q = 0
		goto b
	}
	n = e1
	goto bi
bj:
	at = as
	goto bk
bl:
	if at != 0 {
		q = e
		w = at
		x = n
		y = I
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
		y = I
		goto d
	}
	m.StepsLeft = b - 1
	cg = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	ch = base.B2i32(cg == 0)
	if cg == 0 {
		q = e
		w = au
		x = n
		y = ch
		goto d
	}
	J = au
	bh = ch
	goto bm
bn:
	m.StepsLeft = b - 1
	e6 = Fn9433(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	e7 = m.G1
	if e7 == ci {
		L = e
		N = J
		O = n
		P = bh
		Q = ci
		goto b
	}
	K = e6
	goto bo
bp:
	if K != 0 {
		q = e
		w = J
		x = n
		y = K
		goto d
	}
	m.StepsLeft = b - 1
	e9 = Fn4511(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn4511(m, J)
	a = m.M
	b = m.StepsLeft
	av = fa
	aw = e9
	goto bq
br:
	m.StepsLeft = b - 1
	fc = Fn9458(m, e, aw, av)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		L = e
		N = av
		O = aw
		P = K
		Q = 2
		goto b
	}
	cj = fc
	goto bs
bt:
	m.StepsLeft = b - 1
	ff = Fn5338(m, q)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		L = q
		N = w
		O = x
		P = y
		Q = 3
		goto b
	}
	ax = ff
	goto bu
bv:
	m.StepsLeft = b - 1
	fi = Fn9465(m, ax)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		L = ax
		N = w
		O = x
		P = y
		Q = 4
		goto b
	}
	ck = fi
	goto bw
bx:
	cl = ck
	goto l
S:
	cm = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(cm))) = bi
	bj = base.B2i32(g == 0)
	goto T
U:
	if bj != 0 {
		goto m
	}
	if g&3 != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		bt = fx
		aD = g
		goto ai
	}
m:
	fy = *(*int32)(unsafe.Add(a, _consts[62]))
	R = fy
	goto V
W:
	co = fz
	goto X
Y:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bk = R
bz:
	fD = m.G1
	if fD == 0 {
		goto bA
	}
bB:
	az = bk
	goto Z
by:
	m.StepsLeft = b - 1
	fB = Fn9884(m, 16857542, 7)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = c
		i = R
		j = g
		k = 4
		goto a
	}
	bk = fB
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[62])) = bk
	goto bB
aa:
	bl = 0
	fF = m.G1
	if fF == 2 {
		goto bC
	}
	aA = g
	bm = az
	bn = bl
	bo = bl
	bp = g
bD:
	fP = m.G1
	fQ = m.G1
	if fQ == 2 {
		goto bE
	}
	cp = bl
bF:
	if base.B2i32(fP == 0)|base.B2i32(cp == 0) != 0 {
		goto bG
	}
	cr = aA
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f9 = m.G1
	if f9 == 1 {
		h = c
		i = az
		j = g
		k = 5
		goto a
	}
	bq = cs
	goto ab
bC:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	fL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aA = fK
	bm = fL
	bn = fM
	bo = fN
	bp = fO
	goto bD
bJ:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bp
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	cs = 0
	goto n
bE:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cp = fW
	goto bF
bG:
	cq = 0
	m.StepsLeft = b - 1
	fX = Fn10787(m, aA, bm, bn, bo, bp, cq)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bJ
	}
	cr = fX
	goto bH
bI:
	cs = cr
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	aB = c + 16
	goto ad
ae:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	aC = aB
	cu = br
bL:
	gj = m.G1
	if gj == 2 {
		goto bM
	}
	cv = br
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
	r = cu
	cx = br
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gu = m.G1
	cy = 0
	if base.B2i32(gu == cy)|base.B2i32(cv == cy) != 0 {
		goto bS
	}
	bs = r
bT:
	gx = m.G1
	if gx == 0 {
		goto bU
	}
bV:
	cz = bs
bW:
	gy = m.G1
	if gy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gI = m.G1
	if gI == 1 {
		h = c
		i = aB
		j = g
		k = 6
		goto a
	}
	cC = cB
	goto af
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ct)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aC = gh
	cu = gi
	goto bL
bY:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aC
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = r
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cB = 0
	goto o
bM:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cv = gq
	goto bN
bO:
	cw = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = cw
	cx = base.B2i32(cw == 0)
	goto bP
bQ:
	if cx != 0 {
		goto p
	}
	if r&3 != 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if gt&31 == 5 {
		cz = r
		goto bW
	}
p:
	goto bR
bS:
	m.StepsLeft = b - 1
	gv = Fn7561(m, r, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bY
	}
	bs = gv
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs
	goto bV
bX:
	cB = cz
	goto o
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = gK
	goto ah
aj:
	aE = 0
	gM = m.G1
	if gM == 2 {
		goto bZ
	}
	f = aD
	cE = aE
	cF = aE
	U = aE
b0:
	gV = m.G1
	if gV == 2 {
		goto b1
	}
	z = aE
b2:
	g2 = m.G1
	if g2 == 0 {
		goto b3
	}
	aG = cE
	bu = cF
b4:
	g4 = m.G1
	if aG != 0 {
		goto b5
	}
	cI = 1
b6:
	bv = 0
	g5 = m.G1
	if base.B2i32(g5 == bv)|base.B2i32(z == bv) != 0 {
		goto b7
	}
	cJ = bv
b8:
	if cJ != 0 {
		goto b9
	}
	o = bu
ca:
	g8 = m.G1
	if g8 != 0 {
		goto cb
	}
	aH = base.B2i32(o&-3 == 0)
cc:
	g9 = m.G1
	if g9 == 0 {
		goto cd
	}
	V = aH
	bw = U
ce:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(z == 1) != 0 {
		goto cf
	}
	W = bw
cg:
	hd = m.G1
	if hd == 0 {
		goto ch
	}
	aJ = V
	aK = o
ci:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(z == 2) != 0 {
		goto cj
	}
	cN = f
ck:
	s = cN
	A = aJ
	B = aK
	C = W
e:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(z == 3) != 0 {
		goto cl
	}
	aL = s
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(z == 4) != 0 {
		goto cn
	}
	cO = aL
co:
	hp = m.G1
	if hp == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hz = m.G1
	if hz == 1 {
		h = c
		i = bt
		j = aD
		k = 7
		goto a
	}
	D = cP
	goto ak
bZ:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	f = gR
	cE = gU
	cF = gT
	U = gS
	goto b0
c:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ab
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = X
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aa
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	cP = 0
	goto q
b1:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	z = g1
	goto b2
b3:
	g3 = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = 127
	cH = int32(uint32(g3)>>22) & cG
	aG = base.B2i32(cH != cG)
	bu = cH
	goto b4
b5:
	cI = g4
	goto b6
b7:
	cJ = cI
	goto b8
b9:
	m.StepsLeft = b - 1
	g6 = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		X = f
		Y = aG
		Z = bu
		aa = U
		ab = 0
		goto c
	}
	o = g6
	goto ca
cb:
	aH = aG
	goto cc
cd:
	if aH != 0 {
		s = f
		A = aH
		B = o
		C = U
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
		C = U
		goto e
	}
	m.StepsLeft = b - 1
	cK = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	cL = base.B2i32(cK == 0)
	if cK == 0 {
		s = f
		A = aI
		B = o
		C = cL
		goto e
	}
	V = aI
	bw = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hb = Fn9433(m, f)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hc = m.G1
	if hc == cM {
		X = f
		Y = V
		Z = o
		aa = bw
		ab = cM
		goto c
	}
	W = hb
	goto cg
ch:
	if W != 0 {
		s = f
		A = V
		B = o
		C = W
		goto e
	}
	m.StepsLeft = b - 1
	he = Fn4511(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn4511(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = hf
	aK = he
	goto ci
cj:
	m.StepsLeft = b - 1
	hh = Fn9458(m, f, aK, aJ)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		X = f
		Y = aJ
		Z = aK
		aa = W
		ab = 2
		goto c
	}
	cN = hh
	goto ck
cl:
	m.StepsLeft = b - 1
	hk = Fn5338(m, s)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		X = s
		Y = A
		Z = B
		aa = C
		ab = 3
		goto c
	}
	aL = hk
	goto cm
cn:
	m.StepsLeft = b - 1
	hn = Fn9465(m, aL)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		X = aL
		Y = A
		Z = B
		aa = C
		ab = 4
		goto c
	}
	cO = hn
	goto co
cp:
	cP = cO
	goto q
al:
	cQ = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = D
	hB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hC
	aN = c + 12
	goto am
an:
	aO = 0
	hE = m.G1
	if hE == 2 {
		goto cq
	}
	ac = aN
	cR = aO
	cS = aO
cr:
	hM = m.G1
	if hM == 2 {
		goto cs
	}
	ad = aO
ct:
	hT = m.G1
	if hT == 0 {
		goto cu
	}
	t = cR
	cV = aO
	ae = cS
cv:
	hV = m.G1
	if hV == 0 {
		goto cw
	}
cx:
	hX = m.G1
	cW = 0
	if base.B2i32(hX == cW)|base.B2i32(ad == cW) != 0 {
		goto cy
	}
	by = t
cz:
	h0 = m.G1
	if h0 == 0 {
		goto cA
	}
cB:
	aP = by
cC:
	h1 = m.G1
	if h1 != 0 {
		goto cD
	}
	af = ae + 12
cE:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(ad == 1) != 0 {
		goto cF
	}
	aQ = aP
cG:
	h5 = m.G1
	if h5 == 0 {
		goto cH
	}
	aR = aQ
cI:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ad == 2) != 0 {
		goto cJ
	}
cK:
	h9 = m.G1
	if h9 == 0 {
		goto cL
	}
	bz = aR
cM:
	ia = m.G1
	if ia == 0 {
		goto cN
	}
	bA = bz
cO:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(ad == 3) != 0 {
		goto cP
	}
cQ:
	id = m.G1
	if id == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	io = m.G1
	if io == 1 {
		h = c
		i = aN
		j = D
		k = 8
		goto a
	}
	bC = cZ
	goto ao
cq:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	hK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ac = hJ
	cR = hK
	cS = hL
	goto cr
f:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = aU
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ae
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 12
	cZ = 0
	goto r
cs:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = hS
	goto ct
cu:
	hU = m.G0
	cT = hU - 16
	m.G0 = cT
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = cU
	cV = base.B2i32(cU == 0)
	ae = cT
	goto cv
cw:
	if cV != 0 {
		goto s
	}
	if t&3 != 0 {
		goto s
	}
	hW = *(*int32)(unsafe.Add(a, uint32(t)))
	if hW&31 == 5 {
		aP = t
		goto cC
	}
s:
	goto cx
cy:
	m.StepsLeft = b - 1
	hY = Fn7561(m, t, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aS = ac
		aT = t
		aU = 0
		goto f
	}
	by = hY
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ac))) = by
	goto cB
cD:
	af = ac
	goto cE
cF:
	m.StepsLeft = b - 1
	h3 = Fn9516(m, aP, af)
	a = m.M
	b = m.StepsLeft
	cX = 1
	h4 = m.G1
	if h4 == cX {
		aS = af
		aT = aP
		aU = cX
		goto f
	}
	aQ = h3
	goto cG
cH:
	if aQ != 0 {
		bz = aQ
		goto cM
	}
	cY = *(*int32)(unsafe.Add(a, _consts[63]))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h6 != 0 {
		bA = cY
		goto cO
	}
	aR = cY
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4979(m, aR, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		aS = af
		aT = aR
		aU = 2
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ae + 16
	cZ = bz
	goto r
cP:
	m.StepsLeft = b - 1
	Fn4979(m, bA, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		aS = af
		aT = bA
		aU = 3
		goto f
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	aV = c + 8
	goto aq
ar:
	aW = 0
	ir = m.G1
	if ir == 2 {
		goto cS
	}
	ag = aV
	c0 = aW
	c1 = aW
cT:
	iz = m.G1
	if iz == 2 {
		goto cU
	}
	ah = aW
cV:
	iG = m.G1
	if iG == 0 {
		goto cW
	}
	u = c0
	c4 = aW
	ai = c1
cX:
	iI = m.G1
	if iI == 0 {
		goto cY
	}
cZ:
	iK = m.G1
	c5 = 0
	if base.B2i32(iK == c5)|base.B2i32(ah == c5) != 0 {
		goto c0
	}
	bE = u
c1:
	iN = m.G1
	if iN == 0 {
		goto c2
	}
c3:
	aX = bE
c4:
	iO = m.G1
	if iO != 0 {
		goto c5
	}
	aj = ai + 12
c6:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ah == 1) != 0 {
		goto c7
	}
	aY = aX
c8:
	iS = m.G1
	if iS == 0 {
		goto c9
	}
	aZ = aY
da:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(ah == 2) != 0 {
		goto db
	}
dc:
	iW = m.G1
	if iW == 0 {
		goto dd
	}
	bF = aZ
de:
	iX = m.G1
	if iX == 0 {
		goto df
	}
	bG = bF
dg:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ah == 3) != 0 {
		goto dh
	}
di:
	i0 = m.G1
	if i0 == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ja = m.G1
	if ja == 1 {
		h = c
		i = aV
		j = D
		k = 9
		goto a
	}
	bI = c8
	goto as
cS:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 12
	iv = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(bD)))
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ag = iw
	c0 = ix
	c1 = iy
	goto cT
g:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = a2
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = a0
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ai
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 12
	c8 = 0
	goto t
cU:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	ah = iF
	goto cV
cW:
	iH = m.G0
	c2 = iH - 16
	m.G0 = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = c3
	c4 = base.B2i32(c3 == 0)
	ai = c2
	goto cX
cY:
	if c4 != 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if iJ&31 == 5 {
		aX = u
		goto c4
	}
u:
	goto cZ
c0:
	m.StepsLeft = b - 1
	iL = Fn7561(m, u, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		a0 = ag
		a1 = u
		a2 = 0
		goto g
	}
	bE = iL
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	goto c3
c5:
	aj = ag
	goto c6
c7:
	m.StepsLeft = b - 1
	iQ = Fn9516(m, aX, aj)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	iR = m.G1
	if iR == c6 {
		a0 = aj
		a1 = aX
		a2 = c6
		goto g
	}
	aY = iQ
	goto c8
c9:
	if aY != 0 {
		bF = aY
		goto de
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[63]))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iT != 0 {
		bG = c7
		goto dg
	}
	aZ = c7
	goto da
db:
	m.StepsLeft = b - 1
	Fn4979(m, aZ, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a0 = aj
		a1 = aZ
		a2 = 2
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.G0 = ai + 16
	c8 = bF
	goto t
dh:
	m.StepsLeft = b - 1
	Fn4979(m, bG, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		a0 = aj
		a1 = bG
		a2 = 3
		goto g
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bI
	a3 = c + 16
	goto au
av:
	m.StepsLeft = b - 1
	jd = Fn10089(m, 2736, a3, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		h = c
		i = a3
		j = D
		k = 10
		goto a
	}
	bJ = jd
	goto aw
ax:
	bK = bJ
	goto ay
az:
	if bK != 0 {
		c9 = c
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, _consts[64]))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = jj
	bL = jh
	bM = ji
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5499(m, 16878381, bL, bM, a4)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		h = a4
		i = bL
		j = bM
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = c9 + 32
	m.StepsLeft = b
	return 1
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cF, cG, cH, cI, cJ, d, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, E, Q, bl, bm, R, k, l, n, o, p, q, r, cW int32
	var cX, cY, cZ, c0, c1, c2, j, c3, c4, bn, e, S, c5, bo, bp, ax int32
	var bq, J, c6, T, br, c7, K, ay, bs, c8, az, U, aA, c9, da, bt int32
	var db, dc, dd, de, bu, df, bv, dg, bw, bx, dh, di, dj, dk, dl, aB int32
	var dm, dn, do, V, aC, aD, dp, dq, dr, ds, dt, du, dv, aE, dw, by int32
	var dx, dy, aF, dz, bz, dA, dB, bA, bB, dC, dD, dE, dF, dG, dH, aG int32
	var dI, dJ, dK, dL, dM, aH, bC, bD, bE, dN, bF, dO, bG, bH, bI, h int32
	var bJ, c, dP, dQ, aI, dR, bK, dS, W, i, dT, X, dU, dV, dW, dX int32
	var dY, L, dZ, d0, d1, d2, d3, aJ, Y, bL, aK, bM, d4, d5, d6, d7 int32
	var d8, d9, ea, aL, eb, bN, aM, aN, aO, ec, bO, ed, ee, F, ef, bP int32
	var eg, eh, bQ, aP, ei, bR, ej, ek, bS, bT, bU, el, em, en, eo, ep int32
	var eq, N, er, es, et, bV, bW, eu, Z, ev, aQ, ew, ex, ey, ez, eA int32
	var aa, eB, eC, eD, eE, aR, aS, bX, bY, eF, eG, eH, eI, eJ, eK, eL int32
	var bZ, eM, eN, ab, eO, ac, aT, aU, eP, b0, b1, eQ, eR, b2, eS, eT int32
	var eU, eV, eW, eX, eY, ad, eZ, e0, e1, b3, e2, aV, e3, b4, e4, e5 int32
	var e6, e7, e8, aW, e9, fa, fb, ae, aX, b5, fc, fd, fe, ff, fg, fh int32
	var fi, b6, fj, fk, aY, fl, b7, b8, fm, fn, b9, fo, fp, fq, fr, fs int32
	var ft, fu, aZ, fv, fw, fx, ca, fy, af, fz, a0, fA, fB, fC, fD, fE int32
	var ag, fF, fG, fH, fI, a1, a2, cb, cc, fJ, fK, fL, fM, fN, fO, fP int32
	var cd, fQ, fR, ah, fS, ai, a3, a4, fT, ce, cf, fU, fV, cg, fW, fX int32
	var fY, fZ, f0, f1, f2, aj, f3, f4, f5, ch, f6, ci, f7, cj, ak, al int32
	var am, an, ao, ap, aq, G, ck, f8, f9, ga, cl, gb, gc, gd, a5, ar int32
	var cm, ge, cn, co, H, a6, gf, as, gg, gh, gi, gj, gk, O, gl, gm int32
	var gn, gp, gq, a7, at, cp, a8, cq, gr, gs, gt, gu, gv, gw, gx, a9 int32
	var gy, cr, ba, bb, bc, gz, cs, gA, gB, I, gC, ct, gD, gE, cu, bd int32
	var gF, cv, gG, gH, cw, cx, cy, gI, gJ, gK, gL, gM, gN, P, gO, gP int32
	var gQ, cz, gR, be, gS, bf, gT, gU, gV, gW, gX, au, gY, gZ, g0, g1 int32
	var bg, bh, cA, cB, g2, g3, g4, g5, g6, g7, g8, cC, g9, ha, av, hb int32
	var bi, bj, bk, hc, cD, cE, hd, he, hf, hg, hh, hi, hj, hk, hl, aw int32
	var hm, hn, ho, hp, hq, hr, hs, s, t, u, v, w, x, y, z, A int32
	var B, C, D, ht, hu, hv, hw, hx, hy, f, hz, hA, hB int32
	var hC, hD float64
	var hE int64
	_ = hd
	g = 0
	cF = m.G1
	if cF == 2 {
		goto n
	}
	E = l0
	Q = l1
	bl = l2
	bm = g
	R = g
	k = g
	l = g
	n = g
	o = g
	p = g
	q = g
	r = g
o:
	cW = m.G1
	if cW == 2 {
		goto p
	}
	j = g
q:
	c3 = m.G1
	if c3 == 0 {
		goto r
	}
	e = bl
	S = bm
s:
	c5 = m.G1
	if c5|S == 0 {
		goto t
	}
	dg = m.G1
	bw = 0
	if base.B2i32(dg == bw)|base.B2i32(j == bw) != 0 {
		goto u
	}
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	aH = E
	bC = Q
	bD = S
	bE = R
x:
	dN = m.G1
	if dN != 0 {
		goto y
	}
	bF = aH + 328
	dO = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = bF
	bH = dO
z:
	bI = bG
	h = bD
	bJ = bE
	c = bH
A:
	dP = m.G1
	if dP == 0 {
		goto B
	}
	aI = bI
C:
	dR = m.G1
	if dR == 0 {
		goto D
	}
	W = aI
	i = bJ
E:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	Z = W
G:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
	aV = Z
I:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	af = aV
K:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	ci = af
M:
	f7 = m.G1
	if f7 == 0 {
		goto N
	}
	cj = ci
	ak = k
	al = l
	am = n
	an = o
	ao = p
	ap = q
	aq = r
O:
	G = cj
	ck = c
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = m.G1
	if f8 == 0 {
		goto Q
	}
	H = G
	a6 = ck
R:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	be = a6
T:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	hq = m.G1
	if hq == 0 {
		goto W
	}
b:
	hs = m.G1
	if hs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 48
	cJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = cK
	Q = cV
	bl = cL
	bm = cM
	R = cN
	k = cO
	l = cP
	n = cQ
	o = cR
	p = cS
	q = cT
	r = cU
	goto o
a:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = D
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 48
	m.StepsLeft = b
	return 0
p:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	j = c2
	goto q
r:
	c4 = m.G0
	bn = c4 + -64
	m.G0 = bn
	e = bn
	S = base.B2i32(2 <= uint32(E))
	goto s
t:
	if E != 0 {
		goto Y
	}
	bo = 20113376
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ax = 0
	bq = *(*int32)(unsafe.Add(a, _consts[36]))
	if bq == ax {
		goto aa
	}
	K = bq
	ay = R
ab:
	if K != 0 {
		goto ac
	}
ad:
	az = K
	U = K
	aA = ay
c:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if c9 == 1 {
		goto ae
	}
af:
	if U == 0 {
		goto ag
	}
	bu = U + 328
ah:
	df = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = df
ai:
	bI = az
	h = bp
	bJ = aA
	c = bv
	goto A
Y:
	bo = Q
	goto Z
aa:
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = J
	c6 = base.B2i32(J == 0)
	if J == 0 {
		az = J
		U = ax
		aA = c6
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(J+28)))
	br = base.B2i32(T == 0)
	if T == 0 {
		az = T
		U = ax
		aA = br
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	K = c7
	ay = br
	goto ab
ac:
	bs = *(*int32)(unsafe.Add(a, _consts[39]))
	c8 = base.B2i32(bs == 0)
	if bs == 0 {
		aH = K
		bC = c8
		bD = bp
		bE = ay
		goto x
	}
	goto ad
ae:
	da = *(*int32)(unsafe.Add(a, _consts[22]))
	bt = da + 616
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	if db != 0 {
		bu = bt
		goto ah
	}
	goto af
ag:
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+32)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+328)))
	bv = de
	goto ai
u:
	bx = 0
	dh = m.G1
	if dh == 2 {
		goto aj
	}
	V = E
	aC = bx
	aD = 1
ak:
	dp = m.G1
	if dp == 2 {
		goto al
	}
	aE = bx
am:
	dw = m.G1
	by = 0
	if base.B2i32(dw == by)|base.B2i32(aE == by) != 0 {
		goto an
	}
	aF = V
ao:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aE == 1) != 0 {
		goto ap
	}
aq:
	dB = m.G1
	if dB == 0 {
		goto ar
	}
as:
	dL = m.G1
	if dL == 1 {
		s = E
		t = Q
		u = S
		v = R
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 0
		goto a
	}
	goto v
aj:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aB)))
	dn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	V = dm
	aC = dn
	aD = do
	goto ak
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bB
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bA
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	goto as
al:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aE = dv
	goto am
an:
	m.StepsLeft = b - 1
	dx = Fn10738(m, V, aC, aD)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bA = V
		bB = 0
		goto d
	}
	aF = dx
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5150(m, aF)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dA = m.G1
	if dA == bz {
		bA = aF
		bB = bz
		goto d
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bG = aH
	bH = bC
	goto z
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(c+560)))
	aI = base.B2i32(dQ == 0)
	goto C
D:
	if aI != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bK == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dS
	W = e + 48
	i = bK
	goto E
F:
	X = 0
	dU = m.G1
	if dU == 2 {
		goto at
	}
	aJ = 17010253
	Y = W
	bL = X
	aK = X
	bM = X
au:
	d4 = m.G1
	if d4 == 2 {
		goto av
	}
	aL = X
aw:
	eb = m.G1
	if eb == 0 {
		goto ax
	}
	aN = bL
	aO = bM
ay:
	ec = m.G1
	bO = 0
	if base.B2i32(ec == bO)|base.B2i32(aL == bO) != 0 {
		goto az
	}
	F = aN
aA:
	ef = m.G1
	if ef == 0 {
		goto aB
	}
	aP = aK
aC:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aL == 1) != 0 {
		goto aD
	}
aE:
	ek = m.G1
	if ek == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = 1
	eu = m.G1
	if eu == bW {
		s = W
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bW
		goto a
	}
	Z = bV
	goto G
at:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aJ = dZ
	Y = d3
	bL = d0
	aK = d1
	bM = d2
	goto au
f:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bU
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aO
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 20
	bV = 0
	goto e
av:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aL = ea
	goto aw
ax:
	bN = m.G0
	aM = bN - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = Y
	aN = bN
	aO = aM
	goto ay
az:
	m.StepsLeft = b - 1
	ed = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bS = aN
		bT = aK
		bU = 0
		goto f
	}
	F = ed
	goto aA
aB:
	bP = F + 16
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if eg&32 != 0 {
		goto aG
	}
	bQ = bP
aH:
	aP = bQ
	goto aC
aG:
	eh = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = eh
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn9301(m, F, aP, aJ, Y)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ej = m.G1
	if ej == bR {
		bS = F
		bT = aP
		bU = bR
		goto f
	}
	goto aE
aF:
	m.G0 = aO + 16
	bV = F
	goto e
H:
	aQ = 0
	ew = m.G1
	if ew == 2 {
		goto aI
	}
	aR = h
	aS = Z
	bX = aQ
	bY = aQ
aJ:
	eF = m.G1
	if eF == 2 {
		goto aK
	}
	bZ = aQ
aL:
	eM = m.G1
	if eM == 0 {
		goto aM
	}
	ac = aS
	aT = bX
	aU = bY
aN:
	eP = m.G1
	b0 = 0
	if base.B2i32(eP == b0)|base.B2i32(bZ == b0) != 0 {
		goto aO
	}
	b2 = ac
aP:
	eS = m.G1
	if eS == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e2 = m.G1
	if e2 == 1 {
		s = Z
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 2
		goto a
	}
	aV = b3
	goto I
aI:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aR = eB
	aS = eC
	bX = eE
	bY = eD
	goto aJ
aR:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aT
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	b3 = 0
	goto g
aK:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bZ = eL
	goto aL
aM:
	eN = m.G0
	ab = eN - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	eO = *(*int32)(unsafe.Add(a, _consts[58]))
	ac = eO
	aT = ab + 12
	aU = ab
	goto aN
aO:
	b1 = 1
	m.StepsLeft = b - 1
	eQ = Fn10891(m, aR, ac, b1, aT)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == b1 {
		goto aR
	}
	b2 = eQ
	goto aP
aQ:
	m.G0 = aU + 16
	b3 = b2
	goto g
J:
	b4 = 0
	e4 = m.G1
	if e4 == 2 {
		goto aS
	}
	ae = 17011771
	aX = 120
	b5 = b4
aT:
	fc = m.G1
	if fc == 2 {
		goto aU
	}
	b6 = b4
aV:
	fj = m.G1
	if fj == 0 {
		goto aW
	}
	aY = b5
aX:
	fl = m.G1
	b7 = 0
	if base.B2i32(fl == b7)|base.B2i32(b6 == b7) != 0 {
		goto aY
	}
	b9 = ae
aZ:
	fo = m.G1
	if fo == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fy = m.G1
	if fy == 1 {
		s = aV
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 3
		goto a
	}
	af = ca
	goto K
aS:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	fa = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ae = e9
	aX = fa
	b5 = fb
	goto aT
a1:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b8
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ae
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	ca = 0
	goto h
aU:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	b6 = fi
	goto aV
aW:
	fk = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = fk
	goto aX
aY:
	b8 = 0
	m.StepsLeft = b - 1
	fm = Fn9443(m, aY, ae, aX, b8)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto a1
	}
	b9 = fm
	goto aZ
a0:
	ca = b9
	goto h
L:
	a0 = 0
	fA = m.G1
	if fA == 2 {
		goto a2
	}
	a1 = h
	a2 = af
	cb = a0
	cc = a0
a3:
	fJ = m.G1
	if fJ == 2 {
		goto a4
	}
	cd = a0
a5:
	fQ = m.G1
	if fQ == 0 {
		goto a6
	}
	ai = a2
	a3 = cb
	a4 = cc
a7:
	fT = m.G1
	ce = 0
	if base.B2i32(fT == ce)|base.B2i32(cd == ce) != 0 {
		goto a8
	}
	cg = ai
a9:
	fW = m.G1
	if fW == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f6 = m.G1
	if f6 == 1 {
		s = af
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 4
		goto a
	}
	ci = ch
	goto M
a2:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(ag)))
	fG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a1 = fF
	a2 = fG
	cb = fI
	cc = fH
	goto a3
bb:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a3
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	ch = 0
	goto i
a4:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cd = fP
	goto a5
a6:
	fR = m.G0
	ah = fR - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a2
	fS = *(*int32)(unsafe.Add(a, _consts[58]))
	ai = fS
	a3 = ah + 12
	a4 = ah
	goto a7
a8:
	cf = 1
	m.StepsLeft = b - 1
	fU = Fn10891(m, a1, ai, cf, a3)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == cf {
		goto bb
	}
	cg = fU
	goto a9
ba:
	m.G0 = a4 + 16
	ch = cg
	goto i
N:
	cj = 0
	ak = c + 568
	al = c + 588
	am = e + 24
	an = e + 32
	ao = c + 580
	ap = c + 584
	aq = c + 576
	goto O
Q:
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ga = *(*int32)(unsafe.Add(a, uint32(al)))
	if ga == 0 {
		a5 = G
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cl != gb {
		a5 = G
		goto j
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aq)))
	gd = base.I32_rem_u_s(gc+G, cl)
	a5 = gd
j:
	ar = f9 + a5*104
	cm = 16
	hC = *(*float64)(unsafe.Add(a, uint32(ar+cm)))
	hD = *(*float64)(unsafe.Add(a, uint32(ar+8)))
	hE = *(*int64)(unsafe.Add(a, uint32(ar+92)))
	ge = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ge
	cn = e + cm
	*(*int64)(unsafe.Add(a, uint32(cn))) = hE
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_mul(hD, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = hC
	co = G + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	H = co
	a6 = cn
	goto R
S:
	as = 0
	gg = m.G1
	if gg == 2 {
		goto bc
	}
	a7 = 17004255
	at = e
	cp = as
	a8 = as
	cq = as
bd:
	gr = m.G1
	if gr == 2 {
		goto be
	}
	a9 = as
bf:
	gy = m.G1
	if gy == 0 {
		goto bg
	}
	bb = cp
	bc = cq
bh:
	gz = m.G1
	cs = 0
	if base.B2i32(gz == cs)|base.B2i32(a9 == cs) != 0 {
		goto bi
	}
	I = bb
bj:
	gC = m.G1
	if gC == 0 {
		goto bk
	}
	bd = a8
bl:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(a9 == 1) != 0 {
		goto bm
	}
bn:
	gH = m.G1
	if gH == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		s = H
		t = a6
		u = h
		v = i
		w = ak
		x = al
		y = am
		z = an
		A = ao
		B = ap
		C = aq
		D = 5
		goto a
	}
	be = cz
	goto T
bc:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	gm = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a7 = gl
	at = gq
	cp = gm
	a8 = gn
	cq = gp
	goto bd
l:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cy
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bc
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	cz = 0
	goto k
be:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	a9 = gx
	goto bf
bg:
	cr = m.G0
	ba = cr - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = at
	bb = cr
	bc = ba
	goto bh
bi:
	m.StepsLeft = b - 1
	gA = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		cw = bb
		cx = a8
		cy = 0
		goto l
	}
	I = gA
	goto bj
bk:
	ct = I + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if gD&32 != 0 {
		goto bp
	}
	cu = ct
bq:
	bd = cu
	goto bl
bp:
	gE = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = gE
	goto bq
bm:
	m.StepsLeft = b - 1
	Fn9301(m, I, bd, a7, at)
	a = m.M
	b = m.StepsLeft
	cv = 1
	gG = m.G1
	if gG == cv {
		cw = I
		cx = bd
		cy = cv
		goto l
	}
	goto bn
bo:
	m.G0 = bc + 16
	cz = I
	goto k
U:
	bf = 0
	gT = m.G1
	if gT == 2 {
		goto br
	}
	bg = h
	bh = be
	cA = bf
	cB = bf
bs:
	g2 = m.G1
	if g2 == 2 {
		goto bt
	}
	cC = bf
bu:
	g9 = m.G1
	if g9 == 0 {
		goto bv
	}
	bi = bh
	bj = cA
	bk = cB
bw:
	hc = m.G1
	cD = 0
	if base.B2i32(hc == cD)|base.B2i32(cC == cD) != 0 {
		goto bx
	}
by:
	hf = m.G1
	if hf == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hp = m.G1
	if hp == 1 {
		s = H
		t = be
		u = h
		v = i
		w = ak
		x = al
		y = am
		z = an
		A = ao
		B = ap
		C = aq
		D = 6
		goto a
	}
	goto V
br:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(au)))
	gZ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bg = gY
	bh = gZ
	cA = g1
	cB = g0
	goto bs
bA:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bg
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bj
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 16
	goto m
bt:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	cC = g8
	goto bu
bv:
	ha = m.G0
	av = ha - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bh
	hb = *(*int32)(unsafe.Add(a, _consts[58]))
	bi = hb
	bj = av + 12
	bk = av
	goto bw
bx:
	cE = 1
	m.StepsLeft = b - 1
	hd = Fn10891(m, bg, bi, cE, bj)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == cE {
		goto bA
	}
	goto by
bz:
	m.G0 = bk + 16
	goto m
W:
	hr = base.B2i32(H != i)
	if H != i {
		G = H
		ck = hr
		goto P
	}
	goto b
X:
	m.G0 = e - -64
	m.StepsLeft = b
	return 2
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bO, bP, bQ, bR, bS, p, bT, bU, bV, bW, bX, bY, x, q, h int32
	var aN, aO, aP, bZ, b0, b1, b2, b3, b4, b5, c, b6, b7, Y, aQ, Z int32
	var b8, b9, aa, aR, n, ab, y, ca, aS, cb, aT, aU, cc, cd, ce, cf int32
	var cg, F, ch, ci, cj, ck, ac, G, z, aV, cl, cm, cn, co, cp, cq int32
	var cr, aW, cs, ct, r, aX, aY, ad, ae, H, cu, aZ, cv, cw, a0, cx int32
	var cy, cz, cA, cB, cC, cD, I, cE, cF, cG, a1, cH, af, cI, j, cJ int32
	var ag, s, cK, a2, cL, a3, cM, cN, A, cO, l, ah, cP, a4, ai, J int32
	var aj, cQ, a5, cR, cS, cT, cU, cV, ak, cW, cX, cY, K, al, a6, cZ int32
	var c0, c1, c2, c3, c4, c5, a7, c6, c7, a8, t, c8, a9, ba, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, am, dj, dk, dl, dm, dn, bb, bc int32
	var k, do, L, dp, dq, dr, ds, bd, N, dt, du, dv, i, dw, be, dx int32
	var bf, bg, an, dy, ao, dz, dA, dB, dC, dD, ap, dE, dF, dG, B, bh int32
	var bi, dH, dI, dJ, dK, dL, dM, dN, bj, dO, bk, dP, O, P, dQ, bl int32
	var aq, dR, dS, o, dT, ar, bm, dU, bn, bo, dV, dW, dX, dY, dZ, d0 int32
	var as, d1, d2, d3, bp, d4, bq, C, Q, R, d5, u, D, E, d6, d7 int32
	var d8, br, at, au, d9, ea, S, eb, ec, ed, av, T, U, ee, aw, ef int32
	var eg, eh, ei, ej, bs, ek, el, bt, bu, em, en, eo, ep, eq, er, es int32
	var bv, et, eu, ax, bw, ay, az, ev, bx, ew, ex, ey, ez, eA, eB, eC int32
	var eD, by, eE, eF, eG, eH, eI, eJ, V, eK, eL, eM, bz, aA, aB, eN int32
	var eO, W, eP, bA, eQ, eR, eS, eT, eU, bB, eV, eW, X, aC, eX, eY int32
	var eZ, e0, e1, e2, e3, aD, e4, bC, e5, e6, aE, e7, bD, e8, e9, bE int32
	var bF, fa, fb, fc, fd, fe, ff, bG, fg, fh, fi, fj, fk, aF, aG, aH int32
	var fl, aI, fm, fn, fo, fp, fq, bH, fr, fs, bI, bJ, ft, fu, fv, fw int32
	var fx, fy, fz, bK, fA, fB, aJ, bL, aK, aL, fC, bM, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, bN, fL, fM, fN, fO, fP, fQ, aM, fR, fS, fT, d int32
	var e, f, g, fU, fV, fW, fX, fY, fZ, v, f0, f1, f2 int32
	var f3 int64
	w = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	x = l0
	q = l1
	h = l2
	aN = w
	aO = w
	aP = w
k:
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	c = w
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	aR = w
	n = aN
	ab = aO
	y = aP
o:
	ca = m.G1
	aS = 0
	if aR&base.B2i32(ca == aS) == aS {
		goto p
	}
	j = x
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	s = n
s:
	cK = m.G1
	if s != 0 {
		goto t
	}
	a2 = 1
u:
	if a2 != 0 {
		goto v
	}
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	l = j
	ah = s
y:
	cP = m.G1
	if cP|ah == 0 {
		goto z
	}
	J = h
	aj = ah
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
C:
	dn = m.G1
	if dn != 0 {
		goto D
	}
	bb = y
E:
	bc = J
	k = bb
F:
	do = m.G1
	if do != 0 {
		goto G
	}
	L = base.B2i32(q&1 == 0)
H:
	dp = m.G1
	if L|dp != 0 {
		goto I
	}
	N = q >> 1
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(c == 4) != 0 {
		goto K
	}
	i = N
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	an = l
N:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(c == 5) != 0 {
		goto O
	}
	bq = an
P:
	C = bq
	Q = i
	R = k
b:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	u = C
	D = Q
	E = R
c:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 6) != 0 {
		goto R
	}
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	br = u
	at = D
	au = E
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	S = br
W:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(c == 7) != 0 {
		goto X
	}
Y:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	av = S
	T = at
	U = au
aa:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
ac:
	eI = m.G1
	if eI == 0 {
		goto ad
	}
	V = av
ae:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 9) != 0 {
		goto af
	}
ag:
	eM = m.G1
	if eM == 0 {
		goto ah
	}
	bz = V
	aA = T
	aB = U
ai:
	eN = m.G1
	if eN == 0 {
		goto aj
	}
	W = bz
ak:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 10) != 0 {
		goto al
	}
am:
	fk = m.G1
	if fk == 0 {
		goto an
	}
	aF = W
	aG = aA
	aH = aB
ao:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(c == 11) != 0 {
		goto ap
	}
aq:
	fP = m.G1
	if fP == 0 {
		goto ar
	}
	aM = aF
as:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 12) != 0 {
		goto at
	}
au:
	fT = m.G1
	if fT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	x = bT
	q = bU
	h = bV
	aN = bW
	aO = bY
	aP = bX
	goto k
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = g
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ab
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 24
	m.StepsLeft = b
	return 0
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	c = b5
	goto m
n:
	b7 = m.G0
	Y = b7 - 16
	m.G0 = Y
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z+248)))
	if b8 == 0 {
		goto aw
	}
	aa = 2
ax:
	aR = base.B2i32(aa == 2)
	n = aa
	ab = Z
	y = Y
	goto o
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z+244)))
	aa = b9
	goto ax
p:
	cb = m.G1
	aT = 0
	if base.B2i32(cb == aT)|base.B2i32(c == aT) != 0 {
		goto ay
	}
	af = x
az:
	cI = m.G1
	if cI == 0 {
		C = af
		Q = h
		R = n
		goto b
	}
	j = af
	goto q
ay:
	aU = 0
	cc = m.G1
	if cc == 2 {
		goto aA
	}
	ac = n
	G = x
	z = q
	aV = aU
aB:
	cl = m.G1
	if cl == 2 {
		goto aC
	}
	aW = aU
aD:
	cs = m.G1
	if cs == 0 {
		goto aE
	}
	ad = ac
	ae = z
	H = aV
aF:
	cu = m.G1
	aZ = 0
	if base.B2i32(cu == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aG
	}
	a0 = ae
aH:
	cx = m.G1
	if cx == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cH = m.G1
	if cH == 1 {
		d = x
		e = h
		f = n
		g = 0
		goto a
	}
	af = a1
	goto az
aA:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ac = ch
	G = ci
	z = cj
	aV = ck
	goto aB
aJ:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	a1 = 0
	goto d
aC:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aW = cr
	goto aD
aE:
	ct = m.G0
	r = ct - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	aX = 1
	aY = z >> (uint(aX) % 32)
	ad = (0 - z&aX) & aY
	ae = aY
	H = r
	goto aF
aG:
	m.StepsLeft = b - 1
	cv = Fn10094(m, G, 4265, H, ad)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aJ
	}
	a0 = cv
	goto aH
aI:
	m.G0 = H + 16
	a1 = a0
	goto d
r:
	if j == 0 {
		u = j
		D = h
		E = n
		goto c
	}
	if j&3 != 0 {
		u = j
		D = h
		E = n
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag&2048 != 0 {
		u = j
		D = h
		E = ag
		goto c
	}
	s = base.B2i32(ag&16415 != 16389)
	goto s
t:
	a2 = cK
	goto u
v:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(c == 1) != 0 {
		goto aK
	}
aL:
	goto w
aK:
	m.StepsLeft = b - 1
	Fn9456(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cM = m.G1
	if cM == a3 {
		d = j
		e = h
		f = s
		g = a3
		goto a
	}
	goto aL
x:
	A = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if A == 0 {
		br = A
		at = h
		au = s
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cO < 0 {
		av = A
		T = h
		U = s
		goto aa
	}
	l = A
	ah = base.B2i32(h&-9 != 2)
	goto y
z:
	a4 = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if ai == 2 {
		bc = ai
		k = a4
		goto F
	}
	J = ai
	aj = a4
	goto A
B:
	a5 = 0
	cR = m.G1
	if cR == 2 {
		goto aM
	}
	K = y
	al = J
	a6 = a5
aN:
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	a7 = a5
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
	t = a6
aR:
	c8 = m.G1
	a9 = 0
	if base.B2i32(c8 == a9)|base.B2i32(a7 == a9) != 0 {
		goto aS
	}
aT:
	da = m.G1
	if da == 0 {
		goto aU
	}
e:
	dm = m.G1
	if dm == 1 {
		d = l
		e = J
		f = aj
		g = 2
		goto a
	}
	goto C
aM:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	K = cW
	al = cX
	a6 = cY
	goto aN
aV:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(am))) = K
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = t
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	goto e
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a7 = c5
	goto aP
aQ:
	c7 = m.G0
	a8 = c7 - 16
	m.G0 = a8
	t = a8
	goto aR
aS:
	ba = 1
	m.StepsLeft = b - 1
	Fn10273(m, t, al, ba)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == ba {
		goto aV
	}
	goto aT
aU:
	db = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f3 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(K))) = f3
	dc = base.I32_div_s(db, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_s(dc)
	m.G0 = t + 16
	goto e
D:
	bb = aj
	goto E
G:
	L = bc
	goto H
I:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 3) != 0 {
		goto aW
	}
	bd = L
aX:
	N = bd
	goto J
aW:
	m.StepsLeft = b - 1
	dr = Fn7346(m, q)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		d = l
		e = L
		f = k
		g = 3
		goto a
	}
	bd = dr
	goto aX
K:
	m.StepsLeft = b - 1
	du = Fn10130(m, ab, l, N, k)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		d = l
		e = N
		f = k
		g = 4
		goto a
	}
	i = du
	goto L
M:
	if i < 0 {
		bz = l
		aA = i
		aB = k
		goto ai
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	dx = base.B2i32(be < 0)
	if be < 0 {
		aF = dx
		aG = i
		aH = k
		goto ao
	}
	if i == 0 {
		goto aY
	}
	bf = base.B2i32(1073741823 < uint32(i))
	if bf == 0 {
		goto aZ
	}
	an = bf
	goto N
aY:
	C = 0
	Q = i
	R = k
	goto b
aZ:
	bg = 1
	C = i<<(uint(bg)%32) | bg
	Q = i
	R = k
	goto b
O:
	ao = 0
	dz = m.G1
	if dz == 2 {
		goto a0
	}
	B = i
	bh = ao
	bi = ao
a1:
	dH = m.G1
	if dH == 2 {
		goto a2
	}
	bj = ao
a3:
	dO = m.G1
	if dO == 0 {
		goto a4
	}
	O = bh
	P = bi
a5:
	dQ = m.G1
	bl = 0
	if base.B2i32(dQ == bl)|base.B2i32(bj == bl) != 0 {
		goto a6
	}
	o = O
a7:
	dT = m.G1
	if dT == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d4 = m.G1
	if d4 == 1 {
		d = an
		e = i
		f = k
		g = 5
		goto a
	}
	bq = bp
	goto P
a0:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	B = dE
	bh = dF
	bi = dG
	goto a1
a9:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(as))) = B
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = P
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bp = 0
	goto f
a2:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bj = dN
	goto a3
a4:
	bk = B >> 31
	dP = *(*int32)(unsafe.Add(a, _consts[66]))
	O = dP
	P = bk ^ B - bk
	goto a5
a6:
	aq = 1
	m.StepsLeft = b - 1
	dR = Fn4117(m, O, aq, aq)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == aq {
		goto a9
	}
	o = dR
	goto a7
a8:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar&16384 != 0 {
		goto ba
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = P
	bn = ar
	bo = 1
bb:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bo
	if B < 0 {
		goto bc
	}
bd:
	bp = o
	goto f
ba:
	bm = ar&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	bn = bm
	bo = P
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(o))) = bn & -8193
	goto bd
Q:
	m.G0 = y + 16
	m.StepsLeft = b
	return C
R:
	m.StepsLeft = b - 1
	Fn5120(m, u)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		d = u
		e = D
		f = E
		g = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ea = *(*int32)(unsafe.Add(a, _consts[59]))
	S = ea
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, S, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		d = S
		e = at
		f = au
		g = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aw = 0
	ef = m.G1
	if ef == 2 {
		goto be
	}
	bt = aw
	bu = aw
bf:
	em = m.G1
	if em == 2 {
		goto bg
	}
	bv = aw
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	ay = bt
	az = bu
bj:
	ev = m.G1
	bx = 0
	if base.B2i32(ev == bx)|base.B2i32(bv == bx) != 0 {
		goto bk
	}
bl:
	ex = m.G1
	if ex == 0 {
		goto bm
	}
g:
	eH = m.G1
	if eH == 1 {
		d = av
		e = T
		f = U
		g = 8
		goto a
	}
	goto ac
be:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bs)))
	el = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = el
	bu = ek
	goto bf
bn:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(by))) = az
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = ay
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto g
bg:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bv = es
	goto bh
bi:
	eu = m.G0
	ax = eu - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	bw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bw
	ay = bw
	az = ax
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn10083(m, ay)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bn
	}
	goto bl
bm:
	m.G0 = az + 16
	goto g
ad:
	eJ = *(*int32)(unsafe.Add(a, _consts[59]))
	V = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4979(m, V, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		d = V
		e = T
		f = U
		g = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eO = *(*int32)(unsafe.Add(a, _consts[64]))
	W = eO
	goto ak
al:
	bA = 0
	eQ = m.G1
	if eQ == 2 {
		goto bo
	}
	X = W
	aC = bA
bp:
	eX = m.G1
	if eX == 2 {
		goto bq
	}
	aD = bA
br:
	e4 = m.G1
	bC = 0
	if base.B2i32(e4 == bC)|base.B2i32(aD == bC) != 0 {
		goto bs
	}
	aE = X
bt:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aD == 1) != 0 {
		goto bu
	}
bv:
	e9 = m.G1
	if e9 == 0 {
		goto bw
	}
bx:
	fj = m.G1
	if fj == 1 {
		d = W
		e = aA
		f = aB
		g = 10
		goto a
	}
	goto am
bo:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bB)))
	eW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	X = eV
	aC = eW
	goto bp
h:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bF
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bE
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aC
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	goto bx
bq:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aD = e3
	goto br
bs:
	m.StepsLeft = b - 1
	e5 = Fn5105(m, X, aC)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bE = X
		bF = 0
		goto h
	}
	aE = e5
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5150(m, aE)
	a = m.M
	b = m.StepsLeft
	bD = 1
	e8 = m.G1
	if e8 == bD {
		bE = aE
		bF = bD
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aI = 0
	fm = m.G1
	if fm == 2 {
		goto by
	}
	bI = aI
	bJ = aI
bz:
	ft = m.G1
	if ft == 2 {
		goto bA
	}
	bK = aI
bB:
	fA = m.G1
	if fA == 0 {
		goto bC
	}
	aK = bI
	aL = bJ
bD:
	fC = m.G1
	bM = 0
	if base.B2i32(fC == bM)|base.B2i32(bK == bM) != 0 {
		goto bE
	}
bF:
	fE = m.G1
	if fE == 0 {
		goto bG
	}
i:
	fO = m.G1
	if fO == 1 {
		d = aF
		e = aG
		f = aH
		g = 11
		goto a
	}
	goto aq
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	fs = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = fs
	bJ = fr
	goto bz
bH:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aL
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aK
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	goto i
bA:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bK = fz
	goto bB
bC:
	fB = m.G0
	aJ = fB - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	bL = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bL
	aK = bL
	aL = aJ
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10083(m, aK)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bH
	}
	goto bF
bG:
	m.G0 = aL + 16
	goto i
ar:
	fQ = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = fQ
	goto as
at:
	m.StepsLeft = b - 1
	Fn4979(m, aM, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = aM
		e = aG
		f = aH
		g = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b3, b4, b5, b6, b7, g, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, v, w, D, ah, G, aO, aP, aQ, H, I, ci, cj, ck, cl, cm int32
	var cn, co, h, cp, cq, E, aR, aS, c, ai, z, cr, aT, aU, cs, ct int32
	var cu, cv, cw, cx, cy, aj, cz, cA, cB, cC, cD, cE, cF, cG, aV, aW int32
	var cH, cI, aX, cJ, cK, cL, cM, cN, cO, aY, cP, cQ, cR, cS, cT, aZ int32
	var cU, J, cV, cW, a0, cX, cY, cZ, c0, c1, c2, c3, ak, c4, c5, c6 int32
	var c7, c8, c9, da, db, a1, a2, dc, dd, K, de, df, dg, dh, di, dj int32
	var a3, dk, dl, dm, dn, do, a4, a5, dp, x, dq, dr, a6, j, k, ds int32
	var dt, du, dv, dw, dx, dy, a7, dz, dA, al, L, dB, dC, dD, dE, dF int32
	var dG, dH, a8, dI, dJ, a9, dK, ba, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bb, dT, dU, dV, dW, dX, dY, bc, am, dZ, bd, y, d0, u, d1, d2 int32
	var d3, A, d4, be, an, B, d5, ao, N, bf, bg, bh, bi, d6, d7, d8 int32
	var O, F, d9, ea, eb, bj, ec, ap, P, Q, ed, aq, ee, ef, eg, eh int32
	var ei, ar, ej, ek, el, d, bk, bl, em, en, eo, ep, eq, er, es, as int32
	var et, eu, ev, ew, ex, ey, ez, bm, eA, bn, eB, bo, R, S, eC, eD int32
	var T, eE, bp, eF, bq, eG, br, at, au, eH, eI, av, eJ, bs, eK, bt int32
	var bu, bv, bw, eL, eM, eN, eO, eP, eQ, aw, eR, eS, eT, eU, eV, bx int32
	var U, V, eW, W, eX, ax, eY, eZ, e0, e1, e2, ay, e3, e4, e5, e int32
	var by, bz, e6, e7, e8, e9, fa, fb, fc, az, fd, fe, ff, fg, fh, fi int32
	var fj, bA, fk, bB, fl, bC, X, Y, fm, fn, Z, fo, bD, fp, bE, fq int32
	var bF, aA, aB, fr, fs, aC, ft, bG, fu, bH, bI, bJ, bK, fv, fw, fx int32
	var fy, fz, fA, aD, fB, fC, fD, fE, fF, fG, aa, fH, fI, fJ, bL, aE int32
	var ab, fK, ac, fL, aF, fM, fN, fO, fP, fQ, aG, fR, fS, fT, f, bM int32
	var bN, fU, fV, fW, fX, fY, fZ, f0, aH, f1, f2, f3, f4, f5, f6, f7 int32
	var bO, f8, bP, f9, bQ, ad, ae, ga, gb, af, gc, bR, gd, bS, ge, bT int32
	var aI, aJ, gf, gg, aK, gh, bU, gi, bV, bW, bX, bY, gj, gk, gl, gm int32
	var gn, gp, aL, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, aM int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, bZ, gK, gL, gM, gN, gO, gP, gQ int32
	var b0, gR, gS, gT, gU, gV, gW, gX, l, n, o, p, q, r, s, t int32
	var gY, gZ, g0, g1, g2, g3, i, g4, g5, g6 int32
	var g7, ag, b1, b2, aN, g8, g9 int64
	C = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	v = l0
	w = l1
	D = l2
	ah = l3
	ag = l4
	G = l5
	aO = C
	aP = C
	aQ = C
	H = C
	I = C
n:
	ci = m.G1
	if ci == 2 {
		goto o
	}
	h = C
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	c = aO
	ai = aP
	z = aQ
r:
	cr = m.G1
	aT = 0
	if base.B2i32(cr == aT)|base.B2i32(h == aT) != 0 {
		goto s
	}
	J = ai
t:
	cV = m.G1
	if cV == 0 {
		goto u
	}
v:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	x = J
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	j = H
	k = I
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
F:
	dY = m.G1
	if dY != 0 {
		goto G
	}
	bc = 1
H:
	am = bc
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
K:
	y = am
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	u = D
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	A = x
P:
	d4 = m.G1
	if d4 == 0 {
		goto Q
	}
	an = v
	B = w
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	O = an
	F = B
T:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	bj = O
V:
	ec = m.G1
	if ec == 0 {
		goto W
	}
	P = bj
	Q = A
X:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	bx = P
	U = F
	V = Q
ab:
	eW = m.G1
	if eW != 0 {
		goto ac
	}
	W = c + 40
ad:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	fF = m.G1
	if fF == 0 {
		goto ag
	}
	aa = W
ah:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	fJ = m.G1
	if fJ == 0 {
		goto ak
	}
	bL = aa
	aE = U
	ab = V
al:
	fK = m.G1
	if fK != 0 {
		goto am
	}
	ac = c + 40
an:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(h == 9) != 0 {
		goto aq
	}
ar:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 48
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g7 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = b8
	w = ch
	D = b9
	ah = ca
	ag = g7
	G = cb
	aO = cc
	aP = cd
	aQ = ce
	H = cf
	I = cg
	goto n
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = t
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 48
	m.StepsLeft = b
	return 0
o:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	h = co
	goto p
q:
	cq = m.G0
	E = cq - 208
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+204)) = v
	aR = E + 40
	aS = 0
	base.MemoryFill(m, aR, aS, int32(160))
	c = E
	ai = aR
	z = aS
	goto r
s:
	aU = 0
	cs = m.G1
	if cs == 2 {
		goto at
	}
	aj = aU
au:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto av
	}
	aV = aU
aw:
	if base.B2i32(cz == 0)|base.B2i32(aV == 0) != 0 {
		goto ax
	}
	aX = aj
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cU = m.G1
	if cU == 1 {
		l = v
		n = w
		o = D
		p = ai
		q = z
		r = H
		s = I
		t = 0
		goto a
	}
	J = aZ
	goto t
at:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aj = cy
	goto au
aA:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aY
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aY
	aZ = 0
	goto e
av:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aV = cG
	goto aw
ax:
	aW = 1
	m.StepsLeft = b - 1
	cH = Fn5554(m, aW, 12)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aW {
		goto aA
	}
	aX = cH
	goto ay
az:
	aZ = aX
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	goto v
w:
	a0 = 0
	cX = m.G1
	if cX == 2 {
		goto aB
	}
	ak = a0
aC:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	a1 = a0
aE:
	if base.B2i32(c4 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aF
	}
	K = ak
aG:
	de = m.G1
	if de == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	dp = m.G1
	if dp == a5 {
		l = v
		n = w
		o = D
		p = J
		q = z
		r = H
		s = I
		t = a5
		goto a
	}
	x = a4
	goto x
aB:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ak = c3
	goto aC
aI:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a3
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ak
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + a3
	a4 = 0
	goto f
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a1 = db
	goto aE
aF:
	a2 = 1
	m.StepsLeft = b - 1
	dc = Fn5554(m, a2, 52)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == a2 {
		goto aI
	}
	K = dc
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	a4 = K
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	dr = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	a6 = base.I32_extend16_s(dr<<8) >> 14
	j = a6 + 1
	k = a6
	goto z
A:
	switch j {
	case 0:
		y = z
		goto L
	case 1:
		am = z
		goto I
	case 2:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto B
C:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	al = 16905489
	L = c
aK:
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	a8 = 0
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
aO:
	dK = m.G1
	ba = 0
	if base.B2i32(dK == ba)|base.B2i32(a8 == ba) != 0 {
		goto aP
	}
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
aS:
	dW = m.G1
	if dW == 1 {
		l = v
		n = w
		o = D
		p = x
		q = z
		r = j
		s = k
		t = 2
		goto a
	}
	goto D
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(a7)))
	dA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	al = dz
	L = dA
	goto aK
aT:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = al
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = L
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto aS
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a8 = dH
	goto aM
aN:
	dJ = m.G0
	a9 = dJ - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = L
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5007(m, al, L)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bc = z
	goto H
J:
	if am != 0 {
		goto aU
	}
	bd = -1
aV:
	*(*uint8)(unsafe.Add(a, uint32(x+45))) = uint8(bd)
	goto K
aU:
	bd = 1
	goto aV
M:
	*(*int32)(unsafe.Add(a, uint32(x+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(x+16))) = D
	u = c + 40
	goto N
O:
	m.StepsLeft = b - 1
	d2 = Fn6794(m, u, v, w, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		l = v
		n = w
		o = u
		p = x
		q = y
		r = j
		s = k
		t = 3
		goto a
	}
	A = d2
	goto P
Q:
	be = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = base.B2i32(be == 0)
	B = be
	goto R
S:
	if an == 0 {
		goto aW
	}
aX:
	d7 = base.B2i32(A != 2)
	if A != 2 {
		bL = d7
		aE = B
		ab = A
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	O = d8
	F = c + 32
	goto T
aW:
	ao = *(*int32)(unsafe.Add(a, uint32(B+180)))
	N = *(*int32)(unsafe.Add(a, uint32(B+176)))
	if ao != N {
		goto aY
	}
	bh = N
aZ:
	bi = *(*int32)(unsafe.Add(a, uint32(B+172)))
	m.StepsLeft = b - 1
	b1 = Fn12184(m, bi, bh-bi)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	if uint64(b2) < uint64(b1) {
		goto a0
	}
	aN = b2
a1:
	d6 = base.B2i32(aN != ag)
	if aN != ag {
		bx = d6
		U = B
		V = A
		goto ab
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	bf = Fn11792(m, ao, 10, N-ao)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto a2
	}
	bg = N
a3:
	bh = bg
	goto aZ
a2:
	bg = bf + 1
	goto a3
a0:
	aN = b1
	goto a1
U:
	m.StepsLeft = b - 1
	ea = Fn11615(m, O, 3351, F)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		l = O
		n = F
		o = u
		p = A
		q = y
		r = j
		s = k
		t = 4
		goto a
	}
	bj = ea
	goto V
W:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 200
	P = c + 40
	Q = ap
	goto X
a4:
	m.StepsLeft = b - 1
	Fn6798(m, c+16, c+72, ap)
	a = m.M
	b = m.StepsLeft
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = g9
	goto a5
Y:
	aq = 0
	ee = m.G1
	if ee == 2 {
		goto a6
	}
	d = P
	bk = aq
	bl = aq
a7:
	em = m.G1
	if em == 2 {
		goto a8
	}
	as = aq
a9:
	et = m.G1
	if et == 0 {
		goto ba
	}
	R = bk
	S = bl
bb:
	eC = m.G1
	if eC == 0 {
		goto bc
	}
	T = S
bd:
	eE = m.G1
	bp = 0
	if base.B2i32(eE == bp)|base.B2i32(as == bp) != 0 {
		goto be
	}
bf:
	bq = T
bg:
	eG = m.G1
	if eG == 0 {
		goto bh
	}
	at = R
	au = bq
bi:
	eH = m.G1
	if eH == 0 {
		goto bj
	}
	av = d
bk:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(as == 1) != 0 {
		goto bl
	}
b:
	eU = m.G1
	if eU == 1 {
		l = P
		n = F
		o = u
		p = Q
		q = y
		r = j
		s = k
		t = 5
		goto a
	}
	goto Z
a6:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ar)))
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	d = ej
	bk = el
	bl = ek
	goto a7
g:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bw
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bu
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	goto b
a8:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	as = es
	goto a9
ba:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d+152))))
	if eu != 1 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d+116)))
	ew = *(*int32)(unsafe.Add(a, uint32(d+72)))
	m.StepsLeft = b - 1
	ex = Fn11830(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, ev, ex<<2)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if ey != 1 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d+120)))
	m.StepsLeft = b - 1
	Fn5643(m, ez)
	a = m.M
	b = m.StepsLeft
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bm != 0 {
		goto bm
	}
bn:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn11506(m, eA)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bn != 0 {
		goto bo
	}
bp:
	eB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn11762(m, eB)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(d+28)))
	R = bo
	S = base.B2i32(bo == 0)
	goto bb
bm:
	m.StepsLeft = b - 1
	Fn11872(m, bm)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn12164(m, bn)
	a = m.M
	b = m.StepsLeft
	goto bp
bc:
	if S != 0 {
		bq = S
		goto bg
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	T = eD
	goto bd
be:
	m.StepsLeft = b - 1
	Fn9471(m, T, R)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bt = d
		bu = R
		bv = T
		bw = 0
		goto g
	}
	goto bf
bh:
	br = *(*int32)(unsafe.Add(a, uint32(d+20)))
	at = br
	au = base.B2i32(br == 0)
	goto bi
bj:
	if au != 0 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = eI
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn9471(m, av, at)
	a = m.M
	b = m.StepsLeft
	bs = 1
	eK = m.G1
	if eK == bs {
		bt = av
		bu = at
		bv = au
		bw = bs
		goto g
	}
	goto b
aa:
	m.G0 = c + 208
	m.StepsLeft = b
	return base.B2i32(Q != 0)
ac:
	W = bx
	goto ad
ae:
	ax = 0
	eY = m.G1
	if eY == 2 {
		goto bq
	}
	e = W
	by = ax
	bz = ax
br:
	e6 = m.G1
	if e6 == 2 {
		goto bs
	}
	az = ax
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	X = by
	Y = bz
bv:
	fm = m.G1
	if fm == 0 {
		goto bw
	}
	Z = Y
bx:
	fo = m.G1
	bD = 0
	if base.B2i32(fo == bD)|base.B2i32(az == bD) != 0 {
		goto by
	}
bz:
	bE = Z
bA:
	fq = m.G1
	if fq == 0 {
		goto bB
	}
	aA = X
	aB = bE
bC:
	fr = m.G1
	if fr == 0 {
		goto bD
	}
	aC = e
bE:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(az == 1) != 0 {
		goto bF
	}
c:
	fE = m.G1
	if fE == 1 {
		l = W
		n = U
		o = u
		p = V
		q = y
		r = j
		s = k
		t = 6
		goto a
	}
	goto af
bq:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e = e3
	by = e5
	bz = e4
	goto br
i:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bK
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bI
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 12
	goto c
bs:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	az = fc
	goto bt
bu:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e+152))))
	if fe != 1 {
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e+116)))
	fg = *(*int32)(unsafe.Add(a, uint32(e+72)))
	m.StepsLeft = b - 1
	fh = Fn11830(m, fg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, ff, fh<<2)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e+128))))
	if fi != 1 {
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e+120)))
	m.StepsLeft = b - 1
	Fn5643(m, fj)
	a = m.M
	b = m.StepsLeft
j:
	bA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bA != 0 {
		goto bG
	}
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn11506(m, fk)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bB != 0 {
		goto bI
	}
bJ:
	fl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn11762(m, fl)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e+28)))
	X = bC
	Y = base.B2i32(bC == 0)
	goto bv
bG:
	m.StepsLeft = b - 1
	Fn11872(m, bA)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn12164(m, bB)
	a = m.M
	b = m.StepsLeft
	goto bJ
bw:
	if Y != 0 {
		bE = Y
		goto bA
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Z = fn
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9471(m, Z, X)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bH = e
		bI = X
		bJ = Z
		bK = 0
		goto i
	}
	goto bz
bB:
	bF = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aA = bF
	aB = base.B2i32(bF == 0)
	goto bC
bD:
	if aB != 0 {
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = fs
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn9471(m, aC, aA)
	a = m.M
	b = m.StepsLeft
	bG = 1
	fu = m.G1
	if fu == bG {
		bH = aC
		bI = aA
		bJ = aB
		bK = bG
		goto i
	}
	goto c
ag:
	fG = *(*int32)(unsafe.Add(a, _consts[68]))
	aa = fG
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 16902753, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		l = aa
		n = U
		o = u
		p = V
		q = y
		r = j
		s = k
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ac = bL
	goto an
ao:
	aF = 0
	fM = m.G1
	if fM == 2 {
		goto bK
	}
	f = ac
	bM = aF
	bN = aF
bL:
	fU = m.G1
	if fU == 2 {
		goto bM
	}
	aH = aF
bN:
	f1 = m.G1
	if f1 == 0 {
		goto bO
	}
	ad = bM
	ae = bN
bP:
	ga = m.G1
	if ga == 0 {
		goto bQ
	}
	af = ae
bR:
	gc = m.G1
	bR = 0
	if base.B2i32(gc == bR)|base.B2i32(aH == bR) != 0 {
		goto bS
	}
bT:
	bS = af
bU:
	ge = m.G1
	if ge == 0 {
		goto bV
	}
	aI = ad
	aJ = bS
bW:
	gf = m.G1
	if gf == 0 {
		goto bX
	}
	aK = f
bY:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(aH == 1) != 0 {
		goto bZ
	}
d:
	gt = m.G1
	if gt == 1 {
		l = ac
		n = aE
		o = u
		p = ab
		q = y
		r = j
		s = k
		t = 8
		goto a
	}
	goto ap
bK:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(aG)))
	fS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f = fR
	bM = fT
	bN = fS
	goto bL
k:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = bY
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bW
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	goto d
bM:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aH = f0
	goto bN
bO:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+152))))
	if f2 != 1 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f+116)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f+72)))
	m.StepsLeft = b - 1
	f5 = Fn11830(m, f4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, f3, f5<<2)
	a = m.M
	b = m.StepsLeft
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if f6 != 1 {
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn5643(m, f7)
	a = m.M
	b = m.StepsLeft
l:
	bO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bO != 0 {
		goto b0
	}
b1:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn11506(m, f8)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bP != 0 {
		goto b2
	}
b3:
	f9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn11762(m, f9)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ad = bQ
	ae = base.B2i32(bQ == 0)
	goto bP
b0:
	m.StepsLeft = b - 1
	Fn11872(m, bO)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn12164(m, bP)
	a = m.M
	b = m.StepsLeft
	goto b3
bQ:
	if ae != 0 {
		bS = ae
		goto bU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(f+24)))
	af = gb
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn9471(m, af, ad)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		bV = f
		bW = ad
		bX = af
		bY = 0
		goto k
	}
	goto bT
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aI = bT
	aJ = base.B2i32(bT == 0)
	goto bW
bX:
	if aJ != 0 {
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aK = gg
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn9471(m, aK, aI)
	a = m.M
	b = m.StepsLeft
	bU = 1
	gi = m.G1
	if gi == bU {
		bV = aK
		bW = aI
		bX = aJ
		bY = bU
		goto k
	}
	goto d
aq:
	gv = m.G1
	if gv == 2 {
		goto b4
	}
	aM = ab
b5:
	gC = m.G1
	gD = m.G1
	if gD == 2 {
		goto b6
	}
	bZ = 0
b7:
	if base.B2i32(gC == 0)|base.B2i32(bZ == 0) != 0 {
		goto b8
	}
b9:
	gL = m.G1
	if gL == 0 {
		goto ca
	}
cb:
	gW = m.G1
	if gW == 1 {
		l = ac
		n = aE
		o = u
		p = ab
		q = y
		r = j
		s = k
		t = 9
		goto a
	}
	goto ar
b4:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	aM = gB
	goto b5
cc:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + b0
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = aM
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + b0
	goto cb
b6:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bZ = gJ
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5174(m, aM, 6, 10)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto cc
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bg, bh, bi, bj, bk, K, bl, bm, bn, d, f, am, bo, bp, bq int32
	var br, bs, bt, bu, L, bv, k, bw, N, bx, by, an, v, bz, O, ao int32
	var bA, bB, P, ap, bC, bD, Q, aq, bE, bF, ar, w, bG, R, x, bH int32
	var c, i, bI, as, bJ, bK, at, au, bL, bM, av, bN, aw, bO, ax, bP int32
	var bQ, S, ay, az, bR, aA, bS, bT, aB, bU, bV, T, bW, U, V, W int32
	var aC, bX, bY, bZ, b0, y, z, X, b1, aD, Y, b2, b3, b4, b5, b6 int32
	var Z, b7, b8, b9, aa, aE, ab, ca, cb, cc, cd, ce, cf, cg, l, ch int32
	var ci, n, A, ac, cj, aF, aG, ck, cl, o, cm, p, cn, ad, ae, co int32
	var aH, cp, cq, j, cr, cs, ct, cu, cv, q, cw, cx, cy, aI, cz, B int32
	var C, D, cA, cB, cC, cD, cE, cF, af, cG, cH, cI, aJ, cJ, E, cK int32
	var cL, aK, cM, aL, cN, F, r, aM, cO, aN, cP, cQ, ag, cR, cS, ah int32
	var cT, aO, cU, cV, G, s, aP, cW, aQ, cX, cY, H, aR, cZ, aS, c0 int32
	var c1, I, t, aT, c2, aU, c3, c4, ai, aV, c5, aW, c6, c7, g, e int32
	var h, c8, aj, aX, c9, aY, da, db, aZ, dc, a0, dd, a1, de, df, a2 int32
	var u, dg, a3, J, dh, a4, a5, di, dj, dk, dl, dm, dn, ak, do, dp int32
	var dq int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	al = 0
	bg = m.G1
	if bg == 2 {
		goto m
	}
	d = l0
	f = l1
	am = al
n:
	bo = m.G1
	if bo == 2 {
		goto o
	}
	L = al
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	c = f
	i = am
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	y = d
	z = c
	X = i
t:
	b1 = m.G1
	aD = 0
	if base.B2i32(b1 == aD)|base.B2i32(L == aD) != 0 {
		goto u
	}
	E = z
v:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(L == 1) != 0 {
		goto w
	}
	aL = y
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	F = aL
	r = E
	aM = X
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	G = F
	s = r
	aP = aM
B:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	I = G
	t = s
	aT = aP
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	g = I
	e = t
	h = aT
a:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	a2 = h
G:
	u = a2
b:
	dg = m.G1
	if dg != 0 {
		goto H
	}
	a3 = 1
I:
	J = a3
d:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = bl
	f = bn
	am = bm
	goto n
f:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a5
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = X
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	m.StepsLeft = b
	return 0
o:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	L = bu
	goto p
q:
	k = 0
	bw = m.G0
	N = bw - 16
	if f == k {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if bx&31 != 20 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = by
g:
	bH = *(*int32)(unsafe.Add(a, uint32(x+12)))
	c = x
	i = bH - 4
	goto r
e:
	if 44799 < uint32(f) {
		goto K
	}
	an = 8
L:
	v = int32(uint32(f) >> (uint(an) % 32))
	if v == 0 {
		R = k
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(bz) <= uint32(v) {
		R = k
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	ao = O + 20
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bA&1 == 0 {
		goto M
	}
	P = ao
N:
	ap = int32(uint32(v) >> 9)
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bC) <= uint32(ap) {
		w = k
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bD+ap<<2)))
	if Q == 0 {
		w = k
		goto i
	}
	aq = Q + 20
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bE&1 == 0 {
		goto O
	}
	ar = aq
P:
	w = ar + v&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if w == 0 {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = bG
h:
	x = R
	goto g
K:
	an = 12
	goto L
M:
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	P = bB
	goto N
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bF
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
		aM = i
		goto z
	case 5:
	case 8:
		goto S
	case 11:
		I = d
		t = c
		aT = i
		goto D
	case 14:
		G = d
		s = c
		aP = i
		goto B
	}
	aB = c + 16
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bU&32 != 0 {
		goto T
	}
	T = aB
U:
	a8 = *(*int64)(unsafe.Add(a, uint32(T)))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	bW = base.B2i32(a8^7165064701932827509|(a9^107) != 0)
	if a8^7165064701932827509|(a9^107) != 0 {
		g = d
		e = c
		h = bW
		goto a
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ba = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if ba&1 == 0 {
		goto V
	}
	W = V + 17
W:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if aC&4096 != 0 {
		J = U
		goto d
	}
	bX = aC | 4096
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if int32(uint32(bZ)>>4)&1 == 0 {
		J = U
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(V+32)))
	y = bY + 692
	z = b0
	X = U
	goto t
S:
	ax = c + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bP&32 != 0 {
		goto X
	}
	S = ax
Y:
	a6 = *(*int64)(unsafe.Add(a, uint32(S)))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(S+8))))
	ay = base.B2i32(a6^7088495863393971817|(a7^1801678700) != 0)
	if a6^7088495863393971817|(a7^1801678700) != 0 {
		g = d
		e = c
		h = ay
		goto a
	}
	az = 4
	bR = *(*int32)(unsafe.Add(a, uint32(d+az)))
	aA = bR + 85
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bT = bS | az
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bT)
	u = ay
	goto b
R:
	as = c + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bJ&32 != 0 {
		goto Z
	}
	at = as
aa:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	bL = base.B2i32(au != 1717658988)
	if au != 1717658988 {
		g = d
		e = c
		h = bL
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = bM + 85
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = 1
	bO = bN | aw
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bO)
	m.StepsLeft = b
	return aw
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bK
	goto aa
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	S = bQ
	goto Y
T:
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = bV
	goto U
V:
	W = base.I32_wrap_i64(ba)
	goto W
u:
	Y = 0
	b2 = m.G1
	if b2 == 2 {
		goto ab
	}
	aa = z
	aE = Y
	ab = Y
ac:
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	l = Y
ae:
	ch = m.G1
	if ch == 0 {
		goto af
	}
	A = aa
	ac = aE
ag:
	cj = m.G1
	aF = 0
	if base.B2i32(cj == aF)|base.B2i32(l == aF) != 0 {
		goto ah
	}
	o = A
ai:
	cm = m.G1
	if cm != 0 {
		goto aj
	}
	p = base.B2i32(o&1 == 0)
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	ae = o
am:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 1) != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	j = ae
aq:
	cr = m.G1
	if cr == 0 {
		goto ar
	}
as:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 2) != 0 {
		goto at
	}
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	q = j
j:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 3) != 0 {
		goto aw
	}
	aI = q
ax:
	cz = m.G1
	if cz == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cJ = m.G1
	if cJ == 1 {
		a4 = z
		a5 = 0
		goto f
	}
	E = aJ
	goto v
ab:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = b7
	aE = b9
	ab = b8
	goto ac
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = D
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aJ = 0
	goto k
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	l = cg
	goto ae
af:
	ci = m.G0
	n = ci - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	A = n + 8 | 1
	ac = n
	goto ag
ah:
	aG = 0
	m.StepsLeft = b - 1
	ck = Fn9390(m, 20083416, A, aG)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = A
		C = ab
		D = aG
		goto c
	}
	o = ck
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
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cp = m.G1
	if cp == aH {
		B = ae
		C = p
		D = aH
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
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if cs&31 == 20 {
		q = j
		goto j
	}
l:
	goto as
at:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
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
	cx = Fn9874(m, q)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		B = q
		C = p
		D = 3
		goto c
	}
	aI = cx
	goto ax
ay:
	m.G0 = ac + 16
	aJ = aI
	goto k
w:
	m.StepsLeft = b - 1
	cL = Fn9371(m, y, E)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cM = m.G1
	if cM == aK {
		a4 = E
		a5 = aK
		goto f
	}
	aL = cL
	goto x
y:
	m.StepsLeft = b
	return 1
A:
	aN = r + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cP&32 != 0 {
		goto az
	}
	ag = aN
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(ag+3)))
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cR ^ 1701011826 | (cS ^ 1920229219)
	if ah != 0 {
		g = F
		e = r
		h = ah
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aO = cT + 85
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cV = cU | 8
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cV)
	u = ah
	goto b
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	ag = cQ
	goto aA
C:
	aQ = s + 16
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cX&32 != 0 {
		goto aB
	}
	H = aQ
aC:
	bb = *(*int64)(unsafe.Add(a, uint32(H)))
	bc = *(*int64)(unsafe.Add(a, uint32(H+8)))
	bd = int64(*(*uint16)(unsafe.Add(a, uint32(H+16))))
	aR = base.B2i32(bb^6878251652255869303|(bc^8103508940177043049)|(bd^29556) != 0)
	if bb^6878251652255869303|(bc^8103508940177043049)|(bd^29556) != 0 {
		g = G
		e = s
		h = aR
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aS = cZ + 85
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	c1 = c0 | 16
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c1)
	u = aR
	goto b
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	H = cY
	goto aC
E:
	aU = t + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if c3&32 != 0 {
		goto aD
	}
	ai = aU
aE:
	be = *(*int64)(unsafe.Add(a, uint32(ai)))
	bf = *(*int64)(unsafe.Add(a, uint32(ai+7)))
	aV = base.B2i32(be^8457604405161386339|(bf^8678263169046901621) != 0)
	if be^8457604405161386339|(bf^8678263169046901621) != 0 {
		g = I
		e = t
		h = aV
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aW = c5 + 85
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	c7 = c6 | 32
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(c7)
	u = aV
	goto b
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ai = c4
	goto aE
F:
	aj = 0
	aX = 13
	c9 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aX == c9 {
		goto aF
	}
	a0 = aj
aG:
	if a0 == 0 {
		J = aj
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a1 = dd + 85
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	df = de | 64
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(df)
	a2 = aj
	goto G
aF:
	aY = e + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if da&32 != 0 {
		goto aH
	}
	aZ = aY
aI:
	m.StepsLeft = b - 1
	dc = Fn12264(m, aZ, 16877371, aX)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(dc == 0)
	goto aG
aH:
	db = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = db
	goto aI
H:
	a3 = u
	goto I
J:
	m.StepsLeft = b
	return J
}
func Fn6927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, S, l, ad, ae, af, ag, ah, ai, T, U, V, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, i, aj, c, W, ak, al, am, r, s int32
	var j, X, a4, an, ao, a5, a6, y, z, Y, A, e, B, C, a7, ap int32
	var a8, a9, aq, ba, Z, bb, ar, t, u, v, p, as, at, au, w, bc int32
	var bd, be, bf, bg, av, bh, D, n, o, bi, bj, aw, bk, aa, bl, ab int32
	var bm, ax, bn, E, bo, bp, bq, ay, f, az, br, aA, aB, aC, x, k int32
	var ac, bs, bt, bu, F, G, H, bv, bw, bx, aD, by, aE, bz, I, J int32
	var K, L, N, O, P, Q, R, bA, bB, bC, bD, bE, bF, g, bG, bH int32
	var bI int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	S = l0
	l = l1
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	T = h
	U = h
	V = h
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	q = h
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	y = S
	z = ad
	Y = ae
	A = af
	e = ag
	B = ah
	C = ai
j:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(q == ap) != 0 {
		goto k
	}
	aq = y
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	Z = base.B2i32(B <= 0)
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	ar = Z
	t = T
	u = U
	v = V
p:
	p = ar
	as = z
	at = Y
	au = A
	w = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto r
	}
	D = as
	n = at
	o = au
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = D
u:
	bl = m.G1
	if bl != 0 {
		goto v
	}
	ab = base.B2i32(aa == 0)
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	E = ab
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	ay = o
A:
	f = E
	az = ay
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	F = f
	G = n
	H = az
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aD = F
F:
	by = m.G1
	if by == 0 {
		goto G
	}
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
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
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	l = aU
	ad = aL
	ae = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	T = aR
	U = aS
	V = aT
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 44
	m.StepsLeft = b
	return
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto h
i:
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&8192 != 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if 128 <= uint32(c) {
		goto K
	}
	W = c
L:
	r = W
	s = W
	j = 0
b:
	X = 1
	a4 = (r<<(uint(X)%32) | X) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i-j+19))) = uint8(a4)
	an = j ^ -1
	ao = S + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	z = j + X
	Y = an
	A = an + i + 20
	e = i
	B = s
	C = ao
	goto j
K:
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(c)
	ak = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		r = ak
		s = c
		j = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ak)
	al = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		r = al
		s = c
		j = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(al)
	am = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		r = am
		s = c
		j = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(am)
	r = 0
	s = c
	j = 4
	goto b
J:
	W = int32(uint32(aj)>>15) & 127
	goto L
k:
	m.StepsLeft = b - 1
	a8 = Fn9457(m, y, A, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = y
		J = z
		K = Y
		L = A
		N = B
		O = T
		P = U
		Q = V
		R = 0
		goto a
	}
	aq = a8
	goto l
m:
	Z = aq
	goto n
o:
	if Z != 0 {
		goto d
	}
	ar = 0
	t = l + 12
	u = e + 32
	v = l + 20
	goto p
r:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bf&32 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(av+p)))
	D = e + 20
	n = be
	o = bh
	goto s
M:
	av = t
	goto N
t:
	m.StepsLeft = b - 1
	bj = Fn9322(m, n, o, D)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = m.G1
	if bk == aw {
		I = p
		J = D
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = aw
		goto a
	}
	aa = bj
	goto u
v:
	ab = aa
	goto w
x:
	if ab == 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = bn
	goto y
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ax {
		f = ax
		az = o
		goto B
	}
	goto P
z:
	m.StepsLeft = b - 1
	bp = Fn9325(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		I = p
		J = E
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = 2
		goto a
	}
	ay = bp
	goto A
C:
	if uint32(f) < 128 {
		x = f
		k = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(f)
	aA = int32(uint32(f) >> 8)
	if uint32(f) < 16384 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aA)
	aB = int32(uint32(f) >> 16)
	if uint32(f) < 2097152 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aB)
	aC = int32(uint32(f) >> 24)
	if uint32(f) < 268435456 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aC)
	x = 0
	k = 4
c:
	ac = 1
	bs = (x<<(uint(ac)%32) | ac) << (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e-k+31))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	G = k + ac
	H = u + (k ^ -1)
	goto D
Q:
	x = aA
	k = 1
	goto c
R:
	x = aB
	k = 2
	goto c
S:
	x = aC
	k = 3
	goto c
E:
	m.StepsLeft = b - 1
	bw = Fn9457(m, F, H, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = p
		J = F
		K = G
		L = H
		N = w
		O = t
		P = u
		Q = v
		R = 3
		goto a
	}
	aD = bw
	goto F
G:
	aE = w - 1
	if aE != 0 {
		p = p + 4
		as = aD
		at = G
		au = H
		w = aE
		goto q
	}
	goto d
H:
	m.G0 = e + 32
	goto I
}
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, Q, Z, aa, ab, I, J, al, A, K, ac, am int32
	var B, C, D, bI, bJ, bK, bL, bM, bN, bO, j, bP, aH, bQ, bR, h int32
	var bS, aI, bT, an, f, bU, ao, bV, bW, bX, bY, bZ, aJ, b0, b1, aK int32
	var ap, b2, b3, b4, b5, b6, b7, b8, aq, b9, ca, ad, cb, aL, cc, cd int32
	var i, ce, cf, ar, cg, ch, aM, ci, cj, ck, aN, aO, aP, cl, cm, cn int32
	var co, cp, cq, aQ, cr, cs, ct, aR, aS, cu, L, cv, aT, ae, R, g int32
	var cw, aU, cx, aV, aW, N, E, as, O, aX, cy, aY, l, S, cz, aZ int32
	var cA, cB, cC, af, cD, a0, at, cE, cF, cG, au, cH, cI, av, cJ, a1 int32
	var ag, aw, a2, a3, a4, a5, a6, a7, ax, ay, az, aA, aB, cK, T, a8 int32
	var U, V, W, a9, ba, bb, bc, bd, F, cL, cM, cN, cO, cP, be, aC int32
	var cQ, bf, aD, cR, cS, bg, bh, bi, P, G, H, bj, bk, cT, bl, X int32
	var Y, cU, ah, bm, k, aE, cV, cW, cX, ai, cY, bn, aF, cZ, bo, c0 int32
	var c1, aG, c2, c3, aj, ak, c4, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, c5, c6, c7, c8, c9, da, d, db, dc, dd int32
	_ = ch
	e = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	Q = l0
	Z = l1
	aa = l2
	ab = e
	I = e
	J = e
	al = e
	A = e
	K = e
	ac = e
	am = e
	B = e
	C = e
	D = e
i:
	bI = m.G1
	if bI == 2 {
		goto j
	}
	j = e
k:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(j == aH) != 0 {
		goto l
	}
	h = am
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	an = Q
	f = al
o:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	L = an
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	ae = L
	R = ab
	g = ac
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	aV = ae
	aW = I
	N = K
u:
	E = aV
	as = R
	O = aW
	aX = J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto w
	}
	l = as
	S = aX
x:
	cz = m.G1
	if S != 0 {
		goto y
	}
	aZ = 1
z:
	if aZ == 0 {
		av = S
		goto c
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	af = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	at = af
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	au = at
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	av = au
c:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	a4 = E
	a5 = l
	a6 = O
	a7 = av
J:
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = N
d:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	T = aA
	a8 = aB
	U = B
	V = C
	W = D
L:
	a9 = ax
	ba = ay
	bb = az
	bc = f
	bd = A
	F = a8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto N
	}
	aC = a9
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	bg = aC
	bh = ba
	bi = bb
	P = bc
Q:
	G = bg
	H = bh
	bj = bi
	bk = bd
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto S
	}
	X = bj
	Y = bk
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	k = X
	aE = Y
V:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	ai = aE
X:
	cY = m.G1
	if cY == 0 {
		goto Y
	}
	aF = ai
Z:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 6) != 0 {
		goto aa
	}
	aG = aF
ab:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
ad:
	aj = k
	ak = aG
b:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
	bt = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bu
	Z = bH
	aa = bv
	ab = bw
	I = bx
	J = bz
	al = by
	A = bA
	K = bB
	ac = bC
	am = bD
	B = bE
	C = bF
	D = bG
	goto i
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = z
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 56
	m.StepsLeft = b
	return
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	j = bO
	goto k
l:
	m.StepsLeft = b - 1
	bQ = Fn6689(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = Q
		o = ab
		p = I
		q = J
		r = al
		s = A
		t = K
		u = ac
		v = am
		w = B
		x = C
		y = D
		z = 0
		goto a
	}
	h = bQ
	goto m
n:
	aI = Q + 4
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	an = aI
	f = bT
	goto o
p:
	ao = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	aK = ao
	ap = ao
ah:
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aq = ao
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	ad = aK
al:
	cb = m.G1
	aL = 0
	if base.B2i32(cb == aL)|base.B2i32(aq == aL) != 0 {
		goto am
	}
	i = ad
an:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
	ar = ap
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aq == 1) != 0 {
		goto aq
	}
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cu = m.G1
	if cu == aS {
		n = an
		o = ab
		p = I
		q = J
		r = f
		s = A
		t = K
		u = ac
		v = h
		w = B
		x = C
		y = D
		z = aS
		goto a
	}
	L = aR
	goto q
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = b0
	ap = b1
	goto ah
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aP
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aR = 0
	goto e
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = b8
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[69]))
	ad = ca
	goto al
am:
	m.StepsLeft = b - 1
	cc = Fn5542(m, ad, 8, 40)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aN = ad
		aO = ap
		aP = 0
		goto f
	}
	i = cc
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 2
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cf | 16777216
	ar = i + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn9306(m, ar, 19360304, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		aN = i
		aO = ar
		aP = aM
		goto f
	}
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ck | 32768
	m.StepsLeft = b - 1
	Fn5548(m, i)
	a = m.M
	b = m.StepsLeft
	aR = i
	goto e
r:
	if L == 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
g:
	aT = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ae = base.B2i32(aT == 0)
	R = aT
	g = L
	goto s
t:
	if ae != 0 {
		ax = ae
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = base.B2i32(aU == 0)
	if aU == 0 {
		ax = cx
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aV = 8
	aW = 0
	N = f + 68
	goto u
w:
	aY = *(*int32)(unsafe.Add(a, uint32(E+as)))
	l = aY
	S = base.B2i32(aY == 0)
	goto x
y:
	aZ = cz
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn5914(m, g, l)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = E
		o = l
		p = O
		q = S
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 2
		goto a
	}
	af = cB
	goto B
C:
	a0 = base.B2i32(af != 2)
	if af != 2 {
		av = a0
		goto c
	}
	at = a0
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn5930(m, g, l, 6)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = E
		o = l
		p = O
		q = at
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 3
		goto a
	}
	au = cF
	goto F
G:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, l, aa)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = E
		o = l
		p = O
		q = au
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 4
		goto a
	}
	goto H
I:
	a1 = E + 24
	ag = O + 1
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = base.B2i32(uint32(ag) < uint32(a2))
	if uint32(ag) < uint32(a2) {
		E = a1
		as = aw
		O = ag
		aX = a3
		goto v
	}
	a4 = a1
	a5 = aw
	a6 = ag
	a7 = a3
	goto J
K:
	T = h + 4
	a8 = 0
	U = f + 86
	V = f + 88
	W = f + 80
	goto L
N:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cM&128 == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+24)))
	be = cP
au:
	aC = base.B2i32(uint32(be) <= uint32(F))
	goto O
at:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	be = cN & 8191
	goto au
P:
	if aC != 0 {
		goto af
	}
	bf = F << 2
	aD = *(*int32)(unsafe.Add(a, uint32(bf+h)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[70]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[71]))))
	bg = cR + 19366240
	bh = T + bf
	bi = aD + 19366000
	P = cS
	goto Q
S:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	X = bl
	Y = base.B2i32(bl == 83)
	goto T
U:
	if Y == 0 {
		goto av
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ah
		ak = bm
		goto b
	}
	k = ah
	aE = bm
	goto V
av:
	if X != 0 {
		aj = X
		ak = Y
		goto b
	}
	a9 = G
	ba = H
	bb = X
	bc = P
	bd = Y
	F = P + F
	goto M
W:
	m.StepsLeft = b - 1
	cW = Fn5914(m, g, k)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aE
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 5
		goto a
	}
	ai = cW
	goto X
Y:
	bn = base.B2i32(ai != 2)
	if ai != 2 {
		aj = k
		ak = bn
		goto b
	}
	aF = bn
	goto Z
aa:
	bo = 6
	m.StepsLeft = b - 1
	c0 = Fn5930(m, g, k, bo)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aF
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = bo
		goto a
	}
	aG = c0
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, k, aa)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aG
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 7
		goto a
	}
	goto ad
ae:
	G = G + 1
	H = H + 4
	bj = aj
	bk = ak
	goto R
}
func Fn7196(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ab, ac, ad, ae, af, P, ag, ah, L, Q, ai, aj, ak, al, am int32
	var an, ao, d, ap, aq, l, ar, R, as, at, n, au, av, S, aw, c int32
	var ax, ay, az, v, aA, aB, aC, aD, w, aE, aF, aG, aH, x, aI, aJ int32
	var aK, aL, y, aM, aN, aO, aP, z, aQ, aR, aS, aT, A, aU, aV, aW int32
	var aX, B, aY, aZ, a0, a1, C, a2, a3, a4, a5, D, a6, a7, a8, a9 int32
	var E, ba, bb, bc, bd, F, be, bf, T, bg, bh, G, bi, bj, U, bk int32
	var bl, o, bm, bn, V, bo, bp, bq, br, bs, p, bt, bu, bv, bw, bx int32
	var i, h, H, I, N, by, bz, bA, bB, bC, bD, bE, j, bF, W, bG int32
	var bH, k, bI, X, bJ, bK, bL, bM, J, bN, bO, bP, O, bQ, Y, bR int32
	var q, r, s, t, bS, bT, bU, bV, bW, bX, u, bY, bZ, b0, b1, b2 int32
	var b3, b4, Z, b5, e, f, g, b6, b7, b8, b9, ca, cb, aa, cc, cd int32
	var ce int32
	K = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	L = K
	Q = K
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	d = K
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	l = Q
j:
	ar = m.G1
	R = 0
	if base.B2i32(ar == R)|base.B2i32(d == R) != 0 {
		goto k
	}
	n = L
l:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
	c = l
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto o
	}
	v = n
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 3) != 0 {
		goto s
	}
	w = v
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
v:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 4) != 0 {
		goto w
	}
	x = w
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
z:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(d == 5) != 0 {
		goto A
	}
	y = x
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 6) != 0 {
		goto E
	}
	z = y
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
H:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 7) != 0 {
		goto I
	}
	A = z
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
L:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 8) != 0 {
		goto M
	}
	B = A
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
P:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 9) != 0 {
		goto Q
	}
	C = B
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
T:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 10) != 0 {
		goto U
	}
	D = C
V:
	a6 = m.G1
	if a6 == 0 {
		goto W
	}
X:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 11) != 0 {
		goto Y
	}
	E = D
Z:
	ba = m.G1
	if ba == 0 {
		goto aa
	}
ab:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 12) != 0 {
		goto ac
	}
	F = E
ad:
	be = m.G1
	if be == 0 {
		goto ae
	}
af:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 13) != 0 {
		goto ag
	}
	G = F
ah:
	bi = m.G1
	if bi == 0 {
		goto ai
	}
aj:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 14) != 0 {
		goto ak
	}
	o = G
al:
	bm = m.G1
	if bm == 0 {
		goto am
	}
an:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 15) != 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 16) != 0 {
		goto aq
	}
ar:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 17) != 0 {
		goto as
	}
c:
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)+4))
	L = ag
	Q = ah
	goto f
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = g
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = f
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	m.StepsLeft = b
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	d = ao
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, _consts[30]))
	l = aq
	goto j
k:
	m.StepsLeft = b - 1
	as = Fn9884(m, 16853167, 7)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		e = L
		f = l
		g = 0
		goto a
	}
	n = as
	goto l
m:
	m.StepsLeft = b - 1
	av = Fn4339(m, l, n)
	a = m.M
	b = m.StepsLeft
	S = 1
	aw = m.G1
	if aw == S {
		e = n
		f = l
		g = S
		goto a
	}
	c = av
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn9884(m, 16833662, 5)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		e = n
		f = c
		g = 2
		goto a
	}
	v = ay
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[72])) = v
	goto r
s:
	m.StepsLeft = b - 1
	aC = Fn9884(m, 16904352, 5)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		e = v
		f = c
		g = 3
		goto a
	}
	w = aC
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[73])) = w
	goto v
w:
	m.StepsLeft = b - 1
	aG = Fn9884(m, 16833646, 12)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		e = w
		f = c
		g = 4
		goto a
	}
	x = aG
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[74])) = x
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn9884(m, 16904345, 12)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		e = x
		f = c
		g = 5
		goto a
	}
	y = aK
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[75])) = y
	goto D
E:
	m.StepsLeft = b - 1
	aO = Fn9884(m, 16911031, 10)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = y
		f = c
		g = 6
		goto a
	}
	z = aO
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[76])) = z
	goto H
I:
	m.StepsLeft = b - 1
	aS = Fn9884(m, 16911056, 10)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		e = z
		f = c
		g = 7
		goto a
	}
	A = aS
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[77])) = A
	goto L
M:
	m.StepsLeft = b - 1
	aW = Fn9884(m, 16850683, 4)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		e = A
		f = c
		g = 8
		goto a
	}
	B = aW
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[78])) = B
	goto P
Q:
	m.StepsLeft = b - 1
	a0 = Fn9884(m, 16868934, 7)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		e = B
		f = c
		g = 9
		goto a
	}
	C = a0
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[79])) = C
	goto T
U:
	m.StepsLeft = b - 1
	a4 = Fn9884(m, 16905082, 4)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		e = C
		f = c
		g = 10
		goto a
	}
	D = a4
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[80])) = D
	goto X
Y:
	m.StepsLeft = b - 1
	a8 = Fn9884(m, 16869437, 5)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		e = D
		f = c
		g = 11
		goto a
	}
	E = a8
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[81])) = E
	goto ab
ac:
	m.StepsLeft = b - 1
	bc = Fn9884(m, 16886523, 7)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		e = E
		f = c
		g = 12
		goto a
	}
	F = bc
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[82])) = F
	goto af
ag:
	T = 1
	m.StepsLeft = b - 1
	bg = Fn9884(m, 16936476, T)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == T {
		e = F
		f = c
		g = 13
		goto a
	}
	G = bg
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[83])) = G
	goto aj
ak:
	U = 1
	m.StepsLeft = b - 1
	bk = Fn9884(m, 16928252, U)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == U {
		e = G
		f = c
		g = 14
		goto a
	}
	o = bk
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[84])) = o
	goto an
ao:
	V = 0
	bo = m.G1
	if bo == 2 {
		goto at
	}
	i = c
	h = 16833898
	H = 3461
	I = -1
	N = V
au:
	by = m.G1
	if by == 2 {
		goto av
	}
	j = V
aw:
	bF = m.G1
	W = 0
	if base.B2i32(bF == W)|base.B2i32(j == W) != 0 {
		goto ax
	}
	k = N
ay:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto az
	}
aA:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto aB
	}
	J = i
aC:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 3) != 0 {
		goto aD
	}
	O = h
aE:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 4) != 0 {
		goto aF
	}
d:
	b1 = m.G1
	if b1 == 1 {
		e = o
		f = c
		g = 15
		goto a
	}
	goto ap
at:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = bt
	h = bx
	H = bu
	I = bv
	N = bw
	goto au
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = t
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	goto d
av:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	j = bE
	goto aw
ax:
	m.StepsLeft = b - 1
	bG = Fn9885(m, h)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		q = i
		r = h
		s = N
		t = 0
		goto b
	}
	k = bG
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10852(m, i, k, H, I, 2)
	a = m.M
	b = m.StepsLeft
	X = 1
	bJ = m.G1
	if bJ == X {
		q = i
		r = h
		s = k
		t = X
		goto b
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	bL = Fn4345(m, i, 0, 10)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		q = i
		r = h
		s = k
		t = 2
		goto b
	}
	J = bL
	goto aC
aD:
	m.StepsLeft = b - 1
	bO = Fn9885(m, h)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = J
		r = h
		s = k
		t = 3
		goto b
	}
	O = bO
	goto aE
aF:
	Y = 1
	m.StepsLeft = b - 1
	Fn10852(m, J, O, H, I, Y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == Y {
		q = J
		r = O
		s = k
		t = 4
		goto b
	}
	goto d
aq:
	m.StepsLeft = b - 1
	Fn10674(m, c, 16925223, 9)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		e = o
		f = c
		g = 16
		goto a
	}
	goto ar
as:
	Z = 17
	m.StepsLeft = b - 1
	Fn10674(m, c, 16925209, Z)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		e = o
		f = c
		g = Z
		goto a
	}
	goto c
	goto c
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ba, bb, bc, bd, be, g, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var b, N, h, an, O, ao, P, Q, R, bo, bp, bq, br, bs, bt, bu int32
	var n, bv, bw, ap, bx, B, d, by, aq, ar, as, bz, at, bA, S, au int32
	var C, T, U, V, W, bB, av, bC, aw, ax, D, ay, E, bD, bE, bF int32
	var bG, f, X, e, bH, bI, F, bJ, az, G, aA, Y, aB, bK, H, y int32
	var I, bL, Z, aC, bM, aa, i, o, bN, ab, bO, bP, j, bQ, J, bR int32
	var aD, bS, bT, p, bU, aE, aF, ac, bV, bW, bX, bY, aG, ad, aH, aI int32
	var aJ, bZ, aK, aL, aM, aN, aO, aP, aQ, b0, z, A, aR, ae, af, b1 int32
	var aS, aT, b2, aU, ag, ah, ai, b3, b4, b5, b6, b7, b8, aV, b9, ca int32
	var aj, K, cb, cc, cd, ce, cf, cg, ch, aW, ci, cj, aX, ck, aY, cl int32
	var cm, cn, co, cp, cq, cr, cs, aZ, ct, cu, cv, cw, cx, a0, a1, a2 int32
	var ak, a3, a4, cy, al, cz, cA, cB, cC, cD, cE, a5, cF, cG, am, L int32
	var cH, cI, cJ, cK, cL, cM, cN, a6, cO, cP, a7, cQ, a8, cR, cS, cT int32
	var cU, cV, cW, cX, cY, a9, cZ, c0, c1, c2, c3, q, r, s, t, u int32
	var v, w, x, c4, c5, c6, c7, c8, c9, k, da, db, dc int32
	l = 0
	ba = m.G1
	if ba == 2 {
		goto c
	}
	b = l0
	N = l1
	h = l2
	an = l
	O = l
	ao = l
	P = l
	Q = l
	R = l
d:
	bo = m.G1
	if bo == 2 {
		goto e
	}
	n = l
f:
	bv = m.G1
	if bv == 0 {
		goto g
	}
	B = an
	d = ao
h:
	by = m.G1
	if by == 0 {
		goto i
	}
	C = B
	T = O
	U = P
	V = Q
	W = R
j:
	bB = m.G1
	av = 0
	if base.B2i32(bB == av)|base.B2i32(n == av) != 0 {
		goto k
	}
l:
	aw = C
	ax = T
	D = U
	ay = V
	E = W
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	f = aw
	X = ax
	e = ay
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	F = X
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	H = F
	y = D
	I = E
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	aa = f
	i = H
	o = I
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	j = aa
w:
	bQ = m.G1
	if bQ != 0 {
		goto x
	}
	J = i + 1
y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	p = J
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	ac = i
C:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
E:
	bX = m.G1
	if bX == 0 {
		goto F
	}
	aG = j
G:
	ad = aG
	aH = ac
	aI = p
	aJ = o
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	aL = b
J:
	aM = aL
	aN = ad
	aO = aH
	aP = aI
	aQ = aJ
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	z = aM
	A = aN
	aR = aO
	ae = aP
	af = aQ
M:
	b1 = m.G1
	if b1 == 0 {
		goto N
	}
	ag = z
	ah = h
	ai = aR
O:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
	a0 = ag
	a1 = ah
	a2 = A
	ak = ai
	a3 = ae
	a4 = af
S:
	cy = m.G1
	if cy == 0 {
		goto T
	}
	al = a0
U:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	c3 = m.G1
	if c3 == 0 {
		goto X
	}
	m.StepsLeft = c
	return
c:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bf
	N = bn
	h = bg
	an = bh
	O = bi
	ao = bj
	P = bk
	Q = bl
	R = bm
	goto d
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = x
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 36
	m.StepsLeft = c
	return
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	n = bu
	goto f
g:
	bw = m.G0
	ap = bw + -64
	m.G0 = ap
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	B = base.B2i32(bx&1 == 0)
	d = ap
	goto h
i:
	if B != 0 {
		aw = B
		ax = O
		D = P
		ay = Q
		E = R
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ar = 48
	as = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+144)))
	at = d + ar
	bA = *(*int32)(unsafe.Add(a, uint32(b+44)))
	S = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bA - S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	au = S - as
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = as - aq
	C = d + 32
	T = au
	U = S
	V = aq
	W = at
	goto j
k:
	m.StepsLeft = c - 1
	Fn7694(m, b, 17012756, C)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = b
		r = h
		s = C
		t = T
		u = U
		v = V
		w = W
		x = 0
		goto a
	}
	goto l
n:
	bE = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	f = bF
	X = base.B2i32(bG&32 == 0)
	e = bE
	goto o
p:
	if X == 0 {
		goto Y
	}
Z:
	F = base.B2i32(uint32(f) <= uint32(e))
	goto q
Y:
	bI = base.B2i32(uint32(f) < uint32(e))
	if uint32(f) < uint32(e) {
		z = b
		A = f
		aR = bI
		ae = D
		af = E
		goto M
	}
	goto Z
r:
	if F != 0 {
		aM = b
		aN = f
		aO = F
		aP = D
		aQ = E
		goto K
	}
	az = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+az)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	Y = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = f - Y
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aA
	aB = e - Y
	*(*int32)(unsafe.Add(a, uint32(G+az))) = aB
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	H = base.B2i32(bK&32 == 0)
	y = aB
	I = Y
	goto s
t:
	if H != 0 {
		ad = f
		aH = H
		aI = y
		aJ = I
		goto H
	}
	Z = f - e
	if Z < 0 {
		a0 = b
		a1 = h
		a2 = f
		ak = Z
		a3 = y
		a4 = I
		goto S
	}
	aC = b + 156
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	aa = aC
	i = Z
	o = bM
	goto u
v:
	ab = 1
	m.StepsLeft = c - 1
	bO = Fn5554(m, ab, 16)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == ab {
		q = b
		r = h
		s = aa
		t = i
		u = y
		v = e
		w = o
		x = ab
		goto a
	}
	j = bO
	goto w
x:
	J = y
	goto y
z:
	aD = 1
	m.StepsLeft = c - 1
	bS = Fn5554(m, J, aD)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == aD {
		q = b
		r = h
		s = j
		t = i
		u = J
		v = e
		w = o
		x = 2
		goto a
	}
	p = bS
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	if e == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryCopy(m, p, e, i)
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	aF = i + p
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aE)
	ac = aF
	goto C
D:
	m.StepsLeft = c - 1
	Fn7927(m, b, j, N, h)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = b
		r = h
		s = j
		t = ac
		u = p
		v = e
		w = o
		x = 3
		goto a
	}
	goto E
F:
	bY = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aG = bY
	goto G
I:
	aK = b + 48
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad
	aL = aK
	goto J
L:
	m.G0 = d - -64
	m.StepsLeft = c
	return
N:
	aS = *(*int32)(unsafe.Add(a, uint32(z+36)))
	aT = *(*int32)(unsafe.Add(a, uint32(z+44)))
	b2 = *(*int32)(unsafe.Add(a, uint32(z+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - e
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT - A
	aU = e - aS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	ag = aU
	ah = aT
	ai = aS
	goto O
P:
	b4 = m.G1
	if b4 == 2 {
		goto aa
	}
	aj = 16892411
	K = d
ab:
	cb = m.G1
	if cb == 2 {
		goto ac
	}
	aW = 0
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
af:
	ck = m.G1
	aY = 0
	if base.B2i32(ck == aY)|base.B2i32(aW == aY) != 0 {
		goto ag
	}
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
aj:
	cw = m.G1
	if cw == 1 {
		q = ag
		r = ah
		s = A
		t = ai
		u = ae
		v = e
		w = af
		x = 4
		goto a
	}
	goto Q
aa:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ca = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aj = b9
	K = ca
	goto ab
ak:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aj
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = K
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	goto aj
ac:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aW = ch
	goto ad
ae:
	cj = m.G0
	aX = cj - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = K
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5007(m, aj, K)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ak
	}
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn5010(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	al = d + 16
	goto U
V:
	cA = m.G1
	if cA == 2 {
		goto al
	}
	am = 16895739
	L = al
am:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	a6 = 0
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
aq:
	cQ = m.G1
	a8 = 0
	if base.B2i32(cQ == a8)|base.B2i32(a6 == a8) != 0 {
		goto ar
	}
as:
	cS = m.G1
	if cS == 0 {
		goto at
	}
au:
	c2 = m.G1
	if c2 == 1 {
		q = al
		r = a1
		s = a2
		t = ak
		u = a3
		v = e
		w = a4
		x = 5
		goto a
	}
	goto W
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	cG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	am = cF
	L = cG
	goto am
av:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = am
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = L
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	goto au
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a6 = cN
	goto ao
ap:
	cP = m.G0
	a7 = cP - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = L
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn5007(m, am, L)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto av
	}
	goto as
at:
	m.StepsLeft = c - 1
	Fn5010(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bG, bH, bI, bJ, bK, v, bL, bM, bN, bO, bP, bQ, bR, bS, c int32
	var ao, k, a3, ap, a4, i, aq, bT, bU, bV, bW, bX, bY, bZ, j, b0 int32
	var a5, S, T, ar, e, b1, a6, b2, b3, U, b4, b5, as, V, a7, a8 int32
	var E, F, b6, b7, W, d, g, b8, b9, X, ca, at, cb, cc, cd, ce int32
	var cf, au, cg, ch, ci, av, a9, aw, cj, ck, cl, cm, cn, co, cp, Y int32
	var cq, cr, G, Z, ax, cs, ba, bb, ct, cu, H, cv, aa, cw, ay, az int32
	var cx, bc, cy, cz, y, cA, cB, cC, cD, cE, aA, cF, aB, aC, aD, cG int32
	var cH, cI, cJ, cK, cL, aE, cM, cN, cO, bd, be, cP, h, cQ, I, cR int32
	var bf, cS, bg, cT, cU, cV, cW, cX, aF, cY, cZ, c0, J, aG, bh, c1 int32
	var c2, c3, c4, c5, c6, c7, bi, c8, K, c9, bj, bk, da, db, ab, dc int32
	var bl, dd, de, ac, df, dg, dh, di, dj, dk, aH, dl, dm, dn, aI, do int32
	var w, dp, aJ, aK, dq, dr, ds, ad, dt, bm, ae, du, dv, dw, af, dx int32
	var dy, dz, ag, dA, bn, ah, L, N, O, dB, dC, ai, dD, aL, dE, dF int32
	var dG, dH, dI, aM, dJ, dK, dL, f, aN, bo, dM, dN, dO, dP, dQ, dR int32
	var dS, aj, dT, bp, B, bq, dU, aO, dV, br, bs, aP, dW, bt, dX, dY int32
	var ak, dZ, C, D, d0, d1, bu, d2, bv, aQ, aR, d3, d4, d5, aS, aT int32
	var aU, d6, d7, d8, d9, ea, eb, aV, ec, ed, ee, ef, eg, P, Q, al int32
	var bw, eh, am, ei, ej, ek, el, em, en, aW, eo, ep, eq, an, aX, aY int32
	var er, es, et, eu, ev, ew, ex, ey, bx, by, ez, eA, bz, eB, eC, eD int32
	var eE, eF, eG, eH, aZ, eI, eJ, eK, bA, eL, R, eM, z, a0, eN, eO int32
	var a1, bB, bC, l, a2, eP, bD, eQ, eR, bE, bF, eS, n, o, p, q int32
	var r, s, t, u, eT, eU, eV, eW, eX, eY, x, eZ, e0, e1 int32
	A = 0
	bG = m.G1
	if bG == 2 {
		goto o
	}
	c = l0
	ao = l1
	k = l2
	a3 = A
	ap = A
	a4 = A
	i = A
	aq = A
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	j = A
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	T = ao
	ar = a3
	e = a4
t:
	b1 = m.G1
	a6 = 0
	if base.B2i32(b1 == a6)|base.B2i32(j == a6) != 0 {
		goto u
	}
	U = T
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	W = ar
	d = ap
	g = aq
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	X = U
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	h = X
B:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	I = W
D:
	cR = m.G1
	if I != 0 {
		goto E
	}
	bf = 1
F:
	if bf == 0 {
		ah = c
		L = h
		N = k
		O = I
		goto e
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	w = I
H:
	dp = m.G1
	if dp == 0 {
		goto I
	}
	aK = k
J:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	ad = aK
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
	ae = ad
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	af = h
P:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	ag = c
R:
	dA = m.G1
	if ag != 0 {
		goto S
	}
	bn = 1
T:
	if bn == 0 {
		bF = ag
		goto U
	}
	ah = ag
	L = af
	N = ae
	O = w
e:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	ai = ah
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
Y:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	P = ai
	Q = L
	al = N
	bw = O
aa:
	eh = m.G1
	if eh == 0 {
		goto ab
	}
	am = bw
ac:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	R = i
ae:
	eM = m.G1
	if eM == 0 {
		goto af
	}
	a2 = am
ag:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 8) != 0 {
		goto ah
	}
	bE = P
ai:
	bF = bE
U:
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 32
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bL
	ao = bS
	k = bM
	a3 = bN
	ap = bO
	a4 = bP
	i = bQ
	aq = bR
	goto p
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = u
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = t
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 32
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = bZ
	goto r
s:
	a5 = m.G0
	S = a5 - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ao
	T = S + 8
	ar = a5
	e = S
	goto t
u:
	m.StepsLeft = b - 1
	b2 = Fn9907(m, T)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = T
		p = k
		q = ar
		r = ap
		s = i
		t = aq
		u = 0
		goto a
	}
	U = b2
	goto v
w:
	b5 = base.B2i32(c == 0)
	if c == 0 {
		V = b5
		goto j
	}
	as = c & 3
	if as != 0 {
		V = as
		goto j
	}
	E = as
	F = c + 4
c:
	b6 = *(*int32)(unsafe.Add(a, _consts[85]))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	W = E
	d = b7
	g = b6
	goto x
j:
	switch c {
	case 0:
		E = V
		F = 20116836
		goto c
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	a7 = c & 1
	if a7 != 0 {
		goto am
	}
	a8 = 20118364
an:
	E = a7
	F = a8
	goto c
al:
	E = V
	F = 20116832
	goto c
ak:
	E = V
	F = 20116828
	goto c
am:
	a8 = 20116764
	goto an
y:
	if U != 0 {
		P = c
		Q = U
		al = k
		bw = W
		goto aa
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = b9
	goto z
A:
	at = 0
	cb = m.G1
	if cb == 2 {
		goto ao
	}
	av = X
	a9 = at
	aw = at
ap:
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	Y = at
ar:
	cq = m.G1
	if cq == 0 {
		goto as
	}
	Z = av
	ax = a9
at:
	cs = m.G1
	ba = 0
	if base.B2i32(cs == ba)|base.B2i32(Y == ba) != 0 {
		goto au
	}
	H = Z
av:
	cv = m.G1
	if cv != 0 {
		goto aw
	}
	aa = base.B2i32(H&1 == 0)
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	az = H
az:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(Y == 1) != 0 {
		goto aA
	}
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	y = az
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Y == 2) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	aA = y
k:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = 1
	cP = m.G1
	if cP == be {
		n = c
		o = X
		p = k
		q = W
		r = d
		s = i
		t = g
		u = be
		goto a
	}
	h = bd
	goto B
ao:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	ch = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = cg
	a9 = ci
	aw = ch
	goto ap
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aD
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	bd = 0
	goto l
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	Y = cp
	goto ar
as:
	cr = m.G0
	G = cr - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	Z = G + 8 | 1
	ax = G
	goto at
au:
	bb = 1
	m.StepsLeft = b - 1
	ct = Fn9390(m, 20083416, Z, bb)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == bb {
		aB = Z
		aC = aw
		aD = 0
		goto f
	}
	H = ct
	goto av
aw:
	aa = aw
	goto ax
ay:
	if aa != 0 {
		y = H
		goto aD
	}
	ay = *(*int32)(unsafe.Add(a, uint32(H&-2)))
	if ay&255 == 14 {
		aA = ay
		goto k
	}
	az = ay
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cy = m.G1
	if cy == bc {
		aB = az
		aC = aa
		aD = bc
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if y == 0 {
		goto m
	}
	if y&2 != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if cB&31 == 20 {
		aA = y
		goto k
	}
m:
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aB = y
		aC = aa
		aD = 2
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = ax + 16
	bd = aA
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	I = base.B2i32(c == 10)
	goto D
E:
	bf = cR
	goto F
G:
	bg = 0
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	J = d
	aG = 158
	bh = bg
aL:
	c1 = m.G1
	if c1 == 2 {
		goto aM
	}
	bi = bg
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
	K = bh
aP:
	c9 = m.G1
	bj = 0
	if base.B2i32(c9 == bj)|base.B2i32(bi == bj) != 0 {
		goto aQ
	}
	ab = J
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		n = c
		o = h
		p = k
		q = I
		r = d
		s = i
		t = g
		u = 2
		goto a
	}
	w = aI
	goto H
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	J = cY
	aG = cZ
	bh = c0
	goto aL
aT:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	aI = 0
	goto g
aM:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bi = c7
	goto aN
aO:
	if J != 0 {
		K = 0
		goto aP
	}
	aI = 1
	goto g
aQ:
	bk = 0
	m.StepsLeft = b - 1
	da = Fn10763(m, J, aG, bk)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aT
	}
	ab = da
	goto aR
aS:
	if ab == 0 {
		ac = K
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bl == 0 {
		ac = K
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dd&15 == 7 {
		ac = K
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = int32(uint32(de)>>20) & 1
h:
	aI = ac
	goto g
I:
	if w != 0 {
		ah = c
		L = h
		N = k
		O = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if k != 0 {
		goto aU
	}
	aJ = 6
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	aK = aJ
	goto J
aU:
	aJ = 0
	goto aV
K:
	m.StepsLeft = b - 1
	dr = Fn10772(m, c, 158, 2, e)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		n = c
		o = h
		p = aK
		q = w
		r = d
		s = i
		t = g
		u = 3
		goto a
	}
	ad = dr
	goto L
M:
	bm = base.B2i32(ad&-3 == 0)
	if ad&-3 == 0 {
		ah = c
		L = h
		N = bm
		O = w
		goto e
	}
	ae = bm
	goto N
O:
	m.StepsLeft = b - 1
	dv = Fn9874(m, h)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		n = c
		o = h
		p = ae
		q = w
		r = d
		s = i
		t = g
		u = 4
		goto a
	}
	af = dv
	goto P
Q:
	m.StepsLeft = b - 1
	dy = Fn8021(m, d, c, af, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		n = c
		o = af
		p = ae
		q = w
		r = d
		s = i
		t = g
		u = 5
		goto a
	}
	ag = dy
	goto R
S:
	bn = dA
	goto T
V:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = dC
	goto W
X:
	aL = 0
	dE = m.G1
	if dE == 2 {
		goto aW
	}
	f = d
	aN = ai
	bo = aL
aX:
	dM = m.G1
	if dM == 2 {
		goto aY
	}
	aj = aL
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
	B = bo
	bq = aL
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = B
a3:
	dW = m.G1
	bt = 0
	if base.B2i32(dW == bt)|base.B2i32(aj == bt) != 0 {
		goto a4
	}
	ak = aP
a5:
	dZ = m.G1
	if base.B2i32(dZ == 0)&base.B2i32(ak != 10) != 0 {
		aQ = f
		aR = ak
		goto a6
	}
	C = f
	D = ak
d:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	bv = D
a8:
	aQ = C
	aR = bv
a6:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aj == 2) != 0 {
		goto a9
	}
ba:
	d5 = m.G1
	if d5 == 0 {
		goto bb
	}
bc:
	ef = m.G1
	if ef == 1 {
		n = ai
		o = L
		p = N
		q = O
		r = d
		s = i
		t = g
		u = 6
		goto a
	}
	goto Y
aW:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	dK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f = dJ
	aN = dL
	bo = dK
	goto aX
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aU
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aT
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	goto bc
aY:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aj = dS
	goto aZ
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bp
	bq = base.B2i32(bp&8223 != 8194)
	goto a1
a2:
	if bq == 0 {
		goto bd
	}
	if f == 0 {
		C = f
		D = B
		goto d
	}
	if f&3 != 0 {
		C = f
		D = B
		goto d
	}
	bs = base.B2i32(B&31 != 3)
	if B&31 != 3 {
		C = f
		D = bs
		goto d
	}
	aP = bs
	goto a3
bd:
	aO = *(*int32)(unsafe.Add(a, uint32(f+68)))
	dV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dV&30 == 2 {
		goto be
	}
	br = f
bf:
	C = br
	D = aO
	goto d
be:
	br = aO
	goto bf
a4:
	m.StepsLeft = b - 1
	dX = Fn9426(m, 16979098, 41)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aS = f
		aT = aP
		aU = 0
		goto i
	}
	ak = dX
	goto a5
a7:
	m.StepsLeft = b - 1
	d1 = Fn9426(m, 16978910, 40)
	a = m.M
	b = m.StepsLeft
	bu = 1
	d2 = m.G1
	if d2 == bu {
		aS = C
		aT = D
		aU = bu
		goto i
	}
	bv = d1
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8018(m, aR, aQ, aN)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		aS = aQ
		aT = aR
		aU = 2
		goto i
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	am = e + 12
	goto ac
ad:
	ej = m.G1
	if ej == 2 {
		goto bg
	}
	an = d
	aX = Q
	aY = am
bh:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto bi
	}
	bx = 0
bj:
	if base.B2i32(er == 0)|base.B2i32(bx == 0) != 0 {
		goto bk
	}
	bz = an
bl:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = m.G1
	if eL == 1 {
		n = P
		o = Q
		p = al
		q = am
		r = d
		s = i
		t = g
		u = 7
		goto a
	}
	R = bA
	goto ae
bg:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aW)))
	ep = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	an = eo
	aX = ep
	aY = eq
	goto bh
bn:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = an
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	bA = 0
	goto n
bi:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bx = ey
	goto bj
bk:
	by = 1
	m.StepsLeft = b - 1
	ez = Fn10786(m, an, aX, aY, by)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == by {
		goto bn
	}
	bz = ez
	goto bl
bm:
	bA = bz
	goto n
af:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == 0 {
		goto bo
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if a0 == 0 {
		goto bp
	}
	if a0&3 != 0 {
		goto bq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eN&8223 != 8195 {
		goto br
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if eO&31 != 28 {
		l = d
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if a1 == 0 {
		l = d
		goto b
	}
	if a1&3 != 0 {
		l = d
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bB&31 != 3 {
		l = d
		goto b
	}
	if bB&8192 != 0 {
		goto bs
	}
	bC = d
bt:
	l = bC
b:
	a2 = l
	goto ag
bo:
	l = z
	goto b
bp:
	l = z
	goto b
bq:
	l = z
	goto b
br:
	l = z
	goto b
bs:
	bC = z
	goto bt
ah:
	bD = 1
	m.StepsLeft = b - 1
	eQ = Fn8022(m, R, d, a2, P, Q, g, al, bD)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bD {
		n = P
		o = Q
		p = al
		q = a2
		r = d
		s = R
		t = g
		u = 8
		goto a
	}
	bE = eQ
	goto ai
aj:
	m.G0 = e + 16
	m.StepsLeft = b
	return bF
}
func Fn8255(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, s, bD, bE, bF, bG, b, ar, as, t, bH int32
	var bI, bJ, bK, bL, bM, bN, k, bO, at, T, au, h, f, av, bP, bQ int32
	var aw, bR, bS, bT, l, bU, ax, bV, u, bW, bX, bY, bZ, b0, v, b1 int32
	var b2, b3, b4, g, ay, az, U, b5, b6, b7, b8, b9, ca, cb, V, cc int32
	var cd, aA, aB, w, W, ce, aC, X, cf, aD, cg, ch, Y, ci, aE, cj int32
	var ck, cl, cm, aF, x, Z, aa, cn, co, aG, cp, ab, cq, cr, aH, aI int32
	var aJ, aK, cs, ct, cu, cv, cw, cx, y, cy, cz, cA, aL, aM, cB, aN int32
	var aO, cC, aP, aQ, cD, aR, z, cE, cF, ac, cG, cH, n, cI, aS, A int32
	var aT, aU, aV, aW, cJ, cK, aX, ad, cL, aY, aZ, a0, ae, a1, af, a2 int32
	var ag, a3, cM, a4, a5, B, a6, cN, ah, cO, a7, a8, o, e, p, a9 int32
	var cP, ai, cQ, aj, ba, C, cR, ak, al, cS, bb, D, bc, cT, E, F int32
	var am, G, cU, cV, cW, cX, cY, cZ, c0, c1, H, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, bd, da, db, be, dc, dd, de, df, dg, dh, bf, di, dj int32
	var dk, dl, dm, bg, dn, d, do, bh, dp, an, dq, dr, q, ds, bi, I int32
	var bj, bk, bl, bm, dt, du, bn, ao, dv, bo, bp, bq, ap, br, dw, r int32
	var i, aq, dx, bs, J, K, bt, bu, dy, dz, dA, dB, dC, dD, dE, dF int32
	var L, dG, dH, dI, dJ, dK, dL, dM, dN, bv, bw, dO, dP, dQ, dR, dS int32
	var dT, bx, dU, dV, dW, dX, dY, dZ, N, O, P, Q, R, d0, d1, d2 int32
	var d3, d4, d5, S, d6, d7, d8 int32
	var d9, ea int64
	j = 0
	by = m.G1
	if by == 2 {
		goto u
	}
	b = l0
	ar = j
	as = j
	t = j
v:
	bH = m.G1
	if bH == 2 {
		goto w
	}
	k = j
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	h = ar
	f = as
	av = j
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
B:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(k == aw) != 0 {
		goto C
	}
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	l = h
F:
	bU = m.G1
	if l != 0 {
		goto G
	}
	ax = 1
H:
	if ax != 0 {
		goto I
	}
	aO = l
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	aR = aO
L:
	z = aR
o:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	am = z
	G = t
N:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	d = am
P:
	do = m.G1
	if do == 0 {
		goto Q
	}
	bt = b
	bu = f
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
a:
	m.StepsLeft = c
	return
u:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = bD
	ar = bG
	as = bE
	t = bF
	goto v
b:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = R
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	m.StepsLeft = c
	return
w:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	k = bN
	goto x
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&256 != 0 {
		goto a
	}
	T = 0
	au = base.B2i32(b&3 == T) & base.B2i32(b != T)
	h = at
	f = au
	av = base.B2i32(au == T)
	goto z
A:
	if av != 0 {
		z = h
		goto o
	}
	if h&31 != 5 {
		z = h
		goto o
	}
	goto B
C:
	m.StepsLeft = c - 1
	Fn9473(m, b)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		N = b
		O = h
		P = f
		Q = t
		R = 0
		goto b
	}
	goto D
E:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = bT & 48
	goto F
G:
	ax = bU
	goto H
I:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto T
	}
	aN = l
U:
	aO = aN
	goto J
T:
	u = 0
	bW = m.G1
	if bW == 2 {
		goto V
	}
	g = b
	ay = u
	az = u
	U = u
W:
	b5 = m.G1
	if b5 == 2 {
		goto X
	}
	V = u
Y:
	cc = m.G1
	if cc == 0 {
		goto Z
	}
	w = ay
	W = az
aa:
	ce = m.G1
	if w != 0 {
		goto ab
	}
	aC = 1
ac:
	X = 0
	cf = m.G1
	if base.B2i32(cf == X)|base.B2i32(V == X) != 0 {
		goto ad
	}
	aD = X
ae:
	if aD != 0 {
		goto af
	}
	Y = W
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	x = w
	Z = Y
	aa = U
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	ab = x
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = 1
	cB = m.G1
	if cB == aM {
		N = b
		O = l
		P = f
		Q = t
		R = aM
		goto b
	}
	aN = aL
	goto U
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = b1
	ay = b4
	az = b2
	U = b3
	goto W
q:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aK
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aJ
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aL = 0
	goto p
X:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	V = cb
	goto Y
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = 127
	aB = int32(uint32(cd)>>22) & aA
	w = base.B2i32(aB != aA)
	W = aB
	goto aa
ab:
	aC = ce
	goto ac
ad:
	aD = aC
	goto ae
af:
	m.StepsLeft = c - 1
	cg = Fn4504(m, g)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aH = w
		aI = W
		aJ = U
		aK = 0
		goto q
	}
	Y = cg
	goto ag
ah:
	aE = g + 16
	m.StepsLeft = c - 1
	cj = Fn4511(m, Y)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cl&32 != 0 {
		goto am
	}
	aF = aE
an:
	x = aF
	Z = cj
	aa = ck
	goto ai
am:
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cm
	goto an
aj:
	m.StepsLeft = c - 1
	co = Fn9431(m, x, aa, Z)
	a = m.M
	c = m.StepsLeft
	aG = 1
	cp = m.G1
	if cp == aG {
		aH = x
		aI = Z
		aJ = aa
		aK = aG
		goto q
	}
	ab = co
	goto ak
al:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cr&-3145729 | ab
	aL = ab
	goto p
K:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = 12288
	if aP&aQ != aQ {
		goto ao
	}
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = cD
	goto L
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP | 131072
	goto ap
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = z | 256
	cF = m.G0
	ac = cF - 16
	m.G0 = ac
	cG = *(*int32)(unsafe.Add(a, _consts[36]))
	if cG == 0 {
		goto aq
	}
ar:
	n = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	d9 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aS = base.I32_wrap_i64(int64(uint64(d9*base.I64_extend_i32_u(b-cI)) >> 48))
	A = int32(1) << (uint(aS) % 32)
	aT = n + int32(uint32(aS)>>5)<<2
	aU = aT + 1340
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if A&aV != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = int32(int64(A) | int64(aV))
	aW = n + 28
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cK = cJ | 16
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cK)
	aX = *(*int32)(unsafe.Add(a, uint32(n+36)))
	ad = aX + 512
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL + 1
	aY = aT + 1596
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ&A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ & int32(int64(A)^int64(int32(-1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aX+512))) = a0 - 1
g:
	m.G0 = ac + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = ae & 2048
	if a1 == 0 {
		goto as
	}
at:
	ah = base.B2i32(a1 == 0)
	if f != 0 {
		goto au
	}
	a7 = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(a7)%32)&43 != 0 {
		goto av
	}
	a8 = 0
aw:
	if a8 != 0 {
		C = ah
		goto c
	}
	o = b&1 | 20
	e = ah
h:
	if uint32(o) < 4 {
		D = e
		goto d
	}
	if o == 26 {
		goto ax
	}
	if f == 0 {
		C = e
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj&31 != 26 {
		C = e
		goto c
	}
	if aj&127002 == 53274 {
		C = e
		goto c
	}
	if aj&131072 != 0 {
		goto ay
	}
	ba = 1610612736
az:
	ak = e
	al = ba
aA:
	cS = base.B2i32(al&67633151 == 0)
	if al&67633151 == 0 {
		D = ak
		goto d
	}
	E = cS
	F = ak
i:
	am = E
	G = F
	goto N
aq:
	m.StepsLeft = c - 1
	cH = Fn11031(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cH
	goto ar
d:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	cT = base.B2i32(bc&31 != 1)
	if bc&31 != 1 {
		goto a
	}
	E = cT
	F = D
	goto i
aB:
	bb = p & 131072
	if bb != 0 {
		E = bb
		F = e
		goto i
	}
	D = e
	goto d
c:
	cR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = C
	al = cR
	goto aA
as:
	if f == 0 {
		goto aC
	}
	af = ae & 31
	a2 = 0
	if ae&30 == 2 {
		o = af
		e = a2
		goto h
	}
	switch af - 26 {
	case 0, 2:
		o = af
		e = a2
		goto h
	default:
	}
aC:
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag&31 != 26 {
		goto e
	}
	if ag&127002 == 53274 {
		goto e
	}
	if ag&131072 != 0 {
		goto aD
	}
	a3 = 1610612736
aE:
	a4 = a3
aF:
	a5 = a4 | 134217728
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&31 != 26 {
		goto f
	}
	if B&127002 == 53274 {
		goto f
	}
	if a5&268435456 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B & -131078
r:
	goto at
e:
	cM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a4 = cM
	goto aF
aD:
	a3 = 1879048193
	goto aE
f:
	a6 = b + 8
	cN = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cN&1677197312 | a5&-1677197313
	goto r
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = B | 131072
	goto r
au:
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	o = cO & 31
	e = ah
	goto h
av:
	a8 = base.B2i32(uint32(a7) <= 5)
	goto aw
ax:
	if f == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&127007 == 53274 {
		goto aB
	}
	if p&31 != 26 {
		goto j
	}
	if p&127002 == 53274 {
		goto j
	}
	if p&131072 != 0 {
		goto aH
	}
	a9 = 1610612736
aI:
	ai = a9
aJ:
	cQ = base.B2i32(ai&67633151 == 0)
	if ai&67633151 == 0 {
		D = e
		goto d
	}
	E = cQ
	F = e
	goto i
j:
	cP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ai = cP
	goto aJ
aH:
	a9 = 1879048193
	goto aI
ay:
	ba = 1879048193
	goto az
O:
	cV = m.G1
	if cV == 2 {
		goto aK
	}
	H = b
aL:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	bd = 0
aN:
	if base.B2i32(c2 == 0)|base.B2i32(bd == 0) != 0 {
		goto aO
	}
	be = H
aP:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dn = m.G1
	if dn == 1 {
		N = b
		O = am
		P = f
		Q = G
		R = 2
		goto b
	}
	d = bg
	goto P
aK:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	H = c1
	goto aL
aR:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bf
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = H
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bf
	bg = 0
	goto s
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bd = c9
	goto aN
aO:
	m.StepsLeft = c - 1
	da = Fn10567(m, H)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aR
	}
	be = da
	goto aP
aQ:
	bg = be
	goto s
Q:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&127007 != 53274 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh | 256
	dp = m.G0
	an = dp - 16
	m.G0 = an
	dq = *(*int32)(unsafe.Add(a, _consts[36]))
	if dq == 0 {
		goto aS
	}
aT:
	q = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ea = *(*int64)(unsafe.Add(a, uint32(q+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bi = base.I32_wrap_i64(int64(uint64(ea*base.I64_extend_i32_u(d-ds)) >> 48))
	I = int32(1) << (uint(bi) % 32)
	bj = q + int32(uint32(bi)>>5)<<2
	bk = bj + 1340
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if I&bl != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = int32(int64(I) | int64(bl))
	bm = q + 28
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	du = dt | 16
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(du)
	bn = *(*int32)(unsafe.Add(a, uint32(q+36)))
	ao = bn + 512
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv + 1
	bo = bj + 1596
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp&I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp & int32(int64(I)^int64(int32(-1)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bq == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bn+512))) = bq - 1
k:
	m.G0 = an + 16
	if G == 0 {
		J = b
		K = f
		goto l
	}
	if f == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&31 != 26 {
		goto m
	}
	if ap&127002 == 53274 {
		goto m
	}
	if ap&131072 != 0 {
		goto aU
	}
	br = 1610612736
aV:
	r = br
aW:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&31 != 26 {
		goto t
	}
	if i&127002 == 53274 {
		goto t
	}
	if r&268435456 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i & -131078
	J = r
	K = i
l:
	bt = J
	bu = K
	goto R
aS:
	m.StepsLeft = c - 1
	dr = Fn11031(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dr
	goto aT
m:
	dw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	r = dw
	goto aW
aU:
	br = 1879048193
	goto aV
t:
	aq = d + 8
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	bs = r&-1677197313 | dx&1677197312
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs
	J = bs
	K = aq
	goto l
aX:
	*(*int32)(unsafe.Add(a, uint32(d))) = i | 131072
	J = r
	K = i
	goto l
S:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	L = d
aZ:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto a0
	}
	bv = 0
a1:
	if base.B2i32(dG == 0)|base.B2i32(bv == 0) != 0 {
		goto a2
	}
n:
	dZ = m.G1
	if dZ == 1 {
		N = bt
		O = d
		P = bu
		Q = G
		R = 3
		goto b
	}
	goto a
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	L = dF
	goto aZ
a3:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bw
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bx
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = L
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bx
	goto n
a0:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bv = dN
	goto a1
a2:
	bw = 0
	m.StepsLeft = c - 1
	Fn10591(m, L, 4900, L, bw)
	a = m.M
	c = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto a3
	}
	goto n
	goto n
}
func Fn8342(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, h, aL, aM, ak, aN, al, aO, am, an, aP, ao, bT, bU, bV int32
	var bW, bX, bY, bZ, i, b0, b1, aQ, o, ap, b2, b3, b4, b5, b6, aR int32
	var b7, j, aq, f, b8, ar, b9, as, aS, at, aT, ca, L, cb, au, cc int32
	var cd, aU, aV, ce, aW, aX, aY, N, av, k, aw, cf, aZ, p, a0, q int32
	var r, s, l, a1, cg, ch, a2, O, P, ci, t, cj, a3, ck, a4, a5 int32
	var a6, u, n, v, a7, a8, cl, cm, cn, Q, w, co, a9, cp, cq, cr int32
	var cs, ct, ax, cu, cv, cw, R, ay, az, cx, cy, cz, cA, cB, cC, cD int32
	var cE, ba, cF, cG, bb, cH, cI, cJ, cK, cL, cM, cN, aA, cO, cP, cQ int32
	var bc, cR, aB, cS, S, cT, cU, cV, T, cW, cX, U, V, cY, bd, cZ int32
	var aC, W, c0, be, X, bf, bg, bh, bi, bj, c1, c2, bk, Y, g, x int32
	var y, z, c3, Z, bl, bm, bn, bo, aD, aa, ab, ac, ad, ae, c4, c5 int32
	var bp, aE, bq, c6, c7, aF, c8, br, c9, af, aG, da, db, ag, dc, bs int32
	var dd, de, aH, df, bt, dg, aI, bu, ah, aJ, A, dh, bv, bw, B, di int32
	var ai, dj, dk, dl, aj, bx, by, bz, bA, bB, dm, dn, bC, aK, do, dp int32
	var dq, C, D, E, F, G, H, I, J, K, dr, ds, dt, du, dv, dw int32
	var e, dx, dy, dz int32
	c = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	h = l0
	aL = c
	aM = c
	ak = c
	aN = c
	al = c
	aO = c
	am = c
	an = c
	aP = c
	ao = c
i:
	bT = m.G1
	if bT == 2 {
		goto j
	}
	i = c
k:
	b0 = m.G1
	if b0 == 0 {
		goto l
	}
	aq = aL
	f = aN
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	N = aq
	av = aM
	k = aO
	aw = aP
o:
	cf = m.G1
	if cf == 0 {
		goto p
	}
	aZ = am
	p = ao
q:
	a0 = N
	q = av
	r = ak
	s = al
	l = aZ
	a1 = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto s
	}
	O = a0
	P = a1
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	a5 = O
	a6 = q
	u = P
v:
	n = a5
	v = a6
	a7 = r
	a8 = s
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto x
	}
	Q = a7
	w = a8
y:
	co = m.G1
	a9 = 0
	if base.B2i32(co == a9)|base.B2i32(i == a9) != 0 {
		goto z
	}
	aB = Q
A:
	cS = m.G1
	if cS != 0 {
		goto B
	}
	S = base.B2i32(aB == 0)
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	U = S
	V = w
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
G:
	aC = U
	W = V
e:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	bh = n
	bi = v
	bj = aC
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	bk = bi
K:
	Y = bh
	g = bk
	x = bj
	y = W
	z = u
d:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
	bm = Y
	bn = l
M:
	bo = bm
	aD = g
	aa = x
	ab = y
	ac = bn
	ad = z
	ae = p
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	af = bo
	aG = aD
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	ag = af
R:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
	aH = ag
T:
	df = m.G1
	if df == 0 {
		goto U
	}
V:
	bt = aH
W:
	dg = m.G1
	if dg == 0 {
		goto X
	}
	ah = h
	aJ = bt
	A = aG
Y:
	dh = m.G1
	if ah != 0 {
		goto Z
	}
	bv = 1
aa:
	if bv != 0 {
		goto ab
	}
	bA = ah
	bB = aJ
ac:
	dm = m.G1
	if dm == 0 {
		goto ad
	}
	aK = bB
ae:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 4) != 0 {
		goto af
	}
a:
	dq = m.G1
	if dq == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
h:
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
	h = bI
	aL = bS
	aM = bJ
	ak = bK
	aN = bL
	al = bM
	aO = bN
	am = bO
	an = bP
	aP = bQ
	ao = bR
	goto i
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = K
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 44
	m.StepsLeft = b
	return
j:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	i = bZ
	goto k
l:
	b1 = m.G0
	aQ = b1 - 16
	m.G0 = aQ
	o = 0
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	b2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b2 == o {
		goto ai
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(ap+584)))
	if b4 != 0 {
		j = o
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b5 != 0 {
		j = o
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if b6&1 != 0 {
		j = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	if aR == 0 {
		j = 1
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aR+332)))
	j = base.B2i32(b7 == 0)
c:
	aq = j
	f = aQ
	goto m
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(ap+24)))
	if b3 != 1 {
		j = o
		goto c
	}
	goto aj
n:
	if aq == 0 {
		goto ak
	}
al:
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	aX = aW + 584
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = base.B2i32(aY == 0)
	av = aY
	k = aW
	aw = aX
	goto o
ak:
	ar = 0
	b9 = m.G0
	as = b9 - 16
	m.G0 = as
	aS = *(*int32)(unsafe.Add(a, _consts[36]))
	if aS == ar {
		goto am
	}
	L = aS
an:
	if L != 0 {
		goto ao
	}
ap:
	au = L
f:
	m.StepsLeft = b - 1
	cc = Fn5522(m, au)
	a = m.M
	b = m.StepsLeft
	aU = cc
aq:
	aV = 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aV))))
	m.G0 = as + aV
	if int32(uint32(ce)>>7) == 0 {
		goto a
	}
	goto al
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(L+328)))
	aU = cd
	goto aq
am:
	m.StepsLeft = b - 1
	at = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = ar
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if aT == 0 {
		au = ar
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	L = ca
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, _consts[39]))
	if cb == 0 {
		goto ar
	}
	goto ap
p:
	if N != 0 {
		bo = N
		aD = av
		aa = ak
		ab = al
		ac = am
		ad = an
		ae = ao
		goto N
	}
	aZ = 0
	p = k + 580
	goto q
s:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ch+l*12+8)))
	O = a2
	P = base.B2i32(a2 == 0)
	goto t
u:
	if P != 0 {
		Y = O
		g = q
		x = r
		y = s
		z = P
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(O+288)))
	cj = base.B2i32(t == 0)
	if t == 0 {
		Y = cj
		g = q
		x = r
		y = s
		z = t
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	ck = base.B2i32(a3 <= 0)
	if a3 <= 0 {
		Y = ck
		g = q
		x = r
		y = s
		z = t
		goto d
	}
	a4 = 0
	a5 = a4
	a6 = a4
	u = t
	goto v
x:
	cm = *(*int32)(unsafe.Add(a, _consts[89]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+n)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cn
	Q = f + 8
	w = f + 12
	goto y
z:
	cp = m.G1
	if cp == 2 {
		goto as
	}
	R = u
	ay = Q
	az = w
at:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto au
	}
	ba = 0
av:
	if base.B2i32(cx == 0)|base.B2i32(ba == 0) != 0 {
		goto aw
	}
	bb = R
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		C = h
		D = n
		E = v
		F = Q
		G = w
		H = l
		I = u
		J = p
		K = 0
		goto b
	}
	aB = bc
	goto A
as:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ax)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	R = cu
	ay = cv
	az = cw
	goto at
az:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	bc = 0
	goto g
au:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ba = cE
	goto av
aw:
	m.StepsLeft = b - 1
	cF = Fn9336(m, R, ay, az)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto az
	}
	bb = cF
	goto ax
ay:
	bc = bb
	goto g
B:
	S = aB
	goto C
D:
	if S != 0 {
		aC = S
		W = w
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	T = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	cW = base.B2i32(T == 0)
	if T == 0 {
		aC = T
		W = cW
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = T
	V = cX
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cZ = m.G1
	if cZ == bd {
		C = h
		D = n
		E = v
		F = U
		G = V
		H = l
		I = u
		J = p
		K = bd
		goto b
	}
	goto G
H:
	be = n + 4
	X = v + 1
	bf = *(*int32)(unsafe.Add(a, _consts[88]))
	bg = base.B2i32(X < bf)
	if X < bf {
		n = be
		v = X
		a7 = bg
		a8 = W
		goto w
	}
	bh = be
	bi = X
	bj = bg
	goto I
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	bk = c2
	goto K
L:
	Z = l + 1
	bl = base.B2i32(uint32(Z) < uint32(g))
	if uint32(Z) < uint32(g) {
		a0 = bl
		q = g
		r = x
		s = y
		l = Z
		a1 = z
		goto r
	}
	bm = bl
	bn = Z
	goto M
O:
	c5 = *(*int32)(unsafe.Add(a, _consts[88]))
	if 0 < c5 {
		goto aA
	}
	br = aD
aB:
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[90]))
	af = base.B2i32(c9 <= 16)
	aG = br
	goto P
aA:
	bp = 0
	aE = bp
	bq = bp
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[89]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+aE)))
	m.StepsLeft = b - 1
	Fn5740(m, c7, 8)
	a = m.M
	b = m.StepsLeft
	aF = bq + 1
	c8 = *(*int32)(unsafe.Add(a, _consts[88]))
	if aF < c8 {
		aE = aE + 4
		bq = aF
		goto aC
	}
	br = aF
	goto aB
Q:
	if af != 0 {
		bt = af
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 16
	db = *(*int32)(unsafe.Add(a, _consts[89]))
	ag = db
	goto R
S:
	bs = 16
	m.StepsLeft = b - 1
	dd = Fn5738(m, ag, bs, 4, bs)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		C = h
		D = ag
		E = aG
		F = aa
		G = ab
		H = ac
		I = ad
		J = ae
		K = 2
		goto b
	}
	aH = dd
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[89])) = aH
	goto V
X:
	if h == 0 {
		goto a
	}
	aI = k + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	ah = base.B2i32(bu == aI)
	aJ = bu
	A = aI
	goto Y
Z:
	bv = dh
	goto aa
ab:
	bw = ah
	B = aJ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di != 0 {
		goto aE
	}
	ai = B - 268
aF:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 3) != 0 {
		goto aG
	}
aH:
	dl = m.G1
	if dl == 0 {
		goto aI
	}
	by = ai
	bz = B
aJ:
	bA = by
	bB = bz
	goto ac
aE:
	ai = bw
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8250(m, ai)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		C = ai
		D = B
		E = A
		F = aa
		G = ab
		H = ac
		I = ad
		J = ae
		K = 3
		goto b
	}
	goto aH
aI:
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	bx = base.B2i32(A != aj)
	if A != aj {
		bw = bx
		B = aj
		goto aD
	}
	by = bx
	bz = aj
	goto aJ
ad:
	dn = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dn != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if bC == 0 {
		goto a
	}
	aK = bC
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8250(m, aK)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		C = bA
		D = aK
		E = A
		F = aa
		G = ab
		H = ac
		I = ad
		J = ae
		K = 4
		goto b
	}
	goto a
ag:
	m.G0 = f + 16
	goto ah
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bJ, bK, bL, bM, bN, r, bO, bP, bQ, bR, bS, bT, bU, v, H int32
	var d, I, aK, aL, aM, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aN int32
	var b4, ah, y, q, b5, J, b6, aO, b7, b8, ai, b9, aP, w, ca, aQ int32
	var aR, cb, aS, cc, z, aj, aT, K, aU, aV, L, ak, al, cd, am, ce int32
	var cf, cg, ch, ci, N, cj, ck, cl, cm, x, O, aW, aX, cn, co, cp int32
	var cq, cr, cs, ct, D, cu, cv, aY, cw, P, s, cx, aZ, cy, a0, cz int32
	var cA, a1, cB, cC, a2, Q, cD, cE, a3, cF, R, cG, cH, cI, cJ, A int32
	var cK, cL, cM, cN, S, T, cO, cP, cQ, cR, cS, cT, U, cU, cV, cW int32
	var a4, a5, cX, a6, c, e, f, cY, cZ, c0, B, c1, c2, V, c3, c4 int32
	var c5, an, c6, c7, c8, a7, c9, a8, E, F, da, a9, db, ba, dc, dd int32
	var de, bb, df, W, G, dg, dh, di, ao, dj, dk, X, dl, dm, dn, bc int32
	var bd, ap, aq, do, be, bf, ar, as, at, dp, Y, dq, dr, ds, dt, du int32
	var Z, dv, dw, dx, bg, bh, bi, dy, dz, dA, dB, dC, dD, dE, au, dF int32
	var dG, av, bj, dH, aa, ab, aw, dI, bk, dJ, dK, t, dL, ax, dM, dN int32
	var dO, bl, dP, dQ, bm, bn, bo, dR, dS, dT, dU, dV, dW, ac, dX, dY int32
	var dZ, bp, d0, bq, ay, br, bs, d1, bt, az, aA, aB, ad, d2, d3, d4 int32
	var ae, d5, d6, d7, bu, bv, bw, bx, by, d8, d9, aC, ea, bz, eb, ec int32
	var ed, ee, ef, bA, eg, eh, aD, bB, ei, ej, ek, el, em, en, eo, bC int32
	var ep, eq, aE, er, aF, aG, es, bD, et, eu, ev, ew, ex, ey, ez, eA int32
	var bE, eB, eC, eD, eE, eF, i, j, k, l, n, o, eG, eH, eI, eJ int32
	var eK, eL, u, eM, eN, eO int32
	var eP, g, eQ, aH, af, bF, bG, ag, eR, aI, bH, aJ, bI, p float64
	C = 0
	bJ = m.G1
	if bJ == 2 {
		goto i
	}
	v = l0
	H = l1
	d = l2
	I = C
	aK = C
	aL = C
	aM = C
	g = float64(0)
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = C
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	ah = aK
	y = aL
	q = aM
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	J = ah
p:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(h == aO) != 0 {
		goto q
	}
	ai = I
r:
	b9 = m.G1
	if b9 == 0 {
		c = ai
		e = J
		f = y
		goto b
	}
	aP = ai
	w = J
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	L = aP
	ak = w
	al = y
u:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	a6 = L
w:
	c = a6
	e = ak
	f = al
b:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	B = v
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	V = B
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	an = V
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	a7 = an
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	E = a7
	F = d
I:
	da = m.G1
	if E != 0 {
		goto J
	}
	a9 = 1
K:
	if a9 != 0 {
		goto L
	}
	af = g
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	W = E
	G = F
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	ao = e
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
	X = W
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	bc = G
U:
	bd = X
	ap = ao
	bF = af
	aq = bc
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	bf = bd
	bG = bF
X:
	ar = bf
	as = aq
	at = ap
	ag = bG
Y:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
	bq = ar
aa:
	ay = bq
	br = as
	bs = at
	bH = ag
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	bt = ay
	az = br
	aA = c
	aB = bs
	ad = f
	aJ = bH
ad:
	d2 = m.G1
	if d2 == 0 {
		goto ae
	}
	ae = bt
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	d7 = m.G1
	if d7 == 0 {
		goto ai
	}
	bu = ae
	bv = az
	bw = aA
	bx = aB
	by = ad
	bI = aJ
aj:
	d8 = m.G1
	if d8 == 0 {
		goto ak
	}
	aC = bu
al:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 9) != 0 {
		goto am
	}
an:
	eF = m.G1
	if eF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 36
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eP = *(*float64)(unsafe.Add(a, uint32(r)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = bO
	H = bU
	d = bP
	I = bQ
	aK = bR
	aL = bS
	aM = bT
	g = eP
	goto j
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = o
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(u)+28)) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 36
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
	aN = b3 - 16
	m.G0 = aN
	b4 = *(*int32)(unsafe.Add(a, _consts[91]))
	ah = 0
	y = base.B2i32(b4 != d)
	q = aN
	goto n
o:
	if y != 0 {
		aP = I
		w = ah
		goto s
	}
	J = 19467812
	goto p
q:
	m.StepsLeft = b - 1
	b7 = Fn8440(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = v
		j = d
		k = I
		l = J
		n = y
		p = g
		o = 0
		goto a
	}
	ai = b7
	goto r
t:
	if d == 0 {
		goto ap
	}
	aQ = 0
	aR = base.B2i32(d&3 == aQ)
	if aR == aQ {
		goto aq
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.B2i32(cb&31 == 12)
	if aS == 0 {
		goto ar
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = cc & -2
	aj = z
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 19467748 {
		goto at
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aT != 0 {
		aj = aT
		goto as
	}
	c = 0
	e = w
	f = z
	goto b
ap:
	c = 0
	e = w
	f = y
	goto b
aq:
	c = 0
	e = w
	f = aR
	goto b
ar:
	c = 0
	e = w
	f = aS
	goto b
at:
	K = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if K == 0 {
		bt = v
		az = d
		aA = K
		aB = w
		ad = z
		aJ = g
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z+56)))
	aV = base.B2i32(z != 19467848)
	if z != 19467848 {
		c = K
		e = aU
		f = aV
		goto b
	}
	L = K
	ak = aU
	al = aV
	goto u
v:
	am = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	x = L
	O = d
	aW = am
	aX = am
av:
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	D = am
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
	P = aW
	s = aX
az:
	cx = m.G1
	if P != 0 {
		goto aA
	}
	aZ = 1
aB:
	if aZ == 0 {
		goto c
	}
	cy = m.G1
	a0 = 0
	if base.B2i32(cy == a0)|base.B2i32(D == a0) != 0 {
		goto aC
	}
	a1 = P
aD:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
	Q = a1
aF:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
	R = Q
aH:
	cG = m.G1
	if cG == 0 {
		goto aI
	}
aJ:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
	A = R
aL:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
aN:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(D == 3) != 0 {
		goto aO
	}
c:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	cX = m.G1
	if cX == a5 {
		i = v
		j = d
		k = L
		l = ak
		n = al
		p = g
		o = a5
		goto a
	}
	a6 = a4
	goto w
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = cj
	O = cm
	aW = ck
	aX = cl
	goto av
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = T
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = s
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a4 = 0
	goto f
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	D = ct
	goto ax
ay:
	cv = m.G0
	aY = cv - 32
	m.G0 = aY
	cw = *(*int32)(unsafe.Add(a, uint32(x+2500)))
	P = cw
	s = aY
	goto az
aA:
	aZ = cx
	goto aB
aC:
	m.StepsLeft = b - 1
	cz = Fn8442(m, s, 16, x)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		S = P
		T = 0
		goto d
	}
	a1 = cz
	goto aD
aE:
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(cC) <= 1 {
		goto aQ
	}
	a2 = 4
aR:
	Q = a2
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	a2 = 5
	goto aR
aG:
	m.StepsLeft = b - 1
	cE = Fn4143(m, s, Q, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cF = m.G1
	if cF == a3 {
		S = Q
		T = a3
		goto d
	}
	R = cE
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn12595(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cI = Fn8443(m, 19467812, x, R)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		S = R
		T = 2
		goto d
	}
	A = cI
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	if O == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	if A&3 != 0 {
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5546(m, O, A)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		S = A
		T = 3
		goto d
	}
	goto c
aP:
	m.G0 = s + 32
	a4 = x
	goto f
x:
	m.StepsLeft = b - 1
	cZ = Fn8479(m, v, H, d, e, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = v
		j = d
		k = c
		l = e
		n = f
		p = g
		o = 2
		goto a
	}
	B = cZ
	goto y
z:
	switch B {
	case 0:
		bu = B
		bv = d
		bw = c
		bx = e
		by = f
		bI = g
		goto aj
	default:
		ay = B
		br = d
		bs = e
		bH = g
		goto ab
	case 2:
	}
	goto A
B:
	if c != 0 {
		a7 = B
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	V = q + 8
	goto C
D:
	m.StepsLeft = b - 1
	c4 = Fn8446(m, d, V, 8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = V
		j = d
		k = c
		l = e
		n = f
		p = g
		o = 3
		goto a
	}
	an = c4
	goto E
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = an
	ap = c7
	bF = g
	aq = c8
	goto V
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	E = base.B2i32(a8 == 0)
	F = a8
	goto I
J:
	a9 = da
	goto K
L:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto aS
	}
	aH = g
aT:
	dd = m.G1
	if dd == 0 {
		ar = E
		as = F
		at = e
		ag = aH
		goto Y
	}
	af = aH
	goto M
aS:
	ba = 1
	m.StepsLeft = b - 1
	eQ = m.T0[F].(func(*base.Module, int32, int32) float64)(m, c, ba)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == ba {
		i = E
		j = F
		k = c
		l = e
		n = f
		p = g
		o = 4
		goto a
	}
	aH = eQ
	goto aT
N:
	bb = e + 16
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = df
	G = bb
	goto O
P:
	m.StepsLeft = b - 1
	dh = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = W
		j = G
		k = c
		l = e
		n = f
		p = af
		o = 5
		goto a
	}
	ao = dh
	goto Q
R:
	dk = *(*int32)(unsafe.Add(a, uint32(G)))
	X = dk
	goto S
T:
	m.StepsLeft = b - 1
	dm = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = X
		j = G
		k = c
		l = ao
		n = f
		p = af
		o = 6
		goto a
	}
	bc = dm
	goto U
W:
	be = int32(uint32(aq) >> 6)
	bf = be
	bG = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(ap)>>5)), float64(6.7108864e+07)), base.F64_convert_i32_u(be)), float64(1.1102230246251565e-16))
	goto X
Z:
	Y = 0
	dq = m.G1
	if dq == 2 {
		goto aU
	}
	aI = ag
	bg = Y
	bh = Y
	bi = Y
aV:
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	au = Y
aX:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	aa = bg
	ab = bh
	aw = bi
aZ:
	dI = m.G1
	bk = 0
	if base.B2i32(dI == bk)|base.B2i32(au == bk) != 0 {
		goto a0
	}
	t = aa
a1:
	dL = m.G1
	if dL == 0 {
		goto a2
	}
	ax = ab
a3:
	dM = m.G1
	if dM == 0 {
		goto a4
	}
a5:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(au == 1) != 0 {
		goto a6
	}
e:
	dQ = m.G1
	if dQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = m.G1
	if d0 == 1 {
		i = ar
		j = as
		k = c
		l = at
		n = f
		p = ag
		o = 7
		goto a
	}
	bq = bp
	goto aa
aU:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(du)))
	eR = *(*float64)(unsafe.Add(a, uint32(Z)))
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aI = eR
	bg = dx
	bh = dv
	bi = dw
	goto aV
h:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bo
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aw
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bp = 0
	goto g
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	au = dE
	goto aX
aY:
	dG = m.G0
	av = dG - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dH = *(*int32)(unsafe.Add(a, _consts[92]))
	aa = bj
	ab = dH
	aw = av
	goto aZ
a0:
	m.StepsLeft = b - 1
	dJ = Fn5541(m, aa, ab, 4, 20)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bm = aa
		bn = ab
		bo = 0
		goto h
	}
	t = dJ
	goto a1
a2:
	*(*float64)(unsafe.Add(a, uint32(t+12))) = aI
	ax = base.B2i32(t == 0)
	goto a3
a4:
	if ax != 0 {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dN&8 != 0 {
		goto e
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn10498(m, t)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dP = m.G1
	if dP == bl {
		bm = t
		bn = ax
		bo = bl
		goto h
	}
	goto e
a7:
	m.G0 = aw + 16
	bp = t
	goto g
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return ay
ae:
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[63]))
	ae = d4
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4979(m, ae, 16816807, q)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = ae
		j = az
		k = aA
		l = aB
		n = ad
		p = aJ
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = d9
	goto al
am:
	bz = 0
	eb = m.G1
	if eb == 2 {
		goto a8
	}
	aD = aC
	bB = bz
a9:
	ei = m.G1
	if ei == 2 {
		goto ba
	}
	bC = bz
bb:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	aF = aD
	aG = bB
bd:
	es = m.G1
	bD = 0
	if base.B2i32(es == bD)|base.B2i32(bC == bD) != 0 {
		goto be
	}
bf:
	eu = m.G1
	if eu == 0 {
		goto bg
	}
bh:
	eE = m.G1
	if eE == 1 {
		i = aC
		j = bv
		k = bw
		l = bx
		n = by
		p = bI
		o = 9
		goto a
	}
	goto an
a8:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aD = eg
	bB = eh
	goto a9
bi:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aG
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	goto bh
ba:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bC = eo
	goto bb
bc:
	eq = m.G0
	aE = eq - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	er = *(*int32)(unsafe.Add(a, _consts[63]))
	aF = er
	aG = aE
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 16998629, aG)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, f, i, bK, W int32
	var X, c4, c5, c6, c7, c8, c9, da, l, db, Y, dc, bL, dd, bM, Z int32
	var de, bN, df, dg, aa, G, H, I, dh, bO, di, dj, ar, dk, a4, dl int32
	var dm, dn, do, dp, as, dq, dr, ds, dt, J, A, bP, bQ, du, dv, dw int32
	var dx, dy, dz, dA, ab, dB, dC, bR, j, at, dD, bS, dE, bT, dF, dG int32
	var a5, dH, n, dI, ac, dJ, dK, dL, dM, bU, dN, a6, dO, ad, dP, au int32
	var av, dQ, bV, dR, dS, dT, dU, aw, dV, bW, dW, dX, bX, a7, dY, ax int32
	var ay, az, aA, dZ, d0, d1, d2, d3, d4, aB, d5, d6, d7, bY, bZ, d8 int32
	var aC, d9, ea, aD, eb, ec, ed, a8, ee, o, k, b0, aE, B, ef, eg int32
	var ae, eh, b1, g, a9, ei, ej, b2, b3, ek, p, b4, el, b5, b6, b7 int32
	var K, L, af, ag, em, b8, en, eo, ep, eq, er, ba, es, et, c, b9 int32
	var eu, ev, ew, ex, ey, ez, eA, N, eB, bb, eC, eD, ca, cb, bc, eE int32
	var cc, eF, eG, cd, eH, eI, O, eJ, eK, ce, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, cf, eU, eV, cg, eW, ah, ai, eX, eY, eZ, e0, e1, e2 int32
	var bd, e3, e4, e5, e6, e7, e8, aj, e9, ch, fa, fb, fc, fd, fe, be int32
	var ff, fg, d, ci, fh, fi, fj, fk, fl, fm, fn, P, fo, bf, fp, fq int32
	var cj, ck, bg, fr, cl, fs, ft, cm, fu, fv, Q, fw, fx, cn, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, co, fH, fI, cp, fJ, ak, al, fK, fL int32
	var fM, fN, fO, fP, bh, fQ, fR, fS, fT, fU, aF, am, aG, fV, fW, cq int32
	var bi, bj, fX, cr, bk, fY, aH, fZ, f0, f1, f2, f3, aI, f4, f5, f6 int32
	var cs, ct, cu, f7, f8, f9, ga, gb, gc, gd, bl, ge, gf, bm, cv, gg int32
	var aJ, aK, bn, gh, cw, gi, gj, y, gk, bo, gl, gm, gn, cx, gp, gq int32
	var cy, cz, cA, gr, gs, gt, gu, gv, gw, aL, gx, gy, gz, cB, gA, bp int32
	var gB, R, cC, cD, cE, gC, cF, gD, cG, gE, gF, gG, aM, aN, aO, aP int32
	var gH, gI, gJ, bq, gK, S, an, aQ, aR, aS, gL, cH, gM, gN, gO, gP int32
	var gQ, aT, gR, gS, gT, gU, br, bs, bt, cI, gV, gW, gX, gY, gZ, g0 int32
	var g1, bu, g2, g3, T, aU, aV, C, g4, cJ, cK, g5, g6, g7, g8, bv int32
	var g9, bw, ha, hb, cL, hc, cM, cN, hd, he, hf, hg, hh, hi, aW, hj int32
	var hk, hl, cO, hm, cP, hn, q, r, s, t, u, v, ho, hp, hq, hr int32
	var hs, ht, D, hu, hv, hw int32
	var cQ, hx, hy, h, e, hz, E, hA, hB, bx, by, hC, bz, bA, cR, hD float64
	var ao, U, aX, hE, F, hF, hG, bB, bC, hH, bD, bE, cS, hI, ap, V float64
	var aY, aZ, a0, hJ, cT, bF, bG, hK, a1, hL, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cQ = float64(0)
	cU = m.G1
	if cU == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	h = cQ
	X = aq
	e = cQ
u:
	c4 = m.G1
	if c4 == 2 {
		goto v
	}
	l = aq
w:
	db = m.G1
	if db != 0 {
		goto x
	}
	Y = i & 1
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	dh = m.G1
	bO = 0
	if base.B2i32(dh == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aD = aa
G:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	o = a8
	k = aC
	b0 = G
	aE = H
	B = I
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	ae = b0
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	aj = o
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fU = m.G1
	if fU == 0 {
		cq = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aZ = aX
	aG = ag
	a0 = aY
l:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cT = aZ
Z:
	cq = aF
	bi = am
	bj = aG
	bF = a0
	bG = cT
X:
	fX = m.G1
	if fX == 0 {
		goto aa
	}
	bk = cq
	a1 = bG
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gB = m.G1
	if gB == 0 {
		goto ae
	}
	R = bp
	cC = g
	cD = bi
	bI = a1
	cE = bj
	bJ = bF
af:
	gC = m.G1
	if gC == 0 {
		goto ag
	}
	aM = k
	aN = cC
	aO = cD
	aP = cE
ah:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	a2 = bI
	aS = aP
	a3 = bJ
j:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cP = S
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 36
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hx = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hy = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cZ
	i = c3
	bK = c0
	W = c1
	h = hx
	X = c2
	e = hy
	goto u
a:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = v
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 36
	m.StepsLeft = b
	return 0
v:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	l = da
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	de = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	df = *(*int32)(unsafe.Add(a, uint32(bN)))
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = dg
	H = de
	I = df
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		b0 = dd
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 20116836
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 20118364
at:
	Z = bM
	goto g
ar:
	Z = 20116832
	goto g
aq:
	Z = 20116828
	goto g
as:
	bM = 20116764
	goto at
B:
	m.StepsLeft = b - 1
	di = Fn7358(m, i, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		q = aa
		r = i
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 0
		goto a
	}
	ar = di
	goto C
D:
	a4 = 0
	dl = m.G1
	if dl == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	du = m.G1
	if du == 2 {
		goto aw
	}
	ab = a4
ax:
	dB = m.G1
	if dB == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dD = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dI = m.G1
	if dI != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
aH:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dO = m.G1
	if dO == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	aw = au
aP:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bX = aw
aR:
	a7 = bX
n:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bZ = 1
	d8 = m.G1
	if d8 == bZ {
		q = aa
		r = ar
		s = G
		t = H
		w = h
		u = I
		x = e
		v = bZ
		goto a
	}
	aC = bY
	goto E
au:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = dq
	A = dt
	bP = dr
	bQ = ds
	goto av
h:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aA
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bY = 0
	goto o
aw:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ab = dA
	goto ax
ay:
	dC = m.G0
	bR = dC - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dD
	goto aB
aC:
	dE = m.G1
	bT = 0
	if base.B2i32(dE == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dH = m.G1
	if dH == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dF = Fn7364(m, J, A)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dF
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if dK&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dM = Fn4191(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dN = m.G1
	if dN == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dM
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	bV = 1
	m.StepsLeft = b - 1
	Fn7325(m, au, av, bV)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bV {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dU
	goto aP
aQ:
	bW = 1
	m.StepsLeft = b - 1
	dW = Fn10772(m, aw, 43, bW, j)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bW {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bX = dW
	goto aR
aS:
	m.G0 = j + 16
	bY = a7
	goto o
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = ea
	goto G
H:
	m.StepsLeft = b - 1
	ec = Fn8559(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		q = aD
		r = aC
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 2
		goto a
	}
	a8 = ec
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = eg&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		a2 = h
		aS = B
		a3 = e
		goto j
	case 11:
		R = o
		cC = ae
		cD = aE
		bI = h
		cE = B
		bJ = e
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b1
	a9 = b1 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b4 = p & 1
	if b4 != 0 {
		aF = o
		am = p
		aZ = h
		aG = b4
		a0 = e
		goto l
	}
	el = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = el
		goto d
	}
	b5 = p & 2
	if b5 != 0 {
		K = p
		L = b5
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = base.B2i32(b6&31 == 10)
	if b6&31 == 10 {
		aF = o
		am = p
		aZ = h
		aG = b7
		a0 = e
		goto l
	}
	K = p
	L = b7
d:
	af = K
	ag = L
	goto Q
aV:
	ej = base.B2i32(g == 0)
	if g == 0 {
		K = ej
		L = B
		goto d
	}
	b2 = g & 2
	if b2 != 0 {
		K = b2
		L = B
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	ek = base.B2i32(b3&31 != 10)
	if b3&31 != 10 {
		K = ek
		L = B
		goto d
	}
	goto aW
R:
	b8 = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	c = g
	b9 = b8
	E = float64(0)
aY:
	eu = m.G1
	if eu == 2 {
		goto aZ
	}
	N = b8
a0:
	eB = m.G1
	if eB != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	bc = bb
a4:
	eE = m.G1
	cc = 0
	if base.B2i32(eE == cc)|base.B2i32(N == cc) != 0 {
		goto a5
	}
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
	cd = bc
a8:
	eH = m.G1
	if eH == 0 {
		goto a9
	}
	O = cd
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
bc:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eM = m.G1
	if eM == 0 {
		goto bf
	}
	by = bx
bg:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	bA = bz
bk:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eS = m.G1
	if eS == 0 {
		goto bn
	}
	cR = bA
bo:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cg = c
bq:
	eW = m.G1
	if eW == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e6 = m.G1
	if e6 == 1 {
		q = o
		r = k
		s = g
		t = af
		w = h
		u = ag
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ba)))
	hz = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c = es
	b9 = et
	E = hz
	goto aY
e:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ai
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	U = float64(0)
	goto b
aZ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	N = eA
	goto a0
a1:
	bb = b9
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	ca = 0
	cb = base.B2i32(c&1 == ca)
	if cb == ca {
		goto bu
	}
	bc = cb
	goto a4
bs:
	eD = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cd = eD
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn5041(m, c, 16799056)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eI&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cR = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hA = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hA
	goto b
bd:
	m.StepsLeft = b - 1
	hB = Fn4176(m, c)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eL = m.G1
	if eL == ce {
		ah = O
		ao = E
		ai = ce
		goto e
	}
	bx = hB
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hC = Fn7584(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hC
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn5041(m, c, 16799056)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cf = 4
	m.StepsLeft = b - 1
	eU = Fn7561(m, c, cf, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ah = O
		ao = cR
		ai = cf
		goto e
	}
	cg = eU
	goto bq
br:
	hD = *(*float64)(unsafe.Add(a, uint32(cg+12)))
	U = hD
	goto b
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e8
	goto U
V:
	ch = 0
	fa = m.G1
	if fa == 2 {
		goto bw
	}
	d = aj
	ci = ch
	F = float64(0)
bx:
	fh = m.G1
	if fh == 2 {
		goto by
	}
	P = ch
bz:
	fo = m.G1
	if fo != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fp = m.G1
	if fp == 0 {
		goto bC
	}
	bg = bf
bD:
	fr = m.G1
	cl = 0
	if base.B2i32(fr == cl)|base.B2i32(P == cl) != 0 {
		goto bE
	}
bF:
	ft = m.G1
	if ft == 0 {
		goto bG
	}
	cm = bg
bH:
	fu = m.G1
	if fu == 0 {
		goto bI
	}
	Q = cm
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	bC = bB
bP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fC = m.G1
	if fC == 0 {
		goto bS
	}
	bE = bD
bT:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fF = m.G1
	if fF == 0 {
		goto bW
	}
	cS = bE
bX:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	cp = d
bZ:
	fJ = m.G1
	if fJ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fT = m.G1
	if fT == 1 {
		q = aj
		r = k
		s = g
		t = af
		w = aX
		u = ag
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	hE = *(*float64)(unsafe.Add(a, uint32(be)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(be)+4))
	d = ff
	ci = fg
	F = hE
	goto bx
f:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = al
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	V = float64(0)
	goto c
by:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	P = fn
	goto bz
bA:
	bf = ci
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	cj = 0
	ck = base.B2i32(d&1 == cj)
	if ck == cj {
		goto b3
	}
	bg = ck
	goto bD
b1:
	fq = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cm = fq
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = fv&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cS = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hF = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hF
	goto c
bM:
	m.StepsLeft = b - 1
	hG = Fn4176(m, d)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fy = m.G1
	if fy == cn {
		ak = Q
		ap = F
		al = cn
		goto f
	}
	bB = hG
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hH = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hH
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	co = 4
	m.StepsLeft = b - 1
	fH = Fn7561(m, d, co, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ak = Q
		ap = cS
		al = co
		goto f
	}
	cp = fH
	goto bZ
b0:
	hI = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	V = hI
	goto c
Y:
	m.StepsLeft = b - 1
	hJ = Fn7389(m, g, am)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		q = aF
		r = k
		s = g
		t = am
		w = aZ
		u = aG
		x = a0
		v = 5
		goto a
	}
	cT = hJ
	goto Z
aa:
	cr = k + 12
	hK = *(*float64)(unsafe.Add(a, uint32(cr)))
	bk = cr
	a1 = base.F64_add(bG, hK)
	goto ab
ac:
	aH = 0
	fZ = m.G1
	if fZ == 2 {
		goto b5
	}
	bH = a1
	cs = aH
	ct = aH
	cu = aH
b6:
	f7 = m.G1
	if f7 == 2 {
		goto b7
	}
	bl = aH
b8:
	ge = m.G1
	if ge == 0 {
		goto b9
	}
	aJ = cs
	aK = ct
	bn = cu
ca:
	gh = m.G1
	cw = 0
	if base.B2i32(gh == cw)|base.B2i32(bl == cw) != 0 {
		goto cb
	}
	y = aJ
cc:
	gk = m.G1
	if gk == 0 {
		goto cd
	}
	bo = aK
ce:
	gl = m.G1
	if gl == 0 {
		goto cf
	}
cg:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gq = m.G1
	if gq == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gA = m.G1
	if gA == 1 {
		q = bk
		r = k
		s = g
		t = bi
		w = a1
		u = bj
		x = bF
		v = 6
		goto a
	}
	bp = cB
	goto ad
b5:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 20
	f3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f3)))
	hL = *(*float64)(unsafe.Add(a, uint32(aI)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hL
	cs = f6
	ct = f4
	cu = f5
	goto b6
q:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cA
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	cB = 0
	goto p
b7:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bl = gd
	goto b8
b9:
	gf = m.G0
	bm = gf - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	cv = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cv
	gg = *(*int32)(unsafe.Add(a, _consts[92]))
	aJ = cv
	aK = gg
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gi = Fn5541(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cy = aJ
		cz = aK
		cA = 0
		goto q
	}
	y = gi
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gm&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn10498(m, y)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gp = m.G1
	if gp == cx {
		cy = y
		cz = bo
		cA = cx
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cB = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cF = 12
	gD = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	cG = 16
	gE = *(*int32)(unsafe.Add(a, uint32(R+cG)))
	gF = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	gG = *(*int32)(unsafe.Add(a, uint32(k+cG)))
	aM = gG
	aN = gD
	aO = gE
	aP = gF
	goto ah
ai:
	m.StepsLeft = b - 1
	gI = Fn8560(m, R, aN, aO, aP, aM, 43)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		w = bI
		u = aP
		x = bJ
		v = 7
		goto a
	}
	bq = gI
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cH = 0
	gM = m.G1
	if gM == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 43
	cI = cH
ck:
	gV = m.G1
	if gV == 2 {
		goto cl
	}
	bu = cH
cm:
	g2 = m.G1
	if g2 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cI
co:
	g4 = m.G1
	cJ = 0
	if base.B2i32(g4 == cJ)|base.B2i32(bu == cJ) != 0 {
		goto cp
	}
cq:
	g6 = m.G1
	if g6 == 0 {
		goto cr
	}
	bv = aU
cs:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cL = aV
cu:
	hc = m.G1
	if hc == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		w = a2
		u = aS
		x = a3
		v = 8
		goto a
	}
	cP = cO
	goto am
cj:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gR
	bs = gS
	bt = gT
	cI = gU
	goto ck
s:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cN
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	cO = 0
	goto r
cl:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bu = g1
	goto cm
cn:
	g3 = m.G0
	T = g3 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	cK = 1
	m.StepsLeft = b - 1
	Fn7325(m, aU, aV, cK)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == cK {
		cM = aU
		cN = 0
		goto s
	}
	goto cq
cr:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g8
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	ha = Fn10772(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bw {
		cM = bv
		cN = bw
		goto s
	}
	cL = ha
	goto cu
cv:
	m.G0 = C + 16
	cO = cL
	goto r
an:
	m.StepsLeft = b
	return cP
}
func Fn8561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, f, i, bK, W int32
	var X, c4, c5, c6, c7, c8, c9, da, l, db, Y, dc, bL, dd, bM, Z int32
	var de, bN, df, dg, aa, G, H, I, dh, bO, di, dj, ar, dk, a4, dl int32
	var dm, dn, do, dp, as, dq, dr, ds, dt, J, A, bP, bQ, du, dv, dw int32
	var dx, dy, dz, dA, ab, dB, dC, bR, j, at, dD, bS, dE, bT, dF, dG int32
	var a5, dH, n, dI, ac, dJ, dK, dL, dM, bU, dN, a6, dO, ad, dP, au int32
	var av, dQ, bV, dR, dS, dT, dU, aw, dV, bW, dW, dX, bX, a7, dY, ax int32
	var ay, az, aA, dZ, d0, d1, d2, d3, d4, aB, d5, d6, d7, bY, bZ, d8 int32
	var aC, d9, ea, aD, eb, ec, ed, a8, ee, o, k, b0, aE, B, ef, eg int32
	var ae, eh, b1, g, a9, ei, ej, b2, b3, ek, p, b4, el, b5, b6, b7 int32
	var K, L, af, ag, em, b8, en, eo, ep, eq, er, ba, es, et, c, b9 int32
	var eu, ev, ew, ex, ey, ez, eA, N, eB, bb, eC, eD, ca, cb, bc, eE int32
	var cc, eF, eG, cd, eH, eI, O, eJ, eK, ce, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, cf, eU, eV, cg, eW, ah, ai, eX, eY, eZ, e0, e1, e2 int32
	var bd, e3, e4, e5, e6, e7, e8, aj, e9, ch, fa, fb, fc, fd, fe, be int32
	var ff, fg, d, ci, fh, fi, fj, fk, fl, fm, fn, P, fo, bf, fp, fq int32
	var cj, ck, bg, fr, cl, fs, ft, cm, fu, fv, Q, fw, fx, cn, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, co, fH, fI, cp, fJ, ak, al, fK, fL int32
	var fM, fN, fO, fP, bh, fQ, fR, fS, fT, fU, aF, am, aG, fV, fW, cq int32
	var bi, bj, fX, cr, bk, fY, aH, fZ, f0, f1, f2, f3, aI, f4, f5, f6 int32
	var cs, ct, cu, f7, f8, f9, ga, gb, gc, gd, bl, ge, gf, bm, cv, gg int32
	var aJ, aK, bn, gh, cw, gi, gj, y, gk, bo, gl, gm, gn, cx, gp, gq int32
	var cy, cz, cA, gr, gs, gt, gu, gv, gw, aL, gx, gy, gz, cB, gA, bp int32
	var gB, R, cC, cD, cE, gC, cF, gD, cG, gE, gF, gG, aM, aN, aO, aP int32
	var gH, gI, gJ, bq, gK, S, an, aQ, aR, aS, gL, cH, gM, gN, gO, gP int32
	var gQ, aT, gR, gS, gT, gU, br, bs, bt, cI, gV, gW, gX, gY, gZ, g0 int32
	var g1, bu, g2, g3, T, aU, aV, C, g4, cJ, cK, g5, g6, g7, g8, bv int32
	var g9, bw, ha, hb, cL, hc, cM, cN, hd, he, hf, hg, hh, hi, aW, hj int32
	var hk, hl, cO, hm, cP, hn, q, r, s, t, u, v, ho, hp, hq, hr int32
	var hs, ht, D, hu, hv, hw int32
	var cQ, hx, hy, h, e, hz, E, hA, hB, bx, by, hC, bz, bA, cR, hD float64
	var ao, U, aX, hE, F, hF, hG, bB, bC, hH, bD, bE, cS, hI, ap, V float64
	var aY, aZ, a0, hJ, cT, bF, bG, hK, a1, hL, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cQ = float64(0)
	cU = m.G1
	if cU == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	h = cQ
	X = aq
	e = cQ
u:
	c4 = m.G1
	if c4 == 2 {
		goto v
	}
	l = aq
w:
	db = m.G1
	if db != 0 {
		goto x
	}
	Y = i & 1
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	dh = m.G1
	bO = 0
	if base.B2i32(dh == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aD = aa
G:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	o = a8
	k = aC
	b0 = G
	aE = H
	B = I
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	ae = b0
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	aj = o
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fU = m.G1
	if fU == 0 {
		cq = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aZ = aX
	aG = ag
	a0 = aY
l:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cT = aZ
Z:
	cq = aF
	bi = am
	bj = aG
	bF = a0
	bG = cT
X:
	fX = m.G1
	if fX == 0 {
		goto aa
	}
	bk = cq
	a1 = bG
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gB = m.G1
	if gB == 0 {
		goto ae
	}
	R = bp
	cC = g
	cD = bi
	bI = a1
	cE = bj
	bJ = bF
af:
	gC = m.G1
	if gC == 0 {
		goto ag
	}
	aM = k
	aN = cC
	aO = cD
	aP = cE
ah:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	a2 = bI
	aS = aP
	a3 = bJ
j:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cP = S
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 36
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hx = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hy = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cZ
	i = c3
	bK = c0
	W = c1
	h = hx
	X = c2
	e = hy
	goto u
a:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = v
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 36
	m.StepsLeft = b
	return 0
v:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	l = da
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	de = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	df = *(*int32)(unsafe.Add(a, uint32(bN)))
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = dg
	H = de
	I = df
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		b0 = dd
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 20116836
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 20118364
at:
	Z = bM
	goto g
ar:
	Z = 20116832
	goto g
aq:
	Z = 20116828
	goto g
as:
	bM = 20116764
	goto at
B:
	m.StepsLeft = b - 1
	di = Fn7358(m, i, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		q = aa
		r = i
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 0
		goto a
	}
	ar = di
	goto C
D:
	a4 = 0
	dl = m.G1
	if dl == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	du = m.G1
	if du == 2 {
		goto aw
	}
	ab = a4
ax:
	dB = m.G1
	if dB == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dD = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dI = m.G1
	if dI != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
aH:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dO = m.G1
	if dO == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	aw = au
aP:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bX = aw
aR:
	a7 = bX
n:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bZ = 1
	d8 = m.G1
	if d8 == bZ {
		q = aa
		r = ar
		s = G
		t = H
		w = h
		u = I
		x = e
		v = bZ
		goto a
	}
	aC = bY
	goto E
au:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = dq
	A = dt
	bP = dr
	bQ = ds
	goto av
h:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aA
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bY = 0
	goto o
aw:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ab = dA
	goto ax
ay:
	dC = m.G0
	bR = dC - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dD
	goto aB
aC:
	dE = m.G1
	bT = 0
	if base.B2i32(dE == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dH = m.G1
	if dH == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dF = Fn7365(m, J, A)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dF
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if dK&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dM = Fn4196(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dN = m.G1
	if dN == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dM
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	bV = 1
	m.StepsLeft = b - 1
	Fn7325(m, au, av, bV)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bV {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dU
	goto aP
aQ:
	bW = 1
	m.StepsLeft = b - 1
	dW = Fn10772(m, aw, 45, bW, j)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bW {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bX = dW
	goto aR
aS:
	m.G0 = j + 16
	bY = a7
	goto o
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = ea
	goto G
H:
	m.StepsLeft = b - 1
	ec = Fn8559(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		q = aD
		r = aC
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 2
		goto a
	}
	a8 = ec
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = eg&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		a2 = h
		aS = B
		a3 = e
		goto j
	case 11:
		R = o
		cC = ae
		cD = aE
		bI = h
		cE = B
		bJ = e
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b1
	a9 = b1 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b4 = p & 1
	if b4 != 0 {
		aF = o
		am = p
		aZ = h
		aG = b4
		a0 = e
		goto l
	}
	el = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = el
		goto d
	}
	b5 = p & 2
	if b5 != 0 {
		K = p
		L = b5
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = base.B2i32(b6&31 == 10)
	if b6&31 == 10 {
		aF = o
		am = p
		aZ = h
		aG = b7
		a0 = e
		goto l
	}
	K = p
	L = b7
d:
	af = K
	ag = L
	goto Q
aV:
	ej = base.B2i32(g == 0)
	if g == 0 {
		K = ej
		L = B
		goto d
	}
	b2 = g & 2
	if b2 != 0 {
		K = b2
		L = B
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	ek = base.B2i32(b3&31 != 10)
	if b3&31 != 10 {
		K = ek
		L = B
		goto d
	}
	goto aW
R:
	b8 = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	c = g
	b9 = b8
	E = float64(0)
aY:
	eu = m.G1
	if eu == 2 {
		goto aZ
	}
	N = b8
a0:
	eB = m.G1
	if eB != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	bc = bb
a4:
	eE = m.G1
	cc = 0
	if base.B2i32(eE == cc)|base.B2i32(N == cc) != 0 {
		goto a5
	}
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
	cd = bc
a8:
	eH = m.G1
	if eH == 0 {
		goto a9
	}
	O = cd
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
bc:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eM = m.G1
	if eM == 0 {
		goto bf
	}
	by = bx
bg:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	bA = bz
bk:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eS = m.G1
	if eS == 0 {
		goto bn
	}
	cR = bA
bo:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cg = c
bq:
	eW = m.G1
	if eW == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e6 = m.G1
	if e6 == 1 {
		q = o
		r = k
		s = g
		t = af
		w = h
		u = ag
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ba)))
	hz = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c = es
	b9 = et
	E = hz
	goto aY
e:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ai
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	U = float64(0)
	goto b
aZ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	N = eA
	goto a0
a1:
	bb = b9
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	ca = 0
	cb = base.B2i32(c&1 == ca)
	if cb == ca {
		goto bu
	}
	bc = cb
	goto a4
bs:
	eD = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cd = eD
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn5041(m, c, 16799056)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eI&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cR = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hA = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hA
	goto b
bd:
	m.StepsLeft = b - 1
	hB = Fn4176(m, c)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eL = m.G1
	if eL == ce {
		ah = O
		ao = E
		ai = ce
		goto e
	}
	bx = hB
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hC = Fn7584(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hC
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn5041(m, c, 16799056)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cf = 4
	m.StepsLeft = b - 1
	eU = Fn7561(m, c, cf, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ah = O
		ao = cR
		ai = cf
		goto e
	}
	cg = eU
	goto bq
br:
	hD = *(*float64)(unsafe.Add(a, uint32(cg+12)))
	U = hD
	goto b
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e8
	goto U
V:
	ch = 0
	fa = m.G1
	if fa == 2 {
		goto bw
	}
	d = aj
	ci = ch
	F = float64(0)
bx:
	fh = m.G1
	if fh == 2 {
		goto by
	}
	P = ch
bz:
	fo = m.G1
	if fo != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fp = m.G1
	if fp == 0 {
		goto bC
	}
	bg = bf
bD:
	fr = m.G1
	cl = 0
	if base.B2i32(fr == cl)|base.B2i32(P == cl) != 0 {
		goto bE
	}
bF:
	ft = m.G1
	if ft == 0 {
		goto bG
	}
	cm = bg
bH:
	fu = m.G1
	if fu == 0 {
		goto bI
	}
	Q = cm
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	bC = bB
bP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fC = m.G1
	if fC == 0 {
		goto bS
	}
	bE = bD
bT:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fF = m.G1
	if fF == 0 {
		goto bW
	}
	cS = bE
bX:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	cp = d
bZ:
	fJ = m.G1
	if fJ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fT = m.G1
	if fT == 1 {
		q = aj
		r = k
		s = g
		t = af
		w = aX
		u = ag
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	hE = *(*float64)(unsafe.Add(a, uint32(be)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(be)+4))
	d = ff
	ci = fg
	F = hE
	goto bx
f:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = al
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	V = float64(0)
	goto c
by:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	P = fn
	goto bz
bA:
	bf = ci
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	cj = 0
	ck = base.B2i32(d&1 == cj)
	if ck == cj {
		goto b3
	}
	bg = ck
	goto bD
b1:
	fq = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cm = fq
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = fv&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cS = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hF = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hF
	goto c
bM:
	m.StepsLeft = b - 1
	hG = Fn4176(m, d)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fy = m.G1
	if fy == cn {
		ak = Q
		ap = F
		al = cn
		goto f
	}
	bB = hG
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hH = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hH
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	co = 4
	m.StepsLeft = b - 1
	fH = Fn7561(m, d, co, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ak = Q
		ap = cS
		al = co
		goto f
	}
	cp = fH
	goto bZ
b0:
	hI = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	V = hI
	goto c
Y:
	m.StepsLeft = b - 1
	hJ = Fn7389(m, g, am)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		q = aF
		r = k
		s = g
		t = am
		w = aZ
		u = aG
		x = a0
		v = 5
		goto a
	}
	cT = hJ
	goto Z
aa:
	cr = k + 12
	hK = *(*float64)(unsafe.Add(a, uint32(cr)))
	bk = cr
	a1 = base.F64_sub(bG, hK)
	goto ab
ac:
	aH = 0
	fZ = m.G1
	if fZ == 2 {
		goto b5
	}
	bH = a1
	cs = aH
	ct = aH
	cu = aH
b6:
	f7 = m.G1
	if f7 == 2 {
		goto b7
	}
	bl = aH
b8:
	ge = m.G1
	if ge == 0 {
		goto b9
	}
	aJ = cs
	aK = ct
	bn = cu
ca:
	gh = m.G1
	cw = 0
	if base.B2i32(gh == cw)|base.B2i32(bl == cw) != 0 {
		goto cb
	}
	y = aJ
cc:
	gk = m.G1
	if gk == 0 {
		goto cd
	}
	bo = aK
ce:
	gl = m.G1
	if gl == 0 {
		goto cf
	}
cg:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gq = m.G1
	if gq == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gA = m.G1
	if gA == 1 {
		q = bk
		r = k
		s = g
		t = bi
		w = a1
		u = bj
		x = bF
		v = 6
		goto a
	}
	bp = cB
	goto ad
b5:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 20
	f3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f3)))
	hL = *(*float64)(unsafe.Add(a, uint32(aI)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hL
	cs = f6
	ct = f4
	cu = f5
	goto b6
q:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cA
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	cB = 0
	goto p
b7:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bl = gd
	goto b8
b9:
	gf = m.G0
	bm = gf - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	cv = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cv
	gg = *(*int32)(unsafe.Add(a, _consts[92]))
	aJ = cv
	aK = gg
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gi = Fn5541(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cy = aJ
		cz = aK
		cA = 0
		goto q
	}
	y = gi
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gm&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn10498(m, y)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gp = m.G1
	if gp == cx {
		cy = y
		cz = bo
		cA = cx
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cB = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cF = 12
	gD = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	cG = 16
	gE = *(*int32)(unsafe.Add(a, uint32(R+cG)))
	gF = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	gG = *(*int32)(unsafe.Add(a, uint32(k+cG)))
	aM = gG
	aN = gD
	aO = gE
	aP = gF
	goto ah
ai:
	m.StepsLeft = b - 1
	gI = Fn8560(m, R, aN, aO, aP, aM, 45)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		w = bI
		u = aP
		x = bJ
		v = 7
		goto a
	}
	bq = gI
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cH = 0
	gM = m.G1
	if gM == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 45
	cI = cH
ck:
	gV = m.G1
	if gV == 2 {
		goto cl
	}
	bu = cH
cm:
	g2 = m.G1
	if g2 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cI
co:
	g4 = m.G1
	cJ = 0
	if base.B2i32(g4 == cJ)|base.B2i32(bu == cJ) != 0 {
		goto cp
	}
cq:
	g6 = m.G1
	if g6 == 0 {
		goto cr
	}
	bv = aU
cs:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cL = aV
cu:
	hc = m.G1
	if hc == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		w = a2
		u = aS
		x = a3
		v = 8
		goto a
	}
	cP = cO
	goto am
cj:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gR
	bs = gS
	bt = gT
	cI = gU
	goto ck
s:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cN
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	cO = 0
	goto r
cl:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bu = g1
	goto cm
cn:
	g3 = m.G0
	T = g3 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	cK = 1
	m.StepsLeft = b - 1
	Fn7325(m, aU, aV, cK)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == cK {
		cM = aU
		cN = 0
		goto s
	}
	goto cq
cr:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g8
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	ha = Fn10772(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bw {
		cM = bv
		cN = bw
		goto s
	}
	cL = ha
	goto cu
cv:
	m.G0 = C + 16
	cO = cL
	goto r
an:
	m.StepsLeft = b
	return cP
}
func Fn8674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, B, e, F, G, l, ar, as, R, H, S, ba, bb, bc, bd, be int32
	var bf, bg, j, bh, bi, I, c, C, bj, at, au, bk, bl, f, bm, av int32
	var bn, bo, bp, aw, T, g, h, bq, br, ax, bs, w, bt, n, bu, bv int32
	var U, bw, bx, by, bz, bA, y, bB, bC, bD, bE, bF, bG, V, W, X int32
	var J, ay, az, bH, bI, bJ, bK, bL, bM, bN, aA, bO, bP, Y, aB, Z int32
	var aa, bQ, aC, bR, bS, aD, bT, bU, bV, bW, bX, bY, bZ, z, b0, b1 int32
	var b2, aE, b3, ab, b4, b5, ac, b6, b7, b8, aF, aG, d, b9, ca, ad int32
	var cb, A, aH, cc, cd, ae, ce, aI, cf, af, cg, K, D, ch, ci, aJ int32
	var ag, cj, ck, cl, aK, cm, cn, L, co, aL, cp, cq, cr, cs, ct, ah int32
	var cu, cv, cw, N, O, aM, cx, cy, cz, cA, cB, cC, cD, ai, cE, cF int32
	var aN, E, cG, aO, cH, cI, aj, cJ, cK, ak, cL, aP, cM, cN, aQ, aR int32
	var aS, cO, cP, cQ, cR, cS, cT, al, cU, cV, cW, cX, cY, am, cZ, an int32
	var P, c0, c1, Q, c2, c3, c4, ao, ap, c5, c6, c7, aT, aU, c8, c9 int32
	var aq, da, db, dc, o, p, q, r, s, t, u, v, dd, de, df, dg int32
	var dh, di, k, dj, dk, dl int32
	x = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	B = l0
	e = l1
	F = l2
	G = l3
	l = l4
	ar = x
	as = x
	R = x
	H = x
	S = x
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	j = x
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	c = ar
	C = as
k:
	bj = m.G1
	at = 0
	if base.B2i32(bj == at)|base.B2i32(j == at) != 0 {
		goto l
	}
	f = R
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	T = B
	g = C
	h = S
o:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	w = T
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	n = H
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	ab = w
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	ac = ab
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	aF = e
A:
	aG = ac
	d = aF
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ad = aG
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	K = ad
	D = l
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	ag = K
H:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	aK = ag
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	L = aK
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	am = L
b:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	an = am
	P = D
c:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	Q = an
R:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 6) != 0 {
		goto S
	}
T:
	c4 = m.G1
	if c4 == 0 {
		goto U
	}
	ao = Q
	ap = P
V:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(j == 7) != 0 {
		goto W
	}
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	aT = ao
	aU = ap
Z:
	c8 = m.G1
	if c8 == 0 {
		goto aa
	}
	aq = aT
ab:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 8) != 0 {
		goto ac
	}
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 40
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = a0
	e = a9
	F = a1
	G = a2
	l = a3
	ar = a4
	as = a5
	R = a6
	H = a8
	S = a7
	goto g
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = v
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = t
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 40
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
	j = bg
	goto i
j:
	bi = m.G0
	I = bi - 112
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = B
	c = I
	C = e + 16
	goto k
l:
	au = 0
	m.StepsLeft = b - 1
	bk = Fn8668(m, B, e, au)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = B
		p = e
		q = l
		r = C
		s = R
		t = H
		u = S
		v = au
		goto a
	}
	f = bk
	goto m
n:
	av = e + 12
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bo&32 != 0 {
		goto af
	}
	aw = C
ag:
	T = av
	g = aw
	h = bn
	goto o
af:
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = bp
	goto ag
p:
	m.StepsLeft = b - 1
	br = Fn9538(m, e)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bs = m.G1
	if bs == ax {
		o = T
		p = e
		q = l
		r = g
		s = f
		t = H
		u = h
		v = ax
		goto a
	}
	w = br
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = w
	n = base.B2i32(w == 0)
	goto s
t:
	if n != 0 {
		ac = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	goto u
v:
	U = 0
	bw = m.G1
	if bw == 2 {
		goto ah
	}
	V = 4150
	W = c
	X = 4151
	J = c
	ay = U
	az = U
ai:
	bH = m.G1
	if bH == 2 {
		goto aj
	}
	aA = U
ak:
	bO = m.G1
	if bO == 0 {
		goto al
	}
	Z = ay
	aa = az
am:
	bQ = m.G1
	aC = 0
	if base.B2i32(bQ == aC)|base.B2i32(aA == aC) != 0 {
		goto an
	}
	aD = J
ao:
	bT = m.G1
	if bT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		o = w
		p = e
		q = l
		r = g
		s = f
		t = n
		u = h
		v = 2
		goto a
	}
	ab = aE
	goto w
ah:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	bC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	V = bB
	W = bC
	X = bD
	J = bE
	ay = bG
	az = bF
	goto ai
aq:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = Z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aE = 0
	goto d
aj:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aA = bN
	goto ak
al:
	bP = m.G0
	Y = bP - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	Z = aB
	aa = Y
	goto am
an:
	m.StepsLeft = b - 1
	bR = Fn5193(m, Z, V, W, X, J)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto aq
	}
	aD = bR
	goto ao
ap:
	m.G0 = aa + 16
	aE = aD
	goto d
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = ab
	d = b5
	goto B
z:
	m.StepsLeft = b - 1
	b7 = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, e, l, G)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = ac
		p = e
		q = l
		r = g
		s = f
		t = n
		u = h
		v = 3
		goto a
	}
	aF = b7
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 100
	ca = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ad = base.B2i32(ca == 6)
	goto D
E:
	if ad == 0 {
		goto ar
	}
	af = l
as:
	cg = base.B2i32(d == -5)
	if d == -5 {
		ao = cg
		ap = af
		goto V
	}
	K = base.B2i32(0 <= d)
	D = af
	goto F
ar:
	A = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = A + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cc&32 != 0 {
		goto at
	}
	ae = aH
au:
	ce = base.B2i32(ae != g)
	if ae != g {
		an = ce
		P = A
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A+12)))
	cf = base.B2i32(h != aI)
	if h != aI {
		an = cf
		P = A
		goto c
	}
	af = A
	goto as
at:
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	ae = cd
	goto au
G:
	if K != 0 {
		am = K
		goto b
	}
	ci = base.B2i32(d == -1)
	if d == -1 {
		am = ci
		goto b
	}
	aJ = base.B2i32(d == -23)
	if d == -23 {
		aT = aJ
		aU = D
		goto Z
	}
	base.MemoryFill(m, c, int32(0), int32(90))
	ag = aJ
	goto H
I:
	m.StepsLeft = b - 1
	ck = Fn8885(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = ag
		p = d
		q = D
		r = g
		s = f
		t = n
		u = h
		v = 4
		goto a
	}
	aK = ck
	goto J
K:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	L = cn
	goto L
M:
	aL = 0
	cp = m.G1
	if cp == 2 {
		goto av
	}
	N = c
	O = L
	aM = aL
aw:
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	ai = aL
ay:
	cE = m.G1
	if cE == 0 {
		goto az
	}
	E = aM
aA:
	cG = m.G1
	aO = 0
	if base.B2i32(cG == aO)|base.B2i32(ai == aO) != 0 {
		goto aB
	}
	aj = O
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	ak = N
aE:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ai == 1) != 0 {
		goto aF
	}
aG:
	cN = m.G1
	if cN == 0 {
		goto aH
	}
aI:
	cX = m.G1
	if cX == 1 {
		o = L
		p = d
		q = D
		r = g
		s = f
		t = n
		u = h
		v = 5
		goto a
	}
	goto N
av:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	N = cu
	O = cw
	aM = cv
	goto aw
e:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aS
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = E
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	goto aI
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ai = cD
	goto ay
az:
	cF = m.G0
	aN = cF - 16
	m.G0 = aN
	E = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	cH = Fn8677(m, O)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aQ = N
		aR = O
		aS = 0
		goto e
	}
	aj = cH
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(E))) = N
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aj
	cK = *(*int32)(unsafe.Add(a, _consts[93]))
	ak = cK
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 16997733, E)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cM = m.G1
	if cM == aP {
		aQ = ak
		aR = aj
		aS = aP
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
Q:
	c1 = *(*int32)(unsafe.Add(a, _consts[68]))
	Q = c1
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, Q, 16902785, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		o = Q
		p = d
		q = P
		r = g
		s = f
		t = n
		u = h
		v = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn5527(m)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		o = ao
		p = d
		q = ap
		r = g
		s = f
		t = n
		u = h
		v = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	c9 = *(*int32)(unsafe.Add(a, _consts[94]))
	aq = c9
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 16786033, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		o = aq
		p = d
		q = aU
		r = g
		s = f
		t = n
		u = h
		v = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8677(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, cB, cC, c, a8 int32
	var a9, q, x, y, as, cD, cE, cF, cG, cH, cI, cJ, f, cK, ba, bb int32
	var P, g, cL, bc, bd, cM, cN, cO, cP, cQ, be, cR, cS, Q, bf, cT int32
	var at, cU, cV, cW, cX, cY, cZ, c0, c1, bg, c2, c3, au, c4, bh, c5 int32
	var c6, av, c7, c8, c9, da, db, dc, bi, dd, de, df, bj, dg, e, dh int32
	var z, di, dj, dk, dl, dm, A, dn, do, dp, dq, dr, R, bk, bl, bm int32
	var bn, ds, dt, du, dv, dw, dx, dy, S, dz, dA, bo, bp, bq, aw, dB int32
	var dC, B, C, D, T, dD, br, U, dE, bs, dF, dG, E, dH, bt, v int32
	var bu, dI, bv, V, dJ, dK, bw, dL, w, dM, ax, dN, W, dO, dP, ay int32
	var dQ, dR, bx, dS, az, aA, aB, aC, dT, dU, dV, dW, dX, dY, F, dZ int32
	var d0, d1, by, bz, d2, G, d3, bA, d4, d5, d, d6, aD, bB, bC, d7 int32
	var d8, aE, aF, H, d9, bD, ea, aG, eb, ec, ed, ee, ef, bE, eg, eh int32
	var bF, bG, ei, ej, ek, el, em, en, eo, bH, ep, eq, X, er, aH, bI int32
	var es, et, aI, aJ, Y, eu, bJ, ev, ew, aK, ex, bK, ey, ez, bL, Z int32
	var eA, eB, eC, eD, eE, eF, eG, bM, eH, eI, eJ, aL, eK, bN, p, eL int32
	var aa, eM, bO, eN, eO, aM, ab, eP, eQ, eR, eS, eT, eU, bP, eV, eW int32
	var aN, ac, eX, eY, eZ, e0, e1, e2, e3, aO, e4, bQ, e5, e6, aP, e7 int32
	var e8, bR, e9, bS, bT, fa, fb, fc, fd, fe, ff, bU, fg, fh, fi, fj int32
	var fk, ad, fl, fm, ae, fn, fo, fp, fq, fr, fs, bV, ft, fu, I, J int32
	var fv, fw, fx, fy, fz, fA, fB, aQ, fC, bW, fD, bX, bY, fE, fF, aR int32
	var fG, af, fH, fI, aS, fJ, fK, bZ, fL, b0, fM, b1, b2, b3, fN, fO int32
	var fP, fQ, fR, fS, b4, fT, fU, fV, aT, fW, b5, b6, fX, ag, b7, fY int32
	var fZ, b8, f0, ah, r, f1, f2, f3, b9, f4, aU, f5, ca, f6, f7, cb int32
	var f8, K, f9, ga, L, aV, gb, gc, cc, cd, ai, gd, aj, ge, ak, gf int32
	var ce, cf, gg, al, N, gh, am, gi, cg, gj, gk, gl, gm, gn, aW, gp int32
	var gq, gr, aX, O, aY, gs, gt, gu, gv, gw, gx, gy, aZ, gz, gA, an int32
	var gB, ch, ci, gC, gD, a0, gE, gF, a1, gG, gH, cj, gI, gJ, ck, cl int32
	var cm, gK, gL, gM, gN, gO, gP, a2, gQ, gR, gS, gT, ao, gU, cn, co int32
	var a3, gV, cp, gW, gX, cq, a4, a5, a6, gY, ap, aq, ar, gZ, g0, a7 int32
	var g1, g2, g3, h, i, j, k, l, n, o, g4, g5, g6, g7, g8, g9 int32
	var u, ha, hb, hc int32
	_, _ = e8, gH
	s = 0
	cr = m.G1
	if cr == 2 {
		goto r
	}
	c = l0
	a8 = s
	a9 = s
	q = s
	x = s
	y = s
	as = s
s:
	cD = m.G1
	if cD == 2 {
		goto t
	}
	f = s
u:
	cK = m.G1
	if cK == 0 {
		goto v
	}
	P = a8
	g = a9
w:
	cL = m.G1
	bc = 0
	if base.B2i32(cL == bc)|base.B2i32(f == bc) != 0 {
		goto x
	}
	e = as
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	G = P
A:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	d = x
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	H = y
E:
	d9 = m.G1
	if H != 0 {
		goto F
	}
	bD = 1
G:
	if bD != 0 {
		goto H
	}
	p = H
I:
	eL = m.G1
	if eL != 0 {
		goto J
	}
	aa = base.B2i32(c == 0)
K:
	eM = m.G1
	if eM == 0 {
		goto L
	}
	ab = aa
M:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	fk = m.G1
	if fk == 0 {
		b6 = ab
		goto P
	}
	ad = ab
b:
	fl = m.G1
	if fl == 0 {
		goto Q
	}
	ae = ad
R:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	b5 = ae
T:
	b6 = b5
P:
	fX = m.G1
	if fX == 0 {
		goto U
	}
	ah = b6
	r = q
V:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	f3 = m.G1
	if f3 == 0 {
		goto Y
	}
	aU = ah
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	cb = aU
ab:
	f8 = m.G1
	if f8 != 0 {
		goto ac
	}
	K = base.B2i32(c == 0)
ad:
	f9 = m.G1
	if f9 == 0 {
		goto ae
	}
	al = K
	N = r
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	am = al
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
aj:
	ao = am
ak:
	gU = m.G1
	if gU == 0 {
		goto al
	}
	a3 = c
am:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
	cq = a3
ao:
	a4 = cq
	a5 = ao
	a6 = N
h:
	gY = m.G1
	if gY == 0 {
		goto ap
	}
	ap = a4
	aq = a5
	ar = a6
c:
	gZ = m.G1
	if gZ == 0 {
		goto aq
	}
	a7 = ap
ar:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 10) != 0 {
		goto as
	}
at:
	g3 = m.G1
	if g3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cw
	a8 = cC
	a9 = cx
	q = cy
	x = cz
	y = cA
	as = cB
	goto s
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = o
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 28
	m.StepsLeft = b
	return 0
t:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto u
v:
	ba = m.G0
	bb = ba - 16
	m.G0 = bb
	P = ba
	g = bb
	goto w
x:
	bd = 0
	cM = m.G1
	if cM == 2 {
		goto av
	}
	Q = c
	bf = bd
aw:
	cT = m.G1
	if cT != 0 {
		goto ax
	}
	at = 0
ay:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto az
	}
	bg = bd
aA:
	if base.B2i32(cU == 0)|base.B2i32(bg == 0) != 0 {
		goto aB
	}
	au = Q
aC:
	c4 = m.G1
	if c4 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		h = c
		i = P
		j = q
		k = x
		l = y
		n = as
		o = 0
		goto a
	}
	e = bj
	goto y
aE:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = Q
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = at
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bj = 0
	goto i
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	cS = *(*int32)(unsafe.Add(a, uint32(be)+4))
	Q = cR
	bf = cS
	goto aw
ax:
	at = bf
	goto ay
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bg = c1
	goto aA
aB:
	m.StepsLeft = b - 1
	c2 = Fn4504(m, Q)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aE
	}
	au = c2
	goto aC
aD:
	if au < 0 {
		av = at
		goto j
	}
	bh = au & 16777215
	c5 = *(*int32)(unsafe.Add(a, _consts[33]))
	if c5 <= bh {
		av = 0
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[34])))
	av = c6
j:
	bj = av
	goto i
z:
	z = 0
	di = m.G1
	if di == 2 {
		goto aF
	}
	R = 1
	bk = z
	bl = z
	bm = z
	bn = z
aG:
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	S = z
aI:
	dz = m.G1
	if dz == 0 {
		goto aJ
	}
	B = bk
	C = bl
	D = bm
	T = bn
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	U = R
aM:
	dE = m.G1
	bs = 0
	if base.B2i32(dE == bs)|base.B2i32(S == bs) != 0 {
		goto aN
	}
	E = B
aO:
	dH = m.G1
	if dH == 0 {
		goto aP
	}
	v = U
	bu = E
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
	V = bu
aS:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(S == 1) != 0 {
		goto aT
	}
	w = V
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	ax = C
aW:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(S == 2) != 0 {
		goto aX
	}
	ay = v
aY:
	dQ = m.G1
	if dQ == 0 {
		goto aZ
	}
a0:
	bx = w
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = 1
	d2 = m.G1
	if d2 == bz {
		h = c
		i = P
		j = q
		k = x
		l = y
		n = e
		o = bz
		goto a
	}
	G = by
	goto A
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = dn
	bk = dr
	bl = do
	bm = dp
	bn = dq
	goto aG
d:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aC
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = az
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = T
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 20
	by = 0
	goto k
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	S = dy
	goto aI
aJ:
	dA = m.G0
	bo = dA - 16
	m.G0 = bo
	bp = R + 17
	bq = 24
	if uint32(bq) < uint32(bp) {
		goto a3
	}
	aw = bq
a4:
	m.StepsLeft = b - 1
	dB = Fn5695(m, aw)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, _consts[4]))
	B = base.B2i32(dB == 0)
	C = aw
	D = bo
	T = dC
	goto aK
a3:
	aw = bp
	goto a4
aL:
	if B != 0 {
		v = R
		bu = B
		goto aQ
	}
	m.StepsLeft = b - 1
	br = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = br
	U = br
	goto aM
aN:
	m.StepsLeft = b - 1
	dF = Fn5541(m, U, T, 5, C)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		az = U
		aA = B
		aB = C
		aC = 0
		goto d
	}
	E = dF
	goto aO
aP:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bt
	bx = E
	goto a1
aR:
	m.StepsLeft = b - 1
	bv = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bv
	V = bv
	goto aS
aT:
	m.StepsLeft = b - 1
	dK = Fn5541(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dL = m.G1
	if dL == bw {
		az = v
		aA = V
		aB = C
		aC = bw
		goto d
	}
	w = dK
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = v
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 0
	ax = w + 16
	goto aW
aX:
	W = 1
	m.StepsLeft = b - 1
	dO = Fn5743(m, W, v, W, W)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == W {
		az = v
		aA = w
		aB = ax
		aC = 2
		goto d
	}
	ay = dO
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dR)
	goto a0
a2:
	m.G0 = D + 16
	by = bx
	goto k
B:
	bA = 1
	m.StepsLeft = b - 1
	d4 = Fn9457(m, G, 16954091, bA)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bA {
		h = c
		i = G
		j = q
		k = x
		l = y
		n = e
		o = 2
		goto a
	}
	d = d4
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, _consts[95]))
	if aD != 0 {
		aF = aD
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, _consts[96]))
	if bB < 0 {
		aF = aD
		goto l
	}
	bC = bB & 16777215
	d7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if bC < d7 {
		goto a5
	}
	aE = 0
a6:
	*(*int32)(unsafe.Add(a, _consts[95])) = aE
	aF = aE
l:
	H = aF
	goto E
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[34])))
	aE = d8
	goto a6
F:
	bD = d9
	goto G
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 3) != 0 {
		goto a7
	}
	bN = H
a8:
	p = bN
	goto I
a7:
	aG = 0
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	bF = aG
	bG = aG
ba:
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	bH = aG
bc:
	ep = m.G1
	if ep == 0 {
		goto bd
	}
	X = bG
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	aJ = bF
	Y = X
bg:
	eu = m.G1
	bJ = 0
	if base.B2i32(eu == bJ)|base.B2i32(bH == bJ) != 0 {
		goto bh
	}
	aK = aJ
bi:
	ex = m.G1
	if ex == 0 {
		goto bj
	}
	bL = Y
bk:
	Z = bL
e:
	eA = m.G1
	if eA == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		h = c
		i = G
		j = q
		k = d
		l = H
		n = e
		o = 3
		goto a
	}
	bN = aL
	goto a8
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bE)))
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = eh
	bG = eg
	goto ba
bm:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aJ
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	aL = 0
	goto f
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bH = eo
	goto bc
bd:
	eq = *(*int32)(unsafe.Add(a, _consts[97]))
	X = eq
	goto be
bf:
	if X != 0 {
		Z = X
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[98]))
	if !(0 <= aH) {
		aJ = aH
		Y = 0
		goto bg
	}
	bI = aH & 16777215
	es = *(*int32)(unsafe.Add(a, _consts[33]))
	if bI < es {
		goto bn
	}
	aI = 0
bo:
	*(*int32)(unsafe.Add(a, _consts[97])) = aI
	aL = aI
	goto f
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[34])))
	aI = et
	goto bo
bh:
	m.StepsLeft = b - 1
	ev = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bm
	}
	aK = ev
	goto bi
bj:
	if aK < 0 {
		Z = Y
		goto e
	}
	bK = aK & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[33]))
	if ey <= bK {
		Z = 0
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[34])))
	bL = ez
	goto bk
bl:
	aL = Z
	goto f
J:
	aa = G
	goto K
L:
	if aa != 0 {
		ad = aa
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eN = base.B2i32(bO != 1)
	if bO != 1 {
		ad = eN
		goto b
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	aM = eO & 1
	if aM != 0 {
		ad = aM
		goto b
	}
	ab = aM
	goto M
N:
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	aN = d
	ac = c
bq:
	eX = m.G1
	if eX == 2 {
		goto br
	}
	aO = 0
bs:
	e4 = m.G1
	bQ = 0
	if base.B2i32(e4 == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bt
	}
	aP = ac
bu:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aO == 1) != 0 {
		goto bv
	}
m:
	fj = m.G1
	if fj == 1 {
		h = c
		i = ab
		j = q
		k = d
		l = p
		n = e
		o = 4
		goto a
	}
	goto O
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bP)))
	eW = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aN = eV
	ac = eW
	goto bq
n:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bT
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aN
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	goto m
br:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aO = e3
	goto bs
bt:
	m.StepsLeft = b - 1
	e5 = Fn4504(m, ac)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bS = ac
		bT = 0
		goto n
	}
	aP = e5
	goto bu
bv:
	m.StepsLeft = b - 1
	e8 = Fn4536(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e9 = m.G1
	if e9 == bR {
		bS = aP
		bT = bR
		goto n
	}
	goto m
Q:
	fm = *(*int32)(unsafe.Add(a, _consts[99]))
	ae = fm
	goto R
S:
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	I = d
	J = ae
bx:
	fv = m.G1
	if fv == 2 {
		goto by
	}
	aQ = 0
bz:
	fC = m.G1
	if J != 0 {
		goto bA
	}
	bW = 1
bB:
	if bW != 0 {
		goto bC
	}
	af = I
bD:
	fH = m.G1
	if fH == 0 {
		goto bE
	}
	aS = J
bF:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(aQ == 1) != 0 {
		goto bG
	}
	b0 = af
bH:
	fM = m.G1
	if fM == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fW = m.G1
	if fW == 1 {
		h = c
		i = ae
		j = q
		k = d
		l = p
		n = e
		o = 5
		goto a
	}
	b5 = aT
	goto T
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bV)))
	fu = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	I = ft
	J = fu
	goto bx
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = b3
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b1
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	aT = 0
	goto g
by:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aQ = fB
	goto bz
bA:
	bW = fC
	goto bB
bC:
	fD = m.G1
	bX = 0
	if base.B2i32(fD == bX)|base.B2i32(aQ == bX) != 0 {
		goto bJ
	}
	aR = I
bK:
	fG = m.G1
	if fG == 0 {
		goto bL
	}
	af = aR
	goto bD
bJ:
	bY = 0
	m.StepsLeft = b - 1
	fE = Fn4536(m, I, bY)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		b1 = I
		b2 = J
		b3 = bY
		goto o
	}
	aR = fE
	goto bK
bL:
	aT = aR
	goto g
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(J+68)))
	aS = fI & 16777215
	goto bF
bG:
	m.StepsLeft = b - 1
	fK = Fn4536(m, af, aS)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fL = m.G1
	if fL == bZ {
		b1 = af
		b2 = aS
		b3 = bZ
		goto o
	}
	b0 = fK
	goto bH
bI:
	aT = b0
	goto g
U:
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	b7 = ag + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if fY&32 != 0 {
		goto bM
	}
	b8 = b7
bN:
	f0 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	ah = f0
	r = b8
	goto V
bM:
	fZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = fZ
	goto bN
W:
	m.StepsLeft = b - 1
	Fn8787(m, d, r, ah, e, p, 47)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = c
		i = ah
		j = r
		k = d
		l = p
		n = e
		o = 6
		goto a
	}
	goto X
Y:
	b9 = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b9
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	aU = f4
	goto Z
aa:
	ca = 1
	m.StepsLeft = b - 1
	f6 = Fn9457(m, d, 16954091, ca)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == ca {
		h = c
		i = aU
		j = r
		k = d
		l = p
		n = e
		o = 7
		goto a
	}
	cb = f6
	goto ab
ac:
	K = cb
	goto ad
ae:
	if K != 0 {
		a4 = c
		a5 = K
		a6 = r
		goto h
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ga&2 == 0 {
		ap = c
		aq = K
		ar = r
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if L == 0 {
		ap = c
		aq = L
		ar = r
		goto c
	}
	aV = L + 16
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if gb&32 != 0 {
		goto bO
	}
	cc = aV
bP:
	if cc == 0 {
		ap = c
		aq = L
		ar = aV
		goto c
	}
	cd = 4
	ai = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if ai&cd != 0 {
		goto bQ
	}
	aj = g + cd
bR:
	if ai&1 != 0 {
		goto bS
	}
	ak = aj
bT:
	if ai&2 != 0 {
		goto bU
	}
	ce = ak
bV:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cf)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	al = base.B2i32(gg == cf)
	N = ai
	goto af
bO:
	gc = *(*int32)(unsafe.Add(a, uint32(aV)))
	cc = gc
	goto bP
bQ:
	gd = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(gd)
	aj = g + 5
	goto bR
bS:
	ge = 105
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ge)
	ak = aj + 1
	goto bT
bU:
	gf = 120
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(gf)
	ce = ak + 1
	goto bV
ag:
	if al != 0 {
		ao = al
		goto ak
	}
	am = g + 4
	goto ah
ai:
	cg = 0
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aX = d
	O = am
	aY = cg
bX:
	gs = m.G1
	if gs == 2 {
		goto bY
	}
	aZ = cg
bZ:
	gz = m.G1
	if gz == 0 {
		goto b0
	}
	an = aX
b1:
	gB = m.G1
	ch = 0
	if base.B2i32(gB == ch)|base.B2i32(aZ == ch) != 0 {
		goto b2
	}
b3:
	gD = m.G1
	if gD == 0 {
		goto b4
	}
	a0 = an
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
	a1 = aY
b7:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(aZ == 1) != 0 {
		goto b8
	}
b9:
	gJ = m.G1
	if gJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gT = m.G1
	if gT == 1 {
		h = c
		i = am
		j = N
		k = d
		l = p
		n = e
		o = 8
		goto a
	}
	goto aj
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aW)))
	gq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = gp
	O = gq
	aY = gr
	goto bX
q:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cm
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ck
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cl
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	goto p
bY:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	aZ = gy
	goto bZ
b0:
	if O != 0 {
		a0 = aX
		goto b5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[63]))
	an = gA
	goto b1
b2:
	ci = 0
	m.StepsLeft = b - 1
	Fn4979(m, an, 16846331, ci)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		ck = an
		cl = aY
		cm = ci
		goto q
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	gF = Fn12614(m, O)
	a = m.M
	b = m.StepsLeft
	a1 = gF
	goto b7
b8:
	m.StepsLeft = b - 1
	gH = Fn9457(m, a0, O, a1)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gI = m.G1
	if gI == cj {
		ck = a0
		cl = a1
		cm = cj
		goto q
	}
	goto b9
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	co = base.B2i32(cn&4 == 0)
	if cn&4 == 0 {
		a4 = co
		a5 = ao
		a6 = N
		goto h
	}
	a3 = co
	goto am
an:
	cp = 1
	m.StepsLeft = b - 1
	gW = Fn9457(m, d, 16848005, cp)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == cp {
		h = a3
		i = ao
		j = N
		k = d
		l = p
		n = e
		o = 9
		goto a
	}
	cq = gW
	goto ao
ap:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
aq:
	g0 = *(*int32)(unsafe.Add(a, _consts[100]))
	a7 = g0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4979(m, a7, 16832778, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = a7
		i = aq
		j = ar
		k = d
		l = p
		n = e
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b, e, u, O, P, Q, R, S, T, U, V int32
	var W, X, Y, a1, a2, a3, a4, a5, a6, a7, Z, a8, a9, aa, ba, ab int32
	var bb, o, v, ac, bc, ad, ae, bd, be, bf, af, ag, ah, ai, aj, p int32
	var w, x, y, z, A, ak, B, h, al, am, an, bg, bh, bi, ao, bj int32
	var C, ap, bk, q, r, n, l, j, bl, aq, bm, ar, bn, bo, as, at int32
	var i, bp, au, s, bq, br, D, bs, av, aw, ax, E, F, G, H, bt int32
	var t, I, bu, ay, k, bv, bw, bx, by, az, J, aA, aB, aC, aD, bz int32
	var aE, bA, aF, bB, K, bC, aG, bD, aH, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, f, bM, bN, bO int32
	var L, N int64
	g = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	b = l0
	e = l1
	u = l2
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	W = g
	X = g
	Y = g
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	Z = g
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	o = O
	v = Q
	ac = R
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	ah = P
	ai = v
	aj = ac
	p = T
	w = U
	x = V
	y = W
	z = X
	A = Y
l:
	ak = u
	B = o
	h = ah
	al = ai
	am = aj
	an = S
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = m.G1
	if bg == 0 {
		goto n
	}
	q = ak
	r = B
	n = al
	l = am
	j = an
o:
	bl = m.G1
	if bl|l == 0 {
		goto p
	}
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(Z == ar) != 0 {
		goto q
	}
	as = n
r:
	at = r
	i = as
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	av = at
	aw = l
	ax = j
u:
	E = av
	F = i
	G = aw
	H = ax
b:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	ay = h
w:
	k = ay
a:
	bv = m.G1
	if bv == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 56
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aN
	e = a0
	u = aO
	O = aP
	P = aQ
	Q = aR
	R = aS
	S = aT
	T = aU
	U = aV
	V = aW
	W = aX
	X = aY
	Y = aZ
	goto f
z:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = A
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 56
	m.StepsLeft = c
	return
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = a7
	goto h
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if a9 != 0 {
		goto A
	}
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	m.StepsLeft = c
	return
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	o = aa
	v = base.B2i32(ab != bb)
	ac = ab
	goto j
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aa != 0 {
		goto C
	}
	goto B
k:
	if v != 0 {
		goto c
	}
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	bd = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	if ae != bd {
		goto c
	}
	be = base.B2i32(0 < o)
	if !(0 < o) {
		k = 0
		goto a
	}
	af = 33
	ag = 32
	ah = 0
	ai = be
	aj = ae
	p = b + ag
	w = u + 8
	x = b + af
	y = e + af
	z = e + ag
	A = e + 28
	goto l
c:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	m.StepsLeft = c
	return
n:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if bh <= h {
		k = h
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	ao = h + p
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bi != bj {
		k = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(C+12)))
	q = ao
	r = C
	n = ap
	l = base.B2i32(ap != bk)
	j = B + p
	goto o
p:
	aq = 0
	if uint32(q) < uint32(j) {
		at = aq
		i = n
		goto s
	}
	E = aq
	F = n
	G = l
	H = j
	goto b
q:
	m.StepsLeft = c - 1
	bn = Fn8846(m, q, j, r)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto z
	}
	as = bn
	goto r
t:
	if i < 2 {
		goto D
	}
	au = h + x
	s = 0
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+y+s))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s+au))))
	if bq != br {
		k = h
		goto a
	}
	D = s + 1
	bs = base.B2i32(i-1 != D)
	if i-1 != D {
		s = D
		goto E
	}
	av = i
	aw = bs
	ax = au
	goto u
D:
	E = i
	F = i
	G = l
	H = j
	goto b
v:
	t = E + h
	I = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bu = base.B2i32(t < I)
	if t < I {
		ak = bu
		B = I
		h = t
		al = F
		am = G
		an = H
		goto m
	}
	ay = t
	goto w
x:
	bw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bw == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if k < bx {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if by <= k {
		goto F
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	az = 24
	J = *(*int32)(unsafe.Add(a, uint32(e+az)))
	aA = b + az
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 0 <= aB {
		goto G
	}
	aC = J
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
I:
	aD = 8
	bz = *(*int32)(unsafe.Add(a, uint32(e+aD)))
	aE = b + aD
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz & bA
	aF = 12
	bB = *(*int32)(unsafe.Add(a, uint32(e+aF)))
	K = b + aF
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bB & bC
	aG = 16
	bD = *(*int32)(unsafe.Add(a, uint32(e+aG)))
	aH = b + aG
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD | bE
	bF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bF == 0 {
		goto J
	}
K:
	goto y
G:
	if J < 0 {
		goto I
	}
	aC = aB | J
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto K
}
func Fn8942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, A, j, Q, x, f, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, a3, a4, a5, a6, a7, a8, a9, i, ba int32
	var ao, R, S, T, bb, ap, aq, k, B, U, V, W, ar, X, u, g int32
	var l, y, bc, bd, Y, be, bf, bg, C, bh, as, bi, bj, at, bk, bl int32
	var au, e, z, bm, bn, D, bo, av, bp, bq, aw, br, ax, v, bs, bt int32
	var E, bu, bv, bw, Z, bx, by, F, G, bz, bA, bB, w, bC, bD, H int32
	var bE, bF, bG, aa, ay, bH, az, ab, bI, bJ, I, J, n, bK, bL, bM int32
	var K, bN, bO, L, bP, bQ, bR, ac, aA, bS, aB, aC, bT, aD, aE, aF int32
	var bU, aG, aH, N, O, P, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, d, b2, b3, b4 int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	A = l0
	j = l1
	Q = l2
	x = l3
	f = l4
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	i = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	R = ag
	S = ah
	T = ai
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	ap = R
	aq = T
	k = aj
	B = al
	U = am
	V = an
j:
	W = ad
	ar = ae
	X = af
	u = ap
	g = S
	l = aq
	y = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto l
	}
	Y = ar
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = Y
o:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(i == as) != 0 {
		goto p
	}
	at = C
q:
	bk = m.G1
	if bk != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	au = bl
s:
	e = at
	z = au
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	D = W
v:
	bo = m.G1
	if D != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	v = z
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	E = D
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	Z = E
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	F = Z
	G = y
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	w = G
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	H = F
J:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aa = H
L:
	if aa != 0 {
		goto M
	}
	ay = -87
N:
	bH = m.G1
	if bH != 0 {
		goto O
	}
	az = ay
P:
	ab = az
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	I = ab
	J = v
	n = g
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	K = I
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = J
W:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	ac = L
Y:
	if ac != 0 {
		goto Z
	}
	aA = -87
aa:
	bS = m.G1
	if bS != 0 {
		goto ab
	}
	aB = aA
ac:
	aC = aB
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	aG = u
	aH = l
af:
	N = aG
	O = n
	P = aH
b:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + -64
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aN
	j = a2
	Q = aO
	x = aP
	f = aQ
	ad = aR
	ae = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - -64
	m.StepsLeft = b
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	R = base.B2i32(uint32(ao) < uint32(j))
	S = ao
	T = 0
	goto h
i:
	if R != 0 {
		ap = x
		aq = 0
		k = f + 48
		B = f + 8
		U = f + 12
		V = f + 20
		goto j
	}
	N = x
	O = S
	P = T
	goto b
l:
	if u != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(B)))
		Y = base.B2i32(bd != 1)
		goto m
	}
	N = -1
	O = g
	P = l
	goto b
n:
	if Y != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(V)))
		C = bg
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = bf
	z = 1
	goto t
p:
	m.StepsLeft = b - 1
	bi = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = W
		p = C
		q = X
		r = g
		s = y
		t = 0
		goto a
	}
	at = bi
	goto q
r:
	au = X
	goto s
u:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	D = base.B2i32(z == bn)
	goto v
w:
	av = bo
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
	ax = z
ai:
	v = ax
	goto z
ah:
	m.StepsLeft = b - 1
	bq = Fn8846(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	aw = 1
	br = m.G1
	if br == aw {
		o = D
		p = e
		q = z
		r = g
		s = y
		t = aw
		goto a
	}
	ax = bq
	goto ai
A:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bt
	goto B
C:
	m.StepsLeft = b - 1
	bv = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 11, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = E
		p = e
		q = v
		r = g
		s = y
		t = 2
		goto a
	}
	Z = bv
	goto D
E:
	if Z == 0 {
		N = u
		O = g
		P = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	F = -48
	G = by
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = F
		p = e
		q = v
		r = g
		s = G
		t = 3
		goto a
	}
	w = bA
	goto H
I:
	if w != 0 {
		ab = F
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	H = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = e
		q = v
		r = g
		s = w
		t = 4
		goto a
	}
	aa = bF
	goto L
M:
	ay = -55
	goto N
O:
	az = aa
	goto P
R:
	if !(uint32(int32(uint32(ab+e^2147483632)>>4)) < uint32(l)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(k)))
		I = bJ
		J = -48
		n = v + g
		goto S
	}
	m.StepsLeft = b
	return -1
T:
	m.StepsLeft = b - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = I
		p = e
		q = J
		r = n
		s = w
		t = 5
		goto a
	}
	K = bL
	goto U
V:
	if K != 0 {
		aC = J
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	L = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = K
		p = e
		q = L
		r = n
		s = w
		t = 6
		goto a
	}
	ac = bQ
	goto Y
Z:
	aA = -55
	goto aa
ab:
	aB = ac
	goto ac
ae:
	aD = u - 1
	aE = l << 4
	aF = e + aC + aE
	bU = base.B2i32(uint32(n) < uint32(j))
	if uint32(n) < uint32(j) {
		W = K
		ar = bU
		X = aE
		u = aD
		g = n
		l = aF
		y = w
		goto k
	}
	aG = aD
	aH = aF
	goto af
ag:
	if !(x-Q < N) {
		*(*int32)(unsafe.Add(a, uint32(A))) = O
		m.StepsLeft = b
		return P
	}
	m.StepsLeft = b
	return -2
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, aq, bp, bq, e, ar, br, bs, bt, bu, bv int32
	var bw, bx, as, by, bz, at, au, d, bA, av, G, j, H, k, aw, ax int32
	var ay, I, J, az, K, l, L, bB, aA, N, aB, aC, aD, n, o, O int32
	var aE, aF, aG, aH, aI, aJ, P, p, Q, q, aK, aL, aM, R, S, aN int32
	var T, r, U, bC, aO, V, aP, aQ, aR, s, t, W, aS, aT, aU, aV int32
	var aW, aX, X, u, Y, v, aY, aZ, a0, Z, aa, a1, ab, w, ac, bD int32
	var a2, ad, a3, a4, a5, x, y, ae, a6, a7, a8, a9, ba, bb, bE, bc int32
	var z, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, h, f, bd, be int32
	var af, bP, bQ, bR, bS, bT, bU, bV, A, bW, bX, bf, bY, bZ, ag, c int32
	var b0, B, b1, bg, b2, b3, C, b4, b5, D, b6, b7, bh, b8, ah, b9 int32
	var ca, cb, ai, aj, ak, cc, bi, cd, ce, cf, al, am, an, ao, ap, cg int32
	var ch, ci, cj, ck, cl, i, cm, cn, co, cp, E, cq, cr, cs, ct, cu int32
	var cv, cw, bj, cx, cy, cz int32
	_ = cd
	F = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = l2
	ar = F
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	as = F
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	au = F
	d = ar
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bE = m.G1
	bc = 0
	if base.B2i32(bE == bc)|base.B2i32(as == bc) != 0 {
		goto v
	}
w:
	E = e
b:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e = bp
	ar = bq
	goto o
y:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = e
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	as = bx
	goto q
r:
	bz = m.G0
	at = bz - 16
	m.G0 = at
	au = base.B2i32(14 < l1)
	d = at
	goto s
t:
	if au != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	av = 101
	G = 16793886
	j = l0
	H = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32(k-91) < 4294967270 {
		goto A
	}
	aw = k | 32
B:
	if base.I32_extend8_s(av) == aw {
		goto C
	}
	N = k
	aB = G
	aC = j
	aD = H
D:
	if base.B2i32(N != 95)&base.B2i32(N&255 != 45) != 0 {
		goto e
	}
	n = aB
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 4294967269 < uint32(O&-33-91) {
		n = o
		goto f
	}
	if 4294967285 < uint32(O-58) {
		n = o
		goto f
	}
	aE = O & 255
	if base.B2i32(aE != 95)&base.B2i32(aE != 45) != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aF == 0 {
		goto g
	}
	aG = 1
	aH = aD - aG
	if aH != 0 {
		av = aF
		G = o
		j = aC + aG
		H = aH
		goto z
	}
g:
	if l3 != 0 {
		goto E
	}
	aI = 0
F:
	E = e&-3 | aI
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if l3 != 0 {
		goto G
	}
	bb = 16786093
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	goto u
e:
	if 7 < l1 {
		goto c
	}
	aJ = 99
	P = 16791817
	p = l0
	Q = l1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q-91) < 4294967270 {
		goto J
	}
	aK = q | 32
K:
	if base.I32_extend8_s(aJ) == aK {
		goto L
	}
	V = q
	aP = P
	aQ = p
	aR = Q
M:
	if base.B2i32(V != 95)&base.B2i32(V&255 != 45) != 0 {
		goto c
	}
	s = aP
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 4294967269 < uint32(W&-33-91) {
		s = t
		goto h
	}
	if 4294967285 < uint32(W-58) {
		s = t
		goto h
	}
	aS = W & 255
	if base.B2i32(aS != 95)&base.B2i32(aS != 45) != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		goto i
	}
	aU = 1
	aV = aR - aU
	if aV != 0 {
		aJ = aT
		P = t
		p = aQ + aU
		Q = aV
		goto I
	}
i:
	if l3 != 0 {
		goto N
	}
	aW = 0
O:
	E = e&-5 | aW
	goto b
A:
	aw = k
	goto B
C:
	ax = G
	ay = j
	I = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 1 {
		goto g
	}
	J = 1
	az = I - J
	K = ay + J
	l = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	L = ax + J
	bB = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if uint32(l-91) < 4294967270 {
		goto Q
	}
	aA = l | 32
R:
	if bB == aA {
		ax = L
		ay = K
		I = az
		goto P
	}
	N = l
	aB = L
	aC = K
	aD = az
	goto D
Q:
	aA = l
	goto R
E:
	aI = 2
	goto F
c:
	if 8 < l1 {
		goto a
	}
	aX = 111
	X = 16865715
	u = l0
	Y = l1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if uint32(v-91) < 4294967270 {
		goto T
	}
	aY = v | 32
U:
	if base.I32_extend8_s(aX) == aY {
		goto V
	}
	ad = v
	a3 = X
	a4 = u
	a5 = Y
W:
	if base.B2i32(ad != 95)&base.B2i32(ad&255 != 45) != 0 {
		goto a
	}
	x = a3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	ae = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 4294967269 < uint32(ae&-33-91) {
		x = y
		goto j
	}
	if 4294967285 < uint32(ae-58) {
		x = y
		goto j
	}
	a6 = ae & 255
	if base.B2i32(a6 != 95)&base.B2i32(a6 != 45) != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a7 == 0 {
		goto k
	}
	a8 = 1
	a9 = a5 - a8
	if a9 != 0 {
		aX = a7
		X = y
		u = a4 + a8
		Y = a9
		goto S
	}
k:
	if l3 != 0 {
		goto X
	}
	ba = 0
Y:
	E = e&-9 | ba
	goto b
J:
	aK = q
	goto K
L:
	aL = P
	aM = p
	R = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 1 {
		goto i
	}
	S = 1
	aN = R - S
	T = aM + S
	r = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	U = aL + S
	bC = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if uint32(r-91) < 4294967270 {
		goto aa
	}
	aO = r | 32
ab:
	if bC == aO {
		aL = U
		aM = T
		R = aN
		goto Z
	}
	V = r
	aP = U
	aQ = T
	aR = aN
	goto M
aa:
	aO = r
	goto ab
N:
	aW = 4
	goto O
T:
	aY = v
	goto U
V:
	aZ = X
	a0 = u
	Z = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 1 {
		goto k
	}
	aa = 1
	a1 = Z - aa
	ab = a0 + aa
	w = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ac = aZ + aa
	bD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if uint32(w-91) < 4294967270 {
		goto ad
	}
	a2 = w | 32
ae:
	if bD == a2 {
		aZ = ac
		a0 = ab
		Z = a1
		goto ac
	}
	ad = w
	a3 = ac
	a4 = ab
	a5 = a1
	goto W
ad:
	a2 = w
	goto ae
X:
	ba = 8
	goto Y
G:
	bb = 19472101
	goto H
v:
	z = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	h = 16978480
	f = d
	bd = z
	be = z
	af = z
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	A = z
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	ag = bd
	c = be
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	B = ag
am:
	b1 = m.G1
	bg = 0
	if base.B2i32(b1 == bg)|base.B2i32(A == bg) != 0 {
		goto an
	}
	C = B
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	D = af
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(A == 1) != 0 {
		goto ar
	}
	ah = f
as:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	ai = h
	aj = ah
	ak = C
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 2) != 0 {
		goto av
	}
l:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
m:
	cp = m.G1
	if cp == 1 {
		goto y
	}
	goto w
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bK
	f = bO
	bd = bL
	be = bM
	af = bN
	goto ag
d:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	goto m
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	A = bV
	goto ai
aj:
	bX = m.G0
	bf = bX - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	bY = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ag = base.B2i32(bZ == 2)
	c = bf
	goto ak
al:
	if ag != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	B = c + 8
	goto am
an:
	m.StepsLeft = b - 1
	b2 = Fn11036(m, B)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		al = h
		am = f
		an = B
		ao = af
		ap = 0
		goto d
	}
	C = b2
	goto ao
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = b5
	goto aq
ar:
	m.StepsLeft = b - 1
	b7 = Fn4987(m, 0, C, D, h, f)
	a = m.M
	b = m.StepsLeft
	bh = 1
	b8 = m.G1
	if b8 == bh {
		al = h
		am = f
		an = C
		ao = D
		ap = bh
		goto d
	}
	ah = b7
	goto as
at:
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = ca
	aj = cb
	ak = c + 12
	goto au
av:
	bi = 1
	m.StepsLeft = b - 1
	cd = Fn10891(m, ai, aj, bi, ak)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == bi {
		al = ai
		am = aj
		an = ak
		ao = D
		ap = 2
		goto d
	}
	goto l
aw:
	m.G0 = c + 16
	goto m
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return E
}
func Fn9151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a2, a3, a4, a5, a6, x, a7, a8, a9, ba, bb, bc, Q, d, af int32
	var p, q, o, bd, be, bf, bg, bh, bi, bj, f, bk, au, bl, bm, c int32
	var bn, bo, R, bp, bq, av, br, ag, bs, bt, C, aw, bu, bv, bw, bx int32
	var ax, D, S, by, ay, ah, bz, az, aA, T, bA, ai, bB, bC, bD, bE int32
	var bF, E, bG, bH, bI, bJ, bK, aj, ak, U, aB, aC, bL, bM, bN, bO int32
	var bP, bQ, bR, aD, bS, bT, al, aE, bU, bV, bW, am, an, bX, aF, bY int32
	var bZ, aG, b0, b1, b2, b3, b4, b5, b6, F, b7, b8, b9, aH, ca, e int32
	var cb, aI, cc, aJ, cd, aK, V, y, ce, cf, cg, G, ch, ci, aL, aM int32
	var ao, r, s, cj, W, ap, aq, ck, cl, cm, aN, cn, aO, co, aP, cp int32
	var H, cq, aQ, cr, cs, ct, aR, X, cu, cv, cw, cx, aS, z, t, u int32
	var cy, aT, v, w, cz, aU, aV, ar, I, J, cA, Y, as, at, cB, cC int32
	var cD, aW, cE, aX, cF, aY, Z, cG, cH, aZ, a0, a1, cI, K, L, N int32
	var O, P, cJ, cK, cL, aa, ab, ac, ad, ae, cM, cN, cO, g, h, i int32
	var j, k, l, n, cP, cQ, cR, cS, cT, cU, A, cV, cW, cX int32
	B = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	Q = l0
	d = l1
	af = B
	p = B
	q = B
	o = B
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	f = B
j:
	bk = m.G1
	au = 0
	if base.B2i32(bk == au)|base.B2i32(f == au) != 0 {
		goto k
	}
	c = Q
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	R = af
n:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	ag = R
p:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto q
	}
	C = base.B2i32(ag == 0)
r:
	if C != 0 {
		goto s
	}
	aw = 1
t:
	if aw != 0 {
		goto u
	}
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	T = C
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	e = p
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	V = T
	y = q
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
	G = V
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	ao = G
	r = y
	s = o
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	aq = ao
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	aN = aq
L:
	cn = m.G1
	if cn == 0 {
		goto M
	}
	H = aN
N:
	cq = m.G1
	if H != 0 {
		goto O
	}
	aQ = 1
P:
	if aQ != 0 {
		goto Q
	}
	X = H
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 8) != 0 {
		goto U
	}
V:
	aS = X
	z = e
	t = r
	u = s
W:
	cy = m.G1
	if cy == 0 {
		goto X
	}
	v = d
	w = aS
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	ar = v
	I = w
	J = z
aa:
	cA = m.G1
	if cA == 0 {
		goto ab
	}
	at = ar
ac:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
ae:
	cD = m.G1
	if cD == 0 {
		goto af
	}
	aW = at
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	Z = aW
ai:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
ak:
	aZ = Z
	a0 = I
	a1 = J
al:
	cI = m.G1
	if cI == 0 {
		goto am
	}
	K = aZ
	L = a0
	N = a1
	O = t
	P = u
c:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	aa = K
	ab = L
	ac = N
	ad = O
	ae = P
d:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 12) != 0 {
		goto aq
	}
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Q = a7
	d = bc
	af = a8
	p = a9
	q = ba
	o = bb
	goto h
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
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
	f = bj
	goto j
k:
	m.StepsLeft = b - 1
	bl = Fn7529(m, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = Q
		h = d
		i = af
		j = p
		k = q
		l = o
		n = 0
		goto a
	}
	c = bl
	goto l
m:
	bo = *(*int32)(unsafe.Add(a, _consts[101]))
	R = bo
	goto n
o:
	m.StepsLeft = b - 1
	bq = Fn7537(m, d, R)
	a = m.M
	b = m.StepsLeft
	av = 1
	br = m.G1
	if br == av {
		g = c
		h = d
		i = R
		j = p
		k = q
		l = o
		n = av
		goto a
	}
	ag = bq
	goto p
q:
	C = ag
	goto r
s:
	aw = bs
	goto t
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto at
	}
au:
	bw = m.G1
	if bw == 0 {
		aS = C
		z = p
		t = q
		u = o
		goto W
	}
	goto v
at:
	m.StepsLeft = b - 1
	Fn9128(m, d, 4335, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = c
		h = d
		i = C
		j = p
		k = q
		l = o
		n = 2
		goto a
	}
	goto au
w:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	D = c + 4
b:
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if S == 0 {
		goto av
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if by&8220 != 0 {
		goto aw
	}
	az = S
ax:
	aA = az
ay:
	T = aA
	goto x
e:
	switch c {
	case 0:
		D = 20116836
		goto b
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if c&1 != 0 {
		goto aB
	}
	ax = 20118364
aC:
	D = ax
	goto b
aA:
	D = 20116832
	goto b
az:
	D = 20116828
	goto b
aB:
	ax = 20116764
	goto aC
av:
	aA = 0
	goto ay
aw:
	ay = S
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bz&8220 != 0 {
		ay = ah
		goto aD
	}
	az = ah
	goto ax
y:
	ai = 0
	bB = m.G1
	if bB == 2 {
		goto aE
	}
	aj = T
	ak = 24
	U = 19472892
	aB = ai
	aC = ai
aF:
	bL = m.G1
	if bL == 2 {
		goto aG
	}
	aD = ai
aH:
	bS = m.G1
	if bS == 0 {
		goto aI
	}
	am = aB
	an = aC
aJ:
	bX = m.G1
	aF = 0
	if base.B2i32(bX == aF)|base.B2i32(aD == aF) != 0 {
		goto aK
	}
	aG = U
aL:
	b0 = m.G1
	if b0 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		g = c
		h = d
		i = T
		j = p
		k = q
		l = o
		n = 3
		goto a
	}
	e = aH
	goto z
aE:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aj = bG
	ak = bH
	U = bI
	aB = bK
	aC = bJ
	goto aF
aN:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = am
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	aH = 0
	goto f
aG:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aD = bR
	goto aH
aI:
	bT = m.G0
	al = bT - 16
	m.G0 = al
	m.StepsLeft = b - 1
	aE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aE
	bU = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+328)))
	am = bW
	an = al
	goto aJ
aK:
	m.StepsLeft = b - 1
	bY = Fn5553(m, am, aj, ak, U)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto aN
	}
	aG = bY
	goto aL
aM:
	m.G0 = an + 16
	aH = aG
	goto f
A:
	aI = e + 20
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	aJ = cc & 1
	if aJ != 0 {
		goto aO
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = cd
aP:
	V = aK
	y = aJ
	goto B
aO:
	aK = aI
	goto aP
C:
	m.StepsLeft = b - 1
	cf = Fn9361(m, V, 19472964, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = c
		h = d
		i = V
		j = e
		k = y
		l = o
		n = 4
		goto a
	}
	G = cf
	goto D
E:
	if c == 0 {
		K = d
		L = G
		N = e
		O = y
		P = o
		goto c
	}
	if c&3 != 0 {
		K = d
		L = G
		N = e
		O = y
		P = o
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci&31 != 12 {
		K = d
		L = G
		N = e
		O = y
		P = o
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ao = aM
	r = aM
	s = aL
	goto F
G:
	W = ao
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 19472892 {
		aN = W
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ap != 0 {
		W = ap
		goto aQ
	}
	aq = ap
	goto H
I:
	m.StepsLeft = b - 1
	Fn5019(m, r, 19472892)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		g = c
		h = d
		i = aq
		j = e
		k = r
		l = s
		n = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aO = c + 20
	if s&1 != 0 {
		goto aR
	}
	co = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = co
aS:
	cp = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	H = base.B2i32(cp != 19472956)
	goto N
aR:
	aP = aO
	goto aS
O:
	aQ = cq
	goto P
Q:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 6) != 0 {
		goto aT
	}
	aR = H
aU:
	X = aR
	goto R
aT:
	m.StepsLeft = b - 1
	cs = Fn9158(m, e)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = c
		h = d
		i = H
		j = e
		k = r
		l = s
		n = 6
		goto a
	}
	aR = cs
	goto aU
S:
	m.StepsLeft = b - 1
	Fn9195(m, e, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = c
		h = d
		i = X
		j = e
		k = r
		l = s
		n = 7
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn9128(m, e, 4335, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = c
		h = d
		i = X
		j = e
		k = r
		l = s
		n = 8
		goto a
	}
	goto V
X:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aT
	w = base.B2i32(33554431 < uint32(aT))
	goto Y
Z:
	if w != 0 {
		aZ = v
		a0 = w
		a1 = z
		goto al
	}
	if c == 0 {
		aa = v
		ab = w
		ac = z
		ad = t
		ae = u
		goto d
	}
	if c&3 != 0 {
		aa = v
		ab = w
		ac = z
		ad = t
		ae = u
		goto d
	}
	if v&31 != 12 {
		aa = v
		ab = w
		ac = z
		ad = t
		ae = u
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = aU & -2
	ar = aV
	I = aV
	J = aU
	goto aa
ab:
	Y = ar
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 19472892 {
		aW = Y
		goto ag
	}
	as = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if as != 0 {
		Y = as
		goto aV
	}
	at = as
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5019(m, I, 19472892)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = c
		h = at
		i = I
		j = J
		k = t
		l = u
		n = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aX = c + 20
	if J&1 != 0 {
		goto aW
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cF
aX:
	Z = aY
	goto ai
aW:
	aY = aX
	goto aX
aj:
	m.StepsLeft = b - 1
	Fn9382(m, Z)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = c
		h = Z
		i = I
		j = J
		k = t
		l = u
		n = 10
		goto a
	}
	goto ak
am:
	m.StepsLeft = b
	return c
an:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16796565)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = c
		h = K
		i = L
		j = N
		k = O
		l = P
		n = 11
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16796565)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = c
		h = aa
		i = ab
		j = ac
		k = ad
		l = ae
		n = 12
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[101]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn7537(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 19472892)
	if C == 19472892 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, U, 19472892)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19472892 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn5019(m, z, 19472892)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) <= uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 19472892 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn5019(m, G, 19472892)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F&1 == 0 {
		goto as
	}
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn9128(m, d, 4336, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[63]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 16796549, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, B, 16796565)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
		i = I
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5020(m, d, 16796565)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5020(m, av, 16796565)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[101]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn7537(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 19472892)
	if C == 19472892 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, U, 19472892)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19472892 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn5019(m, z, 19472892)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) < uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 19472892 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn5019(m, G, 19472892)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F&1 == 0 {
		goto as
	}
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn9128(m, d, 4336, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[63]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 16796549, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, B, 16796565)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
		i = I
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5020(m, d, 16796565)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5020(m, av, 16796565)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9232(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b4, b5, b6, b7, b8, i, b9, ca, cb, cc, cd, ce, c, aM, aN int32
	var aO, v, w, cf, cg, ch, ci, cj, ck, cl, x, cm, cn, aP, aQ, C int32
	var D, g, co, aa, cp, cq, e, aR, cr, ab, ac, aS, aT, aU, cs, aV int32
	var ct, cu, ad, aW, aX, cv, cw, aY, cx, cy, cz, E, F, cA, G, cB int32
	var aZ, y, cC, cD, cE, cF, cG, H, cH, cI, cJ, cK, I, a0, a1, a2 int32
	var cL, cM, cN, cO, cP, cQ, cR, a3, cS, cT, ae, a4, a5, a6, a7, a8 int32
	var cU, J, cV, a9, K, ba, L, cW, bb, cX, bc, bd, be, bf, bg, cY int32
	var af, ag, cZ, bh, ah, c0, c1, c2, c3, c4, c5, c6, c7, N, c8, c9 int32
	var da, db, ai, dc, dd, aj, de, bi, df, j, dg, dh, di, dj, dk, k int32
	var dl, dm, dn, do, dp, dq, d, bj, ak, bk, al, am, dr, ds, dt, du int32
	var dv, dw, dx, an, dy, dz, bl, dA, ao, z, dB, bm, ap, dC, bn, dD int32
	var dE, l, dF, dG, dH, dI, bo, n, aq, dJ, bp, dK, O, ar, as, dL int32
	var dM, bq, dN, br, dO, dP, bs, A, bt, dQ, bu, at, dR, dS, bv, bw int32
	var bx, by, bz, dT, dU, dV, dW, dX, dY, o, dZ, d0, d1, bA, bB, d2 int32
	var p, d3, au, bC, d4, bD, av, bE, d5, aw, d6, f, d7, bF, d8, d9 int32
	var ax, ea, bG, eb, ay, az, ec, aA, bH, ed, P, B, ee, ef, aB, eg int32
	var bI, aC, eh, aD, ei, ej, ek, el, em, bJ, en, eo, bK, bL, ep, eq int32
	var er, es, et, eu, ev, bM, ew, ex, bN, ey, Q, R, ez, eA, bO, S int32
	var eB, bP, eC, eD, bQ, aE, eE, eF, eG, eH, eI, eJ, eK, bR, eL, eM int32
	var eN, bS, eO, q, eP, eQ, eR, eS, bT, r, aF, eT, bU, eU, T, aG int32
	var aH, eV, eW, eX, bV, eY, eZ, bW, s, bX, e0, bY, aI, e1, U, aJ int32
	var bZ, e2, b0, aK, b1, e3, b2, t, e4, V, W, X, Y, Z, e5, e6 int32
	var e7, e8, e9, fa, u, fb, fc, fd int32
	var aL, b3 int64
	h = 0
	b4 = m.G1
	if b4 == 2 {
		goto A
	}
	c = l0
	aM = h
	aN = h
	aO = h
	v = h
	w = h
B:
	cf = m.G1
	if cf == 2 {
		goto C
	}
	x = h
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	C = aM
	D = aN
	g = aO
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	E = C
	F = D
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	G = E
J:
	cB = m.G1
	aZ = 0
	if base.B2i32(cB == aZ)|base.B2i32(x == aZ) != 0 {
		goto K
	}
L:
	ai = G
M:
	dc = m.G1
	if dc == 0 {
		goto N
	}
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(x == 1) != 0 {
		goto P
	}
	p = ai
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	ay = p
	az = F
k:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	P = ay
	B = az
f:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	aB = P
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aC = aB
W:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	q = B
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	r = aC
	aF = v
aa:
	eT = m.G1
	if eT == 0 {
		goto ab
	}
	T = q
	aG = aF
	aH = w
ac:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
	bV = T
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
	bW = r
ag:
	s = bW
g:
	if s != 0 {
		goto ah
	}
	bX = c + 16
ai:
	e0 = m.G1
	if e0 != 0 {
		goto aj
	}
	bY = bX
ak:
	aI = bY
l:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	b2 = c
am:
	t = b2
a:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b9
	aM = ce
	aN = cd
	aO = ca
	v = cb
	w = cc
	goto B
b:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = Z
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	m.StepsLeft = b
	return 0
C:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	x = cl
	goto D
E:
	cn = m.G0
	aP = cn - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aQ
	D = base.B2i32(aQ&30 != 2)
	g = aP
	goto F
G:
	if D != 0 {
		ay = C
		az = D
		goto k
	}
	aa = 0
	if C&65536 == aa {
		e = aa
		goto m
	}
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if cp&1 == 0 {
		e = aa
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+96)))
	e = base.B2i32(cq != 0)
m:
	aL = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aL == 0 {
		goto ao
	}
	cu = m.G0
	ad = cu - 16
	m.G0 = ad
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	if aW == 0 {
		goto ap
	}
	aY = aW
aq:
	b3 = *(*int64)(unsafe.Add(a, uint32(aY+8)))
	m.G0 = ad + 16
	cx = base.B2i32(aL == b3)
	if aL == b3 {
		P = cx
		B = e
		goto f
	}
ar:
	cy = base.B2i32(e == 0)
	if e == 0 {
		ay = cy
		az = e
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, _consts[36]))
	E = cz
	F = e
	goto H
ao:
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	if aR != 0 {
		P = aR
		B = e
		goto f
	}
	cr = m.G0
	ab = 16
	ac = cr - ab
	m.G0 = ac
	m.StepsLeft = b - 1
	aS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(aT+ab)))
	aV = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	m.G0 = ac + ab
	ct = base.B2i32(base.B2i32(aV == aU) == 0)
	if base.B2i32(aV == aU) == 0 {
		goto ar
	}
	P = ct
	B = e
	goto f
ap:
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	cv = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	aY = cw
	goto aq
I:
	if E != 0 {
		ai = E
		goto M
	}
	G = g + 8
	goto J
K:
	y = 0
	cC = m.G1
	if cC == 2 {
		goto as
	}
	I = G
	a0 = y
	a1 = y
	a2 = y
at:
	cL = m.G1
	if cL == 2 {
		goto au
	}
	a3 = y
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	a9 = y
	K = a0
	ba = a1
	L = a2
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	ag = ba
az:
	cZ = m.G1
	bh = 0
	if base.B2i32(cZ == bh)|base.B2i32(a3 == bh) != 0 {
		goto aA
	}
n:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
o:
	db = m.G1
	if db == 1 {
		V = G
		W = F
		X = v
		Y = w
		Z = 0
		goto b
	}
	goto L
as:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cH
	a0 = cK
	a1 = cI
	a2 = cJ
	goto at
aC:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ah
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	goto o
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a3 = cR
	goto av
aw:
	cT = m.G0
	ae = cT - 16
	m.G0 = ae
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	a5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a5 != 0 {
		J = a5
		goto p
	}
	m.StepsLeft = b - 1
	a6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if a8 == a7 {
		J = a7
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	J = cU
p:
	cV = *(*int32)(unsafe.Add(a, uint32(a4+44)))
	a9 = base.B2i32(J != cV)
	K = ae
	ba = J
	L = a4
	goto ax
ay:
	if a9 == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, _consts[36]))
	if bd != 0 {
		af = bd
		goto q
	}
	m.StepsLeft = b - 1
	be = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bg == bf {
		af = bf
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	af = cY
q:
	ag = af
	goto az
aD:
	bb = L + 48
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cX + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	goto n
aA:
	ah = 0
	m.StepsLeft = b - 1
	Fn11375(m, ag, L, ah, ah, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aC
	}
	goto n
aB:
	m.G0 = K + 16
	goto o
N:
	dd = *(*int32)(unsafe.Add(a, _consts[36]))
	if dd != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	de = *(*int32)(unsafe.Add(a, uint32(aj+184)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	if de == bi {
		goto r
	}
	m.StepsLeft = b - 1
	Fn9988(m, aj, bi)
	a = m.M
	b = m.StepsLeft
r:
	goto O
P:
	j = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	d = c
	bj = j
	ak = j
	bk = j
	al = j
	am = j
aF:
	dr = m.G1
	if dr == 2 {
		goto aG
	}
	an = j
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
	ao = bj
	z = bk
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	ap = ao
aL:
	dC = m.G1
	bn = 0
	if base.B2i32(dC == bn)|base.B2i32(an == bn) != 0 {
		goto aM
	}
	l = ap
aN:
	dF = m.G1
	if dF == 0 {
		goto aO
	}
	n = ak
	aq = al
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	O = l
	ar = aq
	as = am
aR:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(an == 1) != 0 {
		goto aS
	}
	br = O
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	bs = n
aV:
	A = bs
h:
	if A != 0 {
		goto aW
	}
	bt = d + 16
aX:
	dQ = m.G1
	if dQ != 0 {
		goto aY
	}
	bu = bt
aZ:
	at = bu
s:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bB = 1
	d2 = m.G1
	if d2 == bB {
		V = ai
		W = F
		X = v
		Y = w
		Z = bB
		goto b
	}
	p = bA
	goto Q
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = dl
	bj = dq
	ak = dm
	bk = dn
	al = do
	am = dp
	goto aF
u:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bz
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = by
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	bA = 0
	goto t
aG:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	an = dx
	goto aH
aI:
	dz = m.G0
	bl = dz - 16
	m.G0 = bl
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = base.B2i32(dA&1 == 0)
	z = bl
	goto aJ
aK:
	if ao == 0 {
		goto a1
	}
a2:
	at = d + 16
	goto s
a3:
	ap = bm
	goto aL
a1:
	bm = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bm != 0 {
		goto a3
	}
	goto a2
aM:
	m.StepsLeft = b - 1
	dD = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bv = ap
		bw = ak
		bx = al
		by = am
		bz = 0
		goto u
	}
	l = dD
	goto aN
aO:
	if l == 0 {
		goto v
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if dG != 0 {
		goto v
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if dH == 0 {
		at = d + 16
		goto s
	}
v:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bo = 0
	n = bo
	aq = base.B2i32(dI&1 == bo)
	goto aP
aQ:
	if aq != 0 {
		A = n
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bp == 0 {
		A = n
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	O = dK
	ar = bp
	as = z + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn9322(m, ar, O, as)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dN = m.G1
	if dN == bq {
		bv = O
		bw = n
		bx = ar
		by = as
		bz = bq
		goto u
	}
	br = dM
	goto aT
aU:
	if br == 0 {
		A = n
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bs = dP
	goto aV
aW:
	bt = A
	goto aX
aY:
	bu = d
	goto aZ
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.G0 = z + 16
	bA = dS
	goto t
R:
	if p != 0 {
		goto a4
	}
	av = 0
a5:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 26 {
		goto c
	}
	if bE&127002 == 53274 {
		goto c
	}
	aw = av | 1610612736
a6:
	d6 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d6 != 0 {
		t = aw
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	d7 = *(*int32)(unsafe.Add(a, uint32(f+184)))
	bF = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if d7 != bF {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f+188)))
	d9 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if d8 != d9 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn9990(m, f, bF)
	a = m.M
	b = m.StepsLeft
w:
	ax = f + 48
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = ea - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bG
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if eb == 0 {
		goto a7
	}
a8:
	t = aw
	goto a
a4:
	if p&3 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au&31 != 26 {
		goto i
	}
	if au&127002 == 53274 {
		goto i
	}
	if au&131072 != 0 {
		goto a9
	}
	bC = 1610612736
ba:
	bD = bC
bb:
	av = bD & -1677197313
	goto a5
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bD = d4
	goto bb
a9:
	bC = 1879048193
	goto ba
c:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = d5&1677197312 | av
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto a8
S:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 26 {
		goto d
	}
	if aA&127002 == 53274 {
		goto d
	}
	if aA&131072 != 0 {
		goto bc
	}
	bH = 1610612736
bd:
	t = bH
	goto a
d:
	ed = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = ed
	goto a
bc:
	bH = 1879048193
	goto bd
T:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(ef&1 == 0)
	goto U
V:
	if aB == 0 {
		goto be
	}
bf:
	aI = c + 16
	goto l
bg:
	aC = bI
	goto W
be:
	bI = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bI != 0 {
		goto bg
	}
	goto bf
X:
	aD = 0
	ei = m.G1
	if ei == 2 {
		goto bh
	}
	bK = aD
	bL = aD
bi:
	ep = m.G1
	if ep == 2 {
		goto bj
	}
	bM = aD
bk:
	ew = m.G1
	if ew == 0 {
		goto bl
	}
	Q = bK
	R = bL
bm:
	ez = m.G1
	if ez == 0 {
		goto bn
	}
	S = Q
bo:
	eB = m.G1
	bP = 0
	if base.B2i32(eB == bP)|base.B2i32(bM == bP) != 0 {
		goto bp
	}
	bQ = S
bq:
	aE = bQ
x:
	eE = m.G1
	if eE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eO = m.G1
	if eO == 1 {
		V = aC
		W = B
		X = v
		Y = w
		Z = 2
		goto b
	}
	q = bS
	goto Y
bh:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 8
	em = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = en
	bL = eo
	goto bi
bs:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = R
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bS = 0
	goto y
bj:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bM = ev
	goto bk
bl:
	ex = m.G0
	bN = ex - 16
	m.G0 = bN
	ey = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = ey
	R = bN
	goto bm
bn:
	if Q == 0 {
		goto bt
	}
	eA = *(*int32)(unsafe.Add(a, _consts[29]))
	if eA == 0 {
		aE = Q
		goto x
	}
	m.StepsLeft = b - 1
	bO = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bO
	S = bO
	goto bo
bt:
	aE = 20100960
	goto x
bp:
	m.StepsLeft = b - 1
	eC = Fn11085(m, S)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bs
	}
	bQ = eC
	goto bq
br:
	m.G0 = R + 16
	bS = aE
	goto y
Z:
	if q == 0 {
		goto z
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if eQ != 0 {
		goto z
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if eR == 0 {
		aI = c + 16
		goto l
	}
z:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bT = 0
	r = bT
	aF = base.B2i32(eS&1 == bT)
	goto aa
ab:
	if aF != 0 {
		s = r
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bU == 0 {
		s = r
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	T = eU
	aG = bU
	aH = g + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	eW = Fn9322(m, aG, T, aH)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		V = r
		W = T
		X = aG
		Y = aH
		Z = 3
		goto b
	}
	bV = eW
	goto ae
af:
	if bV == 0 {
		s = r
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = eZ
	goto ag
ah:
	bX = s
	goto ai
aj:
	bY = s
	goto ak
al:
	U = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if U != 0 {
		goto bu
	}
	aK = 0
bv:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 26 {
		goto e
	}
	if b1&127002 == 53274 {
		goto e
	}
	t = aK | 1610612736
	goto a
bu:
	if U&3 != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aJ&31 != 26 {
		goto j
	}
	if aJ&127002 == 53274 {
		goto j
	}
	if aJ&131072 != 0 {
		goto bw
	}
	bZ = 1610612736
bx:
	b0 = bZ
by:
	aK = b0 & -1677197313
	goto bv
j:
	e2 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	b0 = e2
	goto by
bw:
	bZ = 1879048193
	goto bx
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b2 = aK | e3&1677197312
	goto am
an:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cb, cc, cd, ce, cf, o, cg, ch, ci, cj, ck, cl, cm, cn, c int32
	var T, d, p, az, aY, s, t, co, cp, cq, cr, cs, ct, cu, e, cv int32
	var cw, U, aZ, cx, a0, aA, cy, a1, a2, cz, cA, cB, cC, cD, a3, cE int32
	var cF, V, a4, cG, aB, cH, cI, cJ, cK, cL, cM, cN, cO, a5, cP, cQ int32
	var aC, cR, a6, cS, cT, aD, cU, cV, cW, cX, cY, cZ, a7, c0, c1, c2 int32
	var a8, c3, f, c4, c5, W, c6, c7, a9, c8, ba, X, c9, da, bb, db int32
	var u, dc, dd, Y, v, de, bc, bd, be, Z, aa, df, bf, dg, dh, di int32
	var bg, ab, dj, bh, bi, bj, dk, dl, aE, dm, dn, do, bk, ac, ad, z int32
	var dp, dq, dr, ae, ds, dt, bl, bm, aF, aG, du, bn, dv, bo, dw, af int32
	var ag, dx, dy, dz, bp, A, ah, ai, dA, bq, br, aH, aj, ak, dB, bs int32
	var bt, bu, B, C, D, dC, dD, bv, bw, al, w, dE, bx, dF, dG, dH int32
	var by, am, dI, bz, bA, dJ, dK, aI, bB, E, an, dL, bC, aJ, dM, bD int32
	var bE, F, dN, dO, dP, G, dQ, dR, dS, dT, dU, dV, bF, dW, dX, H int32
	var I, dY, dZ, d0, d1, d2, d3, d4, aK, d5, bG, d6, bH, bI, d7, d8 int32
	var aL, d9, ao, ea, eb, aM, ec, ed, bJ, ee, bK, ef, bL, bM, bN, eg int32
	var eh, ei, ej, ek, el, bO, em, en, eo, aN, ep, bP, eq, q, ap, aq int32
	var bQ, bR, aO, er, bS, es, et, bT, eu, J, ar, ev, K, ew, ex, ey int32
	var ez, eA, L, eB, eC, eD, eE, eF, as, bU, bV, bW, bX, eG, eH, eI int32
	var eJ, eK, eL, eM, at, eN, eO, bY, bZ, b0, aP, eP, eQ, N, O, P int32
	var au, eR, b1, av, eS, b2, eT, eU, Q, eV, b3, x, b4, eW, b5, aw int32
	var eX, eY, b6, eZ, y, e0, aQ, e1, ax, e2, e3, aR, e4, e5, b7, e6 int32
	var aS, aT, aU, aV, e7, e8, e9, fa, fb, fc, R, fd, fe, ff, b8, fg int32
	var aW, fh, fi, fj, aX, b9, fk, ca, ay, fl, g, h, i, j, k, l int32
	var n, fm, fn, fo, fp, fq, fr, r, fs, ft, fu int32
	S = 0
	cb = m.G1
	if cb == 2 {
		goto o
	}
	c = l0
	T = l1
	d = l2
	p = l3
	az = l4
	aY = S
	s = S
	t = S
p:
	co = m.G1
	if co == 2 {
		goto q
	}
	e = S
r:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto s
	}
	U = base.B2i32(d == 0)
t:
	if U != 0 {
		goto u
	}
	aZ = 1
v:
	if aZ == 0 {
		ay = c
		goto c
	}
	cx = m.G1
	if T != 0 {
		goto w
	}
	a0 = 1
x:
	aA = 0
	cy = m.G1
	if base.B2i32(cy == aA)|base.B2i32(e == aA) != 0 {
		goto y
	}
	a1 = aA
z:
	if a1 != 0 {
		goto A
	}
	f = T
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	W = U
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	X = W
F:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	u = t
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	Y = X
	v = s
J:
	de = m.G1
	if de == 0 {
		goto K
	}
	Z = Y
	aa = v
L:
	df = m.G1
	if aa != 0 {
		goto M
	}
	bf = 1
N:
	if bf != 0 {
		goto O
	}
	ab = Z
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	ac = ab
	ad = aa
	z = u
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	ae = ac
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bm = ae
	aF = ad
	aG = z
V:
	du = m.G1
	if du == 0 {
		goto W
	}
	af = bm
	ag = aF
X:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	bp = af
Z:
	A = bp
	ah = ag
	ai = aG
f:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	br = A
ab:
	aH = br
	aj = ah
	ak = ai
g:
	dB = m.G1
	if dB == 0 {
		goto ac
	}
	bu = aH
ad:
	B = bu
	C = aj
	D = ak
ae:
	dC = m.G1
	if dC == 0 {
		goto af
	}
	al = f
	w = p
ag:
	dE = m.G1
	if w != 0 {
		goto ah
	}
	bx = 1
ai:
	if bx != 0 {
		goto aj
	}
	am = al
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	F = am
am:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	G = c
ao:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	bP = F
aq:
	eq = m.G1
	if eq == 0 {
		goto ar
	}
	q = G
	ap = bP
	aq = w
	bQ = B
	bR = C
	aO = D
as:
	er = m.G1
	if er == 0 {
		goto at
	}
	J = bQ
	ar = bR
au:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	aW = aO
aw:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
	aX = d
ay:
	if aX == 2 {
		goto az
	}
	b9 = aX
aA:
	fk = m.G1
	if fk != 0 {
		goto aB
	}
	ca = b9
aC:
	ay = ca
c:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = cg
	T = cn
	d = ch
	p = ci
	az = cj
	aY = ck
	s = cl
	t = cm
	goto p
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = n
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 32
	m.StepsLeft = b
	return 0
q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	e = cu
	goto r
s:
	U = aY
	goto t
u:
	aZ = cv
	goto v
w:
	a0 = cx
	goto x
y:
	a1 = a0
	goto z
A:
	a2 = 0
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	V = c
	a4 = a2
aF:
	cG = m.G1
	if cG != 0 {
		goto aG
	}
	aB = 0
aH:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto aI
	}
	a5 = a2
aJ:
	if base.B2i32(cH == 0)|base.B2i32(a5 == 0) != 0 {
		goto aK
	}
	aC = V
aL:
	cR = m.G1
	if cR == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = T
		i = p
		j = U
		k = s
		l = t
		n = 0
		goto a
	}
	f = a8
	goto B
aN:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aB
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	a8 = 0
	goto h
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	V = cE
	a4 = cF
	goto aF
aG:
	aB = a4
	goto aH
aI:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a5 = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	cP = Fn4504(m, V)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aN
	}
	aC = cP
	goto aL
aM:
	if aC < 0 {
		aD = aB
		goto i
	}
	a6 = aC & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[33]))
	if cS <= a6 {
		aD = 0
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[34])))
	aD = cT
i:
	a8 = aD
	goto h
C:
	if f == d {
		ay = c
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = base.B2i32(c5 != 1)
	goto D
E:
	if W != 0 {
		aH = W
		aj = s
		ak = t
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	a9 = c7 & 1
	if a9 != 0 {
		aH = a9
		aj = s
		ak = t
		goto g
	}
	if f == 0 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ba = c8 & 16777215
aP:
	X = ba
	goto F
aO:
	ba = 0
	goto aP
G:
	m.StepsLeft = b - 1
	da = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	db = m.G1
	if db == bb {
		g = c
		h = f
		i = p
		j = X
		k = s
		l = t
		n = bb
		goto a
	}
	u = da
	goto H
I:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = base.B2i32(X != u)
	v = dd
	goto J
K:
	if Y != 0 {
		bm = Y
		aF = v
		aG = u
		goto V
	}
	bc = v & 3145728
	if bc != 0 {
		A = bc
		ah = v
		ai = u
		goto f
	}
	bd = 127
	be = int32(uint32(v)>>22) & bd
	Z = be
	aa = base.B2i32(be != bd)
	goto L
M:
	bf = df
	goto N
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 2) != 0 {
		goto aQ
	}
	bg = Z
aR:
	ab = bg
	goto P
aQ:
	m.StepsLeft = b - 1
	dh = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = c
		h = f
		i = p
		j = Z
		k = aa
		l = u
		n = 2
		goto a
	}
	bg = dh
	goto aR
Q:
	bh = c + 16
	bi = 0
	if ab < bi {
		aE = bi
		goto j
	}
	bj = ab & 16777215
	dk = *(*int32)(unsafe.Add(a, _consts[33]))
	if dk <= bj {
		aE = 0
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bj<<4)+uint32(_consts[34])))
	aE = dl
j:
	dm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dn&32 != 0 {
		goto aS
	}
	bk = bh
aT:
	ac = aE
	ad = bk
	z = dm
	goto R
aS:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = do
	goto aT
S:
	m.StepsLeft = b - 1
	dq = Fn9431(m, ad, z, ac)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = c
		h = f
		i = p
		j = ac
		k = ad
		l = z
		n = 3
		goto a
	}
	ae = dq
	goto T
U:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = dt&-3145729 | ae
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	A = ae
	ah = bl
	ai = z
	goto f
W:
	bn = c + 16
	if aF&8192 != 0 {
		goto aU
	}
	bo = bn
aV:
	dw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = bo
	ag = dw
	goto X
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dv
	goto aV
Y:
	m.StepsLeft = b - 1
	dy = Fn9431(m, af, ag, f)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = c
		h = f
		i = p
		j = af
		k = ag
		l = aG
		n = 4
		goto a
	}
	bp = dy
	goto Z
aa:
	bq = base.B2i32(A == 1048576)
	if A == 1048576 {
		B = bq
		C = ah
		D = ai
		goto ae
	}
	br = bq
	goto ab
ac:
	bs = *(*int32)(unsafe.Add(a, _consts[35]))
	bt = base.B2i32(bs != d)
	if bs != d {
		q = c
		ap = f
		aq = p
		bQ = bt
		bR = aj
		aO = ak
		goto as
	}
	bu = bt
	goto ad
af:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = 127
	bw = int32(uint32(dD)>>22) & bv
	al = bw
	w = base.B2i32(bw != bv)
	goto ag
ah:
	bx = dE
	goto ai
aj:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto aW
	}
	by = al
aX:
	am = by
	goto ak
aW:
	m.StepsLeft = b - 1
	dG = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = c
		h = al
		i = w
		j = B
		k = C
		l = D
		n = 5
		goto a
	}
	by = dG
	goto aX
al:
	bz = 0
	if am < bz {
		aI = bz
		goto k
	}
	bA = am & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[33]))
	if dJ <= bA {
		aI = 0
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bA<<4)+uint32(_consts[34])))
	aI = dK
k:
	if aI == d {
		ay = c
		goto c
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	E = c + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if an == 0 {
		goto aY
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if dL&8220 != 0 {
		goto aZ
	}
	bD = an
a0:
	bE = bD
a1:
	F = bE
	goto am
l:
	switch c {
	case 0:
		E = 20116836
		goto b
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	if c&1 != 0 {
		goto a4
	}
	bB = 20118364
a5:
	E = bB
	goto b
a3:
	E = 20116832
	goto b
a2:
	E = 20116828
	goto b
a4:
	bB = 20116764
	goto a5
aY:
	bE = 0
	goto a1
aZ:
	bC = an
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if dM&8220 != 0 {
		bC = aJ
		goto a6
	}
	bD = aJ
	goto a0
an:
	m.StepsLeft = b - 1
	dO = Fn9449(m, F, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = c
		h = F
		i = w
		j = B
		k = C
		l = D
		n = 6
		goto a
	}
	G = dO
	goto ao
ap:
	dR = m.G1
	if dR == 2 {
		goto a7
	}
	H = G
	I = d
a8:
	dY = m.G1
	if dY == 2 {
		goto a9
	}
	aK = 0
ba:
	d5 = m.G1
	if I != 0 {
		goto bb
	}
	bG = 1
bc:
	if bG != 0 {
		goto bd
	}
	ao = H
be:
	ea = m.G1
	if ea == 0 {
		goto bf
	}
	aM = I
bg:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aK == 1) != 0 {
		goto bh
	}
	bK = ao
bi:
	ef = m.G1
	if ef == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ep = m.G1
	if ep == 1 {
		g = G
		h = F
		i = w
		j = B
		k = C
		l = D
		n = 7
		goto a
	}
	bP = aN
	goto aq
a7:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)))
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	H = dW
	I = dX
	goto a8
m:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bN
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bL
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	aN = 0
	goto d
a9:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aK = d4
	goto ba
bb:
	bG = d5
	goto bc
bd:
	d6 = m.G1
	bH = 0
	if base.B2i32(d6 == bH)|base.B2i32(aK == bH) != 0 {
		goto bk
	}
	aL = H
bl:
	d9 = m.G1
	if d9 == 0 {
		goto bm
	}
	ao = aL
	goto be
bk:
	bI = 0
	m.StepsLeft = b - 1
	d7 = Fn4536(m, H, bI)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bL = H
		bM = I
		bN = bI
		goto m
	}
	aL = d7
	goto bl
bm:
	aN = aL
	goto d
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(I+68)))
	aM = eb & 16777215
	goto bg
bh:
	m.StepsLeft = b - 1
	ed = Fn4536(m, ao, aM)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	ee = m.G1
	if ee == bJ {
		bL = ao
		bM = aM
		bN = bJ
		goto m
	}
	bK = ed
	goto bi
bj:
	aN = bK
	goto d
ar:
	m.StepsLeft = b
	return G
at:
	bS = q + 16
	es = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if es&32 != 0 {
		goto bn
	}
	bT = bS
bo:
	eu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	J = eu
	ar = bT
	goto au
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = et
	goto bo
av:
	K = 0
	ew = m.G1
	if ew == 2 {
		goto bp
	}
	as = J
	bU = K
	bV = K
	bW = K
	bX = K
bq:
	eG = m.G1
	if eG == 2 {
		goto br
	}
	at = K
bs:
	eN = m.G1
	if eN == 0 {
		goto bt
	}
	N = bU
	O = bV
	P = bW
	au = bX
bu:
	eR = m.G1
	if eR == 0 {
		goto bv
	}
	av = as
bw:
	eS = m.G1
	b2 = 0
	if base.B2i32(eS == b2)|base.B2i32(at == b2) != 0 {
		goto bx
	}
	Q = N
by:
	eV = m.G1
	if eV == 0 {
		goto bz
	}
	x = av
	b4 = Q
bA:
	eW = m.G1
	if eW == 0 {
		goto bB
	}
	aw = b4
bC:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(at == 1) != 0 {
		goto bD
	}
	y = aw
bE:
	e0 = m.G1
	if e0 == 0 {
		goto bF
	}
	aQ = O
bG:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(at == 2) != 0 {
		goto bH
	}
	aR = x
bI:
	e4 = m.G1
	if e4 == 0 {
		goto bJ
	}
bK:
	b7 = y
bL:
	e6 = m.G1
	if e6 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fg = m.G1
	if fg == 1 {
		g = q
		h = ap
		i = aq
		j = J
		k = ar
		l = aO
		n = 8
		goto a
	}
	aW = b8
	goto aw
bp:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	as = eB
	bU = eF
	bV = eC
	bW = eD
	bX = eE
	goto bq
e:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aV
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = au
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	b8 = 0
	goto n
br:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	at = eM
	goto bs
bt:
	eO = m.G0
	bY = eO - 16
	m.G0 = bY
	bZ = as + 17
	b0 = 24
	if uint32(b0) < uint32(bZ) {
		goto bN
	}
	aP = b0
bO:
	m.StepsLeft = b - 1
	eP = Fn5695(m, aP)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, _consts[4]))
	N = base.B2i32(eP == 0)
	O = aP
	P = bY
	au = eQ
	goto bu
bN:
	aP = bZ
	goto bO
bv:
	if N != 0 {
		x = as
		b4 = N
		goto bA
	}
	m.StepsLeft = b - 1
	b1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b1
	av = b1
	goto bw
bx:
	m.StepsLeft = b - 1
	eT = Fn5541(m, av, au, 5, O)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aS = av
		aT = N
		aU = O
		aV = 0
		goto e
	}
	Q = eT
	goto by
bz:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+16))) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = b3
	b7 = Q
	goto bL
bB:
	m.StepsLeft = b - 1
	b5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b5
	aw = b5
	goto bC
bD:
	m.StepsLeft = b - 1
	eY = Fn5541(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eZ = m.G1
	if eZ == b6 {
		aS = x
		aT = aw
		aU = O
		aV = b6
		goto e
	}
	y = eY
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aQ = y + 16
	goto bG
bH:
	ax = 1
	m.StepsLeft = b - 1
	e2 = Fn5743(m, ax, x, ax, ax)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == ax {
		aS = x
		aT = y
		aU = aQ
		aV = 2
		goto e
	}
	aR = e2
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(e5)
	goto bK
bM:
	m.G0 = P + 16
	b8 = b7
	goto n
ax:
	m.StepsLeft = b - 1
	fi = Fn9451(m, aW, 0, ar, J, ap, d, aq, az)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		g = q
		h = ap
		i = aq
		j = J
		k = ar
		l = aW
		n = 9
		goto a
	}
	aX = fi
	goto ay
az:
	b9 = q
	goto aA
aB:
	ca = q
	goto aC
aD:
	m.StepsLeft = b
	return ay
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aI = base.B2i32(z == 19476928)
	if z == 19476928 {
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
	Fn5019(m, N, 19476928)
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
	bD = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bG = Fn5639(m, 8, 4)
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
		goto ap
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
aq:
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
	bZ = Fn7561(m, S, 7, 16781453, 3457)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto aq
	}
	aS = bZ
	goto ao
ap:
	aU = aS
	goto c
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV&8192 != 0 {
		goto ar
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+12)))
	T = ce
as:
	C = 8
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C < T {
		C = C << 1
		goto at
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
ar:
	T = int32(uint32(aV)>>15) & 127
	goto as
E:
	m.StepsLeft = b - 1
	cg = Fn5639(m, D, 4)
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
		goto au
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+20)))
	U = ck
av:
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
au:
	U = e + 12
	goto av
I:
	m.StepsLeft = b - 1
	Fn5648(m, d)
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
	Fn5020(m, d, 16868774)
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
	cs = *(*int32)(unsafe.Add(a, _consts[68]))
	W = cs
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, W, 16891160, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[68]))
	X = cx
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, X, 16891160, 0)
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
		goto aw
	}
	aA = 4
	a6 = a4
ax:
	cJ = m.G1
	if cJ == 2 {
		goto ay
	}
	a7 = a4
az:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	aB = aA
	aC = a6
aB:
	cT = m.G1
	a8 = 0
	if base.B2i32(cT == a8)|base.B2i32(a7 == a8) != 0 {
		goto aC
	}
aD:
	cV = m.G1
	if cV == 0 {
		goto aE
	}
aF:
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
aw:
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
	goto ax
aG:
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
	goto aF
ay:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a7 = cP
	goto az
aA:
	cR = m.G0
	Y = cR - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = az
	cS = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = cS
	aC = Y
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4979(m, aB, 16960803, aC)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b4, b5, b6, b7, b8, A, b9, ca, cb, cc, cd, ce, x, aG, aH int32
	var X, Y, Z, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, aI, L, e int32
	var co, aJ, aa, cp, cq, cr, cs, ct, ab, cu, cv, cw, i, ac, aK, cx int32
	var cy, cz, cA, cB, cC, cD, aL, cE, cF, aM, B, cG, aN, aO, cH, cI int32
	var s, cJ, cK, cL, ad, aP, ae, aQ, aR, aS, aT, aU, C, aV, aW, aX int32
	var aY, cM, cN, cO, cP, cQ, cR, af, cS, cT, cU, aZ, cV, c, cW, cX int32
	var a0, t, g, cY, K, cZ, a1, c0, ag, c1, c2, c3, c4, c5, ah, c6 int32
	var c7, c8, j, ai, a2, c9, da, db, dc, dd, de, df, a3, dg, dh, a4 int32
	var D, di, a5, a6, dj, dk, u, dl, dm, dn, aj, a7, ak, a8, a9, ba int32
	var bb, bc, E, bd, be, bf, bg, do, dp, dq, dr, ds, dt, al, du, dv int32
	var dw, bh, bi, dx, am, dy, an, dz, bj, dA, dB, dC, dD, dE, dF, dG int32
	var N, dH, dI, dJ, dK, dL, dM, dN, dO, bk, bl, dP, dQ, bm, dR, dS int32
	var dT, dU, dV, dW, bn, dX, dY, dZ, d0, d1, bo, d2, bp, w, d3, d4 int32
	var d5, bq, O, d6, ao, ap, d7, d8, aq, d9, br, F, P, ea, bs, eb int32
	var bt, ar, ec, ed, ee, ef, eg, as, eh, ei, ej, k, at, bu, ek, el int32
	var em, en, eo, ep, eq, bv, er, es, bw, G, et, bx, by, eu, ev, v int32
	var ew, ex, ey, au, bz, av, bA, bB, bC, bD, bE, H, bF, bG, bH, bI int32
	var ez, eA, eB, eC, eD, eE, aw, eF, eG, eH, bJ, eI, d, eJ, bK, eK int32
	var eL, eM, eN, eO, eP, eQ, bL, eR, eS, eT, eU, eV, eW, eX, bM, eY int32
	var eZ, Q, e0, bN, e1, e2, ax, e3, e4, e5, e6, e7, e8, bO, e9, fa int32
	var fb, fc, fd, bP, fe, h, ff, fg, fh, bQ, R, fi, ay, az, fj, fk int32
	var aA, fl, bR, fm, aB, fn, bS, fo, fp, fq, fr, fs, ft, fu, S, fv int32
	var fw, fx, fy, fz, fA, fB, fC, bT, bU, fD, fE, bV, fF, fG, fH, fI int32
	var fJ, fK, bW, fL, fM, fN, fO, fP, bX, fQ, y, fR, fS, fT, bY, T int32
	var fU, aC, aD, fV, fW, aE, fX, bZ, fY, b0, b1, I, b2, fZ, f0, f1 int32
	var b3, aF, f2, f3, f4, f5, l, n, o, p, q, r, f6, f7, f8, f9 int32
	var ga, gb, J, gc, gd, ge int32
	var U, V, W int64
	z = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	x = l0
	aG = z
	aH = z
	X = z
	Y = z
	Z = z
r:
	cf = m.G1
	if cf == 2 {
		goto s
	}
	f = z
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	L = aG
	e = aH
v:
	co = m.G1
	aJ = 0
	if base.B2i32(co == aJ)|base.B2i32(f == aJ) != 0 {
		goto w
	}
	c = Y
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	t = X
	g = Z
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = L
B:
	cZ = m.G1
	if K != 0 {
		goto C
	}
	a1 = 1
D:
	if a1 != 0 {
		goto E
	}
	an = K
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bp = an
H:
	w = bp
c:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	O = x
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	ap = O
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aq = ap
d:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	F = aq
	P = w
P:
	ea = m.G1
	if F != 0 {
		goto Q
	}
	bs = 1
R:
	if bs != 0 {
		goto S
	}
	b1 = F
	I = P
	b2 = t
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	aF = b1
V:
	f2 = m.G1
	if f2 == 0 {
		goto W
	}
X:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 9) != 0 {
		goto Y
	}
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	x = b9
	aG = ce
	aH = ca
	X = cb
	Y = cc
	Z = cd
	goto r
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
s:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto t
u:
	cn = m.G0
	aI = cn - 16
	m.G0 = aI
	L = 0
	e = aI
	goto v
w:
	aa = 0
	cp = m.G1
	if cp == 2 {
		goto aa
	}
	i = 3
	ac = aa
	aK = aa
ab:
	cx = m.G1
	if cx == 2 {
		goto ac
	}
	aL = aa
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	B = aK
af:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(aL == aN) != 0 {
		goto ag
	}
	s = ac
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = m.G1
	if cV == 1 {
		l = x
		n = L
		o = X
		p = Y
		q = Z
		r = 0
		goto a
	}
	c = aZ
	goto x
aa:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i = cu
	ac = cw
	aK = cv
	goto ab
aj:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aZ = 0
	goto e
ac:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aL = cD
	goto ad
ae:
	cF = m.G0
	aM = cF - 16
	m.G0 = aM
	B = aM
	goto af
ag:
	aO = 0
	m.StepsLeft = b - 1
	cH = Fn3907(m, aO, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aj
	}
	s = cH
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cK&32 != 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s+20)))
	ad = cL
al:
	if i == 0 {
		goto f
	}
	aP = i & 7
	if aP == 0 {
		goto am
	}
	ae = ad
	aQ = aP
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	aR = ae + 4
	aS = aQ - 1
	if aS != 0 {
		ae = aR
		aQ = aS
		goto an
	}
	aT = aR
	aU = i & -8
ao:
	if uint32(i) < 8 {
		goto f
	}
	C = aT
	aV = aU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 8589934594
	*(*int64)(unsafe.Add(a, uint32(C))) = U
	*(*int64)(unsafe.Add(a, uint32(C+24))) = U
	*(*int64)(unsafe.Add(a, uint32(C+16))) = U
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(C+aW))) = U
	aX = aV - aW
	if aX != 0 {
		C = C + 32
		aV = aX
		goto ap
	}
f:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY&8192 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = i
ar:
	m.G0 = B + 16
	aZ = s
	goto e
ak:
	ad = s + 12
	goto al
am:
	aT = ad
	aU = i
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(s))) = aY&-4161537 | i<<15
	goto ar
y:
	cX = *(*int32)(unsafe.Add(a, _consts[22]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cX+572)))
	t = a0
	g = base.B2i32(a0&1 == 0)
	goto z
A:
	if g != 0 {
		w = L
		goto c
	}
	K = base.B2i32(x <= 0)
	goto B
C:
	a1 = cZ
	goto D
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	am = K
at:
	dy = m.G1
	if dy == 0 {
		w = am
		goto c
	}
	an = am
	goto F
as:
	ag = 0
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	j = x
	ai = ag
	a2 = ag
av:
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	a3 = ag
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	D = a2
az:
	di = m.G1
	a5 = 0
	if base.B2i32(di == a5)|base.B2i32(a3 == a5) != 0 {
		goto aA
	}
	u = ai
aB:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	dx = m.G1
	if dx == bi {
		l = x
		n = K
		o = t
		p = c
		q = g
		r = bi
		goto a
	}
	am = bh
	goto at
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = c6
	ai = c8
	a2 = c7
	goto av
aD:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = D
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bh = 0
	goto g
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a3 = df
	goto ax
ay:
	dh = m.G0
	a4 = dh - 16
	m.G0 = a4
	D = a4
	goto az
aA:
	a6 = 0
	m.StepsLeft = b - 1
	dj = Fn3907(m, a6, j)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aD
	}
	u = dj
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dm&32 != 0 {
		goto aE
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aj = dn
aF:
	if j == 0 {
		goto h
	}
	a7 = j & 7
	if a7 == 0 {
		goto aG
	}
	ak = aj
	a8 = a7
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	a9 = ak + 4
	ba = a8 - 1
	if ba != 0 {
		ak = a9
		a8 = ba
		goto aH
	}
	bb = a9
	bc = j & -8
aI:
	if uint32(j) < 8 {
		goto h
	}
	E = bb
	bd = bc
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(E))) = V
	*(*int64)(unsafe.Add(a, uint32(E+24))) = V
	*(*int64)(unsafe.Add(a, uint32(E+16))) = V
	be = 8
	*(*int64)(unsafe.Add(a, uint32(E+be))) = V
	bf = bd - be
	if bf != 0 {
		E = E + 32
		bd = bf
		goto aJ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg&8192 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u+12))) = j
aL:
	m.G0 = D + 16
	bh = u
	goto g
aE:
	aj = u + 12
	goto aF
aG:
	bb = aj
	bc = j
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(u))) = bg&-4161537 | j<<15
	goto aL
G:
	bj = 0
	dA = m.G1
	if dA == 2 {
		goto aM
	}
	N = bj
aN:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	bk = bj
aP:
	if base.B2i32(dH == 0)|base.B2i32(bk == 0) != 0 {
		goto aQ
	}
	bm = N
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		l = x
		n = an
		o = t
		p = c
		q = g
		r = 2
		goto a
	}
	bp = bo
	goto H
aM:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	N = dG
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bl
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bn
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = N
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bn
	bo = 0
	goto i
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bk = dO
	goto aP
aQ:
	bl = 0
	m.StepsLeft = b - 1
	dP = Fn3907(m, bl, N)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aT
	}
	bm = dP
	goto aR
aS:
	bo = bm
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4&32 != 0 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = d5
aV:
	*(*int32)(unsafe.Add(a, uint32(bq))) = w
	O = base.B2i32(w == 0)
	goto J
aU:
	bq = c + 12
	goto aV
K:
	if O != 0 {
		aq = O
		goto d
	}
	ao = w & 3
	if ao != 0 {
		aq = ao
		goto d
	}
	ap = ao
	goto L
M:
	m.StepsLeft = b - 1
	Fn5546(m, c, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		l = ap
		n = w
		o = t
		p = c
		q = g
		r = 3
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	br = 0
	F = base.B2i32(t&2 == br)
	P = br
	goto P
Q:
	bs = ea
	goto R
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	d = P
aX:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 5) != 0 {
		goto aY
	}
	h = t
aZ:
	ff = m.G1
	if ff == 0 {
		goto a0
	}
	R = F
a1:
	fi = m.G1
	if fi == 0 {
		goto a2
	}
	az = R
a3:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
a5:
	aA = az
j:
	fl = m.G1
	if fl == 0 {
		goto a6
	}
	aB = aA
a7:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 7) != 0 {
		goto a8
	}
	y = h
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	T = aB
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	aD = T
bd:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 8) != 0 {
		goto be
	}
bf:
	aE = aD
k:
	fX = m.G1
	if fX != 0 {
		goto bg
	}
	bZ = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ
	fY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = fY
bh:
	b1 = b0
	I = d
	b2 = y
	goto T
aW:
	bt = 2
	ar = 0
	ec = m.G1
	if ec == bt {
		goto bi
	}
	k = bt
	at = ar
	bu = ar
bj:
	ek = m.G1
	if ek == 2 {
		goto bk
	}
	bv = ar
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	G = bu
bn:
	et = m.G1
	bx = 0
	if base.B2i32(et == bx)|base.B2i32(bv == bx) != 0 {
		goto bo
	}
	v = at
bp:
	ew = m.G1
	if ew == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		l = F
		n = P
		o = t
		p = c
		q = g
		r = 4
		goto a
	}
	d = bJ
	goto aX
bi:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	ei = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = eh
	at = ej
	bu = ei
	goto bj
br:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = by
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bJ = 0
	goto l
bk:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bv = eq
	goto bl
bm:
	es = m.G0
	bw = es - 16
	m.G0 = bw
	G = bw
	goto bn
bo:
	by = 0
	m.StepsLeft = b - 1
	eu = Fn3907(m, by, k)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto br
	}
	v = eu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ex&32 != 0 {
		goto bs
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v+20)))
	au = ey
bt:
	if k == 0 {
		goto m
	}
	bz = k & 7
	if bz == 0 {
		goto bu
	}
	av = au
	bA = bz
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	bB = av + 4
	bC = bA - 1
	if bC != 0 {
		av = bB
		bA = bC
		goto bv
	}
	bD = bB
	bE = k & -8
bw:
	if uint32(k) < 8 {
		goto m
	}
	H = bD
	bF = bE
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(H))) = W
	*(*int64)(unsafe.Add(a, uint32(H+24))) = W
	*(*int64)(unsafe.Add(a, uint32(H+16))) = W
	bG = 8
	*(*int64)(unsafe.Add(a, uint32(H+bG))) = W
	bH = bF - bG
	if bH != 0 {
		H = H + 32
		bF = bH
		goto bx
	}
m:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = G + 12
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if bI&8192 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = k
bz:
	m.G0 = G + 16
	bJ = v
	goto l
bs:
	au = v + 12
	goto bt
bu:
	bD = au
	bE = k
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(v))) = bI&-4161537 | k<<15
	goto bz
aY:
	bK = 0
	eK = m.G1
	if eK == 2 {
		goto bA
	}
	bL = bK
bB:
	eR = m.G1
	if eR == 2 {
		goto bC
	}
	bM = bK
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	Q = bL
bF:
	e0 = m.G1
	bN = 0
	if base.B2i32(e0 == bN)|base.B2i32(bM == bN) != 0 {
		goto bG
	}
	ax = Q
bH:
	e3 = m.G1
	if e3 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		l = F
		n = d
		o = t
		p = c
		q = g
		r = 5
		goto a
	}
	h = bP
	goto aZ
bA:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bL = eQ
	goto bB
bJ:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bO
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = Q
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bO
	bP = 0
	goto n
bC:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bM = eX
	goto bD
bE:
	eZ = *(*int32)(unsafe.Add(a, _consts[69]))
	Q = eZ
	goto bF
bG:
	m.StepsLeft = b - 1
	e1 = Fn5542(m, Q, 8, 40)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bJ
	}
	ax = e1
	goto bH
bI:
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 2
	bP = ax
	goto n
a0:
	if h == 0 {
		goto o
	}
	if h&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fg&32 != 0 {
		goto bK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bQ = fh
bL:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h
	R = base.B2i32(h == 0)
	goto a1
bK:
	bQ = d + 12
	goto bL
a2:
	if R != 0 {
		aA = R
		goto j
	}
	ay = h & 3
	if ay != 0 {
		aA = ay
		goto j
	}
	az = ay
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5546(m, d, h)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = az
		n = d
		o = h
		p = c
		q = g
		r = 6
		goto a
	}
	goto a5
a6:
	bR = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bR
	fm = *(*int32)(unsafe.Add(a, uint32(bR)))
	aB = fm
	goto a7
a8:
	bS = 0
	fo = m.G1
	if fo == 2 {
		goto bM
	}
	S = bS
bN:
	fv = m.G1
	fw = m.G1
	if fw == 2 {
		goto bO
	}
	bT = bS
bP:
	if base.B2i32(fv == 0)|base.B2i32(bT == 0) != 0 {
		goto bQ
	}
	bV = S
bR:
	fF = m.G1
	if fF == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fQ = m.G1
	if fQ == 1 {
		l = aB
		n = d
		o = h
		p = c
		q = g
		r = 7
		goto a
	}
	y = bX
	goto a9
bM:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	S = fu
	goto bN
bT:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bU
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + bW
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + bW
	bX = 0
	goto p
bO:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bT = fC
	goto bP
bQ:
	bU = 0
	m.StepsLeft = b - 1
	fD = Fn3907(m, bU, S)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bT
	}
	bV = fD
	goto bR
bS:
	bX = bV
	goto p
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fS&32 != 0 {
		goto bU
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bY = fT
bV:
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = y
	T = base.B2i32(y == 0)
	goto bb
bU:
	bY = d + 12
	goto bV
bc:
	if T != 0 {
		aE = T
		goto k
	}
	aC = y & 3
	if aC != 0 {
		aE = aC
		goto k
	}
	aD = aC
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5546(m, d, y)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		l = aD
		n = d
		o = y
		p = c
		q = g
		r = 8
		goto a
	}
	goto bf
bg:
	b0 = aE
	goto bh
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if f0&32 != 0 {
		goto bW
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b3 = f1
bX:
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = I
	aF = base.B2i32(I == 0)
	goto V
bW:
	b3 = c + 12
	goto bX
W:
	if aF != 0 {
		goto b
	}
	if I&3 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5546(m, c, I)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		l = aF
		n = I
		o = b2
		p = c
		q = g
		r = 9
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return c
}
func Fn10299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, be, c, ax, ay int32
	var ab, r, ac, bf, bg, bh, bi, bj, bk, bl, f, bm, az, aA, ad, e int32
	var bn, aB, C, bo, bp, bq, br, bs, D, bt, bu, bv, bw, bx, n, E int32
	var F, aC, aD, by, bz, bA, bB, bC, bD, bE, Q, bF, bG, aE, w, G int32
	var bH, bI, aF, aG, ae, H, I, bJ, R, af, ag, bK, aH, bL, bM, aI int32
	var bN, aJ, bO, S, bP, J, K, L, bQ, aK, bR, bS, aL, aM, aN, bT int32
	var bU, bV, ah, bW, bX, bY, ai, aj, ak, al, bZ, b0, b1, b2, b3, b4 int32
	var N, b5, b6, b7, aO, b8, d, b9, aP, T, x, ca, y, cb, cc, cd int32
	var aQ, ce, am, cf, an, cg, ch, ci, ao, cj, ap, ck, cl, cm, aR, U int32
	var cn, aS, co, V, s, cp, aT, W, o, cq, aU, cr, aV, aW, aq, cs int32
	var ct, cu, X, cv, aX, Y, cw, aY, ar, cx, z, t, cy, cz, cA, cB int32
	var as, cC, at, cD, cE, cF, au, cG, av, cH, cI, cJ, aZ, O, P, cK int32
	var cL, cM, cN, Z, p, A, aa, cO, cP, cQ, aw, cR, a0, q, a1, a2 int32
	var cS, cT, cU, a3, cV, g, h, i, j, k, l, cW, cX, cY, cZ, c0 int32
	var c1, B, c2, c3, c4 int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	c = l0
	ax = u
	ay = u
	ab = u
	r = u
	ac = u
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	f = u
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	ad = ax
	e = ay
m:
	bn = m.G1
	aB = 0
	if base.B2i32(bn == aB)|base.B2i32(f == aB) != 0 {
		goto n
	}
	d = ac
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	T = ad
	x = ab
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	y = T
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
u:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	am = y
w:
	cf = m.G1
	if cf == 0 {
		U = am
		goto c
	}
	an = am
x:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ao = an
z:
	cj = m.G1
	if cj == 0 {
		U = ao
		goto c
	}
	ap = ao
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	aR = ap
C:
	U = aR
c:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	V = U
	s = x
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	W = V
	o = r
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	aq = W
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	X = aq
K:
	cv = m.G1
	if X != 0 {
		goto L
	}
	aX = 1
M:
	if aX == 0 {
		O = X
		P = o
		goto b
	}
	Y = X
d:
	cw = m.G1
	if cw == 0 {
		goto N
	}
	z = Y
	t = o
O:
	cy = m.G1
	if cy == 0 {
		goto P
	}
Q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	as = z
S:
	cC = m.G1
	if cC == 0 {
		O = as
		P = t
		goto b
	}
	at = as
T:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	au = at
V:
	cG = m.G1
	if cG == 0 {
		O = au
		P = t
		goto b
	}
	av = au
W:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	aZ = av
Y:
	O = aZ
	P = t
b:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	Z = O
	p = s
	A = P
	aa = d
aa:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	aw = c
ac:
	cR = m.G1
	if cR == 0 {
		goto ad
	}
ae:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	a3 = p
ag:
	cV = m.G1
	if cV == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = a9
	ax = be
	ay = ba
	ab = bb
	r = bc
	ac = bd
	goto i
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = l
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto k
l:
	az = m.G0
	aA = az - 48
	m.G0 = aA
	ad = az
	e = aA
	goto m
n:
	C = 0
	bo = m.G1
	if bo == 2 {
		goto ai
	}
	n = c
	E = C
	F = C
	aC = C
	aD = C
aj:
	by = m.G1
	if by == 2 {
		goto ak
	}
	Q = C
al:
	bF = m.G1
	if bF == 0 {
		goto am
	}
	w = aC
	G = aD
an:
	bH = m.G1
	if bH == 0 {
		goto ao
	}
	ae = E
	H = F
	I = w
ap:
	bJ = m.G1
	if bJ == 0 {
		goto aq
	}
	ag = ae
ar:
	bK = m.G1
	aH = 0
	if base.B2i32(bK == aH)|base.B2i32(Q == aH) != 0 {
		goto as
	}
at:
	bM = m.G1
	if bM == 0 {
		goto au
	}
	aI = ag
av:
	bN = m.G1
	if bN == 0 {
		goto aw
	}
	J = aI
	K = H
	L = I
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(Q == 1) != 0 {
		goto ax
	}
ay:
	bS = m.G1
	if bS == 0 {
		goto az
	}
	aL = J
	aM = K
	aN = L
aA:
	bT = m.G1
	if bT == 0 {
		goto aB
	}
	ah = aL
aC:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(Q == 2) != 0 {
		goto aD
	}
aE:
	bY = m.G1
	if bY == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = ad
		i = ab
		j = r
		k = ac
		l = 0
		goto a
	}
	d = aO
	goto o
ai:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = bt
	E = bu
	F = bx
	aC = bv
	aD = bw
	goto aj
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = al
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aj
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aO = 0
	goto g
ak:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Q = bE
	goto al
am:
	bG = m.G0
	aE = bG - 16
	m.G0 = aE
	w = base.B2i32(n == 0)
	G = aE
	goto an
ao:
	if w != 0 {
		J = E
		K = F
		L = w
		goto e
	}
	if n&3 != 0 {
		J = E
		K = F
		L = w
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if bI&31 != 12 {
		J = E
		K = F
		L = w
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aG = aF & -2
	ae = aG
	H = aF
	I = aG
	goto ap
aq:
	R = ae
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 19477488 {
		aI = R
		goto av
	}
	af = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if af != 0 {
		R = af
		goto aG
	}
	ag = af
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5019(m, I, 19477488)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ai = ag
		aj = H
		ak = I
		al = 0
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aJ = n + 20
	if H&1 == 0 {
		goto aH
	}
	S = aJ
aI:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(S+28))))
	if bP&14336 == 6144 {
		aL = S
		aM = H
		aN = I
		goto aA
	}
	m.G0 = G + 16
	aO = S
	goto g
aH:
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	S = bO
	goto aI
ax:
	m.StepsLeft = b - 1
	Fn5020(m, n, 16878308)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bR = m.G1
	if bR == aK {
		ai = J
		aj = K
		ak = L
		al = aK
		goto f
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bU = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	bV = Fn7518(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	ah = bU
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 16997271, G)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ai = ah
		aj = aM
		ak = aN
		al = 2
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	T = aP & 16384
	x = aP
	goto q
r:
	if T != 0 {
		U = T
		goto c
	}
	y = int32(uint32(x)>>11)&7 - 1
	goto s
t:
	switch y {
	case 0:
	case 1:
		an = y
		goto x
	default:
		ap = y
		goto A
	}
	goto u
v:
	m.StepsLeft = b - 1
	cd = Fn10260(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ce = m.G1
	if ce == aQ {
		g = c
		h = y
		i = x
		j = r
		k = d
		l = aQ
		goto a
	}
	am = cd
	goto w
y:
	m.StepsLeft = b - 1
	ch = Fn10278(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = an
		i = x
		j = r
		k = d
		l = 2
		goto a
	}
	ao = ch
	goto z
B:
	m.StepsLeft = b - 1
	cl = Fn10279(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = c
		h = ap
		i = x
		j = r
		k = d
		l = 3
		goto a
	}
	aR = cl
	goto C
D:
	aS = d + 24
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	V = co & 511
	s = aS
	goto E
F:
	if V != 0 {
		O = V
		P = r
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	W = base.B2i32(aT == 2)
	o = aT
	goto G
H:
	if W != 0 {
		Y = W
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[103]))
	cr = base.B2i32(o == aU)
	if o == aU {
		Y = cr
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[104]))
	aW = base.B2i32(o == aV)
	if o == aV {
		Y = aW
		goto d
	}
	aq = aW
	goto I
J:
	m.StepsLeft = b - 1
	ct = Fn10342(m, o, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = c
		h = aq
		i = s
		j = o
		k = d
		l = 4
		goto a
	}
	X = ct
	goto K
L:
	aX = cv
	goto M
N:
	aY = d + 28
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	cx = ar & 49151
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(cx)
	z = int32(uint32(ar)>>11)&7 - 1
	t = ar
	goto O
P:
	switch z {
	case 0:
	case 1:
		at = z
		goto T
	default:
		av = z
		goto W
	}
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn10260(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = z
		i = s
		j = t
		k = d
		l = 5
		goto a
	}
	as = cA
	goto S
U:
	m.StepsLeft = b - 1
	cE = Fn10278(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = c
		h = at
		i = s
		j = t
		k = d
		l = 6
		goto a
	}
	au = cE
	goto V
X:
	m.StepsLeft = b - 1
	cI = Fn10279(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = c
		h = av
		i = s
		j = t
		k = d
		l = 7
		goto a
	}
	aZ = cI
	goto Y
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	cN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Z = e + 36
	p = cL
	A = cM
	aa = cN
	goto aa
ab:
	m.StepsLeft = b - 1
	cP = Fn10315(m, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = c
		h = Z
		i = p
		j = A
		k = aa
		l = 8
		goto a
	}
	aw = cP
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aa
	if A&1536 != 0 {
		goto aJ
	}
	a0 = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = a0
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e+28))) = p<<(uint(q)%32)&1022 | q
	*(*int32)(unsafe.Add(a, uint32(e+24))) = int32(uint32(A)>>5)&14 | q
	*(*int32)(unsafe.Add(a, uint32(e+16))) = int32(uint32(p)>>8)&30 | q
	a1 = 62
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32(p)>>12)&a1 | q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(p)>>17)&a1 | q
	a2 = 126
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(p)>>22)&a2 | q
	*(*int32)(unsafe.Add(a, uint32(e))) = A<<(uint(q)%32)&a2 | q
	goto ae
aJ:
	a0 = 6
	goto aK
af:
	m.StepsLeft = b - 1
	cT = Fn3909(m, 10, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = aw
		h = Z
		i = p
		j = A
		k = aa
		l = 9
		goto a
	}
	a3 = cT
	goto ag
ah:
	m.G0 = e + 48
	m.StepsLeft = b
	return a3
}
func Fn10368(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, aK, b, aL, aM, u, aN, e, f, d, P, Q, R, aO, S, T int32
	var aP, U, aQ, h, V, v, aR, W, i, w, X, aS, x, Y, aT, j int32
	var Z, aa, k, y, z, aU, l, ab, ac, n, A, aV, o, p, B, ad int32
	var C, ae, q, af, ag, ah, ai, aj, ak, al, r, am, an, ao, D, ap int32
	var aW, aq, ar, aX, as, g, at, E, F, au, s, av, aw, ax, ay, az int32
	var G, H, I, aA, aB, aC, aY, J, aD, K, aE, aF, aZ, a0, L int32
	var N, a1, a2, a3, a4, a5, a6, a7, aG, aH, aI, O, a8, a9, ba, bb int64
	var bc, bd, be, aJ, bf, bg int64
	t = 0
	aK = m.G0
	b = aK - 48
	m.G0 = b
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aL == t {
		goto i
	}
j:
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(N-67908586878892801) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[64])) = 61
	e = 0
m:
	if e == 0 {
		L = t
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	f = m.G0
	d = f + -64
	m.G0 = d
	m.StepsLeft = c - 1
	aG = Fn12494(m, b)
	a = m.M
	c = m.StepsLeft
	P = f + -16
	Q = f + -12
	R = f + -8
	m.StepsLeft = c - 1
	Fn12488(m, aG, 1, P, Q, f+-52, R)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+52))
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if T != aP {
		goto n
	}
	aH = 0
o:
	if 0 <= T {
		goto p
	}
	aI = 0
q:
	O = aG - (aI + base.I64_extend_i32_s(S))
	U = 0
	m.StepsLeft = c - 1
	Fn12488(m, O, U, P, Q, f+-52, R)
	a = m.M
	c = m.StepsLeft
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	m.StepsLeft = c - 1
	aQ = Fn12487(m, O+a8, f+-48)
	a = m.M
	c = m.StepsLeft
	if U <= aQ {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 61
	aJ = -1
s:
	m.G0 = d - -64
	bf = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(e+36)))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	if bf+base.I64_extend_i32_s(h) != aJ+bg {
		L = t
		goto b
	}
	V = h >> 31
	v = h ^ V - V
	aR = base.I32_div_s(v, int32(3600))
	W = -1
	if 0 <= h {
		goto t
	}
	i = 1
u:
	w = 60
	X = base.I32_div_s(v, w)
	aS = base.I32_rem_s(X, w)
	x = i * aS
	Y = v - X*w
	if Y == 0 {
		k = x
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = aT + Y*i
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if 0 <= j {
		goto v
	}
	Z = 60
	aa = W
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + Z
	k = x + aa
c:
	y = i * aR
	if k == 0 {
		n = y
		goto d
	}
	z = l1 + 4
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	l = aU + k
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	if l < 0 {
		goto x
	}
	if uint32(l) < 60 {
		n = y
		goto d
	}
	ab = -60
	ac = 1
y:
	*(*int32)(unsafe.Add(a, uint32(z))) = l + ab
	n = y + ac
d:
	if n == 0 {
		goto e
	}
	A = l1 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aV + n
	if o < 0 {
		goto z
	}
	p = o
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	if p <= 23 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = p - 24
	at = l1 + 28
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	au = F + 1900
	if au < 0 {
		goto C
	}
	s = au
D:
	if s&3 != 0 {
		goto E
	}
	av = 100
	aw = base.I32_div_u_s(s, av)
	if aw*av != s {
		goto F
	}
	ax = aw & 3
	if ax != 0 {
		goto G
	}
	ay = 19479224
H:
	if ax != 0 {
		goto I
	}
	az = 365
J:
	G = ay
	H = az
f:
	if E == H {
		goto K
	}
	I = l1 + 12
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = l1 + 16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(G+aC))))
	if aA == aY {
		goto L
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + aD
	K = E + aD
g:
	*(*int32)(unsafe.Add(a, uint32(at))) = K
	aE = 1
M:
	aF = l1 + 24
	aZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	a0 = base.I32_rem_s(aZ+aE, int32(7))
	*(*int32)(unsafe.Add(a, uint32(aF))) = a0
e:
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = 16938064
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 0
	L = l1
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return L
i:
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aM)
	goto j
k:
	u = 0
	m.StepsLeft = c - 1
	Fn12488(m, N, u, l1+32, l1+36, u, l1+40)
	a = m.M
	c = m.StepsLeft
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	aN = Fn12487(m, N+a1, l1)
	a = m.M
	c = m.StepsLeft
	if u <= aN {
		e = l1
		goto m
	}
	goto l
n:
	aH = base.I64_extend_i32_s(aO - S)
	goto o
p:
	aI = aH
	goto q
r:
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	aJ = O
	goto s
t:
	i = W
	goto u
v:
	if uint32(j) < 60 {
		k = x
		goto c
	}
	Z = -60
	aa = 1
	goto w
x:
	ab = 60
	ac = -1
	goto y
z:
	p = o + 24
	goto A
B:
	if 0 <= o {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if B == 0 {
		goto N
	}
	ai = l1 + 12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 1 {
		goto O
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj - as
	g = B - as
a:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = g
	aE = 6
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 47244640287
	ad = l1 + 20
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = C - 1
	ae = C + 1899
	if ae < 0 {
		goto P
	}
	q = ae
Q:
	if q&3 == 0 {
		goto R
	}
S:
	g = 364
	goto a
P:
	q = -1899 - C
	goto Q
R:
	af = 365
	ag = 100
	ah = base.I32_div_u_s(q, ag)
	if q != ah*ag {
		g = af
		goto a
	}
	if ah&3 == 0 {
		g = af
		goto a
	}
	goto S
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	al = ak + 1900
	if al < 0 {
		goto T
	}
	r = al
U:
	if r&3 == 0 {
		goto V
	}
W:
	D = 19479236
h:
	ap = l1 + 16
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = 1
	ar = aW - aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	aX = int32(*(*int8)(unsafe.Add(a, uint32(ar+D))))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = aX
	g = B - aq
	goto a
T:
	r = -1900 - ak
	goto U
V:
	am = 19479224
	an = 100
	ao = base.I32_div_u_s(r, an)
	if r != ao*an {
		D = am
		goto h
	}
	if ao&3 == 0 {
		D = am
		goto h
	}
	goto W
C:
	s = -1900 - F
	goto D
E:
	G = 19479236
	H = 364
	goto f
F:
	G = 19479224
	H = 365
	goto f
G:
	ay = 19479236
	goto H
I:
	az = 364
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = F + 1
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 1
	K = 0
	goto g
L:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + J
	K = E + J
	goto g
}
func Fn10754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq, br, bs, bt, d int32
	var f, k, X, aA, x, y, z, bu, bv, bw, bx, by, bz, bA, t, bB int32
	var bC, bD, Y, Z, aB, aC, bE, bF, bG, bH, aa, aD, aE, bI, bJ, aF int32
	var bK, u, bL, bM, aG, ab, bN, bO, bP, bQ, bR, aH, bS, bT, aI, aJ int32
	var bU, bV, bW, bX, bY, bZ, b0, aK, b1, b2, aL, b3, A, B, b4, b5 int32
	var aM, C, b6, aN, b7, b8, aO, ac, b9, ca, cb, cc, cd, ce, cf, aP int32
	var cg, ch, ci, aQ, cj, g, ck, cl, aR, ad, ae, af, cm, cn, aS, co int32
	var aT, ag, D, cp, aU, ah, q, c, cq, cr, aV, cs, ai, ct, aW, l int32
	var aX, cu, aY, aZ, aj, cv, a0, a1, n, h, E, F, G, cw, ak, al int32
	var cx, cy, am, cz, cA, a2, H, a3, cB, I, a4, a5, an, cC, a6, J int32
	var K, ao, ap, a7, cD, aq, cE, cF, cG, cH, cI, r, cJ, cK, cL, cM int32
	var cN, cO, o, ar, as, at, a8, L, cP, cQ, cR, cS, cT, cU, cV, N int32
	var cW, cX, O, cY, cZ, a9, c0, c1, i, c2, c3, ba, au, av, aw, c4 int32
	var c5, bb, c6, bc, P, v, c7, c8, c9, bd, be, da, db, ax, ay, az int32
	var dc, dd, de, df, dg, dh, s, di, dj, dk, dl, dm, bf, w, dn, Q int32
	var R, S, T, U, V, W, do, dp, dq, dr, ds, dt, j, du, dv, dw int32
	var bg, dx int64
	p = 0
	bh = m.G1
	if bh == 2 {
		goto r
	}
	d = l0
	f = l1
	k = l2
	X = p
	aA = p
	x = p
	y = p
	z = p
s:
	bu = m.G1
	if bu == 2 {
		goto t
	}
	t = p
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	u = aA
w:
	bL = m.G1
	if bL|u == 0 {
		ag = u
		D = d + 16
		goto i
	}
	bM = m.G1
	aG = 0
	if base.B2i32(bM == aG)|base.B2i32(t == aG) != 0 {
		goto x
	}
	g = X
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	af = u
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(t == 1) != 0 {
		goto B
	}
	aT = g
C:
	ag = af
	D = aT
i:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	ah = D
	q = ag
	c = x
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	n = k
	h = ah
	E = q
	F = y
	G = z
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	al = E
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(t == 2) != 0 {
		goto J
	}
K:
	am = al
j:
	cz = m.G1
	if cz == 0 {
		goto L
	}
	ao = n
	ap = am
	a7 = c
M:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(t == 3) != 0 {
		goto N
	}
O:
	dm = m.G1
	if dm != 0 {
		goto P
	}
	bf = f
Q:
	w = bf
a:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 32
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bm
	f = bt
	k = bn
	X = bp
	aA = bo
	x = bq
	y = br
	z = bs
	goto s
b:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = W
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = V
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 32
	m.StepsLeft = b
	return 0
t:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	t = bA
	goto u
v:
	bg = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if bg == 0 {
		goto S
	}
	bH = m.G0
	aa = bH - 16
	m.G0 = aa
	aD = *(*int32)(unsafe.Add(a, _consts[36]))
	if aD == 0 {
		goto T
	}
	aF = aD
U:
	dx = *(*int64)(unsafe.Add(a, uint32(aF+8)))
	m.G0 = aa + 16
	if bg != dx {
		m.StepsLeft = b
		return 10
	}
k:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	u = base.B2i32(bK&64 == 0)
	goto w
S:
	bC = *(*int32)(unsafe.Add(a, _consts[36]))
	if bC != 0 {
		goto k
	}
	bD = m.G0
	Y = 16
	Z = bD - Y
	m.G0 = Z
	m.StepsLeft = b - 1
	aB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(aC+Y)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+32)))
	m.G0 = Z + Y
	if bG == bE {
		goto k
	}
	m.StepsLeft = b
	return 10
T:
	m.StepsLeft = b - 1
	aE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aE
	bI = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aF = bJ
	goto U
x:
	ab = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	aI = ab
	aJ = ab
W:
	bU = m.G1
	if bU == 2 {
		goto X
	}
	aK = ab
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	A = aI
	B = aJ
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	C = A
ac:
	b6 = m.G1
	aN = 0
	if base.B2i32(b6 == aN)|base.B2i32(aK == aN) != 0 {
		goto ad
	}
	aO = C
ae:
	ac = aO
l:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cj = m.G1
	if cj == 1 {
		Q = k
		R = X
		S = u
		T = x
		U = y
		V = z
		W = 0
		goto b
	}
	g = aQ
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bS
	aJ = bT
	goto W
ag:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = B
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	aQ = 0
	goto m
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aK = b0
	goto Y
Z:
	b2 = m.G0
	aL = b2 - 16
	m.G0 = aL
	b3 = *(*int32)(unsafe.Add(a, _consts[28]))
	A = b3
	B = aL
	goto aa
ab:
	if A == 0 {
		goto ah
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b5 == 0 {
		ac = A
		goto l
	}
	m.StepsLeft = b - 1
	aM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aM
	C = aM
	goto ac
ah:
	ac = 20100960
	goto l
ad:
	m.StepsLeft = b - 1
	b7 = Fn11085(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	aO = b7
	goto ae
af:
	m.G0 = B + 16
	aQ = ac
	goto m
z:
	cl = base.B2i32(g == 0)
	if g == 0 {
		ae = cl
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if aR != 0 {
		ae = aR
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if ad != 0 {
		ae = ad
		goto c
	}
	ag = ad
	D = d + 16
	goto i
c:
	af = ae
	goto A
B:
	m.StepsLeft = b - 1
	cn = Fn10757(m, d, g)
	a = m.M
	b = m.StepsLeft
	aS = 1
	co = m.G1
	if co == aS {
		Q = k
		R = g
		S = af
		T = x
		U = y
		V = z
		W = aS
		goto b
	}
	aT = cn
	goto C
D:
	aU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ah = base.B2i32(aU == 0)
	q = 10
	c = aU
	goto E
F:
	if ah != 0 {
		w = q
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = c & 3
	if aV != 0 {
		goto ai
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(ai&31 == 26)&base.B2i32(ai&127002 != 53274) == 0 {
		goto aj
	}
	if ai&131072 != 0 {
		goto ak
	}
	aW = 1610612736
al:
	l = aW
n:
	if cr != l&-1945632769 {
		w = q
		goto a
	}
	aX = int32(uint32(l)>>19) & 127
	cu = *(*int32)(unsafe.Add(a, _consts[106]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cu+l&524287*20+17))))
	if uint32(aY) < uint32(aX) {
		goto am
	}
	aZ = aY
an:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(aZ) <= uint32(aj) {
		w = q
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = 524287
	a1 = cv&a0 | l&2146959360
	if a1 == a0 {
		w = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+aj<<2+12))) = f
	n = a1
	h = l
	E = base.B2i32(f == 0)
	F = aj
	G = aV
	goto G
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = cs
	goto n
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = ct
	goto n
ak:
	aW = 1879048193
	goto al
am:
	aZ = aX
	goto an
H:
	if E != 0 {
		am = E
		goto j
	}
	ak = f & 3
	if ak != 0 {
		am = ak
		goto j
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn5546(m, c, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Q = n
		R = h
		S = al
		T = c
		U = F
		V = G
		W = 2
		goto b
	}
	goto K
L:
	cA = base.B2i32(n == h)
	if n == h {
		J = cA
		K = c
		goto d
	}
	a2 = n & 470286335
	if d&3 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&31 != 26 {
		goto e
	}
	if H&127002 == 53274 {
		goto e
	}
	if h&268435456 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H & -131078
o:
	if G != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&31 != 26 {
		goto f
	}
	if I&127002 == 53274 {
		goto f
	}
	if h&268435456 != 0 {
		goto ap
	}
	a5 = I & -131078
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	J = a5
	K = c
d:
	ao = base.B2i32(n != h)
	ap = J
	a7 = K
	goto M
e:
	a3 = d + 8
	cB = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cB&1677197312 | a2
	goto o
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = H | 131072
	goto o
f:
	an = c + 8
	cC = *(*int32)(unsafe.Add(a, uint32(an)))
	a6 = cC&1677197312 | a2
	*(*int32)(unsafe.Add(a, uint32(an))) = a6
	J = a6
	K = an
	goto d
ap:
	a4 = I | 131072
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	J = a4
	K = c
	goto d
N:
	aq = 0
	cE = m.G1
	if cE == 2 {
		goto aq
	}
	o = d
	ar = F
	as = f
	at = ao
	a8 = aq
	L = aq
ar:
	cP = m.G1
	if cP == 2 {
		goto as
	}
	N = aq
at:
	cW = m.G1
	if cW == 0 {
		goto au
	}
	O = a8
av:
	cY = m.G1
	if cY|O == 0 {
		P = L
		v = o + 16
		goto p
	}
	cZ = m.G1
	a9 = 0
	if base.B2i32(cZ == a9)|base.B2i32(N == a9) != 0 {
		goto aw
	}
	i = O
ax:
	c2 = m.G1
	if c2 == 0 {
		goto ay
	}
	aw = L
az:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(N == 1) != 0 {
		goto aA
	}
	bc = i
aB:
	P = aw
	v = bc
p:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto aC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bd = base.B2i32(c9 == 0)
aD:
	if bd != 0 {
		goto aE
	}
	be = 1
aF:
	if be != 0 {
		goto aG
	}
q:
	dl = m.G1
	if dl == 1 {
		Q = ao
		R = h
		S = ap
		T = a7
		U = F
		V = G
		W = 3
		goto b
	}
	goto O
aq:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 24
	cI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = cJ
	ar = cO
	as = cK
	at = cL
	a8 = cM
	L = cN
	goto ar
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = az
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ay
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	goto q
as:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	N = cV
	goto at
au:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	O = base.B2i32(cX&64 == 0)
	goto av
aw:
	m.StepsLeft = b - 1
	c0 = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ax = O
		ay = L
		az = 0
		goto g
	}
	i = c0
	goto ax
ay:
	c3 = base.B2i32(i == 0)
	if i == 0 {
		av = c3
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if ba != 0 {
		av = ba
		goto h
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if au != 0 {
		av = au
		goto h
	}
	P = au
	v = o + 16
	goto p
h:
	aw = av
	goto az
aA:
	m.StepsLeft = b - 1
	c5 = Fn10564(m, o, i)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c6 = m.G1
	if c6 == bb {
		ax = i
		ay = aw
		az = bb
		goto g
	}
	bc = c5
	goto aB
aC:
	bd = P
	goto aD
aE:
	be = c7
	goto aF
aG:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
aI:
	goto q
aH:
	m.StepsLeft = b - 1
	Fn10565(m, o, v, 0, ar, as, at)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		ax = v
		ay = P
		az = 2
		goto g
	}
	goto aI
P:
	bf = ap
	goto Q
R:
	m.StepsLeft = b
	return w
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, c, d, I, J, i, K, aG, aH, aI, aJ, aK, ad, bH int32
	var bI, bJ, bK, bL, bM, bN, k, bO, bP, ae, af, aL, aM, B, bQ, ag int32
	var ah, C, L, g, ai, bR, aN, aO, bS, bT, j, bU, N, bV, aP, D int32
	var O, aQ, aj, P, bW, bX, aR, bY, h, bZ, Q, b0, ak, b1, R, al int32
	var b2, aS, am, b3, b4, b5, b6, b7, S, b8, b9, ca, cb, T, x, aT int32
	var aU, cc, cd, ce, cf, cg, ch, ci, an, cj, ck, U, cl, V, W, cm int32
	var aV, cn, co, o, cp, cq, cr, cs, ao, ap, ct, cu, aW, cv, aX, aq int32
	var cw, aY, aZ, a0, a1, cx, cy, cz, cA, cB, cC, X, cD, cE, cF, a2 int32
	var cG, E, cH, F, cI, a3, l, cJ, cK, cL, y, cM, cN, a4, z, G int32
	var cO, cP, a5, a6, ar, as, a7, a8, a9, H, ba, at, cQ, cR, cS, bb int32
	var au, av, Y, aw, ax, cT, Z, aa, ay, az, aA, cU, cV, cW, bc, bd int32
	var be, bf, bg, cX, aB, cY, bh, bi, bj, cZ, aC, c0, c1, c2, c3, c4 int32
	var bk, c5, c6, p, A, c7, c8, c9, da, db, dc, dd, ab, de, df, bl int32
	var dg, ac, dh, bm, di, dj, aD, dk, bn, dl, dm, bo, dn, do, dp, dq int32
	var dr, ds, dt, du, aE, aF, dv, dw, dx, dy, dz, dA, bp, dB, dC, dD int32
	var dE, dF, q, r, s, t, u, v, w, dG, dH, dI, dJ, dK, dL, f int32
	var dM, dN, dO int32
	n = 0
	bq = m.G1
	if bq == 2 {
		goto l
	}
	c = l0
	d = l1
	I = l2
	J = l3
	i = l4
	K = l5
	aG = n
	aH = n
	aI = n
	aJ = n
	aK = n
	ad = n
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	k = n
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	ah = aG
	C = aH
	L = aI
	g = aJ
	ai = aK
q:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(k == aN) != 0 {
		goto r
	}
	j = ad
s:
	bU = m.G1
	if bU != 0 {
		goto t
	}
	N = base.B2i32(j == 0)
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aj = N
	P = C
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	h = P
y:
	bZ = m.G1
	if bZ != 0 {
		goto z
	}
	Q = base.B2i32(h == 0)
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	al = Q
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	E = al
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	a3 = E
G:
	l = a3
b:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	y = c
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	z = y
	G = l
f:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	at = i
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	bb = at
N:
	au = z
	av = d
	Y = bb
	aw = G
	ax = h
g:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	Z = au
	aa = av
	ay = Y
	az = aw
	aA = ax
P:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	cW = m.G1
	if cW == 0 {
		goto S
	}
	bc = Z
	bd = aa
	be = ay
	bf = az
	bg = aA
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	bi = bc
	bj = bd
V:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 6) != 0 {
		goto W
	}
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bv
	d = bG
	I = bw
	J = bx
	i = by
	K = bz
	aG = bA
	aH = bB
	aI = bC
	aJ = bD
	aK = bE
	ad = bF
	goto m
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 48
	m.StepsLeft = b
	return 0
n:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	k = bN
	goto o
p:
	bP = m.G0
	ae = bP - 16
	m.G0 = ae
	af = 0
	aL = base.B2i32(c == af) | base.B2i32(c&3 != af)
	if aL == af {
		goto Z
	}
	switch c {
	case 0:
		B = 20116836
		goto c
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	aM = 20118364
ad:
	B = aM
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ag
	ah = ag
	C = aL
	L = bQ
	g = ag
	ai = ae
	goto q
Z:
	B = c + 4
	goto c
ab:
	B = 20116832
	goto c
aa:
	B = 20116828
	goto c
ac:
	aM = 20116764
	goto ad
r:
	aO = 1
	m.StepsLeft = b - 1
	bS = Fn10918(m, g, L, c, d, aO)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aO {
		q = c
		r = d
		s = i
		t = ah
		u = C
		v = ad
		w = 0
		goto a
	}
	j = bS
	goto s
t:
	N = ah
	goto u
v:
	if N != 0 {
		au = c
		av = d
		Y = i
		aw = N
		ax = C
		goto g
	}
	if C == 0 {
		goto ae
	}
	switch c {
	case 0:
		D = 20116836
		goto d
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if c&1 != 0 {
		goto ah
	}
	aP = 20118364
ai:
	D = aP
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = base.B2i32(O == 0)
	if O == 0 {
		Z = c
		aa = d
		ay = i
		az = aQ
		aA = O
		goto P
	}
	aj = aQ
	P = O
	goto w
ae:
	D = c + 4
	goto d
ag:
	D = 20116832
	goto d
af:
	D = 20116828
	goto d
ah:
	aP = 20116764
	goto ai
x:
	m.StepsLeft = b - 1
	bX = Fn10763(m, P, d, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bY = m.G1
	if bY == aR {
		q = c
		r = d
		s = i
		t = aj
		u = P
		v = j
		w = aR
		goto a
	}
	h = bX
	goto y
z:
	Q = aj
	goto A
B:
	if Q != 0 {
		l = Q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ak == 0 {
		l = ak
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	R = b1&15 - 7
	switch R {
	case 0:
		l = R
		goto b
	default:
		z = c
		G = R
		goto f
	case 4:
	}
	al = R
	goto C
D:
	aS = 2
	am = 0
	b3 = m.G1
	if b3 == aS {
		goto aj
	}
	T = aS
	x = h
	aT = am
	aU = am
ak:
	cc = m.G1
	if cc == 2 {
		goto al
	}
	an = am
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	V = aT
	W = aU
ao:
	cm = m.G1
	aV = 0
	if base.B2i32(cm == aV)|base.B2i32(an == aV) != 0 {
		goto ap
	}
	o = T
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	ao = x
	ap = W
as:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(an == 1) != 0 {
		goto at
	}
	aX = o
au:
	aq = aX
h:
	cw = m.G1
	if cw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		q = c
		r = d
		s = i
		t = al
		u = h
		v = j
		w = 2
		goto a
	}
	E = a2
	goto E
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = b8
	x = cb
	aT = b9
	aU = ca
	goto ak
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a1
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	a2 = 0
	goto i
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	an = ci
	goto am
an:
	ck = m.G0
	U = ck - 16
	m.G0 = U
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cl
	V = U
	W = U + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	cn = Fn10896(m, T, x, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = T
		aZ = x
		a0 = W
		a1 = 0
		goto j
	}
	o = cn
	goto aq
ar:
	if o == 0 {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cq != 0 {
		aq = o
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ao = cs
	ap = cr
	goto as
aw:
	aq = 0
	goto h
at:
	m.StepsLeft = b - 1
	cu = Fn10776(m, o, ao, ap)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cv = m.G1
	if cv == aW {
		aY = o
		aZ = ao
		a0 = ap
		a1 = aW
		goto j
	}
	aX = cu
	goto au
av:
	m.G0 = V + 16
	a2 = aq
	goto i
F:
	if E == 0 {
		l = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if F == 0 {
		l = F
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cI&15 != 7 {
		z = c
		G = F
		goto f
	}
	a3 = F
	goto G
H:
	m.StepsLeft = b - 1
	cK = Fn10950(m, g, L, c, d, I, J, j, i, K)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = c
		r = d
		s = i
		t = l
		u = h
		v = j
		w = 3
		goto a
	}
	y = cK
	goto I
J:
	cN = base.B2i32(y == 10)
	if y == 10 {
		goto ax
	}
	a4 = y
ay:
	au = y
	av = cN
	Y = a4
	aw = l
	ax = h
	goto g
ax:
	a4 = i
	goto ay
K:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	a5 = cP & 2
	if a5 == 0 {
		goto az
	}
	ba = a5
aA:
	at = ba
	goto L
az:
	a6 = g + 104
	m.StepsLeft = b - 1
	Fn10088(m, a6)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(a6)))
	as = *(*int32)(unsafe.Add(a, uint32(g+100)))
	if uint32(ar) < uint32(as) {
		goto aB
	}
	a7 = (ar-as)>>2 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+108)))
	a9 = int32(uint32(a8) >> 2)
	if a9 == 0 {
		goto aD
	}
	if uint32(a8) < 8196 {
		goto aE
	}
	H = base.B2i32(uint32(a9-2048) < uint32(a7))
k:
	if H != 0 {
		bc = z
		bd = d
		be = H
		bf = G
		bg = h
		goto T
	}
	ba = H
	goto aA
aB:
	a7 = (as - ar) >> 2
	goto aC
aD:
	H = 0
	goto k
aE:
	H = 1
	goto k
M:
	m.StepsLeft = b - 1
	cR = Fn10796(m, g, z, d, I, J, h, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		q = z
		r = d
		s = at
		t = G
		u = h
		v = j
		w = 4
		goto a
	}
	bb = cR
	goto N
O:
	m.G0 = ai + 16
	m.StepsLeft = b
	return Y
Q:
	m.StepsLeft = b - 1
	Fn10951(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = Z
		r = aa
		s = ay
		t = az
		u = aA
		v = j
		w = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aB = g + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bh = cY | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bh)
	bi = aB
	bj = bh
	goto V
W:
	aC = 0
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	p = g
	A = aC
aG:
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	ab = aC
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	bl = aC
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	ac = A
aM:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(ab == bm) != 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	aD = ac
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto aR
	}
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	bo = aD
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ab == 2) != 0 {
		goto aX
	}
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
a0:
	dE = m.G1
	if dE == 1 {
		q = bi
		r = bj
		s = be
		t = bf
		u = bg
		v = j
		w = 6
		goto a
	}
	goto X
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	p = c5
	A = c6
	goto aG
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aF
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = p
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto a0
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ab = dd
	goto aI
aJ:
	m.StepsLeft = b - 1
	df = Fn5525(m)
	a = m.M
	b = m.StepsLeft
	bl = df
	goto aK
aL:
	if bl != 0 {
		aD = A
		goto aQ
	}
	if 2 <= uint32(A) {
		bo = A
		goto aU
	}
	ac = A ^ 1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10730(m, p, ac)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aE = ac
		aF = 0
		goto e
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn5009(m, 16940099, 0)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dl = m.G1
	if dl == bn {
		aE = aD
		aF = bn
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(p+84))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(p+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+216)))
	*(*int32)(unsafe.Add(a, uint32(p+76))) = dr
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10731(m, p, 6)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aE = bo
		aF = 2
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, b6, b7, b8, b9, ca, r, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var d, C, E, F, L, aQ, aR, aS, aT, ck, cl, cm, cn, co, cp, cq int32
	var f, cr, cs, aU, aV, ct, cu, aW, af, aX, N, G, g, cv, O, P int32
	var cw, aY, cx, ag, Q, cy, aZ, cz, a0, cA, ah, cB, a1, y, H, cC int32
	var a2, cD, cE, R, cF, a3, cG, cH, s, D, ai, I, e, cI, S, cJ int32
	var a4, cK, cL, cM, cN, cO, cP, cQ, T, cR, cS, cT, cU, cV, cW, cX int32
	var cY, a5, a6, cZ, c0, a7, c1, c2, c3, c4, c5, c6, a8, c7, c8, c9 int32
	var da, db, a9, dc, aj, dd, ba, U, de, df, dg, J, K, dh, bb, di int32
	var dj, dk, dl, dm, dn, do, dp, V, dq, dr, ds, dt, du, dv, dw, dx int32
	var bc, bd, dy, dz, be, dA, dB, dC, dD, dE, dF, bf, dG, dH, dI, dJ int32
	var dK, bg, bh, dL, bi, ak, dM, dN, dO, dP, dQ, dR, dS, dT, bj, dU int32
	var al, am, bk, bl, an, bm, bn, ao, bo, ap, aq, dV, dW, ar, dX, bp int32
	var z, W, bq, as, dY, at, br, dZ, bs, bt, d0, u, d1, bu, bv, d2 int32
	var d3, d4, d5, d6, d7, d8, bw, d9, bx, au, c, v, ea, X, eb, ec int32
	var ed, j, ee, A, by, ef, eg, Y, av, eh, ei, ej, aw, ek, h, i int32
	var el, bz, em, en, eo, ep, eq, er, es, et, bA, eu, ax, ay, bB, bC int32
	var az, bD, bE, aA, bF, aB, aC, ev, ew, aD, ex, bG, w, Z, bH, aE int32
	var ey, aF, bI, ez, bJ, bK, eA, x, eB, bL, bM, eC, eD, eE, eF, eG int32
	var eH, eI, bN, eJ, aa, eK, bO, aG, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ab, eT, eU, eV, eW, eX, eY, eZ, e0, bP, bQ, e1, e2, bR, e3, e4 int32
	var e5, e6, e7, e8, bS, e9, fa, fb, fc, fd, bT, fe, ac, ff, ad, fg int32
	var bU, fh, aH, aI, fi, aJ, aK, aL, aM, aN, fj, bV, fk, fl, fm, fn int32
	var fo, bW, fp, fq, aO, ae, fr, fs, ft, fu, fv, fw, fx, bX, fy, fz int32
	var bY, fA, bZ, fB, fC, fD, fE, fF, fG, fH, fI, b0, fJ, fK, fL, fM int32
	var fN, b1, b2, b3, b4, b5, fO, fP, aP, fQ, fR, fS, k, l, n, o int32
	var p, q, fT, fU, fV, fW, fX, fY, t, fZ, f0, f1 int32
	B = 0
	b6 = m.G1
	if b6 == 2 {
		goto s
	}
	d = l0
	C = l1
	E = l2
	F = l3
	L = l4
	aQ = B
	aR = B
	aS = B
	aT = B
t:
	ck = m.G1
	if ck == 2 {
		goto u
	}
	f = B
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	af = aQ
	aX = B
	N = aR
	G = aS
	g = aT
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	I = af
	e = N
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	S = G
B:
	cJ = m.G1
	a4 = 0
	if base.B2i32(cJ == a4)|base.B2i32(f == a4) != 0 {
		goto C
	}
	aj = I
D:
	dd = m.G1
	if dd == 0 {
		au = C
		c = aj
		v = S
		goto E
	}
	ba = aj
	U = S
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	J = C
	K = ba
H:
	dh = m.G1
	if J != 0 {
		goto I
	}
	bb = 1
J:
	if bb != 0 {
		goto K
	}
	ak = K
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	bx = U
N:
	au = J
	c = ak
	v = bx
E:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	X = au
P:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	ed = m.G1
	if ed != 0 {
		goto S
	}
	j = base.B2i32(E != 3281)
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	Y = j
	av = v
V:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	aw = av
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
Z:
	h = Y
	i = aw
c:
	el = m.G1
	if L != 0 {
		goto aa
	}
	bz = 1
ab:
	if bz == 0 {
		aH = d
		aI = c
		goto j
	}
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	aa = d
ad:
	eK = m.G1
	if eK == 0 {
		goto ae
	}
	aG = aa
af:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ac = c
ah:
	ff = m.G1
	if ff == 0 {
		goto ai
	}
	ad = aG
aj:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	aH = ad
	aI = ac
j:
	fi = m.G1
	if fi == 0 {
		goto am
	}
	aJ = aH
	aK = h
	aL = aI
	aM = e
	aN = i
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	fN = m.G1
	if fN == 0 {
		goto aq
	}
	b1 = aJ
	b2 = aK
	b3 = aL
	b4 = aM
	b5 = aN
ar:
	fO = m.G1
	if fO == 0 {
		goto as
	}
	aP = b1
at:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
s:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	d = cb
	C = cc
	E = cd
	F = ce
	L = cf
	aQ = cg
	aR = cj
	aS = ci
	aT = ch
	goto t
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = q
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 36
	m.StepsLeft = b
	return
u:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	f = cq
	goto v
w:
	cs = m.G0
	aU = cs - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = ct + cu<<2
	af = aV
	aX = base.B2i32(uint32(aW) <= uint32(aV))
	N = 0
	G = aW
	g = aU
	goto x
y:
	if aX != 0 {
		ai = N
		goto k
	}
	O = af
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cw&128 == 0 {
		goto ay
	}
	aY = O + 28
	if uint32(aY) < uint32(G) {
		O = aY
		goto ax
	}
	ai = N
k:
	I = base.B2i32(L == 0)
	e = ai
	goto z
ay:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx&2 == 0 {
		goto az
	}
	a1 = P
aA:
	y = 0
	H = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	if H == y {
		s = y
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	switch int32(uint32(cC)>>12)&31 - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		s = y
	case 5:
		goto aD
	}
b:
	D = s
f:
	if D == 0 {
		aJ = d
		aK = C
		aL = O
		aM = D
		aN = G
		goto an
	}
	ai = D
	goto k
az:
	ag = P
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ag-8)))
	if Q == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch int32(uint32(cy)>>12)&31 - 1 {
	case 0:
		s = Q
		goto b
	default:
	case 5:
		goto aF
	}
g:
	cA = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	ah = cA & -4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cB&2 == 0 {
		ag = ah
		goto aE
	}
	a1 = ah
	goto aA
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cz&15 != 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if a0 != 0 {
		s = a0
		goto b
	}
	goto g
aC:
	R = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if R == 0 {
		s = y
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	switch int32(uint32(cF)>>12)&31 - 1 {
	case 0:
		goto aG
	default:
		s = y
		goto b
	case 5:
		goto aH
	}
aB:
	D = H
	goto f
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(H+8)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cD&15 != 0 {
		s = y
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	D = cE
	goto f
aG:
	s = R
	goto b
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cG&15 != 0 {
		s = y
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	D = cH
	goto f
A:
	if I != 0 {
		ba = I
		U = G
		goto F
	}
	S = 1
	goto B
C:
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	T = C
aJ:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto aK
	}
	a5 = 0
aL:
	if base.B2i32(cR == 0)|base.B2i32(a5 == 0) != 0 {
		goto aM
	}
	a7 = T
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dc = m.G1
	if dc == 1 {
		k = d
		l = C
		n = I
		o = e
		p = S
		q = 0
		goto a
	}
	aj = a9
	goto D
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	T = cQ
	goto aJ
aP:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a8
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = T
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a8
	a9 = 0
	goto l
aK:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a5 = cY
	goto aL
aM:
	a6 = 1
	m.StepsLeft = b - 1
	cZ = Fn4345(m, T, a6, 10)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a6 {
		goto aP
	}
	a7 = cZ
	goto aN
aO:
	a9 = a7
	goto l
G:
	df = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	J = base.B2i32(dg&32 == 0)
	K = df
	goto H
I:
	bb = dh
	goto J
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 1) != 0 {
		goto aQ
	}
	bi = K
aR:
	ak = bi
	goto L
aQ:
	dj = m.G1
	if dj == 2 {
		goto aS
	}
	V = K
aT:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aU
	}
	bc = 0
aV:
	if base.B2i32(dq == 0)|base.B2i32(bc == 0) != 0 {
		goto aW
	}
	be = V
aX:
	dA = m.G1
	if dA == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = 1
	dL = m.G1
	if dL == bh {
		k = d
		l = J
		n = K
		o = e
		p = U
		q = bh
		goto a
	}
	bi = bg
	goto aR
aS:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	V = dp
	goto aT
aZ:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + bf
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = V
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bf
	bg = 0
	goto m
aU:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aV
aW:
	bd = 1
	m.StepsLeft = b - 1
	dy = Fn4345(m, V, bd, 10)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bd {
		goto aZ
	}
	be = dy
	goto aX
aY:
	bg = be
	goto m
M:
	dN = m.G1
	if dN == 2 {
		goto a0
	}
	bj = 0
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
a3:
	d1 = m.G1
	bu = 0
	if base.B2i32(d1 == bu)|base.B2i32(bj == bu) != 0 {
		goto a4
	}
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d9 = m.G1
	if d9 == 1 {
		k = d
		l = J
		n = ak
		o = e
		p = U
		q = 2
		goto a
	}
	bx = bw
	goto N
a7:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bv
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	bw = 0
	goto n
a0:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bj = dT
	goto a1
a2:
	al = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = bk & 128
	if bl != 0 {
		goto a8
	}
	ao = am
	bo = bk
a9:
	if bo&2 == 0 {
		goto ba
	}
	bp = ao
bb:
	z = 1
	W = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	if W == 0 {
		u = z
		goto d
	}
	if W&3 != 0 {
		u = z
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if bq&31 != 26 {
		u = z
		goto d
	}
	switch int32(uint32(bq)>>12)&31 - 1 {
	case 0:
		goto h
	case 1:
		goto bc
	default:
		u = z
	}
d:
	bw = u
	goto n
a8:
	an = al + 44
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn&128 != 0 {
		an = an + 28
		goto bd
	}
	ao = bm
	bo = bn
	goto a9
h:
	if bl != 0 {
		goto be
	}
	bs = am
bf:
	m.StepsLeft = b - 1
	bt = Fn10746(m, bs)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto a3
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt+16))))
	u = d0 & 7
	goto d
ba:
	ap = ao
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap-8)))
	if aq == 0 {
		goto o
	}
	if aq&3 != 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dV&127007 == 4122 {
		goto h
	}
o:
	dW = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	ar = dW & -4
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dX&2 == 0 {
		ap = ar
		goto bg
	}
	bp = ar
	goto bb
bc:
	as = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if as == 0 {
		u = z
		goto d
	}
	if as&3 != 0 {
		u = z
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(as)))
	if dY&127007 != 4122 {
		u = z
		goto d
	}
	goto h
be:
	at = al + 44
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dZ&128 != 0 {
		at = at + 28
		goto bh
	}
	bs = br
	goto bf
a4:
	bv = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16883574, bv)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto a7
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if c == 2 {
		b1 = d
		b2 = au
		b3 = c
		b4 = e
		b5 = v
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	X = g + 4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn10853(m, c, E, 0, X, v)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		k = d
		l = X
		n = c
		o = e
		p = v
		q = 3
		goto a
	}
	goto R
S:
	j = X
	goto T
U:
	if j != 0 {
		h = j
		i = v
		goto c
	}
	if c == 0 {
		h = j
		i = v
		goto c
	}
	if c&3 != 0 {
		h = j
		i = v
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 != 2 {
		h = j
		i = A
		goto c
	}
	by = 8194
	if A&by == by {
		h = j
		i = A
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if ef&16 != 0 {
		h = j
		i = A
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if eg != 2050 {
		h = j
		i = A
		goto c
	}
	Y = c + 90
	av = A
	goto V
W:
	m.StepsLeft = b - 1
	ei = Fn7073(m, c, F)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		k = d
		l = Y
		n = c
		o = e
		p = av
		q = 4
		goto a
	}
	aw = ei
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aw)
	goto Z
aa:
	bz = el
	goto ab
ac:
	en = m.G1
	if en == 2 {
		goto bi
	}
	bA = 0
bj:
	eu = m.G1
	if eu == 0 {
		goto bk
	}
bl:
	eB = m.G1
	bL = 0
	if base.B2i32(eB == bL)|base.B2i32(bA == bL) != 0 {
		goto bm
	}
bn:
	eD = m.G1
	if eD == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eJ = m.G1
	if eJ == 1 {
		k = d
		l = h
		n = c
		o = e
		p = i
		q = 5
		goto a
	}
	aa = bN
	goto ad
bp:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bM
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	bN = 0
	goto p
bi:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bA = et
	goto bj
bk:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(ay)))
	bC = bB & 128
	if bC != 0 {
		goto bq
	}
	aA = ay
	bF = bB
br:
	if bF&2 == 0 {
		goto bs
	}
	bG = aA
bt:
	w = 0
	Z = *(*int32)(unsafe.Add(a, uint32(bG-8)))
	if Z == w {
		x = w
		goto e
	}
	if Z&3 != 0 {
		x = w
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bH&31 != 26 {
		x = w
		goto e
	}
	switch int32(uint32(bH)>>12)&31 - 1 {
	case 0:
		goto i
	case 1:
		goto bu
	default:
		x = w
	}
e:
	bN = x
	goto p
bq:
	az = ax + 44
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(az)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE&128 != 0 {
		az = az + 28
		goto bv
	}
	aA = bD
	bF = bE
	goto br
i:
	if bC != 0 {
		goto bw
	}
	bJ = ay
bx:
	m.StepsLeft = b - 1
	bK = Fn10746(m, bJ)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto bl
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	x = int32(uint32(eA)>>3) & 1
	goto e
bs:
	aB = aA
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB-8)))
	if aC == 0 {
		goto q
	}
	if aC&3 != 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ev&127007 == 4122 {
		goto i
	}
q:
	ew = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	aD = ew & -4
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ex&2 == 0 {
		aB = aD
		goto by
	}
	bG = aD
	goto bt
bu:
	aE = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aE == 0 {
		x = w
		goto e
	}
	if aE&3 != 0 {
		x = w
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ey&127007 != 4122 {
		x = w
		goto e
	}
	goto i
bw:
	aF = ax + 44
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ez&128 != 0 {
		aF = aF + 28
		goto bz
	}
	bJ = bI
	goto bx
bm:
	bM = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16883574, bM)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bp
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bO = base.B2i32(aa == 0)
	if aa == 0 {
		aH = bO
		aI = c
		goto j
	}
	aG = bO
	goto af
ag:
	eM = m.G1
	if eM == 2 {
		goto bA
	}
	ab = c
bB:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto bC
	}
	bP = 0
bD:
	if base.B2i32(eT == 0)|base.B2i32(bP == 0) != 0 {
		goto bE
	}
	bR = ab
bF:
	e3 = m.G1
	if e3 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fe = m.G1
	if fe == 1 {
		k = aG
		l = h
		n = c
		o = e
		p = i
		q = 6
		goto a
	}
	ac = bT
	goto ah
bA:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ab = eS
	goto bB
bH:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bS
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = ab
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bS
	bT = 0
	goto r
bC:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bP = e0
	goto bD
bE:
	bQ = 1
	m.StepsLeft = b - 1
	e1 = Fn4345(m, ab, bQ, 10)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == bQ {
		goto bH
	}
	bR = e1
	goto bF
bG:
	bT = bR
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	ad = g + 4
	goto aj
ak:
	bU = 1
	m.StepsLeft = b - 1
	Fn10853(m, ac, E, 0, ad, bU)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == bU {
		k = ad
		l = h
		n = ac
		o = e
		p = i
		q = 7
		goto a
	}
	goto al
am:
	m.G0 = g + 16
	m.StepsLeft = b
	return
ao:
	bV = 0
	fk = m.G1
	if fk == 2 {
		goto bI
	}
	aO = 16883574
	ae = bV
bJ:
	fr = m.G1
	if fr == 2 {
		goto bK
	}
	bX = bV
bL:
	fy = m.G1
	if fy == 0 {
		goto bM
	}
bN:
	fA = m.G1
	bZ = 0
	if base.B2i32(fA == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bO
	}
bP:
	fC = m.G1
	if fC == 0 {
		goto bQ
	}
bR:
	fM = m.G1
	if fM == 1 {
		k = aJ
		l = aK
		n = aL
		o = aM
		p = aN
		q = 8
		goto a
	}
	goto ap
bI:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bW)))
	fq = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aO = fp
	ae = fq
	goto bJ
bS:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ae
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto bR
bK:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bX = fx
	goto bL
bM:
	fz = m.G0
	bY = fz - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = ae
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5007(m, aO, ae)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fP = *(*int32)(unsafe.Add(a, _consts[100]))
	aP = fP
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, aP, 16893245, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		k = aP
		l = b2
		n = b3
		o = b4
		p = b5
		q = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cP, cQ, cR, cS, cT, j, cU, cV, cW, cX, cY, cZ, c0, c1, c int32
	var e, B, C, g, by, bz, aH, c2, c3, c4, c5, c6, c7, c8, h, c9 int32
	var da, U, db, dc, V, d, dd, de, df, bA, W, aI, dg, bB, aJ, dh int32
	var di, dj, dk, dl, dm, dn, f, do, dp, dq, dr, ds, dt, du, X, dv int32
	var aK, dw, bC, bD, bE, dx, dy, bF, Y, dz, bG, dA, dB, Z, dC, bH int32
	var dD, dE, aa, dF, bI, dG, dH, aL, aM, dI, dJ, dK, dL, dM, bJ, dN int32
	var dO, dP, dQ, dR, dS, bK, aN, dT, dU, ab, dV, ac, dW, G, dX, dY int32
	var dZ, d0, d1, ad, d2, d3, d4, d5, ae, bL, bM, bN, d6, d7, d8, d9 int32
	var ea, eb, ec, bO, ed, ee, aO, bP, bQ, bR, bS, bT, ef, af, eg, bU int32
	var ag, bV, ah, eh, bW, ei, bX, bY, bZ, b0, b1, ej, aP, aQ, ek, b2 int32
	var aR, el, em, en, eo, ep, eq, er, es, ai, et, eu, ev, b3, ew, b4 int32
	var ex, b5, ey, aj, ak, z, ez, b6, eA, eB, i, eC, eD, b7, k, eE int32
	var b8, eF, eG, aS, eH, b9, eI, ca, al, am, eJ, an, eK, ao, eL, eM int32
	var eN, eO, eP, H, eQ, eR, eS, eT, eU, I, D, cb, cc, aT, eV, eW int32
	var eX, eY, eZ, e0, e1, ap, e2, e3, cd, e4, e5, aU, l, e6, aq, e7 int32
	var ce, e8, e9, ar, fa, fb, as, fc, fd, cf, fe, aV, ff, fg, fh, aW int32
	var aX, aY, fi, cg, fj, fk, fl, aZ, a0, a1, a2, a3, fm, fn, fo, fp int32
	var fq, fr, J, fs, ft, fu, fv, ch, fw, ci, at, au, fx, fy, av, fz int32
	var fA, fB, fC, fD, K, fE, fF, fG, fH, fI, L, E, cj, ck, a4, fJ int32
	var fK, fL, fM, fN, fO, fP, aw, fQ, fR, cl, fS, fT, a5, n, fU, ax int32
	var fV, cm, fW, fX, ay, fY, fZ, az, f0, f1, cn, f2, a6, f3, f4, f5 int32
	var a7, a8, a9, f6, co, f7, f8, f9, ba, bb, bc, bd, be, ga, gb, gc int32
	var gd, ge, gf, N, gg, gh, gi, gj, gk, cp, bf, aA, gl, cq, cr, cs int32
	var o, A, p, ct, gm, O, gn, gp, cu, gq, aB, aC, gr, bg, gs, gt int32
	var gu, gv, gw, bh, gx, gy, gz, aD, cv, cw, gA, gB, gC, gD, gE, gF int32
	var gG, bi, gH, gI, cx, cy, gJ, aE, F, gK, cz, gL, gM, bj, gN, gO int32
	var gP, gQ, cA, gR, gS, cB, cC, gT, gU, gV, gW, gX, gY, bk, gZ, g0 int32
	var g1, g2, g3, g4, aF, P, Q, R, g5, g6, g7, bl, g8, aG, g9, cD int32
	var ha, bm, hb, hc, hd, he, hf, bn, hg, hh, hi, S, cE, cF, hj, hk int32
	var hl, hm, hn, ho, hp, bo, hq, bp, hr, hs, bq, ht, br, bs, hu, cG int32
	var cH, hv, hw, bt, hx, hy, hz, cI, hA, cJ, cK, hB, hC, hD, hE, hF int32
	var hG, bu, hH, hI, hJ, hK, hL, hM, cL, hN, hO, cM, cN, bv, bw, bx int32
	var hP, cO, hQ, hR, hS, q, r, s, t, u, v, w, x, hT, hU, hV int32
	var hW, hX, hY, y, hZ, h0, h1 int32
	_, _, _, _ = fj, f7, hz, hQ
	T = 0
	cP = m.G1
	if cP == 2 {
		goto w
	}
	c = l0
	e = l1
	B = l2
	C = l3
	g = l4
	by = T
	bz = T
	aH = T
x:
	c2 = m.G1
	if c2 == 2 {
		goto y
	}
	h = T
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
	V = by
	d = bz
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	W = V
	aI = aH
D:
	dg = m.G1
	bB = 0
	if base.B2i32(dg == bB)|base.B2i32(h == bB) != 0 {
		goto E
	}
F:
	bK = W
	aN = aI
G:
	dT = m.G1
	if dT == 0 {
		goto H
	}
	ab = bK
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	ac = ab
K:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
M:
	b4 = ac
N:
	ex = m.G1
	if ex == 0 {
		goto O
	}
	aj = B
	ak = b4
	z = aN
P:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	i = ak
R:
	eC = m.G1
	if eC == 0 {
		goto S
	}
	al = aj
	am = C
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	an = al
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
X:
	ch = an
Y:
	fw = m.G1
	if fw == 0 {
		goto Z
	}
	at = ch
	au = am
aa:
	fx = m.G1
	if fx == 0 {
		goto ab
	}
ac:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
g:
	gk = m.G1
	if gk == 0 {
		goto ae
	}
	bf = at
	aA = au
af:
	gl = m.G1
	if gl == 0 {
		goto ag
	}
	cr = aA
	cs = g
ah:
	o = bf
	A = cr
	p = cs
	ct = z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	aB = o
	aC = ct
ak:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	aF = aB
	P = A
	Q = p
	R = aC
c:
	g5 = m.G1
	if g5 == 0 {
		goto ao
	}
	bl = aF
ap:
	g8 = m.G1
	if g8 == 0 {
		goto aq
	}
	aG = bl
ar:
	g9 = m.G1
	if aG != 0 {
		goto as
	}
	cD = 1
at:
	if cD != 0 {
		goto au
	}
av:
	hL = m.G1
	if hL == 0 {
		goto aw
	}
	bv = c
	bw = e
	bx = aG
ax:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 7) != 0 {
		goto ay
	}
h:
	hS = m.G1
	if hS == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cU
	e = c1
	B = cV
	C = cW
	g = cX
	by = cY
	bz = cZ
	aH = c0
	goto x
a:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = x
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = w
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 32
	m.StepsLeft = b
	return 0
y:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	h = c8
	goto z
A:
	da = m.G0
	U = da - 48
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(B+8)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	V = base.B2i32(dc&15 == 11)
	d = U
	goto B
C:
	if V != 0 {
		bK = V
		aN = aH
		goto G
	}
	de = *(*int32)(unsafe.Add(a, _consts[30]))
	df = base.B2i32(c == 2)
	if c == 2 {
		goto aA
	}
	bA = c
aB:
	W = bA
	aI = df
	goto D
aA:
	bA = de
	goto aB
E:
	aJ = 0
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	f = W
aD:
	do = m.G1
	if do == 2 {
		goto aE
	}
	X = aJ
aF:
	dv = m.G1
	if dv != 0 {
		goto aG
	}
	aK = base.B2i32(f == 0)
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	bD = aK
	bE = aJ
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
	Y = f
aL:
	dz = m.G1
	bG = 0
	if base.B2i32(dz == bG)|base.B2i32(X == bG) != 0 {
		goto aM
	}
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	Z = Y
aP:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
aR:
	dE = m.G1
	if dE == 0 {
		goto i
	}
	aa = Z
j:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(X == 2) != 0 {
		goto aS
	}
aT:
	dH = m.G1
	if dH == 0 {
		goto aU
	}
i:
	dS = m.G1
	if dS == 1 {
		q = c
		r = e
		s = B
		t = C
		u = g
		v = W
		w = aI
		x = 0
		goto a
	}
	goto F
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	f = dn
	goto aD
d:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aM
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bJ
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aL
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bJ
	goto i
aE:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	X = du
	goto aF
aG:
	aK = aJ
	goto aH
aI:
	if aK != 0 {
		aa = f
		goto j
	}
	if f&3 != 0 {
		aa = f
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = bC
	bE = base.B2i32(bC&2048 == 0)
	goto aJ
aK:
	if bE != 0 {
		Z = f
		goto aP
	}
	if bD&8223 == 8194 {
		goto aV
	}
	bF = f
aW:
	Y = bF
	goto aL
aV:
	dy = *(*int32)(unsafe.Add(a, uint32(f+68)))
	bF = dy
	goto aW
aM:
	m.StepsLeft = b - 1
	Fn5120(m, Y)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aL = Y
		aM = 0
		goto d
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4306(m, Z)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dD = m.G1
	if dD == bH {
		aL = Z
		aM = bH
		goto d
	}
	goto aR
aS:
	bI = 2
	m.StepsLeft = b - 1
	Fn4982(m, aa, bI)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aL = aa
		aM = bI
		goto d
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dU = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = dU
	goto I
J:
	if ab != 0 {
		b4 = ab
		goto N
	}
	ac = d + 44
	goto K
L:
	G = 0
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	ae = ac
	bL = G
	bM = G
	bN = G
aY:
	d6 = m.G1
	if d6 == 2 {
		goto aZ
	}
	bO = G
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	bU = G
	ag = bL
	bV = bM
	ah = bN
a2:
	eh = m.G1
	if eh == 0 {
		goto a3
	}
	aQ = bV
a4:
	ek = m.G1
	b2 = 0
	if base.B2i32(ek == b2)|base.B2i32(bO == b2) != 0 {
		goto a5
	}
k:
	em = m.G1
	if em == 0 {
		goto a6
	}
l:
	b3 = 1
	ew = m.G1
	if ew == b3 {
		q = c
		r = e
		s = B
		t = C
		u = g
		v = ac
		w = aN
		x = b3
		goto a
	}
	goto M
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 16
	d1 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = d2
	bL = d5
	bM = d3
	bN = d4
	goto aY
a7:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aR
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	goto l
aZ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bO = ec
	goto a0
a1:
	ee = m.G0
	aO = ee - 16
	m.G0 = aO
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	bQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if bQ != 0 {
		af = bQ
		goto m
	}
	m.StepsLeft = b - 1
	bR = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bR
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	if bT == bS {
		af = bS
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	af = ef
m:
	eg = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	bU = base.B2i32(af != eg)
	ag = aO
	bV = af
	ah = bP
	goto a2
a3:
	if bU == 0 {
		goto a8
	}
	bY = *(*int32)(unsafe.Add(a, _consts[36]))
	if bY != 0 {
		aP = bY
		goto n
	}
	m.StepsLeft = b - 1
	bZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		aP = b0
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	aP = ej
n:
	aQ = aP
	goto a4
a8:
	bW = ah + 48
	ei = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = ei + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX
	goto k
a5:
	aR = 0
	m.StepsLeft = b - 1
	Fn11375(m, aQ, ah, aR, aR, ae)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a7
	}
	goto k
a6:
	m.G0 = ag + 16
	goto l
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aj = b5
	ak = ey & 15
	z = d + 32
	goto P
Q:
	b6 = 0
	m.StepsLeft = b - 1
	eA = Fn10854(m, c, e, g, C, ak, aj, b6, b6, z)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		q = c
		r = e
		s = aj
		t = C
		u = g
		v = ak
		w = z
		x = 2
		goto a
	}
	i = eA
	goto R
S:
	eD = *(*int32)(unsafe.Add(a, _consts[36]))
	if eD == 0 {
		goto a9
	}
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = ca
	am = base.B2i32(ca == 0)
	goto T
a9:
	b7 = 44
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	eE = *(*int32)(unsafe.Add(a, uint32(k+184)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k+b7)))
	if eE != b8 {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k+188)))
	eG = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if eF != eG {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9990(m, k, b8)
	a = m.M
	b = m.StepsLeft
o:
	aS = k + 48
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	b9 = eH - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = b9
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = b9
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eI == 0 {
		goto bb
	}
bc:
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, k+40)
	a = m.M
	b = m.StepsLeft
	goto bc
U:
	if am != 0 {
		ch = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	an = d + 16
	goto V
W:
	ao = 0
	eL = m.G1
	if eL == 2 {
		goto bd
	}
	I = 16998838
	D = an
	cb = ao
	cc = ao
	aT = ao
be:
	eV = m.G1
	if eV == 2 {
		goto bf
	}
	ap = ao
bg:
	e2 = m.G1
	if e2 == 0 {
		goto bh
	}
	aU = cb
	l = cc
bi:
	e6 = m.G1
	if e6 == 0 {
		goto bj
	}
	aq = aU
bk:
	e7 = m.G1
	ce = 0
	if base.B2i32(e7 == ce)|base.B2i32(ap == ce) != 0 {
		goto bl
	}
	ar = aq
bm:
	fa = m.G1
	if fa == 0 {
		goto bn
	}
	as = aT
bo:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(ap == 1) != 0 {
		goto bp
	}
	aV = D
bq:
	ff = m.G1
	if ff == 0 {
		goto br
	}
	aW = I
	aX = aV
	aY = ar
bs:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(ap == 2) != 0 {
		goto bt
	}
p:
	fl = m.G1
	if fl == 0 {
		goto bu
	}
q:
	fv = m.G1
	if fv == 1 {
		q = c
		r = e
		s = an
		t = am
		u = g
		v = i
		w = z
		x = 3
		goto a
	}
	goto X
bd:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 20
	eP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	eR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = eQ
	D = eU
	cb = eR
	cc = eS
	aT = eT
	goto be
e:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = a3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a2
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	goto q
bf:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ap = e1
	goto bg
bh:
	e3 = m.G0
	cd = e3 - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	e4 = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aU = base.B2i32(e5&-3 == 0)
	l = cd
	goto bi
bj:
	if aU != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	aq = l + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	e8 = Fn11036(m, aq)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		aZ = I
		a0 = D
		a1 = aq
		a2 = aT
		a3 = 0
		goto e
	}
	ar = e8
	goto bm
bn:
	fb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = fb
	goto bo
bp:
	m.StepsLeft = b - 1
	fd = Fn4987(m, 0, ar, as, I, D)
	a = m.M
	b = m.StepsLeft
	cf = 1
	fe = m.G1
	if fe == cf {
		aZ = I
		a0 = D
		a1 = ar
		a2 = as
		a3 = cf
		goto e
	}
	aV = fd
	goto bq
br:
	fg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aV
	fh = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = fg
	aX = fh
	aY = l + 12
	goto bs
bt:
	cg = 1
	m.StepsLeft = b - 1
	fj = Fn10891(m, aW, aX, cg, aY)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == cg {
		aZ = aW
		a0 = aX
		a1 = aY
		a2 = as
		a3 = 2
		goto e
	}
	goto p
bu:
	m.G0 = l + 16
	goto q
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+36))
	at = ci
	au = base.B2i32(ci == 0)
	goto aa
ab:
	if au != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	goto ac
ad:
	av = 0
	fz = m.G1
	if fz == 2 {
		goto bv
	}
	L = 16998838
	E = d
	cj = av
	ck = av
	a4 = av
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	aw = av
by:
	fQ = m.G1
	if fQ == 0 {
		goto bz
	}
	a5 = cj
	n = ck
bA:
	fU = m.G1
	if fU == 0 {
		goto bB
	}
	ax = a5
bC:
	fV = m.G1
	cm = 0
	if base.B2i32(fV == cm)|base.B2i32(aw == cm) != 0 {
		goto bD
	}
	ay = ax
bE:
	fY = m.G1
	if fY == 0 {
		goto bF
	}
	az = a4
bG:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(aw == 1) != 0 {
		goto bH
	}
	a6 = E
bI:
	f3 = m.G1
	if f3 == 0 {
		goto bJ
	}
	a7 = L
	a8 = a6
	a9 = ay
bK:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(aw == 2) != 0 {
		goto bL
	}
r:
	f9 = m.G1
	if f9 == 0 {
		goto bM
	}
s:
	gj = m.G1
	if gj == 1 {
		q = c
		r = e
		s = at
		t = au
		u = g
		v = i
		w = z
		x = 4
		goto a
	}
	goto g
bv:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 20
	fD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	fF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = fE
	E = fI
	cj = fF
	ck = fG
	a4 = fH
	goto bw
f:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = be
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bd
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 20
	goto s
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	aw = fP
	goto by
bz:
	fR = m.G0
	cl = fR - 16
	m.G0 = cl
	m.StepsLeft = b - 1
	fS = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	a5 = base.B2i32(fT == 2)
	n = cl
	goto bA
bB:
	if a5 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	ax = n + 8
	goto bC
bD:
	m.StepsLeft = b - 1
	fW = Fn11036(m, ax)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ba = L
		bb = E
		bc = ax
		bd = a4
		be = 0
		goto f
	}
	ay = fW
	goto bE
bF:
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fZ
	goto bG
bH:
	m.StepsLeft = b - 1
	f1 = Fn4987(m, 0, ay, az, L, E)
	a = m.M
	b = m.StepsLeft
	cn = 1
	f2 = m.G1
	if f2 == cn {
		ba = L
		bb = E
		bc = ay
		bd = az
		be = cn
		goto f
	}
	a6 = f1
	goto bI
bJ:
	f4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a6
	f5 = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = f4
	a8 = f5
	a9 = n + 12
	goto bK
bL:
	co = 1
	m.StepsLeft = b - 1
	f7 = Fn10891(m, a7, a8, co, a9)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == co {
		ba = a7
		bb = a8
		bc = a9
		bd = az
		be = 2
		goto f
	}
	goto r
bM:
	m.G0 = n + 16
	goto s
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bf = cp
	aA = base.B2i32(cp == 0)
	goto af
ag:
	if aA != 0 {
		aF = bf
		P = aA
		Q = g
		R = z
		goto c
	}
	cq = 0
	cr = cq
	cs = cq
	goto ah
aj:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O&8192 == 0 {
		goto bN
	}
	if uint32(int32(uint32(O)>>15)&127) <= uint32(p) {
		aF = o
		P = A
		Q = p
		R = O
		goto c
	}
	cu = o + 12
bO:
	gq = *(*int32)(unsafe.Add(a, uint32(cu+A)))
	aB = gq
	aC = O
	goto ak
bN:
	gn = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if gn <= p {
		aF = o
		P = A
		Q = p
		R = O
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cu = gp
	goto bO
al:
	bg = 0
	gs = m.G1
	if gs == 2 {
		goto bP
	}
	aD = aB
	cv = bg
	cw = bg
bQ:
	gA = m.G1
	if gA == 2 {
		goto bR
	}
	bi = bg
bS:
	gH = m.G1
	if gH == 0 {
		goto bT
	}
	aE = cv
	F = cw
bU:
	gK = m.G1
	cz = 0
	if base.B2i32(gK == cz)|base.B2i32(bi == cz) != 0 {
		goto bV
	}
	bj = aE
bW:
	gN = m.G1
	if gN == 0 {
		goto bX
	}
bY:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bi == 1) != 0 {
		goto bZ
	}
b0:
	gS = m.G1
	if gS == 0 {
		goto b1
	}
t:
	g2 = m.G1
	if g2 == 1 {
		q = c
		r = e
		s = aB
		t = A
		u = p
		v = i
		w = aC
		x = 5
		goto a
	}
	goto am
bP:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(bh)))
	gy = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	aD = gx
	cv = gz
	cw = gy
	goto bQ
u:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cC
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aD
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cB
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 12
	goto t
bR:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bi = gG
	goto bS
bT:
	gI = m.G0
	cx = 16
	cy = gI - cx
	m.G0 = cy
	gJ = *(*int32)(unsafe.Add(a, uint32(aD+cx)))
	aE = gJ
	F = cy
	goto bU
bV:
	m.StepsLeft = b - 1
	gL = Fn10509(m, aE)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		cB = aE
		cC = 0
		goto u
	}
	bj = gL
	goto bW
bX:
	gO = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	m.StepsLeft = b - 1
	gP = Fn9894(m, gO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4995(m, 3, 16806232, F)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gR = m.G1
	if gR == cA {
		cB = bj
		cC = cA
		goto u
	}
	goto b0
b1:
	m.G0 = F + 16
	goto t
an:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = g4
	A = A + 4
	p = p + 1
	ct = aC
	goto ai
ao:
	g6 = *(*int32)(unsafe.Add(a, _consts[22]))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+200))))
	bl = base.B2i32(g7&1 == 0)
	goto ap
aq:
	if bl != 0 {
		goto h
	}
	aG = base.B2i32(i == 0)
	goto ar
as:
	cD = g9
	goto at
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 6) != 0 {
		goto b2
	}
b3:
	goto av
b2:
	bm = 0
	hb = m.G1
	if hb == 2 {
		goto b4
	}
	S = i
	cE = bm
	cF = bm
b5:
	hj = m.G1
	if hj == 2 {
		goto b6
	}
	bo = bm
b7:
	hq = m.G1
	if hq == 0 {
		goto b8
	}
	br = cE
	bs = cF
b9:
	hu = m.G1
	cG = 0
	if base.B2i32(hu == cG)|base.B2i32(bo == cG) != 0 {
		goto ca
	}
	bt = br
cb:
	hx = m.G1
	if base.B2i32(hx == 0)&base.B2i32(S != bt) != 0 {
		goto b
	}
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(bo == 1) != 0 {
		goto cc
	}
b:
	hK = m.G1
	if hK == 1 {
		q = c
		r = e
		s = aG
		t = P
		u = Q
		v = i
		w = R
		x = 6
		goto a
	}
	goto b3
b4:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 12
	hf = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(bn)))
	hh = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	S = hg
	cE = hi
	cF = hh
	goto b5
v:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cK
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cJ
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 12
	goto b
b6:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bo = hp
	goto b7
b8:
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	hr = *(*int32)(unsafe.Add(a, uint32(bp+560)))
	if hr&-3 == 0 {
		goto b
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bp+572))))
	if hs&4 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp+568)))
	ht = base.B2i32(bq&-3 == 0)
	if bq&-3 == 0 {
		goto b
	}
	br = ht
	bs = bq
	goto b9
ca:
	cH = 0
	m.StepsLeft = b - 1
	hv = Fn10213(m, S, cH)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		cJ = br
		cK = cH
		goto v
	}
	bt = hv
	goto cb
cc:
	m.StepsLeft = b - 1
	hz = Fn5930(m, bs, S, 6)
	a = m.M
	b = m.StepsLeft
	cI = 1
	hA = m.G1
	if hA == cI {
		cJ = bt
		cK = cI
		goto v
	}
	goto b
aw:
	if e&1 != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	hM = Fn9892(m, e)
	a = m.M
	b = m.StepsLeft
	cL = hM
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cL
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if hN&8223 == 8194 {
		goto cf
	}
	cM = 2977
	cN = c
cg:
	bv = cN
	bw = d + 44
	bx = cM
	goto ax
cd:
	cL = e<<8 | 14
	goto ce
cf:
	hO = *(*int32)(unsafe.Add(a, uint32(c+68)))
	cM = 2993
	cN = hO
	goto cg
ay:
	cO = 1
	m.StepsLeft = b - 1
	hQ = Fn10856(m, bv, bx, cO, bw)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == cO {
		q = bv
		r = bw
		s = bx
		t = P
		u = Q
		v = i
		w = R
		x = 7
		goto a
	}
	goto h
az:
	m.G0 = d + 48
	m.StepsLeft = b
	return i
}
func Fn11032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a3, a4, a5, a6, a7, d, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, T, C, e, as, at, au, av, aw, U, aj, bi, bj, bk, bl, bm int32
	var bn, bo, w, bp, bq, ax, ay, D, az, E, br, ak, aA, aB, aC, bs int32
	var aD, aE, t, V, x, al, i, bt, aF, aG, bu, bv, c, bw, W, bx int32
	var y, aH, aI, X, by, F, Y, G, bz, aJ, bA, bB, bC, bD, bE, Z int32
	var bF, bG, bH, bI, aa, ab, ac, aK, bJ, bK, bL, bM, bN, bO, bP, am int32
	var bQ, bR, ad, an, bS, aL, bT, bU, u, bV, ao, bW, bX, bY, aM, bZ int32
	var b0, aN, aO, aP, b1, b2, b3, b4, b5, b6, ae, b7, b8, b9, aQ, aR int32
	var ca, H, cb, cc, af, cd, ce, cf, ap, cg, z, aq, A, f, g, ag int32
	var ch, ah, ci, v, cj, ck, ai, cl, cm, I, cn, aS, J, B, co, cp int32
	var cq, j, cr, cs, ct, cu, o, aT, aU, ar, k, aV, aW, cv, aX, aY int32
	var aZ, a0, p, l, q, r, s, cw, cx, cy, cz, a1, a2, cA, K, L int32
	var N, O, P, Q, R, S, cB, cC, cD, cE, cF, cG, h, cH, cI, cJ int32
	n = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	T = l0
	C = l1
	e = l2
	as = n
	at = n
	au = n
	av = n
	aw = n
	U = n
	aj = n
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	w = n
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	t = as
	V = at
	x = au
	al = av
	i = aw
n:
	bt = m.G1
	aF = 0
	if base.B2i32(bt == aF)|base.B2i32(w == aF) != 0 {
		goto o
	}
	c = V
p:
	bw = m.G1
	if bw != 0 {
		goto q
	}
	W = base.B2i32(c == 0)
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	F = W
	Y = U
	G = aj
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	H = t
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	af = x
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	ap = e
z:
	cg = m.G1
	if cg == 0 {
		a2 = ap
		goto A
	}
	z = ap
	aq = H
	A = af
	f = F
	g = Y
	ag = G
B:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	ah = aq
D:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	J = ah
	B = A
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(w == 3) != 0 {
		goto G
	}
	j = c
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	aX = J
	aY = B
	aZ = f
	a0 = g
J:
	p = aX
	l = j
	q = aY
	r = aZ
	s = a0
a:
	cw = m.G1
	if cw == 0 {
		goto K
	}
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(w == 4) != 0 {
		goto M
	}
	a1 = z
N:
	a2 = a1
A:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 40
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	be = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = a8
	C = bh
	e = a9
	as = ba
	at = bb
	au = bc
	av = bd
	aw = be
	U = bf
	aj = bg
	goto j
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = S
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = R
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 40
	m.StepsLeft = b
	return 0
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	w = bo
	goto l
m:
	bq = m.G0
	ax = bq - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	E = D + 4
c:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	aB = base.B2i32(ak&1 == aA)
	if aB == aA {
		goto P
	}
	aC = ak + 8
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	aE = bs
Q:
	t = br
	V = aE
	x = ay
	al = aD
	i = ax
	goto n
f:
	switch D {
	case 0:
		E = 20116836
		goto c
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if D&1 != 0 {
		goto T
	}
	az = 20118364
U:
	E = az
	goto c
S:
	E = 20116832
	goto c
R:
	E = 20116828
	goto c
T:
	az = 20116764
	goto U
P:
	aD = aB
	aE = int32(uint32(ak) >> 17)
	goto Q
o:
	aG = 0
	m.StepsLeft = b - 1
	bu = Fn10763(m, t, V, aG)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		K = e
		L = t
		N = V
		O = x
		P = al
		Q = U
		R = aj
		S = aG
		goto b
	}
	c = bu
	goto p
q:
	W = al
	goto r
s:
	if W != 0 {
		X = U
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		X = y
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aH&15 == 7 {
		X = y
		goto e
	}
	aI = base.I32_extend8_s(aH)
	if aI < 0 {
		z = e
		aq = t
		A = x
		f = W
		g = y
		ag = aI
		goto B
	}
	X = y
e:
	by = *(*int32)(unsafe.Add(a, uint32(C+8)))
	F = by
	Y = X
	G = e + 4
	goto t
u:
	aJ = 0
	bA = m.G1
	if bA == 2 {
		goto V
	}
	aa = F
	ab = x
	ac = t
	aK = aJ
W:
	bJ = m.G1
	if bJ == 2 {
		goto X
	}
	am = aJ
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	ad = ab
	an = aK
aa:
	bS = m.G1
	aL = 0
	if base.B2i32(bS == aL)|base.B2i32(am == aL) != 0 {
		goto ab
	}
	u = ad
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	ao = ac
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
ag:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(am == 1) != 0 {
		goto ah
	}
d:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = 1
	ca = m.G1
	if ca == aR {
		K = e
		L = t
		N = c
		O = x
		P = F
		Q = Y
		R = G
		S = aR
		goto b
	}
	H = aQ
	goto v
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = bF
	ab = bI
	ac = bG
	aK = bH
	goto W
h:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aP
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = an
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aQ = 0
	goto g
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto Y
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = bR
	an = ab + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	bT = Fn10761(m, ad, ac)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aN = ad
		aO = ac
		aP = 0
		goto h
	}
	u = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = base.B2i32(aa == 0)
	goto ae
af:
	if ao != 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bX&64 != 0 {
		goto d
	}
	if u&3 != 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5546(m, aa, u)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bZ = m.G1
	if bZ == aM {
		aN = u
		aO = ao
		aP = aM
		goto h
	}
	goto d
ai:
	aQ = u
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	cc = *(*int32)(unsafe.Add(a, uint32(H+12)))
	af = cc
	goto x
y:
	m.StepsLeft = b - 1
	ce = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, T, C, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		K = e
		L = H
		N = c
		O = af
		P = F
		Q = Y
		R = G
		S = 2
		goto b
	}
	ap = ce
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 12627994
	ah = base.B2i32(ag&16 == 0)
	goto D
E:
	if ah != 0 {
		p = ah
		l = c
		q = A
		r = f
		s = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if v&1 == 0 {
		goto aj
	}
	if v&256 == 0 {
		p = v
		l = c
		q = A
		r = f
		s = g
		goto a
	}
	ai = int32(uint32(v)>>1) & 7
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	I = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	if I&1 == 0 {
		goto al
	}
	aS = int32(uint32(I) >> 24)
am:
	if aS != ai {
		p = ai
		l = c
		q = I
		r = f
		s = g
		goto a
	}
	J = ai
	B = I
	goto F
aj:
	cj = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cj&8208 != 16 {
		p = v
		l = c
		q = A
		r = f
		s = g
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ai = ck
	goto ak
al:
	cn = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aS = cn
	goto am
G:
	m.StepsLeft = b - 1
	cp = Fn10765(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		K = z
		L = J
		N = c
		O = B
		P = f
		Q = g
		R = ag
		S = 3
		goto b
	}
	j = cp
	goto H
I:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if cs != 0 {
		p = J
		l = j
		q = B
		r = f
		s = g
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ct&64 != 0 {
		p = J
		l = j
		q = B
		r = f
		s = g
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	o = cu
	aT = B
	aU = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = o | 4194304
	if ar == o {
		p = o
		l = j
		q = aT
		r = aU
		s = ar
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = base.B2i32(o == k)
	if o == k {
		goto ao
	}
	aW = k
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	cv = base.B2i32(o != k)
	if o != k {
		o = k
		aT = k
		aU = aV
		goto an
	}
	aX = k
	aY = k
	aZ = aV
	a0 = cv
	goto J
ao:
	aW = ar
	goto ap
K:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4926
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z+4))) = i + 8
	goto L
M:
	m.StepsLeft = b - 1
	cy = Fn10782(m, T, C, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		K = z
		L = p
		N = l
		O = q
		P = r
		Q = s
		R = ag
		S = 4
		goto b
	}
	a1 = cy
	goto N
O:
	m.G0 = i + 32
	m.StepsLeft = b
	return a2
}
func Fn11092(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ct, cu, cv, cw, cx, w, cy, cz, cA, cB, cC, cD, c, aQ, aR int32
	var q, aS, r, cE, cF, cG, cH, cI, cJ, cK, g, cL, cM, aT, cN, U int32
	var cO, V, aU, W, aV, cP, I, cQ, X, cR, cS, aW, cT, cU, cV, Y int32
	var J, cW, cX, cY, s, e, cZ, c0, c1, aX, aY, c2, c3, c4, c5, c6 int32
	var c7, c8, aZ, c9, da, db, dc, dd, de, df, a0, dg, Z, dh, a1, di int32
	var aa, dj, a2, a3, dk, dl, dm, dn, do, dp, dq, dr, ds, a4, dt, du int32
	var dv, dw, dx, dy, dz, dA, a5, dB, dC, dD, dE, dF, dG, dH, a6, dI int32
	var dJ, dK, dL, dM, dN, dO, a7, dP, dQ, ab, dR, a8, a9, dS, dT, dU int32
	var dV, dW, dX, ba, dY, dZ, d0, d1, d2, bb, d3, d4, bc, ac, bd, d5 int32
	var be, d6, d7, d8, d9, ea, eb, ec, bf, ed, ee, ef, eg, eh, ei, ej int32
	var bg, ek, el, ad, em, bh, bi, en, eo, ep, eq, er, es, et, eu, ev int32
	var bj, ew, ex, ey, ez, eA, eB, eC, ae, eD, af, eE, bk, K, eF, ag int32
	var eG, bl, eH, eI, eJ, ah, eK, bm, eL, eM, eN, eO, eP, eQ, eR, bn int32
	var eS, eT, eU, eV, eW, eX, eY, bo, eZ, e0, ai, e1, bp, bq, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, br, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var aj, fj, bs, fk, ak, fl, bt, fm, bu, al, bv, fn, bw, fo, bx, fp int32
	var by, bz, bA, fq, fr, A, fs, B, ft, bB, bC, bD, am, an, fu, ao int32
	var fv, fw, fx, fy, fz, ap, fA, fB, fC, f, bE, bF, fD, fE, fF, fG int32
	var fH, fI, fJ, aq, fK, fL, bG, fM, C, n, fN, bH, fO, bI, fP, fQ int32
	var L, fR, bJ, fS, fT, ar, as, fU, fV, bK, fW, fX, bL, bM, bN, fY int32
	var fZ, f0, f1, f2, f3, at, f4, f5, f6, f7, au, av, f8, bO, f9, bP int32
	var aw, bQ, ax, bR, N, ay, az, o, ga, bS, bT, p, bU, gb, gc, gd int32
	var ge, aA, gf, bV, aB, aC, bW, gg, D, gh, gi, O, gj, t, E, gk int32
	var gl, gm, bX, bY, F, G, gn, gp, aD, gq, bZ, u, gr, gs, gt, b0 int32
	var b1, gu, gv, gw, gx, gy, gz, H, gA, gB, gC, gD, gE, aE, gF, gG int32
	var gH, b2, b3, b4, gI, gJ, gK, gL, gM, gN, gO, b5, gP, x, b6, aF int32
	var aG, b7, aH, gQ, P, b8, gR, gS, Q, aI, aJ, gT, b9, gU, gV, ca int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, aK, g4, g5, g6, g7, g8, aL, g9 int32
	var ha, hb, hc, hd, cb, he, hf, d, aM, hg, hh, hi, hj, hk, hl, hm int32
	var cc, hn, ho, cd, hp, ce, hq, R, cf, cg, S, aN, ch, ci, hr, hs int32
	var cj, ht, ck, cl, hu, hv, T, hw, cm, aO, cn, co, aP, cp, hx, hy int32
	var hz, hA, hB, hC, hD, cq, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, cr, hT, hU, hV, hW, hX, cs, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h, i, j, k, l, h9, ia, ib, ic int32
	var id, ie, y, ig, ih, ii int32
	var z int64
	_, _, _, _, _ = cU, dk, en, gX, hY
	v = 0
	ct = m.G1
	if ct == 2 {
		goto u
	}
	c = l0
	aQ = v
	aR = v
	q = v
	aS = v
	r = v
v:
	cE = m.G1
	if cE == 2 {
		goto w
	}
	g = v
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	Y = aQ
	J = aS
z:
	cW = m.G1
	if cW == 0 {
		goto A
	}
	s = Y
	e = aR
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
D:
	c1 = m.G1
	aX = 0
	if base.B2i32(c1 == aX)|base.B2i32(g == aX) != 0 {
		goto E
	}
F:
	dz = m.G1
	if dz != 0 {
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
H:
	d4 = m.G1
	if d4 == 0 {
		goto I
	}
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
L:
	eC = m.G1
	if eC == 0 {
		goto M
	}
	ah = s
N:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	fg = m.G1
	if fg == 0 {
		goto Q
	}
	bx = ah
R:
	fp = m.G1
	if fp == 0 {
		goto S
	}
	am = bx
	an = q
T:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	au = am
	av = an
g:
	f8 = m.G1
	if f8 == 0 {
		goto W
	}
	N = au
	ay = e
	az = av
	o = r
X:
	ga = m.G1
	if N != 0 {
		goto Y
	}
	bS = 1
Z:
	if bS != 0 {
		goto aa
	}
	bY = N
	F = ay
	G = az
ab:
	gn = m.G1
	if gn == 0 {
		goto ac
	}
	u = bY
ad:
	gr = m.G1
	gs = m.G1
	if gs != 0 {
		goto ae
	}
	if u != 0 {
		goto h
	}
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	b0 = base.B2i32(gt != 1)
af:
	if b0 != 0 {
		goto ag
	}
	b1 = 1
ah:
	if b1 != 0 {
		goto ai
	}
aj:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
h:
	hI = m.G1
	if hI == 0 {
		goto al
	}
am:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
i:
	h8 = m.G1
	if h8 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cy
	aQ = cD
	aR = cC
	q = cz
	aS = cA
	r = cB
	goto v
a:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = l
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 24
	m.StepsLeft = b
	return 0
w:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	g = cK
	goto x
y:
	cM = m.G0
	aT = cM - 16
	m.G0 = aT
	cN = 1
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(cN)
	U = 0
	cO = m.G0
	V = cO - 16
	m.G0 = V
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	if aU == U {
		goto ap
	}
	I = aU
aq:
	if I != 0 {
		goto ar
	}
as:
	X = I
j:
	m.StepsLeft = b - 1
	cR = Fn5522(m, X)
	a = m.M
	b = m.StepsLeft
	aW = cR
at:
	cT = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cT+616))) = aW
	cU = 20112216
	cV = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = cV + 1
	m.G0 = V + 16
	Y = base.B2i32(c == 0)
	J = aT
	goto z
au:
	cS = *(*int32)(unsafe.Add(a, uint32(I+328)))
	aW = cS
	goto at
ap:
	m.StepsLeft = b - 1
	W = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	if W == 0 {
		X = U
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aV == 0 {
		X = U
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	I = cP
	goto aq
ar:
	cQ = *(*int32)(unsafe.Add(a, _consts[39]))
	if cQ == 0 {
		goto au
	}
	goto as
A:
	if Y != 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	s = base.B2i32(cY != 1)
	e = cX
	goto B
C:
	if s != 0 {
		bx = s
		goto R
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	Fn9319(m, c0)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	aY = 0
	c2 = m.G1
	if c2 == 2 {
		goto av
	}
	aZ = aY
aw:
	c9 = m.G1
	if c9 == 2 {
		goto ax
	}
	a0 = aY
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
	aa = aZ
aA:
	dj = m.G1
	a2 = 0
	if base.B2i32(dj == a2)|base.B2i32(a0 == a2) != 0 {
		goto aB
	}
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
k:
	dy = m.G1
	if dy == 1 {
		h = s
		i = e
		j = q
		k = r
		l = 0
		goto a
	}
	goto F
av:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aZ = c8
	goto aw
aE:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a3
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + a4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aa
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + a4
	goto k
ax:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a0 = df
	goto ay
az:
	Z = 8
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[38])))
	m.StepsLeft = b - 1
	Fn5643(m, dh)
	a = m.M
	b = m.StepsLeft
	a1 = Z + 16
	if a1 != 4104 {
		Z = a1
		goto aF
	}
	di = *(*int32)(unsafe.Add(a, _consts[37]))
	aa = di
	goto aA
aB:
	a3 = 0
	m.StepsLeft = b - 1
	dk = Fn9343(m, aa, 2123, a3)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aE
	}
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn9319(m, dn)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	a5 = 0
	dB = m.G1
	if dB == 2 {
		goto aG
	}
	a6 = a5
aH:
	dI = m.G1
	if dI == 2 {
		goto aI
	}
	a7 = a5
aJ:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	ab = a6
aL:
	dR = m.G1
	a8 = 0
	if base.B2i32(dR == a8)|base.B2i32(a7 == a8) != 0 {
		goto aM
	}
l:
	bb = 1
	d3 = m.G1
	if d3 == bb {
		h = s
		i = e
		j = q
		k = r
		l = bb
		goto a
	}
	goto H
aG:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a6 = dH
	goto aH
aN:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a9
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + ba
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ab
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + ba
	goto l
aI:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a7 = dO
	goto aJ
aK:
	dQ = *(*int32)(unsafe.Add(a, _consts[110]))
	ab = dQ
	goto aL
aM:
	a9 = 0
	m.StepsLeft = b - 1
	Fn9393(m, ab, 4606, a9)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aN
	}
	goto l
I:
	bc = *(*int32)(unsafe.Add(a, _consts[111]))
	if bc != 0 {
		goto aO
	}
aP:
	goto J
aO:
	ac = bc
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	m.StepsLeft = b - 1
	Fn5741(m, ac)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		ac = bd
		goto aQ
	}
	goto aP
K:
	be = 0
	d6 = m.G1
	if d6 == 2 {
		goto aR
	}
	bf = be
aS:
	ed = m.G1
	if ed == 2 {
		goto aT
	}
	bg = be
aU:
	ek = m.G1
	if ek == 0 {
		goto aV
	}
	ad = bf
aW:
	em = m.G1
	bh = 0
	if base.B2i32(em == bh)|base.B2i32(bg == bh) != 0 {
		goto aX
	}
aY:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
m:
	eB = m.G1
	if eB == 1 {
		h = s
		i = e
		j = q
		k = r
		l = 2
		goto a
	}
	goto L
aR:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bf = ec
	goto aS
a0:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bi
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bj
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ad
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bj
	goto m
aT:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bg = ej
	goto aU
aV:
	el = *(*int32)(unsafe.Add(a, _consts[112]))
	ad = el
	goto aW
aX:
	bi = 0
	m.StepsLeft = b - 1
	en = Fn9343(m, ad, 4833, bi)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto a0
	}
	goto aY
aZ:
	eq = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	Fn9319(m, eq)
	a = m.M
	b = m.StepsLeft
	goto m
M:
	ae = *(*int32)(unsafe.Add(a, _consts[113]))
	eD = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 5 <= uint32(af) {
		goto a1
	}
	bk = 0
a2:
	m.StepsLeft = b - 1
	Fn5740(m, eD, int32(int64(bk)+int64(int32(12)<<(uint(af)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, ae, 24)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, _consts[114]))
	eF = *(*int32)(unsafe.Add(a, uint32(K+20)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 5 <= uint32(ag) {
		goto a3
	}
	bl = 0
a4:
	m.StepsLeft = b - 1
	Fn5740(m, eF, int32(int64(bl)+int64(int32(12)<<(uint(ag)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, K, 24)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn9319(m, eH)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	Fn9319(m, eI)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn9319(m, eJ)
	a = m.M
	b = m.StepsLeft
	ah = K
	goto N
a1:
	eE = *(*int32)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[118])))
	bk = eE << 2
	goto a2
a3:
	eG = *(*int32)(unsafe.Add(a, uint32(ag<<3)+uint32(_consts[118])))
	bl = eG << 2
	goto a4
O:
	bm = 0
	eL = m.G1
	if eL == 2 {
		goto a5
	}
	bn = bm
a6:
	eS = m.G1
	if eS == 2 {
		goto a7
	}
	bo = bm
a8:
	eZ = m.G1
	if eZ == 0 {
		goto a9
	}
	ai = bn
ba:
	e1 = m.G1
	bp = 0
	if base.B2i32(e1 == bp)|base.B2i32(bo == bp) != 0 {
		goto bb
	}
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
n:
	ff = m.G1
	if ff == 1 {
		h = ah
		i = e
		j = q
		k = r
		l = 3
		goto a
	}
	goto P
a5:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bn = eR
	goto a6
be:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bq
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + br
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = ai
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + br
	goto n
a7:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bo = eY
	goto a8
a9:
	e0 = *(*int32)(unsafe.Add(a, _consts[119]))
	ai = e0
	goto ba
bb:
	bq = 0
	m.StepsLeft = b - 1
	Fn9931(m, ai, 4877, bq)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto be
	}
	goto bc
bd:
	e4 = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Fn9923(m, e4)
	a = m.M
	b = m.StepsLeft
	goto n
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(c+664)))
	m.StepsLeft = b - 1
	Fn5643(m, fh)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(c+688)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+668))))
	if 5 <= uint32(aj) {
		goto bf
	}
	bs = 0
bg:
	m.StepsLeft = b - 1
	Fn5740(m, fi, int32(int64(bs)+int64(int32(12)<<(uint(aj)%32))))
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(c+256)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+236))))
	if 5 <= uint32(ak) {
		goto bh
	}
	bt = 0
bi:
	m.StepsLeft = b - 1
	Fn5740(m, fk, int32(int64(bt)+int64(int32(12)<<(uint(ak)%32))))
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(c+732)))
	m.StepsLeft = b - 1
	Fn5643(m, fm)
	a = m.M
	b = m.StepsLeft
	bu = c + 692
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = int32(8) << (uint(al) % 32)
	if 5 <= uint32(al) {
		goto bj
	}
	bw = bv
bk:
	fo = *(*int32)(unsafe.Add(a, uint32(c+712)))
	m.StepsLeft = b - 1
	Fn5740(m, fo, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	au = bu
	av = q
	goto g
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(aj<<3)+uint32(_consts[118])))
	bs = fj << 2
	goto bg
bh:
	fl = *(*int32)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[118])))
	bt = fl << 2
	goto bi
bj:
	fn = *(*int32)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[118])))
	bw = int32(int64(fn<<2) + int64(bv))
	goto bk
S:
	by = *(*int32)(unsafe.Add(a, uint32(e+240)))
	bz = 24
	bA = *(*int32)(unsafe.Add(a, uint32(e+bz)))
	fq = *(*int32)(unsafe.Add(a, uint32(bA+bz)))
	if by != fq {
		goto bl
	}
bm:
	A = *(*int32)(unsafe.Add(a, uint32(e+24)))
	fs = base.B2i32(A == 0)
	if A == 0 {
		bC = A
		bD = fs
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = B
	ft = base.B2i32(B != A)
	if B != A {
		bC = ft
		bD = B
		goto o
	}
	bB = e + 8
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	au = bB
	av = B
	goto g
bl:
	fr = *(*int32)(unsafe.Add(a, uint32(by+96)))
	*(*int32)(unsafe.Add(a, uint32(bA+48))) = fr
	goto bm
o:
	am = bC
	an = bD
	goto T
U:
	ao = 0
	fv = m.G1
	if fv == 2 {
		goto bn
	}
	f = e
	bE = ao
	bF = ao
bo:
	fD = m.G1
	if fD == 2 {
		goto bp
	}
	aq = ao
bq:
	fK = m.G1
	if fK == 0 {
		goto br
	}
	C = bE
	n = bF
bs:
	fN = m.G1
	if fN == 0 {
		goto bt
	}
	L = f
bu:
	fR = m.G1
	bJ = 0
	if base.B2i32(fR == bJ)|base.B2i32(aq == bJ) != 0 {
		goto bv
	}
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	ar = L
	as = C
by:
	fU = m.G1
	if fU == 0 {
		goto bz
	}
bA:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(aq == 1) != 0 {
		goto bB
	}
bC:
	fX = m.G1
	if fX == 0 {
		goto bD
	}
p:
	f7 = m.G1
	if f7 == 1 {
		h = am
		i = e
		j = an
		k = r
		l = 4
		goto a
	}
	goto V
bn:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(ap)))
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = fA
	bE = fC
	bF = fB
	goto bo
q:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bN
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bL
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bM
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	goto p
bp:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aq = fJ
	goto bq
br:
	fL = m.G0
	bG = fL - 32
	m.G0 = bG
	m.StepsLeft = b - 1
	Fn9987(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9974(m, f+188)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(f+204)))
	C = fM
	n = bG
	goto bs
bt:
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+20)) = C
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
		L = n + 16
		goto bu
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+208)))
	if bH != 0 {
		ar = f
		as = bH
		goto by
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f+256)))
	m.StepsLeft = b - 1
	Fn5643(m, fO)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bI != 0 {
		goto bE
	}
bF:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+160))))
	if fQ&4 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5643(m, f)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = n + 32
	goto p
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(bI+36)))
	if fP == f {
		goto r
	}
	goto bF
bv:
	m.StepsLeft = b - 1
	Fn5009(m, 16965293, L)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		bL = L
		bM = C
		bN = 0
		goto q
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5009(m, 16965341, n)
	a = m.M
	b = m.StepsLeft
	bK = 1
	fW = m.G1
	if fW == bK {
		bL = ar
		bM = as
		bN = bK
		goto q
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bO = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bO != 0 {
		goto bG
	}
	bP = 0
bH:
	aw = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aw
	bQ = c + 12
	ax = c + 8
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = aw
	bR = *(*int32)(unsafe.Add(a, uint32(c+620)))
	N = base.B2i32(bR == 0)
	ay = bR
	az = bQ
	o = bP
	goto X
bG:
	f9 = *(*int32)(unsafe.Add(a, uint32(bO+328)))
	bP = f9
	goto bH
Y:
	bS = ga
	goto Z
aa:
	bT = N
	p = ay
	bU = az
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = m.G1
	if gb == 0 {
		goto bJ
	}
	t = bT
	E = bU
bK:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 5) != 0 {
		goto bL
	}
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bX = p
bO:
	bY = t
	F = bX
	G = E
	goto ab
bJ:
	gc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(p)))
	ge = m.G0
	aA = ge - 16
	m.G0 = aA
	if p == 0 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, _consts[22]))
	if gf != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn12630(m, p)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = aA + 16
	t = gc
	E = gd
	goto bK
bP:
	bV = *(*int32)(unsafe.Add(a, _consts[36]))
	if bV == 0 {
		goto bQ
	}
	D = bV
bR:
	if D == 0 {
		O = D
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, _consts[39]))
	if gh != 0 {
		O = D
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5640(m, gi, p)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	gj = Fn5522(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, gj, p)
	a = m.M
	b = m.StepsLeft
	goto d
bQ:
	m.StepsLeft = b - 1
	aB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	aC = 0
	if aB == aC {
		O = aC
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bW == 0 {
		O = aC
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	D = gg
	goto bR
bL:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		h = t
		i = p
		j = E
		k = o
		l = 5
		goto a
	}
	goto bM
bN:
	if t != 0 {
		bT = t
		p = t
		bU = E
		goto bI
	}
	bX = t
	goto bO
ac:
	gp = *(*int32)(unsafe.Add(a, uint32(c+648)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+628))))
	if 5 <= uint32(aD) {
		goto bS
	}
	bZ = 0
bT:
	m.StepsLeft = b - 1
	Fn5740(m, gp, int32(int64(bZ)+int64(int32(12)<<(uint(aD)%32))))
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(o == 0)
	goto ad
bS:
	gq = *(*int32)(unsafe.Add(a, uint32(aD<<3)+uint32(_consts[118])))
	bZ = gq << 2
	goto bT
ae:
	b0 = u
	goto af
ag:
	b1 = gr
	goto ah
ai:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 6) != 0 {
		goto bU
	}
bV:
	gw = m.G1
	if gw == 0 {
		goto bW
	}
bX:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 7) != 0 {
		goto bY
	}
bZ:
	goto aj
bU:
	m.StepsLeft = b - 1
	Fn5578(m, o)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 6
		goto a
	}
	goto bV
bW:
	gx = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	Fn9319(m, gx)
	a = m.M
	b = m.StepsLeft
	gy = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	Fn5643(m, gy)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	H = 0
	gA = m.G1
	if gA == 2 {
		goto b0
	}
	b2 = H
	b3 = H
	b4 = H
b1:
	gI = m.G1
	if gI == 2 {
		goto b2
	}
	b5 = H
b3:
	gP = m.G1
	if gP == 0 {
		goto b4
	}
	Q = b2
	aI = b3
	aJ = b4
b5:
	gT = m.G1
	b9 = 0
	if base.B2i32(gT == b9)|base.B2i32(b5 == b9) != 0 {
		goto b6
	}
	ca = Q
b7:
	gW = m.G1
	if gW == 0 {
		goto b8
	}
e:
	g7 = m.G1
	if g7 == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 7
		goto a
	}
	goto bZ
b0:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 12
	gE = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aE)))
	gG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b2 = gF
	b3 = gH
	b4 = gG
	goto b1
b9:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto e
b2:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	b5 = gO
	goto b3
b4:
	x = *(*int32)(unsafe.Add(a, _consts[122]))
	if x == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b6 != 0 {
		goto ca
	}
cb:
	gR = *(*int32)(unsafe.Add(a, _consts[68]))
	gS = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Q = gS
	aI = x
	aJ = gR
	goto b5
ca:
	aF = b6
	aG = x + 16
	b7 = H
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		P = aF
		goto s
	}
	if aH&1 != 0 {
		P = aF
		goto s
	}
	m.StepsLeft = b - 1
	Fn9923(m, aH)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(x)))
	P = gQ
s:
	b8 = b7 + 1
	if uint32(b8) < uint32(P) {
		aF = P
		aG = aG + 12
		b7 = b8
		goto cc
	}
	goto cb
b6:
	m.StepsLeft = b - 1
	gU = Fn5528(m, 12, Q, 8, aJ)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b9
	}
	ca = gU
	goto b7
b8:
	m.StepsLeft = b - 1
	gX = Fn12320(m, aI, ca)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	goto e
ak:
	aL = 0
	g9 = m.G1
	if g9 == 2 {
		goto cd
	}
	d = o
	aM = aL
ce:
	hg = m.G1
	if hg == 2 {
		goto cf
	}
	cc = aL
cg:
	hn = m.G1
	if hn != 0 {
		goto ch
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d+1340)))
	cd = ho
ci:
	hp = m.G1
	if cd|hp == 0 {
		goto cj
	}
	ht = m.G1
	ck = 0
	if base.B2i32(ht == ck)|base.B2i32(cc == ck) != 0 {
		goto ck
	}
cl:
	hv = m.G1
	if hv == 0 {
		goto cm
	}
	T = aM
f:
	hw = m.G1
	if hw == 0 {
		goto cn
	}
t:
	hH = m.G1
	if hH == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 8
		goto a
	}
	goto h
cd:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cb)))
	hf = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	d = he
	aM = hf
	goto ce
co:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = cl
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = d
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = aM
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 8
	goto t
cf:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	cc = hm
	goto cg
ch:
	cd = aL
	goto ci
cj:
	ce = d + 568
	hq = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.StepsLeft = b - 1
	Fn12630(m, hq)
	a = m.M
	b = m.StepsLeft
	R = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = R
	cf = d + 524
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == R {
		T = R
		goto f
	}
	S = cg
	aN = 8
	ch = -1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch + 1
	hr = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(hr) <= uint32(ci) {
		goto cq
	}
	hs = *(*int32)(unsafe.Add(a, uint32(S+aN)))
	m.StepsLeft = b - 1
	Fn5536(m, d, hs)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cj != 0 {
		S = cj
		aN = aN + 4
		ch = ci
		goto cp
	}
	T = R
	goto f
cq:
	T = S
	goto f
ck:
	cl = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891867, cl)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto co
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	m.StepsLeft = b - 1
	Fn12630(m, T)
	a = m.M
	b = m.StepsLeft
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d+456))) = z
	*(*int64)(unsafe.Add(a, uint32(d+368))) = z
	*(*int64)(unsafe.Add(a, uint32(d+280))) = z
	*(*int64)(unsafe.Add(a, uint32(d+192))) = z
	*(*int64)(unsafe.Add(a, uint32(d+104))) = z
	*(*int64)(unsafe.Add(a, uint32(d+536))) = z
	cm = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if cm != 0 {
		goto cr
	}
cs:
	co = *(*int32)(unsafe.Add(a, uint32(d+484)))
	if co != 0 {
		goto ct
	}
cu:
	*(*int64)(unsafe.Add(a, uint32(d+496))) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(d+1328)))
	m.StepsLeft = b - 1
	Fn12630(m, hx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9974(m, d+1352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12630(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
cr:
	aO = cm
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aO+2000)))
	m.StepsLeft = b - 1
	Fn12630(m, aO)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		aO = cn
		goto cv
	}
	goto cs
ct:
	aP = co
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aP+2000)))
	m.StepsLeft = b - 1
	Fn12630(m, aP)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		aP = cp
		goto cw
	}
	goto cu
al:
	hJ = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if hJ == 1 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto am
cx:
	hK = *(*int32)(unsafe.Add(a, uint32(c+596)))
	m.StepsLeft = b - 1
	Fn12631(m, hK)
	a = m.M
	b = m.StepsLeft
	goto cy
an:
	hM = m.G1
	if hM == 2 {
		goto cz
	}
	cr = 0
cA:
	hT = m.G1
	if hT == 0 {
		goto cB
	}
cC:
	hX = m.G1
	cs = 0
	if base.B2i32(hX == cs)|base.B2i32(cr == cs) != 0 {
		goto cD
	}
cE:
	h0 = m.G1
	if h0 == 0 {
		goto cF
	}
c:
	h7 = m.G1
	if h7 == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 9
		goto a
	}
	goto i
cG:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	goto c
cz:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	cr = hS
	goto cA
cB:
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if hU == 0 {
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	hW = Fn12330(m)
	a = m.M
	b = m.StepsLeft
	if hV != hW {
		goto c
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	hY = Fn12457(m, 20101056)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto cG
	}
	goto cE
cF:
	h1 = 0
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(h1)
	goto c
ao:
	m.G0 = J + 16
	m.StepsLeft = b
	return 0
}
func Fn11447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cH, cI, cJ, cK, cL, e, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, c, ay, az, aA, i, bq, br, aB, aC, aD, V, cX, cY, cZ int32
	var c0, c1, c2, c3, l, c4, c5, W, bs, c6, I, bt, c7, aE, aF, aG int32
	var X, d, aH, Y, c8, bu, Z, c9, da, db, dc, dd, aa, de, df, dg int32
	var dh, ab, aI, aJ, aK, di, dj, dk, dl, dm, dn, do, aL, dp, dq, ac int32
	var dr, bv, bw, ds, dt, J, du, dv, dw, dx, aM, aN, aO, dy, dz, bx int32
	var dA, by, dB, bz, bA, bB, bC, bD, dC, dD, dE, dF, dG, dH, ad, dI int32
	var dJ, dK, bE, dL, n, dM, K, bF, dN, dO, bG, ae, dP, dQ, bH, bI int32
	var s, j, dR, bJ, bK, dS, t, bL, dT, bM, dU, bN, L, u, v, dV int32
	var bO, dW, dX, dY, dZ, d0, d1, d2, d3, aP, d4, d5, d6, d7, d8, d9 int32
	var ea, bP, eb, ec, aQ, bQ, af, ed, bR, ee, ef, bS, eg, eh, ei, ej int32
	var ek, el, bT, em, en, eo, ep, eq, aR, bU, er, aS, es, ag, et, ah int32
	var eu, ev, ew, ex, ey, aT, ez, eA, eB, N, bV, bW, eC, eD, eE, eF int32
	var eG, eH, eI, aU, eJ, eK, eL, ai, aV, eM, aj, eN, eO, eP, w, x int32
	var O, bX, eQ, eR, eS, bY, P, bZ, eT, ak, eU, b0, eV, eW, aW, eX int32
	var b1, aX, eY, eZ, b2, e0, b3, Q, e1, e2, b4, aY, e3, e4, b5, al int32
	var e5, b6, b7, b8, e6, e7, e8, e9, fa, fb, aZ, fc, fd, fe, b9, ff int32
	var ca, o, R, S, p, fg, cb, cc, fh, a0, fi, a1, a2, fj, fk, a3 int32
	var fl, cd, am, fm, a4, fn, an, fo, fp, fq, ce, T, fr, fs, cf, ft int32
	var ao, fu, cg, ch, fv, a5, fw, fx, fy, fz, fA, a6, fB, fC, fD, U int32
	var ci, cj, fE, fF, fG, fH, fI, fJ, fK, ck, fL, cl, fM, ap, aq, fN int32
	var cm, a7, fO, fP, q, fQ, a8, cn, fR, co, cp, fS, fT, fU, fV, fW int32
	var fX, a9, fY, fZ, f0, cq, f1, cr, cs, ba, f2, ar, f3, as, at, y int32
	var f4, bb, f5, f6, r, ct, cu, bc, bd, f7, au, f8, f9, ga, gb, gc int32
	var be, gd, ge, gf, cv, cw, cx, gg, gh, gi, gj, gk, gl, gm, cy, gn int32
	var gp, bf, bg, gq, av, bh, bi, gr, cz, gs, gt, cA, gu, gv, gw, gx int32
	var gy, gz, gA, bj, gB, gC, gD, cB, gE, bk, gF, g, h, gG, bl, cC int32
	var cD, gH, cE, gI, gJ, gK, gL, gM, aw, gN, gO, gP, gQ, bm, bn, bo int32
	var bp, gR, gS, gT, gU, gV, gW, gX, gY, cF, cG, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, ax, g8, g9, ha, hb, hc, z, A, B, C, D, E int32
	var F, G, H, hd, he, hf, hg, hh, hi, f, hj, hk, hl int32
	_ = gZ
	k = 0
	cH = m.G1
	if cH == 2 {
		goto u
	}
	c = l0
	ay = l1
	az = l2
	aA = l3
	i = l4
	bq = k
	br = k
	aB = k
	aC = k
	aD = k
	V = k
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	l = k
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	X = aA
	d = bq
	aH = br
	Y = aC
z:
	c8 = m.G1
	bu = 0
	if base.B2i32(c8 == bu)|base.B2i32(l == bu) != 0 {
		goto A
	}
	n = aD
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	s = X
	j = aH
D:
	dR = m.G1
	if dR == 0 {
		goto E
	}
	L = aB
	u = Y
	v = V
F:
	dV = m.G1
	bO = 0
	if v&base.B2i32(dV == bO) == bO {
		goto G
	}
	ag = s
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	ca = ag
J:
	o = L
	R = u
	S = v
	p = ca
g:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	ao = i
L:
	fu = m.G1
	if fu|ao == 0 {
		goto M
	}
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	cr = ao
O:
	cs = p
	ba = cr
P:
	f2 = m.G1
	if f2 == 0 {
		goto Q
	}
	at = cs
	y = ba
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	bc = c
	bd = y
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	bk = bc
V:
	gF = m.G1
	if gF == 0 {
		goto W
	}
X:
	g = bk
	h = bd
a:
	gG = m.G1
	if gG == 0 {
		goto Y
	}
	cD = h
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
ab:
	hc = m.G1
	if hc == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
u:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 44
	cL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cM
	ay = cW
	az = cN
	aA = cO
	i = cP
	bq = cQ
	br = cR
	aB = cS
	aC = cT
	aD = cU
	V = cV
	goto v
b:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = H
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 44
	m.StepsLeft = b
	return
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	l = c3
	goto x
y:
	c5 = m.G0
	W = c5 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = aA
	bs = 16838055
	c6 = base.B2i32(base.I32_popcnt(c) != 1)
	if base.I32_popcnt(c) != 1 {
		aE = bs
		aF = c6
		aG = aC
		goto h
	}
	I = base.I32_ctz(c)
	bt = base.B2i32(16 < uint32(I))
	if 16 < uint32(I) {
		aE = bs
		aF = I
		aG = bt
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[125])))
	aE = c7
	aF = I
	aG = bt
h:
	X = aE
	d = W
	aH = aF
	Y = aG
	goto z
A:
	Z = 0
	c9 = m.G1
	if c9 == 2 {
		goto ae
	}
	ab = X
	aI = Z
	aJ = Z
	aK = Z
af:
	di = m.G1
	if di == 2 {
		goto ag
	}
	aL = Z
ah:
	dp = m.G1
	if dp == 0 {
		goto ai
	}
	ac = ab
aj:
	dr = m.G1
	bv = 0
	if base.B2i32(dr == bv)|base.B2i32(aL == bv) != 0 {
		goto ak
	}
al:
	dt = m.G1
	if dt == 0 {
		goto am
	}
	J = ac
an:
	du = m.G1
	if du == 0 {
		goto ao
	}
	aM = aI
	aN = aJ
	aO = aK
ap:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aL == 1) != 0 {
		goto aq
	}
	by = J
ar:
	dB = m.G1
	if dB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		z = c
		A = X
		B = i
		C = aH
		D = aB
		E = Y
		F = aD
		G = V
		H = 0
		goto b
	}
	n = bE
	goto B
ae:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = de
	aI = dh
	aJ = df
	aK = dg
	goto af
j:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bD
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bE = 0
	goto i
ag:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aL = do
	goto ah
ai:
	if ab != 0 {
		J = ab
		goto an
	}
	dq = *(*int32)(unsafe.Add(a, _consts[63]))
	ac = dq
	goto aj
ak:
	bw = 0
	m.StepsLeft = b - 1
	Fn4979(m, ac, 16846331, bw)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bz = ac
		bA = aI
		bB = aJ
		bC = aK
		bD = bw
		goto j
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dw = Fn12614(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aM = dw
	aN = dx
	aO = dv
	goto ap
aq:
	m.StepsLeft = b - 1
	dz = Fn9412(m, aO, J, aM, aN)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		bz = J
		bA = aM
		bB = aN
		bC = aO
		bD = bx
		goto j
	}
	by = dz
	goto ar
as:
	bE = by
	goto i
C:
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	bF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	dO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bG = dN + dO<<2
	if uint32(bF) < uint32(bG) {
		goto at
	}
au:
	bI = 0
av:
	s = bI
	j = K
	goto D
at:
	ae = bF
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ&128 == 0 {
		goto ax
	}
	bH = ae + 28
	if uint32(bH) < uint32(bG) {
		ae = bH
		goto aw
	}
	goto au
ax:
	bI = ae
	goto av
E:
	if s == 0 {
		goto ay
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dS = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	t = *(*int32)(unsafe.Add(a, uint32(dS+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == bJ {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	if bL&31 == 5 {
		bN = t
		goto az
	}
k:
	if bL&8192 != 0 {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(t+20)))
	bM = dT
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dU
az:
	L = bN
	u = bK
	v = base.B2i32(c&266 == bJ)
	goto F
ay:
	o = 2
	R = Y
	S = V
	p = 0
	goto g
aA:
	bM = t + 12
	goto aB
G:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(l == 1) != 0 {
		goto aC
	}
	aS = s
aD:
	es = m.G1
	if es == 0 {
		o = L
		R = u
		S = v
		p = aS >> 1
		goto g
	}
	ag = aS
	goto H
aC:
	dX = m.G1
	if dX == 2 {
		goto aE
	}
	aP = u
aF:
	d4 = m.G1
	if d4 == 2 {
		goto aG
	}
	bP = 0
aH:
	eb = m.G1
	if eb == 0 {
		goto aI
	}
	af = aP
aJ:
	ed = m.G1
	bR = 0
	if base.B2i32(ed == bR)|base.B2i32(bP == bR) != 0 {
		goto aK
	}
	bS = af
aL:
	eg = m.G1
	if eg == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = 1
	er = m.G1
	if er == bU {
		z = c
		A = s
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = bU
		goto b
	}
	aS = aR
	goto aD
aE:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aP = d3
	goto aF
aN:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bT
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = af
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bT
	aR = 0
	goto d
aG:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bP = ea
	goto aH
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec+36)))
	if !(0 <= aQ+1073741824) {
		af = aQ
		goto aJ
	}
	bQ = 1
	aR = aQ<<(uint(bQ)%32) | bQ
	goto d
aK:
	m.StepsLeft = b - 1
	ee = Fn4138(m, af)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aN
	}
	bS = ee
	goto aL
aM:
	aR = bS
	goto d
I:
	ah = 0
	eu = m.G1
	if eu == 2 {
		goto aO
	}
	N = ag
	bV = ah
	bW = ah
aP:
	eC = m.G1
	if eC == 2 {
		goto aQ
	}
	aU = ah
aR:
	eJ = m.G1
	if eJ == 0 {
		goto aS
	}
	ai = bV
	aV = bW
aT:
	eM = m.G1
	if eM == 0 {
		goto aU
	}
	w = N
	x = ai
	O = aV
	bX = ah
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	P = x
	bZ = bX
aX:
	eT = m.G1
	if eT == 0 {
		goto aY
	}
	ak = w
aZ:
	eU = m.G1
	b0 = 0
	if base.B2i32(eU == b0)|base.B2i32(aU == b0) != 0 {
		goto a0
	}
	aW = P
a1:
	eX = m.G1
	if eX == 0 {
		Q = aW
		goto l
	}
	b1 = ak
	aX = aW
a2:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aU == 1) != 0 {
		goto a3
	}
	b3 = aX
a4:
	Q = b3
l:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	b4 = Q
a6:
	aY = b4
a7:
	e3 = m.G1
	if e3 == 0 {
		goto a8
	}
	b5 = aY
a9:
	al = b5
e:
	e5 = m.G1
	if e5 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		z = c
		A = ag
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = 2
		goto b
	}
	ca = b9
	goto J
aO:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 12
	ey = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	eA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	N = ez
	bV = eA
	bW = eB
	goto aP
n:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b8
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b6
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = O
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	b9 = 0
	goto m
aQ:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aU = eI
	goto aR
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(N+16)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	ai = 0
	aV = eL & 128
	goto aT
aU:
	if aV != 0 {
		al = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N+8)))
	eN = base.B2i32(aj == 0)
	if aj == 0 {
		al = ai
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	w = eP
	x = eO
	O = aj
	bX = eN
	goto aV
aW:
	if w != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(x)))
		P = bY
		bZ = base.B2i32(bY == w)
		goto aX
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(x+84))))
	if eR&31 == 0 {
		aY = x
		goto a7
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x+36)))
	Q = eS
	goto l
aY:
	if bZ != 0 {
		b1 = w
		aX = P
		goto a2
	}
	ak = (w - P) >> 2
	goto aZ
a0:
	m.StepsLeft = b - 1
	eV = Fn7063(m, O, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		b6 = ak
		b7 = P
		b8 = 0
		goto n
	}
	aW = eV
	goto a1
a3:
	m.StepsLeft = b - 1
	eZ = Fn7061(m, O, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e0 = m.G1
	if e0 == b2 {
		b6 = b1
		b7 = aX
		b8 = b2
		goto n
	}
	b3 = eZ
	goto a4
a5:
	if Q != 0 {
		al = Q
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b4 = e2
	goto a6
a8:
	e4 = *(*int32)(unsafe.Add(a, uint32(aY+36)))
	b5 = e4
	goto a9
ba:
	b9 = al
	goto m
K:
	if i == 0 {
		goto bb
	}
	T = i
bc:
	if T&3 != 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if fr&31 != 28 {
		goto o
	}
	cf = 4
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(cf+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	ao = base.B2i32(p+1073741824 < 0)
	goto L
bb:
	cb = d + 28
	cc = d + 24
	fh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fi&2 == 0 {
		goto be
	}
	cd = a0
bf:
	am = *(*int32)(unsafe.Add(a, uint32(cd-8)))
	if am == 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fm)>>12)&31 - 2 {
	case 0:
		goto bg
	default:
	case 4:
		an = am
		goto f
	}
c:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ce == 0 {
		goto p
	}
	T = ce
	goto bc
f:
	if cb != 0 {
		goto bh
	}
bi:
	if cc == 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fq
	goto c
be:
	a1 = a0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	if a2 != 0 {
		goto bk
	}
bl:
	fk = *(*int32)(unsafe.Add(a, uint32(a1-4)))
	a3 = fk & -4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fl&2 == 0 {
		a1 = a3
		goto bj
	}
	cd = a3
	goto bf
bk:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fj&126976 == 24576 {
		an = a2
		goto f
	}
	goto bl
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a4 == 0 {
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fn&126976 != 24576 {
		goto c
	}
	an = a4
	goto f
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+32)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = fp
	goto bi
o:
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if fs&8223 != 8194 {
		goto p
	}
	cf = 68
	goto bd
M:
	cg = 1
	ch = p << (uint(cg) % 32)
	cs = ch
	ba = ch | cg
	goto P
N:
	a5 = 0
	fw = m.G1
	if fw == 2 {
		goto bm
	}
	U = p
	ci = a5
	cj = a5
bn:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	ck = a5
bp:
	fL = m.G1
	if fL == 0 {
		goto bq
	}
	ap = ci
	aq = cj
br:
	fN = m.G1
	cm = 0
	if base.B2i32(fN == cm)|base.B2i32(ck == cm) != 0 {
		goto bs
	}
	q = ap
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f1 = m.G1
	if f1 == 1 {
		z = c
		A = p
		B = ao
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 3
		goto b
	}
	cr = cq
	goto O
bm:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	fC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	U = fB
	ci = fC
	cj = fD
	goto bn
bv:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = aq
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cq = 0
	goto q
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ck = fK
	goto bp
bq:
	cl = U >> 31
	fM = *(*int32)(unsafe.Add(a, _consts[66]))
	ap = fM
	aq = cl ^ U - cl
	goto br
bs:
	a7 = 1
	m.StepsLeft = b - 1
	fO = Fn4117(m, ap, a7, a7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == a7 {
		goto bv
	}
	q = fO
	goto bt
bu:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8&16384 != 0 {
		goto bw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aq
	co = a8
	cp = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cp
	if U < 0 {
		goto by
	}
bz:
	cq = q
	goto q
bw:
	cn = a8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	co = cn
	cp = aq
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(q))) = co & -8193
	goto bz
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar == 0 {
		as = 2
		goto r
	}
	if ar&1 != 0 {
		as = ar<<8 | 14
		goto r
	}
	m.StepsLeft = b - 1
	f3 = Fn9892(m, ar)
	a = m.M
	b = m.StepsLeft
	as = f3
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = base.B2i32(c == 64)
	y = as
	goto R
S:
	if at != 0 {
		g = c
		h = y
		goto a
	}
	if c == 32 {
		g = c
		h = y
		goto a
	}
	if az == 0 {
		g = c
		h = y
		goto a
	}
	if o == 2 {
		g = c
		h = y
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if f6&128 != 0 {
		g = c
		h = bb
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if r == 0 {
		g = c
		h = r
		goto a
	}
	if r&3 != 0 {
		g = c
		h = r
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = base.B2i32(ct&127007 != 28698)
	if ct&127007 != 28698 {
		g = cu
		h = r
		goto a
	}
	bc = cu
	bd = r
	goto T
U:
	au = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	cv = au
	cw = au
	cx = au
bB:
	gg = m.G1
	if gg == 2 {
		goto bC
	}
	cy = au
bD:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	av = cv
	bh = cw
	bi = cx
bF:
	gr = m.G1
	cz = 0
	if base.B2i32(gr == cz)|base.B2i32(cy == cz) != 0 {
		goto bG
	}
	cA = av
bH:
	gu = m.G1
	if gu == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gE = m.G1
	if gE == 1 {
		z = bc
		A = at
		B = bd
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 4
		goto b
	}
	bk = cB
	goto V
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 12
	gc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	ge = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cv = gf
	cw = gd
	cx = ge
	goto bB
bJ:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	cB = 0
	goto s
bC:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cy = gm
	goto bD
bE:
	gp = m.G0
	bf = gp - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	bg = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	gq = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	av = bg
	bh = bf
	bi = gq
	goto bF
bG:
	m.StepsLeft = b - 1
	gs = Fn11050(m, av, bi)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bJ
	}
	cA = gs
	goto bH
bI:
	m.G0 = bh + 16
	cB = cA
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	goto X
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bl != 0 {
		goto bK
	}
	cC = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cC
	cD = bl
	goto Z
bK:
	cC = bl
	goto bL
aa:
	cE = 2
	gI = m.G1
	if gI == cE {
		goto bM
	}
	bm = ay
	bn = 6
	bo = d
	bp = cE
bN:
	gR = m.G1
	gS = m.G1
	if gS == 2 {
		goto bO
	}
	cF = 0
bP:
	if base.B2i32(gR == 0)|base.B2i32(cF == 0) != 0 {
		goto bQ
	}
bR:
	g1 = m.G1
	if g1 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hb = m.G1
	if hb == 1 {
		z = g
		A = at
		B = cD
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 5
		goto b
	}
	goto ab
bM:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bm = gN
	bn = gO
	bo = gP
	bp = gQ
	goto bN
bS:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cG
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bp
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	goto t
bO:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cF = gY
	goto bP
bQ:
	cG = 0
	m.StepsLeft = b - 1
	gZ = Fn7997(m, bm, bn, bo, bp, cG)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bS
	}
	goto bR
ac:
	m.G0 = d + 32
	goto ad
}
func Fn11588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, az, aA, aB, aC, aD, k, aE, aF, aG, aH, b, d, l, E, aI int32
	var aJ, aK, aL, aM, aN, aO, s, aP, aQ, n, aR, F, t, G, H, aS int32
	var I, u, aT, J, aU, K, aV, L, aW, N, v, aX, O, aY, P, aZ int32
	var Q, a0, w, f, a1, a2, a3, a4, a5, R, a6, a7, a8, a9, S, ba int32
	var bb, bc, bd, T, g, be, bf, bg, bh, U, bi, bj, bk, bl, V, bm int32
	var bn, h, W, bo, bp, X, Y, bq, br, Z, aa, bs, bt, bu, bv, bw int32
	var bx, by, ab, bz, bA, bB, bC, bD, bE, bF, ac, bG, bH, i, x, bI int32
	var ad, bJ, bK, bL, bM, bN, bO, bP, bQ, ae, bR, bS, bT, bU, bV, bW int32
	var bX, bY, y, bZ, b0, b1, b2, b3, af, b4, b5, z, o, b6, b7, b8 int32
	var b9, ca, cb, cc, ag, cd, ah, ce, ai, aj, ak, A, B, al, am, C int32
	var an, p, ao, ap, aq, cf, ar, cg, ch, j, ci, as, cj, ck, at, au int32
	var cl, cm, cn, co, cp, cq, av, cr, cs, ct, q, aw, cu, ax, e, cv int32
	var ay, cw, cx, cy, cz, cA, cB, r, cC, cD, cE int32
	_, _, _ = aT, aX, bJ
	D = 0
	az = m.G1
	if az == 2 {
		goto q
	}
	b = l1
	d = l2
	l = l3
	E = D
r:
	aI = m.G1
	if aI == 2 {
		goto s
	}
	s = D
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	n = E
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
x:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(s == Z) != 0 {
		goto y
	}
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(s == 1) != 0 {
		goto C
	}
	ax = n
D:
	e = ax
b:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = aE
	d = aF
	l = aG
	E = aH
	goto r
j:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	m.StepsLeft = c
	return 0
s:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = aO
	goto t
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	n = aQ
	goto v
w:
	switch n {
	case 0, 1:
		goto F
	case 2:
		goto B
	case 3:
		goto G
	case 4:
		goto H
	case 5, 7, 8, 9, 10, 11, 12:
		goto I
	case 6:
		goto J
	default:
	}
	goto x
I:
	if d <= 0 {
		goto K
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c
	return base.B2i32(uint32((bq-65)&255) < 26)
J:
	w = 0
	if d <= w {
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= f {
		T = 1
		goto k
	}
	if d == 1 {
		goto g
	}
	if 29 < uint32((f+62)&255) {
		goto g
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -64 <= a1 {
		goto g
	}
	g = 2
c:
	switch g {
	case 0:
		e = w
		goto b
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	default:
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	V = bk&15<<16 | bl&63<<10 + 65536
	if 130047 < uint32(V) {
		e = w
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	h = bm&63 | bn&15<<6 | V
h:
	W = 3
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8))+uint32(_consts[126]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(W)%32))&31|bo<<5)+uint32(_consts[127]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|bp<<(uint(W)%32))+uint32(_consts[128]))))
	Y = 4
	m.StepsLeft = c
	return base.B2i32(uint32(int32(uint32(X&240)>>(uint(Y)%32))) <= uint32(l)) & int32(uint32(X&Y)>>2)
H:
	if d <= 0 {
		goto O
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = base.I32_extend8_s(N)
	if 0 <= v {
		goto P
	}
	aX = base.B2i32(d == 1)
	if d == 1 {
		goto l
	}
	if v != -126 {
		goto l
	}
	O = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	if 26 <= uint32((aY-96)&255) {
		goto d
	}
	e = O
	goto b
G:
	if d <= 0 {
		goto Q
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.I32_extend8_s(I)
	if 0 <= u {
		goto R
	}
	aT = base.B2i32(d == 1)
	if d == 1 {
		goto m
	}
	if u != -93 {
		goto m
	}
	J = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	if 26 <= uint32((aU+63)&255) {
		goto e
	}
	e = J
	goto b
F:
	if d <= 0 {
		goto S
	}
	F = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.I32_extend8_s(t)
	if F <= G {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 0 {
		e = F
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t-128)>>3)+H))))
	m.StepsLeft = c
	return int32(uint32(aS)>>(uint(t&7)%32)) & 1
S:
	m.StepsLeft = c
	return 0
T:
	m.StepsLeft = c
	return base.B2i32(uint32((G-65)&255) < 26)
Q:
	m.StepsLeft = c
	return 0
R:
	m.StepsLeft = c
	return base.B2i32(uint32((u-65)&255) < 26)
e:
	m.StepsLeft = c
	return 0
m:
	if d == 1 {
		goto e
	}
	switch I - 166 {
	case 0:
		goto U
	case 1:
	default:
		goto e
	}
	L = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+L))))
	if uint32((aW+95)&255) < 33 {
		e = L
		goto b
	}
	goto e
U:
	K = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	if 24 <= uint32((aV+95)&255) {
		goto e
	}
	e = K
	goto b
O:
	m.StepsLeft = c
	return 0
P:
	m.StepsLeft = c
	return base.B2i32(uint32((v-65)&255) < 26)
d:
	m.StepsLeft = c
	return 0
l:
	if d == 1 {
		goto d
	}
	switch N - 131 {
	case 0:
		goto V
	case 1:
	default:
		goto d
	}
	Q = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	if uint32((a0+-64)&255) < 33 {
		e = Q
		goto b
	}
	goto d
V:
	P = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	if 24 <= uint32((aZ+97)&255) {
		goto d
	}
	e = P
	goto b
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	U = 63
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = bh&U | (bi&U<<6 | bj&15<<12)
	goto h
M:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = bf&63 | bg&31<<6
	goto h
L:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = be
	goto h
k:
	g = T
	goto c
a:
	T = 0
	goto k
g:
	if uint32(d) < 3 {
		goto a
	}
	if f == -32 {
		goto W
	}
	if uint32((f+31)&255) <= 11 {
		goto X
	}
	if f != -19 {
		goto i
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -97 < R {
		goto n
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a6 {
		goto n
	}
	g = 3
	goto c
W:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if a2&224 != 160 {
		goto a
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a3 {
		goto a
	}
	g = 3
	goto c
o:
	if S&240 != 160 {
		goto a
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < ba {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if bb != 237 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if bc&240 != 176 {
		goto a
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	if -64 <= bd {
		goto a
	}
	g = 6
	goto c
n:
	if uint32(d) < 6 {
		goto a
	}
	S = R
	goto o
i:
	if f&-2 == -18 {
		goto Y
	}
	if uint32(d) < 6 {
		goto a
	}
	if f != -19 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	S = a9
	goto o
X:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a4 {
		goto i
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a5 {
		goto i
	}
	g = 3
	goto c
Y:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a7 {
		goto a
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a8 {
		goto a
	}
	g = 3
	goto c
K:
	m.StepsLeft = c
	return 0
y:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	ab = aa
aa:
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	ac = aa
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
	x = ab
ae:
	bI = m.G1
	ad = 0
	if base.B2i32(bI == ad)|base.B2i32(ac == ad) != 0 {
		goto af
	}
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
ai:
	bW = m.G1
	if bW == 1 {
		ay = 0
		goto j
	}
	goto z
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto aa
aj:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ae
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ae
	goto ai
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto ac
ad:
	bH = m.G0
	i = bH - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1038
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16832121
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16909979
	*(*int32)(unsafe.Add(a, uint32(i))) = 16984142
	x = i
	goto ae
af:
	m.StepsLeft = c - 1
	bJ = Fn12569(m, 20085776, 17012994, x)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aj
	}
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto ak
	}
	z = l
	o = y
al:
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	ag = y
an:
	cd = m.G1
	if cd != 0 {
		goto ao
	}
	ah = base.B2i32(d == 0)
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
ar:
	cf = m.G1
	ar = 0
	if base.B2i32(cf == ar)|base.B2i32(ag == ar) != 0 {
		goto as
	}
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	j = o
p:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = 1
	cu = m.G1
	if cu == aw {
		ay = aw
		goto j
	}
	ax = q
	goto D
ak:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = b4
	o = b5
	goto al
aw:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(av))) = z
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = o
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	q = 0
	goto f
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ag = cc
	goto an
ao:
	ah = y
	goto ap
aq:
	if ah == 0 {
		goto ax
	}
ay:
	q = 0
	goto f
ax:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= ai {
		goto az
	}
	if d < 0 {
		goto ar
	}
	aj = 4
	if uint32(aj) <= uint32(d) {
		goto aA
	}
	ak = d
aB:
	A = b
	B = 0
	al = o
	am = ak
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))))
	if B != 0 {
		goto aD
	}
	p = C & int32(base.Ui32(int32(255))>>(uint(an)%32))
aE:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+B<<4)+uint32(_consts[130]))))
	if ao == 0 {
		goto aF
	}
	ap = 1
	aq = am - ap
	if aq != 0 {
		A = A + ap
		B = ao
		al = p
		am = aq
		goto aC
	}
	j = 0
	goto p
az:
	q = base.B2i32(uint32((ai-65)&255) < 26)
	goto f
aA:
	ak = aj
	goto aB
aF:
	if uint32(p) <= 130047 {
		j = p
		goto p
	}
	goto ay
aD:
	p = C&63 | al<<6
	goto aE
as:
	m.StepsLeft = c - 1
	Fn12479(m, 16953084, 16909979, 335, 16789115)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	as = 3
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>8))+uint32(_consts[126]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(as)%32))&31|cj<<5)+uint32(_consts[127]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j&7|ck<<(uint(as)%32))+uint32(_consts[128]))))
	au = 4
	q = base.B2i32(uint32(int32(uint32(at&240)>>(uint(au)%32))) <= uint32(z)) & int32(uint32(at&au)>>2)
	goto f
E:
	m.StepsLeft = c
	return e
}
func Fn11736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 20
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn11503(m, g, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 128
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cp, cq, cr, cs, ct, f, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, d, k, I, g, c, J, bk, bl, R, al, S, cF, cG, cH int32
	var cI, cJ, cK, cL, t, cM, cN, bm, K, e, cO, T, am, an, ao, bn int32
	var cP, U, bo, bp, bq, ap, V, br, aq, cQ, ar, cR, L, as, W, at int32
	var bs, au, cS, bt, X, l, h, N, j, n, cT, bu, cU, cV, av, cW int32
	var cX, Y, u, cY, O, cZ, c0, c1, c2, c3, o, c4, c5, c6, c7, c8 int32
	var c9, da, db, P, Z, aa, aw, bv, bw, bx, by, dc, dd, de, df, dg int32
	var dh, di, bz, dj, ax, bA, dk, dl, dm, dn, do, ab, ac, ay, az, aA int32
	var aB, dp, bB, dq, dr, aC, ds, aD, aE, dt, bC, du, dv, dw, dx, dy int32
	var dz, p, dA, dB, dC, bD, dD, dE, bE, ad, dF, aF, dG, dH, dI, ae int32
	var aG, af, bF, dJ, aH, q, aI, bG, bH, ag, Q, ah, bI, bJ, bK, bL int32
	var aJ, bM, aK, bN, bO, bP, bQ, ai, aj, aL, aM, bR, bS, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, dK, aV, aW, aX, aY, aZ, a0, a1, a2, dL, bT int32
	var dM, dN, dO, dP, dQ, dR, dS, bU, dT, dU, dV, dW, dX, dY, dZ, bV int32
	var d0, d1, v, a3, d2, bW, d3, d4, d5, d6, d7, d8, d9, ea, bX, eb int32
	var ec, ed, ee, ef, eg, eh, a4, a5, a6, a7, a8, a9, ba, bb, ei, bY int32
	var ej, ek, el, em, en, eo, ep, bZ, eq, er, es, et, eu, ev, ew, b0 int32
	var ex, ey, w, bc, ez, b1, eA, eB, eC, eD, eE, eF, eG, eH, b2, eI int32
	var eJ, eK, eL, eM, eN, eO, b3, b4, b5, b6, b7, b8, b9, ca, eP, cb int32
	var eQ, eR, eS, eT, eU, eV, eW, cc, eX, eY, eZ, e0, e1, e2, e3, cd int32
	var e4, e5, x, bd, e6, ce, e7, e8, e9, fa, fb, fc, fd, fe, cf, ff int32
	var fg, fh, fi, fj, fk, fl, y, z, A, B, C, D, E, F, G, fm int32
	var fn, fo, fp, fq, fr, i, fs, ft, fu int32
	var fv, be, cg, ch, fw, ci, cj, ak, bf, r, fx, fy, ck, fz, fA, cl int64
	var cm, fB, fC, cn, fD, bg, bh, bi, bj, co, H int64
	_, _, _ = d3, eA, e7
	s = 0
	cp = m.G1
	if cp == 2 {
		goto f
	}
	d = l0
	k = l1
	I = l2
	g = l3
	c = l4
	J = s
	bk = s
	bl = s
	be = 0
	R = s
	al = s
	S = s
g:
	cF = m.G1
	if cF == 2 {
		goto h
	}
	t = s
i:
	cM = m.G1
	if cM == 0 {
		goto j
	}
	K = bk
	e = bl
k:
	cO = m.G1
	if cO == 0 {
		goto l
	}
	X = k
	l = J
	h = K
	r = be
	N = R
	j = al
	n = S
m:
	cT = m.G1
	bu = 0
	if base.B2i32(cT == bu)|base.B2i32(t == bu) != 0 {
		goto n
	}
o:
	cV = m.G1
	if cV == 0 {
		goto p
	}
	Y = X
	u = N
q:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	dE = m.G1
	if dE == 0 {
		goto t
	}
	aF = Y
u:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(t == 2) != 0 {
		goto v
	}
w:
	dI = m.G1
	if dI == 0 {
		goto x
	}
y:
	aN = aF
	aO = g
	aP = c
	aQ = l
	aR = h
	bh = r
	aS = u
	aT = j
	aU = n
c:
	dK = m.G1
	if dK == 0 {
		goto z
	}
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	bi = bh
	a0 = aS
	a1 = aT
	a2 = aU
A:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(t == 3) != 0 {
		goto B
	}
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	bj = bi
	a9 = a0
	ba = a1
	bb = a2
E:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(t == 4) != 0 {
		goto F
	}
G:
	eO = m.G1
	if eO == 0 {
		goto H
	}
	b3 = a4
	b4 = a5
	b5 = a6
	b6 = a7
	b7 = a8
	co = bj
	b8 = a9
	b9 = ba
	ca = bb
I:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(t == 5) != 0 {
		goto J
	}
K:
	fl = m.G1
	if fl == 0 {
		goto L
	}
	m.StepsLeft = b
	return
f:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 52
	ct = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	d = cu
	k = cv
	I = cw
	g = cx
	c = cy
	J = cE
	bk = cz
	bl = cA
	be = fv
	R = cB
	al = cC
	S = cD
	goto g
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = G
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = B
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 52
	m.StepsLeft = b
	return
h:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	t = cL
	goto i
j:
	cN = m.G0
	bm = cN - 16
	m.G0 = bm
	K = base.B2i32(224 < uint32(k))
	e = bm
	goto k
l:
	if K == 0 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	bf = base.I64_extend_i32_u(k)
	as = 63 - base.I32_wrap_i64(base.I64_clz(bf-1))
	W = int32(1) << (uint(as) % 32)
	at = k - W
	bs = 2
	au = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(at)*30618)>>15)) + bs
	cS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((cS-L)>>(uint(bs)%32)) < uint32(au) {
		aV = at
		aW = g
		aX = c
		aY = J
		aZ = L
		bi = bf
		a0 = au
		a1 = as
		a2 = W
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	bt = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = L + au<<(uint(bt)%32)
	X = at
	l = W<<(uint(bt)%32) + I
	h = L
	r = bf
	N = e + 8
	j = as
	n = W
	goto m
M:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if k == T {
		aN = k
		aO = g
		aP = T
		aQ = J
		aR = K
		bh = be
		aS = R
		aT = al
		aU = S
		goto c
	}
	am = d + 4
	an = k
	ao = T
	bn = K
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(an<<2+I-4))))
	if ao == 0 {
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	U = cP
	bo = 0
	ch = cg
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	ci = fw*1000000000 + ch
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(ci)
	bp = U + 4
	cj = int64(uint64(ci) >> 32)
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bo + 1
	if uint32(ap) < uint32(bq) {
		U = bp
		bo = ap
		ch = cj
		goto P
	}
	V = bq
	br = bp
	aq = ap
	ak = cj
Q:
	if ak != 0 {
		goto R
	}
S:
	ar = an - 1
	if ar == 0 {
		aN = ar
		aO = V
		aP = br
		aQ = J
		aR = aq
		bh = ak
		aS = R
		aT = am
		aU = S
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	an = ar
	ao = cR
	bn = aq
	goto N
O:
	V = 0
	br = ao
	aq = bn
	ak = cg
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*uint32)(unsafe.Add(a, uint32(cQ+V<<2))) = uint32(ak)
	goto S
n:
	m.StepsLeft = b - 1
	Fn11845(m, N, X, l, g, c)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		y = X
		z = g
		A = c
		B = l
		C = h
		H = r
		D = N
		E = j
		F = n
		G = 0
		goto a
	}
	goto o
p:
	av = g + j<<3
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(r*30618)>>15))+2) < uint32(cW+cX) {
		a4 = av
		a5 = g
		a6 = c
		a7 = l
		a8 = h
		bj = r
		a9 = N
		ba = j
		bb = n
		goto E
	}
	Y = av
	u = e + 8
	goto q
r:
	O = 0
	cZ = m.G1
	if cZ == 2 {
		goto T
	}
	P = d
	Z = u
	aa = Y
	aw = c
	bv = O
	bw = O
	bx = O
	by = O
U:
	dc = m.G1
	if dc == 2 {
		goto V
	}
	bz = O
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	ab = Z
	ac = aa
	ay = bv
	az = bw
	aA = bx
	aB = by
Y:
	dp = m.G1
	bB = 0
	if base.B2i32(dp == bB)|base.B2i32(bz == bB) != 0 {
		goto Z
	}
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
b:
	bD = 1
	dD = m.G1
	if dD == bD {
		y = Y
		z = g
		A = c
		B = l
		C = h
		H = r
		D = u
		E = j
		F = n
		G = bD
		goto a
	}
	goto s
T:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 32
	c3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	da = *(*int32)(unsafe.Add(a, uint32(o)+24))
	db = *(*int32)(unsafe.Add(a, uint32(o)+28))
	P = c4
	Z = c5
	aa = c6
	aw = c7
	bv = db
	bw = c8
	bx = c9
	by = da
	goto U
ac:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ay
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 32
	goto b
V:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bz = di
	goto W
X:
	ax = 4
	bA = P + ax
	dk = *(*int32)(unsafe.Add(a, uint32(bA)))
	dl = *(*int32)(unsafe.Add(a, uint32(Z+ax)))
	dm = *(*int32)(unsafe.Add(a, uint32(aa+ax)))
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = do
	ac = dn
	ay = dm
	az = bA
	aA = dk
	aB = dl
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn11839(m, aA, aB, ab, ay, ac, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto ac
	}
	goto aa
ab:
	aC = ab + ac
	if aC != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto b
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	aD = aC
	aE = ds + aC<<2 - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dt != 0 {
		goto ag
	}
	bC = aD - 1
	if bC != 0 {
		aD = bC
		aE = aE - 4
		goto af
	}
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bE = 2
	ad = base.I32_wrap_i64(int64(uint64(int64(30618)<<(uint(base.I64_extend_i32_u(j))%64))>>15)) + bE
	dF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((dF-h)>>(uint(bE)%32)) < uint32(ad) {
		b3 = ad
		b4 = g
		b5 = c
		b6 = l
		b7 = h
		co = r
		b8 = u
		b9 = j
		ca = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + ad<<2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	aF = ad
	goto u
v:
	m.StepsLeft = b - 1
	Fn11845(m, e, n, I, g, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		y = aF
		z = g
		A = c
		B = l
		C = h
		H = r
		D = u
		E = j
		F = n
		G = 2
		goto a
	}
	goto w
x:
	ae = 0
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(af) < uint32(aG) {
		goto ah
	}
	q = aG
	aI = af
ai:
	if q == 0 {
		goto d
	}
	bG = 4
	bH = *(*int32)(unsafe.Add(a, uint32(e+bG)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+bG)))
	if q != 1 {
		goto aj
	}
	bN = ae
	bO = ae
ak:
	bP = bO << 2
	bQ = ag + bP
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(bP+bH))))
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(bQ))))
	cn = fB + (fC + base.I64_extend_i32_u(bN))
	*(*uint32)(unsafe.Add(a, uint32(bQ))) = uint32(cn)
	ai = base.B2i32(4294967295 < uint64(cn))
al:
	if uint32(aI) <= uint32(q) {
		aM = ai
		goto e
	}
	if ai == 0 {
		aM = ai
		goto e
	}
	aj = ag + q<<2
	aL = q + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	bg = fD + 1
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(bg)
	if bg != 4294967296 {
		goto an
	}
	if uint32(aL) < uint32(aI) {
		aj = aj + 4
		aL = aL + 1
		goto am
	}
an:
	aM = base.B2i32(bg == 4294967296)
e:
	if aM == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + bS
	*(*int32)(unsafe.Add(a, uint32(ag+bR<<2))) = bS
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto y
ah:
	bF = (aG - af) << 2
	if bF != 0 {
		goto ao
	}
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	q = aH
	aI = aH
	goto ai
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	base.MemoryFill(m, dJ+af<<2, int32(0), bF)
	goto ap
aj:
	Q = ag
	ah = bH
	bI = ae
	bJ = ae
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	ck = fx + (fy + base.I64_extend_i32_u(bI))
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(ck)
	bK = 4
	bL = Q + bK
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bK))))
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	cl = 4294967295
	cm = fz + (fA + base.I64_extend_i32_u(base.B2i32(uint64(cl) < uint64(ck))))
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(cm)
	aJ = base.B2i32(uint64(cl) < uint64(cm))
	bM = 8
	aK = bJ + 2
	if q&-2 != aK {
		Q = Q + bM
		ah = ah + bM
		bI = aJ
		bJ = aK
		goto aq
	}
	if q&1 == 0 {
		ai = aJ
		goto al
	}
	bN = aJ
	bO = aK
	goto ak
z:
	m.G0 = e + 16
	m.StepsLeft = b
	return
B:
	bT = 0
	dM = m.G1
	if dM == 2 {
		goto ar
	}
	bU = bT
as:
	dT = m.G1
	if dT == 2 {
		goto at
	}
	bV = bT
au:
	d0 = m.G1
	if d0 == 0 {
		goto av
	}
	a3 = bU
aw:
	d2 = m.G1
	bW = 0
	if base.B2i32(d2 == bW)|base.B2i32(bV == bW) != 0 {
		goto ax
	}
ay:
	d5 = m.G1
	if d5 == 0 {
		goto az
	}
aA:
	eg = m.G1
	if eg == 1 {
		y = aV
		z = aW
		A = aX
		B = aY
		C = aZ
		H = bi
		D = a0
		E = a1
		F = a2
		G = 3
		goto a
	}
	goto C
ar:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bU = dS
	goto as
aB:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bX
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = a3
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bX
	goto aA
at:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bV = dZ
	goto au
av:
	d1 = m.G0
	v = d1 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16884110
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16859172
	*(*int32)(unsafe.Add(a, uint32(v))) = 16788971
	a3 = v
	goto aw
ax:
	m.StepsLeft = b - 1
	d3 = Fn12569(m, 20085776, 17012994, a3)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bY = 0
	ej = m.G1
	if ej == 2 {
		goto aC
	}
	bZ = bY
aD:
	eq = m.G1
	if eq == 2 {
		goto aE
	}
	b0 = bY
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
	bc = bZ
aH:
	ez = m.G1
	b1 = 0
	if base.B2i32(ez == b1)|base.B2i32(b0 == b1) != 0 {
		goto aI
	}
aJ:
	eC = m.G1
	if eC == 0 {
		goto aK
	}
aL:
	eN = m.G1
	if eN == 1 {
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		H = bj
		D = a9
		E = ba
		F = bb
		G = 4
		goto a
	}
	goto G
aC:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bZ = ep
	goto aD
aM:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + b2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bc
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + b2
	goto aL
aE:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	b0 = ew
	goto aF
aG:
	ey = m.G0
	w = ey - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 190
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16807762
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16909799
	*(*int32)(unsafe.Add(a, uint32(w))) = 16963128
	bc = w
	goto aH
aI:
	m.StepsLeft = b - 1
	eA = Fn12569(m, 20085776, 17012994, bc)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aM
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cb = 0
	eQ = m.G1
	if eQ == 2 {
		goto aN
	}
	cc = cb
aO:
	eX = m.G1
	if eX == 2 {
		goto aP
	}
	cd = cb
aQ:
	e4 = m.G1
	if e4 == 0 {
		goto aR
	}
	bd = cc
aS:
	e6 = m.G1
	ce = 0
	if base.B2i32(e6 == ce)|base.B2i32(cd == ce) != 0 {
		goto aT
	}
aU:
	e9 = m.G1
	if e9 == 0 {
		goto aV
	}
aW:
	fk = m.G1
	if fk == 1 {
		y = b3
		z = b4
		A = b5
		B = b6
		C = b7
		H = co
		D = b8
		E = b9
		F = ca
		G = 5
		goto a
	}
	goto K
aN:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	cc = eW
	goto aO
aX:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + cf
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bd
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + cf
	goto aW
aP:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cd = e3
	goto aQ
aR:
	e5 = m.G0
	x = e5 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16884110
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16859172
	*(*int32)(unsafe.Add(a, uint32(x))) = 16788971
	bd = x
	goto aS
aT:
	m.StepsLeft = b - 1
	e7 = Fn12569(m, 20085776, 17012994, bd)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto aX
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn12422(m)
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
func Fn12015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bz, bA, bB, bC, bD, k, bE, bF, bG, bH, bI, bJ, bK, bL, d int32
	var g, j, e, az, aA, aB, E, bM, bN, bO, bP, bQ, bR, bS, q, bT int32
	var bU, aC, bV, b, F, n, bW, aD, bX, bY, bZ, G, b0, r, T, H int32
	var o, aE, U, aF, aG, aH, aI, b1, aJ, aK, b2, V, aL, aM, aN, b3 int32
	var aO, b4, W, aP, aQ, b5, b6, b7, aR, aS, aT, b8, b9, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, I, J, K, L, N, O, P, ca, Q, cb int32
	var cc, cd, ce, cf, h, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, R int32
	var X, Y, Z, aa, ab, ac, ad, ae, a3, cq, cr, cs, ct, cu, cv, cw int32
	var a4, cx, a5, p, a6, cy, cz, af, a7, a8, S, cA, a9, cB, cC, ba int32
	var f, cD, cE, cF, cG, cH, cI, cJ, cK, i, cL, cM, cN, bb, bc, cO int32
	var ag, cP, ah, ai, aj, ak, al, am, an, cQ, bd, cR, cS, cT, cU, cV int32
	var cW, cX, be, cY, cZ, c0, c1, c2, c3, c4, bf, c5, c6, s, ao, c7 int32
	var bg, c8, c9, da, db, dc, dd, de, df, bh, dg, dh, di, dj, dk, dl int32
	var dm, ap, aq, ar, as, at, au, av, dn, bi, do, dp, dq, dr, ds, dt int32
	var du, bj, dv, dw, dx, dy, dz, dA, dB, bk, dC, dD, t, aw, dE, bl int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, bm, dN, dO, dP, dQ, dR, dS, dT int32
	var bn, bo, bp, bq, br, bs, bt, dU, bu, dV, dW, dX, dY, dZ, d0, d1 int32
	var bv, d2, d3, d4, d5, d6, d7, d8, bw, d9, ea, u, ax, eb, bx, ec int32
	var ed, ee, ef, eg, eh, ei, ej, by, ek, el, em, en, eo, ep, eq, w int32
	var x, y, z, A, B, C, D, er, es, et, eu, ev, ew, l, ex, ey int32
	var ez int32
	var ay, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	_, _, _ = c8, dF, ec
	v = 0
	bz = m.G1
	if bz == 2 {
		goto d
	}
	d = l0
	g = l1
	j = l2
	e = l3
	az = v
	aA = v
	aB = v
	E = v
e:
	bM = m.G1
	if bM == 2 {
		goto f
	}
	q = v
g:
	bT = m.G1
	if bT == 0 {
		goto h
	}
	b = az
	F = aA
	n = aB
i:
	bW = m.G1
	aD = 0
	if base.B2i32(bW == aD)|base.B2i32(q == aD) != 0 {
		goto j
	}
k:
	bY = m.G1
	if bY == 0 {
		goto l
	}
	G = F
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	I = d
	J = g
	K = j
	L = e
	N = G
	O = n
	P = E
o:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	ag = I
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
	ah = ag
	ai = J
	aj = K
	ak = L
	al = N
	am = O
	an = P
s:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	dm = m.G1
	if dm == 0 {
		goto v
	}
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	au = am
	av = an
w:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
	bn = ap
	bo = aq
	bp = ar
	bq = as
	br = at
	bs = au
	bt = av
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(q == 4) != 0 {
		goto B
	}
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = bE
	g = bL
	j = bF
	e = bG
	az = bH
	aA = bI
	aB = bJ
	E = bK
	goto e
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = D
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 32
	m.StepsLeft = c
	return 0
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = bS
	goto g
h:
	bU = m.G0
	aC = bU - 80
	m.G0 = aC
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	b = aC
	F = d + 156
	n = bV
	goto i
j:
	m.StepsLeft = c - 1
	Fn11612(m, F, n, g)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		w = d
		x = g
		y = j
		z = e
		A = F
		B = n
		C = E
		D = 0
		goto a
	}
	goto k
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	G = base.B2i32(bZ == 0)
	goto m
n:
	if G != 0 {
		ah = d
		ai = g
		aj = j
		ak = e
		al = G
		am = n
		an = E
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	r = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	T = base.I32_wrap_i64(ay)
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if H != 0 {
		goto E
	}
	aG = g
	aH = n
F:
	if j != 0 {
		goto G
	}
	aO = d + 28
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	W = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(r+T<<2-4)))
	aQ = 8
	b5 = *(*int32)(unsafe.Add(a, uint32(aP+aQ)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(b7+aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b6+(b5-aR))<<32 | base.I64_extend_i32_u(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aU = b8
	aV = aS
	aW = b9
	aX = W
I:
	aY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aZ = aU - aY
	a0 = aV
	a1 = aX
	a2 = aY - aW
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	eA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = eE
	I = b + 32
	J = b + 24
	K = a0
	L = b + 16
	N = b + 8
	O = a1
	P = H
	goto o
E:
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(T) < uint32(o) {
		ap = d
		aq = o
		ar = j
		as = e
		at = r
		au = n
		av = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if o != 0 {
		goto K
	}
	aE = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	U = T + (o ^ -1)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	if U != 0 {
		goto M
	}
	aF = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = o
	aH = U
	goto F
K:
	aE = r
	goto L
M:
	aF = r + o<<2 + 4
	goto N
G:
	if e == 0 {
		bn = d
		bo = aG
		bp = j
		bq = e
		br = r
		bs = aH
		bt = H
		goto A
	}
	aI = d + 28
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = 8
	b2 = *(*int32)(unsafe.Add(a, uint32(j+aK)))
	V = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2 - V
	aL = *(*int32)(unsafe.Add(a, uint32(e+aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aN = V - aM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aN) | base.I64_extend_i32_u(aL-V)<<32
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = aL
	aV = b3
	aW = aM
	aX = aJ
	goto I
H:
	aT = 0
	aZ = aT
	a0 = aS
	a1 = W
	a2 = aT
	goto J
p:
	Q = 0
	cb = m.G1
	if cb == 2 {
		goto O
	}
	R = K
	X = O
	Y = Q
	Z = I
	aa = J
	ab = P
	ac = L
	ad = N
	ae = b
	a3 = Q
P:
	cq = m.G1
	if cq == 2 {
		goto Q
	}
	a4 = Q
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	p = a3
	a6 = Q
T:
	cy = m.G1
	if cy == 0 {
		goto U
	}
V:
	cA = m.G1
	a9 = 0
	if base.B2i32(cA == a9)|base.B2i32(a4 == a9) != 0 {
		goto W
	}
	ba = p
X:
	f = ba
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = 1
	cO = m.G1
	if cO == bc {
		w = I
		x = J
		y = K
		z = L
		A = N
		B = O
		C = P
		D = bc
		goto a
	}
	ag = bb
	goto q
O:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+32))
	co = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = cg
	X = cp
	Y = ch
	Z = ci
	aa = cj
	ab = ck
	ac = cl
	ad = cm
	ae = cn
	a3 = co
	goto P
aa:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = p
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 40
	bb = 0
	goto b
Q:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a4 = cw
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	p = a5
	a6 = base.B2i32(a5 == 0)
	goto T
U:
	if a6 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p+4)))
	af = *(*int32)(unsafe.Add(a, uint32(p+8)))
	a7 = cz - af
	a8 = p + af
	S = (-12 - a8) & 3
	if uint32(a7) < uint32(S) {
		goto c
	}
	if !(uint32(a7-S) < 52) {
		*(*int32)(unsafe.Add(a, uint32(p+8))) = S + af + 52
		f = S + (a8 + 12)
		goto Y
	}
c:
	goto V
W:
	m.StepsLeft = c - 1
	cB = Fn11503(m, R, 52, 4)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aa
	}
	ba = cB
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Y)
	cE = 105
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cE)
	eF = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eJ
	bb = f
	goto b
r:
	m.G0 = b + 80
	m.StepsLeft = c
	return ag
t:
	bd = 0
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	be = bd
ac:
	cY = m.G1
	if cY == 2 {
		goto ad
	}
	bf = bd
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	ao = be
ag:
	c7 = m.G1
	bg = 0
	if base.B2i32(c7 == bg)|base.B2i32(bf == bg) != 0 {
		goto ah
	}
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
ak:
	dl = m.G1
	if dl == 1 {
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = 2
		goto a
	}
	goto u
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	be = cX
	goto ac
al:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + bh
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ao
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bh
	goto ak
ad:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bf = c4
	goto ae
af:
	c6 = m.G0
	s = c6 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 5708
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16870430
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(s))) = 16953022
	ao = s
	goto ag
ah:
	m.StepsLeft = c - 1
	c8 = Fn12569(m, 20085776, 17012994, ao)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bi = 0
	do = m.G1
	if do == 2 {
		goto am
	}
	bj = bi
an:
	dv = m.G1
	if dv == 2 {
		goto ao
	}
	bk = bi
ap:
	dC = m.G1
	if dC == 0 {
		goto aq
	}
	aw = bj
ar:
	dE = m.G1
	bl = 0
	if base.B2i32(dE == bl)|base.B2i32(bk == bl) != 0 {
		goto as
	}
at:
	dH = m.G1
	if dH == 0 {
		goto au
	}
av:
	dS = m.G1
	if dS == 1 {
		w = ap
		x = aq
		y = ar
		z = as
		A = at
		B = au
		C = av
		D = 3
		goto a
	}
	goto y
am:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bj = du
	goto an
aw:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bm
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aw
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bm
	goto av
ao:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bk = dB
	goto ap
aq:
	dD = m.G0
	t = dD - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 235
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16891590
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16859242
	*(*int32)(unsafe.Add(a, uint32(t))) = 16865242
	aw = t
	goto ar
as:
	m.StepsLeft = c - 1
	dF = Fn12569(m, 20085776, 17012994, aw)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bu = 0
	dV = m.G1
	if dV == 2 {
		goto ax
	}
	bv = bu
ay:
	d2 = m.G1
	if d2 == 2 {
		goto az
	}
	bw = bu
aA:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	ax = bv
aC:
	eb = m.G1
	bx = 0
	if base.B2i32(eb == bx)|base.B2i32(bw == bx) != 0 {
		goto aD
	}
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
aG:
	ep = m.G1
	if ep == 1 {
		w = bn
		x = bo
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		D = 4
		goto a
	}
	goto C
ax:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bv = d1
	goto ay
aH:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + by
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ax
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + by
	goto aG
az:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bw = d8
	goto aA
aB:
	ea = m.G0
	u = ea - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 5720
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16870430
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(u))) = 16973524
	ax = u
	goto aC
aD:
	m.StepsLeft = c - 1
	ec = Fn12569(m, 20085776, 17012994, ax)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aH
	}
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
