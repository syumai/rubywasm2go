package p100

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p90"
	"math"
	"unsafe"
)

func Fn179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bh, bi, bj, bk, bl, w, bm, bn, bo, bp, bq, br, c, e, aT int32
	var X, q, r, bs, bt, bu, bv, bw, bx, by, f, bz, B, bA, al, am int32
	var Y, C, bB, aU, an, bC, aV, bD, bE, D, bF, bG, aW, aX, ao, t int32
	var u, bH, E, aY, ap, aq, ar, bI, aZ, bJ, bK, a0, F, bL, a1, bM int32
	var G, bN, a2, a3, d, as, g, h, bO, Z, at, au, bP, bQ, bR, av int32
	var bS, a4, bT, s, a5, H, aa, bU, aw, ax, bV, bW, ay, bX, a6, I int32
	var ab, bY, az, aA, bZ, b0, aB, b1, a7, J, ac, b2, aC, aD, b3, b4 int32
	var aE, b5, a8, K, ad, b6, aF, aG, b7, b8, aH, b9, a9, L, ae, ca int32
	var aI, aJ, cb, cc, aK, cd, ba, N, v, ce, cf, cg, ch, x, ci, aL int32
	var aM, af, cj, ck, ag, ah, ai, aj, ak, cl, O, P, Q, R, S, cm int32
	var cn, co, aN, aO, aP, aQ, aR, cp, cq, cr, y, T, U, V, W, cs int32
	var ct, cu, bb, bc, bd, be, bf, cv, cw, aS, cx, cy, cz, i, j, k int32
	var l, n, o, p, cA, cB, cC, cD, cE, cF, z, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, bg int64
	A = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	c = l0
	e = l1
	aT = A
	X = A
	q = A
	r = A
l:
	bs = m.G1
	if bs == 2 {
		goto m
	}
	f = A
n:
	bz = m.G1
	if bz != 0 {
		goto o
	}
	B = base.B2i32(c == 0)
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	Y = B
	C = X
r:
	bB = m.G1
	if Y != 0 {
		goto s
	}
	aU = 1
t:
	an = 0
	bC = m.G1
	if base.B2i32(bC == an)|base.B2i32(f == an) != 0 {
		goto u
	}
	aV = an
v:
	if aV != 0 {
		goto w
	}
x:
	bE = m.G1
	if bE != 0 {
		goto y
	}
	D = base.B2i32(c == e)
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	ao = D
	t = C
	u = r
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aq = ao
	ar = q
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	a0 = aq
	F = ar
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	d = a0
	as = t
	g = F
	h = u
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	au = as
L:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	av = au
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	H = e
	aa = av
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	ax = aa
T:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
V:
	ay = ax
f:
	bX = m.G1
	if bX == 0 {
		goto W
	}
	I = H
	ab = ay
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	aA = ab
Z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
ab:
	aB = aA
g:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	J = I
	ac = aB
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aD = ac
af:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
ah:
	aE = aD
h:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	K = J
	ad = aE
aj:
	b6 = m.G1
	if b6 == 0 {
		goto ak
	}
	aG = ad
al:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
an:
	aH = aG
i:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
	L = K
	ae = aH
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	aJ = ae
ar:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aK = aJ
j:
	cd = m.G1
	if cd == 0 {
		goto au
	}
	N = L
	v = aK
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
ax:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
b:
	ch = m.G1
	if ch == 0 {
		goto az
	}
	aM = N
	af = d
aA:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	ag = aM
	ah = af
	ai = v
	aj = g
	ak = h
c:
	cl = m.G1
	if cl == 0 {
		goto aD
	}
	O = ag
	P = ah
	Q = ai
	R = aj
	S = ak
d:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	aN = O
	aO = P
	aP = Q
	aQ = R
	aR = S
aH:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
aJ:
	cr = m.G1
	if cr == 0 {
		goto aK
	}
	y = aN
	T = aO
	U = aP
	V = aQ
	W = aR
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
aM:
	cu = m.G1
	if cu == 0 {
		goto aN
	}
	bb = y
	bc = T
	bd = U
	be = V
	bf = W
aO:
	cv = m.G1
	if cv == 0 {
		goto aP
	}
	aS = c
aQ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 13) != 0 {
		goto aR
	}
aS:
	cz = m.G1
	if cz == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	br = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c = bm
	e = bn
	aT = bo
	X = bp
	q = br
	r = bq
	goto l
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = p
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	m.StepsLeft = b
	return 0
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto n
o:
	B = aT
	goto p
q:
	if B != 0 {
		O = e
		P = B
		Q = X
		R = q
		S = r
		goto d
	}
	if c&3 != 0 {
		O = e
		P = B
		Q = X
		R = q
		S = r
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al & 2048
	if am != 0 {
		O = e
		P = al
		Q = am
		R = q
		S = r
		goto d
	}
	Y = base.B2i32(al&16415 != 16389)
	C = am
	goto r
s:
	aU = bB
	goto t
u:
	aV = aU
	goto v
w:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = c
		j = e
		k = Y
		l = C
		n = q
		o = r
		p = 0
		goto a
	}
	goto x
y:
	D = Y
	goto z
A:
	if D != 0 {
		ag = e
		ah = D
		ai = C
		aj = q
		ak = r
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		aN = e
		aO = D
		aP = C
		aQ = q
		aR = r
		goto aH
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = aW & -2
	ao = aX
	t = aW
	u = aX
	goto B
C:
	E = ao
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = base.B2i32(E == 25589648)
	if E == 25589648 {
		a0 = E
		F = aY
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if ap != 0 {
		E = ap
		goto aU
	}
	aq = ap
	ar = aY
	goto D
E:
	m.StepsLeft = b - 1
	Fn5139(m, u, 25589648)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	bJ = m.G1
	if bJ == aZ {
		i = c
		j = e
		k = aq
		l = t
		n = ar
		o = u
		p = aZ
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a1 = c + 20
	if t&1 == 0 {
		goto aV
	}
	G = a1
aW:
	if e == 0 {
		y = e
		T = G
		U = t
		V = F
		W = u
		goto e
	}
	if e&3 != 0 {
		y = e
		T = G
		U = t
		V = F
		W = u
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN&31 != 12 {
		y = e
		T = G
		U = t
		V = F
		W = u
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = a2 & -2
	d = G
	as = a3
	g = a3
	h = a2
	goto J
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(a1)))
	G = bM
	goto aW
K:
	Z = as
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 25589648 {
		av = Z
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if at != 0 {
		Z = at
		goto aX
	}
	au = at
	goto L
M:
	m.StepsLeft = b - 1
	Fn5139(m, g, 25589648)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = e
		k = d
		l = au
		n = g
		o = h
		p = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a4 = e + 20
	if h&1 == 0 {
		goto aY
	}
	s = a4
aZ:
	if d == 0 {
		bb = s
		bc = d
		bd = av
		be = g
		bf = h
		goto aO
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cN
	bg = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	a5 = base.I32_wrap_i64(bg)
	H = a5
	aa = base.B2i32(a5 == 0)
	goto R
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = bT
	goto aZ
S:
	if aa != 0 {
		ay = aa
		goto f
	}
	aw = H & 3
	if aw != 0 {
		ay = aw
		goto f
	}
	ax = aw
	goto T
U:
	m.StepsLeft = b - 1
	Fn5669(m, c, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = c
		j = H
		k = d
		l = ax
		n = g
		o = h
		p = 3
		goto a
	}
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = a6
	ab = base.B2i32(a6 == 0)
	goto X
Y:
	if ab != 0 {
		aB = ab
		goto g
	}
	az = I & 3
	if az != 0 {
		aB = az
		goto g
	}
	aA = az
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5669(m, c, I)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = c
		j = I
		k = d
		l = aA
		n = g
		o = h
		p = 4
		goto a
	}
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = a7
	ac = base.B2i32(a7 == 0)
	goto ad
ae:
	if ac != 0 {
		aE = ac
		goto h
	}
	aC = J & 3
	if aC != 0 {
		aE = aC
		goto h
	}
	aD = aC
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5669(m, c, J)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = J
		k = d
		l = aD
		n = g
		o = h
		p = 5
		goto a
	}
	goto ah
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = a8
	ad = base.B2i32(a8 == 0)
	goto aj
ak:
	if ad != 0 {
		aH = ad
		goto i
	}
	aF = K & 3
	if aF != 0 {
		aH = aF
		goto i
	}
	aG = aF
	goto al
am:
	m.StepsLeft = b - 1
	Fn5669(m, c, K)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = c
		j = K
		k = d
		l = aG
		n = g
		o = h
		p = 6
		goto a
	}
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = a9
	ae = base.B2i32(a9 == 0)
	goto ap
aq:
	if ae != 0 {
		aK = ae
		goto j
	}
	aI = L & 3
	if aI != 0 {
		aK = aI
		goto j
	}
	aJ = aI
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5669(m, c, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = c
		j = L
		k = d
		l = aJ
		n = g
		o = h
		p = 7
		goto a
	}
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = ba
	v = base.B2i32(ba == 0)
	goto av
aw:
	if v != 0 {
		goto b
	}
	if N&3 != 0 {
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5669(m, c, N)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = N
		k = d
		l = v
		n = g
		o = h
		p = 8
		goto a
	}
	goto b
az:
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ci = base.B2i32(x == 0)
	if x == 0 {
		ag = ci
		ah = x
		ai = v
		aj = g
		ak = h
		goto c
	}
	aL = x & 3
	if aL != 0 {
		ag = aL
		ah = x
		ai = v
		aj = g
		ak = h
		goto c
	}
	aM = aL
	af = x
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5669(m, c, af)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = c
		j = aM
		k = af
		l = v
		n = g
		o = h
		p = 9
		goto a
	}
	goto aC
aD:
	m.StepsLeft = b
	return c
aE:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = c
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 10
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25259153)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = c
		j = aN
		k = aO
		l = aP
		n = aQ
		o = aR
		p = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn5140(m, y, 25259153)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = c
		j = y
		k = T
		l = U
		n = V
		o = W
		p = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = cw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25259129, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = aS
		j = bb
		k = bc
		l = bd
		n = be
		o = bf
		p = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c0, c1, c2, c3, c4, h, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var S, F, x, b3, K, b4, A, L, G, de, df, dg, dh, di, dj, dk int32
	var f, dl, dm, b5, c, H, dn, do, b6, b7, dp, dq, dr, ds, dt, aQ int32
	var du, dv, dw, aq, aR, aS, dx, dy, dz, dA, dB, dC, dD, aT, dE, b8 int32
	var dF, dG, aU, dH, b9, dI, dJ, ca, cb, dK, dL, dM, dN, dO, dP, aV int32
	var dQ, dR, dS, dT, dU, dV, dW, ar, dX, cc, dY, dZ, d0, d1, d2, aW int32
	var d3, d4, e, cd, d5, d6, d7, d8, d9, ea, eb, V, ec, aX, ed, ee int32
	var ce, cf, aY, ef, cg, eg, eh, ch, ei, ej, W, ek, el, ci, em, en int32
	var eo, ep, eq, er, es, et, eu, cj, ev, ew, ck, ex, ab, ac, ey, ez int32
	var eA, eB, eC, eD, aZ, eE, eF, eG, cl, eH, eI, cm, cn, co, cp, a0 int32
	var a1, eJ, ad, eK, eL, eM, eN, eO, ae, eP, eQ, eR, eS, eT, af, X int32
	var cq, cr, a2, eU, eV, eW, eX, eY, eZ, e0, as, e1, e2, cs, e3, e4 int32
	var a3, N, e5, at, e6, ct, e7, e8, au, e9, fa, av, fb, fc, cu, fd int32
	var a4, fe, ff, fg, a5, a6, a7, fh, cv, fi, fj, fk, a8, a9, ba, bb int32
	var bc, fl, fm, fn, fo, fp, fq, ag, fr, fs, ft, fu, fv, aw, fw, ax int32
	var fx, bd, fy, fz, fA, fB, fC, be, fD, fE, fF, ay, cw, cx, fG, fH int32
	var fI, fJ, fK, fL, fM, cy, fN, fO, az, bf, aA, fP, cz, cA, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, bg, fZ, f0, f1, f2, f3, aB, f4, bh int32
	var bi, f5, bj, f6, f7, f8, f9, ah, aC, ai, I, y, ga, gb, gc, gd int32
	var ge, i, B, gf, bk, gg, gh, gi, gj, gk, aj, gl, gm, gn, gp, gq int32
	var bl, bm, aD, cB, cC, gr, gs, gt, gu, gv, gw, gx, cD, gy, gz, bn int32
	var cE, gA, gB, gC, bo, bp, gD, cF, gE, gF, cG, gG, gH, gI, gJ, gK int32
	var gL, gM, ak, gN, gO, gP, cH, gQ, d, gR, bq, gS, gT, br, gU, gV int32
	var gW, T, O, C, P, J, gX, gY, gZ, g0, g1, cI, cJ, bs, al, am int32
	var g2, aE, bt, bu, g3, g4, g5, bv, g6, g7, aF, g8, g9, ha, bw, bx int32
	var by, bz, bA, bB, bC, bD, hb, hc, hd, he, hf, hg, hh, hi, aG, hj int32
	var hk, hl, hm, hn, ho, hp, bE, hq, cK, hr, hs, bF, ht, cL, hu, hv int32
	var cM, cN, hw, hx, hy, hz, hA, cO, hB, hC, hD, hE, hF, hG, hH, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, hI, hJ, hK, hL, hM, hN, hO, hP, aH int32
	var hQ, hR, hS, hT, hU, hV, hW, bO, hX, cP, hY, hZ, bP, h0, cQ, h1 int32
	var h2, cR, cS, h3, h4, h5, h6, h7, cT, h8, h9, ia, ib, ic, id, ie int32
	var an, aI, aJ, aK, aL, aM, aN, aO, ig, ih, ii, j, k, l, n, o int32
	var p, q, r, s, ij, ik, il, im, in, io, t, ip, iq, ir int32
	var cU, is, it, bQ, Y, bR, cV, bS, bT, iu, U, iv, iw, bU, bV, ix float64
	var bW, bX, cW, iy, ao, Z, z, ap, bY, bZ, cX, g, Q, iz, D, b0 float64
	var b1, aP, u, v float64
	var iA, aa, iB, cY, cZ, E, b2, iC, w int64
	_, _ = fi, fQ
	R = 0
	cU = float64(0)
	c0 = m.G1
	if c0 == 2 {
		goto q
	}
	S = l0
	F = l1
	x = l2
	b3 = R
	bQ = cU
	K = R
	b4 = R
	Y = cU
	A = R
	aa = 0
	L = R
	G = R
r:
	de = m.G1
	if de == 2 {
		goto s
	}
	f = R
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	c = b3
	H = b4
v:
	dn = m.G1
	if dn == 0 {
		goto w
	}
	bS = bQ
x:
	do = m.G1
	b6 = 0
	if base.B2i32(do == b6)|base.B2i32(f == b6) != 0 {
		goto y
	}
z:
	dU = m.G1
	if dU == 0 {
		goto A
	}
	bT = bS
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	ar = S
D:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	z = bT
F:
	eI = m.G1
	if eI == 0 {
		goto G
	}
	a1 = ar
	bZ = Y
H:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	fv = m.G1
	if fv != 0 {
		goto K
	}
	cX = float64(2.299161e+06)
L:
	aw = a1
	g = cX
	Q = bZ
e:
	fw = m.G1
	if fw != 0 {
		goto M
	}
	ax = c - -64
N:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	E = aa
P:
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	aB = base.B2i32(E == -1)
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	ah = aB
	aC = F
	ai = K
	I = H
	y = L
T:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	gc = m.G1
	if gc == 0 {
		goto W
	}
	i = aC
	D = Q
	B = G
X:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	d = ah
Z:
	gR = m.G1
	if gR == 0 {
		goto aa
	}
	O = i
	C = x
	P = ai
	J = A
ab:
	gX = m.G1
	if gX == 0 {
		goto ac
	}
ad:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
f:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	bs = O
	al = C
	am = I
ag:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
	bu = bs
ai:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	g5 = m.G1
	if g5 == 0 {
		goto al
	}
	bv = bu
am:
	g6 = m.G1
	if g6|al&1 == 0 {
		goto an
	}
	aF = P
ao:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
aq:
	ha = m.G1
	if ha == 0 {
		goto ar
	}
	bw = d
	bx = bv
	by = al
	bz = aF
	bA = am
	b0 = D
	bB = J
	bC = y
	bD = B
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	hH = m.G1
	if hH == 0 {
		goto av
	}
	bG = bw
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	b1 = b0
	bL = bB
	bM = bC
	bN = bD
aw:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	ie = m.G1
	if ie == 0 {
		goto az
	}
	an = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	aP = b1
	aM = bL
	aN = bM
	aO = bN
g:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	ii = m.G1
	if ii == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 60
	c4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	is = *(*float64)(unsafe.Add(a, uint32(h)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	it = *(*float64)(unsafe.Add(a, uint32(h)+32))
	da = *(*int32)(unsafe.Add(a, uint32(h)+40))
	iA = *(*int64)(unsafe.Add(a, uint32(h)+44))
	db = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = c5
	F = dd
	x = c6
	b3 = c7
	bQ = is
	K = c8
	b4 = c9
	Y = it
	A = da
	aa = iA
	L = db
	G = dc
	goto r
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = s
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(t)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = r
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 60
	m.StepsLeft = b
	return 0
s:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	f = dk
	goto t
u:
	dm = m.G0
	b5 = dm - 80
	m.G0 = b5
	c = b5
	H = base.B2i32(S < 0)
	goto v
w:
	if H != 0 {
		cV = bQ
		goto aD
	}
	bR = float64(2.299161e+06)
	switch S {
	case 0:
		aw = S
		g = bR
		Q = Y
		goto e
	case 1:
		bT = bR
		goto B
	default:
		cV = bR
	}
aD:
	bS = cV
	goto x
y:
	b7 = 0
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	aq = S
	aR = b7
	aS = 1
aF:
	dx = m.G1
	if dx == 2 {
		goto aG
	}
	aT = b7
aH:
	dE = m.G1
	b8 = 0
	if base.B2i32(dE == b8)|base.B2i32(aT == b8) != 0 {
		goto aI
	}
	aU = aq
aJ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aT == 1) != 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
aN:
	dT = m.G1
	if dT == 1 {
		j = S
		k = F
		l = x
		u = bS
		n = K
		o = H
		v = Y
		p = A
		w = aa
		q = L
		r = G
		s = 0
		goto a
	}
	goto z
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aq = du
	aR = dv
	aS = dw
	goto aF
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = cb
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	goto aN
aG:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aT = dD
	goto aH
aI:
	m.StepsLeft = b - 1
	dF = Fn10881(m, aq, aR, aS)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ca = aq
		cb = 0
		goto i
	}
	aU = dF
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5273(m, aU)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dI = m.G1
	if dI == b9 {
		ca = aU
		cb = b9
		goto i
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = dW
	goto D
E:
	cc = 0
	dY = m.G1
	if dY == 2 {
		goto aO
	}
	e = ar
	cd = cc
	U = float64(0)
aP:
	d5 = m.G1
	if d5 == 2 {
		goto aQ
	}
	V = cc
aR:
	ec = m.G1
	if ec != 0 {
		goto aS
	}
	aX = base.B2i32(e == 0)
aT:
	ed = m.G1
	if ed == 0 {
		goto aU
	}
	aY = aX
aV:
	ef = m.G1
	cg = 0
	if base.B2i32(ef == cg)|base.B2i32(V == cg) != 0 {
		goto aW
	}
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	ch = aY
aZ:
	ei = m.G1
	if ei == 0 {
		goto a0
	}
	W = ch
a1:
	ek = m.G1
	if ek == 0 {
		goto a2
	}
a3:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(V == 1) != 0 {
		goto a4
	}
	bU = U
a5:
	en = m.G1
	if en == 0 {
		goto a6
	}
	bV = bU
a7:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(V == 2) != 0 {
		goto a8
	}
	bW = bV
a9:
	eq = m.G1
	if eq == 0 {
		goto ba
	}
	bX = bW
bb:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(V == 3) != 0 {
		goto bc
	}
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
	cW = bX
bf:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(V == 4) != 0 {
		goto bg
	}
	ck = e
bh:
	ex = m.G1
	if ex == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = 1
	eH = m.G1
	if eH == cl {
		j = ar
		k = F
		l = x
		u = bT
		n = K
		o = H
		v = Y
		p = A
		w = aa
		q = L
		r = G
		s = cl
		goto a
	}
	z = Z
	goto F
aO:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	iu = *(*float64)(unsafe.Add(a, uint32(aW)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	e = d3
	cd = d4
	U = iu
	goto aP
c:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ab
	*(*float64)(unsafe.Add(a, uint32(aZ)+8)) = ao
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	Z = float64(0)
	goto b
aQ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	V = eb
	goto aR
aS:
	aX = cd
	goto aT
aU:
	if aX == 0 {
		goto bj
	}
bk:
	ce = 0
	cf = base.B2i32(e&1 == ce)
	if cf == ce {
		goto bl
	}
	aY = cf
	goto aV
bj:
	ee = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ch = ee
		goto aZ
	}
	goto bk
bl:
	Z = base.F64_convert_i32_s(e >> 1)
	goto b
aW:
	m.StepsLeft = b - 1
	Fn5161(m, e, 25187920)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ab = aY
		ao = U
		ac = 0
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	W = ej&31 - 4
	goto a1
a2:
	switch W {
	case 0:
		goto bm
	case 1:
		bX = U
		goto bb
	default:
		cW = U
		goto bf
	case 6:
	case 11:
		bV = U
		goto a7
	}
	goto a3
bm:
	iv = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Z = iv
	goto b
a4:
	m.StepsLeft = b - 1
	iw = Fn4295(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	em = m.G1
	if em == ci {
		ab = W
		ao = U
		ac = ci
		goto c
	}
	bU = iw
	goto a5
a6:
	Z = bU
	goto b
a8:
	m.StepsLeft = b - 1
	ix = Fn7722(m, e)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ab = W
		ao = bV
		ac = 2
		goto c
	}
	bW = ix
	goto a9
ba:
	Z = bW
	goto b
bc:
	m.StepsLeft = b - 1
	Fn5161(m, e, 25187920)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ab = W
		ao = bX
		ac = 3
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cj = 4
	m.StepsLeft = b - 1
	ev = Fn7699(m, e, cj, 25187920, 3505)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		ab = W
		ao = cW
		ac = cj
		goto c
	}
	ck = ev
	goto bh
bi:
	iy = *(*float64)(unsafe.Add(a, uint32(ck+12)))
	Z = iy
	goto b
G:
	cm = base.F64_ne(z, z)
	if cm != 0 {
		a0 = cm
		bY = Y
		goto j
	}
	ap = base.F64_abs(z)
	cn = base.F64_eq(ap, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cn != 0 {
		aw = cn
		g = z
		Q = ap
		goto e
	}
	co = base.F64_lt(z, float64(2.298874e+06))
	if co != 0 {
		a0 = co
		bY = ap
		goto j
	}
	cp = base.B2i32(base.F64_gt(z, float64(2.426355e+06)) == 0)
	if base.F64_gt(z, float64(2.426355e+06)) == 0 {
		aw = cp
		g = z
		Q = ap
		goto e
	}
	a0 = cp
	bY = ap
j:
	a1 = a0
	bZ = bY
	goto H
I:
	ad = 0
	eK = m.G1
	if eK == 2 {
		goto bn
	}
	af = 25289662
	X = ad
	cq = ad
	cr = ad
	a2 = ad
bo:
	eU = m.G1
	if eU == 2 {
		goto bp
	}
	as = ad
bq:
	e1 = m.G1
	if e1 == 0 {
		goto br
	}
	a3 = cq
	N = cr
bs:
	e5 = m.G1
	if e5 == 0 {
		goto bt
	}
	at = a3
bu:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(as == ct) != 0 {
		goto bv
	}
	au = at
bw:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	av = a2
by:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(as == 1) != 0 {
		goto bz
	}
	a4 = X
bA:
	fe = m.G1
	if fe == 0 {
		goto bB
	}
	a5 = af
	a6 = a4
	a7 = au
bC:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(as == 2) != 0 {
		goto bD
	}
k:
	fk = m.G1
	if fk == 0 {
		goto bE
	}
l:
	fu = m.G1
	if fu == 1 {
		j = a1
		k = F
		l = x
		u = z
		n = K
		o = H
		v = bZ
		p = A
		w = aa
		q = L
		r = G
		s = 2
		goto a
	}
	goto J
bn:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = eP
	X = eT
	cq = eQ
	cr = eR
	a2 = eS
	goto bo
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bc
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bb
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	goto l
bp:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	as = e0
	goto bq
br:
	e2 = m.G0
	cs = e2 - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	e3 = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	a3 = base.B2i32(e4&-3 == 0)
	N = cs
	goto bs
bt:
	if a3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	at = N + 8
	goto bu
bv:
	m.StepsLeft = b - 1
	e7 = Fn11179(m, at)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		a8 = af
		a9 = X
		ba = at
		bb = a2
		bc = 0
		goto h
	}
	au = e7
	goto bw
bx:
	fa = *(*int32)(unsafe.Add(a, uint32(N)+8))
	av = fa
	goto by
bz:
	m.StepsLeft = b - 1
	fc = Fn5107(m, 0, au, av, af, X)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fd = m.G1
	if fd == cu {
		a8 = af
		a9 = X
		ba = au
		bb = av
		bc = cu
		goto h
	}
	a4 = fc
	goto bA
bB:
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a4
	fg = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = ff
	a6 = fg
	a7 = N + 12
	goto bC
bD:
	cv = 1
	m.StepsLeft = b - 1
	fi = Fn11034(m, a5, a6, cv, a7)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cv {
		a8 = a5
		a9 = a6
		ba = a7
		bb = av
		bc = 2
		goto h
	}
	goto k
bE:
	m.G0 = N + 16
	goto l
K:
	cX = z
	goto L
M:
	ax = aw
	goto N
O:
	bd = 0
	fy = m.G1
	if fy == 2 {
		goto bF
	}
	ay = ax
	cw = bd
	cx = bd
bG:
	fG = m.G1
	if fG == 2 {
		goto bH
	}
	cy = bd
bI:
	fN = m.G1
	if fN == 0 {
		goto bJ
	}
	bf = cw
	aA = cx
bK:
	fP = m.G1
	cz = 0
	if base.B2i32(fP == cz)|base.B2i32(cy == cz) != 0 {
		goto bL
	}
bM:
	fS = m.G1
	if fS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		j = ax
		k = F
		l = x
		u = g
		n = K
		o = H
		v = Q
		p = A
		w = aa
		q = L
		r = G
		s = 3
		goto a
	}
	E = cZ
	goto P
bF:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	fE = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ay = fD
	cw = fF
	cx = fE
	goto bG
bO:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ay
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	cZ = 0
	goto m
bH:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cy = fM
	goto bI
bJ:
	fO = m.G0
	az = fO - 16
	m.G0 = az
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	bf = az + 8
	aA = az
	goto bK
bL:
	cA = 0
	m.StepsLeft = b - 1
	fQ = Fn12526(m, cA, 1000000000, bf)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bO
	}
	goto bM
bN:
	iB = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	cY = base.I64_div_u_s(iB, int64(1000000000))
	if ay != 0 {
		goto bP
	}
bQ:
	m.G0 = aA + 16
	cZ = cY
	goto m
bP:
	*(*int64)(unsafe.Add(a, uint32(ay))) = cY
	goto bQ
Q:
	aB = ax
	goto R
S:
	if aB != 0 {
		bw = aB
		bx = F
		by = x
		bz = K
		bA = H
		b0 = Q
		bB = A
		bC = L
		bD = G
		goto as
	}
	bh = c + 16
	b2 = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if 18310926899920143615 <= uint64(b2-67908586878892801) {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[3])) = 61
	bj = 0
bT:
	f6 = base.B2i32(bj == 0)
	if bj == 0 {
		bG = f6
		bH = F
		bI = x
		bJ = K
		bK = H
		b1 = Q
		bL = A
		bM = L
		bN = G
		goto aw
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = f9<<1 + 3801
	aC = c + 76
	ai = c + 12
	I = f7
	y = f8
	goto T
bR:
	bi = 0
	m.StepsLeft = b - 1
	Fn12625(m, b2, bi, c+48, c+52, bi, c+56)
	a = m.M
	b = m.StepsLeft
	iC = int64(*(*int32)(unsafe.Add(a, uint32(bh)+36)))
	m.StepsLeft = b - 1
	f5 = Fn12624(m, b2+iC, bh)
	a = m.M
	b = m.StepsLeft
	if bi <= f5 {
		bj = bh
		goto bT
	}
	goto bS
U:
	m.StepsLeft = b - 1
	Fn501(m, ah, float64(-1), aC, ai)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = ah
		k = aC
		l = x
		u = g
		n = ai
		o = I
		v = Q
		p = A
		w = E
		q = y
		r = G
		s = 4
		goto a
	}
	goto V
W:
	iz = *(*float64)(unsafe.Add(a, _consts[4]))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = ge
	D = iz
	B = gd
	goto X
Y:
	bk = 0
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	bl = x
	bm = 36
	aD = 25603588
	cB = bk
	cC = bk
bV:
	gr = m.G1
	if gr == 2 {
		goto bW
	}
	cD = bk
bX:
	gy = m.G1
	if gy == 0 {
		goto bY
	}
	bo = cB
	bp = cC
bZ:
	gD = m.G1
	cF = 0
	if base.B2i32(gD == cF)|base.B2i32(cD == cF) != 0 {
		goto b0
	}
	cG = aD
b1:
	gG = m.G1
	if gG == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gQ = m.G1
	if gQ == 1 {
		j = ah
		k = i
		l = x
		u = g
		n = ai
		o = I
		v = D
		p = A
		w = E
		q = y
		r = B
		s = 5
		goto a
	}
	d = cH
	goto Z
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bl = gl
	bm = gm
	aD = gn
	cB = gq
	cC = gp
	goto bV
b3:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bo
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	cH = 0
	goto n
bW:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cD = gx
	goto bX
bY:
	gz = m.G0
	bn = gz - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	cE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cE
	gA = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+12)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+328)))
	bo = gC
	bp = bn
	goto bZ
b0:
	m.StepsLeft = b - 1
	gE = Fn5676(m, bo, bl, bm, aD)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b3
	}
	cG = gE
	goto b1
b2:
	m.G0 = bp + 16
	cH = cG
	goto n
aa:
	bq = d + 20
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if gS&1 == 0 {
		goto b4
	}
	br = bq
b5:
	if i == 0 {
		T = i
		goto d
	}
	if i&3 != 0 {
		T = i
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i)))
	if gU&31 != 15 {
		T = i
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if gV != 3 {
		T = i
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = gW
d:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = T
	O = T
	C = br
	P = bq
	J = base.B2i32(T == 0)
	goto ab
b4:
	gT = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = gT
	goto b5
ac:
	if J != 0 {
		goto f
	}
	if O&3 != 0 {
		goto f
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5669(m, d, O)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = d
		k = O
		l = C
		u = g
		n = P
		o = I
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 6
		goto a
	}
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(C))) = 4
	*(*float32)(unsafe.Add(a, uint32(C)+12)) = base.F32_demote_f64(D)
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = y<<22 + 4194304 | I<<17
	if d == 0 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	if d&3 != 0 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g1&31 != 12 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = cI & -2
	bs = cJ
	al = cI
	am = cJ
	goto ag
ah:
	aE = bs
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 25603588 {
		bv = aE
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if bt != 0 {
		aE = bt
		goto b6
	}
	bu = bt
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5139(m, am, 25603588)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		j = d
		k = bu
		l = al
		u = g
		n = P
		o = am
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	g7 = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = g7
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn506(m, aF, g)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		j = d
		k = bv
		l = al
		u = g
		n = aF
		o = am
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 8
		goto a
	}
	goto aq
ar:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
at:
	hc = m.G1
	if hc == 2 {
		goto b7
	}
	aG = 25267674
b8:
	hj = m.G1
	if hj == 2 {
		goto b9
	}
	bE = 0
ca:
	hq = m.G1
	cK = 0
	if base.B2i32(hq == cK)|base.B2i32(bE == cK) != 0 {
		goto cb
	}
	bF = aG
cc:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(bE == 1) != 0 {
		goto cd
	}
ce:
	hv = m.G1
	if hv == 0 {
		goto cf
	}
cg:
	hG = m.G1
	if hG == 1 {
		j = bw
		k = bx
		l = by
		u = g
		n = bz
		o = bA
		v = b0
		p = bB
		w = E
		q = bC
		r = bD
		s = 9
		goto a
	}
	goto au
b7:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aG = hi
	goto b8
o:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = cN
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + cO
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cM
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + cO
	goto cg
b9:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bE = hp
	goto ca
cb:
	m.StepsLeft = b - 1
	hr = Fn5231(m, aG)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		cM = aG
		cN = 0
		goto o
	}
	bF = hr
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5273(m, bF)
	a = m.M
	b = m.StepsLeft
	cL = 1
	hu = m.G1
	if hu == cL {
		cM = bF
		cN = cL
		goto o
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
ax:
	hJ = m.G1
	if hJ == 2 {
		goto ch
	}
	aH = 25267494
ci:
	hQ = m.G1
	if hQ == 2 {
		goto cj
	}
	bO = 0
ck:
	hX = m.G1
	cP = 0
	if base.B2i32(hX == cP)|base.B2i32(bO == cP) != 0 {
		goto cl
	}
	bP = aH
cm:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(bO == 1) != 0 {
		goto cn
	}
co:
	h2 = m.G1
	if h2 == 0 {
		goto cp
	}
cq:
	id = m.G1
	if id == 1 {
		j = bG
		k = bH
		l = bI
		u = g
		n = bJ
		o = bK
		v = b1
		p = bL
		w = E
		q = bM
		r = bN
		s = 10
		goto a
	}
	goto ay
ch:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	aH = hP
	goto ci
p:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = cS
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + cT
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = cR
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + cT
	goto cq
cj:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bO = hW
	goto ck
cl:
	m.StepsLeft = b - 1
	hY = Fn5231(m, aH)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		cR = aH
		cS = 0
		goto p
	}
	bP = hY
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn5273(m, bP)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	h1 = m.G1
	if h1 == cQ {
		cR = bP
		cS = cQ
		goto p
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn5140(m, an, 25261850)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		j = an
		k = aI
		l = aJ
		u = g
		n = aK
		o = aL
		v = aP
		p = aM
		w = E
		q = aN
		r = aO
		s = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bz, bA, bB, bC, bD, d, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, l, w, n, o, p, q, x, E, r, aG, aH, bP, bQ, bR int32
	var bS, bT, bU, bV, B, bW, bX, aI, X, i, bY, Y, bZ, Z, b0, aJ int32
	var aK, b1, b2, at, b3, au, aL, b4, F, aM, aa, b5, aN, aO, c, b6 int32
	var G, y, b7, s, g, b8, b9, ca, aP, aQ, cb, H, aR, cc, cd, av int32
	var aS, aT, aU, aV, aw, ce, aW, cf, cg, ch, ci, ax, cj, ck, cl, cm int32
	var z, cn, aX, ab, co, aY, cp, cq, aZ, h, ay, cr, cs, az, a0, A int32
	var ac, a1, ct, a2, cu, I, J, cv, a3, cw, cx, ad, cy, cz, ae, a4 int32
	var aA, cA, cB, a5, af, K, ag, cC, cD, ah, ai, cE, cF, cG, t, u int32
	var aj, aB, cH, cI, cJ, a6, ak, L, cK, cL, cM, a7, a8, aC, a9, al int32
	var am, an, cN, ba, bb, ao, bc, N, bd, v, cO, j, be, cP, bf, bg int32
	var bh, bi, cQ, cR, aD, aE, cS, bj, bk, bl, bm, cT, cU, aF, bn, bo int32
	var bp, bq, br, bs, bt, cV, ap, aq, cW, bu, k, cX, O, P, Q, R int32
	var S, cY, cZ, c0, c1, c2, c3, e, c4, c5, c6 int32
	var c7, c8, f, bv, T, c9, da, db, bw, C, U, bx, ar, by, D, V float64
	var W float64
	as = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	l = l0
	w = l1
	n = l2
	f = l3
	o = l4
	p = l5
	q = l6
	x = l7
	E = l8
	r = l9
	aG = as
	aH = as
	bv = float64(0)
i:
	bP = m.G1
	if bP == 2 {
		goto j
	}
	B = as
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	X = aG
	i = aH
	T = bv
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	Y = X
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	Z = Y
q:
	b0 = m.G1
	aJ = 0
	if base.B2i32(b0 == aJ)|base.B2i32(B == aJ) != 0 {
		goto r
	}
	at = Z
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	aL = at
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	aM = aL
	bw = T
w:
	aa = aM
	C = bw
d:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aO = aa
y:
	c = aO
	U = C
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	ab = w
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	h = ab
	ay = n
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	I = ay
	J = o
H:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(B == 2) != 0 {
		goto I
	}
	ad = h
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	ae = ad
	a4 = I
	aA = J
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	a5 = ae
N:
	af = a5
	K = a4
	ag = aA
e:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	ah = af
	ar = f
	ai = ag
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(B == 3) != 0 {
		goto Q
	}
R:
	cG = m.G1
	if cG == 0 {
		k = ai
		goto a
	}
	t = ah
	u = K
	by = ar
	aj = ai
	aB = c
	D = U
S:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(B == 4) != 0 {
		goto T
	}
U:
	cJ = m.G1
	if cJ == 0 {
		goto V
	}
	bs = aj
	bt = aB
W:
	cV = m.G1
	if cV == 0 {
		goto X
	}
	ap = bs
	aq = bt
f:
	cW = m.G1
	if cW == 0 {
		goto Y
	}
	bu = ap
Z:
	k = bu
a:
	cX = m.G1
	if cX == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 60
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c7 = *(*float64)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c8 = *(*float64)(unsafe.Add(a, uint32(d)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bE
	w = bO
	n = bF
	f = c7
	o = bG
	p = bH
	q = bI
	x = bJ
	E = bK
	r = bL
	aG = bM
	aH = bN
	bv = c8
	goto i
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = S
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(e)+52)) = W
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 60
	m.StepsLeft = b
	return 0
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	B = bV
	goto k
l:
	bX = m.G0
	aI = bX - 32
	m.G0 = aI
	X = base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	i = aI
	T = f
	goto m
n:
	if X != 0 {
		aa = X
		C = T
		goto d
	}
	Y = l & 1
	goto o
p:
	if Y != 0 {
		aL = Y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	Z = i + 16
	goto q
r:
	aK = 1
	m.StepsLeft = b - 1
	b1 = Fn10915(m, l, 60, aK, Z)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aK {
		O = w
		P = n
		V = f
		Q = o
		R = Z
		W = T
		S = 0
		goto c
	}
	at = b1
	goto s
t:
	if at != 0 {
		goto ab
	}
	au = 28488264
ac:
	c9 = *(*float64)(unsafe.Add(a, uint32(au)))
	aa = au
	C = c9
	goto d
ab:
	au = 28488256
	goto ac
v:
	F = l >> 1
	if F <= 1581 {
		goto ad
	}
	if uint32(F) < 1931 {
		c = F
		U = T
		goto z
	}
	db = *(*float64)(unsafe.Add(a, _consts[4]))
	aM = F
	bw = db
	goto w
ad:
	da = *(*float64)(unsafe.Add(a, _consts[5]))
	aa = F
	C = da
	goto d
x:
	aN = base.F64_ne(C, float64(0))
	if aN != 0 {
		t = w
		u = n
		by = f
		aj = o
		aB = aN
		D = C
		goto S
	}
	aO = l >> 1
	goto y
A:
	G = i + 28
	y = 0
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	if w < y {
		goto ae
	}
	g = w
af:
	if uint32(g-13) < 4294967284 {
		z = y
		goto b
	}
	if n < 0 {
		goto ag
	}
	ax = n
ah:
	m.StepsLeft = b - 1
	Fn525(m, c, g, ax, f, G, r)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn518(m, cj, f, s+4, q, x)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ck != c {
		z = y
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl != g {
		z = y
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	z = base.B2i32(cm == ax)
b:
	m.G0 = s + 16
	if z == 0 {
		bs = o
		bt = c
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aX = 1
	ab = cn<<(uint(aX)%32) | aX
	goto B
ae:
	g = w + 13
	goto af
ai:
	z = y
	goto b
ag:
	if base.F64_ne(f, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aj
	}
	b8 = base.I32_rem_s(c, int32(100))
	if c&3 == 0 {
		goto ak
	}
al:
	if c < 0 {
		goto am
	}
	ca = base.I32_rem_u_s(c, int32(400))
	aP = ca
an:
	aQ = base.B2i32(aP == 0)
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(aQ*52+g<<2)+uint32(_consts[6])))
	H = c - base.B2i32(uint32(g) < 3)
	if H < 0 {
		goto ap
	}
	cd = base.I32_div_u_s(H, int32(100))
	av = cd
aq:
	if uint32(g) < 3 {
		goto ar
	}
	aS = g
as:
	aT = H * 1461
	aU = 2
	if H < 0 {
		goto at
	}
	aV = int32(uint32(aT) >> (uint(aU) % 32))
au:
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(uint32(aS*979+62617)>>5)&2047 + aV + cb - av + av>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
av:
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn518(m, n+cf+1, f, s+4, q, x)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cg != c {
		z = y
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if ch != g {
		z = y
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = ci
	goto ah
aj:
	aw = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ce = Fn542(m, c, g, aw^31, f, s+12, s+8, G, r)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto av
	}
	aW = aw + 1
	if aW != 30 {
		aw = aW
		goto aw
	}
	goto ai
ak:
	if b8 != 0 {
		aQ = 1
		goto ao
	}
	goto al
am:
	b9 = base.I32_rem_u_s(c^-1, int32(400))
	aP = 399 - b9
	goto an
ap:
	aR = -1
	cc = base.I32_div_u_s(H^aR, int32(100))
	av = cc ^ aR
	goto aq
ar:
	aS = g + 12
	goto as
at:
	aV = aT >> (uint(aU) % 32)
	goto au
C:
	m.StepsLeft = b - 1
	Fn505(m, ab, o, E)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cp = m.G1
	if cp == aY {
		O = ab
		P = n
		V = f
		Q = o
		R = c
		W = U
		S = aY
		goto c
	}
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	h = aZ
	ay = base.B2i32(aZ == 0)
	goto F
G:
	if ay != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	A = cs & 31
ax:
	ac = A - 10
	switch ac {
	case 0:
		af = h
		K = ac
		ag = A
		goto e
	default:
		a2 = A
	case 5:
		goto ay
	case 11:
		ae = h
		a4 = ac
		aA = A
		goto L
	}
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	I = cu
	J = a2
	goto H
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ct = base.B2i32(a1 == 1)
	if a1 == 1 {
		ap = A
		aq = c
		goto f
	}
	af = ct
	K = ac
	ag = A
	goto e
g:
	az = base.I32_rotl(h, int32(31))
	if int32(1)<<(uint(az)%32)&43 != 0 {
		goto aA
	}
	a0 = 0
aB:
	if a0 != 0 {
		a2 = az
		goto az
	}
	A = h&1 | 20
	goto ax
aA:
	a0 = base.B2i32(uint32(az) <= 5)
	goto aB
I:
	a3 = 1
	m.StepsLeft = b - 1
	cw = Fn10915(m, h, I, a3, i)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == a3 {
		O = h
		P = I
		V = f
		Q = J
		R = c
		W = U
		S = 2
		goto c
	}
	ad = cw
	goto J
K:
	cz = base.B2i32(ad == 0)
	if ad == 0 {
		af = cz
		K = I
		ag = J
		goto e
	}
	ap = J
	aq = c
	goto f
M:
	cB = base.B2i32(uint32(ae) < 2)
	if uint32(ae) < 2 {
		ap = aA
		aq = c
		goto f
	}
	a5 = cB
	goto N
O:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if cD != 0 {
		goto aC
	}
	bx = float64(1)
aD:
	ah = i + 24
	ar = bx
	ai = 1
	goto P
aC:
	bx = float64(-1)
	goto aD
Q:
	m.StepsLeft = b - 1
	Fn501(m, l, ar, ah, p)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		O = ah
		P = K
		V = ar
		Q = ai
		R = c
		W = U
		S = 3
		goto c
	}
	goto R
T:
	m.StepsLeft = b - 1
	Fn501(m, l, D, aj, p)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		O = t
		P = u
		V = by
		Q = aj
		R = aB
		W = D
		S = 4
		goto c
	}
	goto U
V:
	if base.F64_lt(D, float64(0)) != 0 {
		goto aE
	}
	am = 0
	if t < am {
		goto aF
	}
	an = t
aG:
	if uint32(an-13) < 4294967284 {
		k = am
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(base.B2i32(cN&3 == ba)*52+an<<2)+uint32(_consts[6])))
	if u < ba {
		goto aH
	}
	ao = u
aI:
	if ao <= 0 {
		k = am
		goto a
	}
	if bb < ao {
		k = am
		goto a
	}
	bc = an
	N = ao
aJ:
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = base.B2i32(v < 3)
	j = bd - cO
	if base.F64_eq(D, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aK
	}
	if v < 3 {
		goto aL
	}
	aE = v
aM:
	cS = base.I32_div_s(aE*979-2919, int32(32))
	bj = j * 1461
	bk = 2
	if j < 0 {
		goto aN
	}
	bl = int32(uint32(bj) >> (uint(bk) % 32))
aO:
	if j < 0 {
		goto aP
	}
	cU = base.I32_div_u_s(j, int32(100))
	aF = cU
aQ:
	bn = N + cS + bl - aF + aF>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(bn), D) != 0 {
		goto aR
	}
	bq = bn
	br = 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
aT:
	k = 1
	goto a
aE:
	a6 = 0
	if t < a6 {
		goto aU
	}
	ak = t
aV:
	if uint32(ak-13) < 4294967284 {
		k = a6
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	cK = base.I32_rem_s(L, int32(100))
	if L&3 == 0 {
		goto aW
	}
aX:
	if L < 0 {
		goto aY
	}
	cM = base.I32_rem_u_s(L, int32(400))
	a7 = cM
aZ:
	a8 = base.B2i32(a7 == 0)
a0:
	aC = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a8*52+ak<<2)+uint32(_consts[6])))
	if u < aC {
		goto a1
	}
	al = u
a2:
	if al <= 0 {
		k = aC
		goto a
	}
	if al <= a9 {
		bc = ak
		N = al
		goto aJ
	}
	k = aC
	goto a
aU:
	ak = t + 13
	goto aV
aW:
	if cK != 0 {
		a8 = 1
		goto a0
	}
	goto aX
aY:
	cL = base.I32_rem_u_s(L^-1, int32(400))
	a7 = 399 - cL
	goto aZ
a1:
	al = a9 + u + 1
	goto a2
aF:
	an = t + 13
	goto aG
aH:
	ao = bb + u + 1
	goto aI
aK:
	if v < 3 {
		goto a3
	}
	be = v
a4:
	cP = base.I32_div_s(be*979-2919, int32(32))
	bf = j * 1461
	bg = 2
	if j < 0 {
		goto a5
	}
	bh = int32(uint32(bf) >> (uint(bg) % 32))
a6:
	if j < 0 {
		goto a7
	}
	cR = base.I32_div_u_s(j, int32(100))
	aD = cR
a8:
	*(*int32)(unsafe.Add(a, uint32(E))) = N + cP + bh - aD + aD>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto aT
a3:
	be = v + 12
	goto a4
a5:
	bh = bf >> (uint(bg) % 32)
	goto a6
a7:
	bi = -1
	cQ = base.I32_div_u_s(j^bi, int32(100))
	aD = cQ ^ bi
	goto a8
aL:
	aE = v + 12
	goto aM
aN:
	bl = bj >> (uint(bk) % 32)
	goto aO
aP:
	bm = -1
	cT = base.I32_div_u_s(j^bm, int32(100))
	aF = cT ^ bm
	goto aQ
aR:
	bo = 0
	if v < 3 {
		goto a9
	}
	bp = bo
ba:
	bq = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(bd+bp+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aE+1), float64(30.6001)))), base.F64_convert_i32_s(N)), float64(-1524)))
	br = bo
	goto aS
a9:
	bp = -1
	goto ba
X:
	k = 0
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	bu = 1
	goto Z
aa:
	m.G0 = i + 32
	m.StepsLeft = b
	return k
}
func Fn582(m *base.Module, l0 int32, l1 int32) int32 {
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
	fx = Fn9671(m, aQ, aR, aP)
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
	fB = *(*int32)(unsafe.Add(a, _consts[8]))
	b7 = fB
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5099(m, b7, 25300731, 0)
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
	gg = Fn9671(m, aV, aW, aU)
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
	gk = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = gk
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5099(m, ch, 25300731, 0)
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
	gZ = Fn9671(m, a0, a1, aZ)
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
	g3 = *(*int32)(unsafe.Add(a, _consts[8]))
	cr = g3
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5099(m, cr, 25300731, 0)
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
	hH = Fn9671(m, a5, a6, a4)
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
	hL = *(*int32)(unsafe.Add(a, _consts[8]))
	cB = hL
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5099(m, cB, 25300731, 0)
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
	h3 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	h6 = Fn10027(m, 25221362, ef)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = cC
	goto b7
T:
	m.StepsLeft = b - 1
	ia = Fn10035(m, cD)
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
	iy = Fn9649(m, bc)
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
	Fn9654(m, bd)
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
	iJ = Fn4270(m, bf, be, bg, 0, ao, 7)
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
	Fn4277(m, bh)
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
	i4 = Fn10915(m, t, 43, ep, az)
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
	i7 = Fn6067(m, ax, A, bo)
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
	ja = *(*int32)(unsafe.Add(a, _consts[10]))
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
	jd = Fn10027(m, 25228254, 3)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = cH
	goto cF
aj:
	m.StepsLeft = b - 1
	jh = Fn10035(m, cI)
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
	jE = Fn9649(m, bt)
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
	Fn9654(m, bu)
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
	jP = Fn4270(m, bw, bv, bx, 0, ar, 7)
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
	Fn4277(m, by)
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
	j9 = Fn6067(m, ax, aF, at)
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
	kc = *(*int32)(unsafe.Add(a, _consts[11]))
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
	kf = Fn10027(m, 25170281, 4)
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
	*(*int32)(unsafe.Add(a, _consts[11])) = cM
	goto dd
av:
	m.StepsLeft = b - 1
	kj = Fn10035(m, cN)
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
	kG = Fn9649(m, bK)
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
	Fn9654(m, bL)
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
	kR = Fn4270(m, bN, bM, bO, 0, av, 7)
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
	Fn4277(m, bP)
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
	lb = Fn6067(m, ax, bF, cR)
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
func Fn1093(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bS, bT, bU, bV, bW, h, bX, bY, bZ, b0, b1, b2, b3, b4, d int32
	var c, aY, av, Z, A, aZ, i, b5, b6, b7, b8, b9, ca, cb, e, cc int32
	var cd, a0, ce, aa, f, cf, cg, ch, ab, g, ci, a1, aw, ax, cj, a2 int32
	var ac, ad, ck, B, cl, a3, a4, cm, cn, C, co, ay, cp, L, a5, cq int32
	var ae, a6, af, cr, ag, ah, N, O, cs, ct, a7, cu, az, cv, a8, ai int32
	var aA, P, a9, cw, D, ba, aB, aj, bb, bc, bd, be, bf, E, Q, j int32
	var v, w, cx, bg, cy, bh, aC, bi, aD, cz, bj, ak, cA, aE, cB, R int32
	var S, al, cC, cD, cE, x, bk, k, bl, am, y, cF, bm, aF, aG, cG int32
	var bn, an, ao, cH, F, cI, bo, cJ, cK, G, cL, aH, cM, T, bp, cN int32
	var aI, bq, aJ, ap, aq, U, V, cO, cP, cQ, aK, cR, br, W, aL, X int32
	var aM, cS, H, aN, bs, bt, I, Y, z, J, K, cT, cU, cV, bu, aO int32
	var bv, aP, cW, bw, ar, cX, aQ, cY, as, at, aR, cZ, c0, bx, by, bz int32
	var bA, bB, bC, c1, c2, bD, bE, bF, bG, bH, bI, bJ, bK, c3, bL, aS int32
	var aT, aU, aV, aW, c4, c5, au, c6, c7, c8, bM, bN, bO, bP, bQ, bR int32
	var c9, da, aX, db, dc, dd, l, n, o, p, q, r, s, de, df, dg int32
	var dh, di, dj, t, dk, dl, dm int32
	var dn, do int64
	u = 0
	bS = m.G1
	if bS == 2 {
		goto d
	}
	d = l0
	c = l1
	aY = u
	av = u
	Z = u
	A = u
	aZ = u
	i = u
e:
	b5 = m.G1
	if b5 == 2 {
		goto f
	}
	e = u
g:
	cc = m.G1
	if cc == 0 {
		goto h
	}
	aa = aY
	f = aZ
i:
	cf = m.G1
	if cf == 0 {
		goto j
	}
	ab = aa
	g = av
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	aw = ab
	ax = Z
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	ac = aw
	ad = ax
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	B = A
q:
	cl = m.G1
	a3 = 0
	if base.B2i32(cl == a3)|base.B2i32(e == a3) != 0 {
		goto r
	}
	C = g
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	L = C
	a5 = B
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	ag = ac
	ah = ad
	N = a5
	O = i
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	az = L
y:
	cv = m.G1
	if cv == 0 {
		E = ag
		Q = az
		j = ah
		v = N
		w = O
		goto b
	}
	a8 = ag
	ai = az
	aA = ah
	P = N
	a9 = O
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	bc = a8
	bd = ai
	be = aA
	bf = a9
B:
	E = bc
	Q = bd
	j = be
	v = P
	w = bf
b:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	R = d
	S = E
	al = Q
D:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cE = m.G1
	if cE == 0 {
		bx = R
		by = S
		bz = al
		bA = j
		bB = v
		bC = w
		goto G
	}
	x = R
	bk = S
	k = al
	bl = j
	am = v
	y = w
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	aF = bk
	aG = bl
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	an = aF
	ao = aG
L:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	F = am
N:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	G = k
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
	T = G
	bp = F
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
	ap = an
	aq = ao
	U = bp
	V = y
T:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	aK = T
V:
	cR = m.G1
	if cR == 0 {
		I = ap
		Y = aK
		z = aq
		J = U
		K = V
		goto c
	}
	br = ap
	W = aK
	aL = aq
	X = U
	aM = V
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	bs = br
	bt = aL
Y:
	I = bs
	Y = W
	z = bt
	J = X
	K = aM
c:
	cT = m.G1
	if cT == 0 {
		goto Z
	}
	as = x
	at = I
	aR = Y
aa:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
ac:
	bx = as
	by = at
	bz = aR
	bA = z
	bB = J
	bC = K
G:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	bE = bx
ae:
	bF = bE
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
af:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
	bL = bF
	aS = bG
	aT = bH
	aU = bI
	aV = bJ
	aW = bK
ah:
	c4 = m.G1
	if c4 == 0 {
		goto ai
	}
	au = bL
aj:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
al:
	c8 = m.G1
	if c8 == 0 {
		goto am
	}
	bM = au
	bN = aS
	bO = aT
	bP = aU
	bQ = aV
	bR = aW
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
	aX = bM
ap:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
ar:
	dd = m.G1
	if dd == 0 {
		goto as
	}
	m.StepsLeft = b
	return
d:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bX
	c = b4
	aY = bY
	av = bZ
	Z = b0
	A = b1
	aZ = b2
	i = b3
	goto e
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = s
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return
f:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	e = cb
	goto g
h:
	cd = m.G0
	a0 = cd - 16
	m.G0 = a0
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = base.B2i32(ce == d)
	f = a0
	goto i
j:
	if aa != 0 {
		bF = d
		bG = aa
		bH = av
		bI = Z
		bJ = A
		bK = i
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = ch
	g = cg
	goto k
l:
	if ab != 0 {
		x = d
		bk = ab
		k = g
		bl = Z
		am = A
		y = i
		goto H
	}
	a1 = g + 16
	aw = base.B2i32(4096 <= uint32(a1))
	ax = a1
	goto m
n:
	if aw != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		ac = base.B2i32(a2 == 0)
		ad = a2
		goto o
	}
	E = g
	Q = g
	j = ax
	v = A
	w = i
	goto b
p:
	if ac != 0 {
		L = g
		a5 = A
		goto u
	}
	B = c + 56
	goto q
r:
	a4 = 1
	m.StepsLeft = b - 1
	cm = Fn12712(m, B, a4, g, ad)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == a4 {
		l = d
		n = ac
		o = g
		p = ad
		q = B
		r = i
		s = 0
		goto a
	}
	C = cm
	goto s
t:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cp = base.B2i32(uint32(C) < uint32(ay))
	if uint32(C) < uint32(ay) {
		a8 = cp
		ai = C
		aA = ay
		P = B
		a9 = i
		goto z
	}
	E = 0
	Q = C
	j = 16
	v = B
	w = i
	goto b
v:
	ae = 0
	a6 = 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = base.B2i32(af == ae)
	if af == ae {
		E = ae
		Q = L
		j = a6
		v = af
		w = cr
		goto b
	}
	ag = ae
	ah = a6
	N = af
	O = c + 56
	goto w
x:
	m.StepsLeft = b - 1
	ct = Fn9599(m, N, O, L)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cu = m.G1
	if cu == a7 {
		l = d
		n = ag
		o = L
		p = ah
		q = N
		r = O
		s = a7
		goto a
	}
	az = ct
	goto y
A:
	D = aA - ai
	ba = 0
	aB = base.B2i32(D == ba)
	if aB == ba {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	aj = D + 16
	bb = base.B2i32(4096 <= uint32(aj))
	if 4096 <= uint32(aj) {
		bL = d
		aS = D
		aT = bb
		aU = aj
		aV = P
		aW = aB
		goto ah
	}
	bc = D
	bd = bb
	be = aj
	bf = aB
	goto B
at:
	base.MemoryCopy(m, P, ai+P, D)
	goto au
C:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	bg = c + E
	dn = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(bg)+64)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(bg)+56)) = do
	cy = 34
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(cy)
	bh = f + 15
	if d != 0 {
		goto av
	}
	ak = bh
aw:
	cA = 120
	*(*uint8)(unsafe.Add(a, uint32(ak-1))) = uint8(cA)
	aE = ak - 3
	cB = 12322
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cB)
	R = aE
	S = f - aE + 16
	al = ak
	goto D
av:
	aC = d
	bi = bh
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = bi - 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cz)
	bj = int32(uint32(aC) >> 4)
	if bj != 0 {
		aC = bj
		bi = aD
		goto ax
	}
	ak = aD
	goto aw
E:
	m.StepsLeft = b - 1
	Fn1082(m, c, R, S)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		l = R
		n = S
		o = al
		p = j
		q = v
		r = w
		s = 2
		goto a
	}
	goto F
I:
	bm = k + 2
	aF = base.B2i32(4096 <= uint32(bm))
	aG = bm
	goto J
K:
	if aF != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
		an = base.B2i32(bn == 0)
		ao = bn
		goto L
	}
	I = k
	Y = k
	z = aG
	J = am
	K = y
	goto c
M:
	if an != 0 {
		T = k
		bp = am
		goto R
	}
	F = c + 56
	goto N
O:
	bo = 1
	m.StepsLeft = b - 1
	cJ = Fn12712(m, F, bo, k, ao)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == bo {
		l = x
		n = an
		o = k
		p = ao
		q = F
		r = y
		s = 3
		goto a
	}
	G = cJ
	goto P
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cM = base.B2i32(uint32(G) < uint32(aH))
	if uint32(G) < uint32(aH) {
		br = cM
		W = G
		aL = aH
		X = F
		aM = y
		goto W
	}
	I = 0
	Y = G
	z = 2
	J = F
	K = y
	goto c
S:
	aI = 0
	bq = 2
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == aI {
		I = aI
		Y = T
		z = bq
		J = aJ
		K = y
		goto c
	}
	ap = aI
	aq = bq
	U = aJ
	V = c + 56
	goto T
U:
	m.StepsLeft = b - 1
	cP = Fn9599(m, U, V, T)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		l = x
		n = ap
		o = T
		p = aq
		q = U
		r = V
		s = 4
		goto a
	}
	aK = cP
	goto V
X:
	H = aL - W
	if H != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	aN = H + 2
	if 4096 <= uint32(aN) {
		bM = x
		bN = H
		bO = W
		bP = aN
		bQ = X
		bR = aM
		goto an
	}
	bs = H
	bt = aN
	goto Y
ay:
	base.MemoryCopy(m, X, W+X, H)
	goto az
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	cU = 8236
	*(*uint16)(unsafe.Add(a, uint32(c+I)+56)) = uint16(cU)
	cV = 34
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(cV)
	bu = f + 15
	if x != 0 {
		goto aA
	}
	ar = bu
aB:
	cX = 120
	*(*uint8)(unsafe.Add(a, uint32(ar-1))) = uint8(cX)
	aQ = ar - 3
	cY = 12322
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(cY)
	as = aQ
	at = f - aQ + 16
	aR = ar
	goto aa
aA:
	aO = x
	bv = bu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = bv - 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aO&15)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cW)
	bw = int32(uint32(aO) >> 4)
	if bw != 0 {
		aO = bw
		bv = aP
		goto aC
	}
	ar = aP
	goto aB
ab:
	m.StepsLeft = b - 1
	Fn1082(m, c, as, at)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		l = as
		n = at
		o = aR
		p = z
		q = J
		r = K
		s = 5
		goto a
	}
	goto ac
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bD = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bD
	bE = bD
	goto ae
ag:
	m.G0 = f + 16
	m.StepsLeft = b
	return
ai:
	c5 = *(*int32)(unsafe.Add(a, _consts[12]))
	au = c5
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25219207, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		l = au
		n = aS
		o = aT
		p = aU
		q = aV
		r = aW
		s = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	da = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = da
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5099(m, aX, 25219207, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		l = aX
		n = bN
		o = bO
		p = bP
		q = bQ
		r = bR
		s = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1914(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eR, eS, eT, eU, eV, v, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, aO, cD, bH, aP, bI, X, cE, G, H, I, e6, e7, e8, e9, fa int32
	var fb, fc, i, fd, cF, cG, bJ, C, fe, cH, aQ, ff, fg, fh, fi, fj int32
	var bK, fk, fl, fm, w, al, cI, fn, fo, fp, fq, fr, fs, ft, am, fu int32
	var Y, fv, fw, cJ, cK, cL, Z, aa, fx, bL, cM, fy, cN, fz, fA, fB int32
	var cO, fC, an, cP, ao, ap, fD, cQ, fE, fF, cR, bM, bN, fG, fH, aR int32
	var fI, fJ, fK, cS, cT, cU, fL, fM, bO, fN, fO, fP, aS, aT, aU, aV int32
	var fQ, fR, fS, fT, fU, fV, bP, fW, fX, fY, cV, fZ, c, f0, cW, cX int32
	var f1, cY, aW, bQ, aX, f2, f3, ab, cZ, c0, c1, f4, aq, f5, f6, c2 int32
	var bR, bS, c3, bT, bU, aY, f7, c4, f8, f9, aZ, c5, c6, c7, c8, ar int32
	var c9, da, ga, a0, bV, db, a1, dc, dd, de, df, dg, bW, bX, a2, bY int32
	var gb, dh, gc, gd, as, bZ, at, ac, ad, ge, gf, a3, gg, gh, di, dj int32
	var gi, a4, b0, a5, gj, b1, gk, gl, gm, gn, gp, a6, gq, gr, gs, gt int32
	var a7, b2, b3, dk, gu, gv, gw, gx, gy, gz, gA, dl, gB, gC, gD, b4 int32
	var b5, gE, dm, gF, gG, dn, gH, gI, gJ, gK, gL, gM, gN, a8, gO, gP int32
	var gQ, do, gR, x, gS, a9, dp, gT, gU, dq, dr, b6, gV, ds, dt, gW int32
	var gX, ba, gY, au, O, bb, ae, P, Q, R, gZ, g0, g1, du, g2, g3 int32
	var bc, g4, g5, g6, g7, g8, g9, ha, hb, bd, hc, hd, he, hf, hg, hh int32
	var hi, b7, hj, dv, hk, hl, be, hm, hn, dw, ho, hp, dx, dy, hq, hr int32
	var hs, ht, hu, dz, hv, hw, hx, hy, hz, hA, hB, dA, bf, b8, hC, hD int32
	var hE, af, hF, bg, bh, b9, hG, hH, hI, dB, h, S, D, bi, hJ, hK int32
	var ca, dC, dD, dE, hL, cb, hM, cc, dF, dG, hN, hO, cd, dH, dI, dJ int32
	var hP, hQ, dK, ag, T, ah, ce, dL, dM, U, dN, dO, dP, dQ, dR, hR int32
	var bj, av, g, hS, aw, hT, ax, hU, ay, az, hV, dS, hW, bk, hX, hY int32
	var hZ, h0, dT, h1, bl, h2, h3, h4, h5, dU, h6, bm, h7, h8, h9, ia int32
	var dV, ib, bn, ic, id, ie, ig, dW, dX, dY, dZ, V, d0, d1, d2, d3 int32
	var ih, ii, ij, ik, il, d4, d, e, f, im, d5, in, d6, io, d7, ip int32
	var d8, iq, d9, ir, ea, is, eb, it, ec, iu, ed, iv, ee, iw, ef, ix int32
	var eg, iy, eh, iz, ei, iA, ej, iB, ek, iC, el, iD, em, iE, en, iF int32
	var cf, cg, bo, ch, y, eo, iG, J, E, iH, z, ep, iI, iJ, eq, iK int32
	var iL, er, iM, iN, es, iO, iP, et, iQ, iR, eu, iS, iT, ev, ew, iU int32
	var iV, ex, ey, ci, bp, K, L, iW, iX, cj, iY, ez, iZ, ck, i0, i1 int32
	var cl, i2, i3, cm, i4, i5, cn, i6, i7, co, i8, i9, N, eA, eB, eC int32
	var cp, ja, bq, cq, cr, cs, ct, jb, jc, jd, eD, je, A, ai, cu, cv int32
	var cw, aA, aB, aC, aD, jf, eE, jg, jh, cx, ji, jj, eF, jk, eG, br int32
	var aE, aF, aj, jl, jm, jn, bs, jo, jp, jq, bt, jr, js, bu, jt, ju int32
	var jv, jw, jx, aG, jy, jz, jA, jB, jC, aH, F, cy, eH, cz, jD, jE int32
	var jF, jG, jH, jI, jJ, aI, jK, jL, aJ, jM, jN, bv, jO, eI, jP, jQ int32
	var eJ, jR, W, jS, eK, bw, aK, jT, eL, eM, bx, jU, jV, eN, jW, aL int32
	var jX, jY, by, jZ, j0, j1, eO, j2, ak, bz, cA, j3, j4, j5, j6, bA int32
	var cB, cC, j7, j8, j9, eP, ka, bB, bC, bD, bE, bF, kb, kc, kd, ke int32
	var kf, kg, aM, kh, ki, kj, bG, kk, eQ, aN, kl, j, k, l, n, o int32
	var p, q, r, s, t, km, kn, ko, kp, kq, kr, B, ks, kt, ku int32
	u = 0
	eR = m.G1
	if eR == 2 {
		goto s
	}
	aO = l0
	cD = u
	bH = u
	aP = u
	bI = u
	X = u
	cE = u
	G = u
	H = u
	I = u
t:
	e6 = m.G1
	if e6 == 2 {
		goto u
	}
	i = u
v:
	fd = m.G1
	if fd == 0 {
		goto w
	}
	bJ = cD
	C = cE
x:
	fe = m.G1
	cH = 0
	if base.B2i32(fe == cH)|base.B2i32(i == cH) != 0 {
		goto y
	}
	c = aO
z:
	f0 = m.G1
	if f0 == 0 {
		goto A
	}
	aW = bJ
	bQ = bH
	aX = bI
B:
	f2 = m.G1
	if f2 == 0 {
		goto C
	}
	ab = aX
D:
	cZ = aW
	c0 = bQ
	c1 = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = m.G1
	if f4 == 0 {
		goto F
	}
	bT = cZ
	bU = c0
	aY = c1
G:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
I:
	f9 = m.G1
	if f9 == 0 {
		goto J
	}
	c6 = bT
	c7 = bU
K:
	c8 = c6
	ar = c7
	c9 = aY
	da = ab
L:
	ga = m.G1
	if ga == 0 {
		goto M
	}
	bW = c8
	bX = c9
	a2 = da
	bY = X
N:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	gd = m.G1
	if gd == 0 {
		aN = a2
		goto c
	}
	as = bW
	bZ = ar
	at = bX
	ac = a2
	ad = bY
i:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
	a3 = bZ
R:
	gg = m.G1
	if gg == 0 {
		goto S
	}
	a4 = as
	b0 = a3
	a5 = at
T:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
	x = ac
V:
	gS = m.G1
	if gS == 0 {
		goto W
	}
	au = a4
	O = b0
	bb = a5
	ae = ad
	P = G
	Q = H
	R = I
X:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	du = bb
Z:
	g2 = m.G1
	if g2 == 0 {
		goto aa
	}
	bc = du
ab:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
ad:
	hB = m.G1
	if hB == 0 {
		goto ae
	}
	bf = au
	b8 = bc
af:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	af = b8
ah:
	hF = m.G1
	if hF == 0 {
		goto ai
	}
	bq = c
	cq = bf
	cr = af
	cs = ae
	ct = P
aj:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
	eD = bq
al:
	je = m.G1
	if je == 0 {
		aN = x
		goto c
	}
	A = eD
	ai = cq
	cu = O
	cv = cr
	cw = x
	aA = cs
	aB = ct
	aC = Q
	aD = R
j:
	jf = m.G1
	if jf == 0 {
		goto am
	}
	br = ai
	aE = cu
	aF = cv
	aj = cw
an:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	bs = br
ap:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
	bt = aE
ar:
	jr = m.G1
	if base.B2i32(jr == 0)&base.B2i32(bt == 2) != 0 {
		aN = aj
		goto c
	}
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 10) != 0 {
		goto as
	}
	eQ = aj
at:
	aN = eQ
c:
	kl = m.G1
	if kl == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 40
	eV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	eX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aO = eW
	cD = e5
	bH = eX
	aP = e4
	bI = eY
	X = eZ
	cE = e0
	G = e1
	H = e2
	I = e3
	goto t
a:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = t
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 40
	m.StepsLeft = b
	return 0
u:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	i = fc
	goto v
w:
	cF = m.G0
	cG = cF - 16
	m.G0 = cG
	bJ = cF
	C = cG
	goto x
y:
	aQ = 0
	ff = m.G1
	if ff == 2 {
		goto av
	}
	w = aO
	al = aQ
	cI = aQ
aw:
	fn = m.G1
	if fn == 2 {
		goto ax
	}
	am = aQ
ay:
	fu = m.G1
	if fu != 0 {
		goto az
	}
	Y = base.B2i32(w == 0)
aA:
	fv = m.G1
	if fv == 0 {
		goto aB
	}
	cL = aQ
	Z = al
	aa = Y
aC:
	fx = m.G1
	if fx == 0 {
		goto aD
	}
aE:
	fy = m.G1
	cN = 0
	if base.B2i32(fy == cN)|base.B2i32(am == cN) != 0 {
		goto aF
	}
aG:
	fA = m.G1
	if fA == 0 {
		goto aH
	}
aI:
	fB = m.G1
	if fB == 0 {
		goto aJ
	}
	ao = Z
	ap = aa
h:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(am == 1) != 0 {
		goto aK
	}
aL:
	fF = m.G1
	if fF == 0 {
		goto aM
	}
	cR = w
	bM = ao
	bN = ap
aN:
	fG = m.G1
	if fG == 0 {
		goto aO
	}
	aR = cR
aP:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(am == 2) != 0 {
		goto aQ
	}
aR:
	fK = m.G1
	if fK == 0 {
		goto aS
	}
	cS = aR
	cT = bM
	cU = bN
aT:
	fL = m.G1
	if fL == 0 {
		goto aU
	}
	bO = cS
aV:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(am == 3) != 0 {
		goto aW
	}
aX:
	fP = m.G1
	if fP == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fZ = m.G1
	if fZ == 1 {
		j = aO
		k = bJ
		l = bH
		n = aP
		o = bI
		p = X
		q = G
		r = H
		s = I
		t = 0
		goto a
	}
	c = cV
	goto z
av:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	fl = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	w = fk
	al = fm
	cI = fl
	goto aw
d:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aV
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aS
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = aT
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	cV = 0
	goto k
ax:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	am = ft
	goto ay
az:
	Y = cI
	goto aA
aB:
	if Y != 0 {
		ao = al
		ap = Y
		goto h
	}
	if w&3 != 0 {
		ao = al
		ap = Y
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if fw&31 != 12 {
		ao = al
		ap = Y
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cK = cJ & -2
	cL = cK
	Z = cJ
	aa = cK
	goto aC
aD:
	bL = cL
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 27717632 {
		goto aI
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	if cM != 0 {
		bL = cM
		goto aZ
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5139(m, aa, 27717632)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aS = w
		aT = Z
		aU = aa
		aV = 0
		goto d
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cO = w + 20
	if Z&1 == 0 {
		goto a0
	}
	an = cO
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP&1 == 0 {
		cR = an
		bM = Z
		bN = aa
		goto aN
	}
	if cP&64 != 0 {
		cS = an
		cT = Z
		cU = aa
		goto aT
	}
	cV = an
	goto k
a0:
	fC = *(*int32)(unsafe.Add(a, uint32(cO)))
	an = fC
	goto a1
aK:
	m.StepsLeft = b - 1
	Fn5140(m, w, 25269691)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fE = m.G1
	if fE == cQ {
		aS = w
		aT = ao
		aU = ap
		aV = cQ
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fH = *(*int32)(unsafe.Add(a, _consts[16]))
	aR = fH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5099(m, aR, 25238637, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		aS = aR
		aT = bM
		aU = bN
		aV = 2
		goto d
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	fM = *(*int32)(unsafe.Add(a, _consts[17]))
	bO = fM
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5099(m, bO, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aS = bO
		aT = cT
		aU = cU
		aV = 3
		goto d
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cX != 0 {
		goto a2
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cY = f1
a3:
	aW = cY
	bQ = cW
	aX = cW & 4
	goto B
a2:
	cY = cX
	goto a3
C:
	if aX != 0 {
		c8 = aW
		ar = bQ
		c9 = aP
		da = aX
		goto L
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ab = f3
	goto D
F:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = base.B2i32(aq == 2)
	if aq == 2 {
		goto a4
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = c2
	bS = f6 - c2
a5:
	c3 = base.B2i32(ab <= bS)
	if ab <= bS {
		as = aq
		bZ = c3
		at = bR
		ac = ab
		ad = X
		goto i
	}
	bT = aq
	bU = c3
	aY = bR
	goto G
a4:
	bR = f5
	bS = 0
	goto a5
H:
	m.StepsLeft = b - 1
	Fn1948(m, c, 2)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	f8 = m.G1
	if f8 == c4 {
		j = c
		k = bT
		l = bU
		n = aY
		o = ab
		p = X
		q = G
		r = H
		s = I
		t = c4
		goto a
	}
	goto I
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = base.B2i32(aZ&4 == 0)
	if aZ&4 == 0 {
		cZ = c5
		c0 = aZ
		c1 = aY
		goto E
	}
	c6 = c5
	c7 = aZ
	goto K
M:
	a0 = 2
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = base.B2i32(bV == a0)
	if db == 0 {
		goto a6
	}
	de = db
	df = X
a7:
	dg = ar & 512
	if dg != 0 {
		aN = a0
		goto c
	}
	bW = dg
	bX = de
	a2 = a0
	bY = df
	goto N
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	dd = base.B2i32(a1 != dc)
	if a1 != dc {
		as = bV
		bZ = ar
		at = dd
		ac = a0
		ad = a1
		goto i
	}
	de = dd
	df = a1
	goto a7
O:
	dh = 2
	m.StepsLeft = b - 1
	Fn1958(m, c, dh)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		j = c
		k = bW
		l = ar
		n = bX
		o = a2
		p = bY
		q = G
		r = H
		s = I
		t = dh
		goto a
	}
	goto P
Q:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a3 = base.B2i32(gf == 0)
	goto R
S:
	if a3 != 0 {
		A = c
		ai = as
		cu = a3
		cv = at
		cw = ac
		aA = ad
		aB = G
		aC = H
		aD = I
		goto j
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+136))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(gh+71))))
	dj = base.B2i32(di&1 == 0)
	if di&1 == 0 {
		A = c
		ai = as
		cu = dj
		cv = at
		cw = ac
		aA = ad
		aB = G
		aC = H
		aD = I
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+132))
	a4 = gi
	b0 = dj
	a5 = 0
	goto T
U:
	b1 = 0
	gk = m.G1
	if gk == 2 {
		goto a8
	}
	a7 = b1
	b2 = 10
	b3 = a4
	dk = b1
a9:
	gu = m.G1
	if gu == 2 {
		goto ba
	}
	dl = b1
bb:
	gB = m.G1
	if gB == 0 {
		goto bc
	}
	b4 = b3
	b5 = dk
bd:
	gE = m.G1
	dm = 0
	if base.B2i32(gE == dm)|base.B2i32(dl == dm) != 0 {
		goto be
	}
	dn = a7
bf:
	gH = m.G1
	if gH == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		j = c
		k = a4
		l = b0
		n = a5
		o = ac
		p = ad
		q = G
		r = H
		s = I
		t = 3
		goto a
	}
	x = do
	goto V
a8:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 16
	gp = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(a6)))
	gr = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = gq
	b2 = gr
	b3 = gs
	dk = gt
	goto a9
bh:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	do = 0
	goto l
ba:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	dl = gA
	goto bb
bc:
	gC = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	gD = Fn4619(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = gD
	b5 = gC
	goto bd
be:
	m.StepsLeft = b - 1
	gF = Fn9585(m, b5, a7, b2, b4)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bh
	}
	dn = gF
	goto bf
bg:
	do = dn
	goto l
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = a9 + 16
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if gT&32 != 0 {
		goto bi
	}
	dq = dp
bj:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b6 = dq + dr
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b6
	if a9 != 2 {
		goto bk
	}
	ds = a5
bl:
	dt = x + 16
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if gW&32 != 0 {
		goto bm
	}
	ba = dt
bn:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	au = b6
	O = ba
	bb = b6 + ds
	ae = gY
	P = C + 12
	Q = C + 8
	R = ba + 10
	goto X
bi:
	gU = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = gU
	goto bj
bk:
	gV = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ds = gV - dr
	goto bl
bm:
	gX = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = gX
	goto bn
Y:
	m.StepsLeft = b - 1
	g0 = Fn10540(m, ae, P, bb, Q, R, 393216)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		j = c
		k = au
		l = O
		n = bb
		o = x
		p = ae
		q = P
		r = Q
		s = R
		t = 4
		goto a
	}
	du = g0
	goto Z
aa:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bc = g3
	goto ab
ac:
	g5 = m.G1
	if g5 == 2 {
		goto bo
	}
	bd = bc
bp:
	hc = m.G1
	if hc == 2 {
		goto bq
	}
	b7 = 0
br:
	hj = m.G1
	dv = 0
	if base.B2i32(hj == dv)|base.B2i32(b7 == dv) != 0 {
		goto bs
	}
	be = bd
bt:
	hm = m.G1
	if base.B2i32(hm == 0)&base.B2i32(be == 2) != 0 {
		goto m
	}
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(b7 == 1) != 0 {
		goto bu
	}
bv:
	hp = m.G1
	if hp == 0 {
		goto bw
	}
m:
	hA = m.G1
	if hA == 1 {
		j = c
		k = au
		l = O
		n = bc
		o = x
		p = ae
		q = P
		r = Q
		s = R
		t = 5
		goto a
	}
	goto ad
bo:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bd = hb
	goto bp
n:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = dy
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + dz
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dx
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + dz
	goto m
bq:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	b7 = hi
	goto br
bs:
	m.StepsLeft = b - 1
	hk = Fn10552(m, bd)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		dx = bd
		dy = 0
		goto n
	}
	be = hk
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, be)
	a = m.M
	b = m.StepsLeft
	dw = 1
	ho = m.G1
	if ho == dw {
		dx = be
		dy = dw
		goto n
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bf = dA - au
	b8 = dA
	goto af
ag:
	m.StepsLeft = b - 1
	hD = Fn1960(m, c, bf, 2)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		j = c
		k = bf
		l = O
		n = b8
		o = x
		p = ae
		q = P
		r = Q
		s = R
		t = 6
		goto a
	}
	af = hD
	goto ah
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bh <= bg {
		goto bx
	}
	b9 = af + 16
	hG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if hH&32 != 0 {
		goto by
	}
	dB = b9
bz:
	h = dB + bg
	S = bh - bg
	D = 0
	if h == D {
		goto bA
	}
	bi = hG ^ -1
	if 23 <= uint32(S) {
		goto bB
	}
	cf = bi
	cg = h
	bo = S
bC:
	if 8 <= uint32(bo) {
		goto bD
	}
	bp = cf
	K = cg
	L = bo
bE:
	if L == 0 {
		N = bp
		goto b
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	iX = *(*int32)(unsafe.Add(a, uint32((iW^bp)&255<<2)+uint32(_consts[19])))
	cj = iX ^ int32(uint32(bp)>>8)
	if L == 1 {
		N = cj
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ez = 2
	iZ = *(*int32)(unsafe.Add(a, uint32((iY^cj)&255<<(uint(ez)%32))+uint32(_consts[19])))
	ck = iZ ^ int32(uint32(cj)>>8)
	if L == ez {
		N = ck
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	i1 = *(*int32)(unsafe.Add(a, uint32((i0^ck)&255<<2)+uint32(_consts[19])))
	cl = i1 ^ int32(uint32(ck)>>8)
	if L == 3 {
		N = cl
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	i3 = *(*int32)(unsafe.Add(a, uint32((i2^cl)&255<<2)+uint32(_consts[19])))
	cm = i3 ^ int32(uint32(cl)>>8)
	if L == 4 {
		N = cm
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32((i4^cm)&255<<2)+uint32(_consts[19])))
	cn = i5 ^ int32(uint32(cm)>>8)
	if L == 5 {
		N = cn
		goto b
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	i7 = *(*int32)(unsafe.Add(a, uint32((i6^cn)&255<<2)+uint32(_consts[19])))
	co = i7 ^ int32(uint32(cn)>>8)
	if L == 6 {
		N = co
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	i9 = *(*int32)(unsafe.Add(a, uint32((i8^co)&255<<2)+uint32(_consts[19])))
	N = i9 ^ int32(uint32(co)>>8)
b:
	eA = N ^ -1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eA
	eB = h
	eC = b9
	cp = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cp
	ja = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bq = ja - O
	cq = cp
	cr = eB
	cs = bh
	ct = eC
	goto aj
bx:
	eB = af
	eC = P
	cp = bg - bh
	goto bG
by:
	hI = *(*int32)(unsafe.Add(a, uint32(b9)))
	dB = hI
	goto bz
bA:
	eA = 0
	goto bF
bB:
	if h&3 == 0 {
		ag = bi
		T = h
		ah = S
		goto e
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	hK = *(*int32)(unsafe.Add(a, uint32((hJ^bi)&255<<2)+uint32(_consts[19])))
	ca = hK ^ int32(uint32(bi)>>8)
	dC = 1
	dD = h + dC
	dE = S - dC
	if dE == 0 {
		goto o
	}
	if dD&3 == 0 {
		goto o
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cb = 2
	hM = *(*int32)(unsafe.Add(a, uint32((hL^ca)&255<<(uint(cb)%32))+uint32(_consts[19])))
	cc = hM ^ int32(uint32(ca)>>8)
	dF = h + cb
	dG = S - cb
	if dG == 0 {
		goto p
	}
	if dF&3 == 0 {
		goto p
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	hO = *(*int32)(unsafe.Add(a, uint32((hN^cc)&255<<2)+uint32(_consts[19])))
	cd = hO ^ int32(uint32(cc)>>8)
	dH = 3
	dI = h + dH
	dJ = S - dH
	if dJ == 0 {
		goto q
	}
	if dI&3 == 0 {
		goto q
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	hQ = *(*int32)(unsafe.Add(a, uint32((hP^cd)&255<<2)+uint32(_consts[19])))
	dK = 4
	ag = hQ ^ int32(uint32(cd)>>8)
	T = h + dK
	ah = S - dK
e:
	ce = base.I32_div_u_s(ah, int32(20))
	dL = ce - 1
	if dL == 0 {
		goto bH
	}
	dM = ag
	U = T
	dN = D
	dO = D
	dP = D
	dQ = D
	dR = dL
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	bj = hR ^ dM
	av = 22
	g = 1020
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(av)%32))&g)+uint32(_consts[20])))
	aw = 14
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	ax = 6
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	ay = 255
	az = 2
	hV = *(*int32)(unsafe.Add(a, uint32(bj&ay<<(uint(az)%32))+uint32(_consts[23])))
	dS = hS ^ (hT ^ (hU ^ hV))
	hW = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bk = hW ^ dQ
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(av)%32))&g)+uint32(_consts[20])))
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bk&ay<<(uint(az)%32))+uint32(_consts[23])))
	dT = hX ^ (hY ^ (hZ ^ h0))
	h1 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bl = h1 ^ dP
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(av)%32))&g)+uint32(_consts[20])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bl&ay<<(uint(az)%32))+uint32(_consts[23])))
	dU = h2 ^ (h3 ^ (h4 ^ h5))
	h6 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bm = h6 ^ dN
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(av)%32))&g)+uint32(_consts[20])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	ia = *(*int32)(unsafe.Add(a, uint32(bm&ay<<(uint(az)%32))+uint32(_consts[23])))
	dV = h7 ^ (h8 ^ (h9 ^ ia))
	ib = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bn = ib ^ dO
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(av)%32))&g)+uint32(_consts[20])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	ig = *(*int32)(unsafe.Add(a, uint32(bn&ay<<(uint(az)%32))+uint32(_consts[23])))
	dW = ic ^ (id ^ (ie ^ ig))
	dX = dR - 1
	if dX != 0 {
		dM = dS
		U = U + 20
		dN = dV
		dO = dW
		dP = dU
		dQ = dT
		dR = dX
		goto bI
	}
	dY = 20
	dZ = dS
	V = T + ce*dY - dY
	d0 = dV
	d1 = dW
	d2 = dU
	d3 = dT
bJ:
	ih = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(V)+4))
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	d4 = il ^ dZ
	d = 8
	e = 255
	f = 2
	im = *(*int32)(unsafe.Add(a, uint32(d4&e<<(uint(f)%32))+uint32(_consts[19])))
	d5 = int32(uint32(d4)>>(uint(d)%32)) ^ im
	in = *(*int32)(unsafe.Add(a, uint32(d5&e<<(uint(f)%32))+uint32(_consts[19])))
	d6 = int32(uint32(d5)>>(uint(d)%32)) ^ in
	io = *(*int32)(unsafe.Add(a, uint32(d6&e<<(uint(f)%32))+uint32(_consts[19])))
	d7 = int32(uint32(d6)>>(uint(d)%32)) ^ io
	ip = *(*int32)(unsafe.Add(a, uint32(d7&e<<(uint(f)%32))+uint32(_consts[19])))
	d8 = ik ^ (ip ^ d1) ^ int32(uint32(d7)>>(uint(d)%32))
	iq = *(*int32)(unsafe.Add(a, uint32(d8&e<<(uint(f)%32))+uint32(_consts[19])))
	d9 = int32(uint32(d8)>>(uint(d)%32)) ^ iq
	ir = *(*int32)(unsafe.Add(a, uint32(d9&e<<(uint(f)%32))+uint32(_consts[19])))
	ea = int32(uint32(d9)>>(uint(d)%32)) ^ ir
	is = *(*int32)(unsafe.Add(a, uint32(ea&e<<(uint(f)%32))+uint32(_consts[19])))
	eb = int32(uint32(ea)>>(uint(d)%32)) ^ is
	it = *(*int32)(unsafe.Add(a, uint32(eb&e<<(uint(f)%32))+uint32(_consts[19])))
	ec = ij ^ (it ^ d0) ^ int32(uint32(eb)>>(uint(d)%32))
	iu = *(*int32)(unsafe.Add(a, uint32(ec&e<<(uint(f)%32))+uint32(_consts[19])))
	ed = int32(uint32(ec)>>(uint(d)%32)) ^ iu
	iv = *(*int32)(unsafe.Add(a, uint32(ed&e<<(uint(f)%32))+uint32(_consts[19])))
	ee = int32(uint32(ed)>>(uint(d)%32)) ^ iv
	iw = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[19])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ iw
	ix = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[19])))
	eg = ii ^ (ix ^ d2) ^ int32(uint32(ef)>>(uint(d)%32))
	iy = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[19])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ iy
	iz = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[19])))
	ei = int32(uint32(eh)>>(uint(d)%32)) ^ iz
	iA = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[19])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ iA
	iB = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[19])))
	ek = ih ^ (iB ^ d3) ^ int32(uint32(ej)>>(uint(d)%32))
	iC = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[19])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ iC
	iD = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[19])))
	em = int32(uint32(el)>>(uint(d)%32)) ^ iD
	iE = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[19])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ iE
	iF = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[19])))
	cf = int32(uint32(en)>>(uint(d)%32)) ^ iF
	cg = V + 20
	bo = ah + ce*-20
	goto bC
o:
	ag = ca
	T = dD
	ah = dE
	goto e
p:
	ag = cc
	T = dF
	ah = dG
	goto e
q:
	ag = cd
	T = dI
	ah = dJ
	goto e
bH:
	dZ = ag
	V = T
	d0 = D
	d1 = D
	d2 = D
	d3 = D
	goto bJ
bD:
	ch = cf
	y = cg
	eo = bo
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	J = 255
	E = 2
	iH = *(*int32)(unsafe.Add(a, uint32((iG^ch)&J<<(uint(E)%32))+uint32(_consts[19])))
	z = 8
	ep = iH ^ int32(uint32(ch)>>(uint(z)%32))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^ep)&J<<(uint(E)%32))+uint32(_consts[19])))
	eq = int32(uint32(ep)>>(uint(z)%32)) ^ iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y+E))))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^eq)&J<<(uint(E)%32))+uint32(_consts[19])))
	er = int32(uint32(eq)>>(uint(z)%32)) ^ iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^er)&J<<(uint(E)%32))+uint32(_consts[19])))
	es = int32(uint32(er)>>(uint(z)%32)) ^ iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	iP = *(*int32)(unsafe.Add(a, uint32((iO^es)&J<<(uint(E)%32))+uint32(_consts[19])))
	et = int32(uint32(es)>>(uint(z)%32)) ^ iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	iR = *(*int32)(unsafe.Add(a, uint32((iQ^et)&J<<(uint(E)%32))+uint32(_consts[19])))
	eu = int32(uint32(et)>>(uint(z)%32)) ^ iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	iT = *(*int32)(unsafe.Add(a, uint32((iS^eu)&J<<(uint(E)%32))+uint32(_consts[19])))
	ev = int32(uint32(eu)>>(uint(z)%32)) ^ iT
	ew = 7
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(y+ew))))
	iV = *(*int32)(unsafe.Add(a, uint32((iU^ev)&J<<(uint(E)%32))+uint32(_consts[19])))
	ex = int32(uint32(ev)>>(uint(z)%32)) ^ iV
	ey = y + z
	ci = eo - z
	if uint32(ew) < uint32(ci) {
		ch = ex
		y = ey
		eo = ci
		goto bK
	}
	bp = ex
	K = ey
	L = ci
	goto bE
ak:
	m.StepsLeft = b - 1
	jc = Fn9557(m, x, bq)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		j = bq
		k = cq
		l = O
		n = cr
		o = x
		p = cs
		q = ct
		r = Q
		s = R
		t = 7
		goto a
	}
	eD = jc
	goto al
am:
	eE = ai + 16
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if jg&32 != 0 {
		goto bL
	}
	cx = eE
bM:
	ji = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+136))
	if eF != 0 {
		goto bN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(A)+132))
	eG = jk
bO:
	br = cx + ji
	aE = eG
	aF = jj + cx
	aj = 2
	goto an
bL:
	jh = *(*int32)(unsafe.Add(a, uint32(eE)))
	cx = jh
	goto bM
bN:
	eG = eF
	goto bO
ao:
	m.StepsLeft = b - 1
	jm = Fn4667(m, aF, br, aE)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = A
		k = br
		l = aE
		n = aF
		o = aj
		p = aA
		q = aB
		r = aC
		s = aD
		t = 8
		goto a
	}
	bs = jm
	goto ap
aq:
	m.StepsLeft = b - 1
	jp = Fn1959(m, A, bs, 2)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		j = A
		k = bs
		l = aE
		n = aF
		o = aj
		p = aA
		q = aB
		r = aC
		s = aD
		t = 9
		goto a
	}
	bt = jp
	goto ar
as:
	bu = 0
	jt = m.G1
	if jt == 2 {
		goto bP
	}
	aH = A
	F = bt
	cy = bu
	eH = bu
	cz = bu
bQ:
	jD = m.G1
	if jD == 2 {
		goto bR
	}
	aI = bu
bS:
	jK = m.G1
	if jK == 0 {
		goto bT
	}
	aJ = eH
bU:
	jM = m.G1
	if jM == 0 {
		goto bV
	}
	bv = aH
bW:
	jO = m.G1
	eI = 0
	if base.B2i32(jO == eI)|base.B2i32(aI == eI) != 0 {
		goto bX
	}
	eJ = bv
bY:
	jR = m.G1
	if jR == 0 {
		goto bZ
	}
	W = eJ
b0:
	jS = m.G1
	if jS == 0 {
		goto b1
	}
	bw = cy
	aK = cz
b2:
	jT = m.G1
	if jT == 0 {
		goto b3
	}
	bx = bw
b4:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(aI == 1) != 0 {
		goto b5
	}
	aL = F
b6:
	jX = m.G1
	if jX == 0 {
		goto b7
	}
	by = W
b8:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(aI == 2) != 0 {
		goto b9
	}
	eO = by
ca:
	j2 = m.G1
	if j2 == 0 {
		goto cb
	}
	ak = eO
	bz = aL
	cA = bx
r:
	j3 = m.G1
	if j3 == 0 {
		goto cc
	}
	bA = ak
	cB = cA
	cC = aK
cd:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aI == 3) != 0 {
		goto ce
	}
	eP = bA
cf:
	ka = m.G1
	if ka == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	kk = m.G1
	if kk == 1 {
		j = A
		k = bs
		l = bt
		n = aF
		o = aj
		p = aA
		q = aB
		r = aC
		s = aD
		t = 10
		goto a
	}
	eQ = bG
	goto at
bP:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 20
	jx = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(aG)))
	jz = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = jy
	F = jC
	cy = jz
	eH = jA
	cz = jB
	goto bQ
g:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = bF
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bB
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = bE
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 20
	bG = 0
	goto f
bR:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	aI = jJ
	goto bS
bT:
	jL = *(*int32)(unsafe.Add(a, uint32(aH)+136))
	aJ = jL
	goto bU
bV:
	if aJ != 0 {
		W = aH
		goto b0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	bv = jN
	goto bW
bX:
	m.StepsLeft = b - 1
	jP = Fn4657(m, F, bv)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		bB = bv
		bC = F
		bD = cy
		bE = cz
		bF = 0
		goto g
	}
	eJ = jP
	goto bY
bZ:
	bG = F
	goto f
b1:
	eK = *(*int32)(unsafe.Add(a, uint32(W)+140))
	bw = base.B2i32(eK == 0)
	aK = eK
	goto b2
b3:
	if bw != 0 {
		ak = W
		bz = F
		cA = bw
		goto r
	}
	m.StepsLeft = b - 1
	eL = Fn4620(m, aJ)
	a = m.M
	b = m.StepsLeft
	eM = base.B2i32(eL == 0)
	if eL == 0 {
		ak = W
		bz = F
		cA = eM
		goto r
	}
	bx = eM
	goto b4
b5:
	m.StepsLeft = b - 1
	jV = Fn10554(m, aK, F, 131072)
	a = m.M
	b = m.StepsLeft
	eN = 1
	jW = m.G1
	if jW == eN {
		bB = W
		bC = F
		bD = bx
		bE = aK
		bF = eN
		goto g
	}
	aL = jV
	goto b6
b7:
	jY = *(*int32)(unsafe.Add(a, uint32(W)+132))
	by = jY
	goto b8
b9:
	m.StepsLeft = b - 1
	j0 = Fn4657(m, aL, by)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		bB = by
		bC = aL
		bD = bx
		bE = aK
		bF = 2
		goto g
	}
	eO = j0
	goto ca
cb:
	bG = aL
	goto f
cc:
	j4 = *(*int32)(unsafe.Add(a, uint32(ak)+132))
	j5 = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	j6 = *(*int32)(unsafe.Add(a, uint32(ak)+144))
	bA = j6
	cB = j5
	cC = j4
	goto cd
ce:
	m.StepsLeft = b - 1
	j8 = Fn9590(m, bz, aJ, cC, cB, bA)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		bB = bA
		bC = bz
		bD = cB
		bE = cC
		bF = 3
		goto g
	}
	eP = j8
	goto cf
cg:
	bG = eP
	goto f
au:
	m.G0 = C + 16
	m.StepsLeft = b
	return aN
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b8, b9, ca, cb, cc, y, cd, ce, cf, cg, ch, ci, cj, z, A int32
	var c, a5, f, a6, g, ck, cl, cm, cn, co, cp, cq, e, cr, cs, a7 int32
	var X, d, ct, v, ap, cu, aq, cv, a8, a9, ba, cw, x, q, cx, bb int32
	var bc, cy, cz, bd, be, cA, bf, bg, ar, B, s, Y, w, cB, Z, as int32
	var at, cC, bh, cD, cE, bi, cF, bj, aa, cG, au, bk, t, av, cH, bl int32
	var cI, cJ, cK, cL, cM, aw, cN, cO, cP, ab, ax, bm, cQ, cR, cS, cT int32
	var cU, cV, cW, ay, cX, cY, ac, cZ, bn, c0, c1, ad, c2, c3, az, c4 int32
	var c5, bo, c6, c7, bp, bq, br, c8, c9, da, db, dc, dd, aA, de, df int32
	var dg, bs, bt, dh, F, di, dj, dk, dl, dm, ae, dn, do, dp, af, dq int32
	var aB, aC, aD, aE, aF, dr, ds, ag, dt, du, dv, K, L, G, N, O int32
	var dw, bu, dx, dy, dz, dA, dB, aG, dC, dD, dE, P, aH, bv, dF, dG int32
	var dH, dI, dJ, dK, dL, aI, dM, dN, ah, bw, dO, bx, by, dP, dQ, dR int32
	var dS, aJ, dT, bz, dU, dV, bA, bB, dW, dX, dY, dZ, d0, d1, aK, d2 int32
	var d3, d4, d5, d6, Q, R, S, T, U, d7, d8, d9, bC, aL, aM, aN int32
	var aO, ea, eb, ai, ec, ed, ee, V, H, r, I, u, ef, aj, eg, bD int32
	var bE, bF, aP, aQ, eh, ei, ej, bG, ek, bH, bI, aR, W, C, el, ak int32
	var aS, aT, em, en, eo, bJ, ep, bK, aU, aV, bL, D, aW, eq, bM, er int32
	var es, et, eu, ev, aX, ew, ex, ey, al, aY, bN, ez, eA, eB, eC, eD int32
	var eE, eF, aZ, eG, eH, am, eI, bO, eJ, eK, an, eL, eM, a0, eN, eO int32
	var bP, eP, eQ, bQ, bR, bS, eR, eS, eT, eU, eV, eW, a1, eX, eY, eZ int32
	var bT, e0, ao, e1, e2, e3, bU, bV, a2, bW, bX, bY, a3, bZ, e4, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, e5, e6, a4, e7, e8, e9, h, i, j int32
	var k, l, n, o, p, fa, fb, fc, fd, fe, ff, E, fg, fh, fi int32
	_, _ = c5, eO
	J = 0
	b8 = m.G1
	if b8 == 2 {
		goto l
	}
	z = l0
	A = l1
	c = l2
	a5 = J
	f = J
	a6 = J
	g = J
m:
	ck = m.G1
	if ck == 2 {
		goto n
	}
	e = J
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	X = a5
	d = a6
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	ar = z
	B = A
	s = X
	Y = f
	w = g
s:
	cB = m.G1
	if cB == 0 {
		goto t
	}
	at = ar
u:
	cC = m.G1
	bh = 0
	if base.B2i32(cC == bh)|base.B2i32(e == bh) != 0 {
		goto v
	}
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	bi = at
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
	t = bi
	av = Y
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	F = av
C:
	di = m.G1
	if di == 0 {
		goto D
	}
E:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	ae = B
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	af = ae
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	aB = t
	aC = af
	aD = s
	aE = F
	aF = w
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	ag = aB
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	K = ag
	L = aC
	G = aD
	N = aE
	O = aF
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	Q = K
	R = L
	S = G
	T = N
	U = O
d:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	d9 = m.G1
	if d9 == 0 {
		goto X
	}
	bC = Q
	aL = R
	aM = S
	aN = T
	aO = U
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	ai = bC
aa:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	ee = m.G1
	if ee == 0 {
		goto ad
	}
	V = ai
	H = aL
	r = aM
	I = aN
	u = aO
b:
	ef = m.G1
	if ef != 0 {
		goto ae
	}
	aj = base.B2i32(c == 0)
af:
	eg = m.G1
	if eg == 0 {
		goto ag
	}
	aQ = aj
ah:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	ej = m.G1
	if ej == 0 {
		goto ak
	}
	bG = aQ
al:
	ek = m.G1
	if ek == 0 {
		goto am
	}
	aR = bG
	W = H
	C = I
an:
	el = m.G1
	if el == 0 {
		goto ao
	}
	aT = aR
ap:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
	bJ = aT
at:
	ep = m.G1
	if ep == 0 {
		goto au
	}
	D = bJ
	aW = W
av:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 10) != 0 {
		goto aw
	}
	ao = aW
ax:
	e1 = m.G1
	if e1 == 0 {
		goto ay
	}
az:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	bU = D
	bV = ao
	a2 = c
	bW = r
	bX = e
	bY = C
	a3 = d
	bZ = u
aC:
	e4 = m.G1
	if e4 == 0 {
		goto aD
	}
	b0 = bU
	b1 = bV
	b2 = a2
	b3 = bW
	b4 = bX
	b5 = bY
	b6 = a3
	b7 = bZ
aE:
	e5 = m.G1
	if e5 == 0 {
		goto aF
	}
	a4 = b0
aG:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(b4 == 12) != 0 {
		goto aH
	}
aI:
	e9 = m.G1
	if e9 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 28
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = cd
	A = cj
	c = ce
	a5 = cf
	f = cg
	a6 = ch
	g = ci
	goto m
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = p
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 28
	m.StepsLeft = b
	return 0
n:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	e = cq
	goto o
p:
	cs = m.G0
	a7 = cs - 16
	m.G0 = a7
	X = base.B2i32(3 <= z)
	d = a7
	goto q
r:
	if X != 0 {
		aB = z
		aC = A
		aD = X
		aE = f
		aF = g
		goto M
	}
	if z <= 0 {
		goto aK
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if z != 2 {
		aq = A
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cu = base.B2i32(ap == 2)
	if ap == 2 {
		aq = cu
		goto e
	}
	x = v
	q = ap
aL:
	cx = base.B2i32(q == 0)
	if q == 0 {
		K = cx
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	bb = q & 3
	if bb != 0 {
		K = bb
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	cy = base.B2i32(bc&31 != 8)
	if bc&31 != 8 {
		K = cy
		L = x
		G = q
		N = f
		O = g
		goto c
	}
	cz = base.B2i32(c == 0)
	if c == 0 {
		Q = cz
		R = x
		S = q
		T = f
		U = g
		goto d
	}
	bd = c & 3
	if bd != 0 {
		Q = bd
		R = x
		S = q
		T = f
		U = g
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = base.B2i32(be&31 != 12)
	if be&31 != 12 {
		Q = cA
		R = x
		S = q
		T = f
		U = g
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = bf & -2
	ar = bg
	B = x
	s = q
	Y = bf
	w = bg
	goto s
aK:
	V = z
	H = A
	r = 2
	I = f
	u = g
	goto b
e:
	cv = base.B2i32(v == 0)
	if v == 0 {
		V = cv
		H = aq
		r = v
		I = f
		u = g
		goto b
	}
	a8 = v & 3
	if a8 != 0 {
		V = a8
		H = aq
		r = v
		I = f
		u = g
		goto b
	}
	a9 = 2
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = base.B2i32(ba&31 != 8)
	if ba&31 != 8 {
		V = cw
		H = a9
		r = v
		I = f
		u = g
		goto b
	}
	x = a9
	q = v
	goto aL
t:
	Z = ar
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27717892 {
		bi = Z
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if as != 0 {
		Z = as
		goto aM
	}
	at = as
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, w, 27717892)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = at
		i = B
		j = c
		k = s
		l = Y
		n = d
		o = w
		p = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = c + 20
	if Y&1 == 0 {
		goto aN
	}
	au = bj
aO:
	bk = au + 96
	*(*int64)(unsafe.Add(a, uint32(bk))) = 8589934594
	t = au
	av = bk
	goto A
aN:
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	cG = base.B2i32(aa == 0)
	if aa == 0 {
		bC = aa
		aL = B
		aM = s
		aN = cG
		aO = w
		goto Y
	}
	au = aa
	goto aO
B:
	bl = 0
	cI = m.G1
	if cI == 2 {
		goto aP
	}
	ab = t
	ax = c
	bm = bl
aQ:
	cQ = m.G1
	if cQ == 2 {
		goto aR
	}
	ay = bl
aS:
	cX = m.G1
	if cX == 0 {
		goto aT
	}
	ac = bm
aU:
	cZ = m.G1
	bn = 0
	if base.B2i32(cZ == bn)|base.B2i32(ay == bn) != 0 {
		goto aV
	}
	ad = ab
aW:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
	az = ac
aY:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ay == 1) != 0 {
		goto aZ
	}
a0:
	c7 = m.G1
	if c7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	dh = m.G1
	if dh == bt {
		h = t
		i = B
		j = c
		k = s
		l = av
		n = d
		o = w
		p = bt
		goto a
	}
	F = bs
	goto C
aP:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cO = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ab = cN
	ax = cP
	bm = cO
	goto aQ
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = br
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	bs = 0
	goto f
aR:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ay = cW
	goto aS
aT:
	cY = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = cY
	goto aU
aV:
	m.StepsLeft = b - 1
	c0 = Fn5672(m, ac, ab, 27717764)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bp = ab
		bq = ac
		br = 0
		goto g
	}
	ad = c0
	goto aW
aX:
	c3 = *(*int32)(unsafe.Add(a, _consts[25]))
	az = c3
	goto aY
aZ:
	m.StepsLeft = b - 1
	c5 = Fn10742(m, ad, az, ax)
	a = m.M
	b = m.StepsLeft
	bo = 1
	c6 = m.G1
	if c6 == bo {
		bp = ad
		bq = az
		br = bo
		goto g
	}
	goto a0
a1:
	bs = ad
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	goto E
F:
	m.StepsLeft = b - 1
	Fn2016(m, t, B, s)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		h = t
		i = B
		j = c
		k = s
		l = F
		n = d
		o = w
		p = 2
		goto a
	}
	goto G
H:
	dm = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = dm
	goto I
J:
	m.StepsLeft = b - 1
	do = Fn6051(m, s, ae)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = t
		i = ae
		j = c
		k = s
		l = F
		n = d
		o = w
		p = 3
		goto a
	}
	af = do
	goto K
L:
	*(*uint8)(unsafe.Add(a, uint32(t)+92)) = uint8(base.B2i32(af&-3 != 0))
	bU = t
	bV = af
	a2 = c
	bW = s
	bX = e
	bY = F
	a3 = d
	bZ = w
	goto aC
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = ds
	goto O
P:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25362869, d)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = ag
		i = aC
		j = c
		k = aD
		l = aE
		n = d
		o = aF
		p = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bu = 0
	dx = m.G1
	if dx == 2 {
		goto a2
	}
	P = G
	aH = 8
	bv = bu
a3:
	dF = m.G1
	if dF == 2 {
		goto a4
	}
	aI = bu
a5:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto a6
	}
	ah = base.B2i32(P != 10)
a7:
	if ah != 0 {
		goto a8
	}
	bw = 1
a9:
	if bw != 0 {
		goto ba
	}
bb:
	dR = m.G1
	if dR == 0 {
		goto bc
	}
	aJ = ah
bd:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aI == 1) != 0 {
		goto be
	}
bf:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
bh:
	d5 = m.G1
	if d5 == 1 {
		h = K
		i = L
		j = c
		k = G
		l = N
		n = d
		o = O
		p = 5
		goto a
	}
	goto T
a2:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	P = dC
	aH = dD
	bv = dE
	goto a3
h:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bB
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bA
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto bh
a4:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aI = dL
	goto a5
a6:
	ah = bv
	goto a7
a8:
	bw = dM
	goto a9
ba:
	dO = m.G1
	bx = 0
	if base.B2i32(dO == bx)|base.B2i32(aI == bx) != 0 {
		goto bi
	}
bj:
	dQ = m.G1
	if dQ == 0 {
		goto bk
	}
	goto bb
bi:
	by = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, by)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bA = ah
		bB = by
		goto h
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	dS = Fn5143(m, P)
	a = m.M
	b = m.StepsLeft
	aJ = dS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5142(m, P, aJ, aH)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dU = m.G1
	if dU == bz {
		bA = aJ
		bB = bz
		goto h
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = Q
		i = R
		j = c
		k = S
		l = T
		n = d
		o = U
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = eb
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5099(m, ai, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = ai
		i = aL
		j = c
		k = aM
		l = aN
		n = d
		o = aO
		p = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aj = V
	goto af
ag:
	if aj != 0 {
		aP = aj
		goto i
	}
	bD = c & 3
	if bD != 0 {
		aP = bD
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(bE&31 == 12)
	if bE&31 == 12 {
		bG = bF
		goto al
	}
	aP = bF
i:
	aQ = aP
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		h = aQ
		i = H
		j = c
		k = r
		l = I
		n = d
		o = u
		p = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = bH & -2
	aR = bI
	W = bH
	C = bI
	goto an
ao:
	ak = aR
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 27717892 {
		bJ = ak
		goto at
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if aS != 0 {
		ak = aS
		goto bl
	}
	aT = aS
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5139(m, C, 27717892)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = aT
		i = W
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bK = c + 20
	if W&1 == 0 {
		goto bm
	}
	aV = bK
bn:
	bL = aV + 96
	*(*int64)(unsafe.Add(a, uint32(bL))) = 8589934594
	D = aV
	aW = bL
	goto av
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aU == 0 {
		b0 = aU
		b1 = W
		b2 = c
		b3 = r
		b4 = e
		b5 = C
		b6 = d
		b7 = u
		goto aE
	}
	aV = aU
	goto bn
aw:
	bM = 0
	er = m.G1
	if er == 2 {
		goto bo
	}
	al = D
	aY = c
	bN = bM
bp:
	ez = m.G1
	if ez == 2 {
		goto bq
	}
	aZ = bM
br:
	eG = m.G1
	if eG == 0 {
		goto bs
	}
	am = bN
bt:
	eI = m.G1
	bO = 0
	if base.B2i32(eI == bO)|base.B2i32(aZ == bO) != 0 {
		goto bu
	}
	an = al
bv:
	eL = m.G1
	if eL == 0 {
		goto bw
	}
	a0 = am
bx:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aZ == 1) != 0 {
		goto by
	}
bz:
	eQ = m.G1
	if eQ == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		h = D
		i = aW
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 10
		goto a
	}
	ao = bT
	goto ax
bo:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	al = ew
	aY = ey
	bN = ex
	goto bp
k:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bS
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bQ
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bR
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	bT = 0
	goto j
bq:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aZ = eF
	goto br
bs:
	eH = *(*int32)(unsafe.Add(a, _consts[24]))
	am = eH
	goto bt
bu:
	m.StepsLeft = b - 1
	eJ = Fn5672(m, am, al, 27717764)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bQ = al
		bR = am
		bS = 0
		goto k
	}
	an = eJ
	goto bv
bw:
	eM = *(*int32)(unsafe.Add(a, _consts[25]))
	a0 = eM
	goto bx
by:
	m.StepsLeft = b - 1
	eO = Fn10742(m, an, a0, aY)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eP = m.G1
	if eP == bP {
		bQ = an
		bR = a0
		bS = bP
		goto k
	}
	goto bz
bA:
	bT = an
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ao
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2016(m, D, r, 2)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		h = D
		i = ao
		j = c
		k = r
		l = C
		n = d
		o = u
		p = 11
		goto a
	}
	goto aB
aD:
	m.G0 = a3 + 16
	m.StepsLeft = b
	return a2
aF:
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = e6
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5099(m, a4, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = a4
		i = b1
		j = b2
		k = b3
		l = b5
		n = b6
		o = b7
		p = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var c, P, y, Q, aI, aJ, H, aK, aL, bB, bC, bD, bE, bF, bG, bH int32
	var j, bI, aM, aN, aO, u, bJ, bK, aP, v, aQ, af, bL, ag, aR, I int32
	var aS, R, ah, ai, aT, bM, aU, J, S, aj, aV, bN, ak, z, A, k int32
	var K, al, T, am, an, ao, ap, d, aq, ar, L, e, bO, aW, bP, bQ int32
	var f, bR, U, bS, aX, bT, aY, bU, B, bV, bW, V, bX, bY, W, bZ int32
	var b0, b1, as, b2, b3, b4, b5, b6, aZ, a0, a1, b7, b8, l, b9, ca int32
	var cb, cc, cd, ce, C, cf, cg, ch, a2, ci, cj, a3, X, ck, cl, cm int32
	var Y, cn, a4, co, a5, at, a6, D, au, a7, av, aw, ax, a8, a9, cp int32
	var cq, ba, Z, ay, bb, cr, cs, bc, az, aA, aB, aC, bd, ct, cu, aD int32
	var cv, cw, cx, be, aa, ab, bf, E, i, w, F, G, cy, cz, ac, cA int32
	var cB, ad, cC, cD, cE, aE, cF, cG, cH, cI, cJ, bg, bh, bi, bj, cK int32
	var cL, aF, cM, cN, cO, aG, cP, N, bk, ae, cQ, n, o, p, q, r int32
	var s, t, cR, cS, cT, cU, cV, cW, h, cX, cY, cZ int32
	var c0, c1, aH, O, bl, bm int64
	_, _, _, _ = b3, b5, cG, cI
	x = 0
	bn = m.G1
	if bn == 2 {
		goto n
	}
	c = l0
	P = l1
	y = l2
	aH = l3
	O = l4
	Q = l5
	aI = x
	aJ = x
	H = x
	aK = x
	aL = x
o:
	bB = m.G1
	if bB == 2 {
		goto p
	}
	j = x
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	aO = aI
	u = aL
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	d = P
	aq = aO
	ar = aJ
	L = H
	e = aK
u:
	bO = m.G1
	aW = 0
	if base.B2i32(bO == aW)|base.B2i32(j == aW) != 0 {
		goto v
	}
	f = ar
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	U = aq
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	B = U
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	V = L
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	W = V
E:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
	as = W
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	a0 = as
I:
	a1 = a0
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	l = a1
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	C = B
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	a2 = f
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
	X = a2
T:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
	Y = C
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	bf = Y
X:
	E = d
	i = bf
	w = X
	F = l
	G = e
b:
	cy = m.G1
	if cy == 0 {
		goto Y
	}
	ac = c
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	ad = ac
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
	aE = w
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	bh = ad
af:
	bi = bh
	bj = aE
ag:
	cK = m.G1
	if cK == 0 {
		goto ah
	}
	aF = bi
ai:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 7) != 0 {
		goto aj
	}
ak:
	cO = m.G1
	if cO == 0 {
		ae = i
		goto d
	}
	aG = i
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
	bk = aG
an:
	ae = bk
d:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 52
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+40))
	by = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bs
	P = bA
	y = bt
	aH = c0
	O = c1
	Q = bu
	aI = bv
	aJ = bw
	H = bx
	aK = by
	aL = bz
	goto o
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = u
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
p:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	j = bH
	goto q
r:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	aO = aM
	u = aN
	goto s
t:
	if P != 0 {
		v = P
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aP != 0 {
		v = aP
		goto h
	}
	z = 0
	A = H
	k = -1
e:
	K = 1
	al = base.B2i32(K < k)
	if K < k {
		T = z
		am = K
		an = al
		ao = A
		ap = k
		goto i
	}
	if k != 0 {
		E = z
		i = K
		w = al
		F = A
		G = k
		goto b
	}
	T = z
	am = K
	an = al
	ao = A
	ap = k
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	d = T
	aq = am
	ar = an
	L = ao
	e = ap
	goto u
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = aQ - 1
	if aQ <= 0 {
		z = v
		A = H
		k = af
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = bL + af<<4
	aR = H
	I = af
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aS == 0 {
		aU = aR
		goto j
	}
	R = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(R+aS))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v+R))))
	if ah == ai {
		goto ar
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[27]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[27]))))
	if aT != bM {
		aU = aT
		goto j
	}
as:
	R = R + 1
	goto aq
at:
	z = v
	A = ak
	k = -1
	goto e
j:
	if I != 0 {
		ak = aU
		goto k
	}
	J = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[28]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v+J))))
	if S == aj {
		goto av
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[27]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))))
	if aV != bN {
		ak = aV
		goto k
	}
aw:
	J = J + 1
	goto au
ar:
	if ah != 0 {
		goto as
	}
	z = v
	A = ai
	k = I
	goto e
k:
	if 0 < I {
		ag = ag - 16
		aR = ak
		I = I - 1
		goto ap
	}
	goto at
av:
	if S != 0 {
		goto aw
	}
	T = v
	am = J
	an = S
	ao = aj
	ap = 0
	goto i
v:
	m.StepsLeft = b - 1
	bP = Fn2323(m, 25312944, u)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = c
		o = d
		p = aq
		q = ar
		r = L
		s = e
		t = 0
		goto a
	}
	f = bP
	goto w
x:
	if f != 0 {
		U = u + 12
		goto y
	}
	E = d
	i = 7
	w = f
	F = L
	G = e
	goto b
z:
	aX = 0
	m.StepsLeft = b - 1
	bT = Fn2349(m, c, f, -1, 128, aX, U, aX)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bU = m.G1
	if bU == aY {
		n = c
		o = d
		p = U
		q = f
		r = L
		s = e
		t = aY
		goto a
	}
	B = bT
	goto A
B:
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	V = base.B2i32(bW == 0)
	goto C
D:
	if V != 0 {
		a1 = V
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, _consts[30]))
	W = bY
	goto E
F:
	m.StepsLeft = b - 1
	b0 = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		n = c
		o = d
		p = B
		q = f
		r = W
		s = e
		t = 2
		goto a
	}
	as = b0
	goto G
H:
	b3 = 28492568
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = b4 - as
	b5 = 28492604
	b6 = *(*int32)(unsafe.Add(a, _consts[32]))
	aZ = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aZ
	a0 = aZ
	goto I
K:
	b8 = *(*int32)(unsafe.Add(a, _consts[33]))
	l = b8
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = c
		o = d
		p = B
		q = f
		r = l
		s = e
		t = 3
		goto a
	}
	goto N
O:
	if B != 0 {
		E = d
		i = B
		w = f
		F = l
		G = e
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(e)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cd = cc | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(u)+12))
	C = ce
	goto P
Q:
	m.StepsLeft = b - 1
	cg = Fn2350(m, C)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = c
		o = d
		p = C
		q = f
		r = l
		s = e
		t = 4
		goto a
	}
	a2 = cg
	goto R
S:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	a3 = cj & 247
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(a3)
	X = a3
	goto T
U:
	m.StepsLeft = b - 1
	cl = Fn2356(m, C)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = c
		o = d
		p = C
		q = X
		r = l
		s = e
		t = 5
		goto a
	}
	Y = cl
	goto V
W:
	if Y != 0 {
		E = d
		i = Y
		w = X
		F = l
		G = e
		goto b
	}
	a4 = 0
	if d == a4 {
		goto ax
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a5 <= 0 {
		goto ay
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = a5 - 1
	D = a6
	au = at + a6<<4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a7 == 0 {
		goto l
	}
	av = a7
	aw = d
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax == a8 {
		goto aB
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[27]))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[27]))))
	if cp != cq {
		goto l
	}
aC:
	ba = 1
	av = av + ba
	aw = aw + ba
	goto aA
f:
	if ab != 0 {
		aG = ab
		goto al
	}
	bf = 1
	goto X
c:
	ab = aa
	goto f
g:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(aA+az<<4)+4))
	if aC == aB {
		aa = aB
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	aD = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cv != 27721848 {
		aa = aB
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	if cx != 0 {
		goto aD
	}
	be = aD
aE:
	ab = be
	goto f
ax:
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = a4
	aA = co
	goto g
ay:
	ab = 0
	goto f
aF:
	aa = bc
	goto c
l:
	if D != 0 {
		goto m
	}
	Z = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z+d))))
	if ay == bb {
		goto aH
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[27]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[27]))))
	if cr != cs {
		goto m
	}
aI:
	Z = Z + 1
	goto aG
aB:
	if ax != 0 {
		goto aC
	}
	a9 = 0
	if D < a9 {
		aa = a9
		goto c
	}
	az = D
	aA = at
	goto g
m:
	bc = 0
	if bc < D {
		D = D - 1
		au = au - 16
		goto az
	}
	goto aF
aH:
	if ay != 0 {
		goto aI
	}
	az = 0
	aA = at
	goto g
aD:
	be = 0
	goto aE
Y:
	if y == 0 {
		ae = i
		goto d
	}
	if Q&1 == 0 {
		ae = i
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = base.B2i32(cz == 0)
	goto Z
aa:
	if ac != 0 {
		bi = ac
		bj = w
		goto ag
	}
	cB = *(*int32)(unsafe.Add(a, _consts[30]))
	ad = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	cD = m.T0[ad].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = ad
		o = E
		p = i
		q = w
		r = F
		s = G
		t = 6
		goto a
	}
	aE = cD
	goto ad
ae:
	cG = 28492568
	cH = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cH - aE
	cI = 28492604
	cJ = *(*int32)(unsafe.Add(a, _consts[32]))
	bg = cJ - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bg
	bh = bg
	goto af
ah:
	cL = *(*int32)(unsafe.Add(a, _consts[33]))
	aF = cL
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		n = aF
		o = E
		p = i
		q = bj
		r = F
		s = G
		t = 7
		goto a
	}
	goto ak
am:
	N = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = Q
	bl = *(*int64)(unsafe.Add(a, _consts[34]))
	if bl < O {
		goto aJ
	}
	bm = bl
aK:
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = bm
	bk = 0
	goto an
aJ:
	bm = O
	goto aK
ao:
	m.G0 = u + 16
	m.StepsLeft = b
	return ae
}
func Fn2790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var d, Z, aa, G, aE, aF, H, aG, aH, bN, bO, bP, bQ, bR, bS, bT int32
	var p, bU, bV, aI, bW, bX, aJ, bY, I, aK, aL, ab, aM, aN, aO, J int32
	var aP, aQ, aR, bZ, b0, aS, aT, aU, ac, aV, aW, aX, aY, aZ, a0, a1 int32
	var K, b1, b2, ad, q, ae, af, a2, b3, a3, ag, ah, a4, ai, aj, ak int32
	var a5, L, al, N, g, O, r, s, a6, b4, am, P, an, ao, ap, aq int32
	var ar, b5, a7, a8, b6, b7, b8, b9, ca, Q, cb, cc, cd, ce, as, at int32
	var t, a9, cf, cg, ch, ci, cj, ck, cl, ba, cm, cn, au, av, co, bb int32
	var cp, cq, bc, cr, cs, ct, cu, cv, cw, cx, R, cy, cz, cA, bd, cB int32
	var aw, cC, c, be, S, cD, cE, bf, ax, cF, cG, bg, cH, T, cI, cJ int32
	var U, bh, ay, cK, bi, bj, cL, V, j, k, u, cM, cN, v, cO, bk int32
	var cP, cQ, cR, az, cS, h, cT, cU, cV, cW, cX, cY, cZ, bl, aA, c0 int32
	var c1, bm, w, W, c2, X, bn, bo, bp, c3, bq, o, c4, br, bs, c5 int32
	var c6, c7, c8, Y, bt, c9, bu, da, aB, aC, aD, bv, db, dc, dd, bw int32
	var i, de, x, y, z, A, B, C, D, df, dg, dh, di, dj, dk, f int32
	var dl, dm, dn int32
	var do, E, l, dp, bx, by, F int64
	n = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	d = l0
	Z = l1
	aa = l2
	G = l3
	aE = n
	aF = n
	H = n
	E = 0
	aG = n
	aH = n
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	p = n
l:
	bU = m.G1
	if bU == 0 {
		goto m
	}
	L = Z
	al = aa
	N = aE
	g = aF
	O = H
	r = aG
	s = aH
	a6 = n
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	aq = L
	ar = al
p:
	b5 = m.G1
	a7 = 0
	if base.B2i32(b5 == a7)|base.B2i32(p == a7) != 0 {
		goto q
	}
	aw = d
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	c = aw
	be = aq
	S = ar
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
	ax = be
v:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	T = S
x:
	cI = m.G1
	if cI == 0 {
		goto y
	}
	V = ax
	j = T
	k = N
	u = O
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	v = V
	l = E
B:
	cO = m.G1
	if v != 0 {
		goto C
	}
	bk = 1
D:
	if bk != 0 {
		goto E
	}
	h = v
F:
	cT = m.G1
	if cT == 0 {
		goto G
	}
H:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	bl = h
J:
	aA = bl
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	bm = k
M:
	w = aA
	W = bm
e:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	bn = W
O:
	bo = w
	bp = bn
	by = l
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
	aB = c
	aC = bo
	aD = g
	bv = u
R:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(p == 4) != 0 {
		goto S
	}
	bw = j
T:
	i = bw
a:
	de = m.G1
	if de == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 44
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bE
	Z = bM
	aa = bF
	G = bG
	aE = bH
	aF = bI
	H = bJ
	E = do
	aG = bK
	aH = bL
	goto j
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = D
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 44
	m.StepsLeft = b
	return 0
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	p = bT
	goto l
m:
	bV = m.G0
	aI = bV - 16
	m.G0 = aI
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+Z<<4)))
	m.StepsLeft = b - 1
	aJ = Fn2525(m, d, aa, bX)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	I = *(*int32)(unsafe.Add(a, uint32(bY)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aK == 0 {
		goto V
	}
	aL = aK
	ab = I + 1
	aM = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = (aM + aL&223) * -1640531535
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aO != 0 {
		aL = aO
		ab = ab + 1
		aM = aN
		goto W
	}
	J = aN
X:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+424))
	aQ = 0
	aR = base.B2i32(aP == aQ)
	if aR == aQ {
		goto Y
	}
	aU = d + 416
	ac = aR
	aV = d + 420
Z:
	aW = 28492964
	aX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aX == 0 {
		ai = ac
		aj = H
		ak = aW
		goto c
	}
	aY = ac
	aZ = aV
	a0 = H
	a1 = aX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if J != b1 {
		ag = aY
		ah = a0
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ad = b2
	q = I
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ae == af {
		goto ac
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[27]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[27]))))
	if a2 != b3 {
		ag = q
		ah = a2
		goto f
	}
ad:
	a3 = 1
	ad = ad + a3
	q = q + a3
	goto ab
V:
	J = 0
	goto X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+412))
	b0 = base.I32_rem_u_s(J, bZ)
	aS = b0 << 3
	aT = aS + aP
	aU = aT
	ac = aS
	aV = aT + 4
	goto Z
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	L = base.B2i32(a5 == 0)
	al = ai
	N = J
	g = a5
	O = aj
	r = aI
	s = aJ
	a6 = I
	goto n
ae:
	ai = ag
	aj = ah
	ak = aW
	goto c
f:
	a4 = a1 - 1
	if a4 != 0 {
		aY = ag
		aZ = K
		a0 = ah
		a1 = a4
		goto aa
	}
	goto ae
ac:
	if ae != 0 {
		goto ad
	}
	ai = q
	aj = af
	ak = K
	goto c
o:
	if L != 0 {
		ao = L
		ap = al
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if P == 0 {
		ao = am
		ap = P
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if an != 0 {
		c = d
		be = an
		S = P
		goto t
	}
	ao = an
	ap = P
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	aq = ao
	ar = ap
	goto p
q:
	a8 = 0
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	as = d
	at = 25206912
	t = r
	a9 = a8
ag:
	cf = m.G1
	if cf == 2 {
		goto ah
	}
	ba = a8
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	av = a9
ak:
	co = m.G1
	bb = 0
	if base.B2i32(co == bb)|base.B2i32(ba == bb) != 0 {
		goto al
	}
	bc = t
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cB = m.G1
	if cB == 1 {
		x = d
		y = aq
		z = ar
		A = N
		B = g
		C = O
		F = E
		D = 0
		goto b
	}
	aw = bd
	goto r
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	as = cb
	at = cc
	t = cd
	a9 = ce
	goto ag
ao:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	bd = 0
	goto h
ah:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ba = cl
	goto ai
aj:
	cn = m.G0
	au = cn - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = t
	av = au
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn2380(m, as, at, t)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ao
	}
	bc = cp
	goto am
an:
	m.G0 = av + 16
	bd = bc
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	i = 1
	goto a
u:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bf = cE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	ax = bf
	goto v
w:
	m.StepsLeft = b - 1
	cG = Fn2529(m, c, s, g, S, G)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cH = m.G1
	if cH == bg {
		x = c
		y = ax
		z = S
		A = N
		B = g
		C = O
		F = E
		D = bg
		goto b
	}
	T = cG
	goto x
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cJ - 1
	if T != 0 {
		i = T
		goto a
	}
	U = 0
	bh = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if bh == U {
		i = U
		goto a
	}
	ay = bh
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cK == c {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if bi != 0 {
		ay = bi
		goto ap
	}
	i = U
	goto a
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+408))
	cL = base.I32_rem_s(bj, int32(5))
	V = cL
	j = U
	k = bj
	u = s + 52
	goto z
A:
	if V != 0 {
		bo = V
		bp = k
		by = E
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+432))
	v = cN
	l = base.I64_extend_i32_s(k)<<2 + 20
	goto B
C:
	bk = cO
	goto D
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
	az = v
as:
	cS = m.G1
	if cS == 0 {
		aA = az
		goto K
	}
	h = az
	goto F
ar:
	m.StepsLeft = b - 1
	cQ = Fn2318(m, c, l)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		x = c
		y = v
		z = j
		A = k
		B = g
		C = u
		F = l
		D = 2
		goto b
	}
	az = cQ
	goto as
G:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cU) <= uint32(h) {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cV) <= uint32(h) {
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if uint32(h) < uint32(cW) {
		goto d
	}
	dp = int64(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	if uint64(l) <= uint64(dp) {
		w = h
		W = k
		goto e
	}
d:
	goto H
at:
	if 129 <= uint64(l) {
		goto d
	}
	w = h
	W = k
	goto e
I:
	m.StepsLeft = b - 1
	cY = Fn2319(m, c, h, l)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		x = c
		y = h
		z = j
		A = k
		B = g
		C = u
		F = l
		D = 3
		goto b
	}
	bl = cY
	goto J
L:
	if aA != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(c)+408))
		bm = c1
		goto M
	}
	i = 7
	goto a
N:
	X = W<<2 + w
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(X))) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = w
	bn = X
	goto O
Q:
	bq = u
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c4 != c {
		bq = o + 24
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+408))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = br + bs
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c5 + bs
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	*(*int32)(unsafe.Add(a, uint32(c6+br<<2))) = o
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+532))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Y = c7 + c8
	if Y == 0 {
		i = j
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if c9 < 2 {
		i = j
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+80))
	if bu == 0 {
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = Y
	da = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = da
	aC = Y - 1
	aD = bu
	bv = Y
	goto R
S:
	m.StepsLeft = b - 1
	dc = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = aB
		y = aC
		z = j
		A = bp
		B = aD
		C = bv
		F = by
		D = 4
		goto b
	}
	bw = dc
	goto T
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return i
}
func Fn2805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bh, bi, bj, bk, bl, l, bm, bn, bo, bp, bq, br, bs, c, E int32
	var ao, ap, aq, ar, as, bt, bu, bv, bw, bx, by, bz, n, bA, bB, F int32
	var at, U, au, V, av, bC, aw, ax, W, ay, bD, bE, az, bF, aA, X int32
	var aB, aC, G, r, e, f, s, t, bG, Y, H, bH, aD, aE, bI, bJ int32
	var bK, bL, bM, I, bN, bO, bP, bQ, Z, aa, A, aF, bR, bS, bT, bU int32
	var bV, bW, bX, aG, bY, bZ, ab, ac, b0, aH, b1, b2, aI, b3, b4, b5 int32
	var b6, b7, b8, b9, J, ca, cb, cc, aJ, cd, d, ce, K, cf, cg, aK int32
	var ch, i, ci, cj, ck, aL, cl, aM, cm, B, cn, aN, co, cp, cq, cr int32
	var cs, L, ct, cu, N, cv, cw, cx, ad, cy, cz, cA, cB, cC, aO, aP int32
	var aQ, ae, cD, cE, O, cF, cG, o, j, g, h, cH, aR, af, aS, aT int32
	var k, cI, aU, aV, aW, C, P, aX, aY, aZ, ag, cJ, a0, Q, a1, ah int32
	var a2, cK, a3, ai, a4, aj, ak, R, cL, cM, al, S, T, a5, a6, a7 int32
	var a8, am, a9, ba, bb, cN, cO, cP, cQ, cR, bc, cS, bd, an, cT, cU int32
	var cV, be, bf, D, cW, bg, cX, u, v, w, x, y, z, cY, cZ, c0 int32
	var c1, c2, c3, p, c4, c5, c6 int32
	_, _ = cz, cB
	q = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	c = l0
	E = l1
	ao = q
	ap = q
	aq = q
	ar = q
	as = q
g:
	bt = m.G1
	if bt == 2 {
		goto h
	}
	n = q
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	G = E
	r = ao
	e = ap
	f = aq
	s = ar
	t = as
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	H = G
m:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(n == aD) != 0 {
		goto n
	}
	d = r
o:
	ce = m.G1
	if ce == 0 {
		goto p
	}
	K = H
q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	i = s
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	B = K
u:
	cn = m.G1
	if B != 0 {
		goto v
	}
	aN = 1
w:
	if aN != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	L = B
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	N = L
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	ad = e
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	aP = N
G:
	aQ = aP
	ae = ad
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	O = aQ
J:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
L:
	o = O
	j = d
	g = ae
	h = i
a:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	am = o
	a9 = j
	ba = g
	bb = f
N:
	cN = m.G1
	if cN == 0 {
		goto O
	}
	an = a9
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
b:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	br = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bm
	E = bs
	ao = bn
	ap = bo
	aq = bp
	ar = br
	as = bq
	goto g
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 28
	m.StepsLeft = b
	return 0
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto i
j:
	bB = m.G0
	F = bB - 16
	m.G0 = F
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(at+E<<4)+12))
	au = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if au != 0 {
		goto U
	}
V:
	ax = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if ax != 0 {
		goto W
	}
	aA = at
X:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	X = *(*int32)(unsafe.Add(a, uint32(aA+E<<4)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	aB = 0
	m.StepsLeft = b - 1
	aC = Fn2525(m, c, 25340461, X)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(aC == aB)
	r = X
	e = aC
	f = U
	s = aB
	t = F
	goto k
U:
	V = au
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+28))
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = bC & -17
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if aw != 0 {
		V = aw
		goto Y
	}
	goto V
W:
	W = ax
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+55)))
	bE = bD & 65407
	*(*uint16)(unsafe.Add(a, uint32(ay)+55)) = uint16(bE)
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if az != 0 {
		W = az
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = bF
	goto X
l:
	if G != 0 {
		o = G
		j = r
		g = e
		h = s
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if Y != 0 {
		o = Y
		j = r
		g = e
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	H = Y
	goto m
n:
	aE = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	Z = c
	aa = 25340433
	A = t
	aF = aE
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aG = aE
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	ac = aF
af:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(aG == aH) != 0 {
		goto ag
	}
	aI = A
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		u = H
		v = r
		w = e
		x = f
		y = s
		z = 0
		goto c
	}
	d = aJ
	goto o
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Z = bN
	aa = bO
	A = bP
	aF = bQ
	goto ab
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aJ = 0
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aG = bX
	goto ad
ae:
	bZ = m.G0
	ab = bZ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	ac = ab
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn2380(m, Z, aa, A)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	aI = b1
	goto ah
ai:
	m.G0 = ac + 16
	aJ = aI
	goto d
p:
	if d != 0 {
		K = t + 8
		goto q
	}
	o = H
	j = d
	g = e
	h = 7
	goto a
r:
	m.StepsLeft = b - 1
	cg = Fn2353(m, c, d, 1477, K, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ch = m.G1
	if ch == aK {
		u = K
		v = d
		w = e
		x = f
		y = s
		z = aK
		goto c
	}
	i = cg
	goto s
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cj) <= uint32(d) {
		goto ak
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ck) <= uint32(d) {
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(cl)) {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		o = aM
		j = d
		g = e
		h = i
		goto a
	}
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+552))
	B = base.B2i32(cm == 0)
	goto u
al:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	o = aL
	j = d
	g = e
	h = i
	goto a
v:
	aN = cn
	goto w
x:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto am
	}
an:
	cq = m.G1
	if cq == 0 {
		o = B
		j = d
		g = e
		h = i
		goto a
	}
	goto y
am:
	m.StepsLeft = b - 1
	Fn2290(m, c, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = B
		v = d
		w = e
		x = f
		y = i
		z = 2
		goto c
	}
	goto an
z:
	cs = *(*int32)(unsafe.Add(a, _consts[29]))
	L = base.B2i32(cs == 0)
	goto A
B:
	if L != 0 {
		aQ = L
		ae = e
		goto H
	}
	cu = *(*int32)(unsafe.Add(a, _consts[30]))
	N = cu
	goto C
D:
	m.StepsLeft = b - 1
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = N
		v = d
		w = e
		x = f
		y = i
		z = 3
		goto c
	}
	ad = cw
	goto E
F:
	cz = 28492568
	cA = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cA - ad
	cB = 28492604
	cC = *(*int32)(unsafe.Add(a, _consts[32]))
	aO = cC - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aO
	aP = aO
	goto G
I:
	cE = *(*int32)(unsafe.Add(a, _consts[33]))
	O = cE
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		u = O
		v = d
		w = ae
		x = f
		y = i
		z = 4
		goto c
	}
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aR != 0 {
		goto ao
	}
	a6 = j
	a7 = g
	a8 = f
ap:
	am = base.B2i32(h != 7)
	a9 = a6
	ba = a7
	bb = a8
	goto N
ao:
	af = aR
	aS = g
	aT = f
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+55)))
	aU = cI & 128
	if aU != 0 {
		al = aU
		S = aS
		T = aT
		goto e
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	aW = 5
	if uint32(aV) < uint32(aW) {
		goto ar
	}
	C = aW
as:
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(aX)+38)))
	if aY <= 98 {
		goto at
	}
	ag = aY
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cJ != 0 {
		goto av
	}
	a0 = ag
aw:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(a0)
	Q = C << 1
	if Q != 0 {
		goto ax
	}
ay:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(C) < uint32(a1) {
		goto az
	}
	aj = Q
	ak = C
	R = a1
aA:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+54)))
	if cL == 0 {
		al = aj
		S = ak
		T = R
		goto e
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(P+R<<1))) = uint16(cM)
	al = aj
	S = ak
	T = R
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 != 0 {
		af = a5
		aS = S
		aT = T
		goto aq
	}
	a6 = al
	a7 = S
	a8 = T
	goto ap
ar:
	C = aV
	goto as
at:
	aZ = 99
	*(*uint16)(unsafe.Add(a, uint32(aX)+38)) = uint16(aZ)
	ag = aZ
	goto au
av:
	a0 = ag - 10
	goto aw
ax:
	base.MemoryCopy(m, P+2, int32(27723168), Q)
	goto ay
az:
	ah = Q + P + 2
	a2 = C
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 23
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cK)
	a3 = ah + 2
	ai = a2 + 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(ai) < uint32(a4) {
		ah = a3
		a2 = ai
		goto aB
	}
	aj = a3
	ak = ai
	R = a4
	goto aA
O:
	if am != 0 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cO != 0 {
		goto b
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cP != 0 {
		goto b
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < cR {
		goto aC
	}
aD:
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(bc)
	cS = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cS + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if bd == bc {
		goto b
	}
	an = bd
	goto P
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aD
Q:
	m.StepsLeft = b - 1
	Fn2362(m, an, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = am
		v = an
		w = ba
		x = bb
		y = h
		z = 5
		goto c
	}
	goto R
S:
	be = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 7
	bf = *(*int32)(unsafe.Add(a, uint32(be)+164))
	if bf == 0 {
		goto b
	}
	D = bf
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	cW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cW + 1
	bg = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bg != 0 {
		D = bg
		goto aE
	}
	goto b
T:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
}
func Fn2859(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, g, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var aT, aU, R, S, T, bI, bJ, bK, bL, bM, bN, bO, k, bP, bQ, aV int32
	var bR, bS, aW, aX, G, bT, aY, bU, aZ, a0, bV, bW, bX, bY, bZ, a1 int32
	var A, b, H, I, U, B, au, av, aw, ax, b0, a2, a3, h, ay, V int32
	var a4, az, C, aA, aB, W, b1, X, b2, Y, Z, b3, a5, b4, b5, J int32
	var D, b6, aa, b7, b8, b9, ca, a6, E, ab, i, j, cb, a7, K, F int32
	var cc, a8, cd, ce, a9, cf, ac, cg, ba, aC, ch, ad, ae, ci, cj, ck int32
	var L, af, aD, l, cl, bb, ag, ah, bc, aE, N, n, O, cm, ai, cn int32
	var aj, ak, co, cp, cq, aF, bd, cr, cs, al, am, ct, cu, cv, P, aG int32
	var an, ao, o, ap, aq, ar, as, cw, aH, cx, be, at, cy, cz, cA, aI int32
	var cB, bf, bg, bh, bi, bj, bk, bl, bm, bn, cC, aJ, aK, cD, cE, p int32
	var cF, q, r, s, t, u, v, w, x, y, z, cG, cH, cI, cJ, cK int32
	var cL, f, cM, cN, cO int32
	d = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	g = l0
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	aQ = d
	Q = d
	aR = d
	aS = d
	aT = d
	aU = d
	R = d
	S = d
	T = d
f:
	bI = m.G1
	if bI == 2 {
		goto g
	}
	k = d
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	A = aL
	b = aM
	H = aN
	I = aO
	U = aP
	B = aQ
	au = aR
	av = aS
	aw = aT
	ax = aU
j:
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	a3 = H
	h = Q
l:
	ay = g
	V = A
	a4 = a3
	az = I
	C = U
	aA = R
	aB = S
	W = T
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = m.G1
	if b1 != 0 {
		goto n
	}
	X = base.B2i32(V <= h)
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	Y = ay
	Z = V
q:
	b3 = m.G1
	a5 = 0
	if base.B2i32(b3 == a5)|base.B2i32(k == a5) != 0 {
		goto r
	}
s:
	b5 = m.G1
	if b5 == 0 {
		p = Z
		goto b
	}
	J = Y
	D = Z
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	E = X
	ab = az
	i = aA
	j = aB
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	K = ab
	F = W
x:
	cc = m.G1
	a8 = 0
	if F&base.B2i32(cc == a8) == a8 {
		goto y
	}
	aC = K
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ad = J
	ae = D
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		p = ae
		goto b
	}
	L = ad
	af = ae
	aD = aC
	l = F
c:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	aE = af
	N = E
	n = aD
	O = C
F:
	cm = m.G1
	if cm != 0 {
		goto G
	}
	ai = base.B2i32(aE == 0)
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	aj = L
	ak = ai
J:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	cq = m.G1
	if cq == 0 {
		p = ak
		goto b
	}
	aF = aj
	bd = ak
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	al = aF
	am = bd
O:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
Q:
	cv = m.G1
	if cv == 0 {
		p = am
		goto b
	}
	P = al
	aG = am
	an = N
	ao = n
	o = O
	ap = h
	aq = i
	ar = j
	as = l
d:
	cw = m.G1
	if cw != 0 {
		goto R
	}
	aH = base.B2i32(B < o)
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	at = aH
U:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
W:
	cA = m.G1
	if cA == 0 {
		p = at
		goto b
	}
	aI = at
X:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	bf = P
	bg = aI
	bh = an
	bi = ao
	bj = o
	bk = ap
	bl = aq
	bm = ar
	bn = as
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	aJ = bf
	aK = bg
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 6) != 0 {
		goto ac
	}
ad:
	p = aK
b:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 60
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = bt
	aL = bH
	aM = bu
	aN = bv
	aO = bG
	aP = bw
	aQ = bx
	Q = by
	aR = bz
	aS = bA
	aT = bB
	aU = bC
	R = bD
	S = bE
	T = bF
	goto f
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 60
	m.StepsLeft = c
	return 0
g:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = bO
	goto h
i:
	bQ = m.G0
	aV = bQ - 96
	m.G0 = aV
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	G = aW + aX
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	aY = 8
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	aZ = 1
	a0 = (bT<<(uint(aY)%32) | bU - aZ) & 65535
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	a1 = bY | bZ<<(uint(aY)%32)
	A = a1
	b = aV
	H = a0
	I = base.B2i32(a1 == 0)
	U = a0 + bV + aZ
	B = bX
	au = bR
	av = bS
	aw = aW
	ax = aX
	goto j
k:
	if I != 0 {
		P = g
		aG = A
		an = H
		ao = I
		o = U
		ap = Q
		aq = R
		ar = S
		as = T
		goto d
	}
	a2 = base.B2i32(uint32(A) <= uint32(H))
	if uint32(A) <= uint32(H) {
		bf = g
		bg = A
		bh = a2
		bi = I
		bj = U
		bk = Q
		bl = R
		bm = S
		bn = T
		goto Z
	}
	a3 = a2
	h = B - 4
	goto l
n:
	X = a4
	goto o
p:
	if X != 0 {
		J = ay
		D = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76294
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25228376
	Y = b + 16
	Z = 11
	goto q
r:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, Y)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = Y
		r = Z
		s = X
		t = az
		u = C
		v = h
		w = aA
		x = aB
		y = W
		z = 0
		goto a
	}
	goto s
u:
	aa = D + aw
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	a6 = b9 | ca<<8
	E = a6
	ab = base.B2i32(3 < uint32(a6))
	i = b7
	j = b8
	goto v
w:
	if ab != 0 {
		L = J
		af = D
		aD = ab
		l = W
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[35]))
	K = a7
	F = base.B2i32(a7 == 0)
	goto x
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 1) != 0 {
		goto af
	}
	ac = K
ag:
	cg = m.G1
	if ac != 0 {
		goto ah
	}
	ba = 1
ai:
	if ba == 0 {
		L = J
		af = D
		aD = ac
		l = F
		goto c
	}
	aC = ac
	goto z
af:
	m.StepsLeft = c - 1
	ce = m.T0[K].(func(*base.Module, int32) int32)(m, 422)
	a = m.M
	c = m.StepsLeft
	a9 = 1
	cf = m.G1
	if cf == a9 {
		q = J
		r = D
		s = E
		t = K
		u = C
		v = h
		w = i
		x = j
		y = F
		z = a9
		goto a
	}
	ac = ce
	goto ag
ah:
	ba = cg
	goto ai
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76303
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25228376
	ad = b + 32
	ae = 11
	goto B
C:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, ad)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = ad
		r = ae
		s = E
		t = aC
		u = C
		v = h
		w = i
		x = j
		y = F
		z = 2
		goto a
	}
	goto D
E:
	bb = E + C
	ag = af + E
	ah = j | i<<8
	bc = base.B2i32(uint32(ag+4) <= uint32(ah))
	if uint32(ag+4) <= uint32(ah) {
		ay = L
		V = ah
		a4 = bc
		az = ag
		C = bb
		aA = i
		aB = j
		W = l
		goto m
	}
	aE = ah
	N = bc
	n = ag
	O = bb
	goto F
G:
	ai = aE
	goto H
I:
	if ai != 0 {
		aF = L
		bd = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 76311
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25228376
	aj = b - -64
	ak = 11
	goto J
K:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, aj)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = aj
		r = ak
		s = N
		t = n
		u = O
		v = h
		w = i
		x = j
		y = l
		z = 3
		goto a
	}
	goto L
N:
	cs = base.B2i32(uint32(n) <= uint32(B))
	if uint32(n) <= uint32(B) {
		P = aF
		aG = cs
		an = N
		ao = n
		o = O
		ap = h
		aq = i
		ar = j
		as = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 76315
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25228376
	al = b + 48
	am = 11
	goto O
P:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, al)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		q = al
		r = am
		s = N
		t = n
		u = O
		v = h
		w = i
		x = j
		y = l
		z = 4
		goto a
	}
	goto Q
R:
	aH = aG
	goto S
T:
	if aH == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 76327
	*(*int32)(unsafe.Add(a, uint32(b))) = 25228376
	at = 11
	goto U
aj:
	be = av + ax + au<<1 + 8
	if be <= o {
		aI = be
		goto X
	}
	goto ak
V:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, b)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = P
		r = at
		s = an
		t = ao
		u = o
		v = ap
		w = aq
		x = ar
		y = as
		z = 5
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = (o - aI) & 65535
	p = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 76289
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25228376
	aJ = b + 80
	aK = 11
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, aJ)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		q = aJ
		r = aK
		s = bh
		t = bi
		u = bj
		v = bk
		w = bl
		x = bm
		y = bn
		z = 6
		goto a
	}
	goto ad
ae:
	m.G0 = b + 96
	m.StepsLeft = c
	return p
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, aV, aW, aX, aY, aZ, j, a0, a1, a2, a3, a4, b, q, l, ad int32
	var K, a5, a6, a7, a8, a9, ba, bb, r, bc, s, bd, t, be, ae, bf int32
	var bg, L, bh, af, bi, ag, bj, ah, bk, ai, aj, g, f, ak, al, bl int32
	var h, u, bm, bn, bo, bp, bq, br, bs, bt, am, v, w, bu, bv, an int32
	var d, n, bw, bx, by, bz, bA, N, ao, ap, x, i, o, e, bB, bC int32
	var y, bD, z, bE, bF, aq, bG, O, bH, ar, bI, bJ, bK, bL, as, at int32
	var bM, au, bN, av, bO, P, bP, A, bQ, B, bR, bS, bT, Q, bU, aw int32
	var ax, bV, bW, bX, bY, bZ, b0, ay, az, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aA, b9, ca, cb, cc, aB, cd, ce, cf, aC, aD, aE, aF, C, D int32
	var cg, aG, R, S, T, U, V, ch, ci, cj, ck, cl, cm, k, cn, co int32
	var cp int32
	var cq, aH, cr, aI, E, cs, aJ, F, W, aK, ct, X, cu, aL, aM, p int64
	var cv, aN, G, cw, aO, H, aP, Y, aQ, Z, aa, cx, aR, cy, ab, cz int64
	var aS, cA, aT, aU, I, ac int64
	J = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	b = l0
	q = l1
	l = l2
	ad = J
	aH = 0
	K = J
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	r = J
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	s = ad
	E = aH
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	t = s
m:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(r == ae) != 0 {
		goto n
	}
	L = t
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	aJ = E
q:
	af = L
	F = aJ
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	ai = af
	aj = K
t:
	g = q
	f = l
	ak = ai
	W = F
	al = aj
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = m.G1
	if bl == 0 {
		goto v
	}
	x = g
	i = f
	o = ak
	p = W
	e = al
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	y = o
	G = p
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	z = y
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	O = z
C:
	bH = m.G1
	if bH == 0 {
		goto D
	}
	aO = G
E:
	ar = O
	H = aO
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	at = ar
	aQ = H
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	P = at
	aa = aQ
e:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	A = P
	ab = aa
K:
	bQ = m.G1
	if bQ == 0 {
		goto L
	}
	B = A
M:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(r == 2) != 0 {
		goto N
	}
	Q = B
O:
	bU = m.G1
	if Q != 0 {
		goto P
	}
	aw = 1
Q:
	if aw == 0 {
		goto a
	}
	ax = Q
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	aE = ax
	aU = ab
	aF = e
T:
	C = aE
	I = aU
	D = aF
c:
	cg = m.G1
	if cg == 0 {
		goto U
	}
a:
	m.StepsLeft = c
	return
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 28
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int64)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = a0
	q = a4
	l = a1
	ad = a2
	aH = cq
	K = a3
	goto g
d:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = V
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = U
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
	m.StepsLeft = c
	return
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = bb
	goto i
j:
	if q == 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = base.B2i32(uint64(aI+base.I64_extend_i32_u(l)+2) < uint64(cr))
	E = aI
	goto k
l:
	if s != 0 {
		af = s
		F = E
		goto r
	}
	t = l + 2
	goto m
n:
	m.StepsLeft = c - 1
	bf = Fn2982(m, b, t)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		R = q
		S = l
		T = t
		ac = E
		U = K
		V = 0
		goto d
	}
	L = bf
	goto o
p:
	if L != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aJ = cs
	goto q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F + 1
	ag = base.I32_wrap_i64(F)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = ag + bj
	bk = 34
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bk)
	ai = ah
	aj = ag
	goto t
v:
	if 4 <= uint32(f) {
		goto V
	}
	v = 0
W:
	if uint32(f) <= uint32(v) {
		goto X
	}
	w = v
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g+w))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[36]))))
	if bv != 0 {
		goto Z
	}
	d = w
b:
	if uint32(d) < uint32(f) {
		goto aa
	}
	n = d
ab:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto ac
	}
	X = aK
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = 34
	*(*uint8)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(X)))) = uint8(by)
	goto a
aa:
	if d != 0 {
		goto ae
	}
	N = g
	ao = f
	aM = W
af:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	x = N
	i = ao
	o = ap - 34
	p = aM
	e = ap
	goto w
ag:
	d = h + 3
	goto b
ah:
	d = h + 1
	goto b
ai:
	d = h + 2
	goto b
V:
	h = 0
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + h
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[36]))))
	if bn == 0 {
		d = h
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[36]))))
	if bp == 0 {
		goto ah
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[36]))))
	if br == 0 {
		goto ai
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[36]))))
	if bt == 0 {
		goto ag
	}
	am = h + 4
	if uint32(h+7) < uint32(f) {
		h = am
		goto aj
	}
	v = am
	goto W
X:
	d = v
	goto b
Z:
	an = w + 1
	if f != an {
		w = an
		goto Y
	}
	n = f
	goto ab
ac:
	if n != 0 {
		goto ak
	}
al:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	X = ct + base.I64_extend_i32_u(n)
	goto ad
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bw+base.I32_wrap_i64(aK), g, n)
	goto al
ae:
	if d != 0 {
		goto am
	}
an:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aL = cu + base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	N = g + d
	ao = f - d
	aM = aL
	goto af
am:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bz+bA, g, d)
	goto an
x:
	switch o {
	case 0:
		goto ao
	case 1, 2, 3, 4:
		P = o
		aa = p
		goto e
	case 5:
		at = o
		aQ = p
		goto H
	default:
	}
	bC = base.B2i32(e != 92)
	if e != 92 {
		P = bC
		aa = p
		goto e
	}
ao:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	y = base.B2i32(uint64(aN+base.I64_extend_i32_u(i)+3) <= uint64(cv))
	G = aN
	goto y
z:
	if y != 0 {
		ar = y
		H = G
		goto F
	}
	z = i + 3
	goto A
B:
	m.StepsLeft = c - 1
	bF = Fn2982(m, b, z)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bG = m.G1
	if bG == aq {
		R = x
		S = i
		T = z
		ac = G
		U = e
		V = aq
		goto d
	}
	O = bF
	goto C
D:
	if O != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aO = cw
	goto E
G:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H + aP
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = 92
	*(*uint8)(unsafe.Add(a, uint32(bJ+base.I32_wrap_i64(H)))) = uint8(bK)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y + aP
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = bL + base.I32_wrap_i64(Y)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(e)
	C = as
	I = Y
	D = e
	goto c
I:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z + 1
	au = base.I32_wrap_i64(Z)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = au + bN
	bO = 39
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bO)
	C = av
	I = Z
	D = au
	goto c
J:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aR = cx + base.I64_extend_i32_u(i) + 7
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	A = base.B2i32(uint64(aR) <= uint64(cy))
	ab = aR
	goto K
L:
	if A != 0 {
		ax = A
		goto R
	}
	B = i + 7
	goto M
N:
	m.StepsLeft = c - 1
	bS = Fn2982(m, b, B)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		R = x
		S = i
		T = B
		ac = ab
		U = e
		V = 2
		goto d
	}
	Q = bS
	goto O
P:
	aw = bU
	goto Q
S:
	if int32(1)<<(uint(e)%32)&-14081 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		b3 = 92
		*(*uint8)(unsafe.Add(a, uint32(b1+b2))) = uint8(b3)
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		b6 = 117
		*(*uint8)(unsafe.Add(a, uint32(b4+b5+1))) = uint8(b6)
		b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aA = 48
		*(*uint8)(unsafe.Add(a, uint32(b7+b8+2))) = uint8(aA)
		b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*uint8)(unsafe.Add(a, uint32(b9+ca+3))) = uint8(aA)
		cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aB = 4
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aB)%32)))+uint32(_consts[37]))))
		*(*uint8)(unsafe.Add(a, uint32(cb+cc+aB))) = uint8(cd)
		ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aC = ce + cf + 5
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[37]))))
		*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
		cA = *(*int64)(unsafe.Add(a, uint32(b)+16))
		aT = cA + 6
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
		aE = aC
		aU = aT
		aF = aD
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bY = 92
	*(*uint8)(unsafe.Add(a, uint32(bW+bX))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = bZ + b0 + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aS = cz + 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	C = ay
	I = aS
	D = az
	goto c
U:
	aG = 1
	g = x + aG
	f = i - aG
	ak = C
	W = I
	al = D
	goto u
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, n int32
	var i, c, f, U, V, aK, N, bF, bG, bH, bI, bJ, bK, bL, o, bM int32
	var bN, p, bO, aL, bP, aM, bQ, bR, W, bS, ar, bT, bU, t, bV, as int32
	var bW, bX, u, bY, aN, at, bZ, au, b0, b1, b2, aO, aP, g, b3, aQ int32
	var aR, O, q, X, b4, Y, l, b5, Z, b6, aS, aa, v, b7, b8, b9 int32
	var d, ca, cb, aT, aU, aV, av, cc, P, ab, ac, aW, aX, cd, aY, aZ int32
	var a0, ce, aw, a1, ad, w, ax, cf, ae, cg, a2, r, x, ch, ci, cj int32
	var e, ck, a3, ay, az, cl, a4, y, Q, af, a5, a6, a7, cm, a8, a9 int32
	var ba, cn, bb, bc, bd, be, bf, bg, bh, ag, R, ah, ai, aj, co, aA int32
	var aB, z, aC, ak, cp, bi, aD, aE, cq, aF, bj, bk, S, al, aG, cr int32
	var cs, ct, j, cu, bl, aH, cv, am, an, ao, bm, bn, cw, bo, bp, bq int32
	var cx, br, ap, cy, A, B, C, D, E, F, G, H, cz, cA, cB, cC int32
	var cD, cE, k, cF, cG, cH int32
	var cI, s, I, J, T, aq, aI, aJ, K int64
	L = 0
	bs = m.G1
	if bs == 2 {
		goto f
	}
	n = l0
	i = l1
	c = l2
	f = l3
	U = L
	V = L
	s = 0
	aK = L
	N = L
g:
	bF = m.G1
	if bF == 2 {
		goto h
	}
	o = L
i:
	bM = m.G1
	if bM == 0 {
		goto j
	}
	p = aK
k:
	bO = m.G1
	if i != 0 {
		goto l
	}
	aL = 1
m:
	if aL != 0 {
		goto n
	}
	ar = V
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	t = U
q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	u = ar
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	au = n
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	aO = au
	aP = t
	g = u
y:
	b3 = m.G1
	if b3 != 0 {
		goto z
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	aQ = 1
A:
	aR = aO
	O = aP
	q = g
	X = aQ
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	Y = aR
	l = N
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	aa = Y
	v = X
	J = s
F:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	d = O
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	ad = aa
	w = v
	ax = f
J:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	r = ad
	x = ax
	T = J
L:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	e = d
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	be = r
	bf = w
	bg = c
	bh = x
P:
	ag = be
	R = bf
	ah = bg
	ai = bh
	aj = e
	aq = T
b:
	co = m.G1
	if co == 0 {
		goto Q
	}
	aA = ag
	aB = R
	z = ah
	aC = ai
	ak = aj
	aI = aq
e:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	aD = aA
	aE = aB
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	S = aD
	al = aE
	aG = aC
	aJ = aI
U:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	j = ak
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	br = al
Y:
	ap = br
c:
	cy = m.G1
	if cy == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 40
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cI = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = bx
	i = bE
	c = by
	f = bz
	U = bA
	V = bB
	s = cI
	aK = bC
	N = bD
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = H
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = G
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 40
	m.StepsLeft = b
	return 0
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	o = bL
	goto i
j:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	p = bN
	goto k
l:
	aL = bO
	goto m
n:
	bP = m.G1
	aM = 0
	if base.B2i32(bP == aM)|base.B2i32(o == aM) != 0 {
		goto aa
	}
	W = V
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	ar = W
	goto o
aa:
	m.StepsLeft = b - 1
	bQ = Fn2318(m, p, 56)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		A = n
		B = i
		C = c
		D = f
		E = U
		F = V
		K = s
		G = N
		H = 0
		goto a
	}
	W = bQ
	goto ab
ac:
	if W != 0 {
		aO = n
		aP = U
		g = W
		goto y
	}
	m.StepsLeft = b
	return 0
p:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	t = bU
	goto q
r:
	as = 1
	m.StepsLeft = b - 1
	bW = Fn3219(m, n, i, as, t)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == as {
		A = n
		B = i
		C = c
		D = f
		E = t
		F = ar
		K = s
		G = N
		H = as
		goto a
	}
	u = bW
	goto s
t:
	aN = 0
	at = base.B2i32(u == aN)
	if at != aN {
		au = at
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = at
	O = t
	q = u
	X = bZ
	goto B
v:
	m.StepsLeft = b - 1
	Fn2882(m, p, i)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = au
		B = i
		C = c
		D = f
		E = t
		F = u
		K = s
		G = N
		H = 2
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	aQ = i
	goto A
C:
	Y = base.B2i32(f == 0)
	l = q + X*48 - 40
	goto D
E:
	if Y != 0 {
		aA = Y
		aB = X
		z = c
		aC = f
		ak = O
		aI = s
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = base.B2i32(Z == 0)
	if Z == 0 {
		aA = Z
		aB = b6
		z = c
		aC = f
		ak = O
		aI = s
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = Z
	v = aS
	J = base.I64_extend_i32_u(aS) + 1
	goto F
G:
	m.StepsLeft = b - 1
	b8 = Fn2318(m, p, J)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		A = aa
		B = v
		C = c
		D = f
		E = O
		F = q
		K = J
		G = l
		H = 3
		goto a
	}
	d = b8
	goto H
I:
	cb = base.B2i32(d == 0)
	if d == 0 {
		aw = cb
		goto d
	}
	aT = 0
	aU = base.B2i32(v == aT)
	if aU == aT {
		goto ad
	}
ae:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d))) = uint8(aV)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(av)+uint32(_consts[39]))))
	if aV <= cc {
		aw = aU
		goto d
	}
	if av == 91 {
		goto af
	}
	P = av
ag:
	ab = d
	ac = 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ac+d))))
	if aW == P {
		goto ai
	}
	aY = ac
	aZ = aW
aj:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aZ)
	a0 = 1
	ab = ab + a0
	ac = aY + a0
	goto ah
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	a1 = 0
	ad = base.B2i32(c == a1)
	w = a1
	ax = aw
	goto J
ad:
	base.MemoryCopy(m, d, aa, v)
	goto ae
af:
	P = 93
	goto ag
ak:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ce)
	aw = P
	goto d
ai:
	aX = ac + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d+aX))))
	if P != cd {
		goto ak
	}
	aY = aX
	aZ = P
	goto aj
K:
	if ad != 0 {
		ag = ad
		R = w
		ah = c
		ai = ax
		aj = d
		aq = J
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = base.B2i32(ae == 0)
	if ae == 0 {
		ag = cg
		R = w
		ah = c
		ai = ae
		aj = d
		aq = J
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = a2
	x = ae
	T = base.I64_extend_i32_u(a2) + 1
	goto L
M:
	m.StepsLeft = b - 1
	ci = Fn2318(m, p, T)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		A = r
		B = w
		C = c
		D = x
		E = d
		F = q
		K = T
		G = l
		H = 4
		goto a
	}
	e = ci
	goto N
O:
	a3 = base.B2i32(e == 0)
	if e == 0 {
		ag = r
		R = w
		ah = a3
		ai = x
		aj = e
		aq = T
		goto b
	}
	if r != 0 {
		goto al
	}
am:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(r+e))) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[39]))))
	a4 = base.B2i32(ay <= cl)
	if a4 == ay {
		goto an
	}
	bb = a4
	bc = a3
	bd = x
ao:
	be = bb
	bf = e
	bg = bc
	bh = bd
	goto P
al:
	base.MemoryCopy(m, e, x, r)
	goto am
an:
	if az == 91 {
		goto ap
	}
	y = az
aq:
	Q = e
	af = 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(af+e))))
	if a5 == y {
		goto as
	}
	a8 = af
	a9 = a5
at:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a9)
	ba = 1
	Q = Q + ba
	af = a8 + ba
	goto ar
ap:
	y = 93
	goto aq
au:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cn)
	bb = Q
	bc = cm
	bd = y
	goto ao
as:
	a6 = af + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+a6))))
	cm = base.B2i32(y != a7)
	if y != a7 {
		goto au
	}
	a8 = a6
	a9 = y
	goto at
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = R
	m.StepsLeft = b
	return q
R:
	bi = 0
	aD = base.B2i32(z == bi)
	aE = bi
	goto S
T:
	if aD != 0 {
		ap = aE
		goto c
	}
	aF = 0
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if bj == aF {
		ap = aF
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	S = bk
	al = aF
	aG = bj
	aJ = base.I64_extend_i32_u(bk) + 1
	goto U
V:
	m.StepsLeft = b - 1
	cs = Fn2318(m, p, aJ)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		A = S
		B = al
		C = z
		D = aG
		E = ak
		F = q
		K = aJ
		G = l
		H = 5
		goto a
	}
	j = cs
	goto W
X:
	if j == 0 {
		ap = al
		goto c
	}
	if S != 0 {
		goto av
	}
aw:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(S+j))) = uint8(bl)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(aH)+uint32(_consts[39]))))
	if cv < bl {
		goto ax
	}
ay:
	br = j
	goto Y
av:
	base.MemoryCopy(m, j, aG, S)
	goto aw
ax:
	if aH == 91 {
		goto az
	}
	am = aH
aA:
	an = j
	ao = 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ao+j))))
	if bm == am {
		goto aC
	}
	bo = ao
	bp = bm
aD:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bp)
	bq = 1
	an = an + bq
	ao = bo + bq
	goto aB
az:
	am = 93
	goto aA
aE:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cx)
	goto ay
aC:
	bn = ao + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(j+bn))))
	if am != cw {
		goto aE
	}
	bo = bn
	bp = am
	goto aD
Z:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	m.StepsLeft = b
	return q
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cQ, cR, cS, cT, cU, g, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, e, aQ, L, by, bz, bA, bB, n, o, bC, c5, c6, c7, c8, c9 int32
	var da, db, j, dc, dd, f, de, df, dg, bD, dh, bE, bF, N, c, ad int32
	var k, p, ae, di, bG, bH, dj, dk, dl, dm, dn, af, do, dp, dq, dr int32
	var aR, aS, ag, bI, ds, dt, du, dv, dw, dx, dy, bJ, dz, dA, aT, aU int32
	var dB, bK, dC, dD, dE, dF, dG, dH, dI, dJ, ah, dK, dL, dM, dN, dO int32
	var bL, dP, aV, ai, dQ, bM, bN, aj, ak, A, dR, dS, dT, O, P, dU int32
	var bO, dV, dW, dX, dY, dZ, al, d0, d1, d2, d3, aW, aX, am, bP, d4 int32
	var d5, d6, d7, d8, d9, ea, bQ, eb, ec, aY, aZ, ed, bR, ee, ef, eg int32
	var eh, ei, ej, ek, el, an, em, en, eo, bS, ep, eq, bT, ao, er, Q int32
	var es, a0, et, eu, ev, ew, ex, ap, ey, ez, eA, eB, a1, a2, aq, bU int32
	var eC, eD, eE, eF, eG, eH, eI, bV, eJ, eK, a3, a4, eL, bW, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, ar, eU, eV, eW, eX, eY, bX, h, bY, eZ int32
	var R, bZ, b0, b1, b2, b3, E, b4, F, b5, b6, b7, e0, b8, e1, a5 int32
	var b9, e2, e3, e4, a6, e5, as, G, a7, a8, e6, ca, cb, e7, a9, S int32
	var T, e8, U, e9, fa, fb, fc, fd, fe, at, ff, fg, fh, B, ba, au int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, cc, fr, fs, V, ft, cd, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, av, fD, fE, fF, fG, fH, bb, fI int32
	var fJ, bc, fK, ce, cf, cg, bd, W, X, fL, aw, fM, ch, fN, fO, fP int32
	var fQ, fR, ax, fS, fT, fU, fV, be, bf, ay, ci, fW, fX, fY, fZ, f0 int32
	var f1, f2, cj, f3, f4, bg, bh, f5, ck, f6, f7, f8, f9, ga, gb, gc int32
	var gd, az, ge, gf, gg, gh, gi, cl, aA, cm, cn, co, cp, cq, aB, aC int32
	var aD, H, I, J, K, gj, cr, cs, gk, bi, aE, Y, gl, Z, gm, gn int32
	var gp, gq, gr, gs, aF, gt, gu, gv, C, bj, aG, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, ct, gF, gG, aa, gH, cu, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, aH, gR, gS, gT, gU, gV, bk, gW, gX, cv, gY, cw, cx int32
	var gZ, cy, aI, D, g0, g1, bl, cz, g2, g3, cA, ab, g4, bm, g5, g6 int32
	var g7, g8, g9, aJ, ha, hb, hc, d, cB, cC, hd, he, hf, hg, hh, hi int32
	var hj, aK, hk, cD, ac, aL, hl, cE, hm, cF, hn, ho, bn, hp, bo, hq int32
	var hr, cG, hs, cH, q, ht, hu, hv, cI, hw, hx, hy, hz, hA, cJ, cK int32
	var hB, hC, hD, bp, bq, hE, hF, hG, hH, hI, hJ, aM, hK, hL, hM, br int32
	var hN, bs, hO, aN, aO, hP, hQ, cL, cM, bt, hR, hS, hT, bu, bv, hU int32
	var hV, hW, hX, r, s, t, u, v, w, x, y, z, hY, hZ, h0, h1 int32
	var h2, h3, i, h4, h5, h6 int32
	var h7, cN, bw, h8, cO, bx, h9, cP, ia, aP int64
	_ = hV
	l = 0
	cQ = m.G1
	if cQ == 2 {
		goto n
	}
	e = l0
	aQ = l1
	L = l2
	by = l
	bz = l
	bA = l
	bB = l
	n = l
	o = l
	bC = l
o:
	c5 = m.G1
	if c5 == 2 {
		goto p
	}
	j = l
q:
	dc = m.G1
	if dc == 0 {
		goto r
	}
	N = aQ
	c = by
	ad = bz
	k = bA
	p = bB
	ae = bC
s:
	di = m.G1
	bG = 0
	if base.B2i32(di == bG)|base.B2i32(j == bG) != 0 {
		goto t
	}
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	aV = L
	ai = ad
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	aj = N
	ak = aV
	A = ai
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	O = aj
	P = ak
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
C:
	eq = m.G1
	if eq == 0 {
		aB = O
		aC = P
		aD = A
		H = k
		I = p
		J = n
		K = o
		goto b
	}
	bT = O
	ao = P
D:
	er = m.G1
	if er != 0 {
		goto E
	}
	Q = c + 152
F:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
H:
	eY = m.G1
	if eY == 0 {
		aB = Q
		aC = ao
		aD = A
		H = k
		I = p
		J = n
		K = o
		goto b
	}
	bX = Q
	h = ao
	bY = A
I:
	eZ = m.G1
	if eZ == 0 {
		goto J
	}
	b1 = bX
	b2 = bY
	b3 = k
K:
	E = b1
	b4 = b2
	F = b3
	b5 = p
	b6 = n
	b7 = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto M
	}
	as = b4
	G = b5
	a7 = b6
	a8 = b7
N:
	e6 = m.G1
	if e6 == 0 {
		goto O
	}
	a9 = as
	S = a7
	T = a8
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	U = a9
R:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
T:
	fH = m.G1
	if fH == 0 {
		bd = U
		W = S
		X = T
		goto f
	}
	bb = U
U:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	cf = bb
	cg = S
W:
	bd = cf
	W = cg
	X = T
f:
	fL = m.G1
	if fL == 0 {
		goto X
	}
	aw = bd
Y:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(j == 4) != 0 {
		goto Z
	}
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	co = E
	cp = aw
	cq = F
ac:
	aB = co
	aC = h
	aD = cp
	H = cq
	I = G
	J = W
	K = X
b:
	gj = m.G1
	if gj == 0 {
		goto ad
	}
	bi = aB
	aE = aC
	Y = aD
ae:
	gl = m.G1
	if gl == 0 {
		goto af
	}
	Z = bi
ag:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(j == 5) != 0 {
		goto ah
	}
ai:
	gV = m.G1
	if gV == 0 {
		cx = Z
		goto aj
	}
	bk = Z
ak:
	gW = m.G1
	if gW == 0 {
		goto al
	}
	cw = bk
am:
	cx = cw
aj:
	gZ = m.G1
	if gZ == 0 {
		goto an
	}
	aI = cx
	D = aE
ao:
	g0 = m.G1
	if g0 == 0 {
		goto ap
	}
	ab = aI
aq:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 6) != 0 {
		goto ar
	}
	bs = D
as:
	hO = m.G1
	if hO == 0 {
		cM = ab
		bt = bs
		goto at
	}
	aN = ab
	aO = bs
c:
	hP = m.G1
	if hP == 0 {
		goto au
	}
	cL = aO
av:
	cM = aN
	bt = cL
at:
	hR = m.G1
	if hR == 0 {
		goto aw
	}
	bu = e
	bv = cM
ax:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
az:
	hX = m.G1
	if hX == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return
n:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 40
	cU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = cV
	aQ = c4
	L = cW
	by = cX
	bz = cY
	bA = cZ
	bB = c0
	n = c1
	o = c2
	bC = c3
	goto o
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = z
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ae
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 40
	m.StepsLeft = b
	return
p:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	j = db
	goto q
r:
	dd = m.G0
	f = dd - 176
	m.G0 = f
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+68)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = 256
	*(*uint16)(unsafe.Add(a, uint32(f)+172)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+160)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = bD
	bE = 48
	bF = dg*bE + df + 8
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = f + bE
	N = bF
	c = f
	ad = f + 152
	k = f + 32
	p = bD
	ae = de
	goto s
t:
	bH = 0
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	aR = ad
	aS = 25367870
	ag = k
	bI = bH
aD:
	ds = m.G1
	if ds == 2 {
		goto aE
	}
	bJ = bH
aF:
	dz = m.G1
	if dz == 0 {
		goto aG
	}
	aU = bI
aH:
	dB = m.G1
	bK = 0
	if base.B2i32(dB == bK)|base.B2i32(bJ == bK) != 0 {
		goto aI
	}
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
g:
	dN = m.G1
	if dN == 1 {
		r = e
		s = N
		t = L
		u = ad
		v = k
		w = p
		x = n
		y = o
		z = 0
		goto a
	}
	goto u
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	dp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aR = do
	aS = dp
	ag = dq
	bI = dr
	goto aD
aL:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aU
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto g
aE:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bJ = dy
	goto aF
aG:
	dA = m.G0
	aT = dA - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ag
	aU = aT
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2307(m, aR, aS, ag)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aL
	}
	goto aJ
aK:
	m.G0 = aU + 16
	goto g
v:
	bL = *(*int32)(unsafe.Add(a, uint32(L)+88))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+41)))
	aV = bL
	ai = base.B2i32(dP&1 == 0)
	goto w
x:
	if ai != 0 {
		bX = N
		h = aV
		bY = ai
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(bM)+32)))
	aj = bN
	ak = bM
	A = base.B2i32(bN < 0)
	goto y
z:
	if A != 0 {
		bT = aj
		ao = ak
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+aj*12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dT
	O = c + 152
	P = c + 16
	goto A
B:
	bO = 0
	dV = m.G1
	if dV == 2 {
		goto aM
	}
	aW = O
	aX = 25331433
	am = P
	bP = bO
aN:
	d4 = m.G1
	if d4 == 2 {
		goto aO
	}
	bQ = bO
aP:
	eb = m.G1
	if eb == 0 {
		goto aQ
	}
	aZ = bP
aR:
	ed = m.G1
	bR = 0
	if base.B2i32(ed == bR)|base.B2i32(bQ == bR) != 0 {
		goto aS
	}
aT:
	ef = m.G1
	if ef == 0 {
		goto aU
	}
h:
	bS = 1
	ep = m.G1
	if ep == bS {
		r = e
		s = O
		t = P
		u = A
		v = k
		w = p
		x = n
		y = o
		z = bS
		goto a
	}
	goto C
aM:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(al)))
	d1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aW = d0
	aX = d1
	am = d2
	bP = d3
	goto aN
aV:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aW
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aZ
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	goto h
aO:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bQ = ea
	goto aP
aQ:
	ec = m.G0
	aY = ec - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = am
	aZ = aY
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2307(m, aW, aX, am)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aV
	}
	goto aT
aU:
	m.G0 = aZ + 16
	goto h
E:
	Q = bT
	goto F
G:
	a0 = 0
	et = m.G1
	if et == 2 {
		goto aW
	}
	a1 = Q
	a2 = 25331438
	aq = a0
	bU = a0
aX:
	eC = m.G1
	if eC == 2 {
		goto aY
	}
	bV = a0
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	a4 = bU
a1:
	eL = m.G1
	bW = 0
	if base.B2i32(eL == bW)|base.B2i32(bV == bW) != 0 {
		goto a2
	}
a3:
	eN = m.G1
	if eN == 0 {
		goto a4
	}
i:
	eX = m.G1
	if eX == 1 {
		r = e
		s = Q
		t = ao
		u = A
		v = k
		w = p
		x = n
		y = o
		z = 2
		goto a
	}
	goto H
aW:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(ap)))
	ez = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	a1 = ey
	a2 = ez
	aq = eA
	bU = eB
	goto aX
a5:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	goto i
aY:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bV = eI
	goto aZ
a0:
	eK = m.G0
	a3 = eK - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = aq
	a4 = a3
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2307(m, a1, a2, aq)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto a5
	}
	goto a3
a4:
	m.G0 = a4 + 16
	goto i
J:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+46)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	b0 = base.B2i32(uint32(bZ) <= uint32(R))
	if uint32(bZ) <= uint32(R) {
		aB = R
		aC = h
		aD = b0
		H = k
		I = p
		J = n
		K = o
		goto b
	}
	b1 = R
	b2 = b0
	b3 = R << 1
	goto K
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(F+e1))))
	b9 = a5 - 65534
	switch b9 {
	case 0:
		a6 = 25331895
		goto j
	case 1:
		goto a6
	default:
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+base.I32_extend16_s(a5)*12)))
	a6 = e4
j:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+46)))
	as = base.B2i32(uint32(E) <= uint32(e5))
	G = a6
	a7 = a5
	a8 = b9
	goto N
a6:
	a6 = 25285407
	goto j
O:
	if as != 0 {
		bd = as
		W = a7
		X = a8
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cb = ca + 5
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	a9 = ca
	S = cb
	T = base.B2i32(uint32(cb) < uint32(e7))
	goto P
Q:
	if T != 0 {
		bb = a9
		goto U
	}
	U = c + 152
	goto R
S:
	fa = m.G1
	if fa == 2 {
		goto a7
	}
	B = U
	ba = 25379643
	au = 5
	cN = 0
a8:
	fi = m.G1
	if fi != 0 {
		goto a9
	}
	bw = base.I64_extend_i32_s(au)
ba:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bb
	}
	cc = 0
bc:
	if base.B2i32(fj == 0)|base.B2i32(cc == 0) != 0 {
		goto bd
	}
	V = au
be:
	ft = m.G1
	cd = 0
	if base.B2i32(ft == cd)&base.B2i32(cd < V) != 0 {
		goto bf
	}
k:
	fG = m.G1
	if fG == 1 {
		r = e
		s = E
		t = h
		u = U
		v = F
		w = G
		x = S
		y = T
		z = 3
		goto a
	}
	goto T
a7:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	fg = *(*int32)(unsafe.Add(a, uint32(at)+8))
	h7 = *(*int64)(unsafe.Add(a, uint32(at)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	B = ff
	ba = fh
	au = fg
	cN = h7
	goto a8
bg:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(av))) = B
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = bw
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	goto k
a9:
	bw = cN
	goto ba
bb:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cc = fq
	goto bc
bd:
	m.StepsLeft = b - 1
	fr = Fn2312(m, B, bw)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bg
	}
	V = fr
	goto be
bf:
	if V != 0 {
		goto bh
	}
bi:
	fw = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = V + fw
	goto k
bh:
	fu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, fu+fv, ba, V)
	goto bi
V:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = S
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bc = fJ + bb
	fK = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(bc)+4)) = uint8(fK)
	ce = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce
	cf = bc
	cg = ce
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	aw = c + 152
	goto Y
Z:
	ch = 0
	fN = m.G1
	if fN == 2 {
		goto bj
	}
	be = aw
	bf = 25331433
	ay = c
	ci = ch
bk:
	fW = m.G1
	if fW == 2 {
		goto bl
	}
	cj = ch
bm:
	f3 = m.G1
	if f3 == 0 {
		goto bn
	}
	bh = ci
bo:
	f5 = m.G1
	ck = 0
	if base.B2i32(f5 == ck)|base.B2i32(cj == ck) != 0 {
		goto bp
	}
bq:
	f7 = m.G1
	if f7 == 0 {
		goto br
	}
l:
	gh = m.G1
	if gh == 1 {
		r = e
		s = E
		t = h
		u = aw
		v = F
		w = G
		x = W
		y = X
		z = 4
		goto a
	}
	goto aa
bj:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	fT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	be = fS
	bf = fT
	ay = fU
	ci = fV
	goto bk
bs:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(az))) = be
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bh
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 16
	goto l
bl:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cj = f2
	goto bm
bn:
	f4 = m.G0
	bg = f4 - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ay
	bh = bg
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2307(m, be, bf, ay)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bs
	}
	goto bq
br:
	m.G0 = bh + 16
	goto l
ab:
	cl = F + 2
	aA = E + 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	cn = base.B2i32(uint32(aA) < uint32(cm))
	if uint32(aA) < uint32(cm) {
		E = aA
		b4 = cn
		F = cl
		b5 = G
		b6 = W
		b7 = X
		goto L
	}
	co = aA
	cp = cn
	cq = cl
	goto ac
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cs = cr + 1
	gk = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bi = cs
	aE = cr
	Y = base.B2i32(uint32(cs) < uint32(gk))
	goto ae
af:
	if Y != 0 {
		bk = bi
		goto ak
	}
	Z = c + 152
	goto ag
ah:
	gn = m.G1
	if gn == 2 {
		goto bt
	}
	C = Z
	bj = 25367803
	aG = 1
	cO = 0
bu:
	gw = m.G1
	if gw != 0 {
		goto bv
	}
	bx = base.I64_extend_i32_s(aG)
bw:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto bx
	}
	ct = 0
by:
	if base.B2i32(gx == 0)|base.B2i32(ct == 0) != 0 {
		goto bz
	}
	aa = aG
bA:
	gH = m.G1
	cu = 0
	if base.B2i32(gH == cu)&base.B2i32(cu < aa) != 0 {
		goto bB
	}
m:
	gU = m.G1
	if gU == 1 {
		r = e
		s = Z
		t = aE
		u = Y
		v = H
		w = I
		x = J
		y = K
		z = 5
		goto a
	}
	goto ai
bt:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 20
	gs = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(aF)))
	gu = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	C = gt
	bj = gv
	aG = gu
	cO = h8
	goto bu
bC:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = bx
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 20
	goto m
bv:
	bx = cO
	goto bw
bx:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ct = gE
	goto by
bz:
	m.StepsLeft = b - 1
	gF = Fn2312(m, C, bx)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bC
	}
	aa = gF
	goto bA
bB:
	if aa != 0 {
		goto bD
	}
bE:
	gK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aa + gK
	goto m
bD:
	gI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, gI+gJ, bj, aa)
	goto bE
al:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bk
	gX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cv = aE + gX
	gY = 41
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(gY)
	cw = cv
	goto am
an:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aI = base.B2i32(cy == 0)
	D = cy
	goto ao
ap:
	if aI != 0 {
		aN = aI
		aO = D
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(D+g1))) = uint8(bl)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	g2 = base.B2i32(cz == bl)
	if cz == bl {
		aN = g2
		aO = D
		goto c
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+173)))
	cA = g3 & 4
	if cA != 0 {
		aN = cA
		aO = D
		goto c
	}
	ab = c + 152
	goto aq
ar:
	bm = 0
	g5 = m.G1
	if g5 == 2 {
		goto bF
	}
	d = ab
	cB = bm
	cC = bm
	cP = 0
bG:
	hd = m.G1
	if hd == 2 {
		goto bH
	}
	aK = bm
bI:
	hk = m.G1
	if hk == 0 {
		goto bJ
	}
	ac = cB
	aL = cC
	aP = cP
bK:
	hl = m.G1
	if aL != 0 {
		goto bL
	}
	cE = 1
bM:
	if cE != 0 {
		goto bN
	}
	bo = ac
bO:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(aK == 1) != 0 {
		goto bP
	}
	cH = bo
bQ:
	q = cH
bR:
	ht = m.G1
	hu = m.G1
	if hu != 0 {
		goto bS
	}
	if q != 0 {
		goto bT
	}
	hz = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(hz)
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cJ = base.B2i32(hA == 0)
bU:
	if cJ != 0 {
		goto bV
	}
	cK = 1
bW:
	if cK != 0 {
		goto bX
	}
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hN = m.G1
	if hN == 1 {
		r = e
		s = ab
		t = D
		u = Y
		v = H
		w = I
		x = J
		y = K
		z = 6
		goto a
	}
	bs = br
	goto as
bF:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 20
	g9 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hb = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d = ha
	cB = hc
	cC = hb
	cP = h9
	goto bG
e:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bq
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = aP
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	br = 0
	goto d
bH:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	aK = hj
	goto bI
bJ:
	ia = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = cD
	aL = base.B2i32(cD == 0)
	aP = ia + 1
	goto bK
bL:
	cE = hl
	goto bM
bN:
	hm = m.G1
	cF = 0
	if base.B2i32(hm == cF)|base.B2i32(aK == cF) != 0 {
		goto b0
	}
	bn = ac
b1:
	hp = m.G1
	if hp == 0 {
		q = bn
		goto bR
	}
	bo = bn
	goto bO
b0:
	m.StepsLeft = b - 1
	hn = Fn2318(m, ac, aP)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		bp = ac
		bq = 0
		goto e
	}
	bn = hn
	goto b1
bP:
	m.StepsLeft = b - 1
	hr = Fn2302(m, aP)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hs = m.G1
	if hs == cG {
		bp = bo
		bq = cG
		goto e
	}
	cH = hr
	goto bQ
bS:
	cJ = aL
	goto bU
bT:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cI = hv + 1
	if cI != 0 {
		goto b2
	}
b3:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	hy = hx | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	br = q
	goto d
b2:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, q, hw, cI)
	goto b3
bV:
	cK = ht
	goto bW
bX:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aK == 2) != 0 {
		goto b4
	}
b5:
	goto bY
b4:
	m.StepsLeft = b - 1
	Fn2314(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		bp = q
		bq = 2
		goto e
	}
	goto b5
bZ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	br = q
	goto d
au:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cL = hQ
	goto av
aw:
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	hT = *(*int32)(unsafe.Add(a, uint32(e)+252))
	bu = hT
	bv = hS
	goto ax
ay:
	m.StepsLeft = b - 1
	hV = Fn3096(m, ae, 192, bv, bu, 0, bt, -7)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		r = bu
		s = bv
		t = bt
		u = Y
		v = H
		w = I
		x = J
		y = K
		z = 7
		goto a
	}
	goto az
aA:
	m.G0 = c + 176
	goto aB
}
func Fn3749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, l int32
	var c, ah, aJ, ai, aK, aL, aM, bB, bC, bD, bE, bF, bG, bH, n, bI int32
	var aN, aO, f, aj, g, bJ, aP, ak, o, bK, s, Q, p, bL, aQ, aR int32
	var aS, aT, bM, bN, F, G, H, bO, aU, bP, aV, bQ, bR, R, bS, aW int32
	var S, bT, bU, bV, aX, bW, T, bX, aY, aZ, a0, bY, U, al, am, V int32
	var bZ, b0, b1, a1, b2, a2, an, ao, ap, aq, ar, b3, b4, t, a3, a4 int32
	var u, d, b5, a5, a6, a7, W, b6, as, X, h, b7, b8, i, I, b9 int32
	var a8, ca, cb, cc, Y, cd, a9, at, ce, cf, cg, ch, Z, ci, ba, au int32
	var av, cj, bb, bc, J, K, aa, L, ck, bd, cl, ab, cm, cn, ac, co int32
	var cp, cq, aw, cr, cs, ct, cu, cv, be, bf, bg, ax, cw, cx, ay, cy int32
	var cz, cA, az, aA, aB, cB, bh, aC, ad, bi, aD, cC, bj, bk, ae, cD int32
	var q, cE, r, aE, cF, bl, N, cG, v, w, x, y, z, A, B, C int32
	var cH, cI, cJ, cK, cL, cM, j, cN, cO, cP int32
	var cQ, D, O, bm, aF, aG, aH, cR, bn, P, af, aI, ag, cS, cT, cU int64
	var cV, cW, cX, cY, E int64
	_, _ = cs, cu
	k = 0
	bo = m.G1
	if bo == 2 {
		goto f
	}
	l = l0
	c = l1
	ah = k
	aJ = k
	ai = k
	aK = k
	aL = k
	D = 0
	aM = k
g:
	bB = m.G1
	if bB == 2 {
		goto h
	}
	n = k
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	f = aK
	aj = aL
	g = aM
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	ak = aJ
	o = aj
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	F = ah
	G = ak
	H = ai
o:
	bO = m.G1
	if G != 0 {
		goto p
	}
	aU = 1
q:
	if aU != 0 {
		goto r
	}
	S = G
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	O = D
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	T = f
w:
	bX = m.G1
	if T != 0 {
		goto x
	}
	aY = 1
y:
	if aY == 0 {
		t = l
		a3 = F
		a4 = S
		u = H
		d = T
		aH = O
		goto z
	}
	aZ = S
	a0 = T
	bm = O
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	U = F
	al = aZ
	am = H
	V = a0
	aF = bm
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	a2 = l
E:
	an = a2
	ao = U
	ap = al
	aq = am
	ar = V
	aG = aF
c:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	t = an
	a3 = ao
	a4 = ap
	u = aq
	d = ar
	aH = aG
z:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	as = a3
	X = a4
	h = o
	P = aH
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	i = as
	I = X
J:
	b9 = m.G1
	if I != 0 {
		goto K
	}
	a8 = 1
L:
	if a8 != 0 {
		goto M
	}
	at = I
N:
	ce = m.G1
	if ce != 0 {
		goto O
	}
	af = base.I64_extend_i32_u(i)
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
	Z = u
R:
	ci = m.G1
	if Z != 0 {
		goto S
	}
	ba = 1
T:
	if ba == 0 {
		az = c
		aA = i
		aB = Z
		goto U
	}
	au = at
	av = Z
	aI = af
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	bc = c
X:
	J = bc
	K = i
	aa = au
	L = av
	ag = aI
d:
	ck = m.G1
	if ck == 0 {
		goto Y
	}
	ab = t
Z:
	cm = m.G1
	if cm == 0 {
		goto aa
	}
	ac = ab
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 4) != 0 {
		goto ac
	}
	aw = K
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	bf = ac
af:
	bg = bf
	ax = aw
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	ay = bg
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 5) != 0 {
		goto aj
	}
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	az = J
	aA = ax
	aB = L
U:
	cB = m.G1
	if cB == 0 {
		goto am
	}
an:
	N = d
b:
	cG = m.G1
	if cG == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 40
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = bt
	c = bA
	ah = bu
	aJ = bv
	ai = bw
	aK = bx
	aL = by
	D = cQ
	aM = bz
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = C
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 40
	m.StepsLeft = b
	return 0
h:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	n = bH
	goto i
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = 0
	f = aO
	aj = base.B2i32(aN == aO)
	g = aN
	goto k
l:
	if aj != 0 {
		N = f
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = base.B2i32(aP <= 0)
	o = aP
	goto m
n:
	if ak == 0 {
		goto ap
	}
	aS = ah
	aT = ai
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if bM != 0 {
		N = f
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, _consts[42]))
	F = aS
	G = bN
	H = aT
	goto o
ap:
	s = c + 40
	Q = o
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if p <= 0 {
		goto e
	}
	if p == g {
		U = s
		al = Q
		am = p
		V = f
		aF = D
		goto C
	}
	if p != g-1 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if p == bL {
		an = l
		ao = s
		ap = Q
		aq = p
		ar = f
		aG = D
		goto c
	}
e:
	aQ = s + 12
	aR = Q - 1
	if aR != 0 {
		s = aQ
		Q = aR
		goto ar
	}
	aS = aQ
	aT = p
	goto aq
p:
	aU = bO
	goto q
r:
	bP = m.G1
	aV = 0
	if base.B2i32(bP == aV)|base.B2i32(n == aV) != 0 {
		goto as
	}
	R = G
at:
	bS = m.G1
	if R != 0 {
		goto au
	}
	aW = 1
av:
	if aW == 0 {
		aZ = R
		a0 = f
		bm = D
		goto A
	}
	S = R
	goto s
as:
	m.StepsLeft = b - 1
	bQ = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		v = l
		w = c
		x = F
		y = G
		z = H
		A = f
		B = o
		E = D
		C = 0
		goto a
	}
	R = bQ
	goto at
au:
	aW = bS
	goto av
t:
	O = base.I64_extend_i32_s(o)*12 + 56
	goto u
v:
	m.StepsLeft = b - 1
	bV = Fn2302(m, O)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bW = m.G1
	if bW == aX {
		v = l
		w = c
		x = F
		y = S
		z = H
		A = f
		B = o
		E = O
		C = aX
		goto a
	}
	T = bV
	goto w
x:
	aY = bX
	goto y
B:
	if o < -4 {
		N = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 7
	m.StepsLeft = b
	return 0
D:
	b0 = base.B2i32(g != 1)
	if g != 1 {
		an = b0
		ao = U
		ap = al
		aq = am
		ar = V
		aG = aF
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	b2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		N = V
		goto b
	}
	a2 = b2
	goto E
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
	m.StepsLeft = b
	return c
G:
	a5 = base.I32_wrap_i64(aH)
	if a5 != 0 {
		goto aw
	}
ax:
	cR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cR
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	a7 = 63
	if a7 <= a6 {
		goto ay
	}
	W = a6
az:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W + 1
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	as = W
	X = b6
	h = d + W*12 + 32
	P = bn
	goto H
aw:
	base.MemoryFill(m, d, int32(0), a5)
	goto ax
ay:
	W = a7
	goto az
I:
	if X != 0 {
		J = c
		K = as
		aa = X
		L = u
		ag = P
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[42]))
	i = g * 56
	I = b8
	goto J
K:
	a8 = b9
	goto L
M:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto aA
	}
	Y = I
aB:
	cd = m.G1
	if Y != 0 {
		goto aC
	}
	a9 = 1
aD:
	if a9 == 0 {
		au = Y
		av = u
		aI = P
		goto V
	}
	at = Y
	goto N
aA:
	m.StepsLeft = b - 1
	cb = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = t
		w = c
		x = i
		y = I
		z = u
		A = d
		B = h
		E = P
		C = 2
		goto a
	}
	Y = cb
	goto aB
aC:
	a9 = cd
	goto aD
O:
	af = P
	goto P
Q:
	m.StepsLeft = b - 1
	cg = Fn2302(m, af)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		v = t
		w = c
		x = i
		y = at
		z = u
		A = d
		B = h
		E = af
		C = 3
		goto a
	}
	Z = cg
	goto R
S:
	ba = ci
	goto T
W:
	bb = base.B2i32(i == 0)
	if i == 0 {
		J = bb
		K = i
		aa = au
		L = av
		ag = aI
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = 7
	bc = bb
	goto X
Y:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bd
	cl = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = base.B2i32(cl == bd)
	goto Z
aa:
	if ab != 0 {
		bg = ab
		ax = K
		goto ag
	}
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = cn
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		v = ac
		w = J
		x = K
		y = aa
		z = L
		A = d
		B = h
		E = ag
		C = 4
		goto a
	}
	aw = cp
	goto ad
ae:
	cs = 28492568
	ct = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ct - aw
	cu = 28492604
	cv = *(*int32)(unsafe.Add(a, _consts[32]))
	be = cv - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = be
	bf = be
	goto af
ah:
	cx = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = cx
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		v = ay
		w = J
		x = ax
		y = aa
		z = L
		A = d
		B = h
		E = ag
		C = 5
		goto a
	}
	goto ak
al:
	m.StepsLeft = b
	return 0
am:
	if aA != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	bh = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if 0 < bh {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	goto an
aE:
	base.MemoryFill(m, aB, int32(0), aA)
	goto aF
aG:
	aC = bh
	ad = k
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = aC - 1
	aD = az + 32 + bi*12
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if 0 < cC {
		goto aJ
	}
	bl = ad
aK:
	if 2 <= uint32(aC) {
		aC = bi
		ad = bl
		goto aI
	}
	goto aH
aJ:
	bj = 0
	bk = bj
	ae = bj
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = ae + (cD + ad*56)
	cE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	r = cE + ae
	cS = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cY
	aE = bk + 1
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE < cF {
		bk = aE
		ae = ae + 56
		goto aL
	}
	bl = aE + ad
	goto aK
ao:
	m.StepsLeft = b
	return N
}
func Fn3790(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bB, bC, bD, bE, bF, i, bG, bH, bI, bJ, bK, bL, bM, bN, c int32
	var aF, x, aj, aG, F, aH, y, bO, bP, bQ, bR, bS, bT, bU, g, bV int32
	var bW, aI, aJ, G, d, e, bX, ak, aK, H, I, bY, aL, J, al, bZ int32
	var aM, aN, z, aO, v, A, aP, b0, aQ, K, t, b1, b2, L, b3, b4 int32
	var N, b5, aR, b6, b7, am, b8, b9, ca, cb, cc, aS, aT, aU, an, cd int32
	var ce, O, cf, aV, cg, ch, ci, aW, aX, B, cj, aY, P, aZ, a0, a1 int32
	var a2, a3, Q, R, S, T, ck, cl, U, cm, cn, V, co, cp, cq, ao int32
	var cr, cs, ct, cu, cv, a4, a5, a6, ap, cw, cx, W, cy, cz, a7, a8 int32
	var a9, ba, bb, cA, bc, X, aq, Y, Z, cB, bd, aa, f, cC, be, ar int32
	var ab, cD, bf, as, bg, bh, w, at, cE, cF, bi, ac, au, cG, bj, bk int32
	var bl, u, ad, cH, cI, cJ, j, ae, cK, cL, af, cM, cN, cO, av, cP int32
	var cQ, cR, cS, cT, bm, bn, bo, ag, cU, cV, C, cW, cX, cY, bp, cZ int32
	var c0, bq, D, aw, br, ax, c1, ah, bs, bt, bu, ay, bv, bw, bx, by int32
	var c2, az, c3, ai, bz, aA, aB, aC, aD, aE, c4, bA, c5, c6, c7, c8 int32
	var c9, da, db, dc, k, l, n, o, p, q, r, dd, de, df, dg, dh int32
	var di, s, dj, dk, dl int32
	var E int64
	_, _, _, _, _, _ = b9, cb, cs, cu, cQ, cS
	h = 0
	bB = m.G1
	if bB == 2 {
		goto b
	}
	c = l0
	aF = h
	x = h
	aj = h
	aG = h
	F = h
	aH = h
	y = h
c:
	bO = m.G1
	if bO == 2 {
		goto d
	}
	g = h
e:
	bV = m.G1
	if bV == 0 {
		goto f
	}
	G = aF
	d = aG
	e = aH
g:
	bX = m.G1
	if bX == 0 {
		goto h
	}
	H = G
	I = aj
i:
	bY = m.G1
	if bY == 0 {
		goto j
	}
	J = H
	al = F
k:
	bZ = m.G1
	if bZ == 0 {
		goto l
	}
	aM = J
	aN = I
m:
	z = aM
	aO = x
	v = aN
	A = al
	aP = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	K = aO
	t = aP
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	L = K
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	N = L
t:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(g == aR) != 0 {
		goto u
	}
	am = A
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	aT = N
x:
	aU = aT
	an = am
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	O = aU
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aW = an
E:
	aX = O
	B = aW
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	a0 = z
	a1 = aX
	a2 = v
H:
	a3 = a0
	Q = a1
	R = a2
	S = B
	T = t
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	U = a3
K:
	cm = m.G1
	if cm == 0 {
		goto L
	}
	V = U
M:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	ao = R
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	a5 = V
Q:
	a6 = a5
	ap = ao
R:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	W = a6
T:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
V:
	a7 = W
	a8 = Q
	a9 = ap
	ba = S
	bb = T
W:
	cA = m.G1
	if cA == 0 {
		goto X
	}
Y:
	bc = a7
	X = a8
	aq = a9
	Y = ba
	Z = bb
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	aa = bc
	f = d
ab:
	cC = m.G1
	if cC == 0 {
		goto ac
	}
	ar = aa
	ab = aq
ad:
	cD = m.G1
	if cD == 0 {
		goto ae
	}
	bf = Y
af:
	as = ar
	bg = X
	bh = ab
	w = bf
	at = Z
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	ac = bg
	au = bh
ai:
	cG = m.G1
	if ac != 0 {
		goto aj
	}
	bj = 1
ak:
	if bj != 0 {
		goto al
	}
	D = as
	aw = ac
	br = au
	ax = at
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	bt = br
	bu = w
ao:
	ay = D
	bv = aw
	bw = bt
	bx = bu
	by = ax
ap:
	c2 = m.G1
	if c2 == 0 {
		goto aq
	}
	bz = bw
ar:
	aA = ay
	aB = bv
	aC = bz
	aD = bx
	aE = by
as:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
au:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 6) != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 7) != 0 {
		goto ax
	}
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 32
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bG
	aF = bN
	x = bH
	aj = bM
	aG = bI
	F = bJ
	aH = bK
	y = bL
	goto c
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = r
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 32
	m.StepsLeft = b
	return 0
d:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto e
f:
	bW = m.G0
	aI = bW - 48
	m.G0 = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	G = base.B2i32(aJ == 0)
	d = aJ
	e = aI
	goto g
h:
	if G != 0 {
		bc = G
		X = x
		aq = aj
		Y = F
		Z = y
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak - aK
	H = base.B2i32(aK < ak)
	I = ak
	goto i
j:
	if H != 0 {
		a7 = H
		a8 = x
		a9 = I
		ba = F
		bb = y
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = base.B2i32(aL <= 0)
	al = aL
	goto k
l:
	if J != 0 {
		a3 = J
		Q = x
		R = I
		S = al
		T = y
		goto I
	}
	aM = 0
	aN = d + 40
	goto m
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	K = base.B2i32(aQ == 0)
	t = aQ
	goto p
q:
	if K != 0 {
		aX = K
		B = A
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	L = base.B2i32(b2 == 0)
	goto r
s:
	if L != 0 {
		aU = L
		an = A
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	N = b4
	goto t
u:
	m.StepsLeft = b - 1
	b6 = m.T0[N].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = z
		l = N
		n = v
		o = d
		p = A
		q = t
		r = 0
		goto a
	}
	am = b6
	goto v
w:
	b9 = 28492568
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ca - am
	cb = 28492604
	cc = *(*int32)(unsafe.Add(a, _consts[32]))
	aS = cc - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aS
	aT = aS
	goto x
z:
	ce = *(*int32)(unsafe.Add(a, _consts[33]))
	O = ce
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cg = m.G1
	if cg == aV {
		k = z
		l = O
		n = v
		o = d
		p = an
		q = t
		r = aV
		goto a
	}
	goto C
D:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = ci
	goto E
G:
	aY = v + 12
	P = z + 1
	aZ = base.B2i32(P < B)
	if P < B {
		z = P
		aO = aZ
		v = aY
		A = B
		aP = t
		goto n
	}
	a0 = P
	a1 = aZ
	a2 = aY
	goto H
J:
	cl = *(*int32)(unsafe.Add(a, _consts[29]))
	U = base.B2i32(cl == 0)
	goto K
L:
	if U != 0 {
		a6 = U
		ap = R
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	V = cn
	goto M
N:
	m.StepsLeft = b - 1
	cp = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = V
		l = Q
		n = R
		o = d
		p = S
		q = T
		r = 2
		goto a
	}
	ao = cp
	goto O
P:
	cs = 28492568
	ct = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ct - ao
	cu = 28492604
	cv = *(*int32)(unsafe.Add(a, _consts[32]))
	a4 = cv - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a4
	a5 = a4
	goto Q
S:
	cx = *(*int32)(unsafe.Add(a, _consts[33]))
	W = cx
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		k = W
		l = Q
		n = ap
		o = d
		p = S
		q = T
		r = 3
		goto a
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto Y
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = base.B2i32(bd == 0)
	f = bd
	goto ab
ac:
	if aa != 0 {
		aA = aa
		aB = X
		aC = aq
		aD = Y
		aE = Z
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = be
	ab = base.B2i32(be <= 0)
	goto ad
ae:
	if ab != 0 {
		ay = ar
		bv = X
		bw = ab
		bx = Y
		by = Z
		goto ap
	}
	bf = 0
	goto af
ah:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(cF+w<<2)))
	ac = base.B2i32(bi == 0)
	au = bi
	goto ai
aj:
	bj = cG
	goto ak
al:
	bk = as
	bl = ac
	u = au
	ad = at
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	j = bk
	ae = bl
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	af = ae
aE:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 4) != 0 {
		goto aF
	}
	av = ad
aG:
	cP = m.G1
	if cP == 0 {
		goto aH
	}
	bn = af
aI:
	bo = bn
	ag = av
aJ:
	cU = m.G1
	if cU == 0 {
		goto aK
	}
	C = bo
aL:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 5) != 0 {
		goto aM
	}
aN:
	cY = m.G1
	if cY == 0 {
		goto aO
	}
	bp = u
aP:
	cZ = m.G1
	if cZ != 0 {
		goto aQ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = c0
aR:
	D = bq
	aw = C
	br = bp
	ax = ag
	goto am
aB:
	cI = *(*int32)(unsafe.Add(a, _consts[29]))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	j = cJ
	ae = base.B2i32(cI == 0)
	goto aC
aD:
	if ae != 0 {
		bo = ae
		ag = ad
		goto aJ
	}
	cL = *(*int32)(unsafe.Add(a, _consts[30]))
	af = cL
	goto aE
aF:
	m.StepsLeft = b - 1
	cN = m.T0[af].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = j
		l = af
		n = u
		o = f
		p = w
		q = ad
		r = 4
		goto a
	}
	av = cN
	goto aG
aH:
	cQ = 28492568
	cR = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cR - av
	cS = 28492604
	cT = *(*int32)(unsafe.Add(a, _consts[32]))
	bm = cT - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bm
	bn = bm
	goto aI
aK:
	cV = *(*int32)(unsafe.Add(a, _consts[33]))
	C = cV
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = j
		l = C
		n = u
		o = f
		p = w
		q = ag
		r = 5
		goto a
	}
	goto aN
aO:
	if j != 0 {
		bk = j
		bl = C
		u = j
		ad = ag
		goto aA
	}
	bp = j
	goto aP
aQ:
	bq = j
	goto aR
an:
	ah = w + 1
	bs = base.B2i32(ah < D)
	if ah < D {
		as = D
		bg = aw
		bh = bs
		w = ah
		at = ax
		goto ag
	}
	bt = bs
	bu = ah
	goto ao
aq:
	az = ay << 2
	if az != 0 {
		goto aS
	}
aT:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	bz = az
	goto ar
aS:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	base.MemoryFill(m, c3, int32(0), az)
	goto aT
at:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bA
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+40))
	if c6 != 0 {
		goto aU
	}
aV:
	goto au
aU:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
	goto aV
av:
	m.StepsLeft = b - 1
	Fn3794(m, c, 1, 25404899, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = aA
		l = aB
		n = aC
		o = f
		p = aD
		q = aE
		r = 6
		goto a
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3751(m, c, e)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = aA
		l = aB
		n = aC
		o = f
		p = aD
		q = aE
		r = 7
		goto a
	}
	goto ay
az:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.G0 = e + 48
	m.StepsLeft = b
	return dc
}
func Fn4151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bT, bU, bV, bW, bX, d, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, Z, aE, g, aF, bk, aG, aH, aI int32
	var aJ, bl, bm, aK, aL, aM, bn, aN, aO, cf, cg, ch, ci, cj, ck, cl int32
	var o, cm, cn, aP, aQ, co, bo, cp, aR, h, af, aS, cq, bp, cr, cs int32
	var c, ct, aT, cu, k, l, p, n, bq, br, aa, aU, N, O, P, Q int32
	var R, cv, bs, ag, t, cw, ah, S, cx, aV, cy, cz, aW, cA, ai, cB int32
	var ab, cC, bt, bu, cD, aX, aY, bv, cE, bw, aZ, u, i, aj, ak, ac int32
	var al, q, r, s, cF, bx, cG, by, bz, bA, cH, bB, bC, v, a0, T int32
	var U, cI, cJ, cK, am, cL, cM, cN, a1, an, bD, bE, bF, bG, bH, bI int32
	var V, W, X, Y, cO, cP, cQ, ad, cR, cS, cT, a2, ao, a3, a4, a5 int32
	var a6, a7, a8, a9, cU, cV, cW, bJ, bK, bL, bM, bN, ba, bb, bc, bd int32
	var j, cX, bO, cY, cZ, w, ae, be, c0, ap, c1, c2, bf, bP, bQ, c3 int32
	var aq, ar, as, at, bg, bh, bi, bj, au, c4, c5, c6, bR, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, c7, bS, c8, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, c9, da, db, dc, dd, de, e, df int32
	var dg, dh int32
	f = 0
	bT = m.G1
	if bT == 2 {
		goto f
	}
	Z = l0
	aE = l1
	g = l2
	aF = f
	bk = f
	aG = f
	aH = f
	aI = f
	aJ = f
	bl = f
	bm = f
	aK = f
	aL = f
	aM = f
	bn = f
	aN = f
	aO = f
g:
	cf = m.G1
	if cf == 2 {
		goto h
	}
	o = f
i:
	cm = m.G1
	if cm == 0 {
		goto j
	}
	aR = bk
	h = bl
	af = bm
	aS = bn
k:
	cq = m.G1
	bp = 0
	if base.B2i32(cq == bp)|base.B2i32(o == bp) != 0 {
		goto l
	}
	c = aJ
m:
	ct = m.G1
	if ct != 0 {
		goto n
	}
	aT = base.B2i32(Z <= 0)
o:
	cu = m.G1
	if cu == 0 {
		goto p
	}
	k = aT
	l = aL
q:
	p = Z
	n = aE
	bq = aF
	br = aR
	aa = aG
	aU = aH
	N = aI
	O = aK
	P = aM
	Q = aN
	R = aO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto s
	}
	ag = bq
	t = br
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	ah = ag
	S = aU
v:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	aW = ah
x:
	cA = m.G1
	if cA != 0 {
		goto y
	}
	ai = base.B2i32(aW == 0)
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	u = ai
	i = t
	aj = aa
	ak = S
	ac = N
	al = O
	q = P
	r = Q
	s = R
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	v = aj
	a0 = ak
	T = ac
	U = al
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
	am = a0
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bG = v
	bH = am
	bI = T
J:
	V = bG
	W = bH
	X = bI
	Y = U
d:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	ad = u
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	cT = m.G1
	if cT == 0 {
		av = ad
		aw = i
		ax = V
		ay = W
		az = X
		aA = Y
		aB = q
		aC = r
		aD = s
		goto b
	}
	a2 = ad
	ao = i
	a3 = V
	a4 = W
	a5 = X
	a6 = Y
	a7 = q
	a8 = r
	a9 = s
O:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 5) != 0 {
		goto P
	}
	bJ = ao
Q:
	bK = a2
	bL = a3
	bM = a4
	bN = a5
	ba = a6
	bb = a7
	bc = a8
	bd = a9
	j = bJ
R:
	cX = m.G1
	if cX == 0 {
		goto S
	}
	bg = bK
	bh = j
	bi = bL
	bj = bM
	au = bN
T:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(o == 6) != 0 {
		goto U
	}
	bR = bg
V:
	av = bR
	aw = bh
	ax = bi
	ay = bj
	az = au
	aA = ba
	aB = bb
	aC = bc
	aD = bd
b:
	c7 = m.G1
	if c7 == 0 {
		goto W
	}
e:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 68
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = bY
	aE = ce
	g = bZ
	aF = b0
	bk = b1
	aG = b2
	aH = b3
	aI = b4
	aJ = b6
	bl = b5
	bm = b7
	aK = b8
	aL = b9
	aM = ca
	bn = cb
	aN = cc
	aO = cd
	goto g
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = L
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = K
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 68
	m.StepsLeft = b
	return 0
h:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	o = cl
	goto i
j:
	cn = m.G0
	aP = cn - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ&8192 != 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bo = co
Z:
	cp = *(*int32)(unsafe.Add(a, _consts[43]))
	aR = aQ
	h = aP
	af = cp
	aS = bo
	goto k
Y:
	bo = int32(uint32(aQ)>>15) & 127
	goto Z
l:
	m.StepsLeft = b - 1
	cr = Fn4026(m, af, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		x = Z
		y = aE
		z = aF
		A = aR
		B = aG
		C = aH
		D = aI
		E = aJ
		F = af
		G = aK
		H = aL
		I = aM
		J = aN
		K = aO
		L = 0
		goto a
	}
	c = cr
	goto m
n:
	aT = af
	goto o
p:
	if aT != 0 {
		goto e
	}
	k = g + 12
	l = g + 20
	goto q
s:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(bs&1 == 0)
	t = bs
	goto t
u:
	if ag == 0 {
		bK = ag
		bL = aa
		bM = aU
		bN = N
		ba = O
		bb = P
		bc = Q
		bd = R
		j = t >> 1
		goto R
	}
	ah = h + 12
	S = h + 8
	goto v
w:
	aV = 1
	m.StepsLeft = b - 1
	cy = Fn8637(m, t, ah, S, aS, aV)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aV {
		x = p
		y = n
		z = ah
		A = t
		B = aa
		C = S
		D = N
		E = c
		F = k
		G = O
		H = l
		I = P
		J = Q
		K = R
		L = aV
		goto a
	}
	aW = cy
	goto x
y:
	ai = aW
	goto z
A:
	if ai != 0 {
		a2 = ai
		ao = t
		a3 = aa
		a4 = S
		a5 = N
		a6 = O
		a7 = P
		a8 = Q
		a9 = R
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = base.B2i32(ab <= 0)
	if ab <= 0 {
		av = cC
		aw = t
		ax = ab
		ay = S
		az = N
		aA = O
		aB = P
		aC = Q
		aD = R
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = bt & 8192
	if bu != 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aX = cD
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = aY & 8192
	if bv != 0 {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bw = cE
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = aZ + ab
	i = aX
	aj = ab
	ak = base.B2i32(aX <= aZ)
	ac = aZ
	al = bu
	q = aY
	r = bv
	s = bw
	goto B
aa:
	aX = int32(uint32(bt)>>15) & 127
	goto ab
ac:
	bw = int32(uint32(aY)>>15) & 127
	goto ad
C:
	if ak != 0 {
		V = aj
		W = ak
		X = ac
		Y = al
		goto d
	}
	if i < u {
		goto ae
	}
	bx = aj
af:
	if al != 0 {
		goto ag
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	by = cG
ah:
	if r != 0 {
		goto ai
	}
	bA = c + 12
	cH = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = bA
	bC = cH
aj:
	v = bx
	a0 = bB
	T = bC
	U = by + ac<<2
	goto D
ae:
	bx = i - ac
	goto af
ag:
	by = k
	goto ah
ai:
	bz = int32(uint32(q) >> 15)
	bB = bz
	bC = bz & 127
	goto aj
E:
	m.StepsLeft = b - 1
	cJ = Fn4047(m, c, v)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = p
		y = n
		z = u
		A = i
		B = v
		C = a0
		D = T
		E = c
		F = k
		G = U
		H = l
		I = q
		J = r
		K = s
		L = 2
		goto a
	}
	am = cJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn4030(m, c, T, v, U, am)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = p
		y = n
		z = u
		A = i
		B = v
		C = am
		D = T
		E = c
		F = k
		G = U
		H = l
		I = q
		J = r
		K = s
		L = 3
		goto a
	}
	goto H
I:
	a1 = v + T
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&8192 == 0 {
		bF = c + 12
		*(*int32)(unsafe.Add(a, uint32(bF))) = a1
		bG = a1
		bH = bF
		bI = an
		goto J
	}
	bD = a1 << 15
	bE = bD | an&-4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	V = bD
	W = bE
	X = an
	Y = U
	goto d
K:
	cP = base.B2i32(u <= i)
	if u <= i {
		av = cP
		aw = i
		ax = V
		ay = W
		az = X
		aA = Y
		aB = q
		aC = r
		aD = s
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = s + cQ - 1
	goto L
M:
	m.StepsLeft = b - 1
	Fn4043(m, c, ad, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		x = p
		y = n
		z = ad
		A = i
		B = V
		C = W
		D = X
		E = c
		F = k
		G = Y
		H = l
		I = q
		J = r
		K = s
		L = 4
		goto a
	}
	goto N
P:
	m.StepsLeft = b - 1
	cV = Fn7484(m, ao)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		x = p
		y = n
		z = a2
		A = ao
		B = a3
		C = a4
		D = a5
		E = c
		F = k
		G = a6
		H = l
		I = a7
		J = a8
		K = a9
		L = 5
		goto a
	}
	bJ = cV
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if bO&8192 != 0 {
		goto ak
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	w = cY
	ae = cZ
al:
	be = 2
	c0 = base.B2i32(w == 0)
	if w == 0 {
		aq = ae
		ar = j
		as = c0
		at = be
		goto c
	}
	if j < 0 {
		goto am
	}
	c2 = base.B2i32(w <= j)
	if w <= j {
		aq = ae
		ar = j
		as = c2
		at = be
		goto c
	}
	bf = j
an:
	bP = bf << 2
	bQ = bP + ae
	c3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aq = bQ
	ar = bf
	as = bP
	at = c3
c:
	bg = aq
	bh = ar
	bi = w
	bj = as
	au = at
	goto T
ak:
	w = int32(uint32(bO)>>15) & 127
	ae = k
	goto al
am:
	ap = j + w
	c1 = base.B2i32(0 <= ap)
	if 0 <= ap {
		bf = ap
		goto an
	}
	aq = ae
	ar = ap
	as = c1
	at = be
	goto c
U:
	m.StepsLeft = b - 1
	c5 = Fn4046(m, c, au)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		x = p
		y = n
		z = bg
		A = bh
		B = bi
		C = bj
		D = au
		E = c
		F = k
		G = ba
		H = l
		I = bb
		J = bc
		K = bd
		L = 6
		goto a
	}
	bR = c5
	goto V
W:
	bS = p - 1
	if bS != 0 {
		p = bS
		n = n + 4
		bq = av
		br = aw
		aa = ax
		aU = ay
		N = az
		O = aA
		P = aB
		Q = aC
		R = aD
		goto r
	}
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 4
	m.G0 = h + 16
	m.StepsLeft = b
	return c
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cA, cB, cC, cD, cE, u, cF, cG, cH, cI, cJ, cK, cL, cM, v int32
	var t, aL, bb, r, f, bc, d, cN, cO, cP, cQ, cR, cS, cT, g, cU int32
	var bd, be, aM, af, cV, bf, bg, cW, cX, cY, cZ, c0, c1, c2, w, c3 int32
	var c4, c5, c6, c7, c8, c9, bh, da, bi, db, dc, dd, bj, de, df, bk int32
	var bl, dg, dh, di, dj, dk, dl, bm, dm, dn, do, dp, dq, bn, dr, L int32
	var ds, dt, Z, bo, du, dv, bp, dw, aN, dx, N, dy, s, dz, dA, dB int32
	var dC, bq, ag, dD, dE, aa, E, dF, br, dG, ah, dH, dI, dJ, dK, dL int32
	var O, dM, dN, dO, dP, dQ, dR, P, ai, aj, bs, bt, bu, dS, dT, dU int32
	var dV, dW, dX, dY, aO, dZ, d0, ak, bv, bw, d1, d2, d3, al, ab, aP int32
	var d4, bx, by, d5, d6, x, d7, d8, bz, Q, aQ, am, aR, d9, bA, bB int32
	var bC, bD, ea, bE, bF, bG, bH, bI, eb, bJ, ec, ed, bK, bL, bM, bN int32
	var bO, ee, ef, eg, eh, ei, ej, R, ek, el, em, bP, en, aS, eo, aT int32
	var ep, bQ, an, eq, aU, er, es, et, eu, ev, S, ew, ex, ey, ez, eA int32
	var eB, aV, ao, ap, aq, bR, bS, eC, eD, eE, eF, eG, eH, eI, aW, eJ int32
	var eK, aX, bT, eL, eM, eN, ar, as, aY, eO, bU, bV, eP, eQ, y, eR int32
	var eS, bW, at, au, aZ, eT, bX, bY, bZ, eU, b0, b1, b2, b3, eV, b4 int32
	var eW, eX, b5, b6, b7, b8, eY, eZ, e0, e1, e2, e3, T, e4, e5, e6 int32
	var b9, e7, U, e8, ca, cb, ac, ad, e9, fa, fb, av, fc, h, z, a0 int32
	var a1, fd, a2, cc, fe, ae, ff, a3, aw, V, e, fg, fh, fi, c, fj int32
	var cd, ce, ax, cf, fk, ay, cg, ch, ci, cj, az, W, aA, fl, fm, fn int32
	var ck, aB, X, fo, aC, aD, cl, Y, fp, fq, fr, cm, aE, fs, ft, fu int32
	var aF, cn, co, cp, cq, A, aG, aH, fv, fw, fx, fy, cr, aI, aJ, fz int32
	var fA, F, G, B, H, I, J, K, fB, cs, a4, a5, a6, a7, a8, a9 int32
	var fC, fD, aK, fE, fF, fG, ct, cu, cv, cw, cx, cy, cz, fH, fI, ba int32
	var fJ, fK, fL, i, j, k, l, n, o, p, q, fM, fN, fO, fP, fQ int32
	var fR, C, fS, fT, fU int32
	D = 0
	cA = m.G1
	if cA == 2 {
		goto k
	}
	v = l0
	t = l1
	aL = D
	bb = D
	r = D
	f = D
	bc = D
	d = D
l:
	cN = m.G1
	if cN == 2 {
		goto m
	}
	g = D
n:
	cU = m.G1
	if cU == 0 {
		goto o
	}
	aM = bb
	af = bc
p:
	cV = m.G1
	bf = 0
	if base.B2i32(cV == bf)|base.B2i32(g == bf) != 0 {
		goto q
	}
	L = aL
r:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto s
	}
	Z = base.B2i32(L == 2)
t:
	if Z != 0 {
		goto u
	}
	bo = 1
v:
	if bo != 0 {
		goto w
	}
	N = L
x:
	dy = m.G1
	if dy != 0 {
		goto y
	}
	s = base.B2i32(t&1 == 0)
z:
	dz = m.G1
	if s|dz != 0 {
		goto A
	}
	ag = t >> 1
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	aa = v
	E = ag
D:
	dF = m.G1
	if aa != 0 {
		goto E
	}
	br = 1
F:
	if br != 0 {
		goto G
	}
	aT = N
H:
	ep = m.G1
	if ep == 0 {
		goto I
	}
	an = aa
J:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	U = aT
L:
	e8 = m.G1
	if e8 == 0 {
		goto M
	}
	ac = an
	ad = E
N:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	av = r
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	h = ac
	z = ad
	a0 = U
	a1 = av
R:
	fd = m.G1
	if fd == 0 {
		goto S
	}
	a3 = a0
	aw = s
	V = a1
	e = f
T:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	c = a3
V:
	fj = m.G1
	if fj == 0 {
		goto W
	}
	az = h
	W = z
	aA = aw
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	fn = m.G1
	if fn == 0 {
		goto aa
	}
	aB = az
	X = V
ab:
	fo = m.G1
	if fo == 0 {
		goto ac
	}
	aC = aA
	aD = d
ad:
	cl = aB
	Y = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = m.G1
	if fp == 0 {
		goto af
	}
	aE = cl
ag:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	fu = m.G1
	if fu == 0 {
		goto aj
	}
	co = aE
	cp = Y
ak:
	cq = co
	A = cp
	aG = aC
	aH = aD
al:
	fv = m.G1
	if fv == 0 {
		goto am
	}
	aI = cq
	aJ = X
an:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	F = aI
	G = A
	B = c
	H = aG
	I = aJ
	J = e
	K = aH
b:
	fB = m.G1
	if fB == 0 {
		goto aq
	}
	cs = F
	a4 = G
	a5 = B
	a6 = H
	a7 = I
	a8 = J
	a9 = K
ar:
	fC = m.G1
	if fC == 0 {
		goto as
	}
	aK = cs
at:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 10) != 0 {
		goto au
	}
av:
	fG = m.G1
	if fG == 0 {
		goto aw
	}
	ct = aK
	cu = a4
	cv = a5
	cw = a6
	cx = a7
	cy = a8
	cz = a9
ax:
	fH = m.G1
	if fH == 0 {
		goto ay
	}
	ba = ct
az:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(g == 11) != 0 {
		goto aA
	}
aB:
	fL = m.G1
	if fL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = cF
	t = cM
	aL = cG
	bb = cH
	r = cI
	f = cJ
	bc = cK
	d = cL
	goto l
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = q
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 32
	m.StepsLeft = b
	return 0
m:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	g = cT
	goto n
o:
	bd = m.G0
	be = bd - 16
	m.G0 = be
	aM = bd
	af = be
	goto p
q:
	bg = 0
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	w = t
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	bh = bg
aG:
	da = m.G1
	if da != 0 {
		goto aH
	}
	bi = base.B2i32(w == 0)
aI:
	db = m.G1
	if db == 0 {
		goto aJ
	}
aK:
	dd = m.G1
	bj = 0
	if base.B2i32(dd == bj)|base.B2i32(bh == bj) != 0 {
		goto aL
	}
	bk = w
aM:
	bl = bk
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dr = m.G1
	if dr == 1 {
		i = v
		j = t
		k = aL
		l = aM
		n = r
		o = f
		p = d
		q = 0
		goto a
	}
	L = bn
	goto r
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	w = c2
	goto aE
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bm
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = w
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bm
	bn = 0
	goto e
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bh = c9
	goto aG
aH:
	bi = bg
	goto aI
aJ:
	if bi != 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if dc&31 == 5 {
		bl = w
		goto aN
	}
f:
	goto aK
aL:
	m.StepsLeft = b - 1
	de = Fn7702(m, w, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aP
	}
	bk = de
	goto aM
aO:
	bn = bl
	goto e
s:
	Z = aM
	goto t
u:
	bo = ds
	goto v
w:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto aQ
	}
	aN = L
aR:
	dx = m.G1
	if dx == 0 {
		F = v
		G = t
		B = aN
		H = Z
		I = r
		J = f
		K = d
		goto b
	}
	N = aN
	goto x
aQ:
	m.StepsLeft = b - 1
	dv = Fn4076(m, v, L)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dw = m.G1
	if dw == bp {
		i = v
		j = t
		k = L
		l = Z
		n = r
		o = f
		p = d
		q = bp
		goto a
	}
	aN = dv
	goto aR
y:
	s = Z
	goto z
A:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto aS
	}
	bq = t
aT:
	ag = bq
	goto B
aS:
	m.StepsLeft = b - 1
	dB = Fn7484(m, t)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = v
		j = t
		k = N
		l = s
		n = r
		o = f
		p = d
		q = 2
		goto a
	}
	bq = dB
	goto aT
C:
	if ag != 0 {
		h = v
		z = ag
		a0 = N
		a1 = r
		goto R
	}
	dE = *(*int32)(unsafe.Add(a, _consts[43]))
	aa = 0
	E = dE
	goto D
E:
	br = dF
	goto F
G:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 3) != 0 {
		goto aU
	}
	aS = N
aV:
	eo = m.G1
	if eo == 0 {
		F = aa
		G = E
		B = aS
		H = s
		I = r
		J = f
		K = d
		goto b
	}
	aT = aS
	goto H
aU:
	ah = 0
	dH = m.G1
	if dH == 2 {
		goto aW
	}
	P = E
	ai = 8199
	aj = 24
	bs = ah
	bt = ah
	bu = ah
aX:
	dS = m.G1
	if dS == 2 {
		goto aY
	}
	aO = ah
aZ:
	dZ = m.G1
	if dZ == 0 {
		goto a0
	}
	al = bs
	ab = bt
	aP = bu
a1:
	d4 = m.G1
	bx = 0
	if base.B2i32(d4 == bx)|base.B2i32(aO == bx) != 0 {
		goto a2
	}
	x = aj
a3:
	d7 = m.G1
	d8 = m.G1
	if d8 != 0 {
		goto a4
	}
	bz = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if x&3 != 0 {
		aQ = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q&31 != 26 {
		aQ = Q
		goto c
	}
	if Q&127002 == 53274 {
		aQ = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q & -131078
	bB = Q
	bC = bz
	bD = ab
a5:
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bE = bB
	bF = bC
	bG = bD
	bH = base.B2i32(ea&64 == 0)
a6:
	if bH != 0 {
		goto a7
	}
	bI = 1
a8:
	if bI != 0 {
		goto a9
	}
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	en = m.G1
	if en == 1 {
		i = aa
		j = E
		k = N
		l = s
		n = r
		o = f
		p = d
		q = 3
		goto a
	}
	aS = bP
	goto aV
aW:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(O)))
	dN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = dM
	ai = dR
	aj = dN
	bs = dO
	bt = dP
	bu = dQ
	goto aX
h:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bO
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aP
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	bP = 0
	goto g
aY:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aO = dY
	goto aZ
a0:
	d0 = m.G0
	ak = d0 - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	bv = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bv
	bw = 12
	d1 = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+bw)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+328)))
	al = ak
	ab = d3
	aP = ak + bw
	goto a1
a2:
	by = 1
	m.StepsLeft = b - 1
	d5 = Fn5662(m, ab, P, ai, by, aj, aP)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == by {
		bK = P
		bL = ai
		bM = aj
		bN = ab
		bO = 0
		goto h
	}
	x = d5
	goto a3
a4:
	bE = P
	bF = ai
	bG = ab
	bH = P
	goto a6
c:
	am = int32(uint32(bz-12) >> 2)
	aR = 127
	d9 = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto bc
	}
	bA = aR
bd:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = bA<<19 | 1610612736
	bB = aQ
	bC = am
	bD = d9
	goto a5
bc:
	bA = am
	goto bd
a7:
	bI = d7
	goto a8
a9:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aO == 1) != 0 {
		goto be
	}
bf:
	goto ba
be:
	m.StepsLeft = b - 1
	Fn5663(m, x)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	ec = m.G1
	if ec == bJ {
		bK = bE
		bL = bF
		bM = x
		bN = bG
		bO = bJ
		goto h
	}
	goto bf
bb:
	m.G0 = al + 16
	bP = x
	goto g
I:
	bQ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bQ
	an = bQ
	goto J
K:
	aU = 0
	er = m.G1
	if er == 2 {
		goto bg
	}
	aV = an
	ao = E
	ap = 7
	aq = 24
	bR = aU
	bS = aU
bh:
	eC = m.G1
	if eC == 2 {
		goto bi
	}
	aW = aU
bj:
	eJ = m.G1
	if eJ == 0 {
		goto bk
	}
	ar = aV
	as = bR
	aY = bS
bl:
	eO = m.G1
	bU = 0
	if base.B2i32(eO == bU)|base.B2i32(aW == bU) != 0 {
		goto bm
	}
	y = ar
bn:
	eR = m.G1
	eS = m.G1
	if eS != 0 {
		goto bo
	}
	bW = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if y&3 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at&31 != 26 {
		goto d
	}
	if at&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at & -131078
	bY = at
	bZ = bW
bp:
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	b0 = bY
	b1 = bZ
	b2 = base.B2i32(eU&64 == 0)
bq:
	if b2 != 0 {
		goto br
	}
	b3 = 1
bs:
	if b3 != 0 {
		goto bt
	}
bu:
	eX = m.G1
	if eX == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e7 = m.G1
	if e7 == 1 {
		i = an
		j = E
		k = aT
		l = s
		n = r
		o = f
		p = d
		q = 4
		goto a
	}
	U = b9
	goto L
bg:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	ex = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(S)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aV = ew
	ao = eB
	ap = ex
	aq = ey
	bR = ez
	bS = eA
	goto bh
j:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b8
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aY
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	b9 = 0
	goto i
bi:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aW = eI
	goto bj
bk:
	eK = m.G0
	aX = eK - 16
	m.G0 = aX
	bT = 12
	eL = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+bT)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+328)))
	ar = eN
	as = aX
	aY = aX + bT
	goto bl
bm:
	bV = 1
	m.StepsLeft = b - 1
	eP = Fn5662(m, ar, ao, ap, bV, aq, aY)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == bV {
		b5 = ar
		b6 = ap
		b7 = aq
		b8 = 0
		goto j
	}
	y = eP
	goto bn
bo:
	b0 = ap
	b1 = aq
	b2 = ao
	goto bq
d:
	au = int32(uint32(bW-12) >> 2)
	aZ = 127
	eT = base.B2i32(uint32(au) < uint32(aZ))
	if uint32(au) < uint32(aZ) {
		goto bw
	}
	bX = aZ
bx:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = bX<<19 | 1610612736
	bY = eT
	bZ = au
	goto bp
bw:
	bX = au
	goto bx
br:
	b3 = eR
	goto bs
bt:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aW == 1) != 0 {
		goto by
	}
bz:
	goto bu
by:
	m.StepsLeft = b - 1
	Fn5663(m, y)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	eW = m.G1
	if eW == b4 {
		b5 = y
		b6 = b0
		b7 = b1
		b8 = b4
		goto j
	}
	goto bz
bv:
	m.G0 = as + 16
	b9 = y
	goto i
M:
	ca = U + 20
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = U + 12
	*(*int64)(unsafe.Add(a, uint32(cb))) = 0
	ac = cb
	ad = ca
	goto N
O:
	m.StepsLeft = b - 1
	fa = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = ac
		j = ad
		k = U
		l = s
		n = r
		o = f
		p = d
		q = 5
		goto a
	}
	av = fa
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = av
	F = ac
	G = ad
	B = U
	H = s
	I = av
	J = f
	K = d
	goto b
S:
	if z < 0 {
		cs = h
		a4 = z
		a5 = a0
		a6 = s
		a7 = a1
		a8 = f
		a9 = d
		goto ar
	}
	a2 = base.I32_div_u_s(int32(536870911), z)
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc&8192 != 0 {
		goto bA
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ae = fe
bB:
	if a2 < ae {
		ct = h
		cu = z
		cv = ae
		cw = s
		cx = a2
		cy = f
		cz = d
		goto ax
	}
	ff = *(*int32)(unsafe.Add(a, _consts[43]))
	a3 = ae
	aw = ff
	V = a2
	e = z * ae
	goto T
bA:
	ae = int32(uint32(cc)>>15) & 127
	goto bB
U:
	m.StepsLeft = b - 1
	fh = Fn4026(m, aw, e)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = h
		j = z
		k = a3
		l = aw
		n = V
		o = e
		p = d
		q = 6
		goto a
	}
	c = fh
	goto V
W:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
bD:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce&8192 == 0 {
		goto bE
	}
	ay = int32(uint32(ce)>>15) & 127
	cg = base.B2i32(ay == 0)
	if ay == 0 {
		F = h
		G = ay
		B = c
		H = cg
		I = V
		J = e
		K = d
		goto b
	}
	ch = ay
	ci = cg
	cj = h + 12
bF:
	az = cj
	W = ch
	aA = ci
	goto X
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = cd&-4161537 | e<<15
	goto bD
bE:
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cf = base.B2i32(ax <= 0)
	if ax <= 0 {
		F = h
		G = ax
		B = c
		H = cf
		I = V
		J = e
		K = d
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ch = ax
	ci = cf
	cj = fk
	goto bF
Y:
	m.StepsLeft = b - 1
	Fn4030(m, c, 0, W, az, c)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = az
		j = W
		k = c
		l = aA
		n = V
		o = e
		p = d
		q = 7
		goto a
	}
	goto Z
aa:
	ck = base.I32_div_s(e, int32(2))
	aB = base.B2i32(ck < W)
	X = ck
	goto ab
ac:
	if aB != 0 {
		cq = aB
		A = W
		aG = aA
		aH = d
		goto al
	}
	aC = c + 12
	aD = c + 20
	goto ad
af:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fq&32 != 0 {
		goto bG
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aD)))
	cm = fr
bH:
	aE = cm
	goto ag
bG:
	cm = aC
	goto bH
ah:
	m.StepsLeft = b - 1
	Fn4030(m, c, Y, Y, aE, c)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		i = aE
		j = Y
		k = c
		l = aC
		n = X
		o = e
		p = aD
		q = 8
		goto a
	}
	goto ai
aj:
	aF = Y << 1
	cn = base.B2i32(aF <= X)
	if aF <= X {
		cl = cn
		Y = aF
		goto ae
	}
	co = cn
	cp = aF
	goto ak
am:
	fw = base.B2i32(e <= A)
	if e <= A {
		F = fw
		G = A
		B = c
		H = aG
		I = X
		J = e
		K = aH
		goto b
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fx&32 != 0 {
		goto bI
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cr = fy
bJ:
	aI = e - A
	aJ = cr
	goto an
bI:
	cr = c + 12
	goto bJ
ao:
	m.StepsLeft = b - 1
	Fn4030(m, c, A, aI, aJ, c)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = aI
		j = A
		k = c
		l = aG
		n = aJ
		o = e
		p = aH
		q = 9
		goto a
	}
	goto ap
aq:
	m.G0 = af + 16
	m.StepsLeft = b
	return B
as:
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = fD
	goto at
au:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25179681, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		i = aK
		j = a4
		k = a5
		l = a6
		n = a7
		o = a8
		p = a9
		q = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = fI
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5099(m, ba, 25252795, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		i = ba
		j = cu
		k = cv
		l = cw
		n = cx
		o = cy
		p = cz
		q = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, fc, fd, fe, ff, fg, e, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, H, v, ar int32
	var d, as, n, at, w, au, cP, cQ, bg, cR, bh, Z, bi, aa, ab, ac int32
	var ad, ae, af, fD, fE, fF, fG, fH, fI, fJ, x, fK, fL, av, cS, aw int32
	var bj, ax, ag, bk, o, fM, ay, ah, az, bl, cT, aA, aB, aC, aD, aE int32
	var fN, cU, aF, aG, fO, cV, ai, fP, fQ, fR, fS, fT, y, fU, fV, fW int32
	var fX, fY, fZ, f0, bm, aj, bn, cW, cX, aH, aI, f1, f2, f3, f4, f5 int32
	var f6, f7, aJ, f8, f9, cY, aK, aL, ga, gb, aM, gc, cZ, c0, gd, ge int32
	var ak, gf, c1, aN, gg, c2, gh, c3, gi, z, gj, c4, gk, c5, bo, bp int32
	var gl, gm, gn, bq, gp, br, bs, bt, bu, bv, gq, gr, gs, gt, gu, gv int32
	var A, gw, gx, gy, c6, gz, c7, c8, c9, gA, da, j, p, aO, aP, aQ int32
	var aR, gB, aS, gC, db, dc, r, B, C, D, dd, l, de, df, bw, dg int32
	var bx, by, gD, dh, bz, di, dj, aT, c, k, bA, gE, dk, dl, dm, dn int32
	var do, al, h, E, I, am, gF, dp, gG, gH, bB, bC, F, aU, aV, aW int32
	var dq, bD, bE, bF, dr, bG, ds, bH, bI, bJ, dt, du, dv, dw, s, bK int32
	var dx, dy, bL, bM, gI, dz, dA, bN, dB, bO, dC, bP, aX, aY, gJ, bQ int32
	var gK, dD, gL, dE, gM, dF, dG, aZ, dH, a0, a1, an, ao, ap, gN, dI int32
	var dJ, a2, i, gO, gP, gQ, bR, q, bS, t, G, a3, a4, a5, dK, bT int32
	var bU, bV, dL, bW, dM, bX, bY, bZ, dN, dO, aq, dP, dQ, u, b0, dR int32
	var dS, b1, b2, gR, dT, dU, b3, dV, b4, dW, b5, a6, a7, gS, b6, gT int32
	var dX, gU, dY, gV, dZ, d0, a8, d1, d2, b7, b8, b9, ca, gW, a9, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, gX, ei int32
	var ej, ek, gY, cb, gZ, cc, el, g0, em, g1, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, g2, en, g3, g4, g5, g6, g7, eo int32
	var g8, g9, cr, ep, ha, hb, hc, hd, he, hf, hg, eq, hh, hi, ba, hj int32
	var cs, ct, hk, er, hl, hm, hn, ho, hp, hq, hr, hs, es, ht, hu, hv int32
	var hw, hx, cu, bb, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var hy, hz, hA, hB, hC, hD, hE, et, hF, hG, cH, bc, hH, hI, hJ, hK int32
	var hL, hM, hN, eu, hO, hP, ev, hQ, ew, hR, hS, hT, hU, hV, hW, hX int32
	var hY, ex, hZ, h0, h1, h2, h3, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, h4, eM, h5, h6, h7, h8, h9, eN, ia, ib, cI int32
	var eO, ic, id, ie, ig, ih, ii, ij, eP, ik, il, bd, im, cJ, cK, in int32
	var eQ, io, ip, iq, ir, is, it, iu, iv, eR, iw, ix, iy, iz, iA, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, iB, iC int32
	var iD, iE, iF, iG, f, iH, iI, iJ int32
	var cL, eS, iK, iL, eT, iM, iN, eU, eV, cM, eW, iO, iP, eX, be, eY int64
	var iQ, eZ, e0, e1, cN, e2, iR, iS, e3, iT, iU, e4, e5, cO, e6, iV int64
	var iW, e7, bf, e8, iX, e9, fa, fb int64
	g = 0
	fc = m.G1
	if fc == 2 {
		goto p
	}
	H = l0
	v = l1
	ar = l2
	d = l3
	as = l4
	n = l5
	at = l6
	w = l7
	au = l8
	cP = g
	cQ = g
	bg = g
	cR = g
	bh = g
	Z = g
	bi = g
	aa = g
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
q:
	fD = m.G1
	if fD == 2 {
		goto r
	}
	x = g
s:
	fK = m.G1
	if fK == 0 {
		goto t
	}
	ax = cP
	ag = cQ
	bk = bg
	o = cR
u:
	fM = m.G1
	if fM == 0 {
		goto v
	}
	aA = at
	aB = ax
	aC = bk
	aD = bh
	aE = bi
w:
	fN = m.G1
	if fN == 0 {
		goto x
	}
	aF = aA
	aG = w
y:
	fO = m.G1
	cV = 0
	if base.B2i32(fO == cV)|base.B2i32(x == cV) != 0 {
		goto z
	}
	c7 = aF
A:
	c8 = c7
	c9 = aG
B:
	gA = m.G1
	if gA != 0 {
		goto C
	}
	da = d
D:
	j = c8
	p = da
	aO = aB
	aP = aC
	aQ = aD
	aR = aE
g:
	gB = m.G1
	if gB != 0 {
		goto E
	}
	aS = base.B2i32(n == 0)
F:
	gC = m.G1
	if gC == 0 {
		goto G
	}
	dc = aS
	r = aa
	B = ac
	C = ad
	D = ae
H:
	dd = aO
	l = dc
	de = aP
	df = aQ
	bw = Z
	dg = aR
	bx = ab
	by = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto J
	}
	aT = dd
	c = de
	k = df
	bA = dg
K:
	gE = m.G1
	if gE == 0 {
		goto L
	}
	al = aT
	h = bw
	E = bA
	I = bx
	am = by
M:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(x == 1) != 0 {
		goto N
	}
O:
	gH = m.G1
	if gH == 0 {
		goto P
	}
	a0 = al
	a1 = h
	an = E
	ao = I
	ap = am
Q:
	gN = m.G1
	if gN == 0 {
		goto R
	}
	a2 = a0
	i = a1
S:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(x == 2) != 0 {
		goto T
	}
U:
	gQ = m.G1
	if gQ == 0 {
		goto V
	}
W:
	d2 = a2
	b7 = i
	b8 = an
	b9 = ao
	ca = ap
X:
	gW = m.G1
	if gW == 0 {
		goto Y
	}
	d4 = d2
	d5 = l
Z:
	d6 = d4
	d7 = d5
	d8 = c
	d9 = k
	ea = b7
	eb = b8
	ec = r
	ed = b9
	ee = B
	ef = C
	eg = D
	eh = ca
aa:
	gX = m.G1
	if gX == 0 {
		goto ab
	}
	cd = j
	ce = p
	cf = d6
	cg = d7
	ch = d8
	ci = d9
	cj = ea
	ck = eb
	cl = ec
	cm = ed
	cn = ee
	co = ef
	cp = eg
	cq = eh
ac:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
ae:
	hx = m.G1
	if hx == 0 {
		goto af
	}
	cu = cd
	bb = ce
	cv = cf
	cw = cg
	cx = ch
	cy = ci
	cz = cj
	cA = ck
	cB = cl
	cC = cm
	cD = cn
	cE = co
	cF = cp
	cG = cq
ag:
	hy = m.G1
	if hy == 0 {
		goto ah
	}
ai:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(x == 4) != 0 {
		goto aj
	}
ak:
	h3 = m.G1
	if h3 == 0 {
		goto al
	}
	ey = cu
	ez = bb
	eA = cv
	eB = cw
	eC = cx
	eD = cy
	eE = cz
	eF = cA
	eG = cB
	eH = cC
	eI = cD
	eJ = cE
	eK = cF
	eL = cG
am:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(x == 5) != 0 {
		goto an
	}
ao:
	iA = m.G1
	if iA == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
p:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 88
	fg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = fh
	v = fC
	ar = fi
	d = fj
	as = fk
	n = fl
	at = fm
	w = fn
	au = fo
	cP = fp
	cQ = fq
	bg = fr
	cR = fs
	bh = ft
	Z = fu
	bi = fv
	aa = fw
	ab = fx
	ac = fy
	ad = fz
	ae = fA
	af = fB
	goto q
a:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = Y
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = X
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 88
	m.StepsLeft = b
	return
r:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	x = fJ
	goto s
t:
	fL = m.G0
	av = fL - 16
	m.G0 = av
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cS
	if d == cS {
		bj = bg
		goto h
	}
	aw = d << 2
	if aw == 0 {
		bj = aw
		goto h
	}
	base.MemoryFill(m, H, int32(0), aw)
	bj = aw
h:
	ax = base.B2i32(uint32(d) <= uint32(w))
	ag = av
	bk = bj
	o = av
	goto u
v:
	if ax != 0 {
		j = at
		p = w
		aO = ax
		aP = bk
		aQ = bh
		aR = bi
		goto g
	}
	ay = d<<1 + n
	ah = base.I32_rem_u_s(n, d)
	az = d - ah
	if uint32(ah) < uint32(az) {
		goto aq
	}
	bl = ah
ar:
	cT = base.B2i32(uint32(ay+bl) <= uint32(v))
	if uint32(ay+bl) <= uint32(v) {
		j = at
		p = w
		aO = cT
		aP = ah
		aQ = az
		aR = ay
		goto g
	}
	aA = base.B2i32(255 < uint32(d))
	aB = cT
	aC = ah
	aD = az
	aE = ay
	goto w
aq:
	bl = az
	goto ar
x:
	if aA == 0 {
		goto as
	}
	if 1073741824 <= uint32(d) {
		cd = aA
		ce = w
		cf = aB
		cg = ag
		ch = aC
		ci = aD
		cj = Z
		ck = aE
		cl = aa
		cm = ab
		cn = ac
		co = ad
		cp = ae
		cq = af
		goto ac
	}
	aF = d << 2
	aG = o + 12
	goto y
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cU = ag - (d<<2+15)&-16
	m.G0 = cU
	c8 = cU
	c9 = w
	goto B
z:
	ai = 0
	fP = m.G1
	if fP == 2 {
		goto at
	}
	bm = aG
	aj = aF
	bn = 1
	cW = ai
	cX = ai
	aH = ai
	aI = ai
au:
	f1 = m.G1
	if f1 == 2 {
		goto av
	}
	aJ = ai
aw:
	f8 = m.G1
	if f8 == 0 {
		goto ax
	}
	aK = cW
	aL = cX
ay:
	ga = m.G1
	if ga == 0 {
		goto az
	}
	aM = bm
aA:
	gc = m.G1
	cZ = 0
	if base.B2i32(gc == cZ)|base.B2i32(aJ == cZ) != 0 {
		goto aB
	}
aC:
	ge = m.G1
	if ge == 0 {
		goto aD
	}
	ak = aM
aE:
	gf = m.G1
	if gf == 0 {
		goto aF
	}
	aN = aK
aG:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(aJ == 1) != 0 {
		goto aH
	}
	z = aN
aI:
	gj = m.G1
	if gj == 0 {
		goto aJ
	}
	bo = aH
	bp = aI
aK:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(aJ == 2) != 0 {
		goto aL
	}
	bq = ak
aM:
	gp = m.G1
	if gp == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gz = m.G1
	if gz == 1 {
		J = aF
		K = aG
		L = aB
		N = ag
		O = aC
		P = aD
		Q = Z
		R = aE
		S = aa
		T = ab
		U = ac
		V = ad
		W = ae
		X = af
		Y = 0
		goto a
	}
	c7 = c6
	goto A
at:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 28
	fT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(y)))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	f0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = fU
	aj = f0
	bn = fV
	cW = fW
	cX = fX
	aH = fY
	aI = fZ
	goto au
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bv
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bu
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 28
	c6 = 0
	goto i
av:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aJ = f7
	goto aw
ax:
	f9 = m.G0
	cY = f9 - 16
	m.G0 = cY
	aK = base.B2i32(0 <= aj)
	aL = cY
	goto ay
az:
	if aK != 0 {
		ak = bm
		goto aE
	}
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = gb
	goto aA
aB:
	c0 = 0
	m.StepsLeft = b - 1
	Fn5099(m, aM, 25357498, c0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		br = aM
		bs = aK
		bt = aH
		bu = aI
		bv = c0
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	c1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c1
	aN = c1
	goto aG
aH:
	c2 = 0
	m.StepsLeft = b - 1
	gh = Fn5661(m, aN, c2, 32794, 1610612736, c2, 16)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gi = m.G1
	if gi == c3 {
		br = ak
		bs = aN
		bt = aH
		bu = aI
		bv = c3
		goto d
	}
	z = gh
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5671(m, z)
	a = m.M
	b = m.StepsLeft
	c4 = z + 12
	gk = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(gk)
	c5 = z + 4
	*(*int64)(unsafe.Add(a, uint32(c5))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	bo = c4
	bp = c5
	goto aK
aL:
	m.StepsLeft = b - 1
	gm = Fn5838(m, aj)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		br = ak
		bs = z
		bt = bo
		bu = bp
		bv = 2
		goto d
	}
	bq = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bn)
	m.G0 = aL + 16
	c6 = bq
	goto i
C:
	da = c9
	goto D
E:
	aS = ag
	goto F
G:
	if aS != 0 {
		d6 = aO
		d7 = aS
		d8 = aP
		d9 = aQ
		ea = Z
		eb = aR
		ec = aa
		ed = ab
		ee = ac
		ef = ad
		eg = ae
		eh = af
		goto aa
	}
	db = d << 2
	dc = 0
	r = db
	B = p - d
	C = db + j
	D = base.B2i32(uint32(d) < 1073741824)
	goto H
J:
	dh = n - l
	if uint32(d) < uint32(dh) {
		goto aO
	}
	bz = dh
aP:
	di = bz + d
	dj = di << 1
	aT = base.B2i32(uint32(v-l) < uint32(dj))
	c = di
	k = bz
	bA = dj
	goto K
aO:
	bz = d
	goto aP
L:
	if aT != 0 {
		a0 = aT
		a1 = bw
		an = bA
		ao = bx
		ap = by
		goto Q
	}
	dk = 2
	dl = k << (uint(dk) % 32)
	dm = l << (uint(dk) % 32)
	dn = dm + H
	do = r + dn
	al = as + dm
	h = dn
	E = dl + do
	I = dl
	am = do
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, E, c, ar, d, al, k, j, p)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gG = m.G1
	if gG == dp {
		J = j
		K = p
		L = al
		N = l
		O = c
		P = k
		Q = h
		R = E
		S = r
		T = I
		U = B
		V = C
		W = D
		X = am
		Y = dp
		goto a
	}
	goto O
P:
	if k == 0 {
		goto j
	}
	if I == 0 {
		goto j
	}
	base.MemoryFill(m, am, int32(0), I)
j:
	bB = 0
	if uint32(c) <= uint32(c) {
		goto aQ
	}
	bC = E
	F = h
aR:
	cL = base.I64_extend_i32_u(bB)
	if c == 0 {
		be = cL
		goto k
	}
	if c != 1 {
		goto aS
	}
	eW = cL
	dr = bB
aT:
	bG = dr << 2
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(bG+F))))
	iP = int64(*(*uint32)(unsafe.Add(a, uint32(bC+bG))))
	eX = iO + (eW + iP)
	*(*uint32)(unsafe.Add(a, uint32(h+bG))) = uint32(eX)
	be = int64(uint64(eX) >> 32)
k:
	if uint32(c) < uint32(c) {
		goto aU
	}
	e1 = be
aV:
	if uint32(c) < uint32(c) {
		goto aW
	}
b:
	d2 = al
	b7 = h
	b8 = E
	b9 = I
	ca = am
	goto X
aQ:
	bC = h
	F = E
	goto aR
aS:
	aU = bC
	aV = h
	aW = F
	eS = cL
	dq = bB
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	iL = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	eT = iK + (eS + iL)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(eT)
	bD = 4
	iM = int64(*(*uint32)(unsafe.Add(a, uint32(aW+bD))))
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(aU+bD))))
	eU = 32
	eV = iM + (iN + int64(uint64(eT)>>(uint(eU)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+bD))) = uint32(eV)
	cM = int64(uint64(eV) >> (uint(eU) % 64))
	bE = 8
	bF = dq + 2
	if c&-2 != bF {
		aU = aU + bE
		aV = aV + bE
		aW = aW + bE
		eS = cM
		dq = bF
		goto aX
	}
	if c&1 == 0 {
		be = cM
		goto k
	}
	eW = cM
	dr = bF
	goto aT
e:
	if base.B2i32(h == F)&base.B2i32(c == c) != 0 {
		goto b
	}
	if uint32(s) < uint32(c) {
		goto aY
	}
	aZ = s
aZ:
	if uint32(c) <= uint32(aZ) {
		goto b
	}
	dH = (c - aZ) << 2
	if dH == 0 {
		goto b
	}
	base.MemoryFill(m, h+aZ<<2, int32(0), dH)
	goto b
aU:
	ds = c << 2
	bH = F + ds
	bI = h + ds
	bJ = c
	eY = be
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 0 {
		s = bJ
		goto e
	}
	iQ = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	eZ = iQ + 1
	*(*uint32)(unsafe.Add(a, uint32(bI))) = uint32(eZ)
	dt = 4
	e0 = int64(uint64(eZ) >> 32)
	du = bJ + 1
	if c != du {
		bH = bH + dt
		bI = bI + dt
		bJ = du
		eY = e0
		goto a0
	}
	e1 = e0
	goto aV
aW:
	if e1 == 0 {
		s = c
		goto e
	}
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = dv
	dw = c + dv
	if dw != c {
		s = dw
		goto e
	}
	goto b
aY:
	bK = (c - s) & 3
	if bK != 0 {
		goto a1
	}
	bN = s
a2:
	if uint32(s-c) <= 4294967292 {
		goto a3
	}
a4:
	aZ = c
	goto aZ
a1:
	dx = s << 2
	dy = bK
	bL = F + dx
	bM = h + dx
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = gI
	dz = 4
	dA = dy - 1
	if dA != 0 {
		dy = dA
		bL = bL + dz
		bM = bM + dz
		goto a5
	}
	bN = bK + s
	goto a2
a3:
	dB = bN << 2
	bO = h
	dC = c - bN
	bP = F
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = bO + dB
	aY = dB + bP
	gJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gJ
	bQ = 4
	gK = *(*int32)(unsafe.Add(a, uint32(aY+bQ)))
	*(*int32)(unsafe.Add(a, uint32(aX+bQ))) = gK
	dD = 8
	gL = *(*int32)(unsafe.Add(a, uint32(aY+dD)))
	*(*int32)(unsafe.Add(a, uint32(aX+dD))) = gL
	dE = 12
	gM = *(*int32)(unsafe.Add(a, uint32(aY+dE)))
	*(*int32)(unsafe.Add(a, uint32(aX+dE))) = gM
	dF = 16
	dG = dC - bQ
	if dG != 0 {
		bO = bO + dF
		dC = dG
		bP = bP + dF
		goto a6
	}
	goto a4
R:
	if uint32(p) < uint32(d) {
		cu = j
		bb = p
		cv = a0
		cw = l
		cx = c
		cy = k
		cz = a1
		cA = an
		cB = r
		cC = ao
		cD = B
		cE = C
		cF = D
		cG = ap
		goto ag
	}
	if D == 0 {
		ey = j
		ez = p
		eA = a0
		eB = l
		eC = c
		eD = k
		eE = a1
		eF = an
		eG = r
		eH = ao
		eI = B
		eJ = C
		eK = D
		eL = ap
		goto am
	}
	dI = l << 2
	dJ = dI + H
	if d == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, j, dJ, r)
l:
	a2 = as + dI
	i = dJ
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, i, c, ar, d, a2, k, C, B)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		J = j
		K = p
		L = a2
		N = l
		O = c
		P = k
		Q = i
		R = an
		S = r
		T = ao
		U = B
		V = C
		W = D
		X = ap
		Y = 2
		goto a
	}
	goto U
V:
	bR = 0
	if uint32(c) <= uint32(d) {
		goto a7
	}
	q = c
	bS = j
	t = d
	G = i
a8:
	cN = base.I64_extend_i32_u(bR)
	if t == 0 {
		bf = cN
		goto m
	}
	if t != 1 {
		goto a9
	}
	e6 = cN
	dL = bR
ba:
	bW = dL << 2
	iV = int64(*(*uint32)(unsafe.Add(a, uint32(bW+G))))
	iW = int64(*(*uint32)(unsafe.Add(a, uint32(bS+bW))))
	e7 = iV + (e6 + iW)
	*(*uint32)(unsafe.Add(a, uint32(i+bW))) = uint32(e7)
	bf = int64(uint64(e7) >> 32)
m:
	if uint32(t) < uint32(q) {
		goto bb
	}
	aq = t
	fb = bf
bc:
	if uint32(aq) < uint32(c) {
		goto bd
	}
c:
	goto W
a7:
	q = d
	bS = i
	t = c
	G = j
	goto a8
a9:
	a3 = bS
	a4 = i
	a5 = G
	e2 = cN
	dK = bR
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	iS = int64(*(*uint32)(unsafe.Add(a, uint32(a3))))
	e3 = iR + (e2 + iS)
	*(*uint32)(unsafe.Add(a, uint32(a4))) = uint32(e3)
	bT = 4
	iT = int64(*(*uint32)(unsafe.Add(a, uint32(a5+bT))))
	iU = int64(*(*uint32)(unsafe.Add(a, uint32(a3+bT))))
	e4 = 32
	e5 = iT + (iU + int64(uint64(e3)>>(uint(e4)%64)))
	*(*uint32)(unsafe.Add(a, uint32(a4+bT))) = uint32(e5)
	cO = int64(uint64(e5) >> (uint(e4) % 64))
	bU = 8
	bV = dK + 2
	if t&-2 != bV {
		a3 = a3 + bU
		a4 = a4 + bU
		a5 = a5 + bU
		e2 = cO
		dK = bV
		goto be
	}
	if t&1 == 0 {
		bf = cO
		goto m
	}
	e6 = cO
	dL = bV
	goto ba
f:
	if base.B2i32(i == G)&base.B2i32(c == q) != 0 {
		goto c
	}
	if uint32(u) < uint32(q) {
		goto bf
	}
	a8 = u
bg:
	if uint32(c) <= uint32(a8) {
		goto c
	}
	d1 = (c - a8) << 2
	if d1 == 0 {
		goto c
	}
	base.MemoryFill(m, i+a8<<2, int32(0), d1)
	goto c
bb:
	dM = t << 2
	bX = G + dM
	bY = i + dM
	bZ = t
	e8 = bf
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e8 == 0 {
		u = bZ
		goto f
	}
	iX = int64(*(*uint32)(unsafe.Add(a, uint32(bX))))
	e9 = iX + 1
	*(*uint32)(unsafe.Add(a, uint32(bY))) = uint32(e9)
	dN = 4
	fa = int64(uint64(e9) >> 32)
	dO = bZ + 1
	if q != dO {
		bX = bX + dN
		bY = bY + dN
		bZ = dO
		e8 = fa
		goto bh
	}
	aq = q
	fb = fa
	goto bc
bd:
	if fb == 0 {
		u = aq
		goto f
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(i+aq<<2))) = dP
	dQ = aq + dP
	if dQ != c {
		u = dQ
		goto f
	}
	goto c
bf:
	b0 = (q - u) & 3
	if b0 != 0 {
		goto bi
	}
	b3 = u
bj:
	if uint32(u-q) <= 4294967292 {
		goto bk
	}
bl:
	a8 = q
	goto bg
bi:
	dR = u << 2
	dS = b0
	b1 = G + dR
	b2 = i + dR
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = gR
	dT = 4
	dU = dS - 1
	if dU != 0 {
		dS = dU
		b1 = b1 + dT
		b2 = b2 + dT
		goto bm
	}
	b3 = b0 + u
	goto bj
bk:
	dV = b3 << 2
	b4 = i
	dW = q - b3
	b5 = G
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = b4 + dV
	a7 = dV + b5
	gS = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = gS
	b6 = 4
	gT = *(*int32)(unsafe.Add(a, uint32(a7+b6)))
	*(*int32)(unsafe.Add(a, uint32(a6+b6))) = gT
	dX = 8
	gU = *(*int32)(unsafe.Add(a, uint32(a7+dX)))
	*(*int32)(unsafe.Add(a, uint32(a6+dX))) = gU
	dY = 12
	gV = *(*int32)(unsafe.Add(a, uint32(a7+dY)))
	*(*int32)(unsafe.Add(a, uint32(a6+dY))) = gV
	dZ = 16
	d0 = dW - b6
	if d0 != 0 {
		b4 = b4 + dZ
		dW = d0
		b5 = b5 + dZ
		goto bn
	}
	goto bl
Y:
	a9 = l + k
	d3 = base.B2i32(uint32(a9) < uint32(n))
	if uint32(a9) < uint32(n) {
		dd = d3
		l = a9
		de = c
		df = k
		bw = b7
		dg = b8
		bx = b9
		by = ca
		goto I
	}
	d4 = d3
	d5 = a9
	goto Z
ab:
	ei = d + n
	if ei == v {
		goto n
	}
	ej = (v - ei) << 2
	if ej == 0 {
		goto n
	}
	ek = 2
	base.MemoryFill(m, d<<(uint(ek)%32)+H+n<<(uint(ek)%32), int32(0), ej)
n:
	gY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gY != 0 {
		goto bo
	}
bp:
	m.G0 = o + 16
	m.StepsLeft = b
	return
bo:
	cb = o + 12
	gZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gZ == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = el
	if cc == el {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	em = cc + 4
	g1 = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(em))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, g1, g0)
	a = m.M
	b = m.StepsLeft
o:
	goto bp
ad:
	en = 0
	g3 = m.G1
	if g3 == 2 {
		goto bq
	}
	cr = d
	ep = en
br:
	ha = m.G1
	if ha == 2 {
		goto bs
	}
	eq = en
bt:
	hh = m.G1
	if hh == 0 {
		goto bu
	}
	cs = cr
	ct = ep
bv:
	hk = m.G1
	er = 0
	if base.B2i32(hk == er)|base.B2i32(eq == er) != 0 {
		goto bw
	}
bx:
	hm = m.G1
	if hm == 0 {
		goto by
	}
bz:
	hw = m.G1
	if hw == 1 {
		J = cd
		K = ce
		L = cf
		N = cg
		O = ch
		P = ci
		Q = cj
		R = ck
		S = cl
		T = cm
		U = cn
		V = co
		W = cp
		X = cq
		Y = 3
		goto a
	}
	goto ae
bq:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 8
	g7 = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(eo)))
	g9 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	cr = g8
	ep = g9
	goto br
bA:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(es))) = cs
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = ct
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	goto bz
bs:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	eq = hg
	goto bt
bu:
	hi = m.G0
	ba = hi - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = cr
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 4
	hj = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = hj
	ct = ba
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5099(m, cs, 25350671, ct)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto bA
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	goto ai
aj:
	hA = m.G1
	if hA == 2 {
		goto bB
	}
	cH = 25281560
	bc = o
bC:
	hH = m.G1
	if hH == 2 {
		goto bD
	}
	eu = 0
bE:
	hO = m.G1
	if hO == 0 {
		goto bF
	}
bG:
	hQ = m.G1
	ew = 0
	if base.B2i32(hQ == ew)|base.B2i32(eu == ew) != 0 {
		goto bH
	}
bI:
	hS = m.G1
	if hS == 0 {
		goto bJ
	}
bK:
	h2 = m.G1
	if h2 == 1 {
		J = cu
		K = bb
		L = cv
		N = cw
		O = cx
		P = cy
		Q = cz
		R = cA
		S = cB
		T = cC
		U = cD
		V = cE
		W = cF
		X = cG
		Y = 4
		goto a
	}
	goto ak
bB:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(et)))
	hG = *(*int32)(unsafe.Add(a, uint32(et)+4))
	cH = hF
	bc = hG
	goto bC
bL:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cH
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = bc
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	goto bK
bD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	eu = hN
	goto bE
bF:
	hP = m.G0
	ev = hP - 16
	m.G0 = ev
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = bc
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn5127(m, cH, bc)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto bL
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eM = 0
	h5 = m.G1
	if h5 == 2 {
		goto bM
	}
	cI = 4
	eO = eM
bN:
	ic = m.G1
	if ic == 2 {
		goto bO
	}
	eP = eM
bP:
	ik = m.G1
	if ik == 0 {
		goto bQ
	}
	cJ = cI
	cK = eO
bR:
	in = m.G1
	eQ = 0
	if base.B2i32(in == eQ)|base.B2i32(eP == eQ) != 0 {
		goto bS
	}
bT:
	ip = m.G1
	if ip == 0 {
		goto bU
	}
bV:
	iz = m.G1
	if iz == 1 {
		J = ey
		K = ez
		L = eA
		N = eB
		O = eC
		P = eD
		Q = eE
		R = eF
		S = eG
		T = eH
		U = eI
		V = eJ
		W = eK
		X = eL
		Y = 5
		goto a
	}
	goto ao
bM:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 8
	h9 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(eN)))
	ib = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	cI = ia
	eO = ib
	goto bN
bW:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = cJ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = cK
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	goto bV
bO:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	eP = ij
	goto bP
bQ:
	il = m.G0
	bd = il - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = d
	im = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = im
	cK = bd
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5099(m, cJ, 25350671, cK)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto bW
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var c, r, Q, R, aF, aG, aH, s, t, b1, b2, b3, b4, b5, b6, b7 int32
	var S, b8, b9, aI, aJ, ca, T, d, U, j, cb, V, W, X, u, cc int32
	var v, k, w, aK, aL, aM, Y, aN, aO, Z, cd, aa, ce, aP, x, cf int32
	var aQ, aR, cg, ch, l, aS, aT, ab, ci, aU, ac, cj, ad, aV, aW, aX int32
	var ck, ae, aY, aZ, a0, a1, a2, a3, a4, a5, y, f, z, A, af, ag int32
	var cl, B, C, cm, a6, D, cn, co, cp, cq, cr, E, cs, ct, cu, cv int32
	var F, ah, a7, a8, cw, cx, cy, cz, cA, cB, cC, a9, cD, cE, cF, ai int32
	var aj, cG, ba, cH, cI, bb, cJ, cK, cL, cM, cN, cO, cP, G, cQ, cR int32
	var cS, bc, cT, n, cU, bd, cV, cW, H, be, cX, cY, cZ, ak, al, am int32
	var c0, c1, I, c2, bf, c3, c4, an, ao, ap, aq, ar, as, at, au, c5 int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, av, c6, bp, bq, br, bs, aw int32
	var ax, bt, bu, c7, bv, bw, c8, bx, J, K, c9, by, da, db, bz, bA int32
	var bB, bC, bD, dc, dd, de, df, dg, dh, g, di, dj, dk int32
	var dl, bE, bF, bG, bH, o, bI, ay, L, bJ, N, bK, az, p, i, aA int64
	var O, aB, P, bL, aC, q, bM, aD, aE int64
	h = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	c = l0
	r = l1
	Q = l2
	R = l3
	bE = 0
	aF = h
	aG = h
	aH = h
	s = h
	t = h
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	S = h
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	T = Q
	d = aF
	U = aG
	j = aH
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	y = r
	f = T
	z = R
	aD = bE
	A = d
	af = U
	ag = s
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	B = y
	C = z
s:
	cm = m.G1
	a6 = 0
	if base.B2i32(cm == a6)|base.B2i32(S == a6) != 0 {
		goto t
	}
	n = A
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
	ak = B
	al = C
	am = n
w:
	c0 = m.G1
	if c0 == 0 {
		goto x
	}
	I = c
y:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(S == 1) != 0 {
		goto z
	}
A:
	c4 = m.G1
	if c4 == 0 {
		goto B
	}
	an = I
	ao = ak
	ap = f
	aq = al
	aE = aD
	ar = am
	as = af
	at = ag
	au = t
c:
	c5 = m.G1
	if c5 != 0 {
		goto C
	}
	bg = base.I32_wrap_i64(aE) | 48
	bh = -1
D:
	bi = an
	bj = ao
	bk = aq
	bl = ar
	bm = as
	bn = at
	bo = bg
	av = bh
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	bq = av
G:
	br = bi
	bs = bj
	aw = bq
	ax = bk
	bt = bl
	bu = bn
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	bx = aw
J:
	J = br
	K = bx
a:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
b:
	db = m.G1
	if db == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 44
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bS
	r = b0
	Q = bT
	R = bU
	bE = dl
	aF = bV
	aG = bW
	aH = bX
	s = bY
	t = bZ
	goto k
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bD
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bB
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 44
	m.StepsLeft = b
	return
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	S = b7
	goto m
n:
	b9 = m.G0
	aI = b9 + -64
	m.G0 = aI
	aJ = c + 24
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	T = Q - 1
	d = ca
	U = aJ
	j = aI
	goto o
p:
	switch T {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	if d == 0 {
		goto b
	}
	bF = 0
	V = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = d + W
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cc = base.B2i32(u != 10)
	if u != 10 {
		aL = u
		aM = W
		bI = bF
		Y = X
		aN = V
		goto e
	}
	an = c
	ao = X
	ap = u
	aq = W
	aE = bF
	ar = d
	as = X
	at = V
	au = cc
	goto c
f:
	if i == 0 {
		goto b
	}
	l = j - -64
	aS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aS != 10 {
		goto P
	}
	if uint64(i) < 100 {
		goto Q
	}
	aU = l
	P = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = aU - 2
	bL = 100
	aC = base.I64_div_u_s(P, bL)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(P-aC*bL)<<1)+uint32(_consts[46]))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(cj)
	if 9999 < uint64(P) {
		aU = ac
		P = aC
		goto R
	}
	ad = ac
	q = aC
S:
	if 10 <= uint64(q) {
		goto T
	}
	ae = -1
	aY = s
	aZ = base.I32_wrap_i64(q) | 48
U:
	a0 = ad + ae
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(aZ)
	a1 = a0
	bM = q
	a2 = ae
	a3 = aY
V:
	a4 = l - a1
	a5 = R + a4
	y = a5
	f = a4
	z = base.B2i32(2147483647 <= uint32(a5))
	aD = bM
	A = l
	af = a2
	ag = a3
	goto q
W:
	if uint64(o) < 100 {
		goto X
	}
	aa = k + d - 2
	N = o
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 100
	az = base.I64_div_u_s(N, bK)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N-az*bK)<<1)+uint32(_consts[46]))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(ce)
	aP = aa - 2
	if 9999 < uint64(N) {
		aa = aP
		N = az
		goto Y
	}
	p = az
	x = aP + 2
Z:
	cf = base.B2i32(uint64(p) < 10)
	if uint64(p) < 10 {
		an = c
		ao = w
		ap = cf
		aq = k
		aE = p
		ar = d
		as = x
		at = v
		au = t
		goto c
	}
	aQ = 1
	aR = base.I32_wrap_i64(p) << (uint(aQ) % 32)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(x-aQ))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))))
	bi = c
	bj = w
	bk = k
	bl = d
	bm = x
	bn = v
	bo = ch
	av = -2
	goto E
e:
	ay = base.I64_extend_i32_u(aL)
	aO = Y
	L = bI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aO - 1
	bJ = base.I64_div_u_s(L, ay)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(L-bJ*ay))+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cd)
	if uint64(ay) <= uint64(L) {
		aO = Z
		L = bJ
		goto aa
	}
	br = c
	bs = Y
	aw = Z
	ax = aM
	bt = d
	bu = aN
	goto H
g:
	v = c + 16
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	w = d + k
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aK == 10 {
		goto W
	}
	aL = aK
	aM = k
	bI = o
	Y = w
	aN = v
	goto e
O:
	bH = *(*int64)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		i = bH
		goto f
	}
	o = bH
	goto g
N:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	if d != 0 {
		o = bG
		goto g
	}
	i = bG
	goto f
X:
	p = o
	x = w
	goto Z
P:
	aA = base.I64_extend_i32_u(aS)
	aT = l
	O = i
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aT - 1
	aB = base.I64_div_u_s(O, aA)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-aB*aA))+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ci)
	if uint64(aA) <= uint64(O) {
		aT = ab
		O = aB
		goto ab
	}
	a1 = ab
	bM = aB
	a2 = U
	a3 = s
	goto V
Q:
	ad = l
	q = i
	goto S
T:
	aV = 1
	aW = base.I32_wrap_i64(q) << (uint(aV) % 32)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(ad-aV))) = uint8(aX)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[46]))))
	ae = -2
	aY = aX
	aZ = ck
	goto U
r:
	if z != 0 {
		ak = y
		al = z
		am = A
		goto w
	}
	B = y + 1
	C = c + 20
	goto s
t:
	D = 0
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	F = D
	ah = B
	a7 = D
	a8 = D
ad:
	cw = m.G1
	if cw == 2 {
		goto ae
	}
	a9 = D
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	ai = a7
	aj = a8
ah:
	cG = m.G1
	ba = 0
	if base.B2i32(cG == ba)|base.B2i32(a9 == ba) != 0 {
		goto ai
	}
	bb = F
aj:
	cJ = m.G1
	if cJ == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		bz = c
		bA = B
		bB = C
		bC = A
		bD = 0
		goto d
	}
	n = bc
	goto u
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = cs
	ah = ct
	a7 = cv
	a8 = cu
	goto ad
al:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ai
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	bc = 0
	goto h
ae:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a9 = cC
	goto af
ag:
	cE = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	cF = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	ai = cE
	aj = cF
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn9554(m, ai, F, ah, aj)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto al
	}
	bb = cH
	goto aj
ak:
	bc = bb
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	bd = n + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cV&32 != 0 {
		goto am
	}
	H = bd
an:
	be = c + 24
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if cX != 0 {
		goto ao
	}
ap:
	if f == 0 {
		J = c
		K = f
		goto a
	}
	if f == 0 {
		J = c
		K = f
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	base.MemoryCopy(m, cZ, j+(64-f), f)
	J = c
	K = f
	goto a
am:
	cW = *(*int32)(unsafe.Add(a, uint32(bd)))
	H = cW
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(be))) = H + 1
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cY)
	goto ap
x:
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = c1
	goto y
z:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25220052, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c3 = m.G1
	if c3 == bf {
		bz = I
		bA = ak
		bB = al
		bC = am
		bD = bf
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bg = au
	bh = ap
	goto D
F:
	bp = av + bm
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(bo)
	bq = bp
	goto G
I:
	bv = bs - aw
	if ax == bv {
		goto i
	}
	bw = ax - bv
	if bw == 0 {
		goto i
	}
	base.MemoryFill(m, bt, int32(48), bw)
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	bx = c8
	goto J
K:
	by = J + 24
	da = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = K + da
	goto b
L:
	m.G0 = j - -64
	goto M
}
func Fn4582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b8, b9, ca, cb, cc, A, cd, ce, cf, cg, ch, ci, cj, ck, c int32
	var aU, T, aD, aE, aV, aj, aF, cl, cm, cn, co, cp, cq, cr, j, cs int32
	var aW, aX, aG, E, ct, aY, U, cu, cv, cw, cx, cy, ak, cz, cA, cB int32
	var cC, V, aZ, a0, a1, cD, cE, cF, cG, cH, cI, cJ, W, cK, a2, a3 int32
	var a4, F, B, aH, cL, al, cM, cN, aI, cO, a5, cP, cQ, a6, w, cR int32
	var a7, x, X, cS, cT, K, cU, cV, am, cW, cX, a8, cY, aJ, cZ, an int32
	var c0, c1, c2, a9, Y, ao, Z, c3, c4, c5, ba, c6, ap, aq, ar, as int32
	var at, c7, c8, c9, da, db, dc, au, dd, de, df, aK, dg, d, dh, bb int32
	var aa, di, dj, e, k, dk, dl, av, dm, aL, aM, dn, bc, do, dp, dq int32
	var dr, ds, dt, du, L, dv, dw, dx, dy, dz, dA, dB, bd, dC, dD, be int32
	var bf, dE, bg, dF, dG, aN, dH, dI, bh, bi, dJ, dK, dL, dM, dN, dO int32
	var bj, dP, dQ, dR, dS, dT, bk, bl, dU, bm, dV, dW, bn, h, ab, y int32
	var dX, N, ac, dY, dZ, G, d0, d1, d2, aO, d3, d4, d5, d6, d7, bo int32
	var d8, d9, ad, bp, ea, eb, ec, ed, ee, ef, eg, bq, eh, aw, br, ei int32
	var bs, ej, bt, ek, el, bu, em, en, bv, bw, eo, ep, eq, er, es, et int32
	var eu, bx, ev, ew, ex, by, ey, bz, ae, ez, ax, ay, eA, bA, eB, eC int32
	var bB, O, H, n, eD, eE, eF, g, eG, eH, f, eI, eJ, bC, eK, aP int32
	var eL, bD, eM, eN, eO, eP, eQ, eR, eS, P, eT, eU, eV, eW, eX, eY int32
	var eZ, bE, e0, e1, bF, bG, e2, bH, e3, e4, aQ, e5, e6, bI, bJ, e7 int32
	var e8, e9, fa, fb, fc, bK, fd, fe, ff, fg, fh, bL, fi, bM, fj, bN int32
	var fk, bO, bP, af, i, l, fl, az, fm, bQ, fn, ag, fo, fp, fq, aR int32
	var fr, fs, ft, fu, fv, bR, fw, fx, ah, bS, fy, fz, fA, fB, fC, fD int32
	var fE, bT, fF, aA, bU, fG, bV, fH, bW, fI, fJ, bX, fK, fL, bY, bZ int32
	var fM, fN, fO, fP, fQ, fR, fS, b0, fT, fU, fV, b1, fW, b2, I, fX int32
	var b3, aS, fY, b4, fZ, f0, b5, Q, R, C, f1, f2, f3, J, f4, f5 int32
	var f6, f7, aT, aB, f8, f9, ga, b6, S, ai, aC, gb, gc, gd, b7, ge int32
	var o, p, q, r, s, t, u, v, gf, gg, gh, gi, gj, gk, D, gl int32
	var gm, gn int32
	var gp, gq, gr, gs int64
	z = 0
	b8 = m.G1
	if b8 == 2 {
		goto q
	}
	c = l0
	aU = z
	T = z
	aD = z
	aE = z
	aV = z
	aj = z
	aF = z
r:
	cl = m.G1
	if cl == 2 {
		goto s
	}
	j = z
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	aG = aU
	E = aV
v:
	ct = m.G1
	aY = 0
	if base.B2i32(ct == aY)|base.B2i32(j == aY) != 0 {
		goto w
	}
	d = aE
x:
	dh = m.G1
	if dh == 0 {
		goto y
	}
	e = aG
	k = aF
z:
	dk = m.G1
	if dk == 0 {
		goto A
	}
	aL = T
	aM = aD
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	bm = aM
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	bn = e
F:
	h = bn
	ab = aL
	y = bm
b:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	N = ab
	ac = aj
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	G = ac
J:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	bz = h
N:
	ae = bz
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	ax = ae
	ay = N
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
	bB = ay
S:
	O = ax
	H = bB
	n = G
c:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
	g = H
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	f = O
W:
	eI = m.G1
	if eI == 0 {
		goto X
	}
	aP = y
Y:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 5) != 0 {
		goto Z
	}
	bM = aP
aa:
	fj = m.G1
	if fj == 0 {
		goto ab
	}
	bO = c
	bP = f
ac:
	af = bO
	i = bP
	l = bM
d:
	fl = m.G1
	if fl != 0 {
		goto ad
	}
	az = base.B2i32(i == 0)
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	ag = az
ag:
	fo = m.G1
	if fo == 0 {
		goto ah
	}
ai:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	b2 = ag
ak:
	I = b2
al:
	fX = m.G1
	if fX == 0 {
		goto am
	}
	aS = i
an:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
	b5 = d
ap:
	Q = I
	R = aS
	C = b5
e:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(j == 8) != 0 {
		goto aq
	}
	J = Q
ar:
	f4 = m.G1
	if f4 == 0 {
		goto as
	}
	aT = R
	aB = l
at:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(j == 9) != 0 {
		goto au
	}
	b6 = J
av:
	S = b6
	ai = aT
	aC = aB
i:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(j == 10) != 0 {
		goto aw
	}
	b7 = S
ax:
	ge = m.G1
	if ge == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 32
	cc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cd
	aU = ck
	T = ce
	aD = cf
	aE = ch
	aV = cg
	aj = ci
	aF = cj
	goto r
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = v
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = u
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 32
	m.StepsLeft = b
	return 0
s:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	j = cr
	goto t
u:
	aW = m.G0
	aX = aW - 32
	m.G0 = aX
	aG = aW
	E = aX
	goto v
w:
	U = 0
	cu = m.G1
	if cu == 2 {
		goto az
	}
	V = c
	aZ = U
	a0 = U
	a1 = U
aA:
	cD = m.G1
	if cD == 2 {
		goto aB
	}
	W = U
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	a4 = U
	F = aZ
	B = a0
	aH = a1
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	aI = aH
aG:
	cO = m.G1
	a5 = 0
	if base.B2i32(cO == a5)|base.B2i32(W == a5) != 0 {
		goto aH
	}
	a6 = aI
aI:
	w = a6
f:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
	x = V
	X = F
aK:
	cS = m.G1
	if cS == 0 {
		goto aL
	}
	K = X
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	am = x
aO:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(W == 1) != 0 {
		goto aP
	}
	aJ = am
aQ:
	cZ = m.G1
	if cZ == 0 {
		goto aR
	}
	an = aJ
aS:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(W == 2) != 0 {
		goto aT
	}
	a9 = B
aU:
	Y = an
	ao = K
	Z = a9
j:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(W == 3) != 0 {
		goto aV
	}
	ba = Y
aW:
	c6 = m.G1
	if c6 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dg = m.G1
	if dg == 1 {
		o = c
		p = aG
		q = T
		r = aD
		s = aE
		t = aj
		u = aF
		v = 0
		goto a
	}
	d = aK
	goto x
az:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	V = cz
	aZ = cA
	a0 = cC
	a1 = cB
	goto aA
g:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = at
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ap
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ar
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	aK = 0
	goto k
aB:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = cJ
	goto aC
aD:
	a2 = 3
	a3 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	a4 = base.B2i32(a3 == 0)
	F = a3
	B = a2
	aH = a2
	goto aE
aF:
	if a4 != 0 {
		w = aH
		goto f
	}
	al = 3
	if F&al != 0 {
		w = al
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	switch cM&31 - 4 {
	case 0:
	default:
		w = al
		goto f
	case 11:
		goto aY
	}
	aI = al
	goto aG
aY:
	cN = *(*int32)(unsafe.Add(a, uint32(F+16)))
	w = cN
	goto f
aH:
	m.StepsLeft = b - 1
	cP = Fn8750(m, F)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ap = V
		aq = F
		ar = B
		as = aI
		at = 0
		goto g
	}
	a6 = cP
	goto aI
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	x = a7
	X = base.B2i32(a7 == 0)
	goto aK
aL:
	if X != 0 {
		Y = x
		ao = X
		Z = B
		goto j
	}
	if x&3 != 0 {
		Y = x
		ao = X
		Z = B
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	K = cT&31 - 4
	goto aM
aN:
	switch K {
	case 0:
		an = x
		goto aS
	default:
		Y = x
		ao = K
		Z = B
		goto j
	case 11:
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x+16)))
	am = cV
	goto aO
aP:
	m.StepsLeft = b - 1
	cX = Fn8735(m, w, am)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cY = m.G1
	if cY == a8 {
		ap = am
		aq = K
		ar = B
		as = w
		at = a8
		goto g
	}
	aJ = cX
	goto aQ
aR:
	aK = aJ
	goto k
aT:
	m.StepsLeft = b - 1
	c1 = Fn8750(m, an)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ap = an
		aq = K
		ar = B
		as = w
		at = 2
		goto g
	}
	a9 = c1
	goto aU
aV:
	m.StepsLeft = b - 1
	c4 = Fn8735(m, w, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ap = Y
		aq = ao
		ar = Z
		as = w
		at = 3
		goto g
	}
	ba = c4
	goto aW
aX:
	aK = ba
	goto k
y:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	aa = c + 4
h:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	dj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = dj
	k = di
	goto z
l:
	switch c {
	case 0:
		aa = 28518452
		goto h
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if c&1 != 0 {
		goto a1
	}
	bb = 28520028
a2:
	aa = bb
	goto h
a0:
	aa = 28518448
	goto h
aZ:
	aa = 28518444
	goto h
a1:
	bb = 28518380
	goto a2
A:
	if e == 0 {
		goto a3
	}
	if e&3 != 0 {
		goto a4
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	av = dl&31 - 4
	switch av {
	case 0:
		goto a5
	default:
		h = e
		ab = av
		y = e
		goto b
	case 11:
		goto a6
	}
a3:
	h = e
	ab = T
	y = e
	goto b
a4:
	h = e
	ab = T
	y = e
	goto b
a5:
	aL = av
	aM = e
	goto B
a6:
	dm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = e
	ab = av
	y = dm
	goto b
C:
	bc = 0
	do = m.G1
	if do == 2 {
		goto a7
	}
	L = e
a8:
	dv = m.G1
	if dv == 2 {
		goto a9
	}
	bd = bc
ba:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto bb
	}
	gp = *(*int64)(unsafe.Add(a, uint32(L+12)))
	be = base.B2i32(9218868437227405311 < uint64(gp&9223372036854775807))
bc:
	if be != 0 {
		goto bd
	}
	bf = 1
be:
	if bf != 0 {
		goto bf
	}
	bi = L
bg:
	dJ = m.G1
	if dJ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bl = 1
	dU = m.G1
	if dU == bl {
		o = c
		p = e
		q = aL
		r = aM
		s = d
		t = aj
		u = k
		v = bl
		goto a
	}
	bm = bk
	goto D
a7:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	L = du
	goto a8
bi:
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
	*(*int32)(unsafe.Add(a, uint32(dQ))) = L
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bj
	bk = 0
	goto m
a9:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bd = dB
	goto ba
bb:
	be = bc
	goto bc
bd:
	bf = dC
	goto be
bf:
	dE = m.G1
	bg = 0
	if base.B2i32(dE == bg)|base.B2i32(bd == bg) != 0 {
		goto bj
	}
	aN = L
bk:
	dH = m.G1
	if dH != 0 {
		goto bl
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	bh = dI
bm:
	bi = bh
	goto bg
bj:
	m.StepsLeft = b - 1
	dF = Fn8719(m, L)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto bi
	}
	aN = dF
	goto bk
bl:
	bh = aN
	goto bm
bh:
	bk = bi
	goto m
E:
	dW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bn = dW
	goto F
G:
	N = d
	ac = base.B2i32(h == 0)
	goto H
I:
	if ac != 0 {
		O = h
		H = N
		n = ac
		goto c
	}
	if h&3 != 0 {
		O = h
		H = N
		n = ac
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	G = dZ&31 - 4
	goto J
K:
	switch G {
	case 0:
	default:
		O = h
		H = N
		n = G
		goto c
	case 11:
		goto bn
	}
	goto L
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ae = d1
	goto O
M:
	aO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bo
	}
	ad = h
	bp = aO
bp:
	ea = m.G1
	if ea == 2 {
		goto bq
	}
	bq = aO
br:
	eh = m.G1
	if eh != 0 {
		goto bs
	}
	gq = *(*int64)(unsafe.Add(a, uint32(ad+12)))
	aw = 3
	br = base.B2i32(9218868437227405311 < uint64(gq&9223372036854775807))
bt:
	ei = m.G1
	bs = 0
	if br&base.B2i32(ei == bs) == bs {
		goto bu
	}
	bw = aw
bv:
	eo = m.G1
	if eo == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ey = m.G1
	if ey == 1 {
		o = c
		p = h
		q = N
		r = y
		s = d
		t = G
		u = k
		v = 2
		goto a
	}
	bz = by
	goto N
bo:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ad = d8
	bp = d9
	goto bp
bx:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aw
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	by = 0
	goto n
bq:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bq = eg
	goto br
bs:
	aw = bp
	br = aO
	goto bt
bu:
	ej = m.G1
	bt = 0
	if base.B2i32(ej == bt)|base.B2i32(bq == bt) != 0 {
		goto by
	}
	bu = ad
bz:
	em = m.G1
	if em != 0 {
		goto bA
	}
	en = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	bv = en
bB:
	bw = bv
	goto bv
by:
	m.StepsLeft = b - 1
	ek = Fn8719(m, ad)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bx
	}
	bu = ek
	goto bz
bA:
	bv = aw
	goto bB
bw:
	by = bw
	goto n
P:
	if ae == 3 {
		O = ae
		H = d
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ae
	ax = E + 16
	ay = d
	goto Q
R:
	bA = 1
	m.StepsLeft = b - 1
	eB = Fn10915(m, ay, 47, bA, ax)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bA {
		o = c
		p = ax
		q = ay
		r = y
		s = d
		t = G
		u = k
		v = 3
		goto a
	}
	bB = eB
	goto S
T:
	m.StepsLeft = b - 1
	eE = Fn4545(m, y, H)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		o = c
		p = O
		q = H
		r = y
		s = d
		t = n
		u = k
		v = 4
		goto a
	}
	g = eE
	goto U
V:
	eH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f = eH
	goto W
X:
	if f == 0 {
		goto bC
	}
	if f&3 != 0 {
		goto bD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	switch eJ&31 - 4 {
	case 0:
		goto bE
	default:
		af = c
		i = f
		l = f
		goto d
	case 11:
		goto bF
	}
bC:
	af = c
	i = f
	l = f
	goto d
bD:
	af = c
	i = f
	l = f
	goto d
bE:
	aP = f
	goto Y
bF:
	bC = f + 12
	eK = *(*int32)(unsafe.Add(a, uint32(bC)))
	af = bC
	i = f
	l = eK
	goto d
Z:
	bD = 0
	eM = m.G1
	if eM == 2 {
		goto bG
	}
	P = f
bH:
	eT = m.G1
	if eT == 2 {
		goto bI
	}
	bE = bD
bJ:
	e0 = m.G1
	e1 = m.G1
	if e1 != 0 {
		goto bK
	}
	gr = *(*int64)(unsafe.Add(a, uint32(P+12)))
	bF = base.B2i32(9218868437227405311 < uint64(gr&9223372036854775807))
bL:
	if bF != 0 {
		goto bM
	}
	bG = 1
bN:
	if bG != 0 {
		goto bO
	}
	bJ = P
bP:
	e7 = m.G1
	if e7 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fi = m.G1
	if fi == 1 {
		o = c
		p = f
		q = g
		r = aP
		s = d
		t = n
		u = k
		v = 5
		goto a
	}
	bM = bL
	goto aa
bG:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	P = eS
	goto bH
bR:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bK
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = P
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bK
	bL = 0
	goto o
bI:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bE = eZ
	goto bJ
bK:
	bF = bD
	goto bL
bM:
	bG = e0
	goto bN
bO:
	e2 = m.G1
	bH = 0
	if base.B2i32(e2 == bH)|base.B2i32(bE == bH) != 0 {
		goto bS
	}
	aQ = P
bT:
	e5 = m.G1
	if e5 != 0 {
		goto bU
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	bI = e6
bV:
	bJ = bI
	goto bP
bS:
	m.StepsLeft = b - 1
	e3 = Fn8719(m, P)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bR
	}
	aQ = e3
	goto bT
bU:
	bI = aQ
	goto bV
bQ:
	bL = bJ
	goto o
ab:
	bN = c + 16
	fk = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = bN
	bP = fk
	goto ac
ad:
	az = af
	goto ae
af:
	if az != 0 {
		Q = az
		R = i
		C = d
		goto e
	}
	bQ = i & 3
	if bQ != 0 {
		Q = bQ
		R = i
		C = d
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = fn&31 - 4
	goto ag
ah:
	switch ag {
	case 0:
	default:
		Q = ag
		R = i
		C = d
		goto e
	case 11:
		goto bW
	}
	goto ai
bW:
	fp = *(*int32)(unsafe.Add(a, uint32(i+16)))
	I = fp
	goto al
aj:
	aR = 0
	fr = m.G1
	if fr == 2 {
		goto bX
	}
	ah = i
	bS = aR
bY:
	fy = m.G1
	if fy == 2 {
		goto bZ
	}
	bT = aR
b0:
	fF = m.G1
	if fF != 0 {
		goto b1
	}
	gs = *(*int64)(unsafe.Add(a, uint32(ah+12)))
	aA = 3
	bU = base.B2i32(9218868437227405311 < uint64(gs&9223372036854775807))
b2:
	fG = m.G1
	bV = 0
	if bU&base.B2i32(fG == bV) == bV {
		goto b3
	}
	bZ = aA
b4:
	fM = m.G1
	if fM == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fW = m.G1
	if fW == 1 {
		o = ag
		p = i
		q = g
		r = l
		s = d
		t = n
		u = k
		v = 6
		goto a
	}
	b2 = b1
	goto ak
bX:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	fx = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	ah = fw
	bS = fx
	goto bY
b6:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ah
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aA
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	b1 = 0
	goto p
bZ:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bT = fE
	goto b0
b1:
	aA = bS
	bU = aR
	goto b2
b3:
	fH = m.G1
	bW = 0
	if base.B2i32(fH == bW)|base.B2i32(bT == bW) != 0 {
		goto b7
	}
	bX = ah
b8:
	fK = m.G1
	if fK != 0 {
		goto b9
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	bY = fL
ca:
	bZ = bY
	goto b4
b7:
	m.StepsLeft = b - 1
	fI = Fn8719(m, ah)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto b6
	}
	bX = fI
	goto b8
b9:
	bY = aA
	goto ca
b5:
	b1 = bZ
	goto p
am:
	b3 = base.B2i32(I == 3)
	if I == 3 {
		Q = I
		R = b3
		C = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I
	aS = b3
	goto an
ao:
	b4 = 1
	m.StepsLeft = b - 1
	fZ = Fn10915(m, d, 47, b4, E)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == b4 {
		o = I
		p = aS
		q = g
		r = l
		s = d
		t = n
		u = k
		v = 7
		goto a
	}
	b5 = fZ
	goto ap
aq:
	m.StepsLeft = b - 1
	f2 = Fn4545(m, l, C)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		o = Q
		p = R
		q = g
		r = l
		s = C
		t = n
		u = k
		v = 8
		goto a
	}
	J = f2
	goto ar
as:
	if g == 0 {
		goto cb
	}
	if g&3 != 0 {
		goto cc
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if f5&31 != 14 {
		goto cd
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aT = f7
	aB = f6
	goto at
cb:
	S = J
	ai = g
	aC = l
	goto i
cc:
	S = J
	ai = g
	aC = l
	goto i
cd:
	S = J
	ai = g
	aC = l
	goto i
au:
	m.StepsLeft = b - 1
	f9 = Fn4537(m, aB, J)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		o = J
		p = aT
		q = g
		r = aB
		s = C
		t = n
		u = k
		v = 9
		goto a
	}
	b6 = f9
	goto av
aw:
	m.StepsLeft = b - 1
	gc = Fn4531(m, k, ai, S)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		o = S
		p = ai
		q = g
		r = aC
		s = C
		t = n
		u = k
		v = 10
		goto a
	}
	b7 = gc
	goto ax
ay:
	m.G0 = E + 32
	m.StepsLeft = b
	return b7
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dy, dz, dA, dB, dC, g, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, c, e, ag, bd, ca, be, bf, bg, cb, bh, bi, dO, dP, dQ int32
	var dR, dS, dT, dU, h, dV, dW, cc, ah, d, dX, cd, ce, cf, f, ai int32
	var j, aj, E, C, dY, F, ak, cg, y, al, bj, dZ, bk, bl, ch, ci int32
	var bm, J, d0, cj, bn, d1, d2, d3, d4, d5, ck, d6, d7, cl, cm, d8 int32
	var d9, ea, eb, ec, ed, ee, cn, ef, eg, co, eh, am, an, ei, ej, cp int32
	var ao, ek, cq, el, em, cr, bo, en, eo, ep, eq, er, es, et, cs, eu int32
	var ev, ew, ct, ex, z, ey, ez, cu, eA, cv, K, ap, eB, aq, eC, eD int32
	var ar, S, T, eE, eF, cw, eG, as, eH, cx, eI, cy, cz, L, at, au int32
	var av, cA, eJ, cB, G, H, k, l, aw, eK, eL, ax, eM, eN, ay, eO int32
	var az, eP, eQ, eR, eS, eT, aA, eU, eV, eW, eX, aB, cC, cD, cE, eY int32
	var eZ, e0, e1, e2, e3, e4, bp, e5, e6, bq, aC, aD, br, e7, cF, e8 int32
	var e9, aE, fa, fb, cG, cH, fc, fd, cI, fe, cJ, cK, ff, cL, cM, fg int32
	var fh, fi, fj, fk, fl, aF, fm, fn, fo, cN, fp, aG, fq, fr, aH, fs int32
	var ft, fu, fv, fw, U, fx, fy, fz, fA, fB, V, N, cO, cP, bs, fC int32
	var fD, fE, fF, fG, fH, fI, aI, fJ, fK, cQ, fL, fM, bt, D, fN, aJ int32
	var fO, cR, fP, fQ, aK, fR, fS, aL, fT, fU, cS, fV, bu, fW, fX, fY int32
	var bv, bw, bx, fZ, cT, f0, f1, f2, by, bz, bA, bB, bC, f3, f4, f5 int32
	var f6, f7, f8, W, f9, ga, gb, gc, aM, gd, cU, bD, bE, bF, ge, gf int32
	var gg, bG, gh, O, I, cV, cW, bH, aN, X, gi, bI, gj, A, aO, gk int32
	var bJ, bK, cX, cY, bL, P, gl, bM, gm, gn, gp, gq, gr, cZ, gs, gt int32
	var c0, c1, gu, gv, gw, gx, gy, gz, gA, c2, gB, gC, c3, gD, aP, aQ int32
	var gE, gF, c4, aR, gG, c5, gH, gI, c6, bN, gJ, gK, gL, gM, gN, gO int32
	var gP, c7, gQ, gR, gS, c8, gT, B, gU, gV, c9, gW, da, Q, aS, gX int32
	var aT, gY, gZ, Y, aU, Z, g0, g1, g2, aV, g3, db, g4, dc, dd, R int32
	var aW, aX, aY, g5, de, df, dg, dh, bO, aa, ab, ac, aZ, g6, di, ad int32
	var a0, g7, a1, g8, g9, bP, ha, dj, bQ, dk, dl, hb, a2, bR, bS, bT int32
	var bU, bV, bW, bX, bY, hc, hd, he, hf, hg, hh, bZ, hi, hj, hk, a3 int32
	var b0, b1, hl, hm, hn, ho, hp, hq, hr, b2, hs, dm, ht, hu, b3, hv int32
	var dn, hw, hx, do, dp, hy, hz, hA, hB, hC, hD, b4, hE, hF, hG, hH int32
	var hI, a4, a5, ae, a6, a7, a8, a9, ba, bb, hJ, dq, hK, hL, hM, hN int32
	var hO, b5, hP, hQ, hR, af, b6, dr, hS, hT, hU, hV, hW, hX, hY, b7 int32
	var hZ, h0, bc, ds, h1, dt, du, h2, h3, h4, h5, b8, h6, dv, h7, h8 int32
	var dw, dx, h9, ia, ib, ic, id, ie, b9, ig, ih, ii, ij, ik, n, o int32
	var p, q, r, s, t, u, v, w, il, im, in, io, ip, iq, i, ir int32
	var is, it int32
	_ = f0
	x = 0
	dy = m.G1
	if dy == 2 {
		goto t
	}
	c = l0
	e = l1
	ag = l2
	bd = x
	ca = x
	be = x
	bf = x
	bg = x
	cb = x
	bh = x
	bi = x
u:
	dO = m.G1
	if dO == 2 {
		goto v
	}
	h = x
w:
	dV = m.G1
	if dV == 0 {
		goto x
	}
	ah = ca
	d = cb
y:
	dX = m.G1
	if dX == 0 {
		goto z
	}
	cd = ah
	ce = bf
A:
	cf = bd
	f = cd
	ai = be
	j = ce
	aj = bg
	E = bh
	C = bi
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = m.G1
	if dY == 0 {
		goto C
	}
	y = cf
	al = ai
	bj = aj
D:
	dZ = m.G1
	if dZ == 0 {
		goto E
	}
	bm = al
	J = bj
F:
	d0 = m.G1
	cj = 0
	if base.B2i32(d0 == cj)|base.B2i32(h == cj) != 0 {
		goto G
	}
	z = E
H:
	ey = m.G1
	if ey == 0 {
		goto I
	}
	K = bm
	ap = C
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	ar = J
	S = z
	T = ap
L:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	as = ar
N:
	eH = m.G1
	if eH == 0 {
		goto O
	}
	cy = K
	cz = as
P:
	L = cy
	at = cz
	au = S
	av = T
b:
	if L != 0 {
		goto Q
	}
	cA = y + 16
R:
	eJ = m.G1
	if eJ != 0 {
		goto S
	}
	cB = cA
T:
	G = L
	H = at
	k = au
	l = av
	aw = cB
f:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	ax = aw
V:
	eM = m.G1
	if eM == 0 {
		goto W
	}
	ay = ax
X:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
	aG = ay
Z:
	fq = m.G1
	if fq == 0 {
		goto aa
	}
ab:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	aM = aG
ae:
	gd = m.G1
	if gd == 0 {
		goto af
	}
	bE = f
	bF = j
ag:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 4) != 0 {
		goto ah
	}
	bG = aM
ai:
	gh = m.G1
	if gh == 0 {
		goto aj
	}
ak:
	O = c
	I = e
	cV = bG
	cW = bE
	bH = G
	aN = bF
	X = H
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi == 0 {
		goto am
	}
	A = cV
	aO = cW
an:
	gk = m.G1
	if gk == 0 {
		goto ao
	}
	bL = aO
	P = bH
ap:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 5) != 0 {
		goto aq
	}
	B = aN
ar:
	gU = m.G1
	if gU == 0 {
		goto as
	}
	Q = bL
	aS = X
at:
	gX = m.G1
	if gX == 0 {
		goto au
	}
	Y = P
	aU = B
	Z = aS
av:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	aV = aU
ax:
	g3 = m.G1
	if g3 == 0 {
		goto ay
	}
	dc = Q
	dd = aV
az:
	R = dc
	aW = Y
	aX = dd
	aY = Z
c:
	g5 = m.G1
	if g5 != 0 {
		goto aA
	}
	de = A + 16
	if R != 0 {
		goto aB
	}
	df = de
aC:
	dg = de
	dh = df
aD:
	bO = R
	aa = aW
	ab = dg
	ac = aY
	aZ = dh
g:
	g6 = m.G1
	if g6 == 0 {
		goto aE
	}
	ad = aZ
	a0 = bO
aF:
	g7 = m.G1
	if g7 == 0 {
		goto aG
	}
	a1 = a0
aH:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(h == 7) != 0 {
		goto aI
	}
aJ:
	bP = a1
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	dk = O
	dl = I
aM:
	hb = m.G1
	if hb == 0 {
		goto aN
	}
	a2 = dk
	bR = dl
	bS = ad
	bT = bP
	bU = aa
	bV = ab
	bW = ac
	bX = k
	bY = l
aO:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 8) != 0 {
		goto aP
	}
aQ:
	hI = m.G1
	if hI == 0 {
		goto aR
	}
	a4 = a2
	a5 = bR
	ae = bS
	a6 = bT
	a7 = bU
	a8 = bV
	a9 = bW
	ba = bX
	bb = bY
d:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 9) != 0 {
		goto aS
	}
aT:
	ik = m.G1
	if ik == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 44
	dC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = dD
	e = dN
	ag = dE
	bd = dF
	ca = dG
	be = dH
	bf = dI
	bg = dJ
	cb = dK
	bh = dL
	bi = dM
	goto u
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = w
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 44
	m.StepsLeft = b
	return 0
v:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto w
x:
	dW = m.G0
	cc = dW - 32
	m.G0 = cc
	ah = base.B2i32(c <= 0)
	d = cc
	goto y
z:
	if ah != 0 {
		a2 = c
		bR = e
		bS = bd
		bT = ah
		bU = be
		bV = bf
		bW = bg
		bX = bh
		bY = bi
		goto aO
	}
	cd = e
	ce = c
	goto A
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		a4 = c
		a5 = e
		ae = F
		a6 = f
		a7 = ai
		a8 = j
		a9 = aj
		ba = E
		bb = C
		goto d
	}
	if F&3 != 0 {
		a4 = c
		a5 = e
		ae = F
		a6 = f
		a7 = ai
		a8 = j
		a9 = aj
		ba = E
		bb = C
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	cg = base.B2i32(ak&31 != 3)
	if ak&31 != 3 {
		a4 = c
		a5 = e
		ae = F
		a6 = f
		a7 = ak
		a8 = j
		a9 = cg
		ba = E
		bb = C
		goto d
	}
	y = F
	al = base.B2i32(ak&65536 == 0)
	bj = cg
	goto D
E:
	if al == 0 {
		goto aV
	}
	ch = al
	ci = bj
aW:
	G = ch
	H = ci
	k = E
	l = C
	aw = y + 16
	goto f
aX:
	bm = bl
	J = bk
	goto F
aV:
	bk = y + 96
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto aX
	}
	ch = bl
	ci = bk
	goto aW
G:
	bn = 0
	d1 = m.G1
	if d1 == 2 {
		goto aY
	}
	cl = bn
	cm = bn
aZ:
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	cn = bn
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	am = cl
	an = cm
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	ao = am
a5:
	ek = m.G1
	cq = 0
	if base.B2i32(ek == cq)|base.B2i32(cn == cq) != 0 {
		goto a6
	}
	cr = ao
a7:
	bo = cr
h:
	en = m.G1
	if en == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ex = m.G1
	if ex == 1 {
		n = c
		o = e
		p = y
		q = f
		r = bm
		s = j
		t = J
		u = E
		v = C
		w = 0
		goto a
	}
	z = ct
	goto H
aY:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = d6
	cm = d7
	goto aZ
a9:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ao
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = an
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	ct = 0
	goto i
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	cn = ee
	goto a1
a2:
	eg = m.G0
	co = eg - 16
	m.G0 = co
	eh = *(*int32)(unsafe.Add(a, _consts[49]))
	am = eh
	an = co
	goto a3
a4:
	if am == 0 {
		goto ba
	}
	ej = *(*int32)(unsafe.Add(a, _consts[50]))
	if ej == 0 {
		bo = am
		goto h
	}
	m.StepsLeft = b - 1
	cp = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cp
	ao = cp
	goto a5
ba:
	bo = 28502544
	goto h
a6:
	m.StepsLeft = b - 1
	el = Fn11228(m, ao)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto a9
	}
	cr = el
	goto a7
a8:
	m.G0 = an + 16
	ct = bo
	goto i
I:
	if z == 0 {
		goto j
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if ez != 0 {
		goto j
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if cu == 0 {
		G = cu
		H = J
		k = z
		l = C
		aw = y + 16
		goto f
	}
j:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	cv = 0
	K = cv
	ap = base.B2i32(eA&1 == cv)
	goto J
K:
	if ap != 0 {
		L = K
		at = J
		au = z
		av = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	eC = base.B2i32(aq == 0)
	if aq == 0 {
		L = K
		at = aq
		au = z
		av = eC
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)))
	ar = aq
	S = eD
	T = d + 16
	goto L
M:
	m.StepsLeft = b - 1
	eF = Fn9464(m, ar, S, T)
	a = m.M
	b = m.StepsLeft
	cw = 1
	eG = m.G1
	if eG == cw {
		n = c
		o = e
		p = y
		q = f
		r = K
		s = j
		t = ar
		u = S
		v = T
		w = cw
		goto a
	}
	as = eF
	goto N
O:
	cx = base.B2i32(as == 0)
	if as == 0 {
		L = K
		at = cx
		au = S
		av = T
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = eI
	cz = cx
	goto P
Q:
	cA = L
	goto R
S:
	cB = y
	goto T
U:
	eL = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = base.B2i32(eL == 0)
	goto V
W:
	if ax != 0 {
		aM = ax
		goto ae
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = eN
	goto X
Y:
	az = 0
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	aB = ay
	cC = az
	cD = az
	cE = az
bc:
	eY = m.G1
	if eY == 2 {
		goto bd
	}
	bp = az
be:
	e5 = m.G1
	if e5 == 0 {
		goto bf
	}
	aC = cC
	aD = cD
	br = cE
bg:
	e7 = m.G1
	cF = 0
	if base.B2i32(e7 == cF)|base.B2i32(bp == cF) != 0 {
		goto bh
	}
	aE = aB
bi:
	fa = m.G1
	fb = m.G1
	if fb != 0 {
		goto bj
	}
	cG = base.B2i32(aE == 2)
bk:
	if cG != 0 {
		goto bl
	}
	cH = 1
bm:
	if cH != 0 {
		goto bn
	}
	cK = aC
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fp = m.G1
	if fp == 1 {
		n = c
		o = e
		p = ay
		q = f
		r = G
		s = j
		t = H
		u = k
		v = l
		w = 2
		goto a
	}
	aG = cN
	goto Z
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 16
	eT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(aA)))
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = eU
	cC = eW
	cD = eX
	cE = eV
	goto bc
l:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cM
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cL
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aC
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	cN = 0
	goto k
bd:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bp = e4
	goto be
bf:
	e6 = m.G0
	bq = e6 - 16
	m.G0 = bq
	aC = 2
	aD = bq + 15
	br = bq
	goto bg
bh:
	m.StepsLeft = b - 1
	e8 = Fn10640(m, aB, aD, 4972)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cL = aB
		cM = 0
		goto l
	}
	aE = e8
	goto bi
bj:
	cG = aD
	goto bk
bl:
	cH = fa
	goto bm
bn:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bp == 1) != 0 {
		goto bq
	}
	cJ = aC
br:
	cK = cJ
	goto bo
bq:
	m.StepsLeft = b - 1
	fd = Fn9594(m, aE)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fe = m.G1
	if fe == cI {
		cL = aE
		cM = cI
		goto l
	}
	cJ = fd
	goto br
bp:
	m.G0 = br + 16
	cN = cK
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto ab
ac:
	aH = 0
	fs = m.G1
	if fs == 2 {
		goto bs
	}
	V = 25200014
	N = d
	cO = aH
	cP = aH
	bs = aH
bt:
	fC = m.G1
	if fC == 2 {
		goto bu
	}
	aI = aH
bv:
	fJ = m.G1
	if fJ == 0 {
		goto bw
	}
	bt = cO
	D = cP
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	aJ = bt
bz:
	fO = m.G1
	cR = 0
	if base.B2i32(fO == cR)|base.B2i32(aI == cR) != 0 {
		goto bA
	}
	aK = aJ
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
	aL = bs
bD:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aI == 1) != 0 {
		goto bE
	}
	bu = N
bF:
	fW = m.G1
	if fW == 0 {
		goto bG
	}
	bv = V
	bw = bu
	bx = aK
bH:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aI == 2) != 0 {
		goto bI
	}
m:
	f2 = m.G1
	if f2 == 0 {
		goto bJ
	}
n:
	gc = m.G1
	if gc == 1 {
		n = c
		o = e
		p = aG
		q = f
		r = G
		s = j
		t = H
		u = k
		v = l
		w = 3
		goto a
	}
	goto ad
bs:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(U)))
	fy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = fx
	N = fB
	cO = fy
	cP = fz
	bs = fA
	goto bt
e:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = bC
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bB
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 20
	goto n
bu:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aI = fI
	goto bv
bw:
	fK = m.G0
	cQ = fK - 16
	m.G0 = cQ
	m.StepsLeft = b - 1
	fL = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bt = base.B2i32(fM == 2)
	D = cQ
	goto bx
by:
	if bt != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	aJ = D + 8
	goto bz
bA:
	m.StepsLeft = b - 1
	fP = Fn11179(m, aJ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		by = V
		bz = N
		bA = aJ
		bB = bs
		bC = 0
		goto e
	}
	aK = fP
	goto bB
bC:
	fS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aL = fS
	goto bD
bE:
	m.StepsLeft = b - 1
	fU = Fn5107(m, 0, aK, aL, V, N)
	a = m.M
	b = m.StepsLeft
	cS = 1
	fV = m.G1
	if fV == cS {
		by = V
		bz = N
		bA = aK
		bB = aL
		bC = cS
		goto e
	}
	bu = fU
	goto bF
bG:
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bu
	fY = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = fX
	bw = fY
	bx = D + 12
	goto bH
bI:
	cT = 1
	m.StepsLeft = b - 1
	f0 = Fn11034(m, bv, bw, cT, bx)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cT {
		by = bv
		bz = bw
		bA = bx
		bB = aL
		bC = 2
		goto e
	}
	goto m
bJ:
	m.G0 = D + 16
	goto n
af:
	cU = f + 4
	bD = j - 1
	if bD != 0 {
		cf = aM
		f = cU
		ai = G
		j = bD
		aj = H
		E = k
		C = l
		goto B
	}
	bE = cU
	bF = bD
	goto ag
ah:
	m.StepsLeft = b - 1
	gf = Fn11210(m)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = c
		o = e
		p = aM
		q = bE
		r = G
		s = bF
		t = H
		u = k
		v = l
		w = 4
		goto a
	}
	bG = gf
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bG
	goto ak
am:
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	A = bI
	aO = base.B2i32(gj&1 == 0)
	goto an
ao:
	if aO == 0 {
		goto bK
	}
	cX = aO
	cY = bH
bL:
	bO = cX
	aa = cY
	ab = aN
	ac = X
	aZ = A + 16
	goto g
bM:
	bL = bK
	P = bJ
	goto ap
bK:
	bJ = A + 96
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 0 {
		goto bM
	}
	cX = bK
	cY = bJ
	goto bL
aq:
	bM = 0
	gm = m.G1
	if gm == 2 {
		goto bN
	}
	c0 = bM
	c1 = bM
bO:
	gu = m.G1
	if gu == 2 {
		goto bP
	}
	c2 = bM
bQ:
	gB = m.G1
	if gB == 0 {
		goto bR
	}
	aP = c0
	aQ = c1
bS:
	gE = m.G1
	if gE == 0 {
		goto bT
	}
	aR = aP
bU:
	gG = m.G1
	c5 = 0
	if base.B2i32(gG == c5)|base.B2i32(c2 == c5) != 0 {
		goto bV
	}
	c6 = aR
bW:
	bN = c6
o:
	gJ = m.G1
	if gJ == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gT = m.G1
	if gT == 1 {
		n = O
		o = I
		p = A
		q = bL
		r = P
		s = aN
		t = X
		u = k
		v = l
		w = 5
		goto a
	}
	B = c8
	goto ar
bN:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gt = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = gs
	c1 = gt
	goto bO
bY:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aR
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = aQ
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	c8 = 0
	goto p
bP:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	c2 = gA
	goto bQ
bR:
	gC = m.G0
	c3 = gC - 16
	m.G0 = c3
	gD = *(*int32)(unsafe.Add(a, _consts[49]))
	aP = gD
	aQ = c3
	goto bS
bT:
	if aP == 0 {
		goto bZ
	}
	gF = *(*int32)(unsafe.Add(a, _consts[50]))
	if gF == 0 {
		bN = aP
		goto o
	}
	m.StepsLeft = b - 1
	c4 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c4
	aR = c4
	goto bU
bZ:
	bN = 28502544
	goto o
bV:
	m.StepsLeft = b - 1
	gH = Fn11228(m, aR)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto bY
	}
	c6 = gH
	goto bW
bX:
	m.G0 = aQ + 16
	c8 = bN
	goto p
as:
	if B == 0 {
		goto q
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if gV != 0 {
		goto q
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if c9 == 0 {
		bO = c9
		aa = P
		ab = B
		ac = X
		aZ = A + 16
		goto g
	}
q:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	da = 0
	Q = da
	aS = base.B2i32(gW&1 == da)
	goto at
au:
	if aS != 0 {
		R = Q
		aW = P
		aX = B
		aY = aS
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	gY = base.B2i32(aT == 0)
	if aT == 0 {
		R = Q
		aW = aT
		aX = B
		aY = gY
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = aT
	aU = gZ
	Z = d + 28
	goto av
aw:
	m.StepsLeft = b - 1
	g1 = Fn9464(m, Y, aU, Z)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		n = O
		o = I
		p = A
		q = Q
		r = Y
		s = aU
		t = Z
		u = k
		v = l
		w = 6
		goto a
	}
	aV = g1
	goto ax
ay:
	db = base.B2i32(aV == 0)
	if aV == 0 {
		R = Q
		aW = Y
		aX = db
		aY = Z
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dc = g4
	dd = db
	goto az
aA:
	dg = aX
	dh = A
	goto aD
aB:
	df = R
	goto aC
aE:
	di = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	ad = di
	a0 = base.B2i32(di == 0)
	goto aF
aG:
	if a0 != 0 {
		bP = a0
		goto aK
	}
	a1 = d + 16
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10073(m, ad, 2631, a1)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		n = O
		o = I
		p = ad
		q = a1
		r = aa
		s = ab
		t = ac
		u = k
		v = l
		w = 7
		goto a
	}
	goto aJ
aL:
	dj = I + 4
	bQ = O - 1
	if bQ != 0 {
		O = bQ
		I = dj
		cV = ad
		cW = bP
		bH = aa
		aN = ab
		X = ac
		goto al
	}
	dk = bQ
	dl = dj
	goto aM
aN:
	m.G0 = d + 32
	m.StepsLeft = b
	return ag
aP:
	hd = m.G1
	if hd == 2 {
		goto b0
	}
	a3 = a2
	b0 = 1
	b1 = -1
b1:
	hl = m.G1
	if hl == 2 {
		goto b2
	}
	b2 = 0
b3:
	hs = m.G1
	dm = 0
	if base.B2i32(hs == dm)|base.B2i32(b2 == dm) != 0 {
		goto b4
	}
	b3 = a3
b5:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(b2 == 1) != 0 {
		goto b6
	}
b7:
	hx = m.G1
	if hx == 0 {
		goto b8
	}
b9:
	hH = m.G1
	if hH == 1 {
		n = a2
		o = bR
		p = bS
		q = bT
		r = bU
		s = bV
		t = bW
		u = bX
		v = bY
		w = 8
		goto a
	}
	goto aQ
b0:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	a3 = hi
	b0 = hj
	b1 = hk
	goto b1
r:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dp
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = do
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b1
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	goto b9
b2:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	b2 = hr
	goto b3
b4:
	m.StepsLeft = b - 1
	ht = Fn10881(m, a3, b0, b1)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		do = a3
		dp = 0
		goto r
	}
	b3 = ht
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5273(m, b3)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hw = m.G1
	if hw == dn {
		do = b3
		dp = dn
		goto r
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dq = 0
	hK = m.G1
	if hK == 2 {
		goto ca
	}
	af = ae
	b6 = 3
	dr = dq
cb:
	hS = m.G1
	if hS == 2 {
		goto cc
	}
	b7 = dq
cd:
	hZ = m.G1
	h0 = m.G1
	if h0 != 0 {
		goto ce
	}
	bc = base.B2i32(af != 10)
cf:
	if bc != 0 {
		goto cg
	}
	ds = 1
ch:
	if ds != 0 {
		goto ci
	}
cj:
	h4 = m.G1
	if h4 == 0 {
		goto ck
	}
	b8 = bc
cl:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(b7 == 1) != 0 {
		goto cm
	}
cn:
	h8 = m.G1
	if h8 == 0 {
		goto co
	}
cp:
	ij = m.G1
	if ij == 1 {
		n = a4
		o = a5
		p = ae
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = 9
		goto a
	}
	goto aT
ca:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(b5)))
	hQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	af = hP
	b6 = hQ
	dr = hR
	goto cb
s:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = dx
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = af
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = dw
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 12
	goto cp
cc:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	b7 = hY
	goto cd
ce:
	bc = dr
	goto cf
cg:
	ds = hZ
	goto ch
ci:
	h1 = m.G1
	dt = 0
	if base.B2i32(h1 == dt)|base.B2i32(b7 == dt) != 0 {
		goto cq
	}
cr:
	h3 = m.G1
	if h3 == 0 {
		goto cs
	}
	goto cj
cq:
	du = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, du)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		dw = bc
		dx = du
		goto s
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	h5 = Fn5143(m, af)
	a = m.M
	b = m.StepsLeft
	b8 = h5
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5142(m, af, b8, b6)
	a = m.M
	b = m.StepsLeft
	dv = 1
	h7 = m.G1
	if h7 == dv {
		dw = b8
		dx = dv
		goto s
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, do, dp, dq, dr, ds, g, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var z, c, af, P, B, bK, bL, aO, aP, dC, dD, dE, dF, dG, dH, dI int32
	var j, dJ, dK, bM, ag, h, dL, bN, bO, dM, dN, dO, dP, dQ, bP, dR int32
	var dS, Q, ah, dT, dU, dV, dW, dX, dY, dZ, aQ, d0, d1, bQ, bR, d2 int32
	var bS, d3, d4, aR, d5, ai, d6, d7, bT, d8, bU, d9, bV, bW, ea, eb int32
	var ec, ed, ee, ef, bX, eg, eh, ei, aS, ej, aT, ek, aU, el, bY, bZ int32
	var R, aj, ak, em, en, eo, ep, eq, er, al, es, et, eu, ev, aV, aW int32
	var C, am, ew, ex, ey, ez, eA, eB, eC, eD, b0, eE, eF, aX, eG, aY int32
	var eH, eI, eJ, eK, eL, eM, an, eN, eO, eP, b1, b2, eQ, o, eR, eS int32
	var aZ, eT, a0, a1, G, A, eU, b3, eV, eW, eX, eY, eZ, a2, e0, e1 int32
	var e2, S, T, ao, e3, e4, e5, e6, e7, e8, e9, a3, fa, fb, b4, fc int32
	var fd, b5, b6, fe, ff, a4, fg, ap, fh, fi, b7, fj, b8, fk, b9, ca int32
	var fl, fm, fn, fo, fp, fq, a5, fr, fs, ft, a6, fu, k, fv, fw, a7 int32
	var fx, fy, fz, fA, fB, fC, cb, fD, fE, aq, D, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, cc, fN, fO, a8, fP, a9, fQ, fR, fS, fT, fU, fV, cd int32
	var fW, fX, fY, ce, fZ, ba, f0, ar, f1, f2, f3, bb, f4, cf, bc, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, as, gd, ge, gf, gg, gh, gi, gj, bd int32
	var gk, cg, gl, gm, gn, ch, gp, be, gq, ci, gr, gs, gt, gu, gv, cj int32
	var gw, gx, gy, gz, gA, bf, gB, ck, gC, E, cl, gD, gE, gF, at, gG int32
	var au, gH, cm, av, gI, bg, H, cn, co, cp, cq, bh, cr, cs, ct, bi int32
	var cu, cv, gJ, U, bj, V, aw, W, X, bk, gK, ax, gL, gM, gN, gO int32
	var gP, ay, gQ, gR, gS, gT, az, cw, cx, cy, gU, gV, gW, gX, gY, gZ int32
	var g0, cz, g1, cA, cB, bl, e, bm, g2, bn, aA, bo, g3, cC, g4, g5 int32
	var aB, g6, g7, cD, cE, g8, g9, ha, hb, hc, hd, he, aC, hf, hg, hh int32
	var aD, hi, Y, hj, hk, hl, cF, cG, I, Z, aa, J, hm, hn, ho, hp int32
	var hq, hr, hs, ht, aE, hu, hv, hw, hx, hy, hz, hA, bp, hB, cH, hC int32
	var hD, hE, cI, hF, bq, hG, cJ, hH, hI, hJ, hK, hL, cK, hM, hN, hO int32
	var hP, hQ, br, hR, cL, hS, cM, cN, l, cO, hT, bs, bt, bu, bv, d int32
	var hU, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aF, aG, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, bw, h3, h4, h5, h6, h7, h8, h9, cZ, ia, ib int32
	var aH, ic, c0, id, ie, c1, ig, ih, ii, ij, ik, il, c2, im, in, io int32
	var ip, iq, c3, ir, bx, is, c4, it, aI, iu, by, iv, iw, ix, iy, iz int32
	var bz, iA, iB, iC, K, c5, c6, iD, iE, iF, iG, iH, iI, iJ, bA, iK int32
	var c7, aJ, aK, iL, c8, bB, iM, c9, iN, iO, da, iP, iQ, db, bC, dc int32
	var dd, iR, iS, de, iT, iU, df, bD, iV, dg, dh, iW, iX, iY, iZ, i0 int32
	var i1, bE, i2, i3, i4, i5, i6, f, i7, n, i8, p, q, r, s, t int32
	var u, v, i9, ja, jb, jc, jd, je, i, jf, jg, jh int32
	var di, ji, jj, L, N, jk, jl, jm, bF, bG, bH, bI, ab, ac, jn, jo int64
	var jp, dj, dk, dl, w, aL, dm, bJ, F, dn, jq, ad, ae, aM, aN, x int64
	var y int64
	_ = iS
	O = 0
	di = 0
	do = m.G1
	if do == 2 {
		goto y
	}
	z = l0
	c = l1
	af = l2
	P = l3
	B = l4
	bK = O
	bL = O
	aO = O
	L = di
	aP = O
	N = di
z:
	dC = m.G1
	if dC == 2 {
		goto A
	}
	j = O
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	ag = bK
	h = bL
D:
	dL = m.G1
	bN = 0
	if base.B2i32(dL == bN)|base.B2i32(j == bN) != 0 {
		goto E
	}
	aT = aO
F:
	ek = m.G1
	if ek != 0 {
		goto G
	}
	aU = base.B2i32(aT == 0)
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	R = ag
	aj = aU
	ak = aP
J:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(j == 1) != 0 {
		goto K
	}
	o = ak
L:
	eR = m.G1
	if eR == 0 {
		goto M
	}
	a1 = B
	G = R
	A = aj
	ab = L
	ac = N
N:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	k = z
P:
	fv = m.G1
	if fv == 0 {
		goto Q
	}
	a7 = a1
R:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	ba = a7
T:
	f0 = m.G1
	if f0 != 0 {
		goto U
	}
	ar = base.B2i32(0 <= ba)
V:
	f1 = m.G1
	if f1 == 0 {
		goto W
	}
	bb = ar
	dl = ab
	w = ac
X:
	f4 = m.G1
	if f4|bb == 0 {
		goto Y
	}
	bc = bb
	bJ = dl
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(j == 4) != 0 {
		goto aa
	}
	ck = k
ab:
	gC = m.G1
	if gC == 0 {
		goto ac
	}
	E = ck
	cl = bc
	F = bJ
ad:
	gD = m.G1
	if gD == 0 {
		goto ae
	}
	W = c
	X = cl
	bk = G
af:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(j == 5) != 0 {
		goto ag
	}
	Y = bk
ah:
	hj = m.G1
	if hj == 0 {
		goto ai
	}
	cF = W
	cG = Y
aj:
	I = E
	Z = cF
	aa = X
	J = cG
	ad = F
	ae = w
i:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(j == 6) != 0 {
		goto ak
	}
	cL = I
al:
	hS = m.G1
	if hS == 0 {
		goto am
	}
	cM = cL
	cN = Z
	l = aa
	cO = J
	aM = ad
	aN = ae
an:
	hT = m.G1
	if hT == 0 {
		goto ao
	}
	bu = cM
	bv = cN
	d = cO
ap:
	hU = m.G1
	if hU == 0 {
		goto aq
	}
	aF = bu
	aG = bv
ar:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(j == 7) != 0 {
		goto as
	}
	bx = aF
at:
	is = m.G1
	if is == 0 {
		goto au
	}
	aI = d
av:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(j == 8) != 0 {
		goto aw
	}
ax:
	i6 = m.G1
	if i6 == 0 {
		goto ay
	}
	f = aI
a:
	i7 = m.G1
	if i7 == 0 {
		goto az
	}
aA:
	n = f
b:
	i8 = m.G1
	if i8 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 52
	ds = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ji = *(*int64)(unsafe.Add(a, uint32(g)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+40))
	jj = *(*int64)(unsafe.Add(a, uint32(g)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = dt
	c = dB
	af = du
	P = dv
	B = dw
	bK = dx
	bL = dy
	aO = dz
	L = ji
	aP = dA
	N = jj
	goto z
c:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = v
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = y
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 52
	m.StepsLeft = b
	return 0
A:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	j = dI
	goto B
C:
	dK = m.G0
	bM = dK - 288
	m.G0 = bM
	ag = 0
	h = bM
	goto D
E:
	bO = 0
	dM = m.G1
	if dM == 2 {
		goto aC
	}
	Q = z
	ah = c
aD:
	dT = m.G1
	if dT == 2 {
		goto aE
	}
	aQ = bO
aF:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto aG
	}
	bQ = 1
aH:
	if bQ != 0 {
		goto aI
	}
	bR = 1
aJ:
	if bR != 0 {
		goto aK
	}
	ai = Q
aL:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aQ == 1) != 0 {
		goto aM
	}
	bU = ai
aN:
	d9 = m.G1
	if d9 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ej = m.G1
	if ej == 1 {
		p = z
		q = c
		r = B
		s = ag
		t = aO
		x = L
		u = aP
		y = N
		v = 0
		goto c
	}
	aT = aS
	goto F
aC:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bP)))
	dS = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Q = dR
	ah = dS
	goto aD
n:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bW
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = ah
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	aS = 0
	goto j
aE:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aQ = dZ
	goto aF
aG:
	bQ = bO
	goto aH
aI:
	bR = d0
	goto aJ
aK:
	d2 = m.G1
	bS = 0
	if base.B2i32(d2 == bS)|base.B2i32(aQ == bS) != 0 {
		goto aP
	}
	aR = Q
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
	ai = aR
	goto aL
aP:
	m.StepsLeft = b - 1
	d3 = Fn12577(m, Q, ah)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bV = Q
		bW = 0
		goto n
	}
	aR = d3
	goto aQ
aR:
	aS = aR
	goto j
aM:
	m.StepsLeft = b - 1
	d7 = Fn12576(m, ai, ah)
	a = m.M
	b = m.StepsLeft
	bT = 1
	d8 = m.G1
	if d8 == bT {
		bV = ai
		bW = bT
		goto n
	}
	bU = d7
	goto aN
aO:
	aS = bU
	goto j
G:
	aU = aT
	goto H
I:
	if aU != 0 {
		n = ag
		goto b
	}
	bY = -1
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if bZ&-33 != 31 {
		n = bY
		goto b
	}
	R = bY
	aj = bZ
	ak = h + 144
	goto J
K:
	en = m.G1
	if en == 2 {
		goto aS
	}
	aV = z
	aW = c
	C = ak
	am = 1
aT:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto aU
	}
	b0 = 0
aV:
	if base.B2i32(ew == 0)|base.B2i32(b0 == 0) != 0 {
		goto aW
	}
	aX = am
aX:
	eG = m.G1
	if eG == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b2 = 1
	eQ = m.G1
	if eQ == b2 {
		p = z
		q = c
		r = B
		s = R
		t = aj
		x = L
		u = ak
		y = N
		v = b2
		goto c
	}
	o = b1
	goto L
aS:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(al)))
	et = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aV = es
	aW = et
	C = eu
	am = ev
	goto aT
aZ:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	b1 = 0
	goto o
aU:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	b0 = eD
	goto aV
aW:
	m.StepsLeft = b - 1
	eE = Fn12574(m, aV, aW, C, am)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aZ
	}
	aX = eE
	goto aX
aY:
	if aX != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	if aY == 0 {
		goto d
	}
	jk = *(*int64)(unsafe.Add(a, uint32(C)))
	if jk != 1 {
		goto d
	}
	jl = *(*int64)(unsafe.Add(a, uint32(C)+8))
	jm = *(*int64)(unsafe.Add(a, _consts[52]))
	if uint64(jl) <= uint64(jm) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = aY
d:
	b1 = aX
	goto o
M:
	if o < 0 {
		n = R
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if eS&61440 != 16384 {
		goto a0
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if aZ == 0 {
		a0 = B
		bH = L
		bI = N
		goto p
	}
	if B != 0 {
		a0 = B
		bH = L
		bI = N
		goto p
	}
	bF = *(*int64)(unsafe.Add(a, uint32(h)+144))
	bG = *(*int64)(unsafe.Add(a, uint32(aZ+16)))
	eT = base.B2i32(bF != bG)
	if bF != bG {
		n = 0
		goto b
	}
	a0 = eT
	bH = bF
	bI = bG
p:
	a1 = a0
	G = -1
	A = aZ
	ab = bH
	ac = bI
	goto N
a0:
	*(*int32)(unsafe.Add(a, _consts[3])) = aj
	n = R
	goto b
O:
	b3 = 0
	eV = m.G1
	if eV == 2 {
		goto a1
	}
	S = z
	T = c
	ao = 83894272
a2:
	e3 = m.G1
	if e3 == 2 {
		goto a3
	}
	a3 = b3
a4:
	fa = m.G1
	fb = m.G1
	if fb != 0 {
		goto a5
	}
	b4 = base.B2i32(S == -2)
a6:
	if fa|b4 == 0 {
		goto a7
	}
a8:
	fd = m.G1
	b5 = 0
	if base.B2i32(fd == b5)|base.B2i32(a3 == b5) != 0 {
		goto a9
	}
	a4 = S
ba:
	fg = m.G1
	if fg == 0 {
		goto bb
	}
	ap = a4
bc:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(a3 == 1) != 0 {
		goto bd
	}
	b8 = ap
be:
	fk = m.G1
	if fk == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		p = z
		q = c
		r = a1
		s = G
		t = A
		x = ab
		u = o
		y = ac
		v = 2
		goto c
	}
	k = a6
	goto P
a1:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 12
	eZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	S = e0
	T = e1
	ao = e2
	goto a2
q:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ca
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b9
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ao
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	a6 = 0
	goto k
a3:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	a3 = e9
	goto a4
a5:
	b4 = b3
	goto a6
a7:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fc != 47 {
		ap = S
		goto bc
	}
	goto a8
a9:
	b6 = 0
	m.StepsLeft = b - 1
	fe = Fn12586(m, T, ao, b6)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		b9 = S
		ca = b6
		goto q
	}
	a4 = fe
	goto ba
bb:
	a6 = a4
	goto k
bd:
	m.StepsLeft = b - 1
	fi = Fn12560(m, ap, T, ao)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fj = m.G1
	if fj == b7 {
		b9 = ap
		ca = b7
		goto q
	}
	b8 = fi
	goto be
bf:
	a6 = b8
	goto k
Q:
	fw = base.B2i32(k < 0)
	if k < 0 {
		n = G
		goto b
	}
	a7 = fw
	goto R
S:
	fy = m.G1
	if fy == 2 {
		goto bg
	}
	aq = k
	D = h
bh:
	fF = m.G1
	fG = m.G1
	if fG == 2 {
		goto bi
	}
	cc = 0
bj:
	if base.B2i32(fF == 0)|base.B2i32(cc == 0) != 0 {
		goto bk
	}
	a8 = aq
bl:
	fP = m.G1
	if fP == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fZ = m.G1
	if fZ == 1 {
		p = k
		q = c
		r = a7
		s = G
		t = A
		x = ab
		u = o
		y = ac
		v = 3
		goto c
	}
	ba = ce
	goto T
bg:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(cb)))
	fE = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	aq = fD
	D = fE
	goto bh
bn:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aq
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = D
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	ce = 0
	goto r
bi:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cc = fM
	goto bj
bk:
	m.StepsLeft = b - 1
	fN = Fn12502(m, aq, D)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bn
	}
	a8 = fN
	goto bl
bm:
	if a8 != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a9 == 0 {
		goto e
	}
	jn = *(*int64)(unsafe.Add(a, uint32(D)))
	if jn != 1 {
		goto e
	}
	jo = *(*int64)(unsafe.Add(a, uint32(D)+8))
	jp = *(*int64)(unsafe.Add(a, _consts[52]))
	if uint64(jo) <= uint64(jp) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = a9
e:
	ce = a8
	goto r
U:
	ar = ba
	goto V
W:
	if ar != 0 {
		dj = *(*int64)(unsafe.Add(a, uint32(h)))
		dk = *(*int64)(unsafe.Add(a, uint32(h)+144))
		bb = base.B2i32(dj != dk)
		dl = dj
		w = dk
		goto X
	}
	f2 = 28757620
	f3 = *(*int32)(unsafe.Add(a, _consts[3]))
	I = k
	Z = f2
	aa = ar
	J = f3
	ad = ab
	ae = ac
	goto i
Y:
	aL = *(*int64)(unsafe.Add(a, uint32(h)+152))
	dm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cf = base.B2i32(aL == dm)
	if aL == dm {
		E = k
		cl = cf
		F = aL
		goto ad
	}
	bc = cf
	bJ = aL
	goto Z
aa:
	f6 = m.G1
	if f6 == 2 {
		goto bo
	}
	as = k
bp:
	gd = m.G1
	if gd == 2 {
		goto bq
	}
	bd = 0
br:
	gk = m.G1
	cg = 0
	if base.B2i32(gk == cg)|base.B2i32(bd == cg) != 0 {
		goto bs
	}
bt:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(bd == 1) != 0 {
		goto bu
	}
	be = as
bv:
	gq = m.G1
	if gq == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gB = m.G1
	if gB == 1 {
		p = k
		q = c
		r = bc
		s = G
		t = A
		x = bJ
		u = o
		y = w
		v = 4
		goto c
	}
	ck = bf
	goto ab
bo:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	as = gc
	goto bp
s:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ci
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + cj
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = as
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + cj
	bf = 0
	goto l
bq:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bd = gj
	goto br
bs:
	m.StepsLeft = b - 1
	Fn12604(m)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		ci = 0
		goto s
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	gn = Fn12528(m, as)
	a = m.M
	b = m.StepsLeft
	ch = 1
	gp = m.G1
	if gp == ch {
		ci = ch
		goto s
	}
	be = gn
	goto bv
bw:
	if be != 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = be
		bf = -1
		goto l
	}
	bf = 0
	goto l
ac:
	n = -2
	goto b
ae:
	dn = *(*int64)(unsafe.Add(a, uint32(af)))
	gE = base.B2i32(dn != w)
	if dn != w {
		goto bx
	}
	jq = *(*int64)(unsafe.Add(a, uint32(af+8)))
	if jq == F {
		I = E
		Z = c
		aa = gE
		J = 10
		ad = F
		ae = w
		goto i
	}
bx:
	if c&3 == 0 {
		H = c
		goto f
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gF == 0 {
		goto by
	}
	at = c + 1
	if at&3 == 0 {
		H = at
		goto f
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gG == 0 {
		U = at
		goto g
	}
	au = c + 2
	if au&3 == 0 {
		H = au
		goto f
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gH == 0 {
		U = au
		goto g
	}
	cm = 3
	av = c + cm
	if av&cm == 0 {
		H = av
		goto f
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gI == 0 {
		U = av
		goto g
	}
	bg = c + 4
	if bg&3 != 0 {
		U = bg
		goto g
	}
	H = bg
f:
	cn = H - 5
	co = H - 4
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 4
	cq = cn + cp
	bh = co + cp
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	cs = -2139062144
	if (16843008-cr|cr)&cs == cs {
		cn = cq
		co = bh
		goto bz
	}
	ct = cq
	bi = bh
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 1
	cv = ct + cu
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if gJ != 0 {
		ct = cv
		bi = bi + cu
		goto bA
	}
	U = cv
g:
	bj = U - c
bB:
	m.StepsLeft = b - 1
	V = Fn12768(m, bj+41)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto bC
	}
	aw = bj + 1
	if aw == 0 {
		goto t
	}
	if aw == 0 {
		goto t
	}
	base.MemoryCopy(m, V+33, c, aw)
t:
	W = V + 8
	X = V
	bk = aw
	goto af
by:
	bj = 0
	goto bB
bC:
	I = E
	Z = c
	aa = V
	J = 48
	ad = F
	ae = w
	goto i
ag:
	ax = 0
	gL = m.G1
	if gL == 2 {
		goto bD
	}
	az = E
	cw = ax
	cx = ax
	cy = ax
bE:
	gU = m.G1
	if gU == 2 {
		goto bF
	}
	cz = ax
bG:
	g1 = m.G1
	if g1 == 0 {
		goto bH
	}
	bl = cw
	e = cx
	bm = cy
bI:
	g2 = m.G1
	if g2 == 0 {
		goto bJ
	}
	aA = bl
	bo = bm
bK:
	g3 = m.G1
	cC = 0
	if base.B2i32(g3 == cC)|base.B2i32(cz == cC) != 0 {
		goto bL
	}
	aB = aA
bM:
	g6 = m.G1
	if g6 == 0 {
		goto bN
	}
	cD = aB
bO:
	cE = cD
bP:
	g8 = m.G1
	if g8 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hi = m.G1
	if hi == 1 {
		p = E
		q = W
		r = X
		s = bk
		t = A
		x = F
		u = o
		y = w
		v = 5
		goto c
	}
	Y = aD
	goto ah
bD:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 16
	gP = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = gQ
	cw = gS
	cx = gR
	cy = gT
	goto bE
bR:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bo
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 16
	aD = 0
	goto h
bF:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cz = g0
	goto bG
bH:
	m.StepsLeft = b - 1
	cA = Fn12767(m, 40)
	a = m.M
	b = m.StepsLeft
	cB = 0
	bl = cB
	e = cA
	bm = base.B2i32(cA == cB)
	goto bI
bJ:
	if bm != 0 {
		cE = bl
		goto bP
	}
	m.StepsLeft = b - 1
	bn = Fn12767(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bn
	if bn != 0 {
		aA = bn
		bo = e + 28
		goto bK
	}
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	aD = 0
	goto h
bL:
	m.StepsLeft = b - 1
	g4 = Fn12539(m, az, aA, 4096, 0, bo)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto bR
	}
	aB = g4
	goto bM
bN:
	if aB == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = az
		cD = e
		goto bO
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn12770(m, g7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aB
	aD = 0
	goto h
bQ:
	aD = cE
	goto h
ai:
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	if Y != 0 {
		cM = E
		cN = W
		l = X
		cO = Y
		aM = F
		aN = w
		goto an
	}
	hk = 28757620
	hl = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fn12771(m, X)
	a = m.M
	b = m.StepsLeft
	cF = hk
	cG = hl
	goto aj
ak:
	hn = m.G1
	if hn == 2 {
		goto bS
	}
	aE = I
bT:
	hu = m.G1
	if hu == 2 {
		goto bU
	}
	bp = 0
bV:
	hB = m.G1
	cH = 0
	if base.B2i32(hB == cH)|base.B2i32(bp == cH) != 0 {
		goto bW
	}
bX:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bp == 1) != 0 {
		goto bY
	}
	bq = aE
bZ:
	hG = m.G1
	if hG == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hR = m.G1
	if hR == 1 {
		p = I
		q = Z
		r = aa
		s = J
		t = A
		x = ad
		u = o
		y = ae
		v = 6
		goto c
	}
	cL = br
	goto al
bS:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	aE = ht
	goto bT
u:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = cJ
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + cK
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aE
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + cK
	br = 0
	goto m
bU:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	bp = hA
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn12604(m)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		cJ = 0
		goto u
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	hE = Fn12528(m, aE)
	a = m.M
	b = m.StepsLeft
	cI = 1
	hF = m.G1
	if hF == cI {
		cJ = cI
		goto u
	}
	bq = hE
	goto bZ
b0:
	if bq != 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = bq
		br = -1
		goto m
	}
	br = 0
	goto m
am:
	*(*int32)(unsafe.Add(a, _consts[3])) = J
	n = -1
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l+32))) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(l+24))) = aM
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aN
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bt
	bu = base.B2i32(bt == bs)
	bv = bt
	d = bs
	goto ap
aq:
	if bu != 0 {
		f = d
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	if cP == 0 {
		f = d
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	if cQ == 0 {
		f = d
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if cR == 0 {
		f = d
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	if cS == 0 {
		f = d
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	if cT == 0 {
		f = d
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	if cU == 0 {
		f = d
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	if cV == 0 {
		f = d
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	if cW == 0 {
		f = d
		goto a
	}
	cX = cW + 8
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		f = d
		goto a
	}
	aF = cY
	aG = cX
	goto ar
as:
	hW = m.G1
	if hW == 2 {
		goto b1
	}
	bw = aF
b2:
	h3 = m.G1
	if h3 == 2 {
		goto b3
	}
	cZ = 0
b4:
	ia = m.G1
	if ia == 0 {
		goto b5
	}
	aH = bw
b6:
	ic = m.G1
	c0 = 0
	if base.B2i32(ic == c0)|base.B2i32(cZ == c0) != 0 {
		goto b7
	}
	c1 = aH
b8:
	ig = m.G1
	if ig == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ir = m.G1
	if ir == 1 {
		p = aF
		q = aG
		r = l
		s = d
		t = A
		x = aM
		u = o
		y = aN
		v = 7
		goto c
	}
	bx = c3
	goto at
b1:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	bw = h2
	goto b2
ca:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	c2 = 4
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + c2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = aH
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + c2
	c3 = 0
	goto v
b3:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	cZ = h9
	goto b4
b5:
	m.StepsLeft = b - 1
	ib = Fn12487(m, bw)
	a = m.M
	b = m.StepsLeft
	aH = ib
	goto b6
b7:
	m.StepsLeft = b - 1
	id = Fn12522(m, aH)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto ca
	}
	c1 = id
	goto b8
b9:
	c3 = c1
	goto v
au:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4
	if c4 <= bx {
		f = d
		goto a
	}
	it = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = it
	goto av
aw:
	by = 0
	iv = m.G1
	if iv == 2 {
		goto cb
	}
	K = l
	c5 = by
	c6 = by
cc:
	iD = m.G1
	if iD == 2 {
		goto cd
	}
	bA = by
ce:
	iK = m.G1
	if iK == 0 {
		goto cf
	}
	aJ = c5
	aK = c6
cg:
	iL = m.G1
	if aK != 0 {
		goto ch
	}
	c8 = 1
ci:
	bB = 0
	iM = m.G1
	if base.B2i32(iM == bB)|base.B2i32(bA == bB) != 0 {
		goto cj
	}
	c9 = bB
ck:
	if c9 != 0 {
		goto cl
	}
	da = aJ
cm:
	iP = m.G1
	iQ = m.G1
	if iQ != 0 {
		goto cn
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	bC = db
	dc = base.B2i32(db == 0)
co:
	if dc != 0 {
		goto cp
	}
	dd = 1
cq:
	if dd != 0 {
		goto cr
	}
cs:
	iU = m.G1
	if iU == 0 {
		goto ct
	}
w:
	i5 = m.G1
	if i5 == 1 {
		p = bx
		q = aG
		r = l
		s = aI
		t = A
		x = aM
		u = o
		y = aN
		v = 8
		goto c
	}
	goto ax
cb:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 12
	iz = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bz)))
	iB = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	K = iA
	c5 = iC
	c6 = iB
	goto cc
x:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = dh
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = K
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = aK
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 12
	goto w
cd:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	bA = iJ
	goto ce
cf:
	c7 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aJ = c7
	aK = base.B2i32(c7 == 0)
	goto cg
ch:
	c8 = iL
	goto ci
cj:
	c9 = c8
	goto ck
cl:
	m.StepsLeft = b - 1
	iN = Fn12485(m, aJ)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		dg = aJ
		dh = 0
		goto x
	}
	da = iN
	goto cm
cn:
	bC = da
	dc = aK
	goto co
cp:
	dd = iP
	goto cq
cr:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(bA == 1) != 0 {
		goto cu
	}
cv:
	goto cs
cu:
	m.StepsLeft = b - 1
	iS = Fn12485(m, bC)
	a = m.M
	b = m.StepsLeft
	de = 1
	iT = m.G1
	if iT == de {
		dg = bC
		dh = de
		goto x
	}
	goto cv
ct:
	df = K + 4
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(df)))
	if bD == 0 {
		m.StepsLeft = b - 1
		Fn12770(m, K)
		a = m.M
		b = m.StepsLeft
		goto w
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(df))) = iV
	m.StepsLeft = b - 1
	Fn12770(m, bD)
	a = m.M
	b = m.StepsLeft
	goto cw
ay:
	*(*int32)(unsafe.Add(a, _consts[3])) = aI
	n = -1
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	goto aA
aB:
	m.G0 = h + 288
	m.StepsLeft = b
	return n
}
func Fn5965(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ca, cb, cc, cd, ce, t, cf, cg, ch, ci, cj, ck, cl, h, aW int32
	var aX, i, d, e, f, cm, cn, co, cp, cq, cr, cs, g, ct, cu, u int32
	var cv, j, c, cw, D, E, cx, aY, cy, cz, cA, cB, cC, F, cD, cE int32
	var cF, cG, G, ai, aj, ak, cH, cI, cJ, cK, cL, cM, cN, cO, aZ, a0 int32
	var cP, cQ, a1, cR, cS, cT, cU, cV, cW, cX, H, cY, cZ, c0, a2, c1 int32
	var a3, c2, a4, al, c3, I, c4, J, c5, c6, c7, c8, c9, am, da, db int32
	var dc, an, a5, a6, dd, de, df, dg, dh, di, dj, a7, dk, dl, a8, a9 int32
	var ao, w, ba, dm, ap, dn, bb, do, dp, dq, dr, ds, dt, du, dv, aq int32
	var dw, dx, dy, bc, dz, dA, bd, be, dB, bf, y, K, dC, L, bg, dD int32
	var x, N, dE, ar, dF, z, O, P, dG, dH, bh, dI, dJ, dK, dL, bi int32
	var dM, bj, bk, bl, bm, dN, Q, R, A, dO, B, dP, dQ, dR, bn, dS int32
	var S, dT, dU, bo, dV, dW, as, bp, T, dX, at, bq, dY, U, au, br int32
	var dZ, C, av, d0, d1, bs, d2, d3, d4, d5, bt, d6, bu, bv, aw, ax int32
	var d7, V, d8, bw, d9, ea, eb, ec, ed, ay, ee, ef, eg, az, aA, bx int32
	var eh, ei, ej, ek, el, em, en, by, eo, bz, aB, ep, bA, eq, er, es int32
	var et, eu, ev, ew, aC, ex, ey, ez, eA, eB, W, aD, aE, eC, eD, eE int32
	var eF, eG, eH, eI, bB, eJ, eK, aF, X, eL, eM, eN, eO, eP, eQ, eR int32
	var bC, eS, eT, bD, eU, bE, eV, eW, eX, eY, eZ, e0, e1, e2, bF, e3 int32
	var e4, e5, e6, e7, bG, aG, aH, e8, Y, Z, e9, fa, fb, fc, fd, fe int32
	var aa, ff, fg, fh, fi, ab, aI, aJ, aK, fj, fk, fl, fm, fn, fo, fp int32
	var fq, bH, bI, fr, fs, bJ, ft, fu, fv, fw, fx, fy, fz, ac, fA, fB int32
	var fC, bK, fD, bL, fE, aL, bM, bN, fF, fG, bO, bP, bQ, aM, fH, aN int32
	var bR, bS, bT, fI, aO, bU, bV, aP, fJ, bW, bX, ad, aQ, bY, bZ, b0 int32
	var fK, fL, fM, b1, fN, fO, aR, ae, af, fP, fQ, fR, fS, aS, b2, fT int32
	var fU, aT, b3, aU, b4, fV, ag, fW, ah, fX, fY, b5, fZ, f0, f1, f2 int32
	var b6, f3, b7, f4, b8, b9, f5, f6, f7, f8, k, l, n, o, p, q int32
	var r, f9, ga, gb, gc, gd, ge, v, gf, gg, gh int32
	var aV int64
	_ = fQ
	s = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	h = l0
	aW = s
	aX = s
	i = s
	d = s
	e = s
	f = s
m:
	cm = m.G1
	if cm == 2 {
		goto n
	}
	g = s
o:
	ct = m.G1
	if ct == 0 {
		goto p
	}
	j = aW
	c = aX
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	D = h
	E = j
s:
	cx = m.G1
	aY = 0
	if base.B2i32(cx == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	a3 = D
u:
	c2 = m.G1
	if c2 == 0 {
		goto b
	}
	a4 = a3
	al = E
v:
	c3 = m.G1
	if c3 != 0 {
		goto w
	}
	I = c + 12
x:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	dA = m.G1
	if dA == 0 {
		goto b
	}
	bd = I
	be = al
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	Q = bd
	R = be
	A = i
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	B = Q
E:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	dR = m.G1
	if dR == 0 {
		bo = B
		goto H
	}
	bn = B
I:
	dS = m.G1
	if dS != 0 {
		goto J
	}
	S = c + 12
K:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bo = S
H:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	bv = bo
	aw = R
	ax = A
O:
	d7 = m.G1
	if d7 != 0 {
		goto P
	}
	V = c + 12
Q:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	eB = m.G1
	if eB == 0 {
		goto b
	}
	W = V
	aD = aw
	aE = ax
T:
	eC = m.G1
	if eC == 0 {
		goto U
	}
V:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	e7 = m.G1
	if e7 == 0 {
		goto Y
	}
	bG = W
	aG = aD
	aH = aE
Z:
	e8 = m.G1
	if e8 == 0 {
		goto aa
	}
	Y = bG
	Z = aG
ab:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	bL = Y
ad:
	fE = m.G1
	if fE == 0 {
		goto b
	}
	aL = bL
	bM = Z
	bN = aH
ae:
	fF = m.G1
	if fF != 0 {
		goto af
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL+328)))
	bO = fG
ag:
	bP = bM
	bQ = bN
	aM = bO
ah:
	fH = m.G1
	if fH == 0 {
		goto ai
	}
	aO = aM
	bU = bP
	bV = bQ
	aP = d
aj:
	fJ = m.G1
	if fJ == 0 {
		goto ak
	}
	bW = aO
	bX = bU
al:
	ad = bW
	aQ = bX
	bY = bV
	bZ = e
	b0 = f
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto an
	}
	aR = bY
	ae = bZ
	af = b0
ao:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	fS = m.G1
	if fS == 0 {
		goto ar
	}
e:
	fU = m.G1
	if fU == 0 {
		goto as
	}
b:
	f8 = m.G1
	if f8 == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 28
	ce = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = cf
	aW = ck
	aX = cl
	i = cg
	d = ch
	e = ci
	f = cj
	goto m
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = r
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 28
	m.StepsLeft = b
	return
n:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	g = cs
	goto o
p:
	cu = m.G0
	u = cu - 48
	m.G0 = u
	cv = *(*int32)(unsafe.Add(a, _consts[53]))
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 2860
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 2861
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = aV
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = aV
	j = cv
	c = u
	goto q
r:
	switch h {
	case 0:
		bG = h
		aG = j
		aH = i
		goto Z
	case 1:
	case 2:
		a4 = h
		al = j
		goto v
	case 3:
		bd = h
		be = j
		goto A
	case 4:
		bv = h
		aw = j
		ax = i
		goto O
	default:
		W = h
		aD = j
		aE = i
		goto T
	}
	D = j + 668
	E = c + 12
	goto s
t:
	cy = m.G1
	if cy == 2 {
		goto av
	}
	G = D
	ai = 2862
	aj = 2863
	ak = E
aw:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto ax
	}
	aZ = 0
ay:
	if base.B2i32(cH == 0)|base.B2i32(aZ == 0) != 0 {
		goto az
	}
	a1 = G
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		k = D
		l = E
		n = i
		o = d
		p = e
		q = f
		r = 0
		goto a
	}
	a3 = a2
	goto u
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cD
	ai = cE
	aj = cF
	ak = cG
	goto aw
aC:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	a2 = 0
	goto f
ax:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aZ = cO
	goto ay
az:
	a0 = 1
	m.StepsLeft = b - 1
	cP = Fn9484(m, G, ai, aj, ak, a0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a0 {
		goto aC
	}
	a1 = cP
	goto aA
aB:
	a2 = a1
	goto f
w:
	I = a4
	goto x
y:
	J = 0
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	an = 2864
	a5 = J
	a6 = J
aE:
	dd = m.G1
	if dd == 2 {
		goto aF
	}
	a7 = J
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	ao = a5
	w = a6
	ba = J
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
	ap = an
aK:
	dn = m.G1
	bb = 0
	if base.B2i32(dn == bb)|base.B2i32(a7 == bb) != 0 {
		goto aL
	}
g:
	dp = m.G1
	if dp == 0 {
		goto aM
	}
h:
	bc = 1
	dz = m.G1
	if dz == bc {
		k = I
		l = al
		n = i
		o = d
		p = e
		q = f
		r = bc
		goto a
	}
	goto z
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	db = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = da
	a5 = dc
	a6 = db
	goto aE
aN:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	goto h
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a7 = dj
	goto aG
aH:
	dl = m.G0
	a8 = dl - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	ao = a9
	w = a8
	ba = base.B2i32(a9 == 0)
	goto aI
aJ:
	if ba != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	ap = w + 8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn9535(m, ao, 4704, ap)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aN
	}
	goto g
aM:
	m.G0 = w + 16
	goto h
B:
	bf = *(*int32)(unsafe.Add(a, _consts[55]))
	if bf == 0 {
		goto aO
	}
	x = bf
	N = i
aP:
	dE = base.B2i32(x == 0)
	if x == 0 {
		z = x
		O = dE
		P = N
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	if ar != 0 {
		z = x
		O = ar
		P = N
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x+328)))
	bk = ar
	bl = N
	bm = dF
aQ:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	Q = base.B2i32(dN&128 == 0)
	R = bk
	A = bl
	goto C
c:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if dG == 1 {
		goto aR
	}
aS:
	if z == 0 {
		goto aT
	}
	bi = z + 328
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = dM
aV:
	bk = O
	bl = P
	bm = bj
	goto aQ
aO:
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	K = 0
	dC = base.B2i32(y == K)
	if y == K {
		z = K
		O = y
		P = dC
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bg = base.B2i32(L == 0)
	if L == 0 {
		z = K
		O = L
		P = bg
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(L+12)))
	x = dD
	N = bg
	goto aP
aR:
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	bh = dH + 616
	dI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dI != 0 {
		bi = bh
		goto aU
	}
	goto aS
aT:
	dJ = *(*int32)(unsafe.Add(a, _consts[53]))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+32)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+328)))
	bj = dL
	goto aV
D:
	if Q != 0 {
		bn = Q
		goto I
	}
	B = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	Fn10759(m, 2908, B)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		k = B
		l = R
		n = A
		o = d
		p = e
		q = f
		r = 2
		goto a
	}
	goto G
J:
	S = bn
	goto K
L:
	m.StepsLeft = b - 1
	Fn10758(m, 2908, S)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		k = S
		l = R
		n = A
		o = d
		p = e
		q = f
		r = 3
		goto a
	}
	goto M
N:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dW == 0 {
		goto b
	}
	as = 0
	bp = *(*int32)(unsafe.Add(a, _consts[55]))
	if bp == as {
		goto aW
	}
	U = bp
	au = A
aX:
	if U != 0 {
		goto aY
	}
aZ:
	C = U
	av = au
i:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if d0 == 1 {
		goto a0
	}
a1:
	if C == 0 {
		goto a2
	}
	bt = C + 328
a3:
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = d6
a4:
	bP = C
	bQ = av
	aM = bu
	goto ah
aW:
	T = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	dX = base.B2i32(T == 0)
	if T == 0 {
		C = as
		av = dX
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+28)))
	bq = base.B2i32(at == 0)
	if at == 0 {
		C = as
		av = bq
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	U = dY
	au = bq
	goto aX
aY:
	br = *(*int32)(unsafe.Add(a, _consts[56]))
	dZ = base.B2i32(br == 0)
	if br == 0 {
		aL = U
		bM = dZ
		bN = au
		goto ae
	}
	goto aZ
a0:
	d1 = *(*int32)(unsafe.Add(a, _consts[53]))
	bs = d1 + 616
	d2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d2 != 0 {
		bt = bs
		goto a3
	}
	goto a1
a2:
	d3 = *(*int32)(unsafe.Add(a, _consts[53]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+32)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+328)))
	bu = d5
	goto a4
P:
	V = bv
	goto Q
R:
	bw = 0
	d9 = m.G1
	if d9 == 2 {
		goto a5
	}
	az = 2865
	aA = V
	bx = bw
a6:
	eh = m.G1
	if eh == 2 {
		goto a7
	}
	by = bw
a8:
	eo = m.G1
	if eo == 0 {
		goto a9
	}
	aB = bx
ba:
	ep = m.G1
	bA = 0
	if base.B2i32(ep == bA)|base.B2i32(by == bA) != 0 {
		goto bb
	}
d:
	eA = m.G1
	if eA == 1 {
		k = V
		l = aw
		n = ax
		o = d
		p = e
		q = f
		r = 4
		goto a
	}
	goto S
a5:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ay)))
	ef = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = ee
	aA = ef
	bx = eg
	goto a6
bc:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	goto d
a7:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	by = en
	goto a8
a9:
	bz = *(*int32)(unsafe.Add(a, _consts[58]))
	if bz == 0 {
		goto d
	}
	aB = bz
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn9535(m, aB, az, aA)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bc
	}
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto V
W:
	eE = m.G1
	if eE == 2 {
		goto bd
	}
	aF = 25296426
	X = c
be:
	eL = m.G1
	if eL == 2 {
		goto bf
	}
	bC = 0
bg:
	eS = m.G1
	if eS == 0 {
		goto bh
	}
bi:
	eU = m.G1
	bE = 0
	if base.B2i32(eU == bE)|base.B2i32(bC == bE) != 0 {
		goto bj
	}
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
bm:
	e6 = m.G1
	if e6 == 1 {
		k = W
		l = aD
		n = aE
		o = d
		p = e
		q = f
		r = 5
		goto a
	}
	goto X
bd:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aF = eJ
	X = eK
	goto be
bn:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aF
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = X
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	goto bm
bf:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bC = eR
	goto bg
bh:
	eT = m.G0
	bD = eT - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = X
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5127(m, aF, X)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bn
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Y = aG + 628
	Z = c + 12
	goto ab
ac:
	fa = m.G1
	if fa == 2 {
		goto bo
	}
	ab = Y
	aI = 2862
	aJ = 2863
	aK = Z
bp:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bq
	}
	bH = 0
br:
	if base.B2i32(fj == 0)|base.B2i32(bH == 0) != 0 {
		goto bs
	}
	bJ = ab
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fD = m.G1
	if fD == 1 {
		k = Y
		l = Z
		n = aH
		o = d
		p = e
		q = f
		r = 6
		goto a
	}
	bL = bK
	goto ad
bo:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)))
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ff
	aI = fg
	aJ = fh
	aK = fi
	goto bp
bv:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	bK = 0
	goto j
bq:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bH = fq
	goto br
bs:
	bI = 1
	m.StepsLeft = b - 1
	fr = Fn9484(m, ab, aI, aJ, aK, bI)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == bI {
		goto bv
	}
	bJ = fr
	goto bt
bu:
	bK = bJ
	goto j
af:
	bO = aL
	goto ag
ai:
	aN = aM + 16
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	bS = 8
	bT = bR | bS
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(bT)
	fI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = base.B2i32(fI == 0)
	bU = aN
	bV = bT
	aP = bR & bS
	goto aj
ak:
	if aO != 0 {
		goto e
	}
	bW = 4
	bX = 0
	goto al
an:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b1 = fM + ad
	fN = *(*int32)(unsafe.Add(a, uint32(b1-4)))
	fO = *(*int32)(unsafe.Add(a, uint32(b1)))
	aR = fO
	ae = fL
	af = fN
	goto ao
ap:
	m.StepsLeft = b - 1
	fQ = Fn9467(m, ae, af, aR)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		k = ad
		l = aQ
		n = aR
		o = aP
		p = ae
		q = af
		r = 7
		goto a
	}
	goto aq
ar:
	aS = aQ + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fT = base.B2i32(uint32(aS) < uint32(b2))
	if uint32(aS) < uint32(b2) {
		ad = ad + 8
		aQ = aS
		bY = fT
		bZ = ae
		b0 = af
		goto am
	}
	goto e
as:
	if aP == 0 {
		goto bw
	}
bx:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn12771(m, f7)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	aT = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b3 == aT {
		goto by
	}
	ag = b3
bz:
	if ag != 0 {
		goto bA
	}
bB:
	ah = ag
k:
	fX = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if fX == 1 {
		goto bC
	}
bD:
	if ah == 0 {
		goto bE
	}
	b6 = ah + 328
bF:
	f3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = f3
bG:
	b8 = b7
bH:
	b9 = b8 + 16
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	f6 = f5 & 65527
	*(*uint16)(unsafe.Add(a, uint32(b9))) = uint16(f6)
	goto bx
bI:
	f4 = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	b8 = f4
	goto bH
by:
	aU = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aU
	if aU == 0 {
		ah = aT
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if b4 == 0 {
		ah = aT
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	ag = fV
	goto bz
bA:
	fW = *(*int32)(unsafe.Add(a, _consts[56]))
	if fW == 0 {
		goto bI
	}
	goto bB
bC:
	fY = *(*int32)(unsafe.Add(a, _consts[53]))
	b5 = fY + 616
	fZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if fZ != 0 {
		b6 = b5
		goto bF
	}
	goto bD
bE:
	f0 = *(*int32)(unsafe.Add(a, _consts[53]))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+32)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+328)))
	b7 = f2
	goto bG
at:
	m.G0 = c + 48
	goto au
}
func Fn6625(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, g, bo, bp, bq, ao, T, U, V, br, W, X, Y int32
	var Z, c2, c3, c4, c5, c6, c7, c8, h, c9, da, bs, bt, bu, I, ap int32
	var c, aS, db, bv, dc, dd, aq, y, de, bw, bx, df, dg, dh, di, dj int32
	var by, dk, dl, ar, bz, dm, aT, dn, do, dp, dq, dr, ds, dt, du, bA int32
	var dv, dw, aU, dx, dy, dz, bB, dA, dB, dC, dD, dE, dF, bC, dG, dH int32
	var dI, bD, dJ, aa, dK, ab, dL, as, dM, dN, bE, dO, bF, dP, dQ, bG int32
	var at, dR, bH, aV, bI, bJ, au, av, aW, dS, ac, dT, dU, dV, dW, dX int32
	var J, dY, dZ, d0, d1, d2, d3, aw, ax, ay, az, K, bK, d4, d5, d6 int32
	var d7, d8, d9, ea, aX, eb, ec, bL, z, bM, ed, bN, aY, ee, bO, bP int32
	var ef, eg, aZ, eh, a0, ei, bQ, ej, bR, ek, bS, a1, el, bT, bU, em int32
	var en, eo, ep, eq, er, L, es, et, eu, bV, ev, bW, bX, aA, aB, i int32
	var ew, ex, bY, ad, ae, af, ag, ey, A, B, C, D, E, bZ, b0, b1 int32
	var a2, ah, ez, eA, eB, eC, aC, aD, aE, eD, aF, eE, eF, eG, eH, eI int32
	var ai, eJ, eK, eL, eM, eN, a3, a4, aj, b2, b3, eO, eP, eQ, eR, eS int32
	var eT, eU, b4, eV, eW, b5, N, b6, a5, eX, aG, eY, b7, eZ, e0, a6 int32
	var e1, e2, b8, a7, e3, e4, e5, e6, e7, e8, e9, ak, fa, fb, fc, b9 int32
	var fd, O, fe, ff, fg, fh, fi, fj, fk, P, j, k, l, fl, ca, fm int32
	var fn, fo, fp, fq, fr, fs, ft, aH, fu, fv, fw, fx, fy, fz, fA, fB int32
	var cb, fC, fD, cc, fE, fF, fG, fH, fI, fJ, fK, cd, fL, fM, fN, fO int32
	var fP, ce, fQ, a8, fR, cf, a9, fS, cg, fT, fU, fV, fW, fX, ch, fY int32
	var fZ, aI, ci, f0, ba, f1, f2, f3, f4, f5, f6, f7, f8, cj, f9, ga int32
	var bb, gb, gc, gd, ck, ge, gf, gg, gh, gi, gj, cl, gk, gl, gm, cm int32
	var gn, al, gp, am, gq, aJ, gr, gs, gt, cn, gu, gv, co, gw, bc, cp int32
	var cq, aK, aL, gx, an, gy, gz, gA, gB, gC, Q, gD, gE, gF, gG, gH int32
	var gI, aM, aN, aO, aP, R, cr, gJ, gK, gL, gM, gN, gO, gP, bd, gQ int32
	var gR, cs, F, ct, gS, cu, be, gT, cv, cw, gU, gV, bf, gW, bg, gX int32
	var cx, gY, cy, gZ, cz, bh, g0, cA, cB, g1, g2, g3, g4, g5, g6, S int32
	var g7, g8, g9, cC, ha, cD, cE, G, hb, bi, bj, aQ, hc, cF, bk, cG int32
	var hd, aR, he, bl, bm, hf, bn, hg, cH, H, hh, n, o, p, q, r int32
	var s, t, u, v, w, x, hi, hj, hk, hl, hm, hn, f, ho, hp, hq int32
	var cI, hr, cJ, hs int64
	d = 0
	cK = m.G1
	if cK == 2 {
		goto r
	}
	g = l0
	bo = d
	bp = d
	bq = d
	ao = d
	T = d
	U = d
	V = d
	br = d
	W = d
	X = d
	Y = d
	Z = d
s:
	c2 = m.G1
	if c2 == 2 {
		goto t
	}
	h = d
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	I = bo
	ap = bp
	c = bq
	aS = br
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	aq = ap
	y = ao
y:
	de = m.G1
	bw = 0
	if base.B2i32(de == bw)|base.B2i32(h == bw) != 0 {
		goto z
	}
	aa = aq
A:
	dK = m.G1
	if dK != 0 {
		goto B
	}
	ab = base.B2i32(aa == 2)
C:
	dL = m.G1
	if dL == 0 {
		goto D
	}
	as = I
E:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bF = as
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	at = bF
I:
	dR = m.G1
	if dR == 0 {
		goto J
	}
	au = aa
	av = y
	aW = ab
K:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	bW = au
M:
	bX = at
	aA = av
	aB = aW
	i = bW
N:
	ew = m.G1
	if ew == 0 {
		goto O
	}
	ad = bX
	ae = i
	af = aA
	ag = aB
c:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
Q:
	bZ = ad
	b0 = ae
	b1 = af
	a2 = ag
	ah = U
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = m.G1
	if ez == 0 {
		goto S
	}
	aC = bZ
	aD = b0
	aE = b1
T:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	O = aD
V:
	fe = m.G1
	if fe == 0 {
		goto W
	}
	P = aC
	j = O
	k = aE
	l = a2
X:
	fl = m.G1
	if l != 0 {
		goto Y
	}
	ca = 1
Z:
	if ca != 0 {
		goto aa
	}
	a9 = ah
ab:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	al = P
ad:
	gp = m.G1
	if gp != 0 {
		goto ae
	}
	am = base.B2i32(al == 2)
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	aJ = al
ah:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	cn = aJ
aj:
	gu = m.G1
	if gu == 0 {
		goto ak
	}
	co = cn
al:
	gw = m.G1
	if gw == 0 {
		goto am
	}
	aK = co
	aL = j
an:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cD = aK
ap:
	cE = aL
	G = cD
aq:
	hb = m.G1
	if hb == 0 {
		goto ar
	}
	bj = G
	aQ = cE
d:
	hc = m.G1
	if k != 0 {
		goto as
	}
	cF = 1
at:
	if cF == 0 {
		bl = aQ
		bm = k
		goto e
	}
	bk = bj
	cG = aQ
au:
	hd = m.G1
	if hd == 0 {
		goto av
	}
	bl = cG
	bm = k
e:
	hf = m.G1
	if hf == 0 {
		goto aw
	}
ax:
	bn = bl
f:
	hg = m.G1
	if hg != 0 {
		goto ay
	}
	cH = -1
az:
	H = cH
b:
	hh = m.G1
	if hh == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 52
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cP
	bo = c1
	bp = cQ
	bq = cR
	ao = cS
	T = cT
	U = cU
	V = cV
	br = cW
	W = cX
	X = cY
	Y = cZ
	Z = c0
	goto s
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = x
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 52
	m.StepsLeft = b
	return 0
t:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	h = c8
	goto u
v:
	da = m.G0
	bs = da - 4112
	m.G0 = bs
	bt = g + 24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	I = bu
	ap = base.B2i32(bu == 0)
	c = bs
	aS = bt
	goto w
x:
	if ap != 0 {
		ad = I
		ae = ap
		af = ao
		ag = T
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bv != 0 {
		ad = I
		ae = bv
		af = ao
		ag = T
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = dd
	y = dc
	goto y
z:
	bx = 0
	df = m.G1
	if df == 2 {
		goto aB
	}
	ar = aq
	bz = bx
aC:
	dm = m.G1
	if dm != 0 {
		goto aD
	}
	aT = 2
aE:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aF
	}
	bA = bx
aG:
	if base.B2i32(dn == 0)|base.B2i32(bA == 0) != 0 {
		goto aH
	}
	aU = ar
aI:
	dx = m.G1
	if dx == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
		n = I
		o = aq
		p = y
		q = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 0
		goto a
	}
	aa = bD
	goto A
aK:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aT
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	bD = 0
	goto g
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	dl = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ar = dk
	bz = dl
	goto aC
aD:
	aT = bz
	goto aE
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bA = du
	goto aG
aH:
	m.StepsLeft = b - 1
	dv = Fn5144(m, ar, 27882368)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aK
	}
	aU = dv
	goto aI
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if dy != 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bB = dz
aM:
	bD = bB
	goto g
aL:
	bB = aT
	goto aM
B:
	ab = T
	goto C
D:
	if ab != 0 {
		at = I
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	as = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	dN = Fn10246(m, 3344, as)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dO = m.G1
	if dO == bE {
		n = as
		o = aa
		p = y
		q = ab
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = bE
		goto a
	}
	bF = dN
	goto G
H:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = dQ & -3
	bX = bG
	aA = y
	aB = ab
	i = base.B2i32(bG != 0)
	goto N
J:
	bH = -1
	aV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bI = base.B2i32(aV != bH)
	if bI != 0 {
		bJ = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
		au = aV + bJ
		av = c + 12
		aW = bI
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	H = bH
	goto b
L:
	ac = 0
	dT = m.G1
	if dT == 2 {
		goto aN
	}
	aw = au
	ax = ac
	ay = av
	az = ac
	K = at
	bK = ac
aO:
	d4 = m.G1
	if d4 == 2 {
		goto aP
	}
	aX = ac
aQ:
	eb = m.G1
	if eb == 0 {
		goto aR
	}
	z = bK
	bM = ac
aS:
	ed = m.G1
	if ed == 0 {
		goto aT
	}
	aY = K
aU:
	ee = m.G1
	bO = 0
	if base.B2i32(ee == bO)|base.B2i32(aX == bO) != 0 {
		goto aV
	}
	aZ = aY
aW:
	eh = m.G1
	if eh == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aX:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aX == 1) != 0 {
		goto aY
	}
	bS = a0
aZ:
	a1 = bS
h:
	el = m.G1
	if el == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ev = m.G1
	if ev == 1 {
		n = at
		o = au
		p = av
		q = aW
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 2
		goto a
	}
	bW = bV
	goto M
aN:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aw = dY
	ax = dZ
	ay = d0
	az = d1
	K = d2
	bK = d3
	goto aO
j:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bU
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	bV = 0
	goto i
aP:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aX = ea
	goto aQ
aR:
	ec = m.G0
	bL = ec - 16
	m.G0 = bL
	z = bL
	bM = base.B2i32(K == 0)
	goto aS
aT:
	if bM != 0 {
		a0 = K
		goto aX
	}
	cI = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cI)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hr = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hr
		bN = base.I32_wrap_i64(cI) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bN
		aY = bN
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	a1 = -1
	goto h
aV:
	bP = 0
	m.StepsLeft = b - 1
	ef = Fn12500(m, aw, ax, ay, az, z, bP)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bT = aY
		bU = bP
		goto j
	}
	aZ = ef
	goto aW
aY:
	bQ = 0
	m.StepsLeft = b - 1
	ej = Fn12500(m, aw, ax, ay, az, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ek = m.G1
	if ek == bR {
		bT = a0
		bU = bR
		goto j
	}
	bS = ej
	goto aZ
a0:
	m.G0 = z + 16
	bV = a1
	goto i
O:
	ex = base.B2i32(0 < i)
	if 0 < i {
		ad = ex
		ae = i
		af = aA
		ag = aB
		goto c
	}
	bY = i + 1
	switch bY {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bY
		ae = i
		af = aA
		ag = aB
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 73
	bn = i
	goto f
P:
	A = g + 16
	B = g + 20
	C = g + 12
	D = g + 8
	E = g + 4
	goto Q
S:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = eC
	aD = eA
	aE = eB
	goto T
U:
	aF = 0
	eE = m.G1
	if eE == 2 {
		goto a1
	}
	a3 = aC
	a4 = aD
	aj = aE
	b2 = aF
	b3 = aF
a2:
	eO = m.G1
	if eO == 2 {
		goto a3
	}
	b4 = aF
a4:
	eV = m.G1
	if eV == 0 {
		goto a5
	}
	N = b2
	b6 = aF
	a5 = b3
a6:
	eX = m.G1
	if eX == 0 {
		goto a7
	}
	aG = a5
a8:
	eY = m.G1
	b7 = 0
	if base.B2i32(eY == b7)|base.B2i32(b4 == b7) != 0 {
		goto a9
	}
	a6 = aj
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	b8 = aG
bc:
	a7 = b8
k:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = m.G1
	if fd == 1 {
		n = aC
		o = aD
		p = aE
		q = a2
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 3
		goto a
	}
	O = b9
	goto V
a1:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	a3 = eJ
	a4 = eK
	aj = eL
	b2 = eN
	b3 = eM
	goto a2
be:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = N
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 20
	b9 = 0
	goto l
a3:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b4 = eU
	goto a4
a5:
	eW = m.G0
	b5 = eW - 16
	m.G0 = b5
	N = b5
	b6 = base.B2i32(0 <= aj)
	a5 = -1
	goto a6
a7:
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
		aG = N + 12
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	a7 = a5
	goto k
a9:
	m.StepsLeft = b - 1
	eZ = Fn12544(m, a3, a4, aj, aG)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto be
	}
	a6 = eZ
	goto ba
bb:
	if a6 == 0 {
		e2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
		b8 = e2
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = a6
	a7 = -1
	goto k
bd:
	m.G0 = N + 16
	b9 = a7
	goto l
W:
	if 0 <= O {
		H = O
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if ff != 0 {
		H = O
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, _consts[3]))
	if fg != 6 {
		H = O
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	fk = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = fi
	j = fh
	k = fj
	l = fk
	goto X
Y:
	ca = fl
	goto Z
aa:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 4) != 0 {
		goto bf
	}
	a8 = ah
bg:
	fR = m.G1
	if a8 != 0 {
		goto bh
	}
	cf = 1
bi:
	if cf == 0 {
		bn = j
		goto f
	}
	a9 = a8
	goto ab
bf:
	fn = m.G1
	if fn == 2 {
		goto bj
	}
	aH = P
bk:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto bl
	}
	cb = 0
bm:
	if base.B2i32(fu == 0)|base.B2i32(cb == 0) != 0 {
		goto bn
	}
	cc = aH
bo:
	fE = m.G1
	if fE == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fQ = m.G1
	if fQ == 1 {
		n = P
		o = j
		p = k
		q = l
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 4
		goto a
	}
	a8 = ce
	goto bg
bj:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aH = ft
	goto bk
bq:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cd
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = aH
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + cd
	ce = 0
	goto m
bl:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cb = fB
	goto bm
bn:
	m.StepsLeft = b - 1
	fC = Fn5144(m, aH, 27882368)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bq
	}
	cc = fC
	goto bo
bp:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cc+136))))
	ce = fF
	goto m
bh:
	cf = fR
	goto bi
ac:
	cg = 0
	fT = m.G1
	if fT == 2 {
		goto br
	}
	aI = P
	ci = cg
bs:
	f0 = m.G1
	if f0 != 0 {
		goto bt
	}
	ba = 2
bu:
	f1 = m.G1
	f2 = m.G1
	if f2 == 2 {
		goto bv
	}
	cj = cg
bw:
	if base.B2i32(f1 == 0)|base.B2i32(cj == 0) != 0 {
		goto bx
	}
	bb = aI
by:
	gb = m.G1
	if gb == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gn = m.G1
	if gn == 1 {
		n = P
		o = j
		p = k
		q = l
		r = a9
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 5
		goto a
	}
	al = cm
	goto ad
bA:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aI
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ba
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 8
	cm = 0
	goto n
br:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 8
	fX = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ch)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aI = fY
	ci = fZ
	goto bs
bt:
	ba = ci
	goto bu
bv:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cj = f8
	goto bw
bx:
	m.StepsLeft = b - 1
	f9 = Fn5144(m, aI, 27882368)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bA
	}
	bb = f9
	goto by
bz:
	gc = *(*int32)(unsafe.Add(a, uint32(bb+248)))
	if gc != 0 {
		goto bB
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bb+244)))
	ck = gd
bC:
	cm = ck
	goto n
bB:
	ck = ba
	goto bC
ae:
	am = a9
	goto af
ag:
	if am != 0 {
		co = al
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	aJ = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	gs = Fn10246(m, 3344, aJ)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = aJ
		o = j
		p = k
		q = l
		r = am
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 6
		goto a
	}
	cn = gs
	goto aj
ak:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = j
	G = base.B2i32(gv&-3 != 0)
	goto aq
am:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cp = base.B2i32(bc != -1)
	if cp != 0 {
		cq = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
		aK = bc + cq
		aL = c + 12
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	bj = -1
	aQ = cp
	goto d
ao:
	an = 0
	gy = m.G1
	if gy == 2 {
		goto bD
	}
	aM = aK
	aN = an
	aO = aL
	aP = an
	R = l
	cr = an
bE:
	gJ = m.G1
	if gJ == 2 {
		goto bF
	}
	bd = an
bG:
	gQ = m.G1
	if gQ == 0 {
		goto bH
	}
	F = cr
	ct = an
bI:
	gS = m.G1
	if gS == 0 {
		goto bJ
	}
	be = R
bK:
	gT = m.G1
	cv = 0
	if base.B2i32(gT == cv)|base.B2i32(bd == cv) != 0 {
		goto bL
	}
	bf = be
bM:
	gW = m.G1
	if gW == 0 {
		bh = bf
		goto o
	}
	bg = bf
bN:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bd == 1) != 0 {
		goto bO
	}
	cz = bg
bP:
	bh = cz
o:
	g0 = m.G1
	if g0 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		n = aK
		o = aL
		p = k
		q = l
		r = am
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 7
		goto a
	}
	cD = cC
	goto ap
bD:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 24
	gC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(Q)))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gD
	aN = gE
	aO = gF
	aP = gG
	R = gH
	cr = gI
	goto bE
q:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = cB
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	cC = 0
	goto p
bF:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	bd = gP
	goto bG
bH:
	gR = m.G0
	cs = gR - 16
	m.G0 = cs
	F = cs
	ct = base.B2i32(R == 0)
	goto bI
bJ:
	if ct != 0 {
		bg = R
		goto bN
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cJ)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		hs = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = hs
		cu = base.I32_wrap_i64(cJ) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = cu
		be = cu
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	bh = -1
	goto o
bL:
	cw = 0
	m.StepsLeft = b - 1
	gU = Fn12500(m, aM, aN, aO, aP, F, cw)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		cA = be
		cB = cw
		goto q
	}
	bf = gU
	goto bM
bO:
	cx = 0
	m.StepsLeft = b - 1
	gY = Fn12500(m, aM, aN, aO, aP, cx, cx)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gZ = m.G1
	if gZ == cy {
		cA = bg
		cB = cy
		goto q
	}
	cz = gY
	goto bP
bQ:
	m.G0 = F + 16
	cC = bh
	goto p
ar:
	bi = base.B2i32(0 < G)
	if 0 < G {
		bk = G
		cG = bi
		goto au
	}
	if G != 0 {
		bj = G
		aQ = bi
		goto d
	}
	bl = bi
	bm = 73
	goto e
as:
	cF = hc
	goto at
av:
	aR = -1
	he = base.B2i32(bk != aR)
	if bk != aR {
		bZ = he
		b0 = aR
		b1 = k
		a2 = l
		ah = am
		goto R
	}
	H = aR
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[3])) = bm
	goto ax
ay:
	cH = bn
	goto az
aA:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn6628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cJ, cK, cL, cM, cN, e, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, g, bn, bo, bp, al, T, U, V, bq, W, X, Y int32
	var Z, c1, c2, c3, c4, c5, c6, c7, h, c8, c9, br, bs, bt, I, am int32
	var c, aS, da, bu, db, dc, an, y, dd, bv, bw, de, df, dg, dh, di int32
	var bx, dj, dk, ao, by, dl, aT, dm, dn, do, dp, dq, dr, ds, dt, bz int32
	var du, dv, aU, dw, dx, dy, bA, dz, dA, dB, dC, dD, dE, bB, dF, dG int32
	var dH, bC, dI, aa, dJ, ab, dK, ap, dL, dM, bD, dN, bE, dO, dP, bF int32
	var aq, dQ, bG, aV, bH, bI, ar, as, aW, dR, ac, dS, dT, dU, dV, dW int32
	var J, dX, dY, dZ, d0, d1, d2, at, au, av, aw, K, bJ, d3, d4, d5 int32
	var d6, d7, d8, d9, aX, ea, eb, bK, z, bL, ec, bM, aY, ed, bN, bO int32
	var ee, ef, aZ, eg, a0, eh, bP, ei, bQ, ej, bR, a1, ek, bS, bT, el int32
	var em, en, eo, ep, eq, L, er, es, et, bU, eu, bV, bW, ax, ay, i int32
	var ev, ew, bX, ad, ae, af, ag, ex, A, B, C, D, E, bY, bZ, b0 int32
	var a2, ah, ey, ez, eA, eB, az, aA, aB, eC, b1, eD, eE, eF, eG, eH int32
	var aC, eI, eJ, eK, eL, a3, a4, a5, b2, eM, eN, eO, eP, eQ, eR, eS int32
	var b3, eT, eU, N, a6, aD, aE, eV, b4, b5, eW, eX, aF, eY, b6, eZ int32
	var b7, e0, e1, e2, e3, e4, e5, aG, e6, e7, e8, b8, e9, O, fa, fb int32
	var fc, fd, fe, ff, fg, P, j, k, l, fh, b9, fi, fj, fk, fl, fm int32
	var fn, fo, fp, aH, fq, fr, fs, ft, fu, fv, fw, fx, ca, fy, fz, cb int32
	var fA, fB, fC, fD, fE, fF, fG, cc, fH, fI, fJ, fK, fL, cd, fM, a7 int32
	var fN, ce, a8, fO, cf, fP, fQ, fR, fS, fT, cg, fU, fV, aI, ch, fW int32
	var a9, fX, fY, fZ, f0, f1, f2, f3, f4, ci, f5, f6, ba, f7, f8, f9 int32
	var cj, ga, gb, gc, gd, ge, gf, ck, gg, gh, gi, cl, gj, ai, gk, aj int32
	var gl, aJ, gm, gn, gp, cm, gq, gr, cn, gs, bb, co, cp, aK, aL, gt int32
	var ak, gu, gv, gw, gx, gy, Q, gz, gA, gB, gC, gD, gE, aM, aN, aO int32
	var aP, R, cq, gF, gG, gH, gI, gJ, gK, gL, bc, gM, gN, cr, F, cs int32
	var gO, ct, bd, gP, cu, cv, gQ, gR, be, gS, bf, gT, cw, gU, cx, gV int32
	var cy, bg, gW, cz, cA, gX, gY, gZ, g0, g1, g2, S, g3, g4, g5, cB int32
	var g6, cC, cD, G, g7, bh, bi, aQ, g8, cE, bj, cF, g9, aR, ha, bk int32
	var bl, hb, bm, hc, cG, H, hd, n, o, p, q, r, s, t, u, v int32
	var w, x, he, hf, hg, hh, hi, hj, f, hk, hl, hm int32
	var cH, hn, cI, ho int64
	d = 0
	cJ = m.G1
	if cJ == 2 {
		goto q
	}
	g = l0
	bn = d
	bo = d
	bp = d
	al = d
	T = d
	U = d
	V = d
	bq = d
	W = d
	X = d
	Y = d
	Z = d
r:
	c1 = m.G1
	if c1 == 2 {
		goto s
	}
	h = d
t:
	c8 = m.G1
	if c8 == 0 {
		goto u
	}
	I = bn
	am = bo
	c = bp
	aS = bq
v:
	da = m.G1
	if da == 0 {
		goto w
	}
	an = am
	y = al
x:
	dd = m.G1
	bv = 0
	if base.B2i32(dd == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	aa = an
z:
	dJ = m.G1
	if dJ != 0 {
		goto A
	}
	ab = base.B2i32(aa == 2)
B:
	dK = m.G1
	if dK == 0 {
		goto C
	}
	ap = I
D:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bE = ap
F:
	dO = m.G1
	if dO == 0 {
		goto G
	}
	aq = bE
H:
	dQ = m.G1
	if dQ == 0 {
		goto I
	}
	ar = aa
	as = y
	aW = ab
J:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	bV = ar
L:
	bW = aq
	ax = as
	ay = aW
	i = bV
M:
	ev = m.G1
	if ev == 0 {
		goto N
	}
	ad = bW
	ae = i
	af = ax
	ag = ay
c:
	ex = m.G1
	if ex == 0 {
		goto O
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
P:
	bY = ad
	bZ = ae
	b0 = af
	a2 = ag
	ah = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto R
	}
	az = bY
	aA = bZ
	aB = b0
S:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	O = aA
U:
	fa = m.G1
	if fa == 0 {
		goto V
	}
	P = az
	j = O
	k = aB
	l = a2
W:
	fh = m.G1
	if l != 0 {
		goto X
	}
	b9 = 1
Y:
	if b9 != 0 {
		goto Z
	}
	a8 = ah
aa:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
	ai = P
ac:
	gk = m.G1
	if gk != 0 {
		goto ad
	}
	aj = base.B2i32(ai == 2)
ae:
	gl = m.G1
	if gl == 0 {
		goto af
	}
	aJ = ai
ag:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	cm = aJ
ai:
	gq = m.G1
	if gq == 0 {
		goto aj
	}
	cn = cm
ak:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	aK = cn
	aL = j
am:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	cC = aK
ao:
	cD = aL
	G = cC
ap:
	g7 = m.G1
	if g7 == 0 {
		goto aq
	}
	bi = G
	aQ = cD
d:
	g8 = m.G1
	if k != 0 {
		goto ar
	}
	cE = 1
as:
	if cE == 0 {
		bk = aQ
		bl = k
		goto e
	}
	bj = bi
	cF = aQ
at:
	g9 = m.G1
	if g9 == 0 {
		goto au
	}
	bk = cF
	bl = k
e:
	hb = m.G1
	if hb == 0 {
		goto av
	}
aw:
	bm = bk
f:
	hc = m.G1
	if hc != 0 {
		goto ax
	}
	cG = -1
ay:
	H = cG
b:
	hd = m.G1
	if hd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 52
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cO
	bn = c0
	bo = cP
	bp = cQ
	al = cR
	T = cS
	U = cT
	V = cU
	bq = cV
	W = cW
	X = cX
	Y = cY
	Z = cZ
	goto r
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = x
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 52
	m.StepsLeft = b
	return 0
s:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	h = c7
	goto t
u:
	c9 = m.G0
	br = c9 - 4112
	m.G0 = br
	bs = g + 24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	am = base.B2i32(bt == 0)
	c = br
	aS = bs
	goto v
w:
	if am != 0 {
		ad = I
		ae = am
		af = al
		ag = T
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu != 0 {
		ad = I
		ae = bu
		af = al
		ag = T
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	an = dc
	y = db
	goto x
y:
	bw = 0
	de = m.G1
	if de == 2 {
		goto aA
	}
	ao = an
	by = bw
aB:
	dl = m.G1
	if dl != 0 {
		goto aC
	}
	aT = 2
aD:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	bz = bw
aF:
	if base.B2i32(dm == 0)|base.B2i32(bz == 0) != 0 {
		goto aG
	}
	aU = ao
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dI = m.G1
	if dI == 1 {
		n = I
		o = an
		p = y
		q = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 0
		goto a
	}
	aa = bC
	goto z
aJ:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bC = 0
	goto g
aA:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bx)))
	dk = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ao = dj
	by = dk
	goto aB
aC:
	aT = by
	goto aD
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bz = dt
	goto aF
aG:
	m.StepsLeft = b - 1
	du = Fn5144(m, ao, 27882368)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aJ
	}
	aU = du
	goto aH
aI:
	dx = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if dx != 0 {
		goto aK
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bA = dy
aL:
	bC = bA
	goto g
aK:
	bA = aT
	goto aL
A:
	ab = T
	goto B
C:
	if ab != 0 {
		aq = I
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ap = c + 12
	goto D
E:
	m.StepsLeft = b - 1
	dM = Fn10246(m, 3344, ap)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dN = m.G1
	if dN == bD {
		n = ap
		o = aa
		p = y
		q = ab
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = bD
		goto a
	}
	bE = dM
	goto F
G:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = dP & -3
	bW = bF
	ax = y
	ay = ab
	i = base.B2i32(bF != 0)
	goto M
I:
	bG = -1
	aV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bH = base.B2i32(aV != bG)
	if bH != 0 {
		bI = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
		ar = aV + bI
		as = c + 12
		aW = bH
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	H = bG
	goto b
K:
	ac = 0
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	at = ar
	au = as
	av = ac
	aw = ac
	K = aq
	bJ = ac
aN:
	d3 = m.G1
	if d3 == 2 {
		goto aO
	}
	aX = ac
aP:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	z = bJ
	bL = ac
aR:
	ec = m.G1
	if ec == 0 {
		goto aS
	}
	aY = K
aT:
	ed = m.G1
	bN = 0
	if base.B2i32(ed == bN)|base.B2i32(aX == bN) != 0 {
		goto aU
	}
	aZ = aY
aV:
	eg = m.G1
	if eg == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aW:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(aX == 1) != 0 {
		goto aX
	}
	bR = a0
aY:
	a1 = bR
h:
	ek = m.G1
	if ek == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eu = m.G1
	if eu == 1 {
		n = aq
		o = ar
		p = as
		q = aW
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 2
		goto a
	}
	bV = bU
	goto L
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	at = dX
	au = dY
	av = dZ
	aw = d0
	K = d1
	bJ = d2
	goto aN
j:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bT
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	bU = 0
	goto i
aO:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aX = d9
	goto aP
aQ:
	eb = m.G0
	bK = eb - 16
	m.G0 = bK
	z = bK
	bL = base.B2i32(K == 0)
	goto aR
aS:
	if bL != 0 {
		a0 = K
		goto aW
	}
	cH = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cH)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hn = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hn
		bM = base.I32_wrap_i64(cH) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bM
		aY = bM
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	a1 = -1
	goto h
aU:
	bO = 0
	m.StepsLeft = b - 1
	ee = Fn12500(m, at, au, av, aw, z, bO)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bS = aY
		bT = bO
		goto j
	}
	aZ = ee
	goto aV
aX:
	bP = 0
	m.StepsLeft = b - 1
	ei = Fn12500(m, at, au, av, aw, bP, bP)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ej = m.G1
	if ej == bQ {
		bS = a0
		bT = bQ
		goto j
	}
	bR = ei
	goto aY
aZ:
	m.G0 = z + 16
	bU = a1
	goto i
N:
	ew = base.B2i32(0 < i)
	if 0 < i {
		ad = ew
		ae = i
		af = ax
		ag = ay
		goto c
	}
	bX = i + 1
	switch bX {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bX
		ae = i
		af = ax
		ag = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 73
	bm = i
	goto f
O:
	A = g + 20
	B = g + 16
	C = g + 12
	D = g + 8
	E = g + 4
	goto P
R:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	az = eB
	aA = ez
	aB = eA
	goto S
T:
	b1 = 0
	eD = m.G1
	if eD == 2 {
		goto a0
	}
	a3 = az
	a4 = aA
	a5 = aB
	b2 = b1
a1:
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	b3 = b1
a3:
	eT = m.G1
	if eT == 0 {
		goto a4
	}
	a6 = a4
	aD = a5
	aE = b2
a5:
	eV = m.G1
	b4 = 0
	if base.B2i32(eV == b4)|base.B2i32(b3 == b4) != 0 {
		goto a6
	}
	aF = aD
a7:
	eY = m.G1
	if eY == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e9 = m.G1
	if e9 == 1 {
		n = az
		o = aA
		p = aB
		q = a2
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 3
		goto a
	}
	O = b8
	goto U
a0:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	a3 = eI
	a4 = eJ
	a5 = eK
	b2 = eL
	goto a1
a9:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = a3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	b8 = 0
	goto k
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	b3 = eS
	goto a3
a4:
	eU = m.G0
	N = eU - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a4
	a6 = N + 8
	aD = N + 4
	aE = N
	goto a5
a6:
	b5 = 1
	m.StepsLeft = b - 1
	eW = Fn12538(m, a3, a6, b5, aD)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == b5 {
		goto a9
	}
	aF = eW
	goto a7
a8:
	if aF != 0 {
		goto ba
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b7 = eZ
bb:
	m.G0 = aE + 16
	b8 = b7
	goto k
ba:
	if aF == 76 {
		goto bc
	}
	b6 = aF
bd:
	*(*int32)(unsafe.Add(a, _consts[3])) = b6
	b7 = -1
	goto bb
bc:
	b6 = 8
	goto bd
V:
	if 0 <= O {
		H = O
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if fb != 0 {
		H = O
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	if fc != 6 {
		H = O
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	ff = *(*int32)(unsafe.Add(a, _consts[3]))
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = fe
	j = fd
	k = ff
	l = fg
	goto W
X:
	b9 = fh
	goto Y
Z:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 4) != 0 {
		goto be
	}
	a7 = ah
bf:
	fN = m.G1
	if a7 != 0 {
		goto bg
	}
	ce = 1
bh:
	if ce == 0 {
		bm = j
		goto f
	}
	a8 = a7
	goto aa
be:
	fj = m.G1
	if fj == 2 {
		goto bi
	}
	aH = P
bj:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bk
	}
	ca = 0
bl:
	if base.B2i32(fq == 0)|base.B2i32(ca == 0) != 0 {
		goto bm
	}
	cb = aH
bn:
	fA = m.G1
	if fA == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fM = m.G1
	if fM == 1 {
		n = P
		o = j
		p = k
		q = l
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 4
		goto a
	}
	a7 = cd
	goto bf
bi:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aH = fp
	goto bj
bp:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + cc
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aH
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cc
	cd = 0
	goto l
bk:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	ca = fx
	goto bl
bm:
	m.StepsLeft = b - 1
	fy = Fn5144(m, aH, 27882368)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bp
	}
	cb = fy
	goto bn
bo:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cb+136))))
	cd = fB
	goto l
bg:
	ce = fN
	goto bh
ab:
	cf = 0
	fP = m.G1
	if fP == 2 {
		goto bq
	}
	aI = P
	ch = cf
br:
	fW = m.G1
	if fW != 0 {
		goto bs
	}
	a9 = 2
bt:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bu
	}
	ci = cf
bv:
	if base.B2i32(fX == 0)|base.B2i32(ci == 0) != 0 {
		goto bw
	}
	ba = aI
bx:
	f7 = m.G1
	if f7 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gj = m.G1
	if gj == 1 {
		n = P
		o = j
		p = k
		q = l
		r = a8
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 5
		goto a
	}
	ai = cl
	goto ac
bz:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aI
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = a9
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	cl = 0
	goto m
bq:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cg)))
	fV = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aI = fU
	ch = fV
	goto br
bs:
	a9 = ch
	goto bt
bu:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ci = f4
	goto bv
bw:
	m.StepsLeft = b - 1
	f5 = Fn5144(m, aI, 27882368)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bz
	}
	ba = f5
	goto bx
by:
	f8 = *(*int32)(unsafe.Add(a, uint32(ba+248)))
	if f8 != 0 {
		goto bA
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ba+244)))
	cj = f9
bB:
	cl = cj
	goto m
bA:
	cj = a9
	goto bB
ad:
	aj = a8
	goto ae
af:
	if aj != 0 {
		cn = ai
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	aJ = c + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	gn = Fn10246(m, 3344, aJ)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		n = aJ
		o = j
		p = k
		q = l
		r = aj
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 6
		goto a
	}
	cm = gn
	goto ai
aj:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cD = j
	G = base.B2i32(gr&-3 != 0)
	goto ap
al:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	co = base.B2i32(bb != -1)
	if co != 0 {
		cp = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
		aK = bb + cp
		aL = c + 12
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	bi = -1
	aQ = co
	goto d
an:
	ak = 0
	gu = m.G1
	if gu == 2 {
		goto bC
	}
	aM = aK
	aN = aL
	aO = ak
	aP = ak
	R = l
	cq = ak
bD:
	gF = m.G1
	if gF == 2 {
		goto bE
	}
	bc = ak
bF:
	gM = m.G1
	if gM == 0 {
		goto bG
	}
	F = cq
	cs = ak
bH:
	gO = m.G1
	if gO == 0 {
		goto bI
	}
	bd = R
bJ:
	gP = m.G1
	cu = 0
	if base.B2i32(gP == cu)|base.B2i32(bc == cu) != 0 {
		goto bK
	}
	be = bd
bL:
	gS = m.G1
	if gS == 0 {
		bg = be
		goto n
	}
	bf = be
bM:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(bc == 1) != 0 {
		goto bN
	}
	cy = bf
bO:
	bg = cy
n:
	gW = m.G1
	if gW == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g6 = m.G1
	if g6 == 1 {
		n = aK
		o = aL
		p = k
		q = l
		r = aj
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 7
		goto a
	}
	cC = cB
	goto ao
bC:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 24
	gy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	gA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gz
	aN = gA
	aO = gB
	aP = gC
	R = gD
	cq = gE
	goto bD
p:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cA
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cB = 0
	goto o
bE:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bc = gL
	goto bF
bG:
	gN = m.G0
	cr = gN - 16
	m.G0 = cr
	F = cr
	cs = base.B2i32(R == 0)
	goto bH
bI:
	if cs != 0 {
		bf = R
		goto bM
	}
	cI = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cI)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		ho = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = ho
		ct = base.I32_wrap_i64(cI) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = ct
		bd = ct
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	bg = -1
	goto n
bK:
	cv = 0
	m.StepsLeft = b - 1
	gQ = Fn12500(m, aM, aN, aO, aP, F, cv)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cz = bd
		cA = cv
		goto p
	}
	be = gQ
	goto bL
bN:
	cw = 0
	m.StepsLeft = b - 1
	gU = Fn12500(m, aM, aN, aO, aP, cw, cw)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gV = m.G1
	if gV == cx {
		cz = bf
		cA = cx
		goto p
	}
	cy = gU
	goto bO
bP:
	m.G0 = F + 16
	cB = bg
	goto o
aq:
	bh = base.B2i32(0 < G)
	if 0 < G {
		bj = G
		cF = bh
		goto at
	}
	if G != 0 {
		bi = G
		aQ = bh
		goto d
	}
	bk = bh
	bl = 73
	goto e
ar:
	cE = g8
	goto as
au:
	aR = -1
	ha = base.B2i32(bj != aR)
	if bj != aR {
		bY = ha
		bZ = aR
		b0 = k
		a2 = l
		ah = aj
		goto Q
	}
	H = aR
	goto b
av:
	*(*int32)(unsafe.Add(a, _consts[3])) = bl
	goto aw
ax:
	cG = bm
	goto ay
az:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn6645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, du, dv, dw, dx, dy, i, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, J, bT, al, bU, a4, a5, X, a6, a7, am, an, ao, dL int32
	var dM, dN, dO, dP, dQ, dR, o, dS, bV, bW, a8, j, dT, bX, Y, dU int32
	var dV, dW, dX, dY, Z, dZ, d0, d1, d2, d3, ap, bY, bZ, b0, b1, d4 int32
	var d5, d6, d7, d8, d9, ea, aq, eb, ec, b2, b3, b4, a9, ed, ee, aa int32
	var ab, ac, ar, ef, b5, as, eg, b6, eh, ei, ad, ej, b7, P, b8, ek int32
	var b9, at, el, em, ca, en, Q, eo, ba, ep, au, eq, er, bb, es, et int32
	var cb, eu, bc, bd, be, bf, ev, ew, ex, ey, ez, eA, ae, eB, eC, eD int32
	var cc, eE, c, eF, cd, eG, ce, eH, av, R, p, q, eI, eJ, aw, eK int32
	var bg, eL, eM, eN, eO, eP, ax, eQ, eR, eS, eT, bh, ay, cf, cg, eU int32
	var eV, eW, eX, eY, eZ, e0, ch, e1, e2, bi, ci, bj, bk, e3, cj, ck int32
	var e4, e5, cl, e6, e7, e8, e9, fa, fb, fc, az, fd, fe, ff, cm, cn int32
	var fg, bl, fh, co, cp, cq, cr, cs, f, ct, fi, r, s, t, L, aA int32
	var S, l, fj, af, fk, fl, fm, fn, fo, aB, fp, fq, fr, fs, K, cu int32
	var cv, cw, ft, fu, fv, fw, fx, fy, fz, bm, fA, aC, fB, cx, aD, bn int32
	var bo, fC, cy, cz, bp, aE, fD, cA, bq, fE, cB, fF, fG, br, fH, fI int32
	var fJ, cC, cD, bs, fK, cE, fL, cF, cG, cH, fM, fN, fO, fP, fQ, fR int32
	var aF, fS, fT, fU, fV, fW, bt, fX, ag, fY, cI, fZ, f0, f1, bu, f2 int32
	var cJ, f3, cK, g, aG, f4, f5, aH, f6, f7, cL, cM, bv, aI, f8, f9 int32
	var ga, ah, gb, cN, bw, cO, aJ, bx, gc, gd, ge, by, gf, aK, gg, bz int32
	var gh, gi, gj, gk, gl, aL, gm, gn, gp, gq, h, bA, bB, cP, gr, gs int32
	var gt, gu, gv, gw, gx, ai, gy, aj, gz, gA, aM, aN, cQ, cR, gB, cS int32
	var gC, gD, gE, cT, T, gF, gG, gH, cU, gI, bC, gJ, U, ak, gK, gL int32
	var gM, cV, cW, gN, gO, bD, gP, gQ, gR, aO, aP, aQ, gS, gT, gU, gV int32
	var gW, gX, aR, gY, gZ, g0, cX, g1, u, cY, cZ, g2, aS, g3, g4, g5 int32
	var bE, g6, c0, g7, c1, c2, bF, bG, g8, g9, ha, aT, aU, N, hb, hc int32
	var hd, he, hf, hg, aV, hh, hi, hj, hk, aW, bH, bI, bJ, hl, hm, hn int32
	var ho, hp, hq, hr, hs, c3, c4, ht, hu, c5, hv, hw, hx, hy, hz, hA int32
	var hB, aX, hC, hD, hE, c6, hF, V, c7, hG, W, hH, hI, hJ, hK, c8 int32
	var bK, hL, c9, hM, bL, da, aY, aZ, a0, a1, hN, db, dc, dd, de, hO int32
	var df, hP, hQ, hR, hS, hT, hU, hV, dg, hW, hX, hY, hZ, h0, h1, h2 int32
	var dh, h3, h4, bM, h5, di, dj, h6, h7, h8, h9, ia, ib, ic, dk, id int32
	var ie, ig, ih, ii, ij, ik, v, w, x, y, z, A, B, C, D, E int32
	var F, G, il, im, in, io, ip, iq, k, ir, is, it int32
	var dl, iu, iv, bN, bO, iw, ix, bP, bQ, d, e, iy, dm, dn, bR, do int64
	var dp, O, dq, iz, bS, dr, a2, a3, ds, dt, H, I int64
	n = 0
	dl = 0
	du = m.G1
	if du == 2 {
		goto n
	}
	J = l0
	bT = n
	al = n
	bU = n
	a4 = n
	a5 = n
	bN = dl
	bO = dl
	X = n
	a6 = n
	a7 = n
	am = n
	an = n
	ao = n
o:
	dL = m.G1
	if dL == 2 {
		goto p
	}
	o = n
q:
	dS = m.G1
	if dS == 0 {
		goto r
	}
	a8 = bT
	j = bU
s:
	dT = m.G1
	bX = 0
	if base.B2i32(dT == bX)|base.B2i32(o == bX) != 0 {
		goto t
	}
	c = a4
u:
	eF = m.G1
	if eF == 0 {
		goto v
	}
	av = a8
	R = a5
	bP = bN
	bQ = bO
	p = a6
	q = a7
w:
	eI = m.G1
	if eI == 0 {
		goto x
	}
	aw = av
y:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	bl = aw
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	cq = R
	cr = X
C:
	cs = bl
	f = cq
	ct = cr
D:
	fi = m.G1
	if fi == 0 {
		goto E
	}
	r = ct
	s = am
	t = an
F:
	L = J
	aA = cs
	S = al
	d = bP
	e = bQ
	l = ao
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
H:
	fW = m.G1
	if fW == 0 {
		goto I
	}
	bt = aA
J:
	fX = m.G1
	if fX == 0 {
		goto K
	}
	ag = bt
L:
	fY = m.G1
	if ag != 0 {
		goto M
	}
	cI = 1
N:
	if cI != 0 {
		goto O
	}
	cJ = L
P:
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	dm = 16384
	if dm <= e {
		goto R
	}
	dn = e
S:
	cK = base.I32_wrap_i64(dn)
T:
	g = cJ
	aG = cK
U:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	aH = S
W:
	f6 = m.G1
	if f6 == 0 {
		goto X
	}
	bv = aG
	aI = aH
Y:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ah = bv
aa:
	gb = m.G1
	if gb == 0 {
		goto ab
	}
	aJ = ah
	bx = aI
ac:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	by = bx
ae:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aK = aJ
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(o == 6) != 0 {
		goto ah
	}
	u = aK
ai:
	cY = 0
	if cY < u {
		goto aj
	}
	cZ = cY
ak:
	g2 = m.G1
	if g2 != 0 {
		goto al
	}
	aS = cZ
am:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bE = aS
ao:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	c1 = u
	c2 = bE
	dp = d
aq:
	bF = c1
	bG = c2
	O = dp
h:
	g8 = m.G1
	if g8 == 0 {
		goto ar
	}
	aT = bF
	aU = bG
	N = l
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(o == 8) != 0 {
		goto at
	}
	V = aT
au:
	c7 = 1
	hG = m.G1
	if hG != 0 {
		goto av
	}
	W = base.B2i32(V&c7 == 0)
aw:
	hH = m.G1
	if W|hH == 0 {
		bK = V >> (uint(c7) % 32)
		goto ax
	}
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(o == 9) != 0 {
		goto ay
	}
	c8 = V
az:
	bK = c8
ax:
	hL = m.G1
	if hL == 0 {
		goto aA
	}
	da = bK
	dr = e
aB:
	aY = g
	aZ = da
	a0 = W
	a2 = O
	a3 = dr
	a1 = N
d:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	db = aY
	dc = aZ
	dd = a0
	ds = a2
	dt = a3
	de = a1
aD:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(o == 10) != 0 {
		goto aE
	}
aF:
	ik = m.G1
	if ik == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + -64
	dy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	iu = *(*int64)(unsafe.Add(a, uint32(i)+24))
	iv = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dG = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = dz
	bT = dK
	al = dA
	bU = dB
	a4 = dC
	a5 = dD
	bN = iu
	bO = iv
	X = dE
	a6 = dF
	a7 = dG
	am = dH
	an = dI
	ao = dJ
	goto o
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = G
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = F
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - -64
	m.StepsLeft = b
	return 0
p:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	o = dR
	goto q
r:
	bV = m.G0
	bW = bV - 32
	m.G0 = bW
	a8 = bV
	j = bW
	goto s
t:
	Y = 0
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	ap = 16384
	bY = Y
	bZ = Y
	b0 = Y
	b1 = Y
aI:
	d4 = m.G1
	if d4 == 2 {
		goto aJ
	}
	aq = Y
aK:
	eb = m.G1
	if eb == 0 {
		goto aL
	}
	aa = bY
	ab = bZ
	ac = b0
	ar = b1
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
	as = ap
aO:
	eg = m.G1
	b6 = 0
	if base.B2i32(eg == b6)|base.B2i32(aq == b6) != 0 {
		goto aP
	}
	ad = aa
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	P = as
	b8 = ad
aS:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	at = b8
aU:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aq == 1) != 0 {
		goto aV
	}
	Q = at
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	ba = ab
aY:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aq == 2) != 0 {
		goto aZ
	}
	bb = P
a0:
	es = m.G1
	if es == 0 {
		goto a1
	}
a2:
	cb = Q
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		v = J
		w = a8
		x = al
		y = a4
		z = a5
		H = bN
		I = bO
		A = X
		B = a6
		C = a7
		D = am
		E = an
		F = ao
		G = 0
		goto a
	}
	c = cc
	goto u
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ap = dZ
	bY = d3
	bZ = d0
	b0 = d1
	b1 = d2
	goto aI
e:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bf
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ar
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	cc = 0
	goto i
aJ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aq = ea
	goto aK
aL:
	ec = m.G0
	b2 = ec - 16
	m.G0 = b2
	b3 = ap + 17
	b4 = 24
	if uint32(b4) < uint32(b3) {
		goto a5
	}
	a9 = b4
a6:
	m.StepsLeft = b - 1
	ed = Fn5818(m, a9)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[18]))
	aa = base.B2i32(ed == 0)
	ab = a9
	ac = b2
	ar = ee
	goto aM
a5:
	a9 = b3
	goto a6
aN:
	if aa != 0 {
		P = ap
		b8 = aa
		goto aS
	}
	m.StepsLeft = b - 1
	b5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b5
	as = b5
	goto aO
aP:
	m.StepsLeft = b - 1
	eh = Fn5664(m, as, ar, 5, ab)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bc = as
		bd = aa
		be = ab
		bf = 0
		goto e
	}
	ad = eh
	goto aQ
aR:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+16))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b7
	cb = ad
	goto a3
aT:
	m.StepsLeft = b - 1
	b9 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b9
	at = b9
	goto aU
aV:
	m.StepsLeft = b - 1
	em = Fn5664(m, at, ar, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	en = m.G1
	if en == ca {
		bc = P
		bd = at
		be = ab
		bf = ca
		goto e
	}
	Q = em
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = P
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	ba = Q + 16
	goto aY
aZ:
	au = 1
	m.StepsLeft = b - 1
	eq = Fn5866(m, au, P, au, au)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == au {
		bc = P
		bd = Q
		be = ba
		bf = 2
		goto e
	}
	bb = eq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(et)
	goto a2
a4:
	m.G0 = ac + 16
	cc = cb
	goto i
v:
	iw = *(*int64)(unsafe.Add(a, uint32(J+24)))
	cd = J + 16
	ix = *(*int64)(unsafe.Add(a, uint32(cd)))
	eG = *(*int32)(unsafe.Add(a, _consts[59]))
	ce = J + 32
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	av = eH
	R = eG
	bP = iw
	bQ = ix
	p = cd
	q = ce
	goto w
x:
	if av != 0 {
		cs = av
		f = R
		ct = X
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = eJ
	goto y
z:
	bg = 0
	eL = m.G1
	if eL == 2 {
		goto a7
	}
	bh = aw
	ay = R
	cf = bg
	cg = bg
a8:
	eU = m.G1
	if eU == 2 {
		goto a9
	}
	ch = bg
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	bj = cf
	bk = cg
bc:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(ch == cj) != 0 {
		goto bd
	}
	cl = ay
be:
	e6 = m.G1
	if e6 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cn = 1
	fg = m.G1
	if fg == cn {
		v = J
		w = aw
		x = al
		y = c
		z = R
		H = bP
		I = bQ
		A = X
		B = p
		C = q
		D = am
		E = an
		F = ao
		G = cn
		goto a
	}
	bl = cm
	goto A
a7:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	eR = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bh = eQ
	ay = eR
	cf = eT
	cg = eS
	goto a8
bg:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ck
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bh
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bj
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	cm = 0
	goto j
a9:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ch = e0
	goto ba
bb:
	e2 = m.G0
	bi = e2 - 16
	m.G0 = bi
	ci = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ci
	bj = ci
	bk = bi
	goto bc
bd:
	ck = 0
	m.StepsLeft = b - 1
	e4 = Fn10928(m, bj, bh, ay, ck)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bg
	}
	cl = e4
	goto be
bf:
	m.G0 = bk + 16
	cm = cl
	goto j
B:
	co = *(*int32)(unsafe.Add(a, _consts[60]))
	if bl != 0 {
		goto bh
	}
	cp = co
bi:
	cq = cp
	cr = co
	goto C
bh:
	cp = R
	goto bi
E:
	r = J + 48
	s = J + 4
	t = c + 12
	goto F
G:
	af = 0
	fk = m.G1
	if fk == 2 {
		goto bj
	}
	K = c
	cu = af
	cv = af
	cw = af
bk:
	ft = m.G1
	if ft == 2 {
		goto bl
	}
	bm = af
bm:
	fA = m.G1
	if fA == 0 {
		goto bn
	}
	cx = af
	aD = cu
	bn = cv
	bo = cw
bo:
	fC = m.G1
	if fC == 0 {
		goto bp
	}
	bp = aD
	aE = bo
bq:
	fD = m.G1
	if aE != 0 {
		goto br
	}
	cA = 1
bs:
	bq = 0
	fE = m.G1
	if base.B2i32(fE == bq)|base.B2i32(bm == bq) != 0 {
		goto bt
	}
	cB = bq
bu:
	if cB != 0 {
		goto bv
	}
	br = bp
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	cC = aE
by:
	cD = br
	bs = cC
bz:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(bm == 1) != 0 {
		goto bA
	}
b:
	fV = m.G1
	if fV == 1 {
		v = L
		w = aA
		x = S
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 2
		goto a
	}
	goto H
bj:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aB)))
	fq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = fp
	cu = fq
	cv = fs
	cw = fr
	goto bk
k:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = cH
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = K
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bn
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	goto b
bl:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bm = fz
	goto bm
bn:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if aC&8192 == 0 {
		goto b
	}
	if K == 0 {
		goto b
	}
	if K&3 != 0 {
		goto b
	}
	if aC&1073745920 == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cx = base.B2i32(uint32(aC&532676608) < 12582912)
	aD = aC
	bn = fB
	bo = 1
	goto bo
bp:
	if cx != 0 {
		cD = aD
		bs = bo
		goto bz
	}
	cy = 127
	cz = int32(uint32(aD)>>22) & cy
	bp = cz
	aE = base.B2i32(cz != cy)
	goto bq
br:
	cA = fD
	goto bs
bt:
	cB = cA
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn4623(m, K)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cF = bp
		cG = aE
		cH = 0
		goto k
	}
	br = fF
	goto bw
bx:
	m.StepsLeft = b - 1
	fI = Fn4630(m, br)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	cC = fJ
	goto by
bA:
	m.StepsLeft = b - 1
	Fn9544(m, K, bn, 0, bs)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fL = m.G1
	if fL == cE {
		cF = cD
		cG = bs
		cH = cE
		goto k
	}
	goto b
I:
	iy = *(*int64)(unsafe.Add(a, uint32(p)))
	bt = base.B2i32(0 <= iy)
	goto J
K:
	if bt == 0 {
		g = L
		aG = 16384
		goto U
	}
	ag = base.B2i32(e != 0)
	goto L
M:
	cI = fY
	goto N
O:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(o == 3) != 0 {
		goto bB
	}
	bu = L
bC:
	f2 = m.G1
	if f2 == 0 {
		aY = bu
		aZ = ag
		a0 = S
		a2 = d
		a3 = e
		a1 = l
		goto d
	}
	cJ = bu
	goto P
bB:
	m.StepsLeft = b - 1
	f0 = Fn9557(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		v = L
		w = ag
		x = S
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 3
		goto a
	}
	bu = f0
	goto bC
Q:
	cK = ag
	goto T
R:
	dn = dm
	goto S
V:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = f5
	goto W
X:
	if aH != 0 {
		aJ = aG
		bx = aH
		goto ac
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	cL = 1
	cM = aG<<(uint(cL)%32) | cL
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	bv = cM
	aI = f7
	goto Y
Z:
	m.StepsLeft = b - 1
	f9 = Fn10915(m, aI, f, 2, j)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		v = g
		w = bv
		x = aI
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 4
		goto a
	}
	ah = f9
	goto aa
ab:
	cN = *(*int32)(unsafe.Add(a, _consts[60]))
	bw = base.B2i32(f != cN)
	if f != cN {
		bF = ah
		bG = bw
		O = d
		goto h
	}
	cO = base.B2i32(ah != 2)
	if ah != 2 {
		bF = cO
		bG = bw
		O = d
		goto h
	}
	aY = g
	aZ = cO
	a0 = bw
	a2 = d
	a3 = e
	a1 = l
	goto d
ad:
	m.StepsLeft = b - 1
	gd = Fn9557(m, c, 16384)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		v = g
		w = aJ
		x = bx
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 5
		goto a
	}
	by = gd
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	aK = j + 8
	goto ag
ah:
	bz = 0
	gh = m.G1
	if gh == 2 {
		goto bD
	}
	h = c
	bA = 3348
	bB = aK
	cP = bz
bE:
	gr = m.G1
	if gr == 2 {
		goto bF
	}
	ai = bz
bG:
	gy = m.G1
	if gy != 0 {
		goto bH
	}
	aj = base.B2i32(h == 0)
bI:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto bJ
	}
	if aj != 0 {
		U = h
		ak = aj
		goto f
	}
	if h&3 != 0 {
		U = h
		ak = aj
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM&2048 != 0 {
		U = h
		ak = aM
		goto f
	}
	aN = aM
	cQ = base.B2i32(aM&16415 != 16389)
bK:
	if cQ != 0 {
		goto bL
	}
	cR = 1
bM:
	if cR != 0 {
		goto bN
	}
	T = aN
bO:
	gF = m.G1
	if gF == 0 {
		goto bP
	}
bQ:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ai == 1) != 0 {
		goto bR
	}
	bC = h
bS:
	gJ = m.G1
	if gJ == 0 {
		goto bT
	}
	U = bC
	ak = T
f:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(ai == 2) != 0 {
		goto bU
	}
bV:
	gM = m.G1
	if gM == 0 {
		goto bW
	}
	cV = U
	cW = ak
bX:
	gN = m.G1
	if gN == 0 {
		goto bY
	}
	bD = cV
bZ:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(ai == 3) != 0 {
		goto b0
	}
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g1 = m.G1
	if g1 == 1 {
		v = g
		w = aK
		x = by
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 6
		goto a
	}
	u = cX
	goto ai
bD:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aL)))
	gn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	h = gm
	bA = gn
	bB = gp
	cP = gq
	goto bE
c:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aQ
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	cX = 0
	goto l
bF:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	ai = gx
	goto bG
bH:
	aj = cP
	goto bI
bJ:
	aN = aj
	cQ = bz
	goto bK
bL:
	cR = gz
	goto bM
bN:
	gB = m.G1
	cS = 0
	if base.B2i32(gB == cS)|base.B2i32(ai == cS) != 0 {
		goto b3
	}
b4:
	gD = m.G1
	if gD != 0 {
		goto b5
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = gE
b6:
	T = cT
	goto bO
b3:
	m.StepsLeft = b - 1
	Fn9598(m, h)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		aO = h
		aP = aN
		aQ = 0
		goto c
	}
	goto b4
b5:
	cT = aN
	goto b6
bP:
	if T&524288 != 0 {
		cV = h
		cW = T
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T | 524288
	goto bQ
bR:
	m.StepsLeft = b - 1
	gH = Fn5317(m, bA, bB, 3325, h)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gI = m.G1
	if gI == cU {
		aO = h
		aP = T
		aQ = cU
		goto c
	}
	bC = gH
	goto bS
bT:
	cX = bC
	goto l
bU:
	m.StepsLeft = b - 1
	Fn5243(m, U)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aO = U
		aP = ak
		aQ = 2
		goto c
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	gO = *(*int32)(unsafe.Add(a, _consts[61]))
	bD = gO
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5099(m, bD, 25250925, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aO = bD
		aP = cW
		aQ = 3
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cZ = u
	goto ak
al:
	aS = by
	goto am
an:
	m.StepsLeft = b - 1
	g4 = Fn9557(m, c, aS)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		v = g
		w = u
		x = aS
		y = c
		z = f
		H = d
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		G = 7
		goto a
	}
	bE = g4
	goto ao
ap:
	if u < 0 {
		aY = g
		aZ = u
		a0 = bE
		a2 = d
		a3 = e
		a1 = l
		goto d
	}
	c0 = base.B2i32(u == 0)
	if u == 0 {
		db = g
		dc = u
		dd = c0
		ds = d
		dt = e
		de = l
		goto aD
	}
	bR = 0
	g7 = base.B2i32(d < bR)
	if d < bR {
		goto b7
	}
	do = base.I64_extend_i32_u(u)
b8:
	c1 = g7
	c2 = c0
	dp = d + do
	goto aq
b7:
	do = bR
	goto b8
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	ha = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = g9
	aU = ha
	N = j + 8
	goto as
at:
	hc = m.G1
	if hc == 2 {
		goto b9
	}
	aW = aT
	bH = aU
	bI = 1
	bJ = N
ca:
	hl = m.G1
	hm = m.G1
	if hm == 2 {
		goto cb
	}
	c3 = 0
cc:
	if base.B2i32(hl == 0)|base.B2i32(c3 == 0) != 0 {
		goto cd
	}
	c5 = aW
ce:
	hv = m.G1
	if hv == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hF = m.G1
	if hF == 1 {
		v = g
		w = aT
		x = aU
		y = c
		z = f
		H = O
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		G = 8
		goto a
	}
	V = c6
	goto au
b9:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aV)))
	hi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = hh
	bH = hi
	bI = hj
	bJ = hk
	goto ca
cg:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bJ
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	c6 = 0
	goto m
cb:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	c3 = hs
	goto cc
cd:
	c4 = 1
	m.StepsLeft = b - 1
	ht = Fn10948(m, aW, bH, bI, bJ, c4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == c4 {
		goto cg
	}
	c5 = ht
	goto ce
cf:
	c6 = c5
	goto m
av:
	W = aU
	goto aw
ay:
	m.StepsLeft = b - 1
	hJ = Fn7484(m, V)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		v = g
		w = V
		x = W
		y = c
		z = f
		H = O
		I = e
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		G = 9
		goto a
	}
	c8 = hJ
	goto az
aA:
	dq = base.I64_extend_i32_s(bK)
	iz = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dq + iz
	bS = e - dq
	c9 = *(*int32)(unsafe.Add(a, _consts[60]))
	hM = base.B2i32(f != c9)
	if f != c9 {
		L = g
		aA = hM
		S = W
		d = O
		e = bS
		l = N
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL != 0 {
		L = g
		aA = bL
		S = W
		d = O
		e = bS
		l = N
		goto g
	}
	da = bL
	dr = bS
	goto aB
aC:
	m.G0 = j + 32
	m.StepsLeft = b
	return 2
aE:
	df = 0
	hP = m.G1
	if hP == 2 {
		goto ch
	}
	dg = df
ci:
	hW = m.G1
	if hW == 2 {
		goto cj
	}
	dh = df
ck:
	h3 = m.G1
	if h3 == 0 {
		goto cl
	}
	bM = dg
cm:
	h5 = m.G1
	di = 0
	if base.B2i32(h5 == di)|base.B2i32(dh == di) != 0 {
		goto cn
	}
co:
	h7 = m.G1
	if h7 == 0 {
		goto cp
	}
cq:
	ij = m.G1
	if ij == 1 {
		v = db
		w = dc
		x = dd
		y = c
		z = f
		H = ds
		I = dt
		A = r
		B = p
		C = q
		D = s
		E = t
		F = de
		G = 10
		goto a
	}
	goto aF
ch:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	dg = hV
	goto ci
cr:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = dj
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dk = 4
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + dk
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = bM
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + dk
	goto cq
cj:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dh = h2
	goto ck
cl:
	h4 = *(*int32)(unsafe.Add(a, _consts[63]))
	bM = h4
	goto cm
cn:
	dj = 0
	m.StepsLeft = b - 1
	Fn5099(m, bM, 25293222, dj)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cb, cc, cd, ce, cf, r, cg, ch, ci, cj, ck, cl, d, e, n int32
	var aA, bj, G, cm, cn, co, cp, cq, cr, cs, f, ct, cu, bk, c, cv int32
	var bl, H, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, aB, bm, bn, bo int32
	var cF, cG, cH, cI, cJ, cK, cL, aC, cM, cN, aD, aE, cO, bp, aF, bq int32
	var br, bs, cP, bt, u, aG, v, J, aH, K, cQ, cR, bu, cS, cT, cU int32
	var bv, bw, aI, L, aJ, cV, N, aK, aL, cW, bx, cX, cY, by, cZ, bz int32
	var aM, c0, aN, bA, c1, bB, O, c2, bC, bD, bE, bF, c3, c4, c5, c6 int32
	var c7, c8, P, c9, da, db, w, dc, Q, dd, R, x, de, df, bG, dg int32
	var S, dh, di, T, U, dj, dk, dl, bH, dm, V, W, bI, s, o, dn int32
	var do, dp, X, dq, dr, ds, dt, du, Y, dv, dw, dx, dy, aO, bJ, bK int32
	var bL, dz, dA, dB, dC, dD, dE, dF, aP, dG, dH, aQ, aR, dI, bM, aS int32
	var bN, bO, bP, dJ, bQ, y, aT, z, Z, aU, aa, dK, dL, bR, dM, dN int32
	var dO, bS, bT, aV, ab, aW, dP, ac, aX, aY, dQ, bU, dR, dS, bV, dT int32
	var bW, aZ, dU, a0, bX, dV, bY, ad, dW, bZ, b0, b1, b2, dX, dY, dZ int32
	var d0, d1, d2, ae, d3, d4, d5, A, d6, af, d7, ag, B, d8, d9, ea int32
	var ah, eb, ec, ai, aj, ed, ee, ef, b3, eg, a1, C, ak, eh, b4, ei int32
	var b5, a2, a3, a4, ej, ek, al, el, em, en, b6, a5, a6, a7, eo, ep int32
	var am, eq, er, es, a8, an, D, E, et, eu, ao, ev, ew, ex, b7, a9 int32
	var ba, bb, ey, ez, ap, eA, eB, eC, b8, bc, bd, be, eD, eE, aq, eF int32
	var eG, eH, ar, as, bf, bg, eI, eJ, bh, bi, eK, eL, eM, g, h, i int32
	var j, k, l, eN, eO, eP, eQ, eR, eS, t, eT, eU, eV int32
	var p, q, at, au, av, aw, ax, ay, az, b9, ca int64
	F = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	d = l0
	e = l1
	n = l2
	aA = F
	bj = F
	G = F
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	f = F
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	c = bj
o:
	cv = m.G1
	bl = 0
	if base.B2i32(cv == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
	Q = aA
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	R = Q
	x = G
s:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	S = R
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	T = S
	U = x
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bH = T
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	s = bH
	o = U
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	af = n
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	ag = af
	B = s
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ah = ag
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	ai = ah
	aj = B
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	b3 = d
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	b5 = b3
	a2 = ai
	a3 = aj
	a4 = o
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	al = b5
Q:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	b6 = al
	a5 = a2
	a6 = a3
	a7 = a4
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	am = b6
W:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	a8 = am
	an = a5
	D = a6
	E = a7
f:
	et = m.G1
	if et == 0 {
		goto aa
	}
	ao = a8
ab:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	ex = m.G1
	if ex == 0 {
		goto ae
	}
	b7 = ao
	a9 = an
	ba = D
	bb = E
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	ap = b7
ah:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	b8 = ap
	bc = a9
	bd = ba
	be = bb
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	aq = b8
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	eH = m.G1
	if eH == 0 {
		goto aq
	}
	ar = aq
	as = bc
	bf = bd
	bg = be
g:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	bh = ar
	bi = e
as:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eM = m.G1
	if eM == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = cg
	e = cl
	n = ch
	aA = ci
	bj = cj
	G = ck
	goto k
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = l
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	m.StepsLeft = b
	return
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	f = cs
	goto m
n:
	cu = m.G0
	bk = cu + -64
	m.G0 = bk
	c = bk
	goto o
p:
	H = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	aB = d
	bm = H
	bn = H
	bo = H
ax:
	cF = m.G1
	if cF == 2 {
		goto ay
	}
	aC = H
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	aD = bm
	aE = bo
aB:
	cO = m.G1
	if aE != 0 {
		goto aC
	}
	bp = 1
aD:
	if bp == 0 {
		O = aD
		goto d
	}
	aF = aB
	bq = aD
	br = bn
	bs = aE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto aF
	}
	v = aF
	J = bq
	aH = br
	K = bs
aG:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
aI:
	cR = m.G1
	bu = 0
	if base.B2i32(cR == bu)|base.B2i32(aC == bu) != 0 {
		goto aJ
	}
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	aI = J
	L = aH
	aJ = K
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	aL = aI
aQ:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(aC == 1) != 0 {
		goto aR
	}
aS:
	cY = m.G1
	if cY == 0 {
		goto aT
	}
	by = aL
aU:
	cZ = m.G1
	if cZ == 0 {
		goto aV
	}
	bB = by
aW:
	O = bB
d:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		g = d
		h = e
		i = n
		j = aA
		k = G
		l = 0
		goto a
	}
	Q = w
	goto q
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aB = cB
	bm = cC
	bn = cE
	bo = cD
	goto ax
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bF
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bD
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	w = 0
	goto b
ay:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = cL
	goto az
aA:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cN & 128
	goto aB
aC:
	bp = cO
	goto aD
aF:
	bt = 0
	u = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if u == 2 {
		O = bt
		goto d
	}
	if u == 0 {
		goto aY
	}
	if u&3 != 0 {
		goto aZ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG&2048 != 0 {
		goto a0
	}
	v = u
	J = bt
	aH = aG
	K = aG&31 - 5
	goto aG
aY:
	w = 1
	goto b
aZ:
	w = 1
	goto b
a0:
	w = 1
	goto b
aH:
	switch K {
	case 0:
		O = J
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5140(m, v, 25219230)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bC = J
		bD = aH
		bE = K
		bF = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bw = bv & -2
	aI = bw
	L = bv
	aJ = bw
	goto aO
aP:
	N = aI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27762592 {
		by = N
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if aK != 0 {
		N = aK
		goto a1
	}
	aL = aK
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5139(m, aJ, 27762592)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cX = m.G1
	if cX == bx {
		bC = aL
		bD = L
		bE = aJ
		bF = bx
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bz = v + 20
	aM = 1
	if L&aM == 0 {
		goto a2
	}
	aN = bz
a3:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	c1 = base.B2i32(bA&128 == 0)
	if bA&128 == 0 {
		aF = aN
		bq = aM
		br = L
		bs = c1
		goto aE
	}
	bB = aM
	goto aW
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	aN = c0
	goto a3
aX:
	w = O
	goto b
r:
	if Q != 0 {
		b5 = d
		a2 = n
		a3 = Q
		a4 = G
		goto O
	}
	R = c + 32
	x = c + 60
	goto s
t:
	m.StepsLeft = b - 1
	df = Fn6674(m, d, R, x)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dg = m.G1
	if dg == bG {
		g = d
		h = e
		i = n
		j = R
		k = x
		l = bG
		goto a
	}
	S = df
	goto u
v:
	di = base.B2i32(S == 0)
	if S == 0 {
		b6 = d
		a5 = n
		a6 = di
		a7 = x
		goto U
	}
	T = c + 52
	U = c + 48
	goto w
x:
	m.StepsLeft = b - 1
	dk = Fn6674(m, d, T, U)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = d
		h = e
		i = n
		j = T
		k = U
		l = 2
		goto a
	}
	bH = dk
	goto y
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = W + 16
	if uint32(bI) < uint32(W) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	if uint32(V) < uint32(bI) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	s = c + 32
	o = V
	goto A
B:
	m.StepsLeft = b - 1
	Fn7514(m, s, n)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 3
		goto a
	}
	goto C
D:
	X = 0
	dq = m.G1
	if dq == 2 {
		goto a4
	}
	aO = d
	bJ = X
	bK = X
	bL = X
a5:
	dz = m.G1
	if dz == 2 {
		goto a6
	}
	aP = X
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	aQ = bJ
	aR = bL
a9:
	dI = m.G1
	if aR != 0 {
		goto ba
	}
	bM = 1
bb:
	if bM == 0 {
		ad = aQ
		goto e
	}
	aS = aO
	bN = aQ
	bO = bK
	bP = aR
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bd
	}
	z = aS
	Z = bN
	aU = bO
	aa = bP
be:
	dK = m.G1
	if dK == 0 {
		goto bf
	}
bg:
	dL = m.G1
	bR = 0
	if base.B2i32(dL == bR)|base.B2i32(aP == bR) != 0 {
		goto bh
	}
bi:
	dN = m.G1
	if dN == 0 {
		goto bj
	}
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	aV = Z
	ab = aU
	aW = aa
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aY = aV
bo:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aP == 1) != 0 {
		goto bp
	}
bq:
	dS = m.G1
	if dS == 0 {
		goto br
	}
	bV = aY
bs:
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	bY = bV
bu:
	ad = bY
e:
	dW = m.G1
	if dW == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 4
		goto a
	}
	af = A
	goto E
a4:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aO = dv
	bJ = dw
	bK = dy
	bL = dx
	goto a5
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	A = 0
	goto c
a6:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aP = dF
	goto a7
a8:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aO+8))))
	aQ = 1
	aR = dH & 128
	goto a9
ba:
	bM = dI
	goto bb
bd:
	bQ = 0
	y = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if y == 2 {
		ad = bQ
		goto e
	}
	if y == 0 {
		goto bw
	}
	if y&3 != 0 {
		goto bx
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT&2048 != 0 {
		goto by
	}
	z = y
	Z = bQ
	aU = aT
	aa = aT&31 - 5
	goto be
bw:
	A = 1
	goto c
bx:
	A = 1
	goto c
by:
	A = 1
	goto c
bf:
	switch aa {
	case 0:
		ad = Z
		goto e
	default:
	case 7:
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5140(m, z, 25219230)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bZ = Z
		b0 = aU
		b1 = aa
		b2 = 0
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bS = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bT = bS & -2
	aV = bT
	ab = bS
	aW = bT
	goto bm
bn:
	ac = aV
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 27762592 {
		bV = ac
		goto bs
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aX != 0 {
		ac = aX
		goto bz
	}
	aY = aX
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5139(m, aW, 27762592)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dR = m.G1
	if dR == bU {
		bZ = aY
		b0 = ab
		b1 = aW
		b2 = bU
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bW = z + 20
	aZ = 1
	if ab&aZ == 0 {
		goto bA
	}
	a0 = bW
bB:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a0+8))))
	dV = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		aS = a0
		bN = aZ
		bO = ab
		bP = dV
		goto bc
	}
	bY = aZ
	goto bu
bA:
	dU = *(*int32)(unsafe.Add(a, uint32(bW)))
	a0 = dU
	goto bB
bv:
	A = ad
	goto c
F:
	if af != 0 {
		b7 = d
		a9 = af
		ba = s
		bb = o
		goto af
	}
	ag = c + 60
	B = c + 56
	goto G
H:
	m.StepsLeft = b - 1
	d9 = Fn6674(m, d, ag, B)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = e
		i = ag
		j = B
		k = o
		l = 5
		goto a
	}
	ah = d9
	goto I
J:
	ec = base.B2i32(ah == 0)
	if ah == 0 {
		b8 = d
		bc = ec
		bd = B
		be = o
		goto al
	}
	ai = c + 52
	aj = c + 48
	goto K
L:
	m.StepsLeft = b - 1
	ee = Fn6674(m, d, ai, aj)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = d
		h = e
		i = ai
		j = aj
		k = o
		l = 6
		goto a
	}
	b3 = ee
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = C + 16
	if uint32(ak) < uint32(C) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	if uint32(a1) < uint32(ak) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+32))
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	at = 56
	au = 8
	av = 4278190080
	aw = 24
	ax = 16711680
	ay = 40
	az = 65280
	b9 = int64(uint64(q)>>(uint(au)%64))&av | int64(uint64(q)>>(uint(aw)%64))&ax | (int64(uint64(q)>>(uint(ay)%64))&az | int64(uint64(q)>>(uint(at)%64))) | (q&ax<<(uint(aw)%64) | q&av<<(uint(au)%64) | (q<<(uint(at)%64) | q&az<<(uint(ay)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b9
	ca = int64(uint64(p)>>(uint(au)%64))&av | int64(uint64(p)>>(uint(aw)%64))&ax | (int64(uint64(p)>>(uint(ay)%64))&az | int64(uint64(p)>>(uint(at)%64))) | (p&ax<<(uint(aw)%64) | p&av<<(uint(au)%64) | (p&az<<(uint(ay)%64) | p<<(uint(at)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ca
	eh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b4 = eh + C
	*(*int64)(unsafe.Add(a, uint32(b4))) = b9
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = ca
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return
P:
	ek = *(*int32)(unsafe.Add(a, _consts[64]))
	al = ek
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = al
		h = e
		i = a2
		j = a3
		k = a4
		l = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ep = *(*int32)(unsafe.Add(a, _consts[65]))
	am = ep
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, am, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = am
		h = e
		i = a5
		j = a6
		k = a7
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = eu
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25359074, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = ao
		h = e
		i = an
		j = D
		k = E
		l = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ez = *(*int32)(unsafe.Add(a, _consts[64]))
	ap = ez
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = ap
		h = e
		i = a9
		j = ba
		k = bb
		l = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eE = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eE
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aq
		h = e
		i = bc
		j = bd
		k = be
		l = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = eJ
	bi = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5099(m, bh, 25359074, bi)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		g = bh
		h = bi
		i = as
		j = bf
		k = bg
		l = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cb, cc, cd, ce, cf, r, cg, ch, ci, cj, ck, cl, d, e, n int32
	var aA, bj, G, cm, cn, co, cp, cq, cr, cs, f, ct, cu, bk, c, cv int32
	var bl, H, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, aB, bm, bn, bo int32
	var cF, cG, cH, cI, cJ, cK, cL, aC, cM, cN, aD, aE, cO, bp, aF, bq int32
	var br, bs, cP, bt, u, aG, v, J, aH, K, cQ, cR, bu, cS, cT, cU int32
	var bv, bw, aI, L, aJ, cV, N, aK, aL, cW, bx, cX, cY, by, cZ, bz int32
	var aM, c0, aN, bA, c1, bB, O, c2, bC, bD, bE, bF, c3, c4, c5, c6 int32
	var c7, c8, P, c9, da, db, w, dc, Q, dd, R, x, de, df, bG, dg int32
	var S, dh, di, T, U, dj, dk, dl, bH, dm, V, W, bI, s, o, dn int32
	var do, dp, X, dq, dr, ds, dt, du, Y, dv, dw, dx, dy, aO, bJ, bK int32
	var bL, dz, dA, dB, dC, dD, dE, dF, aP, dG, dH, aQ, aR, dI, bM, aS int32
	var bN, bO, bP, dJ, bQ, y, aT, z, Z, aU, aa, dK, dL, bR, dM, dN int32
	var dO, bS, bT, aV, ab, aW, dP, ac, aX, aY, dQ, bU, dR, dS, bV, dT int32
	var bW, aZ, dU, a0, bX, dV, bY, ad, dW, bZ, b0, b1, b2, dX, dY, dZ int32
	var d0, d1, d2, ae, d3, d4, d5, A, d6, af, d7, ag, B, d8, d9, ea int32
	var ah, eb, ec, ai, aj, ed, ee, ef, b3, eg, a1, C, ak, eh, b4, ei int32
	var b5, a2, a3, a4, ej, ek, al, el, em, en, b6, a5, a6, a7, eo, ep int32
	var am, eq, er, es, a8, an, D, E, et, eu, ao, ev, ew, ex, b7, a9 int32
	var ba, bb, ey, ez, ap, eA, eB, eC, b8, bc, bd, be, eD, eE, aq, eF int32
	var eG, eH, ar, as, bf, bg, eI, eJ, bh, bi, eK, eL, eM, g, h, i int32
	var j, k, l, eN, eO, eP, eQ, eR, eS, t, eT, eU, eV int32
	var p, q, at, au, av, aw, ax, ay, az, b9, ca int64
	F = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	d = l0
	e = l1
	n = l2
	aA = F
	bj = F
	G = F
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	f = F
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	c = bj
o:
	cv = m.G1
	bl = 0
	if base.B2i32(cv == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
	Q = aA
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	R = Q
	x = G
s:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	S = R
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	T = S
	U = x
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bH = T
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	s = bH
	o = U
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	af = n
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	ag = af
	B = s
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ah = ag
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	ai = ah
	aj = B
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	b3 = d
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	b5 = b3
	a2 = ai
	a3 = aj
	a4 = o
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	al = b5
Q:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	b6 = al
	a5 = a2
	a6 = a3
	a7 = a4
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	am = b6
W:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	a8 = am
	an = a5
	D = a6
	E = a7
f:
	et = m.G1
	if et == 0 {
		goto aa
	}
	ao = a8
ab:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	ex = m.G1
	if ex == 0 {
		goto ae
	}
	b7 = ao
	a9 = an
	ba = D
	bb = E
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	ap = b7
ah:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	b8 = ap
	bc = a9
	bd = ba
	be = bb
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	aq = b8
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	eH = m.G1
	if eH == 0 {
		goto aq
	}
	ar = aq
	as = bc
	bf = bd
	bg = be
g:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	bh = ar
	bi = e
as:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eM = m.G1
	if eM == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = cg
	e = cl
	n = ch
	aA = ci
	bj = cj
	G = ck
	goto k
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = l
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	m.StepsLeft = b
	return
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	f = cs
	goto m
n:
	cu = m.G0
	bk = cu + -64
	m.G0 = bk
	c = bk
	goto o
p:
	H = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	aB = d
	bm = H
	bn = H
	bo = H
ax:
	cF = m.G1
	if cF == 2 {
		goto ay
	}
	aC = H
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	aD = bm
	aE = bo
aB:
	cO = m.G1
	if aE != 0 {
		goto aC
	}
	bp = 1
aD:
	if bp == 0 {
		O = aD
		goto d
	}
	aF = aB
	bq = aD
	br = bn
	bs = aE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto aF
	}
	v = aF
	J = bq
	aH = br
	K = bs
aG:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
aI:
	cR = m.G1
	bu = 0
	if base.B2i32(cR == bu)|base.B2i32(aC == bu) != 0 {
		goto aJ
	}
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	aI = J
	L = aH
	aJ = K
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	aL = aI
aQ:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(aC == 1) != 0 {
		goto aR
	}
aS:
	cY = m.G1
	if cY == 0 {
		goto aT
	}
	by = aL
aU:
	cZ = m.G1
	if cZ == 0 {
		goto aV
	}
	bB = by
aW:
	O = bB
d:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		g = d
		h = e
		i = n
		j = aA
		k = G
		l = 0
		goto a
	}
	Q = w
	goto q
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aB = cB
	bm = cC
	bn = cE
	bo = cD
	goto ax
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bF
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bD
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	w = 0
	goto b
ay:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = cL
	goto az
aA:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cN & 128
	goto aB
aC:
	bp = cO
	goto aD
aF:
	bt = 0
	u = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if u == 2 {
		O = bt
		goto d
	}
	if u == 0 {
		goto aY
	}
	if u&3 != 0 {
		goto aZ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG&2048 != 0 {
		goto a0
	}
	v = u
	J = bt
	aH = aG
	K = aG&31 - 5
	goto aG
aY:
	w = 1
	goto b
aZ:
	w = 1
	goto b
a0:
	w = 1
	goto b
aH:
	switch K {
	case 0:
		O = J
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5140(m, v, 25219230)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bC = J
		bD = aH
		bE = K
		bF = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bw = bv & -2
	aI = bw
	L = bv
	aJ = bw
	goto aO
aP:
	N = aI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27762592 {
		by = N
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if aK != 0 {
		N = aK
		goto a1
	}
	aL = aK
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5139(m, aJ, 27762592)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cX = m.G1
	if cX == bx {
		bC = aL
		bD = L
		bE = aJ
		bF = bx
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bz = v + 20
	aM = 1
	if L&aM == 0 {
		goto a2
	}
	aN = bz
a3:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	c1 = base.B2i32(bA&128 == 0)
	if bA&128 == 0 {
		aF = aN
		bq = aM
		br = L
		bs = c1
		goto aE
	}
	bB = aM
	goto aW
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	aN = c0
	goto a3
aX:
	w = O
	goto b
r:
	if Q != 0 {
		b5 = d
		a2 = n
		a3 = Q
		a4 = G
		goto O
	}
	R = c + 32
	x = c + 60
	goto s
t:
	m.StepsLeft = b - 1
	df = Fn6674(m, d, R, x)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dg = m.G1
	if dg == bG {
		g = d
		h = e
		i = n
		j = R
		k = x
		l = bG
		goto a
	}
	S = df
	goto u
v:
	di = base.B2i32(S == 0)
	if S == 0 {
		b6 = d
		a5 = n
		a6 = di
		a7 = x
		goto U
	}
	T = c + 52
	U = c + 48
	goto w
x:
	m.StepsLeft = b - 1
	dk = Fn6674(m, d, T, U)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = d
		h = e
		i = n
		j = T
		k = U
		l = 2
		goto a
	}
	bH = dk
	goto y
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = W + 16
	if uint32(bI) < uint32(W) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	if uint32(V) < uint32(bI) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	s = c + 32
	o = V
	goto A
B:
	m.StepsLeft = b - 1
	Fn7515(m, s, n)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 3
		goto a
	}
	goto C
D:
	X = 0
	dq = m.G1
	if dq == 2 {
		goto a4
	}
	aO = d
	bJ = X
	bK = X
	bL = X
a5:
	dz = m.G1
	if dz == 2 {
		goto a6
	}
	aP = X
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	aQ = bJ
	aR = bL
a9:
	dI = m.G1
	if aR != 0 {
		goto ba
	}
	bM = 1
bb:
	if bM == 0 {
		ad = aQ
		goto e
	}
	aS = aO
	bN = aQ
	bO = bK
	bP = aR
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bd
	}
	z = aS
	Z = bN
	aU = bO
	aa = bP
be:
	dK = m.G1
	if dK == 0 {
		goto bf
	}
bg:
	dL = m.G1
	bR = 0
	if base.B2i32(dL == bR)|base.B2i32(aP == bR) != 0 {
		goto bh
	}
bi:
	dN = m.G1
	if dN == 0 {
		goto bj
	}
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	aV = Z
	ab = aU
	aW = aa
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aY = aV
bo:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aP == 1) != 0 {
		goto bp
	}
bq:
	dS = m.G1
	if dS == 0 {
		goto br
	}
	bV = aY
bs:
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	bY = bV
bu:
	ad = bY
e:
	dW = m.G1
	if dW == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 4
		goto a
	}
	af = A
	goto E
a4:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aO = dv
	bJ = dw
	bK = dy
	bL = dx
	goto a5
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	A = 0
	goto c
a6:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aP = dF
	goto a7
a8:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aO+8))))
	aQ = 1
	aR = dH & 128
	goto a9
ba:
	bM = dI
	goto bb
bd:
	bQ = 0
	y = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if y == 2 {
		ad = bQ
		goto e
	}
	if y == 0 {
		goto bw
	}
	if y&3 != 0 {
		goto bx
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT&2048 != 0 {
		goto by
	}
	z = y
	Z = bQ
	aU = aT
	aa = aT&31 - 5
	goto be
bw:
	A = 1
	goto c
bx:
	A = 1
	goto c
by:
	A = 1
	goto c
bf:
	switch aa {
	case 0:
		ad = Z
		goto e
	default:
	case 7:
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5140(m, z, 25219230)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bZ = Z
		b0 = aU
		b1 = aa
		b2 = 0
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bS = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bT = bS & -2
	aV = bT
	ab = bS
	aW = bT
	goto bm
bn:
	ac = aV
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 27762592 {
		bV = ac
		goto bs
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aX != 0 {
		ac = aX
		goto bz
	}
	aY = aX
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5139(m, aW, 27762592)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dR = m.G1
	if dR == bU {
		bZ = aY
		b0 = ab
		b1 = aW
		b2 = bU
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bW = z + 20
	aZ = 1
	if ab&aZ == 0 {
		goto bA
	}
	a0 = bW
bB:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a0+8))))
	dV = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		aS = a0
		bN = aZ
		bO = ab
		bP = dV
		goto bc
	}
	bY = aZ
	goto bu
bA:
	dU = *(*int32)(unsafe.Add(a, uint32(bW)))
	a0 = dU
	goto bB
bv:
	A = ad
	goto c
F:
	if af != 0 {
		b7 = d
		a9 = af
		ba = s
		bb = o
		goto af
	}
	ag = c + 60
	B = c + 56
	goto G
H:
	m.StepsLeft = b - 1
	d9 = Fn6674(m, d, ag, B)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = e
		i = ag
		j = B
		k = o
		l = 5
		goto a
	}
	ah = d9
	goto I
J:
	ec = base.B2i32(ah == 0)
	if ah == 0 {
		b8 = d
		bc = ec
		bd = B
		be = o
		goto al
	}
	ai = c + 52
	aj = c + 48
	goto K
L:
	m.StepsLeft = b - 1
	ee = Fn6674(m, d, ai, aj)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = d
		h = e
		i = ai
		j = aj
		k = o
		l = 6
		goto a
	}
	b3 = ee
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = C + 16
	if uint32(ak) < uint32(C) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	if uint32(a1) < uint32(ak) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+32))
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	at = 56
	au = 8
	av = 4278190080
	aw = 24
	ax = 16711680
	ay = 40
	az = 65280
	b9 = int64(uint64(q)>>(uint(au)%64))&av | int64(uint64(q)>>(uint(aw)%64))&ax | (int64(uint64(q)>>(uint(ay)%64))&az | int64(uint64(q)>>(uint(at)%64))) | (q&ax<<(uint(aw)%64) | q&av<<(uint(au)%64) | (q<<(uint(at)%64) | q&az<<(uint(ay)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b9
	ca = int64(uint64(p)>>(uint(au)%64))&av | int64(uint64(p)>>(uint(aw)%64))&ax | (int64(uint64(p)>>(uint(ay)%64))&az | int64(uint64(p)>>(uint(at)%64))) | (p&ax<<(uint(aw)%64) | p&av<<(uint(au)%64) | (p&az<<(uint(ay)%64) | p<<(uint(at)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ca
	eh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b4 = eh + C
	*(*int64)(unsafe.Add(a, uint32(b4))) = b9
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = ca
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return
P:
	ek = *(*int32)(unsafe.Add(a, _consts[64]))
	al = ek
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = al
		h = e
		i = a2
		j = a3
		k = a4
		l = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ep = *(*int32)(unsafe.Add(a, _consts[65]))
	am = ep
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, am, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = am
		h = e
		i = a5
		j = a6
		k = a7
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = eu
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25359074, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = ao
		h = e
		i = an
		j = D
		k = E
		l = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ez = *(*int32)(unsafe.Add(a, _consts[64]))
	ap = ez
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = ap
		h = e
		i = a9
		j = ba
		k = bb
		l = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eE = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eE
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aq
		h = e
		i = bc
		j = bd
		k = be
		l = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = eJ
	bi = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5099(m, bh, 25359074, bi)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		g = bh
		h = bi
		i = as
		j = bf
		k = bg
		l = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bX, bY, bZ, b0, b1, d, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, G, e, o, g, I, j, aV, aw, aW, aX, aY, J int32
	var T, cf, cg, ch, ci, cj, ck, cl, k, cm, cn, aZ, a0, a1, U, c int32
	var h, C, co, a2, i, ax, cp, cq, cr, K, cs, a3, ct, a4, cu, cv int32
	var cw, cx, cy, cz, cA, V, cB, cC, cD, cE, cF, cG, cH, cI, a5, cJ int32
	var cK, a6, cL, cM, cN, cO, cP, cQ, a7, cR, cS, cT, cU, cV, a8, cW int32
	var ay, cX, a9, cY, W, ba, az, aA, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var X, c7, c8, c9, da, db, dc, dd, de, bb, df, dg, bc, dh, di, dj int32
	var dk, dl, dm, bd, dn, do, dp, dq, dr, be, bf, ds, bg, L, H, dt int32
	var du, bh, bi, dv, Y, Z, bj, aa, ab, dw, bk, bl, bm, bn, D, p int32
	var N, O, dx, bo, P, E, q, dy, dz, dA, dB, dC, l, F, dD, bp int32
	var dE, ac, aB, dF, ad, dG, dH, dI, dJ, dK, ae, dL, dM, dN, dO, af int32
	var aC, aD, bq, dP, dQ, dR, dS, dT, dU, dV, br, dW, dX, dY, aE, aF int32
	var dZ, bs, d0, d1, bt, d2, d3, d4, d5, d6, d7, d8, ag, d9, ea, eb int32
	var bu, ec, bv, bw, Q, aG, ed, bx, by, bz, bA, aH, ah, aI, R, ee int32
	var ef, eg, aJ, eh, ei, bB, bC, bD, ej, ai, aj, ak, al, ek, bE, el int32
	var em, S, en, bF, aK, bG, bH, bI, bJ, am, bK, aL, aM, an, aN, eo int32
	var ao, ep, bL, eq, bM, ap, er, aq, bN, bO, aO, aP, ar, as, aQ, es int32
	var et, eu, aR, ev, bP, at, au, bQ, bR, ew, ex, ey, bS, aS, aT, aU int32
	var ez, bT, eA, eB, bU, av, eC, bV, bW, eD, r, s, t, u, v, w int32
	var x, y, z, A, B, eE, eF, eG, eH, eI, eJ, f, eK, eL, eM int32
	var eN int64
	n = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	G = l0
	e = l1
	o = l2
	g = l3
	I = l4
	j = l5
	aV = n
	aw = n
	aW = n
	aX = n
	aY = n
	J = n
	T = n
i:
	cf = m.G1
	if cf == 2 {
		goto j
	}
	k = n
k:
	cm = m.G1
	if cm == 0 {
		goto l
	}
	U = aV
	c = aW
	h = aX
	C = aY
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	i = U
	ax = aw
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	K = ax
q:
	cs = m.G1
	if K != 0 {
		goto r
	}
	a3 = 1
s:
	if a3 != 0 {
		goto t
	}
	a9 = K
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	az = i
	aA = a9
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	bg = aA
y:
	L = az
	H = bg
b:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	bh = L
	bi = H
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	bk = bh
	bl = bi
	bm = C
	bn = J
C:
	D = bk
	p = bl
	N = bm
	O = bn
c:
	dx = m.G1
	if dx == 0 {
		goto D
	}
	P = N
	E = O
	q = T
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	l = o
	F = D
I:
	dD = m.G1
	if dD == 0 {
		goto J
	}
	ac = j
	aB = p
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bv = F
M:
	bw = ac
	Q = bv
	aG = aB
N:
	ed = m.G1
	if ed == 0 {
		goto O
	}
	bz = bw
	bA = P
P:
	aH = bz
	ah = Q
	aI = aG
	R = bA
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	aJ = aH
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	ai = aJ
	aj = ah
	ak = aI
	al = E
U:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
	S = aj
W:
	en = m.G1
	if en == 0 {
		goto X
	}
	bH = l
	bI = ai
	bJ = ak
Y:
	am = bH
	bK = bI
	aL = S
	aM = bJ
	an = R
	aN = al
Z:
	eo = m.G1
	if eo != 0 {
		goto aa
	}
	ao = base.B2i32(h != 84)
ab:
	ep = m.G1
	if ep == 0 {
		goto ac
	}
	aO = e
	aP = am
	ar = g
	as = aL
	aQ = h
ad:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 6) != 0 {
		goto ae
	}
	aR = aP
af:
	ev = m.G1
	if ev == 0 {
		av = aR
		goto ag
	}
	bP = aO
	at = aR
	au = ar
	bQ = as
	bR = aQ
ah:
	ew = m.G1
	if ew == 0 {
		goto ai
	}
	aS = bP
	aT = au
	aU = bR
aj:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(k == 7) != 0 {
		goto ak
	}
	bU = at
al:
	av = bU
ag:
	eC = m.G1
	if eC == 0 {
		goto am
	}
d:
	eD = m.G1
	if eD == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 52
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = b2
	e = ce
	o = b3
	g = b4
	I = b5
	j = b6
	aV = b7
	aw = b8
	aW = b9
	aX = ca
	aY = cb
	J = cc
	T = cd
	goto i
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = B
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = A
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 52
	m.StepsLeft = b
	return
j:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	k = cl
	goto k
l:
	cn = m.G0
	aZ = cn + -64
	m.G0 = aZ
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	a1 = a0 & 65534
	U = base.B2i32(a1 != 84)
	c = aZ
	h = a1
	C = a0
	goto m
n:
	if U != 0 {
		bh = U
		bi = aw
		goto A
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	i = a2
	ax = base.B2i32(a2&2176 == 0)
	goto o
p:
	if ax == 0 {
		goto ap
	}
	if i&512 != 0 {
		goto aq
	}
	K = base.B2i32(i&64 == 0)
	goto q
ap:
	cq = *(*int32)(unsafe.Add(a, _consts[66]))
	L = i
	H = cq
	goto b
aq:
	cr = *(*int32)(unsafe.Add(a, _consts[67]))
	L = i
	H = cr
	goto b
r:
	a3 = cs
	goto s
t:
	ct = m.G1
	a4 = 0
	if base.B2i32(ct == a4)|base.B2i32(k == a4) != 0 {
		goto ar
	}
	ay = K
as:
	cX = m.G1
	if cX == 0 {
		L = i
		H = ay
		goto b
	}
	a9 = ay
	goto u
ar:
	cu = m.G1
	if cu == 2 {
		goto at
	}
	V = 10
au:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto av
	}
	a5 = 0
aw:
	if base.B2i32(cB == 0)|base.B2i32(a5 == 0) != 0 {
		goto ax
	}
	a6 = V
ay:
	cL = m.G1
	if cL == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		r = e
		s = o
		t = g
		u = j
		v = i
		w = K
		x = h
		y = C
		z = J
		A = T
		B = 0
		goto a
	}
	ay = a8
	goto as
at:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	V = cA
	goto au
aA:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + a7
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = V
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + a7
	a8 = 0
	goto e
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aw
ax:
	m.StepsLeft = b - 1
	cJ = Fn4648(m, V)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aA
	}
	a6 = cJ
	goto ay
az:
	a8 = a6
	goto e
v:
	W = 0
	ba = base.B2i32(i&256 == W)
	if i&256 == W {
		L = ba
		H = W
		goto b
	}
	az = ba
	aA = W
	goto w
x:
	c0 = m.G1
	if c0 == 2 {
		goto aB
	}
	X = 11
aC:
	c7 = m.G1
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	bb = 0
aE:
	if base.B2i32(c7 == 0)|base.B2i32(bb == 0) != 0 {
		goto aF
	}
	bc = X
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	ds = m.G1
	if ds == bf {
		r = e
		s = o
		t = g
		u = j
		v = az
		w = aA
		x = h
		y = C
		z = J
		A = T
		B = bf
		goto a
	}
	bg = be
	goto y
aB:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	X = c6
	goto aC
aI:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bd
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = X
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bd
	be = 0
	goto f
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bb = de
	goto aE
aF:
	m.StepsLeft = b - 1
	df = Fn4648(m, X)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aI
	}
	bc = df
	goto aG
aH:
	be = bc
	goto f
z:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(du == 1)
	p = H
	N = C
	O = J
	goto c
B:
	Y = 1
	Z = 0
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = base.B2i32(bj != Y)
	if bj != Y {
		D = Y
		p = Z
		N = C
		O = aa
		goto c
	}
	ab = C - 86
	switch ab {
	case 0:
		D = Y
		p = Z
		N = ab
		O = aa
		goto c
	case 1:
		goto aJ
	default:
	}
	bk = 0
	bl = Z
	bm = ab
	bn = aa
	goto C
aJ:
	dw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	D = base.B2i32(dw == 0)
	p = Z
	N = ab
	O = aa
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bo
	eN = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = eN
	P = bo
	E = c + 48
	q = base.B2i32(h == 84)
	goto E
F:
	m.StepsLeft = b - 1
	Fn7108(m, G, o, I, j, E, D, q, p)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		r = e
		s = o
		t = g
		u = j
		v = D
		w = p
		x = h
		y = P
		z = E
		A = q
		B = 2
		goto a
	}
	goto G
H:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = dC
	F = dB
	goto I
J:
	if l != 0 {
		bw = j
		Q = F
		aG = p
		goto N
	}
	bp = base.B2i32(F != 2)
	if F != 2 {
		aH = j
		ah = F
		aI = bp
		R = P
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j+68)))
	ac = dE
	aB = bp
	goto K
L:
	ad = 0
	dG = m.G1
	if dG == 2 {
		goto aK
	}
	af = ad
	aC = ad
	aD = ac
	bq = ad
aL:
	dP = m.G1
	if dP == 2 {
		goto aM
	}
	br = ad
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
	aE = aD
	aF = bq
aP:
	dZ = m.G1
	bs = 0
	if base.B2i32(dZ == bs)|base.B2i32(br == bs) != 0 {
		goto aQ
	}
	bt = af
aR:
	d2 = m.G1
	if d2 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		r = e
		s = l
		t = g
		u = ac
		v = F
		w = aB
		x = h
		y = P
		z = E
		A = q
		B = 3
		goto a
	}
	bv = bu
	goto M
aK:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = dL
	aC = dM
	aD = dN
	bq = dO
	goto aL
aT:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aF
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bu = 0
	goto g
aM:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	br = dV
	goto aN
aO:
	dX = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	dY = Fn4619(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = dY
	aF = dX
	goto aP
aQ:
	m.StepsLeft = b - 1
	d0 = Fn9585(m, aF, af, aC, aE)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aT
	}
	bt = d0
	goto aR
aS:
	bu = bt
	goto g
O:
	bx = base.B2i32(l != 0)
	by = base.B2i32(Q == 2)
	if Q == 2 {
		am = l
		bK = by
		aL = Q
		aM = aG
		an = bx
		aN = E
		goto Z
	}
	bz = by
	bA = bx
	goto P
R:
	m.StepsLeft = b - 1
	ef = Fn9553(m, ah)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		r = e
		s = l
		t = g
		u = aH
		v = ah
		w = aI
		x = h
		y = R
		z = E
		A = q
		B = 4
		goto a
	}
	aJ = ef
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aJ
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bB = 7
	if R&1 != 0 {
		goto aU
	}
	bC = 13
aV:
	if h == 84 {
		goto aW
	}
	bD = bC
aX:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = ej
	aj = ei
	ak = bD
	al = c + 32
	goto U
aU:
	bC = bB
	goto aV
aW:
	bD = bB
	goto aX
V:
	bE = 1
	m.StepsLeft = b - 1
	el = Fn6813(m, G, ai, aj, ak, bE, al)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == bE {
		r = e
		s = l
		t = g
		u = ai
		v = aj
		w = ak
		x = h
		y = R
		z = al
		A = q
		B = 5
		goto a
	}
	S = el
	goto W
X:
	bF = I + 12
	aK = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(bF))) = S
	bG = aK + 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = S
	bH = l + 1
	bI = bG
	bJ = aK
	goto Y
aa:
	ao = bK
	goto ab
ac:
	if ao != 0 {
		bP = e
		at = am
		au = g
		bQ = aL
		bR = h
		goto ah
	}
	bL = 4
	eq = *(*int32)(unsafe.Add(a, uint32(g+bL)))
	bM = 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e+bM))))
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am<<(uint(aq)%32) | aq
	bN = (int32(uint32(ap)>>(uint(bL)%32)) | int32(uint32(ap)>>5)) & 16
	bO = (bN|int32(uint32(ap)>>(uint(bM)%32))&55)<<(uint(aq)%32) | aq
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	aO = bO
	aP = bN
	ar = er
	as = eq
	aQ = ap
	goto ad
ae:
	m.StepsLeft = b - 1
	et = Fn6813(m, G, ar, as, 43, 2, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		r = aO
		s = aP
		t = ar
		u = ao
		v = as
		w = aM
		x = aQ
		y = an
		z = aN
		A = q
		B = 6
		goto a
	}
	aR = et
	goto af
ai:
	if an&1 == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(au+4)))
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at<<(uint(bS)%32) | bS
	aS = c + 16
	aT = ey
	aU = ex
	goto aj
ak:
	bT = 1
	m.StepsLeft = b - 1
	eA = Fn6813(m, G, aT, aU, 41, bT, aS)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bT {
		r = aS
		s = at
		t = aT
		u = ao
		v = bQ
		w = aM
		x = aU
		y = an
		z = aN
		A = q
		B = 7
		goto a
	}
	bU = eA
	goto al
am:
	bV = I + 12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = av
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = av
	goto d
an:
	m.G0 = c - -64
	goto ao
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, i, c, x, y, G, A, T, al, am, an, ao, ap, bc int32
	var bd, be, bf, bg, bh, bi, k, bj, aq, ar, U, n, as, d, H, V int32
	var j, at, bk, W, X, bl, au, Y, B, Z, av, aw, ax, ay, az, aa int32
	var ab, ac, bm, I, bn, aA, J, ad, K, L, bo, N, ae, aB, bp, aC int32
	var aD, C, D, aE, bq, af, o, ag, p, h, br, aF, ah, bs, bt, l int32
	var bu, ai, aG, e, bv, aH, bw, bx, O, by, P, bz, aI, bA, bB, z int32
	var bC, aJ, Q, bD, aK, bE, bF, q, bG, aL, E, bH, bI, bJ, aj, ak int32
	var bK, R, bL, aM, bM, bN, F, bO, aN, aO, aP, aQ, bP, bQ, aR, bR int32
	var bS, S, bT, aS, aT, aU, bU, r, s, t, u, v, bV, bW, bX, bY int32
	var bZ, b0, g, b1, b2, b3 int32
	_ = bo
	w = 0
	aV = m.G1
	if aV == 2 {
		goto d
	}
	i = l0
	c = l1
	x = l2
	y = l3
	G = l4
	A = l5
	T = l6
	al = w
	am = w
	an = w
	ao = w
	ap = w
e:
	bc = m.G1
	if bc == 2 {
		goto f
	}
	k = w
g:
	bj = m.G1
	if bj == 0 {
		goto h
	}
	af = al
	o = am
	ag = an
	p = ao
	h = ap
i:
	br = m.G1
	aF = 0
	if base.B2i32(br == aF)|base.B2i32(k == aF) != 0 {
		goto j
	}
	l = ag
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	e = af
m:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	bx = m.G1
	if bx != 0 {
		goto p
	}
	O = base.B2i32(A == 0)
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	P = O
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	z = l
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	Q = P
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
	q = z
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	E = Q
A:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(k == 4) != 0 {
		goto B
	}
C:
	bJ = m.G1
	if bJ == 0 {
		aO = c
		aP = E
		aQ = q
		goto D
	}
	aj = E
	ak = q
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	R = c
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 5) != 0 {
		goto H
	}
	F = ak
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
K:
	aO = R
	aP = aj
	aQ = F
D:
	bP = m.G1
	if bP == 0 {
		goto L
	}
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 6) != 0 {
		goto N
	}
	S = e
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
d:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 48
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
	ba = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = a0
	c = bb
	x = a1
	y = a2
	G = a3
	A = a4
	T = a5
	al = a6
	am = a7
	an = a8
	ao = a9
	ap = ba
	goto e
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = v
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = h
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 48
	m.StepsLeft = b
	return
f:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = bi
	goto g
h:
	aq = m.G0
	ar = -64
	U = aq + ar
	m.G0 = U
	n = *(*int32)(unsafe.Add(a, uint32(c-ar)))
	as = 8
	d = *(*int32)(unsafe.Add(a, uint32(x+as)))
	H = *(*int32)(unsafe.Add(a, uint32(c+60)))
	V = *(*int32)(unsafe.Add(a, uint32(H+as)))
	j = *(*int32)(unsafe.Add(a, uint32(c+112)))
	at = V + j<<2
	bk = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(bk) <= uint32(d) {
		goto R
	}
	ay = j - 8
	if uint32(j) < uint32(ay) {
		goto S
	}
	az = ay
T:
	aa = j
	ab = at - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) <= uint32(az) {
		goto c
	}
	ac = aa - 1
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d) < uint32(bm) {
		aa = ac
		ab = ab - 4
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ac
	C = ac + n
	D = d
b:
	aE = x + 4
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = aE
	o = C
	ag = D
	p = bq
	h = U
	goto i
c:
	I = aq + -8
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = *(*int32)(unsafe.Add(a, uint32(H+8)))
	J = 0
	ad = bn - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(uint32(ad-J)>>1) + J
	L = *(*int32)(unsafe.Add(a, uint32(aA+K<<2)))
	if d == L {
		goto W
	}
	bo = base.B2i32(uint32(L) < uint32(d))
	if uint32(L) < uint32(d) {
		goto X
	}
	N = J
Y:
	if uint32(L) < uint32(d) {
		goto Z
	}
	ae = K - 1
aa:
	if uint32(N) <= uint32(ae) {
		J = N
		ad = ae
		goto V
	}
	aB = N - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + n
	bp = *(*int32)(unsafe.Add(a, uint32(aA+aB<<2)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d - bp
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+56))
	aD = aC - n
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aD
	C = aC
	D = aD
	goto b
R:
	W = j + 1
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(W) < uint32(X) {
		goto ac
	}
ad:
	C = j + n
	D = d
	goto b
ae:
	au = j + 9
	if uint32(au) < uint32(X) {
		goto af
	}
	Y = X
ag:
	if uint32(Y) <= uint32(W) {
		goto c
	}
	B = j
	Z = V + j<<2 + 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(d) < uint32(av) {
		goto ai
	}
	if d == av {
		goto aj
	}
	ax = B + 1
	if Y-1 != ax {
		B = ax
		Z = Z + 4
		goto ah
	}
	goto c
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(W<<2+V)))
	if uint32(bl) <= uint32(d) {
		goto ae
	}
	goto ad
af:
	Y = au
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = B
	C = B + n
	D = d
	goto b
aj:
	aw = B + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aw
	C = aw + n
	D = d
	goto b
S:
	az = 0
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = n + K
	goto ab
X:
	N = K + 1
	goto Y
Z:
	ae = ad
	goto aa
j:
	ah = 0
	m.StepsLeft = b - 1
	bs = Fn6810(m, i, o, p, 18, ah, ah)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = c
		s = A
		t = af
		u = ag
		v = ah
		goto a
	}
	l = bs
	goto k
l:
	ai = y + 12
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(ai))) = l
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = l
	e = ai
	goto m
n:
	m.StepsLeft = b - 1
	Fn6858(m, i, x, y, 0, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bw = m.G1
	if bw == aH {
		r = c
		s = A
		t = e
		u = l
		v = aH
		goto a
	}
	goto o
p:
	O = A
	goto q
r:
	if O != 0 {
		aj = O
		ak = l
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 5
	P = h + 32
	goto s
t:
	aI = 1
	m.StepsLeft = b - 1
	bA = Fn6813(m, i, o, p, 56, aI, P)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == aI {
		r = c
		s = P
		t = e
		u = l
		v = 2
		goto a
	}
	z = bA
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 5
	Q = h + 16
	goto w
x:
	aK = 1
	m.StepsLeft = b - 1
	bE = Fn6813(m, i, o, p, 64, aK, Q)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aK {
		r = c
		s = Q
		t = e
		u = z
		v = 3
		goto a
	}
	q = bE
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = q
	E = T + 3
	goto A
B:
	m.StepsLeft = b - 1
	Fn7116(m, i, c, x, y, E)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		r = c
		s = E
		t = e
		u = q
		v = 4
		goto a
	}
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 5
	R = h + 48
	goto G
H:
	aM = 1
	m.StepsLeft = b - 1
	bM = Fn6813(m, i, o, p, 64, aM, R)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aM {
		r = R
		s = aj
		t = e
		u = ak
		v = 5
		goto a
	}
	F = bM
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = F
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	goto M
N:
	aR = 1
	m.StepsLeft = b - 1
	bR = Fn6813(m, i, o, p, 15, aR, h)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aR {
		r = aO
		s = aP
		t = e
		u = aQ
		v = 6
		goto a
	}
	S = bR
	goto O
P:
	aS = y + 12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = S
	aU = G + 28
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
	m.G0 = h - -64
	goto Q
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b2, b3, b4, b5, b6, p, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, s, c, z, aS, aT, S, A, K, B, C, ch, ci, cj, ck, cl int32
	var cm, cn, d, co, cp, t, u, cq, aU, aV, av, aW, cr, aX, aY, aw int32
	var ax, cs, aZ, ct, cu, ay, cv, a0, a1, a2, cw, a3, a4, cx, a5, a6 int32
	var Y, az, aA, cy, cz, a7, cA, aB, cB, D, a8, Z, cC, a9, cD, aa int32
	var v, cE, ba, cF, cG, cH, cI, cJ, bb, cK, cL, ab, bc, cM, cN, cO int32
	var cP, cQ, cR, cS, bd, cT, cU, aC, cV, be, cW, cX, bf, cY, cZ, c0 int32
	var c1, c2, c3, c4, bg, c5, c6, c7, bh, c8, E, c9, da, ac, db, bi int32
	var bj, bk, T, U, L, bl, bm, aD, dc, dd, de, V, ad, df, dg, dh int32
	var F, di, dj, ae, dk, dl, dm, bn, dn, bo, af, bp, bq, br, bs, bt int32
	var aE, aF, aG, aH, aI, aJ, do, dp, dq, aK, dr, w, N, bu, bv, bw int32
	var ag, bx, aL, ah, ds, by, dt, du, ai, aj, W, x, dv, aM, dw, dx int32
	var dy, dz, dA, ak, dB, dC, dD, dE, al, O, bz, bA, dF, dG, dH, dI int32
	var dJ, dK, dL, aN, dM, dN, bB, am, an, dO, bC, dP, dQ, y, dR, bD int32
	var bE, dS, dT, bF, aO, aP, dU, dV, bG, dW, dX, dY, dZ, bH, bI, bJ int32
	var bK, d0, d1, d2, d3, d4, d5, ao, d6, d7, d8, bL, d9, G, ea, eb int32
	var ap, ec, bM, P, bN, H, bO, bP, Q, ed, ee, aQ, ef, eg, aq, ar int32
	var as, eh, ei, ej, I, ek, el, at, R, em, en, eo, X, ep, eq, er int32
	var es, et, bQ, au, bR, bS, bT, bU, bV, bW, bX, aR, bY, bZ, b0, eu int32
	var ev, ew, b1, J, ex, e, f, g, h, i, j, k, l, n, o, ey int32
	var ez, eA, eB, eC, eD, q, eE, eF, eG int32
	_, _ = dV, er
	r = 0
	b2 = m.G1
	if b2 == 2 {
		goto h
	}
	s = l0
	c = l1
	z = l2
	aS = r
	aT = r
	S = r
	A = r
	K = r
	B = r
	C = r
i:
	ch = m.G1
	if ch == 2 {
		goto j
	}
	d = r
k:
	co = m.G1
	if co == 0 {
		goto l
	}
	t = aS
	u = aT
m:
	cq = m.G1
	if cq == 0 {
		goto n
	}
	aw = t
	ax = u
o:
	cs = m.G1
	aZ = 0
	if base.B2i32(cs == aZ)|base.B2i32(d == aZ) != 0 {
		goto p
	}
	ay = s
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	a0 = ay
	a1 = aw
	a2 = ax
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	a5 = a1
	a6 = a2
u:
	Y = a0
	az = a5
	aA = a6
v:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	aB = Y
x:
	cB = m.G1
	if cB == 0 {
		goto y
	}
	D = aB
	a8 = az
	Z = aA
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	aa = a8
	v = S
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	E = K
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	ac = aa
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	bj = c
	bk = ac
	T = B
H:
	U = bj
	L = bk
	bl = Z
	bm = A
	aD = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto J
	}
	V = bl
	ad = bm
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	F = ad
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	ae = aD
O:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	bn = V
Q:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	br = U
	bs = L
	bt = bn
S:
	aE = br
	aF = bs
	aG = bt
	aH = F
	aI = T
	aJ = ae
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aK = D
V:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	w = aK
	N = aE
	bu = aF
	bv = aG
	bw = v
	ag = aH
	bx = E
	aL = aI
	ah = aJ
X:
	ds = m.G1
	if ds == 0 {
		goto Y
	}
	ai = bu
	aj = bv
	W = bw
	x = bx
Z:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	G = aL
ab:
	ea = m.G1
	if ea == 0 {
		goto ac
	}
	ap = aj
ad:
	ec = m.G1
	if ec == 0 {
		goto ae
	}
	bM = ag
	P = ah
af:
	bN = N
	H = ai
	bO = ap
	bP = W
	Q = bM
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	aq = bN
	ar = bO
	as = bP
ai:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	I = as
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	at = aq
	R = ar
am:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	X = at
ao:
	ep = m.G1
	if base.B2i32(ep == 0)&base.B2i32(X == 10) != 0 {
		J = R
		goto b
	}
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
aq:
	et = m.G1
	if et == 0 {
		goto ar
	}
	bT = X
	bU = H
	bV = Q
as:
	bW = bT
	bX = bU
	aR = R
	bY = I
	bZ = bV
	b0 = P
at:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 10) != 0 {
		goto au
	}
	b1 = aR
av:
	J = b1
b:
	ex = m.G1
	if ex == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 40
	b6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s = b7
	c = cg
	z = b8
	aS = b9
	aT = ca
	S = cb
	A = cc
	K = cd
	B = ce
	C = cf
	goto i
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = o
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = n
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 40
	m.StepsLeft = b
	return 0
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	d = cn
	goto k
l:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t = cp - 6
	u = 10
	goto m
n:
	switch t {
	case 0:
		D = s
		a8 = t
		Z = u
		goto z
	default:
		J = u
		goto b
	case 46, 49, 63, 77, 102, 118, 120, 131, 133, 138, 139:
		aX = t
		aY = u
	case 60:
		w = s
		N = c
		bu = t
		bv = u
		bw = S
		ag = A
		bx = K
		aL = B
		ah = C
		goto X
	case 79:
		goto ax
	case 80:
		a0 = s
		a1 = t
		a2 = u
		goto s
	case 81:
		goto ay
	case 136:
		Y = s
		az = t
		aA = u
		goto v
	}
az:
	aw = aX
	ax = aY
	goto o
c:
	aW = 10
	cr = base.B2i32(av&2 == 0)
	if av&2 == 0 {
		J = aW
		goto b
	}
	aX = cr
	aY = aW
	goto az
ax:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if aV&8192 == 0 {
		av = aV
		goto c
	}
	m.StepsLeft = b
	return 10
ay:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if aU&4 == 0 {
		av = aU
		goto c
	}
	m.StepsLeft = b
	return 10
p:
	m.StepsLeft = b - 1
	ct = Fn6894(m, s, c, z)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		e = s
		f = c
		g = aw
		h = ax
		i = S
		j = A
		k = K
		l = B
		n = C
		o = 0
		goto a
	}
	ay = ct
	goto q
r:
	m.StepsLeft = b
	return ay
t:
	a3 = 10
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cx = base.B2i32(a4&16 == 0)
	if a4&16 == 0 {
		J = a3
		goto b
	}
	a5 = cx
	a6 = a3
	goto u
w:
	m.StepsLeft = b - 1
	cz = Fn6903(m, Y, c, z)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cA = m.G1
	if cA == a7 {
		e = Y
		f = c
		g = az
		h = aA
		i = S
		j = A
		k = K
		l = B
		n = C
		o = a7
		goto a
	}
	aB = cz
	goto x
y:
	m.StepsLeft = b
	return aB
A:
	a9 = c + 16
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	aa = cD
	v = a9
	goto B
C:
	ba = 0
	cF = m.G1
	if cF == 2 {
		goto aA
	}
	ab = aa
	bc = ba
aB:
	cM = m.G1
	if cM == 2 {
		goto aC
	}
	bd = ba
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	aC = bc
aF:
	cV = m.G1
	be = 0
	if base.B2i32(cV == be)|base.B2i32(bd == be) != 0 {
		goto aG
	}
	bf = ab
aH:
	cY = m.G1
	if cY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c8 = m.G1
	if c8 == 1 {
		e = D
		f = c
		g = aa
		h = Z
		i = v
		j = A
		k = K
		l = B
		n = C
		o = 2
		goto a
	}
	E = bh
	goto D
aA:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	cL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ab = cK
	bc = cL
	goto aB
aJ:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ab
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aC
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	bh = 0
	goto d
aC:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bd = cS
	goto aD
aE:
	cU = *(*int32)(unsafe.Add(a, _consts[43]))
	aC = cU
	goto aF
aG:
	m.StepsLeft = b - 1
	cW = Fn4026(m, aC, ab)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aJ
	}
	bf = cW
	goto aH
aI:
	bh = bf
	goto d
E:
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = base.B2i32(da == 0)
	goto F
G:
	if ac != 0 {
		aE = c
		aF = ac
		aG = Z
		aH = A
		aI = B
		aJ = C
		goto T
	}
	bi = 0
	bj = bi
	bk = bi
	T = c + 20
	goto H
J:
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+L)))
	V = 10
	ad = de
	goto K
L:
	m.StepsLeft = b - 1
	dg = Fn7124(m, D, ad, z)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		e = D
		f = U
		g = L
		h = V
		i = v
		j = ad
		k = E
		l = T
		n = aD
		o = 3
		goto a
	}
	F = dg
	goto M
N:
	dj = base.B2i32(F == 10)
	if F == 10 {
		J = V
		goto b
	}
	ae = dj
	goto O
P:
	m.StepsLeft = b - 1
	dl = Fn4046(m, E, F)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		e = D
		f = U
		g = L
		h = V
		i = v
		j = F
		k = E
		l = T
		n = ae
		o = 4
		goto a
	}
	bn = dl
	goto Q
R:
	bo = L + 4
	af = U + 1
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = base.B2i32(uint32(af) < uint32(bp))
	if uint32(af) < uint32(bp) {
		U = af
		L = bo
		bl = bq
		bm = F
		aD = ae
		goto I
	}
	br = af
	bs = bo
	bt = bq
	goto S
U:
	m.StepsLeft = b - 1
	dp = Fn8440(m, E)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		e = D
		f = aE
		g = aF
		h = aG
		i = v
		j = aH
		k = E
		l = aI
		n = aJ
		o = 5
		goto a
	}
	aK = dp
	goto V
W:
	m.StepsLeft = b
	return aK
Y:
	by = N + 24
	dt = *(*int32)(unsafe.Add(a, uint32(by)))
	du = *(*int32)(unsafe.Add(a, _consts[68]))
	ai = 0
	aj = du
	W = dt
	x = by
	goto Z
aa:
	aM = 0
	dw = m.G1
	if dw == 2 {
		goto aK
	}
	al = aj
	O = W
	bz = aM
	bA = aM
aL:
	dF = m.G1
	if dF == 2 {
		goto aM
	}
	aN = aM
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
	am = bz
	an = bA
aP:
	dO = m.G1
	bC = 0
	if base.B2i32(dO == bC)|base.B2i32(aN == bC) != 0 {
		goto aQ
	}
	y = al
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	bE = am
aT:
	dS = m.G1
	if dS == 0 {
		goto aU
	}
	aO = bE
	aP = an
aV:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aN == 1) != 0 {
		goto aW
	}
aX:
	dX = m.G1
	if dX == 0 {
		goto aY
	}
e:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d9 = m.G1
	if d9 == 1 {
		e = w
		f = N
		g = ai
		h = aj
		i = W
		j = ag
		k = x
		l = aL
		n = ah
		o = 6
		goto a
	}
	G = bL
	goto ab
aK:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = dB
	O = dE
	bz = dC
	bA = dD
	goto aL
g:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bJ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bL = 0
	goto f
aM:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aN = dL
	goto aN
aO:
	dN = base.B2i32(uint32(O) < 5)
	if uint32(O) < 5 {
		goto a0
	}
	bB = 40
a1:
	am = bB
	an = dN
	goto aP
a0:
	bB = O<<3 + 20
	goto a1
aQ:
	m.StepsLeft = b - 1
	dP = Fn5665(m, al, 8, am)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bH = al
		bI = am
		bJ = an
		bK = 0
		goto g
	}
	y = dP
	goto aR
aS:
	bD = y + 12
	*(*int64)(unsafe.Add(a, uint32(bD))) = 2
	bE = bD
	goto aT
aU:
	if an != 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if dT&16777216 != 0 {
		goto a2
	}
	bF = 27761744
a3:
	aO = bF
	aP = y + 16
	goto aV
a2:
	bF = 27761632
	goto a3
aW:
	m.StepsLeft = b - 1
	dV = Fn9448(m, aP, aO, O)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dW = m.G1
	if dW == bG {
		bH = y
		bI = aO
		bJ = aP
		bK = bG
		goto g
	}
	goto aX
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dY | 32768
	goto e
aZ:
	bL = y
	goto f
ac:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = base.B2i32(eb == 0)
	goto ad
ae:
	if ap != 0 {
		bW = N
		bX = ai
		aR = ap
		bY = W
		bZ = ag
		b0 = ah
		goto at
	}
	bM = 0
	P = N + 28
	goto af
ah:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H+ee)))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if ef == 8 {
		eg = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
		aq = aQ
		ar = 10
		as = eg
		goto ai
	}
	m.StepsLeft = b
	return 10
aj:
	m.StepsLeft = b - 1
	ei = Fn7124(m, w, as, z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = w
		f = aq
		g = H
		h = ar
		i = as
		j = Q
		k = x
		l = G
		n = P
		o = 7
		goto a
	}
	I = ei
	goto ak
al:
	if I == 10 {
		J = ar
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	at = el
	R = 10
	goto am
an:
	m.StepsLeft = b - 1
	en = Fn7124(m, w, at, z)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		e = w
		f = at
		g = H
		h = R
		i = I
		j = Q
		k = x
		l = G
		n = P
		o = 8
		goto a
	}
	X = en
	goto ao
ap:
	m.StepsLeft = b - 1
	er = Fn6067(m, G, I, X)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		e = w
		f = X
		g = H
		h = R
		i = I
		j = Q
		k = x
		l = G
		n = P
		o = 9
		goto a
	}
	goto aq
ar:
	bQ = H + 4
	au = Q + 1
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	bS = base.B2i32(uint32(au) < uint32(bR))
	if uint32(au) < uint32(bR) {
		bN = bS
		H = bQ
		bO = R
		bP = I
		Q = au
		goto ag
	}
	bT = bS
	bU = bQ
	bV = au
	goto as
au:
	m.StepsLeft = b - 1
	ev = Fn8440(m, G)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = w
		f = bW
		g = bX
		h = aR
		i = bY
		j = bZ
		k = x
		l = G
		n = b0
		o = 10
		goto a
	}
	b1 = ev
	goto av
aw:
	m.StepsLeft = b
	return J
}
func Fn7150(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bO, bP, bQ, bR, bS, s, bT, bU, bV, bW, aB, aC, aD, aE, bX int32
	var bY, bZ, b0, b1, b2, b3, h, b4, b5, aF, aG, U, t, i, aH, b6 int32
	var c, j, u, V, aI, aJ, b7, aK, b8, g, aL, W, d, b9, X, ca int32
	var aM, cb, aN, Y, Z, aO, aP, aQ, aR, aS, k, cc, cd, e, ce, cf int32
	var l, cg, aa, ch, ci, aT, ab, aU, ac, v, aV, aW, aX, aY, aZ, a0 int32
	var a1, cj, ck, cl, w, n, a2, a3, cm, a4, x, a5, ad, a6, a7, cn int32
	var a8, a9, ba, ae, bb, co, cp, cq, cr, bc, bd, o, be, bf, bg, af int32
	var bh, cs, bi, bj, y, ag, ah, z, ct, bk, bl, cu, cv, cw, cx, cy int32
	var bm, cz, cA, ai, bn, cB, cC, cD, cE, cF, cG, cH, bo, cI, cJ, A int32
	var cK, aj, ak, cL, bp, cM, cN, cO, cP, cQ, cR, cS, cT, bq, cU, cV int32
	var cW, cX, cY, B, al, am, cZ, br, c0, c1, c2, c3, c4, bs, c5, c6 int32
	var an, bt, c7, c8, c9, da, db, dc, dd, bu, de, df, C, dg, ao, ap int32
	var dh, bv, di, dj, dk, dl, dm, dn, do, dp, bw, dq, dr, ds, bx, dt int32
	var du, aq, D, E, dv, by, dw, dx, dy, dz, dA, bz, dB, dC, ar, bA int32
	var dD, dE, dF, dG, dH, dI, dJ, bB, dK, dL, F, dM, as, at, dN, bC int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, bD, dW, dX, dY, dZ, d0, bE, au int32
	var bF, d1, d2, av, d3, d4, d5, d6, d7, aw, d8, d9, ea, G, ax, bG int32
	var eb, ec, ed, ee, ef, eg, eh, p, ei, ej, bH, ek, bI, ay, el, em int32
	var q, en, bJ, bK, eo, ep, bL, eq, H, r, er, es, et, bM, eu, I int32
	var ev, ew, J, ex, ey, ez, az, eA, eB, eC, K, L, N, eD, eE, eF int32
	var eG, eH, eI, aA, eJ, eK, eL, eM, eN, O, P, Q, R, eO, eP, eQ int32
	var eR, eS, eT, S, eU, eV, eW int32
	var T, bN int64
	_ = cf
	f = 0
	bO = m.G1
	if bO == 2 {
		goto g
	}
	aB = f
	aC = f
	aD = f
	aE = f
h:
	bX = m.G1
	if bX == 2 {
		goto i
	}
	h = f
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	U = aB
	t = aC
	i = aE
	aH = f
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	ag = U
	ah = t
	z = aD
n:
	ct = m.G1
	bk = 0
	if base.B2i32(ct == bk)|base.B2i32(h == bk) != 0 {
		goto o
	}
p:
	cY = m.G1
	if cY == 0 {
		goto q
	}
	B = ag
	al = ah
	am = z
r:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	du = m.G1
	if du == 0 {
		goto u
	}
	aq = B
	D = al
	E = am
v:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	d0 = m.G1
	if d0 == 0 {
		goto y
	}
	bE = aq
	au = D
	bF = E
z:
	d1 = m.G1
	if d1 == 0 {
		goto A
	}
B:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	eN = m.G1
	if eN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = bT
	aC = bW
	aD = bU
	aE = bV
	goto h
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = R
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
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
	h = b3
	goto j
k:
	b5 = m.G0
	aF = b5 - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aG & 1572864
	t = 0
	i = aF
	aH = aG
	goto l
m:
	if U != 0 {
		o = t
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		o = t
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if j&32 != 0 {
		goto F
	}
	u = 104
G:
	V = j & 128
	if V == 0 {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+80)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	g = aK
	aL = u + 44
	W = b8
I:
	T = *(*int64)(unsafe.Add(a, uint32(c+16)))
	d = base.I32_wrap_i64(T)
	if d&1 == 0 {
		goto J
	}
	X = base.I32_wrap_i64(int64(uint64(T) >> 56))
K:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(c+84))))
	if ca < 0 {
		goto L
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if k == aS {
		v = aS
		goto c
	}
	if V == 0 {
		goto M
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g+24)))
	e = cd
N:
	ce = base.I32_div_s(e+8, int32(9))
	cf = base.B2i32(e < 54)
	if e < 54 {
		goto O
	}
	l = 6
P:
	if 536870912 <= uint32(l) {
		goto Q
	}
	cg = base.I32_div_s(e+457, int32(512))
	if e < 54 {
		goto R
	}
	aa = cg
S:
	bN = base.I64_extend_i32_u(aa) * 80
	if base.I32_wrap_i64(int64(uint64(bN)>>32)) != 0 {
		B = aa
		al = k
		am = l
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = 3
	ab = (ch + ci<<(uint(aT)%32) + 15) & -8
	aU = base.I32_wrap_i64(bN) + l<<(uint(aT)%32)
	ac = ab + aU
	if uint32(ac) < uint32(ab) {
		aq = ac
		D = ab
		E = aU
		goto v
	}
	v = ac
c:
	if j&64 != 0 {
		goto T
	}
	aV = 0
U:
	aW = 0
	if aW < X {
		goto V
	}
	aX = aW
W:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aZ = base.I32_wrap_i64(T & 1)
	if aZ == 0 {
		goto X
	}
	w = base.I32_wrap_i64(int64(uint64(T)>>48)) & 255
	n = int32(uint32(d)>>1) & 127
d:
	a2 = aL + (W+aV+aX)<<2 + v + (w+aY-n)<<2
	a3 = aY + 3
	if 20 <= uint32(a3) {
		goto Y
	}
	x = a2
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if a5 != 0 {
		goto aa
	}
	a6 = x
ab:
	if aZ != 0 {
		goto ac
	}
	a7 = 24
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cn&48 != 0 {
		goto ad
	}
	a8 = a7
ae:
	if d == -24 {
		goto af
	}
	a9 = a8
ag:
	ba = a9
ah:
	if V == 0 {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(g+36)))
	cp = *(*int32)(unsafe.Add(a, uint32(g+28)))
	cq = *(*int32)(unsafe.Add(a, uint32(g+32)))
	cr = *(*int32)(unsafe.Add(a, uint32(g+40)))
	bc = co<<2 + (cp+cq)<<3
	bd = cr
aj:
	o = bd<<3 + (bc + (ba + a6))
f:
	if aH&1048576 == 0 {
		y = o
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if be == 0 {
		y = o
		goto e
	}
	bf = o + 120
	bg = *(*int32)(unsafe.Add(a, uint32(be+40)))
	if bg == 0 {
		y = bf
		goto e
	}
	af = bg
	bh = bf
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af+8)))
	bi = bh + cs + 12
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if bj != 0 {
		af = bj
		bh = bi
		goto ak
	}
	y = bi
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
Q:
	ag = e
	ah = k
	z = l
	goto n
F:
	u = 112
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if aI != 0 {
		goto al
	}
	aJ = u
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	g = aI
	aL = aJ
	W = b7 & 8191
	goto I
al:
	aJ = u + 24
	goto am
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	X = b9
	goto K
L:
	aM = 0
	if j&30 != 0 {
		v = aM
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+60)))
	aN = 0
	Y = aM
	Z = aN
	aO = aN
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(Y+cb))))
	aQ = int32(int64(aP&127<<(uint(Z)%32)) | int64(aO))
	aR = Y + 1
	if aP < 0 {
		Y = aR
		Z = Z + 7
		aO = aQ
		goto an
	}
	v = aR + aQ
	goto c
M:
	cc = *(*int32)(unsafe.Add(a, uint32(c+88)))
	e = cc & 8191
	goto N
O:
	l = ce
	goto P
R:
	aa = 0
	goto S
T:
	aV = int32(uint32(W+31) >> 5)
	goto U
V:
	aX = X + 1
	goto W
ao:
	a1 = 0
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cj&48 == a1 {
		w = a0
		n = a1
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cl = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = ck
	n = cl
	goto d
X:
	a0 = 0
	if d != -24 {
		goto ao
	}
	w = a0
	n = 0
	goto d
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if cm != 0 {
		goto ap
	}
	a4 = 0
aq:
	x = a4 + a2
	goto Z
ap:
	a4 = int32(uint32(a3) >> 2)
	goto aq
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 89478486 <= ad {
		bE = x
		au = ad
		bF = n
		goto z
	}
	a6 = ad*24 + x + 4
	goto ab
ac:
	ba = 0
	goto ah
ad:
	a8 = 40
	goto ae
af:
	a9 = a7
	goto ag
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(c+88)))
	bb = 127
	bc = (int32(uint32(ae)>>13)&bb+int32(uint32(j)>>8)&bb)<<3 + int32(uint32(ae)>>18)&28
	bd = int32(uint32(ae) >> 23)
	goto aj
o:
	bl = 0
	cu = m.G1
	if cu == 2 {
		goto ar
	}
	ai = z
	bn = bl
as:
	cB = m.G1
	if cB == 2 {
		goto at
	}
	bo = bl
au:
	cI = m.G1
	if cI == 0 {
		goto av
	}
	aj = ai
	ak = bn
aw:
	cL = m.G1
	bp = 0
	if base.B2i32(cL == bp)|base.B2i32(bo == bp) != 0 {
		goto ax
	}
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 1 {
		O = ag
		P = ah
		Q = z
		R = 0
		goto a
	}
	goto p
ar:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(bm)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ai = cz
	bn = cA
	goto as
aB:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ak
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto aA
at:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bo = cH
	goto au
av:
	cJ = m.G0
	A = cJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 8
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = cK
	ak = A
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25350671, ak)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	br = 0
	c0 = m.G1
	if c0 == 2 {
		goto aC
	}
	an = B
	bt = br
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	bu = br
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	ao = an
	ap = bt
aH:
	dh = m.G1
	bv = 0
	if base.B2i32(dh == bv)|base.B2i32(bu == bv) != 0 {
		goto aI
	}
aJ:
	dj = m.G1
	if dj == 0 {
		goto aK
	}
aL:
	bx = 1
	dt = m.G1
	if dt == bx {
		O = B
		P = al
		Q = am
		R = bx
		goto a
	}
	goto t
aC:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	an = c5
	bt = c6
	goto aD
aM:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ap
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	goto aL
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bu = dd
	goto aF
aG:
	df = m.G0
	C = df - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 80
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = dg
	ap = C
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25350671, ap)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	by = 0
	dw = m.G1
	if dw == 2 {
		goto aN
	}
	ar = D
	bA = by
aO:
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	bB = by
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	as = ar
	at = bA
aS:
	dN = m.G1
	bC = 0
	if base.B2i32(dN == bC)|base.B2i32(bB == bC) != 0 {
		goto aT
	}
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
aW:
	dZ = m.G1
	if dZ == 1 {
		O = aq
		P = D
		Q = E
		R = 2
		goto a
	}
	goto x
aN:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	dC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ar = dB
	bA = dC
	goto aO
aX:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = as
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = at
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto aW
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bB = dJ
	goto aQ
aR:
	dL = m.G0
	F = dL - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	as = dM
	at = F
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5099(m, as, 25350627, at)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	goto B
C:
	av = 0
	d3 = m.G1
	if d3 == 2 {
		goto aY
	}
	G = 25297775
	ax = i
	bG = av
aZ:
	eb = m.G1
	if eb == 2 {
		goto a0
	}
	p = av
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
	bI = av
	ay = bG
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	q = ax
a5:
	en = m.G1
	bJ = 0
	if base.B2i32(en == bJ)|base.B2i32(p == bJ) != 0 {
		goto a6
	}
	bL = G
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	H = bL
	r = q
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
bb:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(p == 1) != 0 {
		goto bc
	}
	I = r
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
	J = H
bf:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(p == 2) != 0 {
		goto bg
	}
	az = J
bh:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(p == 3) != 0 {
		goto bi
	}
bj:
	eC = m.G1
	if eC == 0 {
		goto bk
	}
bl:
	eM = m.G1
	if eM == 1 {
		O = bE
		P = au
		Q = bF
		R = 3
		goto a
	}
	goto D
aY:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	G = d8
	ax = d9
	bG = ea
	goto aZ
b:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = N
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = K
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 12
	goto bl
a0:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	p = eh
	goto a1
a2:
	ej = m.G0
	bH = ej - 16
	m.G0 = bH
	m.StepsLeft = b - 1
	ek = Fn10247(m)
	a = m.M
	b = m.StepsLeft
	bI = ek
	ay = bH
	goto a3
a4:
	if bI != 0 {
		H = G
		r = ax
		goto a9
	}
	em = *(*int32)(unsafe.Add(a, _consts[69]))
	q = em
	goto a5
a6:
	bK = 1
	m.StepsLeft = b - 1
	eo = Fn12712(m, 25399348, 34, bK, q)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bK {
		K = G
		L = q
		N = 0
		goto b
	}
	bL = eo
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn11513(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = r
	goto bb
bc:
	m.StepsLeft = b - 1
	et = Fn9446(m, H, r)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eu = m.G1
	if eu == bM {
		K = H
		L = r
		N = bM
		goto b
	}
	I = et
	goto bd
be:
	ew = *(*int32)(unsafe.Add(a, _consts[70]))
	J = ew
	goto bf
bg:
	m.StepsLeft = b - 1
	ey = Fn5103(m, J, I)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		K = J
		L = I
		N = 2
		goto b
	}
	az = ey
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5299(m, az)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		K = az
		L = I
		N = 3
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dQ, dR, dS, dT, dU, c, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, X, bc, aq, ar, bd, cb int32
	var be, bf, bg, bh, cc, bi, bj, bk, bl, cd, ce, bm, cf, ee, ef, eg int32
	var eh, ei, ej, ek, n, el, cg, as, ch, em, ci, cj, at, au, av, Y int32
	var bn, en, ck, eo, ep, eq, er, es, et, eu, aw, ev, ew, ex, ey, ez int32
	var eA, eB, eC, cl, cm, eD, eE, cn, eF, eG, eH, eI, eJ, eK, co, eL int32
	var eM, eN, eO, eP, cp, eQ, k, eR, bo, cq, cr, cs, o, K, Z, ct int32
	var cu, ax, f, aa, l, g, ab, eS, cv, O, bp, eT, cw, eU, eV, cx int32
	var cy, cz, bq, br, eW, P, eX, eY, eZ, e0, e1, Q, e2, e3, e4, e5 int32
	var e6, e7, i, cA, cB, ay, bs, az, e8, e9, fa, fb, fc, fd, fe, bt int32
	var ff, bu, fg, cC, cD, aA, bv, fh, bw, bx, by, cE, fi, ac, aB, aC int32
	var aD, aE, fj, cF, fk, fl, bz, fm, bA, bB, bC, bD, bE, fn, fo, cG int32
	var fp, cH, aF, fq, cI, cJ, cK, cL, cM, cN, fr, fs, ft, fu, fv, fw int32
	var R, fx, fy, fz, cO, cP, fA, cQ, fB, cR, fC, cS, fD, bF, bG, aG int32
	var aH, fE, fF, fG, cT, fH, v, p, bH, aI, fI, aJ, ad, fJ, bI, fK int32
	var bJ, bK, w, q, bL, fL, bM, fM, fN, fO, fP, fQ, bN, fR, fS, fT int32
	var r, cU, cV, fU, fV, fW, fX, fY, fZ, f0, aK, f1, f2, cW, bO, S int32
	var f3, f4, f5, ae, f6, cX, f7, cY, f8, f9, bP, ga, aL, gb, cZ, gc int32
	var c0, gd, bQ, ge, aM, gf, gg, gh, c1, gi, gj, c2, c3, gk, bR, bS int32
	var bT, gl, gm, gn, gp, gq, gr, bU, gs, gt, gu, c4, gv, s, gw, c5 int32
	var gx, gy, c6, aN, t, gz, c7, gA, c8, gB, gC, gD, gE, c9, da, af int32
	var ag, gF, db, gG, bV, gH, gI, gJ, gK, gL, dc, gM, gN, h, dd, gO int32
	var gP, gQ, gR, gS, gT, gU, bW, gV, de, df, dg, bX, gW, gX, gY, bY int32
	var gZ, dh, g0, g1, aO, g2, g3, di, g4, dj, aP, g5, dk, dl, g6, g7 int32
	var g8, g9, ha, hb, dm, hc, hd, he, dn, hf, do, aQ, hg, aR, hh, hi int32
	var hj, hk, hl, aS, hm, hn, ho, hp, j, dp, dq, ah, hq, hr, hs, ht int32
	var hu, hv, hw, T, hx, hy, dr, ds, aT, bZ, hz, dt, b0, hA, du, hB int32
	var hC, u, hD, aU, hE, aV, dv, dw, ai, b1, hF, hG, dx, hH, aj, hI int32
	var hJ, hK, aW, aX, hL, hM, hN, dy, L, U, V, W, hO, hP, hQ, aY int32
	var hR, hS, hT, dz, hU, ak, al, am, an, ao, hV, hW, hX, hY, hZ, h0 int32
	var aZ, h1, h2, h3, dA, h4, ap, h5, dB, dC, h6, h7, h8, h9, ia, b2 int32
	var ib, ic, id, a0, b3, b4, ie, ig, ih, ii, ij, ik, il, im, dD, dE int32
	var in, io, dF, ip, iq, ir, is, it, iu, iv, b5, iw, ix, iy, dG, iz int32
	var a1, iA, b6, a2, iB, dH, a3, a4, a5, a6, iC, iD, iE, b7, iF, a7 int32
	var a8, a9, N, iG, iH, iI, dI, dJ, ba, iJ, dK, dL, dM, dN, dO, bb int32
	var b8, b9, ca, iK, iL, iM, dP, iN, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, iO, iP, iQ, iR, iS, iT, d, iU, iV, iW int32
	e = 0
	dQ = m.G1
	if dQ == 2 {
		goto w
	}
	X = l0
	bc = l1
	aq = l2
	ar = l3
	bd = l4
	cb = e
	be = e
	bf = e
	bg = e
	bh = e
	cc = e
	bi = e
	bj = e
	bk = e
	bl = e
	cd = e
	ce = e
	bm = e
	cf = e
x:
	ee = m.G1
	if ee == 2 {
		goto y
	}
	n = e
z:
	el = m.G1
	if el == 0 {
		goto A
	}
	at = cb
	au = cc
	av = cd
	Y = ce
	bn = cf
B:
	en = m.G1
	ck = 0
	if base.B2i32(en == ck)|base.B2i32(n == ck) != 0 {
		goto C
	}
	k = bk
D:
	eR = m.G1
	if eR == 0 {
		goto E
	}
	cq = bg
	cr = bi
	cs = bj
	o = bm
F:
	K = X
	Z = bc
	ct = at
	cu = be
	ax = bf
	f = cq
	aa = bh
	l = cr
	g = cs
	ab = bl
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto H
	}
	O = ct
	bp = cu
I:
	eT = m.G1
	if eT == 0 {
		goto J
	}
	bq = O
	br = bp
K:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	cQ = Z
M:
	fB = m.G1
	if fB == 0 {
		goto N
	}
	bF = K
	bG = cQ
	aG = bq
	aH = br
O:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
	cT = bF
Q:
	fH = m.G1
	if fH == 0 {
		goto R
	}
	v = cT
	p = bG
	bH = aG
	aI = aH
j:
	fI = m.G1
	if fI == 0 {
		goto S
	}
	w = bH
	q = aI
	bL = ax
T:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
	s = ab
V:
	gw = m.G1
	if gw == 0 {
		goto W
	}
	aN = bL
	t = aa
X:
	gz = m.G1
	if gz == 0 {
		goto Y
	}
	af = w
	ag = aN
Z:
	gF = m.G1
	if af != 0 {
		goto aa
	}
	db = 1
ab:
	if db != 0 {
		goto ac
	}
	aQ = q
ad:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	ap = af
af:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
	a1 = aQ
ah:
	iA = m.G1
	if iA == 0 {
		goto ai
	}
	a3 = ap
	a4 = a1
	a5 = ag
	a6 = f
aj:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
	b7 = a3
al:
	iF = m.G1
	if iF == 0 {
		bb = b7
		b8 = a4
		b9 = a5
		ca = a6
		goto am
	}
	a7 = b7
	a8 = a4
	a9 = a5
	N = a6
d:
	iG = m.G1
	if iG == 0 {
		goto an
	}
	dL = a7
	dM = a8
	dN = a9
	dO = N
ao:
	bb = dL
	b8 = dM
	b9 = dN
	ca = dO
am:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(n == 8) != 0 {
		goto ap
	}
	dP = b8
aq:
	iN = m.G1
	if iN == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
w:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 76
	dU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dV
	bc = ed
	aq = dW
	ar = dX
	bd = dY
	cb = dZ
	be = d0
	bf = d1
	bg = d2
	bh = d3
	cc = d4
	bi = d5
	bj = d6
	bk = d9
	bl = ea
	cd = d7
	ce = d8
	bm = eb
	cf = ec
	goto x
a:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = J
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bn
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 76
	m.StepsLeft = b
	return
y:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	n = ek
	goto z
A:
	cg = *(*int32)(unsafe.Add(a, uint32(X+24)))
	as = *(*int32)(unsafe.Add(a, uint32(X+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if ch&8192 != 0 {
		goto as
	}
	em = *(*int32)(unsafe.Add(a, uint32(as+12)))
	ci = em
at:
	cj = 12
	at = ci
	au = as
	av = cg
	Y = as + cj
	bn = cg + cj
	goto B
as:
	ci = int32(uint32(ch)>>15) & 127
	goto at
C:
	eo = m.G1
	if eo == 2 {
		goto au
	}
	aw = at
av:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aw
	}
	cl = 0
ax:
	if base.B2i32(ev == 0)|base.B2i32(cl == 0) != 0 {
		goto ay
	}
	cn = aw
az:
	eF = m.G1
	if eF == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		x = X
		y = bc
		z = at
		A = be
		B = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		J = 0
		goto a
	}
	k = cp
	goto D
au:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aw = eu
	goto av
aB:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = cm
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + co
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aw
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + co
	cp = 0
	goto k
aw:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cl = eC
	goto ax
ay:
	cm = 0
	m.StepsLeft = b - 1
	eD = Fn4026(m, cm, aw)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto aB
	}
	cn = eD
	goto az
aA:
	cp = cn
	goto k
E:
	bo = 0
	cq = bo
	cr = bo
	cs = bo
	o = au + 20
	goto F
H:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	O = cv
	bp = cv & 8192
	goto I
J:
	if bp == 0 {
		goto aC
	}
	cx = base.B2i32(uint32(g) < uint32(int32(uint32(O)>>15)&127))
	if uint32(g) < uint32(int32(uint32(O)>>15)&127) {
		v = K
		p = Z
		bH = cx
		aI = Y
		goto j
	}
	cy = cx
	cz = Y
aD:
	bq = cy
	br = cz
	goto K
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	eU = base.B2i32(cw <= g)
	if cw <= g {
		cy = O
		cz = eU
		goto aD
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	v = K
	p = Z
	bH = O
	aI = eV
	goto j
L:
	P = 0
	eX = m.G1
	if eX == 2 {
		goto aE
	}
	i = k
	cA = P
	cB = P
	ay = P
	bs = P
	az = P
aF:
	e8 = m.G1
	if e8 == 2 {
		goto aG
	}
	bt = P
aH:
	ff = m.G1
	if ff != 0 {
		goto aI
	}
	bu = base.B2i32(i == 0)
aJ:
	fg = m.G1
	if fg == 0 {
		goto aK
	}
	aA = bu
	bv = cB
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
	ac = aA
	aB = bv
	aC = ay
	aD = bs
	aE = az
aN:
	fj = m.G1
	cF = 0
	if base.B2i32(fj == cF)|base.B2i32(bt == cF) != 0 {
		goto aO
	}
	bz = aB
aP:
	fm = m.G1
	if fm == 0 {
		goto aQ
	}
aR:
	bA = ac
	bB = bz
	bC = aC
	bD = aD
	bE = aE
l:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(bt == 1) != 0 {
		goto aS
	}
	cH = i
aT:
	aF = cH
e:
	fq = m.G1
	if fq == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cP = 1
	fA = m.G1
	if fA == cP {
		x = K
		y = Z
		z = bq
		A = br
		B = ax
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = cP
		goto a
	}
	cQ = cO
	goto M
aE:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 24
	e1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = e2
	cA = e7
	cB = e6
	ay = e3
	bs = e4
	az = e5
	goto aF
n:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cN
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cM
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 24
	cO = 0
	goto m
aG:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bt = fe
	goto aH
aI:
	bu = cA
	goto aJ
aK:
	if bu != 0 {
		aF = i
		goto e
	}
	if i&3 != 0 {
		aF = i
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = cC & 2048
	if cD != 0 {
		aF = i
		goto e
	}
	aA = cC & 16789504
	bv = cD
	goto aL
aM:
	if aA != 0 {
		bA = aA
		bB = bv
		bC = ay
		bD = bs
		bE = az
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bx = i + 16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by <= bw {
		bA = bw
		bB = by
		bC = ay
		bD = bx
		bE = az
		goto l
	}
	cE = i + 20
	fi = *(*int32)(unsafe.Add(a, uint32(cE)))
	ac = bw
	aB = by
	aC = fi
	aD = bx
	aE = cE
	goto aN
aO:
	m.StepsLeft = b - 1
	fk = Fn5861(m, aC, ac, 4, aB)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		cI = ac
		cJ = aB
		cK = aC
		cL = aD
		cM = aE
		cN = 0
		goto n
	}
	bz = fk
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	goto aR
aS:
	m.StepsLeft = b - 1
	fo = Fn7679(m, i)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fp = m.G1
	if fp == cG {
		cI = bA
		cJ = bB
		cK = bC
		cL = bD
		cM = bE
		cN = cG
		goto n
	}
	cH = fo
	goto aT
aU:
	cO = aF
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(K+24))) = k
	cR = K + 16
	fC = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = K + 12
	fD = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	bF = cS
	bG = cR
	aG = fC
	aH = fD
	goto O
P:
	m.StepsLeft = b - 1
	fF = Fn4095(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		x = bF
		y = bG
		z = aG
		A = aH
		B = ax
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = 2
		goto a
	}
	cT = fF
	goto Q
R:
	m.StepsLeft = b
	return
S:
	aJ = 0
	ad = *(*int32)(unsafe.Add(a, uint32(aI+l)))
	fJ = base.B2i32(ad == aJ)
	if ad == aJ {
		bJ = aJ
		bK = fJ
		goto o
	}
	bI = ad & 3
	if bI != 0 {
		bJ = aJ
		bK = bI
		goto o
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ad)))
	bJ = base.B2i32(fK&31 == 5)
	bK = bI
o:
	w = bJ
	q = ad
	bL = bK
	goto T
U:
	bM = 0
	fM = m.G1
	if fM == 2 {
		goto aV
	}
	r = q
	cU = bM
	cV = bM
aW:
	fU = m.G1
	if fU == 2 {
		goto aX
	}
	aK = bM
aY:
	f1 = m.G1
	if f1 == 0 {
		goto aZ
	}
	bO = cU
	S = cV
a0:
	f3 = m.G1
	if f3 == 0 {
		goto a1
	}
	ae = bO
a2:
	f6 = m.G1
	if ae != 0 {
		goto a3
	}
	cX = 1
a4:
	if cX != 0 {
		goto a5
	}
	aL = ae
a6:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aK == 1) != 0 {
		goto a7
	}
	bQ = r
a8:
	ge = m.G1
	if ge == 0 {
		goto a9
	}
	aM = bQ
ba:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(aK == 2) != 0 {
		goto bb
	}
	c1 = aM
bc:
	gi = m.G1
	if gi == 0 {
		goto bd
	}
	c2 = c1
be:
	c3 = c2
bf:
	gk = m.G1
	if gk == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gv = m.G1
	if gv == 1 {
		x = v
		y = p
		z = w
		A = q
		B = bL
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = 3
		goto a
	}
	s = c4
	goto V
aV:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(bN)))
	fS = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	r = fR
	cU = fT
	cV = fS
	goto aW
f:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = bT
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = S
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	c4 = 0
	goto p
aX:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aK = f0
	goto aY
aZ:
	f2 = m.G0
	cW = f2 - 16
	m.G0 = cW
	bO = base.B2i32(r == 0)
	S = cW
	goto a0
a1:
	if bO != 0 {
		goto q
	}
	if r&3 != 0 {
		goto q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f4&31 == 5 {
		c3 = r
		goto bf
	}
q:
	f5 = *(*int32)(unsafe.Add(a, _consts[71]))
	ae = f5
	goto a2
a3:
	cX = f6
	goto a4
a5:
	f7 = m.G1
	cY = 0
	if base.B2i32(f7 == cY)|base.B2i32(aK == cY) != 0 {
		goto bh
	}
	bP = ae
bi:
	ga = m.G1
	if ga == 0 {
		goto bj
	}
bk:
	aL = bP
	goto a6
bh:
	m.StepsLeft = b - 1
	f8 = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bR = r
		bS = ae
		bT = 0
		goto f
	}
	bP = f8
	goto bi
bj:
	*(*int32)(unsafe.Add(a, _consts[71])) = bP
	goto bk
a7:
	cZ = 0
	m.StepsLeft = b - 1
	gc = Fn11096(m, r, aL, cZ, cZ, r)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gd = m.G1
	if gd == c0 {
		bR = r
		bS = aL
		bT = c0
		goto f
	}
	bQ = gc
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bQ
	aM = S + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	gg = Fn9649(m, aM)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		bR = aM
		bS = aL
		bT = 2
		goto f
	}
	c1 = gg
	goto bc
bd:
	gj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c2 = gj
	goto be
bg:
	m.G0 = S + 16
	c4 = c3
	goto p
W:
	c5 = s + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gx&32 != 0 {
		goto bl
	}
	c6 = c5
bm:
	aN = base.B2i32(w == 0)
	t = c6
	goto X
bl:
	gy = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gy
	goto bm
Y:
	if aN != 0 {
		goto g
	}
	switch p - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		a7 = w
		a8 = q
		a9 = aN
		N = f
		goto d
	default:
	}
g:
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gC != 0 {
		goto r
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gD == 47 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
r:
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	c9 = 0
	da = (base.B2i32(gE != c9) | w) & 1
	if da == c9 {
		goto bp
	}
bq:
	af = base.B2i32(w == 0)
	ag = da
	goto Z
bn:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gB = base.B2i32(c8 == 47)
	if c8 == 47 {
		a7 = w
		a8 = q
		a9 = gB
		N = f
		goto d
	}
	goto g
bo:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gA = base.B2i32(c7 == 126)
	if c7 == 126 {
		goto g
	}
	a7 = w
	a8 = q
	a9 = gA
	N = f
	goto d
bp:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto bq
aa:
	db = gF
	goto ab
ac:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(n == 4) != 0 {
		goto br
	}
	do = q
bs:
	aQ = do
	goto ad
br:
	bV = 0
	gH = m.G1
	if gH == 2 {
		goto bt
	}
	h = q
	dd = bV
bu:
	gO = m.G1
	if gO == 2 {
		goto bv
	}
	bW = bV
bw:
	gV = m.G1
	if gV == 0 {
		goto bx
	}
	dg = bV
	bX = dd
by:
	gW = m.G1
	if gW == 0 {
		goto bz
	}
	bY = bX
bA:
	gZ = m.G1
	dh = 0
	if base.B2i32(gZ == dh)|base.B2i32(bW == dh) != 0 {
		goto bB
	}
	aO = h
bC:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(bW == 1) != 0 {
		goto bD
	}
	dj = aO
bE:
	aP = dj
h:
	g5 = m.G1
	if g5 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hf = m.G1
	if hf == 1 {
		x = v
		y = p
		z = af
		A = q
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 4
		goto a
	}
	do = dn
	goto bs
bt:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)))
	gN = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	h = gM
	dd = gN
	goto bu
t:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dl
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dk
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bY
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	dn = 0
	goto s
bv:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	bW = gU
	goto bw
bx:
	de = h & 3
	if h == 0 {
		goto i
	}
	if de != 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if df&16415 != 16389 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = df & -16411
i:
	dg = base.B2i32(h == 0)
	bX = de
	goto by
bz:
	if dg != 0 {
		aP = h
		goto h
	}
	if bX != 0 {
		aP = h
		goto h
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gX&8 != 0 {
		aP = h
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bY = gY
	goto bA
bB:
	m.StepsLeft = b - 1
	g0 = Fn9557(m, h, bY)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		dk = h
		dl = 0
		goto t
	}
	aO = g0
	goto bC
bD:
	m.StepsLeft = b - 1
	g3 = Fn7679(m, aO)
	a = m.M
	b = m.StepsLeft
	di = 1
	g4 = m.G1
	if g4 == di {
		dk = aO
		dl = di
		goto t
	}
	dj = g3
	goto bE
bF:
	dn = aP
	goto s
ae:
	aR = 0
	hh = m.G1
	if hh == 2 {
		goto bG
	}
	j = s
	dp = aR
	dq = aR
	ah = aR
bH:
	hq = m.G1
	if hq == 2 {
		goto bI
	}
	T = aR
bJ:
	hx = m.G1
	if hx == 0 {
		goto bK
	}
	aT = dp
	bZ = dq
bL:
	hz = m.G1
	if aT != 0 {
		goto bM
	}
	dt = 1
bN:
	b0 = 0
	hA = m.G1
	if base.B2i32(hA == b0)|base.B2i32(T == b0) != 0 {
		goto bO
	}
	du = b0
bP:
	if du != 0 {
		goto bQ
	}
	u = bZ
bR:
	hD = m.G1
	if hD != 0 {
		goto bS
	}
	aU = base.B2i32(u&-3 == 0)
bT:
	hE = m.G1
	if hE == 0 {
		goto bU
	}
	ai = aU
	b1 = ah
bV:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(T == 1) != 0 {
		goto bW
	}
	aj = b1
bX:
	hI = m.G1
	if hI == 0 {
		goto bY
	}
	aW = ai
	aX = u
bZ:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(T == 2) != 0 {
		goto b0
	}
	dy = j
b1:
	L = dy
	U = aW
	V = aX
	W = aj
c:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(T == 3) != 0 {
		goto b2
	}
	aY = L
b3:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(T == 4) != 0 {
		goto b4
	}
	dz = aY
b5:
	hU = m.G1
	if hU == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		x = v
		y = p
		z = af
		A = aQ
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 5
		goto a
	}
	ap = dA
	goto af
bG:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aS)))
	hn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	j = hm
	dp = hp
	dq = ho
	ah = hn
	goto bH
b:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ao
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = an
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 16
	dA = 0
	goto u
bI:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	T = hw
	goto bJ
bK:
	hy = *(*int32)(unsafe.Add(a, uint32(j)))
	dr = 127
	ds = int32(uint32(hy)>>22) & dr
	aT = base.B2i32(ds != dr)
	bZ = ds
	goto bL
bM:
	dt = hz
	goto bN
bO:
	du = dt
	goto bP
bQ:
	m.StepsLeft = b - 1
	hB = Fn4623(m, j)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		ak = j
		al = aT
		am = bZ
		an = ah
		ao = 0
		goto b
	}
	u = hB
	goto bR
bS:
	aU = aT
	goto bT
bU:
	if aU != 0 {
		L = j
		U = aU
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	aV = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if aV == u {
		L = j
		U = aV
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	dw = base.B2i32(dv == 0)
	if dv == 0 {
		L = j
		U = aV
		V = u
		W = dw
		goto c
	}
	ai = aV
	b1 = dw
	goto bV
bW:
	m.StepsLeft = b - 1
	hG = Fn9575(m, j)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hH = m.G1
	if hH == dx {
		ak = j
		al = ai
		am = u
		an = b1
		ao = dx
		goto b
	}
	aj = hG
	goto bX
bY:
	if aj != 0 {
		L = j
		U = ai
		V = u
		W = aj
		goto c
	}
	m.StepsLeft = b - 1
	hJ = Fn4630(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hK = Fn4630(m, ai)
	a = m.M
	b = m.StepsLeft
	aW = hK
	aX = hJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	hM = Fn9600(m, j, aX, aW)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		ak = j
		al = aW
		am = aX
		an = aj
		ao = 2
		goto b
	}
	dy = hM
	goto b1
b2:
	m.StepsLeft = b - 1
	hP = Fn5461(m, L)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		ak = L
		al = U
		am = V
		an = W
		ao = 3
		goto b
	}
	aY = hP
	goto b3
b4:
	m.StepsLeft = b - 1
	hS = Fn9608(m, aY)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		ak = aY
		al = U
		am = V
		an = W
		ao = 4
		goto b
	}
	dz = hS
	goto b5
b6:
	dA = dz
	goto u
ag:
	dB = 2
	dC = 0
	h6 = m.G1
	if h6 == dB {
		goto b7
	}
	a0 = dB
	b3 = ap
	b4 = dC
b8:
	ie = m.G1
	ig = m.G1
	if ig == 2 {
		goto b9
	}
	dD = dC
ca:
	if base.B2i32(ie == 0)|base.B2i32(dD == 0) != 0 {
		goto cb
	}
	dF = a0
cc:
	ip = m.G1
	if ip == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iz = m.G1
	if iz == 1 {
		x = v
		y = p
		z = ap
		A = aQ
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 6
		goto a
	}
	a1 = dG
	goto ah
b7:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 12
	ia = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(b2)))
	ic = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	id = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	a0 = ib
	b3 = ic
	b4 = id
	goto b8
ce:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = dE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a0
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	dG = 0
	goto v
b9:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dD = im
	goto ca
cb:
	dE = 0
	m.StepsLeft = b - 1
	in = Fn5488(m, a0, b3, b4, dE)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto ce
	}
	dF = in
	goto cc
cd:
	dG = dF
	goto v
ai:
	if a1 == 2 {
		goto cf
	}
	b6 = a1
cg:
	a2 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	iB = base.B2i32(f < a2)
	if f < a2 {
		goto ch
	}
	dH = f
ci:
	a3 = b6
	a4 = a2
	a5 = iB
	a6 = dH
	goto aj
cf:
	b6 = ap
	goto cg
ch:
	dH = a2
	goto ci
ak:
	m.StepsLeft = b - 1
	iD = Fn9553(m, a3)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		x = v
		y = p
		z = a3
		A = a4
		B = a5
		C = a6
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 7
		goto a
	}
	b7 = iD
	goto al
an:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if iH&32 != 0 {
		goto cj
	}
	iI = *(*int32)(unsafe.Add(a, uint32(av+20)))
	dI = iI
ck:
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+l)))
	ba = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	iJ = base.B2i32(N < ba)
	if N < ba {
		goto cl
	}
	dK = N
cm:
	dL = dJ
	dM = ba
	dN = iJ
	dO = dK
	goto ao
cj:
	dI = bn
	goto ck
cl:
	dK = ba
	goto cm
ap:
	m.StepsLeft = b - 1
	iL = Fn4046(m, k, bb)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		x = v
		y = p
		z = bb
		A = b8
		B = b9
		C = ca
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 8
		goto a
	}
	dP = iL
	goto aq
ar:
	K = v
	Z = p
	ct = bb
	cu = dP
	ax = b9
	f = ca
	aa = t
	l = l + 4
	g = g + 1
	ab = s
	goto G
}
func Fn7615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c2, c3, c4, c5, c6, J, c7, c8, c9, da, db, dc, d, y, w int32
	var bL, bM, bN, dd, de, df, dg, dh, di, dj, e, dk, bO, a0, z, p int32
	var dl, al, dm, bP, bQ, bR, a1, dn, bS, do, dp, a2, dq, W, dr, bT int32
	var ds, bU, dt, K, du, dv, dw, dx, bV, X, dy, am, dz, an, dA, dB int32
	var dC, L, dD, N, ao, dE, dF, bW, ap, bX, A, x, a3, a4, a5, dG int32
	var bY, bZ, dH, b0, dI, a6, a7, aq, dJ, ar, b1, b2, b3, as, a8, a9 int32
	var ba, bb, bc, dK, bd, dL, dM, dN, dO, dP, be, dQ, dR, dS, Y, b4 int32
	var b5, dT, dU, dV, dW, dX, dY, dZ, b6, d0, b7, d1, at, au, d2, b8 int32
	var bf, d3, d4, B, d5, bg, b9, d6, ca, cb, d7, d8, d9, ea, eb, ec int32
	var bh, ed, ee, ef, cc, eg, bi, eh, f, c, q, av, bj, Z, ei, ej int32
	var cd, ce, cf, ek, bk, bl, bm, O, aa, el, cg, aw, em, ch, ci, cj int32
	var bn, en, eo, ep, eq, er, es, ck, et, eu, ax, bo, ev, ew, ex, ey int32
	var ez, eA, eB, eC, cl, eD, eE, cm, eF, eG, eH, eI, eJ, eK, eL, cn int32
	var eM, eN, eO, co, eP, bp, eQ, ab, eR, eS, eT, cp, C, eU, eV, eW int32
	var P, eX, bq, eY, eZ, e0, e1, e2, ay, e3, e4, e5, e6, Q, D, cq int32
	var cr, e7, e8, e9, fa, fb, fc, fd, ac, fe, ff, cs, r, az, fg, ct int32
	var fh, cu, fi, fj, br, fk, t, fl, ad, fm, fn, fo, fp, cv, fq, bs int32
	var fr, ae, fs, aA, aB, ft, cw, fu, fv, fw, fx, aC, fy, cx, fz, fA int32
	var cy, bt, fB, aD, aE, aF, aG, fC, fD, fE, fF, fG, fH, aH, fI, fJ int32
	var fK, cz, fL, o, fM, fN, fO, E, fP, R, fQ, fR, fS, cA, fT, fU int32
	var fV, fW, fX, bu, fY, fZ, f0, S, af, cB, f1, f2, f3, f4, f5, f6 int32
	var f7, aI, f8, cC, f9, aJ, cD, ga, cE, gb, gc, bv, gd, u, ge, aK int32
	var gf, gg, gh, gi, cF, gj, bw, gk, T, gl, gm, gn, cG, ag, gp, gq int32
	var bx, by, bz, gr, gs, gt, gu, gv, gw, bA, gx, gy, gz, bB, gA, aL int32
	var gB, aM, gC, gD, gE, gF, gG, gH, gI, gJ, F, gK, gL, gM, gN, gO int32
	var gP, gQ, cH, gR, cI, gS, bC, gT, cJ, cK, gU, gV, gW, gX, gY, gZ int32
	var g0, cL, g1, g2, g3, g4, g5, bD, g6, aN, g7, aO, g8, g9, ha, hb int32
	var hc, hd, he, hf, G, hg, hh, hi, hj, hk, hl, hm, cM, hn, cN, ho int32
	var bE, hp, cO, cP, hq, hr, hs, ht, hu, hv, hw, cQ, hx, hy, hz, hA int32
	var hB, bF, hC, bG, hD, aP, hE, bH, hF, hG, hH, hI, hJ, aQ, hK, hL int32
	var hM, hN, U, H, cR, cS, hO, hP, hQ, hR, hS, hT, hU, ah, hV, hW int32
	var cT, s, aR, hX, cU, hY, cV, hZ, h0, bI, h1, v, h2, ai, h3, h4 int32
	var h5, h6, cW, h7, bJ, h8, aj, h9, aS, aT, ia, cX, ib, ic, id, ie int32
	var aU, ig, cY, ih, ii, cZ, bK, ij, aV, aW, aX, aY, ik, il, im, in int32
	var io, ip, aZ, iq, ir, is, c0, it, c1, I, iu, g, h, i, j, k int32
	var l, n, iv, iw, ix, iy, iz, iA, V, iB, iC, iD int32
	ak = 0
	c2 = m.G1
	if c2 == 2 {
		goto C
	}
	d = l0
	y = l1
	w = l2
	bL = ak
	bM = ak
	bN = ak
D:
	dd = m.G1
	if dd == 2 {
		goto E
	}
	e = ak
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	a0 = bL
	z = bM
	p = bN
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	al = a0
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	a1 = al
L:
	dn = m.G1
	bS = 0
	if base.B2i32(dn == bS)|base.B2i32(e == bS) != 0 {
		goto M
	}
	a2 = a1
N:
	dq = m.G1
	if dq == 0 {
		X = a2
		goto e
	}
	W = a2
f:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	K = W
P:
	du = m.G1
	if base.B2i32(du == 0)&(K&1) != 0 {
		goto Q
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bV = K
S:
	X = bV
e:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	am = X
U:
	dz = m.G1
	if dz == 0 {
		goto V
	}
	an = y
W:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	L = an
Y:
	dD = m.G1
	if dD == 0 {
		goto Z
	}
	N = am
	ao = z
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
	as = d
	a8 = L
	a9 = w
	ba = N
	bb = ao
	bc = p
ac:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bi = as
ae:
	eh = m.G1
	if eh == 0 {
		goto af
	}
	f = bi
	c = a8
	q = a9
	av = ba
	bj = bb
	Z = bc
r:
	ei = m.G1
	if ei == 0 {
		goto ag
	}
	bm = av
	O = bj
	aa = Z
ah:
	el = m.G1
	if el == 0 {
		goto ai
	}
	aw = bm
aj:
	em = m.G1
	if em == 0 {
		goto ak
	}
	bn = aw
al:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	bp = bn
an:
	eQ = m.G1
	if eQ == 0 {
		C = bp
		goto s
	}
	ab = bp
g:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
	cp = ab
ap:
	C = cp
s:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	P = aa
ar:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
	o = O
at:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	E = C
av:
	fP = m.G1
	if fP != 0 {
		goto aw
	}
	R = base.B2i32(1 < E)
ax:
	fQ = m.G1
	if fQ == 0 {
		goto ay
	}
az:
	fR = m.G1
	if fR == 0 {
		goto aA
	}
aB:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
	aL = f
aD:
	gB = m.G1
	if gB == 0 {
		goto aE
	}
	aM = aL
aF:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
	aN = aM
aH:
	g7 = m.G1
	if g7 == 0 {
		goto aI
	}
	aO = aN
aJ:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
	bG = aO
aL:
	hD = m.G1
	if hD|bG == 0 {
		I = o
		goto b
	}
	aP = bG
h:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	c1 = o
aN:
	I = c1
b:
	iu = m.G1
	if iu == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 24
	c6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	da = *(*int32)(unsafe.Add(a, uint32(J)+16))
	db = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = c7
	y = dc
	w = c8
	bL = c9
	bM = da
	bN = db
	goto D
a:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = n
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = l
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 24
	m.StepsLeft = b
	return 0
E:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	e = dj
	goto F
G:
	bO = 1
	a0 = 4
	z = bO
	p = d & bO
	goto H
I:
	if p != 0 {
		X = a0
		goto e
	}
	al = base.B2i32(d == 0)
	goto J
K:
	if al != 0 {
		W = al
		goto f
	}
	bP = d & 2
	if bP != 0 {
		W = bP
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = base.B2i32(bQ&31 != 10)
	if bQ&31 != 10 {
		W = bR
		goto f
	}
	a1 = bR
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn4344(m, d)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = d
		h = y
		i = w
		j = a1
		k = z
		l = p
		n = 0
		goto a
	}
	a2 = do
	goto N
O:
	bT = 0
	m.StepsLeft = b - 1
	ds = Fn10915(m, d, 3121, bT, bT)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dt = m.G1
	if dt == bU {
		g = d
		h = y
		i = w
		j = W
		k = z
		l = p
		n = bU
		goto a
	}
	K = ds
	goto P
Q:
	X = K >> 1
	goto e
R:
	m.StepsLeft = b - 1
	dw = Fn7484(m, K)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = d
		h = y
		i = w
		j = K
		k = z
		l = p
		n = 2
		goto a
	}
	bV = dw
	goto S
T:
	am = base.F64_lt(base.F64_convert_i32_s(X), base.F64_add(base.F64_mul(base.F64_convert_i32_s(y), float64(-0.415241)), float64(-0.125)))
	goto U
V:
	if am != 0 {
		I = z
		goto b
	}
	an = 0 - y
	goto W
X:
	m.StepsLeft = b - 1
	dB = Fn7492(m, 10, an)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = d
		h = an
		i = w
		j = am
		k = z
		l = p
		n = 3
		goto a
	}
	L = dB
	goto Y
Z:
	N = L & 1
	ao = base.B2i32(p == 0)
	goto aa
ab:
	if ao != 0 {
		f = d
		c = L
		q = w
		av = N
		bj = ao
		Z = p
		goto r
	}
	dF = base.B2i32(N == 0)
	if N == 0 {
		f = d
		c = L
		q = w
		av = N
		bj = dF
		Z = p
		goto r
	}
	bW = 1
	ap = d >> (uint(bW) % 32)
	bX = d >> 31
	A = ap ^ bX - bX
	x = L >> (uint(bW) % 32)
	a3 = base.I32_div_s(x, int32(2))
	switch w {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	b0 = a3 + A - 1
	dI = base.I32_rem_s(b0, x)
	a6 = A
	a7 = p
	aq = b0 - dI
t:
	dJ = base.B2i32(ap < 0)
	if ap < 0 {
		goto aR
	}
	ar = aq
aS:
	b1 = 0
	b2 = base.B2i32(ar+1073741824 < b1)
	if b2 == b1 {
		goto aT
	}
	as = ar
	a8 = b2
	a9 = dJ
	ba = a6
	bb = ap
	bc = a7
	goto ac
aP:
	bZ = a3 + A
	dH = base.I32_rem_s(bZ, x)
	a6 = A
	a7 = p
	aq = bZ - dH
	goto t
aQ:
	a4 = base.I32_div_s(a3+A, x)
	a5 = x * a4
	dG = base.B2i32((a5-A)<<1 == x)
	if (a5-A)<<1 == x {
		goto aU
	}
	bY = a4
aV:
	a6 = dG
	a7 = a5
	aq = bY * x
	goto t
aU:
	bY = a4 & -2
	goto aV
aR:
	ar = 0 - aq
	goto aS
aT:
	b3 = 1
	m.StepsLeft = b
	return ar<<(uint(b3)%32) | b3
ad:
	bd = 0
	dL = m.G1
	if dL == 2 {
		goto aW
	}
	Y = as
	b4 = bd
	b5 = bd
aX:
	dT = m.G1
	if dT == 2 {
		goto aY
	}
	b6 = bd
aZ:
	d0 = m.G1
	if d0 == 0 {
		goto a0
	}
	at = b4
	au = b5
a1:
	d2 = m.G1
	b8 = 0
	if base.B2i32(d2 == b8)|base.B2i32(b6 == b8) != 0 {
		goto a2
	}
	B = at
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eg = m.G1
	if eg == 1 {
		g = as
		h = a8
		i = a9
		j = ba
		k = bb
		l = bc
		n = 4
		goto a
	}
	bi = cc
	goto ae
aW:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(be)))
	dR = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(be)+8))
	Y = dQ
	b4 = dR
	b5 = dS
	goto aX
a5:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Y
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = au
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	cc = 0
	goto u
aY:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	b6 = dZ
	goto aZ
a0:
	b7 = Y >> 31
	d1 = *(*int32)(unsafe.Add(a, _consts[72]))
	at = d1
	au = b7 ^ Y - b7
	goto a1
a2:
	bf = 1
	m.StepsLeft = b - 1
	d3 = Fn4236(m, at, bf, bf)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bf {
		goto a5
	}
	B = d3
	goto a3
a4:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg&16384 != 0 {
		goto a6
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = au
	ca = bg
	cb = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = cb
	if Y < 0 {
		goto a8
	}
a9:
	cc = B
	goto u
a6:
	b9 = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	ca = b9
	cb = au
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(B))) = ca & -8193
	goto a9
af:
	m.StepsLeft = b
	return bi
ag:
	ej = base.B2i32(c == 0)
	if c == 0 {
		bk = ej
		bl = Z
		goto v
	}
	cd = c & 3
	if cd != 0 {
		bk = cd
		bl = Z
		goto v
	}
	ce = 1
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	ek = base.B2i32(cf&31 == 4)
	if cf&31 == 4 {
		I = ce
		goto b
	}
	bk = ce
	bl = ek
v:
	bm = base.B2i32(av == 0)
	O = bk
	aa = bl
	goto ah
ai:
	if bm != 0 {
		aw = base.B2i32(c == 0)
		goto aj
	}
	cg = 1
	C = c>>(uint(cg)%32) | cg
	goto s
ak:
	if aw != 0 {
		ab = aw
		goto g
	}
	ch = c & 2
	if ch != 0 {
		ab = ch
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = base.B2i32(ci&31 != 10)
	if ci&31 != 10 {
		ab = cj
		goto g
	}
	bn = cj
	goto al
am:
	eo = m.G1
	if eo == 2 {
		goto ba
	}
	ax = c
	bo = 5
bb:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto bc
	}
	cl = 0
bd:
	if base.B2i32(ev == 0)|base.B2i32(cl == 0) != 0 {
		goto be
	}
	cm = ax
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eP = m.G1
	if eP == 1 {
		g = f
		h = c
		i = q
		j = bn
		k = O
		l = aa
		n = 5
		goto a
	}
	bp = co
	goto an
ba:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(ck)))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	ax = et
	bo = eu
	goto bb
bh:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bo
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	co = 0
	goto w
bc:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cl = eC
	goto bd
be:
	m.StepsLeft = b - 1
	eD = Fn4320(m, ax, bo, 3697)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bh
	}
	cm = eD
	goto bf
bg:
	co = cm
	goto w
ao:
	m.StepsLeft = b - 1
	eS = Fn7528(m, c, 5)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = f
		h = c
		i = q
		j = ab
		k = O
		l = aa
		n = 6
		goto a
	}
	cp = eS
	goto ap
aq:
	m.StepsLeft = b - 1
	eV = Fn7500(m, f, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		g = f
		h = c
		i = q
		j = C
		k = O
		l = aa
		n = 7
		goto a
	}
	P = eV
	goto ar
as:
	bq = 0
	eY = m.G1
	if eY == 2 {
		goto bi
	}
	Q = f
	D = P
	cq = bq
	cr = bq
bj:
	e7 = m.G1
	if e7 == 2 {
		goto bk
	}
	ac = bq
bl:
	fe = m.G1
	if fe == 0 {
		goto bm
	}
	r = cq
	az = cr
bn:
	fg = m.G1
	if az != 0 {
		goto bo
	}
	ct = 1
bp:
	if ct != 0 {
		goto bq
	}
	t = Q
br:
	fl = m.G1
	if fl != 0 {
		goto bs
	}
	ad = base.B2i32(t == 0)
bt:
	fm = m.G1
	if fm == 0 {
		goto bu
	}
bv:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(ac == 1) != 0 {
		goto bw
	}
	bs = t
bx:
	fr = m.G1
	if fr == 0 {
		bt = bs
		goto x
	}
	ae = bs
i:
	fs = m.G1
	if fs == 0 {
		goto by
	}
	aA = ae
	aB = D
bz:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(ac == 2) != 0 {
		goto bA
	}
bB:
	fv = m.G1
	if fv == 0 {
		goto bC
	}
	aC = aA
bD:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(ac == 3) != 0 {
		goto bE
	}
	cy = aC
bF:
	bt = cy
x:
	fB = m.G1
	if fB == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fL = m.G1
	if fL == 1 {
		g = f
		h = c
		i = q
		j = C
		k = O
		l = P
		n = 8
		goto a
	}
	o = cz
	goto at
bi:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 16
	e2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Q = e3
	D = e6
	cq = e4
	cr = e5
	goto bj
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aG
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	cz = 0
	goto y
bk:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ac = fd
	goto bl
bm:
	ff = m.G0
	cs = ff - 16
	m.G0 = cs
	r = cs
	az = base.B2i32(Q&1 == 0)
	goto bn
bo:
	ct = fg
	goto bp
bq:
	fh = m.G1
	cu = 0
	if base.B2i32(fh == cu)|base.B2i32(ac == cu) != 0 {
		goto bH
	}
	br = Q
bI:
	fk = m.G1
	if fk == 0 {
		bt = br
		goto x
	}
	t = br
	goto br
bH:
	m.StepsLeft = b - 1
	fi = Fn7503(m, Q, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		aD = Q
		aE = D
		aF = az
		aG = 0
		goto c
	}
	br = fi
	goto bI
bs:
	ad = az
	goto bt
bu:
	if ad != 0 {
		ae = t
		goto i
	}
	if t&2 != 0 {
		ae = t
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if fn&31 != 10 {
		ae = t
		goto i
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	fp = Fn4315(m, t, D)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fq = m.G1
	if fq == cv {
		aD = t
		aE = D
		aF = ad
		aG = cv
		goto c
	}
	bs = fp
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	aA = r + 12
	aB = r + 8
	goto bz
bA:
	cw = 1
	m.StepsLeft = b - 1
	Fn7463(m, aA, aB, cw)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cw {
		aD = aA
		aE = aB
		aF = ad
		aG = 2
		goto c
	}
	goto bB
bC:
	fw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = fx
	goto bD
bE:
	cx = 1
	m.StepsLeft = b - 1
	fz = Fn10915(m, aC, 45, cx, r)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cx {
		aD = aC
		aE = aB
		aF = ad
		aG = 3
		goto c
	}
	cy = fz
	goto bF
bG:
	m.G0 = r + 16
	cz = bt
	goto y
au:
	m.StepsLeft = b - 1
	fN = Fn7539(m, P, C)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		g = f
		h = c
		i = q
		j = C
		k = o
		l = P
		n = 9
		goto a
	}
	E = fN
	goto av
aw:
	R = P
	goto ax
ay:
	if R != 0 {
		aP = f
		goto h
	}
	if E != 1 {
		I = o
		goto b
	}
	goto az
aA:
	switch q {
	case 0:
		aM = f
		goto aF
	case 1:
	default:
		aO = f
		goto aJ
	}
	goto aB
aC:
	cA = 0
	fT = m.G1
	if fT == 2 {
		goto bJ
	}
	S = o
	af = c
	cB = cA
bK:
	f1 = m.G1
	if f1 == 2 {
		goto bL
	}
	aI = cA
bM:
	f8 = m.G1
	cC = 1
	f9 = m.G1
	if f9 != 0 {
		goto bN
	}
	aJ = base.B2i32(S&cC == 0)
bO:
	if aJ != 0 {
		goto bP
	}
	cD = cC
bQ:
	if cD != 0 {
		goto bR
	}
	u = S
bS:
	ge = m.G1
	if ge != 0 {
		goto bT
	}
	aK = base.B2i32(u == 0)
bU:
	gf = m.G1
	if gf == 0 {
		goto bV
	}
bW:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(aI == 1) != 0 {
		goto bX
	}
	bw = u
bY:
	gk = m.G1
	if gk == 0 {
		ag = bw
		goto z
	}
	T = bw
j:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(aI == 2) != 0 {
		goto bZ
	}
	cG = T
b0:
	ag = cG
z:
	gp = m.G1
	if gp == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gA = m.G1
	if gA == 1 {
		g = f
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 10
		goto a
	}
	aL = bB
	goto aD
bJ:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bu)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	S = fY
	af = f0
	cB = fZ
	goto bK
l:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bz
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = by
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	bB = 0
	goto k
bL:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aI = f7
	goto bM
bN:
	aJ = cB
	goto bO
bP:
	cD = f8
	goto bQ
bR:
	ga = m.G1
	cE = 0
	if base.B2i32(ga == cE)|base.B2i32(aI == cE) != 0 {
		goto b2
	}
	bv = S
b3:
	gd = m.G1
	if gd == 0 {
		ag = bv
		goto z
	}
	u = bv
	goto bS
b2:
	m.StepsLeft = b - 1
	gb = Fn7495(m, S, af, 3697)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bx = S
		by = aJ
		bz = 0
		goto l
	}
	bv = gb
	goto b3
bT:
	aK = aJ
	goto bU
bV:
	if aK != 0 {
		T = u
		goto j
	}
	if u&2 != 0 {
		T = u
		goto j
	}
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	if gg&31 != 10 {
		T = u
		goto j
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	gi = Fn4322(m, u, af)
	a = m.M
	b = m.StepsLeft
	cF = 1
	gj = m.G1
	if gj == cF {
		bx = u
		by = aK
		bz = cF
		goto l
	}
	bw = gi
	goto bY
bZ:
	m.StepsLeft = b - 1
	gm = Fn7528(m, T, af)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		bx = T
		by = aK
		bz = 2
		goto l
	}
	cG = gm
	goto b0
b1:
	if ag&1 == 0 {
		m.StepsLeft = b - 1
		gq = Fn4349(m, ag)
		a = m.M
		b = m.StepsLeft
		bB = gq
		goto k
	}
	bB = ag << 30 >> 31 & 6
	goto k
aE:
	if aL != 0 {
		aP = aL
		goto h
	}
	I = o
	goto b
aG:
	gD = m.G1
	if gD == 2 {
		goto b4
	}
	F = aM
b5:
	gK = m.G1
	if gK == 2 {
		goto b6
	}
	cH = 0
b7:
	gR = m.G1
	if gR == 0 {
		goto b8
	}
	bC = F
b9:
	gT = m.G1
	cJ = 0
	if base.B2i32(gT == cJ)|base.B2i32(cH == cJ) != 0 {
		goto ca
	}
cb:
	gV = m.G1
	if gV == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g6 = m.G1
	if g6 == 1 {
		g = aM
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 11
		goto a
	}
	aN = bD
	goto aH
b4:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	F = gJ
	goto b5
cd:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cK
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cL
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = bC
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cL
	bD = 0
	goto m
b6:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cH = gQ
	goto b7
b8:
	if F&1 != 0 {
		goto ce
	}
	if F == 0 {
		goto n
	}
	if F&2 != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if cI&31 != 10 {
		goto n
	}
	bD = int32(uint32(cI&8192) >> 13)
	goto m
ce:
	bD = base.B2i32(1 < F)
	goto m
n:
	gS = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = gS
	goto b9
ca:
	cK = 0
	m.StepsLeft = b - 1
	Fn5099(m, bC, 25219037, cK)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto cd
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if aN != 0 {
		aP = aN
		goto h
	}
	I = o
	goto b
aK:
	g9 = m.G1
	if g9 == 2 {
		goto cf
	}
	G = aO
cg:
	hg = m.G1
	if hg == 2 {
		goto ch
	}
	cM = 0
ci:
	hn = m.G1
	if hn == 0 {
		goto cj
	}
	bE = G
ck:
	hp = m.G1
	cO = 0
	if base.B2i32(hp == cO)|base.B2i32(cM == cO) != 0 {
		goto cl
	}
cm:
	hr = m.G1
	if hr == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hC = m.G1
	if hC == 1 {
		g = aO
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 12
		goto a
	}
	bG = bF
	goto aL
cf:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	G = hf
	goto cg
co:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = cP
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + cQ
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = bE
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + cQ
	bF = 0
	goto o
ch:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	cM = hm
	goto ci
cj:
	if G&1 != 0 {
		goto cp
	}
	if G == 0 {
		goto p
	}
	if G&2 != 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if cN&31 != 10 {
		goto p
	}
	bF = base.B2i32(cN&8192 == 0)
	goto o
cp:
	bF = int32(uint32(G) >> 31)
	goto o
p:
	ho = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = ho
	goto ck
cl:
	cP = 0
	m.StepsLeft = b - 1
	Fn5099(m, bE, 25219037, cP)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto co
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bH = 0
	hF = m.G1
	if hF == 2 {
		goto cq
	}
	U = o
	H = c
	cR = bH
	cS = bH
cr:
	hO = m.G1
	if hO == 2 {
		goto cs
	}
	ah = bH
ct:
	hV = m.G1
	if hV == 0 {
		goto cu
	}
	s = cR
	aR = cS
cv:
	hX = m.G1
	if aR != 0 {
		goto cw
	}
	cU = 1
cx:
	if cU != 0 {
		goto cy
	}
	v = U
cz:
	h2 = m.G1
	if h2 != 0 {
		goto cA
	}
	ai = base.B2i32(v == 0)
cB:
	h3 = m.G1
	if h3 == 0 {
		goto cC
	}
cD:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(ah == 1) != 0 {
		goto cE
	}
	bJ = v
cF:
	h8 = m.G1
	if h8 == 0 {
		bK = bJ
		goto A
	}
	aj = bJ
q:
	h9 = m.G1
	if h9 == 0 {
		goto cG
	}
	aS = aj
	aT = H
cH:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(ah == 2) != 0 {
		goto cI
	}
cJ:
	ic = m.G1
	if ic == 0 {
		goto cK
	}
	aU = aS
cL:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(ah == 3) != 0 {
		goto cM
	}
	cZ = aU
cN:
	bK = cZ
A:
	ij = m.G1
	if ij == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	it = m.G1
	if it == 1 {
		g = aP
		h = c
		i = q
		j = E
		k = o
		l = R
		n = 13
		goto a
	}
	c1 = c0
	goto aN
cq:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 16
	hJ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	U = hK
	H = hN
	cR = hL
	cS = hM
	goto cr
d:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = aY
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	c0 = 0
	goto B
cs:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	ah = hU
	goto ct
cu:
	hW = m.G0
	cT = hW - 16
	m.G0 = cT
	s = cT
	aR = base.B2i32(U&1 == 0)
	goto cv
cw:
	cU = hX
	goto cx
cy:
	hY = m.G1
	cV = 0
	if base.B2i32(hY == cV)|base.B2i32(ah == cV) != 0 {
		goto cP
	}
	bI = U
cQ:
	h1 = m.G1
	if h1 == 0 {
		bK = bI
		goto A
	}
	v = bI
	goto cz
cP:
	m.StepsLeft = b - 1
	hZ = Fn7502(m, U, H)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		aV = U
		aW = H
		aX = aR
		aY = 0
		goto d
	}
	bI = hZ
	goto cQ
cA:
	ai = aR
	goto cB
cC:
	if ai != 0 {
		aj = v
		goto q
	}
	if v&2 != 0 {
		aj = v
		goto q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if h4&31 != 10 {
		aj = v
		goto q
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	h6 = Fn4310(m, v, H)
	a = m.M
	b = m.StepsLeft
	cW = 1
	h7 = m.G1
	if h7 == cW {
		aV = v
		aW = H
		aX = ai
		aY = cW
		goto d
	}
	bJ = h6
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	aS = s + 12
	aT = s + 8
	goto cH
cI:
	cX = 1
	m.StepsLeft = b - 1
	Fn7463(m, aS, aT, cX)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == cX {
		aV = aS
		aW = aT
		aX = ai
		aY = 2
		goto d
	}
	goto cJ
cK:
	id = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = id
	ie = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aU = ie
	goto cL
cM:
	cY = 1
	m.StepsLeft = b - 1
	ih = Fn10915(m, aU, 43, cY, s)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == cY {
		aV = aU
		aW = aT
		aX = ai
		aY = 3
		goto d
	}
	cZ = ih
	goto cN
cO:
	m.G0 = s + 16
	c0 = bK
	goto B
aO:
	m.StepsLeft = b
	return I
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aM, aN, aO, aP, aQ, f, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, e, j, g, n, o, p, af, ag, ah, X, ai, Y, a3 int32
	var a4, a5, a6, a7, a8, a9, t, ba, bb, bc, aj, u, v, i, r, bd int32
	var ak, be, bf, w, bg, x, bh, B, bi, al, bj, Z, bk, am, C, k int32
	var bl, an, bm, bn, aa, bo, D, E, bp, F, G, bq, ao, ab, ap, y int32
	var H, I, J, ac, br, bs, bt, d, bu, aq, ar, as, at, au, bv, av int32
	var bw, aw, ax, bx, by, z, ad, s, l, K, bz, bA, ay, az, aA, L int32
	var N, bB, bC, bD, c, bE, aB, aC, bF, aD, bG, aE, bH, bI, aF, bJ int32
	var bK, O, ae, bL, A, aG, aH, aI, aJ, bM, P, Q, R, S, T, U int32
	var V, W, bN, bO, bP, bQ, bR, bS, h, bT, bU, bV int32
	var aK, bW, bX, bY, bZ, b0, aL, b1, b2, b3, b4 int64
	q = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	e = l0
	j = l1
	g = l2
	n = l3
	o = l4
	p = l5
	af = q
	ag = q
	ah = q
	X = q
	ai = q
	Y = q
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	t = q
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	u = af
	v = ag
	i = ah
	r = ai
m:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(t == ak) != 0 {
		goto n
	}
	w = X
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	x = base.B2i32(w == 0)
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	B = w
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	Z = B
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	C = u
	k = v
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	y = j
	H = C
	I = k
	J = i
	ac = r
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
	d = I
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	z = y
	ad = H
	s = d
	l = J
	K = ac
f:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	L = z
	N = ad
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
	c = N
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	aG = g
	aH = l
I:
	aI = aG
	aJ = aH
J:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 48
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aR
	j = a2
	g = aS
	n = aT
	o = aU
	p = aV
	af = aW
	ag = aX
	ah = aY
	X = aZ
	ai = a0
	Y = a1
	goto i
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = W
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = V
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 48
	m.StepsLeft = b
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	t = a9
	goto k
l:
	bb = *(*int32)(unsafe.Add(a, uint32(e+84)))
	bc = *(*int32)(unsafe.Add(a, uint32(e+80)))
	if j == 148 {
		goto L
	}
	aj = 23
M:
	u = aj
	v = base.B2i32(j == 3665)
	i = bb
	r = bc
	goto m
L:
	aj = 22
	goto M
n:
	m.StepsLeft = b - 1
	be = Fn8011(m, e, g)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		P = j
		Q = u
		R = v
		S = i
		T = X
		U = r
		V = Y
		W = 0
		goto a
	}
	w = be
	goto o
p:
	x = Y
	goto q
r:
	if x != 0 {
		Z = w
		goto v
	}
	B = w + 4
	goto s
t:
	m.StepsLeft = b - 1
	Fn7851(m, e, B, 25233485)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		P = j
		Q = u
		R = v
		S = i
		T = B
		U = r
		V = x
		W = al
		goto a
	}
	goto u
w:
	if v != 0 {
		goto N
	}
	am = u
O:
	C = base.B2i32(g == 0)
	k = am
	goto x
N:
	am = 22
	goto O
y:
	if C != 0 {
		z = j
		ad = C
		s = k
		l = i
		K = r
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = base.B2i32(k != int32(uint32(an)>>8)&127)
	if k != int32(uint32(an)>>8)&127 {
		z = j
		ad = bm
		s = k
		l = i
		K = r
		goto f
	}
	if g != r {
		goto c
	}
	if i == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != int32(uint32(bn)>>8)&127 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if aa == 0 {
		goto P
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if k != int32(uint32(bo)>>8)&127 {
		F = aa
		G = i
		goto d
	}
c:
	D = g
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if E == 0 {
		goto R
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == int32(uint32(bp)>>8)&127 {
		D = E
		goto Q
	}
	F = E
	G = D
d:
	bq = *(*int32)(unsafe.Add(a, uint32(e+204)))
	ao = 22
	if j == 148 {
		goto S
	}
	ab = 23
T:
	if j == 3665 {
		goto U
	}
	ap = ab
V:
	y = ap
	H = F
	I = bq
	J = G
	ac = ab
	goto z
P:
	F = 0
	G = i
	goto d
R:
	F = 0
	G = D
	goto d
S:
	ab = ao
	goto T
U:
	ap = ao
	goto V
A:
	m.StepsLeft = b - 1
	bs = Fn7443(m, I, y, 48, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		P = y
		Q = H
		R = I
		S = J
		T = Z
		U = ac
		V = x
		W = 2
		goto a
	}
	d = bs
	goto B
C:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aK
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aK
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y << 8 & 32512
	aq = 12
	ar = p + 8
	bW = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bX
	as = 28
	*(*int32)(unsafe.Add(a, uint32(d+as))) = n
	*(*int32)(unsafe.Add(a, uint32(d+24))) = H
	at = e + 208
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = au
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bv & 32767
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = 15
	*(*int32)(unsafe.Add(a, uint32(d))) = av | bw<<(uint(aw)%32)
	bY = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = bZ
	ax = J + as
	*(*int32)(unsafe.Add(a, uint32(ax))) = d
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av | bx<<(uint(aw)%32)
	b0 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(g+aq))) = b0
	*(*int32)(unsafe.Add(a, uint32(e+80))) = g
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	aI = g
	aJ = by
	goto J
D:
	bA = *(*int32)(unsafe.Add(a, uint32(e+204)))
	ay = 22
	if z == 148 {
		goto W
	}
	az = 23
X:
	if z == 3665 {
		goto Y
	}
	aA = az
Z:
	L = aA
	N = bA
	goto E
W:
	az = ay
	goto X
Y:
	aA = ay
	goto Z
F:
	m.StepsLeft = b - 1
	bC = Fn7443(m, N, L, 48, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		P = L
		Q = N
		R = s
		S = l
		T = Z
		U = K
		V = x
		W = 3
		goto a
	}
	c = bC
	goto G
H:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aL
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aL
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L << 8 & 32512
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = b2
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	aB = e + 208
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bF & 32767
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = aD | bG<<(uint(aE)%32)
	b3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(e+80))) = c
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD | bH<<(uint(aE)%32)
	if n != K {
		goto e
	}
	if l == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if s != int32(uint32(bI)>>8)&127 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if aF == 0 {
		A = l
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if s != int32(uint32(bJ)>>8)&127 {
		A = l
		goto b
	}
e:
	if n == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if s != int32(uint32(bK)>>8)&127 {
		goto g
	}
	O = n
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if ae == 0 {
		A = O
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if s == int32(uint32(bL)>>8)&127 {
		O = ae
		goto aa
	}
	A = O
b:
	aG = c
	aH = A
	goto I
g:
	A = c
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e+84))) = aJ
	m.StepsLeft = b
	return aI
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c7, c8, c9, da, db, z, dc, dd, de, df, dg, dh, di, P, v int32
	var bE, aK, bF, bG, A, dj, dk, dl, dm, dn, do, dp, c, dq, dr, aL int32
	var bH, bI, ds, B, p, q, dt, bJ, ad, du, dv, dw, dx, dy, Q, dz int32
	var dA, dB, dC, dD, aM, aN, ae, bK, bL, dE, dF, dG, dH, dI, dJ, dK int32
	var bM, dL, dM, aO, bN, dN, dO, dP, aP, aQ, dQ, bO, dR, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, R, d0, d1, d2, bQ, d3, e, d4, aR, d5 int32
	var d6, af, d7, bR, bS, d8, bT, bU, aS, S, ag, ah, d9, ai, aT, aU int32
	var ea, eb, ec, bV, ed, ee, aV, bW, bX, bY, bZ, r, o, aW, E, n int32
	var ef, aj, eg, eh, ei, ej, ek, aX, el, em, en, T, aY, b0, eo, ep int32
	var eq, er, es, et, eu, b1, ev, ew, F, aZ, a0, ex, b2, ey, ez, b3 int32
	var eA, eB, eC, eD, eE, eF, eG, a1, eH, eI, eJ, b4, eK, G, eL, eM int32
	var C, b5, eN, eO, eP, w, eQ, ak, eR, eS, eT, eU, eV, al, eW, eX int32
	var eY, eZ, x, H, U, b6, e0, e1, e2, e3, e4, e5, e6, a2, e7, I int32
	var e8, e9, b7, b8, b9, am, an, fa, a3, ca, fb, cb, fc, fd, fe, cc int32
	var ff, cd, ao, ap, fg, fh, a4, fi, ce, fj, fk, cf, cg, ch, ci, fl int32
	var fm, fn, fo, fp, fq, aq, fr, fs, ft, cj, fu, d, fv, fw, fx, a5 int32
	var fy, fz, fA, fB, ar, J, fC, ck, fD, fE, as, a6, at, fF, fG, fH int32
	var fI, fJ, fK, cl, fL, fM, au, a7, fN, fO, fP, fQ, fR, fS, fT, a8 int32
	var fU, cm, fV, fW, a9, fX, cn, fY, fZ, co, cp, f0, f1, f2, f3, f4 int32
	var f5, cq, f6, f7, f8, f9, ga, ba, av, K, gb, gc, s, gd, cr, ge int32
	var gf, gg, gh, gi, cs, gj, gk, V, ct, gl, gm, gn, gp, gq, gr, gs int32
	var cu, gt, gu, bb, gv, cv, gw, gx, cw, gy, gz, gA, gB, gC, gD, gE int32
	var cx, gF, gG, gH, cy, gI, L, gJ, gK, y, gL, gM, gN, t, gO, cz int32
	var gP, gQ, gR, gS, gT, bc, gU, gV, gW, bd, aw, cA, gX, gY, gZ, g0 int32
	var g1, g2, g3, cB, g4, g5, be, g6, cC, g7, g8, g9, ha, hb, hc, hd int32
	var he, bf, hf, hg, hh, hi, hj, bg, hk, hl, hm, hn, ho, bh, hp, hq int32
	var hr, bi, u, cD, hs, ht, hu, hv, hw, hx, hy, bj, hz, hA, bk, cE int32
	var ax, hB, hC, hD, cF, hE, hF, bl, hG, ay, hH, hI, cG, hJ, cH, hK int32
	var cI, cJ, hL, hM, hN, hO, hP, hQ, bm, hR, hS, hT, cK, hU, cL, hV int32
	var hW, az, hX, cM, hY, hZ, h0, h1, h2, bn, h3, h4, h5, bo, bp, cN int32
	var h6, h7, h8, h9, ia, ib, ic, bq, id, ie, W, ig, aA, aB, ih, cO int32
	var ii, ij, cP, ik, aC, il, br, im, in, cQ, io, cR, cS, ip, iq, ir int32
	var is, it, iu, bs, iv, iw, ix, cT, iy, aD, iz, iA, iB, iC, iD, iE int32
	var iF, iG, bt, iH, iI, iJ, iK, iL, iM, iN, iO, cU, iP, iQ, iR, iS int32
	var iT, iU, iV, cV, iW, iX, iY, iZ, i0, i1, i2, bu, aE, bv, bw, bx int32
	var i3, i4, X, aF, aG, aH, aI, i5, Y, Z, aa, N, ab, ac, i6, i7 int32
	var i8, cW, by, cX, cY, cZ, c0, i9, ja, jb, bz, bA, jc, jd, je, jf int32
	var jg, jh, c1, ji, jj, aJ, bB, jk, jl, jm, jn, jo, jp, jq, bC, jr int32
	var c2, js, jt, bD, ju, c3, jv, jw, c4, c5, jx, jy, jz, jA, jB, jC int32
	var c6, jD, jE, jF, jG, jH, f, g, h, i, j, k, l, jI, jJ, jK int32
	var jL, jM, jN, D, jO, jP, jQ int32
	_ = g7
	O = 0
	c7 = m.G1
	if c7 == 2 {
		goto r
	}
	P = l0
	v = l1
	bE = l2
	aK = O
	bF = O
	bG = O
	A = O
s:
	dj = m.G1
	if dj == 2 {
		goto t
	}
	c = O
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	B = bE
	p = bF
	q = bG
w:
	dt = m.G1
	bJ = 0
	if base.B2i32(dt == bJ)|base.B2i32(c == bJ) != 0 {
		goto x
	}
	e = aK
y:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	af = P
C:
	d7 = m.G1
	if d7 == 0 {
		goto D
	}
	aS = af
	S = v
	ag = B
	ah = A
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aU = aS
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	bV = aU
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	r = bV
	o = S
	aW = ag
	E = q
	n = ah
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 3) != 0 {
		goto N
	}
	G = e
O:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto P
	}
	C = base.B2i32(G <= 0)
Q:
	if C != 0 {
		goto R
	}
	b5 = 1
S:
	if b5 != 0 {
		goto T
	}
	bu = r
	aE = o
	bv = C
	bw = G
	bx = E
U:
	i3 = m.G1
	if i3 == 0 {
		goto V
	}
W:
	X = bu
	aF = aE
	aG = bv
	aH = bw
	aI = bx
b:
	i5 = m.G1
	if i5 == 0 {
		goto X
	}
	Y = X
	Z = aF
	aa = aG
	N = aH
	ab = aI
	ac = n
c:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(c == 14) != 0 {
		goto Y
	}
Z:
	i8 = m.G1
	if i8 == 0 {
		goto aa
	}
	cW = Y
	by = Z
	cX = aa
	cY = N
	cZ = ab
	c0 = ac
ab:
	i9 = m.G1
	if i9 == 0 {
		goto ac
	}
	bz = cW
	bA = cY
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 15) != 0 {
		goto ae
	}
af:
	jH = m.G1
	if jH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+24))
	di = *(*int32)(unsafe.Add(a, uint32(z)+4))
	P = dc
	v = di
	bE = dd
	aK = de
	bF = df
	bG = dg
	A = dh
	goto s
a:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = l
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = k
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 28
	m.StepsLeft = b
	return 0
t:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	c = dp
	goto u
v:
	dr = m.G0
	aL = dr - 32
	m.G0 = aL
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bH
	bI = bH + 28
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	B = bI
	p = aL
	q = ds
	goto w
x:
	ad = 0
	du = m.G1
	if du == 2 {
		goto ah
	}
	aM = ad
	aN = 96
	ae = 27867932
	bK = ad
	bL = ad
ai:
	dE = m.G1
	if dE == 2 {
		goto aj
	}
	bM = ad
ak:
	dL = m.G1
	if dL == 0 {
		goto al
	}
	aP = bK
	aQ = bL
am:
	dQ = m.G1
	bO = 0
	if base.B2i32(dQ == bO)|base.B2i32(bM == bO) != 0 {
		goto an
	}
	bP = ae
ao:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		f = P
		g = v
		h = B
		i = aK
		j = q
		k = A
		l = 0
		goto a
	}
	e = bQ
	goto y
ah:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aM = dz
	aN = dA
	ae = dB
	bK = dD
	bL = dC
	goto ai
aq:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aP
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bQ = 0
	goto e
aj:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bM = dK
	goto ak
al:
	dM = m.G0
	aO = dM - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	bN = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bN
	dN = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	aP = dP
	aQ = aO
	goto am
an:
	m.StepsLeft = b - 1
	dR = Fn5676(m, aP, aM, aN, ae)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aq
	}
	bP = dR
	goto ao
ap:
	m.G0 = aQ + 16
	bQ = bP
	goto e
z:
	aR = 1
	m.StepsLeft = b - 1
	Fn8284(m, P, v, aR, e)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aR {
		f = P
		g = v
		h = B
		i = e
		j = q
		k = A
		l = aR
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = e
	af = base.B2i32(e == 0)
	goto C
D:
	if af != 0 {
		Y = af
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bR = e & 3
	if bR != 0 {
		Y = bR
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = base.B2i32(bS&31 != 12)
	if bS&31 != 12 {
		Y = d8
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bU = bT & -2
	aS = bU
	S = e + 20
	ag = bU
	ah = bT
	goto E
F:
	ai = aS
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 27867932 {
		bV = ai
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aT != 0 {
		ai = aT
		goto ar
	}
	aU = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn5139(m, ag, 27867932)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = aU
		g = S
		h = ag
		i = e
		j = q
		k = ah
		l = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ah&1 == 0 {
		goto as
	}
	aV = S
at:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	bW = q + 144
	bX = 2
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = aV + 36
	bZ = p + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	r = bX
	o = aV
	aW = bY
	E = bZ
	n = bW
	goto M
as:
	ee = *(*int32)(unsafe.Add(a, uint32(S)))
	aV = ee
	goto at
N:
	aj = 0
	eg = m.G1
	if eg == 2 {
		goto au
	}
	T = e
	aY = aj
	b0 = aj
av:
	eo = m.G1
	if eo == 2 {
		goto aw
	}
	b1 = aj
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	aZ = aY
	a0 = b0
az:
	ex = m.G1
	b2 = 0
	if base.B2i32(ex == b2)|base.B2i32(b1 == b2) != 0 {
		goto aA
	}
	b3 = T
aB:
	eA = m.G1
	if eA == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		f = r
		g = o
		h = aW
		i = e
		j = E
		k = n
		l = 3
		goto a
	}
	G = b4
	goto O
au:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aX)))
	em = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	T = el
	aY = em
	b0 = en
	goto av
aD:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b4 = 0
	goto f
aw:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = eu
	goto ax
ay:
	ew = m.G0
	F = ew - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	aZ = F + 4
	a0 = F
	goto az
aA:
	m.StepsLeft = b - 1
	ey = Fn5317(m, 3965, aZ, 3966, T)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aD
	}
	b3 = ey
	goto aB
aC:
	m.G0 = a0 + 16
	b4 = b3
	goto f
P:
	C = aW
	goto Q
R:
	b5 = eL
	goto S
T:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 4) != 0 {
		goto aE
	}
	w = G
aF:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 5) != 0 {
		goto aG
	}
	d = E
aH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 6) != 0 {
		goto aI
	}
	a5 = C
aJ:
	fy = m.G1
	if fy == 0 {
		goto aK
	}
	ar = a5
	J = w
aL:
	fC = m.G1
	if fC == 0 {
		goto aM
	}
	as = r
	a6 = ar
	at = J
aN:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 7) != 0 {
		goto aO
	}
aP:
	ga = m.G1
	if ga == 0 {
		goto aQ
	}
	ba = as
	av = a6
	K = at
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	s = o
aT:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 8) != 0 {
		goto aU
	}
	L = ba
aV:
	gJ = m.G1
	if gJ == 0 {
		goto aW
	}
	y = av
aX:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 9) != 0 {
		goto aY
	}
	t = K
aZ:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 10) != 0 {
		goto a0
	}
a1:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 11) != 0 {
		goto a2
	}
	cL = L
a3:
	hV = m.G1
	if hV == 0 {
		goto a4
	}
	az = cL
a5:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(c == 12) != 0 {
		goto a6
	}
	aD = az
a7:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
a9:
	i2 = m.G1
	if i2 == 0 {
		goto ba
	}
	bu = aD
	aE = s
	bv = y
	bw = t
	bx = d
	goto U
aE:
	m.StepsLeft = b - 1
	eO = Fn8268(m, G, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = r
		g = o
		h = C
		i = G
		j = E
		k = n
		l = 4
		goto a
	}
	w = eO
	goto aF
aG:
	ak = 0
	eR = m.G1
	if eR == 2 {
		goto bb
	}
	x = w
	H = 27867868
	U = ak
	b6 = ak
bc:
	e0 = m.G1
	if e0 == 2 {
		goto bd
	}
	a2 = ak
be:
	e7 = m.G1
	if e7 != 0 {
		goto bf
	}
	I = base.B2i32(x == 0)
bg:
	e8 = m.G1
	if e8 == 0 {
		goto bh
	}
	b9 = ak
	am = U
	an = I
bi:
	fa = m.G1
	if fa == 0 {
		goto bj
	}
bk:
	fb = m.G1
	cb = 0
	if base.B2i32(fb == cb)|base.B2i32(a2 == cb) != 0 {
		goto bl
	}
bm:
	fd = m.G1
	if fd == 0 {
		goto bn
	}
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	ao = am
	ap = an
d:
	fg = m.G1
	if fg == 0 {
		goto bq
	}
	a4 = H
br:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a2 == 1) != 0 {
		goto bs
	}
bt:
	fk = m.G1
	if fk == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fu = m.G1
	if fu == 1 {
		f = r
		g = o
		h = C
		i = w
		j = E
		k = n
		l = 5
		goto a
	}
	d = cj
	goto aH
bb:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	eX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = eW
	H = eX
	U = eZ
	b6 = eY
	goto bc
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ci
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cg
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cj = 0
	goto g
bd:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	a2 = e6
	goto be
bf:
	I = b6
	goto bg
bh:
	if I != 0 {
		ao = U
		ap = I
		goto d
	}
	if x&3 != 0 {
		ao = U
		ap = I
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e9&31 != 12 {
		ao = U
		ap = I
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	b8 = b7 & -2
	b9 = b8
	am = b7
	an = b8
	goto bi
bj:
	a3 = b9
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == a3 {
		goto bo
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if ca != 0 {
		a3 = ca
		goto bv
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5139(m, an, H)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		cf = H
		cg = am
		ch = an
		ci = 0
		goto h
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cc = x + 20
	if am&1 != 0 {
		goto bw
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ff
bx:
	cj = cd
	goto g
bw:
	cd = cc
	goto bx
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = fh
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5140(m, x, a4)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fj = m.G1
	if fj == ce {
		cf = a4
		cg = ao
		ch = ap
		ci = ce
		goto h
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	fw = Fn7679(m, w)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = r
		g = o
		h = C
		i = w
		j = d
		k = n
		l = 6
		goto a
	}
	a5 = fw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	fz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fz != 0 {
		fA = int32(*(*uint16)(unsafe.Add(a, uint32(o+32))))
		fB = *(*int32)(unsafe.Add(a, uint32(d+8)))
		ar = base.B2i32(fB == 0)
		J = fA & 4096
		goto aL
	}
	X = 6
	aF = o
	aG = a5
	aH = w
	aI = d
	goto b
aM:
	if ar != 0 {
		ba = r
		av = ar
		K = J
		goto aR
	}
	ck = base.B2i32(J == 0)
	if J == 0 {
		X = r
		aF = o
		aG = ck
		aH = J
		aI = d
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	fE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = fE
	a6 = ck
	at = fD
	goto aN
aO:
	fG = m.G1
	if fG == 2 {
		goto by
	}
	au = as
	a7 = at
bz:
	fN = m.G1
	if fN == 2 {
		goto bA
	}
	a8 = 0
bB:
	fU = m.G1
	cm = 0
	if base.B2i32(fU == cm)|base.B2i32(a8 == cm) != 0 {
		goto bC
	}
	a9 = au
bD:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(a8 == 1) != 0 {
		goto bE
	}
bF:
	fZ = m.G1
	if fZ == 0 {
		goto bG
	}
bH:
	f9 = m.G1
	if f9 == 1 {
		f = as
		g = o
		h = a6
		i = at
		j = d
		k = n
		l = 7
		goto a
	}
	goto aP
by:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	au = fL
	a7 = fM
	goto bz
i:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cp
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a7
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto bH
bA:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	a8 = fT
	goto bB
bC:
	m.StepsLeft = b - 1
	fV = Fn5227(m, au, a7)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		co = au
		cp = 0
		goto i
	}
	a9 = fV
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5273(m, a9)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fY = m.G1
	if fY == cn {
		co = a9
		cp = cn
		goto i
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if K != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(o)))
		s = gc
		goto aT
	}
	X = 0
	aF = o
	aG = av
	aH = K
	aI = d
	goto b
aU:
	cr = 0
	ge = m.G1
	if ge == 2 {
		goto bI
	}
	V = 25246358
	ct = cr
bJ:
	gl = m.G1
	if gl == 2 {
		goto bK
	}
	cu = cr
bL:
	gt = m.G1
	if gt == 0 {
		goto bM
	}
	bb = ct
bN:
	gv = m.G1
	cv = 0
	if base.B2i32(gv == cv)|base.B2i32(cu == cv) != 0 {
		goto bO
	}
	cw = V
bP:
	gy = m.G1
	if gy == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gI = m.G1
	if gI == 1 {
		f = ba
		g = s
		h = av
		i = K
		j = d
		k = n
		l = 8
		goto a
	}
	L = cy
	goto aV
bI:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cs)))
	gk = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	V = gj
	ct = gk
	goto bJ
bR:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = V
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bb
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cy = 0
	goto j
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cu = gs
	goto bL
bM:
	m.StepsLeft = b - 1
	gu = Fn12754(m, V)
	a = m.M
	b = m.StepsLeft
	bb = gu
	goto bN
bO:
	m.StepsLeft = b - 1
	gw = Fn9584(m, V, bb)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bR
	}
	cw = gw
	goto bP
bQ:
	cy = cw
	goto j
aW:
	gK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = gK
	goto aX
aY:
	m.StepsLeft = b - 1
	gM = Fn8367(m, L, y)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = L
		g = s
		h = y
		i = K
		j = d
		k = n
		l = 9
		goto a
	}
	t = gM
	goto aZ
a0:
	cz = 0
	gP = m.G1
	if gP == 2 {
		goto bS
	}
	bd = t
	aw = 25384943
	cA = cz
bT:
	gX = m.G1
	if gX == 2 {
		goto bU
	}
	cB = cz
bV:
	g4 = m.G1
	if g4 == 0 {
		goto bW
	}
	be = cA
bX:
	g6 = m.G1
	cC = 0
	if base.B2i32(g6 == cC)|base.B2i32(cB == cC) != 0 {
		goto bY
	}
k:
	hi = m.G1
	if hi == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 10
		goto a
	}
	goto a1
bS:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)))
	gV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = gU
	aw = gV
	cA = gW
	goto bT
bZ:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	goto k
bU:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cB = g3
	goto bV
bW:
	m.StepsLeft = b - 1
	g5 = Fn12754(m, aw)
	a = m.M
	b = m.StepsLeft
	be = g5
	goto bX
bY:
	m.StepsLeft = b - 1
	g7 = Fn9599(m, bd, aw, be)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bZ
	}
	goto k
a2:
	bg = 0
	hk = m.G1
	if hk == 2 {
		goto b0
	}
	bi = t
	u = s
	cD = bg
b1:
	hs = m.G1
	if hs == 2 {
		goto b2
	}
	bj = bg
b3:
	hz = m.G1
	if hz == 0 {
		goto b4
	}
	cE = bg
	ax = cD
b5:
	hB = m.G1
	if hB == 0 {
		goto b6
	}
b7:
	hD = m.G1
	cF = 0
	if base.B2i32(hD == cF)|base.B2i32(bj == cF) != 0 {
		goto b8
	}
	bl = u
b9:
	hG = m.G1
	if hG == 0 {
		goto ca
	}
cb:
	ay = bl
cc:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(bj == 1) != 0 {
		goto cd
	}
	cH = ay
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hU = m.G1
	if hU == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 11
		goto a
	}
	cL = cK
	goto a3
b0:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bh)))
	hq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = hp
	u = hq
	cD = hr
	goto b1
m:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cJ
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = ax
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	cK = 0
	goto l
b2:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bj = hy
	goto b3
b4:
	hA = m.G0
	bk = hA - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = u
	cE = base.B2i32(u == 0)
	ax = bk
	goto b5
b6:
	if cE != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if hC&31 == 5 {
		ay = u
		goto cc
	}
n:
	goto b7
b8:
	m.StepsLeft = b - 1
	hE = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cI = u
		cJ = 0
		goto m
	}
	bl = hE
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bl
	goto cb
cd:
	m.StepsLeft = b - 1
	hI = Fn9688(m, bi, ay)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hJ = m.G1
	if hJ == cG {
		cI = ay
		cJ = cG
		goto m
	}
	cH = hI
	goto ce
cf:
	m.G0 = ax + 16
	cK = cH
	goto l
a4:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	hW = *(*int32)(unsafe.Add(a, _consts[61]))
	az = hW
	goto a5
a6:
	cM = 0
	hY = m.G1
	if hY == 2 {
		goto cg
	}
	bo = az
	bp = t
	cN = cM
ch:
	h6 = m.G1
	if h6 == 2 {
		goto ci
	}
	bq = cM
cj:
	id = m.G1
	if id == 0 {
		goto ck
	}
	aA = bp
	aB = cN
cl:
	ih = m.G1
	cO = 0
	if base.B2i32(ih == cO)|base.B2i32(bq == cO) != 0 {
		goto cm
	}
	cP = aA
cn:
	ik = m.G1
	if ik != 0 {
		goto co
	}
	aC = aB + 8
cp:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(bq == 1) != 0 {
		goto cq
	}
	cQ = aC
cr:
	io = m.G1
	if io == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iy = m.G1
	if iy == 1 {
		f = az
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 12
		goto a
	}
	aD = cT
	goto a7
cg:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = h3
	bp = h5
	cN = h4
	goto ch
p:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = cS
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aB
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	cT = 0
	goto o
ci:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bq = ic
	goto cj
ck:
	ie = m.G0
	W = ie - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bp
	m.StepsLeft = b - 1
	ig = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ig
	aA = W + 8
	aB = W
	goto cl
cm:
	m.StepsLeft = b - 1
	ii = Fn9649(m, aA)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cR = aA
		cS = 0
		goto p
	}
	cP = ii
	goto cn
co:
	aC = cP
	goto cp
cq:
	br = 1
	m.StepsLeft = b - 1
	im = Fn7690(m, br, aC, bo)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == br {
		cR = aC
		cS = br
		goto p
	}
	cQ = im
	goto cr
cs:
	m.G0 = aB + 16
	cT = cQ
	goto o
a8:
	iA = m.G1
	if iA == 2 {
		goto ct
	}
	bt = aD
cu:
	iH = m.G1
	iI = m.G1
	if iI == 2 {
		goto cv
	}
	cU = 0
cw:
	if base.B2i32(iH == 0)|base.B2i32(cU == 0) != 0 {
		goto cx
	}
cy:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
cA:
	i1 = m.G1
	if i1 == 1 {
		f = aD
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 13
		goto a
	}
	goto a9
ct:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bt = iG
	goto cu
cB:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + cV
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = bt
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + cV
	goto cA
cv:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	cU = iO
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5297(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cB
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+33))))
	if i4&16 != 0 {
		cW = bu
		by = aE
		cX = bv
		cY = bw
		cZ = bx
		c0 = n
		goto ab
	}
	goto W
X:
	m.G0 = p + 32
	m.StepsLeft = b
	return X
Y:
	m.StepsLeft = b - 1
	Fn5140(m, N, 25248967)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = Y
		g = Z
		h = aa
		i = N
		j = ab
		k = ac
		l = 14
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	jb = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = jb
	bA = ja
	goto ad
ae:
	jd = m.G1
	if jd == 2 {
		goto cC
	}
	aJ = bz
	bB = bA
cD:
	jk = m.G1
	if jk == 2 {
		goto cE
	}
	bC = 0
cF:
	jr = m.G1
	c2 = 0
	if base.B2i32(jr == c2)|base.B2i32(bC == c2) != 0 {
		goto cG
	}
	bD = aJ
cH:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bC == 1) != 0 {
		goto cI
	}
cJ:
	jw = m.G1
	if jw == 0 {
		goto cK
	}
cL:
	jG = m.G1
	if jG == 1 {
		f = bz
		g = by
		h = cX
		i = bA
		j = cZ
		k = c0
		l = 15
		goto a
	}
	goto af
cC:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 8
	jh = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c1)))
	jj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = ji
	bB = jj
	goto cD
q:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = c5
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c4
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bB
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 8
	goto cL
cE:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	bC = jq
	goto cF
cG:
	m.StepsLeft = b - 1
	js = Fn5227(m, aJ, bB)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		c4 = aJ
		c5 = 0
		goto q
	}
	bD = js
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5273(m, bD)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	jv = m.G1
	if jv == c3 {
		c4 = bD
		c5 = c3
		goto q
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cG, cH, cI, cJ, cK, d, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, K, W, c, bD, X, Y, Z, aa, am, ab, ac int32
	var ad, ae, af, cZ, c0, c1, c2, c3, c4, c5, q, c6, c7, ag, c8, bE int32
	var c9, bF, bG, da, db, dc, dd, de, bH, df, dg, an, bI, dh, di, dj int32
	var dk, dl, dm, dn, bJ, do, dp, aP, dq, bK, dr, ds, bL, dt, du, dv int32
	var dw, dx, dy, dz, bM, dA, dB, dC, bN, dD, e, dE, ao, dF, f, k int32
	var l, n, o, p, r, i, bO, bP, aQ, ah, dG, bQ, Q, ap, dH, bR int32
	var R, ai, dI, dJ, S, L, dK, aq, dL, T, dM, bS, aR, bT, dN, ar int32
	var dO, dP, aS, aT, dQ, dR, as, aU, at, au, dS, dT, dU, dV, dW, dX int32
	var aV, dY, dZ, d0, av, aW, aw, d1, d2, d3, d4, d5, d6, d7, aX, d8 int32
	var bU, d9, ea, ax, eb, bV, ec, ed, bW, bX, ee, ef, eg, eh, ei, ej int32
	var aY, ek, el, em, bY, bZ, en, b0, N, G, H, I, eo, ep, eq, aZ int32
	var er, ay, a0, az, U, es, et, eu, g, ev, aA, ew, b1, aj, ak, ex int32
	var ey, al, ez, eA, b2, a1, b3, eB, aB, eC, eD, a2, a3, eE, eF, aC int32
	var a4, aD, aE, eG, eH, eI, eJ, eK, eL, a5, eM, eN, eO, aF, a6, aG int32
	var eP, eQ, eR, eS, eT, eU, eV, a7, eW, b4, eX, eY, aH, eZ, b5, e0 int32
	var e1, b6, b7, e2, e3, e4, e5, e6, e7, a8, e8, e9, fa, b8, fb, b9 int32
	var V, J, O, P, fc, fd, fe, a9, ff, ca, ba, bb, bc, fg, fh, aI int32
	var fi, fj, fk, cb, aJ, aK, aL, aM, fl, cc, bd, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, fm, cr, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, fn, fo, aN, fp, fq, fr, cs, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, fs, ft, aO, fu, fv, fw int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, fx, fy, bC int32
	var fz, fA, fB, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, fC, fD, fE, fF, fG, fH, h, fI, fJ, fK int32
	j = 0
	cG = m.G1
	if cG == 2 {
		goto j
	}
	K = l0
	W = l1
	c = l2
	bD = j
	X = j
	Y = j
	Z = j
	aa = j
	am = j
	ab = j
	ac = j
	ad = j
	ae = j
	af = j
k:
	cZ = m.G1
	if cZ == 2 {
		goto l
	}
	q = j
m:
	c6 = m.G1
	if c6 == 0 {
		goto n
	}
	ag = bD
o:
	c8 = m.G1
	if ag != 0 {
		goto p
	}
	bE = 1
q:
	if bE != 0 {
		goto r
	}
	cr = K
	be = W
	bf = ag
	bg = X
	bh = Y
	bi = Z
	bj = aa
	bk = am
	bl = ab
	bm = ac
	bn = ad
	bo = ae
	bp = af
s:
	fn = m.G1
	if fn == 0 {
		goto t
	}
	aN = cr
u:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(q == 7) != 0 {
		goto v
	}
w:
	fr = m.G1
	if fr == 0 {
		goto x
	}
	cs = aN
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
	bB = bp
y:
	fs = m.G1
	if fs == 0 {
		goto z
	}
	aO = cs
A:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(q == 8) != 0 {
		goto B
	}
C:
	fw = m.G1
	if fw == 0 {
		goto D
	}
	ct = aO
	cu = bq
	cv = br
	cw = bs
	cx = bt
	cy = bu
	cz = bv
	cA = bw
	cB = bx
	cC = by
	cD = bz
	cE = bA
	cF = bB
E:
	fx = m.G1
	if fx == 0 {
		goto F
	}
	bC = ct
G:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(q == 9) != 0 {
		goto H
	}
I:
	fB = m.G1
	if fB == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 56
	cK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = cL
	W = cY
	c = cM
	bD = cN
	X = cO
	Y = cP
	Z = cQ
	aa = cR
	am = cS
	ab = cT
	ac = cU
	ad = cV
	ae = cW
	af = cX
	goto k
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = F
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = E
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 56
	m.StepsLeft = b
	return 0
l:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	q = c5
	goto m
n:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = base.B2i32(c7 == 0)
	goto o
p:
	bE = c8
	goto q
r:
	c9 = m.G1
	bF = 0
	if base.B2i32(c9 == bF)|base.B2i32(q == bF) != 0 {
		goto K
	}
	e = am
L:
	dE = m.G1
	if dE != 0 {
		goto M
	}
	ao = base.B2i32(K <= 0)
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	f = aa
	k = ab
	l = ac
	n = ad
	o = ae
	p = af
P:
	r = K
	i = W
	bO = ao
	bP = X
	aQ = Y
	ah = Z
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto R
	}
	Q = bO
	ap = bP
S:
	dH = m.G1
	if dH == 0 {
		goto T
	}
	R = ap
	ai = aQ
U:
	dI = m.G1
	if dI == 0 {
		goto V
	}
	as = Q
	aU = R
	at = ai
	au = ah
W:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 1) != 0 {
		goto X
	}
	b0 = aU
Y:
	N = as
	G = b0
	H = at
	I = au
b:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(q == 2) != 0 {
		goto Z
	}
	aZ = N
aa:
	er = m.G1
	if er == 0 {
		aJ = aZ
		aK = G
		aL = H
		aM = I
		goto d
	}
	ay = aZ
	a0 = G
	az = H
	U = I
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(q == 3) != 0 {
		goto ac
	}
	g = ay
ad:
	ev = m.G1
	if ev != 0 {
		goto ae
	}
	aA = base.B2i32(g < 0)
af:
	ew = m.G1
	if ew == 0 {
		goto ag
	}
	aj = aA
	ak = az
ah:
	ex = m.G1
	if ex == 0 {
		goto ai
	}
	aC = g
	a4 = aj
	aD = ak
	aE = U
aj:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(q == 4) != 0 {
		goto ak
	}
	b9 = a4
al:
	V = aC
	J = b9
	O = aD
	P = aE
c:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(q == 5) != 0 {
		goto am
	}
	a9 = V
an:
	ff = m.G1
	if ff == 0 {
		aJ = a9
		aK = J
		aL = O
		aM = P
		goto d
	}
	ca = a9
	ba = J
	bb = O
	bc = P
ao:
	fg = m.G1
	if fg == 0 {
		goto ap
	}
	aI = ca
aq:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cb = aI
as:
	aJ = cb
	aK = ba
	aL = bb
	aM = bc
d:
	fl = m.G1
	if fl == 0 {
		goto at
	}
	cd = r
	ce = i
au:
	cf = cd
	cg = ce
	ch = aJ
	ci = aK
	cj = aL
	ck = aM
	cl = f
	cm = k
	cn = l
	co = n
	cp = o
	cq = p
av:
	fm = m.G1
	if fm == 0 {
		goto aw
	}
	cr = cf
	be = cg
	bf = ch
	bg = ci
	bh = cj
	bi = ck
	bj = cl
	bk = e
	bl = cm
	bm = cn
	bn = co
	bo = cp
	bp = cq
	goto s
K:
	bG = 0
	da = m.G1
	if da == 2 {
		goto ax
	}
	an = K
	bI = bG
ay:
	dh = m.G1
	if dh == 2 {
		goto az
	}
	bJ = bG
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	aP = bI
aC:
	dq = m.G1
	bK = 0
	if base.B2i32(dq == bK)|base.B2i32(bJ == bK) != 0 {
		goto aD
	}
	bL = an
aE:
	dt = m.G1
	if dt == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dD = m.G1
	if dD == 1 {
		s = K
		t = W
		u = ag
		v = X
		w = Y
		x = Z
		y = aa
		z = am
		A = ab
		B = ac
		C = ad
		D = ae
		E = af
		F = 0
		goto a
	}
	e = bN
	goto L
ax:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bH)))
	dg = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	an = df
	bI = dg
	goto ay
aG:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = an
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aP
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
	bN = 0
	goto e
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bJ = dn
	goto aA
aB:
	dp = *(*int32)(unsafe.Add(a, _consts[43]))
	aP = dp
	goto aC
aD:
	m.StepsLeft = b - 1
	dr = Fn4026(m, aP, an)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aG
	}
	bL = dr
	goto aE
aF:
	bN = bL
	goto e
M:
	ao = ag
	goto N
O:
	if ao != 0 {
		cf = K
		cg = W
		ch = ao
		ci = X
		cj = Y
		ck = Z
		cl = aa
		cm = ab
		cn = ac
		co = ad
		cp = ae
		cq = af
		goto av
	}
	f = c + 36
	k = c + 16
	l = c + 28
	n = c + 12
	o = c + 44
	p = c + 48
	goto P
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = bQ
	ap = base.B2i32(bQ&1 == 0)
	goto S
T:
	if ap != 0 {
		ay = Q
		a0 = ap
		az = aQ
		U = ah
		goto ab
	}
	bR = 2
	R = bR
	ai = base.B2i32(c == bR)
	goto U
V:
	if ai != 0 {
		N = Q
		G = R
		H = ai
		I = ah
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if dJ == 0 {
		cs = r
		bq = i
		br = Q
		bs = R
		bt = ai
		bu = ah
		bv = f
		bw = e
		bx = k
		by = l
		bz = n
		bA = o
		bB = p
		goto y
	}
	S = Q >> 1
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	dK = base.B2i32(L <= S)
	if L <= S {
		N = S
		G = R
		H = dK
		I = L
		goto b
	}
	if S < 0 {
		goto aH
	}
	T = S
aI:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dM&32 == 0 {
		goto aJ
	}
	bT = 2
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(dN+T<<(uint(bT)%32))))
	dO = base.B2i32(ar == -1)
	if ar == -1 {
		N = T
		G = bT
		H = ar
		I = dO
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = ar
	aT = dP
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	dR = *(*int32)(unsafe.Add(a, uint32(aT+T<<2)))
	as = dR - aS
	aU = aT
	at = aS
	au = dQ
	goto W
aH:
	aq = S + L
	dL = base.B2i32(aq <= 0)
	if aq <= 0 {
		N = aq
		G = R
		H = dL
		I = L
		goto b
	}
	T = aq
	goto aI
aJ:
	bS = 2
	aR = *(*int32)(unsafe.Add(a, uint32(f+T<<(uint(bS)%32))))
	if aR == -1 {
		N = T
		G = bS
		H = aR
		I = L
		goto b
	}
	aS = aR
	aT = f + L<<2
	goto aK
X:
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	av = au
	aW = at
	aw = as
aM:
	d1 = m.G1
	if d1 == 2 {
		goto aN
	}
	aX = 0
aO:
	d8 = m.G1
	bU = 0
	if base.B2i32(d8 == bU)|base.B2i32(aX == bU) != 0 {
		goto aP
	}
	ax = aw
aQ:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aX == 1) != 0 {
		goto aR
	}
aS:
	ed = m.G1
	if ed == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	en = m.G1
	if en == bZ {
		s = r
		t = i
		u = as
		v = aU
		w = at
		x = au
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = bZ
		goto a
	}
	b0 = bY
	goto Y
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	av = dY
	aW = dZ
	aw = d0
	goto aM
g:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bX
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = av
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bW
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bY = 0
	goto f
aN:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aX = d7
	goto aO
aP:
	m.StepsLeft = b - 1
	d9 = Fn9672(m, av, aW, aw)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bW = aw
		bX = 0
		goto g
	}
	ax = d9
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn9652(m, ax, av)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ec = m.G1
	if ec == bV {
		bW = ax
		bX = bV
		goto g
	}
	goto aS
aT:
	bY = ax
	goto f
Z:
	m.StepsLeft = b - 1
	ep = Fn4046(m, e, G)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = r
		t = i
		u = N
		v = G
		w = H
		x = I
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 2
		goto a
	}
	aZ = ep
	goto aa
ac:
	m.StepsLeft = b - 1
	et = Fn8924(m, c, ay)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		s = r
		t = i
		u = ay
		v = a0
		w = az
		x = U
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 3
		goto a
	}
	g = et
	goto ad
ae:
	aA = a0
	goto af
ag:
	if aA != 0 {
		ca = g
		ba = aA
		bb = az
		bc = U
		goto ao
	}
	b1 = 2
	aj = b1
	ak = base.B2i32(c == b1)
	goto ah
ai:
	if ak != 0 {
		V = g
		J = aj
		O = ak
		P = U
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if ey == 0 {
		ct = r
		cu = i
		cv = g
		cw = aj
		cx = ak
		cy = U
		cz = f
		cA = e
		cB = k
		cC = l
		cD = n
		cE = o
		cF = p
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	ez = base.B2i32(al <= g)
	if al <= g {
		V = g
		J = aj
		O = ez
		P = al
		goto c
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eA&32 == 0 {
		goto aU
	}
	b3 = 2
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(eB+g<<(uint(b3)%32))))
	eC = base.B2i32(aB == -1)
	if aB == -1 {
		V = g
		J = b3
		O = aB
		P = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = aB
	a3 = eD
aV:
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	eF = *(*int32)(unsafe.Add(a, uint32(a3+g<<2)))
	aC = eF - a2
	a4 = a3
	aD = a2
	aE = eE
	goto aj
aU:
	b2 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(f+g<<(uint(b2)%32))))
	if a1 == -1 {
		V = g
		J = b2
		O = a1
		P = al
		goto c
	}
	a2 = a1
	a3 = f + al<<2
	goto aV
ak:
	eH = m.G1
	if eH == 2 {
		goto aW
	}
	aF = aE
	a6 = aD
	aG = aC
aX:
	eP = m.G1
	if eP == 2 {
		goto aY
	}
	a7 = 0
aZ:
	eW = m.G1
	b4 = 0
	if base.B2i32(eW == b4)|base.B2i32(a7 == b4) != 0 {
		goto a0
	}
	aH = aG
a1:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(a7 == 1) != 0 {
		goto a2
	}
a3:
	e1 = m.G1
	if e1 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		s = r
		t = i
		u = aC
		v = a4
		w = aD
		x = aE
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 4
		goto a
	}
	b9 = b8
	goto al
aW:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	aF = eM
	a6 = eN
	aG = eO
	goto aX
i:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b7
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aF
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b6
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	b8 = 0
	goto h
aY:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	a7 = eV
	goto aZ
a0:
	m.StepsLeft = b - 1
	eX = Fn9672(m, aF, a6, aG)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b6 = aG
		b7 = 0
		goto i
	}
	aH = eX
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn9652(m, aH, aF)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	e0 = m.G1
	if e0 == b5 {
		b6 = aH
		b7 = b5
		goto i
	}
	goto a3
a4:
	b8 = aH
	goto h
am:
	m.StepsLeft = b - 1
	fd = Fn4046(m, e, J)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		s = r
		t = i
		u = V
		v = J
		w = O
		x = P
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 5
		goto a
	}
	a9 = fd
	goto an
ap:
	fh = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = fh
	goto aq
ar:
	m.StepsLeft = b - 1
	fj = Fn8925(m, c, aI, e)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		s = r
		t = i
		u = aI
		v = ba
		w = bb
		x = bc
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 6
		goto a
	}
	cb = fj
	goto as
at:
	cc = i + 4
	bd = r - 1
	if bd != 0 {
		r = bd
		i = cc
		bO = aJ
		bP = aK
		aQ = aL
		ah = aM
		goto Q
	}
	cd = bd
	ce = cc
	goto au
aw:
	m.StepsLeft = b
	return e
t:
	fo = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = fo
	goto u
v:
	m.StepsLeft = b - 1
	Fn5099(m, aN, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		s = aN
		t = be
		u = bf
		v = bg
		w = bh
		x = bi
		y = bj
		z = bk
		A = bl
		B = bm
		C = bn
		D = bo
		E = bp
		F = 7
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ft = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = ft
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, aO, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		s = aO
		t = bq
		u = br
		v = bs
		w = bt
		x = bu
		y = bv
		z = bw
		A = bx
		B = by
		C = bz
		D = bA
		E = bB
		F = 8
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fy = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = fy
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, bC, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		s = bC
		t = cu
		u = cv
		v = cw
		w = cx
		x = cy
		y = cz
		z = cA
		A = cB
		B = cC
		C = cD
		D = cE
		E = cF
		F = 9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, e, x, O, a3, as, at int32
	var au, av, aw, a4, ax, ay, az, aA, aB, aC, aD, a5, aE, b5, b6, b7 int32
	var b8, b9, ca, cb, H, cc, cd, a6, a7, ce, cf, P, y, aF, cg, a8 int32
	var ch, ci, I, cj, ck, aG, a9, z, A, B, C, D, v, n, o, s int32
	var t, p, u, q, r, cl, ba, cm, cn, co, Q, cp, cq, bb, bc, aH int32
	var R, h, i, cr, bd, cs, be, bf, g, j, aI, k, bg, l, bh, ct int32
	var cu, aJ, w, cv, S, bi, bj, cw, cx, T, U, cy, cz, cA, J, cB int32
	var bk, cC, bl, cD, bm, V, bn, bo, bp, bq, K, W, br, cE, bs, aK int32
	var bt, X, bu, Y, cF, bv, aL, aM, cG, bw, cH, bx, Z, aN, aO, aP int32
	var aQ, aR, aS, cI, by, aT, aU, L, bz, aV, aW, aX, aY, cJ, aZ, aa int32
	var cK, cL, cM, E, cN, cO, cP, bA, a0, cQ, cR, bB, cS, cT, bC, F int32
	var cU, bD, a1, bE, a2, N, bF, ab, cV, ac, cW, bG, G, cX, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, cY, cZ, c0 int32
	var c1, c2, c3, d, c4, c5, c6 int32
	f = 0
	bH = m.G1
	if bH == 2 {
		goto f
	}
	e = l0
	x = l1
	O = l2
	a3 = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	a4 = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	a5 = f
	aE = f
g:
	b5 = m.G1
	if b5 == 2 {
		goto h
	}
	H = f
i:
	cc = m.G1
	if cc == 0 {
		goto j
	}
	P = a3
	y = a4
	aF = a5
k:
	cg = m.G1
	a8 = 0
	if base.B2i32(cg == a8)|base.B2i32(H == a8) != 0 {
		goto l
	}
	I = as
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	a9 = P
	z = av
	A = ay
	B = az
	C = aA
	D = aB
o:
	v = a9
	n = I
	o = at
	s = au
	t = aw
	p = ax
	u = aC
	q = aD
	r = aE
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(H == 1) != 0 {
		goto p
	}
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	Q = v
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	aH = Q
	R = s
	h = t
	i = u
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	be = aH
	bf = n
	g = q
	j = r
w:
	aI = be
	k = bf
	bg = o
	l = R
	bh = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto y
	}
	aJ = bg
	w = bh
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	T = aI
	U = aJ
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(H == 2) != 0 {
		goto C
	}
	J = U
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	bo = T
	bp = J
	bq = w
F:
	K = bo
	W = bp
	br = bq
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	Y = br
I:
	cF = m.G1
	if Y&base.B2i32(cF == 0) != 0 {
		v = K
		n = k
		o = W
		s = l
		t = h
		p = Y
		u = i
		q = g
		r = j
		goto a
	}
	bv = K
	aL = W
	aM = Y
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	bx = bv
L:
	Z = bx
	aN = k
	aO = aL
	aP = l
	aQ = aM
	aR = g
	aS = j
d:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	by = Z
	aT = aN
	aU = aO
	L = aP
	bz = h
	aV = aQ
	aW = i
	aX = aR
	aY = aS
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	aZ = by
	aa = bz
P:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(H == 3) != 0 {
		goto Q
	}
	E = aT
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
T:
	cP = m.G1
	if cP == 0 {
		goto U
	}
	bA = L
V:
	a0 = bA
W:
	cQ = m.G1
	if cQ == 0 {
		goto X
	}
	bB = a0
Y:
	cS = m.G1
	if cS != 0 {
		goto Z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bC = cT
aa:
	F = bC
ab:
	cU = m.G1
	if cU == 0 {
		goto ac
	}
	bG = x
ad:
	G = bG
b:
	cX = m.G1
	if cX == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 76
	bL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bM
	x = b4
	O = bN
	a3 = bO
	as = bP
	at = bQ
	au = bR
	av = bU
	aw = bS
	a4 = bT
	ax = bV
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	a5 = b2
	aE = b3
	goto g
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aq
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 76
	m.StepsLeft = b
	return 0
h:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	H = cb
	goto i
j:
	cd = m.G0
	a6 = cd - 16
	m.G0 = a6
	a7 = e + 8
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	P = cf
	y = a6
	aF = a7
	goto k
l:
	m.StepsLeft = b - 1
	ch = m.T0[P].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		ad = P
		ae = as
		af = at
		ag = au
		ah = av
		ai = aw
		aj = ax
		ak = ay
		al = az
		am = aA
		an = aB
		ao = aC
		ap = aD
		aq = aE
		ar = 0
		goto c
	}
	I = ch
	goto m
n:
	ck = base.B2i32(I == -1)
	if I == -1 {
		goto af
	}
	aG = I
ag:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	a9 = ck
	z = e + 20
	A = e + 3
	B = aG
	C = e + 16
	D = e + 12
	goto o
af:
	aG = 0
	goto ag
p:
	m.StepsLeft = b - 1
	Fn9468(m, e)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cm = m.G1
	if cm == ba {
		ad = v
		ae = n
		af = o
		ag = s
		ah = z
		ai = t
		aj = p
		ak = A
		al = B
		am = C
		an = D
		ao = u
		ap = q
		aq = r
		ar = ba
		goto c
	}
	goto q
r:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Q = base.B2i32(4 < uint32(co))
	goto s
t:
	if Q != 0 {
		by = Q
		aT = n
		aU = o
		L = s
		bz = t
		aV = p
		aW = u
		aX = q
		aY = r
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = base.B2i32(uint32(bb) < uint32(bc))
	R = bb
	h = cq
	i = bc
	goto u
v:
	if aH != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(z)))
		cs = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		be = h
		bf = bd + R*12
		g = bd
		j = cs
		goto w
	}
	Z = h
	aN = n
	aO = o
	aP = R
	aQ = p
	aR = q
	aS = r
	goto d
y:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = 0
	w = base.B2i32(B != cu)
	goto z
A:
	if w != 0 {
		K = aI
		W = aJ
		br = w
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x != S {
		cw = *(*int32)(unsafe.Add(a, uint32(aF)))
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		T = cx
		U = S
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = base.B2i32(g != bi)
	if g != bi {
		v = bj
		n = k
		o = S
		s = l
		t = h
		p = w
		u = i
		q = g
		r = j
		goto a
	}
	bv = bj
	aL = S
	aM = w
	goto J
C:
	m.StepsLeft = b - 1
	cz = m.T0[T].(func(*base.Module, int32, int32) int32)(m, x, U)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ad = T
		ae = k
		af = U
		ag = l
		ah = z
		ai = h
		aj = w
		ak = A
		al = B
		am = C
		an = D
		ao = i
		ap = g
		aq = j
		ar = 2
		goto c
	}
	J = cz
	goto D
E:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cC = base.B2i32(j != bk)
	if j != bk {
		v = cC
		n = k
		o = J
		s = l
		t = h
		p = w
		u = i
		q = g
		r = j
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	cD = base.B2i32(i != bl)
	if i != bl {
		v = cD
		n = k
		o = J
		s = l
		t = h
		p = w
		u = i
		q = g
		r = j
		goto a
	}
	bm = base.B2i32(J == 0)
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = base.B2i32(h != V)
	if h != V {
		v = V
		n = k
		o = bm
		s = l
		t = h
		p = bn
		u = i
		q = g
		r = j
		goto a
	}
	bo = V
	bp = bm
	bq = bn
	goto F
H:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = base.B2i32(g != bs)
	if g != bs {
		goto e
	}
	if W != 0 {
		goto e
	}
	bt = k + 12
	X = l + 1
	bu = base.B2i32(i != X)
	if i != X {
		aI = K
		k = bt
		bg = bu
		l = X
		bh = aK
		goto x
	}
	Z = K
	aN = bt
	aO = bu
	aP = X
	aQ = aK
	aR = g
	aS = j
	goto d
e:
	Y = aK
	goto I
K:
	bw = l + 2
	switch bw {
	case 0:
		v = bw
		n = k
		o = aL
		s = l
		t = h
		p = aM
		u = i
		q = g
		r = j
		goto a
	case 1:
	default:
		a0 = l
		goto W
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bx = cH
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = Z + 1
	F = -1
	goto ab
O:
	aZ = y + 12
	aa = y + 8
	goto P
Q:
	m.StepsLeft = b - 1
	cL = Fn9469(m, e, aZ, x, aa)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ad = aZ
		ae = aT
		af = aU
		ag = L
		ah = z
		ai = aa
		aj = aV
		ak = A
		al = B
		am = C
		an = D
		ao = aW
		ap = aX
		aq = aY
		ar = 3
		goto c
	}
	E = cL
	goto R
S:
	cO = base.B2i32(E == -2)
	if E == -2 {
		v = cO
		n = E
		o = aU
		s = L
		t = aa
		p = aV
		u = aW
		q = aX
		r = aY
		goto a
	}
	goto T
U:
	if E == -1 {
		bB = L
		goto Y
	}
	bA = E - 2
	goto V
X:
	cR = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(cR+a0*12+8))) = O
	G = 1
	goto b
Z:
	bC = bB
	goto aa
ac:
	bD = e + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = a1 + 1
	bE = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a2 = bE + a1*12
	*(*int32)(unsafe.Add(a, uint32(a2))) = B
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = O
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = x
	N = 0
	if F == -1 {
		G = N
		goto b
	}
	bF = 2
	ab = a1 + bF
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = int32(int64(bE) + int64(int32(12)<<(uint(cV)%32)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e+bF))))
	switch cW {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ac+F<<2))) = ab
	bG = N
	goto ad
aj:
	*(*int32)(unsafe.Add(a, uint32(ac+F<<2))) = ab
	G = N
	goto b
ai:
	*(*uint16)(unsafe.Add(a, uint32(ac+F<<1))) = uint16(ab)
	G = N
	goto b
ah:
	*(*uint8)(unsafe.Add(a, uint32(ac+F))) = uint8(ab)
	G = N
	goto b
ae:
	m.G0 = y + 16
	m.StepsLeft = b
	return G
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cm, cn, co, cp, cq, u, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, g, h, D, aD, aE, aF, Q, aG, R, S, cB, cC, cD, cE, cF int32
	var cG, cH, e, cI, bd, cJ, cK, cL, cM, cN, cO, cP, ag, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, be, cY, cZ, bf, c0, c1, c2, c3, c4, c5, bg int32
	var c6, c7, c8, c9, da, bh, db, c, dc, dd, de, bi, bj, E, T, ah int32
	var df, aH, aI, dg, dh, U, A, K, ai, L, N, di, bk, dj, dk, bl int32
	var dl, aJ, dm, aK, dn, do, bm, F, aj, dp, dq, dr, V, ds, W, bn int32
	var ak, al, G, dt, X, bo, bp, bq, du, br, bs, aL, dv, bt, bu, bv int32
	var bw, Y, H, Z, B, C, dw, dx, am, dy, an, dz, dA, dB, ao, ap int32
	var dC, dD, dE, v, aM, dF, bx, by, bz, x, bA, I, bB, bC, dG, O int32
	var bD, aa, aq, dH, bE, aN, dI, bF, bG, bH, ar, f, as, dJ, dK, bI int32
	var dL, aO, aP, dM, bJ, dN, dO, dP, dQ, dR, dS, dT, d, dU, dV, dW int32
	var dX, dY, dZ, d0, aQ, d1, bK, at, d2, d3, bL, bM, aR, ab, bN, d4 int32
	var bO, aS, bP, d5, bQ, d6, d7, d8, bR, d9, ea, aT, eb, J, ec, ed int32
	var bS, ee, bT, ef, bU, bV, eg, eh, ei, ej, ek, bW, el, em, en, eo int32
	var ep, aU, eq, bX, ac, i, er, es, y, et, eu, ev, bY, ew, au, ex int32
	var aV, aW, ey, ez, P, eA, av, eB, aX, aY, eC, eD, ad, eE, bZ, aw int32
	var b0, aZ, a0, a1, eF, ae, af, ax, ay, az, aA, eG, eH, b1, b2, b3 int32
	var b4, b5, b6, eI, b7, a2, a3, a4, a5, a6, a7, a8, eJ, eK, aB, eL int32
	var eM, eN, b8, b9, ca, a9, cb, cc, cd, ce, eO, cf, eP, eQ, eR, eS int32
	var eT, cg, eU, eV, ba, ch, eW, eX, eY, eZ, e0, e1, e2, ci, e3, e4 int32
	var aC, e5, bb, bc, e6, cj, e7, e8, e9, fa, fb, fc, fd, fe, ck, ff int32
	var fg, fh, fi, fj, j, k, l, n, o, p, q, r, s, t, fk, fl int32
	var fm, fn, fo, fp, w, fq, fr, fs int32
	var cl int64
	z = 0
	cm = m.G1
	if cm == 2 {
		goto p
	}
	g = l0
	h = l1
	D = l2
	aD = z
	aE = z
	aF = z
	Q = z
	aG = z
	R = z
	S = z
q:
	cB = m.G1
	if cB == 2 {
		goto r
	}
	e = z
s:
	cI = m.G1
	bd = 0
	if base.B2i32(cI == bd)|base.B2i32(e == bd) != 0 {
		goto t
	}
	c = aG
u:
	dc = m.G1
	if dc == 0 {
		goto v
	}
	E = aD
	T = aE
	ah = aF
w:
	df = m.G1
	if df == 0 {
		goto x
	}
	U = E
	A = T
	K = ah
	ai = Q
	L = R
	N = S
y:
	di = m.G1
	if U != 0 {
		goto z
	}
	bk = 1
A:
	if bk != 0 {
		goto B
	}
	aK = ai
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	F = U
	aj = aK
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	V = aj
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	bn = A
I:
	ak = F
	al = bn
	G = V
f:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	bu = ak
	bv = al
K:
	bw = bu
	Y = bv
	H = K
	Z = G
	B = L
	C = N
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	am = bw
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	an = am
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	ao = g
	ap = h
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	v = ao
	aM = ap
V:
	dF = m.G1
	if dF == 0 {
		goto W
	}
	by = an
	bz = Y
X:
	x = aM
	bA = by
	I = bz
	bB = H
	bC = Z
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	ar = bA
	f = bB
	as = bC
aa:
	dJ = m.G1
	if dJ == 0 {
		goto ab
	}
	aP = ar
ac:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bX = f
ae:
	ac = aP
	i = bX
b:
	er = m.G1
	if er == 0 {
		goto af
	}
	y = ac
ag:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	bY = as
ai:
	ew = m.G1
	if ew != 0 {
		goto aj
	}
	au = base.B2i32(i == 0)
ak:
	ex = m.G1
	if ex == 0 {
		goto al
	}
	aW = au
am:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
ao:
	P = aW
j:
	eA = m.G1
	if eA != 0 {
		goto ap
	}
	av = base.B2i32(y == 0)
aq:
	eB = m.G1
	if eB == 0 {
		goto ar
	}
	aY = av
as:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	ad = aY
k:
	eE = m.G1
	if eE == 0 {
		goto av
	}
	aZ = x
	a0 = y
	a1 = I
aw:
	eF = m.G1
	if eF == 0 {
		b1 = v
		b2 = aZ
		b3 = a0
		b4 = a1
		b5 = ad
		b6 = P
		goto ax
	}
	ae = v
	af = aZ
	ax = a0
	ay = a1
	az = ad
	aA = P
l:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	b1 = ae
	b2 = af
	b3 = ax
	b4 = ay
	b5 = az
	b6 = aA
ax:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	b7 = b1
	a2 = b2
	a3 = b3
	a4 = b4
	a5 = b5
	a6 = b6
	a7 = B
	a8 = C
aB:
	eJ = m.G1
	if eJ == 0 {
		goto aC
	}
	aB = b7
aD:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(e == 9) != 0 {
		goto aE
	}
aF:
	eN = m.G1
	if eN == 0 {
		goto aG
	}
	b8 = aB
	b9 = a2
	ca = a3
	a9 = a4
	cb = a5
	cc = a6
	cd = a7
	ce = a8
aH:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 10) != 0 {
		goto aI
	}
aJ:
	fj = m.G1
	if fj == 0 {
		goto aK
	}
	m.StepsLeft = b
	return
p:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 40
	cq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = cr
	h = cA
	D = cs
	aD = ct
	aE = cu
	aF = cv
	Q = cw
	aG = cx
	R = cy
	S = cz
	goto q
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = t
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = s
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 40
	m.StepsLeft = b
	return
r:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto s
t:
	cJ = m.G1
	if cJ == 2 {
		goto aL
	}
	ag = D
aM:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	be = 0
aO:
	if base.B2i32(cQ == 0)|base.B2i32(be == 0) != 0 {
		goto aP
	}
	bf = ag
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G1
	if db == 1 {
		j = g
		k = h
		l = aD
		n = aE
		o = aF
		p = Q
		q = aG
		r = R
		s = S
		t = 0
		goto a
	}
	c = bh
	goto u
aL:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ag = cP
	goto aM
aS:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + bg
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bg
	bh = 0
	goto m
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	be = cX
	goto aO
aP:
	m.StepsLeft = b - 1
	cY = Fn6037(m, ag)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aS
	}
	bf = cY
	goto aQ
aR:
	bh = bf
	goto m
v:
	dd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	de = base.I32_div_s(g, int32(2))
	bi = dd + de
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = bi
	T = base.B2i32(uint32(bi) <= uint32(int32(1)<<(uint(bj)%32)))
	ah = bj
	goto w
x:
	if T != 0 {
		bw = E
		Y = T
		H = ah
		Z = Q
		B = R
		C = S
		goto L
	}
	if 134217728 <= uint32(E) {
		b7 = g
		a2 = h
		a3 = E
		a4 = T
		a5 = ah
		a6 = Q
		a7 = R
		a8 = S
		goto aB
	}
	aH = 32 - base.I32_clz(E)
	aI = aH << 3
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[73]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[74]))))
	U = base.B2i32(15 < uint32(E))
	A = int32(12) << (uint(aH) % 32)
	K = aH
	ai = aI
	L = dg
	N = dh
	goto y
z:
	bk = di
	goto A
B:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 1) != 0 {
		goto aT
	}
	aJ = ai
aU:
	dm = m.G1
	if dm == 0 {
		ak = U
		al = A
		G = aJ
		goto f
	}
	aK = aJ
	goto C
aT:
	m.StepsLeft = b - 1
	dk = Fn5838(m, A)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		j = g
		k = h
		l = U
		n = A
		o = K
		p = ai
		q = c
		r = L
		s = N
		t = bl
		goto a
	}
	aJ = dk
	goto aU
D:
	do = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	bm = do << 2
	F = bm
	aj = A + bm
	goto E
F:
	m.StepsLeft = b - 1
	dq = Fn5838(m, aj)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = g
		k = h
		l = F
		n = A
		o = K
		p = aj
		q = c
		r = L
		s = N
		t = 2
		goto a
	}
	V = dq
	goto G
H:
	W = A + V
	if W == 0 {
		ak = F
		al = W
		G = V
		goto f
	}
	if F == 0 {
		ak = F
		al = W
		G = V
		goto f
	}
	base.MemoryFill(m, W, int32(0), F)
	bn = W
	goto I
J:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bo = int32(1) << (uint(X) % 32)
	cl = base.I64_extend_i32_u(bo) * 12
	if base.I32_wrap_i64(int64(uint64(cl)>>32)) != 0 {
		b8 = g
		b9 = h
		ca = X
		a9 = bo
		cb = K
		cc = G
		cd = L
		ce = N
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = base.I32_wrap_i64(cl)
	if bq != 0 {
		goto aV
	}
aW:
	if 5 <= uint32(X) {
		goto aX
	}
	br = 0
aY:
	m.StepsLeft = b - 1
	Fn5863(m, bp, int32(int64(br)+int64(int32(12)<<(uint(X)%32))))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = G
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(L)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c+bs))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	aL = c + 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bt = dv + bs
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bt)
	bu = aL
	bv = bt
	goto K
aV:
	base.MemoryCopy(m, G, bp, bq)
	goto aW
aX:
	du = *(*int32)(unsafe.Add(a, uint32(X<<3)+uint32(_consts[75])))
	br = du << 2
	goto aY
M:
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = dx
	goto N
O:
	if am != 0 {
		ae = g
		af = h
		ax = am
		ay = Y
		az = H
		aA = Z
		goto l
	}
	an = base.B2i32(2 < g)
	goto P
Q:
	if an != 0 {
		v = g
		aM = h
		goto V
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	dB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ao = dA
	ap = dB
	goto R
S:
	m.StepsLeft = b - 1
	Fn9500(m, c, D, ao, ap)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = ao
		k = ap
		l = an
		n = Y
		o = H
		p = Z
		q = c
		r = B
		s = C
		t = 3
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return
W:
	bx = base.B2i32(4 < uint32(H))
	if 4 < uint32(H) {
		ae = v
		af = aM
		ax = bx
		ay = Y
		az = H
		aA = Z
		goto l
	}
	by = bx
	bz = 0
	goto X
Z:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O == 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	aa = O + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aq == 0 {
		goto aZ
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if dH&8220 != 0 {
		goto a0
	}
	bF = aq
a1:
	bG = bF
a2:
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = base.B2i32(bG != bH)
	f = O
	as = bH
	goto aa
n:
	switch O {
	case 0:
		aa = 28518452
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if O&1 != 0 {
		goto a5
	}
	bD = 28520028
a6:
	aa = bD
	goto c
a4:
	aa = 28518448
	goto c
a3:
	aa = 28518444
	goto c
a5:
	bD = 28518380
	goto a6
aZ:
	bG = 0
	goto a2
a0:
	bE = aq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if dI&8220 != 0 {
		bE = aN
		goto a7
	}
	bF = aN
	goto a1
ab:
	if ar != 0 {
		ac = ar
		i = f
		goto b
	}
	dK = base.B2i32(f == 0)
	if f == 0 {
		ac = dK
		i = f
		goto b
	}
	bI = f & 3
	if bI != 0 {
		ac = bI
		i = f
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aO = dL & 8
	if aO != 0 {
		ac = aO
		i = f
		goto b
	}
	aP = aO
	goto ac
ad:
	bJ = 0
	dN = m.G1
	if dN == 2 {
		goto a8
	}
	d = f
a9:
	dU = m.G1
	if dU == 2 {
		goto ba
	}
	aQ = bJ
bb:
	d1 = m.G1
	if d1 == 0 {
		goto bc
	}
	at = bJ
bd:
	d2 = m.G1
	if d2 == 0 {
		goto be
	}
bf:
	d8 = m.G1
	bR = 0
	if base.B2i32(d8 == bR)|base.B2i32(aQ == bR) != 0 {
		goto bg
	}
	aT = d
bh:
	eb = m.G1
	if eb == 0 {
		goto bi
	}
	J = aT
d:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aQ == 1) != 0 {
		goto bj
	}
	bT = J
bk:
	ef = m.G1
	if ef == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eq = m.G1
	if eq == 1 {
		j = v
		k = x
		l = aP
		n = I
		o = f
		p = as
		q = c
		r = B
		s = C
		t = 4
		goto a
	}
	bX = aU
	goto ae
a8:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	d = dT
	goto a9
o:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bV
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bW
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bU
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bW
	aU = 0
	goto g
ba:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aQ = d0
	goto bb
bc:
	bK = 0
	at = base.B2i32(d == bK) | base.B2i32(d&3 != bK)
	goto bd
be:
	if at == 0 {
		goto bm
	}
	bL = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(bL)%32)&43 != 0 {
		goto bn
	}
	bM = 0
bo:
	if bM != 0 {
		goto e
	}
	aR = d&1 | 20
bp:
	if uint32(aR) < 4 {
		goto h
	}
	if aR == 26 {
		goto bq
	}
	if at != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 26 {
		goto e
	}
	if aS&127002 == 53274 {
		goto e
	}
	if aS&131072 != 0 {
		goto br
	}
	bP = 1610612736
bs:
	bQ = bP
bt:
	if bQ&67633151 != 0 {
		J = d
		goto d
	}
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d6 != d7 {
		J = d
		goto d
	}
	goto bf
bu:
	if ab&131072 != 0 {
		J = d
		goto d
	}
	goto h
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bQ = d5
	goto bt
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = d3 & 31
	goto bp
bn:
	bM = base.B2i32(uint32(bL) <= 5)
	goto bo
bq:
	if at != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab&127007 == 53274 {
		goto bu
	}
	if ab&31 != 26 {
		goto i
	}
	if ab&127002 == 53274 {
		goto i
	}
	if ab&131072 != 0 {
		goto bv
	}
	bN = 1610612736
bw:
	bO = bN
bx:
	if bO&67633151 == 0 {
		goto h
	}
	J = d
	goto d
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bO = d4
	goto bx
bv:
	bN = 1879048193
	goto bw
br:
	bP = 1879048193
	goto bs
bg:
	m.StepsLeft = b - 1
	d9 = Fn9553(m, d)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bU = d
		bV = 0
		goto o
	}
	aT = d9
	goto bh
bi:
	aU = aT
	goto g
bj:
	m.StepsLeft = b - 1
	ed = Fn9608(m, J)
	a = m.M
	b = m.StepsLeft
	bS = 1
	ee = m.G1
	if ee == bS {
		bU = J
		bV = bS
		goto o
	}
	bT = ed
	goto bk
bl:
	aU = bT
	goto g
af:
	es = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = es
	goto ag
ah:
	m.StepsLeft = b - 1
	eu = Fn9467(m, c, i, y)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		j = v
		k = x
		l = y
		n = I
		o = i
		p = as
		q = c
		r = B
		s = C
		t = 5
		goto a
	}
	bY = eu
	goto ai
aj:
	au = bY
	goto ak
al:
	if au != 0 {
		P = au
		goto j
	}
	aV = i & 3
	if aV != 0 {
		P = aV
		goto j
	}
	aW = aV
	goto am
an:
	m.StepsLeft = b - 1
	Fn5669(m, D, i)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = v
		k = x
		l = y
		n = I
		o = i
		p = aW
		q = c
		r = B
		s = C
		t = 6
		goto a
	}
	goto ao
ap:
	av = i
	goto aq
ar:
	if av != 0 {
		ad = av
		goto k
	}
	aX = y & 3
	if aX != 0 {
		ad = aX
		goto k
	}
	aY = aX
	goto as
at:
	m.StepsLeft = b - 1
	Fn5669(m, D, y)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = v
		k = x
		l = y
		n = I
		o = aY
		p = P
		q = c
		r = B
		s = C
		t = 7
		goto a
	}
	goto au
av:
	bZ = x + 8
	aw = I + 2
	b0 = base.B2i32(aw < v)
	if aw < v {
		x = bZ
		bA = b0
		I = aw
		bB = ad
		bC = P
		goto Y
	}
	aZ = bZ
	a0 = b0
	a1 = aw
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn9501(m, c, ae, af, D)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = ae
		k = af
		l = ax
		n = ay
		o = az
		p = aA
		q = c
		r = B
		s = C
		t = 8
		goto a
	}
	goto az
aA:
	m.StepsLeft = b
	return
aC:
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = eK
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, aB, 25253016, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = aB
		k = a2
		l = a3
		n = a4
		o = a5
		p = a6
		q = c
		r = a7
		s = a8
		t = 9
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cf = 0
	eP = m.G1
	if eP == 2 {
		goto by
	}
	ba = 12
	ch = cf
bz:
	eW = m.G1
	if eW == 2 {
		goto bA
	}
	ci = cf
bB:
	e3 = m.G1
	if e3 == 0 {
		goto bC
	}
	bb = ba
	bc = ch
bD:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(ci == cj) != 0 {
		goto bE
	}
bF:
	e8 = m.G1
	if e8 == 0 {
		goto bG
	}
bH:
	fi = m.G1
	if fi == 1 {
		j = b8
		k = b9
		l = ca
		n = a9
		o = cb
		p = cc
		q = c
		r = cd
		s = ce
		t = 10
		goto a
	}
	goto aJ
by:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cg)))
	eV = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ba = eU
	ch = eV
	goto bz
bI:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bb
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bc
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	goto bH
bA:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ci = e2
	goto bB
bC:
	e4 = m.G0
	aC = e4 - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a9
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = e5
	bc = aC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5099(m, bb, 25350671, bc)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, b0, b1, b2, b3, b4, s, b5, b6, b7, b8, b9, ca, cb, cc, l int32
	var av, h, n, aU, F, Q, aV, cd, ce, cf, cg, ch, ci, cj, q, ck int32
	var aW, aw, cl, Y, ax, r, cm, aX, R, Z, cn, aY, ay, co, aZ, a0 int32
	var aa, cp, a1, a2, cq, cr, a3, e, a4, cs, a5, C, ab, ct, a6, ac int32
	var a7, az, aA, aB, aC, cu, cv, a8, cw, ad, cx, cy, a9, o, ba, ae int32
	var cz, af, cA, bb, S, ag, cB, bc, aD, cC, bd, be, ah, cD, bf, cE int32
	var cF, bg, f, bh, cG, aE, d, cH, ai, cI, bi, bj, bk, aF, aG, cJ int32
	var aH, cK, cL, cM, cN, cO, G, cP, cQ, cR, cS, cT, cU, aj, ak, aI int32
	var al, aJ, bl, cV, T, cW, cX, cY, cZ, c0, c1, c2, aK, c3, bm, aL int32
	var c4, c5, p, c6, c7, bn, U, c8, aM, aN, bo, c9, aO, bp, da, bq int32
	var db, dc, br, bs, bt, bu, dd, de, df, dg, dh, di, H, dj, dk, dl int32
	var bv, dm, bw, c, bx, dn, do, by, bz, am, an, dp, bA, dq, dr, ds int32
	var bB, ao, dt, bC, bD, du, dv, ap, dw, V, W, dx, dy, dz, bE, bF int32
	var aq, I, dA, bG, dB, dC, dD, bH, ar, dE, bI, bJ, dF, dG, J, dH int32
	var dI, dJ, bK, bL, as, K, dK, bM, dL, dM, dN, bN, at, dO, bO, bP int32
	var dP, dQ, L, dR, dS, bQ, dT, dU, X, bR, dV, dW, D, bS, dX, dY int32
	var bT, dZ, d0, bU, N, O, d1, aP, aQ, au, d2, aR, bV, bW, bX, i int32
	var j, k, g, d3, aS, aT, d4, d5, d6, d7, d8, bY, bZ, E, d9, t int32
	var u, v, w, x, y, z, A, ea, eb, ec, ed, ee, ef, B, eg, eh int32
	var ei int32
	_ = d5
	P = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	l = l0
	av = l1
	h = l2
	n = l3
	aU = P
	F = P
	Q = P
	aV = P
r:
	cd = m.G1
	if cd == 2 {
		goto s
	}
	q = P
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	Y = av
	ax = aU
	r = aV
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	aa = Y
x:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(q == a1) != 0 {
		goto y
	}
	a3 = l
z:
	e = a3
	a4 = aa
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	C = a4
	ab = ax
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	aB = ab
	aC = Q
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	ad = C
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	a9 = aC
I:
	o = ad
	ba = aB
	ae = a9
J:
	cz = m.G1
	if cz != 0 {
		goto K
	}
	af = base.B2i32(ae&18432 == 2048)
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	ah = af
N:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	bg = o
P:
	f = bg
	bh = ah
Q:
	cG = m.G1
	if cG == 0 {
		goto R
	}
	aE = bh
	d = ae
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	ai = aE
U:
	cI = m.G1
	if cI == 0 {
		goto V
	}
	aG = ai
W:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(q == 3) != 0 {
		goto X
	}
	bw = h
Y:
	c = bw
	bx = aG
Z:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
	am = bx
	an = F
ab:
	dp = m.G1
	if an != 0 {
		goto ac
	}
	bA = 1
ad:
	if bA != 0 {
		goto ae
	}
	ao = am
af:
	dt = m.G1
	if dt == 0 {
		goto ag
	}
	V = ao
	W = an
ah:
	dx = m.G1
	if dx == 0 {
		goto ai
	}
	aq = V
	I = W
aj:
	dA = m.G1
	if I != 0 {
		goto ak
	}
	bG = 1
al:
	if bG != 0 {
		goto am
	}
	ar = aq
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	as = ar
	K = I
ap:
	dK = m.G1
	if K != 0 {
		goto aq
	}
	bM = 1
ar:
	if bM != 0 {
		goto as
	}
	at = as
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
	i = c
	j = at
	k = K
	g = d
a:
	d3 = m.G1
	if d3 == 0 {
		goto av
	}
	aS = i
	aT = n
aw:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(q == 7) != 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	bZ = g
aA:
	E = bZ
c:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = b5
	av = cc
	h = b6
	n = b7
	aU = b8
	F = b9
	Q = ca
	aV = cb
	goto r
b:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = A
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
	m.StepsLeft = b
	return 0
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	q = cj
	goto t
u:
	aW = m.G0
	aw = aW - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = av
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = base.B2i32(cl&18432 == 2048)
	ax = aW
	r = aw
	goto v
w:
	if Y != 0 {
		e = l
		a4 = Y
		goto A
	}
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	R = l + 4
d:
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if Z == 0 {
		goto aC
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if cn&8220 != 0 {
		goto aD
	}
	aZ = Z
aE:
	a0 = aZ
aF:
	aa = a0
	goto x
f:
	switch l {
	case 0:
		R = 28518452
		goto d
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if l&1 != 0 {
		goto aI
	}
	aX = 28520028
aJ:
	R = aX
	goto d
aH:
	R = 28518448
	goto d
aG:
	R = 28518444
	goto d
aI:
	aX = 28518380
	goto aJ
aC:
	a0 = 0
	goto aF
aD:
	aY = Z
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if co&8220 != 0 {
		aY = ay
		goto aK
	}
	aZ = ay
	goto aE
y:
	a2 = 1
	m.StepsLeft = b - 1
	cq = Fn9561(m, aa, l, a2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == a2 {
		t = l
		u = aa
		v = h
		w = n
		x = ax
		y = F
		z = Q
		A = 0
		goto b
	}
	a3 = cq
	goto z
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = a5
	ab = base.B2i32(a5 == 0)
	goto C
D:
	if ab != 0 {
		az = ab
		aA = Q
		goto g
	}
	a6 = C & 3
	if a6 != 0 {
		az = a6
		aA = Q
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = base.B2i32(ac&31 == 5)
	if ac&31 == 5 {
		o = C
		ba = a7
		ae = ac
		goto J
	}
	az = a7
	aA = ac
g:
	aB = az
	aC = aA
	goto E
F:
	m.StepsLeft = b - 1
	cv = Fn7699(m, C, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cw = m.G1
	if cw == a8 {
		t = e
		u = C
		v = h
		w = n
		x = aB
		y = F
		z = aC
		A = a8
		goto b
	}
	ad = cv
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = cy
	goto I
K:
	af = ba
	goto L
M:
	if af != 0 {
		f = o
		bh = af
		goto Q
	}
	if o == 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	S = o + 4
e:
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if ag == 0 {
		goto aL
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if cB&8220 != 0 {
		goto aM
	}
	bd = ag
aN:
	be = bd
aO:
	ah = be
	goto N
h:
	switch o {
	case 0:
		S = 28518452
		goto e
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if o&1 != 0 {
		goto aR
	}
	bb = 28520028
aS:
	S = bb
	goto e
aQ:
	S = 28518448
	goto e
aP:
	S = 28518444
	goto e
aR:
	bb = 28518380
	goto aS
aL:
	be = 0
	goto aO
aM:
	bc = ag
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if cC&8220 != 0 {
		bc = aD
		goto aT
	}
	bd = aD
	goto aN
O:
	bf = 1
	m.StepsLeft = b - 1
	cE = Fn9561(m, ah, o, bf)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bf {
		t = e
		u = o
		v = h
		w = n
		x = ah
		y = F
		z = ae
		A = 2
		goto b
	}
	bg = cE
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	aE = base.B2i32(h == 2)
	d = 0
	goto S
T:
	if aE != 0 {
		E = d
		goto c
	}
	ai = base.B2i32(h == 0)
	goto U
V:
	if ai != 0 {
		aF = ai
		goto i
	}
	bi = h & 3
	if bi != 0 {
		aF = bi
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = base.B2i32(bj&31 == 5)
	if bj&31 == 5 {
		c = h
		bx = bk
		goto Z
	}
	aF = bk
i:
	aG = aF
	goto W
X:
	aH = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	aj = h
	ak = 5
	aI = 25251021
	al = 3377
	aJ = aH
	bl = aH
aV:
	cV = m.G1
	if cV != 0 {
		goto aW
	}
	T = 2
aX:
	cW = m.G1
	if cW == 2 {
		goto aY
	}
	aK = aH
aZ:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(aK == bm) != 0 {
		goto a0
	}
	p = aJ
a1:
	c6 = m.G1
	if c6 == 0 {
		goto a2
	}
	aO = ak
	bp = T
a3:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aK == 1) != 0 {
		goto a4
	}
a5:
	dc = m.G1
	if dc == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		t = e
		u = f
		v = h
		w = n
		x = aG
		y = F
		z = d
		A = 3
		goto b
	}
	bw = bv
	goto Y
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bu
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bs
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bv = 0
	goto j
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aj = cP
	ak = cQ
	aI = cR
	al = cS
	aJ = cT
	bl = cU
	goto aV
aW:
	T = bl
	goto aX
aY:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aK = c2
	goto aZ
a0:
	aL = 0
	m.StepsLeft = b - 1
	c4 = Fn11095(m, aj, al, aL, aL)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		br = ak
		bs = T
		bt = aJ
		bu = aL
		goto k
	}
	p = c4
	goto a1
a2:
	switch p - 2 {
	case 0, 8:
		bo = T
		goto a7
	default:
	}
	if p == 0 {
		goto l
	}
	if p&3 != 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = T
	aN = c7 & 31
m:
	if aN != ak {
		goto a8
	}
	bo = p
a7:
	bv = bo
	goto j
a8:
	m.StepsLeft = b - 1
	c9 = Fn10037(m, al)
	a = m.M
	b = m.StepsLeft
	aO = c9
	bp = aM
	goto a3
l:
	bn = 1
	U = base.I32_rotl(p, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bn) == 0 {
		aM = U
		aN = p&bn | 20
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[76])))
	aM = U
	aN = c8
	goto m
a4:
	m.StepsLeft = b - 1
	Fn5165(m, aj, aI, aO, p)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		br = aO
		bs = bp
		bt = p
		bu = bq
		goto k
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	if c == 2 {
		E = d
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	by = 127
	bz = int32(uint32(do)>>22) & by
	am = bz
	an = base.B2i32(bz != by)
	goto ab
ac:
	bA = dp
	goto ad
ae:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(q == 4) != 0 {
		goto a9
	}
	bB = am
ba:
	ao = bB
	goto af
a9:
	m.StepsLeft = b - 1
	dr = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		t = e
		u = f
		v = c
		w = n
		x = am
		y = an
		z = d
		A = 4
		goto b
	}
	bB = dr
	goto ba
ag:
	bC = 0
	if ao < bC {
		ap = bC
		goto n
	}
	bD = ao & 16777215
	du = *(*int32)(unsafe.Add(a, _consts[77]))
	if du <= bD {
		ap = 0
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[78])))
	ap = dv
n:
	dw = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	V = ap
	W = base.B2i32(dw != 1)
	goto ah
ai:
	if W != 0 {
		i = c
		j = V
		k = W
		g = d
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(V+71))))
	if dy&1 != 0 {
		i = c
		j = V
		k = W
		g = d
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = 127
	bF = int32(uint32(dz)>>22) & bE
	aq = bF
	I = base.B2i32(bF != bE)
	goto aj
ak:
	bG = dA
	goto al
am:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 5) != 0 {
		goto bb
	}
	bH = aq
bc:
	ar = bH
	goto an
bb:
	m.StepsLeft = b - 1
	dC = Fn4623(m, f)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = e
		u = f
		v = c
		w = n
		x = aq
		y = I
		z = d
		A = 5
		goto b
	}
	bH = dC
	goto bc
ao:
	bI = 0
	if ar < bI {
		J = bI
		goto o
	}
	bJ = ar & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[77]))
	if dF <= bJ {
		J = 0
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bJ<<4)+uint32(_consts[78])))
	J = dG
o:
	dH = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if dH != 1 {
		i = c
		j = J
		k = I
		g = d
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(J+71))))
	if dI&1 != 0 {
		i = c
		j = J
		k = I
		g = d
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 127
	bL = int32(uint32(dJ)>>22) & bK
	as = bL
	K = base.B2i32(bL != bK)
	goto ap
aq:
	bM = dK
	goto ar
as:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 6) != 0 {
		goto bd
	}
	bN = as
be:
	at = bN
	goto at
bd:
	m.StepsLeft = b - 1
	dM = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = e
		u = f
		v = c
		w = n
		x = as
		y = K
		z = d
		A = 6
		goto b
	}
	bN = dM
	goto be
au:
	bO = 0
	if at < bO {
		L = bO
		goto p
	}
	bP = at & 16777215
	dP = *(*int32)(unsafe.Add(a, _consts[77]))
	if dP <= bP {
		L = 0
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[78])))
	L = dQ
p:
	dR = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dR != 1 {
		i = c
		j = L
		k = K
		g = d
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(L+71))))
	if dS&1 != 0 {
		i = c
		j = L
		k = K
		g = d
		goto a
	}
	bQ = e + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dT&32 != 0 {
		goto bf
	}
	X = bQ
bg:
	bR = f + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dV&32 != 0 {
		goto bh
	}
	D = bR
bi:
	bS = c + 16
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dX&32 != 0 {
		goto bj
	}
	bT = bS
bk:
	dZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if dZ != 1 {
		i = c
		j = X
		k = D
		g = d
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if d0 != 1 {
		i = c
		j = X
		k = D
		g = d
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bU == 0 {
		E = d
		goto c
	}
	if 1 < bU {
		E = d
		goto c
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if N < 0 {
		i = N
		j = X
		k = D
		g = d
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	d1 = base.B2i32(O < 0)
	if O < 0 {
		i = N
		j = O
		k = D
		g = d1
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if base.I32_extend8_s(aP) < 0 {
		i = N
		j = O
		k = D
		g = aP
		goto a
	}
	aQ = 255
	au = aP & aQ
	d2 = base.B2i32(uint32(au) < uint32(N&aQ))
	if d2 == 0 {
		goto bl
	}
bm:
	aR = 0
	if au == O&255 {
		goto bn
	}
	bV = aR
bo:
	if uint32(au) < uint32(N&aQ) {
		goto bp
	}
	bW = bV
bq:
	if n&-3 != 0 {
		goto br
	}
	bX = bW
bs:
	E = bX
	goto c
bf:
	dU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	X = dU
	goto bg
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(bR)))
	D = dW
	goto bi
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = dY
	goto bk
bl:
	if uint32(au) < uint32(O&255) {
		E = 6
		goto c
	}
	goto bm
bn:
	bV = 6
	goto bo
bp:
	bW = aR
	goto bq
br:
	bX = aR
	goto bs
av:
	aS = base.B2i32(n&-3 != 0)
	aT = r + 8
	goto aw
ax:
	m.StepsLeft = b - 1
	d5 = Fn9707(m, e, f, aS, 4493, aT)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = e
		u = f
		v = aS
		w = aT
		x = j
		y = k
		z = g
		A = 7
		goto b
	}
	goto ay
az:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d8 == 2 {
		goto bt
	}
	bY = 0
bu:
	bZ = bY
	goto aA
bt:
	bY = 6
	goto bu
aB:
	m.G0 = r + 16
	m.StepsLeft = b
	return E
}
func Fn9769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c6, c7, c8, c9, da, E, db, dc, dd, de, df, dg, dh, z, F int32
	var A, bz, aQ, bA, e, di, dj, dk, dl, dm, dn, do, f, dp, dq, bB int32
	var ah, B, dr, bC, d, ai, ds, bD, bE, X, aj, aR, dt, du, bF, dv int32
	var dw, bG, Y, dx, dy, g, ak, dz, aS, Z, al, dA, bH, bI, bJ, am int32
	var an, ao, dB, bK, ap, dC, dD, dE, dF, dG, aq, dH, dI, dJ, dK, aT int32
	var bL, bM, bN, dL, dM, dN, dO, dP, dQ, dR, bO, dS, dT, aU, aa, dU int32
	var G, dV, dW, dX, dY, dZ, d0, bP, d1, d2, aV, d3, bQ, d4, aW, d5 int32
	var ar, aX, aY, aZ, d6, bR, bS, d7, d8, d9, ea, eb, ec, ed, ee, as int32
	var ef, eg, eh, bT, ei, ej, T, at, a0, ek, el, bU, bV, bW, a1, bX int32
	var em, en, bY, a2, c, ab, h, eo, ep, eq, au, er, bZ, es, et, b0 int32
	var eu, av, C, ev, b1, ew, ex, ey, ez, eA, b2, eB, eC, aw, b3, eD int32
	var a3, eE, eF, eG, eH, eI, eJ, eK, eL, b4, eM, eN, a4, eO, b5, eP int32
	var eQ, a5, eR, eS, eT, eU, eV, eW, b6, eX, eY, eZ, b7, e0, ac, e1 int32
	var ax, H, e2, e3, e4, ay, e5, b8, e6, b9, ca, cb, s, i, j, e7 int32
	var az, e8, cc, cd, ce, I, e9, fa, fb, fc, fd, fe, aA, ff, fg, fh int32
	var fi, aB, a6, a7, a8, fj, fk, fl, fm, fn, fo, fp, fq, cf, cg, ch int32
	var fr, fs, ci, ft, fu, fv, fw, fx, fy, fz, aC, fA, fB, fC, cj, fD int32
	var a9, fE, ck, cl, fF, U, fG, J, fH, fI, fJ, fK, cm, fL, fM, ba int32
	var fN, cn, fO, bb, fP, fQ, co, V, fR, fS, cp, fT, fU, cq, cr, bc int32
	var fV, fW, ad, fX, fY, cs, bd, ct, cu, cv, cw, aD, aE, fZ, be, f0 int32
	var f1, f2, f3, f4, bf, f5, f6, f7, ae, cx, cy, f8, f9, ga, gb, gc int32
	var gd, ge, cz, gf, cA, gg, aF, aG, gh, cB, bg, gi, gj, K, gk, bh int32
	var cC, gl, cD, cE, gm, gn, gp, gq, gr, gs, bi, gt, gu, gv, cF, gw int32
	var bj, gx, L, aH, N, gy, cG, D, O, gz, gA, gB, gC, gD, bk, gE int32
	var P, gF, gG, gH, Q, gI, cH, cI, cJ, cK, cL, bl, gJ, bm, gK, gL int32
	var gM, gN, gO, bn, gP, gQ, gR, af, cM, cN, gS, gT, gU, gV, gW, gX int32
	var gY, cO, gZ, cP, g0, aI, aJ, g1, cQ, bo, g2, g3, R, g4, bp, cR int32
	var g5, cS, cT, g6, g7, g8, g9, ha, hb, bq, hc, hd, he, cU, hf, cV int32
	var u, v, t, w, x, y, hg, ag, aK, aL, aM, aN, aO, hh, cW, hi int32
	var hj, hk, hl, hm, br, hn, ho, hp, aP, bs, bt, hq, hr, hs, ht, hu int32
	var hv, hw, bu, hx, cX, hy, hz, bv, hA, cY, hB, hC, cZ, c0, hD, hE int32
	var hF, hG, hH, hI, bw, hJ, hK, hL, hM, hN, bx, c1, c2, c3, c4, c5 int32
	var hO, hP, by, hQ, hR, hS, k, l, n, o, p, q, r, hT, hU, hV int32
	var hW, hX, hY, S, hZ, h0, h1 int32
	W = 0
	c6 = m.G1
	if c6 == 2 {
		goto s
	}
	z = l0
	F = l1
	A = l2
	bz = W
	aQ = W
	bA = W
	e = W
t:
	di = m.G1
	if di == 2 {
		goto u
	}
	f = W
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	ah = bz
	B = bA
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	d = ah
	ai = aQ
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	X = z
	aj = F
	aR = ai
B:
	dt = m.G1
	if dt|aj == 0 {
		Y = X >> 1
		goto C
	}
	du = m.G1
	bF = 0
	if base.B2i32(du == bF)|base.B2i32(f == bF) != 0 {
		goto D
	}
	bG = X
E:
	Y = bG
C:
	dx = m.G1
	if dx == 0 {
		goto F
	}
	g = aj
	ak = aR
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	am = Y
	an = A
	ao = ak
I:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
K:
	ej = m.G1
	if ej == 0 {
		u = am
		v = g
		t = an
		w = d
		x = ao
		y = e
		goto b
	}
	T = am
	at = an
	a0 = ao
g:
	ek = m.G1
	if ek == 0 {
		goto L
	}
	bV = T
	bW = g
	a1 = at
	bX = a0
M:
	em = m.G1
	if em != 0 {
		goto N
	}
	en = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	bY = en
O:
	a2 = bW
	c = a1
	ab = bX
	h = bY
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	au = a2
R:
	er = m.G1
	if er == 0 {
		goto S
	}
	av = au
	C = d
T:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	ac = e
V:
	e1 = m.G1
	if e1 == 0 {
		goto W
	}
	ax = av
	H = ab
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	ay = ax
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	b9 = ay
	ca = C
ab:
	cb = b9
	s = ca
	i = H
	j = ac
ac:
	e7 = m.G1
	if e7 != 0 {
		goto ad
	}
	az = base.B2i32(s == 0)
ae:
	e8 = m.G1
	if e8 == 0 {
		goto af
	}
	I = az
ag:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	a9 = h
ai:
	fE = m.G1
	if fE == 0 {
		goto aj
	}
	aD = a9
	aE = c
ak:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
	bj = aE
am:
	gx = m.G1
	if gx == 0 {
		u = aD
		v = I
		t = bj
		w = s
		x = i
		y = j
		goto b
	}
	L = aD
	aH = I
	N = bj
c:
	gy = m.G1
	if gy == 0 {
		goto an
	}
	D = aH
	O = s
ao:
	gz = m.G1
	if gz == 0 {
		goto ap
	}
aq:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 7) != 0 {
		goto ar
	}
	bk = O
as:
	gE = m.G1
	if gE == 0 {
		goto at
	}
au:
	P = bk
av:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	Q = N
ax:
	gI = m.G1
	if gI == 0 {
		goto ay
	}
	bl = L
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
	cV = Q
aB:
	u = bl
	v = D
	t = cV
	w = P
	x = i
	y = j
b:
	hg = m.G1
	if hg == 0 {
		goto aC
	}
	ag = u
	aK = v
	aL = t
	aM = w
	aN = x
	aO = y
h:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
aE:
	hN = m.G1
	if hN == 0 {
		goto aF
	}
	bx = ag
	c1 = aK
	c2 = aL
	c3 = aM
	c4 = aN
	c5 = aO
aG:
	hO = m.G1
	if hO == 0 {
		goto aH
	}
	by = bx
aI:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
aK:
	hS = m.G1
	if hS == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	z = db
	F = dh
	A = dc
	bz = dd
	aQ = de
	bA = df
	e = dg
	goto t
a:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = r
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = q
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 28
	m.StepsLeft = b
	return 0
u:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	f = do
	goto v
w:
	dq = m.G0
	bB = dq - 16
	m.G0 = bB
	ah = base.B2i32(z <= 0)
	B = bB
	goto x
y:
	if ah != 0 {
		ag = z
		aK = F
		aL = A
		aM = ah
		aN = aQ
		aO = e
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bC
	d = bC
	ai = base.B2i32(z == 1)
	goto z
A:
	if ai != 0 {
		bV = z
		bW = F
		a1 = A
		bX = ai
		goto M
	}
	bD = base.B2i32(z != 2)
	if z != 2 {
		ag = z
		aK = F
		aL = A
		aM = d
		aN = bD
		aO = e
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F+4)))
	X = bE
	aj = base.B2i32(bE&1 == 0)
	aR = bD
	goto B
D:
	m.StepsLeft = b - 1
	dv = Fn7484(m, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = X
		l = aj
		n = A
		o = d
		p = aR
		q = e
		r = 0
		goto a
	}
	bG = dv
	goto E
F:
	dy = *(*int32)(unsafe.Add(a, uint32(A+12)))
	g = dy
	ak = base.B2i32(0 <= Y)
	goto G
H:
	if ak != 0 {
		T = Y
		at = A
		a0 = ak
		goto g
	}
	aS = Y + g
	Z = base.B2i32(0 <= aS)
	if 0 <= aS {
		T = aS
		at = A
		a0 = Z
		goto g
	}
	al = 2
	dA = base.B2i32(d == 0)
	if d == 0 {
		u = dA
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	bH = d & 3
	if bH != 0 {
		u = bH
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = base.B2i32(bI&31 != 6)
	if bI&31 != 6 {
		u = bJ
		v = g
		t = al
		w = d
		x = Z
		y = e
		goto b
	}
	am = bJ
	an = al
	ao = Z
	goto I
J:
	bK = 2
	ap = 0
	dC = m.G1
	if dC == bK {
		goto aM
	}
	aT = bK
	bL = ap
	bM = ap
	bN = ap
aN:
	dL = m.G1
	if dL == 2 {
		goto aO
	}
	bO = ap
aP:
	dS = m.G1
	if dS == 0 {
		goto aQ
	}
	aX = bL
	aY = bM
	aZ = bN
aR:
	d6 = m.G1
	bR = 0
	if base.B2i32(d6 == bR)|base.B2i32(bO == bR) != 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
i:
	bT = 1
	ei = m.G1
	if ei == bT {
		k = am
		l = g
		n = an
		o = d
		p = ao
		q = e
		r = bT
		goto a
	}
	goto K
aM:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aT = dH
	bL = dI
	bM = dK
	bN = dJ
	goto aN
aV:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aT
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	goto i
aO:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bO = dR
	goto aP
aQ:
	dT = m.G0
	aU = dT - 16
	m.G0 = aU
	aa = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aa
	dU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	G = dU
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if dV != 0 {
		goto aX
	}
aY:
	dX = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY&2147418113 == 1717960705 {
		goto aZ
	}
	bP = G + 28
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if uint32(bP) < uint32(d1+d2<<2) {
		G = bP
		goto aW
	}
	ar = 0
d:
	aX = ar
	aY = aa
	aZ = aU
	goto aR
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(G+16)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if d3&2 != 0 {
		ar = aV
		goto d
	}
	bQ = aV
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ-4)))
	aW = d4 & -4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d5&2 == 0 {
		bQ = aW
		goto a1
	}
	ar = aW
	goto d
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dW != 0 {
		goto a0
	}
	goto aY
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	ar = d0
	goto d
aS:
	bS = 1
	m.StepsLeft = b - 1
	Fn10956(m, aY, aX, bS, aT)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bS {
		goto aV
	}
	goto aT
aU:
	m.G0 = aZ + 16
	goto i
L:
	el = base.B2i32(T < g)
	if T < g {
		goto a2
	}
	bU = g
a3:
	a2 = g
	c = at
	ab = el
	h = bU
	goto P
a2:
	bU = T
	goto a3
N:
	bY = bV
	goto O
Q:
	m.StepsLeft = b - 1
	ep = Fn9645(m, c)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = h
		l = a2
		n = c
		o = d
		p = ab
		q = e
		r = 2
		goto a
	}
	au = ep
	goto R
S:
	if au != 0 {
		cb = au
		s = d
		i = ab
		j = e
		goto ac
	}
	bZ = c + 16
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if es&32 != 0 {
		goto a4
	}
	b0 = bZ
a5:
	eu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = eu
	C = b0
	goto T
a4:
	et = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = et
	goto a5
U:
	b1 = 0
	ew = m.G1
	if ew == 2 {
		goto a6
	}
	aw = c
	b3 = b1
a7:
	eD = m.G1
	if eD != 0 {
		goto a8
	}
	a3 = 0
a9:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	b4 = b1
bb:
	if base.B2i32(eE == 0)|base.B2i32(b4 == 0) != 0 {
		goto bc
	}
	a4 = aw
bd:
	eO = m.G1
	if eO == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		k = h
		l = av
		n = c
		o = C
		p = ab
		q = e
		r = 3
		goto a
	}
	ac = b7
	goto V
bf:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a3
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	b7 = 0
	goto j
a6:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b2)))
	eC = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aw = eB
	b3 = eC
	goto a7
a8:
	a3 = b3
	goto a9
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	b4 = eL
	goto bb
bc:
	m.StepsLeft = b - 1
	eM = Fn4623(m, aw)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bf
	}
	a4 = eM
	goto bd
be:
	if a4 < 0 {
		a5 = a3
		goto k
	}
	b5 = a4 & 16777215
	eP = *(*int32)(unsafe.Add(a, _consts[77]))
	if eP <= b5 {
		a5 = 0
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b5<<4)+uint32(_consts[78])))
	a5 = eQ
k:
	b7 = a5
	goto j
W:
	ax = av + C
	H = h + C
	goto X
Y:
	m.StepsLeft = b - 1
	e3 = Fn8997(m, ac, C, H, ax)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = h
		l = ax
		n = c
		o = C
		p = H
		q = ac
		r = 4
		goto a
	}
	ay = e3
	goto Z
aa:
	b8 = base.B2i32(ay != H)
	if ay != H {
		bx = h
		c1 = b8
		c2 = c
		c3 = C
		c4 = H
		c5 = ac
		goto aG
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b9 = b8
	ca = e6
	goto ab
ad:
	az = cb
	goto ae
af:
	if az != 0 {
		L = h
		aH = az
		N = c
		goto c
	}
	cc = s & 3
	if cc != 0 {
		L = h
		aH = cc
		N = c
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	ce = base.B2i32(cd&31 != 6)
	if cd&31 != 6 {
		L = h
		aH = ce
		N = c
		goto c
	}
	I = ce
	goto ag
ah:
	fa = m.G1
	if fa == 2 {
		goto bg
	}
	aB = s
	a6 = c
	a7 = h
	a8 = 1
bh:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bi
	}
	cf = 0
bj:
	if base.B2i32(fj == 0)|base.B2i32(cf == 0) != 0 {
		goto bk
	}
	ci = aB
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fD = m.G1
	if fD == 1 {
		k = h
		l = I
		n = c
		o = s
		p = i
		q = j
		r = 5
		goto a
	}
	a9 = cj
	goto ai
bg:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	fg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = ff
	a6 = fg
	a7 = fh
	a8 = fi
	goto bh
bn:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = ch
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a8
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	cj = 0
	goto l
bi:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cf = fq
	goto bj
bk:
	cg = 1
	ch = 0
	m.StepsLeft = b - 1
	fr = Fn8822(m, aB, a6, a7, a8, cg, ch)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == cg {
		goto bn
	}
	ci = fr
	goto bl
bm:
	cj = ci
	goto l
aj:
	ck = 0
	cl = base.B2i32(ck <= a9)
	if cl == ck {
		goto bo
	}
	fF = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(fF-16)+12)) = U
	fG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	J = fG
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if fH != 0 {
		goto bq
	}
br:
	fJ = *(*int32)(unsafe.Add(a, uint32(J+16)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK&2147418113 == 1717960705 {
		goto bs
	}
	cm = J + 28
	fL = *(*int32)(unsafe.Add(a, uint32(U)))
	fM = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(cm) < uint32(fL+fM<<2) {
		J = cm
		goto bp
	}
e:
	cq = U + 68
bt:
	cr = 2
	bc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if bc == 0 {
		ad = cr
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fV&126976 != 8192 {
		ad = cr
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	ad = fW
m:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if fX&32 != 0 {
		goto bu
	}
	cs = ad + 36
bv:
	bd = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = 0
	cu = base.B2i32(bd+1073741824 < ct)
	if cu == ct {
		goto bw
	}
	aD = cu
	aE = bd
	goto ak
bo:
	u = cl
	v = I
	t = 2
	w = s
	x = i
	y = j
	goto b
n:
	cq = V - 8
	goto bt
f:
	fR = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if fR == V {
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(V)))
	cp = 5
	if fS&cp != cp {
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(V+4)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+1)))
	if fU&1 == 0 {
		goto n
	}
	goto e
bs:
	fQ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	co = *(*int32)(unsafe.Add(a, uint32(fQ+4)))
	if co == 0 {
		goto e
	}
	V = co
	goto f
bx:
	ba = *(*int32)(unsafe.Add(a, uint32(J+16)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if fN&2 != 0 {
		V = ba
		goto f
	}
	cn = ba
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cn-4)))
	bb = fO & -4
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fP&2 == 0 {
		cn = bb
		goto by
	}
	V = bb
	goto f
bq:
	fI = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if fI != 0 {
		goto bx
	}
	goto br
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	cs = fY
	goto bv
bw:
	cv = 1
	cw = bd << (uint(cv) % 32)
	u = cw
	v = I
	t = cw | cv
	w = s
	x = i
	y = j
	goto b
al:
	be = 0
	f0 = m.G1
	if f0 == 2 {
		goto bz
	}
	ae = aE
	cx = be
	cy = be
bA:
	f8 = m.G1
	if f8 == 2 {
		goto bB
	}
	cz = be
bC:
	gf = m.G1
	if gf == 0 {
		goto bD
	}
	aF = cx
	aG = cy
bE:
	gh = m.G1
	cB = 0
	if base.B2i32(gh == cB)|base.B2i32(cz == cB) != 0 {
		goto bF
	}
	K = aF
bG:
	gk = m.G1
	if gk == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gw = m.G1
	if gw == 1 {
		k = aD
		l = I
		n = aE
		o = s
		p = i
		q = j
		r = 6
		goto a
	}
	bj = cF
	goto am
bz:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 12
	f4 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ae = f5
	cx = f6
	cy = f7
	goto bA
bI:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aG
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	cF = 0
	goto o
bB:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cz = ge
	goto bC
bD:
	cA = ae >> 31
	gg = *(*int32)(unsafe.Add(a, _consts[72]))
	aF = gg
	aG = cA ^ ae - cA
	goto bE
bF:
	bg = 1
	m.StepsLeft = b - 1
	gi = Fn4236(m, aF, bg, bg)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == bg {
		goto bI
	}
	K = gi
	goto bG
bH:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if bh&16384 != 0 {
		goto bJ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = aG
	cD = bh
	cE = 1
bK:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cE
	if ae < 0 {
		goto bL
	}
bM:
	cF = K
	goto o
bJ:
	cC = bh&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	cD = cC
	cE = aG
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(K))) = cD & -8193
	goto bM
an:
	cG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = base.B2i32(cG == 0)
	O = cG
	goto ao
ap:
	if D != 0 {
		goto p
	}
	if O&3 != 0 {
		goto p
	}
	gA = *(*int32)(unsafe.Add(a, uint32(O)))
	if gA&31 == 5 {
		P = O
		goto av
	}
p:
	goto aq
ar:
	m.StepsLeft = b - 1
	gC = Fn7699(m, O, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = L
		l = D
		n = N
		o = O
		p = i
		q = j
		r = 7
		goto a
	}
	bk = gC
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bk
	goto au
aw:
	m.StepsLeft = b - 1
	gG = Fn9890(m, N, P, L)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		k = L
		l = D
		n = N
		o = P
		p = i
		q = j
		r = 8
		goto a
	}
	Q = gG
	goto ax
ay:
	cH = 0
	cI = base.B2i32(cH <= Q)
	if cI == cH {
		goto bN
	}
	cJ = base.B2i32(1073741823 < uint32(Q))
	if cJ == 0 {
		goto bO
	}
	bl = cJ
	goto az
bN:
	u = cI
	v = D
	t = 2
	w = P
	x = i
	y = j
	goto b
bO:
	cK = 1
	cL = Q << (uint(cK) % 32)
	u = cL
	v = D
	t = cL | cK
	w = P
	x = i
	y = j
	goto b
aA:
	bm = 0
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	af = Q
	cM = bm
	cN = bm
bQ:
	gS = m.G1
	if gS == 2 {
		goto bR
	}
	cO = bm
bS:
	gZ = m.G1
	if gZ == 0 {
		goto bT
	}
	aI = cM
	aJ = cN
bU:
	g1 = m.G1
	cQ = 0
	if base.B2i32(g1 == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bV
	}
	R = aI
bW:
	g4 = m.G1
	if g4 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hf = m.G1
	if hf == 1 {
		k = bl
		l = D
		n = Q
		o = P
		p = i
		q = j
		r = 9
		goto a
	}
	cV = cU
	goto aB
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(bn)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	af = gP
	cM = gQ
	cN = gR
	goto bQ
bY:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = aJ
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	cU = 0
	goto q
bR:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cO = gY
	goto bS
bT:
	cP = af >> 31
	g0 = *(*int32)(unsafe.Add(a, _consts[72]))
	aI = g0
	aJ = cP ^ af - cP
	goto bU
bV:
	bo = 1
	m.StepsLeft = b - 1
	g2 = Fn4236(m, aI, bo, bo)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == bo {
		goto bY
	}
	R = g2
	goto bW
bX:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if bp&16384 != 0 {
		goto bZ
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = aJ
	cS = bp
	cT = 1
b0:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cT
	if af < 0 {
		goto b1
	}
b2:
	cU = R
	goto q
bZ:
	cR = bp&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	cS = cR
	cT = aJ
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(R))) = cS & -8193
	goto b2
aC:
	m.G0 = B + 16
	m.StepsLeft = b
	return t
aD:
	cW = 2
	hi = m.G1
	if hi == cW {
		goto b3
	}
	aP = ag
	bs = 1
	bt = cW
b4:
	hq = m.G1
	if hq == 2 {
		goto b5
	}
	bu = 0
b6:
	hx = m.G1
	cX = 0
	if base.B2i32(hx == cX)|base.B2i32(bu == cX) != 0 {
		goto b7
	}
	bv = aP
b8:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(bu == 1) != 0 {
		goto b9
	}
ca:
	hC = m.G1
	if hC == 0 {
		goto cb
	}
cc:
	hM = m.G1
	if hM == 1 {
		k = ag
		l = aK
		n = aL
		o = aM
		p = aN
		q = aO
		r = 10
		goto a
	}
	goto aE
b3:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 12
	hm = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(br)))
	ho = *(*int32)(unsafe.Add(a, uint32(br)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(br)+8))
	aP = hn
	bs = ho
	bt = hp
	goto b4
r:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = c0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bt
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 12
	goto cc
b5:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bu = hw
	goto b6
b7:
	m.StepsLeft = b - 1
	hy = Fn10881(m, aP, bs, bt)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		cZ = aP
		c0 = 0
		goto r
	}
	bv = hy
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5273(m, bv)
	a = m.M
	b = m.StepsLeft
	cY = 1
	hB = m.G1
	if hB == cY {
		cZ = bv
		c0 = cY
		goto r
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	hP = *(*int32)(unsafe.Add(a, _consts[79]))
	by = hP
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5099(m, by, 25168221, B)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		k = by
		l = c1
		n = c2
		o = c3
		p = c4
		q = c5
		r = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, J, x, T, E, U, K, aH, aI, aJ, V, aK, ar int32
	var aL, bY, bZ, b0, b1, b2, b3, b4, i, b5, b6, F, aM, b7, b8, W int32
	var aN, aO, aP, X, y, f, z, as, G, b9, Y, Z, ca, aQ, cb, cc int32
	var aa, cd, ce, cf, L, aR, aS, aT, aU, aV, ab, N, c, g, cg, aW int32
	var ac, ch, ci, at, ad, au, ae, cj, ck, aX, cl, av, cm, aw, cn, aY int32
	var aZ, a0, j, A, l, B, a1, co, af, cp, a2, n, a3, cq, cr, a4 int32
	var cs, ct, cu, cv, cw, a5, cx, cy, ag, a6, cz, cA, cB, cC, cD, cE int32
	var cF, a7, cG, cH, ah, cI, a8, ax, cJ, cK, H, cL, a9, cM, ba, cN int32
	var cO, cP, cQ, cR, cS, bb, cT, cU, cV, bc, cW, bd, h, cX, be, bf int32
	var ay, az, cY, bg, O, ai, cZ, bh, c0, bi, c1, c2, c3, c4, c5, c6 int32
	var c7, bj, c8, c9, da, db, dc, dd, de, bk, df, dg, aj, dh, bl, di int32
	var dj, aA, dk, dl, dm, dn, do, dp, bm, dq, dr, ds, dt, du, bn, dv int32
	var bo, ak, dw, aB, aC, dx, bp, dy, dz, dA, dB, dC, dD, dE, bq, dF int32
	var dG, dH, dI, dJ, dK, dL, br, dM, dN, al, dO, bs, dP, dQ, aD, dR int32
	var dS, dT, dU, dV, dW, bt, dX, dY, dZ, d0, d1, bu, d2, aE, d3, d4 int32
	var bv, am, an, d5, C, o, d6, d7, P, bw, d8, d9, ea, ao, eb, aF int32
	var ec, bx, ed, ee, by, D, Q, I, R, ef, ap, eg, eh, ei, aq, ej int32
	var ek, el, bz, bA, em, S, bB, aG, en, eo, bC, bD, ep, eq, bE, bF int32
	var p, q, r, s, t, u, v, w, er, es, et, eu, ev, ew, e, ex int32
	var ey, ez int32
	k = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	J = l0
	x = l1
	T = l2
	E = l3
	U = l4
	K = l5
	aH = k
	aI = k
	aJ = k
	V = k
	aK = k
	ar = k
	aL = k
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	i = k
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	X = J
	y = aH
	f = aI
	z = aJ
	as = aK
	G = aL
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	Y = X
	Z = as
q:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(i == aQ) != 0 {
		goto r
	}
	aa = Y
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	aS = aa
	aT = y
	aU = Z
	aV = G
u:
	ab = aS
	N = aT
	c = aU
	g = aV
c:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	ad = ab
	au = N
	ae = ar
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	av = au
y:
	cm = m.G1
	if cm != 0 {
		goto z
	}
	aw = base.B2i32(av == -1)
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aZ = aw
	a0 = z
	j = ae
C:
	A = aZ
	l = av
	B = a0
	a1 = V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto E
	}
	af = base.B2i32(255 < uint32(l))
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	n = af
H:
	a3 = 1
	cq = m.G1
	if cq|n == 0 {
		h = l<<(uint(a3)%32) | a3
		goto I
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	bd = l
K:
	h = bd
I:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	az = A
M:
	cY = m.G1
	if cY == 0 {
		goto N
	}
	O = az
	ai = B
O:
	cZ = m.G1
	if O != 0 {
		goto P
	}
	bh = 1
Q:
	if bh != 0 {
		goto R
	}
	ak = O
S:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	aB = ak
	aC = ai
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	aE = aB
W:
	d3 = m.G1
	if d3 == 0 {
		goto X
	}
	bv = aC
Y:
	am = aE
	an = bv
Z:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	C = am
	o = an
e:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto ab
	}
	P = base.B2i32(o == 0)
ac:
	if P != 0 {
		goto ad
	}
	bw = 1
ae:
	if bw != 0 {
		goto af
	}
	aF = P
ag:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
	by = h
ai:
	D = C
	Q = by
	I = o
	R = aF
b:
	ef = m.G1
	if ef != 0 {
		goto aj
	}
	ap = f + 12
ak:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 7) != 0 {
		goto al
	}
	aq = ap
am:
	ej = m.G1
	if ej == 0 {
		goto an
	}
ao:
	el = m.G1
	if el != 0 {
		goto ap
	}
	bz = base.B2i32(D != 0)
aq:
	bA = bz
ar:
	em = m.G1
	if em == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 52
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
	bT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = bL
	x = bX
	T = bM
	E = bN
	U = bO
	K = bP
	aH = bQ
	aI = bR
	aJ = bS
	V = bU
	aK = bT
	ar = bV
	aL = bW
	goto k
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = w
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = v
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 52
	m.StepsLeft = b
	return
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	i = b4
	goto m
n:
	b6 = m.G0
	F = b6 - 288
	m.G0 = F
	aM = J + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if b7&32 != 0 {
		goto au
	}
	W = aM
av:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aN
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = W
	aP = aO + W
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = aP
	X = base.B2i32(aO < 2)
	y = W
	f = F
	z = aP
	as = aN
	G = 1
	goto o
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	W = b8
	goto av
p:
	if X != 0 {
		ab = X
		N = y
		c = as
		g = G
		goto c
	}
	Y = f + 8
	Z = 0
	goto q
r:
	m.StepsLeft = b - 1
	cb = Fn4669(m, y, z, Y, K)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = Y
		q = y
		r = z
		s = V
		t = Z
		u = ar
		v = G
		w = 0
		goto a
	}
	aa = cb
	goto s
t:
	ce = base.B2i32(aa != 94)
	if aa != 94 {
		ab = ce
		N = y
		c = Z
		g = G
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = y + cf
	aR = base.B2i32(uint32(z) <= uint32(L))
	if uint32(z) <= uint32(L) {
		ab = aR
		N = L
		c = 0
		g = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	aS = aR
	aT = L
	aU = 1
	aV = 0
	goto u
v:
	if T != 0 {
		goto aw
	}
	ac = x + 256
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c|base.B2i32(ch == 0) != 0 {
		at = ac
		goto f
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ci)
	at = ac
f:
	base.MemoryFill(m, f+32, c, int32(256))
	ad = f + 12
	au = at
	ae = 0
	goto w
aw:
	aW = 256
	base.MemoryFill(m, x, int32(1), aW)
	*(*uint8)(unsafe.Add(a, uint32(x+aW))) = uint8(c)
	at = N
	goto f
x:
	m.StepsLeft = b - 1
	ck = Fn9936(m, ad, K)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cl = m.G1
	if cl == aX {
		p = ad
		q = au
		r = z
		s = V
		t = c
		u = ae
		v = g
		w = aX
		goto a
	}
	av = ck
	goto y
z:
	aw = ad
	goto A
B:
	if aw != 0 {
		bA = ae
		goto ar
	}
	aY = 0
	aZ = aY
	a0 = aY
	j = x + 256
	goto C
E:
	af = a1
	goto F
G:
	if af != 0 {
		n = base.B2i32(1073741823 < uint32(l))
		goto H
	}
	a2 = f + 32 + l
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(g)
	D = A
	Q = a2
	I = B
	R = af
	goto b
J:
	a4 = 0
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	ag = l
	a6 = a4
ay:
	cz = m.G1
	if cz == 2 {
		goto az
	}
	a7 = a4
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
	ah = a6
aC:
	cI = m.G1
	a8 = 0
	if base.B2i32(cI == a8)|base.B2i32(a7 == a8) != 0 {
		goto aD
	}
	H = ah
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cW = m.G1
	if cW == 1 {
		p = A
		q = l
		r = B
		s = n
		t = c
		u = j
		v = g
		w = 2
		goto a
	}
	bd = bc
	goto K
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	cy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ag = cx
	a6 = cy
	goto ay
aG:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ag
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ah
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	bc = 0
	goto g
az:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a7 = cF
	goto aA
aB:
	cH = *(*int32)(unsafe.Add(a, _consts[72]))
	ah = cH
	goto aC
aD:
	ax = 1
	m.StepsLeft = b - 1
	cJ = Fn4236(m, ah, ax, ax)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == ax {
		goto aG
	}
	H = cJ
	goto aE
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9&16384 != 0 {
		goto aH
	}
	cM = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ag
	ba = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = ba
	bc = H
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(H))) = a9&-16744449 | 32768
	ba = ag
	goto aI
L:
	if A != 0 {
		C = A
		o = B
		goto e
	}
	if T != 0 {
		ay = A
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be != 0 {
		ay = be
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf != 0 {
		ay = bf
		goto d
	}
	D = 0
	Q = h
	I = B
	R = n
	goto b
d:
	az = ay
	goto M
N:
	if g != 0 {
		aB = az
		aC = B
		goto U
	}
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	O = bg
	ai = bg
	goto O
P:
	bh = cZ
	goto Q
R:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 3) != 0 {
		goto aJ
	}
	bo = O
aK:
	ak = bo
	goto S
aJ:
	bi = 0
	c1 = m.G1
	if c1 == 2 {
		goto aL
	}
	bj = bi
aM:
	c8 = m.G1
	if c8 == 2 {
		goto aN
	}
	bk = bi
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	aj = bj
aQ:
	dh = m.G1
	bl = 0
	if base.B2i32(dh == bl)|base.B2i32(bk == bl) != 0 {
		goto aR
	}
	aA = aj
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		p = O
		q = h
		r = ai
		s = n
		t = c
		u = j
		v = g
		w = 3
		goto a
	}
	bo = bn
	goto aK
aL:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bj = c7
	goto aM
aU:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bm
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aj
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bm
	bn = 0
	goto h
aN:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bk = de
	goto aO
aP:
	dg = *(*int32)(unsafe.Add(a, _consts[68]))
	aj = dg
	goto aQ
aR:
	m.StepsLeft = b - 1
	di = Fn5665(m, aj, 8, 40)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aU
	}
	aA = di
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(aA+12))) = 2
	bn = aA
	goto h
T:
	*(*int32)(unsafe.Add(a, uint32(U))) = ak
	am = ak
	an = ai
	goto Z
V:
	bp = 0
	dy = m.G1
	if dy == 2 {
		goto aV
	}
	bq = bp
aW:
	dF = m.G1
	if dF == 2 {
		goto aX
	}
	br = bp
aY:
	dM = m.G1
	if dM == 0 {
		goto aZ
	}
	al = bq
a0:
	dO = m.G1
	bs = 0
	if base.B2i32(dO == bs)|base.B2i32(br == bs) != 0 {
		goto a1
	}
	aD = al
a2:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		p = aB
		q = h
		r = aC
		s = n
		t = c
		u = j
		v = g
		w = 4
		goto a
	}
	aE = bu
	goto W
aV:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bq = dE
	goto aW
a4:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bt
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = al
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bt
	bu = 0
	goto i
aX:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	br = dL
	goto aY
aZ:
	dN = *(*int32)(unsafe.Add(a, _consts[68]))
	al = dN
	goto a0
a1:
	m.StepsLeft = b - 1
	dP = Fn5665(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a4
	}
	aD = dP
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(aD+12))) = 2
	bu = aD
	goto i
X:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	bv = d4
	goto Y
aa:
	if am != 0 {
		C = am
		o = an
		goto e
	}
	D = 0
	Q = h
	I = an
	R = n
	goto b
ab:
	P = n
	goto ac
ad:
	bw = d6
	goto ae
af:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 5) != 0 {
		goto a5
	}
	ao = P
a6:
	eb = m.G1
	if base.B2i32(eb == 0)&base.B2i32(c == base.B2i32(ao != 2)) != 0 {
		D = C
		Q = h
		I = o
		R = ao
		goto b
	}
	aF = ao
	goto ag
a5:
	m.StepsLeft = b - 1
	d9 = Fn6051(m, o, h)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		p = C
		q = h
		r = o
		s = P
		t = c
		u = j
		v = g
		w = 5
		goto a
	}
	ao = d9
	goto a6
ah:
	bx = 6
	m.StepsLeft = b - 1
	ed = Fn6067(m, C, h, bx)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = C
		q = h
		r = o
		s = aF
		t = c
		u = j
		v = g
		w = bx
		goto a
	}
	by = ed
	goto ai
aj:
	ap = Q
	goto ak
al:
	m.StepsLeft = b - 1
	eh = Fn9936(m, ap, K)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		p = D
		q = ap
		r = I
		s = R
		t = c
		u = j
		v = g
		w = 7
		goto a
	}
	aq = eh
	goto am
an:
	ek = base.B2i32(aq != -1)
	if aq != -1 {
		A = D
		l = aq
		B = I
		a1 = ek
		goto D
	}
	goto ao
ap:
	bz = j
	goto aq
as:
	S = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 0
	aG = x + S
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if en != 0 {
		goto a8
	}
	bC = bB
a9:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bC)
	bD = aG + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ep != 0 {
		goto ba
	}
	bE = bB
bb:
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	bF = S + 2
	if bF != 256 {
		S = bF
		goto a7
	}
	if c|bA == 0 {
		goto bc
	}
bd:
	m.G0 = f + 288
	goto at
a8:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(S+(f+32)))))
	bC = base.B2i32(eo != 0)
	goto a9
ba:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(S+f+33))))
	bE = base.B2i32(eq != 0)
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto bd
}
func Fn10225(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c3, c4, c5, c6, c7, c, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, o, A, br, bs, as, at, bt, au, bu, J, di, dj, dk, dl, dm int32
	var dn, do, k, dp, bv, bw, bx, dq, av, K, B, aw, dr, by, ax, ds int32
	var dt, du, dv, dw, bz, dx, dy, bA, bB, dz, dA, dB, dC, dD, dE, dF int32
	var ay, dG, dH, az, T, g, dI, bC, dJ, dK, aA, dL, aB, dM, aC, dN int32
	var bD, dO, dP, bE, bF, dQ, dR, dS, dT, dU, dV, bG, dW, dX, dY, dZ int32
	var d0, d1, d2, bH, bI, bJ, aD, bK, bL, d3, bM, aE, h, bN, l, U int32
	var d4, aF, d5, aG, bO, d6, d7, aH, d8, bP, bQ, bR, aI, C, d9, aJ int32
	var ea, eb, aK, ec, bS, aL, ed, ee, ef, L, bT, aM, V, eg, W, eh int32
	var ei, ej, ek, el, X, em, en, eo, ep, Y, bU, bV, aN, eq, er, es int32
	var et, eu, ev, ew, aO, ex, ey, bW, ez, Z, N, eA, bX, aP, eB, eC int32
	var aa, eD, aQ, eE, eF, ab, eG, aR, eH, eI, bY, bZ, eJ, b0, b1, b2 int32
	var eK, eL, eM, eN, eO, eP, ac, eQ, eR, eS, b3, eT, b4, ad, ae, af int32
	var eU, b5, b6, b7, aS, aT, p, aU, eV, eW, b8, D, E, aV, aW, aX int32
	var aY, eX, eY, b9, eZ, e0, ca, e1, cb, cc, cd, ce, cf, cg, e2, ch int32
	var ci, cj, aZ, e, i, e3, e4, a0, e5, a1, ck, e6, e7, a2, e8, cl int32
	var cm, cn, ag, a3, e9, co, fa, fb, O, fc, fd, a4, a5, cp, cq, a6 int32
	var cr, a7, fe, a8, n, a9, ff, fg, fh, ba, F, G, fi, cs, fj, ah int32
	var fk, fl, fm, fn, fo, ai, fp, fq, fr, fs, aj, ct, cu, bb, ft, fu int32
	var fv, fw, fx, fy, fz, bc, fA, fB, cv, fC, ak, P, fD, cw, bd, fE int32
	var fF, be, fG, bf, fH, fI, bg, fJ, bh, fK, fL, fM, cx, cy, cz, fN int32
	var fO, fP, fQ, fR, fS, al, fT, fU, fV, fW, fX, fY, am, H, Q, fZ int32
	var bi, f0, f1, f2, f3, f4, cA, f5, f6, cB, cC, f7, f8, f9, ga, gb int32
	var gc, gd, bj, ge, gf, bk, an, j, gg, cD, gh, gi, bl, gj, bm, gk int32
	var bn, gl, cE, gm, gn, cF, cG, gp, gq, gr, gs, gt, gu, cH, gv, gw int32
	var gx, gy, gz, R, ao, gA, cI, cJ, ap, aq, gB, gC, q, r, s, t int32
	var u, v, w, x, gD, gE, gF, gG, gH, gI, d, gJ, gK, gL int32
	var gM, gN, y, bo, gO, cK, gP, cL, gQ, cM, cN, cO, cP, cQ, S, bp int64
	var cR, cS, ar, cT, cU, cV, I, gR, cW, gS, cX, gT, cY, cZ, c0, c1 int64
	var c2, bq, z int64
	_ = fK
	f = 0
	c3 = m.G1
	if c3 == 2 {
		goto q
	}
	o = l0
	y = l1
	A = l2
	br = f
	bs = f
	bo = 0
	as = f
	at = f
	bt = f
	au = f
	bu = f
	J = f
r:
	di = m.G1
	if di == 2 {
		goto s
	}
	k = f
t:
	dp = m.G1
	if dp == 0 {
		goto u
	}
	av = br
	K = bs
	B = bt
	aw = bu
v:
	dr = m.G1
	by = 0
	if base.B2i32(dr == by)|base.B2i32(k == by) != 0 {
		goto w
	}
	S = bo
x:
	d0 = m.G1
	if d0 == 0 {
		goto y
	}
	aE = av
	h = K
	bN = as
	l = at
	U = au
z:
	d4 = m.G1
	if d4 == 0 {
		goto A
	}
	aI = aE
	C = bN
B:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	aK = aI
D:
	ec = m.G1
	if ec == 0 {
		goto E
	}
	aM = aK
	V = h
F:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	b4 = aM
H:
	ad = b4
	ae = V
	af = C
b:
	eU = m.G1
	if eU == 0 {
		goto I
	}
	aS = ad
	aT = ae
	p = af
	aU = l
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	b8 = aS
	cS = S
	D = aU
	E = J
L:
	aV = A
	aW = b8
	aX = aT
	ar = cS
	aY = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto N
	}
	I = ar
O:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	ca = aV
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	cj = ca
	aZ = aW
	e = aX
	i = aY
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	ag = cj
	a3 = aZ
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
	O = a3
W:
	fc = m.G1
	if fc == 0 {
		goto X
	}
	cp = ag
	cq = e
Y:
	a6 = cp
	cr = O
	a7 = cq
Z:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	a8 = a6
	n = cr
	a9 = a7
e:
	ff = m.G1
	if ff == 0 {
		goto ab
	}
	F = a8
	G = a9
ac:
	fi = m.G1
	if F != 0 {
		goto ad
	}
	cs = 1
ae:
	if cs != 0 {
		goto af
	}
ag:
	fX = m.G1
	if fX == 0 {
		goto ah
	}
	am = F
	H = n
	Q = G
c:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 6) != 0 {
		goto ai
	}
	bq = I
aj:
	gz = m.G1
	if gz == 0 {
		goto ak
	}
	cI = H
	cJ = Q
al:
	ap = cI
	aq = cJ
d:
	gB = m.G1
	if gB == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 56
	c7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	de = *(*int32)(unsafe.Add(a, uint32(c)+40))
	df = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gN = *(*int64)(unsafe.Add(a, uint32(c)+4))
	o = c8
	y = gN
	A = c9
	br = da
	bs = db
	bo = gM
	as = dc
	at = dd
	bt = de
	au = df
	bu = dg
	J = dh
	goto r
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = x
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 56
	m.StepsLeft = b
	return 0
s:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k = do
	goto t
u:
	bv = m.G0
	bw = bv - 16
	m.G0 = bw
	bx = o + 160
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	av = bv
	K = bx
	B = bw
	aw = dq
	goto v
w:
	ax = 0
	ds = m.G1
	if ds == 2 {
		goto an
	}
	bA = ax
	bB = ax
ao:
	dz = m.G1
	if dz == 2 {
		goto ap
	}
	ay = ax
aq:
	dG = m.G1
	if dG == 0 {
		goto ar
	}
	T = bA
	g = bB
as:
	dI = m.G1
	bC = 0
	if base.B2i32(dI == bC)|base.B2i32(ay == bC) != 0 {
		goto at
	}
	aA = T
au:
	dL = m.G1
	if dL != 0 {
		goto av
	}
	aB = base.B2i32(aA == 0)
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	aC = aB
ay:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ay == 1) != 0 {
		goto az
	}
f:
	dP = m.G1
	if dP == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		q = A
		r = av
		s = K
		z = bo
		t = as
		u = at
		v = au
		w = J
		x = 0
		goto a
	}
	S = cQ
	goto x
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bz)))
	dy = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = dy
	bB = dx
	goto ao
h:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bF
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = g
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	cQ = 0
	goto g
ap:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ay = dF
	goto aq
ar:
	dH = m.G0
	az = dH - 32
	m.G0 = az
	T = az + 16
	g = az
	goto as
at:
	m.StepsLeft = b - 1
	dJ = Fn12506(m, 28457840, T)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bE = T
		bF = 0
		goto h
	}
	aA = dJ
	goto au
av:
	aB = aA
	goto aw
ax:
	if aB != 0 {
		goto f
	}
	aC = g + 16
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10397(m, aC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dO = m.G1
	if dO == bD {
		bE = aC
		bF = bD
		goto h
	}
	goto f
aA:
	gO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	cK = 0
	m.StepsLeft = b - 1
	Fn12792(m, g, gO, cK, 1000000000, cK)
	a = m.M
	b = m.StepsLeft
	gP = int64(*(*int32)(unsafe.Add(a, uint32(g)+24)))
	cL = *(*int64)(unsafe.Add(a, uint32(g)))
	gQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 32
	cM = gP + cL
	cN = -1
	if uint64(cM) < uint64(cL) {
		goto aB
	}
	cO = cM
aC:
	if gQ != 0 {
		goto aD
	}
	cP = cO
aE:
	cQ = cP
	goto g
aB:
	cO = cN
	goto aC
aD:
	cP = cN
	goto aE
y:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	d2 = d1&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(d2)
	bH = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+180)))
	aD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = base.B2i32(aD&8192 == bK)
	if bL == bK {
		goto aF
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bM = d3
aG:
	aE = bM
	h = bH
	bN = aD
	l = bI
	U = bL
	goto z
aF:
	bM = int32(uint32(aD)>>15) & 127
	goto aG
A:
	if aE == 0 {
		goto aH
	}
	bO = l + 160
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	d7 = d6 & 127
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(d7)
	aH = h + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	bP = d8 | 2
	*(*int32)(unsafe.Add(a, uint32(aH))) = bP
	bQ = aH
	bR = bP
aI:
	aI = bQ
	C = bR
	goto B
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	d5 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aG = aF & (d5 ^ -1)
	if aG != 0 {
		bQ = aG
		bR = aF
		goto aI
	}
	ad = aG
	ae = h
	af = aF
	goto b
C:
	aJ = 1
	m.StepsLeft = b - 1
	ea = Fn10111(m, l, aJ)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aJ {
		q = A
		r = aI
		s = h
		z = S
		t = C
		u = l
		v = U
		w = J
		x = aJ
		goto a
	}
	aK = ea
	goto D
E:
	if aK == 0 {
		goto aJ
	}
aK:
	ee = *(*int32)(unsafe.Add(a, uint32(l+248)))
	if ee == 0 {
		goto aL
	}
	L = 2
aM:
	bT = base.B2i32(L == 2)
	if L == 2 {
		ad = bT
		ae = L
		af = C
		goto b
	}
	aM = bT
	V = L
	goto F
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aL = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ed = base.B2i32((bS^-1)&aL&10 == 0)
	if (bS^-1)&aL&10 == 0 {
		ad = ed
		ae = aL
		af = C
		goto b
	}
	goto aK
aL:
	ef = *(*int32)(unsafe.Add(a, uint32(l+244)))
	L = ef
	goto aM
G:
	W = 0
	eh = m.G1
	if eh == 2 {
		goto aN
	}
	Y = V
	bU = W
	bV = W
	aN = W
aO:
	eq = m.G1
	if eq == 2 {
		goto aP
	}
	aO = W
aQ:
	ex = m.G1
	if ex == 0 {
		goto aR
	}
	Z = bU
	N = bV
aS:
	eA = m.G1
	bX = 0
	if base.B2i32(eA == bX)|base.B2i32(aO == bX) != 0 {
		goto aT
	}
	aa = Z
aU:
	eD = m.G1
	if eD != 0 {
		goto aV
	}
	aQ = base.B2i32(aa != 10)
aW:
	eE = m.G1
	if eE == 0 {
		goto aX
	}
	ab = aa
aY:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aO == 1) != 0 {
		goto aZ
	}
	bY = ab
a0:
	bZ = bY
a1:
	eJ = m.G1
	if eJ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		q = A
		r = aM
		s = V
		z = S
		t = C
		u = l
		v = U
		w = J
		x = 2
		goto a
	}
	b4 = b3
	goto H
aN:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	en = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = em
	bU = ep
	bV = en
	aN = eo
	goto aO
j:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = b2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b1
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	b3 = 0
	goto i
aP:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aO = ew
	goto aQ
aR:
	ey = m.G0
	bW = ey - 16
	m.G0 = bW
	ez = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = ez
	N = bW
	goto aS
aT:
	aP = 0
	m.StepsLeft = b - 1
	eB = Fn11095(m, Y, Z, aP, aP)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		b0 = Z
		b1 = aN
		b2 = aP
		goto j
	}
	aa = eB
	goto aU
aV:
	aQ = aN
	goto aW
aX:
	if aQ != 0 {
		bZ = aa
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	eF = *(*int32)(unsafe.Add(a, _consts[81]))
	ab = eF
	goto aY
aZ:
	aR = 1
	m.StepsLeft = b - 1
	eH = Fn10915(m, Y, ab, aR, N)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == aR {
		b0 = ab
		b1 = aQ
		b2 = aR
		goto j
	}
	bY = eH
	goto a0
a2:
	m.G0 = N + 16
	b3 = bZ
	goto i
I:
	b5 = o + 160
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b7 = 1
	aS = b7
	aT = b6
	p = b5
	aU = base.B2i32(b6&3 != b7)
	goto J
K:
	if aU != 0 {
		ap = aS
		aq = aT
		goto d
	}
	bp = y - S
	eW = base.B2i32(uint64(y) < uint64(bp))
	if uint64(y) < uint64(bp) {
		goto a3
	}
	cR = bp
a4:
	b8 = eW
	cS = cR
	D = o + 24
	E = base.B2i32(1 < uint32(A))
	goto L
a3:
	cR = 0
	goto a4
N:
	cT = 1000000000
	cU = base.I64_div_u_s(ar, cT)
	*(*int64)(unsafe.Add(a, uint32(B))) = cU
	cV = ar - cU*cT
	*(*uint32)(unsafe.Add(a, uint32(B)+8)) = uint32(cV)
	I = cV
	goto O
P:
	b9 = 0
	m.StepsLeft = b - 1
	eZ = Fn12507(m, 28457844, b9, B, b9)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		q = aV
		r = aW
		s = aX
		z = I
		t = p
		u = D
		v = aY
		w = E
		x = 3
		goto a
	}
	ca = eZ
	goto Q
R:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+180)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce&8192 != 0 {
		goto a5
	}
	cg = cd + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ci = e2
a6:
	cj = ch
	aZ = ci
	e = cb
	i = cc
	goto S
a5:
	cf = int32(uint32(ce) >> 15)
	ch = cf
	ci = cf & 127
	goto a6
T:
	if aZ == 0 {
		goto a7
	}
	ck = i + 160
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	e7 = e6 & 127
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(e7)
	a2 = e + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	cl = e8 | 2
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl
	cm = cl
	cn = a2
a8:
	ag = cm
	a3 = cn
	goto U
a7:
	e4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a0 = e4 ^ -1
	e5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a1 = a0 & e5
	if a1 != 0 {
		cm = a1
		cn = a0
		goto a8
	}
	a6 = a1
	cr = a0
	a7 = e
	goto Z
V:
	co = 1
	m.StepsLeft = b - 1
	fa = Fn10111(m, i, co)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == co {
		q = ag
		r = a3
		s = e
		z = I
		t = p
		u = D
		v = i
		w = E
		x = 4
		goto a
	}
	O = fa
	goto W
X:
	if O != 0 {
		a8 = ag
		n = O
		a9 = e
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a5 = (fd ^ -1) & a4 & 10
	if a5 != 0 {
		a8 = a5
		n = O
		a9 = a4
		goto e
	}
	cp = a5
	cq = a4
	goto Y
aa:
	am = a6
	H = 0
	Q = a7
	goto c
ab:
	fg = *(*int32)(unsafe.Add(a, uint32(i+248)))
	if fg == 0 {
		goto a9
	}
	ba = 2
ba:
	F = base.B2i32(ba == 2)
	G = ba
	goto ac
a9:
	fh = *(*int32)(unsafe.Add(a, uint32(i+244)))
	ba = fh
	goto ba
ad:
	cs = fi
	goto ae
af:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(k == 5) != 0 {
		goto bb
	}
bc:
	goto ag
bb:
	ah = 0
	fk = m.G1
	if fk == 2 {
		goto bd
	}
	aj = G
	ct = ah
	cu = ah
	bb = ah
be:
	ft = m.G1
	if ft == 2 {
		goto bf
	}
	bc = ah
bg:
	fA = m.G1
	if fA == 0 {
		goto bh
	}
	ak = ct
	P = cu
bi:
	fD = m.G1
	cw = 0
	if base.B2i32(fD == cw)|base.B2i32(bc == cw) != 0 {
		goto bj
	}
	be = ak
bk:
	fG = m.G1
	if fG != 0 {
		goto bl
	}
	bf = base.B2i32(be != 10)
bm:
	fH = m.G1
	if fH == 0 {
		goto bn
	}
	bg = be
bo:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(bc == 1) != 0 {
		goto bp
	}
k:
	fM = m.G1
	if fM == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		q = F
		r = n
		s = G
		z = I
		t = p
		u = D
		v = i
		w = E
		x = 5
		goto a
	}
	goto bc
bd:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = fp
	ct = fs
	cu = fq
	bb = fr
	goto be
m:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cz
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cy
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	goto l
bf:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bc = fz
	goto bg
bh:
	fB = m.G0
	cv = fB - 16
	m.G0 = cv
	fC = *(*int32)(unsafe.Add(a, _consts[80]))
	ak = fC
	P = cv
	goto bi
bj:
	bd = 0
	m.StepsLeft = b - 1
	fE = Fn11095(m, aj, ak, bd, bd)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		cx = ak
		cy = bb
		cz = bd
		goto m
	}
	be = fE
	goto bk
bl:
	bf = bb
	goto bm
bn:
	if bf != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	fI = *(*int32)(unsafe.Add(a, _consts[81]))
	bg = fI
	goto bo
bp:
	bh = 1
	m.StepsLeft = b - 1
	fK = Fn10915(m, aj, bg, bh, P)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == bh {
		cx = bg
		cy = bf
		cz = bh
		goto m
	}
	goto k
bq:
	m.G0 = P + 16
	goto l
ah:
	if n == 0 {
		am = F
		H = n
		Q = G
		goto c
	}
	if E != 0 {
		am = F
		H = n
		Q = G
		goto c
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(o+160))))
	ap = n
	aq = fY
	goto d
ai:
	bi = 0
	f0 = m.G1
	if f0 == 2 {
		goto br
	}
	cB = bi
	cC = bi
bs:
	f7 = m.G1
	if f7 == 2 {
		goto bt
	}
	bj = bi
bu:
	ge = m.G1
	if ge == 0 {
		goto bv
	}
	an = cB
	j = cC
bw:
	gg = m.G1
	cD = 0
	if base.B2i32(gg == cD)|base.B2i32(bj == cD) != 0 {
		goto bx
	}
	bl = an
by:
	gj = m.G1
	if gj != 0 {
		goto bz
	}
	bm = base.B2i32(bl == 0)
bA:
	gk = m.G1
	if gk == 0 {
		goto bB
	}
	bn = bm
bC:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bj == 1) != 0 {
		goto bD
	}
n:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gy = m.G1
	if gy == 1 {
		q = am
		r = H
		s = Q
		z = I
		t = p
		u = D
		v = i
		w = E
		x = 6
		goto a
	}
	bq = c2
	goto aj
br:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = f6
	cC = f5
	goto bs
p:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cG
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = j
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 8
	c2 = 0
	goto o
bt:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bj = gd
	goto bu
bv:
	gf = m.G0
	bk = gf - 32
	m.G0 = bk
	an = bk + 16
	j = bk
	goto bw
bx:
	m.StepsLeft = b - 1
	gh = Fn12506(m, 28457840, an)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		cF = an
		cG = 0
		goto p
	}
	bl = gh
	goto by
bz:
	bm = bl
	goto bA
bB:
	if bm != 0 {
		goto n
	}
	bn = j + 16
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn10397(m, bn)
	a = m.M
	b = m.StepsLeft
	cE = 1
	gm = m.G1
	if gm == cE {
		cF = bn
		cG = cE
		goto p
	}
	goto n
bE:
	gR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	cW = 0
	m.StepsLeft = b - 1
	Fn12792(m, j, gR, cW, 1000000000, cW)
	a = m.M
	b = m.StepsLeft
	gS = int64(*(*int32)(unsafe.Add(a, uint32(j)+24)))
	cX = *(*int64)(unsafe.Add(a, uint32(j)))
	gT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + 32
	cY = gS + cX
	cZ = -1
	if uint64(cY) < uint64(cX) {
		goto bF
	}
	c0 = cY
bG:
	if gT != 0 {
		goto bH
	}
	c1 = c0
bI:
	c2 = c1
	goto o
bF:
	c0 = cZ
	goto bG
bH:
	c1 = cZ
	goto bI
ak:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint64(y) < uint64(bq) {
		ap = H
		aq = R
		goto d
	}
	ao = 1
	gA = base.B2i32(R&3 == ao)
	if R&3 == ao {
		aV = gA
		aW = ao
		aX = R
		ar = y - bq
		aY = i
		goto M
	}
	cI = ao
	cJ = R
	goto al
am:
	gC = aq&252 | aw&3
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(gC)
	m.G0 = B + 16
	m.StepsLeft = b
	return ap
}
func Fn10356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, dW, dX, dY, dZ, d0, o, d1, d2, d3, d4, d5, d6, d7, d8, aW int32
	var p, b2, b3, b4, b5, b6, b7, d9, ea, eb, ec, ed, ee, ef, d, eg int32
	var b8, b9, c, aX, aY, aZ, H, w, q, eh, ca, ei, I, J, K, ej int32
	var ek, a0, L, cb, el, cc, em, cd, ce, r, x, Q, aj, cf, en, eo int32
	var cg, a1, ep, eq, er, es, et, a2, eu, ev, ew, R, ch, ci, ex, ey int32
	var ez, eA, eB, eC, eD, cj, eE, ck, eF, ak, al, eG, cl, a3, eH, eI int32
	var y, eJ, a4, cm, eK, cn, co, eL, eM, eN, eO, eP, eQ, a5, eR, eS int32
	var eT, cp, eU, cq, N, eV, cr, S, am, cs, eW, eX, a6, eY, eZ, e0 int32
	var e1, e2, a7, e3, e4, e5, T, ct, cu, e6, e7, e8, e9, fa, fb, fc int32
	var cv, fd, cw, fe, an, ao, ff, cx, a8, fg, fh, z, fi, a9, cy, fj int32
	var cz, cA, fk, fl, fm, fn, fo, fp, ba, fq, fr, fs, cB, cC, ft, cD int32
	var U, fu, cE, V, ap, cF, fv, fw, bb, fx, fy, fz, fA, fB, bc, fC int32
	var fD, fE, W, cG, cH, fF, fG, fH, fI, fJ, fK, fL, cI, fM, cJ, fN int32
	var aq, ar, fO, cK, bd, fP, fQ, A, fR, be, cL, fS, cM, cN, fT, fU int32
	var fV, fW, fX, fY, bf, fZ, f0, f1, cO, f2, cP, as, f3, at, f4, cQ int32
	var cR, cS, bg, bh, bi, au, X, f5, f6, av, aw, f7, f8, f9, Y, ga int32
	var gb, O, cT, gc, cU, gd, cV, cW, cX, s, t, Z, ax, cY, ge, gf int32
	var bj, gg, gh, gi, gj, gk, bk, gl, gm, gn, aa, cZ, c0, gp, gq, gr int32
	var gs, gt, gu, gv, c1, gw, c2, gx, ay, az, gy, c3, bl, gz, gA, B int32
	var gB, bm, c4, gC, c5, c6, gD, gE, gF, gG, gH, gI, bn, gJ, gK, gL int32
	var c7, gM, c8, C, gN, c9, ab, aA, da, gO, gP, bo, gQ, gR, gS, gT int32
	var gU, bp, gV, gW, gX, ac, db, dc, gY, gZ, g0, g1, g2, g3, g4, dd int32
	var g5, de, g6, aB, aC, g7, df, bq, g8, g9, D, ha, br, dg, hb, dh int32
	var di, hc, hd, he, hf, hg, hh, bs, hi, hj, hk, dj, hl, dk, P, hm int32
	var dl, ad, aD, dm, hn, ho, bt, hp, hq, hr, hs, ht, bu, hu, hv, hw int32
	var ae, dn, do, hx, hy, hz, hA, hB, hC, hD, dp, hE, dq, hF, aE, aF int32
	var hG, dr, bv, hH, hI, E, hJ, bw, ds, hK, dt, du, hL, hM, hN, hO int32
	var hP, hQ, bx, hR, hS, hT, dv, hU, dw, af, hV, by, dx, dy, dz, dA int32
	var ag, bz, hW, bA, hX, hY, hZ, h0, h1, bB, h2, h3, h4, ah, dB, dC int32
	var h5, h6, h7, h8, h9, ia, ib, dD, ic, dE, id, aG, aH, ie, dF, bC int32
	var ig, ih, F, ii, bD, dG, ij, dH, dI, ik, il, im, in, io, ip, bE int32
	var iq, ir, is, dJ, it, bF, iu, bG, aI, bH, bI, bJ, bK, iv, iw, bL int32
	var aJ, bM, bN, bO, bP, ix, bQ, dK, iy, bR, aK, bS, bT, bU, bV, bW int32
	var iz, bX, iA, iB, iC, iD, iE, bY, iF, iG, iH, ai, dL, dM, iI, iJ int32
	var iK, iL, iM, iN, iO, dN, iP, dO, iQ, aL, aM, iR, dP, bZ, iS, iT int32
	var G, iU, b0, dQ, iV, dR, dS, iW, iX, iY, iZ, i0, i1, b1, i2, i3 int32
	var i4, dT, i5, dU, aN, aO, e, aP, aQ, aR, aS, i6, i7, aT, i8, aU int32
	var dV, aV, i9, f, g, h, i, j, k, l, n, ja, jb, jc, jd, je int32
	var jf, u, jg, jh, ji int32
	v = 0
	dW = m.G1
	if dW == 2 {
		goto p
	}
	aW = l0
	p = l1
	b2 = v
	b3 = v
	b4 = v
	b5 = v
	b6 = v
	b7 = v
q:
	d9 = m.G1
	if d9 == 2 {
		goto r
	}
	d = v
s:
	eg = m.G1
	if eg == 0 {
		goto t
	}
	b9 = b2
u:
	c = aW
	aX = b9
	aY = b3
	aZ = b4
	H = b5
	w = b6
	q = b7
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto v
	}
	I = aX
	J = aY
	K = aZ
w:
	ej = m.G1
	if ej == 0 {
		goto x
	}
	r = I
	x = J
	Q = K
	aj = H
y:
	cf = 1
	en = m.G1
	if en|aj == 0 {
		N = Q<<(uint(cf)%32) | cf
		goto z
	}
	eo = m.G1
	cg = 0
	if base.B2i32(eo == cg)|base.B2i32(d == cg) != 0 {
		goto A
	}
	cq = Q
B:
	N = cq
z:
	eV = m.G1
	if eV == 0 {
		goto C
	}
	S = aj
	am = w
D:
	cs = 1
	eW = m.G1
	if eW|am == 0 {
		U = S<<(uint(cs)%32) | cs
		goto E
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	cD = S
G:
	U = cD
E:
	fu = m.G1
	if fu == 0 {
		goto H
	}
	V = am
	ap = q
I:
	cF = 1
	fv = m.G1
	if fv|ap == 0 {
		as = V<<(uint(cF)%32) | cF
		goto J
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	cP = V
L:
	as = cP
J:
	f3 = m.G1
	if f3 == 0 {
		goto M
	}
	cS = r
	bg = x
	bh = N
	bi = U
	au = as
	X = ap
N:
	f5 = m.G1
	if f5 == 0 {
		goto O
	}
	av = cS
	aw = bg
P:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	Y = bh
R:
	ga = m.G1
	if ga == 0 {
		goto S
	}
	s = av
	t = aw
	Z = Y
	ax = bi
T:
	cY = 1
	ge = m.G1
	if ge|ax == 0 {
		C = Z<<(uint(cY)%32) | cY
		goto U
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	c8 = Z
W:
	C = c8
U:
	gN = m.G1
	if gN == 0 {
		goto X
	}
	ab = ax
	aA = au
Y:
	da = 1
	gO = m.G1
	if gO|aA == 0 {
		P = ab<<(uint(da)%32) | da
		goto Z
	}
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	dk = ab
ab:
	P = dk
Z:
	hm = m.G1
	if hm == 0 {
		goto ac
	}
	ad = aA
	aD = X
ad:
	dm = 1
	hn = m.G1
	if hn|aD == 0 {
		af = ad<<(uint(dm)%32) | dm
		goto ae
	}
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	dw = ad
ag:
	af = dw
ae:
	hV = m.G1
	if hV == 0 {
		goto ah
	}
	ag = s
	bz = aD
ai:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	bF = bz
ak:
	iu = m.G1
	if iu == 0 {
		aN = c
		aO = ag
		e = t
		aP = C
		aQ = P
		aR = af
		aS = bF
		goto b
	}
	bG = ag
	aI = t
	bH = C
	bI = P
	bJ = af
	bK = bF
al:
	iv = m.G1
	if iv == 0 {
		goto am
	}
	bL = bG
	aJ = aI
	bM = bH
	bN = bI
	bO = bJ
	bP = bK
an:
	ix = m.G1
	if ix == 0 {
		goto ao
	}
	dK = c
ap:
	iy = m.G1
	if iy == 0 {
		goto aq
	}
	bR = dK
	aK = bL
	bS = aJ
	bT = bM
	bU = bN
	bV = bO
	bW = bP
ar:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	dU = bW
at:
	aN = bR
	aO = aK
	e = bS
	aP = bT
	aQ = bU
	aR = bV
	aS = dU
b:
	i6 = m.G1
	if i6 == 0 {
		goto au
	}
	dV = aO
av:
	aV = dV
c:
	i9 = m.G1
	if i9 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 32
	d0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = d1
	p = d8
	b2 = d2
	b3 = d3
	b4 = d4
	b5 = d5
	b6 = d6
	b7 = d7
	goto q
a:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = n
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 32
	m.StepsLeft = b
	return 0
r:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	d = ef
	goto s
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if b8 != 0 {
		b9 = b8
		goto u
	}
	m.StepsLeft = b
	return 0
v:
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	I = 0
	J = ca
	K = ei & 15
	goto w
x:
	switch K {
	case 0:
	default:
		aV = I
		goto c
	case 4:
		cS = I
		bg = J
		bh = K
		bi = H
		au = w
		X = q
		goto N
	case 6:
		bG = I
		aI = J
		bH = K
		bI = H
		bJ = w
		bK = q
		goto al
	case 11:
		bL = I
		aJ = J
		bM = K
		bN = H
		bO = w
		bP = q
		goto an
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ek+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if L == 0 {
		goto f
	}
	if L&3 != 0 {
		goto f
	}
	if cb&31 == 5 {
		cd = L
		goto ax
	}
f:
	if cb&8192 != 0 {
		goto ay
	}
	el = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cc = el
az:
	em = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = em
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(a0+44)))
	r = a0
	x = cd
	Q = ce
	aj = base.B2i32(ce+1073741824 < 0)
	goto y
ay:
	cc = L + 12
	goto az
A:
	a1 = 0
	ep = m.G1
	if ep == 2 {
		goto aA
	}
	R = Q
	ch = a1
	ci = a1
aB:
	ex = m.G1
	if ex == 2 {
		goto aC
	}
	cj = a1
aD:
	eE = m.G1
	if eE == 0 {
		goto aE
	}
	ak = ch
	al = ci
aF:
	eG = m.G1
	cl = 0
	if base.B2i32(eG == cl)|base.B2i32(cj == cl) != 0 {
		goto aG
	}
	y = ak
aH:
	eJ = m.G1
	if eJ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eU = m.G1
	if eU == 1 {
		f = c
		g = r
		h = x
		i = Q
		j = aj
		k = w
		l = q
		n = 0
		goto a
	}
	cq = cp
	goto B
aA:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(a2)))
	ev = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	R = eu
	ch = ev
	ci = ew
	goto aB
aJ:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = R
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = al
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	cp = 0
	goto g
aC:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	cj = eD
	goto aD
aE:
	ck = R >> 31
	eF = *(*int32)(unsafe.Add(a, _consts[72]))
	ak = eF
	al = ck ^ R - ck
	goto aF
aG:
	a3 = 1
	m.StepsLeft = b - 1
	eH = Fn4236(m, ak, a3, a3)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == a3 {
		goto aJ
	}
	y = eH
	goto aH
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a4&16384 != 0 {
		goto aK
	}
	eK = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = al
	cn = a4
	co = 1
aL:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = co
	if R < 0 {
		goto aM
	}
aN:
	cp = y
	goto g
aK:
	cm = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	cn = cm
	co = al
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(y))) = cn & -8193
	goto aN
C:
	cr = *(*int32)(unsafe.Add(a, uint32(r+48)))
	S = cr
	am = base.B2i32(cr+1073741824 < 0)
	goto D
F:
	a6 = 0
	eY = m.G1
	if eY == 2 {
		goto aO
	}
	T = S
	ct = a6
	cu = a6
aP:
	e6 = m.G1
	if e6 == 2 {
		goto aQ
	}
	cv = a6
aR:
	fd = m.G1
	if fd == 0 {
		goto aS
	}
	an = ct
	ao = cu
aT:
	ff = m.G1
	cx = 0
	if base.B2i32(ff == cx)|base.B2i32(cv == cx) != 0 {
		goto aU
	}
	z = an
aV:
	fi = m.G1
	if fi == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cC = 1
	ft = m.G1
	if ft == cC {
		f = c
		g = r
		h = x
		i = N
		j = S
		k = am
		l = q
		n = cC
		goto a
	}
	cD = cB
	goto G
aO:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	T = e3
	ct = e4
	cu = e5
	goto aP
aX:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ao
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	cB = 0
	goto h
aQ:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cv = fc
	goto aR
aS:
	cw = T >> 31
	fe = *(*int32)(unsafe.Add(a, _consts[72]))
	an = fe
	ao = cw ^ T - cw
	goto aT
aU:
	a8 = 1
	m.StepsLeft = b - 1
	fg = Fn4236(m, an, a8, a8)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == a8 {
		goto aX
	}
	z = fg
	goto aV
aW:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a9&16384 != 0 {
		goto aY
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ao
	cz = a9
	cA = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cA
	if T < 0 {
		goto a0
	}
a1:
	cB = z
	goto h
aY:
	cy = a9&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	cz = cy
	cA = ao
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(z))) = cz & -8193
	goto a1
H:
	cE = *(*int32)(unsafe.Add(a, uint32(r+52)))
	V = cE
	ap = base.B2i32(cE+1073741824 < 0)
	goto I
K:
	bb = 0
	fx = m.G1
	if fx == 2 {
		goto a2
	}
	W = V
	cG = bb
	cH = bb
a3:
	fF = m.G1
	if fF == 2 {
		goto a4
	}
	cI = bb
a5:
	fM = m.G1
	if fM == 0 {
		goto a6
	}
	aq = cG
	ar = cH
a7:
	fO = m.G1
	cK = 0
	if base.B2i32(fO == cK)|base.B2i32(cI == cK) != 0 {
		goto a8
	}
	A = aq
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f2 = m.G1
	if f2 == 1 {
		f = c
		g = r
		h = x
		i = N
		j = U
		k = V
		l = ap
		n = 2
		goto a
	}
	cP = cO
	goto L
a2:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 12
	fB = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	W = fC
	cG = fD
	cH = fE
	goto a3
bb:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = ar
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	cO = 0
	goto i
a4:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cI = fL
	goto a5
a6:
	cJ = W >> 31
	fN = *(*int32)(unsafe.Add(a, _consts[72]))
	aq = fN
	ar = cJ ^ W - cJ
	goto a7
a8:
	bd = 1
	m.StepsLeft = b - 1
	fP = Fn4236(m, aq, bd, bd)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == bd {
		goto bb
	}
	A = fP
	goto a9
ba:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if be&16384 != 0 {
		goto bc
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = ar
	cM = be
	cN = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cN
	if W < 0 {
		goto be
	}
bf:
	cO = A
	goto i
bc:
	cL = be&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	cM = cL
	cN = ar
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(A))) = cM & -8193
	goto bf
M:
	at = *(*int32)(unsafe.Add(a, uint32(r+56)))
	f4 = base.B2i32(at+1073741824 < 0)
	if at+1073741824 < 0 {
		bR = c
		aK = at
		bS = x
		bT = N
		bU = U
		bV = as
		bW = f4
		goto ar
	}
	cQ = 1
	cR = at << (uint(cQ) % 32)
	aN = c
	aO = cR
	e = x
	aP = N
	aQ = U
	aR = as
	aS = cR | cQ
	goto b
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	av = 0
	aw = f6
	goto P
Q:
	m.StepsLeft = b - 1
	f8 = Fn8144(m, aw, 0)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = c
		g = av
		h = aw
		i = bh
		j = bi
		k = au
		l = X
		n = 3
		goto a
	}
	Y = f8
	goto R
S:
	if Y == 0 {
		aV = av
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	O = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if O == 0 {
		goto j
	}
	if O&3 != 0 {
		goto j
	}
	if cT&31 == 5 {
		cV = O
		goto bg
	}
j:
	if cT&8192 != 0 {
		goto bh
	}
	gc = *(*int32)(unsafe.Add(a, uint32(O+20)))
	cU = gc
bi:
	gd = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = gd
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+44)))
	s = cW
	t = cV
	Z = cX
	ax = base.B2i32(cX+1073741824 < 0)
	goto T
bh:
	cU = O + 12
	goto bi
V:
	bj = 0
	gg = m.G1
	if gg == 2 {
		goto bj
	}
	aa = Z
	cZ = bj
	c0 = bj
bk:
	gp = m.G1
	if gp == 2 {
		goto bl
	}
	c1 = bj
bm:
	gw = m.G1
	if gw == 0 {
		goto bn
	}
	ay = cZ
	az = c0
bo:
	gy = m.G1
	c3 = 0
	if base.B2i32(gy == c3)|base.B2i32(c1 == c3) != 0 {
		goto bp
	}
	B = ay
bq:
	gB = m.G1
	if gB == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gM = m.G1
	if gM == 1 {
		f = c
		g = s
		h = t
		i = Z
		j = ax
		k = au
		l = X
		n = 4
		goto a
	}
	c8 = c7
	goto W
bj:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	gm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aa = gl
	cZ = gm
	c0 = gn
	goto bk
bs:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aa
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = az
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 12
	c7 = 0
	goto k
bl:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	c1 = gv
	goto bm
bn:
	c2 = aa >> 31
	gx = *(*int32)(unsafe.Add(a, _consts[72]))
	ay = gx
	az = c2 ^ aa - c2
	goto bo
bp:
	bl = 1
	m.StepsLeft = b - 1
	gz = Fn4236(m, ay, bl, bl)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == bl {
		goto bs
	}
	B = gz
	goto bq
br:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if bm&16384 != 0 {
		goto bt
	}
	gC = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = az
	c5 = bm
	c6 = 1
bu:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = c6
	if aa < 0 {
		goto bv
	}
bw:
	c7 = B
	goto k
bt:
	c4 = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = c4
	c5 = c4
	c6 = az
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(B))) = c5 & -8193
	goto bw
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+48)))
	ab = c9
	aA = base.B2i32(c9+1073741824 < 0)
	goto Y
aa:
	bo = 0
	gQ = m.G1
	if gQ == 2 {
		goto bx
	}
	ac = ab
	db = bo
	dc = bo
by:
	gY = m.G1
	if gY == 2 {
		goto bz
	}
	dd = bo
bA:
	g5 = m.G1
	if g5 == 0 {
		goto bB
	}
	aB = db
	aC = dc
bC:
	g7 = m.G1
	df = 0
	if base.B2i32(g7 == df)|base.B2i32(dd == df) != 0 {
		goto bD
	}
	D = aB
bE:
	ha = m.G1
	if ha == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hl = m.G1
	if hl == 1 {
		f = c
		g = s
		h = t
		i = C
		j = ab
		k = aA
		l = X
		n = 5
		goto a
	}
	dk = dj
	goto ab
bx:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 12
	gU = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(bp)))
	gW = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ac = gV
	db = gW
	dc = gX
	goto by
bG:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aC
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	dj = 0
	goto l
bz:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	dd = g4
	goto bA
bB:
	de = ac >> 31
	g6 = *(*int32)(unsafe.Add(a, _consts[72]))
	aB = g6
	aC = de ^ ac - de
	goto bC
bD:
	bq = 1
	m.StepsLeft = b - 1
	g8 = Fn4236(m, aB, bq, bq)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == bq {
		goto bG
	}
	D = g8
	goto bE
bF:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if br&16384 != 0 {
		goto bH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = aC
	dh = br
	di = 1
bI:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = di
	if ac < 0 {
		goto bJ
	}
bK:
	dj = D
	goto l
bH:
	dg = br&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	dh = dg
	di = aC
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(D))) = dh & -8193
	goto bK
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(s+52)))
	ad = dl
	aD = base.B2i32(dl+1073741824 < 0)
	goto ad
af:
	bt = 0
	hp = m.G1
	if hp == 2 {
		goto bL
	}
	ae = ad
	dn = bt
	do = bt
bM:
	hx = m.G1
	if hx == 2 {
		goto bN
	}
	dp = bt
bO:
	hE = m.G1
	if hE == 0 {
		goto bP
	}
	aE = dn
	aF = do
bQ:
	hG = m.G1
	dr = 0
	if base.B2i32(hG == dr)|base.B2i32(dp == dr) != 0 {
		goto bR
	}
	E = aE
bS:
	hJ = m.G1
	if hJ == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hU = m.G1
	if hU == 1 {
		f = c
		g = s
		h = t
		i = C
		j = P
		k = ad
		l = aD
		n = 6
		goto a
	}
	dw = dv
	goto ag
bL:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	ae = hu
	dn = hv
	do = hw
	goto bM
bU:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aF
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	dv = 0
	goto m
bN:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dp = hD
	goto bO
bP:
	dq = ae >> 31
	hF = *(*int32)(unsafe.Add(a, _consts[72]))
	aE = hF
	aF = dq ^ ae - dq
	goto bQ
bR:
	bv = 1
	m.StepsLeft = b - 1
	hH = Fn4236(m, aE, bv, bv)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == bv {
		goto bU
	}
	E = hH
	goto bS
bT:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if bw&16384 != 0 {
		goto bV
	}
	hK = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = aF
	dt = bw
	du = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = du
	if ae < 0 {
		goto bX
	}
bY:
	dv = E
	goto m
bV:
	ds = bw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	dt = ds
	du = aF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(E))) = dt & -8193
	goto bY
ah:
	by = *(*int32)(unsafe.Add(a, uint32(s+56)))
	dx = 0
	dy = base.B2i32(by+1073741824 < dx)
	if dy != dx {
		ag = by
		bz = dy
		goto ai
	}
	dz = 1
	dA = by << (uint(dz) % 32)
	aN = c
	aO = dA
	e = t
	aP = C
	aQ = P
	aR = af
	aS = dA | dz
	goto b
aj:
	bA = 0
	hX = m.G1
	if hX == 2 {
		goto bZ
	}
	ah = ag
	dB = bA
	dC = bA
b0:
	h5 = m.G1
	if h5 == 2 {
		goto b1
	}
	dD = bA
b2:
	ic = m.G1
	if ic == 0 {
		goto b3
	}
	aG = dB
	aH = dC
b4:
	ie = m.G1
	dF = 0
	if base.B2i32(ie == dF)|base.B2i32(dD == dF) != 0 {
		goto b5
	}
	F = aG
b6:
	ii = m.G1
	if ii == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	it = m.G1
	if it == 1 {
		f = c
		g = ag
		h = t
		i = C
		j = P
		k = af
		l = bz
		n = 7
		goto a
	}
	bF = dJ
	goto ak
bZ:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 12
	h1 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	ah = h2
	dB = h3
	dC = h4
	goto b0
b8:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ah
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = aH
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	dJ = 0
	goto n
b1:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	dD = ib
	goto b2
b3:
	dE = ah >> 31
	id = *(*int32)(unsafe.Add(a, _consts[72]))
	aG = id
	aH = dE ^ ah - dE
	goto b4
b5:
	bC = 1
	m.StepsLeft = b - 1
	ig = Fn4236(m, aG, bC, bC)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == bC {
		goto b8
	}
	F = ig
	goto b6
b7:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if bD&16384 != 0 {
		goto b9
	}
	ij = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = aH
	dH = bD
	dI = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dI
	if ah < 0 {
		goto cb
	}
cc:
	dJ = F
	goto n
b9:
	dG = bD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	dH = dG
	dI = aH
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(F))) = dH & -8193
	goto cc
am:
	iw = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	c = iw
	aX = bG
	aY = aI
	aZ = bH
	H = bI
	w = bJ
	q = bK
	goto e
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if bQ != 0 {
		c = bQ
		aX = bL
		aY = aJ
		aZ = bM
		H = bN
		w = bO
		q = bP
		goto e
	}
	dK = bQ
	goto ap
aq:
	m.StepsLeft = b
	return 0
as:
	bX = 0
	iA = m.G1
	if iA == 2 {
		goto cd
	}
	ai = aK
	dL = bX
	dM = bX
ce:
	iI = m.G1
	if iI == 2 {
		goto cf
	}
	dN = bX
cg:
	iP = m.G1
	if iP == 0 {
		goto ch
	}
	aL = dL
	aM = dM
ci:
	iR = m.G1
	dP = 0
	if base.B2i32(iR == dP)|base.B2i32(dN == dP) != 0 {
		goto cj
	}
	G = aL
ck:
	iU = m.G1
	if iU == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i5 = m.G1
	if i5 == 1 {
		f = bR
		g = aK
		h = bS
		i = bT
		j = bU
		k = bV
		l = bW
		n = 8
		goto a
	}
	dU = dT
	goto at
cd:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 12
	iE = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bY)))
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	ai = iF
	dL = iG
	dM = iH
	goto ce
cm:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ai
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aM
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 12
	dT = 0
	goto o
cf:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	dN = iO
	goto cg
ch:
	dO = ai >> 31
	iQ = *(*int32)(unsafe.Add(a, _consts[72]))
	aL = iQ
	aM = dO ^ ai - dO
	goto ci
cj:
	bZ = 1
	m.StepsLeft = b - 1
	iS = Fn4236(m, aL, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == bZ {
		goto cm
	}
	G = iS
	goto ck
cl:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b0&16384 != 0 {
		goto cn
	}
	iV = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aM
	dR = b0
	dS = 1
co:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = dS
	if ai < 0 {
		goto cp
	}
cq:
	dT = G
	goto o
cn:
	dQ = b0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	dR = dQ
	dS = aM
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(G))) = dR & -8193
	goto cq
au:
	if e == 0 {
		aU = e
		goto d
	}
	if e&3 != 0 {
		aU = e
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if i7&31 != 7 {
		aU = e
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn4056(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto cr
	}
	if aT&3 != 0 {
		goto cs
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if i8&31 != 5 {
		aV = 0
		goto c
	}
	aU = aT
d:
	if p != 0 {
		goto ct
	}
cu:
	dV = aN
	goto av
cr:
	m.StepsLeft = b
	return 0
cs:
	m.StepsLeft = b
	return 0
ct:
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	*(*int32)(unsafe.Add(a, uint32(p+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aR
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aP
	goto cu
aw:
	m.StepsLeft = b
	return aV
}
func Fn10535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cj, ck, cl, cm, cn, q, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, s, d, at, au, a8, Q, a9, x, y, z, cy, cz, cA, cB, cC int32
	var cD, cE, e, cF, cG, ba, av, aw, F, G, bb, bc, bd, be, ax, ay int32
	var bf, bg, c, R, cH, cI, bh, cJ, cK, t, cL, cM, az, cN, cO, cP int32
	var cQ, cR, bi, cS, cT, aA, aB, cU, cV, cW, cX, cY, cZ, c0, aC, c1 int32
	var bj, c2, c3, aD, c4, c5, bk, c6, A, c7, bl, bm, c8, c9, da, db int32
	var dc, dd, bn, de, df, dg, bo, bp, dh, B, di, dj, dk, dl, dm, S int32
	var dn, T, do, H, dp, dq, dr, ds, dt, U, du, dv, dw, dx, V, bq int32
	var br, bs, dy, dz, dA, dB, dC, dD, dE, bt, dF, dG, aE, bu, bv, bw int32
	var bx, by, dH, W, dI, bz, X, bA, Y, dJ, bB, dK, bC, bD, bE, bF int32
	var bG, dL, aF, aG, dM, bH, aH, dN, dO, dP, dQ, dR, dS, dT, dU, Z int32
	var dV, dW, dX, dY, bI, dZ, bJ, w, bK, bL, f, bM, bN, d0, bO, bP int32
	var d1, d2, C, aa, I, p, d3, d4, d5, aI, d6, ab, d7, d8, J, ac int32
	var d9, ea, eb, aJ, ec, D, ed, ee, ef, ad, K, eg, eh, ei, aK, ae int32
	var ej, ek, af, el, bQ, em, en, eo, ep, eq, ag, er, es, et, eu, aL int32
	var aM, ah, bR, ev, ew, ex, ey, ez, eA, eB, bS, eC, eD, L, aN, aO int32
	var eE, bT, aP, eF, eG, bU, eH, eI, eJ, eK, eL, eM, eN, ai, eO, eP int32
	var eQ, bV, eR, bW, eS, aQ, aR, aS, eT, aT, bX, eU, bY, bZ, b0, N int32
	var aU, eV, eW, u, eX, b1, eY, eZ, aV, e0, b2, e1, aW, aX, e2, aY int32
	var b3, aZ, a0, b4, e3, b5, b6, aj, b7, ak, b8, e4, e5, O, E, e6 int32
	var e7, e8, b9, e9, ca, a1, cb, al, fa, fb, am, an, fc, fd, fe, cc int32
	var ff, cd, a2, fg, ce, ao, cf, ap, aq, P, a3, fh, fi, fj, fk, fl int32
	var a4, ar, as, fm, fn, fo, fp, cg, a5, fq, a6, fr, a7, fs, ch, ci int32
	var ft, g, h, i, j, k, l, n, o, fu, fv, fw, fx, fy, fz, r int32
	var fA, fB, fC int32
	_ = fn
	v = 0
	cj = m.G1
	if cj == 2 {
		goto k
	}
	s = l0
	d = l1
	at = l2
	au = l3
	a8 = v
	Q = v
	a9 = v
	x = v
	y = v
	z = v
l:
	cy = m.G1
	if cy == 2 {
		goto m
	}
	e = v
n:
	cF = m.G1
	if cF == 0 {
		goto o
	}
	c = a8
	R = a9
p:
	cH = m.G1
	if cH|R == 0 {
		goto q
	}
	cI = m.G1
	bh = 0
	if base.B2i32(cI == bh)|base.B2i32(e == bh) != 0 {
		goto r
	}
	t = R
s:
	cL = m.G1
	if cL == 0 {
		goto t
	}
u:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	B = Q
w:
	di = m.G1
	if di == 0 {
		goto x
	}
y:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	dl = m.G1
	if dl == 0 {
		goto B
	}
	S = s
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	T = S
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bI = T
H:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
	bJ = bI
	w = y
J:
	bK = bJ
	bL = B
	f = t
	bM = x
	bN = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	C = bK
	aa = bL
	I = bM
	p = bN
M:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	aI = aa
O:
	d6 = m.G1
	if d6 != 0 {
		goto P
	}
	ab = base.B2i32(aI == 0)
Q:
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	J = ab
	ac = I
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aJ = ac
U:
	ec = m.G1
	if ec != 0 {
		goto V
	}
	D = base.B2i32(aJ == 0)
W:
	ed = m.G1
	if ed == 0 {
		goto X
	}
	ad = C
	K = J
Y:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
	aK = ad
	ae = K
ac:
	ej = m.G1
	if ej == 0 {
		goto ad
	}
	af = aK
ae:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
	bW = af
ag:
	eS = m.G1
	if eS == 0 {
		goto ah
	}
ai:
	aQ = bW
	aR = ae
	aS = D
aj:
	eT = m.G1
	if eT == 0 {
		goto ak
	}
	bX = f
al:
	eU = m.G1
	if eU != 0 {
		goto am
	}
	bY = 0
an:
	bZ = aR
	b0 = bX
	N = aS
	aU = bY
ao:
	eV = m.G1
	if eV == 0 {
		goto ap
	}
	aZ = aU
	a0 = bZ
	b4 = b0
aq:
	e3 = m.G1
	if e3 == 0 {
		goto ar
	}
	b5 = aZ
	b6 = b4
as:
	aj = b5
	b7 = a0
	ak = b6
	b8 = w
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	O = b7
	E = b8
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b9 = aj
ax:
	e9 = m.G1
	if e9 == 0 {
		goto ay
	}
	cb = b9
	al = ak
az:
	fa = m.G1
	if fa == 0 {
		goto aA
	}
	am = cb
	an = O
aB:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 9) != 0 {
		goto aC
	}
	cc = am
aD:
	ff = m.G1
	if ff == 0 {
		goto aE
	}
	ce = cc
	ao = an
	cf = E
aF:
	ap = ce
	aq = d
	P = al
	a3 = cf
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
aI:
	fj = m.G1
	if fj == 0 {
		goto aJ
	}
	a4 = ap
	ar = aq
	as = a3
aK:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
aM:
	fp = m.G1
	if fp == 0 {
		goto aN
	}
aO:
	a5 = ao
b:
	fq = m.G1
	if fq == 0 {
		goto aP
	}
aQ:
	ci = a5
aR:
	ft = m.G1
	if ft == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 40
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = co
	d = cx
	at = cp
	au = cq
	a8 = cr
	Q = cs
	a9 = ct
	x = cu
	y = cv
	z = cw
	goto l
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = o
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = n
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 40
	m.StepsLeft = b
	return 0
m:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	e = cE
	goto n
o:
	cG = m.G0
	ba = cG - 32
	m.G0 = ba
	av = s
	aw = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if G != 0 {
		goto aU
	}
	bb = 0
aV:
	if bb == 0 {
		goto aW
	}
	be = 1
	if uint32((F-65)&255) < 26 {
		goto aX
	}
	ax = F
aY:
	if uint32((G-65)&255) < 26 {
		goto aZ
	}
	ay = G
a0:
	if ax == ay&255 {
		av = av + be
		aw = aw + be
		goto aT
	}
	if base.I32_extend8_s(ay) < base.I32_extend8_s(ax) {
		goto a1
	}
	bf = -1
a2:
	bg = bf
a3:
	c = ba
	R = bg
	goto p
aU:
	bb = F
	goto aV
aW:
	if G&255 != 0 {
		goto a4
	}
	bc = 0
a5:
	if F != 0 {
		goto a6
	}
	bd = bc
a7:
	bg = bd
	goto a3
a4:
	bc = -1
	goto a5
a6:
	bd = 1
	goto a7
aX:
	ax = F | 32
	goto aY
aZ:
	ay = G | 32
	goto a0
a1:
	bf = 1
	goto a2
q:
	ci = -1
	goto aR
r:
	m.StepsLeft = b - 1
	cJ = Fn5838(m, 8)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = s
		h = d
		i = Q
		j = R
		k = x
		l = y
		n = z
		o = 0
		goto a
	}
	t = cJ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	goto u
v:
	az = 0
	cN = m.G1
	if cN == 2 {
		goto a8
	}
	aA = az
	aB = az
a9:
	cU = m.G1
	if cU == 2 {
		goto ba
	}
	aC = az
bb:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(aC == bj) != 0 {
		goto bc
	}
	aD = aB
bd:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aC == 1) != 0 {
		goto be
	}
	A = aA
bf:
	c7 = m.G1
	if c7 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = 1
	dh = m.G1
	if dh == bp {
		g = s
		h = d
		i = Q
		j = t
		k = x
		l = y
		n = z
		o = bp
		goto a
	}
	B = bo
	goto w
a8:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	cT = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aA = cS
	aB = cT
	goto a9
d:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bm
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aA
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bo = 0
	goto c
ba:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aC = c0
	goto bb
bc:
	m.StepsLeft = b - 1
	c2 = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bl = aB
		bm = 0
		goto d
	}
	aD = c2
	goto bd
be:
	m.StepsLeft = b - 1
	c5 = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c6 = m.G1
	if c6 == bk {
		bl = aD
		bm = bk
		goto d
	}
	A = c5
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 27875792
	*(*int64)(unsafe.Add(a, uint32(A))) = 770
	bo = A
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	goto y
z:
	m.StepsLeft = b - 1
	Fn9473(m, B, s, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = s
		h = d
		i = B
		j = t
		k = x
		l = y
		n = z
		o = 2
		goto a
	}
	goto A
B:
	dm = *(*int32)(unsafe.Add(a, _consts[55]))
	S = dm
	goto C
D:
	if S != 0 {
		bI = S
		goto H
	}
	T = c + 8
	goto E
F:
	H = 0
	dp = m.G1
	if dp == 2 {
		goto bh
	}
	V = T
	bq = H
	br = H
	bs = H
bi:
	dy = m.G1
	if dy == 2 {
		goto bj
	}
	bt = H
bk:
	dF = m.G1
	if dF == 0 {
		goto bl
	}
	bz = H
	X = bq
	bA = br
	Y = bs
bm:
	dJ = m.G1
	if dJ == 0 {
		goto bn
	}
	aG = bA
bo:
	dM = m.G1
	bH = 0
	if base.B2i32(dM == bH)|base.B2i32(bt == bH) != 0 {
		goto bp
	}
e:
	dO = m.G1
	if dO == 0 {
		goto bq
	}
f:
	dY = m.G1
	if dY == 1 {
		g = T
		h = d
		i = B
		j = t
		k = x
		l = y
		n = z
		o = 3
		goto a
	}
	goto G
bh:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = du
	bq = dx
	br = dv
	bs = dw
	goto bi
br:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	goto f
bj:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bt = dE
	goto bk
bl:
	dG = m.G0
	aE = dG - 16
	m.G0 = aE
	bu = *(*int32)(unsafe.Add(a, _consts[53]))
	bv = *(*int32)(unsafe.Add(a, _consts[55]))
	if bv != 0 {
		W = bv
		goto g
	}
	m.StepsLeft = b - 1
	bw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if by == bx {
		W = bx
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(by+12)))
	W = dH
g:
	dI = *(*int32)(unsafe.Add(a, uint32(bu+44)))
	bz = base.B2i32(W != dI)
	X = aE
	bA = W
	Y = bu
	goto bm
bn:
	if bz == 0 {
		goto bs
	}
	bD = *(*int32)(unsafe.Add(a, _consts[55]))
	if bD != 0 {
		aF = bD
		goto h
	}
	m.StepsLeft = b - 1
	bE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bE
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	if bG == bF {
		aF = bF
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	aF = dL
h:
	aG = aF
	goto bo
bs:
	bB = Y + 48
	dK = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dK + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	goto e
bp:
	aH = 0
	m.StepsLeft = b - 1
	Fn11518(m, aG, Y, aH, aH, V)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto br
	}
	goto e
bq:
	m.G0 = X + 16
	goto f
I:
	bJ = c + 16
	w = c + 20
	goto J
L:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bO
	if bO == 0 {
		goto bt
	}
bu:
	bP = f + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	d2 = *(*int32)(unsafe.Add(a, _consts[82]))
	C = bP
	aa = d2
	I = d1
	p = c + 12
	goto M
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	goto bu
N:
	m.StepsLeft = b - 1
	d4 = Fn9464(m, aa, I, p)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = C
		h = d
		i = aa
		j = f
		k = I
		l = w
		n = p
		o = 4
		goto a
	}
	aI = d4
	goto O
P:
	ab = aI
	goto Q
R:
	if ab != 0 {
		aQ = C
		aR = ab
		aS = I
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = d8
	ac = c + 12
	goto S
T:
	m.StepsLeft = b - 1
	ea = Fn9464(m, J, d, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		g = C
		h = d
		i = J
		j = f
		k = ac
		l = w
		n = p
		o = 5
		goto a
	}
	aJ = ea
	goto U
V:
	D = aJ
	goto W
X:
	if D != 0 {
		aK = C
		ae = J
		goto ac
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ef
	K = ee
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9473(m, ad, d, K)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = ad
		h = d
		i = K
		j = f
		k = D
		l = w
		n = p
		o = 6
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5863(m, f, 8)
	a = m.M
	b = m.StepsLeft
	bZ = K
	b0 = f
	N = D
	aU = 1
	goto ao
ad:
	ek = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ek
	af = c + 16
	goto ae
af:
	bQ = 0
	em = m.G1
	if em == 2 {
		goto bv
	}
	aL = ae
	aM = 4933
	ah = af
	bR = bQ
bw:
	ev = m.G1
	if ev == 2 {
		goto bx
	}
	bS = bQ
by:
	eC = m.G1
	if eC == 0 {
		goto bz
	}
	aN = aM
	aO = bR
bA:
	eE = m.G1
	bT = 0
	if base.B2i32(eE == bT)|base.B2i32(bS == bT) != 0 {
		goto bB
	}
	bU = ah
bC:
	eH = m.G1
	if eH == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		g = af
		h = d
		i = ae
		j = f
		k = D
		l = w
		n = p
		o = 7
		goto a
	}
	bW = bV
	goto ag
bv:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aL = er
	aM = es
	ah = et
	bR = eu
	goto bw
bE:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aP
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aO
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	bV = 0
	goto i
bx:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bS = eB
	goto by
bz:
	eD = m.G0
	L = eD - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	aN = L + 8
	aO = L
	goto bA
bB:
	aP = 0
	m.StepsLeft = b - 1
	eF = Fn9484(m, aL, 4482, aP, aN, aP)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bE
	}
	bU = eF
	goto bC
bD:
	m.G0 = aO + 16
	bV = bU
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn5863(m, f, 8)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aT != 0 {
		bK = aQ
		bL = aR
		f = aT
		bM = aS
		bN = p
		goto K
	}
	bX = aT
	goto al
am:
	bY = aQ
	goto an
ap:
	eW = *(*int32)(unsafe.Add(a, _consts[55]))
	if eW == 0 {
		goto bF
	}
bG:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aW != 0 {
		goto bH
	}
	b3 = aW
bI:
	aZ = base.B2i32(aU == 0)
	a0 = -1
	b4 = b3
	goto aq
bF:
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	eX = *(*int32)(unsafe.Add(a, uint32(u+184)))
	b1 = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if eX != b1 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(u+188)))
	eZ = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if eY != eZ {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10133(m, u, b1)
	a = m.M
	b = m.StepsLeft
j:
	aV = u + 48
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b2 = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b2
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if e1 == 0 {
		goto bJ
	}
bK:
	goto bG
bJ:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, u+40)
	a = m.M
	b = m.StepsLeft
	goto bK
bH:
	aX = aW
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e2
	m.StepsLeft = b - 1
	Fn5863(m, aX, 8)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aY != 0 {
		aX = aY
		goto bL
	}
	b3 = aY
	goto bI
ar:
	if aZ != 0 {
		a5 = a0
		goto b
	}
	b5 = d
	b6 = -2
	goto as
au:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = e5
	E = c + 12
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = Fn9464(m, O, aj, E)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = aj
		h = d
		i = O
		j = ak
		k = N
		l = E
		n = p
		o = 8
		goto a
	}
	b9 = e7
	goto ax
ay:
	ca = ak + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 0 {
		aj = a1
		b7 = O
		ak = ca
		b8 = E
		goto at
	}
	cb = a1
	al = ca
	goto az
aA:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = fb
	an = c + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	fd = Fn9464(m, am, d, an)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = am
		h = d
		i = an
		j = al
		k = N
		l = E
		n = p
		o = 9
		goto a
	}
	cc = fd
	goto aD
aE:
	cd = al + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fg = base.B2i32(a2 == 0)
	if a2 == 0 {
		a5 = cd
		goto b
	}
	ce = a2
	ao = cd
	cf = fg
	goto aF
aH:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, ap, aq, P, au)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		g = ap
		h = aq
		i = ao
		j = P
		k = N
		l = a3
		n = p
		o = 10
		goto a
	}
	goto aI
aJ:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = fl
	ar = fk
	as = c + 12
	goto aK
aL:
	m.StepsLeft = b - 1
	fn = Fn9464(m, a4, ar, as)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = a4
		h = ar
		i = ao
		j = P
		k = N
		l = as
		n = p
		o = 11
		goto a
	}
	goto aM
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cg != 0 {
		ap = cg
		aq = ar
		P = P - 1
		a3 = as
		goto aG
	}
	goto aO
aP:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if 5 <= uint32(a7) {
		goto bM
	}
	ch = 0
bN:
	m.StepsLeft = b - 1
	Fn5863(m, fr, int32(int64(ch)+int64(int32(12)<<(uint(a7)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, a6, 24)
	a = m.M
	b = m.StepsLeft
	goto aQ
bM:
	fs = *(*int32)(unsafe.Add(a, uint32(a7<<3)+uint32(_consts[75])))
	ch = fs << 2
	goto bN
aS:
	m.G0 = c + 32
	m.StepsLeft = b
	return ci
}
func Fn10551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d0, d1, d2, d3, d4, e, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, d, W, R, aB, a6, cb, cc, X, Y int32
	var a7, a8, Z, aa, ab, ac, ad, el, em, en, eo, ep, eq, er, g, es int32
	var et, cd, S, h, eu, ce, ev, a9, ae, T, ew, cf, ao, ex, ey, ez int32
	var eA, eB, ap, eC, eD, eE, eF, eG, aC, cg, ch, ci, cj, eH, eI, eJ int32
	var eK, eL, eM, eN, aD, eO, eP, ck, cl, cm, ba, eQ, eR, aq, ar, as int32
	var aE, eS, cn, aF, eT, co, eU, eV, at, eW, cp, af, cq, eX, cr, aG int32
	var eY, eZ, cs, e0, ag, e1, bb, e2, aH, e3, e4, bc, e5, e6, ct, e7 int32
	var bd, be, bf, bg, e8, e9, fa, fb, fc, fd, au, fe, ff, fg, cu, fh int32
	var ah, fi, fj, fk, fl, fm, fn, fo, cv, fp, fq, av, aw, fr, fs, ft int32
	var fu, fv, fw, fx, bh, fy, cw, fz, cx, cy, fA, fB, bi, fC, aI, fD int32
	var fE, bj, fF, fG, cz, fH, cA, fI, cB, cC, cD, fJ, fK, fL, fM, fN int32
	var fO, cE, fP, fQ, fR, bk, cF, fS, bl, fT, L, bm, bn, bo, fU, cG int32
	var fV, fW, fX, fY, fZ, cH, f0, f1, aJ, cI, f2, bp, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, cJ, gb, gc, bq, gd, cK, ge, gf, br, gg, gh, gi int32
	var gj, gk, gl, cL, gm, gn, gp, cM, gq, aK, gr, bs, bt, bu, bv, gs int32
	var aL, gt, gu, gv, gw, gx, aM, gy, gz, gA, gB, H, cN, cO, bw, gC int32
	var gD, gE, gF, gG, gH, gI, bx, gJ, gK, cP, cQ, aN, by, gL, cR, bz int32
	var gM, cS, gN, gO, bA, gP, cT, gQ, gR, gS, gT, cU, aO, bB, bC, gU int32
	var gV, cV, gW, bD, gX, gY, cW, cX, cY, cZ, gZ, g0, g1, g2, g3, g4 int32
	var aP, g5, g6, g7, c0, g8, c1, c, aQ, aR, i, g9, aS, ha, hb, c2 int32
	var hc, c3, c4, c5, c6, B, A, C, N, O, bE, bF, bG, G, ai, aj int32
	var hd, aT, he, hf, hg, hh, hi, bH, hj, hk, hl, D, c7, c8, hm, hn int32
	var ho, hp, hq, hr, hs, c9, ht, da, aU, bI, db, hu, dc, dd, bJ, aV int32
	var hv, de, bK, hw, df, hx, hy, bL, hz, hA, hB, hC, dg, dh, ak, bM int32
	var hD, di, hE, bN, dj, hF, hG, hH, hI, hJ, hK, hL, hM, hN, bO, hO int32
	var hP, hQ, ax, hR, bP, hS, dk, dl, U, E, aW, hT, dm, bQ, hU, hV int32
	var dn, hW, do, hX, hY, dp, ay, bR, hZ, aX, h0, h1, h2, h3, h4, bS int32
	var h5, h6, h7, F, dq, dr, h8, h9, ia, ib, ic, id, ie, ds, ig, dt int32
	var aY, bT, du, ih, dv, dw, bU, aZ, ii, dx, bV, ij, dy, ik, il, bW int32
	var im, in, io, ip, dz, dA, al, bX, iq, dB, ir, bY, dC, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, bZ, iB, iC, iD, az, iE, I, iF, dD, a0 int32
	var J, a1, P, K, iG, iH, iI, Q, iJ, dE, a2, iK, iL, a3, a4, iM int32
	var iN, iO, dF, iP, dG, iQ, dH, dI, dJ, dK, am, iR, iS, iT, V, aA int32
	var iU, iV, iW, iX, iY, an, iZ, b0, dL, dM, dN, dO, dP, i0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, i1, i2, a5, i3, i4, i5, dQ, dR, dS, dT int32
	var b9, dU, dV, dW, dX, i6, i7, i8, i9, ja, jb, jc, jd, ca, je, jf int32
	var jg, jh, ji, jj, jk, jl, dY, jm, jn, jo, jp, jq, jr, js, dZ, jt int32
	var ju, jv, jw, jx, jy, jz, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, jA, jB, jC, jD, jE, jF, f, jG, jH, jI int32
	z = 0
	d0 = m.G1
	if d0 == 2 {
		goto o
	}
	d = l0
	W = l1
	R = l2
	aB = l3
	a6 = l4
	cb = z
	cc = z
	X = z
	Y = z
	a7 = z
	a8 = z
	Z = z
	aa = z
	ab = z
	ac = z
	ad = z
p:
	el = m.G1
	if el == 2 {
		goto q
	}
	g = z
r:
	es = m.G1
	if es == 0 {
		goto s
	}
	S = cb
	h = cc
t:
	eu = m.G1
	if eu == 0 {
		goto u
	}
	a9 = aB
	ae = a7
	T = a8
v:
	ew = m.G1
	cf = 0
	if base.B2i32(ew == cf)|base.B2i32(g == cf) != 0 {
		goto w
	}
	ah = a9
x:
	fi = m.G1
	if fi|T == 0 {
		goto y
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	bl = S
A:
	fT = m.G1
	if fT == 0 {
		c = ah
		aQ = bl
		aR = ae
		i = T
		goto f
	}
	L = ah
	bm = bl
	bn = ae
	bo = T
B:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aK = bo
D:
	gr = m.G1
	if gr == 0 {
		goto E
	}
	bu = bm
	bv = bn
F:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	c1 = bv
H:
	c = L
	aQ = bu
	aR = c1
	i = aK
f:
	g9 = m.G1
	if g9 == 0 {
		goto I
	}
	c5 = aQ
	c6 = X
	B = Z
	A = ab
	C = ac
J:
	N = W
	O = R
	bE = c5
	bF = c6
	bG = Y
	G = aR
	ai = aa
	aj = ad
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bP = bE
M:
	hS = m.G1
	if hS == 0 {
		goto N
	}
	U = bP
	E = bF
	aW = bG
O:
	hT = m.G1
	if hT == 0 {
		goto P
	}
	bQ = aW
Q:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dn = bQ
T:
	hW = m.G1
	if hW == 0 {
		goto U
	}
	ay = U
	bR = dn
V:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	I = ai
X:
	iF = m.G1
	if iF == 0 {
		goto Y
	}
	a0 = N
	J = O
	a1 = ay
	P = bR
	K = aj
Z:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	Q = a1
ab:
	iJ = m.G1
	if iJ == 0 {
		goto ac
	}
	a2 = a0
ad:
	iK = m.G1
	if iK == 0 {
		goto ae
	}
	a3 = a2
	a4 = G
af:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
	dF = a3
ah:
	iP = m.G1
	if iP == 0 {
		goto ai
	}
	dI = dF
	dJ = a4
aj:
	dK = dI
	am = dJ
ak:
	iR = m.G1
	if iR == 0 {
		goto al
	}
	V = dK
	aA = E
am:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	an = aA
aq:
	iZ = m.G1
	if iZ == 0 {
		goto ar
	}
	dN = J
	dO = Q
	dP = P
as:
	i0 = m.G1
	if i0 == 0 {
		goto at
	}
	b1 = V
	b2 = dN
	b3 = dO
	b4 = an
	b5 = dP
	b6 = am
	b7 = I
	b8 = K
au:
	i1 = m.G1
	if i1 == 0 {
		goto av
	}
	a5 = d
aw:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 11) != 0 {
		goto ax
	}
ay:
	i5 = m.G1
	if i5 == 0 {
		goto az
	}
	dQ = a5
	dR = b1
	dS = b2
	dT = b3
	b9 = b4
	dU = b5
	dV = b6
	dW = b7
	dX = b8
aA:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 12) != 0 {
		goto aB
	}
aC:
	jz = m.G1
	if jz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + -64
	d4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = d5
	W = ek
	R = d6
	aB = d7
	a6 = d8
	cb = d9
	cc = ea
	X = eb
	Y = ec
	a7 = ed
	a8 = ee
	Z = ef
	aa = ei
	ab = eg
	ac = eh
	ad = ej
	goto p
a:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = y
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = x
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - -64
	m.StepsLeft = b
	return 0
q:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	g = er
	goto r
s:
	et = m.G0
	cd = et - 16
	m.G0 = cd
	S = base.B2i32(aB != 2)
	h = cd
	goto t
u:
	if S != 0 {
		L = aB
		bm = S
		bn = a7
		bo = a8
		goto B
	}
	ce = d + 104
	ev = *(*int32)(unsafe.Add(a, uint32(ce)))
	a9 = ce
	ae = 1048576
	T = ev
	goto v
w:
	ao = 0
	ex = m.G1
	if ex == 2 {
		goto aE
	}
	aC = R
	cg = ao
	ch = ao
	ci = ao
	cj = ao
aF:
	eH = m.G1
	if eH == 2 {
		goto aG
	}
	aD = ao
aH:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	aq = cg
	ar = ch
	as = ci
	aE = cj
aJ:
	eS = m.G1
	if eS == 0 {
		goto aK
	}
	aF = aC
aL:
	eT = m.G1
	co = 0
	if base.B2i32(eT == co)|base.B2i32(aD == co) != 0 {
		goto aM
	}
	at = aq
aN:
	eW = m.G1
	if eW == 0 {
		goto aO
	}
	af = aF
	cq = at
aP:
	eX = m.G1
	if eX == 0 {
		goto aQ
	}
	aG = cq
aR:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aD == 1) != 0 {
		goto aS
	}
	ag = aG
aT:
	e1 = m.G1
	if e1 == 0 {
		goto aU
	}
	bb = ar
aV:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aD == 2) != 0 {
		goto aW
	}
	bc = af
aX:
	e5 = m.G1
	if e5 == 0 {
		goto aY
	}
aZ:
	ct = ag
a0:
	e7 = m.G1
	if e7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fh = m.G1
	if fh == 1 {
		j = d
		k = W
		l = R
		n = a9
		o = S
		p = X
		q = Y
		r = ae
		s = T
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 0
		goto a
	}
	ah = cu
	goto x
aE:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 20
	eB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aC = eC
	cg = eG
	ch = eD
	ci = eE
	cj = eF
	goto aF
g:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bg
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = aE
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	cu = 0
	goto i
aG:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aD = eN
	goto aH
aI:
	eP = m.G0
	ck = eP - 16
	m.G0 = ck
	cl = aC + 17
	cm = 24
	if uint32(cm) < uint32(cl) {
		goto a2
	}
	ba = cm
a3:
	m.StepsLeft = b - 1
	eQ = Fn5818(m, ba)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = base.B2i32(eQ == 0)
	ar = ba
	as = ck
	aE = eR
	goto aJ
a2:
	ba = cl
	goto a3
aK:
	if aq != 0 {
		af = aC
		cq = aq
		goto aP
	}
	m.StepsLeft = b - 1
	cn = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cn
	aF = cn
	goto aL
aM:
	m.StepsLeft = b - 1
	eU = Fn5664(m, aF, aE, 5, ar)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bd = aF
		be = aq
		bf = ar
		bg = 0
		goto g
	}
	at = eU
	goto aN
aO:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(at+16))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(at+12))) = cp
	ct = at
	goto a0
aQ:
	m.StepsLeft = b - 1
	cr = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cr
	aG = cr
	goto aR
aS:
	m.StepsLeft = b - 1
	eZ = Fn5664(m, aG, aE, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cs = 1
	e0 = m.G1
	if e0 == cs {
		bd = af
		be = aG
		bf = ar
		bg = cs
		goto g
	}
	ag = eZ
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ag+20))) = af
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = 0
	bb = ag + 16
	goto aV
aW:
	aH = 1
	m.StepsLeft = b - 1
	e3 = Fn5866(m, aH, af, aH, aH)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == aH {
		bd = af
		be = ag
		bf = bb
		bg = 2
		goto g
	}
	bc = e3
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(e6)
	goto aZ
a1:
	m.G0 = as + 16
	cu = ct
	goto i
y:
	c = ah
	aQ = S
	aR = ae
	i = 0
	goto f
z:
	fk = m.G1
	if fk == 2 {
		goto a4
	}
	av = ah
	aw = T
a5:
	fr = m.G1
	if fr == 2 {
		goto a6
	}
	bh = 0
a7:
	fy = m.G1
	if aw != 0 {
		goto a8
	}
	cw = 1
a9:
	if cw != 0 {
		goto ba
	}
	aI = av
bb:
	fD = m.G1
	if fD == 0 {
		goto bc
	}
	bj = aw
bd:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(bh == 1) != 0 {
		goto be
	}
	cA = aI
bf:
	fI = m.G1
	if fI == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = 1
	fS = m.G1
	if fS == cF {
		j = d
		k = W
		l = R
		n = ah
		o = S
		p = X
		q = Y
		r = ae
		s = T
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = cF
		goto a
	}
	bl = bk
	goto A
a4:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(cv)))
	fq = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	av = fp
	aw = fq
	goto a5
j:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cD
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	bk = 0
	goto h
a6:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bh = fx
	goto a7
a8:
	cw = fy
	goto a9
ba:
	fz = m.G1
	cx = 0
	if base.B2i32(fz == cx)|base.B2i32(bh == cx) != 0 {
		goto bh
	}
	bi = av
bi:
	fC = m.G1
	if fC == 0 {
		goto bj
	}
	aI = bi
	goto bb
bh:
	cy = 0
	m.StepsLeft = b - 1
	fA = Fn4656(m, av, cy)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cB = av
		cC = aw
		cD = cy
		goto j
	}
	bi = fA
	goto bi
bj:
	bk = bi
	goto h
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(aw+68)))
	bj = fE & 16777215
	goto bd
be:
	m.StepsLeft = b - 1
	fG = Fn4656(m, aI, bj)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fH = m.G1
	if fH == cz {
		cB = aI
		cC = bj
		cD = cz
		goto j
	}
	cA = fG
	goto bf
bg:
	bk = cA
	goto h
C:
	cG = 0
	fV = m.G1
	if fV == 2 {
		goto bk
	}
	aJ = L
	cI = cG
bl:
	f2 = m.G1
	if f2 != 0 {
		goto bm
	}
	bp = 0
bn:
	f3 = m.G1
	f4 = m.G1
	if f4 == 2 {
		goto bo
	}
	cJ = cG
bp:
	if base.B2i32(f3 == 0)|base.B2i32(cJ == 0) != 0 {
		goto bq
	}
	bq = aJ
br:
	gd = m.G1
	if gd == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gq = m.G1
	if gq == 1 {
		j = d
		k = W
		l = R
		n = L
		o = bm
		p = X
		q = Y
		r = bn
		s = bo
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 2
		goto a
	}
	aK = cM
	goto D
bt:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bp
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	cM = 0
	goto k
bk:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 8
	fZ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aJ = f0
	cI = f1
	goto bl
bm:
	bp = cI
	goto bn
bo:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cJ = ga
	goto bp
bq:
	m.StepsLeft = b - 1
	gb = Fn4623(m, aJ)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bt
	}
	bq = gb
	goto br
bs:
	if bq < 0 {
		br = bp
		goto l
	}
	cK = bq & 16777215
	ge = *(*int32)(unsafe.Add(a, _consts[77]))
	if ge <= cK {
		br = 0
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cK<<4)+uint32(_consts[78])))
	br = gf
l:
	cM = br
	goto k
E:
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = bs & 3145728
	if bt != 0 {
		c = L
		aQ = bs
		aR = bt
		i = aK
		goto f
	}
	bu = bs
	bv = bt
	goto F
G:
	aL = 0
	gt = m.G1
	if gt == 2 {
		goto bu
	}
	H = L
	cN = aL
	cO = aL
	bw = aL
bv:
	gC = m.G1
	if gC == 2 {
		goto bw
	}
	bx = aL
bx:
	gJ = m.G1
	if gJ == 0 {
		goto by
	}
	aN = cN
	by = cO
bz:
	gL = m.G1
	if aN != 0 {
		goto bA
	}
	cR = 1
bB:
	bz = 0
	gM = m.G1
	if base.B2i32(gM == bz)|base.B2i32(bx == bz) != 0 {
		goto bC
	}
	cS = bz
bD:
	if cS != 0 {
		goto bE
	}
	bA = by
bF:
	gP = m.G1
	if gP == 0 {
		goto bG
	}
	aO = aN
	bB = bA
	bC = bw
bH:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bx == 1) != 0 {
		goto bI
	}
	bD = aO
bJ:
	gX = m.G1
	if gX == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g8 = m.G1
	if g8 == 1 {
		j = d
		k = W
		l = R
		n = L
		o = bu
		p = X
		q = Y
		r = bv
		s = aK
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 3
		goto a
	}
	c1 = c0
	goto H
bu:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	gz = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	H = gy
	cN = gB
	cO = gz
	bw = gA
	goto bv
n:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cZ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = H
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cY
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	c0 = 0
	goto m
bw:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bx = gI
	goto bx
by:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	cP = 127
	cQ = int32(uint32(gK)>>22) & cP
	aN = base.B2i32(cQ != cP)
	by = cQ
	goto bz
bA:
	cR = gL
	goto bB
bC:
	cS = cR
	goto bD
bE:
	m.StepsLeft = b - 1
	gN = Fn4623(m, H)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cW = aN
		cX = by
		cY = bw
		cZ = 0
		goto n
	}
	bA = gN
	goto bF
bG:
	cT = H + 16
	m.StepsLeft = b - 1
	gQ = Fn4630(m, bA)
	a = m.M
	b = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gS&32 != 0 {
		goto bL
	}
	cU = cT
bM:
	aO = cU
	bB = gQ
	bC = gR
	goto bH
bL:
	gT = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = gT
	goto bM
bI:
	m.StepsLeft = b - 1
	gV = Fn9573(m, aO, bC, bB)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gW = m.G1
	if gW == cV {
		cW = aO
		cX = bB
		cY = bC
		cZ = cV
		goto n
	}
	bD = gV
	goto bJ
bK:
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gY&-3145729 | bD
	c0 = bD
	goto m
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d+68)))
	ha = base.B2i32(aS == 0)
	if aS == 0 {
		goto bN
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aS)))
	c2 = hb + 40
	hc = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2
	c4 = hc
bO:
	c5 = c3
	c6 = aS
	B = c4
	A = c + 16
	C = c + 12
	goto J
bN:
	c3 = ha
	c4 = 1
	goto bO
L:
	aT = 0
	he = m.G1
	if he == 2 {
		goto bP
	}
	D = c
	c7 = aT
	c8 = aT
bQ:
	hm = m.G1
	if hm == 2 {
		goto bR
	}
	c9 = aT
bS:
	ht = m.G1
	if ht == 0 {
		goto bT
	}
	aU = c7
	bI = c8
	db = aT
bU:
	hu = m.G1
	if hu == 0 {
		goto bV
	}
	bJ = aU
	aV = bI
bW:
	hv = m.G1
	if aV != 0 {
		goto bX
	}
	de = 1
bY:
	bK = 0
	hw = m.G1
	if base.B2i32(hw == bK)|base.B2i32(c9 == bK) != 0 {
		goto bZ
	}
	df = bK
b0:
	if df != 0 {
		goto b1
	}
	bL = bJ
b2:
	hz = m.G1
	if hz == 0 {
		goto b3
	}
	dg = bL
	dh = aV
b4:
	ak = dg
	bM = dh
b5:
	hD = m.G1
	if hD == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hR = m.G1
	if hR == 1 {
		j = d
		k = N
		l = O
		n = c
		o = bE
		p = bF
		q = bG
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 4
		goto a
	}
	bP = ax
	goto M
bP:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bH)))
	hk = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	D = hj
	c7 = hk
	c8 = hl
	goto bQ
b7:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = D
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = aV
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	ax = 0
	goto b
bR:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	c9 = hs
	goto bS
bT:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = da
	bI = -17
	db = base.B2i32(uint32(da&532676608) < 12582912)
	goto bU
bV:
	if db != 0 {
		ak = aU
		bM = bI
		goto b5
	}
	dc = 127
	dd = int32(uint32(aU)>>22) & dc
	bJ = dd
	aV = base.B2i32(dd != dc)
	goto bW
bX:
	de = hv
	goto bY
bZ:
	df = de
	goto b0
b1:
	m.StepsLeft = b - 1
	hx = Fn4623(m, D)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto b7
	}
	bL = hx
	goto b2
b3:
	m.StepsLeft = b - 1
	hA = Fn4630(m, bL)
	a = m.M
	b = m.StepsLeft
	hB = *(*int32)(unsafe.Add(a, uint32(hA+12)))
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	dg = hC
	dh = -16 - hB
	goto b4
b6:
	if ak&8192 == 0 {
		goto b8
	}
	if ak&1073745920 != 0 {
		goto b9
	}
	hH = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ax = hH
	goto b
b8:
	if D == 0 {
		goto d
	}
	if D&3 != 0 {
		goto d
	}
	if ak&31 != 26 {
		goto d
	}
	if ak&118810 == 53274 {
		goto d
	}
	if ak&131072 != 0 {
		goto ca
	}
	di = 1610612736
cb:
	bN = di
cc:
	dj = 66584576
	if bN&dj != dj {
		goto cd
	}
	m.StepsLeft = b - 1
	hF = Fn5660(m, D)
	a = m.M
	b = m.StepsLeft
	ax = hF + bM
	goto b
d:
	hE = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bN = hE
	goto cc
ca:
	di = 1879048193
	goto cb
cd:
	ax = bM + (int32(uint32(bN)>>17)&508 + 12)
	goto b
b9:
	hG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ax = hG
	goto b
N:
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	dl = O + B
	U = dl
	E = dk
	aW = base.B2i32(uint32(dl) <= uint32(bP-dk))
	goto O
P:
	if aW != 0 {
		dn = aW
		goto T
	}
	dm = base.B2i32(U+E < 0)
	if U+E < 0 {
		b1 = N
		b2 = O
		b3 = U
		b4 = E
		b5 = dm
		b6 = G
		b7 = ai
		b8 = aj
		goto au
	}
	bQ = dm
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9653(m, c, U)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = d
		k = N
		l = O
		n = c
		o = U
		p = E
		q = bQ
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 5
		goto a
	}
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hX = base.B2i32(do&32 == 0)
	if do&32 == 0 {
		goto ce
	}
	hY = *(*int32)(unsafe.Add(a, uint32(A)))
	dp = hY
cf:
	ay = dp
	bR = hX
	goto V
ce:
	dp = A
	goto cf
W:
	aX = 0
	h0 = m.G1
	if h0 == 2 {
		goto cg
	}
	F = c
	dq = aX
	dr = aX
ch:
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	ds = aX
cj:
	ig = m.G1
	if ig == 0 {
		goto ck
	}
	aY = dq
	bT = dr
	du = aX
cl:
	ih = m.G1
	if ih == 0 {
		goto cm
	}
	bU = aY
	aZ = bT
cn:
	ii = m.G1
	if aZ != 0 {
		goto co
	}
	dx = 1
cp:
	bV = 0
	ij = m.G1
	if base.B2i32(ij == bV)|base.B2i32(ds == bV) != 0 {
		goto cq
	}
	dy = bV
cr:
	if dy != 0 {
		goto cs
	}
	bW = bU
ct:
	im = m.G1
	if im == 0 {
		goto cu
	}
	dz = bW
	dA = aZ
cv:
	al = dz
	bX = dA
cw:
	iq = m.G1
	if iq == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iE = m.G1
	if iE == 1 {
		j = d
		k = N
		l = O
		n = c
		o = ay
		p = E
		q = bR
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 6
		goto a
	}
	I = az
	goto X
cg:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	F = h5
	dq = h6
	dr = h7
	goto ch
cy:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = F
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aZ
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	az = 0
	goto c
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ds = ie
	goto cj
ck:
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	aY = dt
	bT = -17
	du = base.B2i32(uint32(dt&532676608) < 12582912)
	goto cl
cm:
	if du != 0 {
		al = aY
		bX = bT
		goto cw
	}
	dv = 127
	dw = int32(uint32(aY)>>22) & dv
	bU = dw
	aZ = base.B2i32(dw != dv)
	goto cn
co:
	dx = ii
	goto cp
cq:
	dy = dx
	goto cr
cs:
	m.StepsLeft = b - 1
	ik = Fn4623(m, F)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		goto cy
	}
	bW = ik
	goto ct
cu:
	m.StepsLeft = b - 1
	in = Fn4630(m, bW)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(in+12)))
	ip = *(*int32)(unsafe.Add(a, uint32(F)))
	dz = ip
	dA = -16 - io
	goto cv
cx:
	if al&8192 == 0 {
		goto cz
	}
	if al&1073745920 != 0 {
		goto cA
	}
	iu = *(*int32)(unsafe.Add(a, uint32(F+20)))
	az = iu
	goto c
cz:
	if F == 0 {
		goto e
	}
	if F&3 != 0 {
		goto e
	}
	if al&31 != 26 {
		goto e
	}
	if al&118810 == 53274 {
		goto e
	}
	if al&131072 != 0 {
		goto cB
	}
	dB = 1610612736
cC:
	bY = dB
cD:
	dC = 66584576
	if bY&dC != dC {
		goto cE
	}
	m.StepsLeft = b - 1
	is = Fn5660(m, F)
	a = m.M
	b = m.StepsLeft
	az = is + bX
	goto c
e:
	ir = *(*int32)(unsafe.Add(a, uint32(F+8)))
	bY = ir
	goto cD
cB:
	dB = 1879048193
	goto cC
cE:
	az = bX + (int32(uint32(bY)>>17)&508 + 12)
	goto c
cA:
	it = *(*int32)(unsafe.Add(a, uint32(F+12)))
	az = it
	goto c
Y:
	dD = ay + E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dD
	a0 = h + 8
	J = N + O
	a1 = ay + I
	P = dD
	K = h + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	iH = Fn10540(m, d, K, J, a0, a1, a6)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		j = d
		k = a0
		l = J
		n = c
		o = a1
		p = E
		q = P
		r = G
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 7
		goto a
	}
	Q = iH
	goto ab
ac:
	dE = 1
	a2 = base.B2i32(uint32(dE) < uint32(base.I32_rotl(G, int32(12))-dE))
	goto ad
ae:
	if a2 != 0 {
		dK = a2
		am = G
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	iL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = iL
	a4 = h + 4
	goto af
ag:
	m.StepsLeft = b - 1
	iN = Fn9571(m, P, a3, i, a4)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		j = d
		k = a3
		l = J
		n = c
		o = Q
		p = E
		q = P
		r = a4
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 8
		goto a
	}
	dF = iN
	goto ah
ai:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = dG | iQ&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	dI = dH
	dJ = dG
	goto aj
al:
	iS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = iT
	aA = iS + (E - P)
	goto am
an:
	m.StepsLeft = b - 1
	Fn9595(m, c, aA)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		j = d
		k = V
		l = J
		n = c
		o = Q
		p = aA
		q = P
		r = am
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 9
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	iX = Fn10552(m, d)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = d
		k = V
		l = J
		n = c
		o = Q
		p = aA
		q = P
		r = am
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 10
		goto a
	}
	an = iX
	goto aq
ar:
	b0 = base.B2i32(an != 2)
	if an != 2 {
		dQ = d
		dR = V
		dS = J
		dT = Q
		b9 = an
		dU = b0
		dV = am
		dW = I
		dX = K
		goto aA
	}
	dL = J - V
	dM = base.B2i32(Q == 2)
	if Q == 2 {
		N = V
		O = dL
		bE = dM
		bF = an
		bG = b0
		G = am
		ai = I
		aj = K
		goto K
	}
	dN = dL
	dO = dM
	dP = b0
	goto as
at:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
av:
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = i2
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, a5, 25250160, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		j = a5
		k = b1
		l = b2
		n = c
		o = b3
		p = b4
		q = b5
		r = b6
		s = i
		t = B
		u = b7
		v = A
		w = C
		x = b8
		y = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	i7 = m.G1
	if i7 == 2 {
		goto cF
	}
	ca = b9
cG:
	je = m.G1
	jf = m.G1
	if jf == 2 {
		goto cH
	}
	dY = 0
cI:
	if base.B2i32(je == 0)|base.B2i32(dY == 0) != 0 {
		goto cJ
	}
cK:
	jn = m.G1
	if jn == 0 {
		goto cL
	}
cM:
	jy = m.G1
	if jy == 1 {
		j = dQ
		k = dR
		l = dS
		n = c
		o = dT
		p = b9
		q = dU
		r = dV
		s = i
		t = B
		u = dW
		v = A
		w = C
		x = dX
		y = 12
		goto a
	}
	goto aC
cF:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	ca = jd
	goto cG
cN:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dZ
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ca
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + dZ
	goto cM
cH:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	dY = jl
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5297(m, ca, 6, 10)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, b1, b2, b3, b4, b5, f, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, D, c, X, g, l, aV, aW, Y, aX, O, H, ch, ci, cj int32
	var ck, cl, cm, cn, i, co, cp, aY, cq, ay, cr, aZ, cs, Z, j, k int32
	var ct, az, a0, aA, cu, a1, aB, cv, cw, cx, cy, cz, a2, cA, cB, a3 int32
	var a4, cC, cD, cE, cF, cG, cH, cI, a5, cJ, cK, a6, cL, aa, ab, cM int32
	var cN, a7, ac, cO, a8, cP, cQ, a9, aC, cR, cS, cT, cU, cV, cW, cX int32
	var ba, cY, cZ, c0, bb, c1, n, c2, c3, bc, c4, bd, K, ad, c5, aD int32
	var c6, ae, P, Q, c7, c8, be, c9, af, da, db, bf, L, ag, ah, ai int32
	var bg, dc, bh, aE, o, p, q, aj, dd, bi, R, S, de, bj, df, dg int32
	var dh, d, di, dj, aF, bk, bl, dk, bm, dl, ak, T, aG, dm, dn, al int32
	var do, dp, dq, bn, bo, dr, ds, aH, dt, aI, am, an, du, dv, bp, dw int32
	var bq, dx, r, ao, s, dy, br, bs, bt, aJ, dz, bu, dA, dB, dC, dD int32
	var dE, bv, dF, dG, ap, bw, dH, dI, dJ, dK, dL, dM, dN, aK, dO, dP int32
	var U, dQ, bx, dR, by, dS, dT, aL, dU, aM, dV, dW, bz, dX, bA, dY int32
	var bB, bC, dZ, d0, d1, d2, d3, d4, bD, d5, d6, d7, bE, d8, bF, aq int32
	var e, d9, ea, bG, bH, bI, aN, eb, ec, ed, ar, ee, bJ, bK, N, E int32
	var F, ef, bL, bM, as, at, eg, eh, ei, aO, ej, t, V, I, W, J int32
	var ek, el, em, en, eo, au, av, aw, ep, eq, er, bN, aP, bO, bP, bQ int32
	var bR, es, bS, bT, aQ, bU, aR, et, aS, eu, ev, ew, ex, ey, bV, ez int32
	var eA, bW, bX, eB, eC, eD, eE, eF, eG, eH, bY, eI, eJ, ax, eK, eL int32
	var aT, aU, eM, bZ, eN, eO, eP, eQ, eR, eS, eT, eU, b0, eV, eW, eX int32
	var eY, eZ, u, v, w, x, y, z, A, B, C, e0, e1, e2, e3, e4 int32
	var e5, h, e6, e7, e8 int32
	G = 0
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	D = l0
	c = l1
	X = l2
	g = l3
	l = l4
	aV = G
	aW = G
	Y = G
	aX = G
	O = G
	H = G
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	i = G
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	Z = aV
	j = aW
	k = aX
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aA = Z
s:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(i == a1) != 0 {
		goto t
	}
	n = Y
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	K = aA
	ad = O
w:
	c5 = m.G1
	if c5 == 0 {
		goto x
	}
	ae = n
	P = ad
	Q = H
y:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	af = ae
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	bf = K
C:
	L = bf
	ag = af
	ah = P
	ai = Q
d:
	if L != 0 {
		goto D
	}
	bg = g + 16
E:
	dc = m.G1
	if dc != 0 {
		goto F
	}
	bh = bg
G:
	aE = L
	o = ag
	p = ah
	q = ai
	aj = bh
f:
	dd = m.G1
	if dd == 0 {
		goto H
	}
	R = aj
	S = aE
I:
	de = m.G1
	if S != 0 {
		goto J
	}
	bj = 1
K:
	if bj == 0 {
		t = c
		V = R
		I = l
		W = S
		J = j
		goto c
	}
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	d = R
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	ak = l
	T = S
	aG = j
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	al = ak
Q:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	bn = al
S:
	bo = bn
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	am = bo
	an = aG
V:
	du = m.G1
	if du == 0 {
		goto W
	}
	r = am
	ao = T
	s = an
X:
	dy = m.G1
	if dy == 0 {
		goto Y
	}
	aJ = ao
Z:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	bF = s
ab:
	aq = aJ
	e = bF
e:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	aN = aq
ad:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	ar = aN
af:
	ee = m.G1
	if ee == 0 {
		goto ag
	}
	bK = ar
ah:
	N = r
	E = bK
	F = e
b:
	ef = m.G1
	if ef == 0 {
		goto ai
	}
	as = d
	at = N
aj:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
	aO = c
al:
	ej = m.G1
	if ej == 0 {
		aP = aO
		bO = as
		bP = at
		bQ = E
		bR = F
		goto am
	}
	t = aO
	V = as
	I = at
	W = E
	J = F
c:
	ek = m.G1
	if ek == 0 {
		goto an
	}
	au = t
	av = V
	aw = W
ao:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	bN = au
aq:
	aP = bN
	bO = av
	bP = I
	bQ = aw
	bR = J
am:
	es = m.G1
	if es == 0 {
		goto ar
	}
	bS = aP
	bT = bO
	aQ = bP
	bU = bQ
	aR = bR
as:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 8) != 0 {
		goto at
	}
au:
	eZ = m.G1
	if eZ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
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
	ce = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = b6
	c = cg
	X = b7
	g = b8
	l = b9
	aV = ca
	aW = cb
	Y = cc
	aX = cd
	O = ce
	H = cf
	goto m
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = C
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = B
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 44
	m.StepsLeft = b
	return 0
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	i = cn
	goto o
p:
	cp = m.G0
	aY = cp - 32
	m.G0 = aY
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ay&1 != 0 {
		goto aw
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	aZ = cr
ax:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	Z = base.B2i32(cs&1 == 0)
	j = aZ
	k = aY
	goto q
aw:
	aZ = int32(uint32(ay) >> 17)
	goto ax
r:
	if Z == 0 {
		goto ay
	}
	a0 = Z
az:
	aE = a0
	o = Y
	p = O
	q = H
	aj = g + 16
	goto f
aA:
	aA = az
	goto s
ay:
	az = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if az != 0 {
		goto aA
	}
	a0 = az
	goto az
t:
	aB = 0
	cv = m.G1
	if cv == 2 {
		goto aB
	}
	a3 = aB
	a4 = aB
aC:
	cC = m.G1
	if cC == 2 {
		goto aD
	}
	a5 = aB
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	aa = a3
	ab = a4
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	ac = aa
aI:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(a5 == a8) != 0 {
		goto aJ
	}
	a9 = ac
aK:
	aC = a9
g:
	cR = m.G1
	if cR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		u = c
		v = g
		w = l
		x = aA
		y = j
		z = Y
		A = O
		B = H
		C = 0
		goto a
	}
	n = bb
	goto u
aB:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cA
	a4 = cB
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
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	bb = 0
	goto h
aD:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aE
aF:
	cK = m.G0
	a6 = cK - 16
	m.G0 = a6
	cL = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = cL
	ab = a6
	goto aG
aH:
	if aa == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[50]))
	if cN == 0 {
		aC = aa
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	ac = a7
	goto aI
aN:
	aC = 28502544
	goto g
aJ:
	m.StepsLeft = b - 1
	cP = Fn11228(m, ac)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aM
	}
	a9 = cP
	goto aK
aL:
	m.G0 = ab + 16
	bb = aC
	goto h
v:
	if n == 0 {
		goto i
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if c3 != 0 {
		goto i
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if bc == 0 {
		aE = bc
		o = n
		p = O
		q = H
		aj = g + 16
		goto f
	}
i:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bd = 0
	K = bd
	ad = base.B2i32(c4&1 == bd)
	goto w
x:
	if ad != 0 {
		L = K
		ag = n
		ah = ad
		ai = H
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if aD == 0 {
		L = K
		ag = n
		ah = aD
		ai = H
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = c6
	P = aD
	Q = k + 8
	goto y
z:
	m.StepsLeft = b - 1
	c8 = Fn9464(m, P, ae, Q)
	a = m.M
	b = m.StepsLeft
	be = 1
	c9 = m.G1
	if c9 == be {
		u = c
		v = g
		w = l
		x = K
		y = j
		z = ae
		A = P
		B = Q
		C = be
		goto a
	}
	af = c8
	goto A
B:
	if af == 0 {
		L = K
		ag = af
		ah = P
		ai = Q
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = db
	goto C
D:
	bg = L
	goto E
F:
	bh = g
	goto G
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	R = bi
	S = base.B2i32(bi == 0)
	goto I
J:
	bj = de
	goto K
L:
	m.StepsLeft = b - 1
	dg = Fn10906(m, R, j, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		u = c
		v = R
		w = l
		x = S
		y = j
		z = o
		A = p
		B = q
		C = 2
		goto a
	}
	d = dg
	goto M
N:
	dj = base.B2i32(d == 0)
	if d == 0 {
		t = c
		V = d
		I = l
		W = dj
		J = j
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aF == 0 {
		t = c
		V = d
		I = l
		W = aF
		J = j
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bl = base.B2i32(bk&15 == 7)
	if bk&15 == 7 {
		t = c
		V = d
		I = l
		W = bl
		J = j
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D+20)))
	bm = dk ^ -1
	dl = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ak = base.B2i32(bm&dl == 0)
	T = bl
	aG = bm
	goto O
P:
	if ak != 0 {
		bo = ak
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D+28)))
	al = dn
	goto Q
R:
	m.StepsLeft = b - 1
	dp = Fn10111(m, al, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		u = c
		v = d
		w = al
		x = T
		y = aG
		z = o
		A = p
		B = q
		C = 3
		goto a
	}
	bn = dp
	goto S
U:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if aH&1 != 0 {
		goto aO
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	aI = dt
aP:
	am = base.B2i32(aI&256 == 0)
	an = aI
	goto V
aO:
	aI = int32(uint32(aH) >> 4)
	goto aP
W:
	if am != 0 {
		N = am
		E = T
		F = an
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dw = base.B2i32(bp&15 == 11)
	if bp&15 == 11 {
		N = dw
		E = T
		F = an
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = dx
	ao = base.B2i32(bq == 0)
	s = bq
	goto X
Y:
	if ao != 0 {
		aq = ao
		e = s
		goto e
	}
	br = s & 3
	if br != 0 {
		aq = br
		e = s
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = base.B2i32(bs&8223 != 8195)
	if bs&8223 != 8195 {
		aq = bt
		e = s
		goto e
	}
	aJ = bt
	goto Z
aa:
	bu = 0
	dA = m.G1
	if dA == 2 {
		goto aQ
	}
	ap = s
	bw = bu
aR:
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	aK = bu
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	U = bw
aV:
	dQ = m.G1
	if U != 0 {
		goto aW
	}
	bx = 1
aX:
	if bx != 0 {
		goto aY
	}
	aM = U
aZ:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aK == 1) != 0 {
		goto a0
	}
	bA = ap
a1:
	dY = m.G1
	if dY == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		u = c
		v = d
		w = r
		x = aJ
		y = s
		z = o
		A = p
		B = q
		C = 4
		goto a
	}
	bF = bE
	goto ab
aQ:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bv)))
	dG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ap = dF
	bw = dG
	goto aR
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bC
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	bE = 0
	goto j
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aK = dN
	goto aT
aU:
	dP = *(*int32)(unsafe.Add(a, _consts[83]))
	U = dP
	goto aV
aW:
	bx = dQ
	goto aX
aY:
	dR = m.G1
	by = 0
	if base.B2i32(dR == by)|base.B2i32(aK == by) != 0 {
		goto a3
	}
	aL = U
a4:
	dU = m.G1
	if dU == 0 {
		goto a5
	}
a6:
	aM = aL
	goto aZ
a3:
	m.StepsLeft = b - 1
	dS = Fn10027(m, 25303204, 17)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bB = U
		bC = 0
		goto k
	}
	aL = dS
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[83])) = aL
	goto a6
a0:
	m.StepsLeft = b - 1
	dW = Fn10727(m, ap, aM)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dX = m.G1
	if dX == bz {
		bB = aM
		bC = bz
		goto k
	}
	bA = dW
	goto a1
a2:
	bE = bA
	goto j
ac:
	ea = base.B2i32(e == 0)
	if e == 0 {
		N = r
		E = ea
		F = e
		goto b
	}
	bG = e & 3
	if bG != 0 {
		N = r
		E = bG
		F = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = base.B2i32(bH&31 != 2)
	if bH&31 != 2 {
		N = r
		E = bI
		F = e
		goto b
	}
	aN = bI
	goto ad
ae:
	m.StepsLeft = b - 1
	ec = Fn7675(m, r, e)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		u = c
		v = d
		w = r
		x = aN
		y = e
		z = o
		A = p
		B = q
		C = 5
		goto a
	}
	ar = ec
	goto af
ag:
	bJ = base.B2i32(ar == 0)
	if ar == 0 {
		bS = c
		bT = d
		aQ = r
		bU = bJ
		aR = e
		goto as
	}
	bK = bJ
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 5023
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42962300954
	bL = c + 4
	bM = k + 8
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	as = bL
	at = bM
	goto aj
ak:
	m.StepsLeft = b - 1
	eh = Fn11020(m, D, c, X)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		u = c
		v = as
		w = at
		x = E
		y = F
		z = o
		A = p
		B = q
		C = 6
		goto a
	}
	aO = eh
	goto al
an:
	el = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(D+80))) = el
	em = *(*int32)(unsafe.Add(a, uint32(t+12)))
	en = *(*int32)(unsafe.Add(a, uint32(t+16)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(t+20))))
	au = eo
	av = em
	aw = en
	goto ao
ap:
	m.StepsLeft = b - 1
	eq = Fn11018(m, D, av, J, aw, X, I, au)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		u = au
		v = av
		w = I
		x = aw
		y = J
		z = o
		A = p
		B = q
		C = 7
		goto a
	}
	bN = eq
	goto aq
ar:
	m.G0 = k + 32
	m.StepsLeft = b
	return aP
at:
	aS = 0
	eu = m.G1
	if eu == 2 {
		goto a7
	}
	bW = aS
	bX = aS
a8:
	eB = m.G1
	if eB == 2 {
		goto a9
	}
	bY = aS
ba:
	eI = m.G1
	if eI == 0 {
		goto bb
	}
	aT = bW
	aU = bX
bc:
	eM = m.G1
	bZ = 0
	if base.B2i32(eM == bZ)|base.B2i32(bY == bZ) != 0 {
		goto bd
	}
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
bg:
	eY = m.G1
	if eY == 1 {
		u = bS
		v = bT
		w = aQ
		x = bU
		y = aR
		z = o
		A = p
		B = q
		C = 8
		goto a
	}
	goto au
a7:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 8
	ey = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(bV)))
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = eA
	bX = ez
	goto a8
bh:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aU
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aT
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	goto bg
a9:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bY = eH
	goto ba
bb:
	eJ = m.G0
	ax = eJ - 16
	m.G0 = ax
	eK = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	eL = Fn7656(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ax))) = eL
	aT = eK
	aU = ax
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5099(m, aT, 25367698, aU)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, b4, b5, b6, b7, b8, l, b9, ca, cb, cc, cd, ce, cf, cg, c int32
	var d, a7, w, Y, ay, e, x, ch, ci, cj, ck, cl, cm, cn, y, co int32
	var H, cp, Z, a8, az, q, n, cq, a9, cr, ba, aA, aa, aB, bb, bc int32
	var cs, I, ab, ac, ct, bd, cu, cv, aC, cw, be, bf, bg, bh, aD, bi int32
	var cx, bj, bk, ad, aE, ae, z, cy, J, cz, af, bl, bm, aF, r, A int32
	var s, cA, bn, cB, bo, bp, ag, aG, bq, cC, K, ah, ai, cD, cE, br int32
	var cF, aH, cG, bs, bt, bu, aj, aI, aJ, cH, aK, cI, cJ, bv, ak, aL int32
	var al, B, C, cK, L, cL, am, bw, bx, aM, t, D, u, cM, by, cN int32
	var bz, bA, an, aN, bB, cO, N, ao, ap, cP, cQ, cR, aO, cS, bC, bD int32
	var bE, aq, aP, aQ, cT, ar, bF, bG, cU, cV, cW, aR, as, aS, at, E int32
	var F, cX, au, bH, bI, bJ, aT, v, O, G, cY, bK, cZ, bL, bM, av int32
	var aU, bN, c0, P, aw, ax, c1, c2, c3, aV, c4, bO, aW, bP, bQ, c5 int32
	var Q, aX, aY, c6, c7, c8, c9, bR, aZ, a0, a1, a2, a3, a4, da, bS int32
	var bT, bU, bV, bW, bX, a5, db, f, g, h, i, j, k, dc, bY, dd int32
	var de, df, dg, dh, di, dj, bZ, dk, dl, dm, dn, do, dp, dq, b0, dr int32
	var ds, a6, dt, b1, b2, du, dv, dw, dx, dy, dz, dA, dB, b3, dC, dD int32
	var dE, dF, dG, dH, dI, R, S, T, U, V, W, X, dJ, dK, dL, dM int32
	var dN, dO, o, dP, dQ, dR int32
	_ = du
	p = 0
	b4 = m.G1
	if b4 == 2 {
		goto d
	}
	c = l0
	d = l1
	a7 = p
	w = p
	Y = p
	ay = p
	e = p
	x = p
e:
	ch = m.G1
	if ch == 2 {
		goto f
	}
	y = p
g:
	co = m.G1
	if co != 0 {
		goto h
	}
	H = base.B2i32(127 < uint32(d))
i:
	cp = m.G1
	if cp == 0 {
		goto j
	}
	az = H
	q = Y
	n = ay
k:
	cq = m.G1
	if cq == 0 {
		goto l
	}
	I = az
	ab = w
	ac = x
m:
	ct = m.G1
	bd = 0
	if base.B2i32(ct == bd)|base.B2i32(y == bd) != 0 {
		goto n
	}
	aC = q
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	bf = ac
q:
	bg = I
	bh = ab
	aD = aC
	bi = bf
r:
	cx = m.G1
	if cx == 0 {
		goto s
	}
	bk = bg
	ad = bh
	aE = aD
	ae = n
	z = bi
t:
	cy = m.G1
	if cy != 0 {
		goto u
	}
	J = base.B2i32(2047 < uint32(d))
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	aF = J
	r = ad
	A = aE
	s = ae
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	K = aF
	ah = e
	ai = z
z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(y == 1) != 0 {
		goto A
	}
	aH = r
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	bt = ah
D:
	bu = K
	aj = aH
	aI = bt
	aJ = ai
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	bv = bu
	ak = aj
	aL = A
	al = s
	B = aI
	C = aJ
G:
	cK = m.G1
	if cK != 0 {
		goto H
	}
	L = base.B2i32(65535 < uint32(d))
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	aM = L
	t = ak
	D = aL
	u = al
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	N = aM
	ao = B
	ap = C
M:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(y == 2) != 0 {
		goto N
	}
	aO = t
O:
	cS = m.G1
	if cS == 0 {
		goto P
	}
	bD = ao
Q:
	bE = N
	aq = aO
	aP = bD
	aQ = ap
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	aR = bE
	as = aq
	aS = D
	at = u
	E = aP
	F = aQ
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	aT = aR
	v = as
	O = aS
	G = at
V:
	cY = m.G1
	if cY == 0 {
		goto W
	}
	P = aT
	aw = E
	ax = F
X:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(y == 3) != 0 {
		goto Y
	}
	aV = v
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
ab:
	bO = P
	aW = aV
	bP = aw
	bQ = ax
ac:
	c5 = m.G1
	if c5 == 0 {
		goto ad
	}
	bR = bO
ae:
	aZ = bR
	a0 = aW
	a1 = O
	a2 = G
	a3 = bP
	a4 = bQ
c:
	da = m.G1
	if da != 0 {
		goto af
	}
	bS = 1
ag:
	bT = a0
	bU = a1
	bV = a2
	bW = a3
	bX = a4
	a5 = bS
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	f = a5
	g = bT
	h = bU
	i = bV
	j = bW
	k = bX
a:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(y == 4) != 0 {
		goto aj
	}
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 32
	b8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = b9
	d = cg
	a7 = ca
	w = cb
	Y = cc
	ay = cd
	e = ce
	x = cf
	goto e
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = X
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = W
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
	m.StepsLeft = b
	return 0
f:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	y = cn
	goto g
h:
	H = a7
	goto i
j:
	if H != 0 {
		bk = H
		ad = w
		aE = Y
		ae = ay
		z = x
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == -1 {
		f = H
		g = w
		h = Y
		i = Z
		j = e
		k = x
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = base.B2i32(uint32(a8) <= uint32(Z))
	q = a8
	n = Z
	goto k
l:
	if az == 0 {
		goto am
	}
	ba = 1
	if uint32(q) <= uint32(ba) {
		goto an
	}
	aA = q
ao:
	if n != 0 {
		goto ap
	}
	bb = aA
aq:
	bc = c + 8
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	I = bb
	ab = bc
	ac = cs
	goto m
am:
	a9 = c + 8
	cr = *(*int32)(unsafe.Add(a, uint32(a9)))
	bg = a9
	bh = w
	aD = cr
	bi = x
	goto r
an:
	aA = ba
	goto ao
ap:
	aa = aA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < 0 {
		f = aa
		g = w
		h = q
		i = n
		j = e
		k = x
		goto a
	}
	aB = aa << 1
	if uint32(aB) <= uint32(n) {
		aa = aB
		goto ar
	}
	bb = aB
	goto aq
n:
	m.StepsLeft = b - 1
	cu = Fn5858(m, ac, I, q)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		R = I
		S = ab
		T = q
		U = n
		V = e
		W = ac
		X = 0
		goto b
	}
	aC = cu
	goto o
p:
	be = c + 4
	*(*int32)(unsafe.Add(a, uint32(be))) = I
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC
	bf = be
	goto q
s:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n + bj
	*(*uint8)(unsafe.Add(a, uint32(aD+n))) = uint8(d)
	m.StepsLeft = b
	return bj
u:
	J = bk
	goto v
w:
	if J != 0 {
		bv = J
		ak = ad
		aL = aE
		al = ae
		B = e
		C = z
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967294 <= uint32(af) {
		f = J
		g = ad
		h = af
		i = ae
		j = e
		k = z
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bm = af + 2
	aF = base.B2i32(uint32(bl) < uint32(bm))
	r = bl
	A = af
	s = bm
	goto x
y:
	if aF == 0 {
		goto as
	}
	bo = 1
	if uint32(r) <= uint32(bo) {
		goto at
	}
	bp = r
au:
	ag = bp
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag < 0 {
		f = ag
		g = r
		h = A
		i = s
		j = e
		k = z
		goto a
	}
	aG = ag << 1
	if uint32(aG) < uint32(s) {
		ag = aG
		goto av
	}
	bq = c + 8
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	K = aG
	ah = cC
	ai = bq
	goto z
as:
	bn = c + 8
	cB = *(*int32)(unsafe.Add(a, uint32(bn)))
	bu = bn
	aj = cB
	aI = e
	aJ = z
	goto E
at:
	bp = bo
	goto au
A:
	m.StepsLeft = b - 1
	cE = Fn5858(m, ah, K, r)
	a = m.M
	b = m.StepsLeft
	br = 1
	cF = m.G1
	if cF == br {
		R = K
		S = r
		T = A
		U = s
		V = ah
		W = ai
		X = br
		goto b
	}
	aH = cE
	goto B
C:
	bs = c + 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = K
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH
	bt = bs
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	aK = aj + A
	cI = d&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(cI)
	cJ = int32(uint32(d)>>6) | -64
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cJ)
	aZ = aK
	a0 = aj
	a1 = A
	a2 = s
	a3 = aI
	a4 = aJ
	goto c
H:
	L = bv
	goto I
J:
	if L != 0 {
		aR = L
		as = ak
		aS = aL
		at = al
		E = B
		F = C
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967293 <= uint32(am) {
		f = L
		g = ak
		h = am
		i = al
		j = B
		k = C
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bx = am + 3
	aM = base.B2i32(uint32(bw) < uint32(bx))
	t = bw
	D = am
	u = bx
	goto K
L:
	if aM == 0 {
		goto aw
	}
	bz = 1
	if uint32(t) <= uint32(bz) {
		goto ax
	}
	bA = t
ay:
	an = bA
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an < 0 {
		f = an
		g = t
		h = D
		i = u
		j = B
		k = C
		goto a
	}
	aN = an << 1
	if uint32(aN) < uint32(u) {
		an = aN
		goto az
	}
	bB = c + 8
	cO = *(*int32)(unsafe.Add(a, uint32(bB)))
	N = aN
	ao = cO
	ap = bB
	goto M
aw:
	by = c + 8
	cN = *(*int32)(unsafe.Add(a, uint32(by)))
	bE = by
	aq = cN
	aP = B
	aQ = C
	goto R
ax:
	bA = bz
	goto ay
N:
	m.StepsLeft = b - 1
	cQ = Fn5858(m, ao, N, t)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		R = N
		S = t
		T = D
		U = u
		V = ao
		W = ap
		X = 2
		goto b
	}
	aO = cQ
	goto O
P:
	bC = c + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = N
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO
	bD = bC
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	ar = aq + D
	bF = 63
	bG = -128
	cU = d&bF | bG
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(cU)
	cV = int32(uint32(d)>>6)&bF | bG
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(cV)
	cW = int32(uint32(d)>>12) | -32
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cW)
	aZ = ar
	a0 = aq
	a1 = D
	a2 = u
	a3 = aP
	a4 = aQ
	goto c
U:
	if 1114111 < uint32(d) {
		bT = as
		bU = aS
		bV = at
		bW = E
		bX = F
		a5 = 0
		goto ah
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967292 <= uint32(au) {
		f = aR
		g = as
		h = au
		i = at
		j = E
		k = F
		goto a
	}
	bH = 4
	bI = *(*int32)(unsafe.Add(a, uint32(c+bH)))
	bJ = au + bH
	aT = base.B2i32(uint32(bI) < uint32(bJ))
	v = bI
	O = au
	G = bJ
	goto V
W:
	if aT == 0 {
		goto aA
	}
	bL = 1
	if uint32(v) <= uint32(bL) {
		goto aB
	}
	bM = v
aC:
	av = bM
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av < 0 {
		f = av
		g = v
		h = O
		i = G
		j = E
		k = F
		goto a
	}
	aU = av << 1
	if uint32(aU) < uint32(G) {
		av = aU
		goto aD
	}
	bN = c + 8
	c0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	P = aU
	aw = c0
	ax = bN
	goto X
aA:
	bK = c + 8
	cZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	bO = bK
	aW = cZ
	bP = E
	bQ = F
	goto ac
aB:
	bM = bL
	goto aC
Y:
	m.StepsLeft = b - 1
	c2 = Fn5858(m, aw, P, v)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		R = P
		S = v
		T = O
		U = G
		V = aw
		W = ax
		X = 3
		goto b
	}
	aV = c2
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = P
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	Q = aW + O
	aX = 63
	aY = -128
	c6 = d&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(Q)+3)) = uint8(c6)
	c7 = int32(uint32(d)>>6)&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(c7)
	c8 = int32(uint32(d)>>12)&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(Q)+1)) = uint8(c8)
	c9 = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(c9)
	bR = Q
	goto ae
af:
	bS = aZ
	goto ag
ai:
	m.StepsLeft = b
	return a5
aj:
	bY = 0
	dd = m.G1
	if dd == 2 {
		goto aE
	}
	bZ = bY
aF:
	dk = m.G1
	if dk == 2 {
		goto aG
	}
	b0 = bY
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	a6 = bZ
aJ:
	dt = m.G1
	b1 = 0
	if base.B2i32(dt == b1)|base.B2i32(b0 == b1) != 0 {
		goto aK
	}
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
aN:
	dH = m.G1
	if dH == 1 {
		R = f
		S = g
		T = h
		U = i
		V = j
		W = k
		X = 4
		goto b
	}
	goto ak
aE:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bZ = dj
	goto aF
aO:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + b3
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = a6
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + b3
	goto aN
aG:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	b0 = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, _consts[69]))
	a6 = ds
	goto aJ
aK:
	b2 = 1
	m.StepsLeft = b - 1
	du = Fn12712(m, 25394043, 33, b2, a6)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == b2 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dq, dr, ds, dt, du, h, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, e, f, Q, g, c, bW, aJ, bX, bY, af, X, K, dH int32
	var dI, dJ, dK, dL, dM, dN, l, dO, dP, bZ, aK, d, dQ, ag, L, dR int32
	var aL, b0, dS, n, N, dT, Y, b1, O, ah, b2, b3, b4, b5, ai, aM int32
	var aj, b6, b7, b8, aN, aO, b9, ak, Z, aa, ca, aP, dU, cb, ab, R int32
	var o, j, p, k, q, dV, cc, dW, dX, aQ, dY, dZ, al, S, d0, ac int32
	var d1, d2, d3, d4, d5, t, d6, d7, d8, d9, ea, eb, ec, ed, ad, am int32
	var an, aR, cd, ce, cf, cg, ee, ef, eg, eh, ei, ej, ek, ch, el, aS int32
	var ci, em, en, eo, ep, eq, ao, ap, aT, aU, aV, aW, er, cj, es, et int32
	var aX, eu, aY, aZ, ev, ck, ew, ex, ey, ez, eA, eB, u, eC, eD, eE int32
	var cl, eF, eG, cm, aq, eH, a0, eI, eJ, eK, ar, a1, as, cn, eL, a2 int32
	var v, a3, co, cp, at, ae, au, cq, cr, eM, cs, ct, a4, cu, a5, cv int32
	var cw, cx, cy, eN, av, aw, a6, cz, a7, cA, cB, a8, a9, ba, bb, bc int32
	var ax, bd, be, bf, eO, bg, bh, bi, bj, bk, bl, bm, bn, bo, eP, cC int32
	var eQ, eR, eS, eT, eU, eV, eW, cD, eX, eY, eZ, e0, e1, e2, e3, cE int32
	var e4, e5, T, bp, e6, cF, e7, e8, e9, fa, fb, fc, fd, fe, cG, ff int32
	var fg, fh, fi, fj, fk, fl, ay, az, aA, aB, aC, aD, aE, aF, aG, fm int32
	var cH, fn, fo, fp, fq, fr, fs, ft, cI, fu, fv, fw, fx, fy, fz, fA int32
	var cJ, fB, fC, bq, fD, cK, cL, fE, fF, fG, fH, fI, fJ, fK, fL, cM int32
	var fM, fN, fO, fP, fQ, fR, fS, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var fT, cN, fU, fV, fW, fX, fY, fZ, f0, cO, f1, f2, f3, f4, f5, f6 int32
	var f7, cP, f8, f9, U, bA, ga, cQ, gb, gc, gd, ge, gf, gg, gh, gi int32
	var cR, gj, gk, gl, gm, gn, gp, gq, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, gr, cS, gs, gt, gu, gv, gw, gx, gy, cT, gz, gA, gB, gC, gD int32
	var gE, gF, cU, gG, gH, V, bK, gI, cV, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, cW, gR, gS, gT, gU, gV, gW, gX, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, gY, c9, gZ, g0, g1, g2, g3, g4, g5, da, g6 int32
	var g7, g8, g9, ha, hb, hc, db, hd, he, W, bL, hf, dc, hg, hh, hi int32
	var hj, hk, hl, hm, hn, dd, ho, hp, hq, hr, hs, ht, hu, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, hv, hw, hx, hy, hz, hA int32
	var i, hB, hC, hD int32
	var hE, bM, de, P, bN, df, dg, dh, di, hF, dj, dk, bO, dl, r, hG int64
	var hH, bP, dm, hI, hJ, hK, bQ, dn, hL, hM, hN, bR, do, hO, hP, aH int64
	var bS, bT, aI, bU, bV, dp, J int64
	_, _, _, _, _ = e7, fE, gb, gJ, hg
	s = 0
	dq = m.G1
	if dq == 2 {
		goto g
	}
	e = l0
	f = l1
	Q = l2
	g = l3
	c = l4
	bW = s
	aJ = s
	bX = s
	bY = s
	bM = 0
	af = s
	X = s
	K = s
h:
	dH = m.G1
	if dH == 2 {
		goto i
	}
	l = s
j:
	dO = m.G1
	if dO == 0 {
		goto k
	}
	aK = bW
	d = bY
l:
	dQ = m.G1
	if dQ == 0 {
		goto m
	}
	ab = Q
	R = aK
	o = aJ
	j = bX
	r = bM
	p = af
	k = X
	q = K
n:
	dV = m.G1
	cc = 0
	if base.B2i32(dV == cc)|base.B2i32(l == cc) != 0 {
		goto o
	}
p:
	dX = m.G1
	if dX == 0 {
		goto q
	}
	al = ab
	S = R
r:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	eG = m.G1
	if eG == 0 {
		goto u
	}
	a0 = al
v:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	eK = m.G1
	if eK == 0 {
		goto y
	}
z:
	a8 = f
	a9 = a0
	ba = g
	bb = S
	bc = o
	ax = j
	bS = r
	bd = p
	be = k
	bf = q
c:
	eO = m.G1
	if eO == 0 {
		goto A
	}
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = bc
	bl = ax
	bT = bS
	bm = bd
	bn = be
	bo = bf
B:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	fl = m.G1
	if fl == 0 {
		goto E
	}
	ay = bg
	az = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	aI = bT
	aE = bm
	aF = bn
	aG = bo
d:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	fS = m.G1
	if fS == 0 {
		goto H
	}
	br = ay
	bs = az
	bt = aA
	bu = aB
	bv = aC
	bw = aD
	bU = aI
	bx = aE
	by = aF
	bz = aG
I:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 5) != 0 {
		goto J
	}
K:
	gq = m.G1
	if gq == 0 {
		goto L
	}
	bB = br
	bC = bs
	bD = bt
	bE = bu
	bF = bv
	bG = bw
	bV = bU
	bH = bx
	bI = by
	bJ = bz
M:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(l == 6) != 0 {
		goto N
	}
O:
	gX = m.G1
	if gX == 0 {
		goto P
	}
	cX = e
	cY = bB
	cZ = bC
	c0 = bD
	c1 = c
	c2 = bE
	c3 = bF
	c4 = bG
	c5 = d
	dp = bV
	c6 = bH
	c7 = bI
	c8 = bJ
Q:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(l == 7) != 0 {
		goto R
	}
S:
	hu = m.G1
	if hu == 0 {
		goto T
	}
	m.StepsLeft = b
	return
g:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 56
	du = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hE = *(*int64)(unsafe.Add(a, uint32(h)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dv
	f = dG
	Q = dw
	g = dx
	c = dy
	bW = dz
	aJ = dA
	bX = dB
	bY = dC
	bM = hE
	af = dD
	X = dE
	K = dF
	goto h
a:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = I
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = H
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 56
	m.StepsLeft = b
	return
i:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	l = dN
	goto j
k:
	dP = m.G0
	bZ = dP - 16
	m.G0 = bZ
	aK = base.B2i32(Q == 0)
	d = bZ
	goto l
m:
	if aK == 0 {
		goto U
	}
	b0 = aJ
	dg = bM
V:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 0
	b1 = b0
	O = dS
	dh = dg
W:
	ah = Y << 2
	*(*int32)(unsafe.Add(a, uint32(c))) = O + ah
	if ah != 0 {
		goto X
	}
Y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if Y == b2 {
		a8 = f
		a9 = ah
		ba = g
		bb = Y
		bc = b1
		ax = O
		bS = dh
		bd = af
		be = X
		bf = K
		goto c
	}
	b3 = 4
	b4 = O - b3
	b5 = *(*int32)(unsafe.Add(a, uint32(e+b3)))
	ai = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = ai << 2
	aj = b4 + aM
	b6 = ai
	di = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	dj = hF | di<<32
	dk = 1000000000
	bO = base.I64_div_u_s(dj, dk)
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(bO)
	dl = dj - bO*dk
	b7 = b6 - 1
	if b7 != 0 {
		aj = aj - 4
		b6 = b7
		di = dl
		goto aa
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aM+O-4)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
	*(*uint32)(unsafe.Add(a, uint32(b5+aN<<2))) = uint32(dl)
	aO = ai - base.B2i32(b8 == 0)
	if aO != 0 {
		ai = aO
		goto Z
	}
	a8 = aM
	a9 = b8
	ba = b4
	bb = aO
	bc = aN
	ax = O
	bS = bO
	bd = b5
	be = X
	bf = K
	goto c
ab:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b9
	ak = 63 - base.I32_wrap_i64(base.I64_clz(bN))
	Z = int32(1) << (uint(ak) % 32)
	aa = b9 - int32(int64(Z)+int64(L))
	if 4009158167 <= uint32(aa) {
		ay = f
		az = aa
		aA = g
		aB = N
		aC = L
		aD = n
		aI = P
		aE = Z
		aF = ak
		aG = K
		goto d
	}
	ca = 2
	aP = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aa)*1097)>>10)) + ca
	dU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((dU-n)>>(uint(ca)%32)) < uint32(aP) {
		br = f
		bs = aa
		bt = g
		bu = N
		bv = aP
		bw = n
		bU = P
		bx = Z
		by = ak
		bz = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	cb = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = n + aP<<(uint(cb)%32)
	ab = aa
	R = N
	o = Z<<(uint(cb)%32) + f
	j = n
	r = P
	p = Z
	k = ak
	q = d + 8
	goto n
ac:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 0 - L
	if 8 < uint32(N) {
		goto ab
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((dT-n)>>2) < uint32(N) {
		bg = f
		bh = ag
		bi = g
		bj = N
		bk = L
		bl = n
		bT = P
		bm = af
		bn = X
		bo = K
		goto B
	}
	Y = N
	b1 = L
	O = n
	dh = P
	goto W
U:
	de = base.I64_extend_i32_u(Q)
	ag = Q<<2 + f - 4
	L = 0 - Q
	P = de * 1097
	bN = de - 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dR != 0 {
		goto ac
	}
	df = P - 1097
	aL = L + 1
	if aL != 0 {
		ag = ag - 4
		L = aL
		P = df
		bN = bN - 1
		goto ad
	}
	b0 = aL
	dg = df
	goto V
X:
	base.MemoryCopy(m, O, f, ah)
	goto Y
o:
	m.StepsLeft = b - 1
	Fn11994(m, q, o, ab, g, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		w = e
		x = f
		y = ab
		z = g
		A = c
		B = R
		C = o
		D = j
		E = d
		J = r
		F = p
		G = k
		H = q
		I = 0
		goto a
	}
	goto p
q:
	if 4009158167 <= uint32(R) {
		ay = f
		az = ab
		aA = g
		aB = R
		aC = o
		aD = j
		aI = r
		aE = p
		aF = k
		aG = q
		goto d
	}
	aQ = g + k<<3
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(r)>>10))+2) < uint32(dY+dZ) {
		bB = f
		bC = aQ
		bD = g
		bE = R
		bF = o
		bG = j
		bV = r
		bH = p
		bI = k
		bJ = q
		goto M
	}
	al = aQ
	S = d + 8
	goto r
s:
	ac = 0
	d1 = m.G1
	if d1 == 2 {
		goto ae
	}
	ad = e
	am = S
	an = al
	aR = c
	cd = ac
	ce = ac
	cf = ac
	cg = ac
af:
	ee = m.G1
	if ee == 2 {
		goto ag
	}
	ch = ac
ah:
	el = m.G1
	if el == 0 {
		goto ai
	}
	ao = am
	ap = an
	aT = cd
	aU = ce
	aV = cf
	aW = cg
aj:
	er = m.G1
	cj = 0
	if base.B2i32(er == cj)|base.B2i32(ch == cj) != 0 {
		goto ak
	}
al:
	et = m.G1
	if et == 0 {
		goto am
	}
b:
	cl = 1
	eF = m.G1
	if eF == cl {
		w = e
		x = f
		y = al
		z = g
		A = c
		B = S
		C = o
		D = j
		E = d
		J = r
		F = p
		G = k
		H = q
		I = cl
		goto a
	}
	goto t
ae:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 32
	d5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ad = d6
	am = d7
	an = d8
	aR = d9
	cd = ed
	ce = ea
	cf = eb
	cg = ec
	goto af
an:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aT
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 32
	goto b
ag:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	ch = ek
	goto ah
ai:
	aS = 4
	ci = ad + aS
	em = *(*int32)(unsafe.Add(a, uint32(ci)))
	en = *(*int32)(unsafe.Add(a, uint32(am+aS)))
	eo = *(*int32)(unsafe.Add(a, uint32(an+aS)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = eq
	ap = ep
	aT = eo
	aU = ci
	aV = em
	aW = en
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn11985(m, aV, aW, ao, aT, ap, aR)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto an
	}
	goto al
am:
	aX = ao + ap
	if aX != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto b
ao:
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	aY = aX
	aZ = eu + aX<<2 - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ev != 0 {
		goto ar
	}
	ck = aY - 1
	if ck != 0 {
		aY = ck
		aZ = aZ - 4
		goto aq
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	cm = 2
	aq = base.I32_wrap_i64(int64(uint64(int64(1097)<<(uint(base.I64_extend_i32_u(k))%64))>>10)) + cm
	eH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((eH-j)>>(uint(cm)%32)) < uint32(aq) {
		cX = e
		cY = f
		cZ = aq
		c0 = g
		c1 = c
		c2 = S
		c3 = o
		c4 = j
		c5 = d
		dp = r
		c6 = p
		c7 = k
		c8 = q
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = j + aq<<2
	a0 = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn11994(m, d, f, p, g, c)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		w = e
		x = f
		y = a0
		z = g
		A = c
		B = S
		C = o
		D = j
		E = d
		J = r
		F = p
		G = k
		H = q
		I = 2
		goto a
	}
	goto x
y:
	ar = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(as) < uint32(a1) {
		goto as
	}
	v = a1
	a3 = as
at:
	if v == 0 {
		goto e
	}
	co = 4
	cp = *(*int32)(unsafe.Add(a, uint32(d+co)))
	at = *(*int32)(unsafe.Add(a, uint32(e+co)))
	if v != 1 {
		goto au
	}
	cv = ar
	cw = ar
av:
	cx = cw << 2
	cy = at + cx
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(cx+cp))))
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(cy))))
	bR = hM + (hN + base.I64_extend_i32_u(cv))
	eN = base.B2i32(999999999 < uint64(bR))
	if 999999999 < uint64(bR) {
		goto aw
	}
	do = 0
ax:
	hO = do + bR
	*(*uint32)(unsafe.Add(a, uint32(cy))) = uint32(hO)
	av = eN
ay:
	if uint32(a3) <= uint32(v) {
		a7 = av
		goto f
	}
	if av == 0 {
		a7 = av
		goto f
	}
	aw = at + v<<2
	a6 = v + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	aH = hP + 1
	if aH != 1000000000 {
		goto aA
	}
	cz = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	if aH != 1000000000 {
		goto aC
	}
	if uint32(a6) < uint32(a3) {
		aw = aw + 4
		a6 = a6 + 1
		goto az
	}
aC:
	a7 = base.B2i32(aH == 1000000000)
f:
	if a7 == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + cB
	*(*int32)(unsafe.Add(a, uint32(at+cA<<2))) = cB
e:
	goto z
as:
	cn = (a1 - as) << 2
	if cn != 0 {
		goto aD
	}
aE:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	v = a2
	a3 = a2
	goto at
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	base.MemoryFill(m, eL+as<<2, int32(0), cn)
	goto aE
au:
	ae = at
	au = cp
	cq = ar
	cr = ar
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	bP = hG + (hH + base.I64_extend_i32_u(cq))
	eM = base.B2i32(999999999 < uint64(bP))
	if 999999999 < uint64(bP) {
		goto aG
	}
	dm = 0
aH:
	hI = dm + bP
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(hI)
	cs = 4
	ct = ae + cs
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(au+cs))))
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	bQ = hJ + (hK + base.I64_extend_i32_u(eM))
	a4 = base.B2i32(999999999 < uint64(bQ))
	if 999999999 < uint64(bQ) {
		goto aI
	}
	dn = 0
aJ:
	hL = dn + bQ
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(hL)
	cu = 8
	a5 = cr + 2
	if v&-2 != a5 {
		ae = ae + cu
		au = au + cu
		cq = a4
		cr = a5
		goto aF
	}
	if v&1 == 0 {
		av = a4
		goto ay
	}
	cv = a4
	cw = a5
	goto av
aG:
	dm = 3294967296
	goto aH
aI:
	dn = 3294967296
	goto aJ
aw:
	do = 3294967296
	goto ax
aA:
	cz = base.I32_wrap_i64(aH)
	goto aB
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	cC = 0
	eQ = m.G1
	if eQ == 2 {
		goto aK
	}
	cD = cC
aL:
	eX = m.G1
	if eX == 2 {
		goto aM
	}
	cE = cC
aN:
	e4 = m.G1
	if e4 == 0 {
		goto aO
	}
	bp = cD
aP:
	e6 = m.G1
	cF = 0
	if base.B2i32(e6 == cF)|base.B2i32(cE == cF) != 0 {
		goto aQ
	}
aR:
	e9 = m.G1
	if e9 == 0 {
		goto aS
	}
aT:
	fk = m.G1
	if fk == 1 {
		w = e
		x = bg
		y = bh
		z = bi
		A = c
		B = bj
		C = bk
		D = bl
		E = d
		J = bT
		F = bm
		G = bn
		H = bo
		I = 3
		goto a
	}
	goto D
aK:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	cD = eW
	goto aL
aU:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cG = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + cG
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bp
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + cG
	goto aT
aM:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cE = e3
	goto aN
aO:
	e5 = m.G0
	T = e5 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 25273520
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 25248517
	*(*int32)(unsafe.Add(a, uint32(T))) = 25177731
	bp = T
	goto aP
aQ:
	m.StepsLeft = b - 1
	e7 = Fn12706(m, 28487104, 25402922, bp)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto aU
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cH = 0
	fn = m.G1
	if fn == 2 {
		goto aV
	}
	cI = cH
aW:
	fu = m.G1
	if fu == 2 {
		goto aX
	}
	cJ = cH
aY:
	fB = m.G1
	if fB == 0 {
		goto aZ
	}
	bq = cI
a0:
	fD = m.G1
	cK = 0
	if base.B2i32(fD == cK)|base.B2i32(cJ == cK) != 0 {
		goto a1
	}
a2:
	fG = m.G1
	if fG == 0 {
		goto a3
	}
a4:
	fR = m.G1
	if fR == 1 {
		w = e
		x = ay
		y = az
		z = aA
		A = c
		B = aB
		C = aC
		D = aD
		E = d
		J = aI
		F = aE
		G = aF
		H = aG
		I = 4
		goto a
	}
	goto G
aV:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cI = ft
	goto aW
a5:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cM
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bq
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + cM
	goto a4
aX:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cJ = fA
	goto aY
aZ:
	fC = *(*int32)(unsafe.Add(a, _consts[69]))
	bq = fC
	goto a0
a1:
	cL = 1
	m.StepsLeft = b - 1
	fE = Fn12712(m, 25394043, 33, cL, bq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cL {
		goto a5
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn12559(m)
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
	cN = 0
	fU = m.G1
	if fU == 2 {
		goto a6
	}
	cO = cN
a7:
	f1 = m.G1
	if f1 == 2 {
		goto a8
	}
	cP = cN
a9:
	f8 = m.G1
	if f8 == 0 {
		goto ba
	}
	bA = cO
bb:
	ga = m.G1
	cQ = 0
	if base.B2i32(ga == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bc
	}
bd:
	gd = m.G1
	if gd == 0 {
		goto be
	}
bf:
	gp = m.G1
	if gp == 1 {
		w = e
		x = br
		y = bs
		z = bt
		A = c
		B = bu
		C = bv
		D = bw
		E = d
		J = bU
		F = bx
		G = by
		H = bz
		I = 5
		goto a
	}
	goto K
a6:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cO = f0
	goto a7
bg:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + cR
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = bA
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + cR
	goto bf
a8:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cP = f7
	goto a9
ba:
	f9 = m.G0
	U = f9 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 25273520
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 25248517
	*(*int32)(unsafe.Add(a, uint32(U))) = 25177731
	bA = U
	goto bb
bc:
	m.StepsLeft = b - 1
	gb = Fn12706(m, 28487104, 25402922, bA)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bg
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn12559(m)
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
	cS = 0
	gs = m.G1
	if gs == 2 {
		goto bh
	}
	cT = cS
bi:
	gz = m.G1
	if gz == 2 {
		goto bj
	}
	cU = cS
bk:
	gG = m.G1
	if gG == 0 {
		goto bl
	}
	bK = cT
bm:
	gI = m.G1
	cV = 0
	if base.B2i32(gI == cV)|base.B2i32(cU == cV) != 0 {
		goto bn
	}
bo:
	gL = m.G1
	if gL == 0 {
		goto bp
	}
bq:
	gW = m.G1
	if gW == 1 {
		w = e
		x = bB
		y = bC
		z = bD
		A = c
		B = bE
		C = bF
		D = bG
		E = d
		J = bV
		F = bH
		G = bI
		H = bJ
		I = 6
		goto a
	}
	goto O
bh:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cT = gy
	goto bi
br:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cW
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = bK
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cW
	goto bq
bj:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cU = gF
	goto bk
bl:
	gH = m.G0
	V = gH - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 542
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 25176555
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 25299387
	*(*int32)(unsafe.Add(a, uint32(V))) = 25356799
	bK = V
	goto bm
bn:
	m.StepsLeft = b - 1
	gJ = Fn12706(m, 28487104, 25402922, bK)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto br
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c9 = 0
	gZ = m.G1
	if gZ == 2 {
		goto bs
	}
	da = c9
bt:
	g6 = m.G1
	if g6 == 2 {
		goto bu
	}
	db = c9
bv:
	hd = m.G1
	if hd == 0 {
		goto bw
	}
	bL = da
bx:
	hf = m.G1
	dc = 0
	if base.B2i32(hf == dc)|base.B2i32(db == dc) != 0 {
		goto by
	}
bz:
	hi = m.G1
	if hi == 0 {
		goto bA
	}
bB:
	ht = m.G1
	if ht == 1 {
		w = cX
		x = cY
		y = cZ
		z = c0
		A = c1
		B = c2
		C = c3
		D = c4
		E = c5
		J = dp
		F = c6
		G = c7
		H = c8
		I = 7
		goto a
	}
	goto S
bs:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	da = g5
	goto bt
bC:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + dd
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = bL
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + dd
	goto bB
bu:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	db = hc
	goto bv
bw:
	he = m.G0
	W = he - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 25273520
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 25248517
	*(*int32)(unsafe.Add(a, uint32(W))) = 25177731
	bL = W
	goto bx
by:
	m.StepsLeft = b - 1
	hg = Fn12706(m, 28487104, 25402922, bL)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto bC
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, bB, bC, bD, bE, bF, g, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, d, k, b, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bS int32
	var bT, bU, bV, bW, bX, bY, s, bZ, b0, c, aV, b1, aW, b2, l, N int32
	var O, P, Q, R, S, aj, ak, b3, aX, B, b4, b5, f, b6, aY, b7 int32
	var aZ, b8, a0, al, t, n, u, o, b9, a1, ca, cb, cc, cd, p, ce int32
	var am, a2, a3, cf, a4, a5, cg, a6, a7, ch, C, T, an, v, ci, a8 int32
	var cj, U, V, ck, a9, cl, cm, ba, cn, bb, co, cp, W, X, Y, Z int32
	var cq, ao, cr, cs, ct, cu, cv, w, cw, cx, cy, cz, cA, cB, aa, ap int32
	var aq, ar, as, bc, cC, cD, cE, cF, cG, cH, cI, bd, cJ, be, q, bf int32
	var cK, cL, at, bg, bh, ab, cM, bi, cN, cO, bj, r, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, x, cX, cY, cZ, bk, c0, bl, bm, au, av, aw, c1 int32
	var bn, c2, c3, bo, c4, ax, y, z, ay, c5, c6, c7, ac, ad, ae, af int32
	var c8, c9, da, db, dc, dd, ag, de, df, dg, dh, ah, az, aA, aB, di int32
	var dj, dk, dl, dm, dn, do, dp, bp, bq, dq, dr, br, ds, dt, du, dv int32
	var dw, dx, dy, ai, dz, dA, dB, bs, dC, aC, dD, aD, bt, bu, bv, dE int32
	var aE, aF, aG, aH, aI, aJ, aK, dF, bw, dG, dH, dI, dJ, dK, dL, dM int32
	var bx, dN, dO, dP, dQ, dR, dS, dT, by, dU, dV, A, aL, dW, bz, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, bA, d5, d6, d7, d8, d9, ea, eb, D int32
	var E, F, G, H, I, J, K, L, ec, ed, ee, ef, eg, eh, h, ei int32
	var ej, ek int32
	var i, el, em, en, eo, ep, eq int64
	_ = dX
	j = 0
	bB = m.G1
	if bB == 2 {
		goto g
	}
	d = l0
	k = l1
	b = l2
	aM = j
	aN = j
	aO = j
	aP = j
	aQ = j
	aR = j
	aS = j
	aT = j
	aU = j
h:
	bS = m.G1
	if bS == 2 {
		goto i
	}
	s = j
j:
	bZ = m.G1
	if bZ == 0 {
		goto k
	}
	l = aM
	N = aN
	O = aO
	P = aP
	Q = aQ
	R = aR
	S = aS
	aj = aT
	ak = aU
l:
	b3 = m.G1
	aX = 0
	if base.B2i32(b3 == aX)|base.B2i32(s == aX) != 0 {
		goto m
	}
	f = P
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	al = N
	t = O
	n = Q
	u = R
	o = S
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	C = al
	T = t
	an = n
	v = u
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	U = T
	V = an
t:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	W = C
	X = U
	Y = V
	Z = o
x:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
	bl = W
z:
	bm = X
	au = Y
	av = Z
	aw = bl
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	ax = k
	y = b
	z = aw
	ay = bm
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	ac = ax
	ad = ay
	ae = au
	af = v
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aC = ac
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
I:
	aD = aC
	bt = ad
	bu = ae
	bv = af
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	aE = aD
	aF = y
	aG = z
	aH = bt
	aI = bu
	aJ = bv
	aK = av
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 48
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bG
	k = bR
	b = bH
	aM = bI
	aN = bJ
	aO = bK
	aP = bL
	aQ = bM
	aR = bN
	aS = bO
	aT = bP
	aU = bQ
	goto h
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = L
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ak
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 48
	m.StepsLeft = e
	return 0
i:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	s = bY
	goto j
k:
	b0 = m.G0
	c = b0 - 112
	m.G0 = c
	aV = d + 28
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	l = c
	N = b2
	O = c + 56
	P = aW
	Q = c + 48
	R = c + 40
	S = c + 32
	aj = c + 24
	ak = c + 16
	goto l
m:
	B = 0
	m.StepsLeft = e - 1
	b4 = Fn11778(m, N, P, 32, O, B, Q, B, R, S, B, aj, ak, B)
	a = m.M
	e = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		D = k
		E = b
		F = N
		G = O
		H = P
		I = Q
		J = R
		K = S
		L = B
		goto a
	}
	f = b4
	goto n
o:
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aZ = aY - b7
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aZ
	b8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	al = base.B2i32(a0 == 0)
	t = aZ
	n = a0
	u = b8
	o = aY
	goto p
q:
	if al == 0 {
		goto O
	}
	if u != 0 {
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cd == 0 {
		goto Q
	}
	p = b + 16
b:
	if p == 0 {
		aE = k
		aF = b
		aG = p
		aH = t
		aI = n
		aJ = u
		aK = o
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a2 = p
	a3 = ce
R:
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a3 + (cf - t)
	a4 = 8
	a5 = k + a4
	cg = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cg - o
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(a6)<<32
	el = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = el
	a7 = b + a4
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = a7
	T = ch
	an = a6
	v = a5
	goto r
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am == 0 {
		aE = k
		aF = b
		aG = b
		aH = t
		aI = n
		aJ = am
		aK = o
		goto c
	}
	a2 = b
	a3 = am
	goto R
O:
	if u != 0 {
		goto S
	}
T:
	p = n + 8
	goto b
S:
	a1 = b + 28
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	cb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if uint32(cb+cc) < uint32(ca+u) {
		p = a1
		goto b
	}
	goto T
P:
	p = b + 28
	goto b
s:
	a8 = 0
	if T == a8 {
		bm = T
		au = an
		av = o
		aw = a8
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	U = d + 156
	V = cj
	goto t
u:
	m.StepsLeft = e - 1
	Fn11755(m, U, V, C)
	a = m.M
	e = m.StepsLeft
	a9 = 1
	cl = m.G1
	if cl == a9 {
		D = k
		E = b
		F = C
		G = U
		H = f
		I = V
		J = v
		K = o
		L = a9
		goto a
	}
	goto v
w:
	ba = d + 28
	cn = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cn + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	em = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l))) = en
	W = l + 8
	X = bb
	Y = co
	Z = cp
	goto x
y:
	ao = 0
	cr = m.G1
	if cr == 2 {
		goto U
	}
	aa = Z
	ap = X
	aq = Y
	ar = W
	as = l
	bc = ao
V:
	cC = m.G1
	if cC == 2 {
		goto W
	}
	bd = ao
X:
	cJ = m.G1
	if cJ == 0 {
		goto Y
	}
	q = bc
	bf = ao
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
ab:
	cM = m.G1
	bi = 0
	if base.B2i32(cM == bi)|base.B2i32(bd == bi) != 0 {
		goto ac
	}
	bj = q
ad:
	r = bj
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		D = k
		E = b
		F = W
		G = X
		H = f
		I = Y
		J = v
		K = Z
		L = 2
		goto a
	}
	bl = bk
	goto z
U:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aa = cw
	ap = cB
	aq = cx
	ar = cy
	as = cz
	bc = cA
	goto V
ag:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	bk = 0
	goto d
W:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bd = cI
	goto X
Y:
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = be
	bf = base.B2i32(be == 0)
	goto Z
aa:
	if bf != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q+4)))
	at = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bg = cL - at
	bh = q + at
	ab = (-12 - bh) & 3
	if uint32(bg) < uint32(ab) {
		goto e
	}
	if !(uint32(bg-ab) < 24) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = ab + at + 24
		r = ab + (bh + 12)
		goto ae
	}
e:
	goto ab
ac:
	m.StepsLeft = e - 1
	cN = Fn11646(m, aa, 24, 4)
	a = m.M
	e = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto ag
	}
	bj = cN
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ap
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aq)
	cQ = 5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cQ)
	eo = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ep
	bk = r
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = aw
	bn = b + 28
	eq = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(f+52))) = eq
	c2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(k+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	ax = base.B2i32(bo != c4)
	y = bo
	z = c3
	ay = bn
	goto C
D:
	if ax != 0 {
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if z == c6 {
		c7 = *(*int32)(unsafe.Add(a, uint32(d+40)))
		aD = c7
		bt = ay
		bu = au
		bv = v
		goto J
	}
ah:
	ac = d + 4
	ad = d + 40
	ae = d + 364
	af = z - y
	goto E
F:
	c9 = m.G1
	if c9 == 2 {
		goto ai
	}
	ah = ac
	az = ae
	aA = y
	aB = af
aj:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto ak
	}
	bp = 0
al:
	if base.B2i32(di == 0)|base.B2i32(bp == 0) != 0 {
		goto am
	}
	br = ah
an:
	ds = m.G1
	if ds == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dC = m.G1
	if dC == 1 {
		D = ac
		E = y
		F = z
		G = ad
		H = f
		I = ae
		J = af
		K = av
		L = 3
		goto a
	}
	aC = bs
	goto G
ai:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ag)))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = de
	az = df
	aA = dg
	aB = dh
	goto aj
ap:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bq
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aB
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bs = 0
	goto f
ak:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bp = dp
	goto al
am:
	bq = 0
	m.StepsLeft = e - 1
	dq = Fn11700(m, ah, az, aA, aB, bq)
	a = m.M
	e = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto ap
	}
	br = dq
	goto an
ao:
	bs = br
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC
	*(*int32)(unsafe.Add(a, uint32(d+36))) = z
	*(*int32)(unsafe.Add(a, uint32(d+32))) = y
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aD
	m.G0 = l + 112
	m.StepsLeft = e
	return f
L:
	bw = 0
	dG = m.G1
	if dG == 2 {
		goto aq
	}
	bx = bw
ar:
	dN = m.G1
	if dN == 2 {
		goto as
	}
	by = bw
at:
	dU = m.G1
	if dU == 0 {
		goto au
	}
	aL = bx
av:
	dW = m.G1
	bz = 0
	if base.B2i32(dW == bz)|base.B2i32(by == bz) != 0 {
		goto aw
	}
ax:
	dZ = m.G1
	if dZ == 0 {
		goto ay
	}
az:
	ea = m.G1
	if ea == 1 {
		D = aE
		E = aF
		F = aG
		G = aH
		H = f
		I = aI
		J = aJ
		K = aK
		L = 4
		goto a
	}
	goto M
aq:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bx = dM
	goto ar
aA:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bA
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aL
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bA
	goto az
as:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	by = dT
	goto at
au:
	dV = m.G0
	A = dV - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 3149
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 25259510
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(A))) = 25374044
	aL = A
	goto av
aw:
	m.StepsLeft = e - 1
	dX = Fn12706(m, 28487104, 25402922, aL)
	a = m.M
	e = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aA
	}
	goto ax
ay:
	m.StepsLeft = e - 1
	Fn12559(m)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
