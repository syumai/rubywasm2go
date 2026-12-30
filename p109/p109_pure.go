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
	I = 25588736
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
	aI = Fn11093(m)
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
	bH = Fn5613(m, ae, ab, ac, I)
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
	if J == 25588736 {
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
	Fn5076(m, g, 25588736)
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
	Fn5606(m, c, B)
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
	Fn5606(m, c, C)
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
	Fn5606(m, c, D)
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
	Fn5606(m, c, E)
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
	Fn5606(m, c, F)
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
	Fn5606(m, c, x)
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
	Fn5606(m, c, G)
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
	Fn5077(m, c, 25258573)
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
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aA = Fn12690(m, 8)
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
	ab = Fn12690(m, 128)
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
	dk = Fn12676(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = dk + 1
	m.StepsLeft = b - 1
	t = Fn12689(m, aQ)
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
	dl = Fn12676(m, c)
	a = m.M
	b = m.StepsLeft
	aR = dl + 1
	m.StepsLeft = b - 1
	s = Fn12689(m, aR)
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
	aj = Fn12695(m, f, b9)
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
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 25254561
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(G))) = 25178575
	aW = G
	goto a4
a5:
	m.StepsLeft = b - 1
	dE = Fn12631(m, 28475104, 25402088, aW)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a9
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 25254561
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(H))) = 25358431
	aZ = H
	goto bf
bg:
	m.StepsLeft = b - 1
	eb = Fn12631(m, 28475104, 25402088, aZ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bk
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 25254561
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(I))) = 25269822
	a5 = I
	goto bq
br:
	m.StepsLeft = b - 1
	eI = Fn12631(m, 28475104, 25402088, a5)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bv
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 25254561
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(J))) = 25170867
	bb = J
	goto bB
bC:
	m.StepsLeft = b - 1
	ff = Fn12631(m, 28475104, 25402088, bb)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bG
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	Fn12693(m, K)
	a = m.M
	b = m.StepsLeft
	cG = bc
	goto T
bH:
	m.StepsLeft = b - 1
	Fn12693(m, N)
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
	Fn12693(m, cF)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn12693(m, cE)
	a = m.M
	b = m.StepsLeft
	goto bT
bL:
	m.StepsLeft = b - 1
	Fn12693(m, u)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn12693(m, L)
	a = m.M
	b = m.StepsLeft
	goto bO
U:
	m.G0 = Q + 16
	m.StepsLeft = b
	return aq
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ct = Fn7598(m, k, ad)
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
	cz = Fn7598(m, h, ag)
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
	cE = Fn7598(m, c, aj)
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
	cJ = Fn7407(m, h)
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
	cO = Fn7407(m, c)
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
	Fn5098(m, d, 25187701)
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
	ff = Fn4233(m, d)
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
	fg = Fn7645(m, d)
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
	Fn5098(m, d, 25187701)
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
	do = Fn7622(m, d, bF, 25187701, 3505)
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
	U = 25288944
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
	dX = Fn10976(m)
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
	d1 = Fn11098(m, aq)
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
	d6 = Fn5044(m, 0, ar, as, U, L)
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
	ec = Fn10953(m, aV, aW, bP, aX)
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
	es = Fn469(m, k, F, I, Y, at, av, aw, au, ax, ay)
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
	eN = Fn10800(m, aH, be, bf)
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
	Fn5210(m, bh)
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
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, br, b, e, d, az int32
	var t, bs, bt, bu, bv, bw, bx, by, f, bz, u, bA, v, bB, aA, O int32
	var aB, bC, bD, P, bE, aC, bF, w, Q, R, aD, bG, S, aE, T, aF int32
	var U, bH, bI, q, bJ, bK, aG, bL, bM, V, bN, W, X, Y, bO, aH int32
	var aI, Z, bP, aJ, aa, bQ, aK, bR, aL, bS, aM, aN, aO, aP, ab, l int32
	var bT, ac, aQ, ad, x, bU, aR, aS, ae, n, bV, af, bW, aT, bX, y int32
	var bY, bZ, ag, b0, b1, b2, z, b3, b4, aU, A, ah, b5, B, b6, ai int32
	var b7, b8, aj, b9, ca, aV, cb, ak, aW, al, cc, C, cd, am, ce, cf int32
	var D, cg, ch, aX, E, aY, aZ, an, ci, cj, ao, ck, F, a0, a1, ap int32
	var G, cl, cm, cn, H, co, cp, a2, a3, a4, cq, a5, cr, aq, I, cs int32
	var J, ar, as, a6, ct, at, a7, au, a8, av, cu, cv, r, cw, cx, a9 int32
	var cy, cz, K, ba, cA, L, bb, bc, aw, cB, ax, bd, cC, cD, ay, cE int32
	var be, bf, cF, bg, cG, bh, o, cH, g, h, i, j, k, cI, cJ, cK int32
	var cL, cM, cN, s, cO, cP, cQ int32
	N = 0
	bi = m.G1
	if bi == 2 {
		goto f
	}
	b = l0
	e = l1
	d = l2
	az = N
	t = N
g:
	bs = m.G1
	if bs == 2 {
		goto h
	}
	f = N
i:
	bz = m.G1
	if bz != 0 {
		goto j
	}
	u = base.B2i32(d == 0)
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	v = u
m:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(f == aA) != 0 {
		goto n
	}
	P = t
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	aJ = v
	aa = P
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	aM = e
	aN = aJ
	aO = aa
s:
	aP = aM
	ab = aN
	l = aO
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	ad = aP
	x = ab
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	ae = ad
	n = x
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	y = ae
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	ag = y
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	z = ag
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	aU = z
F:
	A = aU
	ah = n
c:
	b5 = m.G1
	if b5 != 0 {
		goto G
	}
	B = 0
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	aj = A
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	ak = aj
	aW = B
	al = l
L:
	cc = m.G1
	if cc != 0 {
		goto M
	}
	C = 0
N:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	D = d
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	aX = D
R:
	E = ak
	aY = aX
	aZ = C
	an = al
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	ao = aY
U:
	ck = m.G1
	if ck|ao == 0 {
		goto V
	}
	ap = ao
	G = aZ
W:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	H = ap
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	a2 = H
aa:
	a3 = a2
	a4 = G
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	aq = a3
	I = a4
ad:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	bc = aq
	aw = I
af:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ay = b
ah:
	cE = m.G1
	if cE == 0 {
		goto ai
	}
	be = ay
	bf = aw
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
al:
	bg = bf
am:
	cG = m.G1
	if cG != 0 {
		goto an
	}
	bh = 0
ao:
	o = bh
b:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = bn
	e = br
	d = bo
	az = bp
	t = bq
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = c
	return 0
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto i
j:
	u = az
	goto k
l:
	if u != 0 {
		aJ = u
		aa = t
		goto q
	}
	v = 0
	goto m
n:
	O = 1
	aB = 0
	m.StepsLeft = c - 1
	bC = Fn800(m, b, 25303317, O, O, aB)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == O {
		g = e
		h = d
		i = v
		j = t
		k = aB
		goto a
	}
	P = bC
	goto o
p:
	if P == 0 {
		o = v
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == bF {
		goto aq
	}
	W = aC
ar:
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = W + 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = 0
	if aH < X {
		goto as
	}
	aI = aH
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO + aI
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z + 1
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP == 8 {
		aP = e
		ab = Y
		l = Z
		goto t
	}
	E = e
	aY = d
	aZ = Y
	an = Z
	goto S
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c
	return 0
aq:
	w = b + 116
	Q = b + 124
	R = b + 120
	aD = 0
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = bG - S
	if 1073741822 < aE {
		V = aD
		goto d
	}
	T = 1
	aF = aE << (uint(T) % 32)
	if uint32(aF) <= uint32(T) {
		goto av
	}
	U = aF
aw:
	if S != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	bI = Fn12689(m, U)
	a = m.M
	c = m.StepsLeft
	q = bI
ay:
	if q == 0 {
		V = aD
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q + (bJ - bK)
	aG = 1
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q + (bL-bM)<<(uint(aG)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	V = aG
d:
	if V == 0 {
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	W = bN
	goto ar
av:
	U = T
	goto aw
ax:
	m.StepsLeft = c - 1
	bH = Fn12695(m, S, U)
	a = m.M
	c = m.StepsLeft
	q = bH
	goto ay
as:
	aI = X
	goto at
r:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = base.B2i32(aK != 8)
	if aK != 8 {
		ak = e
		aW = bR
		al = aa
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = aL
	aN = bS
	aO = aL - 1
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	ac = ab - 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	ad = aQ
	x = ac
	goto v
w:
	if d != 0 {
		A = ad
		ah = x
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = base.B2i32(aR == 0)
	if aR == 0 {
		A = aS
		ah = x
		goto c
	}
	ae = aS
	n = 0
	goto x
y:
	af = 0
	m.StepsLeft = c - 1
	bW = Fn800(m, b, 25348839, af, af, af)
	a = m.M
	c = m.StepsLeft
	aT = 1
	bX = m.G1
	if bX == aT {
		g = ae
		h = d
		i = n
		j = l
		k = aT
		goto a
	}
	y = bW
	goto z
A:
	bZ = base.B2i32(y == 0)
	if y == 0 {
		o = n
		goto b
	}
	ag = bZ
	goto B
C:
	m.StepsLeft = c - 1
	b1 = Fn799(m, b)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = ag
		h = d
		i = n
		j = l
		k = 2
		goto a
	}
	z = b1
	goto D
E:
	b4 = base.B2i32(z == 0)
	if z == 0 {
		o = n
		goto b
	}
	aU = b4
	goto F
G:
	B = ah
	goto H
I:
	ai = 0
	m.StepsLeft = c - 1
	b7 = Fn800(m, b, 25303277, ai, ai, ai)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = A
		h = d
		i = B
		j = l
		k = 3
		goto a
	}
	aj = b7
	goto J
K:
	if aj == 0 {
		o = B
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = ca - 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	m.StepsLeft = c
	return 1
M:
	C = aW
	goto N
O:
	am = 0
	m.StepsLeft = c - 1
	ce = Fn800(m, b, 25348839, am, am, am)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = ak
		h = d
		i = C
		j = al
		k = 4
		goto a
	}
	D = ce
	goto P
Q:
	ch = base.B2i32(D == 0)
	if D == 0 {
		o = C
		goto b
	}
	aX = ch
	goto R
T:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = cj
	goto U
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = base.B2i32(a0 <= F)
	if a0 <= F {
		a3 = a1
		a4 = F
		goto ab
	}
	ap = a1
	G = F
	goto W
X:
	m.StepsLeft = c - 1
	cm = Fn799(m, b)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = E
		h = ap
		i = G
		j = an
		k = 5
		goto a
	}
	H = cm
	goto Y
Z:
	cp = base.B2i32(H == 0)
	if H == 0 {
		bg = G
		goto am
	}
	a2 = cp
	goto aa
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = a5
	I = base.B2i32(a5 != cr)
	goto ad
ae:
	if I == 0 {
		goto az
	}
	L = aq
	bb = I
aA:
	*(*int32)(unsafe.Add(a, uint32(L))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 4
	bc = L
	aw = bb
	goto af
az:
	J = b + 84
	ar = b + 92
	as = b + 88
	a6 = 0
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = ct - at
	if 1073741822 < a7 {
		K = a6
		goto e
	}
	au = 1
	a8 = a7 << (uint(au) % 32)
	if uint32(a8) <= uint32(au) {
		goto aB
	}
	av = a8
aC:
	if at != 0 {
		goto aD
	}
	m.StepsLeft = c - 1
	cv = Fn12689(m, av)
	a = m.M
	c = m.StepsLeft
	r = cv
aE:
	if r == 0 {
		K = a6
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ar)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r + (cw - cx)
	a9 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(as))) = r + (cy-cz)<<(uint(a9)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	K = a9
e:
	ba = base.B2i32(K == 0)
	if K == 0 {
		be = b
		bf = ba
		goto aj
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	L = cA
	bb = ba
	goto aA
aB:
	av = au
	goto aC
aD:
	m.StepsLeft = c - 1
	cu = Fn12695(m, at, av)
	a = m.M
	c = m.StepsLeft
	r = cu
	goto aE
ag:
	ax = 0
	bd = 1
	m.StepsLeft = c - 1
	cC = Fn798(m, b, E, ax, bd, ax, ax)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == bd {
		g = E
		h = bc
		i = aw
		j = an
		k = 6
		goto a
	}
	ay = cC
	goto ah
ai:
	m.StepsLeft = c
	return ay
ak:
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	goto al
an:
	bh = bg
	goto ao
ap:
	m.StepsLeft = c
	return o
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = Fn12689(m, V)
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
	bH = Fn12695(m, T, V)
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
	bW = Fn799(m, b)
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
	ch = Fn12689(m, af)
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
	cg = Fn12695(m, ad, af)
	a = m.M
	c = m.StepsLeft
	s = cg
	goto ap
z:
	a8 = 0
	D = 1
	m.StepsLeft = c - 1
	co = Fn798(m, b, l, a8, a8, D, D)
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
	cu = Fn800(m, d, 25330921, am, 0, am)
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
	cB = Fn12689(m, au)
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
	cA = Fn12695(m, as, au)
	a = m.M
	c = m.StepsLeft
	u = cA
	goto av
M:
	ax = 0
	bj = 1
	m.StepsLeft = c - 1
	cI = Fn798(m, d, l, ax, ax, bj, ax)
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
func Fn1426(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25169237
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25369555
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
	aL = Fn12689(m, G)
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
	aK = Fn12695(m, p, G)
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
	ba = Fn12689(m, W)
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
	a9 = Fn12695(m, r, W)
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
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, Q, bB, q, r, R, S, T, s, U, V, W, X, Y, t int32
	var d, bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af, bJ int32
	var ag, bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, an, bR int32
	var u, ao, ap, aq, l, n, ar, v, g, as, at, au, av, c, aw, ax int32
	var ay, bS, az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF, bZ int32
	var aG, b0, aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, b6, aN, aO int32
	var b7, o, w, aP, aQ, p, x, j, y, z, aR, aS, aT, A, aU, aV int32
	var aW, B, aX, aY, b8, C, aZ, a0, a1, a2, D, E, a3, h, a4, a5 int32
	var b9, a6, ca, a7, cb, a8, cc, F, a9, ba, bb, k, G, bc, cd, bd int32
	var be, H, bf, bg, bh, I, bi, bj, ce, J, bk, bl, bm, bn, K, L int32
	var bo, i, bp, bq, cf, br, cg, bs, ch, bt, ci, N, bu, bv, bw, O int32
	var P, bx, cj, ck, by, bz, bA int32
	e = l0 & 65535
	f = int32(uint32(l0) >> 16)
	Q = 1
	if l2 == Q {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	bA = Q
g:
	m.StepsLeft = b
	return bA
e:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = e + bB
	if 65520 < uint32(q) {
		goto h
	}
	r = q
i:
	R = r + f
	S = R << 16
	if 65520 < uint32(R) {
		goto j
	}
	T = S
k:
	m.StepsLeft = b
	return T | r
h:
	r = q - 65521
	goto i
j:
	T = S + 983040
	goto k
f:
	if 16 <= uint32(l2) {
		goto l
	}
	if l2 == 0 {
		k = e
		G = f
		goto b
	}
	aS = l2 & 3
	if aS == 0 {
		goto m
	}
	aT = l2
	A = l1
	aU = e
	aV = f
	aW = aS
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	aX = A + B
	aY = aT - B
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = aU + b8
	aZ = C + aV
	a0 = aW - B
	if a0 != 0 {
		aT = aY
		A = aX
		aU = C
		aV = aZ
		aW = a0
		goto n
	}
	a1 = aY
	a2 = aX
	D = C
	E = aZ
o:
	if uint32(l2) < 4 {
		k = D
		G = E
		goto b
	}
	a3 = a1
	h = a2
	a4 = D
	a5 = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = a4 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	a8 = a7 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	F = a8 + cc
	a9 = F + (a8 + (a7 + (a5 + a6)))
	ba = 4
	bb = a3 - ba
	if bb != 0 {
		a3 = bb
		h = h + ba
		a4 = F
		a5 = a9
		goto p
	}
	k = F
	G = a9
b:
	bc = 65521
	cd = base.I32_rem_u_s(G, bc)
	if 65520 < uint32(k) {
		goto q
	}
	bd = k
r:
	m.StepsLeft = b
	return cd<<16 | bd
c:
	bA = bz<<16 | by
	goto g
a:
	bx = 65521
	cj = base.I32_rem_u_s(P, bx)
	ck = base.I32_rem_u_s(O, bx)
	by = ck
	bz = cj
	goto c
d:
	if uint32(j) < 4 {
		O = K
		P = L
		goto a
	}
	bo = bm
	i = bn
	bp = K
	bq = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	br = bp + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bt = bs + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	N = bt + ci
	bu = N + (bt + (bs + (bq + br)))
	bv = 4
	bw = bo - bv
	if bw != 0 {
		bo = bw
		i = i + bv
		bp = N
		bq = bu
		goto s
	}
	O = N
	P = bu
	goto a
t:
	be = j
	H = x
	bf = y
	bg = z
	bh = aR
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	bi = H + I
	bj = be - I
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = bf + ce
	bk = J + bg
	bl = bh - I
	if bl != 0 {
		be = bj
		H = bi
		bf = J
		bg = bk
		bh = bl
		goto u
	}
	bm = bj
	bn = bi
	K = J
	L = bk
	goto d
l:
	if 5552 <= uint32(l2) {
		goto v
	}
	as = l1
	at = l2
	au = e
	av = f
w:
	c = as
	aw = at
	ax = au
	ay = av
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = ax + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aA = az + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aM = aL + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aN = aM + b6
	aO = 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aO))))
	o = aN + b7
	w = az + ay + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + o
	aP = 16
	aQ = c + aP
	p = aw - aP
	if uint32(aO) < uint32(p) {
		c = aQ
		aw = p
		ax = o
		ay = w
		goto x
	}
	if p == 0 {
		O = o
		P = w
		goto a
	}
	x = aQ
	j = p
	y = o
	z = w
y:
	aR = j & 3
	if aR != 0 {
		goto t
	}
	bm = j
	bn = x
	K = y
	L = z
	goto d
v:
	s = l1
	U = l2
	V = e
	W = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = V
	Y = W
	t = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s + t
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = X + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	an = am + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	u = an + bR
	ao = Z + Y + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + an + u
	ap = t + 16
	if ap != 5552 {
		X = u
		Y = ao
		t = ap
		goto A
	}
	aq = 65521
	l = base.I32_rem_u_s(ao, aq)
	n = base.I32_rem_u_s(u, aq)
	ar = 5552
	v = s + ar
	g = U - ar
	if 5551 < uint32(g) {
		s = v
		U = g
		V = n
		W = l
		goto z
	}
	if g == 0 {
		by = n
		bz = l
		goto c
	}
	if uint32(g) < 16 {
		x = v
		j = g
		y = n
		z = l
		goto y
	}
	as = v
	at = g
	au = n
	av = l
	goto w
m:
	a1 = l2
	a2 = l1
	D = e
	E = f
	goto o
q:
	bd = k - bc
	goto r
}
func Fn2374(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, c, i, aK, aL, j, O, ah, ai, k, z, bM, bN, bO, bP, bQ int32
	var bR, bS, h, bT, aM, P, Q, bU, aN, aj, bV, aO, bW, bX, bY, ak int32
	var R, A, aP, al, S, am, aQ, T, bZ, b0, b1, aR, an, U, aS, aT int32
	var aU, b2, b3, aV, ao, V, ap, aq, ar, aW, as, W, b4, b5, b6, aX int32
	var X, B, Y, Z, aY, aZ, a0, a1, a2, a3, a4, b7, b8, a5, aa, at int32
	var au, av, aw, g, ax, ay, b9, az, a6, a7, a8, ab, C, a9, ba, ac int32
	var aA, D, ca, cb, bb, l, E, cc, cd, F, ce, bc, cf, cg, ch, bd int32
	var ci, be, bf, bg, bh, G, ad, cj, bi, ae, bj, bk, bl, bm, ck, bn int32
	var aB, n, H, I, J, K, L, cl, cm, cn, bo, af, N, co, bp, cp int32
	var cq, cr, ag, cs, aC, bq, br, aD, ct, aE, bs, aF, aG, cu, cv, bt int32
	var bu, cw, bv, aH, aI, cx, cy, cz, aJ, cA, cB, o, p, q, r, s int32
	var t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, e, cI, cJ, cK int32
	var bw, cL int64
	f = 0
	bx = m.G1
	if bx == 2 {
		goto d
	}
	c = l0
	i = l1
	aK = f
	aL = f
	j = f
	O = f
	ah = f
	ai = f
	k = f
	z = f
e:
	bM = m.G1
	if bM == 2 {
		goto f
	}
	h = f
g:
	bT = m.G1
	if bT == 0 {
		goto h
	}
	P = aK
	Q = aL
i:
	bU = m.G1
	if Q != 0 {
		goto j
	}
	aN = 1
k:
	aj = 0
	bV = m.G1
	if base.B2i32(bV == aj)|base.B2i32(h == aj) != 0 {
		goto l
	}
	aO = aj
m:
	if aO != 0 {
		goto n
	}
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	aa = P
	at = Q
	au = j
	av = O
	aw = ah
	g = ai
	ax = k
	ay = z
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	a6 = aa
	a7 = av
	a8 = ax
	ab = ay
s:
	C = a6
	a9 = at
	ba = au
	ac = a7
	aA = aw
	D = a8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto u
	}
	l = a9
	E = ba
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	F = aA
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	be = l
	bf = F
	bg = D
B:
	bh = be
	G = bf
	ad = bg
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	bk = C
	bl = bh
	bm = ac
E:
	ck = m.G1
	if ck != 0 {
		goto F
	}
	bn = base.B2i32(ad == 0)
G:
	aB = bk
	n = bn
	H = E
	I = bm
	J = G
	K = ad
	L = ab
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	af = i
	N = aB
L:
	co = m.G1
	if af != 0 {
		goto M
	}
	bp = 1
N:
	if bp != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr != 0 {
		goto Q
	}
	ag = base.B2i32(g == 0)
R:
	cs = m.G1
	if cs == 0 {
		goto S
	}
	aF = ag
	aG = N
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	bt = aF
	bu = aG
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	aH = bt
	aI = bu
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aJ = c
aa:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
b:
	m.StepsLeft = b
	return
d:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c = bC
	i = bD
	aK = bE
	aL = bF
	j = bL
	O = bG
	ah = bH
	ai = bI
	k = bJ
	z = bK
	goto e
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	h = bS
	goto g
h:
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	P = aM
	Q = base.B2i32(aM == 0)
	goto i
j:
	aN = bU
	goto k
l:
	aO = aN
	goto m
n:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = c
		p = i
		q = P
		r = Q
		s = j
		t = O
		u = ah
		v = ai
		w = k
		x = z
		y = 0
		goto a
	}
	goto o
p:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if bY == 0 {
		goto ac
	}
	aY = j
	aZ = O
	a0 = k
	a1 = z
ad:
	a2 = 1
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if b7&a2 != 0 {
		goto ae
	}
	a5 = a3
af:
	aa = base.B2i32(a4 <= a3)
	at = a2
	au = aY
	av = aZ
	aw = a4
	g = a5
	ax = a0
	ay = a1
	goto q
ac:
	ak = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R <= 0 {
		X = j
		B = ak
		Y = k
		Z = z
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = 0
	if R != 1 {
		goto ag
	}
	aq = j
	ar = ak
	aW = aP
	as = k
ah:
	W = *(*int32)(unsafe.Add(a, uint32(A+aW<<4)+4))
	if W == 0 {
		X = aq
		B = ar
		Y = as
		Z = A
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if b6 != 0 {
		goto ai
	}
	aX = ar
aj:
	X = aq
	B = aX
	Y = as
	Z = A
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(B)
	aY = X
	aZ = B
	a0 = Y
	a1 = Z
	goto ad
ag:
	al = R & 2147483646
	S = A + 20
	am = ak
	aQ = aP
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if T != 0 {
		goto al
	}
	an = am
am:
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = 0
	aT = base.B2i32(U == aS)
	if aT == aS {
		goto an
	}
	ao = aT
	V = an
ao:
	ap = aQ + 2
	if al != ap {
		S = S + 32
		am = V
		aQ = ap
		goto ak
	}
	if R&1 == 0 {
		X = ao
		B = V
		Y = al
		Z = A
		goto c
	}
	aq = ao
	ar = V
	aW = ap
	as = al
	goto ah
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if b1 != 0 {
		goto ap
	}
	aR = am
aq:
	an = aR
	goto am
ap:
	aR = 0
	goto aq
an:
	aU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if b3 != 0 {
		goto ar
	}
	aV = an
as:
	ao = aU
	V = aV
	goto ao
ar:
	aV = 0
	goto as
ai:
	aX = 0
	goto aj
ae:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	a5 = base.B2i32(b8 == 0)
	goto af
r:
	if aa != 0 {
		aB = aa
		n = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		goto H
	}
	az = 0
	a6 = 4
	a7 = az
	a8 = az
	ab = base.B2i32(g == az)
	goto s
u:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(cb+C)))
	l = bb
	E = base.B2i32(bb == 0)
	goto v
w:
	if E != 0 {
		bh = l
		G = aA
		ad = D
		goto C
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	F = cd
	goto x
y:
	m.StepsLeft = b - 1
	Fn2371(m, l, i, ab)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cf = m.G1
	if cf == bc {
		o = c
		p = i
		q = C
		r = l
		s = E
		t = ac
		u = F
		v = g
		w = D
		x = ab
		y = bc
		goto a
	}
	goto z
A:
	ch = base.B2i32(F == 2)
	if F == 2 {
		goto at
	}
	bd = D
au:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = ch
	bf = ci
	bg = bd
	goto B
at:
	bd = 1
	goto au
D:
	bi = C + 16
	ae = ac + 1
	bj = base.B2i32(ae < G)
	if ae < G {
		C = bi
		a9 = bj
		ba = E
		ac = ae
		aA = G
		D = ad
		goto t
	}
	bk = bi
	bl = bj
	bm = ae
	goto E
F:
	bn = bl
	goto G
I:
	m.StepsLeft = b - 1
	Fn2532(m, c, 68)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		o = c
		p = i
		q = aB
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 2
		goto a
	}
	goto J
K:
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	af = base.B2i32(bo == 0)
	N = bo
	goto L
M:
	bp = co
	goto N
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto av
	}
aw:
	goto P
av:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = c
		p = af
		q = N
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 3
		goto a
	}
	goto aw
Q:
	ag = af
	goto R
S:
	if ag != 0 {
		bt = ag
		bu = N
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = 0
	br = base.B2i32(aC == bq)
	if br == bq {
		goto ax
	}
	bs = aC
ay:
	aF = br
	aG = bs
	goto T
ax:
	aD = aC
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+152)) = uint8(ct)
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		aD = aE
		goto az
	}
	bs = aE
	goto ay
U:
	m.StepsLeft = b - 1
	Fn2340(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		o = c
		p = aF
		q = aG
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 4
		goto a
	}
	goto V
X:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = bw
	cL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cL & -8590458881
	bv = *(*int32)(unsafe.Add(a, uint32(c)+264))
	aH = base.B2i32(bv == 0)
	aI = bv
	goto Y
Z:
	if aH != 0 {
		goto b
	}
	if n != 0 {
		goto aA
	}
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	aJ = cz
	goto aa
aA:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if cy != 0 {
		goto b
	}
	goto aB
ab:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		o = aJ
		p = aH
		q = aI
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 5
		goto a
	}
	goto b
	goto b
}
func Fn2601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bb, bc, bd, be, bf, q, bg, bh, bi, bj, bk, bl, Z, g, aq int32
	var aa, ar, E, bm, bn, bo, bp, bq, br, bs, h, bt, bu, v, F, d int32
	var G, bv, as, ab, bw, bx, by, bz, bA, w, bB, bC, bD, bE, bF, H int32
	var x, ac, I, at, bG, bH, bI, bJ, bK, bL, bM, au, bN, bO, av, e int32
	var aw, bP, ax, ad, bQ, ay, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, y, b2, b3, b4, az, b5, c, b6, b7, J, b8, K, b9, aA, L int32
	var ca, ae, r, aB, aC, aD, aE, af, aF, aG, aH, ag, aI, aJ, cb, z int32
	var N, cc, A, ah, cd, ai, aK, ce, aL, aM, cf, aN, cg, ch, aO, aP int32
	var aQ, aR, aS, p, aj, O, ci, cj, P, ck, cl, aT, cm, f, cn, aU int32
	var aV, co, cp, Q, cq, cr, cs, B, ct, R, cu, cv, cw, cx, S, cy int32
	var cz, cA, T, cB, aW, aX, cC, aY, ak, aZ, cD, U, C, cE, cF, cG int32
	var a0, V, a1, a2, a3, a4, cH, cI, a5, al, am, an, cJ, cK, cL, s int32
	var W, a6, a7, cM, a8, cN, X, D, Y, cO, a9, cP, cQ, ao, cR, ap int32
	var cS, cT, cU, cV, ba, cW, i, j, k, l, n, o, cX, cY, cZ, c0 int32
	var c1, c2, t, c3, c4, c5 int32
	_ = cT
	u = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	Z = l0
	g = l1
	aq = u
	aa = u
	ar = u
	E = u
i:
	bm = m.G1
	if bm == 2 {
		goto j
	}
	h = u
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	F = Z
	d = aq
	G = ar
m:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(h == as) != 0 {
		goto n
	}
	c = G
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	aR = F
	aS = aa
	p = E
q:
	aj = aR
	O = aS
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto r
	}
	P = aj
s:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	f = P
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	Q = O
w:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	B = Q
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	R = f
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	S = R
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	T = S
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	aX = T
I:
	cC = m.G1
	if cC != 0 {
		goto J
	}
	aY = -1
K:
	ak = aY
	aZ = B
L:
	cD = m.G1
	if cD == 0 {
		goto M
	}
	U = ak
	C = aZ
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	al = U
	am = g
	an = p
R:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
T:
	cL = m.G1
	if cL == 0 {
		ba = C
		goto U
	}
	s = al
	W = am
	a6 = C
	a7 = an
V:
	cM = m.G1
	if cM == 0 {
		goto W
	}
	X = a6
	D = c
	Y = a7
X:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
	ao = Y
Z:
	cR = m.G1
	if cR == 0 {
		goto aa
	}
	ap = ao
ab:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 8) != 0 {
		goto ac
	}
ad:
	cV = m.G1
	if cV == 0 {
		goto ae
	}
af:
	ba = X
U:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Z = bg
	g = bl
	aq = bh
	aa = bi
	ar = bj
	E = bk
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = o
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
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
	h = bs
	goto k
l:
	bu = m.G0
	v = bu - 640
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = Z
	F = v + 112
	d = v
	G = v + 96
	goto m
n:
	ab = 0
	bw = m.G1
	if bw == 2 {
		goto ah
	}
	H = 512
	x = F
	ac = 25208578
	I = G
	at = ab
ai:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	au = ab
ak:
	bN = m.G1
	if bN == 0 {
		goto al
	}
	e = at
	aw = ab
am:
	bP = m.G1
	if bP == 0 {
		goto an
	}
	ad = H
ao:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(au == ay) != 0 {
		goto ap
	}
aq:
	bS = m.G1
	if bS == 0 {
		goto ar
	}
e:
	bV = m.G1
	if bV == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b5 = m.G1
	if b5 == 1 {
		i = F
		j = g
		k = aa
		l = G
		n = E
		o = 0
		goto a
	}
	c = az
	goto o
ah:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = bB
	x = bC
	ac = bD
	I = bE
	at = bF
	goto ai
at:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	az = 0
	goto f
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	au = bM
	goto ak
al:
	bO = m.G0
	av = bO - 32
	m.G0 = av
	e = av
	aw = base.B2i32(H <= 0)
	goto am
an:
	if aw != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = e + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2256(m, ad, ac, I)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto at
	}
	goto aq
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bT))) = uint8(bU)
	goto e
as:
	m.G0 = e + 32
	az = x
	goto f
p:
	if c&3 == 0 {
		r = c
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b7 == 0 {
		goto au
	}
	J = c + 1
	if J&3 == 0 {
		r = J
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b8 == 0 {
		z = J
		goto c
	}
	K = c + 2
	if K&3 == 0 {
		r = K
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b9 == 0 {
		z = K
		goto c
	}
	aA = 3
	L = c + aA
	if L&aA == 0 {
		r = L
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ca == 0 {
		z = L
		goto c
	}
	ae = c + 4
	if ae&3 != 0 {
		z = ae
		goto c
	}
	r = ae
b:
	aB = r - 5
	aC = r - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 4
	aE = aB + aD
	af = aC + aD
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = af
		goto av
	}
	aH = aE
	ag = af
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	aJ = aH + aI
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cb != 0 {
		aH = aJ
		ag = ag + aI
		goto aw
	}
	z = aJ
c:
	N = z - c
ax:
	cc = base.B2i32(N <= 0)
	if N <= 0 {
		aL = cc
		aM = E
		goto g
	}
	A = N
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = d + 112 + A
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = base.B2i32(cd == 47)
	if ai == 0 {
		goto az
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ce)
	aO = A
	aP = ah
	aQ = ai
aA:
	aR = aO
	aS = aP
	p = aQ
	goto q
g:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aN = base.B2i32(cf == 47)
	if aN == 0 {
		goto aB
	}
aC:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ch)
	aO = aN
	aP = aL
	aQ = aM
	goto aA
au:
	N = 0
	goto ax
az:
	aK = base.B2i32(A < 2)
	if aK == 0 {
		A = A - 1
		goto ay
	}
	aL = aK
	aM = ai
	goto g
aB:
	cg = 46
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	goto aC
r:
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	P = cj
	goto s
t:
	m.StepsLeft = b - 1
	cl = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cm = m.G1
	if cm == aT {
		i = P
		j = g
		k = O
		l = c
		n = p
		o = aT
		goto a
	}
	f = cl
	goto u
v:
	if f < 0 {
		goto aD
	}
	co = base.B2i32(2 < uint32(f))
	if 2 < uint32(f) {
		s = f
		W = g
		a6 = co
		a7 = p
		goto V
	}
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = cp
	goto w
aD:
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = base.B2i32(aU == 27)
	if aU == 27 {
		aj = f
		O = aV
		goto d
	}
	ak = f
	aZ = aV
	goto L
x:
	m.StepsLeft = b - 1
	cr = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = f
		j = g
		k = Q
		l = c
		n = p
		o = 2
		goto a
	}
	B = cr
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = c
	R = d + 80
	goto A
B:
	m.StepsLeft = b - 1
	Fn2236(m, 28, 25295339, R)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = R
		j = g
		k = B
		l = c
		n = p
		o = 3
		goto a
	}
	goto C
D:
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
	S = cx
	goto E
F:
	m.StepsLeft = b - 1
	cz = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, 25238946, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = S
		j = g
		k = B
		l = c
		n = p
		o = 4
		goto a
	}
	T = cz
	goto G
H:
	aW = base.B2i32(0 <= T)
	if 0 <= T {
		aj = aW
		O = B
		goto d
	}
	aX = aW
	goto I
J:
	aY = aX
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 45811
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25269242
	U = d + 32
	C = 14
	goto N
O:
	m.StepsLeft = b - 1
	Fn2236(m, 14, 25302969, U)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = U
		j = g
		k = C
		l = c
		n = p
		o = 5
		goto a
	}
	goto P
Q:
	a0 = d + 16
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a1 == 0 {
		goto aE
	}
	a3 = a1
aF:
	if uint32(V) <= 76 {
		goto aG
	}
	a4 = 0
aH:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[10]))))
	cI = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	m.StepsLeft = b - 1
	a5 = Fn12560(m, cH+28445920, cI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0))) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25167214
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = 45811
	al = V
	am = a0
	an = a5
	goto R
aE:
	a2 = 28745412
	*(*int32)(unsafe.Add(a, _consts[9])) = a2
	a3 = a2
	goto aF
aG:
	a4 = V
	goto aH
S:
	m.StepsLeft = b - 1
	Fn2236(m, 14, 25208382, d)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		i = al
		j = am
		k = C
		l = c
		n = an
		o = 6
		goto a
	}
	goto T
W:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a8
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	X = a8
	D = cN
	Y = d - -64
	goto X
Y:
	a9 = 1
	m.StepsLeft = b - 1
	cP = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, s, a9, Y)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a9 {
		i = s
		j = W
		k = X
		l = D
		n = Y
		o = 7
		goto a
	}
	ao = cP
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao | 1
	ap = d + 48
	goto ab
ac:
	m.StepsLeft = b - 1
	cT = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, s, 2, ap)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		i = s
		j = W
		k = X
		l = D
		n = ap
		o = 8
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	goto af
ag:
	m.G0 = d + 640
	m.StepsLeft = b
	return ba
}
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bY = Fn2661(m, g, h, K)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 71931
	*(*int32)(unsafe.Add(a, uint32(f))) = 25227828
	C = 11
	goto H
I:
	m.StepsLeft = d - 1
	Fn2236(m, 11, 25302969, f)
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
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 75232
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25227828
	R = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, R)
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
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 75245
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25227828
	D = c + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, D)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75250
	*(*int32)(unsafe.Add(a, uint32(c))) = 25227828
	goto M
N:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, c)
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
	ck = Fn2342(m, h)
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
	ct = Fn2343(m, t)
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
	cx = Fn2344(m, ar)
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
	Fn2304(m, ax)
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
func Fn3009(m *base.Module, l0 int32, l1 int32) int32 {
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
	aZ = Fn3295(m, d, b)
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))))
	if P == ai {
		goto W
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[14]))))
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[15]))))
	if Q == aj {
		goto Y
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[14]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[14]))))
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
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))))
	if U == ap {
		goto aj
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[14]))))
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[15]))))
	if V == aq {
		goto al
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[14]))))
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
func Fn3035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bh, bi, bj, bk, bl, h, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var e, V, L, w, E, aA, F, aj, ak, bv, x, bw, bx, by, bz, bA int32
	var bB, bC, j, bD, aB, al, aC, bE, bF, aD, am, c, bG, bH, bI, W int32
	var f, bJ, X, aE, aF, an, G, y, bK, bL, aG, bM, g, bN, bO, ao int32
	var Y, bP, aH, N, O, Z, aI, ap, bQ, aJ, aK, aL, bR, aM, aN, aO int32
	var aP, aQ, aR, aS, H, I, P, l, k, bS, bT, bU, z, bV, bW, bX int32
	var aT, d, aa, bY, bZ, ab, b0, ac, b1, aU, ad, b2, aq, J, aV, aW int32
	var aX, aY, ar, aZ, a0, a1, as, a2, a3, b3, Q, a4, a5, R, A, b4 int32
	var a6, b5, b6, b7, at, b8, au, b9, ca, cb, a7, B, cc, a8, a9, ba int32
	var ae, S, af, ag, cd, ce, cf, cg, ch, ci, bb, bc, cj, bd, av, be int32
	var ck, aw, ah, cl, cm, cn, co, cp, cq, ax, bf, bg, ay, az, cr, cs int32
	var ct, n, o, p, q, r, s, t, u, cu, cv, cw, cx, cy, cz, i int32
	var cA, cB, cC int32
	var cD, T, U, C, D, ai, v int64
	_ = cs
	K = 0
	bh = m.G1
	if bh == 2 {
		goto g
	}
	e = l0
	V = l1
	L = l2
	w = l3
	E = l4
	aA = K
	F = K
	aj = K
	T = 0
	ak = K
h:
	bv = m.G1
	if bv != 0 {
		goto i
	}
	x = 0
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	j = K
l:
	bD = m.G1
	aB = 0
	if base.B2i32(bD == aB)|base.B2i32(j == aB) != 0 {
		goto m
	}
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	am = V
	c = aj
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	W = am
	f = ak
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	an = W
	G = L
	y = E
	U = T
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	g = F
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	aP = an
	aQ = G
	aR = y
	aS = x
x:
	H = aP
	I = aQ
	P = aR
	l = aS
	k = g
	C = U
e:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU != 0 {
		goto A
	}
	z = 0
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	d = H
	aa = I
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	R = aa
	A = l
	D = C
H:
	b4 = m.G1
	if R != 0 {
		goto I
	}
	a6 = 1
J:
	if a6 != 0 {
		goto K
	}
	au = R
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	a7 = au
N:
	B = a7
O:
	cc = m.G1
	if cc == 0 {
		goto P
	}
	a9 = z
	ba = k
Q:
	ae = B
	S = a9
	af = A
	ag = ba
	ai = D
f:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	ax = d
	bf = ae
	bg = S
	ay = af
	az = ag
U:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 7) != 0 {
		goto V
	}
b:
	m.StepsLeft = b
	return
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 44
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	br = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cD = *(*int64)(unsafe.Add(a, uint32(h)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bm
	V = bu
	L = bn
	w = bo
	E = bp
	aA = bq
	F = br
	aj = bs
	T = cD
	ak = bt
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = u
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 44
	m.StepsLeft = b
	return
i:
	x = aA
	goto j
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto l
m:
	al = 0
	aC = 1
	m.StepsLeft = b - 1
	Fn2953(m, e, V, L, al, al, aC, E)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aC {
		n = V
		o = L
		p = E
		q = x
		r = F
		s = aj
		v = T
		t = ak
		u = al
		goto a
	}
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+268))
	am = base.B2i32(aD == 0)
	c = aD
	goto p
q:
	if am != 0 {
		goto b
	}
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	W = base.B2i32(w == 0)
	f = bI
	goto r
s:
	if W != 0 {
		H = W
		I = L
		P = E
		l = x
		k = F
		C = T
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = base.B2i32(X == 0)
	if X == 0 {
		H = aE
		I = X
		P = E
		l = x
		k = F
		C = T
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = aE
	G = X
	y = aF
	U = base.I64_extend_i32_u(aF) + 1
	goto t
u:
	m.StepsLeft = b - 1
	bL = Fn2267(m, f, U)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bM = m.G1
	if bM == aG {
		n = an
		o = G
		p = y
		q = x
		r = F
		s = c
		v = U
		t = f
		u = aG
		goto a
	}
	g = bL
	goto v
w:
	bO = base.B2i32(g == 0)
	if g == 0 {
		H = bO
		I = G
		P = y
		l = x
		k = g
		C = U
		goto e
	}
	if y != 0 {
		goto W
	}
X:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(y+g))) = uint8(ao)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(Y)+uint32(_consts[16]))))
	aH = base.B2i32(ao <= bP)
	if aH == ao {
		goto Y
	}
	aM = aH
	aN = G
	aO = Y
Z:
	aP = aM
	aQ = aN
	aR = aO
	aS = g
	goto x
W:
	base.MemoryCopy(m, g, G, y)
	goto X
Y:
	if Y == 91 {
		goto aa
	}
	N = Y
ab:
	O = g
	Z = 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+g))))
	if aI == N {
		goto ad
	}
	aJ = aI
	aK = Z
ae:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aJ)
	aL = 1
	O = O + aL
	Z = aK + aL
	goto ac
aa:
	N = 93
	goto ab
af:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bR)
	aM = N
	aN = O
	aO = ap
	goto Z
ad:
	ap = Z + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+ap))))
	if N != bQ {
		goto af
	}
	aJ = N
	aK = ap
	goto ae
y:
	m.StepsLeft = b - 1
	Fn2477(m, e, c, l)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		n = H
		o = I
		p = P
		q = l
		r = k
		s = c
		v = C
		t = f
		u = 2
		goto a
	}
	goto z
A:
	z = P
	goto B
C:
	m.StepsLeft = b - 1
	Fn2477(m, e, c, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		n = H
		o = I
		p = z
		q = l
		r = k
		s = c
		v = C
		t = f
		u = 3
		goto a
	}
	goto D
E:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	d = aT
	aa = base.B2i32(aT == 0)
	goto F
G:
	if aa != 0 {
		ae = aa
		S = z
		af = l
		ag = k
		ai = C
		goto f
	}
	if d&3 == 0 {
		J = d
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bZ == 0 {
		goto ag
	}
	ab = d + 1
	if ab&3 == 0 {
		J = ab
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b0 == 0 {
		Q = ab
		goto d
	}
	ac = d + 2
	if ac&3 == 0 {
		J = ac
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b1 == 0 {
		Q = ac
		goto d
	}
	aU = 3
	ad = d + aU
	if ad&aU == 0 {
		J = ad
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if b2 == 0 {
		Q = ad
		goto d
	}
	aq = d + 4
	if aq&3 != 0 {
		Q = aq
		goto d
	}
	J = aq
c:
	aV = J - 5
	aW = J - 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 4
	aY = aV + aX
	ar = aW + aX
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 == a0 {
		aV = aY
		aW = ar
		goto ah
	}
	a1 = aY
	as = ar
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	a3 = a1 + a2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b3 != 0 {
		a1 = a3
		as = as + a2
		goto ai
	}
	Q = a3
d:
	a4 = Q - d
aj:
	a5 = a4 + 1
	R = base.B2i32(f == 0)
	A = a5
	D = base.I64_extend_i32_u(a5)
	goto H
ag:
	a4 = 0
	goto aj
I:
	a6 = b4
	goto J
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 4) != 0 {
		goto ak
	}
	at = R
al:
	b8 = m.G1
	if b8 == 0 {
		B = at
		goto O
	}
	au = at
	goto L
ak:
	m.StepsLeft = b - 1
	b6 = Fn2267(m, f, D)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = d
		o = R
		p = z
		q = A
		r = k
		s = c
		v = D
		t = f
		u = 4
		goto a
	}
	at = b6
	goto al
M:
	m.StepsLeft = b - 1
	ca = Fn2251(m, D)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = d
		o = au
		p = z
		q = A
		r = k
		s = c
		v = D
		t = f
		u = 5
		goto a
	}
	a7 = ca
	goto N
P:
	a8 = base.B2i32(B == 0)
	if B == 0 {
		ae = B
		S = z
		af = A
		ag = a8
		ai = D
		goto f
	}
	if A != 0 {
		goto am
	}
an:
	a9 = B
	ba = a8
	goto Q
am:
	base.MemoryCopy(m, B, d, A)
	goto an
R:
	m.StepsLeft = b - 1
	Fn2477(m, e, c, S)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = d
		o = ae
		p = S
		q = af
		r = ag
		s = c
		v = ai
		t = f
		u = 6
		goto a
	}
	goto S
T:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = cg + ch - ci
	bb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bc == 0 {
		goto ao
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = -1
	av = cj + 12
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = bd + 1
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	if ck != bc {
		bd = be
		av = av + 16
		goto ap
	}
	aw = be
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(ah)+388))
	if cl == 0 {
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+201)))
	if cm != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(bb)))
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aw<<4)))
	ax = cq
	bf = aw
	bg = ah
	ay = cn
	az = co
	goto U
ao:
	aw = -32768
	goto aq
V:
	m.StepsLeft = b - 1
	cs = Fn3048(m, e, 29, ay, az, ax)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = ax
		o = bf
		p = bg
		q = ay
		r = az
		s = c
		v = ai
		t = f
		u = 7
		goto a
	}
	goto b
	goto b
}
func Fn3049(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = Fn2267(m, d, aj)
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
	bc = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[16]))))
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
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[14]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[14]))))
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c))))
	if aa == y {
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[14]))))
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
	Fn2242(m, d, c)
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
	bv = *(*int32)(unsafe.Add(a, _consts[18]))
	F = base.B2i32(bv == 0)
	goto A
B:
	if F != 0 {
		aK = F
		aL = t
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, _consts[19]))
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
	bC = 28480488
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bD - ah
	bE = 28480524
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	aI = bF - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = aI
	aJ = aI
	goto G
I:
	bH = *(*int32)(unsafe.Add(a, _consts[22]))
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
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var c, h, t, ah, ai, S, aj, H, T, a0, a1, a2, a3, a4, a5, a6 int32
	var n, a7, a8, ak, al, u, U, I, a9, am, k, ba, an, bb, bc, d int32
	var bd, V, ao, W, J, X, be, ap, aq, ar, as, o, p, bf, bg, bh int32
	var Y, q, bi, Z, K, aa, at, bj, bk, au, L, ab, av, aw, ax, bl int32
	var ay, N, v, bm, ac, O, bn, bo, az, bp, aA, bq, br, aB, i, r int32
	var l, bs, P, aC, aD, aE, g, s, w, x, y, bt, bu, bv, bw, bx int32
	var by, bz, bA, aF, aG, bB, bC, bD, bE, bF, Q, bG, bH, R, bI, bJ int32
	var bK, ad, bL, bM, bN, bO, bP, aH, aI, aJ, aK, bQ, bR, ae, bS, bT int32
	var af, bU, z, A, B, C, D, E, F, G, bV, bW, bX, bY, bZ, b0 int32
	var f, b1, b2, b3 int32
	var b4, aL, ag int64
	_, _ = bM, bO
	j = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	c = l0
	h = l1
	t = l2
	ah = j
	ai = j
	S = j
	aj = j
	H = j
	T = j
	aL = 0
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	n = j
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	u = ah
	U = ai
	I = aj
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = U
	ag = aL
o:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(n == an) != 0 {
		goto p
	}
	d = S
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	W = u
	J = I
	X = T
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	ap = H
u:
	aq = W
	ar = k
	as = J
	o = ap
	p = X
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto w
	}
	Y = aq
	q = as
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	ac = Y
	O = ar
z:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	aA = ac
B:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	aB = p
D:
	i = aA
	r = O
	l = aB
b:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	aD = q
	aE = o
F:
	g = i
	s = r
	w = aD
	x = aE
	y = l
e:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bv) <= uint32(d) {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bw) <= uint32(d) {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if uint32(d) < uint32(by) {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
	m.StepsLeft = b
	return g
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 44
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aR
	h = aZ
	t = aS
	ah = aT
	ai = aU
	S = aV
	aj = aW
	H = aX
	T = aY
	aL = b4
	goto i
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = G
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ag
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 44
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
	n = a6
	goto k
l:
	m.StepsLeft = b - 1
	a8 = Fn12676(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn12664(m, h, 95, a8+1)
	a = m.M
	b = m.StepsLeft
	al = 0
	u = al
	U = ak
	I = base.B2i32(ak == al)
	goto m
c:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if I != 0 {
		af = u
		goto c
	}
	am = U - h
	k = am
	ag = base.I64_extend_i32_s(am) + 1
	goto o
p:
	m.StepsLeft = b - 1
	bb = Fn2267(m, c, ag)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		z = c
		A = u
		B = k
		C = S
		D = I
		E = H
		F = T
		G = 0
		goto a
	}
	d = bb
	goto q
r:
	if d == 0 {
		af = u
		goto c
	}
	if k != 0 {
		goto J
	}
K:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(V)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = V
	J = base.B2i32(ao <= V)
	X = ao
	goto s
J:
	base.MemoryCopy(m, d, h, k)
	goto K
t:
	if J != 0 {
		g = W
		s = k
		w = J
		x = H
		y = X
		goto e
	}
	ap = 0
	goto u
w:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+o<<4)))
	Y = base.B2i32(t == 0)
	q = bh
	goto x
y:
	if Y != 0 {
		goto d
	}
	Z = t
	K = q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == at {
		goto M
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[14]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[14]))))
	if bj != bk {
		goto N
	}
O:
	au = 1
	Z = Z + au
	K = K + au
	goto L
d:
	N = 0
	m.StepsLeft = b - 1
	v = Fn2474(m, c, d, q)
	a = m.M
	b = m.StepsLeft
	if v == N {
		i = N
		r = v
		l = p
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+43)))
	if bm != 1 {
		i = N
		r = v
		l = p
		goto b
	}
	ac = N
	O = v
	goto z
N:
	if o != 0 {
		ay = K
		goto g
	}
	L = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[17]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t+L))))
	if ab == av {
		goto Q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[14]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[14]))))
	bl = base.B2i32(aw != ax)
	if aw != ax {
		ay = bl
		goto g
	}
R:
	L = L + 1
	goto P
M:
	if aa != 0 {
		goto O
	}
	goto d
g:
	i = 0
	r = ay
	l = p
	goto b
Q:
	if ab == 0 {
		goto d
	}
	goto R
A:
	m.StepsLeft = b - 1
	bo = Fn3248(m, c, O, h)
	a = m.M
	b = m.StepsLeft
	az = 1
	bp = m.G1
	if bp == az {
		z = c
		A = ac
		B = O
		C = d
		D = q
		E = o
		F = p
		G = az
		goto a
	}
	aA = bo
	goto B
C:
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = br
	goto D
E:
	P = o + 1
	if l <= P {
		g = i
		s = r
		w = q
		x = P
		y = l
		goto e
	}
	aC = base.B2i32(i == 0)
	if i == 0 {
		aq = i
		ar = r
		as = aC
		o = P
		p = l
		goto v
	}
	aD = aC
	aE = P
	goto F
G:
	aF = h
S:
	if aF != 0 {
		goto T
	}
	aG = 1
U:
	if aG != 0 {
		goto V
	}
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	Q = c
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
	R = Q
aa:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	ad = s
ac:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
	aI = R
ae:
	aJ = aI
	aK = ad
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	ae = aJ
ah:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 4) != 0 {
		goto ai
	}
aj:
	af = g
	goto c
f:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aF = base.B2i32(bA == 0)
	goto S
H:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return g
T:
	aG = bt
	goto U
V:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
al:
	bD = m.G1
	if bD == 0 {
		goto am
	}
	goto W
ak:
	m.StepsLeft = b - 1
	Fn2242(m, c, d)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = c
		A = g
		B = s
		C = d
		D = w
		E = x
		F = y
		G = 2
		goto a
	}
	goto al
am:
	m.StepsLeft = b
	return g
X:
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = base.B2i32(bF == 0)
	goto Y
Z:
	if Q != 0 {
		aJ = Q
		aK = s
		goto af
	}
	bH = *(*int32)(unsafe.Add(a, _consts[19]))
	R = bH
	goto aa
ab:
	m.StepsLeft = b - 1
	bJ = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		z = R
		A = g
		B = s
		C = d
		D = w
		E = x
		F = y
		G = 3
		goto a
	}
	ad = bJ
	goto ac
ad:
	bM = 28480488
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bN - ad
	bO = 28480524
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	aH = bP - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = aH
	aI = aH
	goto ae
ag:
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = bR
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		z = ae
		A = g
		B = aK
		C = d
		D = w
		E = x
		F = y
		G = 4
		goto a
	}
	goto aj
I:
	m.StepsLeft = b
	return af
}
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = Fn3070(m, r, C, ai, ai)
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
	Fn2243(m, r, t)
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
	cV = Fn2267(m, R, 72)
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
	Fn2243(m, R, E)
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
	dE = Fn2268(m, q, f, aL)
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
	Fn2488(m, q, f)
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
	Fn2243(m, q, G)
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
func Fn3566(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2316(m, d)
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
	cK = Fn2312(m, d, s, 0)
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
	Fn2458(m, T, 0)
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
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[23]))))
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
	dl = Fn2460(m, di, V+8, dj, dk)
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
	eA = Fn2259(m, t)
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
	dw = Fn2396(m, Z)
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
	Fn2316(m, ab)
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
	Fn2311(m, aQ, 25167726, 0)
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
	em = Fn2315(m, aR, 25218304, -1, bI, -1)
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
func Fn3747(m *base.Module, l0 int32) int64 {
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
	be = Fn2272(m, 25233371, x)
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
	bm = Fn2298(m, G, h, -1, 165, ap, e, ap)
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
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	I = base.B2i32(br == 0)
	goto B
C:
	if I != 0 {
		ay = I
		aa = H
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, _consts[19]))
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
	by = 28480488
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = au - Z
	bz = 28480524
	bA = *(*int32)(unsafe.Add(a, _consts[21]))
	av = bA - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = av
	aw = av
	ax = au
	goto H
J:
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bK = Fn2299(m, L)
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
	cQ = Fn2300(m, P, 0)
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
	Fn2308(m, r, c)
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
	bY = Fn2309(m, c)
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
	Fn2319(m, d, 7)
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
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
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
	bJ = Fn5599(m, w, t, u, an, v, U)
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
	Fn5600(m, g)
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
	Fn3968(m, b, 0, j, C, b)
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
	cf = Fn3990(m, d)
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
	Fn5606(m, b, e)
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
func Fn4060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9517(m, d)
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
	bs = Fn7407(m, v)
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
	bx = Fn7407(m, B)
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
	bC = Fn4131(m, d, w, C, R)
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
	Fn3981(m, d, E, F)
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
	bO = Fn8556(m, o, p, q, U, aP)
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
	bW = Fn4131(m, d, H, I, W)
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
	b2 = Fn7407(m, L)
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
	Fn3981(m, d, X, Y)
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
	cq = Fn10800(m, ae, aw, ax)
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
	Fn5210(m, az)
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
	Fn5180(m, d)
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
func Fn4258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cn, co, cp, cq, cr, v, cs, ct, cu, cv, cw, cx, f, C, aA int32
	var bp, bq, aB, cy, cz, cA, cB, cC, cD, cE, d, cF, cG, br, ab, K int32
	var cH, bs, bt, cI, ac, L, w, cJ, bu, aC, cK, cL, q, cM, aD, bv int32
	var cN, bw, ad, cO, bx, c, x, g, cP, e, cQ, cR, y, cS, by, cT int32
	var bz, cU, cV, cW, N, bA, cX, O, cY, cZ, c0, c1, c2, P, c3, c4 int32
	var c5, c6, c7, Q, D, bB, bC, aE, c8, c9, da, db, dc, dd, de, ae int32
	var df, dg, bD, dh, di, aF, r, dj, af, dk, bE, dl, dm, ag, dn, do int32
	var ah, dp, dq, bF, dr, aG, ds, dt, du, aH, aI, aJ, dv, bG, dw, dx int32
	var dy, aK, aL, aM, aN, aO, dz, dA, dB, dC, dD, dE, R, dF, dG, dH int32
	var dI, dJ, bH, bI, aP, dK, ai, dL, dM, dN, dO, dP, aj, dQ, dR, dS int32
	var bJ, bK, bL, dT, dU, dV, dW, dX, dY, dZ, aQ, d0, d1, aR, bM, d2 int32
	var ak, al, aS, d3, bN, d4, d5, s, d6, aT, d7, d8, d9, bO, ea, eb int32
	var bP, bQ, bR, ec, ed, ee, ef, eg, eh, am, ei, ej, ek, bS, el, an int32
	var em, bT, en, eo, ep, eq, er, ao, es, et, eu, aU, aV, bU, ev, ew int32
	var ex, ey, ez, eA, eB, aW, eC, eD, aX, bV, bW, eE, ap, aq, aY, eF int32
	var bX, eG, eH, t, eI, aZ, eJ, eK, eL, bY, eM, eN, bZ, b0, b1, eO int32
	var eP, eQ, eR, eS, eT, ar, eU, eV, eW, b2, eX, a0, eY, S, u, eZ int32
	var a1, T, e0, e1, e2, a2, e3, b3, a3, e4, e5, e6, as, e7, e8, e9 int32
	var a4, fa, E, F, G, fb, b4, fc, fd, fe, ff, fg, at, fh, fi, fj int32
	var fk, a5, a6, a7, b5, fl, fm, fn, fo, fp, fq, fr, a8, fs, ft, H int32
	var au, av, z, fu, b6, b7, fv, fw, fx, fy, a9, fz, ba, fA, fB, b8 int32
	var fC, b9, ca, fD, fE, fF, fG, fH, fI, aw, fJ, fK, fL, cb, fM, bb int32
	var fN, bc, bd, be, fO, cc, fP, fQ, fR, fS, fT, fU, fV, cd, fW, fX int32
	var fY, fZ, f0, f1, f2, ce, f3, f4, bf, f5, cf, cg, f6, f7, f8, f9 int32
	var ga, gb, gc, ch, gd, ge, gf, gg, gh, gi, gj, I, A, ax, U, V int32
	var gk, ay, gl, gm, gn, gp, bg, gq, gr, gs, ci, az, gt, h, i, j int32
	var k, l, n, gu, gv, gw, gx, gy, gz, B, gA, gB, gC int32
	var gD, p, gE, J, cj, ck, W, gF, bh, gG, cl, bi, bj, bk, bl, cm float64
	var bm, bn, gH, X, Y, bo, Z, o float64
	_ = dw
	aa = 0
	cn = m.G1
	if cn == 2 {
		goto q
	}
	f = l0
	C = l1
	aA = l2
	p = float64(0)
	bp = aa
	bq = aa
	aB = aa
r:
	cy = m.G1
	if cy == 2 {
		goto s
	}
	d = aa
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	ab = bp
	K = bq
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	ac = C
	L = aA
	w = aB
x:
	cJ = m.G1
	bu = 0
	if base.B2i32(cJ == bu)|base.B2i32(d == bu) != 0 {
		goto y
	}
	q = ac
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	c = q
	x = L
	g = w
B:
	cP = m.G1
	if cP != 0 {
		goto C
	}
	e = base.B2i32(c == 0)
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	y = x
F:
	cS = m.G1
	if y != 0 {
		goto G
	}
	by = 1
H:
	if by != 0 {
		goto I
	}
	S = f
	u = c
	cm = p
J:
	eZ = m.G1
	if eZ == 0 {
		goto K
	}
	T = y
	bn = cm
L:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	a2 = S
N:
	e3 = m.G1
	if e3 == 0 {
		goto O
	}
	a3 = a2
	X = bn
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	as = a3
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
	a4 = u
T:
	fa = m.G1
	if fa == 0 {
		az = a4
		goto d
	}
	E = as
	F = a4
	G = T
	Y = X
e:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 8) != 0 {
		goto U
	}
	bb = F
V:
	fN = m.G1
	if fN == 0 {
		az = bb
		goto d
	}
	bc = E
	bd = bb
	be = G
	bo = Y
W:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 9) != 0 {
		goto X
	}
Y:
	gj = m.G1
	if gj == 0 {
		goto Z
	}
	I = bc
	A = bd
	ax = be
	Z = bo
	U = e
	V = g
f:
	gk = m.G1
	if gk != 0 {
		goto aa
	}
	ay = K + 12
ab:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 10) != 0 {
		goto ac
	}
ad:
	gn = m.G1
	if gn == 0 {
		goto ae
	}
	bg = I
af:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 11) != 0 {
		goto ag
	}
	ci = A
ah:
	az = ci
d:
	gt = m.G1
	if gt == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 32
	cr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gD = *(*float64)(unsafe.Add(a, uint32(v)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = cs
	C = cx
	aA = ct
	p = gD
	bp = cu
	bq = cv
	aB = cw
	goto r
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = n
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = l
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 32
	m.StepsLeft = b
	return 0
s:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	d = cE
	goto t
u:
	cG = m.G0
	br = cG - 16
	m.G0 = br
	ab = base.B2i32(C&1 == 0)
	K = br
	goto v
w:
	if ab != 0 {
		c = C
		x = aA
		g = aB
		goto B
	}
	bs = C >> 1
	bt = C >> 31
	cI = *(*int32)(unsafe.Add(a, _consts[27]))
	ac = cI
	L = bs ^ bt - bt
	w = bs
	goto x
y:
	aC = 1
	m.StepsLeft = b - 1
	cK = Fn4174(m, ac, aC, aC)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aC {
		h = f
		i = ac
		j = L
		o = p
		k = ab
		l = w
		n = 0
		goto a
	}
	q = cK
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD&16384 != 0 {
		goto aj
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	bw = 1
	ad = aD
ak:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bw
	cO = base.B2i32(0 <= w)
	if 0 <= w {
		I = f
		A = q
		ax = cO
		Z = p
		U = ad
		V = w
		goto f
	}
	bx = ad & -8193
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	I = f
	A = q
	ax = bx
	Z = p
	U = ad
	V = w
	goto f
aj:
	bv = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	bw = L
	ad = bv
	goto ak
C:
	e = ab
	goto D
E:
	if e != 0 {
		E = f
		F = c
		G = x
		Y = p
		goto e
	}
	if c&2 != 0 {
		E = f
		F = c
		G = x
		Y = p
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cR&31 - 4 {
	case 0:
	default:
		E = f
		F = c
		G = x
		Y = p
		goto e
	case 6:
		I = f
		A = c
		ax = x
		Z = p
		U = e
		V = g
		goto f
	}
	y = base.B2i32(x != 47)
	goto F
G:
	by = cS
	goto H
I:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 1) != 0 {
		goto al
	}
	J = p
am:
	cV = m.G1
	cW = m.G1
	if cW != 0 {
		goto an
	}
	N = base.F64_ne(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000)))
ao:
	if N != 0 {
		goto ap
	}
	bA = 1
aq:
	if bA != 0 {
		goto ar
	}
	aP = N
	W = J
as:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(d == 3) != 0 {
		goto at
	}
	an = aP
au:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 4) != 0 {
		goto av
	}
	a0 = c
aw:
	eY = m.G1
	if eY == 0 {
		az = a0
		goto d
	}
	S = an
	u = a0
	cm = W
	goto J
al:
	m.StepsLeft = b - 1
	gE = Fn4234(m, f)
	a = m.M
	b = m.StepsLeft
	bz = 1
	cU = m.G1
	if cU == bz {
		h = f
		i = c
		j = y
		o = p
		k = e
		l = g
		n = bz
		goto a
	}
	J = gE
	goto am
an:
	N = f
	goto ao
ap:
	bA = cV
	goto aq
ar:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
ay:
	dJ = m.G1
	if dJ != 0 {
		goto az
	}
	bH = base.F64_lt(J, float64(0))
	if bH != 0 {
		goto aA
	}
	cj = math.Float64frombits(uint64(0x7ff0000000000000))
aB:
	bI = bH
	ck = cj
aC:
	aP = bI
	W = ck
	goto as
ax:
	O = 0
	cY = m.G1
	if cY == 2 {
		goto aD
	}
	Q = 25273388
	D = O
	bB = O
	bC = O
	aE = O
aE:
	c8 = m.G1
	if c8 == 2 {
		goto aF
	}
	ae = O
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	aF = bB
	r = bC
aI:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	af = aF
aK:
	dk = m.G1
	bE = 0
	if base.B2i32(dk == bE)|base.B2i32(ae == bE) != 0 {
		goto aL
	}
	ag = af
aM:
	dn = m.G1
	if dn == 0 {
		goto aN
	}
	ah = aE
aO:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ae == 1) != 0 {
		goto aP
	}
	aG = D
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
	aH = Q
	aI = aG
	aJ = ag
aS:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(ae == 2) != 0 {
		goto aT
	}
h:
	dy = m.G1
	if dy == 0 {
		goto aU
	}
i:
	dI = m.G1
	if dI == 1 {
		h = N
		i = c
		j = y
		o = J
		k = e
		l = g
		n = 2
		goto a
	}
	goto ay
aD:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c3
	D = c7
	bB = c4
	bC = c5
	aE = c6
	goto aE
g:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aO
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aN
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	goto i
aF:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ae = de
	goto aG
aH:
	dg = m.G0
	bD = dg - 16
	m.G0 = bD
	m.StepsLeft = b - 1
	dh = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aF = base.B2i32(di&-3 == 0)
	r = bD
	goto aI
aJ:
	if aF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	af = r + 8
	goto aK
aL:
	m.StepsLeft = b - 1
	dl = Fn11098(m, af)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aK = Q
		aL = D
		aM = af
		aN = aE
		aO = 0
		goto g
	}
	ag = dl
	goto aM
aN:
	do = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = do
	goto aO
aP:
	m.StepsLeft = b - 1
	dq = Fn5044(m, 0, ag, ah, Q, D)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dr = m.G1
	if dr == bF {
		aK = Q
		aL = D
		aM = ag
		aN = ah
		aO = bF
		goto g
	}
	aG = dq
	goto aQ
aR:
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aG
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = dt
	aI = du
	aJ = r + 12
	goto aS
aT:
	bG = 1
	m.StepsLeft = b - 1
	dw = Fn10953(m, aH, aI, bG, aJ)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == bG {
		aK = aH
		aL = aI
		aM = aJ
		aN = ah
		aO = 2
		goto g
	}
	goto h
aU:
	m.G0 = r + 16
	goto i
az:
	bI = N
	ck = J
	goto aC
aA:
	cj = math.Float64frombits(uint64(0xfff0000000000000))
	goto aB
at:
	ai = 0
	dL = m.G1
	if dL == 2 {
		goto aV
	}
	bh = W
	bJ = ai
	bK = ai
	bL = ai
aW:
	dT = m.G1
	if dT == 2 {
		goto aX
	}
	aQ = ai
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	ak = bJ
	al = bK
	aS = bL
a0:
	d3 = m.G1
	bN = 0
	if base.B2i32(d3 == bN)|base.B2i32(aQ == bN) != 0 {
		goto a1
	}
	s = ak
a2:
	d6 = m.G1
	if d6 == 0 {
		goto a3
	}
	aT = al
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
a6:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a7
	}
b:
	eb = m.G1
	if eb == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = m.G1
	if el == 1 {
		h = aP
		i = c
		j = y
		o = W
		k = e
		l = g
		n = 3
		goto a
	}
	an = bS
	goto au
aV:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 20
	dP = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dP)))
	gF = *(*float64)(unsafe.Add(a, uint32(aj)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bh = gF
	bJ = dS
	bK = dQ
	bL = dR
	goto aW
k:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bR
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*float64)(unsafe.Add(a, uint32(am))) = bh
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aS
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	bS = 0
	goto j
aX:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aQ = dZ
	goto aY
aZ:
	d1 = m.G0
	aR = d1 - 16
	m.G0 = aR
	m.StepsLeft = b - 1
	bM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bM
	d2 = *(*int32)(unsafe.Add(a, _consts[28]))
	ak = bM
	al = d2
	aS = aR
	goto a0
a1:
	m.StepsLeft = b - 1
	d4 = Fn5601(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bP = ak
		bQ = al
		bR = 0
		goto k
	}
	s = d4
	goto a2
a3:
	*(*float64)(unsafe.Add(a, uint32(s+12))) = bh
	aT = base.B2i32(s == 0)
	goto a4
a5:
	if aT != 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if d8&8 != 0 {
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn10560(m, s)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ea = m.G1
	if ea == bO {
		bP = s
		bQ = aT
		bR = bO
		goto k
	}
	goto b
a8:
	m.G0 = aS + 16
	bS = s
	goto j
av:
	bT = 0
	en = m.G1
	if en == 2 {
		goto a9
	}
	aU = an
	aV = c
	cl = float64(0)
	bU = bT
ba:
	ev = m.G1
	if ev == 2 {
		goto bb
	}
	aW = bT
bc:
	eC = m.G1
	if eC == 0 {
		goto bd
	}
	ap = aU
	aq = aV
	bl = cl
	aY = bU
be:
	eF = m.G1
	bX = 0
	if base.B2i32(eF == bX)|base.B2i32(aW == bX) != 0 {
		goto bf
	}
	t = aq
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	aZ = ap
bi:
	eJ = m.G1
	if eJ == 0 {
		goto bj
	}
bk:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aW == 1) != 0 {
		goto bl
	}
c:
	eN = m.G1
	if eN == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eX = m.G1
	if eX == 1 {
		h = an
		i = c
		j = y
		o = W
		k = e
		l = g
		n = 4
		goto a
	}
	a0 = b2
	goto aw
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ao)))
	gG = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aU = es
	aV = eu
	cl = gG
	bU = et
	goto ba
m:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = b1
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b0
	*(*float64)(unsafe.Add(a, uint32(ar)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = aY
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	b2 = 0
	goto l
bb:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aW = eB
	goto bc
bd:
	eD = m.G0
	aX = eD - 16
	m.G0 = aX
	bV = 12
	bi = *(*float64)(unsafe.Add(a, uint32(aU+bV)))
	bj = *(*float64)(unsafe.Add(a, uint32(aV+bV)))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto bn
	}
	if base.F64_eq(bi, float64(0)) != 0 {
		bk = math.Float64frombits(uint64(0x7ff8000000000000))
		goto n
	}
	bk = base.F64_mul(base.F64_mul(bi, base.F64_copysign(float64(1), bj)), math.Float64frombits(uint64(0x7ff0000000000000)))
n:
	m.StepsLeft = b - 1
	bW = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bW
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
	ap = bW
	aq = eE
	bl = bk
	aY = aX
	goto be
bn:
	bk = base.F64_div(bi, bj)
	goto n
bf:
	m.StepsLeft = b - 1
	eG = Fn5601(m, ap, aq, 4, 20)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bZ = ap
		b0 = aq
		b1 = 0
		goto m
	}
	t = eG
	goto bg
bh:
	*(*float64)(unsafe.Add(a, uint32(t+12))) = bl
	aZ = base.B2i32(t == 0)
	goto bi
bj:
	if aZ != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if eK&8 != 0 {
		goto c
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn10560(m, t)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eM = m.G1
	if eM == bY {
		bZ = aZ
		b0 = t
		b1 = bY
		goto m
	}
	goto c
bm:
	m.G0 = aY + 16
	b2 = t
	goto l
K:
	bm = *(*float64)(unsafe.Add(a, uint32(u+12)))
	a1 = base.F64_eq(bm, float64(0))
	if a1 != 0 {
		bc = S
		bd = u
		be = a1
		bo = bm
		goto W
	}
	T = a1
	bn = bm
	goto L
M:
	m.StepsLeft = b - 1
	e1 = Fn4258(m, S, u, 47)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		h = S
		i = u
		j = T
		o = bn
		k = e
		l = g
		n = 5
		goto a
	}
	a2 = e1
	goto N
O:
	b3 = a2 + 12
	gH = *(*float64)(unsafe.Add(a, uint32(b3)))
	a3 = b3
	X = gH
	goto P
Q:
	m.StepsLeft = b - 1
	e5 = Fn4232(m, X)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = a3
		i = u
		j = T
		o = X
		k = e
		l = g
		n = 6
		goto a
	}
	as = e5
	goto R
S:
	m.StepsLeft = b - 1
	e8 = Fn4193(m, as)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		h = as
		i = u
		j = T
		o = X
		k = e
		l = g
		n = 7
		goto a
	}
	a4 = e8
	goto T
U:
	b4 = 0
	fc = m.G1
	if fc == 2 {
		goto bo
	}
	a5 = E
	a6 = F
	a7 = G
	b5 = b4
bp:
	fl = m.G1
	if fl == 2 {
		goto bq
	}
	a8 = b4
br:
	fs = m.G1
	if fs == 0 {
		goto bs
	}
	au = a5
	av = a6
	z = b5
bt:
	fu = m.G1
	b6 = 0
	if base.B2i32(fu == b6)|base.B2i32(a8 == b6) != 0 {
		goto bu
	}
bv:
	fw = m.G1
	if fw == 0 {
		goto bw
	}
	a9 = au
bx:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(a8 == 1) != 0 {
		goto by
	}
	b8 = av
bz:
	fC = m.G1
	if fC == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fM = m.G1
	if fM == 1 {
		h = E
		i = F
		j = G
		o = Y
		k = e
		l = g
		n = 8
		goto a
	}
	bb = cb
	goto V
bo:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(at)))
	fi = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a5 = fh
	a6 = fi
	a7 = fj
	b5 = fk
	goto bp
p:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = ca
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = z
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 16
	cb = 0
	goto o
bq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	a8 = fr
	goto br
bs:
	ft = m.G0
	H = ft - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a5
	au = H + 12
	av = H + 8
	z = H
	goto bt
bu:
	b7 = 1
	m.StepsLeft = b - 1
	Fn7386(m, au, av, b7)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == b7 {
		b9 = au
		ca = 0
		goto p
	}
	goto bv
bw:
	fx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a9 = fy
	goto bx
by:
	ba = 1
	m.StepsLeft = b - 1
	fA = Fn10834(m, a9, a7, ba, z)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == ba {
		b9 = a9
		ca = ba
		goto p
	}
	b8 = fA
	goto bz
bA:
	m.G0 = z + 16
	cb = b8
	goto o
X:
	cc = 0
	fP = m.G1
	if fP == 2 {
		goto bB
	}
	cd = cc
bC:
	fW = m.G1
	if fW == 2 {
		goto bD
	}
	ce = cc
bE:
	f3 = m.G1
	if f3 == 0 {
		goto bF
	}
	bf = cd
bG:
	f5 = m.G1
	cf = 0
	if base.B2i32(f5 == cf)|base.B2i32(ce == cf) != 0 {
		goto bH
	}
bI:
	f7 = m.G1
	if f7 == 0 {
		goto bJ
	}
bK:
	gi = m.G1
	if gi == 1 {
		h = bc
		i = bd
		j = be
		o = bo
		k = e
		l = g
		n = 9
		goto a
	}
	goto Y
bB:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cd = fV
	goto bC
bL:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cg
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + ch
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bf
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + ch
	goto bK
bD:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ce = f2
	goto bE
bF:
	f4 = *(*int32)(unsafe.Add(a, _consts[26]))
	bf = f4
	goto bG
bH:
	cg = 0
	m.StepsLeft = b - 1
	Fn5036(m, bf, 25341776, cg)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bL
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ay = ax
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4259(m, I, A, ay, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = I
		i = A
		j = ay
		o = Z
		k = U
		l = V
		n = 10
		goto a
	}
	goto ad
ae:
	gp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bg = gp
	goto af
ag:
	m.StepsLeft = b - 1
	gr = Fn4193(m, bg)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = bg
		i = A
		j = ay
		o = Z
		k = U
		l = V
		n = 11
		goto a
	}
	ci = gr
	goto ah
ai:
	m.G0 = K + 16
	m.StepsLeft = b
	return az
}
func Fn4315(m *base.Module) {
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
	bM = *(*int32)(unsafe.Add(a, _consts[29]))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	P = bN
	y = aR
	Q = bM
	goto s
t:
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 27869904
	goto u
v:
	aT = 2
	R = 0
	bQ = m.G1
	if bQ == aT {
		goto aq
	}
	o = aT
	z = 25347231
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
	ca = Fn10976(m)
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
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	if int32(uint32(cd)>>(uint(o)%32))&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S
	T = t + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	cf = Fn11098(m, T)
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
	ck = Fn5044(m, 0, B, C, z, S)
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
	cn = Fn5050(m, o)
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
	Fn5049(m, U, aq)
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
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(cD)
	goto d
y:
	cF = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cX = Fn7612(m, aa, at, au, a0)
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
	db = Fn4308(m, d)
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
	dg = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dy = Fn7612(m, ab, ay, az, a5)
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
	dM = Fn4308(m, e)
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
	dR = *(*int32)(unsafe.Add(a, _consts[31]))
	dS = *(*int32)(unsafe.Add(a, _consts[33]))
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
	dV = Fn9946(m, 25306387, 4)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = aB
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
	Fn10694(m, ae, p, af)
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
	ek = *(*int32)(unsafe.Add(a, _consts[29]))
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
	en = Fn9954(m, p)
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
	ep = Fn10918(m, ae, 2929, aF, aE)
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
	eD = *(*int32)(unsafe.Add(a, _consts[31]))
	eE = *(*int32)(unsafe.Add(a, _consts[34]))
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
	eH = Fn9946(m, 25314983, 4)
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
	*(*int32)(unsafe.Add(a, _consts[34])) = aG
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
	Fn10694(m, ai, q, aj)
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
	e6 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	e9 = Fn9954(m, q)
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
	fb = Fn10918(m, ai, 2929, aK, aJ)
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
	fp = Fn4308(m, d)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = N
	bq = Q + 228
	*(*int32)(unsafe.Add(a, uint32(bq))) = N
	aL = bq
	goto ad
ae:
	m.StepsLeft = b - 1
	ft = Fn4308(m, e)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = al
	*(*int32)(unsafe.Add(a, uint32(Q+232))) = al
	fw = *(*int32)(unsafe.Add(a, _consts[35]))
	fx = *(*int32)(unsafe.Add(a, _consts[37]))
	am = fx
	an = fw
	goto ah
ai:
	m.StepsLeft = b - 1
	fz = Fn4316(m, am, an)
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
	fC = *(*int32)(unsafe.Add(a, _consts[36]))
	fD = *(*int32)(unsafe.Add(a, _consts[37]))
	aM = fD
	aN = fC
	goto al
am:
	m.StepsLeft = b - 1
	fF = Fn4316(m, aM, aN)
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
func Fn4534(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ce, cf, cg, ch, ci, U, cj, ck, cl, cm, e, a5, a6, a7, cn int32
	var co, cp, cq, cr, cs, ct, s, cu, cv, a8, a9, ba, b, aw, z, cw int32
	var cx, ax, V, cy, n, bb, cz, cA, bc, bd, cB, W, cC, X, cD, be int32
	var bf, ay, A, cE, bg, Y, cF, cG, cH, cI, cJ, B, cK, cL, cM, cN int32
	var cO, t, Z, bh, bi, bj, cP, cQ, cR, cS, cT, cU, cV, az, cW, cX int32
	var p, bk, C, aa, ab, cY, bl, cZ, c0, D, c1, aA, c2, aB, ac, c3 int32
	var c4, bm, ad, bn, c5, aC, c6, c7, aD, c8, bo, bp, bq, c9, br, bs int32
	var bt, da, db, dc, dd, de, df, E, dg, dh, di, bu, dj, ae, dk, dl int32
	var F, bv, dm, aE, u, aF, dn, bw, bx, f, q, do, af, dp, by, bz int32
	var bA, aG, aH, dq, aI, dr, ds, dt, du, dv, v, dw, dx, dy, dz, dA int32
	var dB, ag, ah, aJ, ai, aK, bB, dC, G, dD, dE, dF, dG, dH, dI, dJ int32
	var aL, dK, bC, aM, dL, dM, i, dN, dO, bD, H, dP, aN, aO, bE, dQ int32
	var aP, bF, dR, bG, dS, dT, bH, bI, bJ, bK, dU, dV, dW, dX, dY, dZ int32
	var w, d0, d1, d2, bL, bM, d3, bN, d, bO, d4, I, d5, d6, aj, d7 int32
	var o, d8, aQ, bP, bQ, bR, d9, bS, J, ea, eb, aR, K, ec, ak, ed int32
	var ee, ef, eg, eh, L, ei, ej, ek, el, em, x, al, bT, bU, bV, en int32
	var eo, ep, eq, er, es, et, aS, eu, ev, r, bW, N, am, an, ew, bX int32
	var ex, ey, O, ez, aT, eA, aU, ao, eB, eC, bY, ap, bZ, eD, aV, eE int32
	var eF, aW, eG, b0, b1, b2, eH, b3, b4, b5, eI, eJ, eK, eL, eM, eN int32
	var P, eO, eP, eQ, b6, eR, aq, eS, b7, aX, aY, eT, aZ, b8, k, l int32
	var eU, eV, ar, eW, eX, eY, g, h, j, eZ, e0, a0, e1, a1, e2, e3 int32
	var e4, e5, e6, as, e7, e8, e9, fa, at, a2, a3, a4, fb, fc, fd, fe int32
	var ff, fg, fh, fi, b9, ca, fj, fk, cb, fl, fm, fn, fo, fp, fq, fr int32
	var au, fs, ft, fu, cc, fv, cd, fw, Q, R, S, T, fx, fy, fz, fA int32
	var fB, fC, av, fD, fE, fF int32
	var fG, fH, fI float64
	y = 0
	ce = m.G1
	if ce == 2 {
		goto y
	}
	e = l0
	a5 = y
	a6 = y
	a7 = y
z:
	cn = m.G1
	if cn == 2 {
		goto A
	}
	s = y
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	b = a5
	aw = a6
	z = a7
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	V = aw
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	n = V
	bb = y
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	A = n
J:
	cE = m.G1
	bg = 0
	if base.B2i32(cE == bg)|base.B2i32(s == bg) != 0 {
		goto K
	}
	ae = b
L:
	dk = m.G1
	if dk == 0 {
		goto M
	}
	F = ae
	bv = A
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	u = F
	aF = bv
h:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	bx = aF
Q:
	f = u
	q = bx
c:
	do = m.G1
	if do != 0 {
		goto R
	}
	af = base.B2i32(f == 0)
S:
	dp = m.G1
	if dp == 0 {
		goto T
	}
	aH = af
U:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
	bN = f
W:
	d = bN
	bO = aH
X:
	d4 = m.G1
	if d4 != 0 {
		goto Y
	}
	I = base.B2i32(d == 2)
Z:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	aj = I
ab:
	d7 = m.G1
	if d7 == 0 {
		goto ac
	}
	K = aj
ad:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(s == 2) != 0 {
		goto ae
	}
	aq = d
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	aX = aq
	aY = K
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	b8 = aX
aj:
	k = b8
	l = aY
b:
	eU = m.G1
	if eU == 0 {
		goto ak
	}
	ar = e
al:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(s == 3) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	g = ar
	h = k
	j = l
a:
	eZ = m.G1
	if eZ == 0 {
		goto ap
	}
	a0 = g
aq:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(s == 4) != 0 {
		goto ar
	}
	cd = h
as:
	fw = m.G1
	if fw == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e = cj
	a5 = ck
	a6 = cl
	a7 = cm
	goto z
d:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = T
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = z
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	m.StepsLeft = c
	return 0
A:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	s = ct
	goto B
C:
	cv = m.G0
	a8 = 16
	a9 = cv - a8
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e+a8)))
	b = ba
	aw = base.B2i32(ba == 0)
	z = a9
	goto D
E:
	if aw != 0 {
		goto g
	}
	if b&3 != 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if cx&31 != 4 {
		goto g
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b+12)))
	ax = base.F64_ne(fG, float64(0))
	if ax != 0 {
		f = b
		q = ax
		goto c
	}
	g = e
	h = b
	j = ax
	goto a
g:
	V = b & 1
	goto F
G:
	if V != 0 {
		u = b
		aF = V
		goto h
	}
	n = b & 2
	bb = base.B2i32(b == 0)
	goto H
I:
	if bb != 0 {
		goto i
	}
	if n != 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cA&31 - 4 {
	case 0:
		F = b
		bv = n
		goto N
	default:
	case 6:
		u = b
		aF = n
		goto h
	case 11:
		goto au
	}
i:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if cB&32 != 0 {
		ay = n
		goto j
	}
	W = 0
	cC = base.B2i32(base.B2i32(n == W) == base.B2i32(b == W))
	if base.B2i32(n == W) == base.B2i32(b == W) {
		f = b
		q = cC
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cD = *(*int32)(unsafe.Add(a, _consts[39]))
	if X == cD {
		ay = X
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[40]))
	bf = base.B2i32(be == X)
	if be == X {
		f = b
		q = bf
		goto c
	}
	ay = bf
j:
	A = ay
	goto J
au:
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = base.B2i32(bc != 1)
	if bc != 1 {
		f = b
		q = bd
		goto c
	}
	g = e
	h = b
	j = bd
	goto a
K:
	Y = 0
	cF = m.G1
	if cF == 2 {
		goto av
	}
	t = b
	Z = 1
	bh = Y
	bi = Y
	bj = Y
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	az = Y
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	C = bh
	aa = bi
	ab = bj
aA:
	cY = m.G1
	bl = 0
	if base.B2i32(cY == bl)|base.B2i32(az == bl) != 0 {
		goto aB
	}
	D = aa
aC:
	c1 = m.G1
	if c1 != 0 {
		goto aD
	}
	aA = base.B2i32(D == 0)
aE:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	bn = D
aG:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(az == 1) != 0 {
		goto aH
	}
	aD = t
aI:
	c8 = m.G1
	if c8 != 0 {
		goto aJ
	}
	if aD&-3 != 0 {
		goto aK
	}
	bo = 0
aL:
	bp = bo
aM:
	bq = bp
aN:
	c9 = m.G1
	if c9 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dj = m.G1
	if dj == 1 {
		Q = e
		R = b
		S = A
		T = 0
		goto d
	}
	ae = bu
	goto L
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = cK
	Z = cO
	bh = cL
	bi = cM
	bj = cN
	goto aw
l:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bt
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bs
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bu = 0
	goto k
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	az = cV
	goto ay
az:
	cX = m.G0
	p = cX - 32
	m.G0 = p
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 303130
	C = p
	aa = bk
	ab = p + 8
	goto aA
aB:
	m.StepsLeft = c - 1
	cZ = Fn10833(m, aa, t, 140, ab)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		br = aa
		bs = ab
		bt = 0
		goto l
	}
	D = cZ
	goto aC
aD:
	aA = ab
	goto aE
aF:
	if aA != 0 {
		ad = D
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aB == 0 {
		ad = aB
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c3&15 != 1 {
		ad = ac
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if c4 != 3678 {
		ad = ac
		goto e
	}
	if t == Z {
		goto aP
	}
	bm = 0
aQ:
	bq = bm
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	bn = ad
	goto aG
aP:
	bm = 6
	goto aQ
aH:
	aC = 1
	m.StepsLeft = c - 1
	c6 = Fn10834(m, t, 140, aC, C)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == aC {
		br = bn
		bs = aA
		bt = aC
		goto l
	}
	aD = c6
	goto aI
aJ:
	bp = aD
	goto aM
aK:
	bo = 6
	goto aL
aO:
	m.G0 = C + 32
	bu = bq
	goto k
M:
	if ae != 0 {
		g = e
		h = ae
		j = A
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = dl
	q = A
	goto c
O:
	fH = *(*float64)(unsafe.Add(a, uint32(F+12)))
	aE = base.F64_eq(fH, float64(0))
	if aE != 0 {
		g = e
		h = F
		j = aE
		goto a
	}
	f = F
	q = aE
	goto c
P:
	bw = base.B2i32(u == 1)
	if u == 1 {
		g = e
		h = u
		j = bw
		goto a
	}
	bx = bw
	goto Q
R:
	af = q
	goto S
T:
	if af != 0 {
		aG = af
		goto m
	}
	by = f & 3
	if by != 0 {
		aG = by
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = base.B2i32(bz&31 == 15)
	if bz&31 == 15 {
		d = f
		bO = bA
		goto X
	}
	aG = bA
m:
	aH = aG
	goto U
V:
	aI = 0
	dr = m.G1
	if dr == 2 {
		goto aR
	}
	ag = f
	ah = 15
	aJ = 25241543
	ai = 3521
	aK = aI
	bB = aI
aS:
	dC = m.G1
	if dC != 0 {
		goto aT
	}
	G = 2
aU:
	dD = m.G1
	if dD == 2 {
		goto aV
	}
	aL = aI
aW:
	dK = m.G1
	bC = 0
	if base.B2i32(dK == bC)|base.B2i32(aL == bC) != 0 {
		goto aX
	}
	i = aK
aY:
	dN = m.G1
	if dN == 0 {
		goto aZ
	}
	aP = ah
	bF = G
a0:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aL == 1) != 0 {
		goto a1
	}
a2:
	dT = m.G1
	if dT == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bM = 1
	d3 = m.G1
	if d3 == bM {
		Q = e
		R = f
		S = aH
		T = bM
		goto d
	}
	bN = bL
	goto W
o:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bK
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bI
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bL = 0
	goto n
aR:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ag = dw
	ah = dx
	aJ = dy
	ai = dz
	aK = dA
	bB = dB
	goto aS
aT:
	G = bB
	goto aU
aV:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aL = dJ
	goto aW
aX:
	aM = 0
	m.StepsLeft = c - 1
	dL = Fn11014(m, ag, ai, aM, aM)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bH = ah
		bI = G
		bJ = aK
		bK = aM
		goto o
	}
	i = dL
	goto aY
aZ:
	switch i - 2 {
	case 0, 8:
		bE = G
		goto a4
	default:
	}
	if i == 0 {
		goto p
	}
	if i&3 != 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = G
	aO = dO & 31
q:
	if aO != ah {
		goto a5
	}
	bE = i
a4:
	bL = bE
	goto n
a5:
	m.StepsLeft = c - 1
	dQ = Fn9956(m, ai)
	a = m.M
	c = m.StepsLeft
	aP = dQ
	bF = aN
	goto a0
p:
	bD = 1
	H = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(H) <= 5)&(int32(base.Ui32(int32(43))>>(uint(H)%32))&bD) == 0 {
		aN = H
		aO = i&bD | 20
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[41])))
	aN = H
	aO = dP
	goto q
a1:
	m.StepsLeft = c - 1
	Fn5102(m, ag, aJ, aP, i)
	a = m.M
	c = m.StepsLeft
	bG = 1
	dS = m.G1
	if dS == bG {
		bH = aP
		bI = bF
		bJ = i
		bK = bG
		goto o
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	I = bO
	goto Z
aa:
	if I != 0 {
		k = d
		l = I
		goto b
	}
	if d == 0 {
		goto r
	}
	if d&3 != 0 {
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&31 == 4 {
		k = d
		l = I
		goto b
	}
r:
	aj = d & 1
	goto ab
ac:
	if aj != 0 {
		aQ = aj
		goto s
	}
	o = d & 2
	if d == 0 {
		goto t
	}
	if o != 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch d8&31 - 4 {
	case 0:
		aX = d
		aY = o
		goto ah
	default:
	case 6:
		aQ = o
		goto s
	case 11:
		goto a6
	}
t:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if d9&32 != 0 {
		aR = o
		goto u
	}
	bS = 0
	if base.B2i32(o == bS) == base.B2i32(d == bS) {
		k = d
		l = o
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ea = *(*int32)(unsafe.Add(a, _consts[39]))
	if J == ea {
		aR = J
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, _consts[40]))
	if eb == J {
		k = d
		l = J
		goto b
	}
	aR = J
u:
	K = aR
	goto ad
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bR = base.B2i32(bQ != 1)
	if bQ != 1 {
		k = bR
		l = o
		goto b
	}
	g = e
	h = bR
	j = o
	goto a
s:
	bP = base.B2i32(d != 1)
	if d != 1 {
		k = bP
		l = aQ
		goto b
	}
	g = e
	h = bP
	j = aQ
	goto a
ae:
	ak = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	x = d
	al = 1
	bT = ak
	bU = ak
	bV = ak
a8:
	en = m.G1
	if en == 2 {
		goto a9
	}
	aS = ak
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	N = bT
	am = bU
	an = bV
bc:
	ew = m.G1
	bX = 0
	if base.B2i32(ew == bX)|base.B2i32(aS == bX) != 0 {
		goto bd
	}
	O = am
be:
	ez = m.G1
	if ez != 0 {
		goto bf
	}
	aT = base.B2i32(O == 0)
bg:
	eA = m.G1
	if eA == 0 {
		goto bh
	}
	bZ = O
bi:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aS == 1) != 0 {
		goto bj
	}
	aW = x
bk:
	eG = m.G1
	if eG != 0 {
		goto bl
	}
	if aW&-3 != 0 {
		goto bm
	}
	b0 = 0
bn:
	b1 = b0
bo:
	b2 = b1
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eR = m.G1
	if eR == 1 {
		Q = e
		R = d
		S = K
		T = 2
		goto d
	}
	aq = b6
	goto af
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+12))
	el = *(*int32)(unsafe.Add(a, uint32(L)+16))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = ei
	al = em
	bT = ej
	bU = ek
	bV = el
	goto a8
w:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b5
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b4
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	b6 = 0
	goto v
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aS = et
	goto ba
bb:
	ev = m.G0
	r = ev - 32
	m.G0 = r
	bW = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	N = r
	am = bW
	an = r + 8
	goto bc
bd:
	m.StepsLeft = c - 1
	ex = Fn10833(m, am, x, 140, an)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		b3 = am
		b4 = an
		b5 = 0
		goto w
	}
	O = ex
	goto be
bf:
	aT = an
	goto bg
bh:
	if aT != 0 {
		ap = O
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aU == 0 {
		ap = aU
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eB&15 != 1 {
		ap = ao
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if eC != 3678 {
		ap = ao
		goto f
	}
	if x == al {
		goto br
	}
	bY = 0
bs:
	b2 = bY
	goto bp
f:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	bZ = ap
	goto bi
br:
	bY = 6
	goto bs
bj:
	aV = 1
	m.StepsLeft = c - 1
	eE = Fn10834(m, x, 140, aV, N)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == aV {
		b3 = bZ
		b4 = aT
		b5 = aV
		goto w
	}
	aW = eE
	goto bk
bl:
	b1 = aW
	goto bo
bm:
	b0 = 6
	goto bn
bq:
	m.G0 = N + 32
	b6 = b2
	goto v
ag:
	b7 = base.B2i32(aq == 0)
	if aq == 0 {
		k = b7
		l = K
		goto b
	}
	g = e
	h = b7
	j = K
	goto a
ai:
	fI = *(*float64)(unsafe.Add(a, uint32(aX+12)))
	aZ = base.F64_eq(fI, float64(0))
	if aZ != 0 {
		g = e
		h = aZ
		j = aY
		goto a
	}
	b8 = aZ
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	eV = *(*int32)(unsafe.Add(a, _consts[42]))
	ar = eV
	goto al
am:
	m.StepsLeft = c - 1
	Fn5036(m, ar, 25241519, z)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		Q = ar
		R = k
		S = l
		T = 3
		goto d
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	e0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a0 = e0
	goto aq
ar:
	a1 = 0
	e2 = m.G1
	if e2 == 2 {
		goto bt
	}
	at = a0
	a2 = 3521
	a3 = a1
	a4 = a1
bu:
	fb = m.G1
	fc = m.G1
	if fc == 2 {
		goto bv
	}
	b9 = a1
bw:
	if base.B2i32(fb == 0)|base.B2i32(b9 == 0) != 0 {
		goto bx
	}
	cb = at
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fv = m.G1
	if fv == 1 {
		Q = a0
		R = h
		S = j
		T = 4
		goto d
	}
	cd = cc
	goto as
bt:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(as)))
	e8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = e7
	a2 = e8
	a3 = e9
	a4 = fa
	goto bu
bA:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a4
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	cc = 0
	goto x
bv:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	b9 = fi
	goto bw
bx:
	ca = 1
	m.StepsLeft = c - 1
	fj = Fn10867(m, at, a2, a3, a4, ca)
	a = m.M
	c = m.StepsLeft
	fk = m.G1
	if fk == ca {
		goto bA
	}
	cb = fj
	goto by
bz:
	cc = cb
	goto x
at:
	m.G0 = z + 16
	m.StepsLeft = c
	return cd
}
func Fn4596(m *base.Module, l0 int32, l1 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, _consts[44]))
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
	be = Fn9946(m, 25251912, 8)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = T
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
	bx = Fn10642(m, F, U, 2)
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
	bM = Fn7407(m, f)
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
	bR = *(*int32)(unsafe.Add(a, _consts[44]))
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
	bU = Fn9946(m, 25251912, 8)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = Z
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
	cd = Fn10642(m, K, aa, 2)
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
	cs = Fn7407(m, o)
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
	cv = Fn4597(m, d, c, n, p)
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
	cy = *(*int32)(unsafe.Add(a, _consts[43]))
	N = 0
	B = cy
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn4561(m, d)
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
	cD = *(*int32)(unsafe.Add(a, _consts[45]))
	if cD <= aG {
		C = 0
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[46])))
	C = cE
f:
	cF = *(*int32)(unsafe.Add(a, _consts[47]))
	if cF != C {
		goto aC
	}
	aH = 25360698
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
	cI = Fn4561(m, c)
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
	cL = *(*int32)(unsafe.Add(a, _consts[45]))
	if cL <= aI {
		s = 0
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[46])))
	s = cM
g:
	aJ = 25360698
	aK = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn5036(m, B, 25203596, r)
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
func Fn4622(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = base.B2i32(c != 28498788)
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
	bS = base.B2i32(I&-2 != 27746912)
	if I&-2 != 27746912 {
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
	bV = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bY&16777215<<4)+uint32(_consts[50])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(ae<<4)+uint32(_consts[46])))
	af = bW
	goto au
y:
	m.StepsLeft = b - 1
	b0 = Fn4560(m, J)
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
	b4 = Fn4565(m, d)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[48]))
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
	aX = *(*int32)(unsafe.Add(a, _consts[29]))
	aY = *(*int32)(unsafe.Add(a, _consts[48]))
	if aY != 0 {
		Q = aY
		goto h
	}
	m.StepsLeft = b - 1
	aZ = Fn11093(m)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a6 != 0 {
		ak = a6
		goto i
	}
	m.StepsLeft = b - 1
	a7 = Fn11093(m)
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
	Fn11437(m, al, S, am, am, P)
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
	c5 = Fn12676(m, U)
	a = m.M
	b = m.StepsLeft
	w = c5 + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	c7 = Fn5775(m, w)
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
	dl = *(*int32)(unsafe.Add(a, _consts[49]))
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
	dD = Fn9397(m, W, at, au)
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
	dX = *(*int32)(unsafe.Add(a, _consts[49]))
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
	dS = *(*int32)(unsafe.Add(a, _consts[29]))
	if dS != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn12692(m, X)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ax + 16
	goto a0
a1:
	bj = *(*int32)(unsafe.Add(a, _consts[48]))
	if bj == 0 {
		goto a2
	}
	D = bj
a3:
	if D == 0 {
		Y = D
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, _consts[51]))
	if dU != 0 {
		Y = D
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5700(m, dV, X)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	dW = Fn5582(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, dW, X)
	a = m.M
	b = m.StepsLeft
	goto d
a2:
	m.StepsLeft = b - 1
	ay = Fn11093(m)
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
	dZ = Fn9386(m, E, x, 2147483647)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = d3
	goto ae
af:
	m.StepsLeft = b - 1
	d5 = Fn9393(m, aa, Z, F, 2169)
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
	ep = Fn4619(m)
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
	es = Fn4557(m, bq)
	a = m.M
	b = m.StepsLeft
	bs = es
	goto m
a6:
	eF = *(*int32)(unsafe.Add(a, _consts[49]))
	aF = eF
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn9393(m, aF, 25237711, ac, 2169)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = ac
	goto bb
an:
	eL = *(*int32)(unsafe.Add(a, _consts[48]))
	if eL == 0 {
		goto bk
	}
bl:
	m.G0 = o + 16
	goto ao
bk:
	q = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn10052(m, q, bt)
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
	Fn10034(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto bn
}
func Fn4962(m *base.Module, l0 int32, l1 int32) int32 {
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
	dA = *(*int32)(unsafe.Add(a, _consts[53]))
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
	dR = Fn10642(m, ag, aQ, 2)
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
	ek = Fn10642(m, ah, aR, 2)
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
	eP = Fn7579(m, L)
	a = m.M
	b = m.StepsLeft
	aS = eP
	goto bb
bc:
	m.StepsLeft = b - 1
	eR = Fn9510(m, aS, L)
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
	e5 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	fo = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fo
	ak = N + 8
	al = N
	goto bl
bm:
	m.StepsLeft = b - 1
	fq = Fn9568(m, ak)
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
	fu = Fn7613(m, aX, am, aU)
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
	fI = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn10658(m, ao)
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
	f2 = Fn10662(m, ao, a0, ap)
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
	gg = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn10658(m, ar)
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
	gB = Fn10662(m, ar, a4, as)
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
	Fn5234(m, a8, 6, 10)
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
	hj = Fn11091(m)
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
	if ba == 27746980 {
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
	Fn5076(m, S, 27746980)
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
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[56]))))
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
	Fn5077(m, r, 25220169)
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
	hR = *(*int32)(unsafe.Add(a, _consts[57]))
	bb = hR
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5036(m, bb, 25220078, 0)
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
	h7 = Fn11091(m)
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
	Fn5606(m, p, B)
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
	C = 2454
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
	iy = *(*int32)(unsafe.Add(a, _consts[58]))
	cJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if cJ != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	cK = Fn11093(m)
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
	iD = Fn5611(m, aA, bo, cN, 27746980)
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
	Fn5617(m, v)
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
	iI = Fn8100(m, C, bl)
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
	iL = Fn4813(m, v, bp, 0, 6)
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
	Fn5606(m, p, w)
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
	if bv == 27746980 {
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
	Fn5076(m, F, 27746980)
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
	jx = Fn4834(m, aK, bt, bu, 0)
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
	Fn5077(m, G, 25220169)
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
	jE = *(*int32)(unsafe.Add(a, _consts[57]))
	bx = jE
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn5036(m, bx, 25220078, 0)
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
	Fn5234(m, bC, 6, 10)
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
func Fn5059(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9954(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bV, bW, bX, bY, bZ, r, b0, b1, b2, b3, b4, b5, b6, e, R int32
	var d, a0, am, S, a1, b7, b8, b9, ca, cb, cc, cd, n, ce, L, cf int32
	var a2, an, T, ao, cg, U, ap, aq, ar, ch, a3, V, ci, cj, ck, cl int32
	var cm, W, cn, co, cp, cq, as, X, Y, a4, cr, cs, ct, cu, cv, cw int32
	var cx, at, cy, cz, a5, N, cA, a6, cB, cC, au, cD, av, cE, aw, cF int32
	var cG, a7, cH, a8, a9, cI, cJ, cK, cL, cM, cN, Z, cO, cP, cQ, ba int32
	var cR, bb, c, ax, l, g, cS, bc, aa, o, cT, cU, ab, cV, ay, cW int32
	var cX, cY, cZ, c0, az, c1, c2, c3, p, aA, bd, c4, c5, c6, c7, c8 int32
	var c9, da, aB, db, be, aC, H, dc, dd, de, bf, bg, df, bh, dg, dh int32
	var aD, di, aE, dj, dk, bi, dl, bj, ac, dm, bk, bl, dn, do, dp, dq int32
	var dr, ds, aF, dt, du, dv, bm, bn, dw, O, dx, aG, dy, dz, bo, s int32
	var I, dA, dB, bp, dC, dD, aH, q, dE, ad, aI, bq, br, ae, af, J int32
	var bs, bt, P, dF, dG, ag, dH, dI, dJ, ah, dK, bu, bv, aJ, h, i int32
	var j, dL, dM, k, dN, dO, bw, bx, by, bz, f, dP, dQ, bA, dR, dS int32
	var ai, dT, dU, dV, dW, dX, dY, bB, dZ, d0, aj, aK, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, bC, d9, ea, bD, eb, ec, ed, ee, ef, eg, eh, bE int32
	var ei, ej, ek, bF, el, Q, em, bG, bH, t, u, v, w, x, en, ak int32
	var aL, aM, aN, aO, aP, aQ, eo, ep, eq, er, es, et, eu, ev, aR, ew int32
	var ex, ey, ez, eA, eB, eC, bI, eD, bJ, eE, aS, eF, bK, bL, eG, eH int32
	var eI, eJ, eK, eL, eM, bM, eN, eO, eP, eQ, eR, eS, eT, bN, aT, aU int32
	var aV, aW, aX, aY, eU, eV, al, eW, eX, eY, bO, bP, bQ, bR, bS, bT int32
	var bU, eZ, e0, aZ, e1, e2, e3, y, z, A, B, C, D, E, F, e4 int32
	var e5, e6, e7, e8, e9, G, fa, fb, fc int32
	K = 0
	bV = m.G1
	if bV == 2 {
		goto o
	}
	e = l0
	R = l1
	d = l2
	a0 = K
	am = K
	S = K
	a1 = K
p:
	b7 = m.G1
	if b7 == 2 {
		goto q
	}
	n = K
r:
	ce = m.G1
	if ce != 0 {
		goto s
	}
	L = base.B2i32(R == 2)
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	U = R
	ap = L
	aq = am
	ar = a1
v:
	ch = m.G1
	a3 = 0
	if base.B2i32(ch == a3)|base.B2i32(n == a3) != 0 {
		goto w
	}
	bb = U
x:
	c = bb
	ax = ap
	l = aq
	g = ar
f:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	aa = ax
	o = S
z:
	cT = m.G1
	if cT == 0 {
		goto A
	}
	ab = aa
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 1) != 0 {
		goto C
	}
	O = ab
D:
	dx = m.G1
	if dx == 0 {
		goto E
	}
	P = O
F:
	dF = m.G1
	if dF == 0 {
		goto G
	}
	ag = e
H:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(n == 2) != 0 {
		goto I
	}
	ah = ag
J:
	dK = m.G1
	if dK == 0 {
		goto K
	}
	bv = ah
L:
	aJ = bv
	h = P
	i = l
	j = o
g:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	bx = aJ
	by = d
N:
	bz = bx
	f = by
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto P
	}
	ai = bz
Q:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(n == 3) != 0 {
		goto R
	}
	Q = f
S:
	em = m.G1
	if em == 0 {
		goto T
	}
	bH = ai
U:
	t = bH
	u = Q
	v = h
	w = i
	x = j
b:
	en = m.G1
	if en == 0 {
		goto V
	}
	ak = t
	aL = c
	aM = u
	aN = v
	aO = w
	aP = x
	aQ = g
W:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(n == 4) != 0 {
		goto X
	}
Y:
	eT = m.G1
	if eT == 0 {
		goto Z
	}
	bN = ak
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
aa:
	eU = m.G1
	if eU == 0 {
		goto ab
	}
	al = bN
ac:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(n == 5) != 0 {
		goto ad
	}
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
	bO = al
	bP = aT
	bQ = aU
	bR = aV
	bS = aW
	bT = aX
	bU = aY
ag:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	aZ = bO
ai:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(n == 6) != 0 {
		goto aj
	}
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 28
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = b0
	R = b6
	d = b1
	a0 = b2
	am = b3
	S = b4
	a1 = b5
	goto p
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = F
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = E
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 28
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
	n = cd
	goto r
s:
	L = a0
	goto t
u:
	if L == 0 {
		goto am
	}
	an = 1
	T = *(*int32)(unsafe.Add(a, uint32(e+76)))
	if T&an != 0 {
		ak = e
		aL = T
		aM = d
		aN = L
		aO = am
		aP = S
		aQ = an
		goto W
	}
	ao = base.B2i32(T == 2)
	if ao == 0 {
		goto an
	}
	cg = *(*int32)(unsafe.Add(a, _consts[59]))
	U = cg
	ap = ao
	aq = 1
	ar = 0
	goto v
am:
	a2 = 1
	c = R
	ax = L
	l = a2
	g = a2
	goto f
an:
	c = T
	ax = ao
	l = 0
	g = an
	goto f
w:
	V = 0
	ci = m.G1
	if ci == 2 {
		goto ao
	}
	as = U
	X = V
	Y = V
	a4 = V
ap:
	cr = m.G1
	if cr == 2 {
		goto aq
	}
	at = V
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	N = a4
at:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(at == a6) != 0 {
		goto au
	}
	au = X
av:
	cD = m.G1
	if cD == 0 {
		goto aw
	}
	av = au
ax:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(at == 1) != 0 {
		goto ay
	}
	a7 = Y
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		y = e
		z = U
		A = d
		B = ap
		C = aq
		D = S
		E = ar
		F = 0
		goto a
	}
	bb = ba
	goto x
ao:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	co = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	as = cn
	X = cq
	Y = co
	a4 = cp
	goto ap
i:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a9
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = as
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = N
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	ba = 0
	goto h
aq:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	at = cx
	goto ar
as:
	cz = m.G0
	a5 = cz - 16
	m.G0 = a5
	N = a5
	goto at
au:
	m.StepsLeft = b - 1
	cB = Fn9495(m, X, Y)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		a8 = X
		a9 = 0
		goto i
	}
	au = cB
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = au
	av = N + 12
	goto ax
ay:
	aw = 1
	m.StepsLeft = b - 1
	cF = Fn7613(m, aw, av, as)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aw {
		a8 = av
		a9 = aw
		goto i
	}
	a7 = cF
	goto az
aA:
	m.G0 = N + 16
	ba = a7
	goto h
y:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = bc
	o = bc - 2
	goto z
A:
	switch o {
	case 0:
		aJ = e
		h = aa
		i = l
		j = o
		goto g
	default:
		P = aa
		goto F
	case 8:
	}
	if l != 0 {
		cU = *(*int32)(unsafe.Add(a, _consts[55]))
		ab = cU
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	m.StepsLeft = b
	return c
C:
	ay = 0
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	p = c
	aA = ab
	bd = ay
aC:
	c4 = m.G1
	if c4 == 2 {
		goto aD
	}
	aB = ay
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	aC = ay
	H = bd
aG:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aH
	}
	if aC != 0 {
		ac = H
		goto c
	}
	if p&3 != 0 {
		ac = H
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	bf = base.B2i32(de&30 != 2)
aI:
	if bf != 0 {
		goto aJ
	}
	bg = 1
aK:
	if bg != 0 {
		goto aL
	}
	aE = p
aM:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aB == 1) != 0 {
		goto aN
	}
	bj = H
aO:
	ac = bj
c:
	dm = m.G1
	if dm == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bn = 1
	dw = m.G1
	if dw == bn {
		y = e
		z = c
		A = d
		B = ab
		C = l
		D = o
		E = g
		F = bn
		goto a
	}
	O = bm
	goto D
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	c2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	p = c1
	aA = c2
	bd = c3
	goto aC
k:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bl
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = H
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bm = 0
	goto j
aD:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aB = da
	goto aE
aF:
	be = 0
	aC = base.B2i32(p == be)
	H = be
	goto aG
aH:
	bf = aC
	goto aI
aJ:
	bg = dc
	goto aK
aL:
	df = m.G1
	bh = 0
	if base.B2i32(df == bh)|base.B2i32(aB == bh) != 0 {
		goto aQ
	}
	aD = p
aR:
	di = m.G1
	if di|aD == 0 {
		ac = H
		goto c
	}
	aE = aD
	goto aM
aQ:
	m.StepsLeft = b - 1
	dg = Fn10629(m, p)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bk = p
		bl = 0
		goto k
	}
	aD = dg
	goto aR
aN:
	m.StepsLeft = b - 1
	dk = Fn10674(m, aE, aA)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dl = m.G1
	if dl == bi {
		bk = aE
		bl = bi
		goto k
	}
	bj = dk
	goto aO
aP:
	bm = ac
	goto j
E:
	if O != 0 {
		t = e
		u = d
		v = O
		w = l
		x = o
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bo = dy + dz<<2
	if uint32(aG) < uint32(bo) {
		goto aS
	}
	bq = O
	br = aG
aT:
	ae = bq
	af = br
	J = 0
d:
	if J != 0 {
		goto aU
	}
	bs = e + 76
aV:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	aJ = bt
	h = ae
	i = af
	j = J
	goto g
aS:
	s = aG
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+16)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dA&128 != 0 {
		ad = I
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bp = 4
	dC = *(*int32)(unsafe.Add(a, uint32(dB+bp)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+84))))
	switch dD&31 - bp {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		ad = I
	}
e:
	aI = s + 28
	if uint32(aI) < uint32(bo) {
		s = aI
		goto aW
	}
	bq = ad
	br = aI
	goto aT
aY:
	aH = I - 12
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if q == 0 {
		goto l
	}
	if q&3 != 0 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if dE&31 == 26 {
		ad = q
		goto e
	}
	ae = q
	af = s
	J = aH
	goto d
aX:
	ae = I
	af = s
	J = I - 12
	goto d
l:
	if q&1 == 0 {
		ae = q
		af = s
		J = aH
		goto d
	}
	ad = q
	goto e
aU:
	bs = J
	goto aV
G:
	dG = *(*int32)(unsafe.Add(a, _consts[60]))
	ag = dG
	goto H
I:
	m.StepsLeft = b - 1
	dI = Fn7598(m, P, ag)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		y = ag
		z = c
		A = d
		B = P
		C = l
		D = o
		E = g
		F = 2
		goto a
	}
	ah = dI
	goto J
K:
	bu = base.B2i32(ah == 0)
	if ah == 0 {
		bN = bu
		aT = c
		aU = d
		aV = P
		aW = l
		aX = o
		aY = g
		goto aa
	}
	bv = bu
	goto L
M:
	dM = base.B2i32(g == 0)
	if g == 0 {
		t = dM
		u = d
		v = h
		w = i
		x = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	dN = base.B2i32(k == 2)
	if k == 2 {
		t = dN
		u = k
		v = h
		w = i
		x = j
		goto b
	}
	dO = base.B2i32(c == k)
	if c == k {
		t = dO
		u = k
		v = h
		w = i
		x = j
		goto b
	}
	bw = base.B2i32(k == 10)
	if k == 10 {
		t = bw
		u = k
		v = h
		w = i
		x = j
		goto b
	}
	bx = bw
	by = k
	goto N
P:
	dQ = base.B2i32(c == f)
	if c == f {
		bO = dQ
		bP = c
		bQ = f
		bR = h
		bS = i
		bT = j
		bU = g
		goto ag
	}
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = base.B2i32(bA&31 == 26)
	if bA&31 == 26 {
		t = dR
		u = f
		v = h
		w = i
		x = j
		goto b
	}
m:
	dS = *(*int32)(unsafe.Add(a, _consts[55]))
	ai = dS
	goto Q
R:
	dU = m.G1
	if dU == 2 {
		goto aZ
	}
	aj = f
	aK = ai
a0:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	bC = 0
a2:
	if base.B2i32(d1 == 0)|base.B2i32(bC == 0) != 0 {
		goto a3
	}
	bD = aj
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	el = m.G1
	if el == 1 {
		y = ai
		z = c
		A = f
		B = h
		C = i
		D = j
		E = g
		F = 3
		goto a
	}
	Q = bF
	goto S
aZ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aj = dZ
	aK = d0
	goto a0
a6:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aK
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	bF = 0
	goto n
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bC = d8
	goto a2
a3:
	m.StepsLeft = b - 1
	d9 = Fn10642(m, aj, aK, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a6
	}
	bD = d9
	goto a4
a5:
	bF = bD
	goto n
T:
	bG = base.B2i32(Q != 2)
	if Q != 2 {
		bz = bG
		f = Q
		goto O
	}
	bH = bG
	goto U
V:
	m.StepsLeft = b
	return c
X:
	ep = m.G1
	if ep == 2 {
		goto a7
	}
	aR = ak
a8:
	ew = m.G1
	if ew == 2 {
		goto a9
	}
	bI = 0
ba:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
	aS = aR
bc:
	eF = m.G1
	bK = 0
	if base.B2i32(eF == bK)|base.B2i32(bI == bK) != 0 {
		goto bd
	}
be:
	eH = m.G1
	if eH == 0 {
		goto bf
	}
bg:
	eS = m.G1
	if eS == 1 {
		y = ak
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = aQ
		F = 4
		goto a
	}
	goto Y
a7:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	aR = ev
	goto a8
bh:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bM = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bM
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aS
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bM
	goto bg
a9:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bI = eC
	goto ba
bb:
	bJ = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ+16))) = 8
	eE = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	aS = eE
	goto bc
bd:
	bL = 1
	m.StepsLeft = b - 1
	Fn12361(m, aS, bL)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bL {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eV = *(*int32)(unsafe.Add(a, _consts[61]))
	al = eV
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25287639, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		y = al
		z = aT
		A = aU
		B = aV
		C = aW
		D = aX
		E = aY
		F = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	e0 = *(*int32)(unsafe.Add(a, _consts[62]))
	aZ = e0
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, aZ, 25197607, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		y = aZ
		z = bP
		A = bQ
		B = bR
		C = bS
		D = bT
		E = bU
		F = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5330(m *base.Module, l0 int32) int32 {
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
	Fn9517(m, c)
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
	x = 27748896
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
	Fn5076(m, W, x)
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
	Fn5077(m, t, ap)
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
	bm = Fn11093(m)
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
	Fn5606(m, c, e)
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
	br = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn5036(m, ac, 25385222, ab)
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
	Fn5180(m, z)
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
	dm = *(*int32)(unsafe.Add(a, _consts[63]))
	aE = dm
	goto aX
aY:
	bw = 0
	m.StepsLeft = b - 1
	Fn5036(m, aE, 25167197, bw)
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
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(dE) <= uint32(I) {
		aL = af
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Fn5036(m, ad, 25385370, ah)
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
	bE = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bE
	dR = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	bF = Fn10805(m, dR)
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
	bJ = Fn11093(m)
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
	Fn5606(m, j, i)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[63]))
	al = d3
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25262021, d)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[63]))
	aW = d8
	aX = d + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, aW, 25385254, aX)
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
func Fn5482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dt = *(*int32)(unsafe.Add(a, _consts[66]))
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
	dw = Fn9946(m, 25246307, 7)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = a6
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
	dS = Fn10849(m, am, a8, a9, ba, bb, bU)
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
	ep = Fn7622(m, p, 5, 25250441, 3377)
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
	e1 = Fn4561(m, e)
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
	au = Fn4617(m)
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
	cg = Fn4623(m)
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
	e6 = Fn9494(m, e)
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
	e9 = Fn4568(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn4568(m, J)
	a = m.M
	b = m.StepsLeft
	av = fa
	aw = e9
	goto bq
br:
	m.StepsLeft = b - 1
	fc = Fn9519(m, e, aw, av)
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
	ff = Fn5398(m, q)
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
	fi = Fn9527(m, ax)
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
	fy = *(*int32)(unsafe.Add(a, _consts[66]))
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
	fB = Fn9946(m, 25246307, 7)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = bk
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
	fX = Fn10849(m, aA, bm, bn, bo, bp, cq)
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
	gv = Fn7622(m, r, 5, 25250441, 3377)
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
	g6 = Fn4561(m, f)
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
	aI = Fn4617(m)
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
	cK = Fn4623(m)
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
	hb = Fn9494(m, f)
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
	he = Fn4568(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn4568(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = hf
	aK = he
	goto ci
cj:
	m.StepsLeft = b - 1
	hh = Fn9519(m, f, aK, aJ)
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
	hk = Fn5398(m, s)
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
	hn = Fn9527(m, aL)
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
	hY = Fn7622(m, t, 5, 25250441, 3377)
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
	h3 = Fn9578(m, aP, af)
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
	cY = *(*int32)(unsafe.Add(a, _consts[62]))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h6 != 0 {
		bA = cY
		goto cO
	}
	aR = cY
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5036(m, aR, 25257808, 0)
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
	Fn5036(m, bA, 25220861, 0)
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
	iL = Fn7622(m, u, 5, 25250441, 3377)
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
	iQ = Fn9578(m, aX, aj)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[62]))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iT != 0 {
		bG = c7
		goto dg
	}
	aZ = c7
	goto da
db:
	m.StepsLeft = b - 1
	Fn5036(m, aZ, 25257808, 0)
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
	Fn5036(m, bG, 25220861, 0)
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
	jd = Fn10151(m, 2781, a3, -1, 0, 4)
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
	jh = *(*int32)(unsafe.Add(a, _consts[8]))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = jj
	bL = jh
	bM = ji
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5559(m, 25267151, bL, bM, a4)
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
func Fn5848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bo = 28502784
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ax = 0
	bq = *(*int32)(unsafe.Add(a, _consts[48]))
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
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	J = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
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
	da = *(*int32)(unsafe.Add(a, _consts[29]))
	bt = da + 616
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	if db != 0 {
		bu = bt
		goto ah
	}
	goto af
ag:
	dc = *(*int32)(unsafe.Add(a, _consts[29]))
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
	dx = Fn10800(m, V, aC, aD)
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
	Fn5210(m, aF)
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
	aJ = 25399347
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
	ed = Fn9511(m, 120)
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
	Fn9362(m, F, aP, aJ, Y)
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
	eO = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = eO
	aT = ab + 12
	aU = ab
	goto aN
aO:
	b1 = 1
	m.StepsLeft = b - 1
	eQ = Fn10953(m, aR, ac, b1, aT)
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
	ae = 25400865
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
	fk = *(*int32)(unsafe.Add(a, _consts[39]))
	aY = fk
	goto aX
aY:
	b8 = 0
	m.StepsLeft = b - 1
	fm = Fn9504(m, aY, ae, aX, b8)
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
	fS = *(*int32)(unsafe.Add(a, _consts[68]))
	ai = fS
	a3 = ah + 12
	a4 = ah
	goto a7
a8:
	cf = 1
	m.StepsLeft = b - 1
	fU = Fn10953(m, a1, ai, cf, a3)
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
	a7 = 25393304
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
	gA = Fn9511(m, 120)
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
	Fn9362(m, I, bd, a7, at)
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
	hb = *(*int32)(unsafe.Add(a, _consts[68]))
	bi = hb
	bj = av + 12
	bk = av
	goto bw
bx:
	cE = 1
	m.StepsLeft = b - 1
	hd = Fn10953(m, bg, bi, cE, bj)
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
func Fn6268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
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
	cv = Fn10156(m, G, 4310, H, ad)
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
	Fn9517(m, j)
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
	Fn10335(m, t, al, ba)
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
	dr = Fn7407(m, q)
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
	du = Fn10192(m, ab, l, N, k)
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
	dP = *(*int32)(unsafe.Add(a, _consts[27]))
	O = dP
	P = bk ^ B - bk
	goto a5
a6:
	aq = 1
	m.StepsLeft = b - 1
	dR = Fn4174(m, O, aq, aq)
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
	Fn5180(m, u)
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
	ea = *(*int32)(unsafe.Add(a, _consts[63]))
	S = ea
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25238149, 0)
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
	bw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bw
	ay = bw
	az = ax
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn10145(m, ay)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[63]))
	V = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5036(m, V, 27750368, 0)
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
	eO = *(*int32)(unsafe.Add(a, _consts[8]))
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
	e5 = Fn5162(m, X, aC)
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
	Fn5210(m, aE)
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
	bL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bL
	aK = bL
	aL = aJ
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10145(m, aK)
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
	fQ = *(*int32)(unsafe.Add(a, _consts[63]))
	aM = fQ
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, aM, 27750368, 0)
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
func Fn6299(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a6, a7, a8, a9, ba, w, bb, bc, bd, be, j, c, ap, aq, bf int32
	var bg, bh, bi, bj, bk, bl, e, bm, bn, Q, r, k, bo, R, s, bp int32
	var ar, S, bq, as, br, bs, t, at, au, d, x, bt, av, bu, bv, bw int32
	var T, bx, by, U, aw, y, V, bz, bA, bB, n, ax, bC, o, bD, bE int32
	var bF, bG, ay, W, bH, z, bI, X, bJ, bK, bL, bM, bN, A, bO, bP int32
	var bQ, bR, B, Y, az, aA, bS, bT, bU, bV, bW, bX, bY, aB, bZ, b0 int32
	var b1, Z, aa, b2, aC, b3, b4, aD, b5, b6, b7, b8, b9, ca, cb, C int32
	var cc, cd, ce, aE, cf, D, cg, ab, E, ch, F, ci, ac, cj, ck, cl int32
	var cm, cn, aF, co, cp, G, aG, cq, cr, cs, ct, cu, cv, cw, aH, cx int32
	var aI, l, aJ, cy, cz, cA, aK, cB, cC, ad, cD, aL, cE, cF, cG, cH int32
	var cI, cJ, cK, aM, cL, cM, cN, aN, cO, aO, cP, cQ, aP, p, aQ, cR int32
	var aR, cS, cT, aS, cU, H, I, cV, cW, cX, aT, cY, aU, ae, af, ag int32
	var cZ, q, u, v, c0, c1, c2, aV, ah, ai, c3, c4, J, c5, c6, c7 int32
	var aj, K, L, c8, ak, c9, da, db, dc, dd, aW, de, df, aX, aY, dg int32
	var dh, di, dj, dk, dl, dm, aZ, dn, do, al, a0, am, an, dp, a1, dq int32
	var dr, ds, dt, du, dv, dw, dx, a2, dy, dz, dA, dB, dC, dD, N, dE int32
	var dF, dG, a3, a4, a5, dH, dI, ao, dJ, dK, dL, f, g, h, i, dM int32
	var dN, dO, dP, dQ, dR, O, dS, dT, dU int32
	P = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	j = l0
	c = l1
	ap = P
	aq = P
k:
	bf = m.G1
	if bf == 2 {
		goto l
	}
	e = P
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	r = ap
	k = aq
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	s = r
q:
	bp = m.G1
	if s != 0 {
		goto r
	}
	ar = 1
s:
	S = 0
	bq = m.G1
	if base.B2i32(bq == S)|base.B2i32(e == S) != 0 {
		goto t
	}
	as = S
u:
	if as != 0 {
		goto v
	}
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	d = j
	x = s
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	T = x
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	V = T
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	n = c
G:
	ax = 1
	bC = m.G1
	if bC != 0 {
		goto H
	}
	o = base.B2i32(n&ax == 0)
I:
	bD = m.G1
	if o|bD == 0 {
		W = n >> (uint(ax) % 32)
		goto J
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	ay = n
L:
	W = ay
J:
	bH = m.G1
	if bH == 0 {
		goto M
	}
	z = W
N:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	D = z
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	ab = D
	E = o
c:
	ch = m.G1
	if ch != 0 {
		goto R
	}
	F = k + 4
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aO = F
U:
	cP = m.G1
	if cP == 0 {
		goto V
	}
	aP = aO
W:
	p = aP
	aQ = E
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	H = p
	I = aQ
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	aU = d
ad:
	ae = aU
	af = H
	ag = I
d:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	q = ae
	u = af
	v = ag
b:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	c2 = m.G1
	if c2 == 0 {
		goto ah
	}
	aV = q
	ah = u
	ai = v
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	J = aV
ak:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
	aj = J
	K = ah
	L = ai
ao:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	dC = m.G1
	if dC == 0 {
		goto ar
	}
	N = aj
as:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	dG = m.G1
	if dG == 0 {
		goto av
	}
	a3 = N
	a4 = K
	a5 = L
aw:
	dH = m.G1
	if dH == 0 {
		goto ax
	}
	ao = a3
ay:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 11) != 0 {
		goto az
	}
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = bb
	c = be
	ap = bc
	aq = bd
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = i
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	m.StepsLeft = b
	return 0
l:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	e = bl
	goto m
n:
	bn = m.G0
	Q = bn - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	r = base.B2i32(j == 0)
	k = Q
	goto o
p:
	if r != 0 {
		q = j
		u = c
		v = r
		goto b
	}
	if j&3 != 0 {
		q = j
		u = c
		v = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R&2048 != 0 {
		q = j
		u = c
		v = R
		goto b
	}
	s = base.B2i32(R&16415 != 16389)
	goto q
r:
	ar = bp
	goto s
t:
	as = ar
	goto u
v:
	m.StepsLeft = b - 1
	Fn9517(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		f = j
		g = c
		h = s
		i = 0
		goto a
	}
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if t == 0 {
		aV = t
		ah = c
		ai = s
		goto ai
	}
	at = *(*int32)(unsafe.Add(a, uint32(t+8)))
	au = base.B2i32(at < 0)
	if at < 0 {
		aj = t
		K = c
		L = au
		goto ao
	}
	d = t
	x = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn6261(m, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bu = m.G1
	if bu == av {
		f = d
		g = c
		h = x
		i = av
		goto a
	}
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bw != 0 {
		a3 = d
		a4 = c
		a5 = x
		goto aw
	}
	T = base.B2i32(c == 0)
	goto C
D:
	if T != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = by & 31
aC:
	y = aw - 10
	switch y {
	case 0, 11:
	default:
		ab = c
		E = y
		goto c
	case 7:
		ae = d
		af = c
		ag = y
		goto d
	}
	V = y
	goto E
e:
	U = base.I32_rotl(c, int32(31))
	switch U {
	case 0, 3, 5:
		ab = c
		E = U
		goto c
	case 1:
		ae = d
		af = c
		ag = U
		goto d
	default:
	}
	aw = c&1 | 20
	goto aC
F:
	m.StepsLeft = b - 1
	bA = Fn7423(m, c, 513)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = d
		g = c
		h = V
		i = 2
		goto a
	}
	n = bA
	goto G
H:
	o = V
	goto I
K:
	m.StepsLeft = b - 1
	bF = Fn7407(m, n)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = n
		h = o
		i = 3
		goto a
	}
	ay = bF
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(W)
	z = k + 3
	goto N
O:
	X = 0
	bJ = m.G1
	if bJ == 2 {
		goto aD
	}
	B = z
	Y = 1
	az = X
	aA = X
aE:
	bS = m.G1
	if bS == 2 {
		goto aF
	}
	aB = X
aG:
	bZ = m.G1
	if bZ == 0 {
		goto aH
	}
	Z = az
	aa = aA
aI:
	b2 = m.G1
	aC = 0
	if base.B2i32(b2 == aC)|base.B2i32(aB == aC) != 0 {
		goto aJ
	}
	aD = B
aK:
	b5 = m.G1
	if b5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		f = d
		g = z
		h = o
		i = 4
		goto a
	}
	D = aE
	goto P
aD:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bO
	Y = bP
	az = bR
	aA = bQ
	goto aE
aM:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aE = 0
	goto f
aF:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto aG
aH:
	b0 = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	b1 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	Z = b0
	aa = b1
	goto aI
aJ:
	m.StepsLeft = b - 1
	b3 = Fn9473(m, Z, B, Y, aa)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aM
	}
	aD = b3
	goto aK
aL:
	aE = aD
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	p = D
	aQ = o
	goto X
R:
	F = ab
	goto S
T:
	ac = 0
	cj = m.G1
	if cj == 2 {
		goto aN
	}
	G = F
	aG = ac
aO:
	cq = m.G1
	if cq == 2 {
		goto aP
	}
	aH = ac
aQ:
	cx = m.G1
	if cx == 0 {
		goto aR
	}
	l = aG
	aJ = ac
aS:
	cy = m.G1
	if cy == 0 {
		goto aT
	}
aU:
	cA = m.G1
	aK = 0
	if base.B2i32(cA == aK)|base.B2i32(aH == aK) != 0 {
		goto aV
	}
	ad = l
aW:
	cD = m.G1
	if cD == 0 {
		goto aX
	}
aY:
	aL = ad
aZ:
	cE = m.G1
	if cE == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		f = d
		g = F
		h = E
		i = 5
		goto a
	}
	aO = aN
	goto U
aN:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	G = co
	aG = cp
	goto aO
a1:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = G
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = l
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aN = 0
	goto g
aP:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aH = cw
	goto aQ
aR:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	l = aI
	aJ = base.B2i32(aI == 0)
	goto aS
aT:
	if aJ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if cz&31 == 5 {
		aL = l
		goto aZ
	}
h:
	goto aU
aV:
	m.StepsLeft = b - 1
	cB = Fn7622(m, l, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto a1
	}
	ad = cB
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	goto aY
a0:
	aN = aL
	goto g
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = cQ
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	aR = p + 16
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cS&32 != 0 {
		goto a2
	}
	aS = aR
a3:
	cU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	H = cU
	I = aS
	goto Z
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cT
	goto a3
aa:
	m.StepsLeft = b - 1
	Fn6300(m, I, H, d)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		f = d
		g = H
		h = I
		i = 6
		goto a
	}
	goto ab
ac:
	aT = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cY
	goto ad
ae:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
af:
	m.StepsLeft = b - 1
	Fn5180(m, q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = q
		g = u
		h = v
		i = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c4 = *(*int32)(unsafe.Add(a, _consts[63]))
	J = c4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = J
		g = ah
		h = ai
		i = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ak = 0
	c9 = m.G1
	if c9 == 2 {
		goto a4
	}
	aX = ak
	aY = ak
a5:
	dg = m.G1
	if dg == 2 {
		goto a6
	}
	aZ = ak
a7:
	dn = m.G1
	if dn == 0 {
		goto a8
	}
	am = aX
	an = aY
a9:
	dp = m.G1
	a1 = 0
	if base.B2i32(dp == a1)|base.B2i32(aZ == a1) != 0 {
		goto ba
	}
bb:
	dr = m.G1
	if dr == 0 {
		goto bc
	}
i:
	dB = m.G1
	if dB == 1 {
		f = aj
		g = K
		h = L
		i = 9
		goto a
	}
	goto aq
a4:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aW)))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = df
	aY = de
	goto a5
bd:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = an
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = am
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto i
a6:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aZ = dm
	goto a7
a8:
	do = m.G0
	al = do - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a0 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a0
	am = a0
	an = al
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10145(m, am)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto bd
	}
	goto bb
bc:
	m.G0 = an + 16
	goto i
ar:
	dD = *(*int32)(unsafe.Add(a, _consts[63]))
	N = dD
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, N, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = N
		g = K
		h = L
		i = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dI = *(*int32)(unsafe.Add(a, _consts[63]))
	ao = dI
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25313394, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = ao
		g = a4
		h = a5
		i = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bZ, b0, b1, b2, b3, e, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var f, c, w, ah, aU, aV, aW, aX, O, cd, ce, cf, cg, ch, ci, cj int32
	var g, ck, cl, aY, ai, aj, h, cm, ak, aZ, cn, a0, al, a1, co, cp int32
	var F, a2, a3, am, an, ao, P, cq, a4, ap, cr, cs, ct, cu, cv, a5 int32
	var cw, cx, B, a6, cy, cz, cA, cB, cC, cD, cE, aq, cF, a7, Q, a8 int32
	var cG, R, cH, a9, cI, cJ, ar, cK, G, ba, cL, cM, as, cN, cO, bb int32
	var cP, bc, cQ, bd, be, bf, cR, cS, cT, cU, cV, cW, bg, cX, cY, cZ int32
	var at, c0, bh, i, l, S, T, c1, c2, bi, U, au, av, aw, ax, c3 int32
	var bj, bk, c4, c5, c6, c7, c8, ay, c9, da, db, V, az, aA, dc, dd int32
	var de, df, dg, dh, di, aB, dj, bl, dk, dl, aC, dm, bm, dn, do, bn int32
	var bo, dp, dq, dr, ds, dt, du, aD, dv, dw, dx, bp, dy, dz, bq, H int32
	var br, j, x, dA, aE, W, y, dB, aF, aG, aH, X, dC, bs, dD, dE int32
	var dF, dG, dH, dI, dJ, n, dK, dL, dM, dN, dO, dP, dQ, bt, dR, bu int32
	var dS, dT, dU, bv, dV, dW, bw, bx, dX, dY, dZ, d0, d1, d2, by, d3 int32
	var d4, d5, d6, d7, bz, d8, I, d9, bA, ea, bB, bC, eb, Y, aI, bD int32
	var aJ, Z, aK, aL, ec, aM, ed, ee, ef, eg, eh, bE, ei, ej, aa, bF int32
	var ek, el, em, en, eo, ep, eq, bG, er, bH, C, bI, es, et, eu, bJ int32
	var ev, ew, bK, ex, ey, ez, eA, eB, eC, eD, eE, bL, eF, eG, eH, eI int32
	var eJ, eK, bM, d, z, aN, o, eL, bN, aO, eM, eN, eO, aP, eP, J int32
	var ab, ac, ad, eQ, bO, ae, D, K, E, eR, af, L, eS, eT, N, eU int32
	var bP, eV, bQ, eW, eX, aQ, eY, bR, eZ, ag, e0, e1, e2, bS, e3, bT int32
	var bU, bV, bW, bX, aR, e4, aS, e5, e6, aT, bY, e7, e8, e9, p, q int32
	var r, s, t, u, v, fa, fb, fc, fd, fe, ff, k, fg, fh, fi int32
	A = 0
	bZ = m.G1
	if bZ == 2 {
		goto n
	}
	f = l0
	c = l1
	w = l2
	ah = l3
	aU = A
	aV = A
	aW = A
	aX = A
	O = A
o:
	cd = m.G1
	if cd == 2 {
		goto p
	}
	g = A
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	ai = aU
	aj = aV
	h = aW
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	am = ai
	an = aj
	ao = aX
	P = O
u:
	cq = m.G1
	a4 = 0
	if base.B2i32(cq == a4)|base.B2i32(g == a4) != 0 {
		goto v
	}
	bh = ao
w:
	i = am
	l = an
	S = bh
	T = P
e:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	bi = f
y:
	U = bi
	au = i
	av = l
	aw = S
	ax = T
z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	bq = U
	H = au
	br = av
	j = aw
	x = ax
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	W = bq
	y = br
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	aH = W
	X = H
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	I = aH
J:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
	bB = I
	bC = X
L:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	aJ = bB
	Z = c
	aK = bC
	aL = y
N:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	bM = aL
R:
	d = aJ
	z = Z
	aN = aK
	o = bM
f:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	aO = aN
T:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	aP = aO
V:
	eP = m.G1
	if eP == 0 {
		ae = d
		D = z
		K = aP
		E = o
		goto b
	}
	J = d
	ab = z
	ac = aP
	ad = o
c:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	bO = ac
X:
	ae = J
	D = ab
	K = bO
	E = ad
b:
	eR = m.G1
	if eR == 0 {
		goto Y
	}
	af = ae
	L = K
Z:
	eS = m.G1
	if eS == 0 {
		goto aa
	}
	N = af
ab:
	eU = m.G1
	if N != 0 {
		goto ac
	}
	bP = 1
ad:
	if bP != 0 {
		goto ae
	}
	bR = N
af:
	eZ = m.G1
	if eZ != 0 {
		goto ag
	}
	ag = h + 12
ah:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	bS = ag
aj:
	e3 = m.G1
	if e3 == 0 {
		goto ak
	}
	bV = bS
	bW = L
al:
	bX = bV
	aR = bW
am:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
	aT = bX
	bY = E
ao:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	e9 = m.G1
	if e9 == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
n:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = b4
	c = cc
	w = b5
	ah = b6
	aU = b7
	aV = b8
	aW = b9
	aX = ca
	O = cb
	goto o
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = v
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 36
	m.StepsLeft = b
	return
p:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	g = cj
	goto q
r:
	cl = m.G0
	aY = cl - 16
	m.G0 = aY
	ai = base.B2i32(f <= 0)
	aj = 1
	h = aY
	goto s
t:
	if ai == 0 {
		goto at
	}
	F = 0
	a2 = 2
	if F <= f {
		i = F
		l = F
		S = a2
		T = O
		goto e
	}
	U = f
	au = F
	av = F
	aw = a2
	ax = O
	goto z
au:
	a3 = f - 1
	am = a3
	an = base.B2i32(a3 != 0)
	ao = ak
	P = aZ
	goto u
at:
	ak = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(f<<(uint(ak)%32)+c-4)))
	cn = m.G0
	a0 = 16
	al = cn - a0
	m.G0 = al
	m.StepsLeft = b - 1
	a1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a1
	co = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	m.StepsLeft = b - 1
	cp = Fn10780(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + a0
	if cp != 0 {
		goto au
	}
	i = f
	l = aj
	S = ak
	T = aZ
	goto e
v:
	ap = 0
	cr = m.G1
	if cr == 2 {
		goto av
	}
	B = P
	a6 = ap
aw:
	cy = m.G1
	if cy == 2 {
		goto ax
	}
	aq = ap
ay:
	cF = m.G1
	if cF == 0 {
		goto az
	}
	Q = a6
	a8 = ap
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
	R = Q
aC:
	cH = m.G1
	a9 = 0
	if base.B2i32(cH == a9)|base.B2i32(aq == a9) != 0 {
		goto aD
	}
	ar = B
aE:
	cK = m.G1
	if cK == 0 {
		goto aF
	}
	G = ar
	ba = R
aG:
	cL = m.G1
	if cL == 0 {
		goto aH
	}
	as = ba
aI:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(aq == 1) != 0 {
		goto aJ
	}
	bc = G
aK:
	cQ = m.G1
	if cQ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		p = f
		q = c
		r = am
		s = an
		t = ao
		u = P
		v = 0
		goto a
	}
	bh = at
	goto w
av:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	B = cw
	a6 = cx
	goto aw
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = bf
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bd
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	at = 0
	goto d
ax:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aq = cE
	goto ay
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = a7
	a8 = a7 & 32768
	goto aA
aB:
	if a8 != 0 {
		G = B
		ba = Q
		goto aG
	}
	R = int32(uint32(Q)>>16) & 15
	goto aC
aD:
	m.StepsLeft = b - 1
	cI = Fn5956(m, B, R)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		bd = B
		be = R
		bf = 0
		goto g
	}
	ar = cI
	goto aE
aF:
	at = ar
	goto d
aH:
	cM = *(*int32)(unsafe.Add(a, uint32(G+28)))
	as = cM
	goto aI
aJ:
	m.StepsLeft = b - 1
	cO = Fn5956(m, G, as)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cP = m.G1
	if cP == bb {
		bd = G
		be = as
		bf = bb
		goto g
	}
	bc = cO
	goto aK
aL:
	at = bc
	goto d
x:
	c2 = base.B2i32(i == l+base.B2i32(uint32(l) < uint32(i)))
	if i == l+base.B2i32(uint32(l) < uint32(i)) {
		bq = c2
		H = i
		br = l
		j = S
		x = T
		goto D
	}
	bi = i
	goto y
A:
	bj = 0
	bk = 2
	c4 = m.G1
	if c4 == bk {
		goto aM
	}
	V = U
	az = bj
	aA = bk
aN:
	dc = m.G1
	if dc == 2 {
		goto aO
	}
	aB = bj
aP:
	dj = m.G1
	bl = 0
	if base.B2i32(dj == bl)|base.B2i32(aB == bl) != 0 {
		goto aQ
	}
	aC = V
aR:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aB == 1) != 0 {
		goto aS
	}
aT:
	do = m.G1
	if do == 0 {
		goto aU
	}
aV:
	bp = 1
	dy = m.G1
	if dy == bp {
		p = U
		q = c
		r = au
		s = av
		t = aw
		u = ax
		v = bp
		goto a
	}
	goto B
aM:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	da = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	V = c9
	az = da
	aA = db
	goto aN
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bo
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	goto aV
aO:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aB = di
	goto aP
aQ:
	m.StepsLeft = b - 1
	dk = Fn10800(m, V, az, aA)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		bn = V
		bo = 0
		goto h
	}
	aC = dk
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5210(m, aC)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dn = m.G1
	if dn == bm {
		bn = aC
		bo = bm
		goto h
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aE = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE
	W = aE
	y = aE
	goto F
G:
	switch H {
	case 0:
		J = W
		ab = c
		ac = H
		ad = y
		goto c
	case 1:
	default:
		bB = W
		bC = H
		goto L
	}
	aF = 2
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG == aF {
		J = aF
		ab = c
		ac = aG
		ad = y
		goto c
	}
	aH = aF
	X = aG
	goto H
I:
	bs = 0
	dD = m.G1
	if dD == 2 {
		goto aW
	}
	n = X
aX:
	dK = m.G1
	if dK == 2 {
		goto aY
	}
	bt = bs
aZ:
	dR = m.G1
	if dR != 0 {
		goto a0
	}
	bu = base.B2i32(n == 0)
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
a3:
	dU = m.G1
	bv = 0
	if base.B2i32(dU == bv)|base.B2i32(bt == bv) != 0 {
		goto a4
	}
	bw = n
a5:
	bx = bw
a6:
	dX = m.G1
	if dX == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		p = aH
		q = c
		r = X
		s = y
		t = j
		u = x
		v = 2
		goto a
	}
	I = bz
	goto J
aW:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	n = dJ
	goto aX
a8:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + by
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = n
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + by
	bz = 0
	goto i
aY:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bt = dQ
	goto aZ
a0:
	bu = bs
	goto a1
a2:
	if bu != 0 {
		goto j
	}
	if n&3 != 0 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if dT&31 == 5 {
		bx = n
		goto a6
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	dV = Fn7625(m, n, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a8
	}
	bw = dV
	goto a5
a7:
	bz = bx
	goto i
K:
	bA = base.B2i32(I != 2)
	if I != 2 {
		J = I
		ab = c
		ac = bA
		ad = y
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	d = ea
	z = c
	aN = bA
	o = y
	goto f
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	aI = 2
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Y == aI {
		d = bD
		z = c
		aN = Y
		o = aI
		goto f
	}
	aJ = bD
	Z = h + 8
	aK = Y
	aL = aI
	goto N
O:
	aM = 0
	ed = m.G1
	if ed == 2 {
		goto a9
	}
	aa = Z
	bF = aM
ba:
	ek = m.G1
	if ek == 2 {
		goto bb
	}
	bG = aM
bc:
	er = m.G1
	if er == 0 {
		goto bd
	}
	C = bF
	bI = aM
be:
	es = m.G1
	if es == 0 {
		goto bf
	}
bg:
	eu = m.G1
	bJ = 0
	if base.B2i32(eu == bJ)|base.B2i32(bG == bJ) != 0 {
		goto bh
	}
	bK = C
bi:
	ex = m.G1
	if ex == 0 {
		goto bj
	}
k:
	ey = m.G1
	if ey == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		p = aJ
		q = Z
		r = aK
		s = aL
		t = j
		u = x
		v = 3
		goto a
	}
	goto P
a9:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bE)))
	ej = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aa = ei
	bF = ej
	goto ba
bk:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aa
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = C
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	goto l
bb:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bG = eq
	goto bc
bd:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = bH
	bI = base.B2i32(bH == 0)
	goto be
bf:
	if bI != 0 {
		goto m
	}
	if C&3 != 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(C)))
	if et&31 == 5 {
		goto k
	}
m:
	goto bg
bh:
	m.StepsLeft = b - 1
	ev = Fn7622(m, C, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bk
	}
	bK = ev
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK
	goto k
Q:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = eK
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = o
	bN = -1
	if d == 2 {
		ae = d
		D = z
		K = bN
		E = o
		goto b
	}
	if d&1 == 0 {
		aO = bN
		goto T
	}
	ae = d
	D = z
	K = d >> 1
	E = o
	goto b
U:
	m.StepsLeft = b - 1
	eN = Fn7407(m, d)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		p = d
		q = z
		r = aO
		s = o
		t = j
		u = x
		v = 4
		goto a
	}
	aP = eN
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = J
	bO = -1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = K
	af = base.B2i32(j == 2)
	L = 0
	goto Z
aa:
	if af != 0 {
		bX = af
		aR = L
		goto am
	}
	eT = *(*int32)(unsafe.Add(a, _consts[70]))
	N = eT
	goto ab
ac:
	bP = eU
	goto ad
ae:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 5) != 0 {
		goto bl
	}
	aQ = N
bm:
	eY = m.G1
	if eY == 0 {
		goto bn
	}
bo:
	bR = aQ
	goto af
bl:
	bQ = 5
	m.StepsLeft = b - 1
	eW = Fn9946(m, 25222608, bQ)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		p = N
		q = D
		r = L
		s = E
		t = j
		u = x
		v = bQ
		goto a
	}
	aQ = eW
	goto bm
bn:
	*(*int32)(unsafe.Add(a, _consts[70])) = aQ
	goto bo
ag:
	ag = bR
	goto ah
ai:
	m.StepsLeft = b - 1
	e1 = Fn4452(m, j, 28502928, 0, -2, ag)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		p = ag
		q = D
		r = L
		s = E
		t = j
		u = x
		v = 6
		goto a
	}
	bS = e1
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = base.B2i32(bT != 10)
	bV = bU
	bW = bU & base.B2i32(bT&-3 != 0)
	goto al
an:
	aS = w + 12
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	e6 = aR | e5&254
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e6)
	aT = w + 4
	bY = aS
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6510(m, aT, ah)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		p = aT
		q = D
		r = aR
		s = bY
		t = j
		u = x
		v = 7
		goto a
	}
	goto aq
ar:
	m.G0 = h + 16
	goto as
}
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, x, D, at int32
	var bn, bo, bp, cL, cM, cN, cO, cP, cQ, cR, e, cS, cT, bq, br, W int32
	var r, E, cU, cV, F, cW, bs, au, cX, cY, cZ, c0, c1, av, c2, c3 int32
	var c4, p, bt, aw, c5, c6, c7, c8, c9, da, db, ax, dc, dd, bu, bv int32
	var de, ay, az, df, bw, aA, dg, dh, s, di, aB, dj, dk, dl, dm, bx int32
	var dn, by, bz, do, bA, bB, bC, dp, dq, dr, ds, dt, du, aC, dv, dw int32
	var dx, aD, dy, G, dz, aE, l, X, dA, bD, bE, bF, aF, aG, aH, aI int32
	var dB, aJ, dC, dD, dE, dF, dG, y, dH, dI, dJ, dK, dL, dM, Y, Z int32
	var aK, aa, aL, bG, dN, H, dO, dP, dQ, dR, dS, dT, dU, aM, dV, bH int32
	var aN, dW, dX, n, dY, dZ, bI, I, d0, aO, aP, bJ, d1, aQ, bK, d2 int32
	var bL, d3, d4, bM, bN, bO, bP, d5, d6, d7, d8, d9, ea, z, eb, ec int32
	var ed, bQ, bR, ee, bS, bT, c, ef, f, eg, eh, J, ei, bU, ej, ek int32
	var aR, el, bV, d, em, en, eo, bW, aS, ab, ep, bX, eq, er, es, K int32
	var bY, bZ, t, ac, et, b0, eu, ev, ew, ex, ey, ez, eA, o, eB, eC int32
	var eD, eE, eF, eG, eH, A, eI, aT, eJ, eK, eL, eM, eN, b1, b2, aU int32
	var eO, b3, b4, eP, eQ, eR, eS, ad, eT, b5, eU, eV, aV, eW, eX, eY int32
	var eZ, ae, e0, e1, e2, b6, e3, e4, aW, e5, e6, e7, L, N, e8, e9 int32
	var fa, fb, fc, b7, fd, fe, ff, fg, fh, fi, fj, fk, fl, q, fm, b8 int32
	var b9, aX, fn, aY, fo, fp, fq, fr, fs, aZ, ft, fu, fv, O, ca, cb int32
	var fw, fx, fy, fz, fA, fB, fC, cc, fD, cd, fE, af, ag, fF, ce, a0 int32
	var fG, fH, u, fI, a1, cf, fJ, cg, ch, fK, fL, fM, fN, fO, fP, a2 int32
	var fQ, fR, fS, ci, fT, cj, P, ah, ai, fU, ck, a3, a4, a5, fV, fW int32
	var aj, fX, fY, fZ, Q, R, B, S, f0, f1, f2, cl, a6, a7, a8, f3 int32
	var f4, ak, f5, f6, f7, a9, al, am, an, f8, ba, f9, ga, gb, gc, gd int32
	var cm, ge, gf, cn, co, gg, gh, gi, gj, gk, gl, gm, cp, gn, gp, bb int32
	var cq, bc, bd, gq, cr, gr, gs, gt, gu, gv, gw, gx, gy, cs, gz, gA int32
	var gB, gC, gD, gE, ao, gF, gG, gH, be, ct, cu, cv, gI, bf, gJ, gK int32
	var gL, gM, gN, bg, gO, gP, gQ, v, cw, cx, gR, gS, gT, gU, gV, gW int32
	var gX, ap, gY, gZ, g0, g1, aq, T, g2, cy, g3, g4, U, g5, ar, g6 int32
	var g7, g8, as, g9, ha, cz, hb, bh, hc, hd, he, bi, bj, bk, bl, hf int32
	var hg, hh, hi, hj, hk, bm, hl, hm, hn, ho, hp, g, h, i, j, k int32
	var hq, hr, hs, ht, hu, hv, C, hw, hx, hy int32
	_ = ha
	V = 0
	cA = m.G1
	if cA == 2 {
		goto s
	}
	x = l0
	D = l1
	at = l2
	bn = V
	bo = V
	bp = V
t:
	cL = m.G1
	if cL == 2 {
		goto u
	}
	e = V
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	W = bn
	r = bo
	E = bp
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	F = W
z:
	cW = m.G1
	bs = 0
	if base.B2i32(cW == bs)|base.B2i32(e == bs) != 0 {
		goto A
	}
	G = D
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	l = x
	X = F
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	aH = X
	aI = r
F:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	bS = aH
H:
	bT = aI
	c = bS
I:
	ef = m.G1
	if ef != 0 {
		goto J
	}
	f = base.B2i32(c != 2)
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	J = G
M:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	aR = l
O:
	el = m.G1
	if el == 0 {
		P = aR
		ah = J
		ai = c
		goto c
	}
	bV = aR
	d = J
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	ab = bV
R:
	ep = m.G1
	if ab != 0 {
		goto S
	}
	bX = 1
T:
	if bX != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	t = ab
	ac = c
X:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	q = ac
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	aX = t
ad:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	cj = aX
af:
	P = cj
	ah = d
	ai = q
c:
	fU = m.G1
	if fU == 0 {
		goto ag
	}
	ck = P
	a3 = ah
	a4 = ai
	a5 = f
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	aj = ck
aj:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	fZ = m.G1
	if fZ == 0 {
		goto am
	}
	Q = aj
	R = a3
	B = a4
	S = a5
d:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	cl = Q
	a6 = R
	a7 = B
	a8 = S
aq:
	f3 = m.G1
	if f3 == 0 {
		goto ar
	}
	ak = cl
as:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	f7 = m.G1
	if f7 == 0 {
		goto av
	}
	a9 = ak
	al = a6
	am = a7
	an = a8
aw:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	ao = a9
aA:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	gH = m.G1
	if gH == 0 {
		goto aD
	}
	be = ao
	ct = al
	cu = am
	cv = an
aE:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 12) != 0 {
		goto aF
	}
aG:
	hp = m.G1
	if hp == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = cF
	D = cK
	at = cG
	bn = cH
	bo = cI
	bp = cJ
	goto t
a:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = k
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = E
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 24
	m.StepsLeft = b
	return 0
u:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e = cR
	goto v
w:
	cT = m.G0
	bq = cT - 16
	m.G0 = bq
	br = *(*int32)(unsafe.Add(a, uint32(x+12)))
	W = br
	r = base.B2i32(br == 0)
	E = bq
	goto x
y:
	if r != 0 {
		ck = x
		a3 = D
		a4 = W
		a5 = r
		goto ah
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W - -64)))
	F = cV
	goto z
A:
	au = 0
	cX = m.G1
	if cX == 2 {
		goto aI
	}
	p = D
	bt = au
	aw = au
aJ:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	ax = au
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	az = bt
aN:
	df = m.G1
	bw = 0
	if base.B2i32(df == bw)|base.B2i32(ax == bw) != 0 {
		goto aO
	}
	s = az
aP:
	di = m.G1
	if di != 0 {
		goto aQ
	}
	aB = base.B2i32(s == 0)
aR:
	dj = m.G1
	if dj == 0 {
		goto aS
	}
aT:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ax == 1) != 0 {
		goto aU
	}
	by = s
aV:
	bz = by
aW:
	do = m.G1
	if do == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		g = x
		h = D
		i = F
		j = r
		k = 0
		goto a
	}
	G = aD
	goto B
aI:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p = c2
	bt = c4
	aw = c3
	goto aJ
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bC
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bB
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	aD = 0
	goto e
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ax = db
	goto aL
aM:
	dd = base.B2i32(p == 0)
	if p == 0 {
		ay = dd
		goto f
	}
	bu = p & 3
	if bu != 0 {
		ay = bu
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	de = base.B2i32(bv&31 != 5)
	if bv&31 != 5 {
		ay = de
		goto f
	}
	aD = p
	goto e
f:
	az = ay
	goto aN
aO:
	aA = 0
	m.StepsLeft = b - 1
	dg = Fn10834(m, p, 3473, aA, aA)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bA = az
		bB = aw
		bC = aA
		goto h
	}
	s = dg
	goto aP
aQ:
	aB = aw
	goto aR
aS:
	if aB != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if dk&31 == 5 {
		bz = s
		goto aW
	}
i:
	goto aT
aU:
	m.StepsLeft = b - 1
	dm = Fn7595(m, p)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dn = m.G1
	if dn == bx {
		bA = s
		bB = aB
		bC = bx
		goto h
	}
	by = dm
	goto aV
aX:
	aD = bz
	goto e
C:
	if F != 0 {
		goto aY
	}
	aE = x
aZ:
	l = aE
	X = base.B2i32(aE == 0)
	goto D
aY:
	aE = F
	goto aZ
E:
	if X != 0 {
		aF = X
		aG = r
		goto j
	}
	bD = l & 3
	if bD != 0 {
		aF = bD
		aG = r
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = base.B2i32(bE&31 == 11)
	if bE&31 == 11 {
		bT = bF
		c = l
		goto I
	}
	aF = l
	aG = bF
j:
	aH = aF
	aI = aG
	goto F
G:
	aJ = 0
	dC = m.G1
	if dC == 2 {
		goto a0
	}
	Y = l
	Z = 11
	aK = 25313436
	aa = 3441
	aL = aJ
	bG = aJ
a1:
	dN = m.G1
	if dN != 0 {
		goto a2
	}
	H = 2
a3:
	dO = m.G1
	if dO == 2 {
		goto a4
	}
	aM = aJ
a5:
	dV = m.G1
	bH = 0
	if base.B2i32(dV == bH)|base.B2i32(aM == bH) != 0 {
		goto a6
	}
	n = aL
a7:
	dY = m.G1
	if dY == 0 {
		goto a8
	}
	aQ = Z
	bK = H
a9:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aM == 1) != 0 {
		goto ba
	}
bb:
	d4 = m.G1
	if d4 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bR = 1
	ee = m.G1
	if ee == bR {
		g = l
		h = G
		i = aH
		j = aI
		k = bR
		goto a
	}
	bS = bQ
	goto H
l:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bP
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bN
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	bQ = 0
	goto k
a0:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 24
	dG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	dI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	Y = dH
	Z = dI
	aK = dJ
	aa = dK
	aL = dL
	bG = dM
	goto a1
a2:
	H = bG
	goto a3
a4:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aM = dU
	goto a5
a6:
	aN = 0
	m.StepsLeft = b - 1
	dW = Fn11014(m, Y, aa, aN, aN)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bM = Z
		bN = H
		bO = aL
		bP = aN
		goto l
	}
	n = dW
	goto a7
a8:
	switch n - 2 {
	case 0, 8:
		bJ = H
		goto bd
	default:
	}
	if n == 0 {
		goto m
	}
	if n&3 != 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = H
	aP = dZ & 31
n:
	if aP != Z {
		goto be
	}
	bJ = n
bd:
	bQ = bJ
	goto k
be:
	m.StepsLeft = b - 1
	d1 = Fn9956(m, aa)
	a = m.M
	b = m.StepsLeft
	aQ = d1
	bK = aO
	goto a9
m:
	bI = 1
	I = base.I32_rotl(n, int32(31))
	if base.B2i32(uint32(I) <= 5)&(int32(base.Ui32(int32(43))>>(uint(I)%32))&bI) == 0 {
		aO = I
		aP = n&bI | 20
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[41])))
	aO = I
	aP = d0
	goto n
ba:
	m.StepsLeft = b - 1
	Fn5102(m, Y, aK, aQ, n)
	a = m.M
	b = m.StepsLeft
	bL = 1
	d3 = m.G1
	if d3 == bL {
		bM = aQ
		bN = bK
		bO = n
		bP = bL
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f = bT
	goto K
L:
	if f != 0 {
		bV = l
		d = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	eh = *(*int32)(unsafe.Add(a, _consts[68]))
	J = eh
	goto M
N:
	bU = 1
	m.StepsLeft = b - 1
	ej = Fn10834(m, l, J, bU, E)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == bU {
		g = l
		h = J
		i = c
		j = f
		k = 2
		goto a
	}
	aR = ej
	goto O
Q:
	en = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if en == 0 {
		goto bf
	}
	eo = base.B2i32(c == 0)
	if c == 0 {
		Q = eo
		R = d
		B = c
		S = f
		goto d
	}
	bW = c & 3
	if bW != 0 {
		Q = bW
		R = d
		B = c
		S = f
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&2048 != 0 {
		Q = aS
		R = d
		B = c
		S = f
		goto d
	}
	ab = base.B2i32(aS&16415 != 16389)
	goto R
bf:
	P = 1
	ah = d
	ai = c
	goto c
S:
	bX = ep
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto bg
	}
bh:
	goto V
bg:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = ab
		h = d
		i = c
		j = f
		k = 3
		goto a
	}
	goto bh
W:
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K == 0 {
		cl = K
		a6 = d
		a7 = c
		a8 = f
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bZ = base.B2i32(bY < 0)
	if bY < 0 {
		a9 = K
		al = d
		am = bZ
		an = f
		goto aw
	}
	t = K
	ac = bZ
	goto X
Y:
	b0 = 0
	eu = m.G1
	if eu == 2 {
		goto bi
	}
	o = t
bj:
	eB = m.G1
	if eB == 2 {
		goto bk
	}
	A = b0
bl:
	eI = m.G1
	if eI != 0 {
		goto bm
	}
	aT = base.B2i32(o == 0)
bn:
	eJ = m.G1
	eK = m.G1
	if eK != 0 {
		goto bo
	}
	if aT != 0 {
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if eL < 0 {
		aV = o
		goto bq
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if eM&2 == 0 {
		b6 = o
		goto br
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o+56)))
	b1 = base.B2i32(eN == 0)
bs:
	if b1 != 0 {
		goto bt
	}
	b2 = 1
bu:
	aU = 0
	eO = m.G1
	if base.B2i32(eO == aU)|base.B2i32(A == aU) != 0 {
		goto bv
	}
	b3 = aU
bw:
	if b3 != 0 {
		goto bx
	}
by:
	eQ = m.G1
	if eQ == 0 {
		goto o
	}
bp:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
	ad = o
bA:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(A == 1) != 0 {
		goto bB
	}
bC:
	eV = m.G1
	if eV == 0 {
		goto bD
	}
	aV = ad
bq:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(A == 2) != 0 {
		goto bE
	}
bF:
	eY = m.G1
	if eY == 0 {
		goto bG
	}
	ae = aV
bH:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(A == 3) != 0 {
		goto bI
	}
bJ:
	e2 = m.G1
	if e2 == 0 {
		goto bK
	}
	b6 = ae
br:
	e3 = m.G1
	if e3 == 0 {
		goto bL
	}
	aW = b6
bM:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(A == 4) != 0 {
		goto bN
	}
bO:
	e7 = m.G1
	if e7 == 0 {
		goto bP
	}
o:
	fi = m.G1
	if fi == 1 {
		g = t
		h = d
		i = ac
		j = f
		k = 4
		goto a
	}
	goto Z
bi:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	o = eA
	goto bj
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = N
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + b7
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = L
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + b7
	goto o
bk:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	A = eH
	goto bl
bm:
	aT = b0
	goto bn
bo:
	b1 = aT
	goto bs
bt:
	b2 = eJ
	goto bu
bv:
	b3 = b2
	goto bw
bx:
	b4 = 1
	m.StepsLeft = b - 1
	Fn6267(m, o, b4)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == b4 {
		L = o
		N = 0
		goto b
	}
	goto by
bz:
	eS = *(*int32)(unsafe.Add(a, _consts[63]))
	ad = eS
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eU = m.G1
	if eU == b5 {
		L = ad
		N = b5
		goto b
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn10146(m)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		L = aV
		N = 2
		goto b
	}
	goto bF
bG:
	eZ = *(*int32)(unsafe.Add(a, _consts[63]))
	ae = eZ
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5036(m, ae, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		L = ae
		N = 3
		goto b
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	e4 = *(*int32)(unsafe.Add(a, _consts[63]))
	aW = e4
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5036(m, aW, 25248881, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		L = aW
		N = 4
		goto b
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	fk = Fn6560(m, d, t, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = t
		h = d
		i = ac
		j = f
		k = 5
		goto a
	}
	q = fk
	goto ab
ac:
	if q < 0 {
		be = t
		ct = d
		cu = q
		cv = f
		goto aE
	}
	b8 = base.B2i32(1073741823 < uint32(q))
	if b8 != 0 {
		aX = b8
		goto ad
	}
	b9 = 1
	P = q<<(uint(b9)%32) | b9
	ah = d
	ai = q
	goto c
ae:
	aY = 0
	fo = m.G1
	if fo == 2 {
		goto bQ
	}
	O = q
	ca = aY
	cb = aY
bR:
	fw = m.G1
	if fw == 2 {
		goto bS
	}
	cc = aY
bT:
	fD = m.G1
	if fD == 0 {
		goto bU
	}
	af = ca
	ag = cb
bV:
	fF = m.G1
	ce = 0
	if base.B2i32(fF == ce)|base.B2i32(cc == ce) != 0 {
		goto bW
	}
	u = af
bX:
	fI = m.G1
	if fI == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fT = m.G1
	if fT == 1 {
		g = aX
		h = d
		i = q
		j = f
		k = 6
		goto a
	}
	cj = ci
	goto af
bQ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	O = ft
	ca = fu
	cb = fv
	goto bR
bZ:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ag
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	ci = 0
	goto p
bS:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cc = fC
	goto bT
bU:
	cd = O >> 31
	fE = *(*int32)(unsafe.Add(a, _consts[27]))
	af = fE
	ag = cd ^ O - cd
	goto bV
bW:
	a0 = 1
	m.StepsLeft = b - 1
	fG = Fn4174(m, af, a0, a0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a0 {
		goto bZ
	}
	u = fG
	goto bX
bY:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1&16384 != 0 {
		goto b0
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ag
	cg = a1
	ch = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ch
	if O < 0 {
		goto b2
	}
b3:
	ci = u
	goto p
b0:
	cf = a1&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	cg = cf
	ch = ag
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(u))) = cg & -8193
	goto b3
ag:
	m.G0 = E + 16
	m.StepsLeft = b
	return P
ai:
	fW = *(*int32)(unsafe.Add(a, _consts[63]))
	aj = fW
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = aj
		h = a3
		i = a4
		j = a5
		k = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn5180(m, B)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		g = Q
		h = R
		i = B
		j = S
		k = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	f4 = *(*int32)(unsafe.Add(a, _consts[63]))
	ak = f4
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = ak
		h = a6
		i = a7
		j = a8
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ba = 0
	f9 = m.G1
	if f9 == 2 {
		goto b4
	}
	cn = ba
	co = ba
b5:
	gg = m.G1
	if gg == 2 {
		goto b6
	}
	cp = ba
b7:
	gn = m.G1
	if gn == 0 {
		goto b8
	}
	bc = cn
	bd = co
b9:
	gq = m.G1
	cr = 0
	if base.B2i32(gq == cr)|base.B2i32(cp == cr) != 0 {
		goto ca
	}
cb:
	gs = m.G1
	if gs == 0 {
		goto cc
	}
q:
	gC = m.G1
	if gC == 1 {
		g = a9
		h = al
		i = am
		j = an
		k = 10
		goto a
	}
	goto ay
b4:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cm)))
	gf = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = gf
	co = ge
	goto b5
cd:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = bd
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bc
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	goto q
b6:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cp = gm
	goto b7
b8:
	gp = m.G0
	bb = gp - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	cq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cq
	bc = cq
	bd = bb
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn10145(m, bc)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto cd
	}
	goto cb
cc:
	m.G0 = bd + 16
	goto q
az:
	gE = *(*int32)(unsafe.Add(a, _consts[63]))
	ao = gE
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = ao
		h = al
		i = am
		j = an
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bf = 0
	gJ = m.G1
	if gJ == 2 {
		goto ce
	}
	v = be
	cw = bf
	cx = bf
cf:
	gR = m.G1
	if gR == 2 {
		goto cg
	}
	ap = bf
ch:
	gY = m.G1
	if gY == 0 {
		goto ci
	}
	aq = cw
	T = cx
cj:
	g2 = m.G1
	cy = 0
	if base.B2i32(g2 == cy)|base.B2i32(ap == cy) != 0 {
		goto ck
	}
	U = aq
cl:
	g5 = m.G1
	if g5 != 0 {
		goto cm
	}
	ar = base.B2i32(T != 64)
cn:
	g6 = m.G1
	if g6 == 0 {
		goto co
	}
	as = v
cp:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ap == 1) != 0 {
		goto cq
	}
cr:
	bh = as
r:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(ap == 2) != 0 {
		goto cs
	}
ct:
	he = m.G1
	if he == 0 {
		goto cu
	}
cv:
	ho = m.G1
	if ho == 1 {
		g = be
		h = ct
		i = cu
		j = cv
		k = 12
		goto a
	}
	goto aG
ce:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	gP = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	v = gO
	cw = gQ
	cx = gP
	goto cf
g:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bl
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bj
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	goto cv
cg:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ap = gX
	goto ch
ci:
	m.StepsLeft = b - 1
	gZ = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(v+24)))
	aq = g1
	T = g0
	goto cj
ck:
	m.StepsLeft = b - 1
	g3 = Fn5172(m, 25258059, T, aq)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		bi = v
		bj = aq
		bk = T
		bl = 0
		goto g
	}
	U = g3
	goto cl
cm:
	ar = T
	goto cn
co:
	if ar != 0 {
		bh = v
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if g7&131072 == 0 {
		bh = v
		goto r
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[71]))
	as = g8
	goto cp
cq:
	m.StepsLeft = b - 1
	ha = Fn10661(m, U, as, 27)
	a = m.M
	b = m.StepsLeft
	cz = 1
	hb = m.G1
	if hb == cz {
		bi = as
		bj = U
		bk = ar
		bl = cz
		goto g
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5210(m, U)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bi = bh
		bj = U
		bk = ar
		bl = 2
		goto g
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bf, bg, bh, bi, bj, j, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var P, g, c, t, au, e, f, ag, d, bt, bu, bv, bw, bx, by, bz int32
	var h, bA, bB, av, x, bC, aw, bD, bE, i, bF, Q, bG, ax, ay, az int32
	var ah, bH, bI, bJ, bK, bL, bM, bN, bO, u, bP, bQ, bR, bS, bT, bU int32
	var bV, aA, bW, aB, bX, ai, bY, aC, aD, bZ, b0, b1, b2, b3, b4, b5 int32
	var aE, b6, b7, b8, b9, ca, aj, aF, cb, R, cc, S, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, T, cm, cn, co, cp, cq, cr, cs, ct, aG, aH int32
	var cu, cv, aI, cw, cx, cy, cz, cA, cB, aJ, cC, cD, cE, cF, cG, aK int32
	var cH, aL, A, cI, cJ, aM, v, cK, U, cL, ak, aN, cM, aO, aP, aQ int32
	var aR, B, C, V, aS, al, cN, cO, cP, aT, W, am, cQ, aU, X, D int32
	var cR, aV, aW, cS, aX, cT, cU, cV, cW, cX, aY, cY, cZ, Y, aZ, c0 int32
	var c1, c2, c3, c4, c5, c6, a0, c7, c8, Z, c9, a1, an, da, db, y int32
	var dc, a2, dd, a3, de, df, dg, dh, di, dj, a4, dk, dl, dm, a5, dn int32
	var a6, a7, ao, do, a8, z, dp, dq, dr, aa, E, F, ds, dt, du, dv int32
	var ab, G, H, I, J, dw, dx, ac, dy, dz, dA, a9, ap, aq, ar, as int32
	var dB, dC, ad, dD, dE, dF, ae, K, L, N, O, dG, dH, af, dI, dJ int32
	var dK, ba, bb, bc, bd, be, dL, dM, at, dN, dO, dP, k, l, n, o int32
	var p, q, r, dQ, dR, dS, dT, dU, dV, s, dW, dX, dY int32
	w = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	P = l0
	g = l1
	c = l2
	t = l3
	au = w
	e = w
	f = w
	ag = w
	d = w
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	h = w
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	x = au
m:
	bC = m.G1
	aw = 0
	if base.B2i32(bC == aw)|base.B2i32(h == aw) != 0 {
		goto n
	}
	i = ag
o:
	bF = m.G1
	if bF != 0 {
		goto p
	}
	Q = base.B2i32(g == 0)
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	ah = Q
s:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	R = ah
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	S = R
w:
	cd = m.G1
	if cd|S != 0 {
		goto x
	}
	A = c >> 1
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	aP = S
	aQ = A
	aR = e
	B = f
A:
	C = aP
	V = aQ
	aS = aR
	al = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto C
	}
	W = C
	am = aS
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	X = W
	D = V
F:
	cR = m.G1
	if cR|X == 0 {
		goto G
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	a6 = D
I:
	a7 = X
	ao = a6
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	a8 = a7
	z = ao
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	aa = a8
	E = am
	F = al
N:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	ab = aa
	G = z
	H = E
	I = B
	J = F
b:
	dw = m.G1
	if dw == 0 {
		goto R
	}
	ac = ab
S:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
U:
	dA = m.G1
	if dA == 0 {
		goto V
	}
	a9 = ac
	ap = G
	aq = H
	ar = I
	as = J
W:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	ad = a9
Y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	dF = m.G1
	if dF == 0 {
		goto ab
	}
	ae = ad
	K = ap
	L = aq
	N = ar
	O = as
c:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	af = ae
ad:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 7) != 0 {
		goto ae
	}
af:
	dK = m.G1
	if dK == 0 {
		goto ag
	}
	ba = af
	bb = K
	bc = L
	bd = N
	be = O
ah:
	dL = m.G1
	if dL == 0 {
		goto ai
	}
	at = ba
aj:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 8) != 0 {
		goto ak
	}
al:
	dP = m.G1
	if dP == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 36
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	br = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = bk
	g = bs
	c = bl
	t = bm
	au = bn
	e = bo
	f = bp
	ag = bq
	d = br
	goto i
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = r
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 36
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto k
l:
	bB = m.G0
	av = bB - 16
	m.G0 = av
	x = av
	goto m
n:
	m.StepsLeft = b - 1
	bD = Fn6607(m, P)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = P
		l = c
		n = e
		o = f
		p = ag
		q = d
		r = 0
		goto a
	}
	i = bD
	goto o
p:
	Q = P
	goto q
r:
	if Q != 0 {
		ab = Q
		G = c
		H = e
		I = f
		J = d
		goto b
	}
	ax = g & 3
	if ax != 0 {
		ab = ax
		G = c
		H = e
		I = f
		J = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = base.B2i32(ay&31 != 7)
	if ay&31 != 7 {
		ab = az
		G = c
		H = e
		I = f
		J = d
		goto b
	}
	ah = az
	goto s
t:
	bI = m.G1
	if bI == 2 {
		goto an
	}
	u = c
ao:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	aA = 0
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	ai = u
as:
	bY = m.G1
	aC = 0
	if base.B2i32(bY == aC)|base.B2i32(aA == aC) != 0 {
		goto at
	}
au:
	b0 = m.G1
	if b0 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cb = m.G1
	if cb == aF {
		k = ah
		l = c
		n = e
		o = f
		p = i
		q = d
		r = aF
		goto a
	}
	R = aj
	goto u
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	u = bO
	goto ao
aw:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aD
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aE
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aE
	aj = 0
	goto d
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aA = bV
	goto aq
ar:
	if u&1 != 0 {
		goto ax
	}
	if u == 0 {
		goto e
	}
	if u&2 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB&31 != 10 {
		goto e
	}
	aj = base.B2i32(aB&8192 == 0)
	goto d
ax:
	aj = int32(uint32(u) >> 31)
	goto d
e:
	bX = *(*int32)(unsafe.Add(a, _consts[61]))
	ai = bX
	goto as
at:
	aD = 0
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25218600, aD)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto aw
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if R != 0 {
		a9 = R
		ap = c
		aq = e
		ar = f
		as = d
		goto W
	}
	S = base.B2i32(c&1 == 0)
	goto w
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 2) != 0 {
		goto ay
	}
	aL = c
az:
	A = aL
	goto y
ay:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	T = c
aB:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto aC
	}
	aG = 0
aD:
	if base.B2i32(cm == 0)|base.B2i32(aG == 0) != 0 {
		goto aE
	}
	aI = T
aF:
	cw = m.G1
	if cw == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		k = S
		l = c
		n = e
		o = f
		p = i
		q = d
		r = 2
		goto a
	}
	aL = aK
	goto az
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	T = cl
	goto aB
aH:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aJ
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = T
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aJ
	aK = 0
	goto f
aC:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aG = ct
	goto aD
aE:
	aH = 0
	m.StepsLeft = b - 1
	cu = Fn7433(m, T, aH)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aH
	}
	aI = cu
	goto aF
aG:
	aK = aI
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = A
	cJ = base.B2i32(t == 0)
	if t == 0 {
		ae = cJ
		K = A
		L = e
		N = f
		O = d
		goto c
	}
	aM = t & 3
	if aM != 0 {
		ae = aM
		K = A
		L = e
		N = f
		O = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	cK = base.B2i32(v&31 != 7)
	if v&31 != 7 {
		ae = cK
		K = v
		L = e
		N = f
		O = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U&8192 != 0 {
		goto aI
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ak = cL
aJ:
	aN = base.B2i32(v&8192 == 0)
	if v&8192 == 0 {
		goto aK
	}
	aO = int32(uint32(v)>>15) & 127
aL:
	if aO != ak {
		ba = U
		bb = v
		bc = aN
		bd = ak
		be = d
		goto ah
	}
	aP = U
	aQ = 0
	aR = aN
	B = g + 12
	goto A
aI:
	ak = int32(uint32(U)>>15) & 127
	goto aJ
aK:
	cM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aO = cM
	goto aL
C:
	cO = base.B2i32(C&8192 == 0)
	if C&8192 == 0 {
		goto aM
	}
	aT = int32(uint32(C)>>15) & 127
aN:
	W = base.B2i32(V < aT)
	am = cO
	goto D
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = cP
	goto aN
E:
	if W != 0 {
		a8 = W
		z = V
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = base.B2i32(1073741823 < uint32(aU))
	D = aU
	goto F
G:
	aV = 1
	aW = D << (uint(aV) % 32)
	a7 = aW
	ao = aW | aV
	goto J
H:
	aX = 0
	cT = m.G1
	if cT == 2 {
		goto aO
	}
	Y = D
	aZ = aX
aP:
	c0 = m.G1
	if c0 == 2 {
		goto aQ
	}
	a0 = aX
aR:
	c7 = m.G1
	if c7 == 0 {
		goto aS
	}
	Z = aZ
aT:
	c9 = m.G1
	a1 = 0
	if base.B2i32(c9 == a1)|base.B2i32(a0 == a1) != 0 {
		goto aU
	}
	y = Z
aV:
	dc = m.G1
	if dc == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		k = X
		l = D
		n = am
		o = B
		p = i
		q = al
		r = 3
		goto a
	}
	a6 = a5
	goto I
aO:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Y = cY
	aZ = cZ
	goto aP
aX:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Y
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = Z
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	a5 = 0
	goto g
aQ:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a0 = c6
	goto aR
aS:
	c8 = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = c8
	goto aT
aU:
	an = 1
	m.StepsLeft = b - 1
	da = Fn4174(m, Z, an, an)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == an {
		goto aX
	}
	y = da
	goto aV
aW:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a2&16384 != 0 {
		goto aY
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = Y
	a3 = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = a3
	a5 = y
	goto g
aY:
	*(*int32)(unsafe.Add(a, uint32(y))) = a2&-16744449 | 32768
	a3 = Y
	goto aZ
K:
	m.G0 = x + 16
	m.StepsLeft = b
	return ao
M:
	m.StepsLeft = b - 1
	dq = Fn3994(m, g, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dr = Fn3994(m, t, z)
	a = m.M
	b = m.StepsLeft
	aa = dq
	E = x + 12
	F = dr
	goto N
O:
	m.StepsLeft = b - 1
	Fn6684(m, i, aa, E, F)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		k = aa
		l = z
		n = E
		o = B
		p = i
		q = F
		r = 4
		goto a
	}
	goto P
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	C = dv
	V = z + 1
	aS = E
	al = F
	goto B
R:
	dx = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = dx
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25374459, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		k = ac
		l = G
		n = H
		o = I
		p = i
		q = J
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dC = *(*int32)(unsafe.Add(a, _consts[62]))
	ad = dC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25376029, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = ad
		l = ap
		n = aq
		o = ar
		p = i
		q = as
		r = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dH = *(*int32)(unsafe.Add(a, _consts[62]))
	af = dH
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25374423, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = af
		l = K
		n = L
		o = N
		p = i
		q = O
		r = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dM = *(*int32)(unsafe.Add(a, _consts[62]))
	at = dM
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, at, 25375581, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = at
		l = bb
		n = bc
		o = bd
		p = i
		q = be
		r = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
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
	cH = Fn5614(m, aW, 12)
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
	dc = Fn5614(m, a2, 52)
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
	dr = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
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
	al = 25294337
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
	Fn5064(m, al, L)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5067(m)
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
	d2 = Fn6855(m, u, v, w, 0)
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
	b1 = Fn12246(m, bi, bh-bi)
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
	bf = Fn11854(m, ao, 10, N-ao)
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
	ea = Fn11677(m, O, 3396, F)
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
	Fn6859(m, c+16, c+72, ap)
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
	ex = Fn11892(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, ev, ex<<2)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if ey != 1 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d+120)))
	m.StepsLeft = b - 1
	Fn5703(m, ez)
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
	Fn11568(m, eA)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bn != 0 {
		goto bo
	}
bp:
	eB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn11824(m, eB)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(d+28)))
	R = bo
	S = base.B2i32(bo == 0)
	goto bb
bm:
	m.StepsLeft = b - 1
	Fn11934(m, bm)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn12226(m, bn)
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
	Fn9533(m, T, R)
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
	Fn9533(m, av, at)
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
	fh = Fn11892(m, fg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, ff, fh<<2)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e+128))))
	if fi != 1 {
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e+120)))
	m.StepsLeft = b - 1
	Fn5703(m, fj)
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
	Fn11568(m, fk)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bB != 0 {
		goto bI
	}
bJ:
	fl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn11824(m, fl)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e+28)))
	X = bC
	Y = base.B2i32(bC == 0)
	goto bv
bG:
	m.StepsLeft = b - 1
	Fn11934(m, bA)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn12226(m, bB)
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
	Fn9533(m, Z, X)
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
	Fn9533(m, aC, aA)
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
	fG = *(*int32)(unsafe.Add(a, _consts[59]))
	aa = fG
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5036(m, aa, 25291601, 0)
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
	f5 = Fn11892(m, f4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, f3, f5<<2)
	a = m.M
	b = m.StepsLeft
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if f6 != 1 {
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn5703(m, f7)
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
	Fn11568(m, f8)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bP != 0 {
		goto b2
	}
b3:
	f9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn11824(m, f9)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ad = bQ
	ae = base.B2i32(bQ == 0)
	goto bP
b0:
	m.StepsLeft = b - 1
	Fn11934(m, bO)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn12226(m, bP)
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
	Fn9533(m, af, ad)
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
	Fn9533(m, aK, aI)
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
	Fn5234(m, aM, 6, 10)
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
func Fn7257(m *base.Module) {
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
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	l = aq
	goto j
k:
	m.StepsLeft = b - 1
	as = Fn9946(m, 25241913, 7)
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
	av = Fn4396(m, l, n)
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
	ay = Fn9946(m, 25222344, 5)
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
	*(*int32)(unsafe.Add(a, _consts[73])) = v
	goto r
s:
	m.StepsLeft = b - 1
	aC = Fn9946(m, 25293200, 5)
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
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	goto v
w:
	m.StepsLeft = b - 1
	aG = Fn9946(m, 25222328, 12)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = x
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn9946(m, 25293193, 12)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = y
	goto D
E:
	m.StepsLeft = b - 1
	aO = Fn9946(m, 25299879, 10)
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
	*(*int32)(unsafe.Add(a, _consts[77])) = z
	goto H
I:
	m.StepsLeft = b - 1
	aS = Fn9946(m, 25299904, 10)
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
	*(*int32)(unsafe.Add(a, _consts[78])) = A
	goto L
M:
	m.StepsLeft = b - 1
	aW = Fn9946(m, 25239429, 4)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = B
	goto P
Q:
	m.StepsLeft = b - 1
	a0 = Fn9946(m, 25257704, 7)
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
	*(*int32)(unsafe.Add(a, _consts[80])) = C
	goto T
U:
	m.StepsLeft = b - 1
	a4 = Fn9946(m, 25293930, 4)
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
	*(*int32)(unsafe.Add(a, _consts[81])) = D
	goto X
Y:
	m.StepsLeft = b - 1
	a8 = Fn9946(m, 25258207, 5)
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
	*(*int32)(unsafe.Add(a, _consts[82])) = E
	goto ab
ac:
	m.StepsLeft = b - 1
	bc = Fn9946(m, 25275322, 7)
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
	*(*int32)(unsafe.Add(a, _consts[83])) = F
	goto af
ag:
	T = 1
	m.StepsLeft = b - 1
	bg = Fn9946(m, 25325416, T)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = G
	goto aj
ak:
	U = 1
	m.StepsLeft = b - 1
	bk = Fn9946(m, 25317182, U)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = o
	goto an
ao:
	V = 0
	bo = m.G1
	if bo == 2 {
		goto at
	}
	i = c
	h = 25222580
	H = 3506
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
	bG = Fn9947(m, h)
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
	Fn10914(m, i, k, H, I, 2)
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
	bL = Fn4402(m, i, 0, 10)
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
	bO = Fn9947(m, h)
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
	Fn10914(m, J, O, H, I, Y)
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
	Fn10736(m, c, 25314129, 9)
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
	Fn10736(m, c, 25314115, Z)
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
func Fn7420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cX, cY, cZ, c0, c1, y, c2, c3, c4, c5, c6, T, U, bi, bj int32
	var J, c7, c8, c9, da, db, dc, dd, g, de, df, bk, K, j, dg, bl int32
	var dh, V, W, di, bm, aI, dj, dk, dl, dm, dn, z, do, dp, dq, dr int32
	var ds, dt, aJ, X, Y, Z, bn, bo, du, dv, dw, dx, dy, dz, dA, aK int32
	var dB, dC, aL, bp, dD, dE, dF, aa, ab, aM, dG, bq, br, dH, dI, k int32
	var dJ, dK, bs, ac, ad, aN, dL, bt, bu, bv, dM, bw, bx, by, bz, dN int32
	var bA, dO, dP, bB, bC, bD, bE, dQ, dR, dS, dT, dU, dV, A, dW, dX int32
	var dY, bF, dZ, e, d0, d1, bG, aO, d2, bH, d3, d4, B, h, d5, ae int32
	var d6, L, bI, aP, d7, af, d8, bJ, C, v, d9, ea, aQ, bK, bL, eb int32
	var ag, ah, ai, ec, aR, ed, ee, ef, eg, eh, D, ei, ej, ek, el, em int32
	var en, aS, aj, ak, al, bM, bN, eo, ep, eq, er, es, et, eu, aT, ev int32
	var ew, aU, bO, ex, ey, ez, am, an, aV, eA, bP, bQ, eB, eC, l, eD int32
	var eE, bR, ao, ap, aW, eF, bS, bT, bU, eG, bV, bW, bX, bY, eH, bZ int32
	var eI, eJ, b0, b1, b2, b3, eK, eL, eM, eN, eO, eP, E, eQ, eR, eS int32
	var b4, eT, f, eU, b5, eV, F, n, aX, eW, eX, aq, b6, eY, b7, eZ int32
	var e0, e1, e2, e3, aY, e4, e5, e6, ar, w, aZ, e7, e8, e9, fa, fb int32
	var fc, fd, N, fe, b8, ff, fg, O, fh, fi, b9, fj, fk, ca, fl, cb int32
	var cc, as, fm, fn, fo, at, fp, fq, fr, cd, fs, au, av, aw, ft, fu int32
	var fv, fw, fx, fy, a0, fz, fA, fB, ce, fC, a1, fD, cf, fE, cg, fF int32
	var ax, ay, fG, a2, fH, fI, fJ, fK, fL, G, fM, fN, fO, fP, fQ, fR int32
	var a3, az, aA, aB, ch, ci, fS, fT, fU, fV, fW, fX, fY, a4, fZ, f0 int32
	var a5, cj, f1, f2, f3, aC, aD, a6, f4, ck, cl, f5, f6, o, f7, f8 int32
	var cm, aE, aF, a7, f9, cn, co, cp, ga, cq, cr, cs, ct, gb, cu, gc int32
	var gd, cv, cw, cx, cy, ge, gf, gg, gh, gi, gj, H, gk, gl, gm, cz int32
	var gn, i, gp, gq, cA, cB, P, a8, a9, gr, gs, gt, cC, Q, ba, bb int32
	var gu, aG, gv, gw, cD, cE, bc, gx, cF, gy, gz, gA, gB, gC, cG, gD int32
	var bd, gE, gF, gG, gH, gI, gJ, gK, be, gL, cH, gM, gN, aH, gO, gP int32
	var cI, gQ, cJ, gR, cK, cL, gS, gT, gU, gV, gW, gX, cM, gY, gZ, g0 int32
	var cN, g1, cO, R, g2, cP, g3, g4, g5, cQ, c, g6, p, q, r, s int32
	var t, g7, g8, g9, ha, hb, hc, I, hd, he, hf int32
	var hg, cR, cS, d, hh, cT, cU, cV, bf, bg, cW, x, hi, bh, u float64
	_ = hh
	S = 0
	cX = m.G1
	if cX == 2 {
		goto s
	}
	T = l0
	U = l1
	bi = S
	cR = float64(0)
	bj = S
	J = S
t:
	c7 = m.G1
	if c7 == 2 {
		goto u
	}
	g = S
v:
	de = m.G1
	if de == 0 {
		goto w
	}
	K = bi
	d = cR
	j = bj
x:
	dg = m.G1
	if dg == 0 {
		goto y
	}
	V = T
	W = U
z:
	di = m.G1
	bm = 0
	if base.B2i32(di == bm)|base.B2i32(g == bm) != 0 {
		goto A
	}
	e = V
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	aO = W
D:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	d4 = m.G1
	if d4 == 0 {
		c = e
		goto a
	}
	B = e
	h = aO
G:
	d5 = m.G1
	if d5 != 0 {
		goto H
	}
	ae = base.B2i32(h <= 0)
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	C = ae
	v = J
K:
	d9 = m.G1
	if d9 == 0 {
		goto L
	}
	ag = B
	ah = h
	ai = C
M:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	f = ag
O:
	eU = m.G1
	if eU == 0 {
		goto P
	}
	F = f
	n = ah
	aX = ai
h:
	eW = m.G1
	eX = m.G1
	if eX != 0 {
		goto Q
	}
	aq = base.B2i32(uint32(n) < 15)
R:
	if aq != 0 {
		goto S
	}
	b6 = 1
T:
	if b6 != 0 {
		goto U
	}
	cf = F
V:
	fE = m.G1
	if fE == 0 {
		goto W
	}
	ax = cf
	ay = aq
X:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	i = ax
Z:
	gp = m.G1
	if gp == 0 {
		goto aa
	}
	cB = n
	cV = d
ab:
	P = i
	a8 = cB
	a9 = ay
	bf = cV
ac:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	gt = m.G1
	if gt == 0 {
		c = P
		goto a
	}
	cC = P
	Q = a8
	ba = a9
	bg = bf
	bb = v
af:
	gu = m.G1
	if gu == 0 {
		goto ag
	}
	aG = cC
	x = bg
ah:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
	bc = aG
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	cO = bc
al:
	R = cO
am:
	g2 = m.G1
	cP = 0
	if base.B2i32(g2 == cP)&base.B2i32(cP <= Q) != 0 {
		c = R
		goto a
	}
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
	cQ = R
ao:
	c = cQ
a:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 28
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hg = *(*float64)(unsafe.Add(a, uint32(y)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = c2
	U = c6
	bi = c3
	cR = hg
	bj = c4
	J = c5
	goto t
b:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = t
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(I)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = s
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 28
	m.StepsLeft = b
	return 0
u:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	g = dd
	goto v
w:
	df = m.G0
	bk = df - 16
	m.G0 = bk
	cS = *(*float64)(unsafe.Add(a, uint32(T+12)))
	K = base.F64_ne(cS, float64(0))
	d = cS
	j = bk
	goto x
y:
	if K != 0 {
		B = T
		h = U
		goto G
	}
	if U <= 0 {
		c = 1
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	dh = *(*int32)(unsafe.Add(a, _consts[28]))
	V = bl
	W = dh
	goto z
A:
	aI = 0
	dj = m.G1
	if dj == 2 {
		goto aq
	}
	aJ = V
	X = W
	Y = 4
	Z = 20
	bn = aI
	bo = aI
ar:
	du = m.G1
	if du == 2 {
		goto as
	}
	aK = aI
at:
	dB = m.G1
	if dB == 0 {
		goto au
	}
	aa = aJ
	ab = bn
	aM = bo
av:
	dG = m.G1
	bq = 0
	if base.B2i32(dG == bq)|base.B2i32(aK == bq) != 0 {
		goto aw
	}
	k = aa
ax:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto ay
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if k&3 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac&31 != 26 {
		goto d
	}
	if ac&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac & -131078
	bu = ac
	bv = bs
az:
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bw = bu
	bx = bv
	by = base.B2i32(dM&64 == 0)
aA:
	if by != 0 {
		goto aB
	}
	bz = 1
aC:
	if bz != 0 {
		goto aD
	}
aE:
	dP = m.G1
	if dP == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		p = V
		q = W
		r = K
		u = d
		s = J
		t = 0
		goto b
	}
	e = bF
	goto B
aq:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 24
	dn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	dp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aJ = do
	X = dt
	Y = dp
	Z = dq
	bn = dr
	bo = ds
	goto ar
j:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bE
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aM
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	bF = 0
	goto i
as:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aK = dA
	goto at
au:
	dC = m.G0
	aL = dC - 16
	m.G0 = aL
	bp = 12
	dD = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+bp)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+328)))
	aa = dF
	ab = aL
	aM = aL + bp
	goto av
aw:
	br = 1
	m.StepsLeft = b - 1
	dH = Fn5599(m, aa, X, Y, br, Z, aM)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == br {
		bB = aa
		bC = Y
		bD = Z
		bE = 0
		goto j
	}
	k = dH
	goto ax
ay:
	bw = Y
	bx = Z
	by = X
	goto aA
d:
	ad = int32(uint32(bs-12) >> 2)
	aN = 127
	dL = base.B2i32(uint32(ad) < uint32(aN))
	if uint32(ad) < uint32(aN) {
		goto aG
	}
	bt = aN
aH:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bt<<19 | 1610612736
	bu = dL
	bv = ad
	goto az
aG:
	bt = ad
	goto aH
aB:
	bz = dJ
	goto aC
aD:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aK == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn5600(m, k)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dO = m.G1
	if dO == bA {
		bB = k
		bC = bw
		bD = bx
		bE = bA
		goto j
	}
	goto aJ
aF:
	m.G0 = ab + 16
	bF = k
	goto i
C:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = d
	if e == 0 {
		c = e
		goto a
	}
	if e&3 != 0 {
		c = e
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bG = d1 & 8
	if bG != 0 {
		c = e
		goto a
	}
	aO = bG
	goto D
E:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	bH = 1
	d3 = m.G1
	if d3 == bH {
		p = e
		q = aO
		r = K
		u = d
		s = J
		t = bH
		goto b
	}
	goto F
H:
	ae = K
	goto I
J:
	if ae != 0 {
		cC = B
		Q = h
		ba = ae
		bg = d
		bb = J
		goto af
	}
	L = j + 8
	bI = 2047
	aP = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & bI
	if aP != bI {
		goto aK
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < af {
		goto aL
	}
	d8 = base.I32_div_u_s(0-af, int32(3))
	bJ = d8 ^ -1
aM:
	if 17-bJ <= h {
		c = B
		goto a
	}
	C = af
	v = base.B2i32(base.F64_lt(d, float64(0)) == 0)
	goto K
aK:
	if aP != 0 {
		*(*int32)(unsafe.Add(a, uint32(L))) = aP - 1022
		goto e
	}
	if base.F64_eq(d, float64(0)) == 0 {
		m.StepsLeft = b - 1
		hh = Fn12589(m, base.F64_mul(d, float64(1.8446744073709552e+19)), L)
		a = m.M
		b = m.StepsLeft
		d7 = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = d7 + -64
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto e
aL:
	bJ = int32(uint32(af) >> 2)
	goto aM
L:
	if v != 0 {
		F = B
		n = h
		aX = C
		goto h
	}
	if 0 < C {
		goto aN
	}
	aQ = int32(uint32(0-C) >> 2)
aO:
	bK = base.B2i32(aQ <= h)
	if aQ <= h {
		F = B
		n = h
		aX = bK
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bL
	eb = *(*int32)(unsafe.Add(a, _consts[28]))
	ag = bL
	ah = eb
	ai = bK
	goto M
aN:
	ea = base.I32_div_u_s(C, int32(3))
	aQ = ea ^ -1
	goto aO
N:
	aR = 0
	ed = m.G1
	if ed == 2 {
		goto aP
	}
	aS = ag
	aj = ah
	ak = 4
	al = 20
	bM = aR
	bN = aR
aQ:
	eo = m.G1
	if eo == 2 {
		goto aR
	}
	aT = aR
aS:
	ev = m.G1
	if ev == 0 {
		goto aT
	}
	am = aS
	an = bM
	aV = bN
aU:
	eA = m.G1
	bP = 0
	if base.B2i32(eA == bP)|base.B2i32(aT == bP) != 0 {
		goto aV
	}
	l = am
aW:
	eD = m.G1
	eE = m.G1
	if eE != 0 {
		goto aX
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if l&3 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao&31 != 26 {
		goto f
	}
	if ao&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao & -131078
	bT = ao
	bU = bR
aY:
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bV = bT
	bW = bU
	bX = base.B2i32(eG&64 == 0)
aZ:
	if bX != 0 {
		goto a0
	}
	bY = 1
a1:
	if bY != 0 {
		goto a2
	}
a3:
	eJ = m.G1
	if eJ == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eT = m.G1
	if eT == 1 {
		p = ag
		q = ah
		r = ai
		u = d
		s = v
		t = 2
		goto b
	}
	f = b4
	goto O
aP:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 24
	eh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	ej = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(D)+12))
	el = *(*int32)(unsafe.Add(a, uint32(D)+16))
	em = *(*int32)(unsafe.Add(a, uint32(D)+20))
	en = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aS = ei
	aj = en
	ak = ej
	al = ek
	bM = el
	bN = em
	goto aQ
l:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = b3
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aV
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	b4 = 0
	goto k
aR:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aT = eu
	goto aS
aT:
	ew = m.G0
	aU = ew - 16
	m.G0 = aU
	bO = 12
	ex = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+bO)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+328)))
	am = ez
	an = aU
	aV = aU + bO
	goto aU
aV:
	bQ = 1
	m.StepsLeft = b - 1
	eB = Fn5599(m, am, aj, ak, bQ, al, aV)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bQ {
		b0 = am
		b1 = ak
		b2 = al
		b3 = 0
		goto l
	}
	l = eB
	goto aW
aX:
	bV = ak
	bW = al
	bX = aj
	goto aZ
f:
	ap = int32(uint32(bR-12) >> 2)
	aW = 127
	eF = base.B2i32(uint32(ap) < uint32(aW))
	if uint32(ap) < uint32(aW) {
		goto a5
	}
	bS = aW
a6:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = bS<<19 | 1610612736
	bT = eF
	bU = ap
	goto aY
a5:
	bS = ap
	goto a6
a0:
	bY = eD
	goto a1
a2:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aT == 1) != 0 {
		goto a7
	}
a8:
	goto a3
a7:
	m.StepsLeft = b - 1
	Fn5600(m, l)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eI = m.G1
	if eI == bZ {
		b0 = l
		b1 = bV
		b2 = bW
		b3 = bZ
		goto l
	}
	goto a8
a4:
	m.G0 = an + 16
	b4 = l
	goto k
P:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		c = f
		goto a
	}
	if f&3 != 0 {
		c = f
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	eV = base.B2i32(b5&8 == 0)
	if b5&8 == 0 {
		P = f
		a8 = eV
		a9 = ai
		bf = d
		goto ac
	}
	c = f
	goto a
Q:
	aq = aX
	goto R
S:
	b6 = eW
	goto T
U:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 3) != 0 {
		goto a9
	}
	a1 = F
ba:
	fD = m.G1
	if fD == 0 {
		c = a1
		goto a
	}
	cf = a1
	goto V
a9:
	b7 = 0
	eZ = m.G1
	if eZ == 2 {
		goto bb
	}
	ar = F
	w = n
	aZ = b7
bc:
	e7 = m.G1
	if e7 == 2 {
		goto bd
	}
	N = b7
be:
	fe = m.G1
	b8 = 0
	if base.B2i32(fe == b8)|base.B2i32(N == b8) != 0 {
		goto bf
	}
	O = ar
bg:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto bh
	}
	b9 = base.B2i32(w+1073741824 < 0)
bi:
	if fh|b9 != 0 {
		goto bj
	}
	cc = 1
	as = w<<(uint(cc)%32) | cc
bk:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(N == 2) != 0 {
		goto bl
	}
	at = O
bm:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(N == 3) != 0 {
		goto bn
	}
	cd = at
bo:
	fs = m.G1
	if fs == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fC = m.G1
	if fC == 1 {
		p = F
		q = n
		r = aq
		u = d
		s = v
		t = 3
		goto b
	}
	a1 = ce
	goto ba
bb:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 12
	e3 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ar = e4
	w = e6
	aZ = e5
	goto bc
c:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aw
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = au
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 12
	ce = 0
	goto m
bd:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	N = fd
	goto be
bf:
	m.StepsLeft = b - 1
	ff = Fn8638(m, ar)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		au = ar
		av = w
		aw = 0
		goto c
	}
	O = ff
	goto bg
bh:
	b9 = aZ
	goto bi
bj:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(N == 1) != 0 {
		goto bq
	}
	cb = w
br:
	as = cb
	goto bk
bq:
	m.StepsLeft = b - 1
	fk = Fn4195(m, w)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fl = m.G1
	if fl == ca {
		au = O
		av = w
		aw = ca
		goto c
	}
	cb = fk
	goto br
bl:
	m.StepsLeft = b - 1
	fn = Fn8636(m, O, as, 4143)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		au = O
		av = as
		aw = 2
		goto c
	}
	at = fn
	goto bm
bn:
	m.StepsLeft = b - 1
	fq = Fn8628(m, at)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		au = at
		av = as
		aw = 3
		goto c
	}
	cd = fq
	goto bo
bp:
	ce = cd
	goto m
W:
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cg
	fF = *(*int32)(unsafe.Add(a, _consts[28]))
	ax = cg
	ay = fF
	goto X
Y:
	a2 = 0
	fH = m.G1
	if fH == 2 {
		goto bs
	}
	a3 = ax
	az = ay
	aA = 4
	aB = 20
	ch = a2
	ci = a2
bt:
	fS = m.G1
	if fS == 2 {
		goto bu
	}
	a4 = a2
bv:
	fZ = m.G1
	if fZ == 0 {
		goto bw
	}
	aC = a3
	aD = ch
	a6 = ci
bx:
	f4 = m.G1
	ck = 0
	if base.B2i32(f4 == ck)|base.B2i32(a4 == ck) != 0 {
		goto by
	}
	o = aC
bz:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto bA
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if o&3 != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE&31 != 26 {
		goto g
	}
	if aE&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE & -131078
	co = aE
	cp = cm
bB:
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	cq = co
	cr = cp
	cs = base.B2i32(ga&64 == 0)
bC:
	if cs != 0 {
		goto bD
	}
	ct = 1
bE:
	if ct != 0 {
		goto bF
	}
bG:
	gd = m.G1
	if gd == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gn = m.G1
	if gn == 1 {
		p = ax
		q = n
		r = ay
		u = d
		s = v
		t = 4
		goto b
	}
	i = cz
	goto Z
bs:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(G)))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a3 = fM
	az = fR
	aA = fN
	aB = fO
	ch = fP
	ci = fQ
	goto bt
o:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cy
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cv
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a6
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 24
	cz = 0
	goto n
bu:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	a4 = fY
	goto bv
bw:
	f0 = m.G0
	a5 = f0 - 16
	m.G0 = a5
	cj = 12
	f1 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+cj)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+328)))
	aC = f3
	aD = a5
	a6 = a5 + cj
	goto bx
by:
	cl = 1
	m.StepsLeft = b - 1
	f5 = Fn5599(m, aC, az, aA, cl, aB, a6)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == cl {
		cv = aC
		cw = aA
		cx = aB
		cy = 0
		goto o
	}
	o = f5
	goto bz
bA:
	cq = aA
	cr = aB
	cs = az
	goto bC
g:
	aF = int32(uint32(cm-12) >> 2)
	a7 = 127
	f9 = base.B2i32(uint32(aF) < uint32(a7))
	if uint32(aF) < uint32(a7) {
		goto bI
	}
	cn = a7
bJ:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = cn<<19 | 1610612736
	co = f9
	cp = aF
	goto bB
bI:
	cn = aF
	goto bJ
bD:
	ct = f7
	goto bE
bF:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(a4 == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn5600(m, o)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gc = m.G1
	if gc == cu {
		cv = o
		cw = cq
		cx = cr
		cy = cu
		goto o
	}
	goto bL
bH:
	m.G0 = aD + 16
	cz = o
	goto n
aa:
	m.StepsLeft = b - 1
	cT = Fn12602(m, float64(10), base.F64_convert_i32_u(n))
	a = m.M
	b = m.StepsLeft
	cU = base.F64_div(base.F64_ceil(base.F64_mul(cT, d)), cT)
	*(*float64)(unsafe.Add(a, uint32(i+12))) = cU
	if i == 0 {
		c = i
		goto a
	}
	if i&3 != 0 {
		c = i
		goto a
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cA = gq & 8
	if cA != 0 {
		c = i
		goto a
	}
	cB = cA
	cV = cU
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn10560(m, P)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		p = P
		q = a8
		r = a9
		u = bf
		s = v
		t = 5
		goto b
	}
	goto ae
ag:
	cW = base.F64_ceil(bg)
	aG = base.B2i32(base.F64_lt(cW, float64(1.073741824e+09)) == 0)
	x = cW
	goto ah
ai:
	if aG != 0 {
		cE = aG
		goto p
	}
	gw = base.B2i32(base.F64_ge(x, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(x, float64(-1.073741824e+09)) == 0 {
		cE = gw
		goto p
	}
	cD = 1
	R = base.I32_trunc_sat_f64_s(x)<<(uint(cD)%32) | cD
	goto am
p:
	bc = cE
	goto aj
ak:
	cF = 0
	gy = m.G1
	if gy == 2 {
		goto bM
	}
	bh = x
	bd = cF
bN:
	gE = m.G1
	if gE == 2 {
		goto bO
	}
	be = cF
bP:
	gL = m.G1
	cH = 0
	if base.B2i32(gL == cH)|base.B2i32(be == cH) != 0 {
		goto bQ
	}
	aH = bd
bR:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(be == 1) != 0 {
		goto bS
	}
	cJ = aH
bT:
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g1 = m.G1
	if g1 == 1 {
		p = bc
		q = Q
		r = ba
		u = x
		s = bb
		t = 6
		goto b
	}
	cO = cN
	goto al
bM:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 12
	gC = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gC)))
	hi = *(*float64)(unsafe.Add(a, uint32(cG)))
	gD = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	bh = hi
	bd = gD
	goto bN
r:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = cL
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*float64)(unsafe.Add(a, uint32(cM))) = bh
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cK
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	cN = 0
	goto q
bO:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	be = gK
	goto bP
bQ:
	m.StepsLeft = b - 1
	gM = Fn4232(m, bh)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cK = bd
		cL = 0
		goto r
	}
	aH = gM
	goto bR
bS:
	m.StepsLeft = b - 1
	gP = Fn4193(m, aH)
	a = m.M
	b = m.StepsLeft
	cI = 1
	gQ = m.G1
	if gQ == cI {
		cK = aH
		cL = cI
		goto r
	}
	cJ = gP
	goto bT
bU:
	cN = cJ
	goto q
an:
	m.StepsLeft = b - 1
	g4 = Fn7421(m, R, Q)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		p = R
		q = Q
		r = ba
		u = x
		s = bb
		t = 7
		goto b
	}
	cQ = g4
	goto ao
ap:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
}
func Fn7760(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn7755(m, b, 25401850, C)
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
	bO = Fn5614(m, ab, 16)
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
	bS = Fn5614(m, J, aD)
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
	Fn7988(m, b, j, N, h)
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
	aj = 25281210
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
	Fn5064(m, aj, K)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ak
	}
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn5067(m)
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
	am = 25284552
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
	Fn5064(m, am, L)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto av
	}
	goto as
at:
	m.StepsLeft = c - 1
	Fn5067(m)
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
func Fn8081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b2 = Fn9969(m, T)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[86]))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	W = E
	d = b7
	g = b6
	goto x
j:
	switch c {
	case 0:
		E = V
		F = 28506244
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
	a8 = 28507740
an:
	E = a7
	F = a8
	goto c
al:
	E = V
	F = 28506240
	goto c
ak:
	E = V
	F = 28506236
	goto c
am:
	a8 = 28506172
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
	ct = Fn9451(m, 28472744, Z, bb)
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
	Fn5066(m, 25236760, 0)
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
	Fn5066(m, 25236760, 0)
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
	da = Fn10825(m, J, aG, bk)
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
	dr = Fn10834(m, c, 158, 2, e)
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
	dv = Fn9936(m, h)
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
	dy = Fn8082(m, d, c, af, g)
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
	dX = Fn9487(m, 25368147, 41)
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
	d1 = Fn9487(m, 25367959, 40)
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
	Fn8079(m, aR, aQ, aN)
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
	ez = Fn10848(m, an, aX, aY, by)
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
	eQ = Fn8083(m, R, d, a2, P, Q, g, al, bD)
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
func Fn8403(m *base.Module, l0 int32) {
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
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	b2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if b2 == o {
		goto ai
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(ap+584)))
	if b4 != 0 {
		j = o
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[87]))
	if b5 != 0 {
		j = o
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	aW = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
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
	cc = Fn5582(m, au)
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
	at = Fn11093(m)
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
	cb = *(*int32)(unsafe.Add(a, _consts[51]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[89]))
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
	cm = *(*int32)(unsafe.Add(a, _consts[90]))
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
	cF = Fn9397(m, R, ay, az)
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
	bf = *(*int32)(unsafe.Add(a, _consts[89]))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[89]))
	if 0 < c5 {
		goto aA
	}
	br = aD
aB:
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[91]))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[90]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+aE)))
	m.StepsLeft = b - 1
	Fn5800(m, c7, 8)
	a = m.M
	b = m.StepsLeft
	aF = bq + 1
	c8 = *(*int32)(unsafe.Add(a, _consts[89]))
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
	*(*int32)(unsafe.Add(a, _consts[91])) = 16
	db = *(*int32)(unsafe.Add(a, _consts[90]))
	ag = db
	goto R
S:
	bs = 16
	m.StepsLeft = b - 1
	dd = Fn5798(m, ag, bs, 4, bs)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = aH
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
	Fn8311(m, ai)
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
	Fn8311(m, aK)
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
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, _consts[92]))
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
	J = 27857140
	goto p
q:
	m.StepsLeft = b - 1
	b7 = Fn8501(m)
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
	if aj == 27857076 {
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
	aV = base.B2i32(z != 27857176)
	if z != 27857176 {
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
	cz = Fn8503(m, s, 16, x)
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
	cE = Fn4200(m, s, Q, 4, 0, 66)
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
	Fn12657(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cI = Fn8504(m, 27857140, x, R)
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
	Fn5606(m, O, A)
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
	cZ = Fn8540(m, v, H, d, e, c)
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
	c4 = Fn8507(m, d, V, 8)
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
	bj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dH = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = bj
	ab = dH
	aw = av
	goto aZ
a0:
	m.StepsLeft = b - 1
	dJ = Fn5601(m, aa, ab, 4, 20)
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
	Fn10560(m, t)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[62]))
	ae = d4
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, ae, 25205475, q)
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
	er = *(*int32)(unsafe.Add(a, _consts[62]))
	aF = er
	aG = aE
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5036(m, aF, 25387678, aG)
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
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bk = Fn8729(m, B, e, au)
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
	br = Fn9600(m, e)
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
	V = 4195
	W = c
	X = 4196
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
	aB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	Z = aB
	aa = Y
	goto am
an:
	m.StepsLeft = b - 1
	bR = Fn5253(m, Z, V, W, X, J)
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
	ck = Fn8946(m, c, d, 0)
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
	cH = Fn8738(m, O)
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
	Fn5036(m, ak, 25386782, E)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[59]))
	Q = c1
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, Q, 25291633, 0)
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
	Fn5587(m)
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
	Fn5036(m, aq, 25174678, 0)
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
func Fn8738(m *base.Module, l0 int32) int32 {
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
	c2 = Fn4561(m, Q)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c5 <= bh {
		av = 0
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[46])))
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
	dB = Fn5755(m, aw)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, _consts[39]))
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
	br = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = br
	U = br
	goto aM
aN:
	m.StepsLeft = b - 1
	dF = Fn5601(m, U, T, 5, C)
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
	bv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bv
	V = bv
	goto aS
aT:
	m.StepsLeft = b - 1
	dK = Fn5601(m, V, T, 8197, 24)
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
	dO = Fn5803(m, W, v, W, W)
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
	d4 = Fn9518(m, G, 25343125, bA)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[46])))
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
	es = *(*int32)(unsafe.Add(a, _consts[45]))
	if bI < es {
		goto bn
	}
	aI = 0
bo:
	*(*int32)(unsafe.Add(a, _consts[97])) = aI
	aL = aI
	goto f
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[46])))
	aI = et
	goto bo
bh:
	m.StepsLeft = b - 1
	ev = Fn4615(m)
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
	ey = *(*int32)(unsafe.Add(a, _consts[45]))
	if ey <= bK {
		Z = 0
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[46])))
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
	e5 = Fn4561(m, ac)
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
	e8 = Fn4593(m, aN, aP)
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
	fE = Fn4593(m, I, bY)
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
	fK = Fn4593(m, af, aS)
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
	Fn8848(m, d, r, ah, e, p, 47)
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
	f6 = Fn9518(m, d, 25343125, ca)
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
	gA = *(*int32)(unsafe.Add(a, _consts[62]))
	an = gA
	goto b1
b2:
	ci = 0
	m.StepsLeft = b - 1
	Fn5036(m, an, 25235067, ci)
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
	gF = Fn12676(m, O)
	a = m.M
	b = m.StepsLeft
	a1 = gF
	goto b7
b8:
	m.StepsLeft = b - 1
	gH = Fn9518(m, a0, O, a1)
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
	gW = Fn9518(m, d, 25236741, cp)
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
	g0 = *(*int32)(unsafe.Add(a, _consts[61]))
	a7 = g0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5036(m, a7, 25221460, 0)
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
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bn = Fn8907(m, q, j, r)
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
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bq = Fn8907(m, g, j, f)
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
func Fn9043(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, eu, ev, ew, ex, ey, af, ez, eA, eB, eC, bB, cr, E, bC, eD int32
	var eE, eF, eG, eH, eI, eJ, e, eK, eL, ag, ah, c, eM, cs, ai, eN int32
	var eO, eP, eQ, eR, bD, eS, eT, eU, F, ct, cu, eV, eW, eX, eY, eZ int32
	var e0, e1, G, e2, e3, cv, cw, o, cx, H, e4, e5, e6, cy, e7, e8 int32
	var bE, e9, aj, fa, I, fb, fc, cz, fd, ak, fe, cA, ff, al, fg, fh int32
	var fi, bF, fj, bG, fk, fl, fm, am, an, ao, fn, fo, fp, fq, fr, fs int32
	var bH, ft, fu, fv, cB, fw, d, fx, fy, fz, ap, fA, cC, fB, fC, cD int32
	var bI, fD, J, fE, fF, fG, fH, fI, u, fJ, fK, fL, fM, fN, fO, aq int32
	var ar, as, cE, bJ, cF, fP, fQ, fR, fS, fT, fU, fV, K, fW, fX, at int32
	var au, L, fY, cG, fZ, f0, av, f1, aw, f2, cH, cI, N, f3, bK, f4 int32
	var f5, bL, f6, f7, cJ, f8, bM, f9, ax, ga, gb, gc, ay, gd, v, cK int32
	var ge, gf, gg, az, gh, aA, aB, aC, gi, gj, gk, gl, gm, gn, w, gp int32
	var gq, gr, cL, cM, gs, aD, gt, O, gu, gv, p, gw, bN, gx, gy, gz int32
	var gA, gB, gC, gD, cN, gE, gF, gG, gH, gI, gJ, gK, cO, gL, cP, cQ int32
	var P, cR, gM, gN, cS, gO, gP, cT, bO, gQ, gR, gS, gT, gU, gV, cU int32
	var gW, gX, gY, gZ, g0, cV, g1, aE, g2, cW, bP, g3, Q, g4, g5, g6 int32
	var g7, g8, x, g9, ha, hb, hc, hd, he, aF, aG, aH, cX, bQ, cY, hf int32
	var hg, hh, hi, hj, hk, hl, R, hm, hn, aI, aJ, S, ho, cZ, hp, hq int32
	var aK, hr, aL, hs, c0, c1, T, ht, bR, hu, hv, bS, hw, hx, c2, hy int32
	var bT, hz, aM, hA, hB, hC, aN, hD, y, c3, hE, hF, hG, aO, hH, aP int32
	var aQ, aR, hI, hJ, hK, hL, hM, hN, z, hO, hP, hQ, c4, hR, U, hS int32
	var c5, c6, k, aS, hT, aT, hU, hV, hW, hX, hY, aU, hZ, h0, h1, h2 int32
	var l, c7, bU, c8, h3, h4, h5, h6, h7, h8, h9, bV, ia, ib, c9, aV int32
	var V, ic, aW, da, bW, W, id, db, dc, ie, ig, aX, ih, ii, ij, dd int32
	var ik, A, de, df, dg, bX, bY, il, dh, di, im, in, dj, io, ip, dk int32
	var dl, dm, iq, ir, is, it, iu, iv, aY, iw, ix, iy, iz, iA, iB, iC int32
	var iD, bZ, iE, dn, do, b0, dp, b1, iF, b2, iG, iH, iI, iJ, iK, b3 int32
	var iL, iM, iN, aZ, dq, dr, iO, iP, iQ, iR, iS, iT, iU, ds, iV, iW int32
	var dt, X, b4, iX, du, iY, iZ, dv, i0, dw, i1, dx, i2, i3, a0, i4 int32
	var i5, i6, i7, i8, i9, b5, ja, jb, jc, dy, jd, n, je, jf, dz, jg int32
	var jh, ji, jj, jk, a1, jl, jm, jn, jo, a2, B, C, dA, jp, jq, jr int32
	var js, jt, ju, jv, dB, jw, dC, dD, jx, jy, jz, jA, dE, b6, b7, a3 int32
	var dF, b8, b9, jB, dG, jC, jD, dH, jE, jF, jG, jH, jI, jJ, jK, a4 int32
	var jL, jM, jN, dI, jO, Y, jP, dJ, ca, jQ, jR, jS, dK, a5, cb, cc int32
	var jT, a6, cd, ce, jU, jV, dL, dM, dN, dO, jW, jX, jY, a7, a8, jZ int32
	var j0, j1, j2, j3, j4, dP, j5, j6, a9, ba, j7, j8, j9, ka, kb, kc int32
	var kd, Z, ke, dQ, kf, kg, q, kh, dR, ki, kj, kk, kl, km, kn, ko int32
	var bb, bc, kp, kq, kr, ks, kt, ku, dS, kv, kw, kx, ky, kz, dT, cf int32
	var cg, ch, kA, kB, dU, dV, dW, dX, dY, kC, kD, kE, bd, be, kF, kG int32
	var kH, kI, kJ, kK, dZ, kL, kM, bf, bg, kN, kO, kP, kQ, kR, kS, kT int32
	var aa, kU, d0, kV, kW, r, kX, d1, kY, kZ, k0, k1, k2, k3, k4, bh int32
	var bi, k5, k6, k7, k8, k9, la, d2, lb, lc, ld, le, lf, bj, bk, D int32
	var bl, lg, lh, li, lj, lk, ll, lm, ln, bm, lo, lp, lq, lr, ls, lt int32
	var lu, ci, lv, d3, lw, lx, ly, d4, lz, cj, lA, d5, lB, lC, lD, lE int32
	var lF, d6, lG, lH, lI, lJ, lK, ck, lL, d7, lM, lN, d8, d9, ea, eb int32
	var lO, lP, lQ, bn, bo, lR, lS, lT, lU, lV, lW, ec, lX, lY, bp, bq int32
	var lZ, l1, l2, l3, l4, l5, l6, ab, l7, ed, l8, l9, s, ma, ee, mb int32
	var mc, md, me, mf, mg, mh, br, bs, mi, mj, mk, ml, mm, mn, ef, mo int32
	var mp, mq, mr, ms, bt, bu, cl, eg, mt, mu, ac, mv, mw, mx, my, mz int32
	var mA, mB, mC, bv, mD, mE, mF, mG, mH, mI, mJ, cm, mK, eh, mL, mM int32
	var mN, ei, mO, cn, mP, ej, mQ, mR, mS, mT, mU, ek, mV, mW, mX, mY int32
	var mZ, co, m0, el, m1, m2, em, en, eo, ep, m3, m4, m5, cp, cq, m6 int32
	var m7, m8, m9, na, nb, eq, nc, nd, bw, bx, ne, nf, ng, nh, ni, nj int32
	var nk, ad, nl, er, nm, nn, t, no, es, np, nq, nr, ns, nt, nu, nv int32
	var by, bz, nw, nx, ny, nz, nA, nB, et, nC, nD, nE, nF, nG, f, g int32
	var h, i, j, nH, nI, nJ, nK, nL, nM, bA, nN, nO, nP int32
	_, _, _, _, _ = ik, kk, k0, md, nr
	ae = 0
	eu = m.G1
	if eu == 2 {
		goto E
	}
	bB = l0
	cr = ae
	E = ae
	bC = ae
F:
	eD = m.G1
	if eD == 2 {
		goto G
	}
	e = ae
H:
	eK = m.G1
	if eK == 0 {
		goto I
	}
	ah = bB
	c = cr
J:
	eM = m.G1
	cs = 0
	if base.B2i32(eM == cs)|base.B2i32(e == cs) != 0 {
		goto K
	}
	d = bC
L:
	fx = m.G1
	if fx == 0 {
		goto M
	}
	ap = ah
N:
	fA = m.G1
	if fA == 0 {
		goto O
	}
	bI = ap
P:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	aD = bI
R:
	gt = m.G1
	if gt != 0 {
		goto S
	}
	O = base.B2i32(0 <= aD)
T:
	gu = m.G1
	if gu == 0 {
		goto U
	}
	p = aD
V:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	aE = O
X:
	g2 = m.G1
	if g2 == 0 {
		goto Y
	}
	bP = aE
Z:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
	U = p
ab:
	hS = m.G1
	if hS == 0 {
		goto ac
	}
	c6 = bP
ad:
	k = U
	aS = c6
ae:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	iA = m.G1
	if iA == 0 {
		goto ah
	}
ai:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 5) != 0 {
		goto aj
	}
	bZ = aS
ak:
	iE = m.G1
	if iE == 0 {
		goto al
	}
	b1 = bZ
am:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	n = b1
ao:
	je = m.G1
	if je|n == 0 {
		bt = k
		bu = c
		cl = n
		eg = d
		goto ap
	}
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	Y = k
ar:
	jP = m.G1
	if jP == 0 {
		goto as
	}
	ca = d
at:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	dK = ca
av:
	a5 = Y
	cb = n
	cc = dK
o:
	jT = m.G1
	if jT == 0 {
		goto aw
	}
	a6 = a5
	cd = cb
	ce = cc
ax:
	jU = m.G1
	if jU == 0 {
		goto ay
	}
	a7 = a6
	a8 = c
az:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
aB:
	kz = m.G1
	if kz == 0 {
		goto aC
	}
	dT = a7
	cf = a8
	cg = cd
	ch = ce
aD:
	kA = m.G1
	if kA == 0 {
		goto aE
	}
	bd = dT
	be = cf
aF:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
aH:
	lf = m.G1
	if lf == 0 {
		goto aI
	}
	bj = bd
	bk = be
	D = cg
	bl = ch
aJ:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
	d7 = bj
aL:
	lM = m.G1
	if lM == 0 {
		goto aM
	}
	bn = d7
	bo = bk
aN:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(e == 12) != 0 {
		goto aO
	}
aP:
	ms = m.G1
	if ms == 0 {
		goto aQ
	}
	bt = bn
	bu = bo
	cl = D
	eg = bl
ap:
	mt = m.G1
	if mt == 0 {
		goto aR
	}
	ac = eg
aS:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 13) != 0 {
		goto aT
	}
	el = bt
aU:
	m1 = m.G1
	if m1 == 0 {
		goto aV
	}
	cp = el
	cq = bu
aW:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(e == 14) != 0 {
		goto aX
	}
aY:
	nG = m.G1
	if nG == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(af)))
	eA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bB = ez
	cr = eC
	E = eB
	bC = eA
	goto F
a:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = j
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = f
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = i
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 16
	m.StepsLeft = b
	return 0
G:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	e = eJ
	goto H
I:
	eL = m.G0
	ag = eL - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bB
	ah = ag + 12
	c = ag
	goto J
K:
	ai = 0
	eN = m.G1
	if eN == 2 {
		goto a0
	}
	F = ah
	ct = ai
	cu = ai
a1:
	eV = m.G1
	if eV == 2 {
		goto a2
	}
	G = ai
a3:
	e2 = m.G1
	if e2 == 0 {
		goto a4
	}
	o = ct
	cx = ai
	H = cu
a5:
	e4 = m.G1
	if e4 == 0 {
		goto a6
	}
a7:
	e6 = m.G1
	cy = 0
	if base.B2i32(e6 == cy)|base.B2i32(G == cy) != 0 {
		goto a8
	}
	bE = o
a9:
	e9 = m.G1
	if e9 == 0 {
		goto ba
	}
bb:
	aj = bE
bc:
	fa = m.G1
	if fa != 0 {
		goto bd
	}
	I = H + 12
be:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(G == 1) != 0 {
		goto bf
	}
	ak = aj
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
	al = ak
bi:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(G == 2) != 0 {
		goto bj
	}
bk:
	fi = m.G1
	if fi == 0 {
		goto bl
	}
	bF = al
bm:
	fj = m.G1
	if fj == 0 {
		goto bn
	}
	bG = bF
bo:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(G == 3) != 0 {
		goto bp
	}
bq:
	fm = m.G1
	if fm == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fw = m.G1
	if fw == 1 {
		f = ah
		g = c
		h = E
		i = bC
		j = 0
		goto a
	}
	d = cB
	goto L
a0:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bD)))
	eT = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	F = eS
	ct = eT
	cu = eU
	goto a1
b:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = ao
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = H
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 12
	cB = 0
	goto p
a2:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	G = e1
	goto a3
a4:
	e3 = m.G0
	cv = e3 - 16
	m.G0 = cv
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	o = cw
	cx = base.B2i32(cw == 0)
	H = cv
	goto a5
a6:
	if cx != 0 {
		goto q
	}
	if o&3 != 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if e5&31 == 5 {
		aj = o
		goto bc
	}
q:
	goto a7
a8:
	m.StepsLeft = b - 1
	e7 = Fn7622(m, o, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		am = F
		an = o
		ao = 0
		goto b
	}
	bE = e7
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	goto bb
bd:
	I = F
	goto be
bf:
	m.StepsLeft = b - 1
	fc = Fn9578(m, aj, I)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fd = m.G1
	if fd == cz {
		am = I
		an = aj
		ao = cz
		goto b
	}
	ak = fc
	goto bg
bh:
	if ak != 0 {
		bF = ak
		goto bm
	}
	cA = *(*int32)(unsafe.Add(a, _consts[62]))
	ff = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ff != 0 {
		bG = cA
		goto bo
	}
	al = cA
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25257808, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		am = I
		an = al
		ao = 2
		goto b
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = H + 16
	cB = bF
	goto p
bp:
	m.StepsLeft = b - 1
	Fn5036(m, bG, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		am = I
		an = bG
		ao = 3
		goto b
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	ap = base.B2i32(fz != 1)
	goto N
O:
	if ap != 0 {
		cD = ap
		goto r
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fB = base.B2i32(cC != 45)
	if cC != 45 {
		cD = fB
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, _consts[100]))
	a5 = fC
	cb = E
	cc = d
	goto o
r:
	bI = cD
	goto P
Q:
	J = 0
	fE = m.G1
	if fE == 2 {
		goto bs
	}
	aq = d
	ar = 67108868
	as = J
	cE = J
	bJ = J
	cF = J
bt:
	fP = m.G1
	if fP == 2 {
		goto bu
	}
	K = J
bv:
	fW = m.G1
	if fW == 0 {
		goto bw
	}
	au = cE
	L = cF
bx:
	fY = m.G1
	cG = 0
	if base.B2i32(fY == cG)|base.B2i32(K == cG) != 0 {
		goto by
	}
	av = au
bz:
	f1 = m.G1
	if f1 != 0 {
		goto bA
	}
	aw = base.B2i32(av != -1)
bB:
	f2 = m.G1
	if f2 == 0 {
		goto bC
	}
	cH = aw
bD:
	cI = av
	N = cH
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 == 0 {
		goto bF
	}
	bL = cI
bG:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(K == 1) != 0 {
		goto bH
	}
	bM = bL
bI:
	f9 = m.G1
	if f9 == 0 {
		goto bJ
	}
	ax = N
bK:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(K == 2) != 0 {
		goto bL
	}
	ay = bM
bM:
	gd = m.G1
	if base.B2i32(gd == 0)&base.B2i32(ay == -1) != 0 {
		cI = ay
		N = ax
		goto bE
	}
	v = ay
	cK = ax
bN:
	ge = m.G1
	if base.B2i32(ge == 0)&base.B2i32(2 < uint32(v)) != 0 {
		az = v
		goto i
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(K == 3) != 0 {
		goto bO
	}
bP:
	az = v
i:
	gh = m.G1
	if gh == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cM = 1
	gs = m.G1
	if gs == cM {
		f = bI
		g = c
		h = E
		i = d
		j = cM
		goto a
	}
	aD = cL
	goto R
bs:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 24
	fI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(u)))
	fK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = fJ
	ar = fO
	as = fK
	cE = fL
	bJ = fM
	cF = fN
	goto bt
c:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = aC
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = L
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 24
	cL = 0
	goto s
bu:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	K = fV
	goto bv
bw:
	fX = m.G0
	at = fX - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = as
	au = at + 16
	L = at
	goto bx
by:
	m.StepsLeft = b - 1
	fZ = Fn12511(m, aq, ar, au)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		aA = au
		aB = bJ
		aC = 0
		goto c
	}
	av = fZ
	goto bz
bA:
	aw = bJ
	goto bB
bC:
	if aw != 0 {
		v = av
		cK = aw
		goto bN
	}
	cH = 0
	goto bD
bF:
	bK = -1
	m.StepsLeft = b - 1
	f4 = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if f5 != 6 {
		az = bK
		goto i
	}
	if 9999 < uint32(N) {
		az = bK
		goto i
	}
	bL = bK
	goto bG
bH:
	m.StepsLeft = b - 1
	f7 = Fn12442(m, 0)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f8 = m.G1
	if f8 == cJ {
		aA = bL
		aB = N
		aC = cJ
		goto c
	}
	bM = f7
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	ax = N + 1
	goto bK
bL:
	m.StepsLeft = b - 1
	gb = Fn12511(m, aq, ar, L)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		aA = bM
		aB = ax
		aC = 2
		goto c
	}
	ay = gb
	goto bM
bO:
	m.StepsLeft = b - 1
	Fn6248(m, v)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		aA = v
		aB = cK
		aC = 3
		goto c
	}
	goto bP
bQ:
	m.G0 = L + 32
	cL = az
	goto s
S:
	O = E
	goto T
U:
	if O != 0 {
		k = aD
		aS = O
		goto ae
	}
	gv = *(*int32)(unsafe.Add(a, _consts[8]))
	p = gv
	goto V
W:
	bN = 0
	gx = m.G1
	if gx == 2 {
		goto bR
	}
	cN = bN
bS:
	gE = m.G1
	if gE == 2 {
		goto bT
	}
	cO = bN
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
	cQ = p
	P = cN
	cR = bN
bW:
	gM = m.G1
	if gM == 0 {
		goto bX
	}
bY:
	gN = m.G1
	cS = 0
	if base.B2i32(gN == cS)|base.B2i32(cO == cS) != 0 {
		goto bZ
	}
b0:
	gP = m.G1
	if gP != 0 {
		goto b1
	}
	cT = 1
b2:
	bO = cT
t:
	gQ = m.G1
	if gQ == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g1 = m.G1
	if g1 == 1 {
		f = p
		g = c
		h = O
		i = d
		j = 2
		goto a
	}
	aE = cV
	goto X
bR:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cN = gD
	goto bS
b4:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cU
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = P
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cU
	cV = 0
	goto u
bT:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cO = gK
	goto bU
bV:
	cP = p - 33
	cQ = cP
	P = 0
	cR = base.B2i32(15 < uint32(cP))
	goto bW
bX:
	if cR != 0 {
		bO = P
		goto t
	}
	if int32(1)<<(uint(cQ)%32)&33025 == 0 {
		bO = P
		goto t
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5757(m)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto b4
	}
	goto b0
b1:
	cT = P
	goto b2
b3:
	cV = bO
	goto u
Y:
	cW = base.B2i32(aE == 0)
	if aE == 0 {
		a6 = p
		cd = cW
		ce = d
		goto ax
	}
	bP = cW
	goto Z
aa:
	Q = 0
	g4 = m.G1
	if g4 == 2 {
		goto b5
	}
	aF = d
	aG = 67108868
	aH = Q
	cX = Q
	bQ = Q
	cY = Q
b6:
	hf = m.G1
	if hf == 2 {
		goto b7
	}
	R = Q
b8:
	hm = m.G1
	if hm == 0 {
		goto b9
	}
	aJ = cX
	S = cY
ca:
	ho = m.G1
	cZ = 0
	if base.B2i32(ho == cZ)|base.B2i32(R == cZ) != 0 {
		goto cb
	}
	aK = aJ
cc:
	hr = m.G1
	if hr != 0 {
		goto cd
	}
	aL = base.B2i32(aK != -1)
ce:
	hs = m.G1
	if hs == 0 {
		goto cf
	}
	c0 = aL
cg:
	c1 = aK
	T = c0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = m.G1
	if ht == 0 {
		goto ci
	}
	bS = c1
cj:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(R == 1) != 0 {
		goto ck
	}
	bT = bS
cl:
	hz = m.G1
	if hz == 0 {
		goto cm
	}
	aM = T
cn:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(R == 2) != 0 {
		goto co
	}
	aN = bT
cp:
	hD = m.G1
	if base.B2i32(hD == 0)&base.B2i32(aN == -1) != 0 {
		c1 = aN
		T = aM
		goto ch
	}
	y = aN
	c3 = aM
cq:
	hE = m.G1
	if base.B2i32(hE == 0)&base.B2i32(2 < uint32(y)) != 0 {
		aO = y
		goto j
	}
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(R == 3) != 0 {
		goto cr
	}
cs:
	aO = y
j:
	hH = m.G1
	if hH == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hR = m.G1
	if hR == 1 {
		f = p
		g = c
		h = bP
		i = d
		j = 3
		goto a
	}
	U = c4
	goto ab
b5:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 24
	g8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ha = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(x)+20))
	he = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aF = g9
	aG = he
	aH = ha
	cX = hb
	bQ = hc
	cY = hd
	goto b6
d:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = aR
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = S
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 24
	c4 = 0
	goto v
b7:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	R = hl
	goto b8
b9:
	hn = m.G0
	aI = hn - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = aH
	aJ = aI + 16
	S = aI
	goto ca
cb:
	m.StepsLeft = b - 1
	hp = Fn12511(m, aF, aG, aJ)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		aP = aJ
		aQ = bQ
		aR = 0
		goto d
	}
	aK = hp
	goto cc
cd:
	aL = bQ
	goto ce
cf:
	if aL != 0 {
		y = aK
		c3 = aL
		goto cq
	}
	c0 = 0
	goto cg
ci:
	bR = -1
	m.StepsLeft = b - 1
	hu = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if hv != 6 {
		aO = bR
		goto j
	}
	if 9999 < uint32(T) {
		aO = bR
		goto j
	}
	bS = bR
	goto cj
ck:
	m.StepsLeft = b - 1
	hx = Fn12442(m, 0)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hy = m.G1
	if hy == c2 {
		aP = bS
		aQ = T
		aR = c2
		goto d
	}
	bT = hx
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(S))) = aH
	aM = T + 1
	goto cn
co:
	m.StepsLeft = b - 1
	hB = Fn12511(m, aF, aG, S)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		aP = bT
		aQ = aM
		aR = 2
		goto d
	}
	aN = hB
	goto cp
cr:
	m.StepsLeft = b - 1
	Fn6248(m, y)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aP = y
		aQ = c3
		aR = 3
		goto d
	}
	goto cs
ct:
	m.G0 = S + 32
	c4 = aO
	goto v
ac:
	c5 = base.B2i32(U < 0)
	if U < 0 {
		dT = U
		cf = c
		cg = c5
		ch = d
		goto aD
	}
	c6 = c5
	goto ad
af:
	aT = 0
	hU = m.G1
	if hU == 2 {
		goto cu
	}
	l = k
	c7 = aT
	bU = aT
	c8 = aT
cv:
	h3 = m.G1
	if h3 == 2 {
		goto cw
	}
	bV = aT
cx:
	ia = m.G1
	if ia == 0 {
		goto cy
	}
	aV = c7
	V = c8
cz:
	ic = m.G1
	if ic == 0 {
		goto cA
	}
	bW = aV
	W = bU
cB:
	id = m.G1
	db = 0
	if base.B2i32(id == db)|base.B2i32(bV == db) != 0 {
		goto cC
	}
	aX = bW
cD:
	ih = m.G1
	if ih == 0 {
		goto cE
	}
	df = aX
	dg = W
cF:
	bX = df
	bY = dg
w:
	il = m.G1
	if il == 0 {
		goto cG
	}
	dh = bX
	di = bY
cH:
	im = m.G1
	if im == 0 {
		goto cI
	}
cJ:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bV == 1) != 0 {
		goto cK
	}
cL:
	ip = m.G1
	if ip == 0 {
		goto cM
	}
x:
	iz = m.G1
	if iz == 1 {
		f = k
		g = c
		h = aS
		i = d
		j = 4
		goto a
	}
	goto ag
cu:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 16
	hY = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	l = hZ
	c7 = h2
	bU = h0
	c8 = h1
	goto cv
y:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = dm
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = l
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = V
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 16
	goto x
cw:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	bV = h9
	goto cx
cy:
	ib = m.G0
	c9 = ib - 16
	m.G0 = c9
	aV = base.B2i32(l < 0)
	V = c9
	goto cz
cA:
	if aV != 0 {
		bX = aV
		bY = bU
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, _consts[101]))
	da = base.B2i32(uint32(l) <= uint32(aW))
	if uint32(l) <= uint32(aW) {
		bX = da
		bY = aW
		goto w
	}
	bW = da
	W = aW
	goto cB
cC:
	dc = 0
	m.StepsLeft = b - 1
	ie = Fn12418(m, l, 3, dc)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		dk = bW
		dl = W
		dm = dc
		goto y
	}
	aX = ie
	goto cD
cE:
	if aX == -1 {
		goto cN
	}
cO:
	dd = W
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = 28472344
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	if dd == A {
		goto cQ
	}
	de = A
cR:
	*(*int32)(unsafe.Add(a, _consts[101])) = de
	if uint32(A) < uint32(l) {
		dd = A
		goto cP
	}
	df = A
	dg = A
	goto cF
cN:
	m.StepsLeft = b - 1
	ii = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	if ij == 8 {
		dh = aX
		di = W
		goto cH
	}
	goto cO
cQ:
	de = l
	goto cR
cG:
	m.G0 = V + 16
	goto x
cI:
	*(*int32)(unsafe.Add(a, uint32(V))) = l
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5066(m, 25345126, V)
	a = m.M
	b = m.StepsLeft
	dj = 1
	io = m.G1
	if io == dj {
		dk = dh
		dl = di
		dm = dj
		goto y
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto ai
aj:
	m.StepsLeft = b - 1
	iC = Fn12418(m, k, 4, c)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = k
		g = c
		h = aS
		i = d
		j = 5
		goto a
	}
	bZ = iC
	goto ak
al:
	dn = 0
	do = base.B2i32(dn <= bZ)
	if do == dn {
		goto cS
	}
	dp = do
cT:
	b1 = dp
	goto am
cS:
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b0 != 58 {
		bj = k
		bk = c
		D = b0
		bl = d
		goto aJ
	}
	dp = b0
	goto cT
an:
	b2 = 0
	iG = m.G1
	if iG == 2 {
		goto cU
	}
	aZ = k
	dq = b2
	dr = b2
cV:
	iO = m.G1
	if iO == 2 {
		goto cW
	}
	ds = b2
cX:
	iV = m.G1
	if iV == 0 {
		goto cY
	}
	X = dq
	b4 = dr
cZ:
	iX = m.G1
	du = 0
	if base.B2i32(iX == du)|base.B2i32(ds == du) != 0 {
		goto c0
	}
	dv = aZ
c1:
	i0 = m.G1
	if i0 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jd = m.G1
	if jd == 1 {
		f = k
		g = c
		h = b1
		i = d
		j = 6
		goto a
	}
	n = dy
	goto ao
cU:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 12
	iK = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(b3)))
	iM = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aZ = iL
	dq = iN
	dr = iM
	goto cV
c3:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = X
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 12
	dy = 0
	goto z
cW:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	ds = iU
	goto cX
cY:
	iW = m.G0
	dt = iW - 144
	m.G0 = dt
	X = dt
	b4 = 0
	goto cZ
c0:
	m.StepsLeft = b - 1
	iY = Fn12427(m, aZ, X)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto c3
	}
	dv = iY
	goto c1
c2:
	if dv < 0 {
		a0 = b4
		goto k
	}
	dw = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(X)+24))
	dx = i1 & 61440
	if base.I32_popcnt(dx) == dw {
		goto c4
	}
	m.StepsLeft = b - 1
	i3 = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i3))) = 60
c5:
	a0 = 0
k:
	m.G0 = X + 144
	dy = a0
	goto z
c4:
	switch base.I32_ctz(dx) - 14 {
	case 0:
		goto c6
	case 1:
		a0 = dw
		goto k
	default:
	}
	a0 = -1
	goto k
c6:
	m.StepsLeft = b - 1
	i2 = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i2))) = 31
	goto c5
aq:
	dz = 0
	jg = m.G1
	if jg == 2 {
		goto c7
	}
	a2 = k
	B = 67108868
	C = d
	dA = dz
c8:
	jp = m.G1
	if jp == 2 {
		goto c9
	}
	dB = dz
da:
	jw = m.G1
	if jw == 0 {
		goto db
	}
	b8 = B
	b9 = dA
dc:
	jB = m.G1
	dG = 0
	if base.B2i32(jB == dG)|base.B2i32(dB == dG) != 0 {
		goto dd
	}
	dH = a2
de:
	jE = m.G1
	if jE == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jO = m.G1
	if jO == 1 {
		f = k
		g = c
		h = n
		i = d
		j = 7
		goto a
	}
	Y = dI
	goto ar
c7:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 16
	jk = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(a1)))
	jm = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = jl
	B = jo
	C = jm
	dA = jn
	goto c8
dg:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b9
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 16
	dI = 0
	goto A
c9:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	dB = jv
	goto da
db:
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[102]))
	if C == dC {
		b6 = dD
		goto B
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if jx != 45 {
		goto dh
	}
	jz = *(*int32)(unsafe.Add(a, _consts[103]))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if jA != 0 {
		goto di
	}
	dE = dD
dj:
	b6 = dE
B:
	b7 = B & 503316480
	if b7 != 335544320 {
		goto dk
	}
	a3 = 3
l:
	dF = int32(uint32(B) >> 4)
	b8 = a3 | (int32(uint32(B)>>5)&128 | (dF&2048 | B<<6&64) | dF&1024)
	b9 = b6
	goto dc
dh:
	jy = *(*int32)(unsafe.Add(a, _consts[103]))
	b6 = jy
	goto B
di:
	dE = jz
	goto dj
dk:
	if b7 == 268435456 {
		a3 = 2
		goto l
	}
	if b7 != 67108864 {
		a3 = dC
		goto l
	}
	a3 = 1
	goto l
dd:
	m.StepsLeft = b - 1
	jC = Fn6271(m, a2, b8, b9, C)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto dg
	}
	dH = jC
	goto de
df:
	dI = dH
	goto A
as:
	dJ = base.B2i32(0 <= n)
	if 0 <= n {
		a5 = Y
		cb = n
		cc = dJ
		goto o
	}
	ca = dJ
	goto at
au:
	m.StepsLeft = b - 1
	jR = Fn6268(m, Y, 3, 2)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		f = Y
		g = c
		h = n
		i = ca
		j = 8
		goto a
	}
	dK = jR
	goto av
aw:
	m.G0 = c + 16
	m.StepsLeft = b
	return a5
ay:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	if dL == 0 {
		goto dl
	}
	dN = dL
dm:
	if uint32(a6) <= 76 {
		goto dn
	}
	dO = 0
do:
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(dO<<1)+uint32(_consts[10]))))
	jX = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	m.StepsLeft = b - 1
	jY = Fn12560(m, jW+28445920, jX)
	a = m.M
	b = m.StepsLeft
	a7 = jY
	a8 = jV
	goto az
dl:
	dM = 28745412
	*(*int32)(unsafe.Add(a, _consts[9])) = dM
	dN = dM
	goto dm
dn:
	dO = a6
	goto do
aA:
	j0 = m.G1
	if j0 == 2 {
		goto dp
	}
	a9 = a8
	ba = a7
dq:
	j7 = m.G1
	if j7 == 2 {
		goto dr
	}
	Z = 0
ds:
	ke = m.G1
	dQ = 0
	if base.B2i32(ke == dQ)|base.B2i32(Z == dQ) != 0 {
		goto dt
	}
	q = ba
du:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(Z == 1) != 0 {
		goto dv
	}
dw:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(Z == 2) != 0 {
		goto dx
	}
dy:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(Z == 3) != 0 {
		goto dz
	}
dA:
	ko = m.G1
	if ko == 0 {
		goto dB
	}
dC:
	ky = m.G1
	if ky == 1 {
		f = a7
		g = a8
		h = cd
		i = ce
		j = 9
		goto a
	}
	goto aB
dp:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 8
	j4 = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	j6 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	a9 = j5
	ba = j6
	goto dq
e:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = bc
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = a9
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = bb
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 8
	goto dC
dr:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	Z = kd
	goto ds
dt:
	m.StepsLeft = b - 1
	kf = Fn9537(m, ba)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		bb = ba
		bc = 0
		goto e
	}
	q = kf
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5037(m, q, 25384179)
	a = m.M
	b = m.StepsLeft
	dR = 1
	ki = m.G1
	if ki == dR {
		bb = q
		bc = dR
		goto e
	}
	goto dw
dx:
	m.StepsLeft = b - 1
	kk = Fn9609(m, q, a9)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		bb = q
		bc = 2
		goto e
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn5159(m, a9, q)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		bb = q
		bc = 3
		goto e
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	kB = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	dU = *(*int32)(unsafe.Add(a, _consts[8]))
	dV = *(*int32)(unsafe.Add(a, _consts[9]))
	if dV == 0 {
		goto dD
	}
	dX = dV
dE:
	if uint32(dU) <= 76 {
		goto dF
	}
	dY = 0
dG:
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(dY<<1)+uint32(_consts[10]))))
	kD = *(*int32)(unsafe.Add(a, uint32(dX)+20))
	m.StepsLeft = b - 1
	kE = Fn12560(m, kC+28445920, kD)
	a = m.M
	b = m.StepsLeft
	bd = kB
	be = kE
	goto aF
dD:
	dW = 28745412
	*(*int32)(unsafe.Add(a, _consts[9])) = dW
	dX = dW
	goto dE
dF:
	dY = dU
	goto dG
aG:
	kG = m.G1
	if kG == 2 {
		goto dH
	}
	bf = bd
	bg = be
dI:
	kN = m.G1
	if kN == 2 {
		goto dJ
	}
	aa = 0
dK:
	kU = m.G1
	d0 = 0
	if base.B2i32(kU == d0)|base.B2i32(aa == d0) != 0 {
		goto dL
	}
	r = bg
dM:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(aa == 1) != 0 {
		goto dN
	}
dO:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(aa == 2) != 0 {
		goto dP
	}
dQ:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(aa == 3) != 0 {
		goto dR
	}
dS:
	k4 = m.G1
	if k4 == 0 {
		goto dT
	}
dU:
	le = m.G1
	if le == 1 {
		f = bd
		g = be
		h = cg
		i = ch
		j = 10
		goto a
	}
	goto aH
dH:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 8
	kK = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	kM = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	bf = kL
	bg = kM
	goto dI
f:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = bi
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bf
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = bh
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 8
	goto dU
dJ:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	aa = kT
	goto dK
dL:
	m.StepsLeft = b - 1
	kV = Fn9537(m, bg)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		bh = bg
		bi = 0
		goto f
	}
	r = kV
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn5037(m, r, 25384179)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	kY = m.G1
	if kY == d1 {
		bh = r
		bi = d1
		goto f
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	k0 = Fn9609(m, r, bf)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		bh = r
		bi = 2
		goto f
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn5159(m, bf, r)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		bh = r
		bi = 3
		goto f
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	lh = m.G1
	if lh == 2 {
		goto dV
	}
	bm = bj
dW:
	lo = m.G1
	if lo == 2 {
		goto dX
	}
	ci = 0
dY:
	lv = m.G1
	d3 = 0
	if base.B2i32(lv == d3)|base.B2i32(ci == d3) != 0 {
		goto dZ
	}
d0:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(ci == 1) != 0 {
		goto d1
	}
	cj = bm
d2:
	lA = m.G1
	if lA == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lL = m.G1
	if lL == 1 {
		f = bj
		g = bk
		h = D
		i = bl
		j = 11
		goto a
	}
	d7 = ck
	goto aL
dV:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	bm = ln
	goto dW
C:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = d5
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	d6 = 4
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + d6
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = bm
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + d6
	ck = 0
	goto m
dX:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	ci = lu
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn12529(m)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		d5 = 0
		goto C
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	ly = Fn12453(m, bm)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	lz = m.G1
	if lz == d4 {
		d5 = d4
		goto C
	}
	cj = ly
	goto d2
d3:
	if cj != 0 {
		*(*int32)(unsafe.Add(a, _consts[8])) = cj
		ck = -1
		goto m
	}
	ck = 0
	goto m
aM:
	lN = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	d8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if d8 == 0 {
		goto d4
	}
	ea = d8
d5:
	if uint32(D) <= 76 {
		goto d6
	}
	eb = 0
d7:
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[10]))))
	lP = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	m.StepsLeft = b - 1
	lQ = Fn12560(m, lO+28445920, lP)
	a = m.M
	b = m.StepsLeft
	bn = lN
	bo = lQ
	goto aN
d4:
	d9 = 28745412
	*(*int32)(unsafe.Add(a, _consts[9])) = d9
	ea = d9
	goto d5
d6:
	eb = D
	goto d7
aO:
	lS = m.G1
	if lS == 2 {
		goto d8
	}
	bp = bn
	bq = bo
d9:
	lZ = m.G1
	if lZ == 2 {
		goto ea
	}
	ab = 0
eb:
	l7 = m.G1
	ed = 0
	if base.B2i32(l7 == ed)|base.B2i32(ab == ed) != 0 {
		goto ec
	}
	s = bq
ed:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(ab == 1) != 0 {
		goto ee
	}
ef:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(ab == 2) != 0 {
		goto eg
	}
eh:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(ab == 3) != 0 {
		goto ei
	}
ej:
	mh = m.G1
	if mh == 0 {
		goto ek
	}
el:
	mr = m.G1
	if mr == 1 {
		f = bn
		g = bo
		h = D
		i = bl
		j = 12
		goto a
	}
	goto aP
d8:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 8
	lW = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(ec)))
	lY = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	bp = lX
	bq = lY
	goto d9
g:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = bs
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bp
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = br
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 8
	goto el
ea:
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	ab = l6
	goto eb
ec:
	m.StepsLeft = b - 1
	l8 = Fn9537(m, bq)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		br = bq
		bs = 0
		goto g
	}
	s = l8
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn5037(m, s, 25384179)
	a = m.M
	b = m.StepsLeft
	ee = 1
	mb = m.G1
	if mb == ee {
		br = s
		bs = ee
		goto g
	}
	goto ef
eg:
	m.StepsLeft = b - 1
	md = Fn9609(m, s, bp)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		br = s
		bs = 2
		goto g
	}
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn5159(m, bp, s)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		br = s
		bs = 3
		goto g
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	mu = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = mu
	goto aS
aT:
	mw = m.G1
	if mw == 2 {
		goto em
	}
	bv = bt
en:
	mD = m.G1
	if mD == 2 {
		goto eo
	}
	cm = 0
ep:
	mK = m.G1
	eh = 0
	if base.B2i32(mK == eh)|base.B2i32(cm == eh) != 0 {
		goto eq
	}
er:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(cm == 1) != 0 {
		goto es
	}
	cn = bv
et:
	mP = m.G1
	if mP == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m0 = m.G1
	if m0 == 1 {
		f = bt
		g = bu
		h = cl
		i = ac
		j = 13
		goto a
	}
	el = co
	goto aU
em:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	bv = mC
	goto en
D:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = ej
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	ek = 4
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + ek
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = bv
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + ek
	co = 0
	goto n
eo:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	cm = mJ
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn12529(m)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		ej = 0
		goto D
	}
	goto er
es:
	m.StepsLeft = b - 1
	mN = Fn12453(m, bv)
	a = m.M
	b = m.StepsLeft
	ei = 1
	mO = m.G1
	if mO == ei {
		ej = ei
		goto D
	}
	cn = mN
	goto et
eu:
	if cn != 0 {
		*(*int32)(unsafe.Add(a, _consts[8])) = cn
		co = -1
		goto n
	}
	co = 0
	goto n
aV:
	m2 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	em = *(*int32)(unsafe.Add(a, _consts[9]))
	if em == 0 {
		goto ev
	}
	eo = em
ew:
	if uint32(ac) <= 76 {
		goto ex
	}
	ep = 0
ey:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(ep<<1)+uint32(_consts[10]))))
	m4 = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	m.StepsLeft = b - 1
	m5 = Fn12560(m, m3+28445920, m4)
	a = m.M
	b = m.StepsLeft
	cp = m2
	cq = m5
	goto aW
ev:
	en = 28745412
	*(*int32)(unsafe.Add(a, _consts[9])) = en
	eo = en
	goto ew
ex:
	ep = ac
	goto ey
aX:
	m7 = m.G1
	if m7 == 2 {
		goto ez
	}
	bw = cp
	bx = cq
eA:
	ne = m.G1
	if ne == 2 {
		goto eB
	}
	ad = 0
eC:
	nl = m.G1
	er = 0
	if base.B2i32(nl == er)|base.B2i32(ad == er) != 0 {
		goto eD
	}
	t = bx
eE:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(ad == 1) != 0 {
		goto eF
	}
eG:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(ad == 2) != 0 {
		goto eH
	}
eI:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(ad == 3) != 0 {
		goto eJ
	}
eK:
	nv = m.G1
	if nv == 0 {
		goto eL
	}
eM:
	nF = m.G1
	if nF == 1 {
		f = cp
		g = cq
		h = cl
		i = ac
		j = 14
		goto a
	}
	goto aY
ez:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 8
	nb = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(eq)))
	nd = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bw = nc
	bx = nd
	goto eA
h:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = bz
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bw
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = by
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 8
	goto eM
eB:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	ad = nk
	goto eC
eD:
	m.StepsLeft = b - 1
	nm = Fn9537(m, bx)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		by = bx
		bz = 0
		goto h
	}
	t = nm
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn5037(m, t, 25384179)
	a = m.M
	b = m.StepsLeft
	es = 1
	np = m.G1
	if np == es {
		by = t
		bz = es
		goto h
	}
	goto eG
eH:
	m.StepsLeft = b - 1
	nr = Fn9609(m, t, bw)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		by = t
		bz = 2
		goto h
	}
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn5159(m, bw, t)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		by = t
		bz = 3
		goto h
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = 25182531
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
	bb = 25174738
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	goto u
e:
	if 7 < l1 {
		goto c
	}
	aJ = 99
	P = 25180462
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
	X = 25254485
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
	bb = 27861429
	goto H
v:
	z = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	h = 25367529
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
	bY = Fn10976(m)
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
	b2 = Fn11098(m, B)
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
	b7 = Fn5044(m, 0, C, D, h, f)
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
	cd = Fn10953(m, ai, aj, bi, ak)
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
func Fn9212(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = Fn7590(m, Q)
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
	bo = *(*int32)(unsafe.Add(a, _consts[104]))
	R = bo
	goto n
o:
	m.StepsLeft = b - 1
	bq = Fn7598(m, d, R)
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
	Fn9189(m, d, 4380, c)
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
		D = 28506244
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
	ax = 28507740
aC:
	D = ax
	goto b
aA:
	D = 28506240
	goto b
az:
	D = 28506236
	goto b
aB:
	ax = 28506172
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
	U = 27862220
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
	aE = Fn11093(m)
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
	bY = Fn5613(m, am, aj, ak, U)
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
	cf = Fn9422(m, V, 27862292, 0)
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
	if W == 27862220 {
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
	Fn5076(m, r, 27862220)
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
	H = base.B2i32(cp != 27862284)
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
	cs = Fn9219(m, e)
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
	Fn9256(m, e, d)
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
	Fn9189(m, e, 4380, c)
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
	if Y == 27862220 {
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
	Fn5076(m, I, 27862220)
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
	Fn9443(m, Z)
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
	Fn5077(m, c, 25185210)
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
	Fn5077(m, c, 25185210)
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
func Fn9237(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, _consts[104]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn7598(m, d, T)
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
	aC = base.B2i32(C == 27862220)
	if C == 27862220 {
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
	Fn5076(m, U, 27862220)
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
	if X == 27862220 {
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
	Fn5076(m, z, 27862220)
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
	if Z == 27862220 {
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
	Fn5076(m, G, 27862220)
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
	Fn9189(m, d, 4381, aa)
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
	bT = *(*int32)(unsafe.Add(a, _consts[62]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25185194, 0)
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
	Fn5077(m, B, 25185210)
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
	Fn5077(m, d, 25185210)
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
	Fn5077(m, av, 25185210)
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
func Fn9509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cP = Fn4561(m, V)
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
	cS = *(*int32)(unsafe.Add(a, _consts[45]))
	if cS <= a6 {
		aD = 0
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[46])))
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
	da = Fn4561(m, c)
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
	dh = Fn4561(m, c)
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
	dk = *(*int32)(unsafe.Add(a, _consts[45]))
	if dk <= bj {
		aE = 0
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bj<<4)+uint32(_consts[46])))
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
	dq = Fn9492(m, ad, z, ac)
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
	dy = Fn9492(m, af, ag, f)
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
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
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
	dG = Fn4561(m, c)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if dJ <= bA {
		aI = 0
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bA<<4)+uint32(_consts[46])))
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
		E = 28506244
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
	bB = 28507740
a5:
	E = bB
	goto b
a3:
	E = 28506240
	goto b
a2:
	E = 28506236
	goto b
a4:
	bB = 28506172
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
	dO = Fn9510(m, F, c)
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
	d7 = Fn4593(m, H, bI)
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
	ed = Fn4593(m, ao, aM)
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
	eP = Fn5755(m, aP)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, _consts[39]))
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
	b1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b1
	av = b1
	goto bw
bx:
	m.StepsLeft = b - 1
	eT = Fn5601(m, av, au, 5, O)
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
	b5 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b5
	aw = b5
	goto bC
bD:
	m.StepsLeft = b - 1
	eY = Fn5601(m, aw, au, 8197, 24)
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
	e2 = Fn5803(m, ax, x, ax, ax)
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
	fi = Fn9512(m, aW, 0, ar, J, ap, d, aq, az)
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
func Fn9906(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bV, bW, bX, bY, bZ, h, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var E, ak, aI, O, o, aJ, P, F, p, b9, ca, cb, cc, cd, ce, cf int32
	var l, cg, ch, aK, ci, aL, al, aM, cj, ck, Q, i, cl, cm, am, aN int32
	var cn, aO, co, cp, R, aP, aQ, aR, cq, aS, aT, S, an, cr, aU, T int32
	var cs, ct, cu, cv, cw, z, cx, cy, cz, cA, cB, cC, U, ao, ap, aq int32
	var ar, aV, cD, cE, cF, cG, cH, cI, cJ, aW, cK, cL, as, cM, aX, cN int32
	var cO, aY, cP, cQ, cR, cS, cT, cU, cV, A, cW, cX, cY, aZ, cZ, at int32
	var c0, c, au, a0, c1, a1, G, V, c2, a2, av, c3, a3, a4, W, c4 int32
	var a5, c5, c6, c7, c8, c9, da, db, e, dc, dd, de, df, dg, dh, di int32
	var aw, dj, a6, dk, a7, dl, X, dm, Y, dn, do, a8, a9, ba, Z, dp int32
	var bb, dq, dr, aa, ax, ds, bc, dt, du, H, dv, dw, ay, dx, bd, dy int32
	var dz, be, bf, dA, dB, dC, dD, dE, bg, dF, dG, dH, dI, dJ, bh, bi int32
	var dK, d, dL, bj, dM, az, bk, dN, aA, I, J, K, dO, f, dP, dQ int32
	var dR, aB, dS, ab, dT, bl, bm, bn, ac, n, bo, L, bp, dU, bq, dV int32
	var dW, dX, dY, aC, br, bs, aD, ad, dZ, d0, d1, aE, d2, bt, bu, bv int32
	var bw, bx, d3, by, bz, bA, N, j, bB, B, bC, d4, bD, d5, d6, d7 int32
	var d8, bE, bF, d9, ae, C, ea, bG, eb, ec, ed, ee, ef, bH, eg, eh int32
	var af, bI, ei, ej, ek, el, em, en, eo, bJ, ep, eq, ag, ah, er, bK int32
	var es, et, bL, eu, ev, ew, ex, ey, ez, eA, bM, eB, eC, eD, bN, eE int32
	var ai, eF, eG, eH, aF, eI, aG, bO, bP, bQ, bR, bS, eJ, eK, bT, eL int32
	var bU, aj, aH, eM, eN, eO, D, eP, q, r, s, t, u, v, w, x int32
	var y, eQ, eR, eS, eT, eU, eV, k, eW, eX, eY int32
	g = 0
	bV = m.G1
	if bV == 2 {
		goto k
	}
	E = l0
	ak = g
	aI = g
	O = g
	o = g
	aJ = g
	P = g
	F = g
	p = g
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	l = g
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = aI
	i = aJ
p:
	cl = m.G1
	if cl == 0 {
		goto q
	}
	S = ak
	an = Q
r:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(l == aU) != 0 {
		goto s
	}
	at = E
t:
	c0 = m.G1
	if c0 == 0 {
		D = at
		goto b
	}
	c = at
	au = S
	a0 = an
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	W = a0
w:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	d = P
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	I = au
	J = W
	K = O
A:
	dO = m.G1
	if dO == 0 {
		goto B
	}
	f = F
C:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	aB = J
E:
	dS = m.G1
	if dS != 0 {
		goto F
	}
	ab = base.B2i32(aB == 0)
G:
	dT = m.G1
	if dT == 0 {
		goto H
	}
	bm = I
	bn = K
	ac = p
I:
	n = bm
	bo = ab
	L = bn
	bp = o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if dU == 0 {
		goto K
	}
	aD = bo
	ad = bp
L:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
	aE = aD
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	bt = n
	bu = aE
	bv = L
	bw = ad
	bx = ac
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	bz = bt
	bA = bv
	N = bx
R:
	j = bz
	bB = bu
	B = bA
	bC = bw
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = m.G1
	if d4 == 0 {
		goto T
	}
	ae = bB
	C = bC
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	ai = ae
W:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
	aF = ai
Y:
	eI = m.G1
	if eI == 0 {
		goto Z
	}
	aG = j
	bO = aF
	bP = B
	bQ = C
	bR = f
	bS = N
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	aj = c
	aH = bP
ac:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
ae:
	eO = m.G1
	if eO == 0 {
		goto af
	}
	D = aj
b:
	eP = m.G1
	if eP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = b0
	ak = b8
	aI = b7
	O = b1
	o = b2
	aJ = b3
	P = b4
	F = b5
	p = b6
	goto l
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = x
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 36
	m.StepsLeft = b
	return 0
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	l = cf
	goto n
o:
	ch = m.G0
	aK = ch - 32
	m.G0 = aK
	ci = m.G0
	aL = 16
	al = ci - aL
	m.G0 = al
	m.StepsLeft = b - 1
	aM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aM
	cj = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	ck = Fn10781(m, cj)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + aL
	Q = base.B2i32(ck != 0)
	i = aK
	goto p
q:
	if Q != 0 {
		c = E
		au = ak
		a0 = Q
		goto u
	}
	cm = m.G0
	am = cm - 16
	m.G0 = am
	m.StepsLeft = b - 1
	aN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aN
	cn = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	aO = Fn10805(m, cn)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto ah
	}
	R = 0
ai:
	m.G0 = am + 16
	aP = 0
	aQ = base.B2i32(R&1 == aP)
	if aQ == aP {
		goto aj
	}
	m.StepsLeft = b - 1
	cq = Fn9954(m, R)
	a = m.M
	b = m.StepsLeft
	aS = aQ
	aT = cq
ak:
	S = aT
	an = aS
	goto r
ah:
	co = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+32)))
	R = cp
	goto ai
aj:
	aR = R << 8
	aS = aR
	aT = aR | 14
	goto ak
s:
	T = 0
	cs = m.G1
	if cs == 2 {
		goto al
	}
	U = E
	ao = S
	ap = T
	aq = T
	ar = 4648
	aV = T
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	aW = T
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	as = aV
aq:
	cM = m.G1
	aX = 0
	if base.B2i32(cM == aX)|base.B2i32(aW == aX) != 0 {
		goto ar
	}
	aY = U
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		q = E
		r = S
		s = an
		t = O
		u = o
		v = P
		w = F
		x = p
		y = 0
		goto a
	}
	at = aZ
	goto t
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+20))
	U = cx
	ao = cy
	ap = cz
	aq = cA
	ar = cB
	aV = cC
	goto am
au:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = as
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	aZ = 0
	goto f
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aW = cJ
	goto ao
ap:
	m.StepsLeft = b - 1
	cL = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	as = cL
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn4870(m, U, ao, ap, aq, ar, as)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto au
	}
	aY = cN
	goto as
at:
	aZ = aY
	goto f
v:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	G = c + 4
c:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if V == 0 {
		goto av
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if c2&8220 != 0 {
		goto aw
	}
	a3 = V
ax:
	a4 = a3
ay:
	W = a4
	goto w
g:
	switch c {
	case 0:
		G = 28506244
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if c&1 != 0 {
		goto aB
	}
	a1 = 28507740
aC:
	G = a1
	goto c
aA:
	G = 28506240
	goto c
az:
	G = 28506236
	goto c
aB:
	a1 = 28506172
	goto aC
av:
	a4 = 0
	goto ay
aw:
	a2 = V
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if c3&8220 != 0 {
		a2 = av
		goto aD
	}
	a3 = av
	goto ax
x:
	a5 = 0
	c5 = m.G1
	if c5 == 2 {
		goto aE
	}
	e = W
aF:
	dc = m.G1
	if dc == 2 {
		goto aG
	}
	aw = a5
aH:
	dj = m.G1
	if dj != 0 {
		goto aI
	}
	a6 = base.B2i32(e == 0)
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
aL:
	ds = m.G1
	bc = 0
	if base.B2i32(ds == bc)|base.B2i32(aw == bc) != 0 {
		goto aM
	}
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	H = e
d:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	ay = H
aQ:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 1
	dK = m.G1
	if dK == bi {
		q = c
		r = au
		s = W
		t = O
		u = o
		v = P
		w = F
		x = p
		y = bi
		goto a
	}
	d = bh
	goto y
aE:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	e = db
	goto aF
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bf
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bg
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = be
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + bg
	bh = 0
	goto h
aG:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aw = di
	goto aH
aI:
	a6 = a5
	goto aJ
aK:
	if a6 != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7&31 != 2 {
		goto e
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dl&32 == 0 {
		goto aU
	}
	a8 = e
	a9 = a7
aV:
	if a9&65536 != 0 {
		goto aW
	}
	ba = 96
aX:
	Z = *(*int32)(unsafe.Add(a, uint32(ba+a8)))
	dp = base.B2i32(Z == 2)
	if Z == 2 {
		H = dp
		goto d
	}
	bb = Z + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if dq&1 == 0 {
		goto aY
	}
	aa = bb
aZ:
	if aa == 0 {
		H = aa
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax == 2 {
		H = ax
		goto d
	}
	bh = ax
	goto h
e:
	goto aL
aU:
	X = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if dm&8223 != 8194 {
		H = X
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn7578(m, X)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(Y+94))))
	if dn&32 == 0 {
		X = Y
		goto a0
	}
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	a8 = Y
	a9 = do
	goto aV
aW:
	ba = 104
	goto aX
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = dr
	goto aZ
aM:
	m.StepsLeft = b - 1
	Fn5039(m, e, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		be = e
		bf = 0
		goto i
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dw = *(*int32)(unsafe.Add(a, _consts[61]))
	ay = dw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5036(m, ay, 25185877, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dy = m.G1
	if dy == bd {
		be = ay
		bf = bd
		goto i
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&1040384 != 0 {
		goto a1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = dM
a2:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk&8192 != 0 {
		goto a3
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = dN
a4:
	I = aA
	J = base.B2i32(az != aA)
	K = az
	goto A
a1:
	az = int32(uint32(bj)>>13) & 127
	goto a2
a3:
	aA = int32(uint32(bk)>>15) & 127
	goto a4
B:
	if J != 0 {
		aG = I
		bO = J
		bP = K
		bQ = o
		bR = F
		bS = p
		goto aa
	}
	f = c + 16
	goto C
D:
	m.StepsLeft = b - 1
	dQ = Fn8064(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		q = c
		r = I
		s = J
		t = K
		u = o
		v = d
		w = f
		x = p
		y = 2
		goto a
	}
	aB = dQ
	goto E
F:
	ab = aB
	goto G
H:
	if ab != 0 {
		bt = I
		bu = ab
		bv = K
		bw = o
		bx = p
		goto P
	}
	bl = 0
	bm = bl
	bn = bl
	ac = c + 20
	goto I
K:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&1040384 == 0 {
		goto a5
	}
	if uint32(int32(uint32(bq)>>13)&127) <= uint32(n) {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	dY = Fn3994(m, d, n)
	a = m.M
	b = m.StepsLeft
	aC = dY
	br = f
a6:
	bs = *(*int32)(unsafe.Add(a, uint32(br+L)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	aD = bs
	ad = aC
	goto L
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if dV <= n {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	dW = Fn3994(m, d, n)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	aC = dW
	br = dX
	goto a6
M:
	m.StepsLeft = b - 1
	d0 = Fn11035(m, 2, i)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		q = c
		r = n
		s = aD
		t = L
		u = ad
		v = d
		w = f
		x = ac
		y = 3
		goto a
	}
	aE = d0
	goto N
O:
	n = n + 1
	bo = aE
	L = L + 4
	bp = ad
	goto J
Q:
	by = 0
	bz = by
	bA = by
	N = c + 20
	goto R
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&1040384 == 0 {
		goto a7
	}
	if uint32(int32(uint32(bD)>>13)&127) <= uint32(j) {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	d8 = Fn3994(m, d, j)
	a = m.M
	b = m.StepsLeft
	bE = d8
	bF = f
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(bF+B)))
	ae = d9
	C = bE
	goto U
a7:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5 <= j {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	d6 = Fn3994(m, d, j)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	bE = d6
	bF = d7
	goto a8
V:
	bG = 0
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	af = ae
	bI = bG
ba:
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	bJ = bG
bc:
	ep = m.G1
	if ep == 0 {
		goto bd
	}
	ah = bI
be:
	er = m.G1
	bK = 0
	if base.B2i32(er == bK)|base.B2i32(bJ == bK) != 0 {
		goto bf
	}
	bL = af
bg:
	eu = m.G1
	if eu == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		q = c
		r = j
		s = ae
		t = B
		u = C
		v = d
		w = f
		x = N
		y = 4
		goto a
	}
	ai = bN
	goto W
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bH)))
	eh = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	af = eg
	bI = eh
	goto ba
bi:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = af
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ah
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	bN = 0
	goto j
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bJ = eo
	goto bc
bd:
	eq = m.G0
	ag = eq - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	ah = ag
	goto be
bf:
	m.StepsLeft = b - 1
	es = Fn3966(m, 2, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bi
	}
	bL = es
	goto bg
bh:
	m.G0 = ah + 16
	bN = bL
	goto j
X:
	m.StepsLeft = b - 1
	eG = Fn11033(m, ai)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		q = c
		r = j
		s = ai
		t = B
		u = C
		v = d
		w = f
		x = N
		y = 5
		goto a
	}
	aF = eG
	goto Y
Z:
	j = j + 1
	bB = aF
	B = B + 4
	bC = C
	goto S
ab:
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&1040384 != 0 {
		goto bj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bU = eL
bk:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bU
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aG
	aj = i + 16
	aH = eK
	goto ac
bj:
	bU = int32(uint32(bT)>>13) & 127
	goto bk
ad:
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25355192, aj)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		q = aj
		r = aG
		s = bO
		t = aH
		u = bQ
		v = d
		w = bR
		x = bS
		y = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = i + 32
	m.StepsLeft = b
	return D
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aI = base.B2i32(z == 27866256)
	if z == 27866256 {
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
	Fn5076(m, N, 27866256)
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
	bD = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bG = Fn5699(m, 8, 4)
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
	bZ = Fn7622(m, S, 7, 25170098, 3457)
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
	cg = Fn5699(m, D, 4)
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
	Fn5708(m, d)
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
	Fn5077(m, d, 25257544)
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
	cs = *(*int32)(unsafe.Add(a, _consts[59]))
	W = cs
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, W, 25279959, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	X = cx
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, X, 25279959, 0)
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
	cS = *(*int32)(unsafe.Add(a, _consts[62]))
	aB = cS
	aC = Y
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5036(m, aB, 25349837, aC)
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
func Fn10361(m *base.Module, l0 int32) int32 {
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
	if R == 27866816 {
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
	Fn5076(m, I, 27866816)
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
	Fn5077(m, n, 25267078)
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
	bU = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	bV = Fn7579(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	ah = bU
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25386320, G)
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
	cd = Fn10322(m, c)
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
	ch = Fn10340(m, c)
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
	cl = Fn10341(m, c)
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
	aU = *(*int32)(unsafe.Add(a, _consts[105]))
	cr = base.B2i32(o == aU)
	if o == aU {
		Y = cr
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[106]))
	aW = base.B2i32(o == aV)
	if o == aV {
		Y = aW
		goto d
	}
	aq = aW
	goto I
J:
	m.StepsLeft = b - 1
	ct = Fn10404(m, o, c)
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
	cA = Fn10322(m, c)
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
	cE = Fn10340(m, c)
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
	cI = Fn10341(m, c)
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
	cP = Fn10377(m, c)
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
	cT = Fn3966(m, 10, e)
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
func Fn10400(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, es, et, eu, ev, ew, Z, ex, ey, ez, eA, eB, bD, aj, O, al int32
	var P, eC, eD, eE, eF, eG, eH, eI, h, eJ, aA, eK, am, eL, eM, cz int32
	var aB, eN, eO, eP, eQ, eR, aC, eS, eT, eU, cA, cB, cC, eV, eW, eX int32
	var eY, eZ, e0, e1, bE, e2, e3, bF, cD, e4, aD, aE, bG, e5, cE, e6 int32
	var e7, Q, e8, bH, e9, fa, fb, cF, fc, fd, cG, cH, cI, fe, ff, fg int32
	var fh, fi, fj, aF, fk, fl, fm, cJ, fn, bI, fo, aG, fp, fq, aH, fr int32
	var fs, ft, fu, fv, aI, fw, fx, fy, cK, cL, cM, fz, fA, fB, fC, fD int32
	var fE, fF, bJ, fG, fH, bK, cN, fI, aJ, aK, bL, fJ, cO, fK, fL, R int32
	var fM, bM, fN, fO, fP, cP, fQ, fR, cQ, cR, cS, fS, fT, fU, fV, fW int32
	var fX, aL, fY, fZ, f0, cT, cU, f1, c, f2, aM, f3, f4, f5, f6, f7 int32
	var aN, f8, f9, ga, cV, cW, cX, gb, gc, gd, ge, gf, gg, gh, bN, gi int32
	var gj, bO, cY, gk, aO, aP, bP, gl, cZ, gm, gn, S, gp, bQ, gq, gr int32
	var gs, c0, gt, gu, c1, c2, c3, gv, gw, gx, gy, gz, gA, aQ, gB, gC int32
	var gD, c4, gE, E, gF, aR, gG, bR, c5, T, an, F, gH, gI, bS, gJ int32
	var gK, gL, gM, gN, bT, gO, gP, gQ, ao, c6, c7, gR, gS, gT, gU, gV int32
	var gW, gX, c8, gY, c9, gZ, aS, aT, g0, da, bU, g1, g2, aa, g3, bV int32
	var db, g4, dc, dd, g5, g6, g7, g8, g9, ha, bW, hb, hc, hd, de, he int32
	var bX, hf, aU, hg, ap, df, dg, aq, aV, aW, aX, hh, bY, hi, hj, hk int32
	var hl, hm, aY, hn, ho, hp, hq, i, U, dh, di, hr, hs, ht, hu, hv int32
	var hw, hx, ar, hy, hz, bZ, aZ, a0, hA, dj, dk, dl, b0, hB, dm, hC int32
	var hD, b1, hE, o, a1, hF, as, hG, hH, a2, hI, b2, hJ, hK, b3, hL int32
	var ab, hM, hN, hO, b4, hP, hQ, hR, dn, b5, hS, a3, a4, a5, a6, hT int32
	var hU, hV, hW, hX, hY, a7, hZ, h0, h1, do, h2, dp, e, ac, ad, ae int32
	var h3, h4, h5, h6, dq, dr, p, q, r, h7, ds, G, a8, h8, dt, du int32
	var dv, b6, h9, b7, ia, ib, ic, id, ie, a9, ig, ih, ii, ij, j, V int32
	var dw, dx, ik, il, im, in, io, ip, iq, at, ir, is, b8, ba, bb, it int32
	var dy, dz, dA, b9, iu, dB, iv, iw, ca, ix, s, bc, iy, au, iz, iA int32
	var bd, iB, cb, iC, iD, cc, iE, af, iF, iG, iH, cd, iI, iJ, iK, dC int32
	var ce, iL, be, bf, bg, bh, iM, iN, iO, iP, iQ, iR, bi, iS, iT, iU int32
	var dD, iV, f, iW, iX, dE, dF, iY, dG, dH, iZ, av, aw, bj, cf, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, bk, i8, i9, ja, jb, jc, jd, je, jf int32
	var dI, dJ, jg, jh, dK, ji, jj, jk, jl, jm, jn, dL, jo, jp, jq, jr int32
	var js, dM, jt, cg, ju, ag, ax, jv, bl, jw, jx, jy, jz, jA, bm, jB int32
	var jC, jD, dN, dO, dP, jE, jF, jG, jH, jI, jJ, jK, ch, jL, jM, ci int32
	var dQ, jN, bn, bo, cj, jO, dR, jP, jQ, W, jR, ck, jS, jT, jU, dS int32
	var jV, jW, dT, dU, dV, jX, jY, jZ, j0, j1, j2, bp, j3, j4, j5, dW int32
	var j6, X, j7, cl, j8, j9, ka, kb, kc, bq, kd, ke, kf, kg, k, Y int32
	var dX, dY, kh, ki, kj, kk, kl, km, kn, ay, ko, kp, cm, br, bs, kq int32
	var dZ, d0, d1, cn, kr, d2, ks, kt, co, ku, t, bt, kv, az, kw, kx int32
	var bu, ky, cp, kz, kA, cq, kB, ah, kC, kD, kE, cr, kF, kG, kH, d3 int32
	var cs, kI, bv, bw, bx, by, kJ, kK, kL, kM, kN, kO, bz, kP, kQ, kR int32
	var d4, kS, l, kT, kU, kV, kW, d5, u, H, I, J, K, kX, d6, d7 int32
	var d8, d9, ea, kY, eb, kZ, k0, k1, k2, k3, k4, k5, ec, k6, k7, k8 int32
	var k9, la, lb, lc, ed, ld, le, ct, lf, ee, ef, lg, lh, li, lj, lk int32
	var ll, lm, eg, ln, lo, lp, lq, lr, ls, lt, v, w, x, y, z, A int32
	var lu, lv, lw, lx, ly, lz, ai, lA, lB, lC int32
	var eh, lD, ei, ej, ek, bA, el, cu, em, en, d, eo, n, L, ep, B int64
	var lE, bB, bC, lF, cv, eq, g, lG, cw, lH, cx, C, lI, cy, N, er float64
	var D float64
	ak = 0
	eh = 0
	es = m.G1
	if es == 2 {
		goto K
	}
	bD = l0
	aj = ak
	ei = eh
	bB = float64(0)
	O = ak
	al = ak
	P = ak
L:
	eC = m.G1
	if eC == 2 {
		goto M
	}
	h = ak
N:
	eJ = m.G1
	if eJ == 0 {
		goto O
	}
	aA = bD
	bA = ei
	el = eh
P:
	eK = m.G1
	if eK == 0 {
		goto Q
	}
	am = aA
	d = bA
	eo = el
R:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	bC = bB
T:
	eM = m.G1
	cz = 0
	if base.B2i32(eM == cz)|base.B2i32(h == cz) != 0 {
		goto U
	}
	bI = am
V:
	fo = m.G1
	if fo == 0 {
		goto W
	}
	aG = bI
	eq = bC
X:
	fp = m.G1
	if fp != 0 {
		goto Y
	}
	g = base.F64_convert_i64_s(d)
Z:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	c = al
ab:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 2) != 0 {
		goto ac
	}
	E = aG
ad:
	gF = m.G1
	if gF != 0 {
		goto ae
	}
	aR = base.B2i32(E&c&1 == 0)
af:
	gG = m.G1
	if gG == 0 {
		goto ag
	}
	T = aR
	an = O
	F = P
ah:
	gH = m.G1
	if gH == 0 {
		goto ai
	}
aj:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	bX = E
al:
	hf = m.G1
	if hf == 0 {
		e = bX
		ac = T
		ad = an
		ae = F
		goto r
	}
	aU = bX
s:
	hg = m.G1
	if hg == 0 {
		goto am
	}
	aq = aU
	aV = T
	aW = an
	aX = F
t:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(h == 4) != 0 {
		goto an
	}
	dp = aq
ao:
	e = dp
	ac = aV
	ad = aW
	ae = aX
r:
	h3 = m.G1
	if h3 == 0 {
		goto ap
	}
	dq = e
	dr = ac
	n = d
	C = g
	p = ad
	q = c
	r = ae
aq:
	h7 = m.G1
	if h7 == 0 {
		goto ar
	}
	G = dq
	a8 = dr
as:
	h8 = m.G1
	if h8 == 0 {
		goto at
	}
	b6 = a8
au:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(h == 5) != 0 {
		goto av
	}
	f = G
aw:
	iW = m.G1
	if iW == 0 {
		goto ax
	}
	bj = f
	cf = b6
ay:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(h == 6) != 0 {
		goto az
	}
	cg = bj
aA:
	ju = m.G1
	if ju == 0 {
		goto aB
	}
	ag = cg
	ax = cf
k:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
	X = ax
aD:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
	l = ag
aF:
	kT = m.G1
	if kT == 0 {
		goto aG
	}
	d5 = l
aH:
	u = d5
	H = X
	L = n
	N = C
	I = p
	J = q
	K = r
b:
	kX = m.G1
	if kX == 0 {
		goto aI
	}
	d6 = u
	d7 = H
	ep = L
	er = N
	d8 = I
	d9 = J
	ea = K
aJ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	lt = m.G1
	if lt == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(Z)))
	lD = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	lE = *(*float64)(unsafe.Add(a, uint32(Z)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bD = ex
	aj = eB
	ei = lD
	bB = lE
	O = ey
	al = ez
	P = eA
	goto L
a:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = A
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = z
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 36
	m.StepsLeft = b
	return 0
M:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	h = eI
	goto N
O:
	ej = *(*int64)(unsafe.Add(a, uint32(bD)))
	ek = ej & 1
	aA = base.B2i32(ek == 0)
	bA = ej
	el = ek
	goto P
Q:
	if aA != 0 {
		dq = aA
		dr = aj
		n = bA
		C = bB
		p = O
		q = al
		r = P
		goto aq
	}
	cu = bA >> 1
	em = 1000000000
	en = base.I64_div_s(cu, em)
	am = base.B2i32(en*em != cu)
	d = cu
	eo = en
	goto R
S:
	if am != 0 {
		aG = am
		eq = bB
		goto X
	}
	bC = base.F64_convert_i64_s(eo)
	goto T
U:
	aB = 0
	eN = m.G1
	if eN == 2 {
		goto aN
	}
	cv = bC
	cA = aB
	cB = aB
	cC = aB
aO:
	eV = m.G1
	if eV == 2 {
		goto aP
	}
	bE = aB
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
	aD = cA
	aE = cB
	bG = cC
aS:
	e5 = m.G1
	cE = 0
	if base.B2i32(e5 == cE)|base.B2i32(bE == cE) != 0 {
		goto aT
	}
	Q = aD
aU:
	e8 = m.G1
	if e8 == 0 {
		goto aV
	}
	bH = aE
aW:
	e9 = m.G1
	if e9 == 0 {
		goto aX
	}
aY:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(bE == 1) != 0 {
		goto aZ
	}
c:
	fd = m.G1
	if fd == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fn = m.G1
	if fn == 1 {
		v = am
		w = aj
		B = d
		D = bC
		x = O
		y = al
		z = P
		A = 0
		goto a
	}
	bI = cJ
	goto V
aN:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	lF = *(*float64)(unsafe.Add(a, uint32(aC)))
	eS = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cv = lF
	cA = eU
	cB = eS
	cC = eT
	goto aO
v:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cI
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = cv
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = bG
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 20
	cJ = 0
	goto u
aP:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bE = e1
	goto aQ
aR:
	e3 = m.G0
	bF = e3 - 16
	m.G0 = bF
	m.StepsLeft = b - 1
	cD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cD
	e4 = *(*int32)(unsafe.Add(a, _consts[28]))
	aD = cD
	aE = e4
	bG = bF
	goto aS
aT:
	m.StepsLeft = b - 1
	e6 = Fn5601(m, aD, aE, 4, 20)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		cG = aD
		cH = aE
		cI = 0
		goto v
	}
	Q = e6
	goto aU
aV:
	*(*float64)(unsafe.Add(a, uint32(Q+12))) = cv
	bH = base.B2i32(Q == 0)
	goto aW
aX:
	if bH != 0 {
		goto c
	}
	if Q&3 != 0 {
		goto c
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if fa&8 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10560(m, Q)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fc = m.G1
	if fc == cF {
		cG = Q
		cH = bH
		cI = cF
		goto v
	}
	goto c
a0:
	m.G0 = bG + 16
	cJ = Q
	goto u
W:
	m.StepsLeft = b
	return bI
Y:
	g = eq
	goto Z
aa:
	aH = 0
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	cw = g
	cK = aH
	cL = aH
	cM = aH
a2:
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	bJ = aH
a4:
	fG = m.G1
	if fG == 0 {
		goto a5
	}
	aJ = cK
	aK = cL
	bL = cM
a6:
	fJ = m.G1
	cO = 0
	if base.B2i32(fJ == cO)|base.B2i32(bJ == cO) != 0 {
		goto a7
	}
	R = aJ
a8:
	fM = m.G1
	if fM == 0 {
		goto a9
	}
	bM = aK
ba:
	fN = m.G1
	if fN == 0 {
		goto bb
	}
bc:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bJ == 1) != 0 {
		goto bd
	}
d:
	fR = m.G1
	if fR == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cU = 1
	f1 = m.G1
	if f1 == cU {
		v = aG
		w = aj
		B = d
		D = g
		x = O
		y = al
		z = P
		A = cU
		goto a
	}
	c = cT
	goto ab
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 20
	fv = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fv)))
	lG = *(*float64)(unsafe.Add(a, uint32(aI)))
	fw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cw = lG
	cK = fy
	cL = fw
	cM = fx
	goto a2
x:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cS
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = cw
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bL
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 20
	cT = 0
	goto w
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bJ = fF
	goto a4
a5:
	fH = m.G0
	bK = fH - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	cN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = cN
	fI = *(*int32)(unsafe.Add(a, _consts[28]))
	aJ = cN
	aK = fI
	bL = bK
	goto a6
a7:
	m.StepsLeft = b - 1
	fK = Fn5601(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		cQ = aJ
		cR = aK
		cS = 0
		goto x
	}
	R = fK
	goto a8
a9:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = cw
	bM = base.B2i32(R == 0)
	goto ba
bb:
	if bM != 0 {
		goto d
	}
	if R&3 != 0 {
		goto d
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if fO&8 != 0 {
		goto d
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn10560(m, R)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fQ = m.G1
	if fQ == cP {
		cQ = R
		cR = bM
		cS = cP
		goto x
	}
	goto d
be:
	m.G0 = bL + 16
	cT = R
	goto w
ac:
	aM = 0
	f3 = m.G1
	if f3 == 2 {
		goto bf
	}
	cx = float64(1e+09)
	cV = aM
	cW = aM
	cX = aM
bg:
	gb = m.G1
	if gb == 2 {
		goto bh
	}
	bN = aM
bi:
	gi = m.G1
	if gi == 0 {
		goto bj
	}
	aO = cV
	aP = cW
	bP = cX
bk:
	gl = m.G1
	cZ = 0
	if base.B2i32(gl == cZ)|base.B2i32(bN == cZ) != 0 {
		goto bl
	}
	S = aO
bm:
	gp = m.G1
	if gp == 0 {
		goto bn
	}
	bQ = aP
bo:
	gq = m.G1
	if gq == 0 {
		goto bp
	}
bq:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(bN == 1) != 0 {
		goto br
	}
e:
	gu = m.G1
	if gu == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gE = m.G1
	if gE == 1 {
		v = aG
		w = aj
		B = d
		D = g
		x = O
		y = c
		z = P
		A = 2
		goto a
	}
	E = c4
	goto ad
bf:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 20
	f7 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f7)))
	lH = *(*float64)(unsafe.Add(a, uint32(aN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cx = lH
	cV = ga
	cW = f8
	cX = f9
	goto bg
z:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c3
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*float64)(unsafe.Add(a, uint32(aQ))) = cx
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bP
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	c4 = 0
	goto y
bh:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	bN = gh
	goto bi
bj:
	gj = m.G0
	bO = gj - 16
	m.G0 = bO
	m.StepsLeft = b - 1
	cY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = cY
	gk = *(*int32)(unsafe.Add(a, _consts[28]))
	aO = cY
	aP = gk
	bP = bO
	goto bk
bl:
	m.StepsLeft = b - 1
	gm = Fn5601(m, aO, aP, 4, 20)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		c1 = aO
		c2 = aP
		c3 = 0
		goto z
	}
	S = gm
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = cx
	bQ = base.B2i32(S == 0)
	goto bo
bp:
	if bQ != 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if gr&8 != 0 {
		goto e
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn10560(m, S)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gt = m.G1
	if gt == c0 {
		c1 = S
		c2 = bQ
		c3 = c0
		goto z
	}
	goto e
bs:
	m.G0 = bP + 16
	c4 = S
	goto y
ae:
	aR = aj
	goto af
ag:
	if aR != 0 {
		aq = E
		aV = aR
		aW = O
		aX = P
		goto t
	}
	bR = E >> 1
	if bR == 0 {
		d6 = E
		d7 = bR
		ep = d
		er = g
		d8 = O
		d9 = c
		ea = P
		goto aJ
	}
	c5 = c >> 1
	T = bR
	an = base.B2i32(c5 != -1073741824)
	F = c5
	goto ah
ai:
	if an != 0 {
		aU = E
		goto s
	}
	if T != -1 {
		aU = E
		goto s
	}
	goto aj
ak:
	bS = 0
	gJ = m.G1
	if gJ == 2 {
		goto bt
	}
	ao = 1073741824
	c6 = bS
	c7 = bS
bu:
	gR = m.G1
	if gR == 2 {
		goto bv
	}
	c8 = bS
bw:
	gY = m.G1
	if gY == 0 {
		goto bx
	}
	aS = c6
	aT = c7
by:
	g0 = m.G1
	da = 0
	if base.B2i32(g0 == da)|base.B2i32(c8 == da) != 0 {
		goto bz
	}
	aa = aS
bA:
	g3 = m.G1
	if g3 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	he = m.G1
	if he == 1 {
		v = E
		w = T
		B = d
		D = g
		x = an
		y = c
		z = F
		A = 3
		goto a
	}
	bX = de
	goto al
bt:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bT)))
	gP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ao = gO
	c6 = gP
	c7 = gQ
	goto bu
bC:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aT
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 12
	de = 0
	goto A
bv:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c8 = gX
	goto bw
bx:
	c9 = ao >> 31
	gZ = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = gZ
	aT = c9 ^ ao - c9
	goto by
bz:
	bU = 1
	m.StepsLeft = b - 1
	g1 = Fn4174(m, aS, bU, bU)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == bU {
		goto bC
	}
	aa = g1
	goto bA
bB:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV&16384 != 0 {
		goto bD
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = aT
	dc = bV
	dd = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = dd
	if ao < 0 {
		goto bF
	}
bG:
	de = aa
	goto A
bD:
	db = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	dc = db
	dd = aT
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc & -8193
	goto bG
am:
	ap = base.I32_div_s(F, T)
	df = base.B2i32(F != ap*T)
	if F != ap*T {
		aq = aU
		aV = df
		aW = ap
		aX = F
		goto t
	}
	dg = 1
	e = ap<<(uint(dg)%32) | dg
	ac = df
	ad = ap
	ae = F
	goto r
an:
	bY = 0
	hi = m.G1
	if hi == 2 {
		goto bH
	}
	i = c
	U = aq
	dh = bY
	di = bY
bI:
	hr = m.G1
	if hr == 2 {
		goto bJ
	}
	ar = bY
bK:
	hy = m.G1
	if hy == 0 {
		goto bL
	}
	aZ = dh
	a0 = di
bM:
	hA = m.G1
	if hA == 0 {
		goto bN
	}
	b0 = aZ
bO:
	hB = m.G1
	dm = 0
	if base.B2i32(hB == dm)|base.B2i32(ar == dm) != 0 {
		goto bP
	}
	b1 = U
bQ:
	hE = m.G1
	if hE == 0 {
		b5 = b1
		goto B
	}
	o = b1
	a1 = b0
l:
	hF = m.G1
	if hF != 0 {
		goto bR
	}
	as = base.B2i32(o == 0)
bS:
	hG = m.G1
	if hG == 0 {
		goto bT
	}
	a2 = o
bU:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ar == 1) != 0 {
		goto bV
	}
	b3 = a2
bW:
	hL = m.G1
	if hL == 0 {
		b5 = b3
		goto B
	}
	ab = b3
m:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ar == 2) != 0 {
		goto bX
	}
	b4 = i
bY:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ar == 3) != 0 {
		goto bZ
	}
	dn = ab
b0:
	b5 = dn
B:
	hS = m.G1
	if hS == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h2 = m.G1
	if h2 == 1 {
		v = aq
		w = aV
		B = d
		D = g
		x = aW
		y = c
		z = aX
		A = 4
		goto a
	}
	dp = do
	goto ao
bH:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(aY)))
	ho = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	i = hn
	U = hq
	dh = ho
	di = hp
	goto bI
f:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = a6
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	do = 0
	goto C
bJ:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ar = hx
	goto bK
bL:
	hz = m.G0
	bZ = hz - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = U
	aZ = base.B2i32(i == 0)
	a0 = bZ
	goto bM
bN:
	if aZ != 0 {
		o = U
		a1 = aZ
		goto l
	}
	dj = i & 3
	if dj != 0 {
		o = U
		a1 = dj
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	dl = base.B2i32(dk&31 != 14)
	if dk&31 != 14 {
		o = U
		a1 = dl
		goto l
	}
	b0 = dl
	goto bO
bP:
	m.StepsLeft = b - 1
	hC = Fn4484(m, i, U)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		a3 = i
		a4 = U
		a5 = b0
		a6 = 0
		goto f
	}
	b1 = hC
	goto bQ
bR:
	as = a1
	goto bS
bT:
	if as != 0 {
		ab = o
		goto m
	}
	if o&3 != 0 {
		ab = o
		goto m
	}
	hH = *(*int32)(unsafe.Add(a, uint32(o)))
	if hH&31 != 4 {
		ab = o
		goto m
	}
	a2 = a0 + 12
	goto bU
bV:
	b2 = 1
	m.StepsLeft = b - 1
	hJ = Fn10953(m, i, 3729, b2, a2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == b2 {
		a3 = i
		a4 = a2
		a5 = as
		a6 = b2
		goto f
	}
	b3 = hJ
	goto bW
bX:
	m.StepsLeft = b - 1
	hN = Fn7620(m, i, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		a3 = i
		a4 = ab
		a5 = as
		a6 = 2
		goto f
	}
	b4 = hN
	goto bY
bZ:
	m.StepsLeft = b - 1
	hQ = Fn8627(m, b4, ab)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		a3 = b4
		a4 = ab
		a5 = as
		a6 = 3
		goto f
	}
	dn = hQ
	goto b0
b1:
	m.G0 = a0 + 16
	do = b5
	goto C
ap:
	if e == 0 {
		u = e
		H = ac
		L = d
		N = g
		I = ad
		J = c
		K = ae
		goto b
	}
	if e&3 != 0 {
		u = e
		H = ac
		L = d
		N = g
		I = ad
		J = c
		K = ae
		goto b
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h4&31 != 15 {
		u = e
		H = ac
		L = d
		N = g
		I = ad
		J = c
		K = ae
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if h5 != 3 {
		u = e
		H = ac
		L = d
		N = g
		I = ad
		J = c
		K = ae
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return h6
ar:
	ds = base.I32_wrap_i64(n)
	G = ds
	a8 = base.B2i32(ds == 0)
	goto as
at:
	if a8 != 0 {
		ag = G
		ax = a8
		goto k
	}
	dt = G & 2
	if dt != 0 {
		ag = G
		ax = dt
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	dv = base.B2i32(du&31 != 15)
	if du&31 != 15 {
		ag = G
		ax = dv
		goto k
	}
	b6 = dv
	goto au
av:
	b7 = 0
	ia = m.G1
	if ia == 2 {
		goto b2
	}
	j = G
	V = 2000000001
	dw = b7
	dx = b7
b3:
	ik = m.G1
	if ik == 2 {
		goto b4
	}
	at = b7
b5:
	ir = m.G1
	if ir == 0 {
		goto b6
	}
	ba = dw
	bb = dx
b7:
	it = m.G1
	if it == 0 {
		goto b8
	}
	b9 = ba
b9:
	iu = m.G1
	dB = 0
	if base.B2i32(iu == dB)|base.B2i32(at == dB) != 0 {
		goto ca
	}
	ca = V
cb:
	ix = m.G1
	if ix == 0 {
		ce = ca
		goto D
	}
	s = ca
	bc = b9
n:
	iy = m.G1
	if iy != 0 {
		goto cc
	}
	au = base.B2i32(s == 0)
cd:
	iz = m.G1
	if iz == 0 {
		goto ce
	}
	bd = s
cf:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(at == 1) != 0 {
		goto cg
	}
	cc = bd
ch:
	iE = m.G1
	if iE == 0 {
		ce = cc
		goto D
	}
	af = cc
o:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(at == 2) != 0 {
		goto ci
	}
	cd = j
cj:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(at == 3) != 0 {
		goto ck
	}
	dC = af
cl:
	ce = dC
D:
	iL = m.G1
	if iL == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	iV = m.G1
	if iV == 1 {
		v = G
		w = b6
		B = n
		D = C
		x = p
		y = q
		z = r
		A = 5
		goto a
	}
	f = dD
	goto aw
b2:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 16
	ie = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	ih = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	j = ig
	V = ij
	dw = ih
	dx = ii
	goto b3
g:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bh
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bb
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	dD = 0
	goto E
b4:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	at = iq
	goto b5
b6:
	is = m.G0
	b8 = is - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = V
	ba = base.B2i32(j == 0)
	bb = b8
	goto b7
b8:
	if ba != 0 {
		s = V
		bc = ba
		goto n
	}
	dy = j & 3
	if dy != 0 {
		s = V
		bc = dy
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	dA = base.B2i32(dz&31 != 14)
	if dz&31 != 14 {
		s = V
		bc = dA
		goto n
	}
	b9 = dA
	goto b9
ca:
	m.StepsLeft = b - 1
	iv = Fn4484(m, j, V)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		be = j
		bf = V
		bg = b9
		bh = 0
		goto g
	}
	ca = iv
	goto cb
cc:
	au = bc
	goto cd
ce:
	if au != 0 {
		af = s
		goto o
	}
	if s&3 != 0 {
		af = s
		goto o
	}
	iA = *(*int32)(unsafe.Add(a, uint32(s)))
	if iA&31 != 4 {
		af = s
		goto o
	}
	bd = bb + 12
	goto cf
cg:
	cb = 1
	m.StepsLeft = b - 1
	iC = Fn10953(m, j, 3729, cb, bd)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == cb {
		be = j
		bf = bd
		bg = au
		bh = cb
		goto g
	}
	cc = iC
	goto ch
ci:
	m.StepsLeft = b - 1
	iG = Fn7620(m, j, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		be = j
		bf = af
		bg = au
		bh = 2
		goto g
	}
	cd = iG
	goto cj
ck:
	m.StepsLeft = b - 1
	iJ = Fn8627(m, cd, af)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		be = cd
		bf = af
		bg = au
		bh = 3
		goto g
	}
	dC = iJ
	goto cl
cm:
	m.G0 = bb + 16
	dD = ce
	goto E
ax:
	iX = base.B2i32(f == 0)
	if f == 0 {
		av = f
		aw = iX
		goto h
	}
	dE = f & 3
	if dE != 0 {
		av = f
		aw = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	iY = base.B2i32(dF&31 != 15)
	if dF&31 != 15 {
		av = f
		aw = iY
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dH = base.B2i32(dG != 3)
	if dG != 3 {
		av = f
		aw = dH
		goto h
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	av = iZ
	aw = dH
h:
	bj = av
	cf = aw
	goto ay
az:
	i1 = m.G1
	if i1 == 2 {
		goto cn
	}
	bk = bj
co:
	i8 = m.G1
	i9 = m.G1
	if i9 == 2 {
		goto cp
	}
	dI = 0
cq:
	if base.B2i32(i8 == 0)|base.B2i32(dI == 0) != 0 {
		goto cr
	}
	dK = bk
cs:
	ji = m.G1
	if ji == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jt = m.G1
	if jt == 1 {
		v = bj
		w = cf
		B = n
		D = C
		x = p
		y = q
		z = r
		A = 6
		goto a
	}
	cg = dM
	goto aA
cn:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	bk = i7
	goto co
cu:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + dL
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = bk
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dL
	dM = 0
	goto F
cp:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dI = jf
	goto cq
cr:
	dJ = 1
	m.StepsLeft = b - 1
	jg = Fn7641(m, bk, dJ)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == dJ {
		goto cu
	}
	dK = jg
	goto cs
ct:
	dM = dK
	goto F
aB:
	m.StepsLeft = b
	return cg
aC:
	bl = 0
	jw = m.G1
	if jw == 2 {
		goto cv
	}
	cy = float64(1e+09)
	dN = bl
	dO = bl
	dP = bl
cw:
	jE = m.G1
	if jE == 2 {
		goto cx
	}
	ch = bl
cy:
	jL = m.G1
	if jL == 0 {
		goto cz
	}
	bn = dN
	bo = dO
	cj = dP
cA:
	jO = m.G1
	dR = 0
	if base.B2i32(jO == dR)|base.B2i32(ch == dR) != 0 {
		goto cB
	}
	W = bn
cC:
	jR = m.G1
	if jR == 0 {
		goto cD
	}
	ck = bo
cE:
	jS = m.G1
	if jS == 0 {
		goto cF
	}
cG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(ch == 1) != 0 {
		goto cH
	}
i:
	jW = m.G1
	if jW == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j6 = m.G1
	if j6 == 1 {
		v = ag
		w = ax
		B = n
		D = C
		x = p
		y = q
		z = r
		A = 7
		goto a
	}
	X = dW
	goto aD
cv:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 20
	jA = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jA)))
	lI = *(*float64)(unsafe.Add(a, uint32(bm)))
	jB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	cy = lI
	dN = jD
	dO = jB
	dP = jC
	goto cw
H:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = dV
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*float64)(unsafe.Add(a, uint32(bp))) = cy
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = cj
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 20
	dW = 0
	goto G
cx:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ch = jK
	goto cy
cz:
	jM = m.G0
	ci = jM - 16
	m.G0 = ci
	m.StepsLeft = b - 1
	dQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = dQ
	jN = *(*int32)(unsafe.Add(a, _consts[28]))
	bn = dQ
	bo = jN
	cj = ci
	goto cA
cB:
	m.StepsLeft = b - 1
	jP = Fn5601(m, bn, bo, 4, 20)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		dT = bn
		dU = bo
		dV = 0
		goto H
	}
	W = jP
	goto cC
cD:
	*(*float64)(unsafe.Add(a, uint32(W+12))) = cy
	ck = base.B2i32(W == 0)
	goto cE
cF:
	if ck != 0 {
		goto i
	}
	if W&3 != 0 {
		goto i
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if jT&8 != 0 {
		goto i
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn10560(m, W)
	a = m.M
	b = m.StepsLeft
	dS = 1
	jV = m.G1
	if jV == dS {
		dT = W
		dU = ck
		dV = dS
		goto H
	}
	goto i
cI:
	m.G0 = cj + 16
	dW = W
	goto G
aE:
	cl = 0
	j8 = m.G1
	if j8 == 2 {
		goto cJ
	}
	k = ag
	Y = X
	dX = cl
	dY = cl
cK:
	kh = m.G1
	if kh == 2 {
		goto cL
	}
	ay = cl
cM:
	ko = m.G1
	if ko == 0 {
		goto cN
	}
	br = dX
	bs = dY
cO:
	kq = m.G1
	if kq == 0 {
		goto cP
	}
	cn = br
cQ:
	kr = m.G1
	d2 = 0
	if base.B2i32(kr == d2)|base.B2i32(ay == d2) != 0 {
		goto cR
	}
	co = Y
cS:
	ku = m.G1
	if ku == 0 {
		cs = co
		goto I
	}
	t = co
	bt = cn
p:
	kv = m.G1
	if kv != 0 {
		goto cT
	}
	az = base.B2i32(t == 0)
cU:
	kw = m.G1
	if kw == 0 {
		goto cV
	}
	bu = t
cW:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(ay == 1) != 0 {
		goto cX
	}
	cq = bu
cY:
	kB = m.G1
	if kB == 0 {
		cs = cq
		goto I
	}
	ah = cq
q:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(ay == 2) != 0 {
		goto cZ
	}
	cr = k
c0:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(ay == 3) != 0 {
		goto c1
	}
	d3 = ah
c2:
	cs = d3
I:
	kI = m.G1
	if kI == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kS = m.G1
	if kS == 1 {
		v = ag
		w = X
		B = n
		D = C
		x = p
		y = q
		z = r
		A = 8
		goto a
	}
	l = d4
	goto aF
cJ:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 16
	kc = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(bq)))
	ke = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	k = kd
	Y = kg
	dX = ke
	dY = kf
	goto cK
j:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = by
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bs
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 16
	d4 = 0
	goto J
cL:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ay = kn
	goto cM
cN:
	kp = m.G0
	cm = kp - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = Y
	br = base.B2i32(k == 0)
	bs = cm
	goto cO
cP:
	if br != 0 {
		t = Y
		bt = br
		goto p
	}
	dZ = k & 3
	if dZ != 0 {
		t = Y
		bt = dZ
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	d1 = base.B2i32(d0&31 != 14)
	if d0&31 != 14 {
		t = Y
		bt = d1
		goto p
	}
	cn = d1
	goto cQ
cR:
	m.StepsLeft = b - 1
	ks = Fn4484(m, k, Y)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bv = k
		bw = Y
		bx = cn
		by = 0
		goto j
	}
	co = ks
	goto cS
cT:
	az = bt
	goto cU
cV:
	if az != 0 {
		ah = t
		goto q
	}
	if t&3 != 0 {
		ah = t
		goto q
	}
	kx = *(*int32)(unsafe.Add(a, uint32(t)))
	if kx&31 != 4 {
		ah = t
		goto q
	}
	bu = bs + 12
	goto cW
cX:
	cp = 1
	m.StepsLeft = b - 1
	kz = Fn10953(m, k, 3729, cp, bu)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == cp {
		bv = k
		bw = bu
		bx = az
		by = cp
		goto j
	}
	cq = kz
	goto cY
cZ:
	m.StepsLeft = b - 1
	kD = Fn7620(m, k, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		bv = k
		bw = ah
		bx = az
		by = 2
		goto j
	}
	cr = kD
	goto c0
c1:
	m.StepsLeft = b - 1
	kG = Fn8627(m, cr, ah)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bv = cr
		bw = ah
		bx = az
		by = 3
		goto j
	}
	d3 = kG
	goto c2
c3:
	m.G0 = bs + 16
	d4 = cs
	goto J
aG:
	if l == 0 {
		u = l
		H = X
		L = n
		N = C
		I = p
		J = q
		K = r
		goto b
	}
	if l&3 != 0 {
		u = l
		H = X
		L = n
		N = C
		I = p
		J = q
		K = r
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l)))
	if kU&31 != 15 {
		u = l
		H = X
		L = n
		N = C
		I = p
		J = q
		K = r
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if kV != 3 {
		u = l
		H = X
		L = n
		N = C
		I = p
		J = q
		K = r
		goto b
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d5 = kW
	goto aH
aI:
	m.StepsLeft = b
	return u
aK:
	eb = 0
	kZ = m.G1
	if kZ == 2 {
		goto c4
	}
	ec = eb
c5:
	k6 = m.G1
	if k6 == 2 {
		goto c6
	}
	ed = eb
c7:
	ld = m.G1
	if ld == 0 {
		goto c8
	}
	ct = ec
c9:
	lf = m.G1
	ee = 0
	if base.B2i32(lf == ee)|base.B2i32(ed == ee) != 0 {
		goto da
	}
db:
	lh = m.G1
	if lh == 0 {
		goto dc
	}
dd:
	ls = m.G1
	if ls == 1 {
		v = d6
		w = d7
		B = ep
		D = er
		x = d8
		y = d9
		z = ea
		A = 9
		goto a
	}
	goto aL
c4:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	ec = k5
	goto c5
de:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ef
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	eg = 4
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + eg
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = ct
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + eg
	goto dd
c6:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ed = lc
	goto c7
c8:
	le = *(*int32)(unsafe.Add(a, _consts[26]))
	ct = le
	goto c9
da:
	ef = 0
	m.StepsLeft = b - 1
	Fn5036(m, ct, 25341776, ef)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		goto de
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10430(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aL == t {
		goto i
	}
j:
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(N-67908586878892801) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[8])) = 61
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
	aG = Fn12556(m, b)
	a = m.M
	c = m.StepsLeft
	P = f + -16
	Q = f + -12
	R = f + -8
	m.StepsLeft = c - 1
	Fn12550(m, aG, 1, P, Q, f+-52, R)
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
	Fn12550(m, O, U, P, Q, f+-52, R)
	a = m.M
	c = m.StepsLeft
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	m.StepsLeft = c - 1
	aQ = Fn12549(m, O+a8, f+-48)
	a = m.M
	c = m.StepsLeft
	if U <= aQ {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 61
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
	ay = 27868552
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
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = 25327022
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 0
	L = l1
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return L
i:
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aM)
	goto j
k:
	u = 0
	m.StepsLeft = c - 1
	Fn12550(m, N, u, l1+32, l1+36, u, l1+40)
	a = m.M
	c = m.StepsLeft
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	aN = Fn12549(m, N+a1, l1)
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
	D = 27868564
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
	am = 27868552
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
	G = 27868564
	H = 364
	goto f
F:
	G = 27868552
	H = 365
	goto f
G:
	ay = 27868564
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
func Fn10816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[48]))
	if bC != 0 {
		goto k
	}
	bD = m.G0
	Y = 16
	Z = bD - Y
	m.G0 = Z
	m.StepsLeft = b - 1
	aB = Fn11093(m)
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
	aE = Fn11093(m)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[35]))
	A = b3
	B = aL
	goto aa
ab:
	if A == 0 {
		goto ah
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b5 == 0 {
		ac = A
		goto l
	}
	m.StepsLeft = b - 1
	aM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aM
	C = aM
	goto ac
ah:
	ac = 28490368
	goto l
ad:
	m.StepsLeft = b - 1
	b7 = Fn11147(m, C)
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
	cn = Fn10819(m, d, g)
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
	cu = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn5606(m, c, f)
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
	c0 = Fn4301(m)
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
	c5 = Fn10626(m, o, i)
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
	Fn10627(m, o, v, 0, ar, as, at)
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
func Fn11056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, bD, bE, T int32
	var c, aL, aM, aN, aO, aP, aQ, bF, bG, bH, bI, bJ, bK, bL, x, bM int32
	var bN, aR, aj, ak, aS, aT, aU, aV, I, y, aW, z, d, k, g, bO int32
	var aX, bP, al, aY, U, A, am, V, bQ, aZ, bR, an, a0, l, a1, ao int32
	var bS, ap, B, a2, a3, a4, aq, C, ar, bT, as, W, bU, a5, bV, a6 int32
	var bW, at, bX, a7, q, J, bY, a8, bZ, b0, X, b1, a9, b2, b3, h int32
	var Y, Z, aa, ab, ac, ad, au, av, f, b4, ba, aw, ax, b5, b6, e int32
	var b7, ae, b8, b9, bb, ca, cb, cc, n, cd, bc, ce, ay, cf, bd, o int32
	var K, be, cg, az, bf, af, r, aA, aB, ag, aC, ch, L, ci, cj, aD int32
	var ck, s, t, u, v, w, cl, bg, cm, cn, co, cp, cq, bh, cr, cs int32
	var aE, ah, ct, cu, cv, cw, cx, cy, cz, bi, cA, cB, bj, cC, bk, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, bl, cL, cM, cN, cO, cP, D, E, F int32
	var G, H, cQ, bm, bn, cR, cS, cT, cU, cV, aF, cW, cX, cY, ai, aG int32
	var aH, cZ, c0, c1, c2, c3, c4, c5, aI, c6, bo, c7, c8, aJ, c9, bp int32
	var da, db, bq, br, dc, dd, de, df, dg, dh, aK, di, dj, dk, dl, dm int32
	var N, O, P, Q, R, S, dn, do, dp, dq, dr, ds, p, dt, du, dv int32
	var dw int64
	i = 0
	bs = m.G1
	if bs == 2 {
		goto k
	}
	T = l0
	c = l1
	aL = i
	aM = i
	aN = i
	aO = i
	aP = i
	aQ = i
l:
	bF = m.G1
	if bF == 2 {
		goto m
	}
	x = i
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	I = aL
	y = aM
	aW = i
	z = aN
	d = aO
	k = aP
	g = aQ
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	ad = I
	au = y
	av = d
	f = g
r:
	b4 = m.G1
	ba = 0
	if base.B2i32(b4 == ba)|base.B2i32(x == ba) != 0 {
		goto s
	}
	e = av
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	ae = au
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
e:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	aB = c
	ag = ad
	aC = ae
A:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 2) != 0 {
		goto B
	}
	aD = ag
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	s = aB
	t = aD
	u = aC
	v = e
	w = f
b:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(x == 3) != 0 {
		goto E
	}
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	D = s
	E = t
	F = u
	G = v
	H = w
c:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(x == 4) != 0 {
		goto H
	}
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	T = bx
	c = by
	aL = bz
	aM = bA
	aN = bE
	aO = bB
	aP = bC
	aQ = bD
	goto l
d:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = S
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 32
	m.StepsLeft = b
	return 0
m:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	x = bL
	goto n
o:
	bN = m.G0
	aR = 16
	aj = bN - aR
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	aS = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+aR)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aU & 2147418113
	I = base.B2i32(aV == 858980353)
	y = aV
	aW = aS
	z = ak
	d = aT
	k = aj
	g = aU
	goto p
q:
	if I != 0 {
		s = c
		t = I
		u = y
		v = d
		w = g
		goto b
	}
	if y == 1145307137 {
		s = c
		t = I
		u = y
		v = d
		w = g
		goto b
	}
	if g&2 == 0 {
		goto K
	}
	U = d
	A = y
L:
	if A == 858980353 {
		s = c
		t = U
		u = A
		v = d
		w = g
		goto b
	}
	if A == 1145307137 {
		s = c
		t = U
		u = A
		v = d
		w = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(U-4)))
	if am&3 != 1 {
		s = c
		t = am
		u = A
		v = d
		w = g
		goto b
	}
	V = am & -4
	bQ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bQ
	dw = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dw
	aZ = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aZ != 0 {
		aq = V
		C = aZ
		ar = d
		goto i
	}
	bR = base.B2i32(g&128 == 0)
	if g&128 == 0 {
		aq = bR
		C = d
		ar = d
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	a0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	l = aW + 44
	a1 = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	bS = base.B2i32(uint32(an+a0<<2) <= uint32(l-16))
	if uint32(an+a0<<2) <= uint32(l-16) {
		Z = l
		aa = bS
		ab = a1
		ac = ao
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	if B&128 != 0 {
		goto N
	}
	a4 = base.B2i32(l == 16)
	if l == 16 {
		Z = a4
		aa = ap
		ab = B
		ac = ao
		goto f
	}
	aq = a4
	C = ap
	ar = B
i:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bT&2 == 0 {
		goto O
	}
	a7 = C
P:
	q = 0
	J = *(*int32)(unsafe.Add(a, uint32(a7-8)))
	if J == q {
		h = q
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	switch int32(uint32(bY)>>12)&31 - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		h = q
	case 5:
		goto S
	}
a:
	Y = h
g:
	Z = aq
	aa = C
	ab = ar
	ac = Y
f:
	ad = Z
	au = aa
	av = ab
	f = ac
	goto r
K:
	aX = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	al = bP & -4
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if aY&2 == 0 {
		aX = al
		goto T
	}
	U = al
	A = aY & 2147418113
	goto L
N:
	a2 = l + 28
	a3 = B & 2048
	if a3 != 0 {
		l = a2
		a1 = B
		goto M
	}
	Z = a2
	aa = a3
	ab = B
	ac = ao
	goto f
O:
	as = C
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(as-8)))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	switch int32(uint32(bU)>>12)&31 - 1 {
	case 0:
		h = W
		goto a
	default:
	case 5:
		goto V
	}
h:
	bW = *(*int32)(unsafe.Add(a, uint32(as-4)))
	at = bW & -4
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bX&2 == 0 {
		as = at
		goto U
	}
	a7 = at
	goto P
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if bV&15 != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if a6 != 0 {
		h = a6
		goto a
	}
	goto h
R:
	X = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if X == 0 {
		h = q
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	switch int32(uint32(b1)>>12)&31 - 1 {
	case 0:
		goto W
	default:
		h = q
		goto a
	case 5:
		goto X
	}
Q:
	Y = J
	goto g
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if bZ&15 != 0 {
		h = q
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	Y = b0
	goto g
W:
	h = X
	goto a
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if b2&15 != 0 {
		h = q
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	Y = b3
	goto g
s:
	aw = 1
	ax = 0
	m.StepsLeft = b - 1
	b5 = Fn10783(m, T, aw, ax, f, aw, ax)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == aw {
		N = c
		O = ad
		P = au
		Q = av
		R = f
		S = ax
		goto d
	}
	e = b5
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	ae = base.B2i32(c == 0)
	goto v
w:
	if ae != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn5606(m, e, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	ca = m.G1
	if ca == bb {
		N = c
		O = ad
		P = ae
		Q = e
		R = f
		S = bb
		goto d
	}
	goto e
z:
	cc = *(*int32)(unsafe.Add(a, uint32(z+8)))
	n = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cd&2 == 0 {
		goto Y
	}
	bd = n
Z:
	*(*int32)(unsafe.Add(a, uint32(bd-4))) = k | 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	K = o & 2147418113
	if K == 858980353 {
		D = o
		E = n
		F = K
		G = e
		H = f
		goto c
	}
	if K == 1145307137 {
		D = o
		E = n
		F = K
		G = e
		H = f
		goto c
	}
	if o&2 == 0 {
		goto aa
	}
	af = n
	r = K
ab:
	if r == 858980353 {
		D = o
		E = af
		F = r
		G = e
		H = f
		goto c
	}
	if r == 1145307137 {
		D = o
		E = af
		F = r
		G = e
		H = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(af-4)))
	if aA == 0 {
		D = o
		E = aA
		F = r
		G = e
		H = f
		goto c
	}
	aB = o
	ag = aA
	aC = r
	goto A
Y:
	bc = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bc-4)))
	ay = ce & -4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cf&2 == 0 {
		bc = ay
		goto ac
	}
	bd = ay
	goto Z
aa:
	be = n
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(be-4)))
	az = cg & -4
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	if bf&2 == 0 {
		be = az
		goto ad
	}
	af = az
	r = bf & 2147418113
	goto ab
B:
	L = 0
	m.StepsLeft = b - 1
	ci = Fn11032(m, z, ag, L, k, L, L, e, L, L)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		N = aB
		O = ag
		P = aC
		Q = e
		R = f
		S = 2
		goto d
	}
	aD = ci
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return aD
E:
	bg = 0
	cm = m.G1
	if cm == 2 {
		goto ae
	}
	aE = 25289430
	ah = bg
af:
	ct = m.G1
	if ct == 2 {
		goto ag
	}
	bi = bg
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
aj:
	cC = m.G1
	bk = 0
	if base.B2i32(cC == bk)|base.B2i32(bi == bk) != 0 {
		goto ak
	}
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
an:
	cO = m.G1
	if cO == 1 {
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = 3
		goto d
	}
	goto F
ae:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aE = cr
	ah = cs
	goto af
ao:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aE
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ah
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	goto an
ag:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	bi = cz
	goto ah
ai:
	cB = m.G0
	bj = cB - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ah
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5064(m, aE, ah)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bm = 2
	bn = 0
	cR = m.G1
	if cR == bm {
		goto ap
	}
	ai = 25235144
	aG = bm
	aH = bn
aq:
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	aI = bn
as:
	c6 = m.G1
	bo = 0
	if base.B2i32(c6 == bo)|base.B2i32(aI == bo) != 0 {
		goto at
	}
	aJ = ai
au:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aI == 1) != 0 {
		goto av
	}
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
ay:
	dl = m.G1
	if dl == 1 {
		N = D
		O = E
		P = F
		Q = G
		R = H
		S = 4
		goto d
	}
	goto I
ap:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ai = cW
	aG = cX
	aH = cY
	goto aq
j:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = br
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aH
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	goto ay
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aI = c5
	goto as
at:
	m.StepsLeft = b - 1
	c7 = Fn11132(m, ai, aG, aH)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bq = ai
		br = 0
		goto j
	}
	aJ = c7
	goto au
av:
	m.StepsLeft = b - 1
	Fn5210(m, aJ)
	a = m.M
	b = m.StepsLeft
	bp = 1
	da = m.G1
	if da == bp {
		bq = aJ
		br = bp
		goto j
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, bn, bo, bp, bq, e, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, f, j, k, ae, d, av, aw, ax, ay, az, bB, bC, bD, bE, bF int32
	var bG, bH, l, bI, bJ, g, bK, af, aA, aB, aC, ag, aD, bL, aE, bM int32
	var ah, ai, c, L, s, t, F, bN, aF, bO, bP, n, bQ, bR, aG, bS int32
	var bT, bU, bV, bW, aH, bX, bY, N, aI, bZ, b0, aj, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, aJ, b9, ca, aK, cb, cc, cd, ce, cf, cg, ch, aL int32
	var ci, cj, ck, aM, aN, cl, O, cm, P, Q, cn, aO, aP, co, cp, ak int32
	var cq, cr, cs, o, al, aQ, ct, cu, i, G, cv, H, cw, cx, cy, cz int32
	var cA, R, cB, cC, cD, cE, I, aR, aS, aT, cF, cG, cH, cI, cJ, cK int32
	var cL, aU, cM, cN, aV, aW, aX, aY, cO, aZ, a0, a1, cP, cQ, cR, am int32
	var a2, an, ao, ap, a3, a4, aq, cS, a5, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, S, c1, c2, c3, a6, c4, T, c5, c6, c7, c8, a7, a8, a9, ba int32
	var bb, ar, J, p, u, c9, U, v, bc, da, db, dc, V, dd, de, df int32
	var W, dg, dh, X, di, dj, dk, bd, dl, be, bf, dm, dn, do, dp, bg int32
	var Y, dq, dr, ds, bh, dt, du, bi, bj, q, Z, aa, ab, ac, dv, dw int32
	var as, dx, bk, at, au, bl, dy, K, dz, dA, ad, dB, dC, dD, w, x int32
	var y, z, A, B, C, D, E, dE, dF, dG, dH, dI, dJ, h, dK, dL int32
	var dM int32
	_ = dj
	r = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	f = l0
	j = l1
	k = l2
	ae = l3
	d = l4
	av = r
	aw = r
	ax = r
	ay = r
	az = r
i:
	bB = m.G1
	if bB == 2 {
		goto j
	}
	l = r
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	ai = ae
	c = av
	L = aw
	s = ax
	t = ay
	F = az
m:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(l == aF) != 0 {
		goto n
	}
	n = ai
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	O = L
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	P = n
	Q = O
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	ak = s
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	o = P
	al = Q
	aQ = ak
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	i = d
	G = aQ
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
	T = al
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	bb = f
	ar = j
	J = k
	p = T
	u = G
E:
	c9 = m.G1
	if c9 == 0 {
		goto F
	}
	U = t
G:
	v = bb
	bc = ar
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto I
	}
	V = bc
J:
	dd = m.G1
	if dd == 0 {
		goto K
	}
	W = V
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	X = W
N:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	bd = X
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	bf = bd
S:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	do = m.G1
	if do == 0 {
		goto V
	}
	bg = v
W:
	Y = bg
X:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
e:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	bi = p
	bj = u
aa:
	q = o
	Z = i
	aa = bi
	ab = bj
	ac = F
c:
	dv = m.G1
	if dv == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 40
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	by = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = br
	j = bA
	k = bs
	ae = bt
	d = bu
	av = bv
	aw = bw
	ax = bx
	ay = by
	az = bz
	goto i
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = E
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = F
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 40
	m.StepsLeft = b
	return 0
j:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	l = bH
	goto k
l:
	bJ = m.G0
	g = bJ - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = f
	bK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	af = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = af
	aA = 12
	aB = *(*int32)(unsafe.Add(a, uint32(d+aA)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	bL = *(*int32)(unsafe.Add(a, uint32(aC+aA)))
	aE = base.B2i32(aD != bL)
	if aE == af {
		goto ac
	}
	ah = af
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	ai = ah
	c = g
	L = ag
	s = aE
	t = aD
	F = aB
	goto m
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(ag+48)))
	ah = bM
	goto ad
n:
	m.StepsLeft = b - 1
	bO = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		w = f
		x = j
		y = k
		z = ai
		A = d
		B = L
		C = s
		D = t
		E = 0
		goto a
	}
	n = bO
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	goto q
r:
	aG = 0
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	N = n
	aI = aG
af:
	bZ = m.G0
	b0 = m.G1
	if b0 != 0 {
		goto ag
	}
	aj = bZ
ah:
	b1 = m.G1
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aJ = aG
aj:
	if base.B2i32(b1 == 0)|base.B2i32(aJ == 0) != 0 {
		goto ak
	}
	aK = N
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cl = m.G1
	if cl == aN {
		w = f
		x = j
		y = k
		z = n
		A = d
		B = L
		C = s
		D = t
		E = aN
		goto a
	}
	O = aM
	goto s
an:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = N
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aj
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aM = 0
	goto f
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	N = bX
	aI = bY
	goto af
ag:
	aj = aI
	goto ah
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aJ = b8
	goto aj
ak:
	m.StepsLeft = b - 1
	b9 = Fn12360(m, N)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto an
	}
	aK = b9
	goto al
am:
	m.G0 = aj
	aM = aK
	goto f
t:
	if O != 0 {
		o = n
		al = O
		aQ = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 4
	P = c + 44
	Q = 0
	goto u
v:
	aO = 1
	aP = 2
	m.StepsLeft = b - 1
	co = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, aO, P, aP)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aO {
		w = f
		x = j
		y = k
		z = P
		A = d
		B = Q
		C = s
		D = t
		E = aP
		goto a
	}
	ak = co
	goto w
x:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = cr
	Z = d
	aa = Q
	ab = ak
	ac = cs
	goto c
z:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = cu
	G = 2
	goto A
B:
	H = 0
	cw = m.G1
	if cw == 2 {
		goto ao
	}
	I = i
	aR = H
	aS = H
	aT = H
ap:
	cF = m.G1
	if cF == 2 {
		goto aq
	}
	aU = H
ar:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto as
	}
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(I+aV)))
	aX = 16
	aY = aW + aX
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+aX)))
	cP = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0+aV)))
	if cP == cQ {
		goto at
	}
	am = aZ
au:
	a2 = *(*int32)(unsafe.Add(a, uint32(aW+20)))
	an = cO
	ao = a2
	ap = am
	a3 = base.B2i32(am == a2)
av:
	if a3 != 0 {
		goto aw
	}
	a4 = 1
ax:
	aq = 0
	cS = m.G1
	if base.B2i32(cS == aq)|base.B2i32(aU == aq) != 0 {
		goto ay
	}
	a5 = aq
az:
	if a5 != 0 {
		goto aA
	}
aB:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G1
	if c4 == 1 {
		w = f
		x = j
		y = k
		z = o
		A = i
		B = al
		C = G
		D = t
		E = 3
		goto a
	}
	T = a6
	goto C
ao:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	I = cB
	aR = cE
	aS = cC
	aT = cD
	goto ap
aD:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = I
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = an
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a6 = 0
	goto g
aq:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aU = cL
	goto ar
as:
	an = aR
	ao = aS
	ap = aT
	a3 = H
	goto av
at:
	cR = *(*int32)(unsafe.Add(a, uint32(a1+48)))
	am = cR
	goto au
aw:
	a4 = cM
	goto ax
ay:
	a5 = a4
	goto az
aA:
	m.StepsLeft = b - 1
	Fn11444(m, I, ao, ap)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aD
	}
	goto aB
aC:
	a6 = an
	goto g
D:
	if T != 7 {
		q = o
		Z = i
		aa = T
		ab = G
		ac = F
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+76)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	if f == c8 {
		a7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		a8 = a7 + 8
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
		bb = a9
		ar = base.B2i32(a9 == ba)
		J = a8
		p = a7
		u = ba
		goto E
	}
	q = o
	Z = i
	aa = 7
	ab = G
	ac = F
	goto c
F:
	if ar != 0 {
		goto e
	}
	U = p + 20
	goto G
I:
	db = *(*int32)(unsafe.Add(a, uint32(v+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	V = base.B2i32(dc&2147418113 == 1431633921)
	goto J
K:
	if V != 0 {
		bf = V
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(p+16)))
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	W = base.B2i32(de&(df^-1) == 0)
	goto L
M:
	if W != 0 {
		bd = W
		goto Q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p+28)))
	X = dh
	goto N
O:
	m.StepsLeft = b - 1
	dj = Fn10030(m, X, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		w = v
		x = X
		y = J
		z = o
		A = i
		B = p
		C = u
		D = U
		E = 4
		goto a
	}
	goto P
R:
	be = v + 28
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	Y = be
	goto X
T:
	m.StepsLeft = b - 1
	Fn11044(m)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		w = v
		x = bf
		y = J
		z = o
		A = i
		B = p
		C = u
		D = U
		E = 5
		goto a
	}
	goto U
V:
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	bg = dp
	goto W
Y:
	dr = base.B2i32(Y != u)
	if Y != u {
		v = Y
		bc = dr
		goto H
	}
	goto e
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bh+76))) = 2
	dt = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	bi = 0
	bj = du
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ac
	dw = m.G0
	as = dw - 16
	m.G0 = as
	if q == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, _consts[29]))
	if dx != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn12692(m, q)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = as + 16
	dC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dC != 0 {
		goto aF
	}
aG:
	m.G0 = c + 48
	m.StepsLeft = b
	return ab
aE:
	bk = *(*int32)(unsafe.Add(a, _consts[48]))
	if bk == 0 {
		goto aH
	}
	K = bk
aI:
	if K == 0 {
		ad = K
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, _consts[51]))
	if dz != 0 {
		ad = K
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn5700(m, dA, q)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dB = Fn5582(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, dB, q)
	a = m.M
	b = m.StepsLeft
	goto d
aH:
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	au = 0
	if at == au {
		ad = au
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if bl == 0 {
		ad = au
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	K = dy
	goto aI
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aa
	goto aG
}
func Fn11094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		E = 28506244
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
	az = 28507740
U:
	E = az
	goto c
S:
	E = 28506240
	goto c
R:
	E = 28506236
	goto c
T:
	az = 28506172
	goto U
P:
	aD = aB
	aE = int32(uint32(ak) >> 17)
	goto Q
o:
	aG = 0
	m.StepsLeft = b - 1
	bu = Fn10825(m, t, V, aG)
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
	bT = Fn10823(m, ad, ac)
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
	Fn5606(m, aa, u)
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
	cp = Fn10827(m, c)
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
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4971
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z+4))) = i + 8
	goto L
M:
	m.StepsLeft = b - 1
	cy = Fn10844(m, T, C, z)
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
func Fn11509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bs = 25226791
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
	c7 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[111])))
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
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = dq
	goto aj
ak:
	bw = 0
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25235067, bw)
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
	dv = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	dw = Fn12676(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aM = dw
	aN = dx
	aO = dv
	goto ap
aq:
	m.StepsLeft = b - 1
	dz = Fn9473(m, aO, J, aM, aN)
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
	K = *(*int32)(unsafe.Add(a, _consts[24]))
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
	ee = Fn4195(m, af)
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
	eV = Fn7124(m, O, ak)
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
	eZ = Fn7122(m, O, 0)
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
	fM = *(*int32)(unsafe.Add(a, _consts[27]))
	ap = fM
	aq = cl ^ U - cl
	goto br
bs:
	a7 = 1
	m.StepsLeft = b - 1
	fO = Fn4174(m, ap, a7, a7)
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
	f3 = Fn9954(m, ar)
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
	bg = Fn11093(m)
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
	gs = Fn11112(m, av, bi)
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
	gZ = Fn8058(m, bm, bn, bo, bp, cG)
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
func Fn11907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn11907(m, N, X, l, g, c)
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
	Fn11901(m, aA, aB, ab, ay, ac, aw)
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
	Fn11907(m, e, n, I, g, c)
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
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 25272909
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25247937
	*(*int32)(unsafe.Add(a, uint32(v))) = 25177616
	a3 = v
	goto aw
ax:
	m.StepsLeft = b - 1
	d3 = Fn12631(m, 28475104, 25402088, a3)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 25196407
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 25298647
	*(*int32)(unsafe.Add(a, uint32(w))) = 25352162
	bc = w
	goto aH
aI:
	m.StepsLeft = b - 1
	eA = Fn12631(m, 28475104, 25402088, bc)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aM
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 25272909
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 25247937
	*(*int32)(unsafe.Add(a, uint32(x))) = 25177616
	bd = x
	goto aS
aT:
	m.StepsLeft = b - 1
	e7 = Fn12631(m, 28475104, 25402088, bd)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto aX
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn12484(m)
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
func Fn12225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a8, a9, ba, bb, bc, d, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, g, o, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bs, bt, bu, bv, bw, bx, by, D, bz, bA, aE int32
	var Q, bB, c, aF, aG, n, E, R, S, T, U, V, aH, aI, aJ, j int32
	var u, bC, aK, bD, bE, v, F, G, bF, aL, bG, bH, W, bI, k, H int32
	var bJ, bK, bL, aM, bM, X, Y, Z, aa, p, I, ab, bN, aN, bO, bP int32
	var aO, aP, q, bQ, bR, bS, r, J, bT, bU, bV, aQ, bW, ac, bX, bY int32
	var h, bZ, l, w, ad, b0, b1, b2, aR, b3, ae, aS, af, K, ag, b4 int32
	var b5, aT, aU, ah, aV, aW, aX, aY, x, b6, aZ, y, ai, a0, z, b7 int32
	var aj, b8, b9, L, ak, A, s, a1, ca, cb, i, N, al, cc, a2, a3 int32
	var a4, a5, B, t, O, P, cd, ce, C, cf, a6, am, cg, ch, ci, an int32
	var ao, ap, aq, cj, ck, cl, cm, cn, co, e, cp, cq, cr int32
	var a7 int64
	f = 0
	a8 = m.G1
	if a8 == 2 {
		goto o
	}
	g = l0
	o = l1
	ar = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
p:
	bs = m.G1
	if bs == 2 {
		goto q
	}
	D = f
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	c = au
	aF = av
	aG = aw
	n = ax
	E = ay
	R = az
	S = aA
	T = aB
	U = aC
	V = aD
t:
	aH = ar
	aI = as
	aJ = at
	j = aF
	u = aG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto v
	}
	v = aH
	F = aI
	G = aJ
w:
	bF = m.G1
	aL = 0
	if base.B2i32(bF == aL)|base.B2i32(D == aL) != 0 {
		goto x
	}
	W = F
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	p = v
	I = W
	ab = G
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	aP = I
	q = ab
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	r = p
	J = aP
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(D == 2) != 0 {
		goto H
	}
	aQ = J
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	ac = r
i:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	a2 = ac
	a3 = q
	a4 = j
	a5 = u
L:
	B = a2
	t = a3
	O = a4
	P = a5
d:
	cd = m.G1
	if cd == 0 {
		goto M
	}
N:
	C = B
b:
	cf = m.G1
	if cf != 0 {
		goto O
	}
	a6 = 1
P:
	am = a6
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 60
	bc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bd
	o = br
	ar = be
	as = bf
	at = bg
	au = bh
	av = bi
	aw = bk
	ax = bj
	ay = bl
	az = bm
	aA = bn
	aB = bo
	aC = bp
	aD = bq
	goto p
e:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aq
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 60
	m.StepsLeft = b
	return 0
q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	D = by
	goto r
s:
	bA = m.G0
	aE = bA - 4112
	m.G0 = aE
	Q = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = aE
	aF = bB
	aG = 0
	n = Q
	E = g + 16
	R = g + 24
	S = g + 20
	T = Q + 8
	U = o + 44
	V = o + 48
	goto t
v:
	aK = c + 16
	base.MemoryFill(m, aK, int32(255), int32(4096))
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	v = bE
	F = aK
	G = bD
	goto w
x:
	m.StepsLeft = b - 1
	bG = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, 4096, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		an = v
		ao = F
		ap = G
		aq = 0
		goto e
	}
	W = bG
	goto y
z:
	if W == 0 {
		C = v
		goto b
	}
	k = 4092
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = k + (c + 16)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	if bJ == 0 {
		goto T
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if bK == 0 {
		goto U
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if bL == 0 {
		goto V
	}
	aM = 0
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bM == aM {
		Z = k
		aa = base.B2i32(k == aM)
		goto j
	}
	X = k - 4
	if X != -4 {
		k = X
		goto S
	}
	C = X
	goto b
j:
	if aa != 0 {
		C = Z
		goto b
	}
	p = Z
	I = c + 16
	ab = aa
	goto A
f:
	Z = Y
	aa = 0
	goto j
V:
	Y = k + 1
	goto f
U:
	Y = k + 2
	goto f
T:
	Y = k + 3
	goto f
B:
	m.StepsLeft = b - 1
	Fn11577(m, n, I, p)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bO = m.G1
	if bO == aN {
		an = p
		ao = I
		ap = ab
		aq = aN
		goto e
	}
	goto C
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p+c+15))))
	aP = aO
	q = base.B2i32(aO == 10)
	goto E
F:
	if q != 0 {
		ac = p
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	r = bS
	J = bR
	goto G
H:
	m.StepsLeft = b - 1
	bU = m.T0[r].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		an = r
		ao = J
		ap = q
		aq = 2
		goto e
	}
	aQ = bU
	goto I
J:
	if aQ != 0 {
		ac = r
		goto i
	}
	B = r
	t = 2
	O = j
	P = u
	goto d
K:
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	h = j + bY
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	l = bZ - j
	w = 0
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	if l == w {
		L = w
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+l-1))))
	if base.B2i32(j == w) == 0 {
		goto c
	}
	if uint32(l) < 3 {
		goto c
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if b0 != 48111 {
		goto c
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(h+1))))
	if b1 != 49083 {
		goto c
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b2)
	aR = 3
	y = h + aR
	ai = l - aR
k:
	a0 = 10
	z = ai - base.B2i32(ad == a0)
	if ad != a0 {
		aj = z
		goto l
	}
	if z == 0 {
		aj = z
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+z-1))))
	aj = z - base.B2i32(b7 == 13)
l:
	if aj != 7 {
		L = w
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b8 != 1313169247 {
		L = w
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y+3)))
	L = base.B2i32(b9 == 1600078926)
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
m:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto W
	}
	i = u & base.B2i32(A != 2)
a:
	N = 0
	if q != 0 {
		goto X
	}
	al = 3
Y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if cc != 1 {
		goto Z
	}
	if i == 0 {
		am = N
		goto Q
	}
	a2 = N
	a3 = al
	a4 = ak
	a5 = i
	goto L
c:
	if uint32(l) < 3 {
		y = h
		ai = l
		goto k
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if b3 != 8483 {
		y = h
		ai = l
		goto k
	}
	ae = l - base.B2i32(ad == 10)
	if uint32(ae) < 4 {
		goto n
	}
	m.StepsLeft = b - 1
	aS = Fn11854(m, h, 114, ae-3)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto n
	}
	af = h + ae
	K = aS
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = K + 1
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if b4 == 25205 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	aT = Fn11854(m, ag, 114, af-3-ag)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		K = aT
		goto aa
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto m
ad:
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	ah = K + 4
	aV = af - ah
	if uint32(aV) < uint32(aU) {
		goto h
	}
	aW = aV - 1
	m.StepsLeft = b - 1
	aX = Fn11854(m, ah, 32, aW)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto h
	}
	aY = aX
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = aY + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b6 != 45 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af - x
h:
	goto m
ab:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(K+2))))
	if b5 == 31074 {
		goto ad
	}
	goto ac
af:
	m.StepsLeft = b - 1
	aZ = Fn11854(m, x, 32, ah+aW-x)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		aY = aZ
		goto ae
	}
	goto h
W:
	s = 0
	if o == s {
		i = s
		goto a
	}
	if A == 2 {
		i = s
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a1&2 != 0 {
		i = s
		goto a
	}
	if a1&32 != 0 {
		goto ag
	}
	if A != 1 {
		i = s
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ca != 1 {
		i = s
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o+32)))
	i = base.B2i32(cb == 0)
	goto a
ag:
	if q == 0 {
		C = A
		goto b
	}
	B = A
	t = 0
	O = ak
	P = 1
	goto d
X:
	al = N
	goto Y
Z:
	B = N
	t = al
	O = ak
	P = i
	goto d
M:
	ce = base.B2i32(t != 3)
	if t != 3 {
		aH = B
		aI = ce
		aJ = t
		j = O
		u = P
		goto u
	}
	goto N
O:
	a6 = C
	goto P
R:
	*(*uint8)(unsafe.Add(a, uint32(g+28))) = uint8(am)
	ch = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ci
	m.G0 = c + 4112
	m.StepsLeft = b
	return am
}
