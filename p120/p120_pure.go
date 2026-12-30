package p120

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p110"
	"math"
	"unsafe"
)

func Fn158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, d, c, C, ad int32
	var g, aP, aQ, aR, aS, aT, aU, aV, e, aW, p, aX, D, E, s, aY int32
	var ae, aZ, af, a0, a1, a2, ag, F, a3, ah, ai, K, q, f, a4, G int32
	var L, N, a5, aj, a6, a7, ak, a8, al, a9, t, ba, am, u, O, bb int32
	var an, bc, bd, be, bf, bg, ao, bh, bi, h, ap, bj, bk, bl, bm, bn int32
	var bo, bp, aq, bq, br, P, bs, bt, Q, bu, ar, as, bv, bw, at, au int32
	var bx, by, bz, bA, bB, bC, bD, av, bE, bF, bG, aw, bH, i, bI, H int32
	var bJ, bK, bL, bM, v, w, x, y, bN, bO, bP, R, S, T, U, bQ int32
	var bR, bS, I, V, W, X, bT, ax, bU, bV, bW, bX, bY, Y, bZ, b0 int32
	var b1, z, Z, ay, b2, b3, b4, b5, b6, b7, b8, aa, b9, ca, J, az int32
	var cb, aA, aB, cc, cd, ce, cf, ab, cg, aC, ch, ci, aD, aE, cj, ck int32
	var cl, cm, cn, co, ac, cp, cq, cr, cs, ct, j, k, l, n, o, cu int32
	var cv, cw, cx, cy, cz, A, cA, cB, cC int32
	B = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	c = l1
	C = B
	ad = B
	g = B
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	e = B
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	p = base.B2i32(d == 0)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	E = C
	s = p
n:
	aY = m.G1
	if s != 0 {
		goto o
	}
	ae = 1
p:
	if ae != 0 {
		goto q
	}
	F = E
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	K = F
	q = s
	f = g
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	N = K
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	ak = N
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	u = ak
	O = q
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	i = c
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	H = O
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	v = i
	w = u
	x = H
	y = f
c:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	R = v
	S = w
	T = x
	U = y
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	I = R
	V = S
	W = T
	X = U
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aO
	C = aL
	ad = aM
	g = aN
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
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
	e = aV
	goto j
k:
	p = ad
	goto l
m:
	if p != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		v = c
		w = D
		x = p
		y = g
		goto c
	}
	E = D
	s = base.B2i32(D&16415 != 16389)
	goto n
o:
	ae = aY
	goto p
q:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(e == af) != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 != 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a2
X:
	F = ag
	goto r
U:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = E
		l = s
		n = g
		o = 0
		goto a
	}
	goto V
W:
	ag = E
	goto X
s:
	if F&31 != 12 {
		R = c
		S = F
		T = s
		U = g
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = ah & -2
	K = ai
	q = ai
	f = ah
	goto t
u:
	G = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25588736 {
		ak = G
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if L != 0 {
		G = L
		goto Y
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn5076(m, q, 25588736)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		j = c
		k = N
		l = q
		n = f
		o = aj
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	al = d + 20
	if f&1 == 0 {
		goto Z
	}
	t = al
aa:
	if c&-3 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	m.StepsLeft = b
	return 2
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a9
	goto aa
ad:
	u = t
	O = am
	goto B
ab:
	if c&3 != 0 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 5 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ad
	}
	goto ac
C:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	h = c
	ap = an
af:
	bj = m.G1
	if bj == 2 {
		goto ag
	}
	aq = an
ah:
	bq = m.G1
	if bq == 0 {
		goto ai
	}
	P = ap
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	Q = P
al:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto am
	}
	at = h
an:
	au = at
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		j = c
		k = u
		l = O
		n = f
		o = 2
		goto a
	}
	i = aw
	goto D
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = bh
	ap = bi
	goto af
aq:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = h
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	aw = 0
	goto e
ag:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = bp
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(br&18432 == 2048)
	goto aj
ak:
	if P != 0 {
		au = h
		goto ao
	}
	m.StepsLeft = b - 1
	bt = Fn7579(m, h)
	a = m.M
	b = m.StepsLeft
	Q = bt
	goto al
am:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn9480(m, Q, h, as)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto aq
	}
	at = bv
	goto an
ap:
	aw = au
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	H = base.B2i32(i == 0)
	goto F
G:
	if H != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5606(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = i
		k = u
		l = H
		n = f
		o = 3
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return 2
K:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25258573)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = R
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	z = I
	Z = 5
	ay = ax
as:
	b2 = m.G1
	if b2 == 2 {
		goto at
	}
	aa = ax
au:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto av
	}
	J = base.B2i32(z != 10)
aw:
	if J != 0 {
		goto ax
	}
	az = 1
ay:
	if az != 0 {
		goto az
	}
aA:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	ab = J
aC:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
aE:
	ci = m.G1
	if ci == 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 1 {
		j = I
		k = V
		l = W
		n = X
		o = 6
		goto a
	}
	goto S
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bZ
	Z = b0
	ay = b1
	goto as
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aE
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto aG
at:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto au
av:
	J = ay
	goto aw
ax:
	az = b9
	goto ay
az:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(aa == aA) != 0 {
		goto aH
	}
aI:
	cd = m.G1
	if cd == 0 {
		goto aJ
	}
	goto aA
aH:
	aB = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, aB)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aD = J
		aE = aB
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cf = Fn5080(m, z)
	a = m.M
	b = m.StepsLeft
	ab = cf
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5079(m, z, ab, Z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ch = m.G1
	if ch == aC {
		aD = ab
		aE = aC
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn197(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bk, bl, bm, bn, bo, s, bp, bq, br, bs, bt, t, ar, as, W int32
	var at, bu, bv, bw, bx, by, bz, bA, f, bB, bC, au, av, bD, c, A int32
	var u, bE, bF, aw, ax, bG, ay, az, bH, aA, aB, bI, aC, aD, bJ, aE int32
	var aF, bK, aG, aH, bL, aI, B, aJ, aK, g, h, i, bM, C, X, Y int32
	var bN, aL, bO, bP, e, Z, aa, bQ, bR, bS, bT, D, E, F, bU, aM int32
	var bV, bW, G, bX, bY, bZ, d, H, q, j, b0, ab, b1, b2, b3, b4 int32
	var b5, I, b6, b7, b8, b9, J, ac, aN, aO, ca, cb, cc, cd, ce, cf int32
	var cg, aP, ch, ci, cj, ad, ae, ck, aQ, cl, cm, aR, cn, co, cp, cq int32
	var cr, cs, ct, K, cu, cv, cw, aS, cx, v, cy, cz, aT, aU, cA, af int32
	var cB, cC, cD, cE, cF, L, cG, cH, cI, cJ, ag, ah, aV, aW, cK, cL int32
	var cM, cN, cO, cP, cQ, aX, cR, cS, N, cT, O, ai, aj, cU, aY, aZ int32
	var cV, cW, a0, cX, cY, cZ, c0, c1, c2, c3, P, c4, c5, c6, a1, c7 int32
	var a2, c8, c9, da, w, x, db, a3, dc, dd, de, ak, df, Q, dg, al int32
	var dh, di, dj, dk, dl, R, dm, dn, do, dp, am, S, a4, a5, dq, dr int32
	var ds, dt, du, dv, dw, a6, dx, dy, an, a7, ao, ap, dz, a8, a9, dA int32
	var dB, ba, dC, dD, dE, dF, dG, dH, dI, T, dJ, dK, dL, bb, dM, aq int32
	var dN, U, dO, dP, V, dQ, dR, dS, dT, dU, dV, dW, dX, y, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, bc, d6, d7, bd, d8, d9, ea, eb, ec, ed int32
	var be, ee, ef, eg, eh, ei, bf, ej, bg, bh, ek, el, bi, bj, em, k int32
	var l, n, o, p, en, eo, ep, eq, er, es, z, et, eu, ev int32
	r = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	t = l0
	ar = r
	as = r
	W = r
	at = r
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	f = r
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	c = ar
	A = as
	u = at
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	C = t
	X = c
	Y = A
o:
	bN = m.G1
	aL = 0
	if base.B2i32(bN == aL)|base.B2i32(f == aL) != 0 {
		goto p
	}
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	e = C
	Z = X
	aa = Y
c:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	D = Z
	E = aa
	F = W
t:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	d = e
	H = D
	q = E
	j = F
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	v = H
z:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto A
	}
	aT = base.B2i32(q == 0)
B:
	if aT != 0 {
		goto C
	}
	aU = 1
D:
	if aU != 0 {
		goto E
	}
	bj = v
F:
	em = m.G1
	if em == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bp
	ar = bt
	as = bq
	W = br
	at = bs
	goto i
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = p
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
	m.StepsLeft = b
	return 0
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = bA
	goto k
l:
	bC = m.G0
	au = bC - 16
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+41)))
	c = av
	A = base.B2i32(bD != 1)
	u = au
	goto m
n:
	if A != 0 {
		e = t
		Z = c
		aa = A
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = 0
	ax = base.B2i32(bF == aw)
	if ax == aw {
		g = c
		h = ax
		i = 25182100
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = 0
	az = base.B2i32(bG == ay)
	if az == ay {
		g = c
		h = az
		i = 25280781
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = 0
	aB = base.B2i32(bH == aA)
	if aB == aA {
		g = c
		h = aB
		i = 25264043
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = 0
	aD = base.B2i32(bI == aC)
	if aD == aC {
		g = c
		h = aD
		i = 25238889
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = 0
	aF = base.B2i32(bJ == aE)
	if aF == aE {
		g = c
		h = aF
		i = 25238880
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	aG = 0
	aH = base.B2i32(bK == aG)
	if aH == aG {
		g = c
		h = aH
		i = 25168669
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	aI = 0
	B = base.B2i32(bL == aI)
	if B == aI {
		g = c
		h = B
		i = 25274766
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	aK = base.B2i32(aJ != 1)
	if aJ != 1 {
		e = t
		Z = aK
		aa = B
		goto c
	}
	g = aK
	h = B
	i = 25236615
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	C = bM
	X = g
	Y = h
	goto o
p:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25337455, u)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = C
		l = X
		n = Y
		o = W
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	D = bT
	E = bR
	F = bS
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, e, E)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bV = m.G1
	if bV == aM {
		k = e
		l = D
		n = E
		o = F
		p = aM
		goto a
	}
	goto v
w:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = G
	H = bZ
	q = bX
	j = bY
	goto x
y:
	ab = 0
	b1 = m.G1
	if b1 == 2 {
		goto H
	}
	J = H
	ac = j
	aN = ab
	aO = ab
I:
	ca = m.G1
	if ca == 2 {
		goto J
	}
	aP = ab
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	ad = aN
	ae = aO
M:
	ck = m.G1
	aQ = 0
	if base.B2i32(ck == aQ)|base.B2i32(aP == aQ) != 0 {
		goto N
	}
	aR = J
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		k = d
		l = H
		n = q
		o = j
		p = 2
		goto a
	}
	v = aS
	goto z
H:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = b6
	ac = b7
	aN = b9
	aO = b8
	goto I
Q:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ad
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aS = 0
	goto d
J:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aP = cg
	goto K
L:
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cj = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	ad = ci
	ae = cj
	goto M
N:
	m.StepsLeft = b - 1
	cl = Fn9473(m, ad, J, ac, ae)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto Q
	}
	aR = cl
	goto O
P:
	aS = aR
	goto d
A:
	aT = j
	goto B
C:
	aU = cy
	goto D
E:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	a2 = v
S:
	c8 = m.G1
	if c8 == 0 {
		goto T
	}
	w = a2
	x = q
U:
	db = m.G1
	if w != 0 {
		goto V
	}
	a3 = 1
W:
	if a3 != 0 {
		goto X
	}
	Q = w
Y:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	aq = Q
aa:
	dN = m.G1
	if dN != 0 {
		goto ab
	}
	U = base.B2i32(aq == 0)
ac:
	dO = m.G1
	if dO == 0 {
		goto ad
	}
	V = U
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bg = V
ag:
	bh = bg
ah:
	ek = m.G1
	if ek != 0 {
		goto ai
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = el
aj:
	bj = bi
	goto F
R:
	af = 0
	cB = m.G1
	if cB == 2 {
		goto ak
	}
	ag = q
	ah = v
	aV = af
	aW = af
al:
	cK = m.G1
	if cK == 2 {
		goto am
	}
	aX = af
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
	O = ah
	ai = aV
	aj = aW
ap:
	cU = m.G1
	aY = 0
	if base.B2i32(cU == aY)|base.B2i32(aX == aY) != 0 {
		goto aq
	}
	a0 = O
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		k = d
		l = v
		n = q
		o = j
		p = 3
		goto a
	}
	a2 = a1
	goto S
ak:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ag = cG
	ah = cH
	aV = cJ
	aW = cI
	goto al
at:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ai
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a1 = 0
	goto e
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aX = cQ
	goto an
ao:
	cS = m.G0
	N = cS - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	O = cT
	ai = N + 12
	aj = N
	goto ap
aq:
	aZ = 1
	m.StepsLeft = b - 1
	cV = Fn10953(m, ag, O, aZ, ai)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aZ {
		goto at
	}
	a0 = cV
	goto ar
as:
	m.G0 = aj + 16
	a1 = a0
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	w = da
	x = c9
	goto U
V:
	a3 = db
	goto W
X:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 4) != 0 {
		goto au
	}
	ak = w
av:
	df = m.G1
	if df == 0 {
		goto aw
	}
ax:
	Q = ak
	goto Y
au:
	m.StepsLeft = b - 1
	dd = Fn9946(m, 25246634, 5)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		k = d
		l = w
		n = x
		o = j
		p = 4
		goto a
	}
	ak = dd
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[3])) = ak
	goto ax
Z:
	al = 0
	dh = m.G1
	if dh == 2 {
		goto ay
	}
	am = x
	S = Q
	a4 = al
	a5 = al
az:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	a6 = al
aB:
	dx = m.G1
	if dx == 0 {
		goto aC
	}
	ao = a4
	ap = a5
aD:
	dz = m.G1
	a8 = 0
	if base.B2i32(dz == a8)|base.B2i32(a6 == a8) != 0 {
		goto aE
	}
	ba = S
aF:
	dC = m.G1
	if dC == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dM = m.G1
	if dM == 1 {
		k = d
		l = Q
		n = x
		o = j
		p = 5
		goto a
	}
	aq = bb
	goto aa
ay:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	dn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	do = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	am = dm
	S = dn
	a4 = dp
	a5 = do
	goto az
aH:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a9
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(T))) = am
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ao
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	bb = 0
	goto f
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a6 = dw
	goto aB
aC:
	dy = m.G0
	an = dy - 16
	m.G0 = an
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a7
	ao = a7
	ap = an
	goto aD
aE:
	a9 = 0
	m.StepsLeft = b - 1
	dA = Fn10847(m, ao, am, S, a9)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aH
	}
	ba = dA
	goto aF
aG:
	m.G0 = ap + 16
	bb = ba
	goto f
ab:
	U = aq
	goto ac
ad:
	if U != 0 {
		bh = U
		goto ah
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = dP
	goto ae
af:
	dR = m.G1
	if dR == 2 {
		goto aI
	}
	y = V
aJ:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aK
	}
	bc = 0
aL:
	if base.B2i32(dY == 0)|base.B2i32(bc == 0) != 0 {
		goto aM
	}
	bd = y
aN:
	d8 = m.G1
	if d8 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		k = d
		l = V
		n = x
		o = j
		p = 6
		goto a
	}
	bg = bf
	goto ag
aI:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	y = dX
	goto aJ
aP:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + be
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = y
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + be
	bf = 0
	goto g
aK:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bc = d5
	goto aL
aM:
	m.StepsLeft = b - 1
	d6 = Fn6277(m, y, y)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aP
	}
	bd = d6
	goto aN
aO:
	bf = bd
	goto g
ai:
	bi = bh
	goto aj
G:
	m.G0 = u + 16
	m.StepsLeft = b
	return bj
}
func Fn315(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, aX, aa, N, l, O int32
	var ab, aY, aZ, a0, a1, a2, a3, a4, f, a5, a6, ac, a7, a8, c, x int32
	var a9, ad, ae, ba, bb, bc, bd, be, bf, bg, af, bh, bi, bj, bk, bl int32
	var bm, bn, ag, bo, bp, y, bq, ah, br, bs, P, bt, bu, bv, bw, bx int32
	var by, ai, bz, bA, bB, bC, bD, aj, bE, d, bF, z, bG, bH, A, bI int32
	var bJ, u, bK, ak, bL, al, bM, bN, bO, bP, bQ, bR, bS, am, bT, bU int32
	var bV, bW, bX, bY, bZ, an, b0, b1, B, b2, ao, b3, b4, Q, b5, b6 int32
	var b7, b8, b9, ca, ap, cb, cc, cd, ce, cf, aq, ar, cg, R, ch, as int32
	var at, ci, au, C, n, cj, av, ck, S, T, cl, D, cm, cn, co, aw int32
	var ax, E, cp, o, U, cq, ay, az, aA, cr, F, G, cs, ct, cu, cv int32
	var p, q, cw, cx, cy, V, cz, cA, cB, cC, cD, cE, cF, e, cG, cH int32
	var cI, cJ, cK, cL, cM, aB, cN, W, aC, v, aD, aE, aF, r, H, I int32
	var J, aG, cO, X, aH, K, L, Y, cP, cQ, cR, aI, aJ, cS, cT, aK int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, aL, c2, c3, c4, c5, c6, c7, c8 int32
	var aM, aN, c9, da, Z, db, dc, dd, g, h, i, j, k, de, df, dg int32
	var dh, di, dj, w, dk, dl, dm int32
	var dn int64
	_ = cU
	s = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	aa = l0
	N = s
	l = s
	O = s
	ab = s
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	f = s
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	c = aa
	x = ab
o:
	a9 = m.G1
	ad = 0
	if base.B2i32(a9 == ad)|base.B2i32(f == ad) != 0 {
		goto p
	}
	d = O
q:
	bF = m.G1
	if bF != 0 {
		goto r
	}
	z = base.B2i32(x&-3 == 0)
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	A = z
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	u = A
w:
	bK = m.G1
	if u != 0 {
		goto x
	}
	ak = 1
y:
	if ak != 0 {
		goto z
	}
	at = u
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	C = at
	n = l
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	D = C
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	co = m.G1
	if co == 0 {
		goto H
	}
	ax = D
I:
	E = ax
e:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	F = E
	G = n
K:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	cu = m.G1
	if cu == 0 {
		goto N
	}
O:
	p = F
	q = G
c:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	c8 = m.G1
	if c8 == 0 {
		goto T
	}
	aM = p
	aN = q
U:
	c9 = m.G1
	if c9 == 0 {
		goto V
	}
	Z = c
W:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	dd = m.G1
	if dd == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aa = aT
	N = aX
	l = aU
	O = aW
	ab = aV
	goto k
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = k
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	m.StepsLeft = b
	return 0
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	f = a4
	goto m
n:
	a6 = m.G0
	ac = a6 - 16
	m.G0 = ac
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+560)))
	c = ac
	x = a8
	goto o
p:
	ae = 0
	ba = m.G1
	if ba == 2 {
		goto aa
	}
	af = ae
ab:
	bh = m.G1
	if bh == 2 {
		goto ac
	}
	ag = ae
ad:
	bo = m.G1
	if bo == 0 {
		goto ae
	}
	y = af
af:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(ag == ah) != 0 {
		goto ag
	}
	P = y
ah:
	bt = m.G1
	if bt == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G1
	if bE == 1 {
		g = c
		h = N
		i = l
		j = O
		k = 0
		goto a
	}
	d = aj
	goto q
aa:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	af = bg
	goto ab
aj:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ai
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + ai
	aj = 0
	goto f
ac:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = bn
	goto ad
ae:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	y = bp
	goto af
ag:
	m.StepsLeft = b - 1
	br = Fn5602(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto aj
	}
	P = br
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 2
	aj = P
	goto f
r:
	z = N
	goto s
t:
	if z != 0 {
		aM = z
		aN = l
		goto U
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	A = base.B2i32(bH&4 == 0)
	goto u
v:
	if A != 0 {
		p = A
		q = l
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[8]))
	u = base.B2i32(bJ != 2)
	goto w
x:
	ak = bK
	goto y
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto ak
	}
	R = u
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
an:
	at = R
	goto A
ak:
	al = 0
	bM = m.G1
	if bM == 2 {
		goto ao
	}
	am = al
ap:
	bT = m.G1
	if bT == 2 {
		goto aq
	}
	an = al
ar:
	b0 = m.G1
	if b0 == 0 {
		goto as
	}
	B = am
at:
	b2 = m.G1
	ao = 0
	if base.B2i32(b2 == ao)|base.B2i32(an == ao) != 0 {
		goto au
	}
	Q = B
av:
	b5 = m.G1
	if b5 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	cg = m.G1
	if cg == ar {
		g = c
		h = u
		i = l
		j = d
		k = ar
		goto a
	}
	R = aq
	goto al
ao:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	am = bS
	goto ap
ax:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + ap
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = B
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + ap
	aq = 0
	goto g
aq:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	an = bZ
	goto ar
as:
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	B = b1
	goto at
au:
	m.StepsLeft = b - 1
	b3 = Fn5602(m, B, 8, 40)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ax
	}
	Q = b3
	goto av
aw:
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 2
	aq = Q
	goto g
am:
	*(*int32)(unsafe.Add(a, _consts[8])) = R
	as = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = as
	*(*int32)(unsafe.Add(a, _consts[10])) = as
	goto an
B:
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	C = base.B2i32(au&-3 == 0)
	n = au
	goto C
D:
	if C != 0 {
		E = C
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av&32768 == 0 {
		goto ay
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n+28)))
	S = ck
az:
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	cl = base.B2i32(uint32(S) <= uint32(T))
	if uint32(S) <= uint32(T) {
		E = cl
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	D = c + 4
	goto E
ay:
	S = int32(uint32(av)>>16) & 15
	goto az
F:
	m.StepsLeft = b - 1
	Fn5944(m, n, 235, D)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = c
		h = D
		i = n
		j = d
		k = 2
		goto a
	}
	goto G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[9])) = aw
	ax = aw
	goto I
J:
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if o&-3 == 0 {
		p = E
		q = o
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U&32768 == 0 {
		goto aA
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ay = cq
aB:
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(ay) <= uint32(az) {
		p = U
		q = o
		goto c
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	cr = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.B2i32(cr&-3 != aA)
	F = c + 4
	G = o
	goto K
aA:
	ay = int32(uint32(U)>>16) & 15
	goto aB
L:
	m.StepsLeft = b - 1
	Fn5944(m, G, 235, F)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = c
		h = F
		i = G
		j = d
		k = 3
		goto a
	}
	goto M
N:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[10])) = cv
	goto O
P:
	m.StepsLeft = b - 1
	Fn5944(m, x, 236, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = c
		h = p
		i = q
		j = d
		k = 4
		goto a
	}
	goto Q
R:
	V = 0
	cz = m.G1
	if cz == 2 {
		goto aC
	}
	e = d
aD:
	cG = m.G1
	if cG == 2 {
		goto aE
	}
	aB = V
aF:
	cN = m.G1
	if cN == 0 {
		goto aG
	}
aH:
	cT = m.G1
	aK = 0
	if base.B2i32(cT == aK)|base.B2i32(aB == aK) != 0 {
		goto aI
	}
aJ:
	cW = m.G1
	if cW == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		g = c
		h = p
		i = q
		j = d
		k = 5
		goto a
	}
	goto S
aC:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	e = cF
	goto aD
aK:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aL
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = e
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + aL
	goto h
aE:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aB = cM
	goto aF
aG:
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W&-33519616 != 0 {
		goto b
	}
	aC = 15
	v = int32(uint32(W)>>20) & aC
	aD = int32(uint32(W)>>16) & aC
	if v == aD {
		goto b
	}
	if v == 0 {
		goto d
	}
	aE = e + 20
	aF = e + 16
	r = V
	H = V
	I = 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = H + 1
	aG = H + aF
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cO != 0 {
		aJ = r
		goto i
	}
	if uint32(J) < uint32(r) {
		goto aM
	}
	X = J
aN:
	if uint32(v) <= uint32(X) {
		goto d
	}
	if uint32(I) < uint32(r) {
		goto aO
	}
	aH = I
aP:
	K = aE + aH<<3
	L = X
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = L + aF
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cP != 0 {
		goto aR
	}
	aI = L + 1
	if uint32(aI) < uint32(v) {
		K = K + 8
		L = aI
		goto aQ
	}
d:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cS&-15728641 | aD<<20
b:
	goto aH
i:
	if v != J {
		r = aJ
		H = J
		I = I + 1
		goto aL
	}
	goto d
aM:
	X = r
	goto aN
aO:
	aH = r
	goto aP
aR:
	dn = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(aE+H<<3))) = dn
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(K))) = 10
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cR)
	aJ = L + 1
	goto i
aI:
	m.StepsLeft = b - 1
	cU = Fn7602(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aK
	}
	goto aJ
T:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
V:
	da = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = da
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25291255, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = Z
		h = aM
		i = aN
		j = d
		k = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bD, bE, bF, bG, bH, j, bI, bJ, bK, bL, bM, bN, bO, e, p int32
	var a1, Q, R, a2, a3, bP, bQ, bR, bS, bT, bU, bV, k, bW, bX, a4 int32
	var a5, S, q, T, bY, a6, bZ, al, a7, b0, b1, b2, g, U, V, d int32
	var h, b3, a8, b4, b5, am, b6, W, b7, b8, X, Y, b9, ca, a9, cb int32
	var l, cc, ba, G, Z, cd, ce, cf, cg, bb, A, ch, bc, ci, cj, ck int32
	var cl, cm, an, cn, co, c, bd, cp, cq, cr, cs, ct, cu, cv, B, cw int32
	var ao, cx, cy, be, bf, ap, cz, bg, cA, cB, bh, cC, cD, C, cE, cF int32
	var bi, cG, cH, cI, cJ, cK, cL, cM, cN, cO, bj, cP, cQ, bk, cR, H int32
	var I, cS, cT, cU, cV, cW, cX, aq, cY, cZ, c0, c1, c2, aa, c3, bl int32
	var bm, bn, ar, as, c4, J, c5, c6, c7, c8, c9, K, da, db, dc, dd int32
	var de, L, D, bo, bp, at, df, dg, dh, di, dj, dk, dl, ab, dm, dn int32
	var bq, do, dp, au, n, dq, ac, dr, br, ds, dt, ad, du, dv, ae, dw int32
	var dx, bs, dy, av, dz, dA, dB, aw, ax, ay, dC, bt, dD, dE, dF, az int32
	var aA, aB, aC, aD, dG, dH, dI, dJ, dK, dL, N, dM, dN, dO, dP, dQ int32
	var aE, dR, af, ag, ah, dS, dT, dU, aF, bu, dV, bv, aG, ai, aH, aI int32
	var aJ, dW, aj, aK, aL, aM, aN, aO, dX, bw, dY, dZ, d0, d1, d2, aP int32
	var d3, d4, d5, ak, aQ, aR, d6, d7, d8, d9, ea, eb, ec, aS, ed, bx int32
	var ee, ef, aT, eg, by, eh, ei, bz, bA, ej, ek, el, em, en, eo, aU int32
	var ep, eq, er, es, et, r, s, t, u, v, w, x, eu, ev, ew, ex int32
	var ey, ez, o, eA, eB, eC int32
	var eD, i, eE, y, eF, eG, aV, aW, eH, aX, aY, bB, eI, O, E, f float64
	var bC, P, aZ, a0, z float64
	_ = dD
	F = 0
	bD = m.G1
	if bD == 2 {
		goto l
	}
	e = l0
	p = l1
	a1 = l2
	Q = F
	i = float64(0)
	R = F
	a2 = F
	a3 = F
m:
	bP = m.G1
	if bP == 2 {
		goto n
	}
	k = F
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	S = a1
	q = a2
	T = a3
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	g = p
	U = S
	V = Q
	d = R
	h = T
s:
	b3 = m.G1
	a8 = 0
	if base.B2i32(b3 == a8)|base.B2i32(k == a8) != 0 {
		goto t
	}
	am = V
u:
	b6 = m.G1
	if b6 != 0 {
		goto v
	}
	W = base.B2i32(am&-3 == 0)
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	X = U
	Y = W
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	l = Y
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	G = e
	Z = X
C:
	cd = m.G1
	if cd|Z != 0 {
		goto D
	}
	A = d >> 1
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	f = i
G:
	c2 = m.G1
	if c2 != 0 {
		goto H
	}
	aa = base.F64_ne(f, f)
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
	as = aa
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
M:
	dQ = m.G1
	if dQ != 0 {
		goto N
	}
	bC = float64(0)
O:
	aE = as
	P = bC
e:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	af = aE
	ag = d
	ah = h
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	aF = af
S:
	if aF != 0 {
		goto T
	}
	bu = 0
U:
	dV = m.G1
	if dV != 0 {
		goto V
	}
	bv = bu
W:
	aG = aF
	ai = bv
	aH = l
	aZ = P
	aI = ag
	aJ = ah
f:
	dW = m.G1
	if dW == 0 {
		goto X
	}
	aj = aG
	aK = g
	aL = ai
	aM = aH
	a0 = aZ
	aN = aI
	aO = aJ
g:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(k == 6) != 0 {
		goto Y
	}
Z:
	et = m.G1
	if et == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 36
	bH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eD = *(*float64)(unsafe.Add(a, uint32(j)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bI
	p = bO
	a1 = bJ
	Q = bK
	i = eD
	R = bL
	a2 = bM
	a3 = bN
	goto m
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = x
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = w
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 36
	m.StepsLeft = b
	return 0
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	k = bV
	goto o
p:
	bX = m.G0
	a4 = bX - 16
	m.G0 = a4
	a5 = 2
	S = base.B2i32(e < a5)
	q = a4
	T = a5
	goto q
r:
	if S != 0 {
		aj = e
		aK = p
		aL = S
		aM = Q
		a0 = i
		aN = R
		aO = T
		goto g
	}
	a6 = 1
	if e != 2 {
		goto ab
	}
	al = T
	a7 = a6
ac:
	if a7 == 0 {
		aj = e
		aK = p
		aL = a6
		aM = Q
		a0 = i
		aN = R
		aO = al
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1 = *(*int32)(unsafe.Add(a, _consts[14]))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	g = b2
	U = 0
	V = b1
	d = b0
	h = al
	goto s
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = bZ
	a7 = base.B2i32(e == 3)
	goto ac
t:
	m.StepsLeft = b - 1
	b4 = Fn7598(m, g, V)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		r = e
		s = g
		t = U
		u = V
		z = i
		v = d
		w = h
		x = 0
		goto a
	}
	am = b4
	goto u
v:
	W = am
	goto w
x:
	if W != 0 {
		aG = e
		ai = U
		aH = W
		aZ = i
		aI = d
		aJ = h
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[14]))
	X = 0
	Y = b8
	goto y
z:
	m.StepsLeft = b - 1
	ca = Fn7598(m, d, Y)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cb = m.G1
	if cb == a9 {
		r = e
		s = g
		t = X
		u = Y
		z = i
		v = d
		w = h
		x = a9
		goto a
	}
	l = ca
	goto A
B:
	if l&-3 == 0 {
		aG = e
		ai = X
		aH = l
		aZ = i
		aI = d
		aJ = h
		goto f
	}
	if e == 2 {
		goto ad
	}
	ba = h
ae:
	G = ba
	Z = base.B2i32(d&1 == 0)
	goto C
ad:
	ba = 4598323
	goto ae
D:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 2) != 0 {
		goto af
	}
	bb = Z
ag:
	A = bb
	goto E
af:
	m.StepsLeft = b - 1
	cf = Fn7407(m, d)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		r = G
		s = g
		t = Z
		u = l
		z = i
		v = d
		w = h
		x = 2
		goto a
	}
	bb = cf
	goto ag
F:
	bc = 0
	ci = m.G1
	if ci == 2 {
		goto ah
	}
	c = G
	bd = bc
	y = float64(0)
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	B = bc
ak:
	cw = m.G1
	if cw != 0 {
		goto al
	}
	ao = base.B2i32(c == 0)
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	ap = ao
ao:
	cz = m.G1
	bg = 0
	if base.B2i32(cz == bg)|base.B2i32(B == bg) != 0 {
		goto ap
	}
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	bh = ap
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	C = bh
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
aw:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(B == 1) != 0 {
		goto ax
	}
	aV = y
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
	aW = aV
aA:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(B == 2) != 0 {
		goto aB
	}
	aX = aW
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	aY = aX
aE:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(B == 3) != 0 {
		goto aF
	}
aG:
	cN = m.G1
	if cN == 0 {
		goto aH
	}
	bB = aY
aI:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(B == 4) != 0 {
		goto aJ
	}
	bk = c
aK:
	cR = m.G1
	if cR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c1 = m.G1
	if c1 == 1 {
		r = G
		s = g
		t = A
		u = l
		z = i
		v = d
		w = h
		x = 3
		goto a
	}
	f = E
	goto G
ah:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	eE = *(*float64)(unsafe.Add(a, uint32(an)+8))
	co = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c = cn
	bd = co
	y = eE
	goto ai
c:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = I
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = H
	*(*float64)(unsafe.Add(a, uint32(aq)+8)) = O
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	E = float64(0)
	goto b
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	B = cv
	goto ak
al:
	ao = bd
	goto am
an:
	if ao == 0 {
		goto aM
	}
aN:
	be = 0
	bf = base.B2i32(c&1 == be)
	if bf == be {
		goto aO
	}
	ap = bf
	goto ao
aM:
	cy = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		bh = cy
		goto as
	}
	goto aN
aO:
	E = base.F64_convert_i32_s(c >> 1)
	goto b
ap:
	m.StepsLeft = b - 1
	Fn5098(m, c, 25187701)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		H = ap
		O = y
		I = 0
		goto c
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	C = cD&31 - 4
	goto au
av:
	switch C {
	case 0:
		goto aP
	case 1:
		aY = y
		goto aE
	default:
		bB = y
		goto aI
	case 6:
	case 11:
		aW = y
		goto aA
	}
	goto aw
aP:
	eF = *(*float64)(unsafe.Add(a, uint32(c+12)))
	E = eF
	goto b
ax:
	m.StepsLeft = b - 1
	eG = Fn4233(m, c)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cG = m.G1
	if cG == bi {
		H = C
		O = y
		I = bi
		goto c
	}
	aV = eG
	goto ay
az:
	E = aV
	goto b
aB:
	m.StepsLeft = b - 1
	eH = Fn7645(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		H = C
		O = aW
		I = 2
		goto c
	}
	aX = eH
	goto aC
aD:
	E = aX
	goto b
aF:
	m.StepsLeft = b - 1
	Fn5098(m, c, 25187701)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		H = C
		O = aY
		I = 3
		goto c
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bj = 4
	m.StepsLeft = b - 1
	cP = Fn7622(m, c, bj, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		H = C
		O = bB
		I = bj
		goto c
	}
	bk = cP
	goto aK
aL:
	eI = *(*float64)(unsafe.Add(a, uint32(bk+12)))
	E = eI
	goto b
H:
	aa = G
	goto I
J:
	if aa != 0 {
		ar = aa
		goto h
	}
	bl = base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bl != 0 {
		aE = bl
		P = f
		goto e
	}
	bm = base.F64_lt(f, float64(2.298874e+06))
	if bm != 0 {
		ar = bm
		goto h
	}
	bn = base.B2i32(base.F64_gt(f, float64(2.426355e+06)) == 0)
	if base.F64_gt(f, float64(2.426355e+06)) == 0 {
		aE = bn
		P = f
		goto e
	}
	ar = bn
h:
	as = ar
	goto K
L:
	J = 0
	c5 = m.G1
	if c5 == 2 {
		goto aQ
	}
	L = 25288944
	D = J
	bo = J
	bp = J
	at = J
aR:
	df = m.G1
	if df == 2 {
		goto aS
	}
	ab = J
aT:
	dm = m.G1
	if dm == 0 {
		goto aU
	}
	au = bo
	n = bp
aV:
	dq = m.G1
	if dq == 0 {
		goto aW
	}
	ac = au
aX:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(ab == br) != 0 {
		goto aY
	}
	ad = ac
aZ:
	du = m.G1
	if du == 0 {
		goto a0
	}
	ae = at
a1:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(ab == 1) != 0 {
		goto a2
	}
	av = D
a3:
	dz = m.G1
	if dz == 0 {
		goto a4
	}
	aw = L
	ax = av
	ay = ad
a5:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(ab == 2) != 0 {
		goto a6
	}
i:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
j:
	dP = m.G1
	if dP == 1 {
		r = as
		s = g
		t = A
		u = l
		z = f
		v = d
		w = h
		x = 4
		goto a
	}
	goto M
aQ:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	db = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+16))
	de = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = da
	D = de
	bo = db
	bp = dc
	at = dd
	goto aR
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aD
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	goto j
aS:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ab = dl
	goto aT
aU:
	dn = m.G0
	bq = dn - 16
	m.G0 = bq
	m.StepsLeft = b - 1
	do = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	au = base.B2i32(dp&-3 == 0)
	n = bq
	goto aV
aW:
	if au != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	ac = n + 8
	goto aX
aY:
	m.StepsLeft = b - 1
	ds = Fn11098(m, ac)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		az = L
		aA = D
		aB = ac
		aC = at
		aD = 0
		goto d
	}
	ad = ds
	goto aZ
a0:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = dv
	goto a1
a2:
	m.StepsLeft = b - 1
	dx = Fn5044(m, 0, ad, ae, L, D)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dy = m.G1
	if dy == bs {
		az = L
		aA = D
		aB = ad
		aC = ae
		aD = bs
		goto d
	}
	av = dx
	goto a3
a4:
	dA = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	dB = *(*int32)(unsafe.Add(a, _consts[16]))
	aw = dA
	ax = dB
	ay = n + 12
	goto a5
a6:
	bt = 1
	m.StepsLeft = b - 1
	dD = Fn10953(m, aw, ax, bt, ay)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bt {
		az = aw
		aA = ax
		aB = ay
		aC = ae
		aD = 2
		goto d
	}
	goto i
a7:
	m.G0 = n + 16
	goto j
N:
	bC = f
	goto O
P:
	af = q + 12
	ag = q + 8
	ah = q + 4
	goto Q
R:
	m.StepsLeft = b - 1
	dT = Fn466(m, g, A, P, af, ag, ah, q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		r = af
		s = g
		t = A
		u = l
		z = P
		v = ag
		w = ah
		x = 5
		goto a
	}
	aF = dT
	goto S
T:
	bu = 6
	goto U
V:
	bv = A
	goto W
X:
	m.G0 = q + 16
	m.StepsLeft = b
	return ai
Y:
	bw = 2
	dY = m.G1
	if dY == bw {
		goto a8
	}
	ak = aj
	aQ = bw
	aR = 3
a9:
	d6 = m.G1
	if d6 == 2 {
		goto ba
	}
	aS = 0
bb:
	ed = m.G1
	bx = 0
	if base.B2i32(ed == bx)|base.B2i32(aS == bx) != 0 {
		goto bc
	}
	aT = ak
bd:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aS == 1) != 0 {
		goto be
	}
bf:
	ei = m.G1
	if ei == 0 {
		goto bg
	}
bh:
	es = m.G1
	if es == 1 {
		r = aj
		s = aK
		t = aL
		u = aM
		z = a0
		v = aN
		w = aO
		x = 6
		goto a
	}
	goto Z
a8:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ak = d3
	aQ = d4
	aR = d5
	goto a9
k:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bA
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto bh
ba:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	aS = ec
	goto bb
bc:
	m.StepsLeft = b - 1
	ee = Fn10800(m, ak, aQ, aR)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bz = ak
		bA = 0
		goto k
	}
	aT = ee
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5210(m, aT)
	a = m.M
	b = m.StepsLeft
	by = 1
	eh = m.G1
	if eh == by {
		bz = aT
		bA = by
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn481(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bF, bG, bH, bI, bJ, l, bK, bL, bM, bN, bO, b, ap, aq, W int32
	var ar, bP, bQ, bR, bS, bT, bU, bV, j, bW, bX, as, at, E, F, g int32
	var bY, au, bZ, av, G, b0, b1, b2, b3, b4, H, b5, b6, b7, d, aw int32
	var ax, b8, b9, ca, cb, cc, cd, ce, ay, cf, cg, az, aA, I, aB, h int32
	var ch, ci, cj, X, aC, aD, z, aE, aF, Y, aG, aH, ck, aI, aJ, Z int32
	var cl, aK, cm, cn, aL, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, J, cA, cB, cC, cD, cE, cF, aM, A, cG, cH, f, n, cI, aN int32
	var cJ, k, cK, aO, cL, cM, aP, aQ, aR, aS, aa, aT, aU, aV, aW, aX int32
	var aY, aZ, ab, cN, cO, a0, a1, a2, cP, a3, cQ, cR, cS, a4, cT, a5 int32
	var ac, cU, K, cV, cW, cX, cY, cZ, L, c0, c1, c2, e, a6, a7, c3 int32
	var c4, c5, c6, c7, c8, c9, a8, da, db, a9, ba, N, bb, i, dc, dd int32
	var de, ad, bc, bd, B, be, bf, ae, bg, bh, df, bi, bj, af, dg, bk int32
	var dh, di, bl, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, O int32
	var dv, dw, dx, dy, ag, ah, dz, dA, o, P, dB, dC, ai, bm, Q, bn int32
	var dD, dE, R, dF, bo, dG, dH, S, dI, bp, dJ, C, dK, dL, dM, aj int32
	var dN, T, dO, dP, dQ, dR, U, bq, dS, br, bs, dT, p, q, r, s int32
	var t, dU, dV, dW, dX, dY, dZ, u, d0, d1, d2 int32
	var d3, v, d4, ak, d5, bt, d6, w, V, bu, bv, bw, bx, by, bz, al float64
	var bA, bB, am, d7, an, d8, bC, D, bD, ao, x float64
	var bE int64
	y = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	b = l0
	ap = y
	aq = y
	W = y
	ar = y
	v = float64(0)
l:
	bP = m.G1
	if bP == 2 {
		goto m
	}
	j = y
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	E = ap
	F = aq
	g = ar
p:
	bY = m.G1
	if F != 0 {
		goto q
	}
	au = 1
r:
	if au != 0 {
		goto s
	}
	A = E
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	f = F
	n = W
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	k = A
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	w = v
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	ac = k
	am = w
B:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	ag = ac
	ah = n
	D = am
d:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	o = ag
	P = ah
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	R = P
H:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	S = R
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	bp = S
L:
	dJ = m.G1
	if base.B2i32(dJ == 0)&base.B2i32(uint32(f) < 2) != 0 {
		U = b
		goto b
	}
	C = bp
c:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	aj = b
N:
	dN = m.G1
	if dN == 0 {
		goto O
	}
	T = aj
	ao = D
P:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	U = T
b:
	bq = 1
	dS = m.G1
	if dS != 0 {
		goto T
	}
	br = o<<(uint(bq)%32) | bq
U:
	bs = br
V:
	dT = m.G1
	if dT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d3 = *(*float64)(unsafe.Add(a, uint32(l)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = bK
	ap = bL
	aq = bM
	W = bN
	ar = bO
	v = d3
	goto l
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = x
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 28
	m.StepsLeft = c
	return 0
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	j = bV
	goto n
o:
	bX = m.G0
	as = bX - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	E = at
	F = base.B2i32(at&128 == 0)
	g = as
	goto p
q:
	au = bY
	goto r
s:
	bZ = m.G1
	av = 0
	if base.B2i32(bZ == av)|base.B2i32(j == av) != 0 {
		goto X
	}
Y:
	cE = m.G1
	if cE != 0 {
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = cF
aa:
	A = aM
	goto t
X:
	G = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	d = b
	aw = G
	ax = G
	ak = float64(0)
ac:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	ay = G
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	I = aw
	aB = G
	h = ax
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	Z = I
ai:
	cl = m.G1
	aK = 0
	if base.B2i32(cl == aK)|base.B2i32(ay == aK) != 0 {
		goto aj
	}
	bt = ak
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
e:
	ct = m.G1
	if ct == 0 {
		goto am
	}
f:
	cD = m.G1
	if cD == 1 {
		p = b
		q = E
		r = F
		s = W
		x = v
		t = 0
		goto a
	}
	goto Y
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d4 = *(*float64)(unsafe.Add(a, uint32(H)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d = b5
	aw = b7
	ax = b6
	ak = d4
	goto ac
an:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(J)+12)) = ak
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto f
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ay = ce
	goto ae
af:
	cg = m.G0
	az = cg - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aA
	aB = aA & 4
	h = az
	goto ag
ah:
	if aB != 0 {
		goto e
	}
	if I&2 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I | 2
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = 63
	aD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	z = X&aC - aD + int32(uint32(X)>>12)&31*3600 + int32(uint32(X)>>6)&aC*60
	aE = 86400
	if 86399 < uint32(z) {
		goto ap
	}
	aF = z
aq:
	if z < 0 {
		goto ar
	}
	Y = aF
as:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	aG = Y
	aH = aD
at:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = aG + aH
	if aI < 0 {
		goto au
	}
	aJ = base.B2i32(86399 < uint32(aI))
av:
	Z = ck + aJ
	goto ai
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = cj
	aH = ci
	goto at
ap:
	aF = z - aE
	goto aq
ar:
	Y = z + aE
	goto as
au:
	aJ = -1
	goto av
aj:
	m.StepsLeft = c - 1
	d5 = Fn486(m, d)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto an
	}
	bt = d5
	goto ak
al:
	aL = 4
	m.StepsLeft = c - 1
	Fn484(m, Z, bt, h+12, h+8, h+aL)
	a = m.M
	c = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp | aL
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cq&131071 | cr<<22 | cs<<17
	goto e
am:
	m.G0 = h + 16
	goto f
Z:
	aM = E
	goto aa
u:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = cH
	n = A & 128
	goto v
w:
	if n != 0 {
		ac = A
		am = v
		goto B
	}
	aN = A & 4
	if aN != 0 {
		ag = aN
		ah = n
		D = v
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = cJ
	goto x
y:
	m.StepsLeft = c - 1
	d6 = Fn483(m, b)
	a = m.M
	c = m.StepsLeft
	aO = 1
	cL = m.G1
	if cL == aO {
		p = b
		q = k
		r = f
		s = n
		x = v
		t = aO
		goto a
	}
	w = d6
	goto z
A:
	aP = g + 12
	aQ = g + 8
	aR = g + 4
	V = base.F64_convert_i32_s(k)
	if uint32(k-538000001) < 3392967295 {
		goto g
	}
	if base.B2i32(base.F64_le(w, V) == 0)&base.F64_ne(w, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto g
	}
	aS = k << 2
	aa = aS - 6884477
	if aa < 0 {
		goto aw
	}
	aW = 146097
	aX = base.I32_div_u_s(aa, aW)
	aY = aa - aX*aW
	aZ = aX
ax:
	bE = base.I64_extend_i32_u(aY|3) * 2939745
	ab = base.I32_wrap_i64(bE)
	cN = base.B2i32(3598247879 < uint32(ab))
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_wrap_i64(int64(uint64(bE)>>32)) + aZ*100 + cN
	cO = base.I32_div_u_s(ab, int32(11758980))
	a0 = cO*2141 + 197913
	a1 = int32(uint32(a0) >> 16)
	if 3598247879 < uint32(ab) {
		goto ay
	}
	a2 = a1
az:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = a2
	cP = base.I32_div_u_s(a0&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cP + 1
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR | 4
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = cS << 22
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = a4 | cT<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	ag = a5
	ah = a4
	D = w
	goto d
g:
	if base.F64_gt(w, V) == 0 {
		goto aB
	}
	bv = V
aC:
	bw = base.F64_add(bv, float64(1524))
	bx = float64(365.25)
	by = base.F64_floor(base.F64_div(base.F64_add(bw, float64(-122.1)), bx))
	bz = base.F64_sub(bw, base.F64_floor(base.F64_mul(by, bx)))
	al = base.F64_floor(base.F64_div(bz, float64(30.6001)))
	a3 = base.F64_le(al, float64(13))
	if a3 != 0 {
		goto aD
	}
	bA = float64(-4715)
aE:
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_trunc_sat_f64_s(base.F64_add(by, bA))
	if a3 != 0 {
		goto aF
	}
	bB = float64(-13)
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.I32_trunc_sat_f64_s(base.F64_add(al, bB))
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.I32_trunc_sat_f64_s(base.F64_sub(bz, base.F64_floor(base.F64_mul(al, float64(30.6001)))))
	goto aA
aw:
	aT = 6884476 - aS
	aU = 146097
	aV = base.I32_div_u_s(aT, aU)
	aY = aV*aU - aT + 146096
	aZ = aV ^ -1
	goto ax
ay:
	a2 = a1 - 12
	goto az
aB:
	bu = base.F64_floor(base.F64_div(base.F64_add(V, float64(-1.86721625e+06)), float64(36524.25)))
	bv = base.F64_sub(base.F64_add(bu, base.F64_convert_i32_s(k+1)), base.F64_floor(base.F64_mul(bu, float64(0.25))))
	goto aC
aD:
	bA = float64(-4716)
	goto aE
aF:
	bB = float64(-1)
	goto aG
C:
	K = 0
	cV = m.G1
	if cV == 2 {
		goto aH
	}
	e = b
	a6 = K
	a7 = K
	an = float64(0)
aI:
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	a8 = K
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	N = a6
	bb = K
	i = a7
aM:
	dc = m.G1
	if dc == 0 {
		goto aN
	}
	af = N
aO:
	dg = m.G1
	bk = 0
	if base.B2i32(dg == bk)|base.B2i32(a8 == bk) != 0 {
		goto aP
	}
	bC = an
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
h:
	do = m.G1
	if do == 0 {
		goto aS
	}
i:
	dy = m.G1
	if dy == 1 {
		p = b
		q = ac
		r = f
		s = n
		x = am
		t = 2
		goto a
	}
	goto D
aH:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d7 = *(*float64)(unsafe.Add(a, uint32(L)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = c0
	a6 = c2
	a7 = c1
	an = d7
	goto aI
aT:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(O)+12)) = an
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	goto i
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a8 = c9
	goto aK
aL:
	db = m.G0
	a9 = db - 16
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	N = ba
	bb = ba & 4
	i = a9
	goto aM
aN:
	if bb != 0 {
		goto h
	}
	if N&2 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N | 2
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = 63
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	B = ad&bc - bd + int32(uint32(ad)>>12)&31*3600 + int32(uint32(ad)>>6)&bc*60
	be = 86400
	if 86399 < uint32(B) {
		goto aV
	}
	bf = B
aW:
	if B < 0 {
		goto aX
	}
	ae = bf
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	bg = ae
	bh = bd
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = bg + bh
	if bi < 0 {
		goto a0
	}
	bj = base.B2i32(86399 < uint32(bi))
a1:
	af = df + bj
	goto aO
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bg = de
	bh = dd
	goto aZ
aV:
	bf = B - be
	goto aW
aX:
	ae = B + be
	goto aY
a0:
	bj = -1
	goto a1
aP:
	m.StepsLeft = c - 1
	d8 = Fn486(m, e)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aT
	}
	bC = d8
	goto aQ
aR:
	bl = 4
	m.StepsLeft = c - 1
	Fn484(m, af, bC, i+12, i+8, i+bl)
	a = m.M
	c = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dk | bl
	dl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dl&131071 | dm<<22 | dn<<17
	goto h
aS:
	m.G0 = i + 16
	goto i
E:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = dA
	P = base.B2i32(f == 0)
	goto F
G:
	if P != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = P
	bn = dC & 31
a2:
	switch bn - 10 {
	case 0:
		C = Q
		goto c
	default:
	case 5:
		goto a3
	case 11:
		bp = Q
		goto L
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	dE = *(*int32)(unsafe.Add(a, _consts[17]))
	R = dE
	goto H
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if dD == 1 {
		U = b
		goto b
	}
	C = Q
	goto c
j:
	ai = base.I32_rotl(f, int32(31))
	if int32(1)<<(uint(ai)%32)&43 != 0 {
		goto a5
	}
	bm = 0
a6:
	if bm != 0 {
		goto a4
	}
	Q = ai
	bn = f&1 | 20
	goto a2
a5:
	bm = base.B2i32(uint32(ai) <= 5)
	goto a6
I:
	bo = 1
	m.StepsLeft = c - 1
	dG = Fn10834(m, f, R, bo, g)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == bo {
		p = b
		q = o
		r = f
		s = R
		x = D
		t = 3
		goto a
	}
	S = dG
	goto J
K:
	if S == 0 {
		C = S
		goto c
	}
	U = b
	goto b
M:
	m.StepsLeft = c - 1
	dL = Fn488(m, b)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		p = b
		q = o
		r = f
		s = C
		x = D
		t = 4
		goto a
	}
	aj = dL
	goto N
O:
	if aj != 0 {
		goto a7
	}
	bD = float64(-1)
a8:
	T = g + 12
	ao = bD
	goto P
a7:
	bD = float64(1)
	goto a8
Q:
	m.StepsLeft = c - 1
	Fn522(m, f, o, ao, T)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		p = T
		q = o
		r = f
		s = C
		x = ao
		t = 5
		goto a
	}
	goto R
S:
	dR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = dR
	goto V
T:
	br = U
	goto U
W:
	m.G0 = g + 16
	m.StepsLeft = c
	return bs
}
func Fn553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, dS, dT, dU, dV, dW, ac, dX, dY, dZ, d0, d1, s, ad, bB, ae int32
	var av, d2, d3, d4, d5, d6, d7, d8, f, d9, cn, bC, ea, eb, ec, ed int32
	var ee, aw, ef, eg, eh, ei, o, c, co, cp, ej, ek, el, em, en, eo int32
	var ep, bD, eq, cq, C, t, er, es, bE, bF, D, et, cr, cs, bG, ct int32
	var eu, bH, ev, bI, bJ, ew, ex, ax, ay, bK, az, ey, cu, ez, eA, cv int32
	var E, F, u, G, eB, cw, cx, cy, cz, eC, eD, bL, eE, cA, eF, eG int32
	var cB, cC, cD, cE, cF, eH, eI, eJ, eK, eL, eM, aA, eN, eO, eP, cG int32
	var eQ, p, eR, cH, bM, eS, eT, eU, eV, eW, aB, eX, eY, eZ, e0, q int32
	var d, cI, cJ, e1, e2, e3, e4, e5, e6, e7, bN, e8, cK, H, v, e9 int32
	var fa, bO, bP, I, fb, cL, cM, bQ, cN, fc, bR, fd, bS, bT, fe, ff int32
	var aC, aD, bU, aE, fg, cO, fh, fi, cP, J, K, w, L, fj, cQ, cR int32
	var cS, cT, fk, fl, bV, fm, cU, fn, fo, cV, cW, cX, cY, cZ, fp, fq int32
	var fr, fs, ft, fu, aF, fv, fw, fx, c0, c1, fy, g, fz, bW, fA, fB int32
	var fC, fD, fE, aG, fF, fG, fH, fI, r, e, c2, c3, fJ, fK, fL, fM int32
	var fN, fO, fP, bX, fQ, c4, N, x, fR, fS, bY, bZ, O, fT, c5, c6 int32
	var b0, c7, fU, b1, fV, b2, b3, fW, fX, aH, aI, b4, aJ, fY, c8, fZ int32
	var f0, c9, P, Q, y, R, f1, da, db, dc, dd, f2, f3, b5, f4, de int32
	var f5, f6, df, dg, dh, di, dj, f7, f8, f9, ga, gb, gc, aK, gd, ge int32
	var gf, dk, gg, h, gh, aL, gi, gj, af, gk, dl, gl, gm, gn, b6, gp int32
	var b7, gq, gr, ag, gs, ah, gt, gu, gv, gw, gx, S, gy, gz, gA, gB int32
	var gC, gD, b8, T, aM, dm, aN, aO, gE, gF, gG, gH, gI, gJ, gK, ai int32
	var gL, gM, aP, aQ, z, gN, dn, gO, gP, do, gQ, gR, aR, gS, dp, gT int32
	var gU, b9, dq, gV, gW, dr, ds, gX, aS, aT, aU, gY, gZ, g0, aj, g1 int32
	var ca, g2, g3, aV, g4, g5, g6, aW, g7, dt, aX, aY, aZ, a0, a1, g8 int32
	var g9, ha, hb, hc, hd, U, he, hf, hg, du, hh, a2, hi, hj, hk, dv int32
	var dw, a3, hl, hm, ak, hn, dx, ho, hp, hq, cb, hr, cc, hs, ht, al int32
	var hu, am, hv, hw, hx, hy, hz, V, hA, hB, hC, hD, hE, hF, cd, W int32
	var a4, dy, a5, a6, hG, hH, hI, hJ, hK, hL, hM, an, hN, hO, a7, a8 int32
	var A, hP, dz, hQ, hR, dA, hS, hT, a9, hU, dB, hV, hW, ce, dC, hX int32
	var hY, dD, dE, hZ, ba, bb, bc, h0, h1, h2, ao, h3, cf, h4, h5, bd int32
	var h6, h7, h8, be, h9, dF, bf, bg, bh, bi, bj, ia, ib, ic, id, ie int32
	var ig, X, ih, ii, ij, dG, ik, Y, il, im, in, dH, io, cg, ip, iq int32
	var ap, ir, dI, is, it, iu, ch, iv, ci, iw, ix, bk, iy, aq, iz, iA int32
	var iB, iC, iD, Z, iE, iF, iG, iH, iI, iJ, cj, aa, bl, dJ, bm, bn int32
	var iK, iL, iM, iN, iO, iP, iQ, ar, iR, iS, bo, bp, B, iT, dK, iU int32
	var iV, dL, iW, iX, bq, iY, dM, iZ, i0, ck, dN, i1, i2, dO, dP, i3 int32
	var br, bs, bt, i4, i5, i6, as, i7, cl, i8, i9, bu, ja, jb, jc, bv int32
	var jd, dQ, bw, bx, by, bz, bA, je, jf, jg, jh, ji, jj, ab, jk, jl int32
	var jm, dR, jn, cm, jo, jp, jq, jr, i, j, k, l, n, js, jt, ju int32
	var jv, jw, jx, at, jy, jz, jA int32
	_ = jp
	au = 0
	dS = m.G1
	if dS == 2 {
		goto u
	}
	s = l0
	ad = l1
	bB = au
	ae = au
	av = au
v:
	d2 = m.G1
	if d2 == 2 {
		goto w
	}
	f = au
x:
	d9 = m.G1
	cn = 0
	if base.B2i32(d9 == cn)|base.B2i32(f == cn) != 0 {
		goto y
	}
	p = bB
z:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	g = av
B:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	h = s
D:
	gh = m.G1
	if gh != 0 {
		goto E
	}
	aL = base.B2i32(p == 2)
F:
	gi = m.G1
	if gi == 0 {
		goto G
	}
	af = aL
H:
	gk = m.G1
	if af != 0 {
		goto I
	}
	dl = 1
J:
	if dl != 0 {
		goto K
	}
	b7 = af
L:
	gq = m.G1
	if gq == 0 {
		goto M
	}
	ag = b7
N:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	a2 = p
P:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	dv = a2
R:
	dw = dv
	a3 = ag
S:
	hl = m.G1
	if hl == 0 {
		goto T
	}
	ak = dw
U:
	hn = m.G1
	if ak != 0 {
		goto V
	}
	dx = 1
W:
	if dx != 0 {
		goto X
	}
	cc = ak
Y:
	hs = m.G1
	if hs == 0 {
		goto Z
	}
	al = cc
aa:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
	Y = a3
ac:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
	dH = al
ae:
	io = m.G1
	if io != 0 {
		goto af
	}
	cg = base.B2i32(h == 2)
ag:
	ip = m.G1
	if ip == 0 {
		goto ah
	}
	ap = cg
ai:
	ir = m.G1
	if ap != 0 {
		goto aj
	}
	dI = 1
ak:
	if dI != 0 {
		goto al
	}
	ci = ap
am:
	iw = m.G1
	if iw == 0 {
		goto an
	}
	bk = ci
ao:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
	cm = h
aq:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 11) != 0 {
		goto ar
	}
h:
	jr = m.G1
	if jr == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 20
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	s = dX
	ad = d1
	bB = dY
	ae = dZ
	av = d0
	goto v
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = n
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(at))) = i
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = l
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 20
	m.StepsLeft = b
	return 0
w:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	f = d8
	goto x
y:
	bC = 0
	ea = m.G1
	if ea == 2 {
		goto at
	}
	o = 1
	c = s
	co = bC
	cp = bC
au:
	ej = m.G1
	if ej == 2 {
		goto av
	}
	bD = bC
aw:
	eq = m.G1
	if eq == 0 {
		goto ax
	}
	C = co
	t = cp
ay:
	er = m.G1
	if er == 0 {
		goto az
	}
	ax = o
	ay = c
	bK = C
	az = t
aA:
	ey = m.G1
	cu = 0
	if base.B2i32(ey == cu)|base.B2i32(bD == cu) != 0 {
		goto aB
	}
	cv = bK
aC:
	E = ax
	F = ay
	u = cv
	G = az
b:
	eB = m.G1
	if eB == 0 {
		goto aD
	}
	cw = E
	cx = F
	cy = u
	cz = G
aE:
	eC = m.G1
	if eC == 0 {
		goto aF
	}
	bL = cw
aG:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(bD == 1) != 0 {
		goto aH
	}
aI:
	eG = m.G1
	if eG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eQ = m.G1
	if eQ == 1 {
		i = s
		j = bB
		k = ae
		l = av
		n = 0
		goto a
	}
	p = cG
	goto z
at:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(aw)))
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	o = ef
	c = ei
	co = eg
	cp = eh
	goto au
j:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = cF
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cB
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cE
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cG = 0
	goto i
av:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bD = ep
	goto aw
ax:
	cq = 2
	C = cq
	t = base.B2i32(c == cq)
	goto ay
az:
	if t != 0 {
		E = o
		F = c
		u = C
		G = t
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if es == 0 {
		cw = o
		cx = c
		cy = C
		cz = t
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bE <= o {
		E = o
		F = c
		u = C
		G = t
		goto b
	}
	if o < 0 {
		goto aK
	}
	D = o
aL:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if et&32 == 0 {
		goto aM
	}
	ct = 2
	eu = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bH = *(*int32)(unsafe.Add(a, uint32(eu+D<<(uint(ct)%32))))
	if bH == -1 {
		E = D
		F = c
		u = ct
		G = bH
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bI = bH
	bJ = ev
aN:
	ew = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ex = *(*int32)(unsafe.Add(a, uint32(bJ+D<<2)))
	ax = ex - bI
	ay = ew
	bK = bJ
	az = bI
	goto aA
aK:
	bF = o + bE
	if bF <= 0 {
		E = bF
		F = c
		u = C
		G = t
		goto b
	}
	D = bF
	goto aL
aM:
	cr = 2
	cs = c + 36
	bG = *(*int32)(unsafe.Add(a, uint32(cs+D<<(uint(cr)%32))))
	if bG == -1 {
		E = D
		F = c
		u = cr
		G = bG
		goto b
	}
	bI = bG
	bJ = cs + bE<<2
	goto aN
aB:
	m.StepsLeft = b - 1
	ez = Fn9590(m, ay, az, ax)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		cB = ax
		cC = ay
		cD = bK
		cE = az
		cF = 0
		goto j
	}
	cv = ez
	goto aC
aD:
	cG = u
	goto i
aF:
	eD = *(*int32)(unsafe.Add(a, _consts[18]))
	bL = eD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5036(m, bL, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	cA = 1
	eF = m.G1
	if eF == cA {
		cB = bL
		cC = cx
		cD = cy
		cE = cz
		cF = cA
		goto j
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cH = 2
	bM = 0
	eS = m.G1
	if eS == cH {
		goto aO
	}
	q = cH
	d = s
	cI = bM
	cJ = bM
aP:
	e1 = m.G1
	if e1 == 2 {
		goto aQ
	}
	bN = bM
aR:
	e8 = m.G1
	if e8 == 0 {
		goto aS
	}
	H = cI
	v = cJ
aT:
	e9 = m.G1
	if e9 == 0 {
		goto aU
	}
	aC = q
	aD = d
	bU = H
	aE = v
aV:
	fg = m.G1
	cO = 0
	if base.B2i32(fg == cO)|base.B2i32(bN == cO) != 0 {
		goto aW
	}
	cP = bU
aX:
	J = aC
	K = aD
	w = cP
	L = aE
c:
	fj = m.G1
	if fj == 0 {
		goto aY
	}
	cQ = J
	cR = K
	cS = w
	cT = L
aZ:
	fk = m.G1
	if fk == 0 {
		goto a0
	}
	bV = cQ
a1:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bN == 1) != 0 {
		goto a2
	}
a3:
	fo = m.G1
	if fo == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = 1
	fy = m.G1
	if fy == c1 {
		i = s
		j = p
		k = ae
		l = av
		n = c1
		goto a
	}
	g = c0
	goto B
aO:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	eY = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	q = eX
	d = e0
	cI = eY
	cJ = eZ
	goto aP
l:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cZ
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cY
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	c0 = 0
	goto k
aQ:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bN = e7
	goto aR
aS:
	cK = 2
	H = cK
	v = base.B2i32(d == cK)
	goto aT
aU:
	if v != 0 {
		J = q
		K = d
		w = H
		L = v
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if fa == 0 {
		cQ = q
		cR = d
		cS = H
		cT = v
		goto aZ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bO <= q {
		J = q
		K = d
		w = H
		L = v
		goto c
	}
	if q < 0 {
		goto a5
	}
	I = q
a6:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fb&32 == 0 {
		goto a7
	}
	cN = 2
	fc = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bR = *(*int32)(unsafe.Add(a, uint32(fc+I<<(uint(cN)%32))))
	if bR == -1 {
		J = I
		K = d
		w = cN
		L = bR
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bS = bR
	bT = fd
a8:
	fe = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ff = *(*int32)(unsafe.Add(a, uint32(bT+I<<2)))
	aC = ff - bS
	aD = fe
	bU = bT
	aE = bS
	goto aV
a5:
	bP = q + bO
	if bP <= 0 {
		J = bP
		K = d
		w = H
		L = v
		goto c
	}
	I = bP
	goto a6
a7:
	cL = 2
	cM = d + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(cM+I<<(uint(cL)%32))))
	if bQ == -1 {
		J = I
		K = d
		w = cL
		L = bQ
		goto c
	}
	bS = bQ
	bT = cM + bO<<2
	goto a8
aW:
	m.StepsLeft = b - 1
	fh = Fn9590(m, aD, aE, aC)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		cV = aC
		cW = aD
		cX = bU
		cY = aE
		cZ = 0
		goto l
	}
	cP = fh
	goto aX
aY:
	c0 = w
	goto k
a0:
	fl = *(*int32)(unsafe.Add(a, _consts[18]))
	bV = fl
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5036(m, bV, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fn = m.G1
	if fn == cU {
		cV = bV
		cW = cR
		cX = cS
		cY = cT
		cZ = cU
		goto l
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bW = 0
	fA = m.G1
	if fA == 2 {
		goto a9
	}
	r = 3
	e = s
	c2 = bW
	c3 = bW
ba:
	fJ = m.G1
	if fJ == 2 {
		goto bb
	}
	bX = bW
bc:
	fQ = m.G1
	if fQ == 0 {
		goto bd
	}
	N = c2
	x = c3
be:
	fR = m.G1
	if fR == 0 {
		goto bf
	}
	aH = r
	aI = e
	b4 = N
	aJ = x
bg:
	fY = m.G1
	c8 = 0
	if base.B2i32(fY == c8)|base.B2i32(bX == c8) != 0 {
		goto bh
	}
	c9 = b4
bi:
	P = aH
	Q = aI
	y = c9
	R = aJ
d:
	f1 = m.G1
	if f1 == 0 {
		goto bj
	}
	da = P
	db = Q
	dc = y
	dd = R
bk:
	f2 = m.G1
	if f2 == 0 {
		goto bl
	}
	b5 = da
bm:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(bX == 1) != 0 {
		goto bn
	}
bo:
	f6 = m.G1
	if f6 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gg = m.G1
	if gg == 1 {
		i = s
		j = p
		k = ae
		l = g
		n = 2
		goto a
	}
	h = dk
	goto D
a9:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(aG)))
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	r = fF
	e = fI
	c2 = fG
	c3 = fH
	goto ba
n:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = dj
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = di
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 16
	dk = 0
	goto m
bb:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bX = fP
	goto bc
bd:
	c4 = 2
	N = c4
	x = base.B2i32(e == c4)
	goto be
bf:
	if x != 0 {
		P = r
		Q = e
		y = N
		R = x
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if fS == 0 {
		da = r
		db = e
		dc = N
		dd = x
		goto bk
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bY <= r {
		P = r
		Q = e
		y = N
		R = x
		goto d
	}
	if r < 0 {
		goto bq
	}
	O = r
br:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fT&32 == 0 {
		goto bs
	}
	c7 = 2
	fU = *(*int32)(unsafe.Add(a, uint32(e+44)))
	b1 = *(*int32)(unsafe.Add(a, uint32(fU+O<<(uint(c7)%32))))
	if b1 == -1 {
		P = O
		Q = e
		y = c7
		R = b1
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e+48)))
	b2 = b1
	b3 = fV
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(b3+O<<2)))
	aH = fX - b2
	aI = fW
	b4 = b3
	aJ = b2
	goto bg
bq:
	bZ = r + bY
	if bZ <= 0 {
		P = bZ
		Q = e
		y = N
		R = x
		goto d
	}
	O = bZ
	goto br
bs:
	c5 = 2
	c6 = e + 36
	b0 = *(*int32)(unsafe.Add(a, uint32(c6+O<<(uint(c5)%32))))
	if b0 == -1 {
		P = O
		Q = e
		y = c5
		R = b0
		goto d
	}
	b2 = b0
	b3 = c6 + bY<<2
	goto bt
bh:
	m.StepsLeft = b - 1
	fZ = Fn9590(m, aI, aJ, aH)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		df = aH
		dg = aI
		dh = b4
		di = aJ
		dj = 0
		goto n
	}
	c9 = fZ
	goto bi
bj:
	dk = y
	goto m
bl:
	f3 = *(*int32)(unsafe.Add(a, _consts[18]))
	b5 = f3
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5036(m, b5, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	de = 1
	f5 = m.G1
	if f5 == de {
		df = b5
		dg = db
		dh = dc
		di = dd
		dj = de
		goto n
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aL = ae
	goto F
G:
	if aL != 0 {
		dw = p
		a3 = aL
		goto S
	}
	gj = *(*int32)(unsafe.Add(a, _consts[19]))
	af = gj
	goto H
I:
	dl = gk
	goto J
K:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(f == 3) != 0 {
		goto bu
	}
	b6 = af
bv:
	gp = m.G1
	if gp == 0 {
		goto bw
	}
bx:
	b7 = b6
	goto L
bu:
	m.StepsLeft = b - 1
	gm = Fn9946(m, 25220887, 6)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		i = h
		j = p
		k = af
		l = g
		n = 3
		goto a
	}
	b6 = gm
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[19])) = b6
	goto bx
M:
	m.StepsLeft = b - 1
	gr = Fn9954(m, b7)
	a = m.M
	b = m.StepsLeft
	ag = gr
	goto N
O:
	ah = 0
	gt = m.G1
	if gt == 2 {
		goto by
	}
	b8 = p
	T = 10
	aM = ah
	dm = ah
	aN = ah
	aO = ah
bz:
	gE = m.G1
	if gE == 2 {
		goto bA
	}
	ai = ah
bB:
	gL = m.G1
	if gL == 0 {
		goto bC
	}
	aQ = b8
	z = dm
bD:
	gN = m.G1
	dn = 0
	if base.B2i32(gN == dn)|base.B2i32(ai == dn) != 0 {
		goto bE
	}
	do = aQ
bF:
	gQ = m.G1
	if gQ == 0 {
		goto bG
	}
	aR = do
bH:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ai == 1) != 0 {
		goto bI
	}
bJ:
	gU = m.G1
	if gU == 0 {
		goto bK
	}
	aS = aR
	aT = aN
	aU = aO
bL:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(ai == 2) != 0 {
		goto bM
	}
	aj = aS
bN:
	g1 = m.G1
	if g1 != 0 {
		goto bO
	}
	ca = base.B2i32(aM == 0)
bP:
	g2 = m.G1
	if g2 == 0 {
		goto bQ
	}
	aV = aj
bR:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ai == 3) != 0 {
		goto bS
	}
bT:
	g6 = m.G1
	if g6 == 0 {
		goto bU
	}
	aW = aV
o:
	g7 = m.G1
	if g7 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		i = h
		j = p
		k = ag
		l = g
		n = 4
		goto a
	}
	a2 = du
	goto P
by:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 24
	gx = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	gz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(S)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b8 = gy
	T = gD
	aM = gz
	dm = gA
	aN = gB
	aO = gC
	goto bz
e:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = a1
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aX
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = a0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	du = 0
	goto p
bA:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ai = gK
	goto bB
bC:
	gM = m.G0
	aP = gM - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b8
	aQ = aP + 12
	z = aP
	goto bD
bE:
	m.StepsLeft = b - 1
	gO = Fn9568(m, aQ)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		aX = aQ
		aY = T
		aZ = aN
		a0 = aO
		a1 = 0
		goto e
	}
	do = gO
	goto bF
bG:
	gR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aR = gR
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn9573(m, aR)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gT = m.G1
	if gT == dp {
		aX = aR
		aY = T
		aZ = aN
		a0 = aO
		a1 = dp
		goto e
	}
	goto bJ
bK:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dq = b9 + 16
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if gV&32 != 0 {
		goto bW
	}
	dr = dq
bX:
	if aM != 0 {
		goto bY
	}
	ds = z + 8
bZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	aS = gX
	aT = dr
	aU = ds
	goto bL
bW:
	gW = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = gW
	goto bX
bY:
	ds = 0
	goto bZ
bM:
	m.StepsLeft = b - 1
	gZ = Fn4208(m, aT, aS, aU, 0, T, 7)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aX = aS
		aY = T
		aZ = aT
		a0 = aU
		a1 = 2
		goto e
	}
	aj = gZ
	goto bN
bO:
	ca = T
	goto bP
bQ:
	if ca != 0 {
		aW = aj
		goto o
	}
	if aj != 2 {
		aW = aj
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aV = g3
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4215(m, aV)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aX = aV
		aY = ca
		aZ = aT
		a0 = aU
		a1 = 3
		goto e
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.G0 = z + 16
	if aW == 2 {
		goto b0
	}
	dt = aW
b1:
	du = dt
	goto p
b0:
	dt = 1
	goto b1
Q:
	m.StepsLeft = b - 1
	hj = Fn5990(m, ad, ag, a2)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		i = h
		j = a2
		k = ag
		l = g
		n = 5
		goto a
	}
	dv = hj
	goto R
T:
	hm = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = hm
	goto U
V:
	dx = hn
	goto W
X:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 6) != 0 {
		goto b2
	}
	cb = ak
b3:
	hr = m.G1
	if hr == 0 {
		goto b4
	}
b5:
	cc = cb
	goto Y
b2:
	m.StepsLeft = b - 1
	hp = Fn9946(m, 25242493, 5)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		i = h
		j = ak
		k = a3
		l = g
		n = 6
		goto a
	}
	cb = hp
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[20])) = cb
	goto b5
Z:
	m.StepsLeft = b - 1
	ht = Fn9954(m, cc)
	a = m.M
	b = m.StepsLeft
	al = ht
	goto aa
ab:
	am = 0
	hv = m.G1
	if hv == 2 {
		goto b6
	}
	cd = g
	W = 10
	a4 = am
	dy = am
	a5 = am
	a6 = am
b7:
	hG = m.G1
	if hG == 2 {
		goto b8
	}
	an = am
b9:
	hN = m.G1
	if hN == 0 {
		goto ca
	}
	a8 = cd
	A = dy
cb:
	hP = m.G1
	dz = 0
	if base.B2i32(hP == dz)|base.B2i32(an == dz) != 0 {
		goto cc
	}
	dA = a8
cd:
	hS = m.G1
	if hS == 0 {
		goto ce
	}
	a9 = dA
cf:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(an == 1) != 0 {
		goto cg
	}
ch:
	hW = m.G1
	if hW == 0 {
		goto ci
	}
	ba = a9
	bb = a5
	bc = a6
cj:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(an == 2) != 0 {
		goto ck
	}
	ao = ba
cl:
	h3 = m.G1
	if h3 != 0 {
		goto cm
	}
	cf = base.B2i32(a4 == 0)
cn:
	h4 = m.G1
	if h4 == 0 {
		goto co
	}
	bd = ao
cp:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(an == 3) != 0 {
		goto cq
	}
cr:
	h8 = m.G1
	if h8 == 0 {
		goto cs
	}
	be = bd
q:
	h9 = m.G1
	if h9 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ik = m.G1
	if ik == 1 {
		i = h
		j = al
		k = a3
		l = g
		n = 7
		goto a
	}
	Y = dG
	goto ac
b6:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 24
	hz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(V)))
	hB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = hA
	W = hF
	a4 = hB
	dy = hC
	a5 = hD
	a6 = hE
	goto b7
f:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = bj
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bi
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 24
	dG = 0
	goto r
b8:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	an = hM
	goto b9
ca:
	hO = m.G0
	a7 = hO - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cd
	a8 = a7 + 12
	A = a7
	goto cb
cc:
	m.StepsLeft = b - 1
	hQ = Fn9568(m, a8)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bf = a8
		bg = W
		bh = a5
		bi = a6
		bj = 0
		goto f
	}
	dA = hQ
	goto cd
ce:
	hT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a9 = hT
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn9573(m, a9)
	a = m.M
	b = m.StepsLeft
	dB = 1
	hV = m.G1
	if hV == dB {
		bf = a9
		bg = W
		bh = a5
		bi = a6
		bj = dB
		goto f
	}
	goto ch
ci:
	ce = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dC = ce + 16
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	if hX&32 != 0 {
		goto cu
	}
	dD = dC
cv:
	if a4 != 0 {
		goto cw
	}
	dE = A + 8
cx:
	hZ = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ba = hZ
	bb = dD
	bc = dE
	goto cj
cu:
	hY = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = hY
	goto cv
cw:
	dE = 0
	goto cx
ck:
	m.StepsLeft = b - 1
	h1 = Fn4208(m, bb, ba, bc, 0, W, 7)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		bf = ba
		bg = W
		bh = bb
		bi = bc
		bj = 2
		goto f
	}
	ao = h1
	goto cl
cm:
	cf = W
	goto cn
co:
	if cf != 0 {
		be = ao
		goto q
	}
	if ao != 2 {
		be = ao
		goto q
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bd = h5
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn4215(m, bd)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		bf = bd
		bg = cf
		bh = bb
		bi = bc
		bj = 3
		goto f
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.G0 = A + 16
	if be == 2 {
		goto cy
	}
	dF = be
cz:
	dG = dF
	goto r
cy:
	dF = 1
	goto cz
ad:
	m.StepsLeft = b - 1
	im = Fn5990(m, ad, al, Y)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		i = h
		j = al
		k = Y
		l = g
		n = 8
		goto a
	}
	dH = im
	goto ae
af:
	cg = dH
	goto ag
ah:
	if cg != 0 {
		goto h
	}
	iq = *(*int32)(unsafe.Add(a, _consts[21]))
	ap = iq
	goto ai
aj:
	dI = ir
	goto ak
al:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(f == 9) != 0 {
		goto cA
	}
	ch = ap
cB:
	iv = m.G1
	if iv == 0 {
		goto cC
	}
cD:
	ci = ch
	goto am
cA:
	m.StepsLeft = b - 1
	it = Fn9946(m, 25170117, 5)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		i = h
		j = ap
		k = Y
		l = g
		n = 9
		goto a
	}
	ch = it
	goto cB
cC:
	*(*int32)(unsafe.Add(a, _consts[21])) = ch
	goto cD
an:
	m.StepsLeft = b - 1
	ix = Fn9954(m, ci)
	a = m.M
	b = m.StepsLeft
	bk = ix
	goto ao
ap:
	aq = 0
	iz = m.G1
	if iz == 2 {
		goto cE
	}
	cj = h
	aa = 10
	bl = aq
	dJ = aq
	bm = aq
	bn = aq
cF:
	iK = m.G1
	if iK == 2 {
		goto cG
	}
	ar = aq
cH:
	iR = m.G1
	if iR == 0 {
		goto cI
	}
	bp = cj
	B = dJ
cJ:
	iT = m.G1
	dK = 0
	if base.B2i32(iT == dK)|base.B2i32(ar == dK) != 0 {
		goto cK
	}
	dL = bp
cL:
	iW = m.G1
	if iW == 0 {
		goto cM
	}
	bq = dL
cN:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ar == 1) != 0 {
		goto cO
	}
cP:
	i0 = m.G1
	if i0 == 0 {
		goto cQ
	}
	br = bq
	bs = bm
	bt = bn
cR:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(ar == 2) != 0 {
		goto cS
	}
	as = br
cT:
	i7 = m.G1
	if i7 != 0 {
		goto cU
	}
	cl = base.B2i32(bl == 0)
cV:
	i8 = m.G1
	if i8 == 0 {
		goto cW
	}
	bu = as
cX:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(ar == 3) != 0 {
		goto cY
	}
cZ:
	jc = m.G1
	if jc == 0 {
		goto c0
	}
	bv = bu
s:
	jd = m.G1
	if jd == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jn = m.G1
	if jn == 1 {
		i = h
		j = bk
		k = Y
		l = g
		n = 10
		goto a
	}
	cm = dR
	goto aq
cE:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 24
	iD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(Z)))
	iF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cj = iE
	aa = iJ
	bl = iF
	dJ = iG
	bm = iH
	bn = iI
	goto cF
g:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bA
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bz
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 24
	dR = 0
	goto t
cG:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ar = iQ
	goto cH
cI:
	iS = m.G0
	bo = iS - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cj
	bp = bo + 12
	B = bo
	goto cJ
cK:
	m.StepsLeft = b - 1
	iU = Fn9568(m, bp)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		bw = bp
		bx = aa
		by = bm
		bz = bn
		bA = 0
		goto g
	}
	dL = iU
	goto cL
cM:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bq = iX
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn9573(m, bq)
	a = m.M
	b = m.StepsLeft
	dM = 1
	iZ = m.G1
	if iZ == dM {
		bw = bq
		bx = aa
		by = bm
		bz = bn
		bA = dM
		goto g
	}
	goto cP
cQ:
	ck = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = ck + 16
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
	if i1&32 != 0 {
		goto c2
	}
	dO = dN
c3:
	if bl != 0 {
		goto c4
	}
	dP = B + 8
c5:
	i3 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	br = i3
	bs = dO
	bt = dP
	goto cR
c2:
	i2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = i2
	goto c3
c4:
	dP = 0
	goto c5
cS:
	m.StepsLeft = b - 1
	i5 = Fn4208(m, bs, br, bt, 0, aa, 7)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		bw = br
		bx = aa
		by = bs
		bz = bt
		bA = 2
		goto g
	}
	as = i5
	goto cT
cU:
	cl = aa
	goto cV
cW:
	if cl != 0 {
		bv = as
		goto s
	}
	if as != 2 {
		bv = as
		goto s
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bu = i9
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4215(m, bu)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		bw = bu
		bx = cl
		by = bs
		bz = bt
		bA = 3
		goto g
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	m.G0 = B + 16
	if bv == 2 {
		goto c6
	}
	dQ = bv
c7:
	dR = dQ
	goto t
c6:
	dQ = 1
	goto c7
ar:
	m.StepsLeft = b - 1
	jp = Fn5990(m, ad, bk, cm)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		i = cm
		j = bk
		k = Y
		l = g
		n = 11
		goto a
	}
	goto h
as:
	m.StepsLeft = b
	return 1
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, cE, cF, cG, cH, cI, C, cJ, cK, cL, cM, cN, c, d, br, bs int32
	var bt, cO, cP, cQ, cR, cS, cT, cU, e, cV, cW, bu, aS, bv, cX, cY int32
	var cZ, D, ad, ae, c0, bw, bx, c1, c2, c3, c4, c5, aT, c6, c7, c8 int32
	var af, ag, by, c9, da, db, dc, dd, de, df, bz, dg, dh, bA, E, di int32
	var bB, dj, dk, aU, dl, dm, dn, do, bC, dp, dq, bD, aV, dr, ds, dt int32
	var du, dv, dw, aW, dx, dy, dz, bE, dA, ah, dB, ai, dC, dD, bF, aX int32
	var bG, dE, dF, dG, aj, F, dH, aY, dI, dJ, dK, dL, dM, G, dN, dO int32
	var dP, dQ, dR, f, H, o, bH, v, dS, dT, dU, dV, dW, dX, dY, I int32
	var dZ, J, d0, d1, aZ, a0, d2, bI, d3, d4, w, d5, bJ, d6, p, K int32
	var d7, d8, d9, bK, ea, eb, bL, ec, a1, ed, ee, ak, ef, eg, eh, bM int32
	var bN, ei, L, al, am, ej, ek, el, an, ao, ap, aq, em, en, eo, ep int32
	var eq, er, N, es, et, eu, ar, bO, ev, a2, ew, x, as, ex, at, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, au, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, bP, bQ, eP, eQ, bR, eR, eS, eT, eU, eV, eW, bS, eX, eY, eZ int32
	var e0, e1, bT, e2, bU, O, e3, bV, bW, a3, a4, a5, bX, e4, av, a6 int32
	var a7, e5, bY, e6, e7, e8, e9, fa, bZ, fb, fc, aw, b0, fd, fe, ff int32
	var fg, fh, fi, fj, b1, fk, fl, ax, fm, b2, a8, fn, fo, y, fp, b3 int32
	var fq, b4, fr, fs, ft, fu, fv, fw, b5, fx, fy, fz, b6, fA, b7, b8 int32
	var q, u, fB, ay, fC, az, fD, a9, aA, P, Q, aB, fE, fF, fG, fH int32
	var b9, r, fI, fJ, ca, ba, cb, fK, fL, fM, R, S, T, fN, fO, cc int32
	var fP, fQ, fR, fS, fT, cd, fU, fV, aC, ce, fW, fX, fY, fZ, f0, f1 int32
	var f2, cf, f3, f4, aD, f5, cg, bb, f6, f7, z, f8, ch, f9, ci, ga int32
	var gb, gc, gd, ge, gf, cj, gg, gh, gi, ck, gj, cl, cm, aE, gk, bc int32
	var gl, gm, gn, gp, gq, U, gr, gs, gt, gu, gv, g, V, s, cn, A int32
	var gw, gx, gy, gz, gA, gB, gC, W, gD, X, gE, gF, bd, be, gG, co int32
	var gH, gI, B, gJ, cp, gK, t, Y, gL, gM, gN, cq, gO, gP, cr, gQ int32
	var bf, gR, gS, aF, gT, gU, gV, cs, ct, gW, Z, aG, aH, gX, gY, gZ int32
	var aI, aJ, aK, aL, g0, g1, g2, g3, g4, g5, aa, g6, g7, g8, aM, g9 int32
	var cu, bg, bh, bi, bj, ha, ab, aN, aO, aP, hb, cv, hc, hd, he, hf int32
	var hg, bk, hh, hi, hj, aQ, bl, bm, hk, hl, hm, hn, ho, hp, hq, bn int32
	var hr, cw, hs, ht, bo, hu, cx, hv, hw, cy, cz, hx, hy, hz, hA, hB int32
	var hC, bp, hD, hE, hF, hG, hH, cA, cB, cC, cD, hI, hJ, bq, hK, hL int32
	var hM, h, i, j, k, l, n, hN, hO, hP, hQ, hR, hS, ac, hT, hU int32
	var hV int32
	_, _ = d8, gM
	aR = 0
	cE = m.G1
	if cE == 2 {
		goto p
	}
	c = l0
	d = l1
	br = l2
	bs = aR
	bt = aR
q:
	cO = m.G1
	if cO == 2 {
		goto r
	}
	e = aR
s:
	cV = m.G1
	if cV == 0 {
		goto t
	}
	D = br
	ad = bs
	ae = bt
u:
	c0 = m.G1
	bw = 0
	if base.B2i32(c0 == bw)|base.B2i32(e == bw) != 0 {
		goto v
	}
	ah = ad
w:
	dB = m.G1
	if dB != 0 {
		goto x
	}
	ai = base.B2i32(ah != 2)
y:
	dC = m.G1
	if dC == 0 {
		goto z
	}
	aj = ah
	F = ai
A:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	a2 = aj
C:
	ew = m.G1
	if ew == 0 {
		a3 = D
		a4 = a2
		a5 = F
		goto D
	}
	x = a2
	as = F
E:
	ex = m.G1
	if ex != 0 {
		goto F
	}
	at = base.B2i32(x&1 == 0)
G:
	ey = m.G1
	if at|ey != 0 {
		goto H
	}
	O = x >> 1
I:
	e3 = m.G1
	if e3 == 0 {
		goto J
	}
	bW = x
K:
	a3 = O
	a4 = bW
	a5 = as
D:
	bX = 1
	e4 = m.G1
	if e4 == 0 {
		b8 = a4
		q = a5
		u = a3<<(uint(bX)%32) | bX
		goto L
	}
	av = a3
	a6 = a4
	a7 = a5
M:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b7 = av
O:
	b8 = a6
	q = a7
	u = b7
L:
	fB = m.G1
	if fB != 0 {
		goto P
	}
	ay = base.B2i32(c < 0)
Q:
	fC = m.G1
	if fC == 0 {
		goto R
	}
	az = ay
S:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	P = c
	Q = d
	aB = az
U:
	fE = m.G1
	if fE|Q == 0 {
		r = P >> 1
		goto V
	}
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	b9 = P
X:
	r = b9
V:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	R = Q
	S = aB
	T = q
Z:
	fN = m.G1
	if fN|T != 0 {
		goto aa
	}
	cm = 1
	aE = r<<(uint(cm)%32) | cm
ab:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	cu = aE
ad:
	bg = cu
	bh = R
	bi = S
	bj = T
h:
	ha = m.G1
	if ha == 0 {
		goto ae
	}
	ab = bg
	aN = bh
	aO = bi
	aP = bj
i:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	hH = m.G1
	if hH == 0 {
		goto ah
	}
	cA = ab
	cB = aN
	cC = aO
	cD = aP
ai:
	hI = m.G1
	if hI == 0 {
		goto aj
	}
	bq = cA
ak:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	hM = m.G1
	if hM == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	cK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = cJ
	d = cN
	br = cK
	bs = cL
	bt = cM
	goto q
a:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = n
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = l
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	m.StepsLeft = b
	return 0
r:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	e = cU
	goto s
t:
	cW = m.G0
	bu = 16
	aS = cW - bu
	m.G0 = aS
	m.StepsLeft = b - 1
	bv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bv
	cX = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	m.G0 = aS + bu
	cZ = *(*int32)(unsafe.Add(a, _consts[22]))
	D = 0
	ad = cY
	ae = cZ
	goto u
v:
	bx = 0
	c1 = m.G1
	if c1 == 2 {
		goto ao
	}
	af = ad
	ag = ae
	by = bx
ap:
	c9 = m.G1
	if c9 == 2 {
		goto aq
	}
	bz = bx
ar:
	dg = m.G1
	if dg == 0 {
		goto as
	}
	E = by
at:
	di = m.G1
	bB = 0
	if base.B2i32(di == bB)|base.B2i32(bz == bB) != 0 {
		goto au
	}
	aU = af
av:
	dl = m.G1
	if dl == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		h = c
		i = d
		j = D
		k = ad
		l = ae
		n = 0
		goto a
	}
	ah = bE
	goto w
ao:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	af = c6
	ag = c7
	by = c8
	goto ap
ax:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	bE = 0
	goto j
aq:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bz = df
	goto ar
as:
	dh = m.G0
	bA = dh - 16
	m.G0 = bA
	E = bA
	goto at
au:
	m.StepsLeft = b - 1
	dj = Fn5081(m, af, 27870368)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto ax
	}
	aU = dj
	goto av
aw:
	if ag == 3249 {
		goto ay
	}
	do = *(*int32)(unsafe.Add(a, uint32(aU+24)))
	bC = *(*int32)(unsafe.Add(a, uint32(do+48)))
	if bC == 0 {
		aV = 2
		goto k
	}
	m.StepsLeft = b - 1
	dp = Fn9988(m, bC, ag, E+12)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dp != 0 {
		goto az
	}
	bD = 2
aA:
	aV = bD
k:
	m.G0 = E + 16
	bE = aV
	goto j
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(aU+24)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+52)))
	aV = dn
	goto k
az:
	bD = dq
	goto aA
x:
	ai = ae
	goto y
z:
	if ai != 0 {
		x = ah
		as = ai
		goto E
	}
	dD = m.G0
	bF = 16
	aX = dD - bF
	m.G0 = aX
	m.StepsLeft = b - 1
	bG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bG
	dE = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+8)))
	m.G0 = aX + bF
	dG = *(*int32)(unsafe.Add(a, _consts[22]))
	aj = dF
	F = dG
	goto A
B:
	aY = 0
	dI = m.G1
	if dI == 2 {
		goto aB
	}
	f = aj
	H = F
	o = 1
	bH = aY
	v = aY
aC:
	dS = m.G1
	if dS == 2 {
		goto aD
	}
	I = aY
aE:
	dZ = m.G1
	if dZ != 0 {
		goto aF
	}
	J = base.B2i32(f == 0)
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	a0 = J
aI:
	d2 = m.G1
	bI = 0
	if base.B2i32(d2 == bI)|base.B2i32(I == bI) != 0 {
		goto aJ
	}
	w = a0
aK:
	d5 = m.G1
	if d5 == 0 {
		goto aL
	}
	p = f
	K = v
aM:
	d7 = m.G1
	if d7|K == 0 {
		goto aN
	}
	d9 = m.G1
	if p != 0 {
		goto aO
	}
	bK = 1
aP:
	if bK != 0 {
		goto aQ
	}
	ak = p
aR:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(I == 2) != 0 {
		goto aS
	}
	bM = ak
aT:
	bN = bM
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
	L = bN
	al = w
	am = K
f:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(I == 3) != 0 {
		goto aW
	}
aX:
	el = m.G1
	if el == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bO = 1
	ev = m.G1
	if ev == bO {
		h = c
		i = d
		j = D
		k = aj
		l = F
		n = bO
		goto a
	}
	a2 = ar
	goto C
aB:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = dN
	H = dR
	o = dO
	bH = dP
	v = dQ
	goto aC
c:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = aq
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ap
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	ar = 0
	goto b
aD:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	I = dY
	goto aE
aF:
	J = bH
	goto aG
aH:
	if J != 0 {
		L = f
		al = J
		am = v
		goto f
	}
	if f&3 != 0 {
		L = f
		al = J
		am = v
		goto f
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aZ = d1 & 8
	if aZ != 0 {
		L = f
		al = aZ
		am = v
		goto f
	}
	a0 = aZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	d3 = Fn5081(m, f, 27870368)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		an = f
		ao = a0
		ap = v
		aq = 0
		goto c
	}
	w = d3
	goto aK
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if H != 3249 {
		d6 = *(*int32)(unsafe.Add(a, uint32(bJ+48)))
		p = d6
		K = base.B2i32(o != 2)
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bJ+52))) = o
	ar = o
	goto b
aN:
	if p == 0 {
		bN = p
		goto aU
	}
	m.StepsLeft = b - 1
	d8 = Fn9991(m, p, H)
	a = m.M
	b = m.StepsLeft
	ar = o
	goto b
aO:
	bK = d9
	goto aP
aQ:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(I == 1) != 0 {
		goto aZ
	}
	a1 = p
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
a2:
	ak = a1
	goto aR
aZ:
	m.StepsLeft = b - 1
	eb = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	bL = 1
	ec = m.G1
	if ec == bL {
		an = p
		ao = w
		ap = K
		aq = bL
		goto c
	}
	a1 = eb
	goto a0
a1:
	ee = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(ee+48))) = a1
	goto a2
aS:
	m.StepsLeft = b - 1
	eg = Fn9989(m, ak, H, o)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		an = ak
		ao = w
		ap = K
		aq = 2
		goto c
	}
	bM = eg
	goto aT
aV:
	ar = o
	goto b
aW:
	m.StepsLeft = b - 1
	Fn5179(m, L, 25196348, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		an = L
		ao = al
		ap = am
		aq = 3
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	at = D
	goto G
H:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 2) != 0 {
		goto a3
	}
	bU = at
a4:
	O = bU
	goto I
a3:
	eA = m.G1
	if eA == 2 {
		goto a5
	}
	au = x
a6:
	eH = m.G1
	eI = m.G1
	if eI == 2 {
		goto a7
	}
	bP = 0
a8:
	if base.B2i32(eH == 0)|base.B2i32(bP == 0) != 0 {
		goto a9
	}
	bR = au
ba:
	eR = m.G1
	if eR == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e2 = m.G1
	if e2 == 1 {
		h = c
		i = d
		j = at
		k = x
		l = as
		n = 2
		goto a
	}
	bU = bT
	goto a4
a5:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	au = eG
	goto a6
bc:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bQ
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bS
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = au
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + bS
	bT = 0
	goto l
a7:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bP = eO
	goto a8
a9:
	bQ = 0
	m.StepsLeft = b - 1
	eP = Fn7433(m, au, bQ)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bc
	}
	bR = eP
	goto ba
bb:
	bT = bR
	goto l
J:
	bV = base.B2i32(1073741823 < uint32(O))
	if 1073741823 < uint32(O) {
		av = O
		a6 = bV
		a7 = as
		goto M
	}
	bW = bV
	goto K
N:
	bY = 0
	e6 = m.G1
	if e6 == 2 {
		goto bd
	}
	aw = av
	b0 = bY
be:
	fd = m.G1
	if fd == 2 {
		goto bf
	}
	b1 = bY
bg:
	fk = m.G1
	if fk == 0 {
		goto bh
	}
	ax = b0
bi:
	fm = m.G1
	b2 = 0
	if base.B2i32(fm == b2)|base.B2i32(b1 == b2) != 0 {
		goto bj
	}
	y = ax
bk:
	fp = m.G1
	if fp == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fA = m.G1
	if fA == 1 {
		h = c
		i = d
		j = av
		k = a6
		l = a7
		n = 3
		goto a
	}
	b7 = b6
	goto O
bd:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fc = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aw = fb
	b0 = fc
	goto be
bm:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aw
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ax
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	b6 = 0
	goto m
bf:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b1 = fj
	goto bg
bh:
	fl = *(*int32)(unsafe.Add(a, _consts[23]))
	ax = fl
	goto bi
bj:
	a8 = 1
	m.StepsLeft = b - 1
	fn = Fn4174(m, ax, a8, a8)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == a8 {
		goto bm
	}
	y = fn
	goto bk
bl:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b3&16384 != 0 {
		goto bn
	}
	fq = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aw
	b4 = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = b4
	b6 = y
	goto m
bn:
	*(*int32)(unsafe.Add(a, uint32(y))) = b3&-16744449 | 32768
	b4 = aw
	goto bo
P:
	ay = b8
	goto Q
R:
	if ay != 0 {
		ab = c
		aN = d
		aO = ay
		aP = q
		goto i
	}
	az = base.B2i32(c == 0)
	goto S
T:
	if az != 0 {
		bg = c
		bh = d
		bi = az
		bj = q
		goto h
	}
	a9 = base.B2i32(c != 1)
	if c != 1 {
		ab = c
		aN = d
		aO = a9
		aP = q
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA == 2 {
		bg = aA
		bh = d
		bi = a9
		bj = q
		goto h
	}
	P = aA
	Q = base.B2i32(aA&1 == 0)
	aB = a9
	goto U
W:
	m.StepsLeft = b - 1
	fG = Fn7407(m, P)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = P
		i = Q
		j = u
		k = aB
		l = q
		n = 4
		goto a
	}
	b9 = fG
	goto X
Y:
	if r < 0 {
		cA = r
		cB = Q
		cC = aB
		cD = q
		goto ai
	}
	fJ = m.G0
	ca = 16
	ba = fJ - ca
	m.G0 = ba
	m.StepsLeft = b - 1
	cb = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cb
	fK = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+8)))
	m.G0 = ba + ca
	fM = *(*int32)(unsafe.Add(a, _consts[22]))
	R = fM
	S = fL
	T = base.B2i32(1073741823 < uint32(r))
	goto Z
aa:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(e == 5) != 0 {
		goto bp
	}
	cl = r
bq:
	aE = cl
	goto ab
bp:
	cc = 0
	fP = m.G1
	if fP == 2 {
		goto br
	}
	aC = r
	ce = cc
bs:
	fW = m.G1
	if fW == 2 {
		goto bt
	}
	cf = cc
bu:
	f3 = m.G1
	if f3 == 0 {
		goto bv
	}
	aD = ce
bw:
	f5 = m.G1
	cg = 0
	if base.B2i32(f5 == cg)|base.B2i32(cf == cg) != 0 {
		goto bx
	}
	z = aD
by:
	f8 = m.G1
	if f8 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		h = r
		i = R
		j = u
		k = S
		l = T
		n = 5
		goto a
	}
	cl = ck
	goto bq
br:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cd)))
	fV = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aC = fU
	ce = fV
	goto bs
bA:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aD
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	ck = 0
	goto n
bt:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cf = f2
	goto bu
bv:
	f4 = *(*int32)(unsafe.Add(a, _consts[23]))
	aD = f4
	goto bw
bx:
	bb = 1
	m.StepsLeft = b - 1
	f6 = Fn4174(m, aD, bb, bb)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == bb {
		goto bA
	}
	z = f6
	goto by
bz:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if ch&16384 != 0 {
		goto bB
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = aC
	ci = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ci
	ck = z
	goto n
bB:
	*(*int32)(unsafe.Add(a, uint32(z))) = ch&-16744449 | 32768
	ci = aC
	goto bC
ac:
	bc = 0
	gl = m.G1
	if gl == 2 {
		goto bD
	}
	g = S
	V = R
	s = aE
	cn = bc
	A = bc
bE:
	gw = m.G1
	if gw == 2 {
		goto bF
	}
	W = bc
bG:
	gD = m.G1
	if gD != 0 {
		goto bH
	}
	X = base.B2i32(g == 0)
bI:
	gE = m.G1
	if gE == 0 {
		goto bJ
	}
	be = X
bK:
	gG = m.G1
	co = 0
	if base.B2i32(gG == co)|base.B2i32(W == co) != 0 {
		goto bL
	}
	B = be
bM:
	gJ = m.G1
	if gJ == 0 {
		goto bN
	}
	t = g
	Y = A
bO:
	gL = m.G1
	if gL|Y == 0 {
		goto bP
	}
	gN = m.G1
	if t != 0 {
		goto bQ
	}
	cq = 1
bR:
	if cq != 0 {
		goto bS
	}
	aF = t
bT:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(W == 2) != 0 {
		goto bU
	}
	cs = aF
bV:
	ct = cs
bW:
	gW = m.G1
	if gW == 0 {
		goto bX
	}
	Z = ct
	aG = B
	aH = Y
g:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(W == 3) != 0 {
		goto bY
	}
bZ:
	gZ = m.G1
	if gZ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g9 = m.G1
	if g9 == 1 {
		h = aE
		i = R
		j = u
		k = S
		l = T
		n = 6
		goto a
	}
	cu = aM
	goto ad
bD:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 20
	gq = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(U)))
	gs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = gr
	V = gv
	s = gs
	cn = gt
	A = gu
	goto bE
e:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = aL
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aK
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 20
	aM = 0
	goto d
bF:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	W = gC
	goto bG
bH:
	X = cn
	goto bI
bJ:
	if X != 0 {
		Z = g
		aG = X
		aH = A
		goto g
	}
	if g&3 != 0 {
		Z = g
		aG = X
		aH = A
		goto g
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bd = gF & 8
	if bd != 0 {
		Z = g
		aG = bd
		aH = A
		goto g
	}
	be = bd
	goto bK
bL:
	m.StepsLeft = b - 1
	gH = Fn5081(m, g, 27870368)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		aI = g
		aJ = be
		aK = A
		aL = 0
		goto e
	}
	B = gH
	goto bM
bN:
	cp = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if V != 3249 {
		gK = *(*int32)(unsafe.Add(a, uint32(cp+48)))
		t = gK
		Y = base.B2i32(s != 2)
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cp+52))) = s
	aM = s
	goto d
bP:
	if t == 0 {
		ct = t
		goto bW
	}
	m.StepsLeft = b - 1
	gM = Fn9991(m, t, V)
	a = m.M
	b = m.StepsLeft
	aM = s
	goto d
bQ:
	cq = gN
	goto bR
bS:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(W == 1) != 0 {
		goto b1
	}
	bf = t
b2:
	gR = m.G1
	if gR == 0 {
		goto b3
	}
b4:
	aF = bf
	goto bT
b1:
	m.StepsLeft = b - 1
	gP = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	gQ = m.G1
	if gQ == cr {
		aI = t
		aJ = B
		aK = Y
		aL = cr
		goto e
	}
	bf = gP
	goto b2
b3:
	gS = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(gS+48))) = bf
	goto b4
bU:
	m.StepsLeft = b - 1
	gU = Fn9989(m, aF, V, s)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		aI = aF
		aJ = B
		aK = Y
		aL = 2
		goto e
	}
	cs = gU
	goto bV
bX:
	aM = s
	goto d
bY:
	m.StepsLeft = b - 1
	Fn5179(m, Z, 25196348, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		aI = Z
		aJ = aG
		aK = aH
		aL = 3
		goto e
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b
	return u
af:
	cv = 0
	hc = m.G1
	if hc == 2 {
		goto b5
	}
	aQ = ab
	bl = cv
	bm = 1
b6:
	hk = m.G1
	if hk == 2 {
		goto b7
	}
	bn = cv
b8:
	hr = m.G1
	cw = 0
	if base.B2i32(hr == cw)|base.B2i32(bn == cw) != 0 {
		goto b9
	}
	bo = aQ
ca:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bn == 1) != 0 {
		goto cb
	}
cc:
	hw = m.G1
	if hw == 0 {
		goto cd
	}
ce:
	hG = m.G1
	if hG == 1 {
		h = ab
		i = aN
		j = u
		k = aO
		l = aP
		n = 7
		goto a
	}
	goto ag
b5:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 12
	hg = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bk)))
	hi = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aQ = hh
	bl = hi
	bm = hj
	goto b6
o:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cz
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cy
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bm
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 12
	goto ce
b7:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bn = hq
	goto b8
b9:
	m.StepsLeft = b - 1
	hs = Fn10800(m, aQ, bl, bm)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		cy = aQ
		cz = 0
		goto o
	}
	bo = hs
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5210(m, bo)
	a = m.M
	b = m.StepsLeft
	cx = 1
	hv = m.G1
	if hv == cx {
		cy = bo
		cz = cx
		goto o
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	hJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = hJ
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, bq, 25255132, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		h = bq
		i = cB
		j = u
		k = cC
		l = cD
		n = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn685(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ar, as, at, au, av, j, aw, ax, ay, az, aA, aB, y, ab, k int32
	var z, H, ac, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, I, c, g int32
	var aL, ad, ae, af, aM, aN, J, aO, aP, ag, aQ, A, e, aR, aS, ah int32
	var aT, f, aU, p, aV, aW, ai, aj, K, B, h, aX, C, L, N, aY int32
	var aZ, a0, ak, a1, al, a2, d, a3, am, n, a4, q, O, an, P, ao int32
	var ap, Q, r, D, E, F, aq, a5, R, S, T, U, V, a6, a7, a8 int32
	var W, a9, X, Y, G, Z, aa, ba, bb, bc, s, t, u, v, w, x int32
	var bd, be, bf, bg, bh, bi, o, bj, bk, bl int32
	var bm int64
	i = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	y = l0
	ab = i
	k = i
	z = i
	H = i
	ac = i
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	l = i
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	c = ab
	g = ac
k:
	aL = m.G1
	ad = 0
	if base.B2i32(aL == ad)|base.B2i32(l == ad) != 0 {
		goto l
	}
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	A = y
	e = H
o:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	f = z
q:
	aU = m.G1
	if aU != 0 {
		goto r
	}
	p = f & 3
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	K = p
	B = k
	h = g
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	N = K
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	ak = N
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	R = ak
	S = B
	T = f
	U = e
	V = h
C:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	W = R
E:
	a9 = m.G1
	if a9 == 0 {
		goto F
	}
	X = W
	Y = S
	G = T
	Z = U
	aa = V
c:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 4) != 0 {
		goto G
	}
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = aw
	ab = aB
	k = ax
	z = aA
	H = ay
	ac = az
	goto g
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = x
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = b
	return 0
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto i
j:
	aK = m.G0
	I = aK - 32
	m.G0 = I
	c = I
	g = I + 24
	goto k
l:
	ae = 0
	af = 1
	m.StepsLeft = b - 1
	Fn626(m, g, y, ae, af)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == af {
		s = y
		t = k
		u = z
		v = H
		w = g
		x = ae
		goto a
	}
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ag = 9
	aQ = base.I32_div_u_s(aP*ag+8, ag)
	A = aQ
	e = J
	goto o
p:
	m.StepsLeft = b - 1
	aS = Fn627(m, A)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aT = m.G1
	if aT == ah {
		s = A
		t = k
		u = z
		v = e
		w = g
		x = ah
		goto a
	}
	f = aS
	goto q
r:
	p = A
	goto s
t:
	if p != 0 {
		X = p
		Y = k
		G = f
		Z = e
		aa = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&31 != 12 {
		X = p
		Y = k
		G = f
		Z = e
		aa = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = ai & -2
	K = aj
	B = ai
	h = aj
	goto u
v:
	C = K
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 25612400 {
		ak = C
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if L != 0 {
		C = L
		goto J
	}
	N = L
	goto w
x:
	m.StepsLeft = b - 1
	Fn5076(m, h, 25612400)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		s = N
		t = B
		u = f
		v = e
		w = h
		x = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	al = f + 20
	if B&1 == 0 {
		goto K
	}
	d = al
L:
	a3 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch n {
	case 0:
		goto M
	case 1:
		goto d
	case 2:
		goto N
	case 3:
		goto e
	default:
	}
	switch n - 65533 {
	case 0:
		goto e
	default:
	case 2:
		goto d
	}
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4
	if 0 < base.I32_extend16_s(n) {
		goto O
	}
	q = -2
P:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(q)
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(an) < uint32(O) {
		goto Q
	}
	P = O
R:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	ao = P << 2
	if ao != 0 {
		goto S
	}
T:
	Q = q >> 15
	r = Q ^ q - Q
	D = q
	E = Q
	F = O
b:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(r)
	aq = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	R = a5
	S = r
	T = D
	U = E
	V = F
	goto C
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	d = a2
	goto L
d:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	r = 1
	D = n
	E = e
	F = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	r = 3
	D = n
	E = e
	F = h
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	r = am
	D = n
	E = e
	F = h
	goto b
O:
	q = 2
	goto P
Q:
	P = an
	goto R
S:
	ap = 16
	base.MemoryCopy(m, d+ap, e+ap, ao)
	goto T
D:
	m.StepsLeft = b - 1
	a7 = Fn717(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		s = R
		t = S
		u = T
		v = U
		w = V
		x = 3
		goto a
	}
	W = a7
	goto E
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return W
G:
	m.StepsLeft = b - 1
	Fn5077(m, G, 25241816)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = X
		t = Y
		u = G
		v = Z
		w = aa
		x = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, d, o, g, h, p, t, i, L, aG, aH, aI, bF, bG, bH int32
	var bI, bJ, bK, bL, u, bM, bN, aJ, ap, aK, bO, bP, bQ, N, O, v int32
	var bR, aL, aM, bS, bT, bU, bV, bW, aq, bX, bY, bZ, P, Q, aN, b0 int32
	var b1, b2, b3, b4, b5, b6, aO, b7, b8, aP, w, b9, aQ, ca, cb, ar int32
	var cc, cd, ce, cf, aR, cg, ch, aS, as, ci, cj, ck, cl, cm, cn, at int32
	var co, cp, cq, aT, cr, R, cs, S, ct, cu, aU, au, aV, cv, cw, cx int32
	var T, x, cy, av, cz, cA, cB, cC, cD, y, cE, cF, cG, cH, cI, f int32
	var z, j, aW, q, cJ, cK, cL, cM, cN, cO, cP, A, cQ, B, cR, cS int32
	var aw, ax, cT, aX, cU, cV, r, cW, aY, cX, k, C, cY, cZ, c0, aZ int32
	var c1, c2, a0, c3, ay, c4, c5, U, c6, c7, c8, a1, a2, c9, D, V int32
	var W, da, db, dc, X, Y, Z, aa, dd, de, df, dg, dh, di, E, dj int32
	var dk, dl, ab, a3, dm, az, dn, n, ac, do, a4, a5, aA, dp, dq, dr int32
	var ds, dt, du, dv, dw, ad, dx, dy, dz, dA, dB, dC, dD, dE, a6, a7 int32
	var dF, dG, a8, dH, dI, dJ, dK, dL, dM, a9, dN, dO, dP, dQ, dR, ba int32
	var dS, bb, aB, aC, ae, dT, aD, bc, bd, dU, dV, F, be, bf, af, bg int32
	var G, s, dW, dX, l, ag, ah, dY, dZ, H, I, J, d0, bh, aE, bi int32
	var bj, bk, bl, aF, d1, bm, d2, d3, bn, d4, bo, ai, aj, ak, al, am int32
	var an, ao, d5, d6, d7, d8, d9, ea, e, eb, ec, ed int32
	_ = cZ
	K = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	d = l0
	o = l1
	g = l2
	h = l3
	p = l4
	t = l5
	i = l6
	L = l7
	aG = K
	aH = K
	aI = K
l:
	bF = m.G1
	if bF == 2 {
		goto m
	}
	u = K
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	N = aG
	O = aH
	v = aI
p:
	bR = m.G1
	aL = 0
	if base.B2i32(bR == aL)|base.B2i32(u == aL) != 0 {
		goto q
	}
	R = N
r:
	cs = m.G1
	if cs != 0 {
		goto s
	}
	S = base.B2i32(R != 2)
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	T = R
	x = S
v:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	az = T
x:
	dn = m.G1
	if dn == 0 {
		aB = az
		aC = x
		ae = v
		goto f
	}
	n = az
	ac = x
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	aA = v
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 2) != 0 {
		goto B
	}
	bb = aA
C:
	aB = n
	aC = ac
	ae = bb
f:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	aE = d
	bi = h
	bj = i
	bk = aB
	bl = aC
	aF = ae
E:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(u == 3) != 0 {
		goto F
	}
	bn = aE
G:
	d4 = m.G1
	if d4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 44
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
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bu
	o = bE
	g = bv
	h = bw
	p = bx
	t = by
	i = bz
	L = bA
	aG = bB
	aH = bC
	aI = bD
	goto l
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ao
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = an
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 44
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
	u = bL
	goto n
o:
	bN = m.G0
	aJ = 16
	ap = bN - aJ
	m.G0 = ap
	m.StepsLeft = b - 1
	aK = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aK
	bO = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.G0 = ap + aJ
	bQ = *(*int32)(unsafe.Add(a, _consts[22]))
	N = bP
	O = bQ
	v = 0
	goto p
q:
	aM = 0
	bS = m.G1
	if bS == 2 {
		goto I
	}
	P = N
	Q = O
	aN = aM
J:
	b0 = m.G1
	if b0 == 2 {
		goto K
	}
	aO = aM
L:
	b7 = m.G1
	if b7 == 0 {
		goto M
	}
	w = aN
N:
	b9 = m.G1
	aQ = 0
	if base.B2i32(b9 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto O
	}
	ar = P
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		ai = d
		aj = h
		ak = i
		al = N
		am = O
		an = v
		ao = 0
		goto a
	}
	R = aT
	goto r
I:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	P = bX
	Q = bY
	aN = bZ
	goto J
R:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(at))) = P
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = w
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	aT = 0
	goto g
K:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aO = b6
	goto L
M:
	b8 = m.G0
	aP = b8 - 16
	m.G0 = aP
	w = aP
	goto N
O:
	m.StepsLeft = b - 1
	ca = Fn5081(m, P, 27870368)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto R
	}
	ar = ca
	goto P
Q:
	if Q == 3249 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(cf+48)))
	if aR == 0 {
		as = 2
		goto h
	}
	m.StepsLeft = b - 1
	cg = Fn9988(m, aR, Q, w+12)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cg != 0 {
		goto T
	}
	aS = 2
U:
	as = aS
h:
	m.G0 = w + 16
	aT = as
	goto g
S:
	cd = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+52)))
	as = ce
	goto h
T:
	aS = ch
	goto U
s:
	S = O
	goto t
u:
	if S != 0 {
		n = R
		ac = S
		goto y
	}
	cu = m.G0
	aU = 16
	au = cu - aU
	m.G0 = au
	m.StepsLeft = b - 1
	aV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aV
	cv = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = au + aU
	cx = *(*int32)(unsafe.Add(a, _consts[22]))
	T = cw
	x = cx
	goto v
w:
	av = 0
	cz = m.G1
	if cz == 2 {
		goto V
	}
	f = T
	z = x
	j = 1
	aW = av
	q = av
W:
	cJ = m.G1
	if cJ == 2 {
		goto X
	}
	A = av
Y:
	cQ = m.G1
	if cQ != 0 {
		goto Z
	}
	B = base.B2i32(f == 0)
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	ax = B
ac:
	cT = m.G1
	aX = 0
	if base.B2i32(cT == aX)|base.B2i32(A == aX) != 0 {
		goto ad
	}
	r = ax
ae:
	cW = m.G1
	if cW == 0 {
		goto af
	}
	k = f
	C = q
ag:
	cY = m.G1
	if cY|C == 0 {
		goto ah
	}
	c0 = m.G1
	if k != 0 {
		goto ai
	}
	aZ = 1
aj:
	if aZ != 0 {
		goto ak
	}
	U = k
al:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(A == 2) != 0 {
		goto am
	}
	a1 = U
an:
	a2 = a1
ao:
	c9 = m.G1
	if c9 == 0 {
		goto ap
	}
	D = a2
	V = r
	W = C
e:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(A == 3) != 0 {
		goto aq
	}
ar:
	dc = m.G1
	if dc == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = 1
	dm = m.G1
	if dm == a3 {
		ai = d
		aj = h
		ak = i
		al = T
		am = x
		an = v
		ao = a3
		goto a
	}
	az = ab
	goto x
V:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	cF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = cE
	z = cI
	j = cF
	aW = cG
	q = cH
	goto W
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aa
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = Z
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	ab = 0
	goto b
X:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	A = cP
	goto Y
Z:
	B = aW
	goto aa
ab:
	if B != 0 {
		D = f
		V = B
		W = q
		goto e
	}
	if f&3 != 0 {
		D = f
		V = B
		W = q
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aw = cS & 8
	if aw != 0 {
		D = f
		V = aw
		W = q
		goto e
	}
	ax = aw
	goto ac
ad:
	m.StepsLeft = b - 1
	cU = Fn5081(m, f, 27870368)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		X = f
		Y = ax
		Z = q
		aa = 0
		goto c
	}
	r = cU
	goto ae
af:
	aY = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if z != 3249 {
		cX = *(*int32)(unsafe.Add(a, uint32(aY+48)))
		k = cX
		C = base.B2i32(j != 2)
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY+52))) = j
	ab = j
	goto b
ah:
	if k == 0 {
		a2 = k
		goto ao
	}
	m.StepsLeft = b - 1
	cZ = Fn9991(m, k, z)
	a = m.M
	b = m.StepsLeft
	ab = j
	goto b
ai:
	aZ = c0
	goto aj
ak:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(A == 1) != 0 {
		goto at
	}
	ay = k
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
aw:
	U = ay
	goto al
at:
	m.StepsLeft = b - 1
	c2 = Fn9983(m, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		X = k
		Y = r
		Z = C
		aa = a0
		goto c
	}
	ay = c2
	goto au
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(r+24)))
	*(*int32)(unsafe.Add(a, uint32(c5+48))) = ay
	goto aw
am:
	m.StepsLeft = b - 1
	c7 = Fn9989(m, U, z, j)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		X = U
		Y = r
		Z = C
		aa = 2
		goto c
	}
	a1 = c7
	goto an
ap:
	ab = j
	goto b
aq:
	m.StepsLeft = b - 1
	Fn5179(m, D, 25196348, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		X = D
		Y = V
		Z = W
		aa = 3
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a4 = 0
	a5 = base.B2i32(n&1 == a4)
	if a5 != a4 {
		aA = a5
		goto A
	}
	aB = n
	aC = ac
	ae = n >> 1
	goto f
B:
	dq = m.G1
	if dq == 2 {
		goto ax
	}
	ad = n
ay:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto az
	}
	a6 = 0
aA:
	if base.B2i32(dx == 0)|base.B2i32(a6 == 0) != 0 {
		goto aB
	}
	a8 = ad
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = m.G1
	if dS == 1 {
		ai = d
		aj = h
		ak = i
		al = n
		am = ac
		an = aA
		ao = 2
		goto a
	}
	bb = ba
	goto C
ax:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ad = dw
	goto ay
aE:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a7
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a9
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ad
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + a9
	ba = 0
	goto i
az:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a6 = dE
	goto aA
aB:
	a7 = 0
	m.StepsLeft = b - 1
	dF = Fn7433(m, ad, a7)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aE
	}
	a8 = dF
	goto aC
aD:
	ba = a8
	goto i
D:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(L))) = aD
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	bc = base.I32_div_u_s(ae+8, int32(9))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = dU - dV
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = F + be
	if uint32(bf) < uint32(bd) {
		goto aF
	}
	af = bf
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	G = bg - 1
	if uint32(G) < uint32(af) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
	H = h
	I = i
	J = af
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d0
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
	aE = bh
	bi = H
	bj = I
	bk = G
	bl = J
	aF = F
	goto E
aF:
	af = bd
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(dW) <= uint32(s) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
j:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(l) <= uint32(F+ag) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	H = ag
	I = l
	J = s
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if uint32(bc) < uint32(G) {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G<<2+d)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	goto j
aJ:
	if !(uint32(F+1) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(p))) = -1
		H = ag
		I = l
		J = s
		goto d
	}
	ah = l + (F ^ -1)
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if uint32(bc) < uint32(l-1) {
		H = ah
		I = l
		J = s
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ah<<2+o)+16))
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	H = ah
	I = l
	J = s
	goto d
F:
	bm = 1
	m.StepsLeft = b - 1
	d2 = Fn632(m, g, bm)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bm {
		ai = aE
		aj = bi
		ak = bj
		al = bk
		am = bl
		an = aF
		ao = 3
		goto a
	}
	bn = d2
	goto G
H:
	if bn != 0 {
		goto aK
	}
	bo = -1
aL:
	m.StepsLeft = b
	return bo
aK:
	bo = aF
	goto aL
}
func Fn772(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, i, W, X int32
	var H, n, e, aW, aX, aY, aZ, a0, a1, a2, j, a3, a4, Y, a5, x int32
	var c, a6, Z, I, a7, a8, o, a9, ba, k, bb, aa, bc, ab, bd, ac int32
	var be, y, bf, J, bg, bh, bi, bj, bk, ad, bl, bm, z, ae, bn, bo int32
	var bp, bq, br, bs, bt, af, bu, ag, f, ah, bv, bw, bx, ai, by, bz int32
	var K, bA, aj, bB, bC, bD, bE, bF, bG, bH, ak, bI, bJ, bK, al, bL int32
	var am, bM, L, an, bN, bO, ao, ap, d, A, p, bP, B, bQ, C, bR int32
	var bS, bT, bU, bV, D, bW, bX, bY, bZ, E, N, aq, ar, b0, b1, b2 int32
	var b3, b4, b5, b6, as, b7, b8, b9, O, P, ca, at, cb, cc, au, cd int32
	var ce, cf, cg, ch, ci, cj, F, ck, cl, cm, av, cn, q, co, aw, cp int32
	var cq, Q, ax, ay, R, S, G, az, aA, aB, aC, cr, T, cs, aD, ct int32
	var aE, cu, aF, aG, U, aH, aI, cv, cw, aJ, aK, cx, cy, V, cz, cA int32
	var cB, r, s, t, u, v, w, cC, cD, cE, cF, cG, cH, l, cI, cJ int32
	var cK int32
	g = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	i = l0
	W = g
	X = g
	H = g
	n = g
	e = g
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	j = g
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	x = W
	c = X
k:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	o = x
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = H
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	ac = i
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	y = ac
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	am = y
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	d = am
	A = o
	p = n
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	B = A
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	q = e
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aJ = B
	aK = q
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	V = d
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aQ
	W = aV
	X = aR
	H = aS
	n = aT
	e = aU
	goto g
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j = a2
	goto i
j:
	a4 = m.G0
	Y = a4 - 16
	m.G0 = Y
	a5 = *(*int32)(unsafe.Add(a, _consts[24]))
	x = a5
	c = Y
	goto k
l:
	I = 0
	m.StepsLeft = b - 1
	a7 = Fn10834(m, i, x, I, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = i
		s = x
		t = H
		u = n
		v = e
		w = I
		goto a
	}
	o = a7
	goto m
n:
	ba = *(*int32)(unsafe.Add(a, _consts[25]))
	k = ba
	goto o
p:
	aa = 0
	m.StepsLeft = b - 1
	bc = Fn10834(m, i, k, aa, aa)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bd = m.G1
	if bd == ab {
		r = i
		s = o
		t = k
		u = n
		v = e
		w = ab
		goto a
	}
	ac = bc
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	y = c + 12
	goto s
t:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	z = y
	ae = J
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	af = J
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	f = ae
	ah = J
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
P:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(af == ai) != 0 {
		goto Q
	}
	K = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	aj = K
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		r = y
		s = o
		t = k
		u = n
		v = e
		w = 2
		goto a
	}
	am = al
	goto u
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = bl
	ae = bm
	goto J
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	al = 0
	goto b
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = bt
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	f = ag
	ah = base.B2i32(ag == 0)
	goto N
O:
	if ah != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if bw&31 == 5 {
		aj = f
		goto U
	}
c:
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn7622(m, f, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto W
	}
	K = by
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	goto T
V:
	al = aj
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = L + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bN&32 != 0 {
		goto X
	}
	ao = an
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = ap
	A = base.B2i32(1073741824 <= uint32(ap))
	p = ao
	goto w
X:
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bO
	goto Y
x:
	if A != 0 {
		aJ = A
		aK = e
		goto C
	}
	B = d << 1
	goto y
z:
	C = 0
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	E = C
	N = B
	aq = C
	ar = C
aa:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	as = C
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
	O = aq
	P = ar
ae:
	ca = m.G1
	at = 0
	if base.B2i32(ca == at)|base.B2i32(as == at) != 0 {
		goto af
	}
	au = E
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		r = d
		s = B
		t = k
		u = p
		v = e
		w = 3
		goto a
	}
	q = av
	goto A
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bW
	N = bX
	aq = bZ
	ar = bY
	goto aa
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = O
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	av = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = b6
	goto ac
ad:
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	b9 = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	O = b8
	P = b9
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn9473(m, O, E, N, P)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ai
	}
	au = cb
	goto ag
ah:
	av = au
	goto d
B:
	aw = q + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cp&32 != 0 {
		goto aj
	}
	Q = aw
ak:
	if d == 0 {
		goto e
	}
	ax = 0
	if d != 1 {
		goto al
	}
	U = ax
am:
	aH = Q + U<<1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI&15)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cw)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return q
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	Q = cq
	goto ak
al:
	ay = 1
	R = ax
	S = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = Q + S
	az = 1
	aA = R + p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = 15
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB&aC)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(G+az))) = uint8(cr)
	T = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(T)%32)))+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+az))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD&aC)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(ct)
	aE = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(T)%32)))+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(G+aE))) = uint8(cu)
	aF = R + aE
	aG = S + T
	if d<<(uint(ay)%32)&2147483644 != aG {
		R = aF
		S = aG
		goto an
	}
	if d&ay == 0 {
		goto e
	}
	U = aF
	goto am
D:
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	V = cy
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, V, 25248527, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		r = V
		s = aJ
		t = k
		u = p
		v = aK
		w = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn865(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, H, I, J, K, s, L, N, t, n, O, P, Q, R, S int32
	var T, U, d, V, W, i, X, u, Y, Z, j, aa, ab, v, ac, c int32
	var ad, w, ae, af, ag, ah, ai, o, aj, ak, al, k, p, x, am, an int32
	var ao, ap, aq, ar, as, y, at, au, q, av, z, A, aw, ax, B, ay int32
	var az, aA, aB, aC, aD, aE, r, aF, aG, aH, C, aI, h, aJ, aK, aL int32
	var aM, aN, D, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, e int32
	var f, g, bf, bg, bh, bi, bj, bk, F, bl, bm, bn int32
	l = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	t = l
	n = l
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	d = l
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	i = t
i:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(d == u) != 0 {
		goto j
	}
	j = n
k:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
	c = i
m:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 2) != 0 {
		goto n
	}
	h = j
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(d == 3) != 0 {
		goto p
	}
q:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 4) != 0 {
		goto r
	}
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 5) != 0 {
		goto t
	}
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 6) != 0 {
		goto v
	}
w:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 7) != 0 {
		goto x
	}
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 8) != 0 {
		goto z
	}
A:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 9) != 0 {
		goto B
	}
C:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(d == 10) != 0 {
		goto D
	}
E:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 11) != 0 {
		goto F
	}
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 12) != 0 {
		goto H
	}
I:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 13) != 0 {
		goto J
	}
K:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 14) != 0 {
		goto L
	}
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 15) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 16) != 0 {
		goto P
	}
Q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 17) != 0 {
		goto R
	}
S:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 18) != 0 {
		goto T
	}
b:
	m.StepsLeft = b
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = L
	n = N
	goto e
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
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto g
h:
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	i = W
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn9946(m, 25238329, 5)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		e = i
		f = n
		g = 0
		goto a
	}
	j = Y
	goto k
l:
	m.StepsLeft = b - 1
	ab = Fn4396(m, i, j)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		e = i
		f = j
		g = v
		goto a
	}
	c = ab
	goto m
n:
	w = 0
	ae = m.G1
	if ae == 2 {
		goto U
	}
	k = 25341643
	p = 5
	x = w
V:
	am = m.G1
	if am == 2 {
		goto W
	}
	y = w
X:
	at = m.G1
	if at == 0 {
		goto Y
	}
	q = x
Z:
	av = m.G1
	z = 0
	if base.B2i32(av == z)|base.B2i32(y == z) != 0 {
		goto aa
	}
	B = k
ab:
	ay = m.G1
	if ay == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G1
	if aI == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	h = C
	goto o
U:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aj
	p = ak
	x = al
	goto V
ad:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	C = 0
	goto c
W:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = as
	goto X
Y:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	q = au
	goto Z
aa:
	A = 0
	m.StepsLeft = b - 1
	aw = Fn9504(m, q, k, p, A)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto ad
	}
	B = aw
	goto ab
ac:
	C = B
	goto c
p:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25314308, h)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		e = c
		f = h
		g = 3
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25326513, 3)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = c
		f = h
		g = 4
		goto a
	}
	goto s
t:
	D = 5
	m.StepsLeft = b - 1
	Fn10736(m, c, 25326505, D)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		e = c
		f = h
		g = D
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25316180, 7)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		e = c
		f = h
		g = 6
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25316172, 9)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		e = c
		f = h
		g = 7
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25327780, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		e = c
		f = h
		g = 8
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25307622, 8193)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		e = c
		f = h
		g = 9
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25316280, 32769)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = c
		f = h
		g = 10
		goto a
	}
	goto E
F:
	E = 1
	m.StepsLeft = b - 1
	Fn10736(m, c, 25303346, E)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == E {
		e = c
		f = h
		g = 11
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25327325, 65537)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		e = c
		f = h
		g = 12
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25325658, 3)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		e = c
		f = h
		g = 13
		goto a
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25317065, 9)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = c
		f = h
		g = 14
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25303815, 134217729)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		e = c
		f = h
		g = 15
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25310395, 671088641)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		e = c
		f = h
		g = 16
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25303806, 536870913)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		e = c
		f = h
		g = 17
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn10736(m, c, 25325089, 1006632961)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = c
		f = h
		g = 18
		goto a
	}
	goto b
	goto b
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ae, af, ag, ah, ai, j, aj, ak, al, am, an, ao, ap, aq, ar int32
	var z, A, B, x, g, G, N, O, H, as, at, au, av, aw, ax, ay int32
	var k, az, P, C, Q, aA, d, D, aB, R, aC, aD, S, I, c, aE int32
	var T, U, V, W, X, Y, h, i, J, e, K, Z, aF, aa, f, E int32
	var aG, ab, aH, aI, aJ, L, ac, aK, F, n, aL, aM, aN, ad, w, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, o, p, q, r int32
	var s, t, u, v, a1, a2, a3, a4, a5, a6, l, a7, a8, a9 int32
	var ba, bb int64
	y = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	z = l0
	A = l1
	B = l2
	x = l3
	g = l4
	G = y
	N = y
	O = y
	H = y
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	k = y
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	d = N
	D = O
h:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(k == R) != 0 {
		goto i
	}
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	I = x
	c = D
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	V = z
	W = A
	X = B
	Y = I
n:
	h = V
	i = W
	J = X
	e = Y
	K = G
	Z = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto p
	}
	f = J
	E = Z
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	F = K
	n = E
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	w = F
y:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 4) != 0 {
		goto B
	}
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 5) != 0 {
		goto D
	}
E:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(k == 6) != 0 {
		goto F
	}
G:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(k == 7) != 0 {
		goto H
	}
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
b:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 36
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+32))
	z = aj
	A = ak
	B = al
	x = am
	g = an
	G = ar
	N = ao
	O = ap
	H = aq
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 36
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	k = ay
	goto f
g:
	P = m.G0
	C = P + -64
	m.G0 = C
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = x - Q
	aA = int32(*(*int16)(unsafe.Add(a, uint32(x<<(uint(Q)%32))+uint32(_consts[28]))))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = aA
	d = C
	D = P + -16
	goto h
i:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25398750, D)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		o = z
		p = A
		q = B
		r = x
		s = G
		t = D
		u = H
		v = 0
		goto a
	}
	goto j
k:
	S = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[29]))))
	I = base.B2i32(S <= 0)
	c = S
	goto l
m:
	if I != 0 {
		goto b
	}
	T = 2
	U = 4
	V = z - c<<1 + T
	W = A - c<<(uint(T)%32) + U
	X = 0
	Y = B - c<<(uint(U)%32) + 28
	goto n
p:
	aa = J + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	f = aa
	E = d + 32
	goto q
r:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25378870, E)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aH = m.G1
	if aH == ab {
		o = h
		p = i
		q = f
		r = e
		s = K
		t = c
		u = E
		v = ab
		goto a
	}
	goto s
t:
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	L = int32(*(*int16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[30]))))
	if L < 162 {
		goto M
	}
	ac = 25237095
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	aK = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	F = d + 16
	n = L
	goto u
M:
	ac = 25236380
	goto N
v:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25367001, F)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = h
		p = i
		q = f
		r = e
		s = F
		t = c
		u = n
		v = 2
		goto a
	}
	goto w
x:
	ba = *(*int64)(unsafe.Add(a, uint32(e-12)))
	ad = e - 4
	bb = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	w = ad
	goto y
z:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25294693, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 3
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25384109, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 4
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn1293(m, n, i, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 5
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25366969, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 6
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25404062, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 7
		goto a
	}
	goto I
J:
	aZ = base.B2i32(f != c)
	if f != c {
		h = h + 2
		i = i + 4
		J = f
		e = e + 16
		K = w
		Z = aZ
		goto o
	}
	goto b
K:
	m.G0 = d - -64
	goto L
}
func Fn1135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, l, g, ah int32
	var ai, aj, D, ba, bb, bc, bd, be, bf, bg, p, bh, bi, ak, al, bj int32
	var am, an, ao, ap, bk, E, F, G, h, bl, bm, aq, H, bn, ar, as int32
	var at, q, r, bo, I, n, bp, J, au, bq, br, K, av, bs, bt, L int32
	var aw, bu, bv, ax, s, N, O, ay, bw, bx, e, c, by, P, d, Q int32
	var bz, az, aA, bA, bB, bC, bD, bE, R, bF, bG, bH, t, S, aB, bI int32
	var bJ, bK, bL, bM, bN, bO, aC, bP, bQ, T, bR, aD, bS, bT, aE, bU int32
	var bV, bW, bX, bY, bZ, b0, U, b1, b2, b3, aF, b4, u, b5, b6, v int32
	var b7, w, b8, aG, x, b9, V, i, aH, aI, aJ, aK, W, aL, aM, aN int32
	var X, aO, aP, ca, o, aQ, cb, y, z, cc, aR, cd, ce, cf, cg, ch int32
	var A, ci, cj, ck, cl, B, Y, Z, aS, cm, cn, co, cp, cq, cr, cs int32
	var aT, ct, cu, aa, cv, aU, cw, cx, aV, cy, cz, cA, cB, cC, cD, cE int32
	var C, cF, cG, cH, aW, aX, cI, ab, cJ, cK, ac, cL, aY, cM, cN, cO int32
	var ad, ae, af, ag, cP, cQ, cR, cS, cT, cU, j, cV, cW, cX int32
	_ = cM
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	l = l0
	g = l1
	ah = k
	ai = k
	aj = k
	D = k
l:
	ba = m.G1
	if ba == 2 {
		goto m
	}
	p = k
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	F = ah
	G = ai
	h = aj
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	P = g
	d = F
	Q = G
r:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(p == az) != 0 {
		goto s
	}
	u = Q
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	y = l
	z = D
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	ab = y
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	ac = ab
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
b:
	cO = m.G1
	if cO == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = a4
	g = a9
	ah = a5
	ai = a6
	aj = a7
	D = a8
	goto l
f:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ag
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = af
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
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
	p = bg
	goto n
o:
	bi = m.G0
	ak = 16
	al = bi - ak
	m.G0 = al
	bj = m.G0
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	if am != 0 {
		E = am
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bj-ak)+12)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		E = ao
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	E = bk
g:
	F = E + 312
	G = base.B2i32(g == 0)
	h = al
	goto p
q:
	if G != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if bm&-3 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq&32512 == 17920 {
		goto D
	}
	ar = g
	as = aq
E:
	at = int32(uint32(as)>>8)&127 - 37
	switch at {
	case 0:
		goto F
	default:
		goto b
	case 11, 12, 13, 14, 16, 17, 18:
		c = 25272113
		goto a
	case 15:
		goto G
	case 22, 23, 24, 25, 26, 27, 31, 32, 64, 72, 73, 74:
		goto H
	case 51, 52:
		goto I
	case 53:
		goto J
	case 54:
		goto K
	case 57:
		goto L
	case 58:
		goto M
	case 59:
		goto N
	case 60:
		goto O
	case 62:
		goto P
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if H == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = H
	as = bn
	goto E
a:
	by = *(*int32)(unsafe.Add(a, uint32(l)+256))
	P = by
	d = c
	Q = at
	goto r
Q:
	r = 0
	bo = m.G0
	I = bo - 16
	if 174 < uint32(q) {
		goto R
	}
	n = q
S:
	if n == 0 {
		e = r
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(bp) <= uint32(n) {
		e = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	au = J + 20
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bq&1 == 0 {
		goto T
	}
	K = au
U:
	av = int32(uint32(n) >> 9)
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bs) <= uint32(av) {
		s = r
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = *(*int32)(unsafe.Add(a, uint32(bt+av<<2)))
	if L == 0 {
		s = r
		goto h
	}
	aw = L + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bu&1 == 0 {
		goto V
	}
	ax = aw
W:
	s = ax + n&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	N = 0
	if s == N {
		e = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if O == 0 {
		e = N
		goto c
	}
	ay = O + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if bw&32 == 0 {
		e = ay
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = bx
c:
	if e == 0 {
		goto b
	}
	c = e
	goto a
P:
	c = 25330496
	goto a
O:
	c = 25262649
	goto a
N:
	c = 25256457
	goto a
M:
	c = 25239912
	goto a
L:
	c = 25253214
	goto a
K:
	c = 25347867
	goto a
J:
	c = 25347868
	goto a
I:
	c = 25335497
	goto a
H:
	c = 25241198
	goto a
G:
	c = 25182490
	goto a
F:
	q = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	switch q - 37 {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87, 95, 96, 97, 98, 101, 102, 103, 105:
		goto Q
	default:
		goto b
	}
R:
	n = int32(uint32(q) >> 4)
	goto S
T:
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	K = br
	goto U
V:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bv
	goto W
s:
	aA = 0
	bA = m.G1
	if bA == 2 {
		goto X
	}
	t = 25174093
	S = 42
	aB = aA
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	aC = aA
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	T = aB
ac:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(aC == aD) != 0 {
		goto ad
	}
	aE = t
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b4 = m.G1
	if b4 == 1 {
		ad = l
		ae = Q
		af = D
		ag = 0
		goto f
	}
	u = aF
	goto t
X:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = bF
	S = bG
	aB = bH
	goto Y
ag:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	aF = 0
	goto i
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto aa
ab:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bQ
	goto ac
ad:
	m.StepsLeft = b - 1
	bS = Fn9504(m, T, t, S, 2)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ag
	}
	aE = bS
	goto ae
af:
	aF = aE
	goto i
u:
	if d&3 == 0 {
		i = d
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b6 == 0 {
		goto ah
	}
	v = d + 1
	if v&3 == 0 {
		i = v
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b7 == 0 {
		o = v
		goto e
	}
	w = d + 2
	if w&3 == 0 {
		i = w
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b8 == 0 {
		o = w
		goto e
	}
	aG = 3
	x = d + aG
	if x&aG == 0 {
		i = x
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b9 == 0 {
		o = x
		goto e
	}
	V = d + 4
	if V&3 != 0 {
		o = V
		goto e
	}
	i = V
d:
	aH = i - 5
	aI = i - 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	W = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = W
		goto ai
	}
	aN = aK
	X = W
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ca != 0 {
		aN = aP
		X = X + aO
		goto aj
	}
	o = aP
e:
	aQ = o - d
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+156))
	y = cb
	z = aQ
	goto v
ah:
	aQ = 0
	goto ak
w:
	aR = 0
	cd = m.G1
	if cd == 2 {
		goto al
	}
	B = d
	Y = z
	Z = y
	aS = aR
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	aT = aR
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	aa = aS
aq:
	cv = m.G1
	aU = 0
	if base.B2i32(cv == aU)|base.B2i32(aT == aU) != 0 {
		goto ar
	}
	aV = B
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = 1
	cI = m.G1
	if cI == aX {
		ad = y
		ae = u
		af = z
		ag = aX
		goto f
	}
	ab = aW
	goto x
al:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ci
	Y = cj
	Z = ck
	aS = cl
	goto am
au:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	aW = 0
	goto j
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aT = cs
	goto ao
ap:
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = cu
	goto aq
ar:
	m.StepsLeft = b - 1
	cw = Fn9473(m, aa, B, Y, Z)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto au
	}
	aV = cw
	goto as
at:
	aW = aV
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	cK = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = cK
	goto z
A:
	aY = 2
	m.StepsLeft = b - 1
	cM = Fn10834(m, P, ac, aY, h)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ad = ac
		ae = u
		af = z
		ag = aY
		goto f
	}
	goto b
B:
	m.G0 = h + 16
	goto C
}
func Fn1301(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, a4, d, h int32
	var as, G, o, at, p, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, au int32
	var H, f, be, av, I, aw, J, X, bf, ax, Y, bg, bh, bi, bj, bk int32
	var q, bl, bm, bn, bo, bp, K, L, r, ay, Z, bq, br, bs, bt, bu int32
	var bv, bw, N, bx, by, aa, s, bz, az, bA, bB, O, bC, bD, bE, t int32
	var P, bF, aA, bG, bH, aB, bI, ab, bJ, ac, bK, bL, aC, bM, bN, bO int32
	var ad, ae, af, ag, bP, bQ, bR, bS, bT, bU, u, bV, bW, bX, bY, Q int32
	var R, bZ, b0, aD, c, v, b1, w, b2, aE, b3, b4, S, b5, aF, b6 int32
	var b7, l, x, T, b8, aG, U, b9, ca, cb, ah, cc, cd, aH, V, ai int32
	var aI, ce, aJ, aK, aL, aM, aj, ak, al, cf, cg, aN, am, e, ch, W int32
	var ci, cj, ck, cl, cm, cn, aO, co, cp, n, y, an, ao, cq, aP, ap int32
	var cr, aQ, cs, ct, aq, cu, cv, aR, ar, aS, cw, cx, z, A, B, C int32
	var D, E, F, cy, cz, cA, cB, cC, cD, i, cE, cF, cG int32
	_ = bM
	j = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	d = l0
	h = l1
	as = j
	G = j
	o = j
	at = j
	p = j
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	k = j
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	H = as
	f = at
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	J = H
	X = G
m:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(k == ax) != 0 {
		goto n
	}
o:
	Q = J
	R = X
b:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	c = Q
	v = R
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	w = h
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	b4 = m.G1
	if b4 == 0 {
		aL = w
		aM = c
		aj = v
		ak = o
		al = p
		goto v
	}
	S = w
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	l = v
	x = o
	T = p
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	U = T
A:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	ah = x
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	aH = l
E:
	V = aH
	ai = ah
	aI = U
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	aK = c
H:
	aL = S
	aM = aK
	aj = V
	ak = ai
	al = aI
v:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	am = aL
	e = aM
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	W = am
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
N:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	cl = m.G1
	if cl == 0 {
		goto c
	}
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	n = d
	y = W
	an = aj
	ao = ak
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	ap = ao
U:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
	aq = y
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	aR = n
Y:
	ar = aR
	aS = aq
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
c:
	cx = m.G1
	if cx == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	h = a4
	as = aZ
	G = a0
	o = a1
	at = a2
	p = a3
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = F
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 28
	m.StepsLeft = b
	return
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto i
j:
	bd = m.G0
	au = bd - 48
	m.G0 = au
	H = base.B2i32(uint32(h) < 3904)
	f = au
	goto k
l:
	if H != 0 {
		Q = H
		R = G
		goto b
	}
	av = h & 14
	if av != 0 {
		Q = av
		R = G
		goto b
	}
	I = int32(uint32(h)>>4) - 243
	aw = base.B2i32(9 < uint32(I))
	if 9 < uint32(I) {
		Q = I
		R = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	J = f + 32
	X = aw
	goto m
n:
	Y = 0
	bg = m.G1
	if bg == 2 {
		goto ad
	}
	K = d
	L = 25216458
	r = J
	ay = Y
	Z = Y
ae:
	bq = m.G1
	if bq == 2 {
		goto af
	}
	N = Y
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	s = ay
ai:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(N == az) != 0 {
		goto aj
	}
	O = L
ak:
	bC = m.G1
	if bC == 0 {
		goto al
	}
	t = r
	P = Z
am:
	bF = m.G1
	if t != 0 {
		goto an
	}
	aA = 1
ao:
	if aA != 0 {
		goto ap
	}
	ac = t
aq:
	bK = m.G1
	if bK == 0 {
		goto ar
	}
as:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(N == 2) != 0 {
		goto at
	}
au:
	bO = m.G1
	if bO == 0 {
		goto av
	}
e:
	bY = m.G1
	if bY == 1 {
		z = d
		A = h
		B = J
		C = X
		D = o
		E = p
		F = 0
		goto a
	}
	goto o
ad:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = bl
	L = bp
	r = bm
	ay = bn
	Z = bo
	goto ae
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ag
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = af
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	goto e
af:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	N = bw
	goto ag
ah:
	by = m.G0
	aa = by - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = r
	s = aa
	goto ai
aj:
	m.StepsLeft = b - 1
	bA = Fn9365(m, L, r)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ad = L
		ae = r
		af = Z
		ag = 0
		goto d
	}
	O = bA
	goto ak
al:
	m.StepsLeft = b - 1
	bD = Fn1344(m, K)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
	t = bE
	P = bD
	goto am
an:
	aA = bF
	goto ao
ap:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(N == 1) != 0 {
		goto aw
	}
	ab = t
ax:
	bJ = m.G1
	if bJ == 0 {
		goto ay
	}
az:
	ac = ab
	goto aq
aw:
	m.StepsLeft = b - 1
	bH = Fn9946(m, 25213011, 13)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		ad = O
		ae = t
		af = P
		ag = aB
		goto d
	}
	ab = bH
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[36])) = ab
	goto az
ar:
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	goto as
at:
	aC = 1
	m.StepsLeft = b - 1
	bM = Fn10834(m, P, ac, aC, s)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aC {
		ad = O
		ae = ac
		af = P
		ag = 2
		goto d
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn1295(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + 16
	goto e
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	c = aD
	v = base.B2i32(1 < uint32(aD))
	goto q
r:
	if v != 0 {
		S = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	w = f + 16
	goto s
t:
	m.StepsLeft = b - 1
	Fn7942(m, d, 25354579, w)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b3 = m.G1
	if b3 == aE {
		z = d
		A = w
		B = c
		C = v
		D = o
		E = p
		F = aE
		goto a
	}
	goto u
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aF
	x = b7
	T = base.B2i32(aF != b6)
	goto y
z:
	if T != 0 {
		V = l
		ai = x
		aI = T
		goto F
	}
	aG = l << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	U = aG
	goto A
B:
	m.StepsLeft = b - 1
	ca = Fn5798(m, x, U, 4, l)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		z = d
		A = S
		B = c
		C = l
		D = x
		E = U
		F = 2
		goto a
	}
	ah = ca
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = cd
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 1
	aJ = ai + V<<2
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S
	aK = aJ
	goto H
I:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	am = base.B2i32(aN == 0)
	e = aN
	goto J
K:
	if am != 0 {
		goto c
	}
	W = base.B2i32(1 < uint32(e))
	goto L
M:
	if W != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto N
O:
	m.StepsLeft = b - 1
	Fn7942(m, d, 25354579, f)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		z = d
		A = W
		B = e
		C = aj
		D = ak
		E = al
		F = 3
		goto a
	}
	goto P
R:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aO
	y = cp
	an = cn
	ao = base.B2i32(aO != co)
	goto S
T:
	if ao != 0 {
		ar = n
		aS = y
		goto Z
	}
	aP = n << 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	ap = aP
	goto U
V:
	aQ = 4
	m.StepsLeft = b - 1
	cs = Fn5798(m, y, ap, aQ, n)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		z = n
		A = y
		B = e
		C = an
		D = ap
		E = al
		F = aQ
		goto a
	}
	aq = cs
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = cv
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(aS+ar<<2))) = an
	goto c
ab:
	m.G0 = f + 48
	goto ac
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, c, P int32
	var e, as, x, at, y, bi, bj, bk, bl, bm, bn, bo, f, bp, au, av int32
	var bq, s, Q, t, br, aw, bs, bt, R, bu, z, bv, S, ax, bw, ay int32
	var az, bx, aA, by, bz, aB, T, U, V, bA, p, A, W, h, bB, aC int32
	var bC, bD, bE, bF, bG, B, bH, bI, bJ, bK, C, X, Y, aD, bL, bM int32
	var bN, bO, bP, bQ, bR, aE, bS, bT, Z, bU, aF, bV, bW, aG, bX, bY int32
	var bZ, b0, b1, b2, b3, D, b4, b5, b6, aH, aI, b7, aa, b8, b9, ca int32
	var E, q, cb, aJ, cc, cd, aK, ce, cf, cg, aL, aM, ch, u, ab, ci int32
	var F, cj, ck, cl, cm, cn, G, co, cp, cq, cr, H, ac, ad, aN, cs int32
	var ct, cu, cv, cw, cx, cy, aO, cz, cA, cB, ae, af, cC, aP, cD, cE int32
	var aQ, cF, cG, cH, cI, cJ, cK, cL, I, cM, cN, cO, aR, cP, ag, cQ int32
	var J, ah, ai, aj, cR, ak, cS, cT, cU, cV, cW, al, cX, cY, cZ, v int32
	var aS, aT, c0, c1, c2, c3, c4, c5, c6, am, c7, c8, c9, da, K, L int32
	var an, db, aU, dc, dd, w, de, df, dg, aV, aW, dh, di, aX, dj, dk int32
	var aY, aZ, dl, dm, dn, do, dp, dq, ao, dr, ds, dt, a0, du, a1, a2 int32
	var N, ap, aq, dv, dw, O, dx, dy, dz, d, dA, ar, dB, dC, a3, dD int32
	var dE, dF, a4, dG, i, j, k, l, n, dH, dI, dJ, dK, dL, dM, o int32
	var dN, dO, dP int32
	var a5, dQ, dR int64
	_ = di
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	c = l0
	P = l1
	e = l2
	as = r
	x = r
	at = r
	y = r
h:
	bi = m.G1
	if bi == 2 {
		goto i
	}
	f = r
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	s = P
	Q = as
	t = at
l:
	br = m.G1
	aw = 0
	if base.B2i32(br == aw)|base.B2i32(f == aw) != 0 {
		goto m
	}
	R = Q
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	z = base.B2i32(R != 3)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	p = s
	A = z
	W = x
	h = y
r:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	aa = A
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	E = aa
	q = W
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	aK = E
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	u = p
	ab = aK
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ag = ab
B:
	cQ = m.G1
	if cQ == 0 {
		a2 = u
		N = ag
		ap = q
		aq = h
		goto C
	}
	J = u
	ah = ag
	ai = q
	aj = h
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	a1 = ah
F:
	a2 = J
	N = a1
	ap = ai
	aq = aj
C:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	O = a2
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	d = O
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	a3 = ap
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	a4 = c
N:
	dG = m.G1
	if dG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bb
	P = bh
	e = bc
	as = bd
	x = be
	at = bf
	y = bg
	goto h
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = n
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 28
	m.StepsLeft = b
	return 0
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto j
k:
	au = m.G0
	av = au - 16
	m.G0 = av
	bq = *(*int32)(unsafe.Add(a, uint32(P)+24))
	s = bq
	Q = au
	t = av
	goto l
m:
	m.StepsLeft = b - 1
	bs = Fn1346(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = s
		j = Q
		k = x
		l = y
		n = 0
		goto a
	}
	R = bs
	goto n
o:
	z = R
	goto p
q:
	if z != 0 {
		J = s
		ah = z
		ai = x
		aj = y
		goto D
	}
	S = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = base.B2i32(ax == bw)
	if ay == S {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if az != ax {
		T = S
		U = az
		V = 0
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aA + by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB + aA
	T = bz
	U = aB
	V = bx
b:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	p = T
	A = bA
	W = U
	h = V
	goto r
P:
	T = S
	U = ay
	V = 0
	goto b
s:
	aC = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	C = 25238672
	X = 14
	Y = A
	aD = aC
R:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	aE = aC
T:
	bS = m.G1
	if bS == 0 {
		goto U
	}
	Z = aD
V:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(aE == aF) != 0 {
		goto W
	}
	aG = C
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 1
	b7 = m.G1
	if b7 == aI {
		i = p
		j = A
		k = W
		l = h
		n = aI
		goto a
	}
	aa = aH
	goto t
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bH
	X = bI
	Y = bJ
	aD = bK
	goto R
Z:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aH = 0
	goto c
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aE = bR
	goto T
U:
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bT
	goto V
W:
	m.StepsLeft = b - 1
	bV = Fn9473(m, Z, C, X, Y)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto Z
	}
	aG = bV
	goto X
Y:
	aH = aG
	goto c
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	ca = *(*int32)(unsafe.Add(a, _consts[37]))
	E = ca
	q = b9
	goto v
w:
	aJ = 1
	m.StepsLeft = b - 1
	cc = Fn10834(m, q, E, aJ, t)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aJ {
		i = p
		j = E
		k = q
		l = h
		n = 2
		goto a
	}
	aK = cc
	goto x
y:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	cg = cf | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(cg)
	aL = 0
	aM = base.B2i32(p == aL)
	if aM == aL {
		goto aa
	}
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+156))
	u = ch
	ab = aM
	goto z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	goto ab
A:
	F = 0
	cj = m.G1
	if cj == 2 {
		goto ac
	}
	H = F
	ac = F
	ad = u
	aN = F
ad:
	cs = m.G1
	if cs == 2 {
		goto ae
	}
	aO = F
af:
	cz = m.G1
	if cz == 0 {
		goto ag
	}
	ae = ad
	af = aN
ah:
	cC = m.G1
	aP = 0
	if base.B2i32(cC == aP)|base.B2i32(aO == aP) != 0 {
		goto ai
	}
	aQ = H
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		i = u
		j = ab
		k = q
		l = h
		n = 3
		goto a
	}
	ag = aR
	goto B
ac:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	cp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = co
	ac = cp
	ad = cq
	aN = cr
	goto ad
al:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	aR = 0
	goto d
ae:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aO = cy
	goto af
ag:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cB = Fn4557(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = cB
	af = cA
	goto ah
ai:
	m.StepsLeft = b - 1
	cD = Fn9504(m, af, H, ac, ae)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto al
	}
	aQ = cD
	goto aj
ak:
	aR = aQ
	goto d
E:
	ak = 0
	cS = m.G1
	if cS == 2 {
		goto am
	}
	v = J
	aS = ak
	aT = ak
an:
	c0 = m.G1
	if c0 == 2 {
		goto ao
	}
	am = ak
ap:
	c7 = m.G1
	if c7 == 0 {
		goto aq
	}
	K = v
	L = aS
	an = aT
ar:
	db = m.G1
	aU = 0
	if base.B2i32(db == aU)|base.B2i32(am == aU) != 0 {
		goto as
	}
	w = K
at:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto au
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aV = dg & 48
av:
	if aV != 0 {
		goto aw
	}
	aW = 1
ax:
	if aW != 0 {
		goto ay
	}
az:
	dk = m.G1
	if dk == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	du = m.G1
	if du == 1 {
		i = J
		j = ah
		k = ai
		l = aj
		n = 4
		goto a
	}
	a1 = a0
	goto F
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	cY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	v = cX
	aS = cZ
	aT = cY
	goto an
f:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	a0 = 0
	goto e
ao:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	am = c6
	goto ap
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	da = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = da
	L = c8
	an = c9
	goto ar
as:
	m.StepsLeft = b - 1
	dc = Fn9665(m, L, an, K)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aY = K
		aZ = 0
		goto f
	}
	w = dc
	goto at
au:
	aV = L
	goto av
aw:
	aW = de
	goto ax
ay:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(am == 1) != 0 {
		goto aB
	}
aC:
	goto az
aB:
	m.StepsLeft = b - 1
	di = Fn9493(m, w)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dj = m.G1
	if dj == aX {
		aY = w
		aZ = aX
		goto f
	}
	goto aC
aA:
	a0 = w
	goto e
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+204))
	O = dw
	goto H
I:
	m.StepsLeft = b - 1
	dy = Fn7366(m, O, 101, 28, 4)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = O
		j = N
		k = ap
		l = aq
		n = 5
		goto a
	}
	d = dy
	goto J
K:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a5
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dR
	ar = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ar + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dB&32767 | dC<<15
	a3 = ar
	goto L
M:
	m.StepsLeft = b - 1
	dE = Fn7751(m, c, N)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = d
		j = N
		k = a3
		l = aq
		n = 6
		goto a
	}
	a4 = dE
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	m.G0 = t + 16
	m.StepsLeft = b
	return d
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, aa, ab, b, ac, j, l, ad, ae, af, F, ag, G, ah, n, H int32
	var ai, o, aj, k, p, q, ak, al, r, g, I, s, t, u, v, J int32
	var w, h, x, am, y, K, an, L, z, N, O, f, P, i, Q, A int32
	var ao, B, R, ap, S, aq, C, T, ar, U, V, W, X, D, E, Y int32
	var as, Z, d int32
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aa == 0 {
		d = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != l0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch j - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		d = e
		goto a
	default:
	}
	if j == 666 {
		goto b
	}
	if j != 42 {
		d = e
		goto a
	}
b:
	if l1 == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch l - 1 {
	case 0:
		goto e
	case 1:
		d = e
		goto a
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(l2) < uint32(G) {
		goto f
	}
	if l != 0 {
		k = G
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = ah<<1 - 2
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(n+H))) = uint16(ai)
	if n != 0 {
		goto g
	}
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = aj
c:
	p = l1 + (l2 - k)
	q = k
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.StepsLeft = c - 1
	Fn1755(m, b)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 3 <= uint32(r) {
		goto i
	}
	E = r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 8589934592
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = as + E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	d = Y
a:
	m.StepsLeft = c
	return d
e:
	if j != 42 {
		d = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad != 0 {
		d = e
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	af = Fn1742(m, ae, l1, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(F) <= uint32(l2) {
		k = F
		goto c
	}
	p = l1
	q = l2
	goto d
f:
	p = l1
	q = l2
	goto d
g:
	base.MemoryFill(m, H, int32(0), n)
	goto h
i:
	g = r
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g&1 != 0 {
		goto l
	}
	L = I
	z = h
	N = g - 2
m:
	if g != 3 {
		goto n
	}
	W = z
o:
	X = 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	m.StepsLeft = c - 1
	Fn1755(m, b)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(X) < uint32(D) {
		g = D
		goto k
	}
	E = D
	goto j
l:
	x = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+J+2))))
	y = int32(int64(am)^int64(I<<(uint(w)%32))) & v
	K = u + y<<(uint(x)%32)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(t+s&h<<(uint(x)%32)))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(h)
	L = y
	z = h + x
	N = g - 3
	goto m
n:
	O = L
	f = z
	P = N
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = 1
	Q = f + J
	A = 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q+A))))
	B = int32(int64(ao)^int64(O<<(uint(w)%32))) & v
	R = u + B<<(uint(i)%32)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(t+s&f<<(uint(i)%32)))) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(f)
	S = f + i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	C = int32(int64(aq)^int64(B<<(uint(w)%32))) & v
	T = u + C<<(uint(i)%32)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(t+s&S<<(uint(i)%32)))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(S)
	U = f + A
	V = P - A
	if V != 0 {
		O = C
		f = U
		P = V
		goto p
	}
	W = U
	goto o
}
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, a5, a6, a7, a8, a9, u, ba, bb, bc, bd, be, c, v, w, x int32
	var at, bf, bg, bh, bi, bj, bk, bl, f, bm, q, bn, bo, au, av, h int32
	var N, aa, bp, O, ab, ac, bq, aw, br, bs, ad, bt, ax, bu, i, y int32
	var P, ay, d, j, Q, e, bv, az, bw, z, bx, by, bz, bA, bB, A int32
	var bC, bD, bE, bF, bG, R, aA, aB, aC, aD, bH, bI, bJ, bK, bL, bM int32
	var bN, S, bO, bP, aE, aF, aG, ae, bQ, bR, B, C, D, T, bS, aH int32
	var U, bT, aI, bU, bV, E, bW, aJ, r, aK, bX, aL, V, bY, bZ, aM int32
	var b0, s, b1, af, b2, W, b3, b4, ag, b5, b6, aN, b7, ah, ai, aj int32
	var ak, b8, b9, ca, cb, cc, cd, F, ce, cf, cg, aO, aP, ch, g, ci int32
	var aQ, cj, ck, aR, G, cl, cm, cn, aS, aT, co, cp, cq, X, aU, cr int32
	var cs, al, ct, aV, aW, aX, aY, cu, t, H, I, J, cv, cw, cx, aZ int32
	var am, an, ao, cy, cz, Y, cA, cB, cC, a0, ap, aq, ar, cD, cE, Z int32
	var cF, cG, cH, a1, a2, a3, a4, cI, cJ, as, cK, cL, cM, k, l, n int32
	var o, p, cN, cO, cP, cQ, cR, cS, K, cT, cU, cV int32
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto f
	}
	c = l0
	v = l1
	w = L
	x = L
	at = L
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	f = L
i:
	bm = m.G1
	if bm != 0 {
		goto j
	}
	q = base.B2i32(c == 0)
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	h = w
	N = x
	aa = q
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ac = aa
o:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(f == aw) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ad = ac
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	d = c
	j = h
	Q = N
	e = ad
u:
	bv = m.G1
	if j != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
	G = Q
y:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aS = base.B2i32(cn == e)
A:
	if aS != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
	aX = j
	aY = G
E:
	cu = m.G1
	if cu == 0 {
		goto F
	}
	t = d
	H = aX
	I = aY
	J = e
b:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	cx = m.G1
	if cx == 0 {
		goto I
	}
	aZ = t
	am = H
	an = I
	ao = J
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	Y = aZ
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	a0 = Y
	ap = am
	aq = an
	ar = ao
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	Z = a0
R:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	cH = m.G1
	if cH == 0 {
		goto U
	}
	a1 = Z
	a2 = ap
	a3 = aq
	a4 = ar
V:
	cI = m.G1
	if cI == 0 {
		goto W
	}
	as = a1
X:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ba
	v = be
	w = bb
	x = bd
	at = bc
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = p
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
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
	f = bl
	goto i
j:
	q = at
	goto k
l:
	if q != 0 {
		t = c
		H = w
		I = x
		J = q
		goto b
	}
	if c&3 != 0 {
		t = c
		H = w
		I = x
		J = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 12 {
		t = c
		H = w
		I = x
		J = q
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = au & -2
	h = av
	N = au
	aa = av
	goto m
n:
	O = aa
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27705544 {
		ad = O
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if ab != 0 {
		O = ab
		goto ab
	}
	ac = ab
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, h, 27705544)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		k = c
		l = h
		n = N
		o = ac
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ax = c + 20
	if N&1 == 0 {
		goto ac
	}
	i = ax
ad:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&1 == 0 {
		aZ = i
		am = h
		an = y
		ao = ad
		goto J
	}
	P = v >> 1
	if P < 0 {
		a0 = i
		ap = h
		aq = y
		ar = P
		goto P
	}
	if y&64 != 0 {
		a1 = i
		a2 = h
		a3 = y
		a4 = P
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = i
	j = base.B2i32(ay != 2)
	Q = ay
	e = P
	goto u
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = bu
	goto ad
v:
	az = bv
	goto w
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 1) != 0 {
		goto ae
	}
	g = Q
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	G = g
	goto y
ae:
	z = 0
	bx = m.G1
	if bx == 2 {
		goto ah
	}
	R = e
	aA = z
	aB = z
	aC = z
	aD = z
ai:
	bH = m.G1
	if bH == 2 {
		goto aj
	}
	S = z
ak:
	bO = m.G1
	if bO == 0 {
		goto al
	}
	B = aA
	C = aB
	D = aC
	T = aD
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	U = R
ao:
	bT = m.G1
	aI = 0
	if base.B2i32(bT == aI)|base.B2i32(S == aI) != 0 {
		goto ap
	}
	E = B
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	r = U
	aK = E
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
	V = aK
au:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
	s = V
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	af = C
ay:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == 2) != 0 {
		goto az
	}
	ag = r
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
aC:
	aN = s
aD:
	b7 = m.G1
	if b7 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 1
	ch = m.G1
	if ch == aP {
		k = d
		l = j
		n = Q
		o = e
		p = aP
		goto a
	}
	g = aO
	goto af
ah:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = bC
	aA = bG
	aB = bD
	aC = bE
	aD = bF
	goto ai
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aO = 0
	goto d
aj:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = bN
	goto ak
al:
	bP = m.G0
	aE = bP - 16
	m.G0 = aE
	aF = R + 17
	aG = 24
	if uint32(aG) < uint32(aF) {
		goto aF
	}
	ae = aG
aG:
	m.StepsLeft = b - 1
	bQ = Fn5755(m, ae)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	B = base.B2i32(bQ == 0)
	C = ae
	D = aE
	T = bR
	goto am
aF:
	ae = aF
	goto aG
an:
	if B != 0 {
		r = R
		aK = B
		goto as
	}
	m.StepsLeft = b - 1
	aH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aH
	U = aH
	goto ao
ap:
	m.StepsLeft = b - 1
	bU = Fn5601(m, U, T, 5, C)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		ah = U
		ai = B
		aj = C
		ak = 0
		goto c
	}
	E = bU
	goto aq
ar:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(E+12))) = aJ
	aN = E
	goto aD
at:
	m.StepsLeft = b - 1
	aL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aL
	V = aL
	goto au
av:
	m.StepsLeft = b - 1
	bZ = Fn5601(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b0 = m.G1
	if b0 == aM {
		ah = r
		ai = V
		aj = C
		ak = aM
		goto c
	}
	s = bZ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(s+20))) = r
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 0
	af = s + 16
	goto ay
az:
	W = 1
	m.StepsLeft = b - 1
	b3 = Fn5803(m, W, r, W, W)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == W {
		ah = r
		ai = s
		aj = af
		ak = 2
		goto c
	}
	ag = b3
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(b6)
	goto aC
aE:
	m.G0 = D + 16
	aO = aN
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	aQ = g + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cj&32 != 0 {
		goto aH
	}
	aR = aQ
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aR
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
e:
	m.StepsLeft = b
	return v
aH:
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = ck
	goto aI
z:
	aS = j
	goto A
B:
	aT = cl
	goto C
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 2) != 0 {
		goto aJ
	}
aK:
	cq = m.G1
	if cq == 0 {
		goto aL
	}
	aV = j
	aW = G
aM:
	aX = aV
	aY = aW
	goto E
aJ:
	m.StepsLeft = b - 1
	Fn9572(m, G, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = d
		l = j
		n = G
		o = e
		p = 2
		goto a
	}
	goto aK
aL:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = X + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if cr&32 != 0 {
		goto aN
	}
	al = aU
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al + ct
	aV = al
	aW = X
	goto aM
aN:
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	al = cs
	goto aO
F:
	m.StepsLeft = b
	return v
G:
	m.StepsLeft = b - 1
	Fn5077(m, t, 25238032)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		k = t
		l = H
		n = I
		o = J
		p = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cz = *(*int32)(unsafe.Add(a, _consts[39]))
	Y = cz
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, Y, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		k = Y
		l = am
		n = an
		o = ao
		p = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = cE
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25254380, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = Z
		l = ap
		n = aq
		o = ar
		p = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cJ = *(*int32)(unsafe.Add(a, _consts[40]))
	as = cJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = as
		l = a2
		n = a3
		o = a4
		p = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fE, fF, fG, fH, fI, s, fJ, fK, fL, fM, fN, fO, fP, ac, l int32
	var bF, bG, A, ax, ay, fQ, fR, fS, fT, fU, fV, fW, j, fX, fY, bH int32
	var fZ, ad, g, f0, bI, f1, f2, f3, f4, f5, bJ, f6, f7, ae, az, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, bK, gg, gh, bL, gi, gj, gk, gl, gm int32
	var gn, gp, bM, gq, gr, gs, bN, gt, k, gu, af, t, gv, gw, ag, gx int32
	var gy, bO, gz, aA, gA, ah, gB, gC, ai, P, gD, bP, gE, gF, Q, gG int32
	var bQ, bR, bS, aB, R, gH, aj, gI, aC, gJ, gK, gL, gM, gN, bT, gO int32
	var gP, ak, bU, gQ, gR, gS, gT, gU, gV, gW, bV, gX, bW, u, bX, gY int32
	var gZ, g0, bY, g1, g2, aD, g3, bZ, g4, g5, g6, g7, g8, g9, ha, b0 int32
	var hb, hc, hd, b1, he, b2, hf, aE, aF, hg, hh, v, i, B, C, b3 int32
	var hi, aG, aH, b4, b5, b6, aI, b7, b8, b9, ca, cb, aJ, e, hj, cc int32
	var hk, cd, hl, ce, hm, cf, hn, cg, ho, ch, hp, ci, hq, cj, hr, ck int32
	var hs, cl, ht, cm, hu, cn, hv, co, hw, cp, hx, cq, hy, aK, cr, cs int32
	var ct, al, am, cu, aL, D, cv, cw, cx, cy, c, cz, cA, cB, hz, cC int32
	var hA, cD, hB, cE, hC, cF, hD, cG, hE, cH, hF, cI, hG, cJ, hH, cK int32
	var hI, cL, hJ, cM, hK, cN, hL, cO, hM, cP, hN, cQ, cR, hO, an, aM int32
	var cS, cT, ao, aN, S, aO, aP, cU, cV, cW, aQ, cX, cY, cZ, aR, c0 int32
	var c1, hP, aS, c2, c3, c4, c5, aT, aU, c6, E, c7, c8, hQ, c9, hR int32
	var da, hS, db, hT, aV, dc, dd, de, T, aW, df, hU, dg, dh, aX, di int32
	var dj, dk, aY, dl, dm, hV, aZ, dn, do, dp, dq, a0, a1, dr, F, ds int32
	var dt, hW, du, hX, dv, hY, dw, hZ, a2, dx, dy, dz, a3, a4, dA, h0 int32
	var h1, dB, dC, dD, a5, h2, ap, U, V, h3, dE, h4, h5, W, h6, dF int32
	var a6, h7, dG, a7, X, h8, aq, h9, a8, ia, ib, ic, id, ie, dH, ig int32
	var ih, ar, dI, ii, ij, ik, il, im, in, io, dJ, ip, dK, w, dL, iq int32
	var ir, is, dM, it, iu, a9, iv, dN, iw, ix, iy, iz, iA, iB, iC, dO int32
	var iD, iE, iF, dP, iG, dQ, iH, ba, bb, iI, iJ, x, h, G, H, dR int32
	var iK, bc, bd, dS, dT, dU, be, dV, dW, dX, dY, dZ, bf, f, iL, d0 int32
	var iM, d1, iN, d2, iO, d3, iP, d4, iQ, d5, iR, d6, iS, d7, iT, d8 int32
	var iU, d9, iV, ea, iW, eb, iX, ec, iY, ed, iZ, ee, i0, bg, ef, eg int32
	var eh, as, at, ei, bh, I, ej, ek, el, em, d, en, eo, ep, i1, eq int32
	var i2, er, i3, es, i4, et, i5, eu, i6, ev, i7, ew, i8, ex, i9, ey int32
	var ja, ez, jb, eA, jc, eB, jd, eC, je, eD, jf, eE, eF, jg, au, bi int32
	var eG, eH, av, bj, Y, bk, bl, eI, eJ, eK, bm, eL, eM, eN, bn, eO int32
	var eP, jh, bo, eQ, eR, eS, eT, bp, bq, eU, J, eV, eW, ji, eX, jj int32
	var eY, jk, eZ, jl, br, e0, e1, e2, Z, bs, e3, jm, e4, e5, bt, e6 int32
	var e7, e8, bu, e9, fa, jn, bv, fb, fc, fd, fe, bw, bx, ff, K, fg int32
	var fh, jo, fi, jp, fj, jq, fk, jr, by, fl, fm, fn, bz, bA, fo, js int32
	var jt, fp, fq, fr, bB, fs, ft, fu, aa, ab, L, ju, fv, jv, jw, jx int32
	var jy, jz, fw, jA, jB, N, fx, jC, jD, jE, jF, jG, jH, jI, fy, jJ int32
	var fz, jK, aw, jL, fA, bC, jM, jN, O, jO, fB, jP, fC, jQ, jR, jS int32
	var jT, jU, jV, fD, jW, jX, jY, bD, jZ, bE, j0, j1, j2, j3, n, o int32
	var p, q, r, j4, j5, j6, j7, j8, j9, y, ka, kb, kc int32
	_ = j1
	z = 0
	fE = m.G1
	if fE == 2 {
		goto s
	}
	ac = l0
	l = l1
	bF = z
	bG = z
	A = z
	ax = z
	ay = z
t:
	fQ = m.G1
	if fQ == 2 {
		goto u
	}
	j = z
v:
	fX = m.G1
	if fX == 0 {
		goto w
	}
	ad = bF
	g = bG
x:
	f0 = m.G1
	bI = 0
	if base.B2i32(f0 == bI)|base.B2i32(j == bI) != 0 {
		goto y
	}
	k = ay
z:
	gu = m.G1
	if gu == 0 {
		goto A
	}
	af = ad
	t = ax
B:
	gv = m.G1
	if gv == 0 {
		goto C
	}
	ag = af
D:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	aA = ag
F:
	gA = m.G1
	if gA != 0 {
		goto G
	}
	ah = base.B2i32(aA == 0)
H:
	gB = m.G1
	if gB == 0 {
		goto I
	}
	ai = ah
	P = A
J:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	Q = ai
L:
	gG = m.G1
	if gG == 0 {
		goto M
	}
	bR = Q
N:
	bS = bR
	aB = P
	R = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = m.G1
	if gH != 0 {
		goto P
	}
	aj = g + 24
Q:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
	b2 = aj
S:
	hf = m.G1
	if hf == 0 {
		goto T
	}
	ap = b2
	U = aB
	V = R
U:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	W = ap
W:
	h6 = m.G1
	if h6 == 0 {
		goto X
	}
	a6 = W
Y:
	h7 = m.G1
	if h7 == 0 {
		aa = a6
		ab = U
		L = V
		goto b
	}
	dG = a6
	a7 = U
	X = V
Z:
	h8 = m.G1
	if h8 != 0 {
		goto aa
	}
	aq = g + 28
ab:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	dQ = aq
ad:
	iH = m.G1
	if iH == 0 {
		goto ae
	}
	fs = dQ
	ft = a7
	fu = X
af:
	aa = fs
	ab = ft
	L = fu
b:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
	bE = aa
ah:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(j == 7) != 0 {
		goto ai
	}
aj:
	j3 = m.G1
	if j3 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 28
	fI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(s)))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = fJ
	l = fP
	bF = fK
	bG = fL
	A = fM
	ax = fN
	ay = fO
	goto t
a:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = r
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = q
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 28
	m.StepsLeft = b
	return 0
u:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	j = fW
	goto v
w:
	fY = m.G0
	bH = fY - 32
	m.G0 = bH
	fZ = *(*int32)(unsafe.Add(a, _consts[41]))
	ad = fZ
	g = bH
	goto x
y:
	f1 = m.G1
	if f1 == 2 {
		goto al
	}
	ae = ac
	az = ad
am:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto an
	}
	bK = 0
ao:
	if base.B2i32(f8 == 0)|base.B2i32(bK == 0) != 0 {
		goto ap
	}
	bL = ae
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gt = m.G1
	if gt == 1 {
		n = ad
		o = A
		p = ax
		q = ay
		r = 0
		goto a
	}
	k = bN
	goto z
al:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ae = f6
	az = f7
	goto am
as:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	bN = 0
	goto f
an:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bK = gf
	goto ao
ap:
	m.StepsLeft = b - 1
	gg = Fn10642(m, ae, az, 2)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto as
	}
	bL = gg
	goto aq
ar:
	bN = bL
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	af = base.B2i32(l == 2)
	t = 1
	goto B
C:
	if af != 0 {
		aa = af
		ab = A
		L = t
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = gw
	goto D
E:
	m.StepsLeft = b - 1
	gy = Fn7598(m, l, ag)
	a = m.M
	b = m.StepsLeft
	bO = 1
	gz = m.G1
	if gz == bO {
		n = ag
		o = A
		p = t
		q = k
		r = bO
		goto a
	}
	aA = gy
	goto F
G:
	ah = aA
	goto H
I:
	if ah != 0 {
		dG = ah
		a7 = A
		X = t
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16385
	gC = *(*int32)(unsafe.Add(a, _consts[43]))
	ai = gC
	P = g + 16
	goto J
K:
	bP = 1
	m.StepsLeft = b - 1
	gE = Fn10834(m, l, ai, bP, P)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == bP {
		n = ai
		o = P
		p = t
		q = k
		r = 2
		goto a
	}
	Q = gE
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	bQ = base.B2i32(Q == 2)
	if Q == 2 {
		aa = bQ
		ab = P
		L = t
		goto b
	}
	bR = bQ
	goto N
P:
	aj = bS
	goto Q
R:
	aC = 0
	gJ = m.G1
	if gJ == 2 {
		goto at
	}
	ak = aj
	bU = aC
au:
	gQ = m.G1
	if gQ == 2 {
		goto av
	}
	bV = aC
aw:
	gX = m.G1
	if gX == 0 {
		goto ax
	}
	u = bU
	bX = aC
ay:
	gY = m.G1
	if gY == 0 {
		goto az
	}
aA:
	g0 = m.G1
	bY = 0
	if base.B2i32(g0 == bY)|base.B2i32(bV == bY) != 0 {
		goto aB
	}
	aD = u
aC:
	g3 = m.G1
	if g3 == 0 {
		goto aD
	}
aE:
	bZ = aD
aF:
	g4 = m.G1
	if g4 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	he = m.G1
	if he == 1 {
		n = aj
		o = aB
		p = R
		q = k
		r = 3
		goto a
	}
	b2 = b1
	goto S
at:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 8
	gN = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bT)))
	gP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ak = gO
	bU = gP
	goto au
aH:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ak
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = u
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	b1 = 0
	goto g
av:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	bV = gW
	goto aw
ax:
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	u = bW
	bX = base.B2i32(bW == 0)
	goto ay
az:
	if bX != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if gZ&31 == 5 {
		bZ = u
		goto aF
	}
h:
	goto aA
aB:
	m.StepsLeft = b - 1
	g1 = Fn7622(m, u, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto aH
	}
	aD = g1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD
	goto aE
aG:
	b1 = bZ
	goto g
T:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aF = aE + 16
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if hg&32 != 0 {
		goto aI
	}
	v = aF
aJ:
	i = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	B = R & 65535
	C = int32(uint32(R) >> 16)
	b3 = 1
	if i == b3 {
		goto aK
	}
	if v != 0 {
		goto aL
	}
	dD = b3
aM:
	a5 = dD
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 16385
	h2 = *(*int32)(unsafe.Add(a, _consts[43]))
	ap = h2
	U = aF
	V = a5
	goto U
aI:
	hh = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = hh
	goto aJ
aK:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aG = B + hi
	if 65520 < uint32(aG) {
		goto aN
	}
	aH = aG
aO:
	b4 = aH + C
	b5 = b4 << 16
	if 65520 < uint32(b4) {
		goto aP
	}
	b6 = b5
aQ:
	a5 = b6 | aH
	goto i
aN:
	aH = aG - 65521
	goto aO
aP:
	b6 = b5 + 983040
	goto aQ
aL:
	if 16 <= uint32(i) {
		goto aR
	}
	if i == 0 {
		T = B
		aW = C
		goto j
	}
	cV = i & 3
	if cV == 0 {
		goto aS
	}
	cW = i
	aQ = v
	cX = B
	cY = C
	cZ = cV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	c0 = aQ + aR
	c1 = cW - aR
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aS = cX + hP
	c2 = aS + cY
	c3 = cZ - aR
	if c3 != 0 {
		cW = c1
		aQ = c0
		cX = aS
		cY = c2
		cZ = c3
		goto aT
	}
	c4 = c1
	c5 = c0
	aT = aS
	aU = c2
aU:
	if uint32(i) < 4 {
		T = aT
		aW = aU
		goto j
	}
	c6 = c4
	E = c5
	c7 = aT
	c8 = aU
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	c9 = c7 + hQ
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	da = c9 + hR
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	db = da + hS
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aV = db + hT
	dc = aV + (db + (da + (c8 + c9)))
	dd = 4
	de = c6 - dd
	if de != 0 {
		c6 = de
		E = E + dd
		c7 = aV
		c8 = dc
		goto aV
	}
	T = aV
	aW = dc
j:
	df = 65521
	hU = base.I32_rem_u_s(aW, df)
	if 65520 < uint32(T) {
		goto aW
	}
	dg = T
aX:
	a5 = hU<<16 | dg
	goto i
k:
	dD = dC<<16 | dB
	goto aM
c:
	dA = 65521
	h0 = base.I32_rem_u_s(a4, dA)
	h1 = base.I32_rem_u_s(a3, dA)
	dB = h1
	dC = h0
	goto k
l:
	if uint32(S) < 4 {
		a3 = a0
		a4 = a1
		goto c
	}
	dr = dp
	F = dq
	ds = a0
	dt = a1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	du = ds + hW
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dv = du + hX
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	dw = dv + hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	a2 = dw + hZ
	dx = a2 + (dw + (dv + (dt + du)))
	dy = 4
	dz = dr - dy
	if dz != 0 {
		dr = dz
		F = F + dy
		ds = a2
		dt = dx
		goto aY
	}
	a3 = a2
	a4 = dx
	goto c
aZ:
	dh = S
	aX = aN
	di = aO
	dj = aP
	dk = cU
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	dl = aX + aY
	dm = dh - aY
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aZ = di + hV
	dn = aZ + dj
	do = dk - aY
	if do != 0 {
		dh = dm
		aX = dl
		di = aZ
		dj = dn
		dk = do
		goto a0
	}
	dp = dm
	dq = dl
	a0 = aZ
	a1 = dn
	goto l
aR:
	if 5552 <= uint32(i) {
		goto a1
	}
	cv = v
	cw = i
	cx = B
	cy = C
a2:
	c = cv
	cz = cw
	cA = cx
	cB = cy
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cC = cA + hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cD = cC + hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cE = cD + hB
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cF = cE + hC
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	cG = cF + hD
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	cH = cG + hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	cI = cH + hF
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	cJ = cI + hG
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	cK = cJ + hH
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	cL = cK + hI
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	cM = cL + hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cN = cM + hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	cO = cN + hL
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	cP = cO + hM
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	cQ = cP + hN
	cR = 15
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cR))))
	an = cQ + hO
	aM = cC + cB + cD + cE + cF + cG + cH + cI + cJ + cK + cL + cM + cN + cO + cP + cQ + an
	cS = 16
	cT = c + cS
	ao = cz - cS
	if uint32(cR) < uint32(ao) {
		c = cT
		cz = ao
		cA = an
		cB = aM
		goto a3
	}
	if ao == 0 {
		a3 = an
		a4 = aM
		goto c
	}
	aN = cT
	S = ao
	aO = an
	aP = aM
a4:
	cU = S & 3
	if cU != 0 {
		goto aZ
	}
	dp = S
	dq = aN
	a0 = aO
	a1 = aP
	goto l
a1:
	aI = v
	b7 = i
	b8 = B
	b9 = C
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = b8
	cb = b9
	aJ = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aI + aJ
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cc = ca + hj
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	cd = cc + hk
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	ce = cd + hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	cf = ce + hm
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	cg = cf + hn
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	ch = cg + ho
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	ci = ch + hp
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	cj = ci + hq
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	ck = cj + hr
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	cl = ck + hs
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	cm = cl + ht
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	cn = cm + hu
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	co = cn + hv
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	cp = co + hw
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	cq = cp + hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	aK = cq + hy
	cr = cc + cb + cd + ce + cf + cg + ch + ci + cj + ck + cl + cm + cn + co + cp + cq + aK
	cs = aJ + 16
	if cs != 5552 {
		ca = aK
		cb = cr
		aJ = cs
		goto a6
	}
	ct = 65521
	al = base.I32_rem_u_s(cr, ct)
	am = base.I32_rem_u_s(aK, ct)
	cu = 5552
	aL = aI + cu
	D = b7 - cu
	if 5551 < uint32(D) {
		aI = aL
		b7 = D
		b8 = am
		b9 = al
		goto a5
	}
	if D == 0 {
		dB = am
		dC = al
		goto k
	}
	if uint32(D) < 16 {
		aN = aL
		S = D
		aO = am
		aP = al
		goto a4
	}
	cv = aL
	cw = D
	cx = am
	cy = al
	goto a2
aS:
	c4 = i
	c5 = v
	aT = B
	aU = C
	goto aU
aW:
	dg = T - df
	goto aX
V:
	dE = 1
	m.StepsLeft = b - 1
	h4 = Fn10834(m, l, ap, dE, g)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == dE {
		n = ap
		o = U
		p = V
		q = k
		r = 4
		goto a
	}
	W = h4
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	dF = base.B2i32(W != 2)
	if W != 2 {
		bS = dF
		aB = U
		R = V
		goto O
	}
	a6 = dF
	goto Y
aa:
	aq = dG
	goto ab
ac:
	a8 = 0
	ia = m.G1
	if ia == 2 {
		goto a7
	}
	ar = aq
	dI = a8
a8:
	ii = m.G1
	if ii == 2 {
		goto a9
	}
	dJ = a8
ba:
	ip = m.G1
	if ip == 0 {
		goto bb
	}
	w = dI
	dL = a8
bc:
	iq = m.G1
	if iq == 0 {
		goto bd
	}
be:
	is = m.G1
	dM = 0
	if base.B2i32(is == dM)|base.B2i32(dJ == dM) != 0 {
		goto bf
	}
	a9 = w
bg:
	iv = m.G1
	if iv == 0 {
		goto bh
	}
bi:
	dN = a9
bj:
	iw = m.G1
	if iw == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iG = m.G1
	if iG == 1 {
		n = aq
		o = a7
		p = X
		q = k
		r = 5
		goto a
	}
	dQ = dP
	goto ad
a7:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dH)))
	ih = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ar = ig
	dI = ih
	goto a8
bl:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ar
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = w
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 8
	dP = 0
	goto m
a9:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dJ = io
	goto ba
bb:
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	w = dK
	dL = base.B2i32(dK == 0)
	goto bc
bd:
	if dL != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	ir = *(*int32)(unsafe.Add(a, uint32(w)))
	if ir&31 == 5 {
		dN = w
		goto bj
	}
n:
	goto be
bf:
	m.StepsLeft = b - 1
	it = Fn7622(m, w, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto bl
	}
	a9 = it
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	goto bi
bk:
	dP = dN
	goto m
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bb = ba + 16
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	if iI&32 != 0 {
		goto bm
	}
	x = bb
bn:
	h = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	G = X & 65535
	H = int32(uint32(X) >> 16)
	dR = 1
	if h == dR {
		goto bo
	}
	if x != 0 {
		goto bp
	}
	fr = dR
bq:
	bB = fr
o:
	fs = h
	ft = bb
	fu = bB
	goto af
bm:
	iJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	x = iJ
	goto bn
bo:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bc = G + iK
	if 65520 < uint32(bc) {
		goto br
	}
	bd = bc
bs:
	dS = bd + H
	dT = dS << 16
	if 65520 < uint32(dS) {
		goto bt
	}
	dU = dT
bu:
	bB = dU | bd
	goto o
br:
	bd = bc - 65521
	goto bs
bt:
	dU = dT + 983040
	goto bu
bp:
	if 16 <= uint32(h) {
		goto bv
	}
	if h == 0 {
		Z = G
		bs = H
		goto p
	}
	eJ = h & 3
	if eJ == 0 {
		goto bw
	}
	eK = h
	bm = x
	eL = G
	eM = H
	eN = eJ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	eO = bm + bn
	eP = eK - bn
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bo = eL + jh
	eQ = bo + eM
	eR = eN - bn
	if eR != 0 {
		eK = eP
		bm = eO
		eL = bo
		eM = eQ
		eN = eR
		goto bx
	}
	eS = eP
	eT = eO
	bp = bo
	bq = eQ
by:
	if uint32(h) < 4 {
		Z = bp
		bs = bq
		goto p
	}
	eU = eS
	J = eT
	eV = bp
	eW = bq
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	eX = eV + ji
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	eY = eX + jj
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	eZ = eY + jk
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	br = eZ + jl
	e0 = br + (eZ + (eY + (eW + eX)))
	e1 = 4
	e2 = eU - e1
	if e2 != 0 {
		eU = e2
		J = J + e1
		eV = br
		eW = e0
		goto bz
	}
	Z = br
	bs = e0
p:
	e3 = 65521
	jm = base.I32_rem_u_s(bs, e3)
	if 65520 < uint32(Z) {
		goto bA
	}
	e4 = Z
bB:
	bB = jm<<16 | e4
	goto o
q:
	fr = fq<<16 | fp
	goto bq
d:
	fo = 65521
	js = base.I32_rem_u_s(bA, fo)
	jt = base.I32_rem_u_s(bz, fo)
	fp = jt
	fq = js
	goto q
r:
	if uint32(Y) < 4 {
		bz = bw
		bA = bx
		goto d
	}
	ff = fd
	K = fe
	fg = bw
	fh = bx
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	fi = fg + jo
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	fj = fi + jp
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	fk = fj + jq
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	by = fk + jr
	fl = by + (fk + (fj + (fh + fi)))
	fm = 4
	fn = ff - fm
	if fn != 0 {
		ff = fn
		K = K + fm
		fg = by
		fh = fl
		goto bC
	}
	bz = by
	bA = fl
	goto d
bD:
	e5 = Y
	bt = bj
	e6 = bk
	e7 = bl
	e8 = eI
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	e9 = bt + bu
	fa = e5 - bu
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bv = e6 + jn
	fb = bv + e7
	fc = e8 - bu
	if fc != 0 {
		e5 = fa
		bt = e9
		e6 = bv
		e7 = fb
		e8 = fc
		goto bE
	}
	fd = fa
	fe = e9
	bw = bv
	bx = fb
	goto r
bv:
	if 5552 <= uint32(h) {
		goto bF
	}
	ej = x
	ek = h
	el = G
	em = H
bG:
	d = ej
	en = ek
	eo = el
	ep = em
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eq = eo + i1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	er = eq + i2
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	es = er + i3
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	et = es + i4
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	eu = et + i5
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ev = eu + i6
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ew = ev + i7
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ex = ew + i8
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ey = ex + i9
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ez = ey + ja
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	eA = ez + jb
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	eB = eA + jc
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	eC = eB + jd
	je = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	eD = eC + je
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	eE = eD + jf
	eF = 15
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d+eF))))
	au = eE + jg
	bi = eq + ep + er + es + et + eu + ev + ew + ex + ey + ez + eA + eB + eC + eD + eE + au
	eG = 16
	eH = d + eG
	av = en - eG
	if uint32(eF) < uint32(av) {
		d = eH
		en = av
		eo = au
		ep = bi
		goto bH
	}
	if av == 0 {
		bz = au
		bA = bi
		goto d
	}
	bj = eH
	Y = av
	bk = au
	bl = bi
bI:
	eI = Y & 3
	if eI != 0 {
		goto bD
	}
	fd = Y
	fe = bj
	bw = bk
	bx = bl
	goto r
bF:
	be = x
	dV = h
	dW = G
	dX = H
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = dW
	dZ = dX
	bf = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = be + bf
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d0 = dY + iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	d1 = d0 + iM
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	d2 = d1 + iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	d3 = d2 + iO
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	d4 = d3 + iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	d5 = d4 + iQ
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	d6 = d5 + iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	d7 = d6 + iS
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	d8 = d7 + iT
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	d9 = d8 + iU
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	ea = d9 + iV
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	eb = ea + iW
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	ec = eb + iX
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	ed = ec + iY
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	ee = ed + iZ
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+15))))
	bg = ee + i0
	ef = d0 + dZ + d1 + d2 + d3 + d4 + d5 + d6 + d7 + d8 + d9 + ea + eb + ec + ed + ee + bg
	eg = bf + 16
	if eg != 5552 {
		dY = bg
		dZ = ef
		bf = eg
		goto bK
	}
	eh = 65521
	as = base.I32_rem_u_s(ef, eh)
	at = base.I32_rem_u_s(bg, eh)
	ei = 5552
	bh = be + ei
	I = dV - ei
	if 5551 < uint32(I) {
		be = bh
		dV = I
		dW = at
		dX = as
		goto bJ
	}
	if I == 0 {
		fp = at
		fq = as
		goto q
	}
	if uint32(I) < 16 {
		bj = bh
		Y = I
		bk = at
		bl = as
		goto bI
	}
	ej = bh
	ek = I
	el = at
	em = as
	goto bG
bw:
	eS = h
	eT = x
	bp = G
	bq = H
	goto by
bA:
	e4 = Z - e3
	goto bB
ag:
	fv = 0
	jv = m.G1
	if jv == 2 {
		goto bL
	}
	N = L
	fx = fv
bM:
	jC = m.G1
	if jC == 2 {
		goto bN
	}
	fy = fv
bO:
	jJ = m.G1
	if jJ == 0 {
		goto bP
	}
	aw = fx
bQ:
	jL = m.G1
	fA = 0
	if base.B2i32(jL == fA)|base.B2i32(fy == fA) != 0 {
		goto bR
	}
	O = aw
bS:
	jO = m.G1
	if jO == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jZ = m.G1
	if jZ == 1 {
		n = aa
		o = ab
		p = L
		q = k
		r = 6
		goto a
	}
	bE = bD
	goto ah
bL:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 8
	jz = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(fw)))
	jB = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	N = jA
	fx = jB
	goto bM
bU:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = N
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = aw
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 8
	bD = 0
	goto e
bN:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	fy = jI
	goto bO
bP:
	if !(uint32(N) <= 1073741823) {
		jK = *(*int32)(unsafe.Add(a, _consts[23]))
		aw = jK
		goto bQ
	}
	fz = 1
	bD = N<<(uint(fz)%32) | fz
	goto e
bR:
	bC = 1
	m.StepsLeft = b - 1
	jM = Fn4174(m, aw, bC, bC)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == bC {
		goto bU
	}
	O = jM
	goto bS
bT:
	fB = *(*int32)(unsafe.Add(a, uint32(O)))
	if fB&16384 != 0 {
		goto bV
	}
	jP = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = N
	fC = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = fC
	bD = O
	goto e
bV:
	*(*int32)(unsafe.Add(a, uint32(O))) = fB&-16744449 | 32768
	fC = N
	goto bW
ai:
	m.StepsLeft = b - 1
	j1 = Fn5990(m, k, bE, l)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		n = bE
		o = ab
		p = L
		q = k
		r = 7
		goto a
	}
	goto aj
ak:
	m.G0 = g + 32
	m.StepsLeft = b
	return ac
}
func Fn1897(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, bD, bE, bF, bG, bH, K, bI, bJ, bK, j, v, av, bL, bM, bN int32
	var bO, bP, bQ, bR, e, bS, bT, L, w, c, bU, N, aw, bV, ax, O int32
	var ay, bW, bX, bY, P, az, aA, aB, x, y, bZ, aC, Q, b0, b1, b2 int32
	var b3, b4, k, b5, b6, b7, b8, b9, ca, R, S, T, z, aD, aE, cb int32
	var cc, cd, ce, cf, cg, ch, aF, ci, cj, U, aG, V, W, ck, aH, cl int32
	var cm, aI, cn, co, cp, cq, cr, cs, ct, l, cu, cv, cw, aJ, cx, aK int32
	var cy, A, aL, B, X, cz, Y, cA, cB, cC, cD, cE, aM, cF, cG, p int32
	var aN, cH, cI, cJ, cK, cL, cM, cN, Z, cO, cP, aO, q, aP, cQ, cR int32
	var aQ, cS, cT, cU, cV, aa, cW, aR, cX, cY, aS, aT, cZ, c0, c1, c2 int32
	var c3, c4, aU, c5, c6, c7, aV, c8, c9, d, aW, da, C, db, ab, dc int32
	var dd, de, df, dg, aX, dh, di, D, aY, dj, dk, dl, dm, dn, do, dp int32
	var aZ, dq, a0, f, a1, dr, ds, dt, a2, du, dv, ac, dw, a3, dx, dy int32
	var dz, dA, dB, dC, dD, a4, dE, dF, dG, a5, dH, a6, dI, r, a7, a8 int32
	var dJ, a9, dK, dL, ba, bb, bc, dM, bd, ad, be, dN, dO, dP, ae, bf int32
	var bg, bh, E, s, dQ, af, dR, dS, dT, dU, dV, n, dW, dX, dY, dZ int32
	var d0, d1, ag, ah, ai, F, bi, bj, d2, d3, d4, d5, d6, d7, d8, bk int32
	var d9, ea, aj, bl, ak, al, eb, bm, ec, ed, bn, ee, ef, eg, eh, ei int32
	var ej, ek, o, el, em, en, bo, eo, bp, ep, am, bq, G, H, eq, br int32
	var an, er, es, I, et, eu, ev, bs, ao, ew, ex, J, ey, ez, eA, ap int32
	var bt, eB, aq, eC, eD, eE, eF, eG, bu, eH, eI, t, bv, eJ, eK, eL int32
	var eM, eN, eO, eP, ar, eQ, eR, bw, u, bx, eS, eT, by, eU, eV, eW int32
	var eX, as, eY, bz, eZ, e0, bA, bB, e1, e2, e3, e4, e5, e6, bC, e7 int32
	var e8, e9, fa, fb, g, h, i, fc, fd, fe, ff, fg, fh, at, fi, fj int32
	var fk int32
	au = 0
	bD = m.G1
	if bD == 2 {
		goto i
	}
	j = l0
	v = l1
	av = au
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	e = au
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	w = v
	c = av
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	x = j
	y = w
p:
	bZ = m.G1
	aC = 0
	if base.B2i32(bZ == aC)|base.B2i32(e == aC) != 0 {
		goto q
	}
	aK = x
r:
	cy = m.G1
	if cy == 0 {
		goto s
	}
	B = aK
	X = y
t:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	c9 = m.G1
	if c9 == 0 {
		goto w
	}
	d = B
	aW = X
x:
	da = m.G1
	if da != 0 {
		goto y
	}
	C = c + 12
z:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	a6 = C
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	E = d
	s = a6
D:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	bp = E
F:
	ep = m.G1
	if ep == 0 {
		goto G
	}
	bq = bp
H:
	G = bq
	H = s
b:
	eq = m.G1
	if eq == 0 {
		goto I
	}
	br = G
	an = H
J:
	er = m.G1
	if er == 0 {
		goto K
	}
	I = br
L:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	bs = I
	ao = an
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	J = bs
R:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	eA = m.G1
	if eA == 0 {
		goto U
	}
	ap = J
	bt = ao
V:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
i:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = bI
	v = bK
	av = bJ
	goto j
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = i
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(at))) = g
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = c
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 12
	m.StepsLeft = b
	return
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e = bR
	goto l
m:
	bT = m.G0
	L = bT - 48
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = v
	w = base.B2i32(v != 2)
	c = L
	goto n
o:
	if w != 0 {
		d = j
		aW = w
		goto x
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25404065
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw&16 == N {
		goto Z
	}
	P = N
	az = aw
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	aA = az & 64
	if aA != 0 {
		br = aA
		an = P
		goto J
	}
	aB = c + 16
	x = aB
	y = aB
	goto p
Z:
	bV = m.G0
	ax = 16
	O = bV - ax
	m.G0 = O
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	bW = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bX = Fn10781(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + ax
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	P = base.B2i32(base.B2i32(bX != 0) != 0)
	az = bY
	goto aa
q:
	Q = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	R = 1188
	S = x
	T = 1189
	z = y
	aD = Q
	aE = Q
ac:
	cb = m.G1
	if cb == 2 {
		goto ad
	}
	aF = Q
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	V = aD
	W = aE
ag:
	ck = m.G1
	aH = 0
	if base.B2i32(ck == aH)|base.B2i32(aF == aH) != 0 {
		goto ah
	}
	aI = z
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cx = m.G1
	if cx == 1 {
		g = x
		h = y
		i = 0
		goto a
	}
	aK = aJ
	goto r
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+20))
	R = b5
	S = b6
	T = b7
	z = b8
	aD = ca
	aE = b9
	goto ac
ak:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = V
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	aJ = 0
	goto c
ad:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aF = ch
	goto ae
af:
	cj = m.G0
	U = cj - 16
	m.G0 = U
	m.StepsLeft = b - 1
	aG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aG
	V = aG
	W = U
	goto ag
ah:
	m.StepsLeft = b - 1
	cl = Fn5253(m, V, R, S, T, z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ak
	}
	aI = cl
	goto ai
aj:
	m.G0 = W + 16
	aJ = aI
	goto c
s:
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = base.B2i32(A == 0)
	if A == 0 {
		G = A
		H = aL
		goto b
	}
	B = A
	X = aL
	goto t
u:
	Y = 0
	cA = m.G1
	if cA == 2 {
		goto al
	}
	p = B
	aN = Y
am:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	Z = Y
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	q = aN
	aP = Y
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
as:
	cR = m.G1
	aQ = 0
	if base.B2i32(cR == aQ)|base.B2i32(Z == aQ) != 0 {
		goto at
	}
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	aa = q
ay:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
aC:
	aV = 1
	c8 = m.G1
	if c8 == aV {
		g = B
		h = X
		i = aV
		goto a
	}
	goto v
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aM)))
	cG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = cF
	aN = cG
	goto am
d:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aT
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	goto aC
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Z = cN
	goto ao
ap:
	cP = m.G0
	aO = cP - 16
	m.G0 = aO
	q = aO
	aP = base.B2i32(4294967287 < uint32(p-9))
	goto aq
ar:
	if aP != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto as
at:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aS = q
		aT = 0
		goto d
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	cV = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	aa = cV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5245(m, aa, p)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cX = m.G1
	if cX == aR {
		aS = aa
		aT = aR
		goto d
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	C = aW
	goto z
A:
	ab = 0
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	D = C
	aY = ab
aE:
	dj = m.G1
	if dj == 2 {
		goto aF
	}
	aZ = ab
aG:
	dq = m.G1
	if dq == 0 {
		goto aH
	}
	f = aY
	a1 = ab
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
aK:
	dt = m.G1
	a2 = 0
	if base.B2i32(dt == a2)|base.B2i32(aZ == a2) != 0 {
		goto aL
	}
	ac = f
aM:
	dw = m.G1
	if dw == 0 {
		goto aN
	}
aO:
	a3 = ac
aP:
	dx = m.G1
	if dx == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dH = m.G1
	if dH == 1 {
		g = d
		h = C
		i = 2
		goto a
	}
	a6 = a5
	goto B
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aX)))
	di = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	D = dh
	aY = di
	goto aE
aR:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = f
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	a5 = 0
	goto e
aF:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aZ = dp
	goto aG
aH:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	f = a0
	a1 = base.B2i32(a0 == 0)
	goto aI
aJ:
	if a1 != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if ds&31 == 5 {
		a3 = f
		goto aP
	}
f:
	goto aK
aL:
	m.StepsLeft = b - 1
	du = Fn7622(m, f, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aR
	}
	ac = du
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	goto aO
aQ:
	a5 = a3
	goto e
C:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a7 <= 0 {
		goto aS
	}
aT:
	a9 = r + 16
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if dK&32 != 0 {
		goto aU
	}
	ba = a9
aV:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&16 == bb {
		goto aW
	}
	ae = bb
	bf = bc
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	bg = bf & 64
	if bg != 0 {
		bs = bg
		ao = ae
		goto P
	}
	bh = c + 16
	E = bh
	s = bh
	goto D
aS:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a8 == 2 {
		G = d
		H = r
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if dJ <= 0 {
		G = d
		H = r
		goto b
	}
	goto aT
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dL
	goto aV
aW:
	dM = m.G0
	bd = 16
	ad = dM - bd
	m.G0 = ad
	m.StepsLeft = b - 1
	be = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = be
	dN = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	dO = Fn10781(m, dN)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + bd
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = base.B2i32(base.B2i32(dO != 0) != 0)
	bf = dP
	goto aX
E:
	af = 0
	dR = m.G1
	if dR == 2 {
		goto aY
	}
	ag = 1188
	ah = E
	ai = 1189
	F = s
	bi = af
	bj = af
aZ:
	d2 = m.G1
	if d2 == 2 {
		goto a0
	}
	bk = af
a1:
	d9 = m.G1
	if d9 == 0 {
		goto a2
	}
	ak = bi
	al = bj
a3:
	eb = m.G1
	bm = 0
	if base.B2i32(eb == bm)|base.B2i32(bk == bm) != 0 {
		goto a4
	}
	bn = F
a5:
	ee = m.G1
	if ee == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eo = m.G1
	if eo == 1 {
		g = E
		h = s
		i = 3
		goto a
	}
	bp = bo
	goto F
aY:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 24
	dV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ag = dW
	ah = dX
	ai = dY
	F = dZ
	bi = d1
	bj = d0
	goto aZ
a7:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ak
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 24
	bo = 0
	goto g
a0:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bk = d8
	goto a1
a2:
	ea = m.G0
	aj = ea - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	bl = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bl
	ak = bl
	al = aj
	goto a3
a4:
	m.StepsLeft = b - 1
	ec = Fn5253(m, ak, ag, ah, ai, F)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto a7
	}
	bn = ec
	goto a5
a6:
	m.G0 = al + 16
	bo = bn
	goto g
G:
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if am != 0 {
		ap = am
		bt = s
		goto V
	}
	bq = am
	goto H
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return
K:
	es = *(*int32)(unsafe.Add(a, _consts[40]))
	I = es
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, I, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = I
		h = an
		i = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ex = *(*int32)(unsafe.Add(a, _consts[40]))
	J = ex
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = J
		h = ao
		i = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aq = 0
	eC = m.G1
	if eC == 2 {
		goto a8
	}
	t = ap
	bv = aq
a9:
	eJ = m.G1
	if eJ == 2 {
		goto ba
	}
	ar = aq
bb:
	eQ = m.G1
	if eQ == 0 {
		goto bc
	}
	u = bv
	bx = aq
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
bf:
	eT = m.G1
	by = 0
	if base.B2i32(eT == by)|base.B2i32(ar == by) != 0 {
		goto bg
	}
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
bj:
	eW = m.G1
	if eW == 0 {
		goto bk
	}
	as = u
bl:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
bn:
	e0 = m.G1
	if e0 == 0 {
		goto bo
	}
bp:
	fa = m.G1
	if fa == 1 {
		g = ap
		h = bt
		i = 6
		goto a
	}
	goto X
a8:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bu)))
	eI = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	t = eH
	bv = eI
	goto a9
h:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = bB
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = t
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	goto bp
ba:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	ar = eP
	goto bb
bc:
	eR = m.G0
	bw = eR - 16
	m.G0 = bw
	u = bw
	bx = base.B2i32(4294967287 < uint32(t-9))
	goto bd
be:
	if bx != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, u)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bA = u
		bB = 0
		goto h
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	eX = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	as = eX
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5245(m, as, t)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eZ = m.G1
	if eZ == bz {
		bA = as
		bB = bz
		goto h
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, dk, dl, dm, dn, do, L, dp, dq, dr, ds, dt, f, h, bB, aT int32
	var af, du, dv, dw, dx, dy, dz, dA, j, dB, dC, ag, bC, aU, dD, bD int32
	var dE, dF, bE, aV, ah, dG, bF, aW, aX, dH, bG, dI, dJ, ai, bH, bI int32
	var bJ, aj, bK, dK, bL, ak, al, dL, am, bM, bN, bO, bP, an, G, H int32
	var dM, bQ, dN, dO, dP, dQ, N, bR, dR, dS, dT, aY, dU, dV, ao, dW int32
	var dX, dY, dZ, d0, d1, bS, d2, d3, O, P, d4, d5, d6, d7, d8, d9 int32
	var ea, aZ, eb, bT, ec, bU, bV, ed, ee, a0, ef, ap, eg, eh, a1, ei int32
	var ej, bW, ek, bX, el, bY, bZ, b0, em, en, eo, ep, eq, er, b1, es int32
	var et, eu, a2, ev, b2, ew, a3, a4, ex, ey, aq, ez, ar, eA, eB, eC int32
	var eD, eE, as, eF, eG, eH, eI, at, a5, a6, b3, eJ, eK, eL, eM, eN int32
	var eO, eP, b4, eQ, eR, eS, a7, a8, eT, b5, eU, eV, b6, eW, eX, eY int32
	var eZ, e0, e1, e2, au, e3, e4, e5, b7, e6, a9, e7, k, b8, ba, bb int32
	var e8, av, e9, fa, fb, w, fc, bc, fd, aw, ax, b9, fe, ff, fg, ca int32
	var i, B, o, ay, fh, fi, bd, cb, cc, cd, fj, be, fk, bf, ce, cf int32
	var fl, fm, bg, cg, ch, ci, fn, fo, cj, I, C, J, bh, ck, cl, D int32
	var cm, cn, co, cp, cq, fp, az, Q, g, fq, R, fr, S, fs, T, U int32
	var ft, cr, fu, aA, fv, fw, fx, fy, cs, fz, aB, fA, fB, fC, fD, ct int32
	var fE, aC, fF, fG, fH, fI, cu, fJ, aD, fK, fL, fM, fN, cv, cw, cx int32
	var cy, E, cz, cA, cB, cC, fO, fP, fQ, fR, fS, cD, c, d, e, fT int32
	var cE, fU, cF, fV, cG, fW, cH, fX, cI, fY, cJ, fZ, cK, f0, cL, f1 int32
	var cM, f2, cN, f3, cO, f4, cP, f5, cQ, f6, cR, f7, cS, f8, cT, f9 int32
	var cU, ga, cV, gb, cW, gc, bi, bj, aE, bk, l, cX, gd, x, p, ge int32
	var n, cY, gf, gg, cZ, gh, gi, c0, gj, gk, c1, gl, gm, c2, gn, gp int32
	var c3, gq, gr, c4, c5, gs, gt, c6, c7, bl, aF, y, z, gu, gv, bm int32
	var gw, c8, gx, bn, gy, gz, bo, gA, gB, bp, gC, gD, bq, gE, gF, br int32
	var gG, gH, A, c9, bs, bt, bu, gI, aG, gJ, gK, gL, gM, gN, V, gO int32
	var gP, gQ, gR, gS, W, q, bv, da, bw, gT, gU, gV, gW, gX, gY, gZ int32
	var X, g0, g1, Y, g2, g3, aH, g4, db, g5, g6, dc, g7, F, g8, dd int32
	var aI, Z, g9, de, df, aJ, ha, hb, dg, hc, aa, hd, he, aK, hf, hg int32
	var hh, dh, hi, K, aL, bx, hj, hk, hl, hm, aM, by, bz, hn, ho, hp int32
	var di, hq, aN, aO, aP, aQ, aR, hr, hs, ht, hu, hv, hw, ab, hx, hy int32
	var hz, aS, hA, ac, hB, hC, hD, hE, dj, bA, hF, r, s, t, u, v int32
	var hG, hH, hI, hJ, hK, hL, ad, hM, hN, hO int32
	ae = 0
	dk = m.G1
	if dk == 2 {
		goto n
	}
	f = l0
	h = l1
	bB = ae
	aT = ae
	af = ae
o:
	du = m.G1
	if du == 2 {
		goto p
	}
	j = ae
q:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto r
	}
	ag = base.B2i32(h == 2)
s:
	if ag != 0 {
		goto t
	}
	bC = 1
u:
	aU = 0
	dD = m.G1
	if base.B2i32(dD == aU)|base.B2i32(j == aU) != 0 {
		goto v
	}
	bD = aU
w:
	if bD != 0 {
		goto x
	}
y:
	dF = m.G1
	if dF == 0 {
		goto z
	}
	aV = ag
	ah = aT
A:
	dG = m.G1
	if ah != 0 {
		goto B
	}
	bF = 1
C:
	if bF != 0 {
		goto D
	}
	aj = aV
	bK = ah
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	ak = bK
	al = af
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	an = aj
	G = ak
	H = al
I:
	dM = m.G1
	if an != 0 {
		goto J
	}
	bQ = 1
K:
	if bQ != 0 {
		goto L
	}
M:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto N
	}
	N = base.B2i32(h == 2)
O:
	if N != 0 {
		goto P
	}
	bR = 1
Q:
	if bR != 0 {
		goto R
	}
	a3 = f
	a4 = N
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	aq = a3
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
	a9 = aq
W:
	e7 = m.G1
	if e7 == 0 {
		goto X
	}
	k = a9
	b8 = a4
	ba = G
	bb = H
Y:
	e8 = m.G1
	if e8 != 0 {
		goto Z
	}
	av = 2
aa:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
	w = ba
ac:
	fc = m.G1
	if fc != 0 {
		goto ad
	}
	bc = base.B2i32(w == 2)
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	bt = av
	bu = bc
ag:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 7) != 0 {
		goto ah
	}
	ac = bt
ai:
	hB = m.G1
	if base.B2i32(hB == 0)&base.B2i32(h == 2) != 0 {
		bA = ac
		goto g
	}
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 8) != 0 {
		goto aj
	}
	dj = ac
ak:
	bA = dj
g:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = dp
	h = dt
	bB = dq
	aT = dr
	af = ds
	goto o
a:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = v
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = u
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	m.StepsLeft = b
	return 0
p:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	j = dA
	goto q
r:
	ag = bB
	goto s
t:
	bC = dB
	goto u
v:
	bD = bC
	goto w
x:
	m.StepsLeft = b - 1
	Fn9517(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		r = f
		s = ag
		t = aT
		u = af
		v = 0
		goto a
	}
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bE
	ah = bE & 4
	goto A
B:
	bF = dG
	goto C
D:
	aW = aV
	aX = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 1) != 0 {
		goto an
	}
ao:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
	bI = aW
	bJ = aX
aq:
	aj = bI
	bK = bJ
	goto E
an:
	m.StepsLeft = b - 1
	Fn1901(m, f, h)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dI = m.G1
	if dI == bG {
		r = f
		s = aW
		t = aX
		u = af
		v = bG
		goto a
	}
	goto ao
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = base.B2i32(ai&4 == 0)
	if ai&4 == 0 {
		aW = ai
		aX = bH
		goto am
	}
	bI = ai
	bJ = bH
	goto aq
F:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = bL
	al = base.B2i32(bL == 2)
	goto G
H:
	if al == 0 {
		goto ar
	}
	bO = ak
	bP = al
as:
	an = aj & 512
	G = bO
	H = bP
	goto I
ar:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bN = base.B2i32(am != bM)
	if am != bM {
		k = f
		b8 = aj
		ba = bN
		bb = am
		goto Y
	}
	bO = bN
	bP = am
	goto as
J:
	bQ = dM
	goto K
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 2) != 0 {
		goto at
	}
au:
	goto M
at:
	m.StepsLeft = b - 1
	Fn1911(m, f, h)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		r = f
		s = an
		t = G
		u = H
		v = 2
		goto a
	}
	goto au
N:
	N = an
	goto O
P:
	bR = dP
	goto Q
R:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 3) != 0 {
		goto av
	}
	aY = N
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	ao = f
ay:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 4) != 0 {
		goto az
	}
	b2 = ao
aA:
	ew = m.G1
	if ew == 0 {
		goto aB
	}
	a3 = b2
	a4 = aY
	goto S
av:
	m.StepsLeft = b - 1
	dS = Fn9476(m, h, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		r = f
		s = N
		t = G
		u = H
		v = 3
		goto a
	}
	aY = dS
	goto aw
ax:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+132))
	ao = dV
	goto ay
az:
	dX = m.G1
	if dX == 2 {
		goto aC
	}
	O = h
	P = ao
aD:
	d4 = m.G1
	if d4 == 2 {
		goto aE
	}
	aZ = 0
aF:
	eb = m.G1
	if P != 0 {
		goto aG
	}
	bT = 1
aH:
	if bT != 0 {
		goto aI
	}
	ap = O
aJ:
	eg = m.G1
	if eg == 0 {
		goto aK
	}
	a1 = P
aL:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aZ == 1) != 0 {
		goto aM
	}
	bX = ap
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ev = m.G1
	if ev == 1 {
		r = ao
		s = aY
		t = G
		u = H
		v = 4
		goto a
	}
	b2 = a2
	goto aA
aC:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	O = d2
	P = d3
	goto aD
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = bY
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	a2 = 0
	goto f
aE:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aZ = ea
	goto aF
aG:
	bT = eb
	goto aH
aI:
	ec = m.G1
	bU = 0
	if base.B2i32(ec == bU)|base.B2i32(aZ == bU) != 0 {
		goto aP
	}
	a0 = O
aQ:
	ef = m.G1
	if ef == 0 {
		goto aR
	}
	ap = a0
	goto aJ
aP:
	bV = 0
	m.StepsLeft = b - 1
	ed = Fn4593(m, O, bV)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bY = O
		bZ = P
		b0 = bV
		goto h
	}
	a0 = ed
	goto aQ
aR:
	a2 = a0
	goto f
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(P+68)))
	a1 = eh & 16777215
	goto aL
aM:
	m.StepsLeft = b - 1
	ej = Fn4593(m, ap, a1)
	a = m.M
	b = m.StepsLeft
	bW = 1
	ek = m.G1
	if ek == bW {
		bY = ap
		bZ = a1
		b0 = bW
		goto h
	}
	bX = ej
	goto aN
aO:
	a2 = bX
	goto f
aB:
	m.StepsLeft = b
	return h
T:
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+132))
	aq = ey
	goto U
V:
	ar = 0
	eA = m.G1
	if eA == 2 {
		goto aS
	}
	at = ar
	a5 = ar
	a6 = aq
	b3 = ar
aT:
	eJ = m.G1
	if eJ == 2 {
		goto aU
	}
	b4 = ar
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	a7 = a6
	a8 = b3
aX:
	eT = m.G1
	b5 = 0
	if base.B2i32(eT == b5)|base.B2i32(b4 == b5) != 0 {
		goto aY
	}
	b6 = at
aZ:
	eW = m.G1
	if eW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e6 = m.G1
	if e6 == 1 {
		r = aq
		s = a4
		t = G
		u = H
		v = 5
		goto a
	}
	a9 = b7
	goto W
aS:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	eG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eF
	a5 = eG
	a6 = eH
	b3 = eI
	goto aT
a1:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a8
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	b7 = 0
	goto i
aU:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b4 = eP
	goto aV
aW:
	eR = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	eS = Fn4557(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = eS
	a8 = eR
	goto aX
aY:
	m.StepsLeft = b - 1
	eU = Fn9504(m, a8, at, a5, a7)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a1
	}
	b6 = eU
	goto aZ
a0:
	b7 = b6
	goto i
X:
	m.StepsLeft = b
	return a9
Z:
	av = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	fa = Fn1886(m, k)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		r = k
		s = av
		t = ba
		u = bb
		v = 6
		goto a
	}
	w = fa
	goto ac
ad:
	bc = bb
	goto ae
af:
	if bc != 0 {
		bA = av
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax <= aw {
		goto a2
	}
	b9 = w + 16
	fe = *(*int32)(unsafe.Add(a, uint32(k)+112))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ff&32 != 0 {
		goto a3
	}
	ca = b9
a4:
	i = ca + aw
	B = ax - aw
	o = 0
	if i == o {
		goto a5
	}
	ay = fe ^ -1
	if 23 <= uint32(B) {
		goto a6
	}
	bi = ay
	bj = i
	aE = B
a7:
	if 8 <= uint32(aE) {
		goto a8
	}
	aF = bi
	y = bj
	z = aE
a9:
	if z == 0 {
		A = aF
		goto b
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gv = *(*int32)(unsafe.Add(a, uint32((gu^aF)&255<<2)+uint32(_consts[44])))
	bm = gv ^ int32(uint32(aF)>>8)
	if z == 1 {
		A = bm
		goto b
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	c8 = 2
	gx = *(*int32)(unsafe.Add(a, uint32((gw^bm)&255<<(uint(c8)%32))+uint32(_consts[44])))
	bn = gx ^ int32(uint32(bm)>>8)
	if z == c8 {
		A = bn
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gz = *(*int32)(unsafe.Add(a, uint32((gy^bn)&255<<2)+uint32(_consts[44])))
	bo = gz ^ int32(uint32(bn)>>8)
	if z == 3 {
		A = bo
		goto b
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	gB = *(*int32)(unsafe.Add(a, uint32((gA^bo)&255<<2)+uint32(_consts[44])))
	bp = gB ^ int32(uint32(bo)>>8)
	if z == 4 {
		A = bp
		goto b
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32((gC^bp)&255<<2)+uint32(_consts[44])))
	bq = gD ^ int32(uint32(bp)>>8)
	if z == 5 {
		A = bq
		goto b
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32((gE^bq)&255<<2)+uint32(_consts[44])))
	br = gF ^ int32(uint32(bq)>>8)
	if z == 6 {
		A = br
		goto b
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	gH = *(*int32)(unsafe.Add(a, uint32((gG^br)&255<<2)+uint32(_consts[44])))
	A = gH ^ int32(uint32(br)>>8)
b:
	c9 = A ^ -1
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = c9
	bs = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(k)+124)) = bs
	bt = bs
	bu = ax
	goto ag
a2:
	bs = aw - ax
	goto bb
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = fg
	goto a4
a5:
	c9 = 0
	goto ba
a6:
	if i&3 == 0 {
		I = ay
		C = i
		J = B
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fi = *(*int32)(unsafe.Add(a, uint32((fh^ay)&255<<2)+uint32(_consts[44])))
	bd = fi ^ int32(uint32(ay)>>8)
	cb = 1
	cc = i + cb
	cd = B - cb
	if cd == 0 {
		goto j
	}
	if cc&3 == 0 {
		goto j
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	be = 2
	fk = *(*int32)(unsafe.Add(a, uint32((fj^bd)&255<<(uint(be)%32))+uint32(_consts[44])))
	bf = fk ^ int32(uint32(bd)>>8)
	ce = i + be
	cf = B - be
	if cf == 0 {
		goto k
	}
	if ce&3 == 0 {
		goto k
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	fm = *(*int32)(unsafe.Add(a, uint32((fl^bf)&255<<2)+uint32(_consts[44])))
	bg = fm ^ int32(uint32(bf)>>8)
	cg = 3
	ch = i + cg
	ci = B - cg
	if ci == 0 {
		goto l
	}
	if ch&3 == 0 {
		goto l
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	fo = *(*int32)(unsafe.Add(a, uint32((fn^bg)&255<<2)+uint32(_consts[44])))
	cj = 4
	I = fo ^ int32(uint32(bg)>>8)
	C = i + cj
	J = B - cj
c:
	bh = base.I32_div_u_s(J, int32(20))
	ck = bh - 1
	if ck == 0 {
		goto bc
	}
	cl = I
	D = C
	cm = o
	cn = o
	co = o
	cp = o
	cq = ck
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	az = fp ^ cl
	Q = 22
	g = 1020
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(Q)%32))&g)+uint32(_consts[45])))
	R = 14
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(R)%32))&g)+uint32(_consts[46])))
	S = 6
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(S)%32))&g)+uint32(_consts[47])))
	T = 255
	U = 2
	ft = *(*int32)(unsafe.Add(a, uint32(az&T<<(uint(U)%32))+uint32(_consts[48])))
	cr = fq ^ (fr ^ (fs ^ ft))
	fu = *(*int32)(unsafe.Add(a, uint32(D+16)))
	aA = fu ^ cp
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(Q)%32))&g)+uint32(_consts[45])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(R)%32))&g)+uint32(_consts[46])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(S)%32))&g)+uint32(_consts[47])))
	fy = *(*int32)(unsafe.Add(a, uint32(aA&T<<(uint(U)%32))+uint32(_consts[48])))
	cs = fv ^ (fw ^ (fx ^ fy))
	fz = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aB = fz ^ co
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(Q)%32))&g)+uint32(_consts[45])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(R)%32))&g)+uint32(_consts[46])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(S)%32))&g)+uint32(_consts[47])))
	fD = *(*int32)(unsafe.Add(a, uint32(aB&T<<(uint(U)%32))+uint32(_consts[48])))
	ct = fA ^ (fB ^ (fC ^ fD))
	fE = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aC = fE ^ cm
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(Q)%32))&g)+uint32(_consts[45])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(R)%32))&g)+uint32(_consts[46])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(S)%32))&g)+uint32(_consts[47])))
	fI = *(*int32)(unsafe.Add(a, uint32(aC&T<<(uint(U)%32))+uint32(_consts[48])))
	cu = fF ^ (fG ^ (fH ^ fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aD = fJ ^ cn
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(Q)%32))&g)+uint32(_consts[45])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(R)%32))&g)+uint32(_consts[46])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(S)%32))&g)+uint32(_consts[47])))
	fN = *(*int32)(unsafe.Add(a, uint32(aD&T<<(uint(U)%32))+uint32(_consts[48])))
	cv = fK ^ (fL ^ (fM ^ fN))
	cw = cq - 1
	if cw != 0 {
		cl = cr
		D = D + 20
		cm = cu
		cn = cv
		co = ct
		cp = cs
		cq = cw
		goto bd
	}
	cx = 20
	cy = cr
	E = C + bh*cx - cx
	cz = cu
	cA = cv
	cB = ct
	cC = cs
be:
	fO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(E)))
	cD = fS ^ cy
	c = 8
	d = 255
	e = 2
	fT = *(*int32)(unsafe.Add(a, uint32(cD&d<<(uint(e)%32))+uint32(_consts[44])))
	cE = int32(uint32(cD)>>(uint(c)%32)) ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(cE&d<<(uint(e)%32))+uint32(_consts[44])))
	cF = int32(uint32(cE)>>(uint(c)%32)) ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(cF&d<<(uint(e)%32))+uint32(_consts[44])))
	cG = int32(uint32(cF)>>(uint(c)%32)) ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(cG&d<<(uint(e)%32))+uint32(_consts[44])))
	cH = fR ^ (fW ^ cA) ^ int32(uint32(cG)>>(uint(c)%32))
	fX = *(*int32)(unsafe.Add(a, uint32(cH&d<<(uint(e)%32))+uint32(_consts[44])))
	cI = int32(uint32(cH)>>(uint(c)%32)) ^ fX
	fY = *(*int32)(unsafe.Add(a, uint32(cI&d<<(uint(e)%32))+uint32(_consts[44])))
	cJ = int32(uint32(cI)>>(uint(c)%32)) ^ fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ&d<<(uint(e)%32))+uint32(_consts[44])))
	cK = int32(uint32(cJ)>>(uint(c)%32)) ^ fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cK&d<<(uint(e)%32))+uint32(_consts[44])))
	cL = fQ ^ (f0 ^ cz) ^ int32(uint32(cK)>>(uint(c)%32))
	f1 = *(*int32)(unsafe.Add(a, uint32(cL&d<<(uint(e)%32))+uint32(_consts[44])))
	cM = int32(uint32(cL)>>(uint(c)%32)) ^ f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cM&d<<(uint(e)%32))+uint32(_consts[44])))
	cN = int32(uint32(cM)>>(uint(c)%32)) ^ f2
	f3 = *(*int32)(unsafe.Add(a, uint32(cN&d<<(uint(e)%32))+uint32(_consts[44])))
	cO = int32(uint32(cN)>>(uint(c)%32)) ^ f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cO&d<<(uint(e)%32))+uint32(_consts[44])))
	cP = fP ^ (f4 ^ cB) ^ int32(uint32(cO)>>(uint(c)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP&d<<(uint(e)%32))+uint32(_consts[44])))
	cQ = int32(uint32(cP)>>(uint(c)%32)) ^ f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cQ&d<<(uint(e)%32))+uint32(_consts[44])))
	cR = int32(uint32(cQ)>>(uint(c)%32)) ^ f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cR&d<<(uint(e)%32))+uint32(_consts[44])))
	cS = int32(uint32(cR)>>(uint(c)%32)) ^ f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cS&d<<(uint(e)%32))+uint32(_consts[44])))
	cT = fO ^ (f8 ^ cC) ^ int32(uint32(cS)>>(uint(c)%32))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT&d<<(uint(e)%32))+uint32(_consts[44])))
	cU = int32(uint32(cT)>>(uint(c)%32)) ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(cU&d<<(uint(e)%32))+uint32(_consts[44])))
	cV = int32(uint32(cU)>>(uint(c)%32)) ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(cV&d<<(uint(e)%32))+uint32(_consts[44])))
	cW = int32(uint32(cV)>>(uint(c)%32)) ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(cW&d<<(uint(e)%32))+uint32(_consts[44])))
	bi = int32(uint32(cW)>>(uint(c)%32)) ^ gc
	bj = E + 20
	aE = J + bh*-20
	goto a7
j:
	I = bd
	C = cc
	J = cd
	goto c
k:
	I = bf
	C = ce
	J = cf
	goto c
l:
	I = bg
	C = ch
	J = ci
	goto c
bc:
	cy = I
	E = C
	cz = o
	cA = o
	cB = o
	cC = o
	goto be
a8:
	bk = bi
	l = bj
	cX = aE
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = 255
	p = 2
	ge = *(*int32)(unsafe.Add(a, uint32((gd^bk)&x<<(uint(p)%32))+uint32(_consts[44])))
	n = 8
	cY = ge ^ int32(uint32(bk)>>(uint(n)%32))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	gg = *(*int32)(unsafe.Add(a, uint32((gf^cY)&x<<(uint(p)%32))+uint32(_consts[44])))
	cZ = int32(uint32(cY)>>(uint(n)%32)) ^ gg
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	gi = *(*int32)(unsafe.Add(a, uint32((gh^cZ)&x<<(uint(p)%32))+uint32(_consts[44])))
	c0 = int32(uint32(cZ)>>(uint(n)%32)) ^ gi
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	gk = *(*int32)(unsafe.Add(a, uint32((gj^c0)&x<<(uint(p)%32))+uint32(_consts[44])))
	c1 = int32(uint32(c0)>>(uint(n)%32)) ^ gk
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	gm = *(*int32)(unsafe.Add(a, uint32((gl^c1)&x<<(uint(p)%32))+uint32(_consts[44])))
	c2 = int32(uint32(c1)>>(uint(n)%32)) ^ gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	gp = *(*int32)(unsafe.Add(a, uint32((gn^c2)&x<<(uint(p)%32))+uint32(_consts[44])))
	c3 = int32(uint32(c2)>>(uint(n)%32)) ^ gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	gr = *(*int32)(unsafe.Add(a, uint32((gq^c3)&x<<(uint(p)%32))+uint32(_consts[44])))
	c4 = int32(uint32(c3)>>(uint(n)%32)) ^ gr
	c5 = 7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l+c5))))
	gt = *(*int32)(unsafe.Add(a, uint32((gs^c4)&x<<(uint(p)%32))+uint32(_consts[44])))
	c6 = int32(uint32(c4)>>(uint(n)%32)) ^ gt
	c7 = l + n
	bl = cX - n
	if uint32(c5) < uint32(bl) {
		bk = c6
		l = c7
		cX = bl
		goto bf
	}
	aF = c6
	y = c7
	z = bl
	goto a9
ah:
	aG = 0
	gJ = m.G1
	if gJ == 2 {
		goto bg
	}
	W = k
	q = w
	bv = aG
	da = aG
	bw = aG
bh:
	gT = m.G1
	if gT == 2 {
		goto bi
	}
	X = aG
bj:
	g0 = m.G1
	if g0 == 0 {
		goto bk
	}
	Y = da
bl:
	g2 = m.G1
	if g2 == 0 {
		goto bm
	}
	aH = W
bn:
	g4 = m.G1
	db = 0
	if base.B2i32(g4 == db)|base.B2i32(X == db) != 0 {
		goto bo
	}
	dc = aH
bp:
	g7 = m.G1
	if g7 == 0 {
		goto bq
	}
	F = dc
br:
	g8 = m.G1
	if g8 == 0 {
		goto bs
	}
	aI = bv
	Z = bw
bt:
	g9 = m.G1
	if g9 == 0 {
		goto bu
	}
	aJ = aI
bv:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(X == 1) != 0 {
		goto bw
	}
	aa = q
bx:
	hd = m.G1
	if hd == 0 {
		goto by
	}
	aK = F
bz:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(X == 2) != 0 {
		goto bA
	}
	dh = aK
bB:
	hi = m.G1
	if hi == 0 {
		goto bC
	}
	K = dh
	aL = aa
	bx = aJ
m:
	hj = m.G1
	if hj == 0 {
		goto bD
	}
	aM = K
	by = bx
	bz = Z
bE:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(X == 3) != 0 {
		goto bF
	}
	di = aM
bG:
	hq = m.G1
	if hq == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hA = m.G1
	if hA == 1 {
		r = k
		s = bt
		t = w
		u = bu
		v = 7
		goto a
	}
	ac = aS
	goto ai
bg:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(V)))
	gP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = gO
	q = gS
	bv = gP
	da = gQ
	bw = gR
	goto bh
e:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = aR
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aQ
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 20
	aS = 0
	goto d
bi:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	X = gZ
	goto bj
bk:
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+136))
	Y = g1
	goto bl
bm:
	if Y != 0 {
		F = W
		goto br
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+132))
	aH = g3
	goto bn
bo:
	m.StepsLeft = b - 1
	g5 = Fn4594(m, q, aH)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		aN = aH
		aO = q
		aP = bv
		aQ = bw
		aR = 0
		goto e
	}
	dc = g5
	goto bp
bq:
	aS = q
	goto d
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+140))
	aI = base.B2i32(dd == 0)
	Z = dd
	goto bt
bu:
	if aI != 0 {
		K = F
		aL = q
		bx = aI
		goto m
	}
	m.StepsLeft = b - 1
	de = Fn4558(m, Y)
	a = m.M
	b = m.StepsLeft
	df = base.B2i32(de == 0)
	if de == 0 {
		K = F
		aL = q
		bx = df
		goto m
	}
	aJ = df
	goto bv
bw:
	m.StepsLeft = b - 1
	hb = Fn10473(m, Z, q, 131072)
	a = m.M
	b = m.StepsLeft
	dg = 1
	hc = m.G1
	if hc == dg {
		aN = F
		aO = q
		aP = aJ
		aQ = Z
		aR = dg
		goto e
	}
	aa = hb
	goto bx
by:
	he = *(*int32)(unsafe.Add(a, uint32(F)+132))
	aK = he
	goto bz
bA:
	m.StepsLeft = b - 1
	hg = Fn4594(m, aa, aK)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aN = aK
		aO = aa
		aP = aJ
		aQ = Z
		aR = 2
		goto e
	}
	dh = hg
	goto bB
bC:
	aS = aa
	goto d
bD:
	hk = *(*int32)(unsafe.Add(a, uint32(K)+132))
	hl = *(*int32)(unsafe.Add(a, uint32(K)+116))
	hm = *(*int32)(unsafe.Add(a, uint32(K)+144))
	aM = hm
	by = hl
	bz = hk
	goto bE
bF:
	m.StepsLeft = b - 1
	ho = Fn9509(m, aL, Y, bz, by, aM)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		aN = aM
		aO = aL
		aP = by
		aQ = bz
		aR = 3
		goto e
	}
	di = ho
	goto bG
bH:
	aS = di
	goto d
aj:
	m.StepsLeft = b - 1
	hD = Fn9559(m, h, ac)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		r = k
		s = ac
		t = w
		u = bu
		v = 8
		goto a
	}
	dj = hD
	goto ak
al:
	m.StepsLeft = b
	return bA
}
func Fn1942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, b7, b8, b9, ca, cb, n, cc, cd, ce, cf, cg, ch, ci, d, aZ int32
	var a0, a1, a2, a3, a4, cj, ck, cl, cm, cn, co, cp, o, cq, cr, a5 int32
	var a6, c, ac, t, ad, ae, p, cs, aw, a7, a8, ct, cu, a9, g, ba int32
	var cv, h, cw, bb, K, bc, bd, L, cx, be, N, bf, bg, O, cy, ax int32
	var P, bh, bi, Q, cz, bj, bk, e, f, j, cA, af, ay, cB, bl, bm int32
	var bn, bo, az, aA, ag, u, v, ah, bp, cC, bq, br, bs, ai, aj, w int32
	var x, cD, aB, cE, cF, bt, R, ak, cG, bu, bv, cH, cI, cJ, cK, cL int32
	var y, cM, cN, cO, cP, cQ, cR, aC, aD, aE, aF, S, bw, cS, cT, cU int32
	var cV, cW, cX, cY, bx, cZ, c0, aG, aH, c1, by, c2, c3, bz, c4, c5 int32
	var c6, c7, c8, c9, da, z, db, dc, dd, bA, de, T, df, dg, bB, bC int32
	var aI, bD, dh, di, aJ, al, dj, bE, q, r, i, am, k, dk, bF, dl int32
	var U, dm, dn, do, dp, dq, V, dr, ds, dt, du, dv, an, bG, bH, bI int32
	var bJ, dw, dx, dy, dz, dA, dB, dC, ao, dD, dE, bK, bL, bM, aK, dF int32
	var dG, W, X, Y, ap, dH, bN, aq, dI, bO, dJ, dK, Z, dL, bP, A int32
	var bQ, dM, bR, ar, dN, dO, bS, dP, B, dQ, aL, dR, as, dS, dT, aM int32
	var dU, dV, bT, dW, aN, aO, aP, aQ, dX, dY, dZ, d0, d1, d2, aa, d3 int32
	var d4, d5, bU, bV, d6, C, d7, d8, d9, ea, bW, eb, at, au, ab, ec int32
	var ed, ee, aR, ef, bX, aS, bY, bZ, b0, eg, aT, aU, aV, aW, aX, eh int32
	var ei, av, ej, ek, el, b1, b2, b3, b4, b5, b6, em, en, aY, eo, ep int32
	var eq, D, E, F, G, H, I, J, er, es, et, eu, ev, ew, s, ex int32
	var ey, ez int32
	l = 0
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	d = l0
	aZ = l
	a0 = l
	a1 = l
	a2 = l
	a3 = l
	a4 = l
m:
	cj = m.G1
	if cj == 2 {
		goto n
	}
	o = l
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	a6 = a0
	c = a1
q:
	ac = aZ
	t = a6
	ad = a2
	ae = a3
	p = a4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if cs == 0 {
		goto r
	}
	ai = ac
	aj = t
	w = ad
	x = ae
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	R = ai
	ak = aj
u:
	cG = m.G1
	bu = 0
	if base.B2i32(cG == bu)|base.B2i32(o == bu) != 0 {
		goto v
	}
	T = ak
w:
	df = m.G1
	if df == 0 {
		goto x
	}
	q = R
	r = T
	i = w
	am = x
	k = p
y:
	dk = m.G1
	bF = 0
	if k&base.B2i32(dk == bF) == bF {
		goto z
	}
	au = q
	ab = am
A:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
	aR = au
C:
	ef = m.G1
	if ef == 0 {
		ac = aR
		t = r
		ad = i
		ae = ab
		p = k
		goto d
	}
	bX = aR
	aS = r
	bY = i
	bZ = ab
	b0 = k
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	aT = bX
	aU = aS
	aV = bY
	aW = bZ
	aX = b0
F:
	eh = m.G1
	if eh == 0 {
		goto G
	}
	av = d
H:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(o == 4) != 0 {
		goto I
	}
J:
	el = m.G1
	if el == 0 {
		goto K
	}
	b1 = av
	b2 = aT
	b3 = aU
	b4 = aV
	b5 = aW
	b6 = aX
L:
	em = m.G1
	if em == 0 {
		goto M
	}
	aY = b1
N:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 5) != 0 {
		goto O
	}
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = cc
	aZ = ci
	a0 = cd
	a1 = ce
	a2 = cf
	a3 = cg
	a4 = ch
	goto m
b:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = J
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = I
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 28
	m.StepsLeft = b
	return 0
n:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	o = cp
	goto o
p:
	cr = m.G0
	a5 = cr - 32
	m.G0 = a5
	a6 = 0
	c = a5
	goto q
r:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = aw + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	ct = base.B2i32(a8&32 == 0)
	if a8&32 == 0 {
		goto R
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = cu
S:
	g = a9 + t
	ba = 0
	cv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	h = cv - t
	if g&3 == ba {
		goto f
	}
	if h == 0 {
		goto f
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cw == 0 {
		goto T
	}
	bb = 1
	K = h - bb
	bc = 0
	bd = base.B2i32(K != bc)
	L = g + bb
	if L&3 == bc {
		e = L
		f = K
		j = bd
		goto a
	}
	if K == 0 {
		e = L
		f = K
		j = bd
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cx == 0 {
		u = L
		v = K
		goto c
	}
	be = 2
	N = h - be
	bf = 0
	bg = base.B2i32(N != bf)
	O = g + be
	if O&3 == bf {
		e = O
		f = N
		j = bg
		goto a
	}
	if N == 0 {
		e = O
		f = N
		j = bg
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cy == 0 {
		u = O
		v = N
		goto c
	}
	ax = 3
	P = h - ax
	bh = 0
	bi = base.B2i32(P != bh)
	Q = g + ax
	if Q&ax == bh {
		e = Q
		f = P
		j = bi
		goto a
	}
	if P == 0 {
		e = Q
		f = P
		j = bi
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cz == 0 {
		u = Q
		v = P
		goto c
	}
	bj = 4
	bk = h - bj
	e = g + bj
	f = bk
	j = base.B2i32(bk != 0)
a:
	if j == 0 {
		goto g
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cA == 0 {
		aA = e
		ag = f
		goto h
	}
	if uint32(f) < 4 {
		aA = e
		ag = f
		goto h
	}
	af = e
	ay = f
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	bl = cB ^ 0
	bm = -2139062144
	if (16843008-bl|bl)&bm != bm {
		u = af
		v = ay
		goto c
	}
	bn = 4
	bo = af + bn
	az = ay - bn
	if 3 < uint32(az) {
		af = bo
		ay = az
		goto U
	}
	aA = bo
	ag = az
h:
	if ag == 0 {
		goto g
	}
	u = aA
	v = ag
c:
	ah = u
	bp = v
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 0 == cC {
		goto W
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		ah = ah + bq
		bp = br
		goto V
	}
g:
	bs = 0
X:
	ai = h
	aj = bs
	w = g
	x = ct
	goto s
R:
	a9 = a7
	goto S
f:
	e = g
	f = h
	j = base.B2i32(h != ba)
	goto a
T:
	u = g
	v = h
	goto c
W:
	bs = ah
	goto X
t:
	if aj != 0 {
		bX = ai
		aS = aj
		bY = w
		bZ = x
		b0 = p
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if aB == 10 {
		aT = ai
		aU = aB
		aV = w
		aW = x
		aX = p
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8589938689
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cE = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	cF = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cF
	bt = c + 20
	R = bt
	ak = bt
	goto u
v:
	bv = 0
	cH = m.G1
	if cH == 2 {
		goto Y
	}
	aC = 1210
	aD = R
	aE = 1211
	aF = ak
	S = c
	bw = bv
Z:
	cS = m.G1
	if cS == 2 {
		goto aa
	}
	bx = bv
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	aH = bw
ad:
	c1 = m.G1
	by = 0
	if base.B2i32(c1 == by)|base.B2i32(bx == by) != 0 {
		goto ae
	}
	bz = S
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		D = d
		E = R
		F = ak
		G = w
		H = x
		I = p
		J = 0
		goto b
	}
	T = bA
	goto w
Y:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aC = cM
	aD = cN
	aE = cO
	aF = cP
	S = cQ
	bw = cR
	goto Z
ah:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aH
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	bA = 0
	goto i
aa:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bx = cY
	goto ab
ac:
	c0 = m.G0
	aG = c0 - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = S
	aH = aG
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn5250(m, aC, aD, aE, aF, S)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto ah
	}
	bz = c2
	goto af
ag:
	m.G0 = aH + 16
	bA = bz
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if T == 2 {
		b1 = d
		b2 = R
		b3 = T
		b4 = w
		b5 = x
		b6 = p
		goto L
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + bC
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bD = aI + bC
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if dh&32 != 0 {
		goto ai
	}
	aJ = bD
aj:
	al = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	dj = base.B2i32(al <= 0)
	if al <= 0 {
		ac = al
		t = bB
		ad = aJ
		ae = dj
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = al
	r = bB
	i = aJ
	am = bE
	k = base.B2i32(bE != 2)
	goto y
ai:
	di = *(*int32)(unsafe.Add(a, uint32(bD)))
	aJ = di
	goto aj
z:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(o == 1) != 0 {
		goto ak
	}
	C = am
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
an:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(o == 2) != 0 {
		goto ao
	}
	bW = q
ap:
	eb = m.G1
	if eb == 0 {
		goto aq
	}
	au = bW
	ab = C
	goto A
ak:
	U = 0
	dm = m.G1
	if dm == 2 {
		goto ar
	}
	an = q
	bG = U
	bH = U
	bI = U
	bJ = U
as:
	dw = m.G1
	if dw == 2 {
		goto at
	}
	ao = U
au:
	dD = m.G1
	if dD == 0 {
		goto av
	}
	W = bG
	X = bH
	Y = bI
	ap = bJ
aw:
	dH = m.G1
	if dH == 0 {
		goto ax
	}
	aq = an
ay:
	dI = m.G1
	bO = 0
	if base.B2i32(dI == bO)|base.B2i32(ao == bO) != 0 {
		goto az
	}
	Z = W
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	A = aq
	bQ = Z
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
	ar = bQ
aE:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ao == 1) != 0 {
		goto aF
	}
	B = ar
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	aL = X
aI:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ao == 2) != 0 {
		goto aJ
	}
	aM = A
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
aM:
	bT = B
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bV = 1
	d6 = m.G1
	if d6 == bV {
		D = d
		E = q
		F = r
		G = i
		H = am
		I = k
		J = bV
		goto b
	}
	C = bU
	goto al
ar:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	ds = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+12))
	du = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	an = dr
	bG = dv
	bH = ds
	bI = dt
	bJ = du
	goto as
e:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aQ
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ap
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	bU = 0
	goto j
at:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ao = dC
	goto au
av:
	dE = m.G0
	bK = dE - 16
	m.G0 = bK
	bL = an + 17
	bM = 24
	if uint32(bM) < uint32(bL) {
		goto aP
	}
	aK = bM
aQ:
	m.StepsLeft = b - 1
	dF = Fn5755(m, aK)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	W = base.B2i32(dF == 0)
	X = aK
	Y = bK
	ap = dG
	goto aw
aP:
	aK = bL
	goto aQ
ax:
	if W != 0 {
		A = an
		bQ = W
		goto aC
	}
	m.StepsLeft = b - 1
	bN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bN
	aq = bN
	goto ay
az:
	m.StepsLeft = b - 1
	dJ = Fn5601(m, aq, ap, 5, X)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aN = aq
		aO = W
		aP = X
		aQ = 0
		goto e
	}
	Z = dJ
	goto aA
aB:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+16))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = bP
	bT = Z
	goto aN
aD:
	m.StepsLeft = b - 1
	bR = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bR
	ar = bR
	goto aE
aF:
	m.StepsLeft = b - 1
	dO = Fn5601(m, ar, ap, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dP = m.G1
	if dP == bS {
		aN = A
		aO = ar
		aP = X
		aQ = bS
		goto e
	}
	B = dO
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = A
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	aL = B + 16
	goto aI
aJ:
	as = 1
	m.StepsLeft = b - 1
	dS = Fn5803(m, as, A, as, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == as {
		aN = A
		aO = B
		aP = aL
		aQ = 2
		goto e
	}
	aM = dS
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(dV)
	goto aM
aO:
	m.G0 = Y + 16
	bU = bT
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	goto an
ao:
	m.StepsLeft = b - 1
	d9 = Fn9518(m, C, i, q)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		D = d
		E = q
		F = r
		G = i
		H = C
		I = k
		J = 2
		goto b
	}
	bW = d9
	goto ap
aq:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if at == 0 {
		goto k
	}
	if at&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(at+4))) = 0
k:
	ac = at
	t = r
	ad = i
	ae = C
	p = k
	goto d
B:
	m.StepsLeft = b - 1
	ed = Fn9518(m, ab, i, au)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		D = d
		E = au
		F = r
		G = i
		H = ab
		I = k
		J = 3
		goto b
	}
	aR = ed
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return aS
G:
	ei = *(*int32)(unsafe.Add(a, _consts[51]))
	av = ei
	goto H
I:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25249940, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		D = av
		E = aT
		F = aU
		G = aV
		H = aW
		I = aX
		J = 4
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	en = *(*int32)(unsafe.Add(a, _consts[51]))
	aY = en
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, aY, 25269657, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		D = aY
		E = b2
		F = b3
		G = b4
		H = b5
		I = b6
		J = 5
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2058(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aJ, aK, aL, aM, aN, L, aO, aP, aQ, k, N, O, aR, aS, aT int32
	var aU, aV, aW, aX, c, aY, aj, aZ, a0, j, a1, a2, d, a3, a4, a5 int32
	var a6, a7, a8, P, a9, ba, bb, Q, R, y, bc, bd, be, bf, bg, bh int32
	var bi, S, bj, ak, bk, bl, z, bm, al, bn, bo, am, an, bp, bq, br int32
	var bs, bt, bu, T, bv, bw, bx, ao, ap, by, l, bz, bA, aq, bB, bC int32
	var bD, bE, bF, ar, bG, bH, i, A, bI, bJ, bK, bL, bM, bN, bO, B int32
	var bP, as, bQ, at, au, bR, n, av, C, aw, bS, ax, bT, bU, bV, ay int32
	var bW, bX, bY, bZ, U, b0, b1, b2, V, W, b3, b4, b5, b6, b7, b8 int32
	var az, b9, ca, cb, cc, cd, ce, o, cf, cg, ch, p, ci, cj, ck, cl int32
	var q, cm, cn, co, r, cp, cq, cr, cs, s, ct, cu, cv, t, cw, cx int32
	var cy, cz, u, cA, cB, cC, v, cD, cE, cF, cG, w, cH, cI, cJ, x int32
	var cK, cL, cM, cN, D, cO, aA, cP, cQ, cR, cS, cT, E, cU, cV, cW int32
	var cX, X, F, Y, Z, cY, cZ, c0, c1, c2, c3, c4, aa, c5, aB, c6 int32
	var c7, ab, c8, aC, c9, aD, aE, da, db, dc, dd, de, df, G, dg, dh int32
	var di, dj, dk, dl, ac, dm, dn, do, dp, dq, dr, H, ds, dt, du, dv int32
	var ad, I, ae, af, dw, dx, dy, dz, dA, dB, dC, ag, dD, aF, dE, dF int32
	var ah, dG, aG, dH, aH, aI, dI, dJ, dK, dL, dM, dN, J, dO, dP, dQ int32
	var dR, e, f, g, h, dS, dT, dU, dV, dW, dX, ai, dY, dZ, d0 int32
	K = 0
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	k = l0
	N = K
	O = K
l:
	aR = m.G1
	if aR == 2 {
		goto m
	}
	c = K
n:
	aY = m.G1
	aj = 0
	if base.B2i32(aY == aj)|base.B2i32(c == aj) != 0 {
		goto o
	}
	j = N
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	d = O
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	l = k
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(c == 2) != 0 {
		goto w
	}
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	o = l
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	p = j
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	q = o
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 5) != 0 {
		goto G
	}
	r = p
H:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(c == 6) != 0 {
		goto I
	}
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	s = q
L:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 7) != 0 {
		goto M
	}
	t = r
N:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 8) != 0 {
		goto O
	}
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
	u = s
R:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(c == 9) != 0 {
		goto S
	}
	v = t
T:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 10) != 0 {
		goto U
	}
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	w = u
X:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(c == 11) != 0 {
		goto Y
	}
	x = v
Z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 12) != 0 {
		goto aa
	}
ab:
	cM = m.G1
	if cM == 0 {
		goto ac
	}
	D = w
ad:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(c == 13) != 0 {
		goto ae
	}
af:
	dk = m.G1
	if dk == 0 {
		goto ag
	}
	ac = D
ah:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 14) != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	aP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k = aO
	N = aQ
	O = aP
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = h
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = g
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	m.StepsLeft = b
	return
m:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	c = aX
	goto n
o:
	m.StepsLeft = b - 1
	aZ = Fn9946(m, 25167277, 7)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		e = k
		f = N
		g = O
		h = 0
		goto a
	}
	j = aZ
	goto p
q:
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	d = a2
	goto r
s:
	a4 = m.G1
	if a4 == 2 {
		goto ak
	}
	Q = k
	R = j
	y = d
al:
	bc = m.G1
	if bc == 2 {
		goto am
	}
	S = 0
an:
	bj = m.G1
	ak = 0
	if base.B2i32(bj == ak)|base.B2i32(S == ak) != 0 {
		goto ao
	}
	z = y
ap:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(S == 1) != 0 {
		goto aq
	}
ar:
	bo = m.G1
	if bo == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = 1
	by = m.G1
	if by == ap {
		e = k
		f = j
		g = d
		h = ap
		goto a
	}
	l = ao
	goto t
ak:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = a9
	R = ba
	y = bb
	goto al
f:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = an
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = am
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	ao = 0
	goto e
am:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	S = bi
	goto an
ao:
	m.StepsLeft = b - 1
	bk = Fn4391(m, Q, R, y)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		am = y
		an = 0
		goto f
	}
	z = bk
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn11071(m, z)
	a = m.M
	b = m.StepsLeft
	al = 1
	bn = m.G1
	if bn == al {
		am = z
		an = al
		goto f
	}
	goto ar
as:
	ao = z
	goto e
u:
	*(*int32)(unsafe.Add(a, _consts[52])) = l
	goto v
w:
	aq = 0
	bB = m.G1
	if bB == 2 {
		goto at
	}
	i = l
	A = 1292
au:
	bI = m.G1
	if bI == 2 {
		goto av
	}
	B = aq
aw:
	bP = m.G1
	if bP != 0 {
		goto ax
	}
	as = base.B2i32(i == 0)
ay:
	bQ = m.G1
	if bQ == 0 {
		goto az
	}
aA:
	bS = m.G1
	ax = 0
	if base.B2i32(bS == ax)|base.B2i32(B == ax) != 0 {
		goto aB
	}
aC:
	bU = m.G1
	if bU == 0 {
		goto g
	}
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(B == 1) != 0 {
		goto aD
	}
aE:
	bX = m.G1
	if bX == 0 {
		goto aF
	}
aG:
	bY = m.G1
	if bY == 0 {
		goto aH
	}
	U = i
aI:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(B == 2) != 0 {
		goto aJ
	}
aK:
	b2 = m.G1
	if b2 == 0 {
		goto aL
	}
g:
	cc = m.G1
	if cc == 1 {
		e = l
		f = j
		g = d
		h = 2
		goto a
	}
	goto x
at:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	i = bG
	A = bH
	goto au
c:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = W
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(az))) = V
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = A
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	goto g
av:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	B = bO
	goto aw
ax:
	as = aq
	goto ay
az:
	if as != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at&31 != 2 {
		goto b
	}
	au = 8194
	if at&au == au {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i+68))) = A
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	n = bR
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = n | 131072
	if n != av {
		goto aN
	}
aO:
	goto aA
aN:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == C {
		goto aP
	}
	aw = C
aQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if C != n {
		n = C
		goto aM
	}
	goto aO
aP:
	aw = av
	goto aQ
aB:
	m.StepsLeft = b - 1
	Fn4360(m, i, 4997, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		V = i
		W = 0
		goto c
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5039(m, i, 2)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bW = m.G1
	if bW == ay {
		V = i
		W = ay
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	U = bZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5036(m, U, 25192688, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		V = U
		W = 2
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ce = *(*int32)(unsafe.Add(a, _consts[52]))
	o = ce
	goto z
A:
	m.StepsLeft = b - 1
	cg = Fn9946(m, 25254970, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		e = o
		f = j
		g = d
		h = 3
		goto a
	}
	p = cg
	goto B
C:
	m.StepsLeft = b - 1
	Fn4438(m, o, p, 1293, -1)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = o
		f = p
		g = d
		h = 4
		goto a
	}
	goto D
E:
	cl = *(*int32)(unsafe.Add(a, _consts[52]))
	q = cl
	goto F
G:
	m.StepsLeft = b - 1
	cn = Fn9946(m, 25221816, 3)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = q
		f = p
		g = d
		h = 5
		goto a
	}
	r = cn
	goto H
I:
	m.StepsLeft = b - 1
	Fn4438(m, q, r, 1294, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		e = q
		f = r
		g = d
		h = 6
		goto a
	}
	goto J
K:
	cs = *(*int32)(unsafe.Add(a, _consts[52]))
	s = cs
	goto L
M:
	m.StepsLeft = b - 1
	cu = Fn9946(m, 25255054, 6)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		e = s
		f = r
		g = d
		h = 7
		goto a
	}
	t = cu
	goto N
O:
	m.StepsLeft = b - 1
	Fn4438(m, s, t, 1295, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		e = s
		f = t
		g = d
		h = 8
		goto a
	}
	goto P
Q:
	cz = *(*int32)(unsafe.Add(a, _consts[52]))
	u = cz
	goto R
S:
	m.StepsLeft = b - 1
	cB = Fn9946(m, 25217724, 6)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		e = u
		f = t
		g = d
		h = 9
		goto a
	}
	v = cB
	goto T
U:
	m.StepsLeft = b - 1
	Fn4438(m, u, v, 1296, -1)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		e = u
		f = v
		g = d
		h = 10
		goto a
	}
	goto V
W:
	cG = *(*int32)(unsafe.Add(a, _consts[52]))
	w = cG
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn9946(m, 25217665, 8)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		e = w
		f = v
		g = d
		h = 11
		goto a
	}
	x = cI
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4438(m, w, x, 1297, -1)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		e = w
		f = x
		g = d
		h = 12
		goto a
	}
	goto ab
ac:
	cN = *(*int32)(unsafe.Add(a, _consts[52]))
	D = cN
	goto ad
ae:
	aA = 0
	cP = m.G1
	if cP == 2 {
		goto aR
	}
	X = D
	F = 25241331
	Y = 1298
	Z = aA
aS:
	cY = m.G1
	if cY == 2 {
		goto aT
	}
	aa = aA
aU:
	c5 = m.G1
	aB = 0
	if base.B2i32(c5 == aB)|base.B2i32(aa == aB) != 0 {
		goto aV
	}
	ab = F
aW:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(aa == 1) != 0 {
		goto aX
	}
h:
	dj = m.G1
	if dj == 1 {
		e = D
		f = x
		g = d
		h = 13
		goto a
	}
	goto af
aR:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	cV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	X = cU
	F = cV
	Y = cW
	Z = cX
	goto aS
i:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aE
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(G))) = X
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Z
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	goto h
aT:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aa = c4
	goto aU
aV:
	m.StepsLeft = b - 1
	c6 = Fn9947(m, F)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aD = F
		aE = 0
		goto i
	}
	ab = c6
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10914(m, X, ab, Y, Z, 2)
	a = m.M
	b = m.StepsLeft
	aC = 1
	c9 = m.G1
	if c9 == aC {
		aD = ab
		aE = aC
		goto i
	}
	goto h
ag:
	dl = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = dl
	goto ah
ai:
	dn = m.G1
	if dn == 2 {
		goto aY
	}
	ad = ac
	I = 25241409
	ae = 1299
	af = 3
aZ:
	dw = m.G1
	if dw == 2 {
		goto a0
	}
	ag = 0
a1:
	dD = m.G1
	aF = 0
	if base.B2i32(dD == aF)|base.B2i32(ag == aF) != 0 {
		goto a2
	}
	ah = I
a3:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(ag == 1) != 0 {
		goto a4
	}
d:
	dR = m.G1
	if dR == 1 {
		e = ac
		f = x
		g = d
		h = 14
		goto a
	}
	goto aj
aY:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	dt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	du = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ad = ds
	I = dt
	ae = du
	af = dv
	goto aZ
j:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aI
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	goto d
a0:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ag = dC
	goto a1
a2:
	m.StepsLeft = b - 1
	dE = Fn9947(m, I)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aH = I
		aI = 0
		goto j
	}
	ah = dE
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn10914(m, ad, ah, ae, af, 2)
	a = m.M
	b = m.StepsLeft
	aG = 1
	dH = m.G1
	if dH == aG {
		aH = ah
		aI = aG
		goto j
	}
	goto d
	goto d
}
func Fn2063(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bo, bp, bq, br, bs, q, bt, bu, bv, bw, bx, by, bz, c, ar int32
	var y, as, z, f, A, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, at int32
	var t, u, bJ, bK, au, av, ab, R, r, bL, B, aw, ac, ad, ae, bM int32
	var ax, bN, bO, C, D, bP, ay, az, S, aA, aB, aC, af, d, bQ, aD int32
	var bR, bS, bT, bU, bV, bW, bX, aE, bY, bZ, b0, b1, b2, b3, b4, aF int32
	var b5, b6, T, b7, aG, b8, b9, ag, ca, cb, cc, cd, ce, cf, aH, cg int32
	var ch, ci, cj, ck, aI, aJ, cl, g, cm, cn, U, co, aK, aL, E, F int32
	var aM, V, cp, cq, cr, aN, G, aO, aP, cs, ct, cu, cv, aQ, W, aR int32
	var aS, aT, aU, aV, v, H, I, cw, cx, aW, J, aX, aY, cy, ah, cz int32
	var cA, cB, cC, cD, aZ, cE, cF, w, a0, cG, cH, cI, cJ, cK, cL, cM int32
	var ai, cN, a1, X, a2, cO, Y, cP, a3, cQ, cR, aj, cS, K, a4, cT int32
	var cU, ak, cV, cW, a5, cX, a6, cY, a7, a8, a9, cZ, c0, c1, c2, c3 int32
	var c4, ba, c5, c6, c7, al, c8, am, c9, an, da, bb, db, dc, dd, de int32
	var df, dg, dh, bc, di, dj, dk, dl, dm, dn, do, bd, dp, dq, Z, dr int32
	var be, ds, dt, ao, du, dv, dw, dx, dy, dz, bf, dA, dB, dC, dD, dE int32
	var bg, dF, bh, aa, dG, dH, dI, dJ, ap, dK, x, L, N, O, P, Q int32
	var dL, dM, dN, bi, bj, bk, bl, bm, bn, dO, dP, aq, dQ, dR, dS, h int32
	var i, j, k, l, n, o, dT, dU, dV, dW, dX, dY, s, dZ, d0, d1 int32
	_ = ct
	p = 0
	bo = m.G1
	if bo == 2 {
		goto g
	}
	c = l0
	ar = p
	y = p
	as = p
	z = p
	f = p
	A = p
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	e = p
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	t = ar
	u = as
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	ab = t
	R = y
	r = z
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	ad = ab
	ae = A
p:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(e == ax) != 0 {
		goto q
	}
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	C = ad
	D = ae
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	af = c
	d = R
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	g = f
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	U = af
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	aK = U
	aL = C
B:
	E = aK
	F = aL
	aM = r
	V = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(cr+E)))
	G = aN
	aO = base.B2i32(aN == 2)
E:
	if aO != 0 {
		goto F
	}
	aP = 1
G:
	if aP != 0 {
		goto H
	}
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	aS = E
	aT = F
	aU = V
K:
	aV = aS
	v = aT
	H = G
	I = aU
L:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aW
	aX = base.B2i32(aW&-3 == 0)
N:
	if aX != 0 {
		goto O
	}
	aY = 1
P:
	if aY != 0 {
		goto Q
	}
	an = J
R:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	bh = an
T:
	aa = bh
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
W:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	ap = aa
Y:
	dK = m.G1
	if dK == 0 {
		goto Z
	}
	x = ap
	L = v
	N = d
	O = H
	P = g
	Q = I
b:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	dN = m.G1
	if dN == 0 {
		goto ac
	}
	bi = x
	bj = L
	bk = N
	bl = O
	bm = P
	bn = Q
ad:
	dO = m.G1
	if dO == 0 {
		goto ae
	}
	aq = bi
af:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	dS = m.G1
	if dS == 0 {
		goto ai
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
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	by = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bt
	ar = bz
	y = bu
	as = bv
	z = bw
	f = by
	A = bx
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 28
	m.StepsLeft = b
	return 0
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto j
k:
	bI = m.G0
	at = bI - 16
	m.G0 = at
	t = base.B2i32(c == 0)
	u = at
	goto l
m:
	if t != 0 {
		x = c
		L = t
		N = y
		O = z
		P = f
		Q = A
		goto b
	}
	if c&3 != 0 {
		x = c
		L = t
		N = y
		O = z
		P = f
		Q = A
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		x = c
		L = t
		N = y
		O = z
		P = f
		Q = A
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = au & -2
	ab = av
	R = av
	r = au
	goto n
o:
	B = ab
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(B == 27705956)
	if B == 27705956 {
		C = B
		D = aw
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if ac != 0 {
		B = ac
		goto aj
	}
	ad = ac
	ae = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn5076(m, R, 27705956)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = c
		i = ad
		j = R
		k = r
		l = f
		n = ae
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = c + 20
	az = r & 1
	if az == 0 {
		goto ak
	}
	aB = az
	aC = ay
al:
	af = aB
	d = aC
	goto v
ak:
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = base.B2i32(S == 0)
	if S == 0 {
		bi = aA
		bj = C
		bk = S
		bl = r
		bm = f
		bn = D
		goto ad
	}
	aB = aA
	aC = S
	goto al
w:
	aD = 0
	bR = m.G1
	if bR == 2 {
		goto am
	}
	aE = aD
an:
	bY = m.G1
	if bY == 2 {
		goto ao
	}
	aF = aD
ap:
	b5 = m.G1
	if b5 == 0 {
		goto aq
	}
	T = aE
ar:
	b7 = m.G1
	aG = 0
	if base.B2i32(b7 == aG)|base.B2i32(aF == aG) != 0 {
		goto as
	}
	ag = T
at:
	ca = m.G1
	if ca == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cl = m.G1
	if cl == aJ {
		h = af
		i = C
		j = d
		k = r
		l = f
		n = D
		o = aJ
		goto a
	}
	g = aI
	goto x
am:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aE = bX
	goto an
av:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aH
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = T
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aH
	aI = 0
	goto d
ao:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aF = b4
	goto ap
aq:
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	T = b6
	goto ar
as:
	m.StepsLeft = b - 1
	b8 = Fn5602(m, T, 8, 40)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto av
	}
	ag = b8
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = 2
	aI = ag
	goto d
y:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = base.B2i32(cn == 0)
	goto z
A:
	if U != 0 {
		aV = U
		v = C
		H = r
		I = D
		goto L
	}
	aK = 4
	aL = -255
	goto B
D:
	G = aM
	aO = V
	goto E
F:
	aP = cp
	goto G
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
ax:
	goto I
aw:
	m.StepsLeft = b - 1
	ct = Fn5990(m, g, F, G)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = E
		i = F
		j = d
		k = G
		l = g
		n = V
		o = 2
		goto a
	}
	goto ax
J:
	aQ = E + 4
	W = F + 2
	aR = base.B2i32(W != 257)
	if W != 257 {
		E = aQ
		F = W
		aM = G
		V = aR
		goto C
	}
	aS = aQ
	aT = W
	aU = aR
	goto K
M:
	J = aV
	aX = v
	goto N
O:
	aY = cw
	goto P
Q:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 3) != 0 {
		goto ay
	}
	am = J
az:
	c9 = m.G1
	if c9 == 0 {
		aa = am
		goto U
	}
	an = am
	goto R
ay:
	ah = 0
	cz = m.G1
	if cz == 2 {
		goto aA
	}
	w = J
	a0 = ah
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	ai = ah
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	X = a0
	a2 = ah
aF:
	cO = m.G1
	if cO == 0 {
		goto aG
	}
	Y = X
aH:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(ai == a3) != 0 {
		goto aI
	}
	aj = w
aJ:
	cS = m.G1
	if cS == 0 {
		goto aK
	}
	K = aj
	a4 = Y
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
	ak = a4
aN:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ai == 1) != 0 {
		goto aO
	}
	a6 = K
aP:
	cY = m.G1
	if cY == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c8 = m.G1
	if c8 == 1 {
		h = J
		i = v
		j = d
		k = H
		l = g
		n = I
		o = 3
		goto a
	}
	am = al
	goto az
aA:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	w = cE
	a0 = cF
	goto aB
e:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a9
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	al = 0
	goto c
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ai = cM
	goto aD
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	X = a1
	a2 = a1 & 32768
	goto aF
aG:
	if a2 != 0 {
		K = w
		a4 = X
		goto aL
	}
	Y = int32(uint32(X)>>16) & 15
	goto aH
aI:
	m.StepsLeft = b - 1
	cQ = Fn5956(m, w, Y)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a7 = w
		a8 = Y
		a9 = 0
		goto e
	}
	aj = cQ
	goto aJ
aK:
	al = aj
	goto c
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(K+28)))
	ak = cU
	goto aN
aO:
	m.StepsLeft = b - 1
	cW = Fn5956(m, K, ak)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cX = m.G1
	if cX == a5 {
		a7 = K
		a8 = ak
		a9 = a5
		goto e
	}
	a6 = cW
	goto aP
aQ:
	al = a6
	goto c
S:
	bb = 0
	db = m.G1
	if db == 2 {
		goto aR
	}
	bc = bb
aS:
	di = m.G1
	if di == 2 {
		goto aT
	}
	bd = bb
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	Z = bc
aW:
	dr = m.G1
	be = 0
	if base.B2i32(dr == be)|base.B2i32(bd == be) != 0 {
		goto aX
	}
	ao = Z
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dF = m.G1
	if dF == 1 {
		h = an
		i = v
		j = d
		k = H
		l = g
		n = I
		o = 4
		goto a
	}
	bh = bg
	goto T
aR:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bc = dh
	goto aS
a0:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bf
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = Z
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bf
	bg = 0
	goto f
aT:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bd = do
	goto aU
aV:
	dq = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = dq
	goto aW
aX:
	m.StepsLeft = b - 1
	ds = Fn5602(m, Z, 8, 40)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a0
	}
	ao = ds
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(ao+12))) = 2
	bg = ao
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	goto W
X:
	m.StepsLeft = b - 1
	dI = Fn3966(m, 2, u)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = aa
		i = v
		j = d
		k = H
		l = g
		n = I
		o = 5
		goto a
	}
	ap = dI
	goto Y
Z:
	m.G0 = u + 16
	m.StepsLeft = b
	return ap
aa:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25167228)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = x
		i = L
		j = N
		k = O
		l = P
		n = Q
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = dP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25186440, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = aq
		i = bj
		j = bk
		k = bl
		l = bm
		n = bn
		o = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ar, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, j int32
	var g, o, p, K, L, N, O, aE, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, z, P, Q, aN, aO, R, aP, S, aQ, aR, aS, T, U, V, aT int32
	var q, l, e, A, B, aU, W, X, aV, aW, r, aX, Y, aY, b, C int32
	var h, aZ, a0, Z, aa, s, ab, a1, ac, D, a2, ad, a3, a4, E, a5 int32
	var a6, ae, a7, af, ag, ah, ai, a8, t, F, a9, n, aj, ba, ak, bb int32
	var bc, al, am, an, bd, ao, be, ap, aq, G, u, H, bf, I, bg, bh int32
	var J, bi, v, w, x, y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	i = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	j = l0
	g = l1
	o = l2
	p = l3
	K = i
	L = i
	N = i
	O = i
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	k = i
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	q = j
	l = K
	e = L
	A = N
	B = O
i:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(k == W) != 0 {
		goto j
	}
	r = q
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	b = r
	C = g
	h = l
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	D = C
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	E = D
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	t = E
	F = h
u:
	a9 = m.G1
	if a9|t == 0 {
		goto v
	}
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	al = b
	am = t
	an = F
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	ap = al
	aq = am
A:
	G = ap
	u = aq
	H = an
b:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	I = G
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	J = I
c:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = aw
	g = aD
	o = ax
	p = ay
	K = az
	L = aA
	N = aB
	O = aC
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 32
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
	k = aK
	goto g
h:
	aM = m.G0
	z = aM - 16
	m.G0 = z
	if 2 <= uint32(g) {
		goto G
	}
	U = 0
H:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+220))
	q = V
	l = U
	e = z
	A = z + 12
	B = aT
	goto i
G:
	P = 2
	Q = g - P
	aN = *(*int32)(unsafe.Add(a, uint32(j)+40))
	aO = base.I32_div_u_s(aN, int32(5))
	R = 1
	aP = base.I32_rem_u_s(Q, aO+R)
	S = Q - aP
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+36))
	aS = base.I32_div_u_s(aQ, aR)
	if S+R == aS {
		goto I
	}
	T = P
J:
	U = S + T
	goto H
I:
	T = 3
	goto J
j:
	X = 0
	m.StepsLeft = c - 1
	aV = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l, A, X)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = q
		w = g
		x = l
		y = X
		goto a
	}
	r = aV
	goto k
l:
	if r != 0 {
		J = r
		goto c
	}
	Y = (l ^ -1 + g) * 5
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = aY
	C = Y
	h = base.B2i32(0 <= Y)
	goto m
n:
	if h != 0 {
		E = C
		goto s
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	Z = 0
	aa = base.B2i32(a0&32 == Z)
	if aa != Z {
		D = aa
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(s)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+128))
	ac = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(s)+128)) = ac
	G = ac
	u = 75295
	H = ab
	goto b
p:
	m.StepsLeft = c - 1
	Fn2304(m, b)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a3 = m.G1
	if a3 == ad {
		v = b
		w = D
		x = h
		y = ad
		goto a
	}
	goto q
r:
	G = b
	u = 75295
	H = h
	goto b
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = a6 + E
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a7)
	if p != 0 {
		goto K
	}
	ai = h
L:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	t = base.B2i32(a8&32 == 0)
	F = ai
	goto u
K:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+1))
	ag = 16711935
	ah = base.I32_rotr(af&ag, int32(8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah | base.I32_rotr(af, int32(24))&ag
	ai = ah
	goto L
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ba = *(*int32)(unsafe.Add(a, uint32(n)+128))
	ak = ba - 1
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = ak
	al = ak
	am = n
	an = aj
	goto y
w:
	m.StepsLeft = c - 1
	Fn2304(m, b)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		v = b
		w = t
		x = F
		y = 2
		goto a
	}
	goto x
z:
	ao = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 250 < uint32((be-6)&255) {
		J = ao
		goto c
	}
	ap = ao
	aq = 75303
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 25227828
	I = 11
	goto C
D:
	m.StepsLeft = c - 1
	Fn2236(m, 11, 25302969, e)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = I
		w = u
		x = H
		y = 3
		goto a
	}
	goto E
F:
	m.G0 = e + 16
	m.StepsLeft = c
	return J
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var H, c, d, g, x, e, I, J, ao, K, L, ap, aq, n, ar, N int32
	var i, O, f, h, j, as, P, Q, R, y, z, A, S, T, o, B int32
	var U, C, V, k, l, D, W, X, Y, Z, aa, ab, at, ac, ad, p int32
	var ae, q, r, s, E, af, ag, ah, F, au, av, ai, t, aj, u, v int32
	var w, G, ak, al, am, an int32
	H = 0
	if 2 <= uint32(l1) {
		goto h
	}
	Q = l1
	R = H
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return Q + R
j:
	if uint32(d) <= 5 {
		goto k
	}
	p = c + 2
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	q = 1
	r = 7
	s = 9
	E = 15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	F = (int32(uint32(base.I32_extend8_s(ae<<(uint(q)%32)))>>(uint(r)%32))&s+ae)&E<<8 | (int32(uint32(base.I32_extend8_s(af<<(uint(q)%32)))>>(uint(r)%32))&s+af)&E<<12 | (int32(uint32(base.I32_extend8_s(ag<<(uint(q)%32)))>>(uint(r)%32))&s+ag)<<4&240 | (int32(uint32(base.I32_extend8_s(ah<<(uint(q)%32)))>>(uint(r)%32))&s+ah)&E
	if uint32(d) < 12 {
		goto c
	}
	if F&64512 != 55296 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if au != 92 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if av != 117 {
		goto c
	}
	ai = 8
	t = c + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	u = 1
	v = 7
	w = 9
	G = 15
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	an = (int32(uint32(base.I32_extend8_s(aj<<(uint(u)%32)))>>(uint(v)%32))&w+aj)&G<<(uint(ai)%32) | (int32(uint32(base.I32_extend8_s(ak<<(uint(u)%32)))>>(uint(v)%32))&w+ak)&G<<12 | (int32(uint32(base.I32_extend8_s(al<<(uint(u)%32)))>>(uint(v)%32))&w+al)<<4&240 | (int32(uint32(base.I32_extend8_s(am<<(uint(u)%32)))>>(uint(v)%32))&w+am)&G
	if an&64512 != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F<<10&1047552 | an&1023 + 65536
	m.StepsLeft = b
	return g + 12
a:
	m.StepsLeft = b
	return g + 2
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	goto a
r:
	if d != 2 {
		goto s
	}
	ad = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto a
v:
	if uint32(d) <= 3 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 1
	Y = 7
	Z = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ((int32(uint32(base.I32_extend8_s(W<<(uint(X)%32)))>>(uint(Y)%32))&Z+W)&15 | (int32(uint32(base.I32_extend8_s(aa<<(uint(X)%32)))>>(uint(Y)%32))&Z+aa)<<(uint(ab)%32)) & 255
	m.StepsLeft = b
	return g + ab
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	goto a
x:
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(z) < 192 {
		k = z
		l = y
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[54]))))
	if h < 2 {
		k = A
		l = y
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if S&192 != 128 {
		k = A
		l = y
		goto d
	}
	T = 4
	if T <= h {
		goto y
	}
	o = h
z:
	B = S&63 | A<<6
	if h == 2 {
		k = B
		l = o
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if U&192 != 128 {
		goto A
	}
	C = U&63 | B<<6
	if h == 3 {
		k = C
		l = o
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if V&192 != 128 {
		goto B
	}
	k = V&63 | C<<6
	l = o
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	D = l
g:
	m.StepsLeft = b
	return D + f + g
h:
	c = l0
	d = l1
	g = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch x - 10 {
	case 0, 3:
		goto D
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 87, 89, 90, 91, 93, 94, 95, 96, 97, 98, 99, 101, 102, 103, 105, 109:
		goto f
	case 24, 29, 37, 82:
		goto u
	case 38:
		goto r
	case 88:
		goto l
	case 92:
		goto m
	case 100:
		goto n
	case 104:
		goto o
	case 106:
		goto p
	case 107:
		goto j
	case 108:
		goto q
	case 110:
		goto v
	default:
	}
	if x != 226 {
		goto f
	}
D:
	e = 0
	I = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = c + e
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ao != 92 {
		f = e
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	switch K - 10 {
	case 0:
		goto F
	case 1, 2:
		f = e
		goto b
	case 3:
		goto G
	default:
	}
	if K != 226 {
		f = e
		goto b
	}
	L = e + 3
	if uint32(d) <= uint32(L) {
		f = e
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	if ap != 128 {
		f = e
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	if aq&254 != 168 {
		f = e
		goto b
	}
	i = e + 4
e:
	O = i + 1
	if uint32(O) < uint32(d) {
		e = i
		I = O
		goto E
	}
	f = i
b:
	if f == 0 {
		goto H
	}
	if d == f {
		goto I
	}
	h = d - f
	j = c + f
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as != 92 {
		goto x
	}
	P = f + g
	if 2 <= uint32(h) {
		c = j
		d = h
		g = P
		goto C
	}
	Q = h
	R = P
	goto i
G:
	n = e + 2
	if uint32(d) <= uint32(n) {
		goto J
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	if ar == 10 {
		goto K
	}
	N = n
L:
	i = N
	goto e
F:
	i = e + 2
	goto e
J:
	i = n
	goto e
K:
	N = e + 3
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return d + g
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return d + g
y:
	o = T
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	D = 2
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = 3
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return d + g
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((at-48)&255) < 10 {
		goto M
	}
	ac = 0
N:
	ad = ac
	goto t
M:
	ac = 629145
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return d + g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	m.StepsLeft = b
	return g + 6
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var k, f, d, g, l, an, ao, ap, x, a1, a2, a3, a4, a5, a6, a7 int32
	var r, a8, a9, aq, ba, y, N, c, bb, bc, ar, bd, be, as, bf, bg int32
	var bh, O, P, Q, bi, at, bj, R, z, A, bk, bl, S, bm, bn, bo int32
	var au, bp, B, C, D, T, bq, av, br, ac, bs, bt, bu, bv, bw, n int32
	var bx, by, bz, bA, bB, bC, bD, h, U, V, W, X, ad, aw, bE, bF int32
	var bG, bH, bI, bJ, bK, ax, bL, bM, ay, bN, Y, az, aA, bO, aB, bP int32
	var bQ, ae, bR, Z, bS, bT, o, af, ag, bU, bV, bW, bX, aC, bY, bZ int32
	var b0, b1, b2, b3, b4, p, b5, b6, b7, aD, aE, b8, aF, b9, ah, ca int32
	var cb, q, cc, cd, s, ai, aG, aH, ce, aj, aI, aa, cf, aJ, ab, aK int32
	var cg, ch, t, u, v, E, ci, aL, cj, ck, cl, ak, cm, cn, co, al int32
	var cp, cq, j, am, aM, cr, cs, F, G, H, I, J, K, L, ct, cu int32
	var cv, cw, cx, cy, i, cz, cA, cB int32
	w = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	k = l0
	f = l1
	d = l2
	g = l3
	l = l4
	an = w
	ao = w
	ap = w
	x = w
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	r = w
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	y = an
	N = ao
	c = ap
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	O = y
	P = N
	Q = x
m:
	bi = m.G1
	at = 0
	if base.B2i32(bi == at)|base.B2i32(r == at) != 0 {
		goto n
	}
o:
	R = O
	z = P
	A = Q
b:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	S = R
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	B = k
	C = g
	D = S
	T = z
s:
	bq = m.G1
	if T != 0 {
		goto t
	}
	av = 1
u:
	if av != 0 {
		goto v
	}
	ah = B
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	s = ah
	ai = C
	aG = D
	aH = T
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	t = ai
	u = aG
	v = aH
	E = A
A:
	ci = m.G1
	if E != 0 {
		goto B
	}
	aL = 1
C:
	if aL != 0 {
		goto D
	}
	al = f
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	aM = t
G:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 4) != 0 {
		goto H
	}
c:
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = aS
	f = a0
	d = aT
	g = aU
	l = aV
	an = aW
	ao = aX
	ap = aY
	x = aZ
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = L
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
	m.StepsLeft = b
	return
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	r = a7
	goto i
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+91)))
	y = aq
	N = ba
	c = a9
	goto k
l:
	if N != 0 {
		R = y
		z = N
		A = x
		goto b
	}
	bc = base.B2i32(d == 1)
	if d == 1 {
		R = y
		z = bc
		A = x
		goto b
	}
	ar = d << 4
	bd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	be = *(*int32)(unsafe.Add(a, uint32(ar+bd)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(be)+9)))
	bf = base.B2i32(as == 0)
	if as == 0 {
		R = bf
		z = ar
		A = x
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = bh
	P = base.B2i32(l == 114)
	Q = bg
	goto m
n:
	m.StepsLeft = b - 1
	Fn3261(m, k, d, O, P, Q)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		F = k
		G = f
		H = g
		I = O
		J = P
		K = Q
		L = 0
		goto a
	}
	goto o
p:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	S = bl & 128
	goto q
r:
	if S != 0 {
		s = k
		ai = g
		aG = S
		aH = z
		goto y
	}
	bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+36)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	B = bn
	C = au
	D = bo
	T = base.B2i32(au < bp)
	goto s
t:
	av = bq
	goto u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
	aF = B
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	ah = aF
	goto w
I:
	ac = 0
	bs = m.G1
	if bs == 2 {
		goto L
	}
	h = c
	U = l
	V = f
	W = D
	X = d
	ad = B
	aw = ac
M:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	ax = ac
O:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+108))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+112))
	Y = ay
	az = base.B2i32(ay < bN)
Q:
	if az != 0 {
		goto R
	}
	aA = 1
S:
	if aA != 0 {
		goto T
	}
	Z = Y
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
W:
	ag = Z
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	b8 = m.G1
	if b8 == aE {
		F = B
		G = f
		H = C
		I = D
		J = T
		K = A
		L = aE
		goto a
	}
	aF = aD
	goto J
L:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h = bx
	U = by
	V = bz
	W = bA
	X = bB
	ad = bC
	aw = bD
	goto M
Z:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	aD = 0
	goto d
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ax = bK
	goto O
P:
	Y = aw
	az = ac
	goto Q
R:
	aA = bL
	goto S
T:
	bO = m.G1
	aB = 0
	if base.B2i32(bO == aB)|base.B2i32(ax == aB) != 0 {
		goto aa
	}
	ae = Y
ab:
	bR = m.G1
	if bR == 0 {
		ag = ae
		goto X
	}
	Z = ae
	goto U
aa:
	m.StepsLeft = b - 1
	bP = Fn2482(m, h, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto Z
	}
	ae = bP
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = Z + 1
	bT = *(*int32)(unsafe.Add(a, uint32(h)+104))
	o = bT + Z*20
	af = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(af)
	goto W
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+83)))
	if bW == 0 {
		goto ac
	}
ad:
	aD = ag
	goto d
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+104))
	aC = bX + ag*20
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = ad
	bY = 253
	*(*uint8)(unsafe.Add(a, uint32(aC)+1)) = uint8(bY)
	goto ad
K:
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	q = cb + C*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(cc)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(l)
	cd = 253
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(cd)
	m.StepsLeft = b
	return
z:
	aj = 0
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aI == aj {
		ab = aj
		goto e
	}
	aa = aI
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+55)))
	if cf&3 == 2 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aJ != 0 {
		aa = aJ
		goto ae
	}
	ab = aj
e:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	t = aK
	u = ab
	v = ch
	E = base.B2i32(aK < cg)
	goto A
af:
	ab = aa
	goto e
B:
	aL = ci
	goto C
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
	ak = f
ah:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(r == 3) != 0 {
		goto ai
	}
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	al = ak
	goto E
ag:
	m.StepsLeft = b - 1
	ck = Fn2482(m, c, l, f, v, d)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		F = s
		G = f
		H = t
		I = u
		J = v
		K = E
		L = 2
		goto a
	}
	ak = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3186(m, s, u)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		F = s
		G = ak
		H = t
		I = u
		J = v
		K = E
		L = 3
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b
	return
F:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	cq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = cq + t*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(am)
	aM = j
	goto G
H:
	m.StepsLeft = b - 1
	Fn3186(m, s, u)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		F = s
		G = al
		H = aM
		I = u
		J = v
		K = E
		L = 4
		goto a
	}
	goto c
	goto c
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, b, r int32
	var s, L, N, O, P, aw, ax, ay, az, aA, aB, aC, g, aD, Q, aE int32
	var aF, F, R, S, aG, G, T, U, H, V, h, y, t, W, d, aH int32
	var X, I, aI, Y, aJ, aK, Z, J, aL, aa, ab, e, z, A, aM, aN int32
	var u, aO, ac, aP, aQ, ad, aR, aS, B, aT, aU, ae, aV, aW, aX, v int32
	var w, aY, aZ, a0, a1, x, a2, a3, a4, a5, a6, a7, a8, C, a9, ba int32
	var af, K, i, bb, bc, ag, bd, D, ah, ai, be, aj, bf, bg, bh, bi int32
	var bj, E, l, n, o, p, q, bk, bl, bm, bn, bo, bp, j, bq, br int32
	var bs int32
	_ = bf
	k = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	b = l0
	r = l1
	s = l2
	L = k
	N = k
	O = k
	P = k
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	g = k
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	h = L
	y = N
	t = O
	W = k
	d = P
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	I = y
k:
	aI = m.G1
	Y = 0
	if base.B2i32(aI == Y)|base.B2i32(g == Y) != 0 {
		goto l
	}
	Z = I
m:
	J = Z
b:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	e = h
	z = J
	A = t
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	u = A
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	aQ = m.G1
	if aQ == 0 {
		ae = u
		goto t
	}
	ad = u
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	B = ad
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	ae = B
t:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	v = z
	w = ae
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	x = e
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	C = x
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	af = b
K:
	K = af
	i = C
L:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+108))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+112))
	D = ag
	ah = base.B2i32(ag < bd)
N:
	if ah != 0 {
		goto O
	}
	ai = 1
P:
	if ai != 0 {
		goto Q
	}
R:
	bi = m.G1
	if bi == 0 {
		goto S
	}
c:
	m.StepsLeft = c
	return
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = ap
	r = aq
	s = ar
	L = as
	N = av
	O = at
	P = au
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = q
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = o
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 28
	m.StepsLeft = c
	return
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if Q == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	F = aF + 12
	R = -1
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = R + 1
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if Q != aG {
		F = F + 16
		R = S
		goto U
	}
	G = S
V:
	T = int32(1) << (uint(G) % 32)
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U != 0 {
		goto W
	}
	H = b
X:
	V = *(*int32)(unsafe.Add(a, uint32(H)+92))
	h = H
	y = V
	t = T
	W = T & V
	d = G
	goto i
T:
	G = -32768
	goto V
W:
	H = U
	goto X
j:
	if W != 0 {
		J = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = y | t
	X = base.B2i32(d != 1)
	if d != 1 {
		J = X
		goto b
	}
	I = X
	goto k
l:
	m.StepsLeft = c - 1
	aJ = Fn2331(m, h)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = b
		n = h
		o = I
		p = t
		q = 0
		goto a
	}
	Z = aJ
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aa | t
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 3
	e = ab
	z = aa
	A = base.B2i32(s == 0)
	goto o
p:
	if A != 0 {
		ad = A
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	u = aN
	goto q
r:
	m.StepsLeft = c - 1
	Fn3245(m, b, d, e, u, 25171519)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aP = m.G1
	if aP == ac {
		l = b
		n = e
		o = z
		p = u
		q = ac
		goto a
	}
	goto s
v:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	B = aS
	goto w
x:
	m.StepsLeft = c - 1
	Fn3245(m, b, d, e, B, 25240418)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		l = b
		n = e
		o = z
		p = B
		q = 2
		goto a
	}
	goto y
z:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = aX
	w = aW + 1
	goto A
B:
	m.StepsLeft = c - 1
	Fn3246(m, b, r, s, e, w, v)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		l = b
		n = e
		o = v
		p = w
		q = 3
		goto a
	}
	goto C
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a1
	goto E
F:
	if x != 0 {
		K = b
		i = x
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a3 == 0 {
		goto Y
	}
Z:
	goto G
Y:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	a5 = a4 | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(a5)
	goto Z
H:
	m.StepsLeft = c - 1
	a7 = Fn2467(m, b)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		l = b
		n = x
		o = v
		p = w
		q = 4
		goto a
	}
	C = a7
	goto I
J:
	ba = base.B2i32(C == 0)
	if C == 0 {
		goto c
	}
	af = ba
	goto K
M:
	D = w
	ah = K
	goto N
O:
	ai = bb
	goto P
Q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	bh = m.G1
	if bh == 0 {
		goto ac
	}
	goto R
aa:
	aj = 0
	m.StepsLeft = c - 1
	bf = Fn2482(m, i, 155, d, aj, aj)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = K
		n = i
		o = v
		p = D
		q = 5
		goto a
	}
	goto ab
ac:
	m.StepsLeft = c
	return
S:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = D + 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+104))
	E = bj + D*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = 155
	goto c
}
func Fn3282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an int32
	var i, t, D, E, h, c, u, N, O, ao, ap, aq, ar, as, at, au int32
	var j, av, aw, ax, v, k, ay, P, az, aA, w, aB, Q, aC, f, aD int32
	var aE, aF, aG, aH, aI, x, n, l, aJ, R, aK, S, aL, aM, aN, aO int32
	var y, aP, aQ, z, aR, aS, aT, F, aU, aV, aW, aX, aY, T, U, V int32
	var G, aZ, a0, A, a1, a2, a3, B, H, g, a4, I, a5, W, J, a6 int32
	var a7, a8, a9, X, ba, bb, Y, K, bc, bd, o, p, q, r, s, be int32
	var bf, bg, bh, bi, bj, e, bk, bl, bm int32
	var bn, Z, L int64
	_, _, _ = aV, aX, a7
	C = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	i = l0
	t = l1
	D = l2
	E = l3
	h = l4
	c = l5
	u = l6
	N = C
	O = C
	Z = 0
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	j = C
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	v = N
	k = O
	L = Z
h:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(j == P) != 0 {
		goto i
	}
	w = v
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	x = i
	n = t
	l = w
l:
	aJ = m.G1
	if x != 0 {
		goto m
	}
	R = 1
n:
	if R != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	y = x
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	z = y
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	F = l
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	U = z
x:
	V = U
	G = F
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	A = V
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	B = A
	H = n
	g = G
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	J = h
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
b:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 44
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bn = *(*int64)(unsafe.Add(a, uint32(d)+36))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = af
	t = an
	D = ag
	E = ah
	h = ai
	c = aj
	u = ak
	N = al
	O = am
	Z = bn
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = L
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 44
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto f
g:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ax
	k = aw
	L = base.I64_extend_i32_u(h<<2 + 28)
	goto h
i:
	m.StepsLeft = b - 1
	az = Fn2267(m, v, L)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		o = i
		p = t
		q = h
		r = v
		s = 0
		goto a
	}
	w = az
	goto j
k:
	if w != 0 {
		B = i
		H = t
		g = w
		goto E
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aC = base.B2i32(Q&16 == 0)
	if Q&16 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(aD) <= uint32(c) {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(aE) <= uint32(c) {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(aG)) {
		aH = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aH
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		m.StepsLeft = b
		return
	}
K:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+552))
	x = base.B2i32(aI == 0)
	n = aC
	l = f
	goto l
L:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	m.StepsLeft = b
	return
m:
	R = aJ
	goto n
o:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 1) != 0 {
		goto M
	}
N:
	aM = m.G1
	if aM == 0 {
		goto O
	}
	goto p
M:
	m.StepsLeft = b - 1
	Fn2242(m, l, c)
	a = m.M
	b = m.StepsLeft
	S = 1
	aL = m.G1
	if aL == S {
		o = x
		p = n
		q = h
		r = l
		s = S
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
q:
	aO = *(*int32)(unsafe.Add(a, _consts[55]))
	y = base.B2i32(aO == 0)
	goto r
s:
	if y != 0 {
		V = y
		G = l
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	z = aQ
	goto t
u:
	m.StepsLeft = b - 1
	aS = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = z
		p = n
		q = h
		r = l
		s = 2
		goto a
	}
	F = aS
	goto v
w:
	aV = 28480488
	aW = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = aW - F
	aX = 28480524
	aY = *(*int32)(unsafe.Add(a, _consts[58]))
	T = aY - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = T
	U = T
	goto x
z:
	a0 = *(*int32)(unsafe.Add(a, _consts[59]))
	A = a0
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = A
		p = n
		q = h
		r = G
		s = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(h)
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a5
	if u != 0 {
		goto P
	}
	W = 67
Q:
	J = W
	goto G
P:
	W = 66
	goto Q
H:
	m.StepsLeft = b - 1
	a7 = Fn3045(m, k, J, H, D, E, g, -14)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = B
		p = H
		q = J
		r = g
		s = 4
		goto a
	}
	goto I
J:
	X = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if 0 < X {
		goto R
	}
S:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if Y != 0 {
		goto T
	}
	K = B
U:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(K)+27)))
	bd = bc | 2
	*(*uint16)(unsafe.Add(a, uint32(K)+27)) = uint16(bd)
	goto b
R:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+104))
	bb = u & 46
	*(*uint16)(unsafe.Add(a, uint32(ba+X*20-18))) = uint16(bb)
	goto S
T:
	K = Y
	goto U
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bh, bi, bj, bk, bl, c, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, P, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, bz, bA, bB, bC, bD, bE, bF, au, bG, av, aw, ax, ay, az, aA int32
	var Q, R, s, aB, aC, aD, g, S, T, aE, U, V, aF, bH, aG, bI int32
	var aH, t, u, W, bJ, bK, o, aI, v, f, w, x, y, bL, bM, z int32
	var bN, aJ, aK, aL, aM, aN, aO, j, X, Y, bO, aP, bP, bQ, A, Z int32
	var bR, aQ, bS, aa, B, C, bT, aR, ab, p, bU, ac, ad, ae, D, E int32
	var h, i, bV, aS, aT, bW, bX, F, bY, bZ, G, af, b0, b1, H, q int32
	var b2, b3, aU, b4, aV, b5, aW, r, k, l, n, b6, I, aX, aY, aZ int32
	var a0, J, K, L, N, O, b7, ag, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var b8, ah, a9, ba, bb, b9, bc, bd, ca, be, bf, bg, cb, cc, cd, ce int32
	var cf, cg, d, ch, ci, cj int32
	e = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	P = l0
	ai = l1
	aj = l2
	ak = l3
	al = e
	am = e
	an = e
	ao = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
g:
	bz = m.G1
	if bz == 2 {
		goto h
	}
	au = e
i:
	bG = m.G1
	if bG == 0 {
		goto j
	}
	ax = al
	ay = ao
	az = ar
k:
	aA = P
	Q = ai
	R = aj
	s = ak
	aB = ax
	aC = am
	aD = an
	g = ay
	S = ap
	T = aq
	aE = az
	U = as
	V = at
	aF = au
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto m
	}
	t = aB
	u = aC
	W = aD
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	o = T
p:
	aI = t
	v = u
	f = W
	w = S
	x = U
	y = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto r
	}
	z = aI
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	aL = z
	aM = w
u:
	aN = aL
	aO = v
	j = aM
	X = x
	Y = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto w
	}
	A = aN
	Z = aO
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	D = A
	E = Z
	h = X
	i = Y
z:
	bV = m.G1
	aS = 0
	if base.B2i32(bV == aS)|base.B2i32(aF == aS) != 0 {
		goto A
	}
	F = D
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	H = F
	q = E
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(aF == 1) != 0 {
		goto E
	}
	aV = H
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	r = aV
	k = q
	l = h
	n = i
a:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	aZ = r
	a0 = j
I:
	J = aZ
	K = k
	L = a0
	N = l
	O = n
b:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	a1 = f
K:
	a2 = J
	a3 = K
	a4 = a1
	a5 = L
	a6 = o
	a7 = N
	a8 = O
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
	bb = a2
N:
	b9 = m.G1
	if b9 != 0 {
		goto O
	}
	bc = 0
P:
	bd = bc
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 52
	bl = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = bm
	ai = by
	aj = bn
	ak = bo
	al = bp
	am = bq
	an = br
	ao = bs
	ap = bt
	aq = bu
	ar = bv
	as = bw
	at = bx
	goto g
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = bg
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 52
	m.StepsLeft = b
	return 0
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = bF
	goto i
j:
	av = m.G0
	aw = av - 32
	m.G0 = aw
	ax = av
	ay = aw
	az = P + 8
	goto k
m:
	aG = aE + s*48
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	t = aG
	u = base.B2i32(aH == 0)
	W = aH
	goto n
o:
	if u != 0 {
		a2 = t
		a3 = u
		a4 = W
		a5 = S
		a6 = T
		a7 = U
		a8 = V
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	o = bK
	goto p
r:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+40))
	z = base.B2i32(bM == 0)
	goto s
t:
	if z != 0 {
		J = z
		K = v
		L = w
		N = x
		O = y
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	aK = base.B2i32(aJ == 0)
	if aJ == 0 {
		J = aK
		K = v
		L = w
		N = x
		O = y
		goto b
	}
	aL = aK
	aM = 0
	goto u
w:
	aP = j << 1
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+bP))))
	A = base.B2i32(bQ != 65534)
	Z = aP
	goto x
y:
	if A != 0 {
		r = A
		k = Z
		l = X
		n = Y
		goto a
	}
	aQ = j << 4
	bS = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ+bS)+8))
	B = 0
	if R == B {
		ab = B
		goto d
	}
	C = R
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if bT&32 == 0 {
		ab = C
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR != 0 {
		C = aR
		goto S
	}
	ab = 0
d:
	if aa == 0 {
		ad = aa
		ae = B
		goto e
	}
	p = aa
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if bU&32 == 0 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ac != 0 {
		p = ac
		goto T
	}
	ad = ac
	ae = B
e:
	D = ab
	E = ad
	h = ae
	i = aQ
	goto z
U:
	ad = p
	ae = p
	goto e
A:
	aT = 0
	m.StepsLeft = b - 1
	bW = Fn3283(m, aT, D, h, o)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		be = D
		bf = E
		bg = aT
		goto c
	}
	F = bW
	goto B
C:
	if F != 0 {
		r = F
		k = E
		l = h
		n = i
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	G = *(*int32)(unsafe.Add(a, uint32(i+bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1432
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1433
	af = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = af
	b0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(b0)
	b1 = base.B2i32(G == af)
	if G == af {
		r = G
		k = b1
		l = h
		n = i
		goto a
	}
	H = G
	q = g + 4
	goto D
E:
	m.StepsLeft = b - 1
	b3 = Fn2466(m, q, H)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b4 = m.G1
	if b4 == aU {
		be = H
		bf = q
		bg = aU
		goto c
	}
	aV = b3
	goto F
G:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if aW != 0 {
		r = aW
		k = q
		l = h
		n = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = -2
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	bd = 1
	goto Q
H:
	I = j + 1
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	aY = base.B2i32(uint32(I) < uint32(aX))
	if uint32(I) < uint32(aX) {
		aN = aY
		aO = k
		j = I
		X = l
		Y = n
		goto v
	}
	aZ = aY
	a0 = I
	goto I
J:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ag != 0 {
		aI = J
		v = K
		f = ag
		w = L
		x = N
		y = O
		goto q
	}
	a1 = ag
	goto K
M:
	ah = s + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ba = base.B2i32(ah < a9)
	if ah < a9 {
		s = ah
		aB = ba
		aC = a3
		aD = a4
		S = a5
		T = a6
		U = a7
		V = a8
		goto l
	}
	bb = ba
	goto N
O:
	bc = bb
	goto P
R:
	m.G0 = g + 32
	m.StepsLeft = b
	return bd
}
func Fn3419(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, am, an, ao, ap, aq, o, ar, as, at, au, av, d, c, N, F int32
	var G, aw, ax, ay, az, aA, aB, aC, e, aD, aE, s, aF, O, P, f int32
	var t, Q, aG, aH, u, aI, R, aJ, aK, S, v, T, U, V, W, X int32
	var Y, H, g, aL, aM, w, aN, Z, h, x, aO, aP, y, aQ, aR, z int32
	var aS, aT, aa, aU, I, aV, aW, aX, aY, aZ, ab, ac, ad, a0, a1, A int32
	var a2, a3, ae, a4, af, B, a5, C, a6, a7, a8, a9, ba, bb, ag, ah int32
	var J, bc, bd, be, p, bf, bg, D, bh, bi, E, bj, bk, bl, K, bm int32
	var bn, bo, bp, bq, ai, aj, ak, al, br, bs, L, bt, bu, i, j, k int32
	var l, n, bv, bw, bx, by, bz, bA, q, bB, bC, bD int32
	_, _, _, _ = aW, aY, bn, bp
	r = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	c = l1
	N = r
	F = r
	G = r
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	e = r
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	s = N
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	O = s
	P = F
k:
	f = O
	t = P
	Q = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto m
	}
	u = Q
n:
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(e == R) != 0 {
		goto o
	}
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	V = f
	W = t
	X = u
r:
	Y = V
	H = W
	g = X
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	w = Y
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	h = w
	x = H
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	y = x
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	z = y
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	I = z
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	ac = I
E:
	ad = ac
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	A = ad
H:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
J:
	ae = A
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
M:
	af = h
	B = ae
N:
	a5 = m.G1
	if a5 != 0 {
		goto O
	}
	C = base.B2i32(d == 0)
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	J = C
R:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	p = J
b:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	D = d
W:
	bh = m.G1
	if bh == 0 {
		goto X
	}
	E = D
Y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
	K = p
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	aj = E
ac:
	ak = aj
	al = K
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	L = ak
af:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
c:
	m.StepsLeft = b
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ar
	c = av
	N = as
	F = at
	G = au
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = n
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	m.StepsLeft = b
	return
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto g
h:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	s = base.B2i32(aE <= 0)
	goto i
j:
	if s != 0 {
		Y = s
		H = F
		g = G
		goto s
	}
	O = c + 92
	P = 0
	goto k
m:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	u = aH
	goto n
o:
	m.StepsLeft = b - 1
	Fn2379(m, u)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		i = d
		j = f
		k = t
		l = u
		n = 0
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	S = f + 4
	v = t + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = base.B2i32(v < T)
	if v < T {
		f = S
		t = v
		Q = U
		goto l
	}
	V = S
	W = v
	X = U
	goto r
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = base.B2i32(aM == 0)
	goto u
v:
	if w != 0 {
		af = w
		B = H
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = Z
	x = base.B2i32(Z == 0)
	goto w
x:
	if x != 0 {
		ae = x
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, _consts[55]))
	y = base.B2i32(aP == 0)
	goto y
z:
	if y != 0 {
		ad = y
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, _consts[56]))
	z = aR
	goto A
B:
	m.StepsLeft = b - 1
	aT = m.T0[z].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aU = m.G1
	if aU == aa {
		i = d
		j = h
		k = z
		l = g
		n = aa
		goto a
	}
	I = aT
	goto C
D:
	aW = 28480488
	aX = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = aX - I
	aY = 28480524
	aZ = *(*int32)(unsafe.Add(a, _consts[58]))
	ab = aZ - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = ab
	ac = ab
	goto E
G:
	a1 = *(*int32)(unsafe.Add(a, _consts[59]))
	A = a1
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = d
		j = h
		k = A
		l = g
		n = 2
		goto a
	}
	goto J
L:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	goto M
O:
	C = af
	goto P
Q:
	if C != 0 {
		p = C
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(a7) <= uint32(c) {
		goto ah
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(a8) <= uint32(c) {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(ba)) {
		bb = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bb
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+552))
	ah = base.B2i32(ag == 0)
	if ag == 0 {
		p = ah
		goto b
	}
	J = ah
	goto R
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
S:
	m.StepsLeft = b - 1
	Fn2242(m, d, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = d
		j = J
		k = B
		l = g
		n = 3
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return
V:
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	D = base.B2i32(bg == 0)
	goto W
X:
	if D != 0 {
		ak = D
		al = p
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, _consts[56]))
	E = bi
	goto Y
Z:
	m.StepsLeft = b - 1
	bk = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = E
		j = p
		k = B
		l = g
		n = 4
		goto a
	}
	K = bk
	goto aa
ab:
	bn = 28480488
	bo = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bo - K
	bp = 28480524
	bq = *(*int32)(unsafe.Add(a, _consts[58]))
	ai = bq - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = ai
	aj = ai
	goto ac
ae:
	bs = *(*int32)(unsafe.Add(a, _consts[59]))
	L = bs
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = L
		j = al
		k = B
		l = g
		n = 5
		goto a
	}
	goto c
	goto c
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, i int32
	var j, e, c, aa, ab, ac, ad, aL, aM, aN, aO, aP, aQ, aR, k, aS int32
	var aT, ae, af, ag, ah, ai, z, aj, n, d, J, ak, aU, aV, al, aW int32
	var aX, o, p, aY, am, aZ, an, a0, a1, K, a2, ao, L, a3, a4, ap int32
	var a5, A, a6, a7, a8, aq, ar, N, q, r, a9, as, O, ba, at, bb int32
	var bc, bd, be, bf, bg, B, bh, C, D, bi, E, P, bj, au, Q, R int32
	var S, F, G, T, U, V, bk, bl, bm, W, X, av, aw, bn, Y, bo int32
	var bp, bq, br, bs, s, t, u, v, w, x, bt, bu, bv, bw, bx, by int32
	var g, bz, bA, bB int32
	var bC, Z, H, l, I, ax, y int64
	h = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	i = l0
	j = l1
	e = l2
	c = l3
	aa = h
	ab = h
	ac = h
	ad = h
	Z = 0
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	k = h
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	z = aa
	aj = h
	n = ab
	d = ac
	J = ad
	ak = h
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	o = z
	p = J
	l = Z
l:
	aY = m.G1
	if p != 0 {
		goto m
	}
	am = 1
n:
	if am != 0 {
		goto o
	}
	L = p
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	A = o
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	aq = n
	ar = L
t:
	N = A
	q = aq
	r = ar
	I = l
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	O = N
w:
	ba = m.G1
	if e != 0 {
		goto x
	}
	at = 1
y:
	if at != 0 {
		goto z
	}
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	B = O
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	G = e
	T = c
	U = B
	V = r
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	bm = m.G1
	if bm == 0 {
		goto b
	}
	W = G
	X = T
	av = U
	aw = V
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	Y = W
J:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bq = m.G1
	if bq == 0 {
		goto b
	}
c:
	br = m.G1
	if br == 0 {
		goto M
	}
b:
	bs = m.G1
	if bs == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 40
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	i = aD
	j = aE
	e = aF
	c = aG
	aa = aH
	ab = aK
	ac = aI
	ad = aJ
	Z = bC
	goto f
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = x
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 40
	m.StepsLeft = b
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto h
i:
	aT = m.G0
	ae = aT - 32
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ai = ag + ah + 8
	z = af
	aj = base.B2i32(uint32(af) < uint32(ai))
	n = ah
	d = ae
	J = ag
	ak = ai
	goto j
k:
	if aj == 0 {
		goto P
	}
	if z != 0 {
		goto Q
	}
	al = 64
R:
	H = base.I64_extend_i32_s(al)
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(H) < uint64(base.I64_extend_i32_u(ak)) {
		H = H << 1
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, _consts[60]))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aX
	p = aW
	l = H
	goto l
P:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aV
	q = n
	r = J
	I = Z
	goto u
Q:
	al = z
	goto R
m:
	am = aY
	goto n
o:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(k == an) != 0 {
		goto T
	}
	K = p
U:
	a2 = m.G1
	if K != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		goto c
	}
	L = K
	goto p
T:
	m.StepsLeft = b - 1
	a0 = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		s = e
		t = c
		u = o
		v = n
		w = p
		y = l
		x = 0
		goto a
	}
	K = a0
	goto U
V:
	ao = a2
	goto W
q:
	m.StepsLeft = b - 1
	a4 = Fn2254(m, o, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a5 = m.G1
	if a5 == ap {
		s = e
		t = c
		u = o
		v = n
		w = L
		y = l
		x = ap
		goto a
	}
	A = a4
	goto r
s:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(l)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+96))
	aq = a8
	ar = a7
	goto t
v:
	as = q + (N + r)
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	O = as
	goto w
x:
	at = ba
	goto y
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
Y:
	bd = m.G1
	if bd == 0 {
		goto b
	}
	goto A
X:
	m.StepsLeft = b - 1
	Fn3834(m, i, j, c, 1575)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		s = e
		t = c
		u = O
		v = q
		w = r
		y = I
		x = 2
		goto a
	}
	goto Y
B:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	B = bg
	goto C
D:
	if B != 0 {
		W = e
		X = c
		av = B
		aw = r
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = base.B2i32(D <= C)
	if D <= C {
		R = bi
		S = D
		F = C
		goto d
	}
	E = e + 4
	P = D
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if bj != 0 {
		goto aa
	}
	R = E
	S = P
	F = 1
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	G = d + 8
	T = R
	U = S
	V = F
	goto E
aa:
	au = E + 4
	Q = P - 1
	if Q != 0 {
		E = au
		P = Q
		goto Z
	}
	R = au
	S = Q
	F = C
	goto d
F:
	m.StepsLeft = b - 1
	Fn3834(m, i, j, G, 1576)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		s = G
		t = T
		u = U
		v = q
		w = V
		y = I
		x = 3
		goto a
	}
	goto G
I:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	Y = d + 8
	goto J
K:
	m.StepsLeft = b - 1
	Fn3834(m, i, j, Y, 1577)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = Y
		t = X
		u = av
		v = q
		w = aw
		y = I
		x = 4
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 7
	goto b
N:
	m.G0 = d + 32
	goto O
}
func Fn3843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bg, bh, bi, bj, bk, f, bl, bm, bn, bo, bp, bq, br, F, g int32
	var G, n, aj, ak, al, bs, bt, bu, bv, bw, bx, by, am, bz, bA, an int32
	var H, l, bB, ao, ap, aq, r, ar, as, x, bC, e, at, I, au, av int32
	var aw, i, J, ax, ay, az, K, aA, s, aB, y, aC, L, aD, aE, N int32
	var z, aF, aG, aH, aI, aJ, aK, bD, aL, j, bE, t, A, aM, O, aN int32
	var u, bF, aO, aP, P, Q, bG, aQ, bH, bI, aR, bJ, aS, R, S, aT int32
	var bK, T, aU, bL, bM, c, aV, bN, bO, bP, v, w, U, B, bQ, V int32
	var W, bR, bS, aW, aX, o, X, C, aY, bT, aZ, a0, bU, bV, bW, a1 int32
	var D, a2, a3, Y, Z, a4, bX, aa, a5, ab, k, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, a6, ac, ad, b6, ae, b7, b8, b9, ca, cb, cc, cd, ce int32
	var h, cf, cg, ch int32
	var af, ci, cj, ck, a7, a8, a9, cl, ag, ba, bb, cm, bc, bd, p, E int64
	var cn, d, ah, be, bf, ai int64
	q = 0
	af = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	F = l0
	g = l1
	G = l2
	n = l3
	aj = q
	a7 = af
	ak = q
	al = q
	a8 = af
	a9 = af
h:
	bs = m.G1
	if bs == 2 {
		goto i
	}
	am = q
j:
	bz = m.G1
	if bz == 0 {
		goto k
	}
	H = aj
	l = ak
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	ap = H
	aq = al
	ag = a8
n:
	r = F
	ar = ap
	as = q
	ba = a7
	x = aq
	bb = a9
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto p
	}
	O = ar
	aN = as
	p = ba
	u = x
	E = bb
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	P = r
	Q = O
s:
	bG = m.G1
	aQ = 0
	if base.B2i32(bG == aQ)|base.B2i32(am == aQ) != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto b
	}
	aR = P
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 52
	bk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cj = *(*int64)(unsafe.Add(a, uint32(f)+36))
	ck = *(*int64)(unsafe.Add(a, uint32(f)+44))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = bl
	g = br
	G = bm
	n = bn
	aj = bo
	a7 = ci
	ak = bp
	al = bq
	a8 = cj
	a9 = ck
	goto h
z:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 52
	m.StepsLeft = b
	return
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	am = by
	goto j
k:
	bA = m.G0
	an = bA - 16
	m.G0 = an
	H = base.B2i32(n <= 0)
	l = an
	goto l
m:
	if H != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	cl = int64(*(*int32)(unsafe.Add(a, uint32(ao)+16)))
	ap = ao
	aq = 0
	ag = cl
	goto n
p:
	e = G + x
	at = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	I = at & 255
	if 0 <= at {
		t = I
		A = 1
		goto c
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	av = au & 255
	if 0 <= au {
		goto A
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aw {
		goto B
	}
	i = l + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= J {
		goto C
	}
	ax = 255
	ay = J & ax
	az = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	K = az & ax
	if 0 <= az {
		goto D
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	s = (aA&127 | ay<<14) & 2080895
	if 0 <= aA {
		goto E
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	y = (K<<14 | aB&127) & 2080895
	if 0 <= aB {
		goto F
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	L = aC | s<<14
	aD = base.I32_extend8_s(aC)
	if 0 <= aD {
		goto G
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	N = aE&255 | y<<14
	z = y | s<<7
	if 0 <= aE {
		goto H
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	aG = aF&255 | L<<14
	if 0 <= aF {
		goto I
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	aJ = aI&255 | N<<14
	aK = aG & 2080895
	if 0 <= aI {
		goto J
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aL = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aJ<<8&532709120|(bD|aK<<(uint(aL)%32))) | base.I64_extend_i32_u(int32(uint32(aD)>>3)&aL|z<<4)<<32
	j = 9
a:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = bE & 2147483647
	A = j
c:
	cm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bc = cm + base.I64_extend_i32_u(t)
	bd = bc - 2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bd
	aM = A + x
	O = t
	aN = base.B2i32(n < aM)
	p = bd
	u = aM
	E = bc
	goto q
A:
	t = av | I<<7&16256
	A = 2
	goto c
B:
	t = aw | (I<<14&2080768 | av<<7&16256)
	A = 3
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(J) & 255
	j = 1
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ay<<7&16256 | K)
	j = 2
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(s | K<<7&16256)
	j = 3
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(y | s<<7)
	j = 4
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(L|y<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	j = 5
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
	j = 6
	goto a
I:
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aG&-266354561|N<<(uint(aH)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>11))<<32
	j = aH
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aJ&-266354561|aK<<7) | base.I64_extend_i32_u(int32(uint32(z)>>4))<<32
	j = 8
	goto a
r:
	if aN != 0 {
		goto d
	}
	if uint32(O) < 2 {
		goto d
	}
	if p < ag {
		aR = r
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 267
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	P = aP
	Q = aO
	goto s
t:
	m.StepsLeft = b - 1
	Fn3714(m, Q, 25372177, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto z
	}
	goto u
w:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if R <= 0 {
		ae = R
		ai = p
		goto e
	}
	S = aS + 4
	aT = R
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.I32_wrap_i64(p) != bK {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	c = bL + bM
	cn = *(*int64)(unsafe.Add(a, uint32(g)+16))
	d = E - cn
	if uint64(d) <= 127 {
		goto M
	}
	if uint64(d) <= 16383 {
		goto N
	}
	if uint64(d) <= 72057594037927935 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	ab = base.I32_wrap_i64(d)
	k = 128
	bY = int32(uint32(ab)>>8) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bY)
	bZ = int32(uint32(ab)>>15) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bZ)
	b0 = int32(uint32(ab)>>22) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(b0)
	b1 = base.I32_wrap_i64(int64(uint64(d)>>29)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b1)
	b2 = base.I32_wrap_i64(int64(uint64(d)>>36)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(b2)
	b3 = base.I32_wrap_i64(int64(uint64(d)>>43)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b3)
	b4 = base.I32_wrap_i64(int64(uint64(d)>>50)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b4)
	b5 = base.I32_wrap_i64(int64(uint64(d)>>57)) | k
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b5)
	a6 = 9
P:
	ac = a6
f:
	bf = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b6 + ac
	ae = ad
	ai = bf
e:
	b7 = base.B2i32(u < n)
	if u < n {
		r = aR
		ar = b7
		as = ae
		ba = ai
		x = u
		bb = E
		goto o
	}
	goto b
L:
	T = aT - 1
	if T != 0 {
		S = S + 4
		aT = T
		goto K
	}
	ae = T
	ai = p
	goto e
M:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	ac = 1
	goto f
N:
	aV = base.I32_wrap_i64(d)
	bN = aV & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bN)
	bO = int32(uint32(aV)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bO)
	ac = 2
	goto f
O:
	bP = m.G0
	v = bP - 16
	ah = d
	w = 1
	U = v + 3
	B = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = base.I32_wrap_i64(ah) | 128
	*(*uint8)(unsafe.Add(a, uint32(B+(v+6)))) = uint8(bQ)
	V = 1
	W = B + V
	be = int64(uint64(ah) >> 7)
	if be != 0 {
		ah = be
		w = w + V
		U = U + V
		B = W
		goto Q
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	bS = bR & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(bS)
	aW = w & 3
	aX = 0
	if 4 <= uint32(w) {
		goto R
	}
	a2 = B
	a3 = aX
S:
	Y = c + a3
	Z = v + 6 + a2
	a4 = aW
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bX)
	aa = 1
	a5 = a4 - aa
	if a5 != 0 {
		Y = Y + aa
		Z = Z - aa
		a4 = a5
		goto T
	}
U:
	a6 = W
	goto P
R:
	o = U
	X = aX
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = c + X
	aY = 3
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o+aY))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bT)
	aZ = 1
	a0 = 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(o+a0))))
	*(*uint8)(unsafe.Add(a, uint32(C+aZ))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(C+a0))) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(C+aY))) = uint8(bW)
	a1 = 4
	D = X + a1
	if w&-4 != D {
		o = o - a1
		X = D
		goto V
	}
	if aW == 0 {
		goto U
	}
	a2 = D ^ -1 + W
	a3 = D
	goto S
x:
	m.G0 = l + 16
	goto y
}
func Fn3982(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, b, d, P int32
	var Q, R, S, aF, aG, aH, aI, aJ, aK, aL, l, aM, T, z, U, aN int32
	var A, V, aO, aP, W, X, n, g, h, o, aQ, p, aR, Y, aS, Z int32
	var aT, aU, k, aV, q, r, B, aW, aa, aX, ab, aY, aZ, s, t, u int32
	var a0, a1, ac, a2, C, a3, ad, ae, af, a4, ag, D, ah, a5, v, w int32
	var a6, e, ai, a7, aj, E, ak, x, F, al, am, an, a8, ao, a9, ba int32
	var bb, bc, bd, ap, be, bf, G, aq, bg, bh, bi, bj, bk, bl, bm, ar int32
	var bn, bo, y, bp, H, I, bq, as, br, bs, bt, bu, bv, bw, bx, by int32
	var at, bz, bA, bB, bC, bD, J, K, L, N, O, bE, bF, bG, bH, bI int32
	var bJ, i, bK, bL, bM int32
	j = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	b = l0
	d = l1
	P = j
	Q = j
	R = j
	S = j
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	l = j
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	n = P
	g = Q
	h = R
	o = S
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	p = n
n:
	aR = m.G1
	if p != 0 {
		goto o
	}
	Y = 1
p:
	if Y != 0 {
		goto q
	}
	aa = g
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	s = p
	t = aa
	u = h
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	C = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
x:
	ad = s
	ae = t
	af = C
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	ag = ad
	D = ae
	ah = af
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	F = d
	al = ag
	am = D
	an = ah
C:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	m.StepsLeft = c
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = az
	d = aE
	P = aA
	Q = aC
	R = aB
	S = aD
	goto h
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = O
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	m.StepsLeft = c
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = aL
	goto j
k:
	T = b & 3
	if b == 0 {
		goto a
	}
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z&31 != 26 {
		goto a
	}
	if z&127002 == 53274 {
		goto a
	}
	if z&131072 != 0 {
		goto G
	}
	U = 1610612736
H:
	A = U
I:
	V = 66584576
	if A&V != V {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+16))))
	W = aP - 12
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	n = base.B2i32(d <= int32(uint32(W)>>2))
	g = X & 8192
	h = X
	o = T
	goto l
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = aN
	goto I
G:
	U = 1879048193
	goto H
J:
	W = int32(uint32(A)>>17) & 508
	goto K
m:
	if n != 0 {
		ag = n
		D = g
		ah = h
		goto A
	}
	p = base.B2i32(g == 0)
	goto n
o:
	Y = aR
	goto p
q:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(l == Z) != 0 {
		goto L
	}
	k = g
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	aa = k
	goto r
L:
	m.StepsLeft = c - 1
	aT = Fn5699(m, d, 4)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		J = d
		K = p
		L = g
		N = h
		O = 0
		goto b
	}
	k = aT
	goto M
N:
	q = int32(uint32(h)>>15) & 127
	if q == 0 {
		B = h
		goto c
	}
	r = q << 2
	if r == 0 {
		B = r
		goto c
	}
	base.MemoryCopy(m, k, b+12, r)
	B = r
c:
	if b == 0 {
		goto d
	}
	if o != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW & -4169729
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	ad = q
	ae = k
	af = B
	goto y
s:
	ab = b + 20
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = ab
	t = aZ
	u = aY
	goto t
u:
	m.StepsLeft = c - 1
	a1 = Fn5798(m, u, d, 4, t)
	a = m.M
	c = m.StepsLeft
	ac = 1
	a2 = m.G1
	if a2 == ac {
		J = d
		K = s
		L = t
		N = u
		O = ac
		goto b
	}
	C = a1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	m.StepsLeft = c
	return
B:
	if D == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
Q:
	F = e
	al = w
	am = a6
	an = v
	goto C
O:
	v = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = base.B2i32(w < d)
	if w < d {
		goto R
	}
	e = d
S:
	if 1073741824 <= uint32(e) {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e == 0 {
		goto e
	}
	aj = e << 2
	if aj == 0 {
		goto e
	}
	base.MemoryCopy(m, v, ai, aj)
e:
	m.StepsLeft = c - 1
	Fn5800(m, ai, a7<<2)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if b == 0 {
		x = E
		goto f
	}
	if o != 0 {
		x = E
		goto f
	}
	ak = E | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	x = ak
f:
	if x&8192 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	goto P
R:
	e = w
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = x&-4161537 | e<<15
	m.StepsLeft = c
	return
D:
	ao = 0
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	G = 4
	aq = ao
V:
	bg = m.G1
	if bg == 2 {
		goto W
	}
	ar = ao
X:
	bn = m.G1
	if bn == 0 {
		goto Y
	}
	H = G
	I = aq
Z:
	bq = m.G1
	as = 0
	if base.B2i32(bq == as)|base.B2i32(ar == as) != 0 {
		goto aa
	}
ab:
	bs = m.G1
	if bs == 0 {
		goto ac
	}
ad:
	bC = m.G1
	if bC == 1 {
		J = F
		K = al
		L = am
		N = an
		O = 2
		goto b
	}
	goto E
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = be
	aq = bf
	goto V
ae:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = I
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto ad
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ar = bm
	goto X
Y:
	bo = m.G0
	y = bo - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y))) = G
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = F
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bp
	I = y
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn5036(m, H, 25349837, I)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4092(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var n, aQ, aq, P, o, p, aR, q, r, cm, cn, co, cp, cq, cr, cs int32
	var h, ct, cu, ar, aS, cv, as, aT, cw, cx, Q, R, cy, cz, at, aU int32
	var cA, aV, cB, cC, S, aW, aX, aY, cD, aZ, a0, au, T, cE, a1, U int32
	var cF, cG, cH, cI, cJ, s, cK, cL, cM, cN, cO, cP, V, av, aw, ax int32
	var ay, a2, cQ, cR, cS, cT, cU, cV, cW, a3, cX, cY, az, cZ, a4, c0 int32
	var c1, a5, c2, c3, c4, c5, c6, c7, c8, t, c9, da, db, a6, dc, aA int32
	var dd, a7, a8, W, de, df, I, i, dg, a9, dh, X, di, dj, dk, dl int32
	var dm, u, dn, do, dp, dq, dr, ds, v, Y, Z, ba, bb, bc, dt, du int32
	var dv, dw, dx, dy, dz, aB, dA, dB, aa, bd, be, dC, dD, dE, ab, J int32
	var aC, dF, bf, bg, dG, dH, f, dI, dJ, bh, w, aD, ac, aE, dK, bi int32
	var bj, bk, bl, dL, bm, bn, bo, bp, bq, dM, br, dN, dO, bs, bt, bu int32
	var bv, bw, dP, dQ, dR, dS, dT, dU, x, dV, dW, dX, bx, by, dY, aF int32
	var dZ, aG, d0, bz, K, d1, aH, d2, d3, d4, d5, d6, y, d7, d8, d9 int32
	var ea, eb, ec, aI, ad, ae, af, bA, bB, ed, ee, ef, eg, eh, ei, ej int32
	var aJ, ek, el, aK, bC, em, en, eo, ag, ah, aL, ep, bD, bE, eq, er int32
	var g, es, et, bF, ai, aj, aM, eu, bG, bH, bI, ev, bJ, bK, bL, bM int32
	var ew, bN, ex, ey, bO, bP, bQ, bR, ez, eA, eB, eC, eD, eE, z, eF int32
	var eG, eH, bS, eI, L, eJ, bT, bU, ak, al, eK, eL, eM, aN, eN, bV int32
	var bW, j, bX, eO, bY, bZ, b0, N, am, b1, k, b2, O, eP, an, eQ int32
	var eR, eS, b3, b4, eT, l, aO, eU, eV, eW, aP, eX, eY, ao, b5, eZ int32
	var e0, e1, b6, b7, e2, ap, e3, A, B, C, D, E, F, G, H, e4 int32
	var e5, e6, e7, e8, e9, e, fa, fb, fc int32
	c = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	n = l0
	aQ = c
	aq = c
	P = c
	o = c
	p = c
	aR = c
	q = c
	r = c
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	h = c
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	Q = aQ
	R = aR
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	au = Q
	T = aq
q:
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(h == a1) != 0 {
		goto r
	}
	aA = P
s:
	dd = m.G1
	if dd == 0 {
		ap = aA
		goto b
	}
	a7 = au
	a8 = T
	W = aA
t:
	de = m.G1
	if de == 0 {
		goto u
	}
	I = a7
	i = a8
v:
	dg = m.G1
	if I != 0 {
		goto w
	}
	a9 = 1
x:
	if a9 != 0 {
		goto y
	}
	aG = W
z:
	d0 = m.G1
	if d0 == 0 {
		goto A
	}
	K = I
B:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	L = aG
D:
	eJ = m.G1
	if eJ == 0 {
		goto E
	}
	ak = i
	al = p
F:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	aN = K
H:
	eN = m.G1
	if eN == 0 {
		goto I
	}
J:
	bV = aN
	bW = ak
	j = L
	bX = al
K:
	eO = m.G1
	if eO == 0 {
		goto L
	}
	bZ = bW
	b0 = bX
	N = q
	am = r
M:
	b1 = bV
	k = bZ
	b2 = o
	O = b0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto O
	}
	l = b1
	aO = b2
P:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	aP = aO
R:
	eX = m.G1
	eY = m.G1
	if eY != 0 {
		goto S
	}
	ao = aP & -3
T:
	if ao != 0 {
		goto U
	}
	b5 = 1
V:
	if b5 != 0 {
		goto W
	}
	b7 = l
X:
	e2 = m.G1
	if e2 == 0 {
		goto Y
	}
	ap = j
b:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 36
	cc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = cd
	aQ = cl
	aq = ce
	P = cf
	o = cg
	p = ch
	aR = ci
	q = cj
	r = ck
	goto k
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = H
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	m.StepsLeft = b
	return 0
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto m
n:
	cu = m.G0
	ar = 16
	aS = cu - ar
	m.G0 = aS
	cv = m.G0
	as = cv - ar
	m.G0 = as
	m.StepsLeft = b - 1
	aT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aT
	cw = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	cx = Fn10781(m, cw)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + ar
	Q = base.B2i32(cx != 0)
	R = aS
	goto o
p:
	if Q != 0 {
		a7 = Q
		a8 = aq
		W = P
		goto t
	}
	cz = m.G0
	at = cz - 16
	m.G0 = at
	m.StepsLeft = b - 1
	aU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aU
	cA = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	aV = Fn10805(m, cA)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto aa
	}
	S = 0
ab:
	m.G0 = at + 16
	aW = 0
	aX = base.B2i32(S&1 == aW)
	if aX == aW {
		goto ac
	}
	m.StepsLeft = b - 1
	cD = Fn9954(m, S)
	a = m.M
	b = m.StepsLeft
	aZ = aX
	a0 = cD
ad:
	au = aZ
	T = a0
	goto q
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+32)))
	S = cC
	goto ab
ac:
	aY = S << 8
	aZ = aY
	a0 = aY | 14
	goto ad
r:
	U = 0
	cF = m.G1
	if cF == 2 {
		goto ae
	}
	V = n
	av = T
	aw = U
	ax = U
	ay = 1908
	a2 = U
af:
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	a3 = U
ah:
	cX = m.G1
	if cX == 0 {
		goto ai
	}
	az = a2
aj:
	cZ = m.G1
	a4 = 0
	if base.B2i32(cZ == a4)|base.B2i32(a3 == a4) != 0 {
		goto ak
	}
	a5 = V
al:
	c2 = m.G1
	if c2 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dc = m.G1
	if dc == 1 {
		A = au
		B = T
		C = P
		D = o
		E = p
		F = q
		G = r
		H = 0
		goto a
	}
	aA = a6
	goto s
ae:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	V = cK
	av = cL
	aw = cM
	ax = cN
	ay = cO
	a2 = cP
	goto af
an:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = az
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	a6 = 0
	goto e
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a3 = cW
	goto ah
ai:
	m.StepsLeft = b - 1
	cY = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	az = cY
	goto aj
ak:
	m.StepsLeft = b - 1
	c0 = Fn4870(m, V, av, aw, ax, ay, az)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto an
	}
	a5 = c0
	goto al
am:
	a6 = a5
	goto e
u:
	df = *(*int32)(unsafe.Add(a, _consts[61]))
	I = 0
	i = df
	goto v
w:
	a9 = dg
	goto x
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 1) != 0 {
		goto ao
	}
	aF = W
ap:
	dZ = m.G1
	if dZ == 0 {
		bV = I
		bW = i
		j = aF
		bX = p
		goto K
	}
	aG = aF
	goto z
ao:
	X = 0
	di = m.G1
	if di == 2 {
		goto aq
	}
	v = i
	Y = 8199
	Z = 24
	ba = X
	bb = X
	bc = X
ar:
	dt = m.G1
	if dt == 2 {
		goto as
	}
	aB = X
at:
	dA = m.G1
	if dA == 0 {
		goto au
	}
	ab = ba
	J = bb
	aC = bc
av:
	dF = m.G1
	bf = 0
	if base.B2i32(dF == bf)|base.B2i32(aB == bf) != 0 {
		goto aw
	}
	f = Z
ax:
	dI = m.G1
	dJ = m.G1
	if dJ != 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if f&3 != 0 {
		aD = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w&31 != 26 {
		aD = w
		goto c
	}
	if w&127002 == 53274 {
		aD = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w & -131078
	bj = w
	bk = bh
	bl = J
az:
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bm = bj
	bn = bk
	bo = bl
	bp = base.B2i32(dL&64 == 0)
aA:
	if bp != 0 {
		goto aB
	}
	bq = 1
aC:
	if bq != 0 {
		goto aD
	}
aE:
	dO = m.G1
	if dO == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = 1
	dY = m.G1
	if dY == by {
		A = I
		B = i
		C = W
		D = o
		E = p
		F = q
		G = r
		H = by
		goto a
	}
	aF = bx
	goto ap
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 24
	dm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	do = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = dn
	Y = ds
	Z = do
	ba = dp
	bb = dq
	bc = dr
	goto ar
g:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bw
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aC
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	bx = 0
	goto f
as:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aB = dz
	goto at
au:
	dB = m.G0
	aa = dB - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	bd = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bd
	be = 12
	dC = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+be)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+328)))
	ab = aa
	J = dE
	aC = aa + be
	goto av
aw:
	bg = 1
	m.StepsLeft = b - 1
	dG = Fn5599(m, J, v, Y, bg, Z, aC)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bg {
		bs = v
		bt = Y
		bu = Z
		bv = J
		bw = 0
		goto g
	}
	f = dG
	goto ax
ay:
	bm = v
	bn = Y
	bo = J
	bp = v
	goto aA
c:
	ac = int32(uint32(bh-12) >> 2)
	aE = 127
	dK = base.B2i32(uint32(ac) < uint32(aE))
	if uint32(ac) < uint32(aE) {
		goto aG
	}
	bi = aE
aH:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bi<<19 | 1610612736
	bj = aD
	bk = ac
	bl = dK
	goto az
aG:
	bi = ac
	goto aH
aB:
	bq = dI
	goto aC
aD:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aB == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn5600(m, f)
	a = m.M
	b = m.StepsLeft
	br = 1
	dN = m.G1
	if dN == br {
		bs = bm
		bt = bn
		bu = f
		bv = bo
		bw = br
		goto g
	}
	goto aJ
aF:
	m.G0 = ab + 16
	bx = f
	goto f
A:
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bz
	K = bz
	goto B
C:
	aH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aK
	}
	aI = K
	ad = i
	ae = 7
	af = 24
	bA = aH
	bB = aH
aL:
	ed = m.G1
	if ed == 2 {
		goto aM
	}
	aJ = aH
aN:
	ek = m.G1
	if ek == 0 {
		goto aO
	}
	ag = aI
	ah = bA
	aL = bB
aP:
	ep = m.G1
	bD = 0
	if base.B2i32(ep == bD)|base.B2i32(aJ == bD) != 0 {
		goto aQ
	}
	g = ag
aR:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto aS
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if g&3 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai&31 != 26 {
		goto d
	}
	if ai&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai & -131078
	bH = ai
	bI = bF
aT:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bJ = bH
	bK = bI
	bL = base.B2i32(ev&64 == 0)
aU:
	if bL != 0 {
		goto aV
	}
	bM = 1
aW:
	if bM != 0 {
		goto aX
	}
aY:
	ey = m.G1
	if ey == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eI = m.G1
	if eI == 1 {
		A = K
		B = i
		C = aG
		D = o
		E = p
		F = q
		G = r
		H = 2
		goto a
	}
	L = bS
	goto D
aK:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = d7
	ad = ec
	ae = d8
	af = d9
	bA = ea
	bB = eb
	goto aL
i:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bR
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aL
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	bS = 0
	goto h
aM:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aJ = ej
	goto aN
aO:
	el = m.G0
	aK = el - 16
	m.G0 = aK
	bC = 12
	em = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	en = *(*int32)(unsafe.Add(a, uint32(em+bC)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+328)))
	ag = eo
	ah = aK
	aL = aK + bC
	goto aP
aQ:
	bE = 1
	m.StepsLeft = b - 1
	eq = Fn5599(m, ag, ad, ae, bE, af, aL)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bE {
		bO = ag
		bP = ae
		bQ = af
		bR = 0
		goto i
	}
	g = eq
	goto aR
aS:
	bJ = ae
	bK = af
	bL = ad
	goto aU
d:
	aj = int32(uint32(bF-12) >> 2)
	aM = 127
	eu = base.B2i32(uint32(aj) < uint32(aM))
	if uint32(aj) < uint32(aM) {
		goto a0
	}
	bG = aM
a1:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bG<<19 | 1610612736
	bH = eu
	bI = aj
	goto aT
a0:
	bG = aj
	goto a1
aV:
	bM = es
	goto aW
aX:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aJ == 1) != 0 {
		goto a2
	}
a3:
	goto aY
a2:
	m.StepsLeft = b - 1
	Fn5600(m, g)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ex = m.G1
	if ex == bN {
		bO = g
		bP = bJ
		bQ = bK
		bR = bN
		goto i
	}
	goto a3
aZ:
	m.G0 = ah + 16
	bS = g
	goto h
E:
	bT = L + 20
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = L + 12
	*(*int64)(unsafe.Add(a, uint32(bU))) = 0
	ak = bT
	al = bU
	goto F
G:
	m.StepsLeft = b - 1
	eL = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		A = K
		B = ak
		C = L
		D = o
		E = al
		F = q
		G = r
		H = 3
		goto a
	}
	aN = eL
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN
	goto J
L:
	bY = 0
	bZ = bY
	b0 = bY
	N = n + 12
	am = n + 20
	goto M
O:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&8192 == 0 {
		goto a4
	}
	eS = base.B2i32(uint32(int32(uint32(an)>>15)&127) <= uint32(k))
	if uint32(int32(uint32(an)>>15)&127) <= uint32(k) {
		ap = j
		goto b
	}
	b3 = N
	b4 = eS
a5:
	eT = *(*int32)(unsafe.Add(a, uint32(b3+O)))
	l = eT
	aO = b4
	goto P
a4:
	eQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if eQ <= k {
		ap = j
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	b3 = eR
	b4 = an
	goto a5
Q:
	m.StepsLeft = b - 1
	eV = Fn11033(m, l)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		A = l
		B = k
		C = j
		D = aO
		E = O
		F = N
		G = am
		H = 4
		goto a
	}
	aP = eV
	goto R
S:
	ao = aP
	goto T
U:
	b5 = eX
	goto V
W:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 5) != 0 {
		goto a6
	}
	b6 = l
a7:
	b7 = b6
	goto X
a6:
	m.StepsLeft = b - 1
	e0 = Fn3984(m, j, l)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		A = l
		B = k
		C = j
		D = ao
		E = O
		F = N
		G = am
		H = 5
		goto a
	}
	b6 = e0
	goto a7
Y:
	b1 = b7
	k = k + 1
	b2 = ao
	O = O + 4
	goto N
Z:
	m.G0 = R + 16
	m.StepsLeft = b
	return ap
}
func Fn4138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP, I, h int32
	var p, aE, aF, aG, aH, bQ, bR, bS, bT, bU, bV, bW, i, bX, bY, aI int32
	var aJ, aK, bZ, aL, J, aM, q, P, j, b0, an, Q, b1, aN, ao, k int32
	var K, L, b2, b3, R, r, b4, aO, b5, aP, S, b6, b7, b8, b9, ca int32
	var s, cb, cc, cd, ce, cf, cg, t, T, U, aQ, aR, aS, ch, ci, cj int32
	var ck, cl, cm, cn, ap, co, cp, V, aT, aU, cq, cr, cs, W, N, aq int32
	var ct, aV, aW, cu, cv, e, cw, cx, aX, u, ar, X, as, cy, aY, aZ int32
	var a0, a1, cz, a2, a3, a4, a5, a6, cA, a7, cB, cC, a8, a9, ba, bb int32
	var bc, cD, cE, cF, cG, cH, cI, v, cJ, cK, cL, bd, cM, at, cN, au int32
	var cO, be, Y, cP, av, cQ, cR, cS, cT, cU, w, cV, cW, cX, cY, cZ int32
	var c0, aw, Z, aa, ab, bf, bg, c1, c2, c3, c4, c5, c6, c7, ax, c8 int32
	var c9, ay, bh, da, db, dc, ac, ad, az, dd, bi, bj, de, df, f, dg int32
	var dh, bk, ae, af, aA, di, bl, bm, bn, dj, bo, bp, bq, br, dk, bs int32
	var dl, dm, bt, bu, bv, bw, dn, do, dp, dq, dr, ds, x, dt, du, dv int32
	var bx, by, dw, y, dx, bz, bA, ag, ah, dy, dz, dA, aB, dB, l, z int32
	var c, bB, dC, dD, bC, dE, ai, O, dF, dG, dH, d, dI, aj, dJ, aC int32
	var ak, dK, dL, dM, al, bD, am, dN, aD, dO, A, dP, B, C, D, E int32
	var F, G, H, dQ, dR, dS, dT, dU, dV, n, dW, dX, dY int32
	o = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	I = l0
	h = l1
	p = l2
	aE = o
	aF = o
	aG = o
	aH = o
k:
	bQ = m.G1
	if bQ == 2 {
		goto l
	}
	i = o
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	J = aE
	aM = o
	q = aF
	P = aG
	j = aH
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	ao = h
	k = p
	K = J
	L = q
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	R = I
	r = ao
s:
	b4 = m.G1
	if R != 0 {
		goto t
	}
	aO = 1
u:
	if aO != 0 {
		goto v
	}
	au = K
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	Y = R
y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	y = au
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	ag = Y
	ah = r
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	aB = k
E:
	dB = m.G1
	if dB == 0 {
		goto F
	}
	l = ag
	z = ah
	c = aB
	bB = y
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	ai = bB
	O = L
I:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	d = ai
K:
	dI = m.G1
	if dI != 0 {
		goto L
	}
	aj = base.B2i32(c <= 0)
M:
	dJ = m.G1
	if dJ == 0 {
		goto N
	}
	ak = O
O:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	bD = ak
S:
	am = bD
c:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	A = d
b:
	dP = m.G1
	if dP == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 28
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	I = bJ
	h = bK
	p = bL
	aE = bM
	aF = bN
	aG = bP
	aH = bO
	goto k
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = H
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = P
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 28
	m.StepsLeft = b
	return 0
l:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	i = bW
	goto m
n:
	bY = m.G0
	aI = bY - 16
	m.G0 = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = aJ & 8192
	if aK != 0 {
		goto W
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aL = bZ
X:
	J = 2
	aM = base.B2i32(p < 0)
	q = aL
	P = aI
	j = aK
	goto o
W:
	aL = int32(uint32(aJ)>>15) & 127
	goto X
p:
	if aM != 0 {
		A = J
		goto b
	}
	if h < 0-q {
		A = J
		goto b
	}
	if h < 0 {
		goto Y
	}
	if q < h {
		A = J
		goto b
	}
	an = h
Z:
	Q = q - an
	b1 = base.B2i32(p < Q)
	if p < Q {
		goto aa
	}
	aN = Q
ab:
	ao = an
	k = aN
	K = Q
	L = b1
	goto q
Y:
	an = h + q
	goto Z
aa:
	aN = p
	goto ab
r:
	if k != 0 {
		l = I
		z = ao
		c = k
		bB = K
		goto G
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	R = 0
	r = b3
	goto s
t:
	aO = b4
	goto u
v:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(i == aP) != 0 {
		goto ac
	}
	at = K
ad:
	cN = m.G1
	if cN == 0 {
		A = at
		goto b
	}
	au = at
	goto w
ac:
	S = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	t = r
	T = 8199
	U = 24
	aQ = S
	aR = S
	aS = S
af:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	ap = S
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	W = aQ
	N = aR
	aq = aS
aj:
	ct = m.G1
	aV = 0
	if base.B2i32(ct == aV)|base.B2i32(ap == aV) != 0 {
		goto ak
	}
	e = U
al:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto am
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if e&3 != 0 {
		ar = t
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u&31 != 26 {
		ar = u
		goto d
	}
	if u&127002 == 53274 {
		ar = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u & -131078
	aZ = u
	a0 = aX
	a1 = N
an:
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	a2 = aZ
	a3 = a0
	a4 = a1
	a5 = base.B2i32(cz&64 == 0)
ao:
	if a5 != 0 {
		goto ap
	}
	a6 = 1
aq:
	if a6 != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		B = R
		C = r
		D = k
		E = K
		F = L
		G = j
		H = 0
		goto a
	}
	at = bd
	goto ad
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = cb
	T = cg
	U = cc
	aQ = cd
	aR = ce
	aS = cf
	goto af
g:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bc
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aq
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	bd = 0
	goto f
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ap = cn
	goto ah
ai:
	cp = m.G0
	V = cp - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aT
	aU = 12
	cq = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aU)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	W = V
	N = cs
	aq = V + aU
	goto aj
ak:
	aW = 1
	m.StepsLeft = b - 1
	cu = Fn5599(m, N, t, T, aW, U, aq)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == aW {
		a8 = t
		a9 = T
		ba = U
		bb = N
		bc = 0
		goto g
	}
	e = cu
	goto al
am:
	a2 = t
	a3 = T
	a4 = N
	a5 = t
	goto ao
d:
	X = int32(uint32(aX-12) >> 2)
	as = 127
	cy = base.B2i32(uint32(X) < uint32(as))
	if uint32(X) < uint32(as) {
		goto au
	}
	aY = as
av:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aY<<19 | 1610612736
	aZ = ar
	a0 = X
	a1 = cy
	goto an
au:
	aY = X
	goto av
ap:
	a6 = cw
	goto aq
ar:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ap == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn5600(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cB = m.G1
	if cB == a7 {
		a8 = a2
		a9 = a3
		ba = e
		bb = a4
		bc = a7
		goto g
	}
	goto ax
at:
	m.G0 = W + 16
	bd = e
	goto f
x:
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = be
	Y = be
	goto y
z:
	av = 0
	cQ = m.G1
	if cQ == 2 {
		goto ay
	}
	aw = Y
	Z = r
	aa = 7
	ab = 24
	bf = av
	bg = av
az:
	c1 = m.G1
	if c1 == 2 {
		goto aA
	}
	ax = av
aB:
	c8 = m.G1
	if c8 == 0 {
		goto aC
	}
	ac = aw
	ad = bf
	az = bg
aD:
	dd = m.G1
	bi = 0
	if base.B2i32(dd == bi)|base.B2i32(ax == bi) != 0 {
		goto aE
	}
	f = ac
aF:
	dg = m.G1
	dh = m.G1
	if dh != 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if f&3 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&31 != 26 {
		goto e
	}
	if ae&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae & -131078
	bm = ae
	bn = bk
aH:
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bo = bm
	bp = bn
	bq = base.B2i32(dj&64 == 0)
aI:
	if bq != 0 {
		goto aJ
	}
	br = 1
aK:
	if br != 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = 1
	dw = m.G1
	if dw == by {
		B = Y
		C = r
		D = k
		E = au
		F = L
		G = j
		H = by
		goto a
	}
	y = bx
	goto A
ay:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aw = cV
	Z = c0
	aa = cW
	ab = cX
	bf = cY
	bg = cZ
	goto az
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bw
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = az
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
	bx = 0
	goto h
aA:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	ax = c7
	goto aB
aC:
	c9 = m.G0
	ay = c9 - 16
	m.G0 = ay
	bh = 12
	da = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	db = *(*int32)(unsafe.Add(a, uint32(da+bh)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+328)))
	ac = dc
	ad = ay
	az = ay + bh
	goto aD
aE:
	bj = 1
	m.StepsLeft = b - 1
	de = Fn5599(m, ac, Z, aa, bj, ab, az)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bj {
		bt = ac
		bu = aa
		bv = ab
		bw = 0
		goto i
	}
	f = de
	goto aF
aG:
	bo = aa
	bp = ab
	bq = Z
	goto aI
e:
	af = int32(uint32(bk-12) >> 2)
	aA = 127
	di = base.B2i32(uint32(af) < uint32(aA))
	if uint32(af) < uint32(aA) {
		goto aO
	}
	bl = aA
aP:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bl<<19 | 1610612736
	bm = di
	bn = af
	goto aH
aO:
	bl = af
	goto aP
aJ:
	br = dg
	goto aK
aL:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ax == 1) != 0 {
		goto aQ
	}
aR:
	goto aM
aQ:
	m.StepsLeft = b - 1
	Fn5600(m, f)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dl = m.G1
	if dl == bs {
		bt = f
		bu = bo
		bv = bp
		bw = bs
		goto i
	}
	goto aR
aN:
	m.G0 = ad + 16
	bx = f
	goto h
B:
	bz = y + 20
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = y + 12
	*(*int64)(unsafe.Add(a, uint32(bA))) = 0
	ag = bA
	ah = bz
	goto C
D:
	m.StepsLeft = b - 1
	dz = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		B = ag
		C = ah
		D = k
		E = y
		F = L
		G = j
		H = 2
		goto a
	}
	aB = dz
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	A = y
	goto b
H:
	if j != 0 {
		goto aS
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bC = dD
aT:
	dE = *(*int32)(unsafe.Add(a, _consts[61]))
	ai = dE
	O = bC
	goto I
aS:
	bC = l + 12
	goto aT
J:
	m.StepsLeft = b - 1
	dG = Fn3964(m, ai, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		B = l
		C = z
		D = c
		E = ai
		F = O
		G = j
		H = 3
		goto a
	}
	d = dG
	goto K
L:
	aj = j
	goto M
N:
	if aj != 0 {
		am = O
		goto c
	}
	aC = z<<2 + O
	if aC == 0 {
		am = aC
		goto c
	}
	ak = aC
	goto O
P:
	m.StepsLeft = b - 1
	Fn3968(m, d, 0, c, ak, d)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		B = l
		C = z
		D = c
		E = d
		F = ak
		G = aj
		H = 4
		goto a
	}
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = c
		bD = al
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al&-4161537 | c<<15
	am = al
	goto c
T:
	aD = 0
	m.StepsLeft = b - 1
	Fn4037(m, l, z, c, aD, aD, aD)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		B = l
		C = z
		D = c
		E = d
		F = am
		G = aj
		H = 5
		goto a
	}
	goto U
V:
	m.G0 = P + 16
	m.StepsLeft = b
	return A
}
func Fn4580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aR, aS, aT, aU, aV, p, aW, aX, aY, aZ, a0, e, af, ag, S int32
	var T, a1, a2, a3, a4, a5, a6, a7, f, a8, a9, ah, ba, w, c, bb int32
	var x, bc, ai, q, bd, be, bf, bg, bh, y, bi, bj, bk, bl, z, aj int32
	var ak, al, bm, bn, bo, bp, bq, br, bs, am, bt, bu, U, an, ao, ap int32
	var aq, ar, bv, A, bw, as, B, at, C, bx, au, by, av, aw, ax, ay int32
	var az, bz, V, W, bA, aA, X, bB, bC, bD, bE, bF, bG, bH, bI, D int32
	var bJ, bK, bL, bM, aB, bN, bO, aC, E, r, F, bP, Y, G, H, bQ int32
	var bR, aD, bS, Z, bT, aE, aF, aG, aH, s, t, bU, bV, bW, d, bX int32
	var bY, aI, bZ, aJ, aK, b0, g, b1, aL, b2, b3, aa, b4, aM, b5, u int32
	var I, b6, b7, J, b8, b9, ca, ab, cb, cc, K, L, cd, ce, cf, N int32
	var O, cg, aN, P, Q, ch, ac, ci, cj, aO, R, ad, ck, cl, cm, aP int32
	var aQ, cn, co, ae, cp, cq, cr, h, i, j, k, l, n, cs, ct, cu int32
	var cv, cw, cx, v, cy, cz, cA int32
	o = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	e = l0
	af = o
	ag = o
	S = o
	T = o
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	f = o
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	w = af
	c = ag
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	x = w
o:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(f == ai) != 0 {
		goto p
	}
q:
	aB = x
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	E = aB
	r = S
	F = T
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	G = E
	H = F
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	Z = G
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aG = Z
	aH = H
z:
	s = aG
	t = aH
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	d = s
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	u = r
	I = t
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	J = e
F:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	ab = J
J:
	cb = m.G1
	if cb == 0 {
		goto K
	}
	K = ab
	L = c
L:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	N = K
	O = L
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	P = u
	Q = I
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
	R = P
	ad = Q
T:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	cm = m.G1
	if cm == 0 {
		goto W
	}
	aP = R
	aQ = ad
X:
	cn = m.G1
	if cn == 0 {
		goto Y
	}
	ae = N
Z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = aW
	af = a0
	ag = aX
	S = aY
	T = aZ
	goto i
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = n
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return 0
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto k
l:
	a9 = m.G0
	ah = a9 - 32
	m.G0 = ah
	ba = *(*int32)(unsafe.Add(a, _consts[32]))
	w = ba
	c = ah
	goto m
n:
	if w != 0 {
		aB = w
		goto r
	}
	x = c + 24
	goto o
p:
	q = 0
	bd = m.G1
	if bd == 2 {
		goto ad
	}
	z = x
	aj = q
	ak = q
	al = q
ae:
	bm = m.G1
	if bm == 2 {
		goto af
	}
	am = q
ag:
	bt = m.G1
	if bt == 0 {
		goto ah
	}
	as = q
	B = aj
	at = ak
	C = al
ai:
	bx = m.G1
	if bx == 0 {
		goto aj
	}
	W = at
ak:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(am == aA) != 0 {
		goto al
	}
c:
	bC = m.G1
	if bC == 0 {
		goto am
	}
d:
	bM = m.G1
	if bM == 1 {
		h = e
		i = x
		j = c
		k = S
		l = T
		n = 0
		goto a
	}
	goto q
ad:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bi
	aj = bl
	ak = bj
	al = bk
	goto ae
an:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = X
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	goto d
af:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = bs
	goto ag
ah:
	bu = m.G0
	U = bu - 16
	m.G0 = U
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	if ao != 0 {
		A = ao
		goto e
	}
	m.StepsLeft = b - 1
	ap = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if ar == aq {
		A = aq
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	A = bv
e:
	bw = *(*int32)(unsafe.Add(a, uint32(an+44)))
	as = base.B2i32(A != bw)
	B = U
	at = A
	C = an
	goto ai
aj:
	if as == 0 {
		goto ao
	}
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	if aw != 0 {
		V = aw
		goto f
	}
	m.StepsLeft = b - 1
	ax = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if az == ay {
		V = ay
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(az+12)))
	V = bz
f:
	W = V
	goto ak
ao:
	au = C + 48
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = by + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	goto c
al:
	X = 0
	m.StepsLeft = b - 1
	Fn11437(m, W, C, X, X, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto an
	}
	goto c
am:
	m.G0 = B + 16
	goto d
s:
	bO = *(*int32)(unsafe.Add(a, _consts[63]))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	E = -1
	r = bO
	F = base.B2i32(e == aC)
	goto t
u:
	if F != 0 {
		s = E
		t = F
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	if Y == 0 {
		s = E
		t = Y
		goto b
	}
	G = c + 28
	H = Y
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn9383(m, H, e, G)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bS = m.G1
	if bS == aD {
		h = e
		i = G
		j = c
		k = r
		l = H
		n = aD
		goto a
	}
	Z = bR
	goto x
y:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Z != 0 {
		goto ap
	}
	aF = -1
aq:
	aG = aF
	aH = aE
	goto z
ap:
	aF = aE
	goto aq
A:
	m.StepsLeft = b - 1
	bV = Fn4577(m, 28494652, e, r, s)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = e
		i = s
		j = c
		k = r
		l = t
		n = 2
		goto a
	}
	d = bV
	goto B
C:
	if 0 <= d {
		goto ar
	}
	aK = t
as:
	b0 = *(*int32)(unsafe.Add(a, _consts[32]))
	if b0 == 0 {
		goto at
	}
au:
	u = d + 3
	I = aK
	goto D
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(d<<4)+uint32(_consts[64])))
	aI = bY + 68
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bZ | 16777216
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = aJ
	goto as
at:
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	b1 = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aL = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if b1 != aL {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+188)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if b2 != b3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10052(m, g, aL)
	a = m.M
	b = m.StepsLeft
g:
	aa = g + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aM
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b5 == 0 {
		goto av
	}
aw:
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto aw
E:
	switch u {
	case 0:
		ab = e
		goto J
	case 1:
	default:
		N = e
		O = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	b7 = *(*int32)(unsafe.Add(a, _consts[66]))
	J = b7
	goto F
G:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25360291, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = J
		i = d
		j = c
		k = u
		l = I
		n = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	K = cc
	L = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25289522, L)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = K
		i = d
		j = L
		k = u
		l = I
		n = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aN = 0
	P = aN
	Q = base.B2i32(d < aN)
	goto R
S:
	if Q != 0 {
		aP = P
		aQ = Q
		goto X
	}
	ac = d & 16777215
	ci = *(*int32)(unsafe.Add(a, _consts[67]))
	if ac < ci {
		goto ax
	}
	aO = P
ay:
	R = aO
	ad = ac
	goto T
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[64])))
	aO = cj
	goto ay
U:
	m.StepsLeft = b - 1
	Fn4571(m, N, R)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = N
		i = d
		j = O
		k = R
		l = ad
		n = 5
		goto a
	}
	goto V
W:
	m.G0 = O + 32
	m.StepsLeft = b
	return d
Y:
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = co
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5036(m, ae, 25251716, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = ae
		i = d
		j = O
		k = aP
		l = aQ
		n = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, v, w, x, am int32
	var an, aW, aX, aY, aZ, a0, a1, a2, f, a3, a4, ao, a5, y, i, a6 int32
	var ap, aq, N, d, b, a7, ar, a8, as, z, a9, at, ba, q, bb, g int32
	var bc, bd, au, be, bf, O, P, bg, av, bh, bi, Q, bj, aw, bk, bl int32
	var ax, ay, bm, bn, R, S, bo, T, bp, bq, br, bs, bt, A, bu, bv int32
	var bw, bx, r, B, U, V, by, bz, bA, bB, bC, bD, bE, C, bF, az int32
	var bG, bH, h, bI, D, bJ, aA, aB, W, bK, bL, aC, bM, X, bN, Y int32
	var bO, bP, bQ, Z, aa, ab, ac, bR, bS, bT, bU, bV, bW, E, bX, bY int32
	var bZ, ad, aD, b0, ae, b1, e, b2, F, b3, b4, b5, b6, b7, b8, G int32
	var b9, ca, cb, cc, H, af, ag, ah, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aE, aF, cl, cm, aG, cn, co, cp, cq, cr, cs, ct, I, cu, cv, cw int32
	var aH, cx, J, cy, cz, s, cA, cB, cC, ai, cD, cE, j, t, cF, aI int32
	var aj, ak, cG, cH, K, cI, cJ, cK, aJ, aK, aL, cL, cM, al, cN, cO int32
	var cP, k, l, n, o, cQ, cR, cS, cT, cU, cV, u, cW, cX, cY int32
	L = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	v = l0
	w = l1
	x = l2
	am = L
	an = L
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	f = L
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	y = am
	i = an
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	N = v
	d = w
	b = y
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	z = N
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	q = z
s:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	P = q
u:
	bg = m.G1
	av = 0
	if base.B2i32(bg == av)|base.B2i32(f == av) != 0 {
		goto v
	}
	Q = P
w:
	bj = m.G1
	if bj == 0 {
		j = Q
		t = b
		goto c
	}
	aw = Q
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	S = aw
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	ae = S
B:
	b1 = m.G1
	if b1 == 0 {
		j = ae
		t = b
		goto c
	}
	e = ae
a:
	b2 = m.G1
	if b2 != 0 {
		goto C
	}
	F = i + 12
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	J = F
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	s = b
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	ai = J
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
L:
	j = ai
	t = s
c:
	cF = m.G1
	if cF == 0 {
		goto M
	}
	aI = j
	aj = d
	ak = t
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	K = aI
P:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	cK = m.G1
	if cK == 0 {
		goto S
	}
	aJ = K
	aK = aj
	aL = ak
T:
	cL = m.G1
	if cL == 0 {
		goto U
	}
	al = aJ
V:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	cP = m.G1
	if cP == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = aR
	w = aV
	x = aS
	am = aT
	an = aU
	goto i
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = o
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = c
	return 0
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = a2
	goto k
l:
	a4 = m.G0
	ao = a4 - 16
	m.G0 = ao
	a5 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = a5
	i = ao
	goto m
n:
	if y != 0 {
		aI = v
		aj = w
		ak = y
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(aq&1 == 0)
	d = aq
	b = ap
	goto o
p:
	if N != 0 {
		goto d
	}
	if b&1 == 0 {
		goto d
	}
	ar = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if a8&ar != 0 {
		goto d
	}
	if b < d {
		j = ar
		t = b
		goto c
	}
	if d < b {
		goto Z
	}
	as = 0
aa:
	j = as
	t = b
	goto c
d:
	z = base.B2i32(d == 0)
	goto q
Z:
	as = -1
	goto aa
r:
	if z != 0 {
		e = z
		goto a
	}
	at = d & 3
	if at != 0 {
		e = at
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	q = ba&31 - 4
	goto s
t:
	switch q {
	case 0:
		aw = q
		goto x
	case 1:
	default:
		e = q
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != bc {
		e = g
		goto a
	}
	if b == 0 {
		e = g
		goto a
	}
	if b&3 != 0 {
		e = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd&31 != 5 {
		e = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	be = base.B2i32(au != g)
	if au != g {
		e = be
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	O = bf & 4
	if O != 0 {
		e = O
		goto a
	}
	P = O
	goto u
v:
	m.StepsLeft = c - 1
	bh = Fn9617(m, d, b)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = P
		l = d
		n = b
		o = 0
		goto b
	}
	Q = bh
	goto w
y:
	bl = base.B2i32(b == 0)
	if b == 0 {
		e = bl
		goto a
	}
	ax = b & 3
	if ax != 0 {
		e = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = base.B2i32(ay&31 != 4)
	if ay&31 != 4 {
		e = bm
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	R = bn & 2
	if R != 0 {
		e = R
		goto a
	}
	S = R
	goto z
A:
	T = 0
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	r = d
	B = b
	U = T
	V = T
ac:
	by = m.G1
	if by == 2 {
		goto ad
	}
	C = T
ae:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(C == az) != 0 {
		goto af
	}
	h = U
ag:
	bI = m.G1
	if bI != 0 {
		goto ah
	}
	D = base.B2i32(h == 2)
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	W = r
ak:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(C == 1) != 0 {
		goto al
	}
	X = W
am:
	bN = m.G1
	if bN == 0 {
		goto an
	}
	Y = X
ao:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(C == 2) != 0 {
		goto ap
	}
aq:
	bQ = m.G1
	if bQ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	b0 = m.G1
	if b0 == aD {
		k = S
		l = d
		n = b
		o = aD
		goto b
	}
	ae = ad
	goto B
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r = bu
	B = bx
	U = bv
	V = bw
	goto ac
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ac
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	ad = 0
	goto e
ad:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	C = bE
	goto ae
af:
	m.StepsLeft = c - 1
	bG = Fn7406(m, r, B)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Z = r
		aa = U
		ab = V
		ac = 0
		goto f
	}
	h = bG
	goto ag
ah:
	D = V
	goto ai
aj:
	if D != 0 {
		Y = r
		goto ao
	}
	aA = 0
	aB = base.B2i32(h&1 == aA)
	if aB != aA {
		W = aB
		goto ak
	}
	ad = h >> 1
	goto e
al:
	m.StepsLeft = c - 1
	bL = Fn7407(m, h)
	a = m.M
	c = m.StepsLeft
	aC = 1
	bM = m.G1
	if bM == aC {
		Z = W
		aa = h
		ab = D
		ac = aC
		goto f
	}
	X = bL
	goto am
an:
	ad = X
	goto e
ap:
	m.StepsLeft = c - 1
	Fn4456(m, Y, B, 25239892)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Z = Y
		aa = h
		ab = D
		ac = 2
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	F = e
	goto D
E:
	b4 = m.G1
	if b4 == 2 {
		goto as
	}
	H = d
	af = 135
	ag = 1
	ah = F
at:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto au
	}
	aE = 0
av:
	if base.B2i32(cd == 0)|base.B2i32(aE == 0) != 0 {
		goto aw
	}
	aG = H
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		k = F
		l = d
		n = b
		o = 2
		goto b
	}
	J = aH
	goto F
as:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b9
	af = ca
	ag = cb
	ah = cc
	goto at
az:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ah
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aH = 0
	goto g
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = ck
	goto av
aw:
	aF = 1
	m.StepsLeft = c - 1
	cl = Fn10867(m, H, af, ag, ah, aF)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == aF {
		goto az
	}
	aG = cl
	goto ax
ay:
	aH = aG
	goto g
G:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = cz
	goto H
I:
	m.StepsLeft = c - 1
	cB = Fn4189(m, J, d, s)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		k = J
		l = d
		n = s
		o = 3
		goto b
	}
	ai = cB
	goto J
K:
	cE = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cE != 0 {
		aJ = ai
		aK = d
		aL = s
		goto T
	}
	goto L
M:
	m.G0 = i + 16
	m.StepsLeft = c
	return j
O:
	cH = *(*int32)(unsafe.Add(a, _consts[13]))
	K = cH
	goto P
Q:
	m.StepsLeft = c - 1
	Fn5036(m, K, 25289639, 0)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = K
		l = aj
		n = ak
		o = 4
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cM = *(*int32)(unsafe.Add(a, _consts[13]))
	al = cM
	goto V
W:
	m.StepsLeft = c - 1
	Fn5036(m, al, 25289639, 0)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = al
		l = aK
		n = aL
		o = 5
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aL, aM, aN, aO, aP, s, aQ, aR, aS, aT, aU, aV, ag, j, v int32
	var w, ah, ai, aW, aX, aY, aZ, a0, a1, a2, h, a3, a4, aj, ak, al int32
	var P, a5, Q, am, R, an, a6, B, a7, S, a8, a9, ao, ba, ap, bb int32
	var aq, c, C, d, T, bc, bd, be, ar, U, bf, bg, bh, bi, bj, D int32
	var bk, bl, bm, bn, k, E, as, V, bo, bp, bq, br, bs, bt, bu, W int32
	var bv, bw, F, bx, at, by, bz, f, bA, X, bB, bC, au, bD, bE, av int32
	var bF, aw, ax, ay, bG, bH, bI, bJ, bK, bL, G, bM, bN, bO, Y, bP int32
	var az, e, bQ, aA, aB, g, H, x, bR, I, bS, bT, aC, bU, J, bV int32
	var bW, bX, y, bY, aD, Z, K, aE, aF, t, L, aa, i, bZ, b0, b1 int32
	var N, b2, b3, z, b4, b5, b6, ab, b7, aG, aH, aI, aJ, ac, A, ad int32
	var b8, b9, ca, O, cb, cc, ae, cd, ce, cf, aK, cg, ch, l, n, o int32
	var p, q, r, ci, cj, ck, cl, cm, cn, u, co, cp, cq int32
	af = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	ag = l0
	j = l1
	v = l2
	w = l3
	ah = l4
	ai = af
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	h = af
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	c = ag
	C = j
	d = ah
	T = ai
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
o:
	be = m.G1
	ar = 0
	if base.B2i32(be == ar)|base.B2i32(h == ar) != 0 {
		goto p
	}
	az = C
q:
	e = az
e:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	g = v
	H = w
	x = T
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	I = H
u:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	J = I
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	y = J
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	t = e
	L = g
	aa = y
	i = x
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	N = L
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	z = aa
E:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	ab = N
G:
	b7 = m.G1
	if b7 == 0 {
		goto H
	}
	ac = c
	A = t
	ad = ab
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
	O = ac
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	ae = ad
M:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
	aK = O
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
b:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = aQ
	j = aV
	v = aR
	w = aS
	ah = aT
	ai = aU
	goto i
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = r
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	h = a2
	goto k
l:
	a4 = m.G0
	aj = a4 - 48
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = ak & 2048
	if al != 0 {
		goto R
	}
	P = 0
	a5 = m.G0
	Q = a5 - 16
	m.G0 = Q
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	if am == P {
		goto S
	}
	B = am
T:
	if B != 0 {
		goto U
	}
V:
	S = B
f:
	m.StepsLeft = b - 1
	a8 = Fn5582(m, S)
	a = m.M
	b = m.StepsLeft
	ao = a8
W:
	m.StepsLeft = b - 1
	Fn5707(m, ao, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + 16
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = ba
X:
	if ap&8192 != 0 {
		goto Y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aq = bb
Z:
	c = aq
	C = 2
	d = aj
	T = al
	goto m
R:
	ap = ak
	goto X
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(B+328)))
	ao = a9
	goto W
S:
	m.StepsLeft = b - 1
	R = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	if R == 0 {
		S = P
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if an == 0 {
		S = P
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	B = a6
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[69]))
	if a7 == 0 {
		goto aa
	}
	goto V
Y:
	aq = j + 12
	goto Z
n:
	switch v {
	case 0:
		e = C
		goto e
	case 1:
		goto ab
	default:
	}
	goto o
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	e = bd
	goto e
p:
	U = 0
	bf = m.G1
	if bf == 2 {
		goto ac
	}
	k = v
	E = w
	as = U
	V = U
ad:
	bo = m.G1
	if bo == 2 {
		goto ae
	}
	W = U
af:
	bv = m.G1
	if bv == 0 {
		goto ag
	}
	F = as
ah:
	bx = m.G1
	at = 0
	if base.B2i32(bx == at)|base.B2i32(W == at) != 0 {
		goto ai
	}
	f = F
aj:
	bA = m.G1
	if bA != 0 {
		goto ak
	}
	X = base.B2i32(k <= 0)
al:
	bB = m.G1
	if bB == 0 {
		goto am
	}
an:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
ap:
	bE = m.G1
	if bE == 0 {
		goto aq
	}
c:
	bF = m.G1
	if bF == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		l = c
		n = C
		o = v
		p = w
		q = T
		r = 0
		goto a
	}
	az = Y
	goto q
ac:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = bk
	E = bn
	as = bl
	V = bm
	goto ad
g:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	Y = 0
	goto d
ae:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	W = bu
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, _consts[61]))
	F = bw
	goto ah
ai:
	m.StepsLeft = b - 1
	by = Fn3964(m, F, k)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		aw = F
		ax = V
		ay = 0
		goto g
	}
	f = by
	goto aj
ak:
	X = V
	goto al
am:
	if X != 0 {
		goto c
	}
	if E == 0 {
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3968(m, f, 0, k, E, f)
	a = m.M
	b = m.StepsLeft
	au = 1
	bD = m.G1
	if bD == au {
		aw = f
		ax = X
		ay = au
		goto g
	}
	goto ap
aq:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av&-4161537 | k<<15
	Y = f
	goto d
ar:
	Y = f
	goto d
r:
	aA = c + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	H = aA
	x = base.B2i32(aB != 10)
	goto s
t:
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(H))) = 10
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
		I = d + 32
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	goto b
v:
	m.StepsLeft = b - 1
	bT = Fn11035(m, 2, I)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bU = m.G1
	if bU == aC {
		l = c
		n = e
		o = g
		p = I
		q = x
		r = aC
		goto a
	}
	J = bT
	goto w
x:
	m.StepsLeft = b - 1
	bW = Fn4189(m, J, g, e)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		l = c
		n = e
		o = g
		p = J
		q = x
		r = 2
		goto a
	}
	y = bW
	goto y
z:
	if y < 0 {
		goto as
	}
	aD = g
at:
	if y != 0 {
		goto au
	}
	Z = g
av:
	if y <= 0 {
		goto aw
	}
	K = e
ax:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(aE != 10)
	if aF == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	t = K
	L = d + 16
	aa = aF
	i = Z
	goto A
as:
	aD = e
	goto at
au:
	Z = aD
	goto av
aw:
	K = g
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c+4))) = Z
	goto b
B:
	m.StepsLeft = b - 1
	b0 = Fn11035(m, 2, L)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = t
		o = L
		p = aa
		q = i
		r = 3
		goto a
	}
	N = b0
	goto C
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	z = b3
	goto E
F:
	m.StepsLeft = b - 1
	b5 = Fn4189(m, N, t, z)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = c
		n = t
		o = N
		p = z
		q = i
		r = 4
		goto a
	}
	ab = b5
	goto G
H:
	aG = 0
	aH = base.B2i32(aG <= ab)
	if aH == aG {
		goto az
	}
aA:
	aI = c + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ac = aJ
	A = aI
	ad = aH
	goto I
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto aA
J:
	m.StepsLeft = b - 1
	b9 = Fn11035(m, 2, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		l = ac
		n = A
		o = ad
		p = z
		q = i
		r = 5
		goto a
	}
	O = b9
	goto K
L:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = cc
	goto M
N:
	m.StepsLeft = b - 1
	ce = Fn4189(m, O, i, ae)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = O
		n = A
		o = ae
		p = z
		q = i
		r = 6
		goto a
	}
	aK = ce
	goto O
P:
	if aK <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	goto b
Q:
	m.G0 = d + 48
	m.StepsLeft = b
	return 2
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cp, cq, cr, cs, ct, r, cu, cv, cw, cx, cy, c, s, a6, ak int32
	var al, cz, cA, cB, cC, cD, cE, cF, d, cG, F, cH, a7, cI, cJ, a8 int32
	var am, a9, cK, cL, G, ba, H, t, cM, bb, cN, bc, an, cO, cP, cQ int32
	var cR, cS, bd, cT, cU, p, be, cV, cW, cX, cY, cZ, c0, c1, ao, c2 int32
	var bf, I, bg, c3, J, c4, bh, c5, c6, ap, c7, u, bi, c8, c9, aq int32
	var da, db, bj, dc, bk, dd, bl, bm, bn, de, df, dg, dh, di, dj, bo int32
	var dk, dl, dm, ar, dn, as, do, K, bp, bq, br, L, N, O, dp, at int32
	var dq, dr, ds, dt, du, P, dv, dw, dx, dy, n, Q, bs, au, dz, dA int32
	var dB, dC, dD, dE, dF, av, dG, dH, R, dI, bt, dJ, dK, j, dL, aw int32
	var dM, dN, bu, dO, dP, bv, dQ, bw, bx, by, dR, dS, dT, dU, dV, dW int32
	var S, dX, dY, dZ, ax, bz, d0, ay, d1, bA, bB, az, d2, bC, bD, bE int32
	var bF, aA, aB, aC, d3, q, d4, d5, d6, d7, d8, v, d9, ea, eb, ec int32
	var ed, bG, bH, bI, aD, T, ee, ef, eg, eh, ei, ej, ek, U, el, em int32
	var bJ, en, eo, w, V, W, ep, bK, eq, bL, er, es, aE, et, X, eu int32
	var bM, Y, ev, ew, bN, ex, x, ey, bO, bP, aF, aG, ez, eA, eB, bQ int32
	var eC, bR, eD, aH, aI, aJ, aK, eE, eF, eG, eH, eI, eJ, y, eK, eL int32
	var eM, bS, eN, bT, bU, k, bV, eO, eP, bW, aL, bX, eQ, eR, Z, aa int32
	var eS, bY, eT, bZ, eU, eV, eW, eX, eY, eZ, e0, b0, e1, e2, e3, e4 int32
	var e5, e6, e7, b1, e8, e9, ab, fa, b2, b3, fb, fc, b4, fd, fe, ff int32
	var fg, fh, fi, b5, fj, fk, fl, fm, fn, b6, fo, b7, l, fp, aM, fq int32
	var b8, fr, ac, fs, aN, ft, fu, fv, fw, fx, z, fy, fz, fA, fB, fC int32
	var aO, aP, ad, b9, ca, fD, fE, fF, fG, fH, fI, fJ, cb, fK, fL, aQ int32
	var cc, fM, fN, fO, aR, aS, fP, cd, fQ, fR, ce, fS, fT, fU, fV, fW int32
	var fX, fY, A, fZ, f0, f1, cf, f2, o, f3, aT, f4, f5, cg, ae, f6 int32
	var f7, f8, B, f9, ga, gb, gc, ch, gd, af, aU, aV, aW, ge, ci, gf int32
	var gg, gh, gi, gj, aX, gk, gl, gm, ag, aY, aZ, gn, gp, gq, gr, gs int32
	var gt, gu, a0, gv, cj, gw, gx, a1, gy, ck, gz, gA, cl, cm, gB, gC int32
	var gD, gE, gF, gG, a2, gH, gI, gJ, gK, gL, a3, ah, C, ai, gM, gN int32
	var gO, aj, gP, gQ, gR, a4, gS, gT, gU, gV, gW, gX, gY, gZ, a5, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, cn, g8, g9, ha, hb, hc, hd, he, co int32
	var hf, hg, hh, hi, hj, hk, hl, e, f, g, h, i, hm, hn, ho, hp int32
	var hq, hr, D, hs, ht, hu int32
	E = 0
	cp = m.G1
	if cp == 2 {
		goto l
	}
	c = l0
	s = l1
	a6 = l2
	ak = E
	al = E
m:
	cz = m.G1
	if cz == 2 {
		goto n
	}
	d = E
o:
	cG = m.G1
	if cG != 0 {
		goto p
	}
	F = base.B2i32(c <= 0)
q:
	cH = m.G1
	if cH == 0 {
		goto r
	}
	G = F
	ba = E
	H = ak
	t = al
s:
	cM = m.G1
	bb = 0
	if ba&base.B2i32(cM == bb) == bb {
		goto t
	}
	L = G
	N = H
	O = t
u:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	ay = L
w:
	d1 = m.G1
	if d1 == 0 {
		bU = ay
		k = N
		bV = O
		goto x
	}
	bA = ay
	bB = N
	az = O
y:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	bE = bA
	bF = bB
A:
	aA = bE
	aB = bF
	aC = az
B:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	bT = aA
D:
	bU = bT
	k = aB
	bV = aC
x:
	eO = m.G1
	if eO == 0 {
		goto E
	}
	Z = bU
	aa = bV
F:
	eS = m.G1
	if aa != 0 {
		goto G
	}
	bY = 1
H:
	if bY != 0 {
		goto I
	}
	l = Z
J:
	fp = m.G1
	if fp == 0 {
		goto K
	}
	ac = aa
L:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	o = k
N:
	f3 = m.G1
	if f3 == 0 {
		goto O
	}
	ae = ac
P:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	B = c
R:
	f9 = m.G1
	if base.B2i32(f9 == 0)&base.B2i32(l == 2) != 0 {
		goto S
	}
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
	ch = B
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	af = ch
	aU = l
	aV = o
	aW = ae
W:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	gL = m.G1
	if gL == 0 {
		goto Z
	}
	a3 = af
	ah = aU
	C = aV
	ai = aW
aa:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
	aj = a3
ac:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 9) != 0 {
		goto ad
	}
	a4 = aj
ae:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 10) != 0 {
		goto af
	}
ag:
	hl = m.G1
	if hl == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c = cu
	s = cv
	a6 = cw
	ak = cy
	al = cx
	goto m
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = i
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = g
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 20
	m.StepsLeft = b
	return 0
n:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	d = cF
	goto o
p:
	F = a6
	goto q
r:
	if F != 0 {
		bA = F
		bB = ak
		az = al
		goto y
	}
	a7 = 2
	cI = *(*int32)(unsafe.Add(a, uint32(c<<(uint(a7)%32)+s-4)))
	cJ = m.G0
	a8 = 16
	am = cJ - a8
	m.G0 = am
	m.StepsLeft = b - 1
	a9 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a9
	cK = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	cL = Fn10780(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + a8
	G = c
	ba = base.B2i32(cL == 0)
	H = a7
	t = cI
	goto s
t:
	cN = m.G1
	bc = 0
	if base.B2i32(cN == bc)|base.B2i32(d == bc) != 0 {
		goto ai
	}
	as = H
aj:
	do = m.G1
	if do == 0 {
		goto ak
	}
	bq = G
	br = t
al:
	L = bq
	N = as
	O = br
	goto u
ai:
	an = 0
	cO = m.G1
	if cO == 2 {
		goto am
	}
	p = t
	be = an
an:
	cV = m.G1
	if cV == 2 {
		goto ao
	}
	ao = an
ap:
	c2 = m.G1
	if c2 == 0 {
		goto aq
	}
	I = be
	bg = an
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	J = I
at:
	c4 = m.G1
	bh = 0
	if base.B2i32(c4 == bh)|base.B2i32(ao == bh) != 0 {
		goto au
	}
	ap = p
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	u = ap
	bi = J
ax:
	c8 = m.G1
	if c8 == 0 {
		goto ay
	}
	aq = bi
az:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ao == 1) != 0 {
		goto aA
	}
	bk = u
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dn = m.G1
	if dn == 1 {
		e = c
		f = G
		g = H
		h = t
		i = 0
		goto a
	}
	as = ar
	goto aj
am:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)))
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	p = cT
	be = cU
	goto an
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bn
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	ar = 0
	goto b
ao:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ao = c1
	goto ap
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	I = bf
	bg = bf & 32768
	goto ar
as:
	if bg != 0 {
		u = p
		bi = I
		goto ax
	}
	J = int32(uint32(I)>>16) & 15
	goto at
au:
	m.StepsLeft = b - 1
	c5 = Fn5956(m, p, J)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bl = p
		bm = J
		bn = 0
		goto f
	}
	ap = c5
	goto av
aw:
	ar = ap
	goto b
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	aq = c9
	goto az
aA:
	m.StepsLeft = b - 1
	db = Fn5956(m, u, aq)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dc = m.G1
	if dc == bj {
		bl = u
		bm = aq
		bn = bj
		goto f
	}
	bk = db
	goto aB
aC:
	ar = bk
	goto b
ak:
	K = c - 1
	bp = base.B2i32(K == 0)
	if K == 0 {
		aA = K
		aB = as
		aC = bp
		goto B
	}
	bq = K
	br = bp
	goto al
v:
	at = 0
	dq = m.G1
	if dq == 2 {
		goto aD
	}
	n = L
	Q = s
	bs = at
	au = at
aE:
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	av = at
aG:
	dG = m.G1
	if dG == 0 {
		goto aH
	}
	R = bs
aI:
	dI = m.G1
	bt = 0
	if base.B2i32(dI == bt)|base.B2i32(av == bt) != 0 {
		goto aJ
	}
	j = R
aK:
	dL = m.G1
	if dL != 0 {
		goto aL
	}
	aw = base.B2i32(n <= 0)
aM:
	dM = m.G1
	if dM == 0 {
		goto aN
	}
aO:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(av == 1) != 0 {
		goto aP
	}
aQ:
	dP = m.G1
	if dP == 0 {
		goto aR
	}
c:
	dQ = m.G1
	if dQ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = 1
	d0 = m.G1
	if d0 == bz {
		e = c
		f = L
		g = N
		h = O
		i = bz
		goto a
	}
	ay = ax
	goto w
aD:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	dw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = dv
	Q = dy
	bs = dw
	au = dx
	goto aE
g:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = by
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bx
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	ax = 0
	goto d
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	av = dF
	goto aG
aH:
	dH = *(*int32)(unsafe.Add(a, _consts[61]))
	R = dH
	goto aI
aJ:
	m.StepsLeft = b - 1
	dJ = Fn3964(m, R, n)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bw = R
		bx = au
		by = 0
		goto g
	}
	j = dJ
	goto aK
aL:
	aw = au
	goto aM
aN:
	if aw != 0 {
		goto c
	}
	if Q == 0 {
		goto c
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3968(m, j, 0, n, Q, j)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dO = m.G1
	if dO == bu {
		bw = j
		bx = aw
		by = bu
		goto g
	}
	goto aQ
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j+12))) = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv&-4161537 | n<<15
	ax = j
	goto d
aS:
	ax = j
	goto d
z:
	bC = 2
	bD = base.B2i32(c < 0)
	if c < 0 {
		af = c
		aU = bD
		aV = bC
		aW = az
		goto W
	}
	bE = bD
	bF = bC
	goto A
C:
	q = 0
	d4 = m.G1
	if d4 == 2 {
		goto aT
	}
	bG = q
	bH = q
	bI = q
	aD = q
	T = q
aU:
	ee = m.G1
	if ee == 2 {
		goto aV
	}
	U = q
aW:
	el = m.G1
	if el == 0 {
		goto aX
	}
	w = bG
	V = bH
	W = bI
aY:
	ep = m.G1
	if V != 0 {
		goto aZ
	}
	bK = 1
a0:
	if bK != 0 {
		goto a1
	}
	X = w
a2:
	eu = m.G1
	if eu == 0 {
		goto a3
	}
	Y = V
a4:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(U == 1) != 0 {
		goto a5
	}
	x = X
a6:
	ey = m.G1
	if ey == 0 {
		goto a7
	}
	aF = Y
	aG = T
a8:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(U == 2) != 0 {
		goto a9
	}
	bQ = aD
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
bc:
	bR = x
bd:
	eD = m.G1
	if eD == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eN = m.G1
	if eN == 1 {
		e = c
		f = aA
		g = aB
		h = aC
		i = 2
		goto a
	}
	bT = bS
	goto D
aT:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bG = d9
	bH = ed
	bI = ea
	aD = ec
	T = eb
	goto aU
e:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aK
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aD
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
	bS = 0
	goto h
aV:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	U = ek
	goto aW
aX:
	em = m.G0
	bJ = em - 16
	m.G0 = bJ
	en = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	eo = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	w = en
	V = base.B2i32(eo == 0)
	W = bJ
	goto aY
aZ:
	bK = ep
	goto a0
a1:
	eq = m.G1
	bL = 0
	if base.B2i32(eq == bL)|base.B2i32(U == bL) != 0 {
		goto bf
	}
	aE = w
bg:
	et = m.G1
	if et == 0 {
		bR = aE
		goto bd
	}
	X = aE
	goto a2
bf:
	m.StepsLeft = b - 1
	er = Fn5602(m, w, 8199, 24)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aH = w
		aI = V
		aJ = T
		aK = 0
		goto e
	}
	aE = er
	goto bg
a3:
	m.StepsLeft = b - 1
	bM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bM
	Y = bM
	goto a4
a5:
	m.StepsLeft = b - 1
	ew = Fn5601(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ex = m.G1
	if ex == bN {
		aH = X
		aI = Y
		aJ = T
		aK = bN
		goto e
	}
	x = ew
	goto a6
a7:
	bO = x + 20
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = x + 12
	*(*int64)(unsafe.Add(a, uint32(bP))) = 0
	aF = bO
	aG = bP
	goto a8
a9:
	m.StepsLeft = b - 1
	eA = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		aH = x
		aI = aF
		aJ = aG
		aK = 2
		goto e
	}
	bQ = eA
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = bQ
	goto bc
be:
	m.G0 = W + 16
	bS = bR
	goto h
E:
	eP = m.G0
	bW = 16
	aL = eP - bW
	m.G0 = aL
	m.StepsLeft = b - 1
	bX = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bX
	eQ = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	eR = Fn10781(m, eQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + bW
	Z = 2
	aa = base.B2i32(base.B2i32(eR != 0) == 0)
	goto F
G:
	bY = eS
	goto H
I:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 3) != 0 {
		goto bh
	}
	b7 = Z
bi:
	l = b7
	goto J
bh:
	bZ = 0
	eU = m.G1
	if eU == 2 {
		goto bj
	}
	b0 = bZ
bk:
	e1 = m.G1
	if e1 == 2 {
		goto bl
	}
	b1 = bZ
bm:
	e8 = m.G1
	if e8 == 0 {
		goto bn
	}
	ab = b0
bo:
	fa = m.G1
	b2 = 0
	if base.B2i32(fa == b2)|base.B2i32(b1 == b2) != 0 {
		goto bp
	}
	b4 = ab
bq:
	fd = m.G1
	if fd == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fo = m.G1
	if fo == 1 {
		e = c
		f = Z
		g = k
		h = aa
		i = 3
		goto a
	}
	b7 = b6
	goto bi
bj:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	b0 = e0
	goto bk
bs:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = b3
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + b5
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = ab
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + b5
	b6 = 0
	goto i
bl:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	b1 = e7
	goto bm
bn:
	e9 = *(*int32)(unsafe.Add(a, _consts[70]))
	ab = e9
	goto bo
bp:
	b3 = 0
	m.StepsLeft = b - 1
	fb = Fn8053(m, ab, b3)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bs
	}
	b4 = fb
	goto bq
br:
	b6 = b4
	goto i
K:
	if k != 2 {
		goto bt
	}
bu:
	fr = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = fr
	goto L
bt:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM&32768 == 0 {
		goto bv
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k+28)))
	b8 = fq
bw:
	if b8 != 0 {
		a3 = c
		ah = l
		C = k
		ai = aM
		goto aa
	}
	goto bu
bv:
	b8 = int32(uint32(aM)>>16) & 15
	goto bw
M:
	aN = 0
	ft = m.G1
	if ft == 2 {
		goto bx
	}
	aO = ac
	aP = 4
	ad = 27747876
	b9 = aN
	ca = aN
by:
	fD = m.G1
	if fD == 2 {
		goto bz
	}
	cb = aN
bA:
	fK = m.G1
	if fK == 0 {
		goto bB
	}
	aR = b9
	aS = ca
bC:
	fP = m.G1
	cd = 0
	if base.B2i32(fP == cd)|base.B2i32(cb == cd) != 0 {
		goto bD
	}
	ce = ad
bE:
	fS = m.G1
	if fS == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f2 = m.G1
	if f2 == 1 {
		e = c
		f = l
		g = k
		h = ac
		i = 4
		goto a
	}
	o = cf
	goto N
bx:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 20
	fx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	fz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aO = fy
	aP = fz
	ad = fA
	b9 = fC
	ca = fB
	goto by
bG:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aR
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cf = 0
	goto j
bz:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cb = fJ
	goto bA
bB:
	fL = m.G0
	aQ = fL - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	cc = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cc
	fM = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+12)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+328)))
	aR = fO
	aS = aQ
	goto bC
bD:
	m.StepsLeft = b - 1
	fQ = Fn5613(m, aR, aO, aP, ad)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bG
	}
	ce = fQ
	goto bE
bF:
	m.G0 = aS + 16
	cf = ce
	goto j
O:
	aT = o + 20
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if f4&1 != 0 {
		goto bH
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	cg = f5
bI:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 10
	ae = aT
	goto P
bH:
	cg = aT
	goto bI
Q:
	m.StepsLeft = b - 1
	f7 = Fn4942(m, c, s, o)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		e = c
		f = l
		g = o
		h = ae
		i = 5
		goto a
	}
	B = f7
	goto R
S:
	m.StepsLeft = b
	return B
T:
	m.StepsLeft = b - 1
	gb = Fn4979(m, B, l)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		e = B
		f = l
		g = o
		h = ae
		i = 6
		goto a
	}
	ch = gb
	goto U
V:
	m.StepsLeft = b
	return 2
X:
	ci = 0
	gf = m.G1
	if gf == 2 {
		goto bJ
	}
	ag = af
	aY = ci
	aZ = -1
bK:
	gn = m.G1
	if gn == 2 {
		goto bL
	}
	a0 = ci
bM:
	gv = m.G1
	cj = 0
	if base.B2i32(gv == cj)|base.B2i32(a0 == cj) != 0 {
		goto bN
	}
	a1 = ag
bO:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(a0 == 1) != 0 {
		goto bP
	}
bQ:
	gA = m.G1
	if gA == 0 {
		goto bR
	}
bS:
	gK = m.G1
	if gK == 1 {
		e = af
		f = aU
		g = aV
		h = aW
		i = 7
		goto a
	}
	goto Y
bJ:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 12
	gj = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(aX)))
	gl = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ag = gk
	aY = gl
	aZ = gm
	goto bK
k:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = cm
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 12
	goto bS
bL:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	a0 = gu
	goto bM
bN:
	m.StepsLeft = b - 1
	gw = Fn10800(m, ag, aY, aZ)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		cl = ag
		cm = 0
		goto k
	}
	a1 = gw
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5210(m, a1)
	a = m.M
	b = m.StepsLeft
	ck = 1
	gz = m.G1
	if gz == ck {
		cl = a1
		cm = ck
		goto k
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	gN = Fn6001(m, C)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = a3
		f = ah
		g = C
		h = ai
		i = 8
		goto a
	}
	aj = gN
	goto ac
ad:
	m.StepsLeft = b - 1
	gQ = Fn4451(m, 25226791, aj)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		e = aj
		f = ah
		g = C
		h = ai
		i = 9
		goto a
	}
	a4 = gQ
	goto ae
af:
	gT = m.G1
	if gT == 2 {
		goto bT
	}
	a5 = a4
bU:
	g0 = m.G1
	g1 = m.G1
	if g1 == 2 {
		goto bV
	}
	cn = 0
bW:
	if base.B2i32(g0 == 0)|base.B2i32(cn == 0) != 0 {
		goto bX
	}
bY:
	g9 = m.G1
	if g9 == 0 {
		goto bZ
	}
b0:
	hk = m.G1
	if hk == 1 {
		e = a4
		f = ah
		g = C
		h = ai
		i = 10
		goto a
	}
	goto ag
bT:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	a5 = gZ
	goto bU
b1:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + co
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = a5
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + co
	goto b0
bV:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cn = g7
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5234(m, a5, 6, 10)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto b1
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aL, aM, aN, aO, aP, v, aQ, aR, aS, aT, aU, aV, d, c, at int32
	var ai, au, k, aW, aX, aY, aZ, a0, a1, a2, i, a3, j, aj, a4, w int32
	var av, D, T, a5, aw, ak, a6, ax, x, a7, a8, ay, az, l, al, e int32
	var n, a9, U, am, an, ba, aA, bb, bc, E, bd, aB, be, F, bf, aC int32
	var aD, f, V, ao, g, bg, W, ap, aq, bh, aE, bi, bj, aF, bk, aG int32
	var bl, bm, ar, bn, h, X, G, bo, bp, bq, Y, br, aH, bs, bt, Z int32
	var y, bu, bv, bw, aa, bx, aI, by, bz, ab, ac, bA, bB, bC, as, aJ int32
	var bD, aK, H, I, J, K, z, L, bE, A, N, O, P, Q, R, bF int32
	var bG, bH, ad, S, ae, af, ag, ah, bI, bJ, bK, o, p, q, r, s int32
	var t, u, bL, bM, bN, bO, bP, bQ, B, bR, bS, bT int32
	C = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	d = l0
	c = l1
	at = C
	ai = C
	au = C
	k = C
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	i = C
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	j = at
	aj = au
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	l = j
	al = ai
	e = aj
	n = k
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	an = al
p:
	ba = m.G1
	aA = 0
	if base.B2i32(ba == aA)|base.B2i32(i == aA) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	E = an
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	f = d
	V = l
	ao = E
	g = n
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	aq = ao
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	aF = aq
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	h = c
	X = V
	G = aF
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	Y = X
F:
	br = m.G1
	if br == 0 {
		goto G
	}
	Z = Y
	y = G
H:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	aa = Z
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	ab = f
	ac = aa
L:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	as = ab
N:
	if as != 0 {
		goto O
	}
	aJ = 0
P:
	bD = m.G1
	if bD != 0 {
		goto Q
	}
	aK = aJ
R:
	H = as
	I = h
	J = ac
	K = y
	z = aK
	L = g
b:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	A = H
	N = I
	O = J
	P = K
	Q = z
	R = L
d:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
	ad = A
	S = N
	ae = O
	af = P
	ag = Q
	ah = R
e:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = aQ
	c = aV
	at = aR
	ai = aS
	au = aT
	k = aU
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = a2
	goto j
k:
	j = base.B2i32(d == c)
	aj = 6
	goto l
m:
	if j != 0 {
		H = d
		I = c
		J = j
		K = ai
		z = aj
		L = k
		goto b
	}
	w = 0
	if c == w {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	D = c + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T == 0 {
		goto Z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if a5&8220 != 0 {
		goto aa
	}
	ax = T
ab:
	x = ax
ac:
	a7 = *(*int32)(unsafe.Add(a, _consts[72]))
	if x != a7 {
		H = d
		I = c
		J = j
		K = x
		z = w
		L = k
		goto b
	}
	if d == 0 {
		A = d
		N = c
		O = j
		P = x
		Q = w
		R = k
		goto d
	}
	if d&3 != 0 {
		A = d
		N = c
		O = j
		P = x
		Q = w
		R = k
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 != 12 {
		A = d
		N = c
		O = j
		P = x
		Q = w
		R = k
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	az = ay & -2
	l = az
	al = az
	e = w
	n = ay
	goto n
f:
	switch c {
	case 0:
		D = 28506244
		goto c
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if c&1 != 0 {
		goto af
	}
	av = 28507740
ag:
	D = av
	goto c
ae:
	D = 28506240
	goto c
ad:
	D = 28506236
	goto c
af:
	av = 28506172
	goto ag
Z:
	x = 0
	goto ac
aa:
	aw = T
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if a6&8220 != 0 {
		aw = ak
		goto ah
	}
	ax = ak
	goto ab
o:
	U = al
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27748416 {
		E = U
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if am != 0 {
		U = am
		goto ai
	}
	an = am
	goto p
q:
	m.StepsLeft = b - 1
	Fn5076(m, l, 27748416)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		o = d
		p = c
		q = l
		r = an
		s = e
		t = n
		u = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aB = d + 20
	if n&1 == 0 {
		goto aj
	}
	F = aB
ak:
	if c == 0 {
		ad = F
		S = c
		ae = l
		af = E
		ag = e
		ah = n
		goto e
	}
	if c&3 != 0 {
		ad = F
		S = c
		ae = l
		af = E
		ag = e
		ah = n
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 12 {
		ad = F
		S = c
		ae = l
		af = E
		ag = e
		ah = n
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	f = F
	V = aD
	ao = aD
	g = aC
	goto v
aj:
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	F = be
	goto ak
w:
	W = ao
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27748416 {
		aF = W
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ap != 0 {
		W = ap
		goto al
	}
	aq = ap
	goto x
y:
	m.StepsLeft = b - 1
	Fn5076(m, V, 27748416)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bi = m.G1
	if bi == aE {
		o = f
		p = c
		q = V
		r = aq
		s = e
		t = g
		u = aE
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aG = c + 20
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&1 == 0 {
		goto am
	}
	ar = aG
an:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = ar
	X = bn
	G = bl
	goto D
am:
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	ar = bm
	goto an
E:
	m.StepsLeft = b - 1
	bp = Fn5155(m, G, X)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		o = f
		p = h
		q = X
		r = G
		s = e
		t = g
		u = 2
		goto a
	}
	Y = bp
	goto F
G:
	if Y == 0 {
		H = f
		I = h
		J = Y
		K = G
		z = e
		L = g
		goto b
	}
	aH = 4
	bs = *(*int32)(unsafe.Add(a, uint32(f+aH)))
	bt = *(*int32)(unsafe.Add(a, uint32(h+aH)))
	Z = bt
	y = bs
	goto H
I:
	m.StepsLeft = b - 1
	bv = Fn5155(m, y, Z)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = f
		p = h
		q = Z
		r = y
		s = e
		t = g
		u = 3
		goto a
	}
	aa = bv
	goto J
K:
	if aa == 0 {
		H = f
		I = h
		J = aa
		K = y
		z = e
		L = g
		goto b
	}
	aI = 8
	by = *(*int32)(unsafe.Add(a, uint32(f+aI)))
	bz = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	ab = bz
	ac = by
	goto L
M:
	m.StepsLeft = b - 1
	bB = Fn5155(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = ab
		p = h
		q = ac
		r = y
		s = e
		t = g
		u = 4
		goto a
	}
	as = bB
	goto N
O:
	aJ = 6
	goto P
Q:
	aK = e
	goto R
S:
	m.StepsLeft = b
	return z
T:
	m.StepsLeft = b - 1
	Fn5077(m, A, 25248055)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = A
		p = N
		q = O
		r = P
		s = Q
		t = R
		u = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn5077(m, S, 25248055)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = ad
		p = S
		q = ae
		r = af
		s = ag
		t = ah
		u = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cf, cg, ch, ci, cj, F, ck, cl, cm, cn, c, aV, aW, aX, co int32
	var cp, cq, cr, cs, ct, cu, d, cv, ag, aY, aZ, cw, cx, a0, G, l int32
	var ah, cy, a1, a2, cz, cA, ai, cB, H, cC, cD, I, cE, t, cF, n int32
	var cG, cH, cI, cJ, cK, J, cL, cM, cN, cO, o, a3, a4, a5, cP, cQ int32
	var cR, cS, cT, cU, cV, a6, cW, cX, aj, K, cY, cZ, a7, a8, a9, ba int32
	var L, ak, al, bb, c0, N, c1, c2, bc, u, O, c3, bd, c4, be, c5 int32
	var c6, am, c7, bf, c8, c9, da, bg, an, db, dc, dd, de, df, dg, dh int32
	var P, di, dj, dk, bh, bi, dl, p, dm, dn, bj, bk, do, bl, dp, dq int32
	var dr, ds, dt, bm, du, dv, v, bn, dw, dx, dy, dz, dA, dB, dC, bo int32
	var dD, dE, ao, dF, bp, dG, dH, bq, dI, dJ, dK, dL, dM, dN, dO, br int32
	var dP, dQ, dR, bs, dS, e, dT, Q, dU, bt, dV, ap, aq, dW, dX, w int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, R, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bu, ee, ef, eg, eh, ei, ej, ek, bv, el, em, en, eo, ep, bw int32
	var eq, bx, ar, by, er, es, bz, as, x, et, eu, S, ev, ew, bA, at int32
	var bB, ex, ey, T, ez, U, eA, eB, eC, eD, eE, V, eF, eG, eH, eI int32
	var k, q, y, bC, eJ, eK, eL, eM, eN, eO, eP, au, eQ, r, eR, eS int32
	var bD, bE, bF, W, X, eT, av, bG, eU, bH, eV, eW, eX, bI, eY, bJ int32
	var Y, Z, eZ, e0, aw, e1, bK, e2, e3, bL, bM, bN, bO, e4, e5, e6 int32
	var e7, e8, e9, aa, fa, fb, fc, bP, fd, ax, fe, bQ, ff, fg, z, fh int32
	var fi, ab, fj, fk, fl, ay, fm, az, fn, f, fo, fp, fq, fr, fs, A int32
	var ft, fu, fv, fw, fx, aA, aB, bR, bS, bT, fy, fz, fA, fB, fC, fD int32
	var fE, aC, fF, fG, bU, aD, aE, fH, bV, bW, bX, bY, s, aF, aG, aH int32
	var bZ, fI, b0, fJ, aI, b1, ac, aJ, aK, B, aL, fK, b2, b3, fL, fM int32
	var ad, fN, C, fO, b4, fP, b5, fQ, b6, b7, fR, fS, fT, fU, fV, fW int32
	var D, fX, fY, fZ, b8, f0, aM, f1, b9, ca, aN, f2, f3, aO, f4, f5 int32
	var f6, f7, f8, f9, aP, ga, gb, gc, ae, aQ, aR, gd, ge, gf, gg, gh int32
	var gi, gj, aS, gk, cb, gl, gm, aT, gn, cc, gp, gq, cd, ce, gr, gs int32
	var gt, gu, gv, gw, aU, gx, gy, gz, gA, gB, g, h, i, j, gC, gD int32
	var gE, gF, gG, gH, af, gI, gJ, gK int32
	E = 0
	cf = m.G1
	if cf == 2 {
		goto n
	}
	c = l0
	aV = E
	aW = E
	aX = E
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	d = E
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	G = aV
	l = aW
	ah = aX
s:
	cy = m.G1
	a1 = 0
	if base.B2i32(cy == a1)|base.B2i32(d == a1) != 0 {
		goto t
	}
	ai = G
u:
	cB = m.G1
	if cB != 0 {
		goto v
	}
	H = base.B2i32(ai < 0)
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	I = H
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	t = I
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	p = l
C:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto D
	}
	bj = base.B2i32(p == 2)
E:
	if bj != 0 {
		goto F
	}
	bk = 1
G:
	if bk != 0 {
		goto H
	}
	ar = t
	by = p
I:
	er = m.G1
	if er == 0 {
		goto J
	}
	bz = ar
K:
	as = bz
	x = by
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	S = as
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	T = S
P:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	ax = T
R:
	fe = m.G1
	if fe == 0 {
		goto S
	}
T:
	bQ = ax
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	z = bQ
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	ab = c
Y:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	ay = ab
aa:
	fm = m.G1
	if fm == 0 {
		goto ab
	}
	az = ay
ac:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
	aM = az
ae:
	f1 = m.G1
	if f1 == 0 {
		goto af
	}
	b9 = aM
	ca = z
	aN = x
ag:
	f2 = m.G1
	if f2 == 0 {
		goto ah
	}
	aO = b9
ai:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = ck
	aV = cn
	aW = cl
	aX = cm
	goto o
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = j
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = g
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ah
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	m.StepsLeft = b
	return 0
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	d = cu
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = ag + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	cw = base.B2i32(aZ&32 == 0)
	if aZ&32 == 0 {
		goto am
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = cx
an:
	G = a0
	l = ag
	ah = cw
	goto s
am:
	a0 = aY
	goto an
t:
	a2 = 0
	m.StepsLeft = b - 1
	cz = Fn10151(m, 2642, G, -1, a2, 4)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = c
		h = G
		i = l
		j = a2
		goto a
	}
	ai = cz
	goto u
v:
	H = ai
	goto w
x:
	if H != 0 {
		b9 = c
		ca = H
		aN = l
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	cD = *(*int32)(unsafe.Add(a, _consts[73]))
	I = cD
	goto y
z:
	if I != 0 {
		as = I
		x = l
		goto L
	}
	t = 2
	goto A
B:
	n = 0
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	o = 28472224
	a3 = n
	a4 = n
	a5 = n
ap:
	cP = m.G1
	if cP == 2 {
		goto aq
	}
	a6 = n
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	ba = n
	L = a3
	ak = a4
	al = a5
	bb = n
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	u = L
	O = al
av:
	c3 = m.G1
	if u != 0 {
		goto aw
	}
	bd = 1
ax:
	if bd != 0 {
		goto ay
	}
	bf = u
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	bg = bf
aB:
	an = bg
e:
	db = m.G1
	if db == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dl = m.G1
	if dl == bi {
		g = c
		h = t
		i = l
		j = bi
		goto a
	}
	p = bh
	goto C
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = cL
	a3 = cN
	a4 = cO
	a5 = cM
	goto ap
aD:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ak
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bh = 0
	goto f
aq:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto ar
as:
	cX = m.G0
	aj = cX - 16
	m.G0 = aj
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = K
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	cZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	a7 = 2
	a8 = cY + cZ<<(uint(a7)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ba = a8
	L = a7
	ak = aj
	al = a9
	bb = base.B2i32(uint32(a8) <= uint32(a9))
	goto at
au:
	if bb == 0 {
		goto aE
	}
aF:
	if o == 0 {
		an = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	an = L
	goto e
aG:
	u = base.B2i32(o == 0)
	O = N
	goto av
aE:
	N = al
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if c2&128 == 0 {
		goto aG
	}
	bc = N + 28
	if uint32(bc) < uint32(ba) {
		N = bc
		goto aH
	}
	goto aF
aw:
	bd = c3
	goto ax
ay:
	c4 = m.G1
	be = 0
	if base.B2i32(c4 == be)|base.B2i32(a6 == be) != 0 {
		goto aI
	}
	am = u
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
aL:
	bf = am
	goto az
aI:
	m.StepsLeft = b - 1
	c5 = Fn11376(m, O)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aD
	}
	am = c5
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	goto aL
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	da = Fn7109(m, c9)
	a = m.M
	b = m.StepsLeft
	bg = da
	goto aB
aC:
	m.G0 = ak + 16
	bh = an
	goto f
D:
	bj = ah
	goto E
F:
	bk = dm
	goto G
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 2) != 0 {
		goto aM
	}
	e = t
aN:
	dT = m.G1
	if dT != 0 {
		goto aO
	}
	Q = base.B2i32(e == 0)
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aq = Q
aR:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 3) != 0 {
		goto aS
	}
aT:
	w = aq
c:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 4) != 0 {
		goto aU
	}
	bx = w
aV:
	ar = e
	by = bx
	goto I
aM:
	bl = 0
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	v = p
	bn = bl
aX:
	dw = m.G1
	if dw == 2 {
		goto aY
	}
	bo = bl
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	ao = bn
a1:
	dF = m.G1
	bp = 0
	if base.B2i32(dF == bp)|base.B2i32(bo == bp) != 0 {
		goto a2
	}
	bq = v
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		g = c
		h = t
		i = p
		j = 2
		goto a
	}
	e = bs
	goto aN
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bm)))
	dv = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	v = du
	bn = dv
	goto aX
a5:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(br))) = v
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ao
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	bs = 0
	goto g
aY:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bo = dC
	goto aZ
a0:
	m.StepsLeft = b - 1
	dE = Fn7579(m, v)
	a = m.M
	b = m.StepsLeft
	ao = dE
	goto a1
a2:
	m.StepsLeft = b - 1
	dG = Fn9510(m, ao, v)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a5
	}
	bq = dG
	goto a3
a4:
	bs = bq
	goto g
aO:
	Q = p
	goto aP
aQ:
	if Q != 0 {
		w = Q
		goto c
	}
	bt = e & 3
	if bt != 0 {
		w = bt
		goto c
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ap = dV & 8
	if ap != 0 {
		w = ap
		goto c
	}
	aq = ap
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		g = c
		h = e
		i = aq
		j = 3
		goto a
	}
	goto aT
aU:
	dZ = m.G1
	if dZ == 2 {
		goto a6
	}
	R = e
a7:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a8
	}
	bu = 0
a9:
	if base.B2i32(d6 == 0)|base.B2i32(bu == 0) != 0 {
		goto ba
	}
bb:
	ef = m.G1
	if ef == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		g = c
		h = e
		i = w
		j = 4
		goto a
	}
	bx = bw
	goto aV
a6:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	R = d5
	goto a7
bd:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bv
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = R
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bv
	bw = 0
	goto h
a8:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bu = ed
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn8316(m, R)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bd
	}
	goto bb
bc:
	bw = R
	goto h
J:
	*(*int32)(unsafe.Add(a, _consts[74])) = ar
	es = *(*int32)(unsafe.Add(a, _consts[73]))
	bz = es
	goto K
M:
	*(*int32)(unsafe.Add(a, _consts[73])) = as + 1
	eu = *(*int32)(unsafe.Add(a, _consts[75]))
	S = eu
	goto N
O:
	if S != 0 {
		bQ = S
		goto U
	}
	ew = m.G0
	bA = 16
	at = ew - bA
	m.G0 = at
	m.StepsLeft = b - 1
	bB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bB
	ex = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	m.G0 = at + bA
	T = ey
	goto P
Q:
	U = 0
	eA = m.G1
	if eA == 2 {
		goto be
	}
	k = T
	q = 27870368
	y = U
	bC = U
bf:
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	au = U
bh:
	eQ = m.G1
	if eQ != 0 {
		goto bi
	}
	r = base.B2i32(k == 0)
bj:
	eR = m.G1
	if eR == 0 {
		goto bk
	}
	bF = U
	W = y
	X = r
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
bn:
	eU = m.G1
	bH = 0
	if base.B2i32(eU == bH)|base.B2i32(au == bH) != 0 {
		goto bo
	}
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
br:
	eX = m.G1
	if eX == 0 {
		goto bs
	}
	Y = W
	Z = X
d:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
	aw = q
bu:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(au == 1) != 0 {
		goto bv
	}
bw:
	e3 = m.G1
	if e3 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		g = c
		h = T
		i = x
		j = 5
		goto a
	}
	ax = bP
	goto R
be:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	eG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	k = eF
	q = eG
	y = eI
	bC = eH
	goto bf
j:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bO
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bM
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bP = 0
	goto i
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	au = eP
	goto bh
bi:
	r = bC
	goto bj
bk:
	if r != 0 {
		Y = y
		Z = r
		goto d
	}
	if k&3 != 0 {
		Y = y
		Z = r
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if eS&31 != 12 {
		Y = y
		Z = r
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	bE = bD & -2
	bF = bE
	W = bD
	X = bE
	goto bl
bm:
	av = bF
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == av {
		goto br
	}
	bG = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if bG != 0 {
		av = bG
		goto by
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5076(m, X, q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bL = q
		bM = W
		bN = X
		bO = 0
		goto j
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bI = k + 20
	if W&1 != 0 {
		goto bz
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = eY
bA:
	bP = bJ
	goto i
bz:
	bJ = bI
	goto bA
bt:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = e0
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5077(m, k, aw)
	a = m.M
	b = m.StepsLeft
	bK = 1
	e2 = m.G1
	if e2 == bK {
		bL = aw
		bM = Y
		bN = Z
		bO = bK
		goto j
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[75])) = ax
	goto T
V:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	z = base.B2i32(fg != 1)
	goto W
X:
	if z != 0 {
		az = c
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = fi
	goto Y
Z:
	m.StepsLeft = b - 1
	fk = Fn11033(m, ab)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = ab
		h = z
		i = x
		j = 6
		goto a
	}
	ay = fk
	goto aa
ab:
	m.StepsLeft = b
	return ay
ad:
	f = 0
	fo = m.G1
	if fo == 2 {
		goto bB
	}
	aA = f
	aB = f
	bR = f
	bS = f
	bT = f
bC:
	fy = m.G1
	if fy == 2 {
		goto bD
	}
	aC = f
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	bY = f
	s = bR
	aF = bS
	aG = f
	aH = bT
	bZ = f
bG:
	fI = m.G1
	if fI == 0 {
		goto bH
	}
	aL = s
bI:
	fK = m.G1
	b2 = 0
	if base.B2i32(fK == b2)|base.B2i32(aC == b2) != 0 {
		goto bJ
	}
bK:
	fM = m.G1
	if fM == 0 {
		goto bL
	}
	ad = aL
bM:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aC == 1) != 0 {
		goto bN
	}
	b5 = ad
bO:
	fQ = m.G1
	if fQ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f0 = m.G1
	if f0 == 1 {
		g = az
		h = z
		i = x
		j = 7
		goto a
	}
	aM = b8
	goto ae
bB:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aA = ft
	aB = fu
	bR = fv
	bS = fx
	bT = fw
	goto bC
l:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = b7
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aF
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 20
	b8 = 0
	goto k
bD:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aC = fE
	goto bE
bF:
	fG = m.G0
	bU = 16
	aD = fG - bU
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	fH = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(fH+bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = bW & 2147418113
	bY = base.B2i32(bX == 858980353)
	s = bV
	aF = aE
	aG = bX
	aH = aD
	bZ = bW
	goto bG
bH:
	if bY != 0 {
		B = s
		goto b
	}
	if aG == 1145307137 {
		B = s
		goto b
	}
	if bZ&2 == 0 {
		goto bQ
	}
	ac = s
	aJ = aG
bR:
	if aJ == 858980353 {
		B = ac
		goto b
	}
	if aJ == 1145307137 {
		B = ac
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ac-4)))
	if aK != 0 {
		ad = aK
		goto bM
	}
	B = aK
b:
	aL = B
	goto bI
bQ:
	b0 = s
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b0-4)))
	aI = fJ & -4
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b1&2 == 0 {
		b0 = aI
		goto bS
	}
	ac = aI
	aJ = b1 & 2147418113
	goto bR
bJ:
	b3 = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, b3)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		b6 = aL
		b7 = b3
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	C = 0
	m.StepsLeft = b - 1
	fO = Fn11032(m, aF, ad, aA, aB, C, C, C, C, C)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fP = m.G1
	if fP == b4 {
		b6 = ad
		b7 = b4
		goto l
	}
	b5 = fO
	goto bO
bP:
	m.G0 = aH + 16
	b8 = b5
	goto k
af:
	m.StepsLeft = b
	return aM
ah:
	f3 = *(*int32)(unsafe.Add(a, _consts[76]))
	aO = f3
	goto ai
aj:
	f5 = m.G1
	if f5 == 2 {
		goto bT
	}
	ae = 25340456
	aQ = aO
	aR = aN
bU:
	gd = m.G1
	if gd == 2 {
		goto bV
	}
	aS = 0
bW:
	gk = m.G1
	cb = 0
	if base.B2i32(gk == cb)|base.B2i32(aS == cb) != 0 {
		goto bX
	}
	aT = ae
bY:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aS == 1) != 0 {
		goto bZ
	}
b0:
	gq = m.G1
	if gq == 0 {
		goto b1
	}
b2:
	gA = m.G1
	if gA == 1 {
		g = aO
		h = ca
		i = aN
		j = 8
		goto a
	}
	goto ak
bT:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	gb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ae = ga
	aQ = gb
	aR = gc
	goto bU
m:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ce
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cd
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto b2
bV:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aS = gj
	goto bW
bX:
	m.StepsLeft = b - 1
	gl = Fn5172(m, ae, aQ, aR)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		cd = ae
		ce = 0
		goto m
	}
	aT = gl
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5210(m, aT)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gp = m.G1
	if gp == cc {
		cd = aT
		ce = cc
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, I, ab, ac, ad, J, ae, af, ag, ah, ai, a3, a4, a5, a6, a7 int32
	var a8, a9, K, ba, bb, aj, L, s, bc, N, ak, p, al, bd, t, am int32
	var be, i, O, an, bf, P, Q, u, R, bg, bh, ao, bi, bj, bk, bl int32
	var ap, bm, aq, bn, ar, as, at, S, au, av, q, r, T, U, v, w int32
	var aw, ax, h, bo, ay, g, x, bp, V, bq, y, W, br, d, bs, bt int32
	var bu, X, Y, Z, az, bv, bw, bx, j, by, aA, aB, aC, z, aD, aa int32
	var bz, aE, k, l, n, A, B, C, bA, aF, bB, bC, o, aG, aH, bD int32
	var bE, bF, D, E, bG, aI, bH, bI, F, G, H, bJ, aJ, bK, aK, aL int32
	var aM, aN, bL, bM, bN, bO, bP, bQ, e, bR, bS, bT int32
	var bU int64
	f = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	I = l0
	ab = l1
	ac = f
	ad = f
	J = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	K = f
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	L = ae
	s = ah
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	au = ad
	av = J
	q = L
	r = ag
	T = ai
m:
	U = I
	v = ab
	w = ac
	aw = au
	ax = av
	h = af
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto o
	}
	g = aw
	x = ax
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	y = w
	W = x
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	A = y
	B = W
	C = h
t:
	bA = m.G1
	aF = 0
	if base.B2i32(bA == aF)|base.B2i32(K == aF) != 0 {
		goto u
	}
v:
	bC = m.G1
	if bC == 0 {
		F = A
		G = B
		H = C
		goto b
	}
	o = A
	aG = B
	aH = C
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	D = aG
	E = aH
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(K == 1) != 0 {
		goto z
	}
A:
	bI = m.G1
	if bI == 0 {
		goto B
	}
C:
	F = o
	G = D
	H = E
b:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
c:
	bK = m.G1
	if bK == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 40
	aS = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = aT
	ab = a2
	ac = aU
	ad = aV
	J = aW
	ae = aX
	af = aY
	ag = aZ
	ah = a0
	ai = a1
	goto g
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aN
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 40
	m.StepsLeft = b
	return
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto i
j:
	bb = m.G0
	aj = bb - 16
	m.G0 = aj
	L = base.B2i32(I <= 0)
	s = aj
	goto k
l:
	if L != 0 {
		goto c
	}
	N = 0
	ak = *(*int32)(unsafe.Add(a, _consts[32]))
	if ak == N {
		goto G
	}
	i = ak
	O = J
H:
	an = i + 156
	if i != 0 {
		goto I
	}
J:
	P = i
	Q = O
	u = i
	R = an
e:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bg == 1 {
		goto K
	}
L:
	if u == 0 {
		goto M
	}
	ap = u + 328
N:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bm
O:
	ar = P
	as = Q
	at = R
	S = aq
P:
	au = ar
	av = as
	q = S
	r = at
	T = S + 16
	goto m
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(i+328)))
	ar = i
	as = O
	at = an
	S = bn
	goto P
G:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	al = 156
	bd = base.B2i32(p == 0)
	if p == 0 {
		P = p
		Q = bd
		u = N
		R = al
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(p+28)))
	am = base.B2i32(t == 0)
	if t == 0 {
		P = t
		Q = am
		u = N
		R = al
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(t+12)))
	i = be
	O = am
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, _consts[69]))
	if bf == 0 {
		goto Q
	}
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = bh + 616
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bi != 0 {
		ap = ao
		goto N
	}
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	aq = bl
	goto O
o:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	g = ay
	x = base.B2i32(ay == 0)
	goto p
q:
	if x != 0 {
		F = w
		G = x
		H = h
		goto b
	}
	V = g & 3
	if V != 0 {
		F = w
		G = V
		H = h
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	y = bq
	W = V
	goto r
s:
	if y != 0 {
		o = y
		aG = W
		aH = h
		goto w
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	bs = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		k = d
		l = bs
		n = h
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if bt != 0 {
		goto R
	}
	bw = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = d
		l = bw
		n = h
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	j = bx
S:
	bU = *(*int64)(unsafe.Add(a, uint32(j+8)))
	by = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aA = base.I32_wrap_i64(int64(uint64(bU*base.I64_extend_i32_u(g-by)) >> 48))
	aB = int32(1) << (uint(aA) % 32)
	aC = j + int32(uint32(aA)>>3)&8188 + 1852
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB & z
	if aD != 0 {
		k = j
		l = aD
		n = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = int32(int64(z) | int64(aB))
	aa = j + 24
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aE = bz + 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(aE)
	k = aa
	l = aE
	n = z
a:
	A = k
	B = l
	C = n
	goto t
R:
	bu = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = d
		l = bu
		n = h
		goto a
	}
	X = 0
	Y = base.B2i32(d&128 == X)
	Z = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	az = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	bv = base.B2i32(Y&base.B2i32(q != az) == X)
	if Y&base.B2i32(q != az) == X {
		j = Z
		goto S
	}
	k = Z
	l = bv
	n = Y
	goto a
u:
	m.StepsLeft = b - 1
	Fn5666(m, q, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aK = A
		aL = B
		aM = C
		aN = 0
		goto d
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = bF
	E = bE
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, g, E)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bH = m.G1
	if bH == aI {
		aK = o
		aL = D
		aM = E
		aN = aI
		goto d
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	goto C
D:
	aJ = U - 1
	if aJ != 0 {
		U = aJ
		v = v + 4
		w = F
		aw = g
		ax = G
		h = H
		goto n
	}
	goto c
E:
	m.G0 = s + 16
	goto F
}
func Fn5707(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var i, b, v, j, e, k, an, ao, ap, w, x, y, z, aq, p, A int32
	var B, C, ar, D, as, E, at, f, F, l, au, G, q, H, I, J int32
	var K, L, N, av, O, aw, P, ax, g, Q, n, ay, R, S, d, T int32
	var U, V, W, az, aA, X, aB, Y, r, Z, aa, ab, ac, aC, ad, aD int32
	var ae, aE, s, aF, af, ag, aG, ah, aH, ai, aI, h, aJ, aj, ak, aK int32
	var t, al, aL, u, am, o int64
	i = l1 & -65536
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int64)(unsafe.Add(a, uint32(b+8)))
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = base.I32_wrap_i64(int64(uint64(t*base.I64_extend_i32_u(l1-v)) >> 48))
	e = int32(1) << (uint(j) % 32)
	k = int32(uint32(j) >> 5)
	an = *(*int32)(unsafe.Add(a, uint32(b+k<<2+60)))
	if e&an == 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return
d:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao&32 != 0 {
		goto f
	}
	J = b + 2108
	K = int32(uint32(j) >> 2)
	L = J + K&16376
	N = int32(int64(e) ^ int64(int32(-1)))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N & av
	O = J + (K|4)&16380
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aw & N
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P&256 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = ax
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = g & -33
	if g != Q {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int64)(unsafe.Add(a, uint32(S+8)))
	h = S
	o = aL
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = base.I32_wrap_i64(int64(uint64(o*base.I64_extend_i32_u(l1-aJ)) >> 48))
	ak = h + int32(uint32(aj)>>3)&8188 + 60
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = int32(int64(aK) | int64(int32(1)<<(uint(aj)%32)))
	goto e
b:
	W = d + 316
	az = *(*int32)(unsafe.Add(a, uint32(W+U<<2)))
	if az&T != 0 {
		goto k
	}
l:
	Y = base.I32_wrap_i64(int64(uint64(u*base.I64_extend_i32_u(l1-V)) >> 48))
	r = int32(1) << (uint(Y) % 32)
	Z = int32(uint32(Y) >> 5)
	aa = W + Z<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if r&ab == 0 {
		goto m
	}
n:
	ac = d + 572
	aC = *(*int32)(unsafe.Add(a, uint32(ac+Z<<2)))
	if r&aC != 0 {
		goto o
	}
	ad = d + 28
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = 4
	aE = aD | ae
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aE)
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int64)(unsafe.Add(a, uint32(s+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	af = base.I32_wrap_i64(int64(uint64(am*base.I64_extend_i32_u(l1-aF)) >> 48))
	ag = ac + int32(uint32(af)>>3)&8188
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = int32(int64(aG) | int64(ah<<(uint(af)%32)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ai = aH + 792
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + ah
	h = s
	o = am
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P & -289
	h = b
	o = t
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E & -289
	d = b
	T = e
	U = k
	V = v
	u = t
	goto b
f:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1400))))
	if ap != 0 {
		goto c
	}
	w = b + k<<2 + 1084
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x&e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x & int32(int64(e)^int64(int32(-1)))
c:
	y = 2
	z = b + k<<(uint(y)%32) + 572
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	p = int32(int64(e) ^ int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aq & p
	A = b + 2108
	B = int32(uint32(j) >> (uint(y) % 32))
	C = A + B&16376
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ar & p
	D = A + (B|4)&16380
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as & p
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E&256 == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = at
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = f & -33
	if f != F {
		goto r
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int64)(unsafe.Add(a, uint32(q+8)))
	H = *(*int32)(unsafe.Add(a, uint32(q+4)))
	I = base.I32_wrap_i64(int64(uint64(al*base.I64_extend_i32_u(l1-H)) >> 48))
	d = q
	T = int32(1) << (uint(I) % 32)
	U = int32(uint32(I) >> 5)
	V = H
	u = al
	goto b
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = base.B2i32(l == f)
	if l == f {
		goto t
	}
	G = l
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if au == 0 {
		f = l
		goto q
	}
	goto s
t:
	G = F
	goto u
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = base.B2i32(n == g)
	if n == g {
		goto v
	}
	R = n
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if ay == 0 {
		g = n
		goto h
	}
	goto j
v:
	R = Q
	goto w
k:
	aA = *(*int32)(unsafe.Add(a, uint32(d+36)))
	X = aA + 804
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB - 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(aa))) = int32(int64(r) | int64(ab))
	goto n
o:
	h = d
	o = u
	goto a
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aG, aH, aI, aJ, aK, o, aL, aM, aN, aO, aP, aQ, j, e, b int32
	var ad, ae, af, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, P, Q, ag int32
	var R, ah, a0, C, a1, D, a2, a3, ai, a4, a5, a6, a7, aj, a8, ak int32
	var a9, al, i, S, y, ba, am, T, bb, an, bc, bd, E, be, ao, bf int32
	var bg, ap, bh, bi, F, bj, aq, bk, U, bl, ar, G, H, bm, bn, bo int32
	var p, bp, bq, f, br, z, A, as, bs, bt, bu, l, bv, at, au, av int32
	var g, h, bw, bx, V, by, bz, bA, bB, bC, q, bD, bE, bF, bG, bH int32
	var bI, n, I, W, J, aw, ax, bJ, bK, bL, bM, bN, bO, bP, ay, bQ int32
	var bR, az, K, d, bS, aA, aB, bT, aC, X, Y, Z, bU, aD, bV, bW int32
	var aa, bX, bY, bZ, ab, b0, b1, b2, b3, b4, b5, b6, r, b7, b8, b9 int32
	var aE, ca, aF, cb, s, L, N, cc, cd, ce, ac, cf, cg, ch, t, u int32
	var v, w, ci, cj, ck, cl, cm, cn, x, co, cp, cq int32
	var O int64
	B = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	j = l0
	e = l1
	b = l2
	ad = B
	ae = B
	af = B
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	k = B
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	i = ad
	S = ae
	y = af
m:
	ba = m.G1
	if ba|S == 0 {
		goto n
	}
	T = S
o:
	bb = m.G1
	an = 0
	if base.B2i32(bb == an)|base.B2i32(k == an) != 0 {
		goto p
	}
	E = T
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bg = m.G1
	if bg == 0 {
		goto c
	}
	ap = E
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	F = ap
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	G = i
	H = F
x:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	p = G
z:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	au = p
	av = H
B:
	g = au
	h = av
a:
	bw = m.G1
	if bw == 0 {
		goto C
	}
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aF = e
F:
	cb = m.G1
	if cb == 0 {
		goto c
	}
	s = aF
	L = g
	N = h
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
	ac = N
H:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 5) != 0 {
		goto I
	}
c:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	j = aL
	e = aQ
	b = aM
	ad = aN
	ae = aO
	af = aP
	goto i
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = w
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = y
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = c
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto k
l:
	aZ = m.G0
	P = aZ - 16
	m.G0 = P
	Q = 0
	ag = *(*int32)(unsafe.Add(a, _consts[32]))
	if ag == Q {
		goto K
	}
	C = ag
L:
	if C != 0 {
		goto M
	}
N:
	D = C
e:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if a2 == 1 {
		goto O
	}
P:
	if D == 0 {
		goto Q
	}
	aj = D + 328
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a8
S:
	al = ak
T:
	i = al
	S = base.B2i32(b == 0)
	y = P
	goto m
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(C+328)))
	al = a9
	goto T
K:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = R
	if R == 0 {
		D = Q
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if ah == 0 {
		D = Q
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	C = a0
	goto L
M:
	a1 = *(*int32)(unsafe.Add(a, _consts[69]))
	if a1 == 0 {
		goto U
	}
	goto N
O:
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = a3 + 616
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a4 != 0 {
		aj = ai
		goto R
	}
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	ak = a7
	goto S
n:
	am = base.B2i32(b&3 == 0)
	if b&3 == 0 {
		ap = am
		goto t
	}
	T = am
	goto o
p:
	m.StepsLeft = c - 1
	bc = Fn5789(m, j, e, b)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = e
		u = i
		v = T
		w = 0
		goto b
	}
	E = bc
	goto q
r:
	m.StepsLeft = c - 1
	Fn5790(m, j, e, b, E)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bf = m.G1
	if bf == ao {
		t = e
		u = i
		v = E
		w = ao
		goto b
	}
	goto s
u:
	bi = *(*int32)(unsafe.Add(a, uint32(i+536)))
	F = base.B2i32(uint32(b) < uint32(bi))
	goto v
w:
	if F != 0 {
		g = i
		h = F
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+540)))
	bk = base.B2i32(uint32(aq) < uint32(b))
	if uint32(aq) < uint32(b) {
		g = i
		h = bk
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+524)))
	if U != 0 {
		goto V
	}
	ar = 0
W:
	G = ar
	H = U + 8
	goto x
V:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	ar = bl
	goto W
y:
	m.StepsLeft = c - 1
	bn = Fn12648(m, b, H, G, 4, 2799)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		t = e
		u = G
		v = H
		w = 2
		goto b
	}
	p = bn
	goto z
A:
	bq = base.B2i32(p == 0)
	if p == 0 {
		g = p
		h = bq
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	br = base.B2i32(f == 0)
	if f == 0 {
		g = f
		h = br
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f+18))))
	if z == 0 {
		g = f
		h = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(b) < uint32(A) {
		g = f
		h = z
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(f+16))))
	bs = base.B2i32(uint32(A+as*z) <= uint32(b))
	if uint32(A+as*z) <= uint32(b) {
		g = f
		h = bs
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(f+8)))
	bt = base.B2i32(uint64(O) <= uint64(O*base.I64_extend_i32_u(b-A)&281474976710655))
	if uint64(O) <= uint64(O*base.I64_extend_i32_u(b-A)&281474976710655) {
		g = f
		h = bt
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	l = bu & 31
	bv = base.B2i32(30 < uint32(l))
	if 30 < uint32(l) {
		s = e
		L = l
		N = bv
		goto d
	}
	at = base.B2i32(int32(1)<<(uint(l)%32)&1610612737 == 0)
	if int32(1)<<(uint(l)%32)&1610612737 == 0 {
		s = e
		L = l
		N = at
		goto d
	}
	au = l
	av = at
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	goto D
E:
	V = 0
	by = m.G1
	if by == 2 {
		goto X
	}
	n = j
	I = e
	W = 25223887
	J = y
	aw = V
	ax = V
Y:
	bJ = m.G1
	if bJ == 2 {
		goto Z
	}
	ay = V
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	K = aw
	d = ax
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	Y = I
	Z = K
ae:
	bU = m.G1
	aD = 0
	if base.B2i32(bU == aD)|base.B2i32(ay == aD) != 0 {
		goto af
	}
	aa = Z
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
ai:
	ab = aa
f:
	b0 = m.G1
	if b0 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G1
	if ca == 1 {
		t = e
		u = g
		v = h
		w = 3
		goto b
	}
	aF = aE
	goto F
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	n = bD
	I = bE
	W = bF
	J = bG
	aw = bI
	ax = bH
	goto Y
ak:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = Z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	aE = 0
	goto g
Z:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ay = bP
	goto aa
ab:
	bR = m.G0
	az = bR - 32
	m.G0 = az
	K = base.B2i32(n == 0)
	d = az
	goto ac
ad:
	if K == 0 {
		goto al
	}
	aB = K
am:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	bT = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4427
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	if n != 0 {
		goto an
	}
	X = aC
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	Y = d + 4
	Z = aB
	goto ae
al:
	aA = -1
	if I <= 0 {
		ab = aA
		goto f
	}
	aB = aA
	goto am
an:
	X = I - 1
	goto ao
af:
	m.StepsLeft = c - 1
	bV = Fn9360(m, Y, W, J)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ak
	}
	aa = bV
	goto ag
ah:
	if n == 0 {
		ab = aa
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(bZ)
	goto ai
aj:
	m.G0 = d + 32
	aE = ab
	goto g
G:
	m.StepsLeft = c - 1
	cd = Fn5789(m, j, s, b)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = s
		u = L
		v = N
		w = 4
		goto b
	}
	ac = cd
	goto H
I:
	m.StepsLeft = c - 1
	Fn5790(m, j, s, b, ac)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		t = s
		u = L
		v = ac
		w = 5
		goto b
	}
	goto c
J:
	m.G0 = y + 16
	m.StepsLeft = c
	return j
}
func Fn6096(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bt, bu, bv, bw, bx, d, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, P, aE, ah, aF, G, H, Q, I, J, K, bI, bJ, bK, bL, bM int32
	var bN, bO, l, bP, bQ, ai, aG, bR, aj, aH, bS, bT, R, g, bU, bV int32
	var ak, aI, bW, aJ, bX, bY, S, aK, aL, aM, bZ, aN, aO, al, T, b0 int32
	var aP, U, b1, b2, b3, b4, b5, o, b6, b7, b8, b9, ca, cb, V, am int32
	var an, ao, ap, aQ, cc, cd, ce, cf, cg, ch, ci, aR, cj, ck, aq, cl int32
	var aS, cm, cn, aT, co, cp, cq, cr, cs, ct, cu, p, cv, cw, cx, aU int32
	var cy, ar, cz, W, aV, as, cA, cB, X, Y, cC, Z, cD, cE, cF, cG int32
	var cH, q, cI, cJ, cK, cL, cM, cN, r, aa, ab, aW, aX, aY, cO, cP int32
	var cQ, cR, cS, cT, cU, at, cV, cW, ac, aZ, a0, cX, cY, cZ, ad, L int32
	var au, c0, a1, a2, c1, c2, j, c3, c4, a3, s, av, ae, aw, c5, a4 int32
	var a5, a6, a7, c6, a8, a9, ba, bb, bc, c7, bd, c8, c9, be, bf, bg int32
	var bh, bi, da, db, dc, dd, de, df, t, dg, dh, di, bj, bk, dj, h int32
	var dk, bl, ax, dl, dm, dn, k, do, bm, u, N, i, bn, v, bo, ay int32
	var dp, af, dq, dr, ds, bp, bq, dt, e, az, du, dv, dw, n, dx, O int32
	var dy, dz, dA, dB, ag, dC, br, aA, dD, dE, dF, bs, aB, aC, dG, aD int32
	var dH, w, x, y, z, A, B, C, D, E, F, dI, dJ, dK, dL, dM int32
	var dN, f, dO, dP, dQ int32
	c = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	P = l0
	aE = c
	ah = c
	aF = c
	G = c
	H = c
	Q = c
	I = c
	J = c
	K = c
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	l = c
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	R = aE
	g = aF
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	al = R
	T = ah
p:
	b0 = m.G1
	aP = 0
	if base.B2i32(b0 == aP)|base.B2i32(l == aP) != 0 {
		goto q
	}
	ar = Q
r:
	cz = m.G1
	if cz == 0 {
		aD = ar
		goto c
	}
	W = al
	aV = T
	as = ar
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	X = P
	Y = aV
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	h = as
w:
	dk = m.G1
	if dk == 0 {
		goto x
	}
	ax = X
y:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	k = I
A:
	do = m.G1
	if do == 0 {
		goto B
	}
	bm = ax
	u = J
	N = K
C:
	i = bm
	bn = W
	v = Y
	bo = G
	ay = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto E
	}
	e = bn
	az = bo
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	n = az
H:
	dx = m.G1
	if dx != 0 {
		goto I
	}
	O = base.B2i32(n == 2)
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
L:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	ag = O
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	aA = ag
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 5) != 0 {
		goto Q
	}
	bs = e
R:
	aB = bs
	aC = aA
d:
	dG = m.G1
	if dG == 0 {
		goto S
	}
	aD = h
c:
	dH = m.G1
	if dH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 40
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = by
	aE = bH
	ah = bz
	aF = bA
	G = bB
	H = bC
	Q = bG
	I = bD
	J = bE
	K = bF
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = F
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = E
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 40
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
	l = bO
	goto l
m:
	bQ = m.G0
	ai = 16
	aG = bQ - ai
	m.G0 = aG
	bR = m.G0
	aj = bR - ai
	m.G0 = aj
	m.StepsLeft = b - 1
	aH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	bT = Fn10781(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + ai
	R = base.B2i32(bT != 0)
	g = aG
	goto n
o:
	if R != 0 {
		W = R
		aV = ah
		as = Q
		goto s
	}
	bV = m.G0
	ak = bV - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aI
	bW = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aJ = Fn10805(m, bW)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto U
	}
	S = 0
V:
	m.G0 = ak + 16
	aK = 0
	aL = base.B2i32(S&1 == aK)
	if aL == aK {
		goto W
	}
	m.StepsLeft = b - 1
	bZ = Fn9954(m, S)
	a = m.M
	b = m.StepsLeft
	aN = aL
	aO = bZ
X:
	al = aN
	T = aO
	goto p
U:
	bX = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+32)))
	S = bY
	goto V
W:
	aM = S << 8
	aN = aM
	aO = aM | 14
	goto X
q:
	U = 0
	b1 = m.G1
	if b1 == 2 {
		goto Y
	}
	V = P
	am = T
	an = U
	ao = U
	ap = 3041
	aQ = U
Z:
	cc = m.G1
	if cc == 2 {
		goto aa
	}
	aR = U
ab:
	cj = m.G1
	if cj == 0 {
		goto ac
	}
	aq = aQ
ad:
	cl = m.G1
	aS = 0
	if base.B2i32(cl == aS)|base.B2i32(aR == aS) != 0 {
		goto ae
	}
	aT = V
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		w = P
		x = al
		y = T
		z = G
		A = H
		B = Q
		C = I
		D = J
		E = K
		F = 0
		goto a
	}
	ar = aU
	goto r
Y:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	V = b6
	am = b7
	an = b8
	ao = b9
	ap = ca
	aQ = cb
	goto Z
ah:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aq
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	aU = 0
	goto e
aa:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aR = ci
	goto ab
ac:
	m.StepsLeft = b - 1
	ck = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	aq = ck
	goto ad
ae:
	m.StepsLeft = b - 1
	cm = Fn4870(m, V, am, an, ao, ap, aq)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ah
	}
	aT = cm
	goto af
ag:
	aU = aT
	goto e
t:
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	X = cB
	Y = 0
	goto u
v:
	Z = 0
	cD = m.G1
	if cD == 2 {
		goto ai
	}
	r = X
	aa = 8
	ab = 40
	aW = Z
	aX = Z
	aY = Z
aj:
	cO = m.G1
	if cO == 2 {
		goto ak
	}
	at = Z
al:
	cV = m.G1
	if cV == 0 {
		goto am
	}
	ad = aW
	L = aX
	au = aY
an:
	c0 = m.G1
	a1 = 0
	if base.B2i32(c0 == a1)|base.B2i32(at == a1) != 0 {
		goto ao
	}
	j = ab
ap:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto aq
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if j&3 != 0 {
		av = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s&31 != 26 {
		av = s
		goto b
	}
	if s&127002 == 53274 {
		av = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s & -131078
	a5 = s
	a6 = a3
	a7 = L
ar:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	a8 = a5
	a9 = a6
	ba = a7
	bb = base.B2i32(c6&64 == 0)
as:
	if bb != 0 {
		goto at
	}
	bc = 1
au:
	if bc != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = 1
	dj = m.G1
	if dj == bk {
		w = X
		x = W
		y = Y
		z = G
		A = H
		B = as
		C = I
		D = J
		E = K
		F = bk
		goto a
	}
	h = bj
	goto w
ai:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cI
	aa = cN
	ab = cJ
	aW = cK
	aX = cL
	aY = cM
	goto aj
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bi
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bj = 0
	goto f
ak:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	at = cU
	goto al
am:
	cW = m.G0
	ac = cW - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aZ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aZ
	a0 = 12
	cX = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+a0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+328)))
	ad = ac
	L = cZ
	au = ac + a0
	goto an
ao:
	a2 = 1
	m.StepsLeft = b - 1
	c1 = Fn5599(m, L, r, aa, a2, ab, au)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == a2 {
		be = r
		bf = aa
		bg = ab
		bh = L
		bi = 0
		goto g
	}
	j = c1
	goto ap
aq:
	a8 = r
	a9 = aa
	ba = L
	bb = r
	goto as
b:
	ae = int32(uint32(a3-12) >> 2)
	aw = 127
	c5 = base.B2i32(uint32(ae) < uint32(aw))
	if uint32(ae) < uint32(aw) {
		goto ay
	}
	a4 = aw
az:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = a4<<19 | 1610612736
	a5 = av
	a6 = ae
	a7 = c5
	goto ar
ay:
	a4 = ae
	goto az
at:
	bc = c3
	goto au
av:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(at == 1) != 0 {
		goto aA
	}
aB:
	goto aw
aA:
	m.StepsLeft = b - 1
	Fn5600(m, j)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		be = a8
		bf = a9
		bg = j
		bh = ba
		bi = bd
		goto g
	}
	goto aB
ax:
	m.G0 = ad + 16
	bj = j
	goto f
x:
	bl = h + 12
	*(*int64)(unsafe.Add(a, uint32(bl))) = 2
	ax = bl
	goto y
z:
	m.StepsLeft = b - 1
	dm = Fn6024(m, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		w = ax
		x = W
		y = Y
		z = G
		A = H
		B = h
		C = I
		D = J
		E = K
		F = 2
		goto a
	}
	k = dm
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	bm = 0
	u = k + 12
	N = k + 20
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af&8192 == 0 {
		goto aC
	}
	ds = base.B2i32(uint32(i) < uint32(int32(uint32(af)>>15)&127))
	if uint32(i) < uint32(int32(uint32(af)>>15)&127) {
		bp = u
		bq = ds
		goto h
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	aD = h
	goto c
h:
	dt = *(*int32)(unsafe.Add(a, uint32(bp+v)))
	e = dt
	az = bq
	goto F
aC:
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if dq <= i {
		goto aD
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	bp = dr
	bq = af
	goto h
G:
	m.StepsLeft = b - 1
	dv = Fn6081(m, i, e)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		w = i
		x = e
		y = v
		z = az
		A = ay
		B = h
		C = k
		D = u
		E = N
		F = 3
		goto a
	}
	n = dv
	goto H
I:
	O = ay
	goto J
K:
	if O != 0 {
		aB = e
		aC = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto L
M:
	m.StepsLeft = b - 1
	dA = Fn11035(m, 2, g)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		w = i
		x = e
		y = v
		z = n
		A = O
		B = h
		C = k
		D = u
		E = N
		F = 4
		goto a
	}
	ag = dA
	goto N
O:
	br = base.B2i32(ag&-3 == 0)
	if ag&-3 == 0 {
		aB = e
		aC = br
		goto d
	}
	aA = br
	goto P
Q:
	m.StepsLeft = b - 1
	dE = Fn5990(m, h, e, n)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		w = i
		x = e
		y = v
		z = n
		A = aA
		B = h
		C = k
		D = u
		E = N
		F = 5
		goto a
	}
	bs = dE
	goto R
S:
	i = i + 1
	bn = aB
	v = v + 4
	bo = n
	ay = aC
	goto D
T:
	m.G0 = g + 16
	m.StepsLeft = b
	return aD
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dg, dh, di, dj, dk, s, dl, dm, dn, do, dp, dq, dr, ds, Y int32
	var p, aJ, aK, bF, bG, bH, x, dt, du, dv, dw, dx, dy, dz, d, dA int32
	var bI, bJ, dB, aL, y, z, dC, bK, aM, dD, dE, dF, dG, dH, Z, dI int32
	var dJ, dK, dL, H, aN, bL, aO, dM, dN, dO, dP, dQ, dR, dS, aa, dT int32
	var dU, aP, w, dV, bM, dW, dX, aQ, dY, bN, dZ, bO, ab, ac, d0, d1 int32
	var bP, d2, I, d3, d4, aR, d5, d6, d7, bQ, d8, aS, aT, aU, d9, ea int32
	var eb, ec, ed, ee, ad, ef, eg, eh, bR, ei, c, ej, ek, J, el, bS int32
	var em, en, bT, eo, aV, ep, A, eq, bU, er, es, et, eu, ev, bV, ew int32
	var ex, ae, bW, ey, ez, eA, eB, eC, eD, eE, bX, eF, eG, bY, K, eH int32
	var eI, aW, bZ, eJ, aX, b0, aY, eK, b1, eL, eM, aZ, eN, eO, eP, eQ int32
	var eR, eS, eT, b2, eU, eV, eW, b3, eX, k, eY, b4, eZ, e0, e1, e2 int32
	var e3, a0, e4, e5, e6, af, a1, b5, e7, e8, e9, fa, fb, fc, fd, b6 int32
	var fe, ff, a2, fg, b7, b8, fh, fi, b9, fj, fk, fl, fm, fn, fo, fp int32
	var a3, fq, fr, fs, ca, ft, l, fu, fv, fw, fx, a4, fy, a5, fz, fA int32
	var fB, fC, fD, cb, fE, fF, a6, a7, fG, fH, fI, fJ, fK, fL, fM, a8 int32
	var fN, cc, fO, fP, a9, fQ, fR, cd, fS, ag, fT, ce, fU, fV, cf, cg int32
	var ch, fW, fX, fY, fZ, f0, f1, ci, f2, f3, f4, cj, f5, ah, f6, B int32
	var f7, f8, f9, ga, gb, L, gc, gd, ge, gf, gg, r, ba, bb, N, ck int32
	var gh, gi, gj, gk, gl, gm, gn, bc, gp, C, gq, gr, cl, cm, cn, ai int32
	var aj, gs, bd, co, gt, cp, gu, gv, gw, cq, gx, cr, gy, gz, ak, al int32
	var gA, cs, gB, gC, ct, cu, cv, gD, gE, gF, gG, gH, gI, O, gJ, gK int32
	var gL, cw, gM, q, gN, gO, am, cx, gP, an, gQ, gR, gS, gT, gU, be int32
	var gV, gW, gX, n, P, cy, gY, gZ, g0, g1, g2, g3, g4, ao, g5, D int32
	var g6, g7, cz, cA, Q, R, cB, g8, bf, cC, g9, cD, ha, hb, hc, cE int32
	var hd, cF, he, ap, hf, cG, hg, hh, S, aq, ar, hi, hj, hk, bg, bh int32
	var bi, bj, hl, hm, hn, ho, hp, hq, bk, hr, hs, ht, hu, hv, hw, t int32
	var cH, hx, as, hy, hz, hA, hB, hC, bl, hD, hE, hF, u, T, cI, hG int32
	var hH, hI, hJ, hK, hL, hM, bm, hN, E, hO, hP, cJ, cK, cL, at, au int32
	var hQ, bn, cM, hR, cN, hS, hT, hU, cO, hV, cP, hW, av, aw, hX, cQ int32
	var hY, hZ, cR, cS, cT, h0, h1, h2, h3, h4, h5, bo, h6, h7, h8, h9 int32
	var ia, ib, cU, cV, ic, ax, id, ie, ig, ih, ii, bp, ij, ik, il, o int32
	var U, cW, im, in, io, ip, iq, ir, is, ay, it, F, iu, iv, cX, cY int32
	var V, W, cZ, iw, bq, c0, ix, c1, iy, iz, iA, c2, iB, c3, iC, az int32
	var iD, c4, iE, iF, X, aA, aB, iG, iH, iI, br, bs, bt, bu, iJ, iK int32
	var iL, iM, iN, iO, bv, iP, iQ, iR, iS, iT, c5, iU, iV, aC, iW, aD int32
	var iX, iY, iZ, i0, i1, aE, i2, i3, i4, i5, aF, bw, c6, bx, i6, i7 int32
	var i8, i9, ja, jb, jc, by, jd, je, c7, aG, jf, c8, jg, jh, aH, ji int32
	var bz, jj, bA, jk, jl, bB, bC, bD, jm, jn, c9, jo, jp, jq, da, db int32
	var dc, dd, jr, js, jt, ju, jv, jw, aI, jx, jy, jz, de, jA, bE, jB int32
	var jC, jD, df, jE, e, f, g, h, i, j, jF, jG, jH, jI, jJ, jK int32
	var v, jL, jM, jN int32
	_, _ = gz, jn
	G = 0
	dg = m.G1
	if dg == 2 {
		goto x
	}
	Y = l0
	p = l1
	aJ = l2
	aK = l3
	bF = G
	bG = G
	bH = G
	x = G
y:
	dt = m.G1
	if dt == 2 {
		goto z
	}
	d = G
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	aL = bF
	y = bG
	z = bH
C:
	dC = m.G1
	bK = 0
	if base.B2i32(dC == bK)|base.B2i32(d == bK) != 0 {
		goto D
	}
	c = Y
E:
	ej = m.G1
	if ej == 0 {
		goto F
	}
	J = aL
G:
	el = m.G1
	if J != 0 {
		goto H
	}
	bS = 1
I:
	if bS != 0 {
		goto J
	}
	A = J
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	k = y
M:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	l = x
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
Q:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	a4 = A
S:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	ah = a4
U:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
	q = ah
W:
	gN = m.G1
	gO = m.G1
	if gO != 0 {
		goto X
	}
	am = base.B2i32(p&-3 == 0)
Y:
	if am != 0 {
		goto Z
	}
	cx = 1
aa:
	if cx != 0 {
		goto ab
	}
ac:
	hv = m.G1
	hw = m.G1
	if hw != 0 {
		goto ad
	}
	t = base.B2i32(aJ&-3 == 0)
ae:
	if t != 0 {
		goto af
	}
	cH = 1
ag:
	if cH != 0 {
		goto ah
	}
ai:
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto aj
	}
	cU = base.B2i32(aK&-3 == 0)
ak:
	if cU != 0 {
		goto al
	}
	cV = 1
am:
	if cV != 0 {
		goto an
	}
ao:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 10) != 0 {
		goto ap
	}
	aC = q
aq:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 11) != 0 {
		goto ar
	}
	bE = c
as:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 12) != 0 {
		goto at
	}
	df = bE
au:
	jE = m.G1
	if jE == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 32
	dk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	do = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Y = dl
	p = ds
	aJ = dm
	aK = dn
	bF = do
	bG = dq
	bH = dp
	x = dr
	goto y
a:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = j
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = i
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 32
	m.StepsLeft = b
	return 0
z:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	d = dz
	goto A
B:
	bI = m.G0
	bJ = bI - 16
	m.G0 = bJ
	dB = *(*int32)(unsafe.Add(a, _consts[79]))
	aL = bI
	y = dB
	z = bJ
	goto C
D:
	aM = 0
	dD = m.G1
	if dD == 2 {
		goto aw
	}
	H = Y
	aN = 25221005
	bL = aM
	aO = aM
ax:
	dM = m.G1
	if dM == 2 {
		goto ay
	}
	aa = aM
az:
	dT = m.G1
	if dT == 0 {
		goto aA
	}
	w = bL
aB:
	dV = m.G1
	bM = 0
	if base.B2i32(dV == bM)|base.B2i32(aa == bM) != 0 {
		goto aC
	}
	aQ = H
aD:
	dY = m.G1
	if dY == 0 {
		goto aE
	}
	ab = aQ
	ac = aO
aF:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aa == 1) != 0 {
		goto aG
	}
	I = ab
aH:
	d3 = m.G1
	if d3 == 0 {
		goto aI
	}
	aR = ac
aJ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aa == 2) != 0 {
		goto aK
	}
	bQ = I
aL:
	d8 = m.G1
	if d8 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ei = m.G1
	if ei == 1 {
		e = Y
		f = p
		g = aL
		h = y
		i = x
		j = 0
		goto a
	}
	c = bR
	goto E
aw:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	H = dI
	aN = dL
	bL = dJ
	aO = dK
	goto ax
b:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = aU
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aT
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bR = 0
	goto j
ay:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aa = dS
	goto az
aA:
	dU = m.G0
	aP = dU - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = H
	w = aP
	goto aB
aC:
	m.StepsLeft = b - 1
	dW = Fn5400(m, H)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aS = H
		aT = aO
		aU = 0
		goto b
	}
	aQ = dW
	goto aD
aE:
	bN = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = aQ
	dZ = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	bO = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bO
	ab = dZ
	ac = bO
	goto aF
aG:
	m.StepsLeft = b - 1
	d1 = Fn5598(m, ac, ab, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	bP = 1
	d2 = m.G1
	if d2 == bP {
		aS = ab
		aT = ac
		aU = bP
		goto b
	}
	I = d1
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = d4
	goto aJ
aK:
	m.StepsLeft = b - 1
	d6 = Fn6322(m, I, aR, aN)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		aS = I
		aT = aR
		aU = 2
		goto b
	}
	bQ = d6
	goto aL
aM:
	m.G0 = w + 16
	bR = bQ
	goto j
F:
	ek = *(*int32)(unsafe.Add(a, _consts[81]))
	J = ek
	goto G
H:
	bS = el
	goto I
J:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 1) != 0 {
		goto aN
	}
	aV = J
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
aQ:
	A = aV
	goto K
aN:
	m.StepsLeft = b - 1
	en = Fn9946(m, 25251080, 12)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eo = m.G1
	if eo == bT {
		e = c
		f = p
		g = J
		h = y
		i = x
		j = bT
		goto a
	}
	aV = en
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[81])) = aV
	goto aQ
L:
	bU = 0
	er = m.G1
	if er == 2 {
		goto aR
	}
	ae = y
	bW = bU
aS:
	ey = m.G1
	if ey == 2 {
		goto aT
	}
	bX = bU
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
	K = bW
aW:
	eH = m.G1
	if eH == 0 {
		goto aX
	}
	aY = ae
aY:
	eK = m.G1
	b1 = 0
	if base.B2i32(eK == b1)|base.B2i32(bX == b1) != 0 {
		goto aZ
	}
a0:
	eM = m.G1
	if eM == 0 {
		goto a1
	}
	aZ = aY
k:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eX = m.G1
	if eX == 1 {
		e = c
		f = p
		g = A
		h = y
		i = x
		j = 2
		goto a
	}
	k = b3
	goto M
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bV)))
	ex = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ae = ew
	bW = ex
	goto aS
a3:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	b3 = 0
	goto l
aT:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bX = eE
	goto aU
aV:
	eG = m.G0
	bY = eG - 16
	m.G0 = bY
	K = bY
	goto aW
aX:
	if ae == 0 {
		goto a4
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ae+68)))
	aW = eI & 16777215
	bZ = base.B2i32(255 < uint32(aW))
	if bZ == 0 {
		goto a5
	}
	b0 = bZ
a6:
	*(*int32)(unsafe.Add(a, uint32(K))) = aW
	aY = b0
	goto aY
a4:
	aZ = 2
	goto k
a5:
	eJ = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	aX = Fn3994(m, eJ, aW)
	a = m.M
	b = m.StepsLeft
	if aX != 2 {
		aZ = aX
		goto k
	}
	b0 = aX
	goto a6
aZ:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, K)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.G0 = K + 16
	b3 = aZ
	goto l
N:
	b4 = 0
	eZ = m.G1
	if eZ == 2 {
		goto a7
	}
	af = 25348805
	a1 = 1
	b5 = b4
a8:
	e7 = m.G1
	if e7 == 2 {
		goto a9
	}
	b6 = b4
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	a2 = b5
bc:
	fg = m.G1
	b7 = 0
	if base.B2i32(fg == b7)|base.B2i32(b6 == b7) != 0 {
		goto bd
	}
	b9 = af
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ft = m.G1
	if ft == 1 {
		e = c
		f = p
		g = A
		h = k
		i = x
		j = 3
		goto a
	}
	l = ca
	goto O
a7:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 12
	e3 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	af = e4
	a1 = e5
	b5 = e6
	goto a8
bg:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = b8
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = af
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	ca = 0
	goto m
a9:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	b6 = fd
	goto ba
bb:
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = ff
	goto bc
bd:
	b8 = 0
	m.StepsLeft = b - 1
	fh = Fn9504(m, a2, af, a1, b8)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bg
	}
	b9 = fh
	goto be
bf:
	ca = b9
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	goto Q
R:
	m.StepsLeft = b - 1
	fw = Fn10834(m, c, A, 2, z)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		e = c
		f = p
		g = A
		h = k
		i = l
		j = 4
		goto a
	}
	a4 = fw
	goto S
T:
	a5 = 0
	fz = m.G1
	if fz == 2 {
		goto bh
	}
	a6 = a5
	a7 = a5
bi:
	fG = m.G1
	if fG == 2 {
		goto bj
	}
	a8 = a5
bk:
	fN = m.G1
	cc = 0
	if base.B2i32(fN == cc)|base.B2i32(a8 == cc) != 0 {
		goto bl
	}
	a9 = a7
bm:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(a8 == 1) != 0 {
		goto bn
	}
	ag = a6
bo:
	fT = m.G1
	if fT == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f5 = m.G1
	if f5 == 1 {
		e = c
		f = p
		g = a4
		h = k
		i = l
		j = 5
		goto a
	}
	ah = cj
	goto U
bh:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cb)))
	fF = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	a6 = fE
	a7 = fF
	goto bi
o:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ch
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = a6
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cg
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	cj = 0
	goto n
bj:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a8 = fM
	goto bk
bl:
	m.StepsLeft = b - 1
	fO = Fn7975(m)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cg = a7
		ch = 0
		goto o
	}
	a9 = fO
	goto bm
bn:
	m.StepsLeft = b - 1
	fR = Fn5612(m, 0, 16, 27861964)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fS = m.G1
	if fS == cd {
		cg = a9
		ch = cd
		goto o
	}
	ag = fR
	goto bo
bp:
	ce = ag + 20
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if fU&1 != 0 {
		goto bq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = fV
br:
	*(*int32)(unsafe.Add(a, uint32(cf))) = a9
	cj = ag
	goto n
bq:
	cf = ce
	goto br
V:
	B = 0
	f7 = m.G1
	if f7 == 2 {
		goto bs
	}
	r = ah
	ba = B
	bb = B
	N = B
	ck = B
bt:
	gh = m.G1
	if gh == 2 {
		goto bu
	}
	bc = B
bv:
	gp = m.G1
	if gp != 0 {
		goto bw
	}
	C = base.B2i32(r == 0)
bx:
	gq = m.G1
	if gq == 0 {
		goto by
	}
	cn = B
	ai = N
	aj = C
bz:
	gs = m.G1
	if gs == 0 {
		goto bA
	}
bB:
	gt = m.G1
	cp = 0
	if base.B2i32(gt == cp)|base.B2i32(bc == cp) != 0 {
		goto bC
	}
bD:
	gv = m.G1
	if gv == 0 {
		goto bE
	}
bF:
	gw = m.G1
	if gw == 0 {
		goto bG
	}
	ak = ai
	al = aj
c:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(bc == 1) != 0 {
		goto bH
	}
bI:
	gC = m.G1
	if gC == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gM = m.G1
	if gM == 1 {
		e = c
		f = p
		g = ah
		h = k
		i = l
		j = 6
		goto a
	}
	q = cw
	goto W
bs:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 20
	gb = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(L)))
	gd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(L)+16))
	r = gc
	ba = gd
	bb = ge
	N = gg
	ck = gf
	goto bt
q:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = cv
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(O))) = r
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ct
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	cw = 0
	goto p
bu:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	bc = gn
	goto bv
bw:
	C = ck
	goto bx
by:
	if C != 0 {
		ak = N
		al = C
		goto c
	}
	if r&3 != 0 {
		ak = N
		al = C
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(r)))
	if gr&31 != 12 {
		ak = N
		al = C
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r+16)))
	cm = cl & -2
	cn = cm
	ai = cl
	aj = cm
	goto bz
bA:
	bd = cn
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == 27861964 {
		goto bF
	}
	co = *(*int32)(unsafe.Add(a, uint32(bd+52)))
	if co != 0 {
		bd = co
		goto bK
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5076(m, aj, 27861964)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		ct = ai
		cu = aj
		cv = 0
		goto q
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	cq = r + 20
	if ai&1 != 0 {
		goto bL
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = gx
bM:
	gy = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.StepsLeft = b - 1
	gz = Fn7976(m, gy, ba, bb)
	a = m.M
	b = m.StepsLeft
	cw = r
	goto p
bL:
	cr = cq
	goto bM
bH:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25217163)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gB = m.G1
	if gB == cs {
		ct = ak
		cu = al
		cv = cs
		goto q
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	am = p
	goto Y
Z:
	cx = gN
	goto aa
ab:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 7) != 0 {
		goto bN
	}
bO:
	goto ac
bN:
	an = 0
	gQ = m.G1
	if gQ == 2 {
		goto bP
	}
	n = q
	P = an
	cy = an
bQ:
	gY = m.G1
	if gY == 2 {
		goto bR
	}
	ao = an
bS:
	g5 = m.G1
	if g5 != 0 {
		goto bT
	}
	D = base.B2i32(n == 0)
bU:
	g6 = m.G1
	if g6 == 0 {
		goto bV
	}
	Q = P
	R = D
	cB = an
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
bY:
	g9 = m.G1
	cD = 0
	if base.B2i32(g9 == cD)|base.B2i32(ao == cD) != 0 {
		goto bZ
	}
b0:
	hb = m.G1
	if hb == 0 {
		goto b1
	}
b2:
	hc = m.G1
	if hc == 0 {
		goto b3
	}
	ap = n
b4:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(ao == 1) != 0 {
		goto b5
	}
b6:
	hh = m.G1
	if hh == 0 {
		goto r
	}
	S = ap
	aq = Q
	ar = R
d:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(ao == 2) != 0 {
		goto b7
	}
b8:
	hk = m.G1
	if hk == 0 {
		goto b9
	}
r:
	hu = m.G1
	if hu == 1 {
		e = c
		f = am
		g = q
		h = k
		i = l
		j = 7
		goto a
	}
	goto bO
bP:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 12
	gU = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(be)))
	gW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(be)+8))
	n = gV
	P = gX
	cy = gW
	goto bQ
e:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bj
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	goto r
bR:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	ao = g4
	goto bS
bT:
	D = cy
	goto bU
bV:
	if D != 0 {
		S = n
		aq = P
		ar = D
		goto d
	}
	if n&3 != 0 {
		S = n
		aq = P
		ar = D
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if g7&31 != 12 {
		S = n
		aq = P
		ar = D
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n+16)))
	cA = cz & -2
	Q = cz
	R = cA
	cB = cA
	goto bW
bX:
	bf = cB
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 27861964 {
		goto b2
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bf+52)))
	if cC != 0 {
		bf = cC
		goto ca
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5076(m, R, 27861964)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		bg = n
		bh = Q
		bi = R
		bj = 0
		goto e
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	cE = n + 20
	if Q&1 != 0 {
		goto cb
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = hd
cc:
	he = *(*int32)(unsafe.Add(a, uint32(cF)))
	ap = he
	goto b4
cb:
	cF = cE
	goto cc
b5:
	m.StepsLeft = b - 1
	Fn7977(m, ap)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hg = m.G1
	if hg == cG {
		bg = ap
		bh = Q
		bi = R
		bj = cG
		goto e
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5077(m, S, 25217163)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bg = S
		bh = aq
		bi = ar
		bj = 2
		goto e
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	t = am
	goto ae
af:
	cH = hv
	goto ag
ah:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(d == 8) != 0 {
		goto cd
	}
ce:
	goto ai
cd:
	as = 0
	hy = m.G1
	if hy == 2 {
		goto cf
	}
	u = q
	T = as
	cI = as
cg:
	hG = m.G1
	if hG == 2 {
		goto ch
	}
	bm = as
ci:
	hN = m.G1
	if hN != 0 {
		goto cj
	}
	E = base.B2i32(u == 0)
ck:
	hO = m.G1
	if hO == 0 {
		goto cl
	}
	cL = as
	at = T
	au = E
cm:
	hQ = m.G1
	if hQ == 0 {
		goto cn
	}
co:
	hR = m.G1
	cN = 0
	if base.B2i32(hR == cN)|base.B2i32(bm == cN) != 0 {
		goto cp
	}
cq:
	hT = m.G1
	if hT == 0 {
		goto cr
	}
cs:
	hU = m.G1
	if hU == 0 {
		goto ct
	}
	av = at
	aw = au
f:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bm == 1) != 0 {
		goto cu
	}
cv:
	hZ = m.G1
	if hZ == 0 {
		goto cw
	}
s:
	h9 = m.G1
	if h9 == 1 {
		e = c
		f = t
		g = q
		h = k
		i = l
		j = 8
		goto a
	}
	goto ce
cf:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 12
	hC = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(bl)))
	hE = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	u = hD
	T = hF
	cI = hE
	goto cg
t:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = cT
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = u
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cR
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	goto s
ch:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	bm = hM
	goto ci
cj:
	E = cI
	goto ck
cl:
	if E != 0 {
		av = T
		aw = E
		goto f
	}
	if u&3 != 0 {
		av = T
		aw = E
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(u)))
	if hP&31 != 12 {
		av = T
		aw = E
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	cK = cJ & -2
	cL = cK
	at = cJ
	au = cK
	goto cm
cn:
	bn = cL
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 27861964 {
		goto cs
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bn+52)))
	if cM != 0 {
		bn = cM
		goto cx
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5076(m, au, 27861964)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		cR = at
		cS = au
		cT = 0
		goto t
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	cO = u + 20
	if at&1 != 0 {
		goto cy
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = hV
cz:
	hW = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.StepsLeft = b - 1
	Fn7978(m, hW)
	a = m.M
	b = m.StepsLeft
	goto s
cy:
	cP = cO
	goto cz
cu:
	m.StepsLeft = b - 1
	Fn5077(m, u, 25217163)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hY = m.G1
	if hY == cQ {
		cR = av
		cS = aw
		cT = cQ
		goto t
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cU = t
	goto ak
al:
	cV = ia
	goto am
an:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 9) != 0 {
		goto cA
	}
cB:
	goto ao
cA:
	ax = 0
	id = m.G1
	if id == 2 {
		goto cC
	}
	o = q
	U = ax
	cW = ax
cD:
	im = m.G1
	if im == 2 {
		goto cE
	}
	ay = ax
cF:
	it = m.G1
	if it != 0 {
		goto cG
	}
	F = base.B2i32(o == 0)
cH:
	iu = m.G1
	if iu == 0 {
		goto cI
	}
	V = U
	W = F
	cZ = ax
cJ:
	iw = m.G1
	if iw == 0 {
		goto cK
	}
cL:
	ix = m.G1
	c1 = 0
	if base.B2i32(ix == c1)|base.B2i32(ay == c1) != 0 {
		goto cM
	}
cN:
	iz = m.G1
	if iz == 0 {
		goto cO
	}
cP:
	iA = m.G1
	if iA == 0 {
		goto cQ
	}
	az = o
cR:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(ay == 1) != 0 {
		goto cS
	}
cT:
	iF = m.G1
	if iF == 0 {
		goto u
	}
	X = az
	aA = V
	aB = W
g:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(ay == 2) != 0 {
		goto cU
	}
cV:
	iI = m.G1
	if iI == 0 {
		goto cW
	}
u:
	iS = m.G1
	if iS == 1 {
		e = c
		f = t
		g = q
		h = k
		i = l
		j = 9
		goto a
	}
	goto cB
cC:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 12
	ii = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(bp)))
	ik = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	il = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	o = ij
	U = il
	cW = ik
	goto cD
h:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = bu
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bs
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	goto u
cE:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	ay = is
	goto cF
cG:
	F = cW
	goto cH
cI:
	if F != 0 {
		X = o
		aA = U
		aB = F
		goto g
	}
	if o&3 != 0 {
		X = o
		aA = U
		aB = F
		goto g
	}
	iv = *(*int32)(unsafe.Add(a, uint32(o)))
	if iv&31 != 12 {
		X = o
		aA = U
		aB = F
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o+16)))
	cY = cX & -2
	V = cX
	W = cY
	cZ = cY
	goto cJ
cK:
	bq = cZ
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 27861964 {
		goto cP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bq+52)))
	if c0 != 0 {
		bq = c0
		goto cX
	}
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5076(m, W, 27861964)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		br = o
		bs = V
		bt = W
		bu = 0
		goto h
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	c2 = o + 20
	if V&1 != 0 {
		goto cY
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = iB
cZ:
	iC = *(*int32)(unsafe.Add(a, uint32(c3)))
	az = iC
	goto cR
cY:
	c3 = c2
	goto cZ
cS:
	m.StepsLeft = b - 1
	Fn7979(m, az)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iE = m.G1
	if iE == c4 {
		br = az
		bs = V
		bt = W
		bu = c4
		goto h
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn5077(m, X, 25217163)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		br = X
		bs = aA
		bt = aB
		bu = 2
		goto h
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c5 = 1
	m.StepsLeft = b - 1
	iU = Fn9094(m, q, 2, c, c5)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == c5 {
		e = c
		f = t
		g = q
		h = k
		i = l
		j = 10
		goto a
	}
	aC = iU
	goto aq
ar:
	aD = 0
	iX = m.G1
	if iX == 2 {
		goto c0
	}
	aF = c
	bw = aD
	c6 = aD
	bx = aD
c1:
	i6 = m.G1
	if i6 == 2 {
		goto c2
	}
	by = aD
c3:
	jd = m.G1
	if jd == 0 {
		goto c4
	}
	aG = c6
c5:
	jf = m.G1
	c8 = 0
	if base.B2i32(jf == c8)|base.B2i32(by == c8) != 0 {
		goto c6
	}
	aH = aF
c7:
	ji = m.G1
	if ji != 0 {
		goto c8
	}
	bz = base.B2i32(aH == 0)
c9:
	jj = m.G1
	if jj == 0 {
		goto da
	}
	bB = aH
	bC = bz
	bD = bx
db:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(by == 1) != 0 {
		goto dc
	}
dd:
	jp = m.G1
	if jp == 0 {
		goto de
	}
i:
	jq = m.G1
	if jq == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jA = m.G1
	if jA == 1 {
		e = c
		f = t
		g = aC
		h = k
		i = l
		j = 11
		goto a
	}
	bE = de
	goto as
c0:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 16
	i1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	i3 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = i2
	bw = i5
	c6 = i3
	bx = i4
	goto c1
w:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = dd
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = da
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dc
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 16
	de = 0
	goto v
c2:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	by = jc
	goto c3
c4:
	je = m.G0
	c7 = je - 16
	m.G0 = c7
	aG = c7
	goto c5
c6:
	m.StepsLeft = b - 1
	jg = Fn6308(m, aF)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		da = aF
		db = bw
		dc = bx
		dd = 0
		goto w
	}
	aH = jg
	goto c7
c8:
	bz = bw
	goto c9
da:
	if bz != 0 {
		goto i
	}
	bA = aH + 16
	jk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if jk == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn8188(m)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = bA
	bC = jl
	bD = aG + 12
	goto db
dc:
	m.StepsLeft = b - 1
	jn = Fn8191(m, bC, bD, 0)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	jo = m.G1
	if jo == c9 {
		da = bB
		db = bC
		dc = bD
		dd = c9
		goto w
	}
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	goto i
df:
	m.G0 = aG + 16
	de = 2
	goto v
at:
	m.StepsLeft = b - 1
	jC = Fn6197(m, aC)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		e = bE
		f = t
		g = aC
		h = k
		i = l
		j = 12
		goto a
	}
	df = jC
	goto au
av:
	m.G0 = z + 16
	m.StepsLeft = b
	return df
}
func Fn6237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bW, bX, bY, bZ, b0, c, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, av, l, C, aX, aY, aZ, R, S, D, E, F, cc, cd, ce int32
	var cf, cg, ch, ci, o, cj, ck, a0, a1, G, H, I, cl, a2, cm, a3 int32
	var r, cn, co, cp, cq, cr, J, cs, ct, cu, cv, cw, a4, a5, a6, aw int32
	var T, cx, cy, cz, cA, cB, cC, cD, U, cE, cF, a7, cG, cH, K, V int32
	var W, cI, a8, cJ, a9, cK, cL, ax, cM, X, cN, ba, Y, cO, cP, bb int32
	var cQ, L, cR, bc, bd, ay, az, cS, cT, cU, be, cV, bf, cW, aA, aB int32
	var aC, aD, cX, cY, cZ, c0, c1, c2, N, c3, c4, c5, bg, c6, g, c7 int32
	var bh, c8, Z, j, c9, bi, k, bj, bk, bl, h, bm, p, da, bn, bo int32
	var bp, aE, q, n, i, db, dc, aa, dd, aF, de, df, dg, dh, di, O int32
	var dj, dk, dl, dm, dn, aG, aH, ab, bq, br, do, dp, dq, dr, ds, dt int32
	var du, bs, dv, dw, aI, bt, dx, dy, dz, aJ, aK, dA, bu, dB, dC, bv int32
	var dD, dE, dF, dG, dH, dI, dJ, P, dK, dL, dM, bw, bx, dN, d, dO int32
	var dP, by, bz, aL, ac, ad, dQ, ae, aM, aN, dR, dS, dT, bA, dU, bB int32
	var dV, af, bC, bD, bE, ag, ah, ai, aj, dW, dX, dY, bF, dZ, ak, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, d0, aO, aP, aQ, al, aR int32
	var aS, aT, aU, aV, d1, d2, d3, d4, d5, d6, d7, bR, d8, d9, aW, am int32
	var ea, eb, ec, ed, ee, ef, eg, bS, eh, ei, bT, ej, bU, ek, el, em int32
	var en, eo, ep, eq, er, bV, es, et, eu, ev, ew, Q, an, ao, ap, aq int32
	var ar, as, at, au, ex, ey, ez, s, t, u, v, w, x, y, z, A int32
	var B, eA, eB, eC, eD, eE, eF, e, eG, eH, eI int32
	f = 0
	bW = m.G1
	if bW == 2 {
		goto f
	}
	av = l0
	l = l1
	C = f
	aX = f
	aY = f
	aZ = f
	R = f
	S = f
	D = f
	E = f
	F = f
g:
	cc = m.G1
	if cc == 2 {
		goto h
	}
	o = f
i:
	cj = m.G1
	if cj == 0 {
		goto j
	}
	G = aX
	H = aY
	I = aZ
k:
	cl = m.G1
	if G != 0 {
		goto l
	}
	a2 = 1
m:
	if a2 != 0 {
		goto n
	}
	aO = l
	aP = C
	aQ = G
	al = H
	aR = R
	aS = S
	aT = D
	aU = E
	aV = F
o:
	d1 = m.G1
	if d1 == 0 {
		goto p
	}
q:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(o == 4) != 0 {
		goto r
	}
s:
	ew = m.G1
	if ew == 0 {
		goto t
	}
	Q = aO
	an = aP
	ao = aQ
	ap = al
	aq = aR
	ar = aS
	as = aT
	at = aU
	au = aV
b:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(o == 5) != 0 {
		goto u
	}
v:
	ez = m.G1
	if ez == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 44
	b0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = b1
	l = cb
	C = b2
	aX = b3
	aY = b4
	aZ = b5
	R = b6
	S = b7
	D = b8
	E = b9
	F = ca
	goto g
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = B
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 44
	m.StepsLeft = b
	return 0
h:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	o = ci
	goto i
j:
	ck = m.G0
	a0 = ck - 16
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	G = base.B2i32(a1 != 3)
	H = a1
	I = a0
	goto k
l:
	a2 = cl
	goto m
n:
	cm = m.G1
	a3 = 0
	if base.B2i32(cm == a3)|base.B2i32(o == a3) != 0 {
		goto x
	}
	g = R
y:
	c7 = m.G1
	if c7 == 0 {
		goto z
	}
	Z = G
	j = S
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	bi = H
	k = D
C:
	bj = l
	bk = C
	bl = Z
	h = bi
	bm = E
	p = F
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto E
	}
	aE = bj
	q = bk
	n = bl
	i = bm
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	aa = aE
H:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	d = aa
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	aL = q
	ac = n
	ad = p
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	aN = aL
N:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(o == 2) != 0 {
		goto O
	}
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	bA = aN
R:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	bD = bA
	bE = ac
T:
	ag = d
	ah = bD
	ai = bE
	aj = ad
U:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(o == 3) != 0 {
		goto V
	}
	bF = ag
W:
	dZ = m.G1
	if dZ == 0 {
		goto X
	}
	bI = bF
	bJ = h
Y:
	bK = bI
	bL = ah
	bM = ai
	bN = bJ
	bO = k
	bP = i
	bQ = aj
Z:
	d0 = m.G1
	if d0 == 0 {
		goto aa
	}
	aO = bK
	aP = bL
	aQ = bM
	al = bN
	aR = g
	aS = j
	aT = bO
	aU = bP
	aV = bQ
	goto o
x:
	r = 0
	cn = m.G1
	if cn == 2 {
		goto ab
	}
	a4 = r
	a5 = r
	a6 = r
	aw = r
	T = r
ac:
	cx = m.G1
	if cx == 2 {
		goto ad
	}
	U = r
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	K = a4
	V = a5
	W = a6
ag:
	cI = m.G1
	if V != 0 {
		goto ah
	}
	a8 = 1
ai:
	if a8 != 0 {
		goto aj
	}
	X = K
ak:
	cN = m.G1
	if cN == 0 {
		goto al
	}
	Y = V
am:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(U == 1) != 0 {
		goto an
	}
	L = X
ao:
	cR = m.G1
	if cR == 0 {
		goto ap
	}
	ay = Y
	az = T
aq:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(U == 2) != 0 {
		goto ar
	}
	be = aw
as:
	cV = m.G1
	if cV == 0 {
		goto at
	}
au:
	bf = L
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c6 = m.G1
	if c6 == 1 {
		s = l
		t = C
		u = G
		v = H
		w = R
		x = S
		y = D
		z = E
		A = F
		B = 0
		goto a
	}
	g = bg
	goto y
ab:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a4 = cs
	a5 = cw
	a6 = ct
	aw = cv
	T = cu
	goto ac
c:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aD
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aw
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	bg = 0
	goto d
ad:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	U = cD
	goto ae
af:
	cF = m.G0
	a7 = cF - 16
	m.G0 = a7
	cG = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	cH = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	K = cG
	V = base.B2i32(cH == 0)
	W = a7
	goto ag
ah:
	a8 = cI
	goto ai
aj:
	cJ = m.G1
	a9 = 0
	if base.B2i32(cJ == a9)|base.B2i32(U == a9) != 0 {
		goto ax
	}
	ax = K
ay:
	cM = m.G1
	if cM == 0 {
		bf = ax
		goto av
	}
	X = ax
	goto ak
ax:
	m.StepsLeft = b - 1
	cK = Fn5602(m, K, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aA = K
		aB = V
		aC = T
		aD = 0
		goto c
	}
	ax = cK
	goto ay
al:
	m.StepsLeft = b - 1
	ba = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ba
	Y = ba
	goto am
an:
	m.StepsLeft = b - 1
	cP = Fn5601(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cQ = m.G1
	if cQ == bb {
		aA = X
		aB = Y
		aC = T
		aD = bb
		goto c
	}
	L = cP
	goto ao
ap:
	bc = L + 20
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = L + 12
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	ay = bc
	az = bd
	goto aq
ar:
	m.StepsLeft = b - 1
	cT = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aA = L
		aB = ay
		aC = az
		aD = 2
		goto c
	}
	be = cT
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = be
	goto au
aw:
	m.G0 = W + 16
	bg = bf
	goto d
z:
	bh = l + 8
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	Z = base.B2i32(c8 <= 0)
	j = bh
	goto A
B:
	if Z != 0 {
		bK = l
		bL = C
		bM = Z
		bN = H
		bO = D
		bP = E
		bQ = F
		goto Z
	}
	bi = 0
	k = l + 4
	goto C
E:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = 2
	bp = *(*int32)(unsafe.Add(a, uint32(bn+h<<(uint(bo)%32))))
	aE = bo
	q = bn
	n = base.B2i32(bp == 0)
	i = bp
	goto F
G:
	if n != 0 {
		ag = aE
		ah = q
		ai = n
		aj = p
		goto U
	}
	dc = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = dc
	goto H
I:
	aF = 0
	de = m.G1
	if de == 2 {
		goto az
	}
	aG = aa
	aH = 8
	ab = 27749820
	bq = aF
	br = aF
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	bs = aF
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	aJ = bq
	aK = br
aE:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(bs == bu) != 0 {
		goto aF
	}
	bv = ab
aG:
	dD = m.G1
	if dD == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = 1
	dN = m.G1
	if dN == bx {
		s = aa
		t = q
		u = n
		v = h
		w = g
		x = j
		y = k
		z = i
		A = p
		B = bx
		goto a
	}
	d = bw
	goto J
az:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(O)))
	dk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aG = dj
	aH = dk
	ab = dl
	bq = dn
	br = dm
	goto aA
aI:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aJ
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bw = 0
	goto e
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bs = du
	goto aC
aD:
	dw = m.G0
	aI = dw - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bt = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bt
	dx = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+328)))
	aJ = dz
	aK = aI
	goto aE
aF:
	m.StepsLeft = b - 1
	dB = Fn5613(m, aJ, aG, aH, ab)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aI
	}
	bv = dB
	goto aG
aH:
	m.G0 = aK + 16
	bw = bv
	goto e
K:
	if d == 0 {
		Q = d
		an = q
		ao = n
		ap = h
		aq = g
		ar = j
		as = k
		at = i
		au = p
		goto b
	}
	if d&3 != 0 {
		Q = d
		an = q
		ao = n
		ap = h
		aq = g
		ar = j
		as = k
		at = i
		au = p
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if dP&31 != 12 {
		Q = d
		an = q
		ao = n
		ap = h
		aq = g
		ar = j
		as = k
		at = i
		au = p
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bz = by & -2
	aL = bz
	ac = bz
	ad = by
	goto L
M:
	ae = aL
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 27749820 {
		bA = ae
		goto R
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aM != 0 {
		ae = aM
		goto aJ
	}
	aN = aM
	goto N
O:
	m.StepsLeft = b - 1
	Fn5076(m, ac, 27749820)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		s = d
		t = aN
		u = ac
		v = h
		w = g
		x = j
		y = k
		z = i
		A = ad
		B = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bB = d + 20
	if ad&1 == 0 {
		goto aK
	}
	af = bB
aL:
	*(*int32)(unsafe.Add(a, uint32(af))) = av
	bC = af + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = i
	bD = af
	bE = bC
	goto T
aK:
	dV = *(*int32)(unsafe.Add(a, uint32(bB)))
	af = dV
	goto aL
V:
	m.StepsLeft = b - 1
	dX = Fn3984(m, g, ag)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		s = ag
		t = ah
		u = ai
		v = h
		w = g
		x = j
		y = k
		z = i
		A = aj
		B = 3
		goto a
	}
	bF = dX
	goto W
X:
	ak = h + 1
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = base.B2i32(ak < bG)
	if ak < bG {
		bj = bH
		bk = ah
		bl = ai
		h = ak
		bm = i
		p = aj
		goto D
	}
	bI = bH
	bJ = ak
	goto Y
aa:
	m.G0 = I + 16
	m.StepsLeft = b
	return g
p:
	*(*int32)(unsafe.Add(a, uint32(I))) = al
	goto q
r:
	d3 = m.G1
	if d3 == 2 {
		goto aM
	}
	aW = 25296610
	am = I
aN:
	ea = m.G1
	if ea == 2 {
		goto aO
	}
	bS = 0
aP:
	eh = m.G1
	if eh == 0 {
		goto aQ
	}
aR:
	ej = m.G1
	bU = 0
	if base.B2i32(ej == bU)|base.B2i32(bS == bU) != 0 {
		goto aS
	}
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
aV:
	ev = m.G1
	if ev == 1 {
		s = aO
		t = aP
		u = aQ
		v = al
		w = aR
		x = aS
		y = aT
		z = aU
		A = aV
		B = 4
		goto a
	}
	goto s
aM:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aW = d8
	am = d9
	goto aN
aW:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aW
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = am
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	goto aV
aO:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bS = eg
	goto aP
aQ:
	ei = m.G0
	bT = ei - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = am
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5064(m, aW, am)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aW
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn5077(m, Q, 25275074)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		s = Q
		t = an
		u = ao
		v = ap
		w = aq
		x = ar
		y = as
		z = at
		A = au
		B = 5
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6279(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aN, aO, aP, aQ, aR, H, aS, aT, aU, e, w, ae, aV, aW, aX int32
	var aY, aZ, a0, a1, d, a2, p, a3, I, J, k, q, a4, af, K, a5 int32
	var ag, a6, a7, r, ah, ai, c, L, a8, aj, a9, ba, bb, x, j, bc int32
	var ak, al, am, N, bd, be, bf, y, bg, bh, an, O, bi, bj, bk, l int32
	var bl, ao, ap, aq, ar, as, at, s, t, n, bm, o, u, v, bn, bo int32
	var bp, au, P, Q, bq, br, z, bs, bt, bu, R, A, B, bv, S, bw int32
	var bx, by, bz, bA, av, bB, bC, aw, ax, bD, bE, bF, bG, bH, bI, bJ int32
	var ay, bK, bL, T, az, U, V, bM, aA, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, aB, bV, bW, bX, bY, bZ, b0, C, b1, b2, b3, W, D, E, b4 int32
	var X, b5, b6, b7, b8, b9, aC, ca, cb, aD, aE, cc, cd, ce, cf, cg int32
	var ch, ci, aF, cj, ck, Y, aG, Z, aa, cl, aH, cm, cn, co, cp, cq int32
	var cr, cs, ct, aI, cu, cv, cw, cx, cy, cz, F, cA, cB, cC, aJ, ab int32
	var aK, cD, cE, cF, cG, cH, cI, cJ, cK, ac, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, aL, cT, cU, cV, cW, cX, cY, cZ, aM, c0, c1, c2, c3, c4 int32
	var c5, c6, f, g, h, i, c7, c8, c9, da, db, dc, ad, dd, de, df int32
	G = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	e = l0
	w = G
	ae = G
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	d = G
i:
	a2 = m.G1
	if a2 != 0 {
		goto j
	}
	p = base.B2i32(e == 0)
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	k = w
	q = p
m:
	a4 = m.G1
	if q != 0 {
		goto n
	}
	af = 1
o:
	K = 0
	a5 = m.G1
	if base.B2i32(a5 == K)|base.B2i32(d == K) != 0 {
		goto p
	}
	ag = K
q:
	if ag != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	c = e
	L = q
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	x = k
	j = L
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	N = x
A:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	y = N
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	O = y
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	l = O
G:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	ar = c
	as = l
	at = j
I:
	s = ar
	t = as
	n = at
b:
	bm = m.G1
	if bm == 0 {
		goto J
	}
	o = s
	u = t
	v = n
c:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	au = o
	P = u
	Q = v
N:
	bq = m.G1
	if bq == 0 {
		goto O
	}
	z = au
P:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	R = z
	A = P
	B = Q
T:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	C = R
X:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	W = C
	D = A
	E = B
ab:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 8) != 0 {
		goto ac
	}
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	F = W
af:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
ah:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	aJ = F
	ab = D
	aK = E
aj:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
al:
	c6 = m.G1
	if c6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = aS
	w = aU
	ae = aT
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = i
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = h
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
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
	d = a1
	goto i
j:
	p = ae
	goto k
l:
	if p != 0 {
		o = e
		u = w
		v = p
		goto c
	}
	if e&3 != 0 {
		o = e
		u = w
		v = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I & 2048
	if J != 0 {
		o = e
		u = J
		v = I
		goto c
	}
	k = J
	q = base.B2i32(I&16415 != 16389)
	goto m
n:
	af = a4
	goto o
p:
	ag = af
	goto q
r:
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = e
		g = k
		h = q
		i = 0
		goto a
	}
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if r == 0 {
		au = r
		P = k
		Q = q
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ai = base.B2i32(ah < 0)
	if ah < 0 {
		R = r
		A = k
		B = ai
		goto T
	}
	c = r
	L = ai
	goto u
v:
	m.StepsLeft = b - 1
	Fn6261(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a9 = m.G1
	if a9 == aj {
		f = c
		g = k
		h = L
		i = aj
		goto a
	}
	goto w
x:
	bb = *(*int32)(unsafe.Add(a, uint32(c+96)))
	x = bb
	j = 0
	goto y
z:
	if x != 0 {
		s = c
		t = x
		n = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if ak != 0 {
		s = c
		t = ak
		n = j
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	am = base.B2i32(al < 0)
	if al < 0 {
		W = c
		D = am
		E = j
		goto ab
	}
	N = am
	goto A
B:
	m.StepsLeft = b - 1
	be = Fn6280(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = c
		g = N
		h = j
		i = 2
		goto a
	}
	y = be
	goto C
D:
	bh = base.B2i32(0 <= y)
	if 0 <= y {
		s = c
		t = bh
		n = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if an != 0 {
		O = an
		goto E
	}
	m.StepsLeft = b
	return 6
F:
	m.StepsLeft = b - 1
	bj = Fn6281(m, c, 262144)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = c
		g = O
		h = j
		i = 3
		goto a
	}
	l = bj
	goto G
H:
	if l&-5 != 2 {
		aJ = c
		ab = l
		aK = j
		goto aj
	}
	ao = base.B2i32(l != 2)
	if l != 2 {
		s = c
		t = ao
		n = j
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ap != 0 {
		goto an
	}
	aq = 6
ao:
	ar = ap
	as = ao
	at = aq
	goto I
an:
	aq = 0
	goto ao
J:
	m.StepsLeft = b
	return n
K:
	m.StepsLeft = b - 1
	Fn5180(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		f = o
		g = u
		h = v
		i = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	br = *(*int32)(unsafe.Add(a, _consts[84]))
	z = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, z, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = z
		g = P
		h = Q
		i = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	S = 0
	bw = m.G1
	if bw == 2 {
		goto ap
	}
	aw = S
	ax = S
aq:
	bD = m.G1
	if bD == 2 {
		goto ar
	}
	ay = S
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	U = aw
	V = ax
au:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(ay == aA) != 0 {
		goto av
	}
aw:
	bO = m.G1
	if bO == 0 {
		goto ax
	}
d:
	bY = m.G1
	if bY == 1 {
		f = R
		g = A
		h = B
		i = 6
		goto a
	}
	goto V
ap:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bC
	ax = bB
	goto aq
ay:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	goto d
ar:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ay = bJ
	goto as
at:
	bL = m.G0
	T = bL - 16
	m.G0 = T
	m.StepsLeft = b - 1
	az = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = az
	U = az
	V = T
	goto au
av:
	m.StepsLeft = b - 1
	Fn10145(m, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ay
	}
	goto aw
ax:
	m.G0 = V + 16
	goto d
W:
	b0 = *(*int32)(unsafe.Add(a, _consts[84]))
	C = b0
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, C, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = C
		g = A
		h = B
		i = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	X = 0
	b5 = m.G1
	if b5 == 2 {
		goto az
	}
	aD = X
	aE = X
aA:
	cc = m.G1
	if cc == 2 {
		goto aB
	}
	aF = X
aC:
	cj = m.G1
	if cj == 0 {
		goto aD
	}
	Z = aD
	aa = aE
aE:
	cl = m.G1
	aH = 0
	if base.B2i32(cl == aH)|base.B2i32(aF == aH) != 0 {
		goto aF
	}
aG:
	cn = m.G1
	if cn == 0 {
		goto aH
	}
e:
	cx = m.G1
	if cx == 1 {
		f = W
		g = D
		h = E
		i = 8
		goto a
	}
	goto ad
az:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	cb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = cb
	aE = ca
	goto aA
aI:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Z
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	goto e
aB:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aF = ci
	goto aC
aD:
	ck = m.G0
	Y = ck - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	aG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aG
	Z = aG
	aa = Y
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn10145(m, Z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aI
	}
	goto aG
aH:
	m.G0 = aa + 16
	goto e
ae:
	cz = *(*int32)(unsafe.Add(a, _consts[84]))
	F = cz
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, F, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = F
		g = D
		h = E
		i = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cE = m.G1
	if cE == 2 {
		goto aJ
	}
	ac = ab
aK:
	cL = m.G1
	cM = m.G1
	if cM == 2 {
		goto aL
	}
	aL = 0
aM:
	if base.B2i32(cL == 0)|base.B2i32(aL == 0) != 0 {
		goto aN
	}
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
aQ:
	c5 = m.G1
	if c5 == 1 {
		f = aJ
		g = ab
		h = aK
		i = 10
		goto a
	}
	goto al
aJ:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ac = cK
	goto aK
aR:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aM
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ac
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + aM
	goto aQ
aL:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aL = cS
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5234(m, ac, 6, 10)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bU, bV, bW, bX, bY, t, bZ, b0, b1, b2, b3, o, A, aI, aJ int32
	var aK, b4, b5, b6, b7, b8, b9, ca, d, cb, cc, aL, aM, cd, B, p int32
	var u, ce, aN, cf, aO, X, cg, ch, ci, cj, ck, Y, cl, cm, cn, i int32
	var aP, aQ, co, cp, cq, cr, cs, ct, cu, Z, cv, cw, aR, aS, v, cx int32
	var C, q, cy, aT, cz, cA, aa, cB, cC, cD, aU, cE, aV, cF, aW, aX int32
	var cG, cH, cI, cJ, cK, cL, ab, cM, cN, cO, aY, cP, ac, cQ, l, cR int32
	var aZ, a0, cS, cT, cU, cV, cW, ad, cX, cY, cZ, D, ae, a1, c0, c1 int32
	var c2, c3, c4, c5, c6, a2, c7, c8, af, c9, a3, a4, da, db, a5, dc int32
	var dd, de, df, dg, dh, di, ag, dj, dk, dl, a6, a7, dm, c, dn, a8 int32
	var r, do, E, w, dp, F, dq, dr, ds, dt, du, G, dv, dw, dx, dy int32
	var ah, a9, ba, bb, dz, dA, dB, dC, dD, dE, dF, ai, dG, dH, aj, dI int32
	var H, I, ak, J, dJ, bc, dK, dL, K, dM, dN, bd, be, dO, dP, bf int32
	var dQ, bg, bh, dR, bi, bj, dS, dT, dU, dV, dW, dX, L, dY, dZ, d0 int32
	var bk, d1, N, d2, al, d3, d4, d5, d6, d7, am, d8, d9, ea, an, j int32
	var bl, eb, ec, ed, ee, ef, eg, eh, ao, ei, ej, ap, bm, O, ek, el int32
	var em, bn, en, eo, aq, ep, P, eq, er, bo, es, bp, et, bq, br, eu int32
	var ev, ew, ex, ey, ez, ar, eA, eB, eC, bs, eD, as, eE, bt, eF, eG int32
	var bu, eH, bv, at, n, eI, eJ, bw, Q, bx, by, eK, eL, eM, au, eN int32
	var R, eO, eP, bz, eQ, eR, eS, eT, eU, S, eV, eW, eX, eY, av, aw int32
	var x, bA, eZ, e0, e1, e2, e3, e4, e5, bB, e6, e7, ax, ay, e8, bC int32
	var e9, fa, bD, fb, fc, fd, fe, ff, fg, fh, T, fi, fj, fk, bE, fl int32
	var az, fm, U, fn, aA, fo, fp, fq, fr, fs, aB, ft, fu, fv, aC, k int32
	var bF, fw, fx, fy, fz, fA, fB, fC, aD, fD, fE, aE, bG, V, fF, fG int32
	var fH, bH, fI, fJ, aF, fK, W, fL, fM, bI, fN, bJ, fO, bK, bL, fP int32
	var fQ, fR, fS, fT, fU, aG, fV, fW, fX, bM, fY, bN, fZ, bO, bP, aH int32
	var f0, f1, f2, bQ, y, f3, bR, f4, f5, bS, bT, f6, e, f, g, h int32
	var f7, f8, f9, ga, gb, gc, z, gd, ge, gf int32
	s = 0
	bU = m.G1
	if bU == 2 {
		goto s
	}
	o = l0
	A = s
	aI = s
	aJ = s
	aK = s
t:
	b4 = m.G1
	if b4 == 2 {
		goto u
	}
	d = s
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	B = aI
	p = aJ
	u = aK
x:
	ce = m.G1
	if p != 0 {
		goto y
	}
	aN = 1
z:
	if aN != 0 {
		goto A
	}
	l = o
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	c = B
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	E = l
	w = A
F:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	N = E
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	as = N
J:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	bu = as
L:
	eH = m.G1
	if eH == 0 {
		goto M
	}
	at = bu
	n = w
N:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto O
	}
	if n != 0 {
		U = at
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	Q = bw
	bx = base.B2i32(0 <= bw)
Q:
	if bx != 0 {
		goto R
	}
	by = 1
S:
	if by != 0 {
		goto T
	}
	R = Q
U:
	eO = m.G1
	if eO == 0 {
		goto V
	}
W:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	az = R
Y:
	fm = m.G1
	if fm == 0 {
		y = az
		goto d
	}
	U = az
P:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	bN = U
aa:
	fZ = m.G1
	if fZ == 0 {
		goto ab
	}
	aH = bN
ac:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
	bQ = aH
ae:
	y = bQ
d:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 9) != 0 {
		goto af
	}
	bS = y
ag:
	bT = bS
ah:
	f6 = m.G1
	if f6 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = bZ
	A = b3
	aI = b2
	aJ = b0
	aK = b1
	goto t
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = h
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	m.StepsLeft = b
	return 0
u:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	d = ca
	goto v
w:
	cc = m.G0
	aL = cc - 16
	m.G0 = aL
	aM = o + 12
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	B = aM
	p = cd
	u = aL
	goto x
y:
	aN = ce
	goto z
A:
	cf = m.G1
	aO = 0
	if base.B2i32(cf == aO)|base.B2i32(d == aO) != 0 {
		goto aj
	}
	ac = o
ak:
	cQ = m.G1
	if cQ == 0 {
		bT = ac
		goto ah
	}
	l = ac
	goto B
aj:
	X = 0
	cg = m.G1
	if cg == 2 {
		goto al
	}
	i = o
	aP = X
	aQ = X
am:
	co = m.G1
	if co == 2 {
		goto an
	}
	Z = X
ao:
	cv = m.G1
	if cv == 0 {
		goto ap
	}
	C = aP
	q = aQ
aq:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(Z == aT) != 0 {
		goto ar
	}
	aa = C
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
au:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Z == 1) != 0 {
		goto av
	}
	aV = i
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		e = o
		f = A
		g = B
		h = 0
		goto a
	}
	ac = aY
	goto ak
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	cm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = cl
	aP = cn
	aQ = cm
	goto am
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aX
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aY = 0
	goto e
an:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	Z = cu
	goto ao
ap:
	cw = m.G0
	aR = cw - 16
	m.G0 = aR
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	v = i + 4
b:
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	C = cx
	q = aR
	goto aq
g:
	switch i {
	case 0:
		v = 28506244
		goto b
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if i&1 != 0 {
		goto aA
	}
	aS = 28507740
aB:
	v = aS
	goto b
az:
	v = 28506240
	goto b
ay:
	v = 28506236
	goto b
aA:
	aS = 28506172
	goto aB
ar:
	m.StepsLeft = b - 1
	cz = Fn10570(m, C)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aW = C
		aX = 0
		goto f
	}
	aa = cz
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	goto au
av:
	m.StepsLeft = b - 1
	cD = Fn9366(m, 25331172, q)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cE = m.G1
	if cE == aU {
		aW = aa
		aX = aU
		goto f
	}
	aV = cD
	goto aw
ax:
	m.G0 = q + 16
	aY = aV
	goto e
C:
	aZ = 2
	a0 = 0
	cS = m.G1
	if cS == aZ {
		goto aC
	}
	D = 25332956
	ae = aZ
	a1 = a0
aD:
	c0 = m.G1
	if c0 == 2 {
		goto aE
	}
	a2 = a0
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
	af = a1
aH:
	c9 = m.G1
	a3 = 0
	if base.B2i32(c9 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aI
	}
	a5 = D
aJ:
	dc = m.G1
	if dc == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = 1
	dm = m.G1
	if dm == a7 {
		e = l
		f = A
		g = B
		h = a7
		goto a
	}
	c = a6
	goto D
aC:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	D = cX
	ae = cY
	a1 = cZ
	goto aD
aL:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a4
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	a6 = 0
	goto h
aE:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a2 = c6
	goto aF
aG:
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = c8
	goto aH
aI:
	a4 = 0
	m.StepsLeft = b - 1
	da = Fn9504(m, af, D, ae, a4)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aL
	}
	a5 = da
	goto aJ
aK:
	a6 = a5
	goto h
E:
	if l == 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	r = l + 4
c:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	E = do
	w = r
	goto F
i:
	switch l {
	case 0:
		r = 28506244
		goto c
	default:
	case 2:
		goto aM
	case 6:
		goto aN
	}
	if l&1 != 0 {
		goto aO
	}
	a8 = 28507740
aP:
	r = a8
	goto c
aN:
	r = 28506240
	goto c
aM:
	r = 28506236
	goto c
aO:
	a8 = 28506172
	goto aP
G:
	F = 0
	dq = m.G1
	if dq == 2 {
		goto aQ
	}
	ah = E
	a9 = F
	ba = F
	bb = F
aR:
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	ai = F
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
	H = ah
	I = a9
	ak = ba
	J = bb
aV:
	dJ = m.G1
	bc = 0
	if base.B2i32(dJ == bc)|base.B2i32(ai == bc) != 0 {
		goto aW
	}
	K = H
aX:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aY
	}
	bd = base.B2i32(K == 2)
aZ:
	if bd != 0 {
		goto a0
	}
	be = 1
a1:
	if be != 0 {
		goto a2
	}
	bh = I
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		e = E
		f = w
		g = c
		h = 2
		goto a
	}
	N = bk
	goto H
aQ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = dv
	a9 = dx
	ba = dy
	bb = dw
	goto aR
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bk = 0
	goto j
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ai = dF
	goto aT
aU:
	dH = m.G0
	aj = dH - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	dI = Fn7578(m, ah)
	a = m.M
	b = m.StepsLeft
	H = dI
	I = 2
	ak = aj
	J = aj + 15
	goto aV
aW:
	m.StepsLeft = b - 1
	dK = Fn10559(m, H, J, 4920)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bi = H
		bj = 0
		goto k
	}
	K = dK
	goto aX
aY:
	bd = J
	goto aZ
a0:
	be = dM
	goto a1
a2:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ai == 1) != 0 {
		goto a5
	}
	bg = I
a6:
	bh = bg
	goto a3
a5:
	m.StepsLeft = b - 1
	dP = Fn9513(m, K)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dQ = m.G1
	if dQ == bf {
		bi = K
		bj = bf
		goto k
	}
	bg = dP
	goto a6
a4:
	m.G0 = ak + 16
	bk = bh
	goto j
I:
	al = 0
	d3 = m.G1
	if d3 == 2 {
		goto a7
	}
	an = c
	j = N
	bl = al
a8:
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	ao = al
ba:
	ei = m.G1
	if ei == 0 {
		goto bb
	}
	bm = al
	O = bl
bc:
	ek = m.G1
	if ek == 0 {
		goto bd
	}
be:
	em = m.G1
	bn = 0
	if base.B2i32(em == bn)|base.B2i32(ao == bn) != 0 {
		goto bf
	}
	aq = j
bg:
	ep = m.G1
	if ep == 0 {
		goto bh
	}
bi:
	P = aq
bj:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(ao == 1) != 0 {
		goto bk
	}
	bp = P
bl:
	et = m.G1
	if et == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		e = N
		f = w
		g = c
		h = 3
		goto a
	}
	as = bs
	goto J
a7:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(am)))
	d9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = d8
	j = d9
	bl = ea
	goto a8
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = br
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bs = 0
	goto l
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ao = eh
	goto ba
bb:
	ej = m.G0
	ap = ej - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = j
	bm = base.B2i32(j == 0)
	O = ap
	goto bc
bd:
	if bm != 0 {
		goto n
	}
	if j&3 != 0 {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if el&31 == 5 {
		P = j
		goto bj
	}
n:
	goto be
bf:
	m.StepsLeft = b - 1
	en = Fn7622(m, j, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bq = j
		br = 0
		goto m
	}
	aq = en
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	goto bi
bk:
	m.StepsLeft = b - 1
	er = Fn9607(m, an, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	es = m.G1
	if es == bo {
		bq = P
		br = bo
		goto m
	}
	bp = er
	goto bl
bm:
	m.G0 = O + 16
	bs = bp
	goto l
K:
	bt = 1
	m.StepsLeft = b - 1
	eF = Fn9518(m, c, 25335903, bt)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bt {
		e = as
		f = w
		g = c
		h = 4
		goto a
	}
	bu = eF
	goto L
M:
	bv = *(*int32)(unsafe.Add(a, uint32(p+24)))
	at = bv
	n = base.B2i32(bv != 2)
	goto N
O:
	Q = at
	bx = n
	goto Q
R:
	by = eI
	goto S
T:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 5) != 0 {
		goto bn
	}
	au = Q
bo:
	eN = m.G1
	if eN == 0 {
		y = au
		goto d
	}
	R = au
	goto U
bn:
	m.StepsLeft = b - 1
	eL = Fn9518(m, c, 27750409, 8)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		e = Q
		f = n
		g = c
		h = 5
		goto a
	}
	au = eL
	goto bo
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	goto W
X:
	bz = 0
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	av = c
	aw = 25295860
	x = u
	bA = bz
bq:
	eZ = m.G1
	if eZ == 2 {
		goto br
	}
	bB = bz
bs:
	e6 = m.G1
	if e6 == 0 {
		goto bt
	}
	ay = bA
bu:
	e8 = m.G1
	bC = 0
	if base.B2i32(e8 == bC)|base.B2i32(bB == bC) != 0 {
		goto bv
	}
	bD = x
bw:
	fb = m.G1
	if fb == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fl = m.G1
	if fl == 1 {
		e = R
		f = n
		g = c
		h = 6
		goto a
	}
	az = bE
	goto Y
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 16
	eU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	eW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = eV
	aw = eW
	x = eX
	bA = eY
	goto bq
by:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	bE = 0
	goto o
br:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bB = e5
	goto bs
bt:
	e7 = m.G0
	ax = e7 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = x
	ay = ax
	goto bu
bv:
	m.StepsLeft = b - 1
	e9 = Fn9357(m, av, aw, x)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto by
	}
	bD = e9
	goto bw
bx:
	m.G0 = ay + 16
	bE = bD
	goto o
Z:
	aA = 0
	fo = m.G1
	if fo == 2 {
		goto bz
	}
	aC = c
	k = U
	bF = aA
bA:
	fw = m.G1
	if fw == 2 {
		goto bB
	}
	aD = aA
bC:
	fD = m.G1
	if fD == 0 {
		goto bD
	}
	bG = aA
	V = bF
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
bG:
	fH = m.G1
	bH = 0
	if base.B2i32(fH == bH)|base.B2i32(aD == bH) != 0 {
		goto bH
	}
	aF = k
bI:
	fK = m.G1
	if fK == 0 {
		goto bJ
	}
bK:
	W = aF
bL:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aD == 1) != 0 {
		goto bM
	}
	bJ = W
bN:
	fO = m.G1
	if fO == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fY = m.G1
	if fY == 1 {
		e = U
		f = n
		g = c
		h = 7
		goto a
	}
	bN = bM
	goto aa
bz:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	fu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = ft
	k = fu
	bF = fv
	goto bA
q:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bL
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = V
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	bM = 0
	goto p
bB:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aD = fC
	goto bC
bD:
	fE = m.G0
	aE = fE - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = k
	bG = base.B2i32(k == 0)
	V = aE
	goto bE
bF:
	if bG != 0 {
		goto r
	}
	if k&3 != 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if fG&31 == 5 {
		W = k
		goto bL
	}
r:
	goto bG
bH:
	m.StepsLeft = b - 1
	fI = Fn7622(m, k, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bK = k
		bL = 0
		goto q
	}
	aF = fI
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	goto bK
bM:
	m.StepsLeft = b - 1
	fM = Fn9607(m, aC, W)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fN = m.G1
	if fN == bI {
		bK = W
		bL = bI
		goto q
	}
	bJ = fM
	goto bN
bO:
	m.G0 = V + 16
	bM = bJ
	goto p
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bP = base.B2i32(0 <= bO)
	if 0 <= bO {
		y = bP
		goto d
	}
	aH = bP
	goto ac
ad:
	m.StepsLeft = b - 1
	f1 = Fn9518(m, c, 27750408, 9)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = aH
		f = n
		g = c
		h = 8
		goto a
	}
	bQ = f1
	goto ae
af:
	bR = 1
	m.StepsLeft = b - 1
	f4 = Fn9518(m, c, 25332089, bR)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == bR {
		e = y
		f = n
		g = c
		h = 9
		goto a
	}
	bS = f4
	goto ag
ai:
	m.G0 = u + 16
	m.StepsLeft = b
	return bT
}
func Fn6442(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aA, aB, aC, aD, aE, A, aF, aG, aH, c, V, W, aI, aJ, aK int32
	var aL, aM, aN, aO, d, aP, aQ, X, k, l, aR, B, i, aS, Y, C int32
	var aT, Z, aU, aV, e, aW, aX, aY, q, aa, ab, ac, n, D, aZ, a0 int32
	var ad, a1, r, a2, a3, s, a4, ae, a5, a6, a7, a8, a9, af, ba, bb int32
	var t, ag, bc, bd, be, bf, bg, bh, bi, ah, bj, bk, ai, o, bl, bm int32
	var E, aj, bn, F, ak, G, bo, al, bp, bq, H, br, bs, bt, bu, bv int32
	var bw, bx, am, by, bz, bA, an, bB, ao, I, bC, j, p, bD, bE, bF int32
	var ap, J, bG, bH, u, bI, bJ, bK, K, v, bL, L, bM, bN, bO, bP int32
	var bQ, aq, bR, bS, ar, as, bT, bU, bV, bW, bX, bY, bZ, at, b0, b1 int32
	var N, au, O, P, b2, av, b3, b4, b5, b6, b7, b8, b9, ca, aw, cb int32
	var cc, cd, ce, cf, cg, w, ch, ci, cj, ax, Q, ck, cl, x, cm, cn int32
	var co, ay, R, cp, cq, y, cr, cs, ct, S, az, cu, cv, cw, cx, T int32
	var cy, cz, cA, f, g, h, cB, cC, cD, cE, cF, cG, U, cH, cI, cJ int32
	z = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	c = l0
	V = z
	W = z
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	d = z
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	k = V
	l = W
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	i = k
m:
	aS = m.G1
	if i != 0 {
		goto n
	}
	Y = 1
o:
	C = 0
	aT = m.G1
	if base.B2i32(aT == C)|base.B2i32(d == C) != 0 {
		goto p
	}
	Z = C
q:
	if Z != 0 {
		goto r
	}
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	n = c
	D = i
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	r = D
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	s = n
y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	ao = s
A:
	I = ao
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
	j = I
	p = r
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ap = j
	J = p
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	u = ap
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	K = u
	v = J
M:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	cf = m.G1
	if cf == 0 {
		goto P
	}
	w = K
Q:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
S:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	ax = w
	Q = v
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	x = ax
W:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	ay = x
	R = Q
aa:
	cp = m.G1
	if cp == 0 {
		goto ab
	}
	y = ay
ac:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	S = y
	az = R
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	T = S
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = aF
	V = aH
	W = aG
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = h
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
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
	d = aO
	goto i
j:
	aQ = m.G0
	X = aQ - 16
	m.G0 = X
	k = base.B2i32(c == 0)
	l = X
	goto k
l:
	if k != 0 {
		j = c
		p = k
		goto b
	}
	if c&3 != 0 {
		j = c
		p = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&2048 != 0 {
		j = c
		p = B
		goto b
	}
	i = base.B2i32(B&16415 != 16389)
	goto m
n:
	Y = aS
	goto o
p:
	Z = Y
	goto q
r:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		f = c
		g = i
		h = 0
		goto a
	}
	goto s
t:
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		ap = e
		J = i
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aW < 0 {
		K = e
		v = i
		goto M
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if aX&4 == 0 {
		ax = e
		Q = i
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if aY != 0 {
		ay = e
		R = i
		goto aa
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if q != 0 {
		goto am
	}
	ac = q
an:
	n = e
	D = ac
	goto u
am:
	aa = *(*int32)(unsafe.Add(a, _consts[63]))
	ab = base.B2i32(aa != q)
	if aa != q {
		S = e
		az = ab
		goto ag
	}
	ac = ab
	goto an
v:
	m.StepsLeft = b - 1
	a0 = Fn6541(m, n)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a1 = m.G1
	if a1 == ad {
		f = n
		g = D
		h = ad
		goto a
	}
	r = a0
	goto w
x:
	if r == 0 {
		I = 2
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n+68)))
	s = a3
	goto y
z:
	ae = 0
	a5 = m.G1
	if a5 == 2 {
		goto ao
	}
	t = s
	ag = ae
ap:
	bc = m.G1
	if bc == 2 {
		goto aq
	}
	ah = ae
ar:
	bj = m.G1
	if bj == 0 {
		goto as
	}
	o = ag
at:
	bl = m.G1
	if bl == 0 {
		goto au
	}
	G = t
av:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ah == al) != 0 {
		goto aw
	}
ax:
	bq = m.G1
	if bq == 0 {
		goto ay
	}
	H = G
c:
	br = m.G1
	if br == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		f = s
		g = r
		h = 2
		goto a
	}
	ao = an
	goto A
ao:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	bb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = ba
	ag = bb
	goto ap
aA:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(am))) = G
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = o
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	an = 0
	goto d
aq:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ah = bi
	goto ar
as:
	bk = m.G0
	ai = bk - 16
	m.G0 = ai
	o = ai
	goto at
au:
	if t == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t+68)))
	E = bm & 16777215
	aj = base.B2i32(255 < uint32(E))
	if aj == 0 {
		goto aC
	}
	ak = aj
aD:
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	G = ak
	goto av
aB:
	H = 2
	goto c
aC:
	bn = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	F = Fn3994(m, bn, E)
	a = m.M
	b = m.StepsLeft
	if F != 2 {
		H = F
		goto c
	}
	ak = F
	goto aD
aw:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto aA
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.G0 = o + 16
	an = H
	goto d
C:
	m.G0 = l + 16
	m.StepsLeft = b
	return I
D:
	m.StepsLeft = b - 1
	Fn5180(m, j)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = j
		g = p
		h = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bH = *(*int32)(unsafe.Add(a, _consts[84]))
	u = bH
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, u, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = u
		g = J
		h = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	L = 0
	bM = m.G1
	if bM == 2 {
		goto aE
	}
	ar = L
	as = L
aF:
	bT = m.G1
	if bT == 2 {
		goto aG
	}
	at = L
aH:
	b0 = m.G1
	if b0 == 0 {
		goto aI
	}
	O = ar
	P = as
aJ:
	b2 = m.G1
	av = 0
	if base.B2i32(b2 == av)|base.B2i32(at == av) != 0 {
		goto aK
	}
aL:
	b4 = m.G1
	if b4 == 0 {
		goto aM
	}
e:
	ce = m.G1
	if ce == 1 {
		f = K
		g = v
		h = 5
		goto a
	}
	goto O
aE:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bS
	as = bR
	goto aF
aN:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = P
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = O
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	goto e
aG:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	at = bZ
	goto aH
aI:
	b1 = m.G0
	N = b1 - 16
	m.G0 = N
	m.StepsLeft = b - 1
	au = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = au
	O = au
	P = N
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn10145(m, O)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto aN
	}
	goto aL
aM:
	m.G0 = P + 16
	goto e
P:
	cg = *(*int32)(unsafe.Add(a, _consts[84]))
	w = cg
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, w, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		f = w
		g = v
		h = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	x = cl
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, x, 25275288, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = x
		g = Q
		h = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	y = cq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, y, 25184909, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = y
		g = R
		h = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cv = *(*int32)(unsafe.Add(a, uint32(S+68)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	T = cx
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25169590, l)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		f = T
		g = az
		h = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bb, bc, bd, be, bf, f, bg, bh, bi, bj, bk, bl, bm, bn, g int32
	var G, av, aw, z, ax, H, h, bo, bp, bq, br, bs, bt, bu, l, bv int32
	var bw, ay, bx, by, az, I, A, e, bz, bA, J, bB, aA, ae, bC, bD int32
	var bE, bF, bG, K, bH, bI, bJ, bK, L, af, aB, aC, bL, bM, bN, bO int32
	var bP, bQ, bR, aD, bS, bT, bU, ag, ah, bV, aE, bW, bX, aF, bY, bZ int32
	var b0, b1, b2, b3, b4, N, b5, b6, b7, aG, b8, i, b9, ai, O, aj int32
	var ca, n, P, Q, c, cb, R, cc, aH, aI, aJ, cd, ce, aK, B, S int32
	var T, cf, aL, cg, ch, aM, ci, ak, cj, ck, cl, cm, cn, co, cp, cq int32
	var al, cr, cs, ct, cu, cv, cw, cx, cy, aN, cz, cA, cB, cC, cD, cE int32
	var cF, aO, cG, cH, cI, cJ, cK, cL, cM, d, U, o, am, cN, cO, aP int32
	var an, ao, aQ, V, cP, aR, C, p, D, cQ, aS, cR, cS, E, cT, cU int32
	var cV, aT, ap, aU, q, cW, cX, aq, cY, aV, ar, as, aW, cZ, F, c0 int32
	var c1, W, c2, aX, aY, aZ, a0, X, Y, Z, aa, ab, ac, ad, c3, c4 int32
	var c5, c6, c7, c8, c9, da, at, db, dc, dd, de, df, dg, dh, di, a1 int32
	var dj, dk, dl, dm, dn, do, dp, a2, dq, dr, ds, dt, du, dv, dw, a3 int32
	var a4, a5, a6, a7, a8, a9, dx, dy, au, dz, dA, dB, r, s, t, u int32
	var v, w, x, y, dC, dD, dE, dF, dG, dH, j, dI, dJ, dK int32
	var ba, dL int64
	k = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	g = l0
	G = l1
	av = k
	aw = k
	z = k
	ax = k
	H = k
	h = k
g:
	bo = m.G1
	if bo == 2 {
		goto h
	}
	l = k
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	I = av
	A = aw
	e = ax
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	J = I
m:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(l == aA) != 0 {
		goto n
	}
	i = A
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	n = g
	P = J
	Q = z
	c = H
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	B = P
	S = i
	T = Q
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	ak = n
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	d = ak
	U = B
	o = S
	am = T
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	C = am
	p = e
	D = h
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	E = U
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	aY = d
	aZ = o
	a0 = C
G:
	X = aY
	Y = E
	Z = aZ
	aa = a0
	ab = p
	ac = c
	ad = D
d:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(l == 4) != 0 {
		goto H
	}
I:
	dw = m.G1
	if dw == 0 {
		goto J
	}
	a3 = X
	a4 = Y
	a5 = Z
	a6 = aa
	a7 = ab
	a8 = ac
	a9 = ad
K:
	dx = m.G1
	if dx == 0 {
		goto L
	}
	au = a3
M:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 5) != 0 {
		goto N
	}
O:
	dB = m.G1
	if dB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 32
	bf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bg
	G = bn
	av = bh
	aw = bi
	z = bj
	ax = bk
	H = bl
	h = bm
	goto g
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = y
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 32
	m.StepsLeft = b
	return 0
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	l = bu
	goto i
j:
	bw = m.G0
	ay = bw - 16
	m.G0 = ay
	bx = *(*int32)(unsafe.Add(a, uint32(g+12)))
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	az = bx + by
	I = base.B2i32(az <= 0)
	A = az
	e = ay
	goto k
l:
	if I != 0 {
		X = g
		Y = I
		Z = A
		aa = z
		ab = e
		ac = H
		ad = h
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	J = bA
	goto m
n:
	ae = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	L = J
	af = A
	aB = ae
	aC = ae
R:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	aD = ae
T:
	bS = m.G1
	if bS == 0 {
		goto U
	}
	ag = aB
	ah = aC
V:
	bV = m.G1
	aE = 0
	if base.B2i32(bV == aE)|base.B2i32(aD == aE) != 0 {
		goto W
	}
	aF = L
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		r = g
		s = J
		t = A
		u = z
		v = e
		w = H
		x = h
		y = 0
		goto a
	}
	i = aG
	goto o
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bH
	af = bI
	aB = bK
	aC = bJ
	goto R
Z:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aG = 0
	goto e
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aD = bR
	goto T
U:
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bU = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	ag = bT
	ah = bU
	goto V
W:
	m.StepsLeft = b - 1
	bW = Fn9473(m, ag, L, af, ah)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto Z
	}
	aF = bW
	goto X
Y:
	aG = aF
	goto e
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(O+56)))
	if aj^2147483647 < ai {
		a3 = O
		a4 = aj
		a5 = i
		a6 = z
		a7 = e
		a8 = ai
		a9 = h
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O+48)))
	n = O
	P = aj
	Q = base.B2i32(ca == 0)
	c = ai
	goto q
r:
	if Q == 0 {
		goto aa
	}
	aH = Q
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	aI = i + 16
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cd = base.B2i32(aJ&32 == 0)
	if aJ&32 == 0 {
		goto ac
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = ce
ad:
	B = aK
	S = cd
	T = aH
	goto s
aa:
	R = *(*int32)(unsafe.Add(a, uint32(n+60)))
	cc = base.B2i32(R < P+c)
	if R < P+c {
		d = n
		U = cc
		o = i
		am = R
		goto A
	}
	aH = R
	goto ab
ac:
	aK = aI
	goto ad
t:
	m.StepsLeft = b - 1
	Fn6300(m, B, c, n)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cg = m.G1
	if cg == aL {
		r = n
		s = B
		t = S
		u = T
		v = e
		w = c
		x = h
		y = aL
		goto a
	}
	goto u
v:
	aM = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	ak = ci
	goto w
x:
	ck = m.G1
	if ck == 2 {
		goto ae
	}
	al = G
af:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aN = 0
ah:
	if base.B2i32(cr == 0)|base.B2i32(aN == 0) != 0 {
		goto ai
	}
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
al:
	cL = m.G1
	if cL == 1 {
		r = ak
		s = B
		t = S
		u = T
		v = e
		w = c
		x = h
		y = 2
		goto a
	}
	goto y
ae:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	al = cq
	goto af
am:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aO
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = al
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aO
	goto al
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aN = cy
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5234(m, al, 6, 10)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = *(*int64)(unsafe.Add(a, uint32(cO+192)))
	aP = d + 152
	dL = *(*int64)(unsafe.Add(a, uint32(aP)))
	if ba != dL {
		goto an
	}
ao:
	ao = d + 132
	aQ = ao
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ao != V {
		goto aq
	}
ar:
	if V != ao {
		X = d
		Y = U
		Z = o
		aa = am
		ab = e
		ac = c
		ad = h
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+56)))
	C = o + 16
	p = aR + c
	D = aR
	goto C
an:
	*(*int64)(unsafe.Add(a, uint32(aP))) = ba
	an = d + 132
	*(*int32)(unsafe.Add(a, uint32(d+136))) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = an
	goto ao
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if cP == 2 {
		aQ = V
		goto ap
	}
	goto ar
D:
	aS = 1
	m.StepsLeft = b - 1
	cR = Fn5699(m, p, aS)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aS {
		r = d
		s = U
		t = o
		u = C
		v = p
		w = c
		x = D
		y = 3
		goto a
	}
	E = cR
	goto E
F:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cU&32 != 0 {
		goto as
	}
	aT = C
at:
	if c != 0 {
		goto au
	}
av:
	ap = d + 52
	aU = d + 48
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if D != 0 {
		goto aw
	}
ax:
	cX = m.G0
	aq = cX - 16
	m.G0 = aq
	if q == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	if cY != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn12692(m, q)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = aq + 16
	*(*int32)(unsafe.Add(a, uint32(d+60))) = p
	aX = d + 56
	*(*int32)(unsafe.Add(a, uint32(aX))) = p
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = E
	aY = aX
	aZ = ap
	a0 = q
	goto G
as:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = cV
	goto at
au:
	base.MemoryCopy(m, E, aT, c)
	goto av
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	base.MemoryCopy(m, E+c, cW+q, D)
	goto ax
ay:
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	if aV == 0 {
		goto az
	}
	F = aV
aA:
	if F == 0 {
		W = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[69]))
	if c0 != 0 {
		W = F
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn5700(m, c1, q)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	c2 = Fn5582(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, c2, q)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	m.StepsLeft = b - 1
	ar = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	as = 0
	if ar == as {
		W = as
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if aW == 0 {
		W = as
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	F = cZ
	goto aA
H:
	c4 = m.G1
	if c4 == 2 {
		goto aB
	}
	at = G
aC:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	a1 = 0
aE:
	if base.B2i32(db == 0)|base.B2i32(a1 == 0) != 0 {
		goto aF
	}
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
aI:
	dv = m.G1
	if dv == 1 {
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 4
		goto a
	}
	goto I
aB:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	at = da
	goto aC
aJ:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + a2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = at
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + a2
	goto aI
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a1 = di
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5234(m, at, 6, 10)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aJ
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dy = *(*int32)(unsafe.Add(a, _consts[84]))
	au = dy
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, au, 25273155, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = au
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = a9
		y = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bw, bx, by, bz, bA, g, bB, bC, bD, bE, bF, bG, bH, bI, aL int32
	var c, K, L, x, y, z, A, bJ, bK, bL, bM, bN, bO, bP, h, bQ int32
	var N, bR, aM, ab, O, P, aN, aO, aP, aQ, aR, aS, i, l, aT, n int32
	var f, e, o, bS, ac, bT, bU, bV, aU, aV, aW, aX, ad, ae, bW, aY int32
	var aZ, bX, bY, bZ, b0, b1, a0, b2, b3, Q, a1, b4, b5, b6, b7, b8 int32
	var b9, ca, a2, cb, cc, R, cd, a3, af, ce, cf, B, cg, a4, ch, a5 int32
	var ci, cj, ck, cl, cm, cn, a6, co, cp, cq, a7, cr, ag, cs, S, ah int32
	var ct, a8, T, d, cu, cv, a9, ba, cw, ai, aj, cx, bb, cy, cz, cA int32
	var cB, cC, ak, cD, cE, cF, C, al, bc, cG, cH, cI, cJ, cK, cL, cM int32
	var am, cN, cO, U, bd, cP, be, bf, cQ, cR, cS, cT, an, cU, bg, cV int32
	var cW, bh, bi, cX, cY, cZ, c0, c1, c2, ao, c3, c4, c5, bj, c6, c7 int32
	var ap, c8, c9, da, bk, V, db, W, X, dc, dd, de, Y, df, dg, aq int32
	var D, E, F, G, H, I, dh, bl, ar, di, dj, dk, bm, as, at, Z int32
	var au, av, aw, ax, dl, dm, dn, ay, do, bn, az, aA, aB, aC, aD, aE int32
	var aF, dp, bo, dq, dr, ds, dt, du, aG, dv, dw, dx, J, aH, bp, dy int32
	var dz, dA, dB, dC, dD, dE, aI, dF, dG, aa, bq, dH, br, bs, dI, dJ int32
	var dK, dL, aJ, dM, bt, dN, dO, bu, bv, dP, dQ, dR, dS, dT, dU, aK int32
	var dV, dW, dX, dY, dZ, p, q, r, s, t, u, v, w, d0, d1, d2 int32
	var d3, d4, d5, j, d6, d7, d8 int32
	k = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	aL = l0
	c = l1
	K = k
	L = k
	x = k
	y = k
	z = k
	A = k
j:
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	h = k
l:
	bQ = m.G1
	if bQ != 0 {
		goto m
	}
	N = base.B2i32(c == 0)
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	aO = N
	aP = K
	aQ = L
	aR = x
	aS = y
	i = z
	l = A
p:
	aT = aO
	n = aP
	f = aQ
	e = aR
	o = aS
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS != 0 {
		goto r
	}
	ac = n & 8192
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	ad = ac
	ae = n
u:
	bW = m.G1
	aY = 0
	if base.B2i32(bW == aY)|base.B2i32(h == aY) != 0 {
		goto v
	}
	ag = ad
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	S = ag
	ah = ae
b:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	T = S
	d = ah
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	aj = T
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
	ap = aj
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	bk = ap
H:
	V = bk
I:
	db = m.G1
	if db == 0 {
		goto J
	}
	W = f
	X = o
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	Y = V
M:
	df = m.G1
	if df == 0 {
		goto N
	}
	aq = Y
	D = d
	E = W
	F = e
	G = X
	H = i
	I = l
c:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	ar = aq
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bm = E
R:
	as = ar
	at = D
	Z = bm
	au = F
	av = G
	aw = H
	ax = I
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	ay = as
U:
	do = m.G1
	if do == 0 {
		goto V
	}
	az = ay
	aA = at
	aB = Z
	aC = au
	aD = av
	aE = aw
	aF = ax
d:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
X:
	dZ = m.G1
	if dZ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 32
	bA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = bB
	c = bI
	K = bC
	L = bD
	x = bE
	y = bF
	z = bG
	A = bH
	goto j
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = w
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 32
	m.StepsLeft = b
	return 0
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	h = bP
	goto l
m:
	N = aL
	goto n
o:
	if N != 0 {
		aq = N
		D = K
		E = L
		F = x
		G = y
		H = z
		I = A
		goto c
	}
	aM = c & 3
	if aM != 0 {
		aq = aM
		D = K
		E = L
		F = x
		G = y
		H = z
		I = A
		goto c
	}
	ab = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = O&31 - 7
	switch P {
	case 0:
	default:
		az = P
		aA = O
		aB = ab
		aC = x
		aD = y
		aE = z
		aF = A
		goto d
	case 13:
		as = P
		at = O
		Z = ab
		au = x
		av = y
		aw = z
		ax = A
		goto S
	}
	aN = 0
	aO = P
	aP = O
	aQ = ab
	aR = aN
	aS = aN
	i = c + 12
	l = c + 20
	goto p
r:
	ac = aT
	goto s
t:
	if ac == 0 {
		goto Z
	}
	aU = base.B2i32(uint32(f) < uint32(int32(uint32(n)>>15)&127))
	if uint32(f) < uint32(int32(uint32(n)>>15)&127) {
		S = i
		ah = aU
		goto b
	}
	aV = aU
aa:
	aW = base.B2i32(1073741823 < uint32(e))
	if aW == 0 {
		goto ab
	}
	ad = aW
	ae = aV
	goto u
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if bU <= f {
		aV = n
		goto aa
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	S = bV
	ah = n
	goto b
ab:
	aX = 1
	m.StepsLeft = b
	return e<<(uint(aX)%32) | aX
v:
	aZ = 0
	bX = m.G1
	if bX == 2 {
		goto ac
	}
	Q = e
	a1 = aZ
ad:
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	a2 = aZ
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
	R = a1
ah:
	cd = m.G1
	a3 = 0
	if base.B2i32(cd == a3)|base.B2i32(a2 == a3) != 0 {
		goto ai
	}
	B = R
aj:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cr = m.G1
	if cr == 1 {
		p = ad
		q = ae
		r = f
		s = e
		t = o
		u = i
		v = l
		w = 0
		goto a
	}
	ag = a7
	goto w
ac:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Q = b2
	a1 = b3
	goto ad
al:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = R
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	a7 = 0
	goto e
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	a2 = ca
	goto af
ag:
	cc = *(*int32)(unsafe.Add(a, _consts[23]))
	R = cc
	goto ah
ai:
	af = 1
	m.StepsLeft = b - 1
	ce = Fn4174(m, R, af, af)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == af {
		goto al
	}
	B = ce
	goto aj
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a4&16384 != 0 {
		goto am
	}
	ch = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = Q
	a5 = 1
an:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = a5
	a7 = B
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(B))) = a4&-16744449 | 32768
	a5 = Q
	goto an
x:
	m.StepsLeft = b
	return ag
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(S+o)))
	T = base.B2i32(a8&255 == 14)
	d = a8
	goto z
A:
	if T != 0 {
		ap = T
		goto F
	}
	cv = base.B2i32(d == 0)
	if d == 0 {
		ai = cv
		goto f
	}
	a9 = d & 3
	if a9 != 0 {
		ai = a9
		goto f
	}
	ba = 0
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if cw&31 == 20 {
		V = ba
		goto I
	}
	ai = ba
f:
	aj = ai
	goto B
C:
	bb = 0
	cy = m.G1
	if cy == 2 {
		goto ao
	}
	C = d
	al = 20
	bc = bb
ap:
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	am = bb
ar:
	cN = m.G1
	cO = m.G1
	if cO != 0 {
		goto as
	}
	U = base.B2i32(C != 10)
at:
	if U != 0 {
		goto au
	}
	bd = 1
av:
	if bd != 0 {
		goto aw
	}
ax:
	cS = m.G1
	if cS == 0 {
		goto ay
	}
	an = U
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(am == 1) != 0 {
		goto aA
	}
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
aD:
	bj = 1
	c6 = m.G1
	if c6 == bj {
		p = aj
		q = d
		r = f
		s = e
		t = o
		u = i
		v = l
		w = bj
		goto a
	}
	goto D
ao:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	C = cD
	al = cE
	bc = cF
	goto ap
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bi
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = C
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bh
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto aD
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	am = cM
	goto ar
as:
	U = bc
	goto at
au:
	bd = cN
	goto av
aw:
	cP = m.G1
	be = 0
	if base.B2i32(cP == be)|base.B2i32(am == be) != 0 {
		goto aE
	}
aF:
	cR = m.G1
	if cR == 0 {
		goto aG
	}
	goto ax
aE:
	bf = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, bf)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		bh = U
		bi = bf
		goto g
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	cT = Fn5080(m, C)
	a = m.M
	b = m.StepsLeft
	an = cT
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5079(m, C, an, al)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cV = m.G1
	if cV == bg {
		bh = an
		bi = bg
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	c9 = Fn9936(m, d)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = ap
		q = d
		r = f
		s = e
		t = o
		u = i
		v = l
		w = 2
		goto a
	}
	bk = c9
	goto H
J:
	W = f + 1
	X = o + 4
	goto K
L:
	m.StepsLeft = b - 1
	dd = Fn6679(m, V)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		p = V
		q = d
		r = W
		s = e
		t = X
		u = i
		v = l
		w = 3
		goto a
	}
	Y = dd
	goto M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = Y
	n = dg
	f = W
	e = Y + e
	o = X
	goto q
O:
	bl = base.B2i32(c&255 != 14)
	if c&255 != 14 {
		az = bl
		aA = D
		aB = E
		aC = F
		aD = G
		aE = H
		aF = I
		goto d
	}
	ar = bl
	goto P
Q:
	m.StepsLeft = b - 1
	dj = Fn9936(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		p = ar
		q = D
		r = E
		s = F
		t = G
		u = H
		v = I
		w = 4
		goto a
	}
	bm = dj
	goto R
T:
	m.StepsLeft = b - 1
	dm = Fn6679(m, Z)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		p = as
		q = at
		r = Z
		s = au
		t = av
		u = aw
		v = ax
		w = 5
		goto a
	}
	ay = dm
	goto U
V:
	bn = 1
	m.StepsLeft = b
	return ay<<(uint(bn)%32) | bn
W:
	bo = 0
	dq = m.G1
	if dq == 2 {
		goto aH
	}
	J = c
	aH = 20
	bp = bo
aI:
	dy = m.G1
	if dy == 2 {
		goto aJ
	}
	aI = bo
aK:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto aL
	}
	aa = base.B2i32(J != 10)
aM:
	if aa != 0 {
		goto aN
	}
	bq = 1
aO:
	if bq != 0 {
		goto aP
	}
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	aJ = aa
aS:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aI == 1) != 0 {
		goto aT
	}
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
aW:
	dY = m.G1
	if dY == 1 {
		p = az
		q = aA
		r = aB
		s = aC
		t = aD
		u = aE
		v = aF
		w = 6
		goto a
	}
	goto X
aH:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aG)))
	dw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	J = dv
	aH = dw
	bp = dx
	goto aI
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bv
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = J
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bu
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aW
aJ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aI = dE
	goto aK
aL:
	aa = bp
	goto aM
aN:
	bq = dF
	goto aO
aP:
	dH = m.G1
	br = 0
	if base.B2i32(dH == br)|base.B2i32(aI == br) != 0 {
		goto aX
	}
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	goto aQ
aX:
	bs = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, bs)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bu = aa
		bv = bs
		goto h
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	dL = Fn5080(m, J)
	a = m.M
	b = m.StepsLeft
	aJ = dL
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5079(m, J, aJ, aH)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dN = m.G1
	if dN == bt {
		bu = aJ
		bv = bt
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, g, i, c, h, L, A, T, U, V, W, X, ax, ay, az int32
	var aA, aB, aC, aD, j, aE, aF, B, Y, aG, aH, C, D, E, u, v int32
	var aI, Z, aa, aJ, aK, w, aL, N, ab, aM, aN, F, d, G, aO, O int32
	var aP, aQ, x, aR, P, aS, l, y, aT, aU, aV, aW, H, aX, aY, aZ int32
	var a0, a1, I, J, a2, ac, ad, a3, a4, z, a5, ae, Q, a6, a7, a8 int32
	var R, S, a9, af, ba, bb, K, bc, ag, bd, n, o, p, q, r, s int32
	var t, be, bf, bg, bh, bi, bj, f, bk, bl, bm int32
	k = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	g = l0
	i = l1
	c = l2
	h = l3
	L = l4
	A = l5
	T = k
	U = k
	V = k
	W = k
	X = k
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	j = k
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	C = T
	D = U
	E = V
	u = W
	v = X
h:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(j == Z) != 0 {
		goto i
	}
	w = C
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	F = w
	d = D
	G = E
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	x = F
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	l = x
	y = G
p:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	H = i
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	I = H
	J = h
x:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 4) != 0 {
		goto y
	}
	z = J
z:
	a5 = m.G1
	if a5 == 0 {
		goto A
	}
	Q = I
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	R = Q
	S = c
D:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 5) != 0 {
		goto E
	}
	K = g
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
b:
	bd = m.G1
	if bd == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 44
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	as = *(*int32)(unsafe.Add(a, uint32(e)+28))
	at = *(*int32)(unsafe.Add(a, uint32(e)+32))
	au = *(*int32)(unsafe.Add(a, uint32(e)+36))
	av = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = am
	i = aw
	c = an
	h = ao
	L = ap
	A = aq
	T = ar
	U = as
	V = at
	W = au
	X = av
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = t
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 44
	m.StepsLeft = b
	return
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto f
g:
	aF = m.G0
	B = aF - 32
	m.G0 = B
	Y = c + 4
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 3
	C = aH
	D = aG
	E = B + 16
	u = B
	v = Y
	goto h
i:
	aa = 1
	m.StepsLeft = b - 1
	aJ = Fn6736(m, g, C, D, 16, aa, E)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == aa {
		n = i
		o = c
		p = h
		q = C
		r = D
		s = E
		t = 0
		goto a
	}
	w = aJ
	goto j
k:
	N = h + 12
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = w
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 5
	F = aM
	d = N
	G = aN
	goto l
m:
	O = 1
	m.StepsLeft = b - 1
	aP = Fn6736(m, g, G, F, 16, O, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == O {
		n = i
		o = c
		p = h
		q = F
		r = d
		s = G
		t = O
		goto a
	}
	x = aP
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = P
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(P+4))) = x
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	l = aS
	y = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn6781(m, g, l, h, 0, A)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = i
		o = c
		p = h
		q = l
		r = d
		s = y
		t = 2
		goto a
	}
	goto r
s:
	aW = *(*int32)(unsafe.Add(a, uint32(i+20)))
	H = aW
	goto t
u:
	m.StepsLeft = b - 1
	Fn6781(m, g, H, h, 0, A)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		n = H
		o = c
		p = h
		q = l
		r = d
		s = y
		t = 3
		goto a
	}
	goto v
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = a1
	J = a0
	goto x
y:
	ac = 0
	ad = 1
	m.StepsLeft = b - 1
	a3 = Fn6800(m, g, I, J, 161, 7, ac, ad, ac)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ad {
		n = I
		o = c
		p = J
		q = l
		r = d
		s = y
		t = 4
		goto a
	}
	z = a3
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = z
	Q = base.B2i32(L == 0)
	goto B
C:
	if Q != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	R = a7
	S = a8
	goto D
E:
	af = 0
	m.StepsLeft = b - 1
	ba = Fn6733(m, g, R, S, 9, af, af)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		n = R
		o = S
		p = z
		q = l
		r = d
		s = y
		t = 5
		goto a
	}
	K = ba
	goto F
G:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = K
	goto b
H:
	m.G0 = u + 32
	goto I
}
func Fn7520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, b3, b4, b5, b6, b7, F, b8, b9, ca, n, f, aE, cb, cc, cd int32
	var ce, cf, cg, ch, l, ci, cj, aF, d, aa, ck, aG, aH, cl, cm, aI int32
	var G, z, cn, aJ, aK, co, cp, cq, cr, A, cs, ab, ct, cu, ac, cv int32
	var ad, H, cw, cx, cy, cz, cA, cB, aL, cC, I, cD, cE, cF, cG, cH int32
	var cI, cJ, ae, cK, aM, cL, cM, cN, aN, aO, cO, aP, cP, cQ, cR, aQ int32
	var cS, cT, cU, cV, cW, cX, aR, cY, cZ, c0, c1, af, aS, c2, ag, aT int32
	var J, aU, c3, K, aV, ah, aW, aX, aY, aZ, ai, L, a0, a1, a2, aj int32
	var N, a3, a4, ak, a5, a6, O, a7, a8, a9, ba, al, am, c4, bb, c5 int32
	var j, P, c6, an, c7, c8, c9, da, db, o, dc, dd, de, df, dg, dh int32
	var ao, Q, R, S, bc, bd, di, dj, dk, dl, dm, dn, do, ap, dp, dq int32
	var aq, be, dr, ds, dt, T, U, ar, du, bf, bg, dv, dw, k, dx, dy int32
	var bh, V, W, as, dz, bi, bj, bk, dA, bl, bm, bn, bo, dB, bp, dC int32
	var dD, bq, br, bs, bt, dE, dF, dG, dH, dI, dJ, p, dK, dL, dM, bu int32
	var dN, e, dO, dP, dQ, dR, B, q, dS, bv, bw, dT, bx, dU, dV, dW int32
	var dX, dY, dZ, d0, by, d1, d2, d3, d4, d5, d6, d7, bz, d8, d9, at int32
	var ea, bA, bB, eb, ec, ed, ee, ef, eg, eh, bC, ei, ej, ek, el, em int32
	var en, eo, r, s, t, ep, eq, er, es, et, eu, X, ev, ew, ex int32
	var ey, u, ez, eA, au, eB, v, bD, bE, bF, bG, bH, bI, C, c, g float64
	var bJ, bK, bL, bM, bN, h, w, bO, bP, bQ, i, D, bR, x float64
	var E, av, y, bS, bT, bU, bV, aw, bW, bX, bY, ax, ay, az, bZ, b0 int64
	var aA, aB, Y, aC, b1, aD, b2 int64
	Z = 0
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	n = l0
	f = l1
	aE = Z
	u = float64(0)
p:
	cb = m.G1
	if cb == 2 {
		goto q
	}
	l = Z
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	d = aE
	aa = Z
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	aH = aa
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	G = n
	z = f
x:
	cn = m.G1
	aJ = 0
	if base.B2i32(cn == aJ)|base.B2i32(l == aJ) != 0 {
		goto y
	}
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	A = G
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	ac = z
D:
	cv = m.G1
	if cv == 0 {
		B = A
		q = ac
		D = u
		goto b
	}
	ad = A
	H = ac
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	bI = u
G:
	af = ad
	aS = H
	C = bI
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	aT = aS
J:
	J = af
	aU = aT
	c = C
K:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
	a9 = J
	ba = aU
	bQ = c
M:
	al = a9
	am = ba
	i = bQ
f:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	j = al
	P = am
O:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
	e = P
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
S:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	B = j
	q = e
	D = i
b:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	bv = B
	bw = q
	bR = D
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
Y:
	eo = m.G1
	if eo == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ey = *(*float64)(unsafe.Add(a, uint32(F)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+16))
	n = b8
	f = b9
	aE = ca
	u = ey
	goto p
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = t
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = s
	*(*float64)(unsafe.Add(a, uint32(X)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = d
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	m.StepsLeft = b
	return 0
q:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	l = ch
	goto r
s:
	cj = m.G0
	aF = cj - 16
	m.G0 = aF
	d = aF
	aa = base.B2i32(f&1 == 0)
	goto t
u:
	if aa != 0 {
		aH = base.B2i32(f == 0)
		goto v
	}
	aG = f >> 1
	J = n
	aU = aG
	c = base.F64_convert_i32_s(aG)
	goto K
w:
	if aH != 0 {
		goto g
	}
	if f&2 != 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cm&31 - 4 {
	case 0:
		goto aa
	default:
	case 6:
		ad = n
		H = f
		goto E
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	G = d + 12
	z = d + 8
	goto x
aa:
	aI = f + 12
	ez = *(*float64)(unsafe.Add(a, uint32(aI)))
	af = n
	aS = aI
	C = ez
	goto H
y:
	aK = 1
	m.StepsLeft = b - 1
	Fn7386(m, G, z, aK)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == aK {
		r = G
		s = z
		x = u
		t = 0
		goto a
	}
	goto z
A:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = cr
	goto B
C:
	ab = 1
	m.StepsLeft = b - 1
	ct = Fn10834(m, A, 37, ab, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == ab {
		r = A
		s = z
		x = u
		t = ab
		goto a
	}
	ac = ct
	goto D
F:
	cx = m.G1
	if cx == 2 {
		goto ab
	}
	I = H
	au = float64(0)
ac:
	cD = m.G1
	if cD == 2 {
		goto ad
	}
	ae = 0
ae:
	cK = m.G1
	aM = 0
	if base.B2i32(cK == aM)|base.B2i32(ae == aM) != 0 {
		goto af
	}
	v = au
ag:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto ah
	}
	aN = base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000)))
ai:
	if aN != 0 {
		goto aj
	}
	aO = 1
ak:
	if aO != 0 {
		goto al
	}
	bF = v
am:
	cR = m.G1
	if cR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		r = ad
		s = H
		x = u
		t = 2
		goto a
	}
	bI = bH
	goto G
ab:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)))
	eA = *(*float64)(unsafe.Add(a, uint32(aL)+4))
	I = cC
	au = eA
	goto ac
i:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aQ
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = I
	*(*float64)(unsafe.Add(a, uint32(aR)+4)) = bG
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bH = float64(0)
	goto h
ad:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ae = cJ
	goto ae
af:
	m.StepsLeft = b - 1
	eB = Fn4234(m, I)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		bG = au
		aQ = 0
		goto i
	}
	v = eB
	goto ag
ah:
	aN = I
	goto ai
aj:
	aO = cM
	goto ak
al:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(ae == 1) != 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if cQ != 0 {
		goto aq
	}
	if base.F64_lt(v, float64(0)) != 0 {
		goto ar
	}
	bD = math.Float64frombits(uint64(0x7ff0000000000000))
as:
	bE = bD
at:
	bF = bE
	goto am
ao:
	m.StepsLeft = b - 1
	Fn5054(m, 25273388, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cP = m.G1
	if cP == aP {
		bG = v
		aQ = aP
		goto i
	}
	goto ap
aq:
	bE = v
	goto at
ar:
	bD = math.Float64frombits(uint64(0xfff0000000000000))
	goto as
an:
	bH = bF
	goto h
I:
	ag = base.F64_ne(C, C)
	if ag != 0 {
		al = af
		am = ag
		i = C
		goto f
	}
	aT = ag
	goto J
L:
	K = base.F64_eq(c, float64(0))
	if K != 0 {
		bv = J
		bw = K
		bR = c
		goto W
	}
	g = *(*float64)(unsafe.Add(a, uint32(J+12)))
	if base.F64_eq(g, float64(0)) != 0 {
		w = g
		goto d
	}
	bJ = base.F64_abs(c)
	bK = math.Float64frombits(uint64(0x7ff0000000000000))
	bL = base.F64_abs(g)
	if base.F64_eq(bJ, bK)&base.F64_ne(bL, bK) != 0 {
		w = g
		goto d
	}
	E = base.I64_reinterpret_f64(c)
	av = E << 1
	if av == 0 {
		goto j
	}
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	y = base.I64_reinterpret_f64(g)
	aV = 2047
	ah = base.I32_wrap_i64(int64(uint64(y)>>52)) & aV
	if ah != aV {
		goto au
	}
j:
	bM = base.F64_mul(g, c)
	h = base.F64_div(bM, bM)
c:
	if base.F64_eq(bJ, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		w = h
		goto d
	}
	if base.F64_eq(bL, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto av
	}
	w = h
d:
	a7 = base.F64_lt(base.F64_mul(c, w), float64(0))
	if a7 != 0 {
		goto aw
	}
	bO = w
ax:
	al = a7
	am = K
	i = bO
	goto f
av:
	a8 = base.F64_lt(base.F64_mul(c, h), float64(0))
	if a8 != 0 {
		goto ay
	}
	bP = h
az:
	a9 = a8
	ba = K
	bQ = bP
	goto M
au:
	bS = y << 1
	if uint64(bS) <= uint64(av) {
		goto aA
	}
	aW = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if ah == 0 {
		goto aB
	}
	L = ah
	aw = y&4503599627370495 | 4503599627370496
aC:
	if aW == 0 {
		goto aD
	}
	N = aW
	ax = E&4503599627370495 | 4503599627370496
aE:
	if N < L {
		goto aF
	}
	aA = aw
	ak = L
aG:
	aB = aA - ax
	if aB < 0 {
		Y = aA
		goto k
	}
	if aB != 0 {
		Y = aB
		goto k
	}
	h = base.F64_mul(g, float64(0))
	goto c
aA:
	if av == bS {
		goto aH
	}
	bN = g
aI:
	h = bN
	goto c
aH:
	bN = base.F64_mul(g, float64(0))
	goto aI
aB:
	aX = 0
	bT = y << 12
	if 0 <= bT {
		goto aJ
	}
	ai = aX
aK:
	L = ai
	aw = y << (uint(base.I64_extend_i32_u(1-ai)) % 64)
	goto aC
aJ:
	bU = bT
	aY = aX
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - 1
	bV = bU << 1
	if 0 <= bV {
		bU = bV
		aY = aZ
		goto aL
	}
	ai = aZ
	goto aK
aD:
	a0 = 0
	bW = E << 12
	if 0 <= bW {
		goto aM
	}
	aj = a0
aN:
	N = aj
	ax = E << (uint(base.I64_extend_i32_u(1-aj)) % 64)
	goto aE
aM:
	bX = bW
	a1 = a0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 - 1
	bY = bX << 1
	if 0 <= bY {
		bX = bY
		a1 = a2
		goto aO
	}
	aj = a2
	goto aN
aF:
	ay = aw
	a3 = L
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = ay - ax
	if az < 0 {
		bZ = ay
		goto l
	}
	if az != 0 {
		bZ = az
		goto l
	}
	h = base.F64_mul(g, float64(0))
	goto c
aQ:
	aA = b0
	ak = N
	goto aG
l:
	b0 = bZ << 1
	a4 = a3 - 1
	if N < a4 {
		ay = b0
		a3 = a4
		goto aP
	}
	goto aQ
k:
	if uint64(Y) <= 4503599627370495 {
		goto aR
	}
	aD = Y
	O = ak
aS:
	if 0 < O {
		goto aT
	}
	b2 = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(1-O)) % 64))
aU:
	h = base.F64_reinterpret_i64(y&int64(-9223372036854775807-1) | b2)
	goto c
aR:
	aC = Y
	a5 = ak
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = a5 - 1
	b1 = aC << 1
	if uint64(aC) < 2251799813685248 {
		aC = b1
		a5 = a6
		goto aV
	}
	aD = b1
	O = a6
	goto aS
aT:
	b2 = aD - 4503599627370496 | base.I64_extend_i32_u(O)<<52
	goto aU
aw:
	bO = base.F64_add(c, w)
	goto ax
ay:
	bP = base.F64_add(c, h)
	goto az
N:
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb
	c5 = *(*int32)(unsafe.Add(a, _consts[85]))
	j = bb
	P = c5
	goto O
P:
	an = 0
	c7 = m.G1
	if c7 == 2 {
		goto aW
	}
	ao = j
	Q = P
	R = 4
	S = 20
	bc = an
	bd = an
aX:
	di = m.G1
	if di == 2 {
		goto aY
	}
	ap = an
aZ:
	dp = m.G1
	if dp == 0 {
		goto a0
	}
	T = ao
	U = bc
	ar = bd
a1:
	du = m.G1
	bf = 0
	if base.B2i32(du == bf)|base.B2i32(ap == bf) != 0 {
		goto a2
	}
	k = T
a3:
	dx = m.G1
	dy = m.G1
	if dy != 0 {
		goto a4
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if k&3 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V&31 != 26 {
		goto e
	}
	if V&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V & -131078
	bj = V
	bk = bh
a5:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bl = bj
	bm = bk
	bn = base.B2i32(dA&64 == 0)
a6:
	if bn != 0 {
		goto a7
	}
	bo = 1
a8:
	if bo != 0 {
		goto a9
	}
ba:
	dD = m.G1
	if dD == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dN = m.G1
	if dN == 1 {
		r = j
		s = P
		x = i
		t = 3
		goto a
	}
	e = bu
	goto Q
aW:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	df = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = dc
	Q = dh
	R = dd
	S = de
	bc = df
	bd = dg
	goto aX
n:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bt
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ar
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	bu = 0
	goto m
aY:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ap = do
	goto aZ
a0:
	dq = m.G0
	aq = dq - 16
	m.G0 = aq
	be = 12
	dr = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+be)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+328)))
	T = dt
	U = aq
	ar = aq + be
	goto a1
a2:
	bg = 1
	m.StepsLeft = b - 1
	dv = Fn5599(m, T, Q, R, bg, S, ar)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bg {
		bq = T
		br = R
		bs = S
		bt = 0
		goto n
	}
	k = dv
	goto a3
a4:
	bl = R
	bm = S
	bn = Q
	goto a6
e:
	W = int32(uint32(bh-12) >> 2)
	as = 127
	dz = base.B2i32(uint32(W) < uint32(as))
	if uint32(W) < uint32(as) {
		goto bc
	}
	bi = as
bd:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bi<<19 | 1610612736
	bj = dz
	bk = W
	goto a5
bc:
	bi = W
	goto bd
a7:
	bo = dx
	goto a8
a9:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(ap == 1) != 0 {
		goto be
	}
bf:
	goto ba
be:
	m.StepsLeft = b - 1
	Fn5600(m, k)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dC = m.G1
	if dC == bp {
		bq = k
		br = bl
		bs = bm
		bt = bp
		goto n
	}
	goto bf
bb:
	m.G0 = U + 16
	bu = k
	goto m
R:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = i
	if e == 0 {
		B = j
		q = e
		D = i
		goto b
	}
	if e&3 != 0 {
		B = j
		q = e
		D = i
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dP&8 != 0 {
		B = j
		q = e
		D = i
		goto b
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		r = j
		s = e
		x = i
		t = 4
		goto a
	}
	goto U
V:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
X:
	bx = 0
	dU = m.G1
	if dU == 2 {
		goto bg
	}
	by = bx
bh:
	d1 = m.G1
	if d1 == 2 {
		goto bi
	}
	bz = bx
bj:
	d8 = m.G1
	if d8 == 0 {
		goto bk
	}
	at = by
bl:
	ea = m.G1
	bA = 0
	if base.B2i32(ea == bA)|base.B2i32(bz == bA) != 0 {
		goto bm
	}
bn:
	ec = m.G1
	if ec == 0 {
		goto bo
	}
bp:
	en = m.G1
	if en == 1 {
		r = bv
		s = bw
		x = bR
		t = 5
		goto a
	}
	goto Y
bg:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	by = d0
	goto bh
bq:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bB
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bC
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = at
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bC
	goto bp
bi:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bz = d7
	goto bj
bk:
	d9 = *(*int32)(unsafe.Add(a, _consts[86]))
	at = d9
	goto bl
bm:
	bB = 0
	m.StepsLeft = b - 1
	Fn5036(m, at, 25341776, bB)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, q, r, W int32
	var e, E, F, aL, aM, aN, aO, aP, aQ, aR, f, aS, aT, t, aU, X int32
	var aV, aW, G, aX, aY, u, aZ, a0, a1, a2, a3, a4, Y, a5, a6, v int32
	var H, a7, a8, a9, ba, bb, bc, bd, be, Z, bf, bg, aa, bh, bi, bj int32
	var bk, bl, bm, bn, ab, bo, bp, bq, ac, ad, br, d, bs, w, bt, ae int32
	var af, ag, I, bu, bv, bw, ah, bx, by, x, bz, bA, bB, bC, bD, bE int32
	var ai, bF, bG, y, J, bH, bI, bJ, bK, bL, bM, bN, bO, aj, bP, bQ int32
	var ak, bR, bS, bT, bU, bV, bW, bX, al, bY, bZ, b0, am, b1, c, b2 int32
	var b3, an, ao, ap, K, b4, b5, b6, aq, b7, ar, b8, b9, L, as, ca int32
	var cb, N, at, cc, O, cd, P, l, n, au, av, aw, Q, R, ax, z int32
	var s, ce, cf, A, cg, ch, ci, B, C, cj, ck, D, cl, cm, cn, S int32
	var T, U, V, co, ay, az, g, h, i, j, cp, cq, cr, cs, ct, cu int32
	var o, cv, cw, cx int32
	p = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	q = l0
	r = l1
	W = p
	e = p
	E = p
	F = p
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	f = p
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	t = W
l:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(f == X) != 0 {
		goto m
	}
	G = t
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	u = G
p:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	d = u
r:
	bs = m.G1
	if bs != 0 {
		goto s
	}
	w = base.B2i32(d == 0)
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	I = w
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	ah = I
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	x = ah
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	c = e
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	K = x
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	aq = K
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	z = aq
	s = c
b:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	A = z
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	B = A
	C = s
c:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	D = B
N:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	cn = m.G1
	if cn == 0 {
		goto Q
	}
	S = D
	T = r
	U = E
	V = F
d:
	co = m.G1
	if co == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = aF
	r = aK
	W = aG
	e = aH
	E = aI
	F = aJ
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = j
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto j
k:
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	t = aT
	goto l
m:
	m.StepsLeft = b - 1
	aV = Fn7598(m, r, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = q
		h = t
		i = e
		j = 0
		goto a
	}
	G = aV
	goto n
o:
	if G != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[88]))
		u = aY
		goto p
	}
	m.StepsLeft = b
	return 2
q:
	a0 = m.G1
	if a0 == 2 {
		goto S
	}
	v = q
	H = u
T:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto U
	}
	Z = 0
V:
	if base.B2i32(a7 == 0)|base.B2i32(Z == 0) != 0 {
		goto W
	}
	aa = v
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 1
	br = m.G1
	if br == ad {
		g = q
		h = u
		i = e
		j = ad
		goto a
	}
	d = ac
	goto r
S:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	v = a5
	H = a6
	goto T
Z:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	ac = 0
	goto e
U:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto V
W:
	m.StepsLeft = b - 1
	bf = Fn10642(m, v, H, 2)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto Z
	}
	aa = bf
	goto X
Y:
	ac = aa
	goto e
s:
	w = q
	goto t
u:
	if w != 0 {
		z = w
		s = e
		goto b
	}
	ae = d & 3
	if ae != 0 {
		z = ae
		s = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = base.B2i32(af&31 != 5)
	if af&31 != 5 {
		z = ag
		s = e
		goto b
	}
	I = ag
	goto v
w:
	m.StepsLeft = b - 1
	bv = Fn5398(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = I
		h = d
		i = e
		j = 2
		goto a
	}
	ah = bv
	goto x
y:
	by = *(*int32)(unsafe.Add(a, _consts[88]))
	x = by
	goto z
A:
	bA = m.G1
	if bA == 2 {
		goto aa
	}
	y = r
	J = x
ab:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	aj = 0
ad:
	if base.B2i32(bH == 0)|base.B2i32(aj == 0) != 0 {
		goto ae
	}
	ak = y
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b1 = m.G1
	if b1 == 1 {
		g = x
		h = d
		i = e
		j = 3
		goto a
	}
	c = am
	goto B
aa:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = bF
	J = bG
	goto ab
ah:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(al))) = y
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	am = 0
	goto f
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aj = bO
	goto ad
ae:
	m.StepsLeft = b - 1
	bP = Fn10642(m, y, J, 2)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ah
	}
	ak = bP
	goto af
ag:
	am = ak
	goto f
C:
	b3 = base.B2i32(c == 0)
	if c == 0 {
		B = b3
		C = c
		goto c
	}
	an = c & 3
	if an != 0 {
		B = an
		C = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = base.B2i32(ao&31 != 5)
	if ao&31 != 5 {
		B = ap
		C = c
		goto c
	}
	K = ap
	goto D
E:
	m.StepsLeft = b - 1
	b5 = Fn5398(m, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = K
		h = d
		i = c
		j = 4
		goto a
	}
	aq = b5
	goto F
G:
	ar = d + 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b8&32 != 0 {
		goto ai
	}
	L = ar
aj:
	as = c + 16
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ca&32 != 0 {
		goto ak
	}
	N = as
al:
	at = 12
	cc = *(*int32)(unsafe.Add(a, uint32(c+at)))
	O = cc + N
	cd = *(*int32)(unsafe.Add(a, uint32(d+at)))
	P = cd + L
	l = N
	n = L
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(n) {
		S = l
		T = n
		U = O
		V = P
		goto d
	}
	if uint32(O) <= uint32(l) {
		S = l
		T = n
		U = O
		V = P
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aw = 1
	if au != 47 {
		goto an
	}
	Q = 0
ao:
	if av != 47 {
		goto ap
	}
	R = 0
aq:
	if Q == R {
		l = l + aw
		n = n + aw
		goto am
	}
	if uint32(R) < uint32(Q) {
		goto ar
	}
	ax = 3
as:
	m.StepsLeft = b
	return ax
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	L = b9
	goto aj
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	N = cb
	goto al
an:
	Q = au
	goto ao
ap:
	R = av
	goto aq
ar:
	ax = -1
	goto as
H:
	cf = *(*int32)(unsafe.Add(a, _consts[18]))
	A = cf
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, A, 25246383, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = A
		h = d
		i = s
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ck = *(*int32)(unsafe.Add(a, _consts[18]))
	D = ck
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25246383, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = D
		h = d
		i = C
		j = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if uint32(S) < uint32(U) {
		goto at
	}
	ay = 1
au:
	if uint32(T) < uint32(V) {
		goto av
	}
	az = ay
aw:
	m.StepsLeft = b
	return az
at:
	ay = -1
	goto au
av:
	az = 3
	goto aw
}
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ae, af, ag, ah, ai, j, aj, ak, al, am, an, ao, ap, aq, ar int32
	var z, A, B, x, g, G, N, O, H, as, at, au, av, aw, ax, ay int32
	var k, az, P, C, Q, aA, d, D, aB, R, aC, aD, S, I, c, aE int32
	var T, U, V, W, X, Y, h, i, J, e, K, Z, aF, aa, f, E int32
	var aG, ab, aH, aI, aJ, L, ac, aK, F, n, aL, aM, aN, ad, w, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, o, p, q, r int32
	var s, t, u, v, a1, a2, a3, a4, a5, a6, l, a7, a8, a9 int32
	var ba, bb int64
	y = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	z = l0
	A = l1
	B = l2
	x = l3
	g = l4
	G = y
	N = y
	O = y
	H = y
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	k = y
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	d = N
	D = O
h:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(k == R) != 0 {
		goto i
	}
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	I = x
	c = D
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	V = z
	W = A
	X = B
	Y = I
n:
	h = V
	i = W
	J = X
	e = Y
	K = G
	Z = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto p
	}
	f = J
	E = Z
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	F = K
	n = E
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	w = F
y:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 4) != 0 {
		goto B
	}
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 5) != 0 {
		goto D
	}
E:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(k == 6) != 0 {
		goto F
	}
G:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(k == 7) != 0 {
		goto H
	}
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
b:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 36
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+32))
	z = aj
	A = ak
	B = al
	x = am
	g = an
	G = ar
	N = ao
	O = ap
	H = aq
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 36
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	k = ay
	goto f
g:
	P = m.G0
	C = P + -64
	m.G0 = C
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = x - Q
	aA = int32(*(*int16)(unsafe.Add(a, uint32(x<<(uint(Q)%32))+uint32(_consts[89]))))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = aA
	d = C
	D = P + -16
	goto h
i:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25398750, D)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		o = z
		p = A
		q = B
		r = x
		s = G
		t = D
		u = H
		v = 0
		goto a
	}
	goto j
k:
	S = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[90]))))
	I = base.B2i32(S <= 0)
	c = S
	goto l
m:
	if I != 0 {
		goto b
	}
	T = 2
	U = 4
	V = z - c<<1 + T
	W = A - c<<(uint(T)%32) + U
	X = 0
	Y = B - c<<(uint(U)%32) + 28
	goto n
p:
	aa = J + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	f = aa
	E = d + 32
	goto q
r:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25378870, E)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aH = m.G1
	if aH == ab {
		o = h
		p = i
		q = f
		r = e
		s = K
		t = c
		u = E
		v = ab
		goto a
	}
	goto s
t:
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	L = int32(*(*int16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[91]))))
	if L < 162 {
		goto M
	}
	ac = 25237095
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	aK = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	F = d + 16
	n = L
	goto u
M:
	ac = 25236380
	goto N
v:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25367001, F)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = h
		p = i
		q = f
		r = e
		s = F
		t = c
		u = n
		v = 2
		goto a
	}
	goto w
x:
	ba = *(*int64)(unsafe.Add(a, uint32(e-12)))
	ad = e - 4
	bb = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	w = ad
	goto y
z:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25294693, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 3
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25384109, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 4
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn7928(m, n, i, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 5
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25366969, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 6
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn7755(m, g, 25404062, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		o = h
		p = i
		q = f
		r = e
		s = w
		t = c
		u = n
		v = 7
		goto a
	}
	goto I
J:
	aZ = base.B2i32(f != c)
	if f != c {
		h = h + 2
		i = i + 4
		J = f
		e = e + 16
		K = w
		Z = aZ
		goto o
	}
	goto b
K:
	m.G0 = d - -64
	goto L
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aT, aU, aV, aW, aX, C, aY, aZ, a0, c, V, W, a1, a2, a3 int32
	var a4, a5, a6, a7, X, a8, a9, Y, Z, f, ba, bb, D, k, aa, u int32
	var bc, g, bd, v, l, d, ab, ac, ad, ae, w, af, ag, ah, ai, aj int32
	var ak, al, i, n, am, be, an, ao, bf, bg, E, F, bh, ap, G, bi int32
	var bj, bk, bl, bm, o, bn, bo, bp, bq, br, x, y, z, p, aq, bs int32
	var bt, bu, bv, bw, bx, by, H, bz, bA, ar, bB, bC, j, as, bD, bE int32
	var at, au, bF, bG, I, bH, bI, bJ, J, K, L, bK, N, bL, bM, bN int32
	var av, aw, ax, ay, az, bO, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, O, b5, b6, b7 int32
	var P, aA, aB, b8, b9, e, h, aC, aD, aE, aF, Q, R, r, A, aG int64
	var aH, s, S, aI, aJ, aK, T, aL, aM, aN, aO, B, U, aP, aQ, aR int64
	var aS int64
	_ = bL
	t = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	c = l0
	V = t
	W = t
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	X = t
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	Z = t
	f = V
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	E = c
	F = W
n:
	bh = m.G1
	ap = 0
	if base.B2i32(bh == ap)|base.B2i32(X == ap) != 0 {
		goto o
	}
a:
	bY = m.G1
	if bY == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = aY
	V = a0
	W = aZ
	goto h
r:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = E
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = F
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	m.StepsLeft = b
	return
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	X = a7
	goto j
k:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	Z = base.B2i32(l2 == 0)
	f = Y
	goto l
m:
	if Z != 0 {
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+240))))
	if bb&2048 == 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	D = base.I32_wrap_i64(P)
	k = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if k == 0 {
		goto s
	}
	u = 0
	if P < 0 {
		i = u
		n = u
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if D != bc {
		i = u
		n = 0
		goto b
	}
	g = base.I32_wrap_i64(int64(uint64(P) >> 32))
	bd = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bd-k < g {
		i = u
		n = 0
		goto b
	}
	aA = 0
	aB = 1
	v = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if v <= 0 {
		goto t
	}
	if g < v {
		goto u
	}
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(c+60))))
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	l = k + v
	d = v
	e = b8
	h = b9
c:
	if d < g {
		goto v
	}
	B = e
	U = h
	ak = d
w:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ak
	aP = 2147483647
	if uint64(aP) <= uint64(B) {
		goto x
	}
	aQ = B
y:
	*(*uint32)(unsafe.Add(a, uint32(c+60))) = uint32(aQ)
	aR = 2147483647
	if uint64(aR) <= uint64(U) {
		goto z
	}
	aS = U
A:
	al = base.I32_wrap_i64(aS)
	*(*int32)(unsafe.Add(a, uint32(c+56))) = al
	i = al
	n = base.B2i32(B == 0)
b:
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == am {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	an = 0
	if base.B2i32(be == an)&n == an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if i == ao {
		goto a
	}
	if base.B2i32(l3 == 0)&base.B2i32(ao < i) != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+148)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	E = bf
	F = D
	goto n
s:
	aa = 0
	i = aa
	n = aa
	goto b
t:
	l = k
	d = 0
	e = aA
	h = aB
	goto c
u:
	l = k
	d = 0
	e = aA
	h = aB
	goto c
v:
	if (g-d)&1 != 0 {
		goto B
	}
	ad = l
	Q = e
	R = h
	ae = d
C:
	if d != g-1 {
		goto D
	}
	aN = Q
	aO = R
E:
	B = aN
	U = aO
	ak = g
	goto w
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab != 9 {
		goto F
	}
	aE = e
	aF = (h-1)&-8 + 8
G:
	ac = 1
	ad = l + ac
	Q = aE
	R = aF + 1
	ae = d + ac
	goto C
F:
	if e != 0 {
		goto H
	}
	aC = h
I:
	if ab == 32 {
		goto J
	}
	aD = aC
K:
	aE = aD
	aF = h
	goto G
H:
	aC = e
	goto I
J:
	aD = e
	goto K
D:
	w = ad
	af = g - ae
	r = Q
	A = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag == 9 {
		goto M
	}
	if r != 0 {
		goto N
	}
	aG = A
O:
	if ag == 32 {
		goto P
	}
	aH = aG
Q:
	s = aH
	S = A
R:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if ah != 9 {
		goto S
	}
	T = s
	aL = S&-8 + 8
T:
	ai = 2
	aM = aL + 1
	aj = af - ai
	if aj != 0 {
		w = w + ai
		af = aj
		r = T
		A = aM
		goto L
	}
	aN = T
	aO = aM
	goto E
M:
	s = r
	S = (A-1)&-8 + 8
	goto R
N:
	aG = r
	goto O
P:
	aH = r
	goto Q
S:
	aI = S + 1
	if s != 0 {
		goto U
	}
	aJ = aI
V:
	if ah == 32 {
		goto W
	}
	aK = aJ
X:
	T = aK
	aL = aI
	goto T
U:
	aJ = s
	goto V
W:
	aK = s
	goto X
x:
	aQ = aP
	goto y
z:
	aS = aR
	goto A
o:
	G = 0
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	x = E
	y = F
	z = 25295236
	p = f
	aq = G
Z:
	bs = m.G1
	if bs == 2 {
		goto aa
	}
	H = G
ab:
	bz = m.G1
	if bz == 0 {
		goto ac
	}
	j = aq
	as = G
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
af:
	bE = m.G1
	at = 0
	if base.B2i32(bE == at)|base.B2i32(H == at) != 0 {
		goto ag
	}
	I = p
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	J = x
	K = y
	L = z
aj:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(H == 1) != 0 {
		goto ak
	}
d:
	bN = m.G1
	if bN == 0 {
		goto al
	}
e:
	bX = m.G1
	if bX == 1 {
		goto r
	}
	goto a
Y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(o)+16))
	x = bn
	y = bo
	z = bp
	p = bq
	aq = br
	goto Z
f:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = az
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	goto e
aa:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	H = by
	goto ab
ac:
	bA = m.G0
	ar = bA - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bB = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = ar
	as = base.B2i32(bC == 2)
	goto ad
ae:
	if as != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	goto af
ag:
	au = 0
	m.StepsLeft = b - 1
	bF = Fn5044(m, au, x, y, z, p)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		av = x
		aw = y
		ax = z
		ay = p
		az = au
		goto f
	}
	I = bF
	goto ah
ai:
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bJ = *(*int32)(unsafe.Add(a, _consts[16]))
	J = bJ
	K = j + 12
	L = bI
	goto aj
ak:
	N = 1
	m.StepsLeft = b - 1
	bL = Fn10953(m, L, J, N, K)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == N {
		av = J
		aw = K
		ax = L
		ay = I
		az = N
		goto f
	}
	goto d
al:
	m.G0 = j + 16
	goto e
p:
	m.G0 = f + 16
	goto q
}
func Fn8073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, aK, aL, c, U int32
	var V, z, W, I, A, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, X int32
	var Y, Z, B, C, s, aV, aa, ab, aW, aX, aY, aZ, a0, ac, a1, a2 int32
	var D, ad, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb, J, bc, af, bd int32
	var be, ag, bf, bg, bh, bi, bj, bk, bl, ah, bm, bn, bo, ai, bp, d int32
	var bq, br, w, bs, aj, bt, bu, ak, bv, K, bw, x, bx, al, by, L int32
	var am, u, E, N, g, bz, an, bA, bB, e, bC, F, bD, ao, bE, O int32
	var P, bF, bG, h, bH, bI, ap, aq, G, bJ, bK, bL, bM, Q, ar, as int32
	var bN, H, bO, bP, y, bQ, at, bR, bS, bT, R, bU, v, bV, au, av int32
	var aw, bW, ax, ay, S, bX, az, bY, bZ, T, b0, b1, b2, i, j, k int32
	var l, n, o, p, b3, b4, b5, b6, b7, b8, t, b9, ca, cb int32
	_ = bK
	q = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	U = q
	V = q
	z = q
	W = q
	I = q
	A = q
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	f = q
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	B = U
	C = V
	s = W
j:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(f == aa) != 0 {
		goto k
	}
	d = I
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = B
n:
	bs = m.G1
	if w != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	x = w
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	u = x
	E = C
	N = z
	g = A
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	e = E
v:
	bC = m.G1
	if bC != 0 {
		goto w
	}
	F = base.B2i32(e == 0)
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	P = F
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	h = P
b:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto C
	}
	ap = base.B2i32(u == 0)
D:
	if ap != 0 {
		goto E
	}
	aq = 1
F:
	if aq != 0 {
		goto G
	}
	as = u
H:
	bN = m.G1
	if bN != 0 {
		goto I
	}
	H = base.B2i32(0 <= c)
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	y = as
L:
	bQ = m.G1
	if y != 0 {
		goto M
	}
	at = 1
N:
	if at != 0 {
		goto O
	}
	v = y
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	S = H
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	T = S
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
c:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aF
	U = aL
	V = aG
	z = aH
	W = aI
	I = aJ
	A = aK
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = p
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto h
i:
	aU = m.G0
	X = aU - 32
	m.G0 = X
	Y = c >> 31
	Z = Y ^ c
	B = Z - Y
	C = Z
	s = X
	goto j
k:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto W
	}
	D = B
	ad = ab
X:
	a3 = m.G1
	if a3 == 2 {
		goto Y
	}
	ae = ab
Z:
	ba = m.G1
	if ba == 0 {
		goto aa
	}
	J = ad
ab:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(ae == af) != 0 {
		goto ac
	}
	ag = D
ad:
	bf = m.G1
	if bf == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		i = c
		j = B
		k = C
		l = z
		n = I
		o = A
		p = 0
		goto a
	}
	d = ai
	goto l
W:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	D = a1
	ad = a2
	goto X
af:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = J
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	ai = 0
	goto d
Y:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = a9
	goto Z
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[61]))
	J = bb
	goto ab
ac:
	m.StepsLeft = b - 1
	bd = Fn3964(m, J, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto af
	}
	ag = bd
	goto ad
ae:
	ai = ag
	goto d
m:
	br = *(*int32)(unsafe.Add(a, _consts[93]))
	w = br
	goto n
o:
	aj = bs
	goto p
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	K = w
ah:
	bw = m.G1
	if bw == 0 {
		goto ai
	}
aj:
	x = K
	goto r
ag:
	m.StepsLeft = b - 1
	bu = Fn9946(m, 25221113, 3)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bv = m.G1
	if bv == ak {
		i = c
		j = w
		k = C
		l = z
		n = d
		o = A
		p = ak
		goto a
	}
	K = bu
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[93])) = K
	goto aj
s:
	al = c ^ -1
	if x&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	by = Fn9954(m, x)
	a = m.M
	b = m.StepsLeft
	L = by
al:
	if c < 0 {
		goto am
	}
	am = c
an:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	u = am
	E = s + 16
	N = L
	g = al
	goto t
ak:
	L = x<<8 | 14
	goto al
am:
	am = al
	goto an
u:
	an = 1
	m.StepsLeft = b - 1
	bA = Fn3966(m, an, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == an {
		i = c
		j = u
		k = E
		l = N
		n = d
		o = g
		p = 2
		goto a
	}
	e = bA
	goto v
w:
	F = N
	goto x
y:
	if F != 0 {
		h = F
		goto b
	}
	ao = e & 3
	if ao != 0 {
		h = ao
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	O = bE & 8
	if O != 0 {
		h = O
		goto b
	}
	P = O
	goto z
A:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = c
		j = u
		k = e
		l = P
		n = d
		o = g
		p = 3
		goto a
	}
	goto B
C:
	ap = h
	goto D
E:
	aq = bH
	goto F
G:
	G = u
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
aq:
	bM = m.G1
	if bM == 0 {
		goto ar
	}
	ar = G
as:
	as = ar
	goto H
ap:
	m.StepsLeft = b - 1
	bK = Fn3984(m, d, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = c
		j = G
		k = e
		l = h
		n = d
		o = g
		p = 4
		goto a
	}
	goto aq
ar:
	Q = G - 1
	if Q != 0 {
		G = Q
		goto ao
	}
	ar = Q
	goto as
I:
	H = c
	goto J
K:
	if H != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, _consts[94]))
	y = bP
	goto L
M:
	at = bQ
	goto N
O:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	R = y
au:
	bU = m.G1
	if bU == 0 {
		goto av
	}
aw:
	v = R
	goto P
at:
	m.StepsLeft = b - 1
	bS = Fn9946(m, 25175989, 4)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = H
		j = y
		k = e
		l = h
		n = d
		o = g
		p = 5
		goto a
	}
	R = bS
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[94])) = R
	goto aw
Q:
	au = 0
	av = base.B2i32(v&1 == au)
	if av == au {
		goto ax
	}
	m.StepsLeft = b - 1
	bW = Fn9954(m, v)
	a = m.M
	b = m.StepsLeft
	ax = av
	ay = bW
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	S = ax
	goto R
ax:
	aw = v << 8
	ax = aw
	ay = aw | 14
	goto ay
S:
	az = 1
	m.StepsLeft = b - 1
	bY = Fn3966(m, az, s)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == az {
		i = S
		j = v
		k = e
		l = h
		n = d
		o = g
		p = 6
		goto a
	}
	T = bY
	goto T
U:
	m.StepsLeft = b - 1
	Fn3981(m, d, g, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = T
		j = v
		k = e
		l = h
		n = d
		o = g
		p = 7
		goto a
	}
	goto c
V:
	m.G0 = s + 32
	m.StepsLeft = b
	return d
}
func Fn8253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, br, bs, bt, bu, bv, z, bw, bx, by, bz, bA, bB, f, e, aH int32
	var A, B, aI, bC, bD, bE, bF, bG, bH, bI, C, bJ, q, l, bK, bL int32
	var aJ, aK, X, ap, d, bM, Y, aq, ar, bN, aL, bO, bP, n, bQ, aM int32
	var bR, aN, aO, H, I, aP, bS, bT, as, bU, bV, bW, bX, bY, at, bZ int32
	var b0, b1, J, aQ, aR, b2, b3, b4, b5, b6, b7, b8, aS, b9, aT, ca int32
	var Z, aa, cb, aU, au, cc, cd, r, ce, av, aV, cf, aW, aX, cg, ch int32
	var ci, cj, ck, cl, aw, cm, cn, co, aY, aZ, cp, a0, c, cq, cr, o int32
	var cs, s, a1, ct, t, D, p, cu, cv, a2, ab, a3, a4, ax, u, cw int32
	var cx, cy, K, cz, a5, cA, cB, ac, a6, cC, cD, ad, ay, az, a7, cE int32
	var cF, a8, aA, a9, ba, bb, aB, ae, cG, cH, v, w, x, cI, af, cJ int32
	var cK, cL, cM, cN, L, cO, cP, cQ, cR, cS, E, ag, bc, bd, be, cT int32
	var cU, cV, cW, cX, cY, cZ, aC, c0, c1, y, bf, N, ah, ai, c2, bg int32
	var c3, c4, O, c5, aD, c6, aE, aj, c7, c8, bh, ak, bi, c9, aF, da int32
	var db, aG, dc, bj, bk, bl, dd, bm, bn, bo, de, df, dg, dh, di, dj int32
	var P, dk, dl, dm, bp, dn, bq, h, i, j, k, g, do, Q, al, am int32
	var an, ao, dp, dq, dr, R, S, T, U, V, W, ds, dt, du, dv, dw int32
	var dx, F, dy, dz, dA int32
	G = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	f = l0
	e = l1
	aH = G
	A = G
	B = G
	aI = G
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	C = G
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	q = aH
	l = aI
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	X = q
	ap = A
	d = B
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	ar = ap
r:
	bN = m.G1
	aL = 0
	if base.B2i32(bN == aL)|base.B2i32(C == aL) != 0 {
		goto s
	}
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	n = ar
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	H = f
	I = X
x:
	aP = 1
	bS = m.G1
	if bS|I == 0 {
		c = H<<(uint(aP)%32) | aP
		goto y
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(C == 1) != 0 {
		goto z
	}
	a0 = H
A:
	c = a0
y:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	o = I
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	t = o
	D = n
	p = l
E:
	cu = m.G1
	if cu == 0 {
		goto F
	}
	ax = t
	u = D
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(C == 2) != 0 {
		goto H
	}
	K = ax
I:
	cz = m.G1
	if cz == 0 {
		goto J
	}
	aB = K
	ae = u
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
M:
	v = aB
	w = ae
	x = p
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(C == 3) != 0 {
		goto N
	}
	bq = x
O:
	h = c
	i = v
	j = w
	k = d
	g = bq
a:
	do = m.G1
	if do == 0 {
		goto P
	}
	Q = h
	al = i
	am = j
	an = k
	ao = g
e:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(C == 4) != 0 {
		goto Q
	}
R:
	dr = m.G1
	if dr == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	f = bw
	e = bB
	aH = bx
	A = by
	B = bz
	aI = bA
	goto j
c:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = W
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = V
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 24
	m.StepsLeft = b
	return 0
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	C = bI
	goto l
m:
	q = base.B2i32(f == e)
	l = 6
	goto n
o:
	if q != 0 {
		h = f
		i = q
		j = A
		k = B
		g = l
		goto a
	}
	if f == 0 {
		Q = f
		al = q
		am = A
		an = B
		ao = l
		goto e
	}
	if f&3 != 0 {
		Q = f
		al = q
		am = A
		an = B
		ao = l
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&31 != 12 {
		Q = f
		al = q
		am = A
		an = B
		ao = l
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aK = aJ & -2
	X = aK
	ap = aK
	d = aJ
	goto p
q:
	Y = ap
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 27855868 {
		n = Y
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aq != 0 {
		Y = aq
		goto T
	}
	ar = aq
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, X, 27855868)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		R = f
		S = X
		T = ar
		U = d
		V = l
		W = 0
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aM = f + 20
	if d&1 != 0 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bR
V:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	H = aO
	I = base.B2i32(aO+1073741824 < 0)
	goto x
U:
	aN = aM
	goto V
z:
	as = 0
	bU = m.G1
	if bU == 2 {
		goto W
	}
	J = H
	aQ = as
	aR = as
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aS = as
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	Z = aQ
	aa = aR
ab:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(aS == aU) != 0 {
		goto ac
	}
	r = Z
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = 1
	cp = m.G1
	if cp == aZ {
		R = H
		S = I
		T = n
		U = d
		V = l
		W = aZ
		goto c
	}
	a0 = aY
	goto A
W:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	b0 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	J = bZ
	aQ = b0
	aR = b1
	goto X
af:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aY = 0
	goto f
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = b8
	goto Z
aa:
	aT = J >> 31
	ca = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = ca
	aa = aT ^ J - aT
	goto ab
ac:
	au = 1
	m.StepsLeft = b - 1
	cc = Fn4174(m, Z, au, au)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == au {
		goto af
	}
	r = cc
	goto ad
ae:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if av&16384 != 0 {
		goto ag
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aa
	aW = av
	aX = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = aX
	if J < 0 {
		goto ai
	}
aj:
	aY = r
	goto f
ag:
	aV = av&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	aW = aV
	aX = aa
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(r))) = aW & -8193
	goto aj
B:
	if c == e {
		h = c
		i = I
		j = n
		k = d
		g = l
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	o = cr & 32
	goto C
D:
	if o != 0 {
		v = o
		w = n
		x = l
		goto b
	}
	s = 0
	if c == s {
		h = c
		i = o
		j = n
		k = d
		g = s
		goto a
	}
	if c&3 == 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
		ct = *(*int32)(unsafe.Add(a, _consts[0]))
		t = base.B2i32(a1 != ct)
		D = a1
		p = s
		goto E
	}
	if c&1 == 0 {
		h = c
		i = o
		j = n
		k = d
		g = s
		goto a
	}
	if e == 0 {
		h = c
		i = o
		j = n
		k = d
		g = s
		goto a
	}
	if e&3 == 0 {
		v = o
		w = n
		x = s
		goto b
	}
	h = c
	i = o
	j = n
	k = d
	g = s
	goto a
F:
	if t != 0 {
		aB = t
		ae = D
		goto K
	}
	if e == 0 {
		v = t
		w = D
		x = p
		goto b
	}
	if e&3 != 0 {
		v = t
		w = D
		x = p
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv&31 != 5 {
		v = t
		w = D
		x = p
		goto b
	}
	a2 = 12
	ab = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+a2)))
	a4 = base.B2i32(ab != a3)
	if ab != a3 {
		h = c
		i = a4
		j = ab
		k = d
		g = p
		goto a
	}
	ax = a4
	u = ab
	goto G
H:
	m.StepsLeft = b - 1
	cx = Fn9616(m, c, e)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		R = c
		S = ax
		T = u
		U = d
		V = p
		W = 2
		goto c
	}
	K = cx
	goto I
J:
	if K == 0 {
		h = c
		i = K
		j = u
		k = d
		g = p
		goto a
	}
	a5 = c + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cA&32 != 0 {
		goto ak
	}
	ac = a5
al:
	a6 = e + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cC&32 != 0 {
		goto am
	}
	ad = a6
an:
	if ad == ac {
		h = ad
		i = K
		j = u
		k = ac
		g = 6
		goto a
	}
	if u != 0 {
		goto ao
	}
ap:
	ba = 0
aq:
	if ba != 0 {
		goto ar
	}
	bb = 6
as:
	m.StepsLeft = b
	return bb
ak:
	cB = *(*int32)(unsafe.Add(a, uint32(a5)))
	ac = cB
	goto al
am:
	cD = *(*int32)(unsafe.Add(a, uint32(a6)))
	ad = cD
	goto an
ao:
	ay = ac
	az = ad
	a7 = u
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	a8 = cE - cF
	if a8 != 0 {
		ba = a8
		goto aq
	}
	aA = 1
	a9 = a7 - aA
	if a9 != 0 {
		ay = ay + aA
		az = az + aA
		a7 = a9
		goto at
	}
	goto ap
ar:
	bb = 0
	goto as
L:
	cH = *(*int32)(unsafe.Add(a, _consts[96]))
	if ae == cH {
		h = c
		i = aB
		j = ae
		k = d
		g = p
		goto a
	}
	goto M
N:
	af = 0
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	E = c
	ag = e
	bc = af
	bd = af
	be = af
av:
	cT = m.G1
	if cT == 2 {
		goto aw
	}
	aC = af
ax:
	c0 = m.G1
	if c0 == 0 {
		goto ay
	}
	N = bc
	ah = bd
	ai = be
az:
	c2 = m.G1
	bg = 0
	if base.B2i32(c2 == bg)|base.B2i32(aC == bg) != 0 {
		goto aA
	}
	O = ah
aB:
	c5 = m.G1
	if c5 != 0 {
		goto aC
	}
	aD = base.B2i32(O == 0)
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	bi = O
aF:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aC == 1) != 0 {
		goto aG
	}
	aG = E
aH:
	dc = m.G1
	if dc != 0 {
		goto aI
	}
	if aG&-3 != 0 {
		goto aJ
	}
	bj = 0
aK:
	bk = bj
aL:
	bl = bk
aM:
	dd = m.G1
	if dd == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		R = c
		S = v
		T = w
		U = d
		V = x
		W = 3
		goto c
	}
	bq = bp
	goto O
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	cP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	E = cO
	ag = cS
	bc = cP
	bd = cQ
	be = cR
	goto av
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bo
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(P))) = E
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bn
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bp = 0
	goto g
aw:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aC = cZ
	goto ax
ay:
	c1 = m.G0
	y = c1 - 32
	m.G0 = y
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 303130
	N = y
	ah = bf
	ai = y + 8
	goto az
aA:
	m.StepsLeft = b - 1
	c3 = Fn10833(m, ah, E, 140, ai)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bm = ah
		bn = ai
		bo = 0
		goto h
	}
	O = c3
	goto aB
aC:
	aD = ai
	goto aD
aE:
	if aD != 0 {
		ak = O
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aE == 0 {
		ak = aE
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c7&15 != 1 {
		ak = aj
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if c8 != 3678 {
		ak = aj
		goto d
	}
	if E == ag {
		goto aO
	}
	bh = 0
aP:
	bl = bh
	goto aM
d:
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	bi = ak
	goto aF
aO:
	bh = 6
	goto aP
aG:
	aF = 1
	m.StepsLeft = b - 1
	da = Fn10834(m, E, 140, aF, N)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aF {
		bm = bi
		bn = aD
		bo = aF
		goto h
	}
	aG = da
	goto aH
aI:
	bk = aG
	goto aL
aJ:
	bj = 6
	goto aK
aN:
	m.G0 = N + 32
	bp = bl
	goto g
P:
	m.StepsLeft = b
	return g
Q:
	m.StepsLeft = b - 1
	Fn5077(m, Q, 25188821)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		R = Q
		S = al
		T = am
		U = an
		V = ao
		W = 4
		goto c
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bC, bD, bE, bF, bG, g, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var d, l, W, aB, aC, aD, aE, aF, aG, bQ, bR, bS, bT, bU, bV, bW int32
	var i, bX, bY, aH, H, aI, I, bZ, b0, aJ, B, e, X, J, K, Y int32
	var b1, aK, b2, b3, c, b4, L, aL, aM, Z, aN, aO, aP, aa, b5, b6 int32
	var aQ, aR, b7, aS, ab, ac, N, y, j, b8, b9, aT, ca, f, cb, cc int32
	var aU, cd, ce, cf, cg, ch, aV, ci, cj, O, aW, ck, cl, ad, cm, cn int32
	var co, cp, cq, cr, cs, ct, aX, cu, cv, aY, cw, cx, cy, cz, cA, cB int32
	var cC, aZ, cD, cE, cF, a0, cG, ae, cH, z, cI, cJ, n, cK, C, cL int32
	var cM, cN, cO, cP, P, cQ, cR, cS, cT, D, a1, a2, a3, cU, cV, cW int32
	var cX, cY, cZ, c0, a4, c1, c2, a5, a6, a7, a8, c3, a9, ba, bb, c4 int32
	var c5, c6, af, bc, ag, ah, ai, bd, be, aj, c7, bf, c8, c9, da, db int32
	var dc, dd, de, df, Q, dg, dh, di, bg, dj, E, dk, bh, dl, ak, dm int32
	var bi, al, am, bj, dn, F, do, dp, R, dq, S, dr, an, ds, dt, du int32
	var dv, dw, ao, dx, dy, dz, o, bk, bl, dA, dB, dC, dD, dE, dF, dG int32
	var bm, dH, T, ap, bn, bo, dI, aq, bp, dJ, bq, br, ar, as, dK, bs int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, at, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, au, d6, d7, d8, d9, ea, eb, ec, bt, ed int32
	var bu, ee, av, ef, bv, bw, eg, eh, ei, ej, ek, el, em, bx, en, eo int32
	var ep, eq, er, es, et, aw, A, by, eu, bz, ax, ev, ew, ex, ey, U int32
	var ez, ay, eA, bA, az, aA, bB, eB, G, eC, eD, V, eE, p, q, r int32
	var s, t, u, v, w, x, eF, eG, eH, eI, eJ, eK, h, eL, eM, eN int32
	k = 0
	bC = m.G1
	if bC == 2 {
		goto j
	}
	d = l0
	l = l1
	W = l2
	aB = k
	aC = k
	aD = k
	aE = k
	aF = k
	aG = k
k:
	bQ = m.G1
	if bQ == 2 {
		goto l
	}
	i = k
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	B = aB
	e = aC
	X = aD
	J = aE
	K = aF
	Y = aG
o:
	b1 = m.G1
	aK = 0
	if base.B2i32(b1 == aK)|base.B2i32(i == aK) != 0 {
		goto p
	}
	c = X
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	ac = B
	N = J
	y = K
	j = Y
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	f = ac
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ae = N
y:
	cH = m.G1
	if cH != 0 {
		goto z
	}
	z = base.B2i32(ae == 0)
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	n = e
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	E = y
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	S = l
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 5) != 0 {
		goto J
	}
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	aw = S
	A = n
	by = E
M:
	eu = m.G1
	if eu == 0 {
		goto N
	}
	ax = d
O:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(i == 6) != 0 {
		goto P
	}
Q:
	ex = m.G1
	if ex == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 36
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bH
	l = bP
	W = bI
	aB = bJ
	aC = bK
	aD = bL
	aE = bM
	aF = bN
	aG = bO
	goto k
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = x
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 36
	m.StepsLeft = b
	return 0
l:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	i = bW
	goto m
n:
	bY = m.G0
	aH = bY - 32
	m.G0 = aH
	H = 0
	aI = d + 28
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	bZ = base.B2i32(I == H)
	if I == H {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aJ = b0
T:
	B = aJ
	e = aH
	X = I
	J = aI
	K = H
	Y = bZ
	goto o
S:
	aJ = H
	goto T
p:
	m.StepsLeft = b - 1
	b2 = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		p = d
		q = l
		r = B
		s = e
		t = X
		u = J
		v = K
		w = Y
		x = 0
		goto a
	}
	c = b2
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 100
	aL = B + 104
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(L)
	Z = 12
	aN = c + Z
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	aO = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	aa = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aP+Z)))
	aQ = base.B2i32(b5 != b6)
	if aQ == L {
		goto U
	}
	aS = aQ
	ab = K
V:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = aS
	N = aa
	y = ab
	j = aO
	goto s
U:
	aR = aa + 48
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = aR
	ab = b7
	goto V
t:
	m.StepsLeft = b - 1
	b9 = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ca = m.G1
	if ca == aT {
		p = d
		q = l
		r = ac
		s = e
		t = c
		u = N
		v = y
		w = j
		x = aT
		goto a
	}
	f = b9
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97]))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	goto w
x:
	aU = 0
	cd = m.G1
	if cd == 2 {
		goto W
	}
	O = f
	aW = aU
X:
	ck = m.G0
	cl = m.G1
	if cl != 0 {
		goto Y
	}
	ad = ck
Z:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto aa
	}
	aX = aU
ab:
	if base.B2i32(cm == 0)|base.B2i32(aX == 0) != 0 {
		goto ac
	}
	aY = O
ad:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cG = m.G1
	if cG == 1 {
		p = d
		q = l
		r = f
		s = e
		t = c
		u = N
		v = y
		w = j
		x = 2
		goto a
	}
	ae = a0
	goto y
af:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ad
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	a0 = 0
	goto g
W:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	O = ci
	aW = cj
	goto X
Y:
	ad = aW
	goto Z
aa:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aX = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	cu = Fn12360(m, O)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto af
	}
	aY = cu
	goto ad
ae:
	m.G0 = ad
	a0 = aY
	goto g
z:
	z = ae
	goto A
B:
	if z != 0 {
		aw = l
		A = e
		by = y
		goto M
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	n = cJ
	goto C
D:
	C = 0
	cL = m.G1
	if cL == 2 {
		goto ag
	}
	D = n
	a1 = C
	a2 = C
	a3 = C
ah:
	cU = m.G1
	if cU == 2 {
		goto ai
	}
	a4 = C
aj:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto ak
	}
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(D+a5)))
	a7 = 16
	a8 = a6 + a7
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+a7)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ba+a5)))
	if c4 == c5 {
		goto al
	}
	af = a9
am:
	bc = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	ag = c3
	ah = bc
	ai = af
	bd = base.B2i32(af == bc)
an:
	if bd != 0 {
		goto ao
	}
	be = 1
ap:
	aj = 0
	c7 = m.G1
	if base.B2i32(c7 == aj)|base.B2i32(a4 == aj) != 0 {
		goto aq
	}
	bf = aj
ar:
	if bf != 0 {
		goto as
	}
at:
	c9 = m.G1
	if c9 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		p = d
		q = l
		r = f
		s = n
		t = c
		u = z
		v = y
		w = j
		x = 3
		goto a
	}
	E = bg
	goto E
ag:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	D = cQ
	a1 = cT
	a2 = cR
	a3 = cS
	goto ah
av:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bg = 0
	goto h
ai:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a4 = c0
	goto aj
ak:
	ag = a1
	ah = a2
	ai = a3
	bd = C
	goto an
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb+48)))
	af = c6
	goto am
ao:
	be = c1
	goto ap
aq:
	bf = be
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11444(m, D, ah, ai)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto av
	}
	goto at
au:
	bg = ag
	goto h
F:
	bh = n + 12
	*(*int32)(unsafe.Add(a, uint32(bh))) = j
	dl = m.G0
	ak = dl - 16
	m.G0 = ak
	if f == 0 {
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	if dm != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn12692(m, f)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ak + 16
	S = bh
	goto G
aw:
	bi = *(*int32)(unsafe.Add(a, _consts[32]))
	if bi == 0 {
		goto ax
	}
	F = bi
ay:
	if F == 0 {
		R = F
		goto b
	}
	do = *(*int32)(unsafe.Add(a, _consts[69]))
	if do != 0 {
		R = F
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn5700(m, dp, f)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dq = Fn5582(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, dq, f)
	a = m.M
	b = m.StepsLeft
	goto d
ax:
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	am = 0
	if al == am {
		R = am
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if bj == 0 {
		R = am
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	F = dn
	goto ay
H:
	an = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	o = c
	bk = an
	bl = an
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bm = an
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	aq = bk
	bp = bl
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	ar = aq
	as = bp
aG:
	dK = m.G1
	bs = 0
	if base.B2i32(dK == bs)|base.B2i32(bm == bs) != 0 {
		goto aH
	}
aI:
	dM = m.G1
	if dM == 0 {
		goto aJ
	}
e:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
i:
	dX = m.G1
	if dX == 1 {
		p = d
		q = S
		r = f
		s = n
		t = c
		u = z
		v = E
		w = j
		x = 4
		goto a
	}
	goto I
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	o = dx
	bk = dy
	bl = dz
	goto aA
aL:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(at))) = o
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	goto i
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bm = dG
	goto aC
aD:
	T = o + 12
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	bn = o + 16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = ap
	*(*int32)(unsafe.Add(a, uint32(bn))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = T
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(o+21))))
	aq = base.B2i32(dI != 1)
	bp = ap
	goto aE
aF:
	if aq != 0 {
		goto e
	}
	bq = o + 8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == 0 {
		goto e
	}
	ar = bq
	as = br
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8313(m, as)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aL
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	goto e
aK:
	m.StepsLeft = b - 1
	Fn5800(m, o, 24)
	a = m.M
	b = m.StepsLeft
	goto i
J:
	dZ = m.G1
	if dZ == 2 {
		goto aM
	}
	au = d
aN:
	d6 = m.G1
	if d6 == 2 {
		goto aO
	}
	bt = 0
aP:
	ed = m.G1
	if ed == 0 {
		goto aQ
	}
	av = au
aR:
	ef = m.G1
	bv = 0
	if base.B2i32(ef == bv)|base.B2i32(bt == bv) != 0 {
		goto aS
	}
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
aV:
	es = m.G1
	if es == 1 {
		p = d
		q = S
		r = f
		s = n
		t = c
		u = z
		v = E
		w = j
		x = 5
		goto a
	}
	goto K
aM:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	au = d5
	goto aN
aW:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bx
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = av
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bx
	goto aV
aO:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bt = ec
	goto aP
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(au+12)))
	*(*int32)(unsafe.Add(a, uint32(bu+16))) = E
	ee = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	av = ee
	goto aR
aS:
	bw = 1
	m.StepsLeft = b - 1
	Fn12361(m, av, bw)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bw {
		goto aW
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bz = d + 12
	*(*int32)(unsafe.Add(a, uint32(bz))) = A + 4
	ax = bz
	goto O
P:
	m.StepsLeft = b - 1
	Fn8378(m, c, aw, W)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ax
		q = aw
		r = f
		s = A
		t = c
		u = z
		v = by
		w = j
		x = 6
		goto a
	}
	goto Q
R:
	ey = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	U = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ez = m.G0
	ay = ez - 16
	m.G0 = ay
	if U == 0 {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	if eA != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn12692(m, U)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ay + 16
	m.G0 = A + 32
	m.StepsLeft = b
	return c
aX:
	bA = *(*int32)(unsafe.Add(a, _consts[32]))
	if bA == 0 {
		goto aY
	}
	G = bA
aZ:
	if G == 0 {
		V = G
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, _consts[69]))
	if eC != 0 {
		V = G
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn5700(m, eD, U)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	eE = Fn5582(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, eE, U)
	a = m.M
	b = m.StepsLeft
	goto f
aY:
	m.StepsLeft = b - 1
	az = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	aA = 0
	if az == aA {
		V = aA
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if bB == 0 {
		V = aA
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	G = eB
	goto aZ
}
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, aX, aY, aZ, a0, a1, r, a2, a3, a4, a5, a6, a7, c, b, an int32
	var ao, q, n, a8, a9, ba, bb, bc, bd, be, z, bf, s, ae, bg, t int32
	var e, af, f, A, bh, bi, ap, o, ag, bj, bk, aq, B, ar, as, at int32
	var au, bl, bm, av, bn, bo, aw, ax, L, C, N, p, bp, ay, bq, az int32
	var br, bs, aA, bt, bu, aB, ah, u, bv, bw, aC, aD, O, aE, aF, bx int32
	var by, aG, bz, aH, D, bA, aI, aJ, v, w, aK, aL, aM, bB, bC, E int32
	var bD, bE, F, aN, ai, aj, aO, bF, bG, aP, ak, aQ, al, aR, aS, aT int32
	var aU, aV, aW, h, i, j, g, k, l, bH, P, G, H, I, J, K int32
	var bI, bJ, Q, bK, bL, bM, R, S, T, U, V, W, bN, bO, am, bP int32
	var bQ, bR, X, Y, Z, aa, ab, ac, ad, bS, bT, bU, bV, bW, bX, x int32
	var bY, bZ, b0 int32
	y = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	c = l0
	b = l1
	an = y
	ao = y
	q = y
	n = y
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	z = y
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	s = an
	ae = ao
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	L = s
	C = ae
	N = q
	p = n
l:
	bp = m.G1
	if p != 0 {
		goto m
	}
	ay = 1
n:
	if ay != 0 {
		goto o
	}
	ah = L
	u = N
p:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto q
	}
	aC = 127
	aD = int32(uint32(ah)>>22) & aC
	O = aD
	aE = base.B2i32(aD != aC)
r:
	if aE != 0 {
		goto s
	}
	aF = 1
t:
	if aF != 0 {
		goto u
	}
	D = O
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	aS = c
	aT = b
	aU = D
	aV = C
	aW = u
x:
	h = aS
	i = aT
	j = aU
	g = aV
	k = aW
	l = p
a:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	P = h
	G = i
	H = j
	I = g
	J = k
	K = l
c:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	Q = P
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(z == 2) != 0 {
		goto B
	}
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	R = Q
	S = G
	T = H
	U = I
	V = J
	W = K
d:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	am = R
F:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 3) != 0 {
		goto G
	}
H:
	bR = m.G1
	if bR == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = a2
	b = a7
	an = a3
	ao = a4
	q = a5
	n = a6
	goto f
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ad
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ac
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = d
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	z = be
	goto h
i:
	s = base.B2i32(c == b)
	ae = 6
	goto j
k:
	if s != 0 {
		h = c
		i = b
		j = s
		g = ae
		k = q
		l = n
		goto a
	}
	t = 0
	if b == t {
		h = c
		i = b
		j = s
		g = t
		k = q
		l = n
		goto a
	}
	if b&3 != 0 {
		h = c
		i = b
		j = s
		g = t
		k = q
		l = n
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 6 {
		h = c
		i = b
		j = e
		g = t
		k = q
		l = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&131072 == 0 {
		P = c
		G = b
		H = e
		I = t
		J = q
		K = n
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		P = c
		G = b
		H = e
		I = t
		J = f
		K = n
		goto c
	}
	A = f + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bh&32 != 0 {
		goto J
	}
	ap = A
K:
	if ap == 0 {
		P = c
		G = b
		H = e
		I = A
		J = f
		K = n
		goto c
	}
	if e&131072 == 0 {
		R = c
		S = b
		T = e
		U = A
		V = f
		W = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == 0 {
		R = c
		S = b
		T = e
		U = A
		V = f
		W = o
		goto d
	}
	ag = o + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bj&32 != 0 {
		goto L
	}
	aq = ag
M:
	if aq == 0 {
		R = c
		S = b
		T = e
		U = ag
		V = f
		W = o
		goto d
	}
	B = 0
	ar = 65536
	if c&3 != 0 {
		goto N
	}
	as = af & ar
O:
	if c != 0 {
		goto P
	}
	at = 0
Q:
	if e&ar != at {
		h = c
		i = b
		j = e
		g = B
		k = f
		l = o
		goto a
	}
	au = 72
	bl = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+au)))
	if bl != bm {
		h = c
		i = b
		j = e
		g = B
		k = f
		l = o
		goto a
	}
	av = 12
	bn = *(*int32)(unsafe.Add(a, uint32(f+av)))
	bo = *(*int32)(unsafe.Add(a, uint32(o+av)))
	if bn != bo {
		h = c
		i = b
		j = e
		g = B
		k = f
		l = o
		goto a
	}
	aw = 127
	ax = int32(uint32(af)>>22) & aw
	L = e
	C = B
	N = ax
	p = base.B2i32(ax != aw)
	goto l
J:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = bi
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	aq = bk
	goto M
N:
	as = B
	goto O
P:
	at = as
	goto Q
m:
	ay = bp
	goto n
o:
	bq = m.G1
	az = 0
	if base.B2i32(bq == az)|base.B2i32(z == az) != 0 {
		goto R
	}
	aA = N
S:
	bt = m.G1
	if bt != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = bu
U:
	ah = aB
	u = aA
	goto p
R:
	m.StepsLeft = d - 1
	br = Fn4561(m, c)
	a = m.M
	d = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		X = c
		Y = b
		Z = L
		aa = C
		ab = N
		ac = p
		ad = 0
		goto b
	}
	aA = br
	goto S
T:
	aB = L
	goto U
q:
	O = ah
	aE = p
	goto r
s:
	aF = bv
	goto t
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(z == 1) != 0 {
		goto V
	}
	aH = O
W:
	D = aH
	goto v
V:
	m.StepsLeft = d - 1
	by = Fn4561(m, b)
	a = m.M
	d = m.StepsLeft
	aG = 1
	bz = m.G1
	if bz == aG {
		X = c
		Y = b
		Z = O
		aa = C
		ab = u
		ac = p
		ad = aG
		goto b
	}
	aH = by
	goto W
w:
	if D != u {
		h = c
		i = b
		j = D
		g = C
		k = u
		l = p
		goto a
	}
	aI = 6
	aJ = 12
	v = *(*int32)(unsafe.Add(a, uint32(c+aJ)))
	w = *(*int32)(unsafe.Add(a, uint32(b+aJ)))
	if v == w {
		h = v
		i = w
		j = D
		g = aI
		k = u
		l = p
		goto a
	}
	aK = 16
	aL = v + aK
	aM = w + aK
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bB&32 != 0 {
		goto X
	}
	E = aL
Y:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bD&32 != 0 {
		goto Z
	}
	F = aM
aa:
	if E == F {
		h = v
		i = w
		j = E
		g = aI
		k = F
		l = p
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if aN != 0 {
		goto ab
	}
ac:
	al = 0
ad:
	if al != 0 {
		goto ae
	}
	aR = 6
af:
	aS = al
	aT = w
	aU = E
	aV = aR
	aW = F
	goto x
X:
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	E = bC
	goto Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = bE
	goto aa
ab:
	ai = E
	aj = F
	aO = aN
ag:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aP = bF - bG
	if aP != 0 {
		al = aP
		goto ad
	}
	ak = 1
	aQ = aO - ak
	if aQ != 0 {
		ai = ai + ak
		aj = aj + ak
		aO = aQ
		goto ag
	}
	goto ac
ae:
	aR = 0
	goto af
y:
	m.StepsLeft = d
	return g
z:
	bJ = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = bJ
	goto A
B:
	m.StepsLeft = d - 1
	Fn5036(m, Q, 25221460, 0)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		X = Q
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		ad = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bO = *(*int32)(unsafe.Add(a, _consts[18]))
	am = bO
	goto F
G:
	m.StepsLeft = d - 1
	Fn5036(m, am, 25221460, 0)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		X = am
		Y = S
		Z = T
		aa = U
		ab = V
		ac = W
		ad = 3
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = Fn8896(m, p, j, o, B)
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
	f = Fn12689(m, 44)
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
func Fn9099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bo, bp, bq, br, bs, i, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var d, j, c, X, z, aE, aF, Y, A, bC, bD, bE, bF, bG, bH, bI int32
	var k, bJ, aG, Z, aa, E, bK, aH, B, bL, bM, bN, bO, bP, F, bQ int32
	var bR, bS, bT, bU, ab, ac, G, aI, aJ, bV, bW, bX, bY, bZ, b0, b1 int32
	var ad, b2, b3, ae, aK, b4, af, aL, P, b5, b6, Q, b7, aM, aN, b8 int32
	var b9, ag, ca, cb, cc, cd, ah, ce, cf, aO, cg, aP, ch, aQ, aR, aS int32
	var ci, cj, ck, cl, cm, cn, H, co, cp, cq, aT, cr, f, cs, C, ct int32
	var cu, aU, aV, ai, g, h, cv, R, aj, ak, cw, aW, cx, cy, S, cz int32
	var aX, cA, aY, e, cB, al, cC, cD, cE, cF, cG, am, cH, cI, cJ, I int32
	var aZ, a0, cK, cL, cM, cN, cO, cP, cQ, a1, cR, cS, cT, an, ao, cU int32
	var a2, cV, cW, a3, cX, cY, cZ, c0, c1, c2, c3, ap, c4, c5, c6, a4 int32
	var c7, n, c8, a5, c9, da, db, dc, dd, a6, de, df, T, a7, dg, aq int32
	var dh, di, dj, dk, dl, dm, dn, do, a8, dp, dq, ar, dr, a9, ds, dt int32
	var as, du, dv, dw, dx, dy, dz, ba, dA, dB, dC, bb, dD, w, dE, dF int32
	var dG, dH, bc, dI, dJ, dK, dL, dM, bd, dN, dO, x, be, dP, dQ, dR int32
	var dS, dT, dU, dV, bf, dW, dX, at, dY, dZ, au, d0, bg, bh, d1, d2 int32
	var bi, bj, d3, d4, d5, d6, d7, d8, d9, bk, ea, eb, ec, bl, ed, av int32
	var ee, bm, bn, ef, U, V, W, eg, eh, ei, aw, ej, D, J, K, L int32
	var N, O, ek, el, em, ax, ay, az, aA, aB, aC, en, eo, aD, ep, eq int32
	var er, o, p, q, r, s, t, u, v, es, et, eu, ev, ew, ex, l int32
	var ey, ez, eA int32
	y = 0
	bo = m.G1
	if bo == 2 {
		goto j
	}
	d = l0
	j = l1
	c = l2
	X = l3
	z = y
	aE = y
	aF = y
	Y = y
	A = y
k:
	bC = m.G1
	if bC == 2 {
		goto l
	}
	k = y
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	aa = aE
	E = aF
o:
	bK = m.G1
	aH = 0
	if base.B2i32(bK == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	f = Y
q:
	cs = m.G1
	if cs != 0 {
		goto r
	}
	C = base.B2i32(d == 0)
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	ai = z
	g = C
	h = A
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	ak = ai
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	S = ak
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	e = d
C:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	n = j
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	w = S
G:
	dE = m.G1
	if dE == 0 {
		goto H
	}
I:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	av = c
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	U = e
	V = av
	W = w
M:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
	aw = U
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	D = aw
	J = n
	K = V
	L = W
	N = g
	O = h
b:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto Q
	}
R:
	em = m.G1
	if em == 0 {
		goto S
	}
	ax = D
	ay = J
	az = K
	aA = L
	aB = N
	aC = O
c:
	en = m.G1
	if en == 0 {
		goto T
	}
	aD = ax
U:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(k == 7) != 0 {
		goto V
	}
W:
	er = m.G1
	if er == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 36
	bs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	by = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bt
	j = bB
	c = bu
	X = bv
	z = bw
	aE = bx
	aF = by
	Y = bz
	A = bA
	goto k
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = v
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = u
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 36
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
	k = bI
	goto m
n:
	aG = m.G0
	Z = aG - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d
	aa = aG
	E = Z
	goto o
p:
	B = 0
	bL = m.G1
	if bL == 2 {
		goto Y
	}
	ab = B
	ac = B
	G = 27862028
	aI = B
	aJ = B
Z:
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	ad = B
ab:
	b2 = m.G1
	if b2 == 0 {
		goto ac
	}
	af = aI
	aL = B
	P = aJ
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	Q = ab
af:
	b7 = m.G1
	aM = 0
	if base.B2i32(b7 == aM)|base.B2i32(ad == aM) != 0 {
		goto ag
	}
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	ag = Q
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	ah = P
al:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(ad == 1) != 0 {
		goto am
	}
	aP = G
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cr = m.G1
	if cr == 1 {
		o = d
		p = j
		q = c
		r = z
		s = aa
		t = Y
		u = A
		v = 0
		goto a
	}
	f = aT
	goto q
Y:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ab = bQ
	ac = bR
	G = bS
	aI = bU
	aJ = bT
	goto Z
e:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aS
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = af
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aT = 0
	goto d
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ad = b1
	goto ab
ac:
	b3 = m.G0
	ae = b3 - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aK = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aK
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+60))))
	af = ae
	aL = base.B2i32(b4&2 == 0)
	P = aK
	goto ad
ae:
	if aL != 0 {
		ag = ab
		goto aj
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = b6
	goto af
ag:
	aN = 0
	m.StepsLeft = b - 1
	Fn5036(m, Q, 25300009, aN)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aQ = Q
		aR = P
		aS = aN
		goto e
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(P+28)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+328)))
	ah = cd
	goto al
am:
	m.StepsLeft = b - 1
	cf = Fn5610(m, ah, ag, 0, ac, G, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cg = m.G1
	if cg == aO {
		aQ = ag
		aR = ah
		aS = aO
		goto e
	}
	aP = cf
	goto an
ao:
	m.G0 = af + 16
	aT = aP
	goto d
r:
	C = aa
	goto s
t:
	if C != 0 {
		D = d
		J = j
		K = c
		L = z
		N = C
		O = A
		goto b
	}
	if d&3 != 0 {
		D = d
		J = j
		K = c
		L = z
		N = C
		O = A
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu&31 != 12 {
		D = d
		J = j
		K = c
		L = z
		N = C
		O = A
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aV = aU & -2
	ai = aV
	g = aV
	h = aU
	goto u
v:
	R = ai
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27861964 {
		S = R
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aj != 0 {
		R = aj
		goto ap
	}
	ak = aj
	goto w
x:
	m.StepsLeft = b - 1
	Fn5076(m, g, 27861964)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cx = m.G1
	if cx == aW {
		o = d
		p = j
		q = c
		r = ak
		s = g
		t = f
		u = h
		v = aW
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aX = d + 20
	if h&1 != 0 {
		goto aq
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cA
ar:
	e = aY
	goto C
aq:
	aY = aX
	goto ar
D:
	al = 0
	cC = m.G1
	if cC == 2 {
		goto as
	}
	I = j
	aZ = al
	a0 = al
at:
	cK = m.G1
	if cK == 2 {
		goto au
	}
	a1 = al
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
	an = aZ
	ao = a0
ax:
	cU = m.G1
	a2 = 0
	if base.B2i32(cU == a2)|base.B2i32(a1 == a2) != 0 {
		goto ay
	}
	a3 = I
az:
	cX = m.G1
	if cX == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c7 = m.G1
	if c7 == 1 {
		o = e
		p = j
		q = c
		r = S
		s = g
		t = f
		u = h
		v = 2
		goto a
	}
	n = a4
	goto E
as:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	cI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	I = cH
	aZ = cJ
	a0 = cI
	goto at
aB:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	a4 = 0
	goto f
au:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a1 = cQ
	goto av
aw:
	m.StepsLeft = b - 1
	cS = Fn12676(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn4618(m)
	a = m.M
	b = m.StepsLeft
	an = cS
	ao = cT
	goto ax
ay:
	m.StepsLeft = b - 1
	cV = Fn9520(m, I, an, ao)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aB
	}
	a3 = cV
	goto az
aA:
	a4 = a3
	goto f
F:
	a5 = 0
	c9 = m.G1
	if c9 == 2 {
		goto aC
	}
	T = c
	a7 = a5
aD:
	dg = m.G1
	if dg != 0 {
		goto aE
	}
	aq = 0
aF:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aG
	}
	a8 = a5
aH:
	if base.B2i32(dh == 0)|base.B2i32(a8 == 0) != 0 {
		goto aI
	}
	ar = T
aJ:
	dr = m.G1
	if dr == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		o = e
		p = n
		q = c
		r = S
		s = g
		t = f
		u = h
		v = 3
		goto a
	}
	w = bb
	goto G
aL:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aq
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
	bb = 0
	goto g
aC:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a6)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	T = de
	a7 = df
	goto aD
aE:
	aq = a7
	goto aF
aG:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a8 = do
	goto aH
aI:
	m.StepsLeft = b - 1
	dp = Fn4561(m, T)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aL
	}
	ar = dp
	goto aJ
aK:
	if ar < 0 {
		as = aq
		goto h
	}
	a9 = ar & 16777215
	ds = *(*int32)(unsafe.Add(a, _consts[67]))
	if ds <= a9 {
		as = 0
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[64])))
	as = dt
h:
	bb = as
	goto g
H:
	dF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dF != 1 {
		ax = e
		ay = n
		az = c
		aA = w
		aB = g
		aC = h
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(w+71))))
	if dG&1 != 0 {
		ax = e
		ay = n
		az = c
		aA = w
		aB = g
		aC = h
		goto c
	}
	goto I
J:
	bc = 0
	dI = m.G1
	if dI == 2 {
		goto aM
	}
	x = c
	be = bc
aN:
	dP = m.G1
	if dP == 2 {
		goto aO
	}
	bf = bc
aP:
	dW = m.G1
	if dW == 0 {
		goto aQ
	}
	at = be
aR:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
	au = at
aT:
	d0 = m.G1
	bg = 0
	if base.B2i32(d0 == bg)|base.B2i32(bf == bg) != 0 {
		goto aU
	}
	bi = x
aV:
	bj = bi
aW:
	d3 = m.G1
	if d3 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		o = e
		p = n
		q = c
		r = w
		s = g
		t = f
		u = h
		v = 4
		goto a
	}
	av = bl
	goto K
aM:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bd)))
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	x = dN
	be = dO
	goto aN
aY:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = x
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = au
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bl = 0
	goto i
aO:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bf = dV
	goto aP
aQ:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	at = base.B2i32(dX&18432 == 2048)
	goto aR
aS:
	if at != 0 {
		bj = x
		goto aW
	}
	m.StepsLeft = b - 1
	dZ = Fn7579(m, x)
	a = m.M
	b = m.StepsLeft
	au = dZ
	goto aT
aU:
	bh = 1
	m.StepsLeft = b - 1
	d1 = Fn9480(m, au, x, bh)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bh {
		goto aY
	}
	bi = d1
	goto aV
aX:
	bl = bj
	goto i
L:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bm
	bn = e + 8
	*(*int32)(unsafe.Add(a, uint32(bn))) = av
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bm
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	U = ef
	V = f + 20
	W = bn
	goto M
N:
	m.StepsLeft = b - 1
	eh = Fn9096(m, U, 4298, n, W, X)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		o = U
		p = n
		q = V
		r = W
		s = g
		t = f
		u = h
		v = 5
		goto a
	}
	aw = eh
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = E + 12
	m.G0 = E + 16
	m.StepsLeft = b
	return f
Q:
	m.StepsLeft = b - 1
	Fn5077(m, D, 25217163)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = D
		p = J
		q = K
		r = L
		s = N
		t = f
		u = O
		v = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = eo
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, aD, 25251881, 0)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		o = aD
		p = ay
		q = az
		r = aA
		s = aB
		t = f
		u = aC
		v = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, aO, c, R, al int32
	var n, am, o, aP, aQ, aR, aS, aT, aU, aV, d, aW, an, S, u, v int32
	var E, aX, F, G, w, aY, ao, aZ, ap, a0, a1, a2, aq, H, a3, ar int32
	var as, T, I, e, a4, x, at, U, V, W, a5, au, a6, a7, av, aw int32
	var a8, X, a9, ax, J, f, p, ba, bb, bc, K, bd, L, ay, az, Y int32
	var y, z, be, N, Z, aa, bf, bg, bh, ab, bi, bj, O, bk, bl, P int32
	var ac, ad, ae, af, bm, r, A, B, C, D, bn, bo, bp, Q, ag, ah int32
	var ai, aj, bq, br, bs, ak, aA, aB, aC, aD, bt, bu, bv, g, h, i int32
	var j, k, l, bw, bx, by, bz, bA, bB, s, bC, bD, bE int32
	t = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	c = l0
	R = l1
	al = t
	n = t
	am = t
	o = t
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	d = t
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	u = R
	v = al
	E = am
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	G = u
	w = v
k:
	aY = m.G1
	if w != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	H = G
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	T = H
	I = w
	e = o
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	V = T
	W = n
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	av = V
	aw = W
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	J = av
	f = I
	p = aw
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	K = J
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	Y = K
	y = p
	z = e
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	aa = Y
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	ab = aa
I:
	bi = m.G1
	if bi|z&1 == 0 {
		goto J
	}
	O = f
K:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	P = c
	ac = ab
	ad = O
	ae = y
	af = z
c:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	r = P
	A = ac
	B = ad
	C = ae
	D = af
b:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	Q = r
	ag = A
	ah = B
	ai = C
	aj = D
R:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	ak = Q
	aA = ag
	aB = ah
	aC = ai
	aD = aj
V:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
X:
	bv = m.G1
	if bv == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aJ
	R = aO
	al = aK
	n = aL
	am = aM
	o = aN
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = l
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	m.StepsLeft = b
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto g
h:
	an = m.G0
	S = an - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	u = base.B2i32(c == 0)
	v = an
	E = S
	goto i
j:
	if u != 0 {
		r = c
		A = u
		B = v
		C = n
		D = o
		goto b
	}
	if c&3 != 0 {
		r = c
		A = u
		B = v
		C = n
		D = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		r = c
		A = F
		B = v
		C = n
		D = o
		goto b
	}
	G = F
	w = base.B2i32(F&16415 != 16389)
	goto k
l:
	ao = aY
	goto m
n:
	aZ = m.G1
	ap = 0
	if base.B2i32(aZ == ap)|base.B2i32(d == ap) != 0 {
		goto Z
	}
aa:
	a1 = m.G1
	if a1 != 0 {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a2
ac:
	H = aq
	goto o
Z:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = c
		h = G
		i = w
		j = n
		k = o
		l = 0
		goto a
	}
	goto aa
ab:
	aq = G
	goto ac
p:
	if H&31 != 12 {
		Q = c
		ag = H
		ah = w
		ai = n
		aj = o
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	T = as
	I = as
	e = ar
	goto q
r:
	x = T
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(x == 27862220)
	if x == 27862220 {
		av = x
		aw = at
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto ad
	}
	V = U
	W = at
	goto s
t:
	m.StepsLeft = b - 1
	Fn5076(m, I, 27862220)
	a = m.M
	b = m.StepsLeft
	au = 1
	a6 = m.G1
	if a6 == au {
		g = c
		h = V
		i = I
		j = W
		k = e
		l = au
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	X = c + 20
	if e&1 != 0 {
		goto ae
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	ax = a9
af:
	J = ax
	f = X
	p = E + 12
	goto y
ae:
	ax = X
	goto af
z:
	m.StepsLeft = b - 1
	bb = Fn9435(m, J, p)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = c
		h = J
		i = f
		j = p
		k = e
		l = 2
		goto a
	}
	K = bb
	goto A
B:
	if K == 0 {
		goto ag
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(L) {
		P = c
		ac = L
		ad = f
		ae = p
		af = e
		goto c
	}
	if L&31 != 12 {
		ak = c
		aA = L
		aB = f
		aC = p
		aD = e
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = ay & -2
	Y = az
	y = az
	z = ay
	goto C
ag:
	P = 2
	ac = K
	ad = f
	ae = p
	af = e
	goto c
D:
	N = Y
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27862220 {
		ab = N
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if Z != 0 {
		N = Z
		goto ah
	}
	aa = Z
	goto E
F:
	m.StepsLeft = b - 1
	Fn5076(m, y, 27862220)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = c
		h = aa
		i = f
		j = y
		k = z
		l = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	O = bj
	goto K
L:
	m.StepsLeft = b - 1
	Fn9443(m, O)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = c
		h = ab
		i = O
		j = y
		k = z
		l = 4
		goto a
	}
	goto M
N:
	m.G0 = E + 16
	m.StepsLeft = b
	return P
O:
	m.StepsLeft = b - 1
	Fn5180(m, r)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = r
		h = A
		i = B
		j = C
		k = D
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5077(m, Q, 25185210)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = Q
		h = ag
		i = ah
		j = ai
		k = aj
		l = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn5077(m, ak, 25185210)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = ak
		h = aA
		i = aB
		j = aC
		k = aD
		l = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, d int32
	var c, au, g, h, i, ad, av, a8, a9, ba, bb, bc, bd, be, o, bf int32
	var bg, aw, bh, S, F, bi, ax, bj, bk, j, bl, G, bm, ay, az, aA int32
	var aB, p, ae, q, k, bn, H, bo, aC, af, ag, ah, bp, aD, bq, br int32
	var I, aE, bs, aF, bt, J, bu, aG, aH, r, ai, e, T, bv, U, aj int32
	var ak, bw, bx, by, aI, bz, aJ, bA, s, u, bB, aK, aL, bC, bD, V int32
	var al, am, an, bE, aM, bF, bG, bH, bI, bJ, K, bK, bL, bM, bN, bO int32
	var W, ao, X, ap, aq, bP, bQ, bR, bS, bT, bU, bV, ar, bW, aN, bX int32
	var bY, as, bZ, b0, at, b1, b2, aO, b3, aP, b4, aQ, aR, aS, b5, b6 int32
	var b7, b8, b9, ca, L, cb, cc, cd, aT, ce, aU, v, w, x, y, t int32
	var cf, N, O, P, Q, R, cg, ch, ci, Y, Z, aa, ab, ac, cj, ck int32
	var cl, z, A, B, C, D, E, cm, cn, co, cp, cq, cr, l, cs, ct int32
	var cu int32
	n = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	d = l0
	c = l1
	au = n
	g = n
	h = n
	i = n
	ad = n
	av = n
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	o = n
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	S = au
	F = av
l:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(o == ax) != 0 {
		goto m
	}
	j = S
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	aB = j
	p = g
	ae = h
	q = i
	k = ad
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	ag = aB
	ah = ae
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	I = ag
	aE = ah
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	r = I
	ai = p
	e = aE
	T = q
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	ak = ai
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	aI = ak
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	V = r
	al = aI
	am = T
	an = k
F:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	aU = an
H:
	v = V
	w = al
	x = e
	y = am
	t = aU
b:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	N = v
	O = w
	P = x
	Q = y
	R = t
c:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	Y = N
	Z = O
	aa = P
	ab = Q
	ac = R
d:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 5) != 0 {
		goto M
	}
N:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = a0
	c = a7
	au = a1
	g = a2
	h = a3
	i = a4
	ad = a5
	av = a6
	goto h
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = E
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 32
	m.StepsLeft = b
	return 0
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	o = be
	goto j
k:
	bg = m.G0
	aw = bg - 16
	m.G0 = aw
	bh = *(*int32)(unsafe.Add(a, _consts[98]))
	S = bh
	F = aw
	goto l
m:
	m.StepsLeft = b - 1
	bj = Fn7598(m, c, S)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = S
		A = g
		B = h
		C = i
		D = ad
		E = 0
		goto a
	}
	j = bj
	goto n
o:
	if j == 0 {
		goto P
	}
	G = 6
	if d == c {
		v = j
		w = g
		x = h
		y = i
		t = G
		goto b
	}
	if d == 0 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	if d&3 != 0 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&31 != 12 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	ay = d + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = az & -2
	aB = ay
	p = az
	ae = aA
	q = aA
	k = G
	goto p
P:
	v = j
	w = g
	x = h
	y = i
	t = 0
	goto b
q:
	H = ae
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = base.B2i32(H == 27862220)
	if H == 27862220 {
		I = bo
		aE = H
		goto v
	}
	aC = H + 52
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		H = af
		goto Q
	}
	ag = aC
	ah = af
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, q, 27862220)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bq = m.G1
	if bq == aD {
		z = ag
		A = p
		B = ah
		C = q
		D = k
		E = aD
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = d + 20
	if p&1 == 0 {
		goto R
	}
	J = aF
S:
	if c == 0 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	if c&3 != 0 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	r = aH
	ai = aH
	e = J
	T = aG
	goto x
R:
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	J = bt
	goto S
y:
	U = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27862220 {
		aI = U
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aj != 0 {
		U = aj
		goto T
	}
	ak = aj
	goto z
A:
	m.StepsLeft = b - 1
	Fn5076(m, r, 27862220)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		z = r
		A = ak
		B = e
		C = T
		D = k
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aJ = c + 20
	if T&1 == 0 {
		goto U
	}
	s = aJ
V:
	u = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bB != u {
		goto W
	}
	if u == 0 {
		v = r
		w = s
		x = e
		y = u
		t = k
		goto b
	}
	aK = 0
	aL = 8
	bC = *(*int32)(unsafe.Add(a, uint32(s+aL)))
	bD = *(*int32)(unsafe.Add(a, uint32(e+aL)))
	if bC != bD {
		v = r
		w = s
		x = e
		y = u
		t = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	V = F + 8
	al = s
	am = u
	an = aK
	goto F
U:
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = bA
	goto V
W:
	v = r
	w = s
	x = e
	y = u
	t = 0
	goto b
G:
	aM = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	W = 4382
	ao = d
	X = c
	ap = V
	aq = aM
Y:
	bP = m.G1
	if bP == 2 {
		goto Z
	}
	ar = aM
aa:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(ar == aN) != 0 {
		goto ab
	}
	as = X
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	at = aq
ae:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ar == 1) != 0 {
		goto af
	}
	aP = W
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		z = V
		A = al
		B = e
		C = am
		D = an
		E = 3
		goto a
	}
	aU = aT
	goto H
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	W = bK
	ao = bO
	X = bL
	ap = bM
	aq = bN
	goto Y
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aS
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aR
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aT = 0
	goto e
Z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ar = bV
	goto aa
ab:
	m.StepsLeft = b - 1
	bX = Fn5651(m, X)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aQ = X
		aR = aq
		aS = 0
		goto f
	}
	as = bX
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	at = b0
	goto ae
af:
	m.StepsLeft = b - 1
	b2 = Fn10206(m, W, ao, as, ap, 0, at)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b3 = m.G1
	if b3 == aO {
		aQ = as
		aR = at
		aS = aO
		goto f
	}
	aP = b2
	goto ag
ah:
	aT = aP
	goto e
I:
	m.G0 = F + 16
	m.StepsLeft = b
	return t
J:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25185210)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		z = N
		A = O
		B = P
		C = Q
		D = R
		E = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		z = Y
		A = Z
		B = aa
		C = ab
		D = ac
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, aK, c, N, ah int32
	var l, ai, n, aL, aM, aN, aO, aP, aQ, aR, d, aS, aj, O, s, t int32
	var C, aT, D, E, u, aU, ak, aV, al, aW, aX, aY, am, F, aZ, an int32
	var ao, P, G, e, a0, v, ap, Q, R, S, a1, aq, a2, a3, ar, as int32
	var a4, T, a5, at, H, f, o, a6, a7, a8, U, a9, I, ba, J, au int32
	var av, V, w, x, bb, K, W, X, bc, bd, be, Y, bf, bg, L, bh int32
	var bi, Z, aa, ab, ac, bj, y, z, A, B, bk, bl, bm, ad, ae, af int32
	var ag, bn, bo, bp, aw, ax, ay, az, bq, br, bs, g, h, i, j, k int32
	var bt, bu, bv, bw, bx, by, q, bz, bA, bB int32
	r = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	N = l1
	ah = r
	l = r
	ai = r
	n = r
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	d = r
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	s = N
	t = ah
	C = ai
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	E = s
	u = t
k:
	aU = m.G1
	if u != 0 {
		goto l
	}
	ak = 1
m:
	if ak != 0 {
		goto n
	}
	F = E
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	P = F
	G = u
	e = n
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	R = P
	S = l
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	ar = R
	as = S
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	H = ar
	f = G
	o = as
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	U = H
A:
	a9 = m.G1
	if a9 != 0 {
		goto B
	}
	I = base.B2i32(U == 0)
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	V = I
	w = o
	x = e
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	X = V
G:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	Y = X
K:
	bf = m.G1
	if bf|x&1 == 0 {
		goto L
	}
	L = f
M:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
O:
	Z = Y
	aa = L
	ab = w
	ac = x
c:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	y = Z
	z = aa
	A = ab
	B = ac
b:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	ad = y
	ae = z
	af = A
	ag = B
T:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	aw = ad
	ax = ae
	ay = af
	az = ag
X:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	N = aK
	ah = aG
	l = aH
	ai = aI
	n = aJ
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = k
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = b
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = aR
	goto g
h:
	aj = m.G0
	O = aj - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	s = base.B2i32(c == 0)
	t = aj
	C = O
	goto i
j:
	if s != 0 {
		y = s
		z = t
		A = l
		B = n
		goto b
	}
	if c&3 != 0 {
		y = s
		z = t
		A = l
		B = n
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&2048 != 0 {
		y = D
		z = t
		A = l
		B = n
		goto b
	}
	E = D
	u = base.B2i32(D&16415 != 16389)
	goto k
l:
	ak = aU
	goto m
n:
	aV = m.G1
	al = 0
	if base.B2i32(aV == al)|base.B2i32(d == al) != 0 {
		goto ab
	}
ac:
	aX = m.G1
	if aX != 0 {
		goto ad
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	am = aY
ae:
	F = am
	goto o
ab:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = E
		h = u
		i = l
		j = n
		k = 0
		goto a
	}
	goto ac
ad:
	am = E
	goto ae
p:
	if F&31 != 12 {
		ad = F
		ae = u
		af = l
		ag = n
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = an & -2
	P = ao
	G = ao
	e = an
	goto q
r:
	v = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.B2i32(v == 27862220)
	if v == 27862220 {
		ar = v
		as = ap
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Q != 0 {
		v = Q
		goto af
	}
	R = Q
	S = ap
	goto s
t:
	m.StepsLeft = b - 1
	Fn5076(m, G, 27862220)
	a = m.M
	b = m.StepsLeft
	aq = 1
	a2 = m.G1
	if a2 == aq {
		g = R
		h = G
		i = S
		j = e
		k = aq
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = c + 20
	if e&1 != 0 {
		goto ag
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	at = a5
ah:
	H = at
	f = T
	o = C + 12
	goto y
ag:
	at = T
	goto ah
z:
	m.StepsLeft = b - 1
	a7 = Fn9435(m, H, o)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = H
		h = f
		i = o
		j = e
		k = 2
		goto a
	}
	U = a7
	goto A
B:
	I = U
	goto C
D:
	if I != 0 {
		Z = I
		aa = f
		ab = o
		ac = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(J) {
		Z = J
		aa = f
		ab = o
		ac = e
		goto c
	}
	if J&31 != 12 {
		aw = J
		ax = f
		ay = o
		az = e
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	V = av
	w = av
	x = au
	goto E
F:
	K = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27862220 {
		Y = K
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto ai
	}
	X = W
	goto G
H:
	m.StepsLeft = b - 1
	Fn5076(m, w, 27862220)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = X
		h = f
		i = w
		j = x
		k = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	L = bg
	goto M
N:
	m.StepsLeft = b - 1
	Fn9443(m, L)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = Y
		h = L
		i = w
		j = x
		k = 4
		goto a
	}
	goto O
P:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
Q:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = y
		h = z
		i = A
		j = B
		k = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = ad
		h = ae
		i = af
		j = ag
		k = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = aw
		h = ax
		i = ay
		j = az
		k = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var o, c, k, ag, G, H, ah, I, J, bc, bd, be, bf, bg, bh, bi int32
	var p, bj, bk, K, ai, q, L, bl, aj, N, bm, bn, bo, bp, bq, i int32
	var br, bs, bt, bu, bv, bw, O, r, s, t, ak, al, bx, by, bz, bA int32
	var bB, bC, bD, P, bE, bF, Q, am, bG, bH, bI, u, v, R, bJ, an int32
	var ao, bK, bL, g, bM, bN, ap, w, x, S, bO, aq, ar, as, bP, at int32
	var au, av, aw, bQ, ax, bR, bS, ay, az, aA, aB, bT, bU, bV, bW, bX int32
	var bY, j, bZ, b0, b1, aC, b2, b, b3, aD, aE, b4, aF, aG, b5, b6 int32
	var aH, b7, aI, T, y, z, A, b8, aJ, aK, B, C, b9, aL, ca, cb int32
	var aM, cc, aN, D, cd, aO, aP, ce, cf, U, cg, aQ, V, aR, ch, ci int32
	var cj, aS, aT, aU, E, W, aV, ck, aW, F, X, cl, cm, cn, co, cp int32
	var cq, Y, cr, cs, l, aX, n, ct, cu, cv, Z, aa, ab, ac, ad, ae int32
	var af, cw, cx, cy, cz, cA, cB, f, cC, cD, cE int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	o = l0
	c = l1
	k = l2
	ag = h
	G = h
	H = h
	ah = h
	I = h
	J = h
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	p = h
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	q = ag
	L = ah
n:
	bl = m.G1
	aj = 0
	if base.B2i32(bl == aj)|base.B2i32(p == aj) != 0 {
		goto o
	}
	b = G
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	T = q
	y = H
	z = I
	A = J
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	B = T
	C = y
t:
	b9 = m.G1
	if C != 0 {
		goto u
	}
	aL = 1
v:
	if aL != 0 {
		goto w
	}
	D = B
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	aQ = D
z:
	V = aQ
	aR = C
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	E = k
	W = V
	aV = aR
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	F = W
	X = aV
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
G:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
a:
	co = m.G1
	if co == 0 {
		goto I
	}
b:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = a3
	c = bb
	k = a4
	ag = a5
	G = a6
	H = a7
	ah = a8
	I = a9
	J = ba
	goto j
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = af
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	m.StepsLeft = d
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	p = bi
	goto l
m:
	bk = m.G0
	K = bk - 16
	m.G0 = K
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ai
	q = ai
	L = K
	goto n
o:
	N = 0
	bm = m.G1
	if bm == 2 {
		goto K
	}
	O = q
	r = o
	s = 8197
	t = 24
	ak = N
	al = N
L:
	bx = m.G1
	if bx == 2 {
		goto M
	}
	P = N
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	u = O
	v = ak
	R = al
P:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(P == an) != 0 {
		goto Q
	}
	g = u
R:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if g&3 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w&31 != 26 {
		goto d
	}
	if w&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w & -131078
	ar = w
	as = ap
T:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	at = ar
	au = as
	av = base.B2i32(bP&64 == 0)
U:
	if av != 0 {
		goto V
	}
	aw = 1
W:
	if aw != 0 {
		goto X
	}
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		Z = k
		aa = q
		ab = G
		ac = H
		ad = I
		ae = J
		af = 0
		goto c
	}
	b = aC
	goto p
K:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = br
	r = bw
	s = bs
	t = bt
	ak = bu
	al = bv
	goto L
g:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aB
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aC = 0
	goto f
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	P = bD
	goto N
O:
	bF = m.G0
	Q = bF - 16
	m.G0 = Q
	am = 12
	bG = *(*int32)(unsafe.Add(a, uint32(O+28)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	u = bI
	v = Q
	R = Q + am
	goto P
Q:
	ao = 1
	m.StepsLeft = d - 1
	bK = Fn5599(m, u, r, s, ao, t, R)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == ao {
		ay = u
		az = s
		aA = t
		aB = 0
		goto g
	}
	g = bK
	goto R
S:
	at = s
	au = t
	av = r
	goto U
d:
	x = int32(uint32(ap-12) >> 2)
	S = 127
	bO = base.B2i32(uint32(x) < uint32(S))
	if uint32(x) < uint32(S) {
		goto aa
	}
	aq = S
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aq<<19 | 1610612736
	ar = bO
	as = x
	goto T
aa:
	aq = x
	goto ab
V:
	aw = bM
	goto W
X:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(P == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = d - 1
	Fn5600(m, g)
	a = m.M
	d = m.StepsLeft
	ax = 1
	bR = m.G1
	if bR == ax {
		ay = g
		az = at
		aA = au
		aB = ax
		goto g
	}
	goto ad
Z:
	m.G0 = v + 16
	aC = g
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	aD = 12
	aE = b + aD
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b4
	aF = 16
	aG = c + aF
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5&32 != 0 {
		goto ae
	}
	aH = aG
af:
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	T = 1
	y = aI
	z = b7
	A = base.B2i32(uint32(aI&532676608) < 12582912)
	goto r
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = b6
	goto af
s:
	if A != 0 {
		V = T
		aR = y
		goto A
	}
	aJ = 127
	aK = int32(uint32(y)>>22) & aJ
	B = aK
	C = base.B2i32(aK != aJ)
	goto t
u:
	aL = b9
	goto v
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(p == 1) != 0 {
		goto ag
	}
	aN = B
ah:
	D = aN
	goto x
ag:
	m.StepsLeft = d - 1
	cb = Fn4561(m, c)
	a = m.M
	d = m.StepsLeft
	aM = 1
	cc = m.G1
	if cc == aM {
		Z = k
		aa = B
		ab = b
		ac = C
		ad = z
		ae = A
		af = aM
		goto c
	}
	aN = cb
	goto ah
y:
	aO = 0
	if D < aO {
		U = aO
		goto h
	}
	aP = D & 16777215
	ce = *(*int32)(unsafe.Add(a, _consts[67]))
	if ce <= aP {
		U = 0
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP<<4)+uint32(_consts[64])))
	U = cf
h:
	cg = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aQ = cg
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + (z - k)
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci | cj&1073741824
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS & -1073741825
	aT = 0
	aU = base.B2i32(c&3 != aT)
	E = aU | base.B2i32(c == aT)
	W = aS
	aV = aU
	goto C
D:
	aW = 0
	if base.B2i32(E == aW)&base.B2i32(W < aW) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	F = b & 3
	X = base.B2i32(b == 0)
	goto E
F:
	if X != 0 {
		goto a
	}
	if F != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = d - 1
	Fn5606(m, c, b)
	a = m.M
	d = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		Z = E
		aa = F
		ab = b
		ac = X
		ad = z
		ae = A
		af = 2
		goto c
	}
	goto a
I:
	if E == 0 {
		goto ai
	}
aj:
	cq = m.G0
	Y = cq - 16
	m.G0 = Y
	cr = *(*int32)(unsafe.Add(a, _consts[32]))
	if cr == 0 {
		goto ak
	}
al:
	m.G0 = Y + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&131072 != 0 {
		n = l
		goto e
	}
	if b == 0 {
		n = l
		goto e
	}
	if F != 0 {
		n = l
		goto e
	}
	aX = l | 131072
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	n = aX
e:
	ct = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ct|n&262144 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n | 262144
	goto b
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp | 4096
	goto aj
ak:
	m.StepsLeft = d - 1
	cs = Fn11093(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cs
	goto al
J:
	if o == 0 {
		goto am
	}
an:
	m.G0 = L + 16
	m.StepsLeft = d
	return b
am:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv & -262145
	goto an
}
func Fn9738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aR, aS, aT, aU, aV, c, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, U, aj, g, ak, al, am, an, ao, ap, aq, ar, as, a8 int32
	var a9, ba, bb, bc, bd, be, t, bf, bg, at, au, V, l, u, bh, x int32
	var W, y, av, aw, n, o, p, h, bi, X, z, i, bj, ax, ay, az int32
	var Y, bk, aA, bl, bm, A, bn, bo, B, bp, aB, C, j, bq, aC, aD int32
	var aE, Z, aa, br, bs, aF, bt, ab, bu, ac, f, bv, bw, bx, v, by int32
	var q, D, bz, bA, bB, E, r, w, s, k, bC, bD, bE, F, bF, bG int32
	var aG, bH, aH, aI, bI, ad, ae, af, aJ, bJ, bK, aK, ag, aL, ah, bL int32
	var aM, aN, aO, G, H, I, J, K, L, bM, aP, bN, bO, aQ, ai, bP int32
	var N, O, P, Q, R, S, T, bQ, bR, bS, bT, bU, bV, d, bW, bX int32
	var bY int32
	e = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	U = l0
	aj = l1
	g = l2
	ak = e
	al = e
	am = e
	an = e
	ao = e
	ap = e
	aq = e
	ar = e
	as = e
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	t = e
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	V = ak
	l = an
	u = ap
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	x = ar
n:
	W = U
	y = aj
	av = V
	aw = al
	n = am
	o = ao
	p = aq
	h = as
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto p
	}
	z = av
	i = aw
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	Y = z
s:
	bk = m.G1
	aA = 0
	if base.B2i32(bk == aA)|base.B2i32(t == aA) != 0 {
		goto t
	}
	A = Y
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	B = A
b:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	C = B
	j = i
x:
	bq = m.G1
	if bq == 0 {
		goto y
	}
	aa = C
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
	ab = j
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
D:
	ac = aa
	f = ab
E:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto F
	}
	v = n
G:
	by = m.G1
	if by == 0 {
		goto H
	}
	r = ac
	w = o
	s = p
	k = h
I:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(t == 3) != 0 {
		goto J
	}
	F = v
K:
	bF = m.G1
	if bF == 0 {
		goto L
	}
	aM = r
	aN = f
	aO = F
M:
	G = aM
	H = aN
	I = aO
	J = w
	K = s
	L = k
c:
	bM = m.G1
	if bM == 0 {
		goto N
	}
O:
	bN = m.G1
	if bN == 0 {
		ai = u
		goto e
	}
d:
	bO = m.G1
	if bO != 0 {
		goto P
	}
	aQ = 6
Q:
	ai = aQ
e:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 48
	aV = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = aW
	aj = a7
	g = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	ao = a2
	ap = a3
	aq = a4
	ar = a5
	as = a6
	goto h
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = T
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 48
	m.StepsLeft = b
	return 0
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	t = be
	goto j
k:
	bg = m.G0
	at = bg - 16
	m.G0 = at
	au = 0
	V = base.B2i32(U <= au)
	l = at
	u = au
	goto l
m:
	if V != 0 {
		ai = u
		goto e
	}
	x = g + 16
	goto n
p:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	z = base.B2i32(X == 0)
	i = X
	goto q
r:
	if z != 0 {
		B = z
		goto b
	}
	ax = i & 3
	if ax != 0 {
		B = ax
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = base.B2i32(ay&31 != 6)
	if ay&31 != 6 {
		B = az
		goto b
	}
	Y = az
	goto s
t:
	m.StepsLeft = b - 1
	bl = Fn8744(m, i, g)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		N = Y
		O = i
		P = n
		Q = o
		R = p
		S = h
		T = 0
		goto a
	}
	A = bl
	goto u
v:
	bo = base.B2i32(A == 0)
	if A == 0 {
		G = bo
		H = i
		I = n
		J = o
		K = p
		L = h
		goto c
	}
	goto d
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = base.B2i32(aB == 0)
	j = aB
	goto x
y:
	if C != 0 {
		Z = C
		goto f
	}
	aC = j & 3
	if aC != 0 {
		Z = aC
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = base.B2i32(aD&31 == 5)
	if aD&31 == 5 {
		ac = aE
		f = j
		goto E
	}
	Z = aE
f:
	aa = Z
	goto z
A:
	m.StepsLeft = b - 1
	bs = Fn7622(m, j, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bt = m.G1
	if bt == aF {
		N = aa
		O = j
		P = n
		Q = o
		R = p
		S = h
		T = aF
		goto a
	}
	ab = bs
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	goto D
F:
	m.StepsLeft = b - 1
	bw = Fn4598(m, g, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		N = ac
		O = f
		P = n
		Q = o
		R = p
		S = h
		T = 2
		goto a
	}
	v = bw
	goto G
H:
	q = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if q == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bz = base.B2i32(D < q)
	if D < q {
		G = bz
		H = f
		I = v
		J = D
		K = q
		L = h
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bA&32 != 0 {
		goto S
	}
	E = x
T:
	r = E
	w = E + D
	s = q
	k = E + q
	goto I
S:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	E = bB
	goto T
J:
	m.StepsLeft = b - 1
	bD = Fn8909(m, v, r, k, w)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		N = r
		O = f
		P = v
		Q = w
		R = s
		S = k
		T = 3
		goto a
	}
	F = bD
	goto K
L:
	bG = base.B2i32(F != k)
	if F != k {
		G = r
		H = f
		I = bG
		J = w
		K = s
		L = k
		goto c
	}
	aG = f + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aH = 0
	aI = base.B2i32(bH&32 == aH)
	if aI == aH {
		goto U
	}
	ad = aG
V:
	if s != 0 {
		goto W
	}
X:
	ah = 0
Y:
	bL = base.B2i32(ah == 0)
	if ah == 0 {
		goto d
	}
	aM = bL
	aN = aI
	aO = ad
	goto M
U:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	ad = bI
	goto V
W:
	ae = r
	af = ad
	aJ = s
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aK = bJ - bK
	if aK != 0 {
		ah = aK
		goto Y
	}
	ag = 1
	aL = aJ - ag
	if aL != 0 {
		ae = ae + ag
		af = af + ag
		aJ = aL
		goto Z
	}
	goto X
N:
	aP = W - 1
	if aP != 0 {
		W = aP
		y = y + 4
		av = G
		aw = H
		n = I
		o = J
		p = K
		h = L
		goto o
	}
	goto O
P:
	aQ = u
	goto Q
R:
	m.G0 = l + 16
	m.StepsLeft = b
	return ai
}
func Fn9837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, aZ, a0, c int32
	var e, ai, B, aj, p, k, l, a1, a2, a3, a4, a5, a6, a7, n, a8 int32
	var a9, P, C, q, ba, ak, D, al, Q, R, S, T, bb, am, bc, bd int32
	var E, be, bf, an, d, r, ao, bg, F, bh, ap, aq, G, H, bi, ar int32
	var bj, bk, as, bl, at, I, bm, au, av, aw, bn, bo, U, bp, bq, br int32
	var ax, J, K, L, bs, bt, bu, V, bv, bw, ay, az, aA, N, W, bx int32
	var g, X, by, bz, j, bA, bB, bC, Y, bD, o, aB, aC, bE, bF, Z int32
	var aD, bG, bH, aE, aF, aG, aa, ab, aH, bI, bJ, aI, ac, aJ, ad, ae int32
	var O, af, ag, ah, aK, bK, bL, bM, aL, aM, bN, aN, s, bO, t, u int32
	var v, w, x, y, z, A, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX int32
	i = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	c = l0
	e = l1
	ai = i
	B = i
	aj = i
	p = i
	k = i
	l = i
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	n = i
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	C = ai
	q = aj
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	S = C
	T = B
l:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(n == am) != 0 {
		goto m
	}
	E = e
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	an = S
p:
	d = E
	r = an
	ao = T
q:
	bg = m.G1
	if bg != 0 {
		goto r
	}
	F = r & 3145728
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	G = r
	H = F
u:
	bi = m.G1
	if G != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
	I = H
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	J = G
	K = I
	L = p
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	V = K
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	az = J
E:
	aA = az
	N = V
	W = L
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	g = d
	X = aA
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	j = X
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
	Y = l
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	ae = c
	O = j
	af = N
	ag = W
	ah = k
N:
	aK = 0
	bK = m.G1
	if base.B2i32(bK == aK)|base.B2i32(n == 4) != 0 {
		goto O
	}
	aL = ae
P:
	if aL == O {
		goto Q
	}
	aM = aK
R:
	bN = m.G1
	if bN != 0 {
		goto S
	}
	aN = aM
T:
	s = aN
b:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aT
	e = a0
	ai = aU
	B = aV
	aj = aW
	p = aX
	k = aY
	l = aZ
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = A
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 32
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	n = a7
	goto h
i:
	a9 = m.G0
	P = a9 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = e
	C = base.B2i32(e == 0)
	q = P
	goto j
k:
	if C != 0 {
		Q = C
		R = B
		goto c
	}
	ak = e & 3
	if ak != 0 {
		Q = ak
		R = B
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(D&31 == 5)
	if D&31 == 5 {
		d = e
		r = D
		ao = al
		goto q
	}
	Q = D
	R = al
c:
	S = Q
	T = R
	goto l
m:
	m.StepsLeft = b - 1
	bc = Fn7622(m, e, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = c
		u = e
		v = S
		w = T
		x = p
		y = k
		z = l
		A = 0
		goto a
	}
	E = bc
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	an = bf
	goto p
r:
	F = ao
	goto s
t:
	if F != 0 {
		aA = r
		N = F
		W = p
		goto F
	}
	ap = 127
	aq = int32(uint32(r)>>22) & ap
	G = base.B2i32(aq != ap)
	H = aq
	goto u
v:
	ar = bi
	goto w
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto V
	}
	at = H
W:
	I = at
	goto y
V:
	m.StepsLeft = b - 1
	bk = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	as = 1
	bl = m.G1
	if bl == as {
		t = c
		u = d
		v = G
		w = H
		x = p
		y = k
		z = l
		A = as
		goto a
	}
	at = bk
	goto W
z:
	au = d + 16
	av = 0
	if I < av {
		U = av
		goto d
	}
	aw = I & 16777215
	bn = *(*int32)(unsafe.Add(a, _consts[67]))
	if bn <= aw {
		U = 0
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[64])))
	U = bo
d:
	bp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bq&32 != 0 {
		goto X
	}
	ax = au
Y:
	J = ax
	K = U
	L = bp
	goto A
X:
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = br
	goto Y
B:
	m.StepsLeft = b - 1
	bt = Fn9492(m, J, L, K)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		t = c
		u = d
		v = J
		w = K
		x = L
		y = k
		z = l
		A = 2
		goto a
	}
	V = bt
	goto C
D:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = V | bw&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	az = ay
	goto E
G:
	g = 0
	X = base.B2i32(N == 3145728)
	goto H
I:
	if X != 0 {
		s = g
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = bz
	goto J
K:
	m.StepsLeft = b - 1
	bB = Fn4598(m, c, j)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		t = c
		u = g
		v = j
		w = N
		x = W
		y = k
		z = l
		A = 3
		goto a
	}
	Y = bB
	goto L
M:
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if o <= 0 {
		s = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB < o {
		s = g
		goto b
	}
	aC = c + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bE&32 != 0 {
		goto Z
	}
	Z = aC
aa:
	aD = j + 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bG&32 != 0 {
		goto ab
	}
	aE = aD
ac:
	aF = aB + Z
	aG = aF - o
	if o != 0 {
		goto ad
	}
ae:
	ad = 0
af:
	if ad != 0 {
		s = g
		goto b
	}
	ae = ad
	O = aG
	af = o
	ag = aF
	ah = Z
	goto N
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	Z = bF
	goto aa
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bH
	goto ac
ad:
	aa = aG
	ab = aE
	aH = o
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aI = bI - bJ
	if aI != 0 {
		ad = aI
		goto af
	}
	ac = 1
	aJ = aH - ac
	if aJ != 0 {
		aa = aa + ac
		ab = ab + ac
		aH = aJ
		goto ag
	}
	goto ae
O:
	m.StepsLeft = b - 1
	bL = Fn8916(m, Y, ah, O, ag)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		t = ae
		u = g
		v = O
		w = af
		x = ag
		y = ah
		z = Y
		A = 4
		goto a
	}
	aL = bL
	goto P
Q:
	aM = af
	goto R
S:
	aN = g
	goto T
U:
	m.G0 = q + 16
	m.StepsLeft = b
	return s
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bC, bD, bE, bF, bG, r, bH, bI, bJ, bK, bL, c, B, d, aC int32
	var aD, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aE, s, t, bV, aF int32
	var ab, bW, aG, aH, bX, bY, bZ, b0, b1, ac, b2, b3, b4, G, ad, aI int32
	var b5, b6, b7, b8, b9, ca, cb, aJ, cc, cd, aK, x, ce, aL, aM, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, ae, cp, cq, cr, cs, ct, cu int32
	var aN, cv, y, cw, H, cx, cy, cz, cA, cB, af, cC, cD, cE, I, aO int32
	var aP, cF, cG, cH, cI, cJ, cK, cL, aQ, cM, cN, J, ag, K, cO, aR int32
	var aS, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ah, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, z, c6, aT, aU, aV, c7, aW, ai, f, c8, c9, da, aj int32
	var aX, db, dc, ak, dd, aY, al, de, aZ, df, dg, A, dh, a0, a1, di int32
	var dj, dk, L, N, dl, O, dm, dn, do, dp, dq, P, dr, ds, dt, du int32
	var Q, a2, a3, am, dv, dw, dx, dy, dz, dA, dB, an, dC, dD, a4, dE int32
	var R, C, dF, a5, ao, dG, dH, S, dI, ap, dJ, dK, T, dL, aq, dM int32
	var dN, a6, a7, dO, a8, a9, ba, dP, dQ, dR, dS, dT, dU, U, dV, dW int32
	var dX, bb, dY, bc, D, E, dZ, d0, V, d1, d2, d3, d4, d5, ar, d6 int32
	var d7, d8, W, bd, be, d9, ea, eb, ec, ed, ee, ef, bf, eg, eh, X int32
	var as, Y, ei, bg, bh, ej, ek, el, em, en, eo, ep, eq, er, at, es int32
	var et, eu, ev, ew, bi, bj, au, ex, bk, ey, ez, eA, eB, eC, av, eD int32
	var bl, eE, eF, eG, eH, eI, eJ, eK, bm, eL, bn, eM, Z, eN, bo, bp int32
	var eO, eP, g, eQ, bq, br, bs, eR, bt, eS, eT, eU, eV, eW, eX, eY int32
	var aw, eZ, e0, e1, ax, e2, bu, ay, e3, i, j, k, l, n, e4, e5 int32
	var e6, e7, e8, e9, u, fa, fb, fc int32
	var bv, fd, fe, F, h, ff, fg, bw, bx, v, fh, by, bz, az, aA, aB int64
	var fi, fj, w, bA, bB, o, p, q int64
	_, _ = cP, ej
	aa = 0
	bv = 0
	bC = m.G1
	if bC == 2 {
		goto j
	}
	c = l0
	B = l1
	d = l2
	aC = aa
	aD = aa
	F = bv
	h = bv
k:
	bM = m.G1
	if bM == 2 {
		goto l
	}
	e = aa
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	s = aC
	t = aD
o:
	bV = m.G1
	if t != 0 {
		goto p
	}
	aF = 1
q:
	ab = 0
	bW = m.G1
	if base.B2i32(bW == ab)|base.B2i32(e == ab) != 0 {
		goto r
	}
	aG = ab
s:
	if aG != 0 {
		goto t
	}
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	y = B
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	v = F
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
A:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	z = d
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	ai = y
	f = t
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	al = ai
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	A = al
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	N = c
K:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	bc = N
M:
	D = bc
	E = A
b:
	dZ = m.G1
	if dZ|z == 0 {
		ay = 2
		goto d
	}
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	az = h
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	au = D
	aB = v
Q:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	bu = au
S:
	ay = bu
d:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 36
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fd = *(*int64)(unsafe.Add(a, uint32(r)+20))
	fe = *(*int64)(unsafe.Add(a, uint32(r)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bH
	B = bL
	d = bI
	aC = bJ
	aD = bK
	F = fd
	h = fe
	goto k
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = n
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	m.StepsLeft = b
	return 0
l:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto m
n:
	bU = m.G0
	aE = bU - 16
	m.G0 = aE
	s = aE
	t = base.B2i32(d == 2)
	goto o
p:
	aF = bV
	goto q
r:
	aG = aF
	goto s
t:
	aH = 0
	bX = m.G1
	if bX == 2 {
		goto U
	}
	G = s
	ad = d
	aI = aH
V:
	b5 = m.G1
	if b5 == 2 {
		goto W
	}
	aJ = aH
X:
	cc = m.G1
	if cc == 0 {
		goto Y
	}
	x = aI
Z:
	ce = m.G1
	aL = 0
	if base.B2i32(ce == aL)|base.B2i32(aJ == aL) != 0 {
		goto aa
	}
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
e:
	cs = m.G1
	if cs == 1 {
		i = c
		j = B
		k = d
		l = t
		p = F
		q = h
		n = 0
		goto a
	}
	goto u
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	G = b2
	ad = b3
	aI = b4
	goto V
ad:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = x
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto e
W:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aJ = cb
	goto X
Y:
	cd = m.G0
	aK = cd - 16
	m.G0 = aK
	x = aK
	goto Z
aa:
	aM = 1
	m.StepsLeft = b - 1
	Fn10335(m, x, ad, aM)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aM {
		goto ad
	}
	goto ab
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ff
	ci = base.I32_div_s(ch, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_s(ci)
	m.G0 = x + 16
	goto e
v:
	m.StepsLeft = b - 1
	cu = Fn10076(m, c, B)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cv = m.G1
	if cv == aN {
		i = c
		j = B
		k = d
		l = t
		p = F
		q = h
		n = aN
		goto a
	}
	y = cu
	goto w
x:
	H = 0
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	I = H
	aO = H
	aP = H
af:
	cF = m.G1
	if cF == 2 {
		goto ag
	}
	aQ = H
ah:
	cM = m.G1
	if cM == 0 {
		goto ai
	}
	ag = aO
	K = aP
aj:
	cO = m.G1
	aR = 0
	if base.B2i32(cO == aR)|base.B2i32(aQ == aR) != 0 {
		goto ak
	}
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		i = c
		j = y
		k = d
		l = t
		p = F
		q = h
		n = 2
		goto a
	}
	v = bx
	goto y
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	I = cC
	aO = cE
	aP = cD
	goto af
an:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bx = 0
	goto f
ag:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aQ = cL
	goto ah
ai:
	cN = m.G0
	J = cN - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ag = J + 8
	K = J
	goto aj
ak:
	aS = 0
	m.StepsLeft = b - 1
	cP = Fn12451(m, aS, 1000000000, ag)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto an
	}
	goto al
am:
	fg = *(*int64)(unsafe.Add(a, uint32(K)+8))
	bw = base.I64_div_u_s(fg, int64(1000000000))
	if I != 0 {
		goto ao
	}
ap:
	m.G0 = K + 16
	bx = bw
	goto f
ao:
	*(*int64)(unsafe.Add(a, uint32(I))) = bw
	goto ap
z:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	goto A
B:
	m.StepsLeft = b - 1
	c4 = Fn5253(m, c, 4677, s, 4678, y)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = c
		j = y
		k = d
		l = t
		p = v
		q = h
		n = 3
		goto a
	}
	z = c4
	goto C
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+180)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV&8192 != 0 {
		goto aq
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = c7
ar:
	ai = aW
	f = aT
	goto E
aq:
	aW = int32(uint32(aV)>>15) & 127
	goto ar
F:
	if ai == 0 {
		goto as
	}
	aX = f + 160
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dc = db & 127
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dc)
	ak = c + 16
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd | 2
	aY = ak
at:
	al = aY
	goto G
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = c9 & (da ^ -1)
	if aj != 0 {
		aY = aj
		goto at
	}
	D = c
	E = aj
	goto b
H:
	aZ = 1
	m.StepsLeft = b - 1
	df = Fn10030(m, f, aZ)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == aZ {
		i = c
		j = al
		k = z
		l = f
		p = v
		q = h
		n = 4
		goto a
	}
	A = df
	goto I
J:
	if A == 0 {
		goto au
	}
av:
	dj = *(*int32)(unsafe.Add(a, uint32(f+248)))
	if dj == 0 {
		goto aw
	}
	L = 2
ax:
	if L == 2 {
		D = L
		E = A
		goto b
	}
	N = L
	goto K
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	di = base.B2i32(a0&(a1^-1)&10 == 0)
	if a0&(a1^-1)&10 == 0 {
		D = di
		E = A
		goto b
	}
	goto av
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(f+244)))
	L = dk
	goto ax
L:
	O = 0
	dm = m.G1
	if dm == 2 {
		goto ay
	}
	Q = N
	a2 = O
	a3 = O
	am = O
az:
	dv = m.G1
	if dv == 2 {
		goto aA
	}
	an = O
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	R = a2
	C = a3
aD:
	dF = m.G1
	a5 = 0
	if base.B2i32(dF == a5)|base.B2i32(an == a5) != 0 {
		goto aE
	}
	S = R
aF:
	dI = m.G1
	if dI != 0 {
		goto aG
	}
	ap = base.B2i32(S != 10)
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	T = S
aJ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(an == 1) != 0 {
		goto aK
	}
	a6 = T
aL:
	a7 = a6
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		i = N
		j = A
		k = z
		l = f
		p = v
		q = h
		n = 5
		goto a
	}
	bc = bb
	goto M
ay:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = dr
	a2 = du
	a3 = ds
	am = dt
	goto az
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ba
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a9
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bb = 0
	goto g
aA:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	an = dB
	goto aB
aC:
	dD = m.G0
	a4 = dD - 16
	m.G0 = a4
	dE = *(*int32)(unsafe.Add(a, _consts[99]))
	R = dE
	C = a4
	goto aD
aE:
	ao = 0
	m.StepsLeft = b - 1
	dG = Fn11014(m, Q, R, ao, ao)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		a8 = R
		a9 = am
		ba = ao
		goto h
	}
	S = dG
	goto aF
aG:
	ap = am
	goto aH
aI:
	if ap != 0 {
		a7 = S
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	dK = *(*int32)(unsafe.Add(a, _consts[100]))
	T = dK
	goto aJ
aK:
	aq = 1
	m.StepsLeft = b - 1
	dM = Fn10834(m, Q, T, aq, C)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == aq {
		a8 = T
		a9 = ap
		ba = aq
		goto h
	}
	a6 = dM
	goto aL
aN:
	m.G0 = C + 16
	bb = a7
	goto g
N:
	V = 0
	d1 = m.G1
	if d1 == 2 {
		goto aO
	}
	W = V
	bd = V
	be = V
aP:
	d9 = m.G1
	if d9 == 2 {
		goto aQ
	}
	bf = V
aR:
	eg = m.G1
	if eg == 0 {
		goto aS
	}
	as = bd
	Y = be
aT:
	ei = m.G1
	bg = 0
	if base.B2i32(ei == bg)|base.B2i32(bf == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ev = m.G1
	if ev == 1 {
		i = D
		j = E
		k = z
		l = f
		p = v
		q = h
		n = 6
		goto a
	}
	az = bz
	goto O
aO:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	W = d6
	bd = d8
	be = d7
	goto aP
aX:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bh
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(at))) = W
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bz = 0
	goto i
aQ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bf = ef
	goto aR
aS:
	eh = m.G0
	X = eh - 16
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	as = X + 8
	Y = X
	goto aT
aU:
	bh = 0
	m.StepsLeft = b - 1
	ej = Fn12451(m, bh, 1000000000, as)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aX
	}
	goto aV
aW:
	fh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	by = base.I64_div_u_s(fh, int64(1000000000))
	if W != 0 {
		goto aY
	}
aZ:
	m.G0 = Y + 16
	bz = by
	goto i
aY:
	*(*int64)(unsafe.Add(a, uint32(W))) = by
	goto aZ
P:
	aA = az - v
	bi = base.B2i32(2147483647 < uint64(aA+1073741824))
	if bi != 0 {
		au = bi
		aB = aA
		goto Q
	}
	bj = 1
	ay = base.I32_wrap_i64(aA)<<(uint(bj)%32) | bj
	goto d
R:
	bk = 0
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	w = aB
	bl = bk
	bA = 0
a1:
	eE = m.G1
	if eE == 2 {
		goto a2
	}
	bm = bk
a3:
	eL = m.G1
	if eL == 0 {
		goto a4
	}
	Z = bl
	o = bA
a5:
	eN = m.G1
	bo = 0
	if base.B2i32(eN == bo)|base.B2i32(bm == bo) != 0 {
		goto a6
	}
	g = Z
a7:
	eQ = m.G1
	if eQ == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e2 = m.G1
	if e2 == 1 {
		i = au
		j = E
		k = z
		l = f
		p = aB
		q = az
		n = 7
		goto a
	}
	bu = ax
	goto S
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 20
	eC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eC)))
	fi = *(*int64)(unsafe.Add(a, uint32(av)))
	fj = *(*int64)(unsafe.Add(a, uint32(av)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	w = fi
	bl = eD
	bA = fj
	goto a1
a9:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = w
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = o
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
	ax = 0
	goto c
a2:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bm = eK
	goto a3
a4:
	if !(uint64(w+1073741824) <= 2147483647) {
		bB = w >> 63
		eM = *(*int32)(unsafe.Add(a, _consts[23]))
		Z = eM
		o = bB ^ w - bB
		goto a5
	}
	bn = 1
	ax = base.I32_wrap_i64(w)<<(uint(bn)%32) | bn
	goto c
a6:
	bp = 1
	m.StepsLeft = b - 1
	eO = Fn4174(m, Z, 2, bp)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == bp {
		goto a9
	}
	g = eO
	goto a7
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq&16384 != 0 {
		goto ba
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(eR))) = o
	if 4294967296 <= uint64(o) {
		goto bb
	}
	bt = base.B2i32(base.I32_wrap_i64(o) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bt
bd:
	if w < 0 {
		goto be
	}
bf:
	ax = g
	goto c
ba:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto bg
	}
	br = 0
bh:
	if 4294967296 <= uint64(o) {
		goto bi
	}
	bs = br
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bq&-16744449 | bs
	goto bd
bg:
	br = 32768
	goto bh
bi:
	bs = 65536
	goto bj
bb:
	bt = 2
	goto bc
be:
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eS & -8193
	goto bf
T:
	m.G0 = s + 16
	m.StepsLeft = b
	return ay
}
func Fn10705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl, bm, z, h int32
	var av, ab, aw, ac, x, bn, bo, bp, bq, br, bs, bt, i, bu, bv, ax int32
	var bw, A, e, bx, ay, by, az, bz, bA, ad, bB, B, bC, aA, bD, aB int32
	var C, ae, bE, af, bF, bG, G, bH, H, bI, aC, ag, ah, I, aD, aE int32
	var aF, aG, g, f, ai, aH, c, aI, bJ, bK, bL, d, y, bM, l, aj int32
	var J, n, bN, aJ, bO, bP, bQ, bR, K, bS, L, bT, D, bU, bV, bW int32
	var bX, bY, N, bZ, b0, b1, b2, O, aK, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, b9, aN, ca, cb, ak, aO, aP, aQ, aR, aS, cc, P, cd, aT, Q int32
	var aU, R, ce, aV, cf, aW, aX, aY, aZ, a0, cg, al, am, ch, a1, an int32
	var ci, cj, ck, cl, cm, cn, co, cp, S, cq, cr, cs, ct, a2, cu, T int32
	var cv, a3, cw, cx, cy, j, cz, a4, cA, cB, ao, cC, a5, cD, U, cE int32
	var cF, cG, cH, a6, E, ap, cI, a7, a8, a9, aq, ar, as, at, V, au int32
	var cJ, F, W, X, Y, Z, aa, cK, cL, cM, o, p, q, r, s, t int32
	var u, cN, cO, cP, cQ, cR, cS, v, cT, cU, cV int32
	var ba int64
	w = 0
	bb = m.G1
	if bb == 2 {
		goto i
	}
	z = l0
	h = l1
	av = w
	ab = w
	aw = w
	ac = w
	x = w
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	i = w
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	A = av
	e = aw
n:
	bx = m.G1
	if A != 0 {
		goto o
	}
	ay = 1
p:
	if ay != 0 {
		goto q
	}
	B = A
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	C = ab
	ae = ac
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	G = ae
v:
	bH = m.G1
	if bH != 0 {
		goto w
	}
	H = base.B2i32(G&-3 == 0)
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	aE = H
	aF = B
	aG = C
	g = G
	f = x
z:
	ai = aE
	aH = h
	c = aF
	aI = aG
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	d = aH
	y = aI
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	J = ai
	n = y
E:
	bN = m.G1
	if n != 0 {
		goto F
	}
	aJ = 1
G:
	if aJ != 0 {
		goto H
	}
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	K = J
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	L = K
M:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	a2 = L
P:
	cu = m.G1
	if cu != 0 {
		goto Q
	}
	T = e + 16
R:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	U = T
V:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	cG = m.G1
	if cG == 0 {
		goto Y
	}
	a6 = U
Z:
	E = a6
	ap = n
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	a8 = d
	a9 = c
ac:
	aq = E
	ar = a8
	as = a9
	at = ap
	V = g
	au = f
c:
	cJ = m.G1
	if cJ == 0 {
		goto ad
	}
	F = aq
	W = ar
	X = as
	Y = at
	Z = V
	aa = au
b:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = bg
	h = bm
	av = bh
	ab = bi
	aw = bj
	ac = bk
	x = bl
	goto j
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = u
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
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
	i = bt
	goto l
m:
	bv = m.G0
	ax = bv - 32
	m.G0 = ax
	bw = *(*int32)(unsafe.Add(a, _consts[101]))
	A = bw
	e = ax
	goto n
o:
	ay = bx
	goto p
q:
	by = m.G1
	az = 0
	if base.B2i32(by == az)|base.B2i32(i == az) != 0 {
		goto ah
	}
	ad = A
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
ak:
	B = ad
	goto r
ah:
	m.StepsLeft = b - 1
	bz = Fn9946(m, 25264155, 7)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = z
		p = h
		q = A
		r = ab
		s = ac
		t = x
		u = 0
		goto a
	}
	ad = bz
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[101])) = ad
	goto ak
s:
	aA = h + 20
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	C = aA
	ae = aB
	goto t
u:
	af = 1
	m.StepsLeft = b - 1
	bF = Fn10834(m, z, B, af, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == af {
		o = z
		p = h
		q = B
		r = C
		s = ae
		t = x
		u = af
		goto a
	}
	G = bF
	goto v
w:
	H = z
	goto x
y:
	if H != 0 {
		aq = H
		ar = h
		as = B
		at = C
		V = G
		au = x
		goto c
	}
	aC = 6
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = ag + 16
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	aD = base.B2i32(I == ah)
	if I == ah {
		aq = ag
		ar = h
		as = I
		at = aD
		V = aC
		au = x
		goto c
	}
	aE = ag
	aF = I
	aG = aD
	g = aC
	f = h + 20
	goto z
B:
	bK = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	d = bL
	y = base.B2i32(bK == 10)
	goto C
D:
	if y != 0 {
		E = ai
		ap = y
		goto aa
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l == 0 {
		F = l
		W = d
		X = c
		Y = y
		Z = g
		aa = f
		goto b
	}
	if l&3 != 0 {
		F = l
		W = d
		X = c
		Y = y
		Z = g
		aa = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&2048 != 0 {
		F = l
		W = d
		X = c
		Y = aj
		Z = g
		aa = f
		goto b
	}
	J = l
	n = base.B2i32(aj&16415 != 16389)
	goto E
F:
	aJ = bN
	goto G
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
am:
	goto I
al:
	m.StepsLeft = b - 1
	Fn9517(m, J)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		o = J
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 2
		goto a
	}
	goto am
J:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
	K = bR
	goto K
L:
	if K != 0 {
		a2 = K
		goto P
	}
	L = e + 12
	goto M
N:
	D = 0
	bU = m.G1
	if bU == 2 {
		goto an
	}
	O = L
	aK = D
	aL = D
	aM = D
ao:
	b3 = m.G1
	if b3 == 2 {
		goto ap
	}
	aN = D
aq:
	ca = m.G1
	if ca == 0 {
		goto ar
	}
	aT = D
	Q = aK
	aU = aL
	R = aM
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
	am = aU
au:
	ch = m.G1
	a1 = 0
	if base.B2i32(ch == a1)|base.B2i32(aN == a1) != 0 {
		goto av
	}
d:
	cj = m.G1
	if cj == 0 {
		goto aw
	}
e:
	ct = m.G1
	if ct == 1 {
		o = L
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 3
		goto a
	}
	goto O
an:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bZ
	aK = b2
	aL = b0
	aM = b1
	goto ao
ax:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = an
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	goto e
ap:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aN = b9
	goto aq
ar:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = *(*int32)(unsafe.Add(a, _consts[32]))
	if aP != 0 {
		P = aP
		goto f
	}
	m.StepsLeft = b - 1
	aQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if aS == aR {
		P = aR
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	P = cc
f:
	cd = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aT = base.B2i32(P != cd)
	Q = ak
	aU = P
	R = aO
	goto as
at:
	if aT == 0 {
		goto ay
	}
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
	if aX != 0 {
		al = aX
		goto g
	}
	m.StepsLeft = b - 1
	aY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		al = aZ
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	al = cg
g:
	am = al
	goto au
ay:
	aV = R + 48
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	goto d
av:
	an = 0
	m.StepsLeft = b - 1
	Fn11437(m, am, R, an, an, O)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ax
	}
	goto d
aw:
	m.G0 = Q + 16
	goto e
Q:
	T = a2
	goto R
S:
	a3 = 1
	m.StepsLeft = b - 1
	Fn10695(m, c, a3, T)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a3 {
		o = T
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 4
		goto a
	}
	goto T
U:
	cy = *(*int32)(unsafe.Add(a, _consts[32]))
	if cy == 0 {
		goto az
	}
aA:
	U = e + 16
	goto V
az:
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = *(*int32)(unsafe.Add(a, uint32(j+184)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if cz != a4 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j+188)))
	cB = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if cA != cB {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10052(m, j, a4)
	a = m.M
	b = m.StepsLeft
h:
	ao = j + 48
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	a5 = cC - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a5
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cD == 0 {
		goto aB
	}
aC:
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto aC
W:
	m.StepsLeft = b - 1
	Fn10696(m, U)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		o = U
		p = d
		q = c
		r = n
		s = g
		t = f
		u = 5
		goto a
	}
	goto X
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = cH
	goto Z
ab:
	a7 = base.B2i32(d != E+16)
	if d != E+16 {
		ai = E
		aH = a7
		c = d
		aI = ap
		goto A
	}
	a8 = a7
	a9 = d
	goto ac
ad:
	m.G0 = e + 32
	m.StepsLeft = b
	return V
ae:
	m.StepsLeft = b - 1
	Fn5180(m, F)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		o = F
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10759(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, aI, j, b int32
	var Z, aa, r, n, g, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, ab int32
	var aS, O, d, aT, ac, P, aU, ad, Q, aV, aW, aX, aY, aZ, ae, a0 int32
	var a1, af, ag, a2, a3, a4, a5, a6, a7, a8, ah, a9, ba, ai, bb, s int32
	var t, bc, bd, aj, u, be, ak, bf, bg, al, R, bh, bi, bj, bk, bl int32
	var bm, bn, am, bo, bp, bq, an, br, e, bs, bt, bu, bv, ao, k, v int32
	var bw, S, bx, w, p, q, by, bz, ap, bA, x, bB, bC, aq, l, y int32
	var z, A, ar, bD, as, B, C, D, E, bE, at, F, bF, bG, bH, au int32
	var T, av, bI, G, bJ, aw, bK, U, V, bL, bM, bN, W, bO, X, bP int32
	var Y, bQ, bR, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, h, b0, b1, b2 int32
	i = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	j = l0
	b = l1
	Z = i
	aa = i
	r = i
	n = i
	g = i
l:
	aJ = m.G1
	if aJ == 2 {
		goto m
	}
	o = i
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	O = Z
	d = aa
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	P = O
r:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(o == ad) != 0 {
		goto s
	}
	e = r
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	k = P
	v = n
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	w = e
	p = v
	q = g
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	x = w
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	aq = k
B:
	l = aq
	y = x
	z = p
	A = q
c:
	if l != 0 {
		goto C
	}
	ar = b + 16
D:
	bD = m.G1
	if bD != 0 {
		goto E
	}
	as = ar
F:
	B = y
	C = z
	D = A
	E = as
d:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	F = E
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
	V = F
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	W = V
L:
	bO = m.G1
	if bO == 0 {
		goto M
	}
N:
	X = W
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	Y = j
Q:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto R
	}
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
e:
	bT = m.G1
	if bT == 0 {
		goto U
	}
V:
	m.StepsLeft = c
	return
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aC
	b = aI
	Z = aD
	aa = aE
	r = aF
	n = aG
	g = aH
	goto l
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = c
	return
m:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto n
o:
	aR = m.G0
	ab = aR - 16
	m.G0 = ab
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	O = base.B2i32(aS&1 == 0)
	d = ab
	goto p
q:
	if O == 0 {
		goto W
	}
X:
	B = r
	C = n
	D = g
	E = b + 16
	goto d
Y:
	P = ac
	goto r
W:
	ac = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ac != 0 {
		goto Y
	}
	goto X
s:
	Q = 0
	aV = m.G1
	if aV == 2 {
		goto Z
	}
	af = Q
	ag = Q
aa:
	a2 = m.G1
	if a2 == 2 {
		goto ab
	}
	ah = Q
ac:
	a9 = m.G1
	if a9 == 0 {
		goto ad
	}
	s = af
	t = ag
ae:
	bc = m.G1
	if bc == 0 {
		goto af
	}
	u = s
ag:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(ah == ak) != 0 {
		goto ah
	}
	al = u
ai:
	R = al
f:
	bh = m.G1
	if bh == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G1
	if br == 1 {
		H = j
		I = P
		J = r
		K = n
		L = g
		N = 0
		goto a
	}
	e = an
	goto t
Z:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = a0
	ag = a1
	goto aa
ak:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	an = 0
	goto g
ab:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ah = a8
	goto ac
ad:
	ba = m.G0
	ai = ba - 16
	m.G0 = ai
	bb = *(*int32)(unsafe.Add(a, _consts[102]))
	s = bb
	t = ai
	goto ae
af:
	if s == 0 {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, _consts[103]))
	if bd == 0 {
		R = s
		goto f
	}
	m.StepsLeft = c - 1
	aj = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aj
	u = aj
	goto ag
al:
	R = 28490368
	goto f
ah:
	m.StepsLeft = c - 1
	bf = Fn11147(m, u)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ak
	}
	al = bf
	goto ai
aj:
	m.G0 = t + 16
	an = R
	goto g
u:
	if e == 0 {
		goto h
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if bt != 0 {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if bu == 0 {
		B = e
		C = n
		D = g
		E = b + 16
		goto d
	}
h:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ao = 0
	k = ao
	v = base.B2i32(bv&1 == ao)
	goto v
w:
	if v != 0 {
		l = k
		y = e
		z = v
		A = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if S == 0 {
		l = k
		y = e
		z = S
		A = g
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bx
	p = S
	q = d + 4
	goto x
y:
	m.StepsLeft = c - 1
	bz = Fn9383(m, p, w, q)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bA = m.G1
	if bA == ap {
		H = j
		I = k
		J = w
		K = p
		L = q
		N = ap
		goto a
	}
	x = bz
	goto z
A:
	if x == 0 {
		l = k
		y = x
		z = p
		A = q
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = bC
	goto B
C:
	ar = l
	goto D
E:
	as = l
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	F = at
	goto H
I:
	if F != 0 {
		X = F
		goto O
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bG != 1 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bH&1 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if au != 0 {
		U = au
		goto j
	}
i:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&31 != 26 {
		goto b
	}
	if T&127002 == 53274 {
		goto b
	}
	if T&131072 != 0 {
		goto am
	}
	av = 1610612736
an:
	G = av
ao:
	if G&67108864 != 0 {
		U = G
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[105]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+G&524287*20+16))))
	bK = base.B2i32(aw == 0)
	if aw == 0 {
		goto e
	}
	U = bK
j:
	V = U
	goto J
b:
	bI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = bI
	goto ao
am:
	av = 1879048193
	goto an
K:
	m.StepsLeft = c - 1
	bM = Fn10630(m, b)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		H = j
		I = V
		J = B
		K = C
		L = D
		N = 2
		goto a
	}
	W = bM
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	Y = d + 4
	goto Q
R:
	m.StepsLeft = c - 1
	Fn10653(m, X, 4960, Y, 0)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		H = Y
		I = X
		J = B
		K = C
		L = D
		N = 3
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	goto e
U:
	m.G0 = d + 16
	goto V
}
func Fn11005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bM, bN, bO, bP, bQ, h, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var c, d, e, T, aK, U, g, aL, f, b0, b1, b2, b3, b4, b5, b6 int32
	var i, b7, b8, aM, V, E, b9, aN, W, aO, n, j, ca, aP, ak, cb int32
	var aQ, cc, cd, al, ce, cf, cg, ch, ci, am, cj, ck, cl, F, aR, aS int32
	var cm, cn, co, cp, cq, cr, cs, an, ct, cu, ao, cv, cw, cx, cy, X int32
	var ap, cz, aT, cA, cB, aq, cC, cD, aU, cE, cF, aV, aW, cG, cH, cI int32
	var cJ, cK, cL, ar, cM, cN, cO, aX, cP, cQ, cR, as, aY, cS, aZ, cT int32
	var a0, Y, cU, a1, cV, cW, cX, cY, cZ, a2, c0, c1, at, au, c2, c3 int32
	var c4, c5, c6, c7, c8, av, c9, da, z, db, a3, dc, dd, aw, de, a4 int32
	var df, dg, a5, dh, a6, a7, di, a8, a9, dj, dk, dl, dm, dn, do, ba int32
	var dp, dq, dr, bb, ds, Z, dt, du, aa, dv, dw, dx, dy, dz, G, dA int32
	var dB, dC, dD, dE, H, A, bc, bd, ax, dF, dG, dH, dI, dJ, dK, dL int32
	var ab, dM, dN, be, dO, dP, ay, o, dQ, ac, dR, bf, dS, dT, ad, dU int32
	var dV, ae, dW, dX, bg, dY, az, dZ, d0, d1, aA, aB, aC, d2, bh, d3 int32
	var d4, d5, aD, aE, aF, aG, aH, d6, d7, d8, d9, ea, eb, I, ec, ed int32
	var ee, ef, eg, B, eh, ei, af, ej, bi, ek, el, em, en, eo, ep, eq int32
	var p, er, es, et, eu, ev, ew, ex, bj, ey, bk, ez, eA, eB, bl, eC int32
	var eD, bm, bn, eE, eF, eG, eH, eI, eJ, bo, eK, eL, eM, eN, eO, bp int32
	var eP, k, eQ, eR, bq, br, bs, J, ag, K, C, bt, eS, bu, eT, eU int32
	var bv, eV, L, eW, eX, eY, D, N, O, P, Q, R, S, eZ, e0, e1 int32
	var bw, ah, bx, by, bz, bA, bB, e2, e3, bC, aI, bD, bE, bF, bG, bH int32
	var bI, aJ, ai, bJ, e4, e5, aj, e6, e7, e8, bK, e9, q, r, s, t int32
	var u, v, w, x, fa, fb, fc, fd, fe, ff, l, fg, fh, fi int32
	var bL int64
	_ = d3
	y = 0
	bM = m.G1
	if bM == 2 {
		goto o
	}
	c = l0
	d = l1
	e = l2
	T = l3
	aK = y
	U = y
	g = y
	aL = y
	f = y
p:
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	i = y
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	V = aK
	E = aL
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	n = V
	j = U
v:
	ca = m.G1
	if n != 0 {
		goto w
	}
	aP = 1
x:
	ak = 0
	cb = m.G1
	if base.B2i32(cb == ak)|base.B2i32(i == ak) != 0 {
		goto y
	}
	aQ = ak
z:
	if aQ != 0 {
		goto A
	}
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	Y = c
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	Z = Y
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	eg = m.G1
	if eg == 0 {
		goto b
	}
	B = Z
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	af = n
O:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	k = g
Q:
	eQ = m.G1
	if eQ == 0 {
		goto R
	}
	br = d
	bs = e
	J = af
	ag = f
S:
	K = br
	C = bs
	bt = j
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto U
	}
	L = bt
V:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	eY = m.G1
	if eY == 0 {
		goto Y
	}
	D = B
	N = K
	O = C
	P = J
	Q = L
	R = k
	S = ag
c:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	e1 = m.G1
	if e1 == 0 {
		goto ab
	}
	bw = D
	ah = N
	bx = O
	by = P
	bz = Q
	bA = R
	bB = S
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
	bC = by
ae:
	aI = bw
	bD = ah
	bE = bx
	bF = bC
	bG = bz
	bH = bA
	bI = bB
af:
	aJ = bD
	ai = bE
	bJ = bF
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto ah
	}
	aj = bJ
ai:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
ak:
	e8 = m.G1
	if e8 == 0 {
		goto al
	}
b:
	e9 = m.G1
	if e9 == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 36
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bR
	d = bZ
	e = bS
	T = bT
	aK = bU
	U = bV
	g = bW
	aL = bX
	f = bY
	goto p
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = x
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = w
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 36
	m.StepsLeft = b
	return
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto r
s:
	b8 = m.G0
	aM = b8 - 16
	m.G0 = aM
	V = base.B2i32(c == 0)
	E = aM
	goto t
u:
	if V != 0 {
		D = c
		N = d
		O = e
		P = V
		Q = U
		R = g
		S = f
		goto c
	}
	aN = c & 3
	if aN != 0 {
		D = c
		N = d
		O = e
		P = aN
		Q = U
		R = g
		S = f
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = W & 2048
	if aO != 0 {
		D = c
		N = d
		O = e
		P = aO
		Q = W
		R = g
		S = f
		goto c
	}
	n = base.B2i32(W&16415 != 16389)
	j = W
	goto v
w:
	aP = ca
	goto x
y:
	aQ = aP
	goto z
A:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = c
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = 0
		goto a
	}
	goto B
C:
	al = 0
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	F = c
	aR = al
	aS = al
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	an = al
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	X = aR
	ap = aS
at:
	cz = m.G1
	aT = 0
	if base.B2i32(cz == aT)|base.B2i32(an == aT) != 0 {
		goto au
	}
	aq = F
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
ax:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
az:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
e:
	aX = 1
	cP = m.G1
	if cP == aX {
		q = c
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = aX
		goto a
	}
	goto D
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	ck = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = cj
	aR = cl
	aS = ck
	goto ap
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aW
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ap
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	goto e
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	an = cs
	goto ar
as:
	cu = m.G0
	ao = cu - 16
	m.G0 = ao
	bL = *(*int64)(unsafe.Add(a, uint32(F+80)))
	if bL == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	cx = Fn4361(m, bL)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		goto g
	}
h:
	m.G0 = ao + 16
	goto e
g:
	cy = *(*int32)(unsafe.Add(a, _consts[106]))
	X = ao
	ap = cy
	goto at
aB:
	cv = *(*int32)(unsafe.Add(a, _consts[32]))
	if cv != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cw = Fn8329(m)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto h
	}
	goto g
au:
	m.StepsLeft = b - 1
	cA = Fn4364(m, F)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aV = F
		aW = 0
		goto f
	}
	aq = cA
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(X))) = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5036(m, ap, 25209776, X)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cE = m.G1
	if cE == aU {
		aV = aq
		aW = aU
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	switch d {
	case 0:
	case 1:
		B = c
		goto M
	default:
		bw = c
		ah = d
		bx = e
		by = n
		bz = j
		bA = g
		bB = f
		goto ac
	}
	cR = m.G0
	as = cR - 16
	m.G0 = as
	m.StepsLeft = b - 1
	aY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	cS = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	aZ = Fn10805(m, cS)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto aC
	}
	a0 = 0
aD:
	m.G0 = as + 16
	Y = a0
	goto F
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	a0 = cT
	goto aD
G:
	a1 = 0
	cV = m.G1
	if cV == 2 {
		goto aE
	}
	at = Y
	au = a1
aF:
	c2 = m.G1
	if c2 == 2 {
		goto aG
	}
	av = a1
aH:
	c9 = m.G1
	if c9 == 0 {
		goto aI
	}
	z = at
aJ:
	db = m.G1
	a3 = 0
	if base.B2i32(db == a3)|base.B2i32(av == a3) != 0 {
		goto aK
	}
	aw = au
aL:
	de = m.G1
	if aw != 0 {
		goto aM
	}
	a4 = 1
aN:
	if a4 != 0 {
		goto aO
	}
	a7 = z
aP:
	di = m.G1
	if di == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ds = m.G1
	if ds == 1 {
		q = Y
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = 2
		goto a
	}
	Z = bb
	goto H
aE:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	at = c0
	au = c1
	goto aF
j:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = a9
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = z
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	bb = 0
	goto i
aG:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	av = c8
	goto aH
aI:
	m.StepsLeft = b - 1
	da = Fn9933(m, at)
	a = m.M
	b = m.StepsLeft
	z = da
	goto aJ
aK:
	m.StepsLeft = b - 1
	dc = Fn9655(m, z)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		a8 = au
		a9 = 0
		goto j
	}
	aw = dc
	goto aL
aM:
	a4 = de
	goto aN
aO:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(av == 1) != 0 {
		goto aR
	}
	a6 = z
aS:
	a7 = a6
	goto aP
aR:
	m.StepsLeft = b - 1
	dg = Fn9640(m, z)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dh = m.G1
	if dh == a5 {
		a8 = aw
		a9 = a5
		goto j
	}
	a6 = dg
	goto aS
aQ:
	bb = a7
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	goto J
K:
	aa = 0
	dv = m.G1
	if dv == 2 {
		goto aT
	}
	H = 25288906
	A = E
	bc = aa
	bd = aa
	ax = aa
aU:
	dF = m.G1
	if dF == 2 {
		goto aV
	}
	ab = aa
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
	ay = bc
	o = bd
aY:
	dQ = m.G1
	if dQ == 0 {
		goto aZ
	}
	ac = ay
a0:
	dR = m.G1
	bf = 0
	if base.B2i32(dR == bf)|base.B2i32(ab == bf) != 0 {
		goto a1
	}
	ad = ac
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
	ae = ax
a4:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(ab == 1) != 0 {
		goto a5
	}
	az = A
a6:
	dZ = m.G1
	if dZ == 0 {
		goto a7
	}
	aA = H
	aB = az
	aC = ad
a8:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ab == 2) != 0 {
		goto a9
	}
k:
	d5 = m.G1
	if d5 == 0 {
		goto ba
	}
l:
	ef = m.G1
	if ef == 1 {
		q = Z
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = 3
		goto a
	}
	goto L
aT:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = dA
	A = dE
	bc = dB
	bd = dC
	ax = dD
	goto aU
d:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aH
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aG
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	goto l
aV:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ab = dL
	goto aW
aX:
	dN = m.G0
	be = dN - 16
	m.G0 = be
	m.StepsLeft = b - 1
	dO = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ay = base.B2i32(dP&-3 == 0)
	o = be
	goto aY
aZ:
	if ay != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	ac = o + 8
	goto a0
a1:
	m.StepsLeft = b - 1
	dS = Fn11098(m, ac)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		aD = H
		aE = A
		aF = ac
		aG = ax
		aH = 0
		goto d
	}
	ad = dS
	goto a2
a3:
	dV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = dV
	goto a4
a5:
	m.StepsLeft = b - 1
	dX = Fn5044(m, 0, ad, ae, H, A)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dY = m.G1
	if dY == bg {
		aD = H
		aE = A
		aF = ad
		aG = ae
		aH = bg
		goto d
	}
	az = dX
	goto a6
a7:
	d0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	d1 = *(*int32)(unsafe.Add(a, _consts[16]))
	aA = d0
	aB = d1
	aC = o + 12
	goto a8
a9:
	bh = 1
	m.StepsLeft = b - 1
	d3 = Fn10953(m, aA, aB, bh, aC)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bh {
		aD = aA
		aE = aB
		aF = aC
		aG = ae
		aH = 2
		goto d
	}
	goto k
ba:
	m.G0 = o + 16
	goto l
N:
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	af = ei
	goto O
P:
	bi = 0
	ek = m.G1
	if ek == 2 {
		goto bb
	}
	p = af
bc:
	er = m.G1
	if er == 2 {
		goto bd
	}
	bj = bi
be:
	ey = m.G1
	if ey != 0 {
		goto bf
	}
	bk = base.B2i32(p == 0)
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
bi:
	eB = m.G1
	bl = 0
	if base.B2i32(eB == bl)|base.B2i32(bj == bl) != 0 {
		goto bj
	}
	bm = p
bk:
	bn = bm
bl:
	eE = m.G1
	if eE == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G1
	if eP == 1 {
		q = B
		r = d
		s = e
		t = af
		u = j
		v = g
		w = f
		x = 4
		goto a
	}
	k = bp
	goto Q
bb:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	p = eq
	goto bc
bn:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bo
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + bo
	bp = 0
	goto m
bd:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bj = ex
	goto be
bf:
	bk = bi
	goto bg
bh:
	if bk != 0 {
		goto n
	}
	if p&3 != 0 {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if eA&31 == 7 {
		bn = p
		goto bl
	}
n:
	goto bi
bj:
	m.StepsLeft = b - 1
	eC = Fn7625(m, p, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bn
	}
	bm = eC
	goto bk
bm:
	bp = bn
	goto m
R:
	eR = base.B2i32(k == 2)
	if k == 2 {
		aI = B
		bD = d
		bE = e
		bF = eR
		bG = j
		bH = k
		bI = f
		goto af
	}
	bq = 0
	br = bq
	bs = bq
	J = k + 12
	ag = k + 20
	goto S
U:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if bu&8192 == 0 {
		goto bo
	}
	if uint32(int32(uint32(bu)>>15)&127) <= uint32(C) {
		goto b
	}
	bv = J
bp:
	eV = *(*int32)(unsafe.Add(a, uint32(K+bv)))
	L = eV
	goto V
bo:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if eT <= C {
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = eU
	goto bp
W:
	m.StepsLeft = b - 1
	Fn11368(m, B, L, T)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		q = B
		r = K
		s = C
		t = J
		u = L
		v = k
		w = ag
		x = 5
		goto a
	}
	goto X
Y:
	K = K + 4
	C = C + 1
	bt = L
	goto T
Z:
	m.StepsLeft = b - 1
	Fn5180(m, D)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		q = D
		r = N
		s = O
		t = P
		u = Q
		v = R
		w = S
		x = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	e3 = base.B2i32(ah <= 0)
	if ah <= 0 {
		goto b
	}
	bC = e3
	goto ae
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = e5
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn11368(m, aI, aj, T)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		q = aI
		r = aJ
		s = ai
		t = aj
		u = bG
		v = bH
		w = bI
		x = 7
		goto a
	}
	goto ak
al:
	bK = aJ - 1
	if bK != 0 {
		aJ = bK
		ai = ai + 4
		bJ = aj
		goto ag
	}
	goto b
am:
	m.G0 = E + 16
	goto an
}
func Fn11239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, f int32
	var l, n, aJ, aK, ae, aL, aM, bE, bF, bG, bH, bI, bJ, bK, g, bL int32
	var bM, aN, bN, bO, bP, h, c, J, K, bQ, bR, L, bS, aO, bT, bU int32
	var af, bV, aP, aQ, bW, aR, aS, aT, aU, N, ag, o, bX, bY, aV, bZ int32
	var ah, b0, aW, aX, b1, b2, aY, b3, aZ, a0, z, ai, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, O, cc, cd, ce, cf, cg, ch, ci, a1, cj, ck, P int32
	var cl, a2, cm, cn, a3, co, cp, cq, cr, cs, ct, a4, cu, cv, cw, cx int32
	var cy, aj, cz, d, cA, cB, A, cC, ak, cD, cE, cF, cG, cH, a5, cI int32
	var cJ, w, a6, cK, cL, cM, cN, cO, cP, cQ, a7, cR, cS, al, cT, Q int32
	var cU, cV, am, a8, a9, cW, ba, cX, cY, bb, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, bc, c9, da, db, R, dc, B, dd, de, df, C, dg int32
	var S, dh, di, dj, bd, T, dk, U, dl, dm, dn, do, dp, D, dq, dr int32
	var ds, dt, du, E, x, be, bf, an, dv, dw, dx, dy, dz, dA, dB, V int32
	var dC, dD, bg, dE, dF, ao, i, dG, W, dH, bh, dI, dJ, X, dK, dL int32
	var Y, dM, dN, bi, dO, ap, dP, dQ, dR, aq, ar, as, dS, bj, dT, dU int32
	var dV, at, au, av, aw, ax, dW, dX, dY, dZ, d0, d1, F, d2, d3, d4 int32
	var d5, d6, bk, d7, d8, Z, d9, ea, eb, ec, ed, G, ee, ef, eg, eh int32
	var ei, H, y, bl, bm, ay, ej, ek, el, em, en, eo, ep, aa, eq, er int32
	var bn, es, et, az, j, eu, ab, ev, bo, ew, ex, ac, ey, ez, ad, eA int32
	var eB, bp, eC, aA, eD, eE, eF, aB, aC, aD, eG, bq, eH, eI, eJ, aE int32
	var aF, aG, aH, aI, eK, eL, eM, eN, eO, eP, I, eQ, eR, eS, eT, eU int32
	var p, q, r, s, t, u, eV, eW, eX, eY, eZ, e0, k, e1, e2, e3 int32
	var e4 int64
	_, _ = dT, eH
	v = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	f = l0
	l = l1
	n = l2
	aJ = v
	aK = v
	ae = v
	aL = v
	aM = v
m:
	bE = m.G1
	if bE == 2 {
		goto n
	}
	g = v
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	h = aJ
	c = aK
	J = aL
	K = aM
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	L = ae
s:
	bS = m.G1
	aO = 0
	if base.B2i32(bS == aO)|base.B2i32(g == aO) != 0 {
		goto t
	}
	af = L
u:
	bV = m.G1
	if af != 0 {
		goto v
	}
	aP = 1
w:
	if aP == 0 {
		goto b
	}
	aQ = af
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	N = n
	ag = h
	o = aQ
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ah = N
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	z = ah
	ai = ag
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	d = ai
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	A = f
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	B = l
J:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	C = z
L:
	dg = m.G1
	if dg != 0 {
		goto M
	}
	S = base.B2i32(d == 2)
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	T = S
P:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	d6 = m.G1
	if d6 == 0 {
		goto b
	}
	bk = T
S:
	d7 = m.G1
	if d7 == 0 {
		goto T
	}
U:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
b:
	eU = m.G1
	if eU == 0 {
		goto W
	}
X:
	m.StepsLeft = b
	return
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bw
	l = bD
	n = bx
	aJ = by
	aK = bz
	ae = bA
	aL = bB
	aM = bC
	goto m
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = u
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = K
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 32
	m.StepsLeft = b
	return
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto o
p:
	bM = m.G0
	aN = bM - 32
	m.G0 = aN
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	bO = *(*int32)(unsafe.Add(a, _consts[107]))
	bP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	h = bP
	c = aN
	J = bN + 692
	K = base.B2i32(int32(uint32(bO)>>4)&1 == 0)
	goto q
r:
	if K != 0 {
		aQ = ae
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h+32)))
	L = bR
	goto s
t:
	m.StepsLeft = b - 1
	bT = Fn9430(m, J, L)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = f
		q = l
		r = n
		s = h
		t = L
		u = 0
		goto a
	}
	af = bT
	goto u
v:
	aP = bV
	goto w
y:
	aR = 24
	aS = n&-16777216 ^ h<<(uint(aR)%32)
	aT = 8
	aU = int32(uint32(h) >> (uint(aR) % 32))
	N = aS | ((h<<(uint(aT)%32)^n)&16711680 | ((int32(uint32(h)>>(uint(aT)%32))^n)&65280 | (aU ^ n&255)))
	ag = aU
	o = aS
	goto z
A:
	m.StepsLeft = b - 1
	bY = Fn9432(m, J, N)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bZ = m.G1
	if bZ == aV {
		p = f
		q = l
		r = N
		s = ag
		t = o
		u = aV
		goto a
	}
	ah = bY
	goto B
C:
	if ah != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	if aW != 0 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	b1 = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	aY = b2
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(aY+312)))
	aZ = base.B2i32(b3&-3 == 0)
	a0 = aZ & (K ^ -1)
	if a0 != 0 {
		goto b
	}
	z = a0
	ai = aZ
	goto D
Y:
	aY = aW
	goto Z
E:
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	O = f
ab:
	cc = m.G1
	if cc == 2 {
		goto ac
	}
	a1 = 0
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	P = O
af:
	cl = m.G1
	a2 = 0
	if base.B2i32(cl == a2)|base.B2i32(a1 == a2) != 0 {
		goto ag
	}
	a3 = P
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = m.G1
	if cz == 1 {
		p = f
		q = l
		r = z
		s = ai
		t = o
		u = 2
		goto a
	}
	d = aj
	goto F
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	O = cb
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + a4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = P
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + a4
	aj = 0
	goto c
ac:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	a1 = ci
	goto ad
ae:
	if O != 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(O+8)))
		P = ck
		goto af
	}
	aj = 2
	goto c
ag:
	m.StepsLeft = b - 1
	cm = Fn8098(m, P)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aj
	}
	a3 = cm
	goto ah
ai:
	aj = a3
	goto c
G:
	cB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = cB
	goto H
I:
	ak = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	w = l
	a6 = ak
al:
	cK = m.G1
	if cK == 2 {
		goto am
	}
	a7 = ak
an:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto ao
	}
	al = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(al+86))))
	if cT&32 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(al+108)))
	if Q == 0 {
		goto g
	}
	if w != Q {
		goto ap
	}
g:
	cU = *(*int32)(unsafe.Add(a, uint32(al+32)))
	R = cU
d:
	dc = m.G1
	if dc == 1 {
		p = A
		q = l
		r = z
		s = d
		t = o
		u = 3
		goto a
	}
	B = R
	goto J
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a5)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	w = cI
	a6 = cJ
	goto al
aq:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = w
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = am
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	R = 0
	goto d
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a7 = cQ
	goto an
ao:
	am = a6
	a8 = ak
ar:
	if a8 != 0 {
		goto as
	}
	a9 = 1
at:
	if a9 != 0 {
		goto au
	}
av:
	c0 = m.G1
	if c0 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cV = *(*int32)(unsafe.Add(a, _consts[108]))
	am = Q
	a8 = base.B2i32(cV != Q)
	goto ar
as:
	a9 = cR
	goto at
au:
	cW = m.G1
	ba = 0
	if base.B2i32(cW == ba)|base.B2i32(a7 == ba) != 0 {
		goto ax
	}
	bb = w
ay:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
	goto av
ax:
	m.StepsLeft = b - 1
	cX = Fn7113(m, w)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aq
	}
	bb = cX
	goto ay
az:
	R = bb
	goto d
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+32)))
	R = c2
	goto d
K:
	m.StepsLeft = b - 1
	de = Fn11378(m, A, B)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		p = A
		q = B
		r = z
		s = d
		t = o
		u = 4
		goto a
	}
	C = de
	goto L
M:
	S = A
	goto N
O:
	if S != 0 {
		bk = S
		goto S
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if di&32 != 0 {
		goto aA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bd = dj
aB:
	e4 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	T = c + 16
	goto P
aA:
	bd = d + 12
	goto aB
Q:
	U = 0
	dl = m.G1
	if dl == 2 {
		goto aC
	}
	E = 25289289
	x = T
	be = U
	bf = U
	an = U
aD:
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	V = U
aF:
	dC = m.G1
	if dC == 0 {
		goto aG
	}
	ao = be
	i = bf
aH:
	dG = m.G1
	if dG == 0 {
		goto aI
	}
	W = ao
aJ:
	dH = m.G1
	bh = 0
	if base.B2i32(dH == bh)|base.B2i32(V == bh) != 0 {
		goto aK
	}
	X = W
aL:
	dK = m.G1
	if dK == 0 {
		goto aM
	}
	Y = an
aN:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(V == 1) != 0 {
		goto aO
	}
	ap = x
aP:
	dP = m.G1
	if dP == 0 {
		goto aQ
	}
	aq = E
	ar = ap
	as = X
aR:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(V == 2) != 0 {
		goto aS
	}
h:
	dV = m.G1
	if dV == 0 {
		goto aT
	}
i:
	d5 = m.G1
	if d5 == 1 {
		p = T
		q = B
		r = C
		s = d
		t = o
		u = 5
		goto a
	}
	goto R
aC:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	du = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dq
	x = du
	be = dr
	bf = ds
	an = dt
	goto aD
e:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ax
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aw
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	goto i
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	V = dB
	goto aF
aG:
	dD = m.G0
	bg = dD - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	dE = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ao = base.B2i32(dF == 2)
	i = bg
	goto aH
aI:
	if ao != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	W = i + 8
	goto aJ
aK:
	m.StepsLeft = b - 1
	dI = Fn11098(m, W)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		at = E
		au = x
		av = W
		aw = an
		ax = 0
		goto e
	}
	X = dI
	goto aL
aM:
	dL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = dL
	goto aN
aO:
	m.StepsLeft = b - 1
	dN = Fn5044(m, 0, X, Y, E, x)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dO = m.G1
	if dO == bi {
		at = E
		au = x
		av = X
		aw = Y
		ax = bi
		goto e
	}
	ap = dN
	goto aP
aQ:
	dQ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	dR = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = dQ
	ar = dR
	as = i + 12
	goto aR
aS:
	bj = 1
	m.StepsLeft = b - 1
	dT = Fn10953(m, aq, ar, bj, as)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bj {
		at = aq
		au = ar
		av = as
		aw = Y
		ax = 2
		goto e
	}
	goto h
aT:
	m.G0 = i + 16
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto U
V:
	Z = 0
	d9 = m.G1
	if d9 == 2 {
		goto aU
	}
	H = 25244376
	y = c
	bl = Z
	bm = Z
	ay = Z
aV:
	ej = m.G1
	if ej == 2 {
		goto aW
	}
	aa = Z
aX:
	eq = m.G1
	if eq == 0 {
		goto aY
	}
	az = bl
	j = bm
aZ:
	eu = m.G1
	if eu == 0 {
		goto a0
	}
	ab = az
a1:
	ev = m.G1
	bo = 0
	if base.B2i32(ev == bo)|base.B2i32(aa == bo) != 0 {
		goto a2
	}
	ac = ab
a3:
	ey = m.G1
	if ey == 0 {
		goto a4
	}
	ad = ay
a5:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aa == 1) != 0 {
		goto a6
	}
	aA = y
a7:
	eD = m.G1
	if eD == 0 {
		goto a8
	}
	aB = H
	aC = aA
	aD = ac
a9:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aa == 2) != 0 {
		goto ba
	}
j:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
k:
	eT = m.G1
	if eT == 1 {
		p = bk
		q = B
		r = C
		s = d
		t = o
		u = 6
		goto a
	}
	goto b
aU:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	ef = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = ee
	y = ei
	bl = ef
	bm = eg
	ay = eh
	goto aV
f:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aI
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aH
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	goto k
aW:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aa = ep
	goto aX
aY:
	er = m.G0
	bn = er - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	es = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	az = base.B2i32(et == 2)
	j = bn
	goto aZ
a0:
	if az != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	ab = j + 8
	goto a1
a2:
	m.StepsLeft = b - 1
	ew = Fn11098(m, ab)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aE = H
		aF = y
		aG = ab
		aH = ay
		aI = 0
		goto f
	}
	ac = ew
	goto a3
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = ez
	goto a5
a6:
	m.StepsLeft = b - 1
	eB = Fn5044(m, 0, ac, ad, H, y)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eC = m.G1
	if eC == bp {
		aE = H
		aF = y
		aG = ac
		aH = ad
		aI = bp
		goto f
	}
	aA = eB
	goto a7
a8:
	eE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aA
	eF = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = eE
	aC = eF
	aD = j + 12
	goto a9
ba:
	bq = 1
	m.StepsLeft = b - 1
	eH = Fn10953(m, aB, aC, bq, aD)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == bq {
		aE = aB
		aF = aC
		aG = aD
		aH = ad
		aI = 2
		goto f
	}
	goto j
bb:
	m.G0 = j + 16
	goto k
W:
	m.G0 = c + 32
	goto X
}
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cp, cq, cr, cs, ct, s, cu, cv, cw, cx, cy, cz, cA, cB, j int32
	var e, t, r, L, ba, bb, bc, cC, cD, cE, cF, cG, cH, cI, g, cJ int32
	var cK, bd, f, N, at, cL, au, cM, be, O, av, cN, bf, P, cO, cP int32
	var cQ, cR, cS, B, cT, cU, cV, cW, cX, C, u, Q, bg, aw, cY, cZ int32
	var c0, c1, c2, c3, c4, ax, c5, c6, bh, c, c7, bi, c8, bj, ay, c9 int32
	var da, az, bk, db, R, dc, aA, bl, dd, de, aB, df, dg, bm, dh, aC int32
	var di, bn, bo, bp, bq, dj, br, bs, bt, dk, dl, dm, dn, do, dp, D int32
	var dq, dr, ds, bu, dt, h, du, S, dv, aD, E, dw, aE, bv, dx, dy int32
	var aF, bw, dz, dA, aG, bx, dB, dC, by, T, dD, aH, bz, bA, F, U int32
	var dE, bB, aI, dF, bC, bD, V, d, dG, W, dH, dI, dJ, dK, dL, X int32
	var dM, dN, dO, dP, aJ, bE, bF, bG, dQ, dR, dS, dT, dU, dV, dW, aK int32
	var dX, dY, aL, dZ, Y, Z, aM, aa, d0, bH, d1, d2, ab, d3, d4, bI int32
	var bJ, d5, d6, bK, d7, bL, bM, d8, bN, bO, d9, ea, eb, ec, ed, ee int32
	var ac, ef, eg, eh, bP, bQ, ei, aN, ej, ad, ek, ae, el, em, en, eo int32
	var ep, G, eq, er, es, et, eu, aO, af, bR, aP, bS, ev, ew, ex, ey int32
	var ez, eA, eB, aQ, eC, bT, aR, aS, aT, eD, bU, eE, eF, x, eG, bV int32
	var eH, eI, bW, aU, eJ, bX, eK, eL, bY, bZ, b0, eM, eN, eO, eP, eQ int32
	var eR, H, eS, eT, eU, b1, eV, i, eW, ag, eX, v, eY, b2, eZ, e0 int32
	var e1, e2, e3, ah, e4, e5, e6, e7, aV, aW, ai, b3, e8, e9, fa, fb int32
	var fc, fd, fe, b4, ff, fg, aX, aY, fh, b5, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, aj, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, b6 int32
	var fC, fD, ak, aZ, fE, fF, fG, fH, fI, fJ, fK, fL, b7, fM, fN, b8 int32
	var fO, fP, fQ, fR, fS, fT, fU, b9, fV, fW, fX, ca, fY, a0, fZ, I int32
	var f0, f1, f2, y, z, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, cb int32
	var gd, ge, al, a1, gf, gg, gh, gi, gj, gk, gl, gm, cc, gn, gp, cd int32
	var gq, gr, gs, gt, gu, gv, gw, ce, gx, gy, gz, cf, gA, am, gB, gC int32
	var gD, an, ao, gE, a2, gF, ap, a3, gG, cg, gH, gI, gJ, gK, gL, a4 int32
	var gM, gN, gO, a5, a6, ch, gP, gQ, gR, gS, gT, gU, gV, a7, gW, gX int32
	var J, gY, aq, ar, gZ, ci, g0, g1, cj, g2, as, g3, a8, g4, g5, ck int32
	var g6, cl, cm, g7, g8, g9, ha, hb, hc, a9, hd, he, hf, cn, hg, co int32
	var hh, A, hi, k, l, n, o, p, q, hj, hk, hl, hm, hn, ho, w int32
	var hp, hq, hr int32
	var hs int64
	_, _ = fi, f4
	K = 0
	cp = m.G1
	if cp == 2 {
		goto u
	}
	j = l0
	e = l1
	t = l2
	r = l3
	L = l4
	ba = K
	bb = K
	bc = K
v:
	cC = m.G1
	if cC == 2 {
		goto w
	}
	g = K
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	f = ba
	N = bb
	at = bc
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	O = N
	av = at
B:
	cN = m.G1
	bf = 0
	if base.B2i32(cN == bf)|base.B2i32(g == bf) != 0 {
		goto C
	}
	h = av
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	V = e
	d = O
F:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	aN = V
H:
	ej = m.G1
	if ej == 0 {
		goto I
	}
	ad = aN
J:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	i = ad
L:
	eW = m.G1
	if eW != 0 {
		goto M
	}
	ag = base.B2i32(d == 0)
N:
	eX = m.G1
	if eX == 0 {
		goto O
	}
	v = ag
P:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
R:
	fv = m.G1
	if fv|r == 0 {
		an = j
		ao = v
		goto d
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	a0 = j
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	I = a0
V:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	f2 = m.G1
	if f2 == 0 {
		an = I
		ao = v
		goto d
	}
	y = I
	z = v
Y:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	f6 = m.G1
	if f6|r == 0 {
		an = y
		ao = z
		goto d
	}
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	am = y
ac:
	gB = m.G1
	if gB == 0 {
		goto ad
	}
ae:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 8) != 0 {
		goto af
	}
ag:
	an = am
	ao = z
d:
	gE = m.G1
	if gE == 0 {
		goto ah
	}
	ap = an
	a3 = d
ai:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
	co = ap
ak:
	hh = m.G1
	if hh == 0 {
		goto al
	}
am:
	A = a3
b:
	hi = m.G1
	if hi == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 32
	ct = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = cu
	e = cB
	t = cv
	r = cw
	L = cx
	ba = cy
	bb = cz
	bc = cA
	goto v
a:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = q
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 32
	m.StepsLeft = b
	return 0
w:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	g = cI
	goto x
y:
	cK = m.G0
	bd = cK + -64
	m.G0 = bd
	f = bd
	N = 1
	at = base.B2i32(e == 0)
	goto z
A:
	if at != 0 {
		A = N
		goto b
	}
	if e&3 != 0 {
		A = N
		goto b
	}
	au = 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	be = cM & au
	if be != 0 {
		A = au
		goto b
	}
	O = au
	av = be
	goto B
C:
	P = 0
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	C = e
	u = r
	Q = P
	bg = P
	aw = P
ap:
	cY = m.G1
	if cY == 2 {
		goto aq
	}
	ax = P
ar:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	c = bg
at:
	c7 = m.G1
	if u != 0 {
		goto au
	}
	bi = 1
av:
	if bi != 0 {
		goto aw
	}
	R = C
ax:
	dc = m.G1
	if dc == 0 {
		goto ay
	}
	aB = aw
az:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ax == 1) != 0 {
		goto aA
	}
	aC = R
aB:
	di = m.G1
	if di != 0 {
		goto aC
	}
	if aC == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bn != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo == 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	hs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u+4))) = hs
f:
	if Q == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bn)
e:
	bp = base.B2i32(aC == 0)
aD:
	bq = bp
aE:
	dj = m.G1
	if dj == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G1
	if dt == 1 {
		k = j
		l = e
		n = t
		o = O
		p = av
		q = 0
		goto a
	}
	h = bu
	goto D
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 20
	cS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	cU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = cT
	u = cX
	Q = cU
	bg = cV
	aw = cW
	goto ap
h:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bt
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bs
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	bu = 0
	goto g
aq:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ax = c4
	goto ar
as:
	c6 = m.G0
	bh = c6 - 32
	m.G0 = bh
	c = bh
	goto at
au:
	bi = c7
	goto av
aw:
	c8 = m.G1
	bj = 0
	if base.B2i32(c8 == bj)|base.B2i32(ax == bj) != 0 {
		goto aG
	}
	az = C
aH:
	bk = 0
	db = m.G1
	if db == bk {
		bq = base.B2i32(az == bk)
		goto aE
	}
	R = az
	goto ax
aG:
	ay = 0
	m.StepsLeft = b - 1
	c9 = Fn8361(m, C, 3988, ay, ay)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		br = C
		bs = aw
		bt = ay
		goto h
	}
	az = c9
	goto aH
ay:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aA)
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(aA)
	bl = 12
	dd = *(*int32)(unsafe.Add(a, uint32(u+bl)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(u+17))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(de)
	aB = c + bl
	goto az
aA:
	m.StepsLeft = b - 1
	dg = Fn8361(m, R, 3988, aB, 0)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dh = m.G1
	if dh == bm {
		br = R
		bs = aB
		bt = bm
		goto h
	}
	aC = dg
	goto aB
aC:
	bp = u
	goto aD
aF:
	m.G0 = c + 32
	bu = bq
	goto g
E:
	if h != 0 {
		A = O
		goto b
	}
	S = 0
	dv = m.G0
	aD = dv - 16
	if 174 < uint32(t) {
		goto aI
	}
	E = t
aJ:
	if E == 0 {
		aH = S
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(dw) <= uint32(E) {
		aH = S
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	bv = aE + 20
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aE+16))))
	if dx&1 == 0 {
		goto aK
	}
	aF = bv
aL:
	bw = int32(uint32(E) >> 9)
	dz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dz) <= uint32(bw) {
		T = S
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(dA+bw<<2)))
	if aG == 0 {
		T = S
		goto j
	}
	bx = aG + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	if dB&1 == 0 {
		goto aM
	}
	by = bx
aN:
	T = by + E&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aD + 12
	if T == 0 {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aH = dD
i:
	bz = aH
aP:
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	F = e + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if U == 0 {
		goto aQ
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if dE&8220 != 0 {
		goto aR
	}
	bC = U
aS:
	bD = bC
aT:
	V = bD
	d = bz
	goto F
aI:
	E = int32(uint32(t) >> 4)
	goto aJ
aK:
	dy = *(*int32)(unsafe.Add(a, uint32(bv)))
	aF = dy
	goto aL
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dC
	goto aN
aO:
	bz = 0
	goto aP
k:
	switch e {
	case 0:
		F = 28506244
		goto c
	default:
	case 2:
		goto aU
	case 6:
		goto aV
	}
	if e&1 != 0 {
		goto aW
	}
	bA = 28507740
aX:
	F = bA
	goto c
aV:
	F = 28506240
	goto c
aU:
	F = 28506236
	goto c
aW:
	bA = 28506172
	goto aX
aQ:
	bD = 0
	goto aT
aR:
	bB = U
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if dF&8220 != 0 {
		bB = aI
		goto aY
	}
	bC = aI
	goto aS
G:
	W = 0
	dH = m.G1
	if dH == 2 {
		goto aZ
	}
	aJ = V
	bE = W
	bF = W
	bG = W
a0:
	dQ = m.G1
	if dQ == 2 {
		goto a1
	}
	aK = W
a2:
	dX = m.G1
	if dX == 0 {
		goto a3
	}
	Y = aJ
	Z = bE
	aM = bF
	aa = bG
a4:
	d0 = m.G1
	bH = 0
	if base.B2i32(d0 == bH)|base.B2i32(aK == bH) != 0 {
		goto a5
	}
	ab = Y
a6:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto a7
	}
	bI = base.B2i32(ab == 2)
a8:
	if bI != 0 {
		goto a9
	}
	bJ = 1
ba:
	if bJ != 0 {
		goto bb
	}
	bM = Z
bc:
	d8 = m.G1
	if d8 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bQ = 1
	ei = m.G1
	if ei == bQ {
		k = j
		l = V
		n = t
		o = d
		p = h
		q = bQ
		goto a
	}
	aN = bP
	goto H
aZ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aJ = dM
	bE = dO
	bF = dP
	bG = dN
	goto a0
m:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bO
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bN
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bP = 0
	goto l
a1:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aK = dW
	goto a2
a3:
	dY = m.G0
	aL = dY - 16
	m.G0 = aL
	m.StepsLeft = b - 1
	dZ = Fn7578(m, aJ)
	a = m.M
	b = m.StepsLeft
	Y = dZ
	Z = 2
	aM = aL
	aa = aL + 15
	goto a4
a5:
	m.StepsLeft = b - 1
	d1 = Fn10559(m, Y, aa, 4920)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bN = Y
		bO = 0
		goto m
	}
	ab = d1
	goto a6
a7:
	bI = aa
	goto a8
a9:
	bJ = d3
	goto ba
bb:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aK == 1) != 0 {
		goto be
	}
	bL = Z
bf:
	bM = bL
	goto bc
be:
	m.StepsLeft = b - 1
	d6 = Fn9513(m, ab)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d7 = m.G1
	if d7 == bK {
		bN = ab
		bO = bK
		goto m
	}
	bL = d6
	goto bf
bd:
	m.G0 = aM + 16
	bP = bM
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aN
	ad = f + 48
	goto J
K:
	ae = 0
	el = m.G1
	if el == 2 {
		goto bg
	}
	aO = 25377810
	af = ad
	bR = ae
	aP = ae
	bS = ae
bh:
	ev = m.G1
	if ev == 2 {
		goto bi
	}
	aQ = ae
bj:
	eC = m.G1
	if eC == 0 {
		goto bk
	}
	aS = bR
	aT = bS
bl:
	eD = m.G1
	bU = 0
	if base.B2i32(eD == bU)|base.B2i32(aQ == bU) != 0 {
		goto bm
	}
	x = aS
bn:
	eG = m.G1
	if eG == 0 {
		goto bo
	}
	aU = aP
bp:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aQ == 1) != 0 {
		goto bq
	}
br:
	eL = m.G1
	if eL == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eV = m.G1
	if eV == 1 {
		k = j
		l = ad
		n = t
		o = d
		p = h
		q = 2
		goto a
	}
	i = b1
	goto L
bg:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(G)))
	er = *(*int32)(unsafe.Add(a, uint32(G)+8))
	es = *(*int32)(unsafe.Add(a, uint32(G)+12))
	et = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aO = eq
	af = eu
	bR = er
	aP = es
	bS = et
	goto bh
o:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = b0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aO
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aT
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 20
	b1 = 0
	goto n
bi:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aQ = eB
	goto bj
bk:
	bT = m.G0
	aR = bT - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = af
	aS = bT
	aT = aR
	goto bl
bm:
	m.StepsLeft = b - 1
	eE = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bY = aS
		bZ = aP
		b0 = 0
		goto o
	}
	x = eE
	goto bn
bo:
	bV = x + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if eH&32 != 0 {
		goto bt
	}
	bW = bV
bu:
	aU = bW
	goto bp
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eI
	goto bu
bq:
	m.StepsLeft = b - 1
	Fn9362(m, x, aU, aO, af)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eK = m.G1
	if eK == bX {
		bY = x
		bZ = aU
		b0 = bX
		goto o
	}
	goto br
bs:
	m.G0 = aT + 16
	b1 = x
	goto n
M:
	ag = t
	goto N
O:
	if ag != 0 {
		y = j
		z = ag
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	v = f + 32
	goto P
Q:
	b2 = 0
	eZ = m.G1
	if eZ == 2 {
		goto bv
	}
	aV = i
	aW = 25370926
	ai = v
	b3 = b2
bw:
	e8 = m.G1
	if e8 == 2 {
		goto bx
	}
	b4 = b2
by:
	ff = m.G1
	if ff == 0 {
		goto bz
	}
	aY = b3
bA:
	fh = m.G1
	b5 = 0
	if base.B2i32(fh == b5)|base.B2i32(b4 == b5) != 0 {
		goto bB
	}
bC:
	fk = m.G1
	if fk == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fu = m.G1
	if fu == 1 {
		k = j
		l = i
		n = v
		o = d
		p = h
		q = 3
		goto a
	}
	goto R
bv:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = e4
	aW = e5
	ai = e6
	b3 = e7
	goto bw
bE:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aY
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto p
bx:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	b4 = fe
	goto by
bz:
	fg = m.G0
	aX = fg - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ai
	aY = aX
	goto bA
bB:
	m.StepsLeft = b - 1
	fi = Fn9357(m, aV, aW, ai)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bE
	}
	goto bC
bD:
	m.G0 = aY + 16
	goto p
S:
	fx = m.G1
	if fx == 2 {
		goto bF
	}
	ak = j
	aZ = r
bG:
	fE = m.G1
	fF = m.G1
	if fF == 2 {
		goto bH
	}
	b7 = 0
bI:
	if base.B2i32(fE == 0)|base.B2i32(b7 == 0) != 0 {
		goto bJ
	}
	b8 = ak
bK:
	fO = m.G1
	if fO == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fY = m.G1
	if fY == 1 {
		k = j
		l = i
		n = v
		o = d
		p = h
		q = 4
		goto a
	}
	a0 = ca
	goto T
bF:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(b6)))
	fD = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ak = fC
	aZ = fD
	goto bG
bM:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aZ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	ca = 0
	goto q
bH:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b7 = fL
	goto bI
bJ:
	m.StepsLeft = b - 1
	fM = Fn8354(m, ak, aZ)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bM
	}
	b8 = fM
	goto bK
bL:
	ca = b8
	goto q
U:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	I = f + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn8358(m, r, 25385329, I)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		k = I
		l = i
		n = v
		o = d
		p = h
		q = 5
		goto a
	}
	goto X
Z:
	m.StepsLeft = b - 1
	f4 = Fn9518(m, i, 25271709, 17)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		k = y
		l = i
		n = z
		o = d
		p = h
		q = 6
		goto a
	}
	goto aa
ab:
	f8 = m.G1
	if f8 == 2 {
		goto bN
	}
	al = y
	a1 = r
bO:
	gf = m.G1
	gg = m.G1
	if gg == 2 {
		goto bP
	}
	cc = 0
bQ:
	if base.B2i32(gf == 0)|base.B2i32(cc == 0) != 0 {
		goto bR
	}
	cd = al
bS:
	gq = m.G1
	if gq == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gA = m.G1
	if gA == 1 {
		k = y
		l = i
		n = z
		o = d
		p = h
		q = 7
		goto a
	}
	am = cf
	goto ac
bN:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cb)))
	ge = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	al = gd
	a1 = ge
	goto bO
bU:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = al
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = a1
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cf = 0
	goto r
bP:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cc = gm
	goto bQ
bR:
	m.StepsLeft = b - 1
	gn = Fn8354(m, al, a1)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto bU
	}
	cd = gn
	goto bS
bT:
	cf = cd
	goto r
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8358(m, r, 25385286, f)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = am
		l = i
		n = z
		o = d
		p = h
		q = 8
		goto a
	}
	goto ag
ah:
	a2 = 0
	if L == a2 {
		A = a2
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, _consts[106]))
	ap = gF
	a3 = a2
	goto ai
aj:
	cg = 0
	gH = m.G1
	if gH == 2 {
		goto bV
	}
	a5 = ap
	a6 = i
	ch = cg
bW:
	gP = m.G1
	if gP == 2 {
		goto bX
	}
	a7 = cg
bY:
	gW = m.G1
	if gW == 0 {
		goto bZ
	}
	aq = a6
	ar = ch
b0:
	gZ = m.G1
	ci = 0
	if base.B2i32(gZ == ci)|base.B2i32(a7 == ci) != 0 {
		goto b1
	}
	cj = aq
b2:
	g2 = m.G1
	if g2 != 0 {
		goto b3
	}
	as = ar + 8
b4:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(a7 == 1) != 0 {
		goto b5
	}
	ck = as
b6:
	g6 = m.G1
	if g6 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hg = m.G1
	if hg == 1 {
		k = ap
		l = i
		n = ao
		o = a3
		p = h
		q = 9
		goto a
	}
	co = cn
	goto ak
bV:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(a4)))
	gN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = gM
	a6 = gO
	ch = gN
	goto bW
t:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = cm
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a5
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ar
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	cn = 0
	goto s
bX:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	a7 = gV
	goto bY
bZ:
	gX = m.G0
	J = gX - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a6
	m.StepsLeft = b - 1
	gY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gY
	aq = J + 8
	ar = J
	goto b0
b1:
	m.StepsLeft = b - 1
	g0 = Fn9568(m, aq)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		cl = aq
		cm = 0
		goto t
	}
	cj = g0
	goto b2
b3:
	as = cj
	goto b4
b5:
	a8 = 1
	m.StepsLeft = b - 1
	g4 = Fn7613(m, a8, as, a5)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == a8 {
		cl = as
		cm = a8
		goto t
	}
	ck = g4
	goto b6
b7:
	m.G0 = ar + 16
	cn = ck
	goto s
al:
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	goto am
an:
	m.G0 = f - -64
	m.StepsLeft = b
	return A
}
func Fn11463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var r, i, ak, al, am, an, ao, ap, aq, bv, bw, bx, by, bz, bA, bB int32
	var n, bC, bD, d, j, N, ar, bE, as, at, bF, au, av, aw, ax, ay int32
	var az, aA, bG, aB, bH, O, c, k, P, o, F, l, G, bI, aC, bJ int32
	var bK, h, bL, bM, aD, bN, bO, bP, bQ, bR, aE, bS, bT, H, aF, bU int32
	var bV, Q, bW, bX, bY, bZ, b0, b1, b2, b3, aG, b4, b5, aH, b6, b7 int32
	var b8, b9, ca, cb, cc, aI, cd, ce, cf, aJ, aK, cg, p, ch, s, ci int32
	var cj, t, ck, u, cl, cm, cn, co, cp, I, cq, cr, cs, ct, v, aL int32
	var aM, aN, cu, cv, cw, cx, cy, cz, cA, aO, cB, cC, aP, aQ, aR, aS int32
	var cD, aT, aU, aV, cE, cF, cG, R, aW, S, T, U, aX, aY, V, cH int32
	var aZ, cI, cJ, cK, cL, cM, cN, cO, cP, J, cQ, cR, cS, a0, cT, W int32
	var cU, cV, K, X, cW, a1, Y, cX, cY, cZ, Z, c0, c1, c2, a2, a3 int32
	var a4, a5, q, aa, ab, ac, c3, c4, ad, c5, a6, ae, af, a7, c6, w int32
	var c7, c8, L, c9, da, a8, a9, db, ag, dc, ah, ba, dd, bb, de, df int32
	var dg, dh, di, dj, dk, dl, ai, dm, dn, do, dp, dq, dr, ds, bc, dt int32
	var bd, du, aj, dv, be, bf, dw, dx, dy, dz, dA, dB, dC, bg, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, x, y, z, A, B, C, D, E, dM int32
	var dN, dO, dP, dQ, dR, f, dS, dT, dU int32
	g = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	r = l0
	i = l1
	ak = g
	al = g
	am = g
	an = g
	ao = g
	ap = g
	aq = g
g:
	bv = m.G1
	if bv == 2 {
		goto h
	}
	n = g
i:
	bC = m.G1
	if bC == 0 {
		goto j
	}
	c = ak
	k = al
	P = am
	o = an
	F = ao
	l = ap
	G = aq
k:
	bI = m.G1
	aC = 0
	if base.B2i32(bI == aC)|base.B2i32(n == aC) != 0 {
		goto l
	}
	h = P
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	p = F
q:
	ch = m.G1
	if ch != 0 {
		goto r
	}
	s = base.B2i32(p == 0)
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	t = r
u:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	W = o
w:
	cU = m.G1
	if cU == 0 {
		goto x
	}
	K = t
	X = W
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	Y = h
A:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
	Z = K
C:
	c0 = m.G1
	if c0 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Z
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = c1
	a3 = c2
	a4 = k
E:
	a5 = Z
	q = a2
	aa = X
	ab = a3
	ac = a4
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	ah = a5
	ba = q
H:
	dd = m.G1
	if ah != 0 {
		goto I
	}
	bb = 1
J:
	if bb != 0 {
		goto K
	}
L:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 36
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bm
	i = bu
	ak = bn
	al = bo
	am = bp
	an = br
	ao = bq
	ap = bs
	aq = bt
	goto g
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = E
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	m.StepsLeft = b
	return 0
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = bB
	goto i
j:
	bD = m.G0
	d = bD - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	ar = j + 72
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bE == N {
		goto N
	}
O:
	as = j + 84
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at&1 != 0 {
		goto P
	}
	au = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	aw = 12
	ax = *(*int32)(unsafe.Add(a, uint32(j+aw)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(j+28)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+44)))
	bG = *(*int32)(unsafe.Add(a, uint32(ay+aw)))
	aB = base.B2i32(aA != bG)
	if aB == av {
		goto R
	}
	O = N
S:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	c = d
	k = j
	P = O
	o = 0
	F = aB
	l = ax
	G = aA
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(ar))) = d + 28
	goto O
P:
	bF = at & 254
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bF)
	au = 1
	goto Q
R:
	bH = *(*int32)(unsafe.Add(a, uint32(az+48)))
	O = bH
	goto S
l:
	m.StepsLeft = b - 1
	bJ = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		x = r
		y = i
		z = P
		A = o
		B = F
		C = l
		D = G
		E = 0
		goto a
	}
	h = bJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	goto o
p:
	aD = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	H = h
	aF = aD
U:
	bU = m.G0
	bV = m.G1
	if bV != 0 {
		goto V
	}
	Q = bU
W:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto X
	}
	aG = aD
Y:
	if base.B2i32(bW == 0)|base.B2i32(aG == 0) != 0 {
		goto Z
	}
	aH = H
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 1
	cg = m.G1
	if cg == aK {
		x = r
		y = i
		z = h
		A = o
		B = F
		C = l
		D = G
		E = aK
		goto a
	}
	p = aJ
	goto q
ac:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = H
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Q
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	aJ = 0
	goto d
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aE)))
	bT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	H = bS
	aF = bT
	goto U
V:
	Q = aF
	goto W
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aG = b3
	goto Y
Z:
	m.StepsLeft = b - 1
	b4 = Fn12360(m, H)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ac
	}
	aH = b4
	goto aa
ab:
	m.G0 = Q
	aJ = aH
	goto d
r:
	s = G
	goto s
t:
	if s != 0 {
		K = r
		X = o
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = cj
	goto u
v:
	u = 0
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	v = t
	aL = u
	aM = u
	aN = u
ae:
	cu = m.G1
	if cu == 2 {
		goto af
	}
	aO = u
ag:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto ah
	}
	aP = 12
	aQ = *(*int32)(unsafe.Add(a, uint32(v+aP)))
	aR = 16
	aS = aQ + aR
	cD = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+aR)))
	cE = *(*int32)(unsafe.Add(a, uint32(aV+44)))
	cF = *(*int32)(unsafe.Add(a, uint32(aU+aP)))
	if cE == cF {
		goto ai
	}
	R = aT
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	S = cD
	T = aW
	U = R
	aX = base.B2i32(R == aW)
ak:
	if aX != 0 {
		goto al
	}
	aY = 1
am:
	V = 0
	cH = m.G1
	if base.B2i32(cH == V)|base.B2i32(aO == V) != 0 {
		goto an
	}
	aZ = V
ao:
	if aZ != 0 {
		goto ap
	}
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		x = t
		y = i
		z = h
		A = o
		B = p
		C = l
		D = s
		E = 2
		goto a
	}
	W = a0
	goto w
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	cr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = cq
	aL = ct
	aM = cr
	aN = cs
	goto ae
as:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = S
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	a0 = 0
	goto e
af:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aO = cA
	goto ag
ah:
	S = aL
	T = aM
	U = aN
	aX = u
	goto ak
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(aV+48)))
	R = cG
	goto aj
al:
	aY = cB
	goto am
an:
	aZ = aY
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11444(m, v, T, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto as
	}
	goto aq
ar:
	a0 = S
	goto e
x:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = t
	q = h
	aa = W
	ab = l
	ac = cV
	goto F
z:
	a1 = k + 12
	*(*int32)(unsafe.Add(a, uint32(a1))) = c
	Y = a1
	goto A
B:
	m.StepsLeft = b - 1
	cY = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		x = K
		y = i
		z = Y
		A = X
		B = p
		C = l
		D = s
		E = 3
		goto a
	}
	Z = cY
	goto C
D:
	a2 = Y
	a3 = l
	a4 = i
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ab
	c4 = m.G0
	ad = c4 - 16
	m.G0 = ad
	if q == 0 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if c5 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn12692(m, q)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = ad + 16
	da = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if da != 0 {
		goto au
	}
av:
	ag = k + 72
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dc == c+28 {
		goto aw
	}
ax:
	ah = base.B2i32(p == 0)
	ba = ag
	goto H
at:
	a6 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a6 == 0 {
		goto ay
	}
	w = a6
az:
	if w == 0 {
		L = w
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[69]))
	if c7 != 0 {
		L = w
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5700(m, c8, q)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	c9 = Fn5582(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, c9, q)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	m.StepsLeft = b - 1
	ae = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	af = 0
	if ae == af {
		L = af
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if a7 == 0 {
		L = af
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	w = c6
	goto az
au:
	a8 = k + 84
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if a9&1 != 0 {
		goto aA
	}
aB:
	goto av
aA:
	db = a9 & 254
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(db)
	goto aB
aw:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	goto ax
I:
	bb = dd
	goto J
K:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(n == 4) != 0 {
		goto aC
	}
aD:
	dJ = m.G1
	if dJ == 0 {
		goto aE
	}
	goto L
aC:
	df = m.G1
	if df == 2 {
		goto aF
	}
	ai = k
aG:
	dm = m.G1
	if dm == 2 {
		goto aH
	}
	bc = 0
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
	aj = ai
aK:
	dv = m.G1
	be = 0
	if base.B2i32(dv == be)|base.B2i32(bc == be) != 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 0 {
		goto aN
	}
aO:
	dI = m.G1
	if dI == 1 {
		x = ah
		y = ac
		z = ba
		A = aa
		B = p
		C = ab
		D = s
		E = 4
		goto a
	}
	goto aD
aF:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ai = dl
	goto aG
aP:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + bg
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aj
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bg
	goto aO
aH:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bc = ds
	goto aI
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(bd+16))) = aa
	du = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	aj = du
	goto aK
aL:
	bf = 1
	m.StepsLeft = b - 1
	Fn12361(m, aj, bf)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bf {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.G0 = c + 80
	m.StepsLeft = b
	return dL
}
func Fn11468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bQ, bR, bS, bT, bU, s, bV, bW, bX, bY, bZ, t, aS, aT, aU int32
	var aV, b0, b1, b2, b3, b4, b5, b6, f, b7, b8, aW, aX, d, aj, h int32
	var ak, b9, al, aY, u, aZ, H, ca, am, cb, I, an, cc, a0, a1, cd int32
	var ce, J, ao, cf, a2, a3, a4, cg, ch, a5, K, ci, cj, a6, L, a7 int32
	var ck, cl, a8, a9, N, ap, O, cm, cn, ba, co, aq, cp, c, P, bb int32
	var bc, cq, Q, ar, cr, cs, bd, be, bf, as, ct, at, au, cu, cv, av int32
	var cw, bg, R, cx, aw, cy, v, cz, cA, cB, cC, bh, i, cD, cE, ax int32
	var ay, az, cF, cG, S, w, j, cH, bi, cI, cJ, cK, cL, cM, T, cN int32
	var cO, cP, cQ, U, V, W, bj, cR, x, cS, cT, cU, cV, cW, cX, cY int32
	var aA, cZ, bk, bl, c0, c1, k, c2, aB, c3, bm, c4, aC, y, c5, c6 int32
	var c7, bn, c8, z, c9, bo, da, bp, db, bq, A, dc, br, bs, bt, bu int32
	var dd, de, df, dg, dh, di, X, dj, dk, dl, aD, dm, Y, dn, do, dp int32
	var Z, aa, ab, dq, bv, dr, ds, dt, du, dv, ac, dw, dx, dy, dz, ad int32
	var ae, af, bw, dA, B, dB, dC, dD, dE, dF, dG, dH, aE, dI, bx, by int32
	var dJ, dK, l, dL, aF, dM, bz, dN, aG, C, dO, dP, dQ, bA, dR, D int32
	var dS, bB, dT, bC, dU, bD, E, dV, bE, bF, bG, bH, dW, dX, dY, dZ int32
	var d0, d1, ag, d2, d3, d4, aH, d5, bI, aI, F, aJ, d6, aK, d7, d8 int32
	var d9, ea, eb, aL, ec, ed, ee, aM, bJ, bK, ef, eg, eh, ei, ej, ek int32
	var el, bL, em, en, aN, eo, ah, aO, ai, ep, bM, eq, er, aP, es, et int32
	var bN, eu, ev, ew, ex, ey, ez, aQ, eA, eB, eC, bO, eD, aR, eE, eF int32
	var eG, bP, e, eH, n, o, p, q, r, eI, eJ, eK, eL, eM, eN, G int32
	var eO, eP, eQ int32
	g = 0
	bQ = m.G1
	if bQ == 2 {
		goto p
	}
	t = l0
	aS = g
	aT = g
	aU = g
	aV = g
q:
	b0 = m.G1
	if b0 == 2 {
		goto r
	}
	f = g
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	d = aS
	aj = aT
	h = aU
	ak = aV
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	u = aj
	aZ = g
	H = ak
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	I = t
	an = H
y:
	cc = m.G1
	a0 = 0
	if base.B2i32(cc == a0)|base.B2i32(f == a0) != 0 {
		goto z
	}
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	J = I
	ao = an
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	N = J
	ap = d
	O = u
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	aq = ap
G:
	cp = m.G1
	if cp == 0 {
		e = aq
		goto a
	}
	c = N
	P = aq
	bb = O
	bc = ao
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	S = P
	w = bb
	j = bc
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	Y = S
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	Z = c
	aa = Y
	ab = w
N:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	bI = aa
P:
	aI = Z
	F = bI
	aJ = ab
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aR = aI
S:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	bP = F
U:
	e = bP
a:
	eH = m.G1
	if eH == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = bV
	aS = bX
	aT = bW
	aU = bZ
	aV = bY
	goto q
b:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = r
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	m.StepsLeft = b
	return 0
r:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	f = b6
	goto s
t:
	b8 = m.G0
	aW = b8 - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	d = 2
	aj = aX
	h = aW
	ak = base.B2i32(base.I32_popcnt(aX) != 1)
	goto u
v:
	if ak != 0 {
		e = d
		goto a
	}
	al = base.I32_ctz(aj)
	if 20 < uint32(al) {
		e = d
		goto a
	}
	aY = int32(1) << (uint(al) % 32)
	u = al
	aZ = aY & 792
	H = aY
	goto w
x:
	if aZ != 0 {
		J = t
		ao = H
		goto C
	}
	am = H & 96
	if am != 0 {
		c = t
		P = d
		bb = u
		bc = am
		goto H
	}
	if int32(1)<<(uint(u)%32)&1130503 == 0 {
		e = d
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	I = cb
	an = am
	goto y
z:
	a1 = 0
	m.StepsLeft = b - 1
	Fn5036(m, I, 25178329, a1)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		n = I
		o = d
		p = u
		q = an
		r = a1
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a2 = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(J+a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(a3)))
	ch = *(*int32)(unsafe.Add(a, uint32(a3+a2)))
	a5 = cg + ch<<2
	if uint32(a4) < uint32(a5) {
		goto W
	}
X:
	L = 0
Y:
	if L == 0 {
		e = d
		goto a
	}
	a7 = 8
	ck = *(*int32)(unsafe.Add(a, uint32(L+a7)))
	cl = *(*int32)(unsafe.Add(a, uint32(L+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	a9 = base.B2i32(a8&2147418113 == 572653569)
	N = a9 & int32(uint32(a8^-1)>>(uint(a7)%32))
	ap = a9
	O = ck
	goto E
W:
	K = a4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K+16)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if cj&128 == 0 {
		goto aa
	}
	a6 = K + 28
	if uint32(a6) < uint32(a5) {
		K = a6
		goto Z
	}
	goto X
aa:
	L = K
	goto Y
F:
	m.StepsLeft = b - 1
	cn = Fn7138(m, O, N)
	a = m.M
	b = m.StepsLeft
	ba = 1
	co = m.G1
	if co == ba {
		n = N
		o = ap
		p = O
		q = ao
		r = ba
		goto b
	}
	aq = cn
	goto G
I:
	Q = c + 24
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if cr == 0 {
		goto ab
	}
	az = ar
ac:
	if az == 0 {
		e = P
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cF == 0 {
		e = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	cG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	S = cG
	w = az
	j = h + 12
	goto J
ab:
	if ar != 0 {
		i = ar
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bd = 16
	be = c + bd
	bf = c + 20
	as = *(*int32)(unsafe.Add(a, uint32(cs+bd)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ct&2 == 0 {
		goto ad
	}
	bg = as
ae:
	R = *(*int32)(unsafe.Add(a, uint32(bg-8)))
	if R == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	switch int32(uint32(cx)>>12)&31 - 2 {
	case 0:
		goto af
	default:
	case 4:
		v = R
		goto f
	}
c:
	bh = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bh != 0 {
		i = bh
		goto i
	}
	ax = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax
	ay = ax
j:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	az = ay
	goto ac
i:
	if i&3 != 0 {
		ay = i
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if cD&31 != 28 {
		ay = i
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ax = cE
	goto ag
f:
	if be != 0 {
		goto ah
	}
ai:
	if bf != 0 {
		goto aj
	}
ak:
	if Q == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC
	goto c
ad:
	at = as
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at-8)))
	if au != 0 {
		goto am
	}
an:
	cv = *(*int32)(unsafe.Add(a, uint32(at-4)))
	av = cv & -4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cw&2 == 0 {
		at = av
		goto al
	}
	bg = av
	goto ae
am:
	cu = *(*int32)(unsafe.Add(a, uint32(au)))
	if cu&126976 == 24576 {
		v = au
		goto f
	}
	goto an
af:
	aw = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aw == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cy&126976 != 24576 {
		goto c
	}
	v = aw
	goto f
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+32)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cA
	goto ai
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cB
	goto ak
K:
	bi = 0
	cI = m.G1
	if cI == 2 {
		goto ao
	}
	U = w
	V = S
	W = j
	bj = bi
ap:
	cR = m.G1
	if cR != 0 {
		goto aq
	}
	x = 0
ar:
	cS = m.G1
	if cS == 2 {
		goto as
	}
	aA = bi
at:
	cZ = m.G1
	bk = 0
	if base.B2i32(cZ == bk)|base.B2i32(aA == bk) != 0 {
		goto au
	}
	k = V
av:
	c2 = m.G1
	if c2 != 0 {
		goto aw
	}
	aB = base.B2i32(k == 0)
ax:
	c3 = m.G1
	if c3 == 0 {
		goto ay
	}
	aC = aB
	y = x
az:
	c5 = m.G1
	if c5 == 0 {
		goto aA
	}
aB:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aA == 1) != 0 {
		goto aC
	}
	z = y
aD:
	c9 = m.G1
	if c9 == 0 {
		goto aE
	}
	bp = z
aF:
	db = m.G1
	if db != 0 {
		goto aG
	}
	bq = k
aH:
	A = bq
d:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		n = c
		o = S
		p = w
		q = j
		r = 2
		goto b
	}
	Y = aD
	goto L
ao:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	cO = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cN
	V = cQ
	W = cO
	bj = cP
	goto ap
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bu
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(X))) = br
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bt
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	aD = 0
	goto g
aq:
	x = bj
	goto ar
as:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aA = cY
	goto at
au:
	bl = 0
	m.StepsLeft = b - 1
	c0 = Fn10897(m, U, V, W, bl)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		br = U
		bs = V
		bt = x
		bu = bl
		goto k
	}
	k = c0
	goto av
aw:
	aB = U
	goto ax
ay:
	if aB != 0 {
		A = x
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bm == 0 {
		A = x
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	aC = c4&15 - 7
	y = 0
	goto az
aA:
	switch aC {
	case 0:
		A = y
		goto d
	default:
		bp = y
		goto aF
	case 4:
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	c7 = Fn10958(m, 2, k, W)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c8 = m.G1
	if c8 == bn {
		br = aC
		bs = k
		bt = y
		bu = bn
		goto k
	}
	z = c7
	goto aD
aE:
	if z == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bo == 0 {
		goto l
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if da&15 != 7 {
		A = z
		goto d
	}
l:
	aD = 0
	goto g
aG:
	bq = bp
	goto aH
aI:
	aD = A
	goto g
M:
	if Y != 0 {
		aI = c
		F = Y
		aJ = w
		goto Q
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+24)))
	dp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = dp
	aa = h + 12
	ab = do
	goto N
O:
	bv = 0
	dr = m.G1
	if dr == 2 {
		goto aJ
	}
	ad = ab
	ae = Z
	af = aa
	bw = bv
aK:
	dA = m.G1
	if dA != 0 {
		goto aL
	}
	B = 0
aM:
	dB = m.G1
	if dB == 2 {
		goto aN
	}
	aE = bv
aO:
	dI = m.G1
	bx = 0
	if base.B2i32(dI == bx)|base.B2i32(aE == bx) != 0 {
		goto aP
	}
	l = ae
aQ:
	dL = m.G1
	if dL != 0 {
		goto aR
	}
	aF = base.B2i32(l == 0)
aS:
	dM = m.G1
	if dM == 0 {
		goto aT
	}
	aG = aF
	C = B
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
aW:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aE == 1) != 0 {
		goto aX
	}
	D = C
aY:
	dS = m.G1
	if dS == 0 {
		goto aZ
	}
	bC = D
a0:
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	bD = l
a2:
	E = bD
e:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d5 = m.G1
	if d5 == 1 {
		n = Z
		o = aa
		p = ab
		q = j
		r = 3
		goto b
	}
	bI = aH
	goto P
aJ:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = dw
	ae = dz
	af = dx
	bw = dy
	goto aK
m:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bH
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	aH = 0
	goto h
aL:
	B = bw
	goto aM
aN:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aE = dH
	goto aO
aP:
	by = 0
	m.StepsLeft = b - 1
	dJ = Fn10897(m, ad, ae, af, by)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bE = ad
		bF = ae
		bG = B
		bH = by
		goto m
	}
	l = dJ
	goto aQ
aR:
	aF = ad
	goto aS
aT:
	if aF != 0 {
		E = B
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bz == 0 {
		E = B
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	aG = dN&15 - 7
	C = 0
	goto aU
aV:
	switch aG {
	case 0:
		E = C
		goto e
	default:
		bC = C
		goto a0
	case 4:
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	dQ = Fn10958(m, 2, l, af)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dR = m.G1
	if dR == bA {
		bE = aG
		bF = l
		bG = C
		bH = bA
		goto m
	}
	D = dQ
	goto aY
aZ:
	if D == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if bB == 0 {
		goto n
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dT&15 != 7 {
		E = D
		goto e
	}
n:
	aH = 0
	goto h
a1:
	bD = bC
	goto a2
a3:
	aH = E
	goto h
R:
	aK = 0
	d7 = m.G1
	if d7 == 2 {
		goto a4
	}
	aM = F
	bJ = aK
	bK = aK
a5:
	ef = m.G1
	if ef == 2 {
		goto a6
	}
	bL = aK
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
	ah = aM
	aO = bJ
	ai = bK
a9:
	ep = m.G1
	bM = 0
	if base.B2i32(ep == bM)|base.B2i32(bL == bM) != 0 {
		goto ba
	}
	aP = ah
bb:
	es = m.G1
	if es == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eD = m.G1
	if eD == 1 {
		n = aI
		o = F
		p = aJ
		q = j
		r = 4
		goto b
	}
	aR = bO
	goto S
a4:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(aL)))
	ed = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = ec
	bJ = ee
	bK = ed
	goto a5
bd:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ah
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aO
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bO = 0
	goto o
a6:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bL = el
	goto a7
a8:
	en = m.G0
	aN = en - 16
	m.G0 = aN
	eo = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	ah = eo
	aO = aN + 12
	ai = aN
	goto a9
ba:
	m.StepsLeft = b - 1
	eq = Fn8063(m, ah, aO)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto bd
	}
	aP = eq
	goto bb
bc:
	et = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.G0 = ai + 16
	if aP != et {
		goto be
	}
	bN = 0
bf:
	bO = bN ^ aP
	goto o
be:
	bN = -1
	goto bf
T:
	m.StepsLeft = b - 1
	eF = Fn8073(m, aR)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		n = aR
		o = F
		p = aJ
		q = j
		r = 5
		goto b
	}
	bP = eF
	goto U
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
}
func Fn12132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var e, i, f, d, x, am, an, y, ao, bo, bp, bq, br, bs, bt, bu int32
	var z, bv, bw, ap, bx, b, A, q, by, aq, bz, bA, ar, as, at, au int32
	var bB, u, B, av, H, aw, ax, ay, az, aA, r, aB, aC, aD, aE, aF int32
	var I, J, K, bC, aG, bD, bE, bF, bG, bH, bI, bJ, aH, bK, bL, bM int32
	var bN, bO, bP, bQ, aI, bR, bS, s, L, bT, aJ, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, aK, b2, b3, b4, b5, b6, aL, b7, b8, N, O, C, P int32
	var b9, aM, ca, aN, aO, aP, aQ, aR, aS, n, v, w, t, cb, aT, cc int32
	var aU, cd, aV, ce, aW, cf, Q, aX, D, R, S, aY, T, U, V, cg int32
	var E, ch, ci, cj, ck, cl, j, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var F, W, X, Y, Z, aa, ab, ac, aZ, cv, cw, cx, cy, cz, cA, cB int32
	var a0, cC, a1, o, a2, cD, cE, ad, a3, a4, G, cF, a5, cG, cH, a6 int32
	var g, cI, cJ, cK, cL, cM, cN, cO, cP, k, cQ, cR, cS, a7, cT, a8 int32
	var cU, ae, af, ag, ah, ai, aj, ak, al, cV, cW, cX, cY, cZ, c0, l int32
	var c1, c2, c3 int32
	var a9, c4, c5, c6, c7, c8, c9, da int64
	_ = bU
	p = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	e = l0
	i = l1
	f = l2
	d = l3
	x = p
	am = p
	an = p
	y = p
	ao = p
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	z = p
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	b = am
	A = an
	q = ao
l:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(z == aq) != 0 {
		goto m
	}
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	I = x
	J = A
	K = y
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	N = I
	O = J
	C = K
	P = q
c:
	b9 = m.G1
	if b9 != 0 {
		goto t
	}
	aM = 4
	ca = *(*int32)(unsafe.Add(a, uint32(d+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(ca+C<<2-aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	aQ = aO
	aR = aP
	aS = aO + aP
u:
	n = N
	v = aQ
	w = aR
	t = aS
a:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	D = e
	R = f
	S = d
	aY = n
	T = v
	U = t
	V = w
w:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(z == 2) != 0 {
		goto x
	}
	a8 = D
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e = bf
	i = bg
	f = bh
	d = bi
	x = bn
	am = bj
	an = bk
	y = bl
	ao = bm
	goto h
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = al
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ah
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = c
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	z = bu
	goto j
k:
	bw = m.G0
	ap = bw + -64
	m.G0 = ap
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	b = ap
	A = e + 156
	q = bx
	goto l
m:
	m.StepsLeft = c - 1
	Fn11674(m, A, q, d)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ae = e
		af = f
		ag = d
		ah = x
		ai = A
		aj = y
		ak = q
		al = 0
		goto b
	}
	goto n
o:
	if f == 0 {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	u = *(*int32)(unsafe.Add(a, uint32(e+172)))
	B = bB - u
	av = 0
	H = base.B2i32(i == av)
	if H == av {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 0 {
		N = B
		O = u
		C = az
		P = H
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	n = B
	v = u
	w = aA
	t = aA - u
	goto a
d:
	I = aD
	J = aE
	K = aF
	goto p
C:
	r = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = base.B2i32(aB == r)
	if aB == r {
		n = r
		v = aC
		w = q
		t = r
		goto a
	}
	aD = r
	aE = aC
	aF = r
	goto d
A:
	if i == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != 0 {
		aD = x
		aE = ar
		aF = y
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(i+12)))
	at = i + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	n = au
	v = as
	w = at
	t = as + au
	goto a
B:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 0 {
		N = B
		O = u
		C = aw
		P = H
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(i+8)))
	n = B
	v = ax
	w = ay
	t = ax + ay
	goto a
q:
	aG = 0
	bD = m.G1
	if bD == 2 {
		goto D
	}
	aH = aG
E:
	bK = m.G1
	if bK == 2 {
		goto F
	}
	aI = aG
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	L = aH
I:
	bT = m.G1
	aJ = 0
	if base.B2i32(bT == aJ)|base.B2i32(aI == aJ) != 0 {
		goto J
	}
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
M:
	aL = 1
	b7 = m.G1
	if b7 == aL {
		ae = e
		af = f
		ag = d
		ah = I
		ai = J
		aj = K
		ak = q
		al = aL
		goto b
	}
	goto r
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aH = bJ
	goto E
N:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aK
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aK
	goto M
F:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aI = bQ
	goto G
H:
	bS = m.G0
	s = bS - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 2929
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25259312
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(s))) = 25362594
	L = s
	goto I
J:
	m.StepsLeft = c - 1
	bU = Fn12631(m, 28475104, 25402088, L)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto N
	}
	goto K
L:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = O
	aR = P
	aS = C
	goto u
v:
	aT = e + 28
	cc = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cc + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t - n
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = 0
	if f != 0 {
		goto O
	}
	Q = aV
	aX = aV
P:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(d)))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	D = b + 32
	R = b + 24
	S = b + 16
	aY = Q
	T = aU
	U = b + 8
	V = cd
	goto w
O:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(e+172)))
	Q = aW - cf
	aX = ce - aW
	goto P
x:
	E = 0
	ch = m.G1
	if ch == 2 {
		goto Q
	}
	F = V
	W = T
	X = E
	Y = D
	Z = i
	aa = R
	ab = S
	ac = U
	aZ = E
R:
	cv = m.G1
	if cv == 2 {
		goto S
	}
	a0 = E
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	o = aZ
	a2 = E
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
X:
	cF = m.G1
	a5 = 0
	if base.B2i32(cF == a5)|base.B2i32(a0 == a5) != 0 {
		goto Y
	}
	a6 = o
Z:
	g = a6
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		ae = D
		af = R
		ag = S
		ah = aY
		ai = T
		aj = U
		ak = V
		al = 2
		goto b
	}
	a8 = a7
	goto y
Q:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = cm
	W = cu
	X = cn
	Y = co
	Z = cp
	aa = cq
	ab = cr
	ac = cs
	aZ = ct
	goto R
ac:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = o
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	a7 = 0
	goto e
S:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a0 = cB
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	o = a1
	a2 = base.B2i32(a1 == 0)
	goto V
W:
	if a2 != 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+8)))
	a3 = cE - ad
	a4 = o + ad
	G = (-12 - a4) & 3
	if uint32(a3) < uint32(G) {
		goto f
	}
	if !(uint32(a3-G) < 44) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = G + ad + 44
		g = G + (a4 + 12)
		goto aa
	}
f:
	goto X
Y:
	m.StepsLeft = c - 1
	cG = Fn11565(m, F, 44, 4)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ac
	}
	a6 = cG
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(X)
	cJ = 16
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cJ)
	c7 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = da
	a7 = g
	goto e
z:
	m.G0 = b - -64
	m.StepsLeft = c
	return a8
}
func Fn12715(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.StepsLeft
	b := m.M
	var p, g, u, q, W, c, X, Y, Z, aa, ab, ac, v, h, ad, ae int64
	var w, x, af, y, i, ag, ah, z, ai, j, A, r, aj, d, ak, al int64
	var am, an, ao, ap, B, k, aq, ar, C, D, as, E, l, at, au, F int64
	var av, aw, ax, G, ay, az, H, I, aP, aQ, s, J, K, L, n, N int64
	var o, O, aA, P, aB, aC, Q, aD, aE, aF, R, aG, aH, aI, aJ, S int64
	var t, T, U int64
	var aR, e, aK, aL, aM, f, aN, V, aO int32
	p = 0
	aR = m.G0
	e = aR - 16
	m.G0 = e
	if l2 == l4 {
		goto d
	}
	aK = base.B2i32(uint64(l4) <= uint64(l2))
e:
	if aK == 0 {
		goto f
	}
	if l4 == 0 {
		goto g
	}
	aL = base.I32_wrap_i64(base.I64_clz(l4))
	aM = base.I32_wrap_i64(base.I64_clz(l2))
	f = aL - aM
	if 0 <= f {
		goto h
	}
	aI = l1
	aJ = l2
	S = p
i:
	if l5 == 0 {
		t = S
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = aJ
	*(*int64)(unsafe.Add(b, uint32(l5))) = aI
	t = S
a:
	T = t
	U = 0
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = U
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	aK = base.B2i32(uint64(l3) <= uint64(l1))
	goto e
f:
	if l5 != 0 {
		*(*int64)(unsafe.Add(b, uint32(l5))) = l1
		*(*int64)(unsafe.Add(b, uint32(l5)+8)) = l2
		t = p
		goto a
	}
	t = p
	goto a
g:
	if uint64(l2) < uint64(l3) {
		goto j
	}
	ai = base.I64_div_u_s(l2, l3)
	j = base.I64_clz(l3)
	A = (l2-ai*l3)<<(uint(j)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(j^-1)%64))
	r = l3 << (uint(j) % 64)
	aj = 32
	d = int64(uint64(r) >> (uint(aj) % 64))
	ak = base.I64_div_u_s(A, d)
	al = l1 << (uint(j) % 64)
	am = 4294967295
	an = al & am
	ao = int64(uint64(al) >> (uint(aj) % 64))
	ap = r & am
	B = A - ak*d
	k = ak
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(k) <= 4294967295 {
		goto l
	}
m:
	aq = k - 1
	ar = d + B
	if uint64(ar) < 4294967296 {
		B = ar
		k = aq
		goto k
	}
	C = aq
n:
	D = A<<32 | ao - C*r
	as = base.I64_div_u_s(D, d)
	E = D - as*d
	l = as
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(l) <= 4294967295 {
		goto p
	}
q:
	at = l - 1
	au = E + d
	if uint64(au) < 4294967296 {
		E = au
		l = at
		goto o
	}
	F = at
r:
	av = int64(uint64(D<<32|an-F*r) >> (uint(j) % 64))
	aw = F
	ax = C
	G = ai
s:
	ay = aw + ax<<32
	if l5 == 0 {
		T = ay
		U = G
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l5))) = av
	T = ay
	U = G
	goto b
j:
	g = base.I64_clz(l3)
	u = l2<<(uint(g)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(g^-1)%64))
	q = l3 << (uint(g) % 64)
	W = 32
	c = int64(uint64(q) >> (uint(W) % 64))
	X = base.I64_div_u_s(u, c)
	Y = l1 << (uint(g) % 64)
	Z = 4294967295
	aa = Y & Z
	ab = int64(uint64(Y) >> (uint(W) % 64))
	ac = q & Z
	v = u - X*c
	h = X
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(h) <= 4294967295 {
		goto u
	}
v:
	ad = h - 1
	ae = c + v
	if uint64(ae) < 4294967296 {
		v = ae
		h = ad
		goto t
	}
	w = ad
w:
	x = ab | u<<32 - w*q
	af = base.I64_div_u_s(x, c)
	y = x - af*c
	i = af
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(i) <= 4294967295 {
		goto y
	}
z:
	ag = i - 1
	ah = y + c
	if uint64(ah) < 4294967296 {
		y = ah
		i = ag
		goto x
	}
	z = ag
A:
	av = int64(uint64(x<<32|aa-z*q) >> (uint(g) % 64))
	aw = z
	ax = w
	G = 0
	goto s
u:
	if uint64(h*ac) <= uint64(v<<32|ab) {
		w = h
		goto w
	}
	goto v
y:
	if uint64(i*ac) <= uint64(y<<32|aa) {
		z = i
		goto A
	}
	goto z
l:
	if uint64(k*ap) <= uint64(B<<32|ao) {
		C = k
		goto n
	}
	goto m
p:
	if uint64(l*ap) <= uint64(E<<32|an) {
		F = l
		goto r
	}
	goto q
h:
	if f&64 != 0 {
		goto B
	}
	if f == 0 {
		H = l3
		I = l4
		goto c
	}
	az = base.I64_extend_i32_u(f)
	H = l3 << (uint(az) % 64)
	I = l4<<(uint(az)%64) | int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-f))%64))
c:
	*(*int64)(unsafe.Add(b, uint32(e))) = H
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = I
	aP = *(*int64)(unsafe.Add(b, uint32(e)))
	aQ = *(*int64)(unsafe.Add(b, uint32(e)+8))
	J = l1
	L = l2
	N = aQ
	O = aP
	P = p
	V = aL ^ -1 + aM
	s = J
	K = L
	n = N
	o = O
	aA = P
	aN = V
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = -1
	aC = base.I64_extend_i32_u(base.B2i32(uint64(o+(s^aB)) < uint64(o))) + (n + (K ^ aB))
	Q = 63
	aD = aC >> (uint(Q) % 64)
	aE = o & aD
	aF = K - aD&n - base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(aE)))
	R = 1
	aG = aA<<(uint(R)%64) | int64(uint64(aC)>>(uint(Q)%64))
	aH = s - aE
	aO = aN + 1
	if aO != 0 {
		J = aH
		L = aF
		N = int64(uint64(n) >> (uint(R) % 64))
		O = n<<(uint(Q)%64) | int64(uint64(o)>>(uint(R)%64))
		P = aG
		V = aO
		s = J
		K = L
		n = N
		o = O
		aA = P
		aN = V
		goto C
	}
	aI = aH
	aJ = aF
	S = aG
	goto i
B:
	H = 0
	I = l3 << (uint(base.I64_extend_i32_u(f+-64)) % 64)
	goto c
}
