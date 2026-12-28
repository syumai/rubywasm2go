package p87

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p77"
	"math"
	"unsafe"
)

func Fn71(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, aN, aO, d, c, ap int32
	var L, g, h, aP, aQ, aR, aS, aT, aU, aV, f, aW, x, aX, aa, ab int32
	var N, y, aY, aq, ac, aZ, ar, a0, a1, z, a2, a3, as, at, ad, r int32
	var s, a4, A, au, ae, af, ag, a5, av, a6, a7, aw, B, a8, ax, a9 int32
	var C, ba, ay, az, e, ah, i, j, bb, O, ai, aj, bc, bd, be, aA int32
	var bf, aB, bg, P, aC, D, t, bh, bi, bj, bk, E, Q, bl, bm, R int32
	var S, T, U, V, bn, F, G, H, I, J, bo, bp, bq, ak, al, am int32
	var an, ao, br, bs, bt, K, W, X, Y, Z, bu, bv, bw, k, l, n int32
	var o, p, q, bx, by, bz, bA, bB, bC, v, bD, bE, bF int32
	var bG, bH, aD int64
	w = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	c = l1
	ap = w
	L = w
	g = w
	h = w
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = w
i:
	aW = m.G1
	if aW != 0 {
		goto j
	}
	x = base.B2i32(d == 0)
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = x
	y = L
m:
	aY = m.G1
	if N != 0 {
		goto n
	}
	aq = 1
o:
	ac = 0
	aZ = m.G1
	if base.B2i32(aZ == ac)|base.B2i32(f == ac) != 0 {
		goto p
	}
	ar = ac
q:
	if ar != 0 {
		goto r
	}
s:
	a1 = m.G1
	if a1 != 0 {
		goto t
	}
	z = base.B2i32(d == c)
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	ad = z
	r = y
	s = h
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	af = ad
	ag = g
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	aw = af
	B = ag
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	e = aw
	ah = r
	i = B
	j = s
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	aj = ah
G:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	aA = aj
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
	D = c
	t = aA
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
O:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
b:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	Q = D
R:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	R = Q
	S = e
	T = t
	U = i
	V = j
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	F = R
	G = S
	H = T
	I = U
	J = V
d:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	bq = m.G1
	if bq == 0 {
		goto X
	}
	ak = F
	al = G
	am = H
	an = I
	ao = J
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	K = ak
	W = al
	X = am
	Y = an
	Z = ao
e:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	bw = m.G1
	if bw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d = aJ
	c = aK
	ap = aL
	L = aM
	g = aO
	h = aN
	goto g
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return 0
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
j:
	x = ap
	goto k
l:
	if x != 0 {
		F = c
		G = x
		H = L
		I = g
		J = h
		goto d
	}
	if d&3 != 0 {
		F = c
		G = x
		H = L
		I = g
		J = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aa & 2048
	if ab != 0 {
		F = c
		G = aa
		H = ab
		I = g
		J = h
		goto d
	}
	N = base.B2i32(aa&16415 != 16389)
	y = ab
	goto m
n:
	aq = aY
	goto o
p:
	ar = aq
	goto q
r:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = N
		n = y
		o = g
		p = h
		q = 0
		goto a
	}
	goto s
t:
	z = N
	goto u
v:
	if z != 0 {
		R = c
		S = z
		T = y
		U = g
		V = h
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3&31 != 12 {
		ak = c
		al = z
		am = y
		an = g
		ao = h
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = as & -2
	ad = at
	r = as
	s = at
	goto w
x:
	A = ad
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = base.B2i32(A == 17150076)
	if A == 17150076 {
		aw = A
		B = au
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if ae != 0 {
		A = ae
		goto af
	}
	af = ae
	ag = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn2371(m, s, 17150076)
	a = m.M
	b = m.StepsLeft
	av = 1
	a6 = m.G1
	if a6 == av {
		k = c
		l = af
		n = r
		o = ag
		p = s
		q = av
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ax = d + 20
	if r&1 == 0 {
		goto ag
	}
	C = ax
ah:
	if c == 0 {
		K = c
		W = C
		X = r
		Y = B
		Z = s
		goto e
	}
	if c&3 != 0 {
		K = c
		W = C
		X = r
		Y = B
		Z = s
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 12 {
		K = c
		W = C
		X = r
		Y = B
		Z = s
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = ay & -2
	e = C
	ah = az
	i = az
	j = ay
	goto E
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = a9
	goto ah
F:
	O = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17150076 {
		aA = O
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if ai != 0 {
		O = ai
		goto ai
	}
	aj = ai
	goto G
H:
	m.StepsLeft = b - 1
	Fn2371(m, i, 17150076)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = c
		l = e
		n = aj
		o = i
		p = j
		q = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aB = c + 20
	if j&1 == 0 {
		goto aj
	}
	P = aB
ak:
	bG = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bH
	aD = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aD
	aC = base.I32_wrap_i64(aD)
	D = aC
	t = base.B2i32(aC == 0)
	goto M
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	P = bg
	goto ak
N:
	if t != 0 {
		goto b
	}
	if D&3 != 0 {
		goto b
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn2819(m, d, D)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		k = D
		l = e
		n = t
		o = i
		p = j
		q = 3
		goto a
	}
	goto b
Q:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E == 0 {
		R = E
		S = e
		T = t
		U = i
		V = j
		goto c
	}
	if E&3 != 0 {
		R = E
		S = e
		T = t
		U = i
		V = j
		goto c
	}
	Q = E
	goto R
S:
	m.StepsLeft = b - 1
	Fn2819(m, d, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		k = Q
		l = e
		n = t
		o = i
		p = j
		q = 4
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return d
V:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		k = F
		l = G
		n = H
		o = I
		p = J
		q = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16847291)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = ak
		l = al
		n = am
		o = an
		p = ao
		q = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2372(m, K, 16847291)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		k = K
		l = W
		n = X
		o = Y
		p = Z
		q = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, e, f int32
	var X, aQ, u, G, Y, b1, b2, b3, b4, b5, b6, b7, g, b8, Z, b9 int32
	var aa, ca, cb, aR, ab, aS, cc, cd, ac, aT, H, ad, ce, aU, ae, cf int32
	var cg, ch, ci, cj, aV, ck, cl, v, aW, cm, cn, co, cp, cq, cr, cs int32
	var af, ct, aX, I, aY, cu, J, cv, aZ, cw, cx, ag, cy, A, a0, cz int32
	var cA, ah, cB, cC, a1, cD, a2, cE, a3, a4, a5, cF, cG, cH, cI, cJ int32
	var cK, a6, cL, cM, cN, ai, cO, aj, cP, a7, a8, a9, ak, al, am, ba int32
	var cQ, an, ao, ap, cR, cS, bb, bc, r, aq, ar, w, cT, cU, as, at int32
	var cV, bd, be, K, au, av, aw, ax, cW, bf, cX, cY, ay, B, C, L int32
	var c, cZ, N, c0, bg, c1, c2, c3, c4, c5, az, c6, c7, c8, O, aA int32
	var bh, c9, da, db, dc, dd, de, df, bi, dg, dh, aB, di, bj, bk, dj int32
	var dk, bl, dl, dm, dn, do, dp, dq, dr, aC, ds, dt, du, bm, dv, aD int32
	var dw, bn, bo, dx, bp, d, h, dy, dz, bq, aE, br, dA, dB, P, dC int32
	var dD, bs, Q, s, dE, aF, dF, dG, dH, dI, dJ, bt, dK, dL, x, bu int32
	var dM, dN, dO, dP, dQ, dR, dS, aG, dT, bv, R, bw, dU, S, dV, bx int32
	var dW, dX, aH, dY, D, by, dZ, d0, aI, d1, d2, bz, d3, bA, d4, bB int32
	var bC, bD, d5, d6, d7, d8, d9, ea, bE, eb, ec, ed, aJ, ee, aK, ef int32
	var bF, bG, aL, eg, T, bH, bI, bJ, E, y, bK, eh, ei, bL, U, bM int32
	var bN, ej, ek, el, bO, F, em, en, eo, V, ep, eq, er, aM, es, W int32
	var aN, aO, et, aP, eu, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, t, eC, eD, eE int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	f = l1
	X = l2
	aQ = z
	u = z
	G = z
	Y = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 != 0 {
		goto n
	}
	Z = base.B2i32(e <= 0)
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	H = Z
	ad = Y
q:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto r
	}
	aj = ad
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	a8 = H
	a9 = u
u:
	ak = a8
	al = a9
	am = aj
v:
	ba = 0
	cQ = m.G1
	if cQ == ba {
		r = ak
		aq = al
		ar = am
		w = ba
		goto w
	}
	an = ak
	ao = al
	ap = am
d:
	cR = m.G1
	if cR != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cS
	bc = 1
y:
	r = an
	aq = bb
	ar = ap
	w = bc
w:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bd = w
	be = G
A:
	K = bd
	au = r
	av = aq
	aw = be
	ax = ar
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ay = K
	B = au
	C = av
	L = aw
	c = ax
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	N = L
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aD = C
J:
	dw = m.G1
	if dw == 0 {
		d = aD
		h = N
		goto e
	}
	bn = aD
	bo = N
K:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	bp = 4598323
M:
	d = bn
	h = bp
e:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = ay
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	Q = P
	s = B
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aK = Q
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = aK
	aL = s
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bI = bG
	bJ = f
W:
	E = bI
	y = bJ
	bK = aL
X:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto Y
	}
	bL = 2
	U = bL
	bM = base.B2i32(d == bL)
Z:
	if bM != 0 {
		goto aa
	}
	bN = 1
ab:
	if bN != 0 {
		goto ac
	}
	F = U
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	V = E
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aM = V
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	W = aM
	aN = y
	aO = F
f:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bU
	f = b0
	X = bV
	aQ = bW
	u = bX
	G = bY
	Y = bZ
	goto k
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	Z = aQ
	goto o
p:
	if Z == 0 {
		goto am
	}
	ac = 0
	if e < ac {
		K = e
		au = ac
		av = u
		aw = G
		ax = Y
		goto B
	}
	aT = 2
	ak = ac
	al = aT
	am = aT
	goto v
an:
	H = ca
	ad = aa
	goto q
am:
	aa = 2
	ca = *(*int32)(unsafe.Add(a, uint32(e<<(uint(aa)%32)+f-4)))
	cb = m.G0
	aR = 16
	ab = cb - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	cd = Fn6940(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aR
	if cd != 0 {
		goto an
	}
	an = e
	ao = u
	ap = aa
	goto d
r:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	v = H
	aW = ae
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	af = ae
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	I = aW
	aY = ae
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	J = I
av:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	ag = v
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	A = ag
	a0 = J
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	ah = a0
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(af == 1) != 0 {
		goto aC
	}
	a2 = A
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = ad
		p = 0
		goto a
	}
	aj = ai
	goto s
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = ck
	aW = cl
	goto ap
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	ai = 0
	goto b
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aX
	aY = aX & 32768
	goto at
au:
	if aY != 0 {
		A = v
		a0 = I
		goto az
	}
	J = int32(uint32(I)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cw = Fn3097(m, v, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = v
		a4 = J
		a5 = 0
		goto g
	}
	ag = cw
	goto ax
ay:
	ai = ag
	goto b
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ah = cA
	goto aB
aC:
	m.StepsLeft = b - 1
	cC = Fn3097(m, A, ah)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		a3 = A
		a4 = ah
		a5 = a1
		goto g
	}
	a2 = cC
	goto aD
aE:
	ai = a2
	goto b
t:
	a7 = e - 1
	if a7 != 0 {
		an = a7
		ao = u
		ap = aj
		goto d
	}
	a8 = 0
	a9 = 2
	goto u
x:
	bb = ao
	bc = e
	goto y
z:
	if uint32(r) <= uint32(w) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	as = cU
	at = w + 1
aG:
	cV = base.B2i32(at == r)
	if at == r {
		ay = cV
		B = r
		C = aq
		L = as
		c = ar
		goto F
	}
	bd = r
	be = as
	goto A
aF:
	as = 2
	at = w
	goto aG
C:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 2)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cX = m.G1
	if cX == bf {
		i = K
		j = f
		k = au
		l = av
		n = aw
		o = ax
		p = bf
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch B {
	case 0:
	case 1:
		bn = C
		bo = L
		goto K
	default:
		d = C
		h = L
		goto e
	}
	N = 4598323
	goto H
I:
	bg = 0
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	O = 16921844
	aA = 26
	bh = bg
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bi = bg
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	aB = bh
aM:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto aN
	}
	bl = O
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ay
		j = f
		k = B
		l = C
		n = N
		o = c
		p = 2
		goto a
	}
	aD = bm
	goto J
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	O = c6
	aA = c7
	bh = c8
	goto aI
aQ:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bk
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bm = 0
	goto h
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bi = df
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dh
	goto aM
aN:
	bk = 0
	m.StepsLeft = b - 1
	dj = Fn5906(m, aB, O, aA, bk)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aQ
	}
	bl = dj
	goto aO
aP:
	bm = bl
	goto h
L:
	bp = bo
	goto M
N:
	dz = m.G0
	bq = 16
	aE = dz - bq
	m.G0 = aE
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = br
	dA = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	dB = Fn6940(m, dA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + bq
	P = base.B2i32(dB == 0)
	goto O
P:
	if P != 0 {
		bG = P
		aL = B
		goto U
	}
	dD = base.B2i32(c == 2)
	if c == 2 {
		goto aR
	}
	bs = c
aS:
	Q = bs
	s = dD
	goto Q
aR:
	bs = d
	goto aS
R:
	aF = 0
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	x = Q
	bu = aF
aU:
	dM = m.G1
	if dM == 2 {
		goto aV
	}
	aG = aF
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	R = bu
	bw = aF
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	S = R
a0:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aG == bx) != 0 {
		goto a1
	}
	aH = x
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	D = aH
	by = S
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	aI = by
a6:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bA = D
a8:
	d4 = m.G1
	if d4 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = Q
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aK = aJ
	goto S
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	x = dK
	bu = dL
	goto aU
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aJ = 0
	goto c
aV:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aG = dS
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bv
	bw = bv & 32768
	goto aY
aZ:
	if bw != 0 {
		D = x
		by = R
		goto a4
	}
	S = int32(uint32(R)>>16) & 15
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3097(m, x, S)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = x
		bC = S
		bD = 0
		goto i
	}
	aH = dW
	goto a2
a3:
	aJ = aH
	goto c
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aI = d0
	goto a6
a7:
	m.StepsLeft = b - 1
	d2 = Fn3097(m, D, aI)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d3 = m.G1
	if d3 == bz {
		bB = D
		bC = aI
		bD = bz
		goto i
	}
	bA = d2
	goto a8
a9:
	aJ = bA
	goto c
T:
	bF = base.B2i32(s == 0)
	if s == 0 {
		E = aK
		y = bF
		bK = s
		goto X
	}
	W = 0
	aN = bF
	aO = s
	goto f
V:
	T = 2
	bH = base.B2i32(c != T)
	if c != T {
		W = T
		aN = bH
		aO = aL
		goto f
	}
	bI = T
	bJ = bH
	goto W
Y:
	U = bK
	bM = y
	goto Z
aa:
	bN = eh
	goto ab
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	bO = U
bb:
	F = bO
	goto ad
ba:
	m.StepsLeft = b - 1
	ek = Fn352(m, d, E)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = E
		j = y
		k = U
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	bO = ek
	goto bb
ae:
	m.StepsLeft = b - 1
	en = Fn430(m, F)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	V = en
	goto af
ag:
	m.StepsLeft = b - 1
	eq = Fn379(m, X, V, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = V
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aM = eq
	goto ah
ai:
	m.StepsLeft = b
	return aM
aj:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, W, aP, aP)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == aP {
		i = W
		j = aN
		k = aO
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, e, f int32
	var X, aQ, u, G, Y, b1, b2, b3, b4, b5, b6, b7, g, b8, Z, b9 int32
	var aa, ca, cb, aR, ab, aS, cc, cd, ac, aT, H, ad, ce, aU, ae, cf int32
	var cg, ch, ci, cj, aV, ck, cl, v, aW, cm, cn, co, cp, cq, cr, cs int32
	var af, ct, aX, I, aY, cu, J, cv, aZ, cw, cx, ag, cy, A, a0, cz int32
	var cA, ah, cB, cC, a1, cD, a2, cE, a3, a4, a5, cF, cG, cH, cI, cJ int32
	var cK, a6, cL, cM, cN, ai, cO, aj, cP, a7, a8, a9, ak, al, am, ba int32
	var cQ, an, ao, ap, cR, cS, bb, bc, r, aq, ar, w, cT, cU, as, at int32
	var cV, bd, be, K, au, av, aw, ax, cW, bf, cX, cY, ay, B, C, L int32
	var c, cZ, N, c0, bg, c1, c2, c3, c4, c5, az, c6, c7, c8, O, aA int32
	var bh, c9, da, db, dc, dd, de, df, bi, dg, dh, aB, di, bj, bk, dj int32
	var dk, bl, dl, dm, dn, do, dp, dq, dr, aC, ds, dt, du, bm, dv, aD int32
	var dw, bn, bo, dx, bp, d, h, dy, dz, bq, aE, br, dA, dB, P, dC int32
	var dD, bs, Q, s, dE, aF, dF, dG, dH, dI, dJ, bt, dK, dL, x, bu int32
	var dM, dN, dO, dP, dQ, dR, dS, aG, dT, bv, R, bw, dU, S, dV, bx int32
	var dW, dX, aH, dY, D, by, dZ, d0, aI, d1, d2, bz, d3, bA, d4, bB int32
	var bC, bD, d5, d6, d7, d8, d9, ea, bE, eb, ec, ed, aJ, ee, aK, ef int32
	var bF, bG, aL, eg, T, bH, bI, bJ, E, y, bK, eh, ei, bL, U, bM int32
	var bN, ej, ek, el, bO, F, em, en, eo, V, ep, eq, er, aM, es, W int32
	var aN, aO, et, aP, eu, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, t, eC, eD, eE int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	f = l1
	X = l2
	aQ = z
	u = z
	G = z
	Y = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 != 0 {
		goto n
	}
	Z = base.B2i32(e <= 0)
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	H = Z
	ad = Y
q:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto r
	}
	aj = ad
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	a8 = H
	a9 = u
u:
	ak = a8
	al = a9
	am = aj
v:
	ba = 0
	cQ = m.G1
	if cQ == ba {
		r = ak
		aq = al
		ar = am
		w = ba
		goto w
	}
	an = ak
	ao = al
	ap = am
d:
	cR = m.G1
	if cR != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cS
	bc = 1
y:
	r = an
	aq = bb
	ar = ap
	w = bc
w:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bd = w
	be = G
A:
	K = bd
	au = r
	av = aq
	aw = be
	ax = ar
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ay = K
	B = au
	C = av
	L = aw
	c = ax
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	N = L
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aD = C
J:
	dw = m.G1
	if dw == 0 {
		d = aD
		h = N
		goto e
	}
	bn = aD
	bo = N
K:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	bp = 4598323
M:
	d = bn
	h = bp
e:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = ay
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	Q = P
	s = B
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aK = Q
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = aK
	aL = s
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bI = bG
	bJ = f
W:
	E = bI
	y = bJ
	bK = aL
X:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto Y
	}
	bL = 2
	U = bL
	bM = base.B2i32(d == bL)
Z:
	if bM != 0 {
		goto aa
	}
	bN = 1
ab:
	if bN != 0 {
		goto ac
	}
	F = U
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	V = E
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aM = V
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	W = aM
	aN = y
	aO = F
f:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bU
	f = b0
	X = bV
	aQ = bW
	u = bX
	G = bY
	Y = bZ
	goto k
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	Z = aQ
	goto o
p:
	if Z == 0 {
		goto am
	}
	ac = 0
	if e < ac {
		K = e
		au = ac
		av = u
		aw = G
		ax = Y
		goto B
	}
	aT = 2
	ak = ac
	al = aT
	am = aT
	goto v
an:
	H = ca
	ad = aa
	goto q
am:
	aa = 2
	ca = *(*int32)(unsafe.Add(a, uint32(e<<(uint(aa)%32)+f-4)))
	cb = m.G0
	aR = 16
	ab = cb - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	cd = Fn6940(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aR
	if cd != 0 {
		goto an
	}
	an = e
	ao = u
	ap = aa
	goto d
r:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	v = H
	aW = ae
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	af = ae
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	I = aW
	aY = ae
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	J = I
av:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	ag = v
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	A = ag
	a0 = J
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	ah = a0
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(af == 1) != 0 {
		goto aC
	}
	a2 = A
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = ad
		p = 0
		goto a
	}
	aj = ai
	goto s
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = ck
	aW = cl
	goto ap
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	ai = 0
	goto b
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aX
	aY = aX & 32768
	goto at
au:
	if aY != 0 {
		A = v
		a0 = I
		goto az
	}
	J = int32(uint32(I)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cw = Fn3097(m, v, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = v
		a4 = J
		a5 = 0
		goto g
	}
	ag = cw
	goto ax
ay:
	ai = ag
	goto b
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ah = cA
	goto aB
aC:
	m.StepsLeft = b - 1
	cC = Fn3097(m, A, ah)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		a3 = A
		a4 = ah
		a5 = a1
		goto g
	}
	a2 = cC
	goto aD
aE:
	ai = a2
	goto b
t:
	a7 = e - 1
	if a7 != 0 {
		an = a7
		ao = u
		ap = aj
		goto d
	}
	a8 = 0
	a9 = 2
	goto u
x:
	bb = ao
	bc = e
	goto y
z:
	if uint32(r) <= uint32(w) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	as = cU
	at = w + 1
aG:
	cV = base.B2i32(at == r)
	if at == r {
		ay = cV
		B = r
		C = aq
		L = as
		c = ar
		goto F
	}
	bd = r
	be = as
	goto A
aF:
	as = 2
	at = w
	goto aG
C:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 2)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cX = m.G1
	if cX == bf {
		i = K
		j = f
		k = au
		l = av
		n = aw
		o = ax
		p = bf
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch B {
	case 0:
	case 1:
		bn = C
		bo = L
		goto K
	default:
		d = C
		h = L
		goto e
	}
	N = 4598323
	goto H
I:
	bg = 0
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	O = 16921844
	aA = 26
	bh = bg
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bi = bg
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	aB = bh
aM:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto aN
	}
	bl = O
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ay
		j = f
		k = B
		l = C
		n = N
		o = c
		p = 2
		goto a
	}
	aD = bm
	goto J
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	O = c6
	aA = c7
	bh = c8
	goto aI
aQ:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bk
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bm = 0
	goto h
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bi = df
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dh
	goto aM
aN:
	bk = 0
	m.StepsLeft = b - 1
	dj = Fn5906(m, aB, O, aA, bk)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aQ
	}
	bl = dj
	goto aO
aP:
	bm = bl
	goto h
L:
	bp = bo
	goto M
N:
	dz = m.G0
	bq = 16
	aE = dz - bq
	m.G0 = aE
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = br
	dA = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	dB = Fn6940(m, dA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + bq
	P = base.B2i32(dB == 0)
	goto O
P:
	if P != 0 {
		bG = P
		aL = B
		goto U
	}
	dD = base.B2i32(c == 2)
	if c == 2 {
		goto aR
	}
	bs = c
aS:
	Q = bs
	s = dD
	goto Q
aR:
	bs = d
	goto aS
R:
	aF = 0
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	x = Q
	bu = aF
aU:
	dM = m.G1
	if dM == 2 {
		goto aV
	}
	aG = aF
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	R = bu
	bw = aF
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	S = R
a0:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aG == bx) != 0 {
		goto a1
	}
	aH = x
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	D = aH
	by = S
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	aI = by
a6:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bA = D
a8:
	d4 = m.G1
	if d4 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = Q
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aK = aJ
	goto S
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	x = dK
	bu = dL
	goto aU
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aJ = 0
	goto c
aV:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aG = dS
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bv
	bw = bv & 32768
	goto aY
aZ:
	if bw != 0 {
		D = x
		by = R
		goto a4
	}
	S = int32(uint32(R)>>16) & 15
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3097(m, x, S)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = x
		bC = S
		bD = 0
		goto i
	}
	aH = dW
	goto a2
a3:
	aJ = aH
	goto c
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aI = d0
	goto a6
a7:
	m.StepsLeft = b - 1
	d2 = Fn3097(m, D, aI)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d3 = m.G1
	if d3 == bz {
		bB = D
		bC = aI
		bD = bz
		goto i
	}
	bA = d2
	goto a8
a9:
	aJ = bA
	goto c
T:
	bF = base.B2i32(s == 0)
	if s == 0 {
		E = aK
		y = bF
		bK = s
		goto X
	}
	W = 0
	aN = bF
	aO = s
	goto f
V:
	T = 2
	bH = base.B2i32(c != T)
	if c != T {
		W = T
		aN = bH
		aO = aL
		goto f
	}
	bI = T
	bJ = bH
	goto W
Y:
	U = bK
	bM = y
	goto Z
aa:
	bN = eh
	goto ab
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	bO = U
bb:
	F = bO
	goto ad
ba:
	m.StepsLeft = b - 1
	ek = Fn352(m, d, E)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = E
		j = y
		k = U
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	bO = ek
	goto bb
ae:
	m.StepsLeft = b - 1
	en = Fn433(m, F)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	V = en
	goto af
ag:
	m.StepsLeft = b - 1
	eq = Fn379(m, X, V, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = V
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aM = eq
	goto ah
ai:
	m.StepsLeft = b
	return aM
aj:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, W, aP, aP)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == aP {
		i = W
		j = aN
		k = aO
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, e, f int32
	var X, aQ, u, G, Y, b1, b2, b3, b4, b5, b6, b7, g, b8, Z, b9 int32
	var aa, ca, cb, aR, ab, aS, cc, cd, ac, aT, H, ad, ce, aU, ae, cf int32
	var cg, ch, ci, cj, aV, ck, cl, v, aW, cm, cn, co, cp, cq, cr, cs int32
	var af, ct, aX, I, aY, cu, J, cv, aZ, cw, cx, ag, cy, A, a0, cz int32
	var cA, ah, cB, cC, a1, cD, a2, cE, a3, a4, a5, cF, cG, cH, cI, cJ int32
	var cK, a6, cL, cM, cN, ai, cO, aj, cP, a7, a8, a9, ak, al, am, ba int32
	var cQ, an, ao, ap, cR, cS, bb, bc, r, aq, ar, w, cT, cU, as, at int32
	var cV, bd, be, K, au, av, aw, ax, cW, bf, cX, cY, ay, B, C, L int32
	var c, cZ, N, c0, bg, c1, c2, c3, c4, c5, az, c6, c7, c8, O, aA int32
	var bh, c9, da, db, dc, dd, de, df, bi, dg, dh, aB, di, bj, bk, dj int32
	var dk, bl, dl, dm, dn, do, dp, dq, dr, aC, ds, dt, du, bm, dv, aD int32
	var dw, bn, bo, dx, bp, d, h, dy, dz, bq, aE, br, dA, dB, P, dC int32
	var dD, bs, Q, s, dE, aF, dF, dG, dH, dI, dJ, bt, dK, dL, x, bu int32
	var dM, dN, dO, dP, dQ, dR, dS, aG, dT, bv, R, bw, dU, S, dV, bx int32
	var dW, dX, aH, dY, D, by, dZ, d0, aI, d1, d2, bz, d3, bA, d4, bB int32
	var bC, bD, d5, d6, d7, d8, d9, ea, bE, eb, ec, ed, aJ, ee, aK, ef int32
	var bF, bG, aL, eg, T, bH, bI, bJ, E, y, bK, eh, ei, bL, U, bM int32
	var bN, ej, ek, el, bO, F, em, en, eo, V, ep, eq, er, aM, es, W int32
	var aN, aO, et, aP, eu, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, t, eC, eD, eE int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	f = l1
	X = l2
	aQ = z
	u = z
	G = z
	Y = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 != 0 {
		goto n
	}
	Z = base.B2i32(e <= 0)
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	H = Z
	ad = Y
q:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto r
	}
	aj = ad
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	a8 = H
	a9 = u
u:
	ak = a8
	al = a9
	am = aj
v:
	ba = 0
	cQ = m.G1
	if cQ == ba {
		r = ak
		aq = al
		ar = am
		w = ba
		goto w
	}
	an = ak
	ao = al
	ap = am
d:
	cR = m.G1
	if cR != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cS
	bc = 1
y:
	r = an
	aq = bb
	ar = ap
	w = bc
w:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bd = w
	be = G
A:
	K = bd
	au = r
	av = aq
	aw = be
	ax = ar
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ay = K
	B = au
	C = av
	L = aw
	c = ax
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	N = L
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aD = C
J:
	dw = m.G1
	if dw == 0 {
		d = aD
		h = N
		goto e
	}
	bn = aD
	bo = N
K:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	bp = 4598323
M:
	d = bn
	h = bp
e:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = ay
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	Q = P
	s = B
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aK = Q
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = aK
	aL = s
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bI = bG
	bJ = f
W:
	E = bI
	y = bJ
	bK = aL
X:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto Y
	}
	bL = 2
	U = bL
	bM = base.B2i32(d == bL)
Z:
	if bM != 0 {
		goto aa
	}
	bN = 1
ab:
	if bN != 0 {
		goto ac
	}
	F = U
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	V = E
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aM = V
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	W = aM
	aN = y
	aO = F
f:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bU
	f = b0
	X = bV
	aQ = bW
	u = bX
	G = bY
	Y = bZ
	goto k
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	Z = aQ
	goto o
p:
	if Z == 0 {
		goto am
	}
	ac = 0
	if e < ac {
		K = e
		au = ac
		av = u
		aw = G
		ax = Y
		goto B
	}
	aT = 2
	ak = ac
	al = aT
	am = aT
	goto v
an:
	H = ca
	ad = aa
	goto q
am:
	aa = 2
	ca = *(*int32)(unsafe.Add(a, uint32(e<<(uint(aa)%32)+f-4)))
	cb = m.G0
	aR = 16
	ab = cb - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	cd = Fn6940(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aR
	if cd != 0 {
		goto an
	}
	an = e
	ao = u
	ap = aa
	goto d
r:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	v = H
	aW = ae
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	af = ae
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	I = aW
	aY = ae
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	J = I
av:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	ag = v
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	A = ag
	a0 = J
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	ah = a0
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(af == 1) != 0 {
		goto aC
	}
	a2 = A
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = ad
		p = 0
		goto a
	}
	aj = ai
	goto s
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = ck
	aW = cl
	goto ap
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	ai = 0
	goto b
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aX
	aY = aX & 32768
	goto at
au:
	if aY != 0 {
		A = v
		a0 = I
		goto az
	}
	J = int32(uint32(I)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cw = Fn3097(m, v, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = v
		a4 = J
		a5 = 0
		goto g
	}
	ag = cw
	goto ax
ay:
	ai = ag
	goto b
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ah = cA
	goto aB
aC:
	m.StepsLeft = b - 1
	cC = Fn3097(m, A, ah)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		a3 = A
		a4 = ah
		a5 = a1
		goto g
	}
	a2 = cC
	goto aD
aE:
	ai = a2
	goto b
t:
	a7 = e - 1
	if a7 != 0 {
		an = a7
		ao = u
		ap = aj
		goto d
	}
	a8 = 0
	a9 = 2
	goto u
x:
	bb = ao
	bc = e
	goto y
z:
	if uint32(r) <= uint32(w) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	as = cU
	at = w + 1
aG:
	cV = base.B2i32(at == r)
	if at == r {
		ay = cV
		B = r
		C = aq
		L = as
		c = ar
		goto F
	}
	bd = r
	be = as
	goto A
aF:
	as = 2
	at = w
	goto aG
C:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 2)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cX = m.G1
	if cX == bf {
		i = K
		j = f
		k = au
		l = av
		n = aw
		o = ax
		p = bf
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch B {
	case 0:
	case 1:
		bn = C
		bo = L
		goto K
	default:
		d = C
		h = L
		goto e
	}
	N = 4598323
	goto H
I:
	bg = 0
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	O = 16921844
	aA = 26
	bh = bg
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bi = bg
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	aB = bh
aM:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto aN
	}
	bl = O
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ay
		j = f
		k = B
		l = C
		n = N
		o = c
		p = 2
		goto a
	}
	aD = bm
	goto J
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	O = c6
	aA = c7
	bh = c8
	goto aI
aQ:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bk
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bm = 0
	goto h
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bi = df
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dh
	goto aM
aN:
	bk = 0
	m.StepsLeft = b - 1
	dj = Fn5906(m, aB, O, aA, bk)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aQ
	}
	bl = dj
	goto aO
aP:
	bm = bl
	goto h
L:
	bp = bo
	goto M
N:
	dz = m.G0
	bq = 16
	aE = dz - bq
	m.G0 = aE
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = br
	dA = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	dB = Fn6940(m, dA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + bq
	P = base.B2i32(dB == 0)
	goto O
P:
	if P != 0 {
		bG = P
		aL = B
		goto U
	}
	dD = base.B2i32(c == 2)
	if c == 2 {
		goto aR
	}
	bs = c
aS:
	Q = bs
	s = dD
	goto Q
aR:
	bs = d
	goto aS
R:
	aF = 0
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	x = Q
	bu = aF
aU:
	dM = m.G1
	if dM == 2 {
		goto aV
	}
	aG = aF
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	R = bu
	bw = aF
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	S = R
a0:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aG == bx) != 0 {
		goto a1
	}
	aH = x
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	D = aH
	by = S
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	aI = by
a6:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bA = D
a8:
	d4 = m.G1
	if d4 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = Q
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aK = aJ
	goto S
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	x = dK
	bu = dL
	goto aU
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aJ = 0
	goto c
aV:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aG = dS
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bv
	bw = bv & 32768
	goto aY
aZ:
	if bw != 0 {
		D = x
		by = R
		goto a4
	}
	S = int32(uint32(R)>>16) & 15
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3097(m, x, S)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = x
		bC = S
		bD = 0
		goto i
	}
	aH = dW
	goto a2
a3:
	aJ = aH
	goto c
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aI = d0
	goto a6
a7:
	m.StepsLeft = b - 1
	d2 = Fn3097(m, D, aI)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d3 = m.G1
	if d3 == bz {
		bB = D
		bC = aI
		bD = bz
		goto i
	}
	bA = d2
	goto a8
a9:
	aJ = bA
	goto c
T:
	bF = base.B2i32(s == 0)
	if s == 0 {
		E = aK
		y = bF
		bK = s
		goto X
	}
	W = 0
	aN = bF
	aO = s
	goto f
V:
	T = 2
	bH = base.B2i32(c != T)
	if c != T {
		W = T
		aN = bH
		aO = aL
		goto f
	}
	bI = T
	bJ = bH
	goto W
Y:
	U = bK
	bM = y
	goto Z
aa:
	bN = eh
	goto ab
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	bO = U
bb:
	F = bO
	goto ad
ba:
	m.StepsLeft = b - 1
	ek = Fn352(m, d, E)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = E
		j = y
		k = U
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	bO = ek
	goto bb
ae:
	m.StepsLeft = b - 1
	en = Fn434(m, F)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	V = en
	goto af
ag:
	m.StepsLeft = b - 1
	eq = Fn379(m, X, V, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = V
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aM = eq
	goto ah
ai:
	m.StepsLeft = b
	return aM
aj:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, W, aP, aP)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == aP {
		i = W
		j = aN
		k = aO
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, e, f int32
	var X, aQ, u, G, Y, b1, b2, b3, b4, b5, b6, b7, g, b8, Z, b9 int32
	var aa, ca, cb, aR, ab, aS, cc, cd, ac, aT, H, ad, ce, aU, ae, cf int32
	var cg, ch, ci, cj, aV, ck, cl, v, aW, cm, cn, co, cp, cq, cr, cs int32
	var af, ct, aX, I, aY, cu, J, cv, aZ, cw, cx, ag, cy, A, a0, cz int32
	var cA, ah, cB, cC, a1, cD, a2, cE, a3, a4, a5, cF, cG, cH, cI, cJ int32
	var cK, a6, cL, cM, cN, ai, cO, aj, cP, a7, a8, a9, ak, al, am, ba int32
	var cQ, an, ao, ap, cR, cS, bb, bc, r, aq, ar, w, cT, cU, as, at int32
	var cV, bd, be, K, au, av, aw, ax, cW, bf, cX, cY, ay, B, C, L int32
	var c, cZ, N, c0, bg, c1, c2, c3, c4, c5, az, c6, c7, c8, O, aA int32
	var bh, c9, da, db, dc, dd, de, df, bi, dg, dh, aB, di, bj, bk, dj int32
	var dk, bl, dl, dm, dn, do, dp, dq, dr, aC, ds, dt, du, bm, dv, aD int32
	var dw, bn, bo, dx, bp, d, h, dy, dz, bq, aE, br, dA, dB, P, dC int32
	var dD, bs, Q, s, dE, aF, dF, dG, dH, dI, dJ, bt, dK, dL, x, bu int32
	var dM, dN, dO, dP, dQ, dR, dS, aG, dT, bv, R, bw, dU, S, dV, bx int32
	var dW, dX, aH, dY, D, by, dZ, d0, aI, d1, d2, bz, d3, bA, d4, bB int32
	var bC, bD, d5, d6, d7, d8, d9, ea, bE, eb, ec, ed, aJ, ee, aK, ef int32
	var bF, bG, aL, eg, T, bH, bI, bJ, E, y, bK, eh, ei, bL, U, bM int32
	var bN, ej, ek, el, bO, F, em, en, eo, V, ep, eq, er, aM, es, W int32
	var aN, aO, et, aP, eu, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, t, eC, eD, eE int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	f = l1
	X = l2
	aQ = z
	u = z
	G = z
	Y = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 != 0 {
		goto n
	}
	Z = base.B2i32(e <= 0)
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	H = Z
	ad = Y
q:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto r
	}
	aj = ad
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	a8 = H
	a9 = u
u:
	ak = a8
	al = a9
	am = aj
v:
	ba = 0
	cQ = m.G1
	if cQ == ba {
		r = ak
		aq = al
		ar = am
		w = ba
		goto w
	}
	an = ak
	ao = al
	ap = am
d:
	cR = m.G1
	if cR != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cS
	bc = 1
y:
	r = an
	aq = bb
	ar = ap
	w = bc
w:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bd = w
	be = G
A:
	K = bd
	au = r
	av = aq
	aw = be
	ax = ar
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ay = K
	B = au
	C = av
	L = aw
	c = ax
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	N = L
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aD = C
J:
	dw = m.G1
	if dw == 0 {
		d = aD
		h = N
		goto e
	}
	bn = aD
	bo = N
K:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	bp = 4598323
M:
	d = bn
	h = bp
e:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = ay
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	Q = P
	s = B
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aK = Q
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = aK
	aL = s
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bI = bG
	bJ = f
W:
	E = bI
	y = bJ
	bK = aL
X:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto Y
	}
	bL = 2
	U = bL
	bM = base.B2i32(d == bL)
Z:
	if bM != 0 {
		goto aa
	}
	bN = 1
ab:
	if bN != 0 {
		goto ac
	}
	F = U
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	V = E
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aM = V
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	W = aM
	aN = y
	aO = F
f:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bU
	f = b0
	X = bV
	aQ = bW
	u = bX
	G = bY
	Y = bZ
	goto k
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	Z = aQ
	goto o
p:
	if Z == 0 {
		goto am
	}
	ac = 0
	if e < ac {
		K = e
		au = ac
		av = u
		aw = G
		ax = Y
		goto B
	}
	aT = 2
	ak = ac
	al = aT
	am = aT
	goto v
an:
	H = ca
	ad = aa
	goto q
am:
	aa = 2
	ca = *(*int32)(unsafe.Add(a, uint32(e<<(uint(aa)%32)+f-4)))
	cb = m.G0
	aR = 16
	ab = cb - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	cd = Fn6940(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aR
	if cd != 0 {
		goto an
	}
	an = e
	ao = u
	ap = aa
	goto d
r:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	v = H
	aW = ae
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	af = ae
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	I = aW
	aY = ae
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	J = I
av:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	ag = v
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	A = ag
	a0 = J
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	ah = a0
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(af == 1) != 0 {
		goto aC
	}
	a2 = A
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = ad
		p = 0
		goto a
	}
	aj = ai
	goto s
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = ck
	aW = cl
	goto ap
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	ai = 0
	goto b
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aX
	aY = aX & 32768
	goto at
au:
	if aY != 0 {
		A = v
		a0 = I
		goto az
	}
	J = int32(uint32(I)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cw = Fn3097(m, v, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = v
		a4 = J
		a5 = 0
		goto g
	}
	ag = cw
	goto ax
ay:
	ai = ag
	goto b
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ah = cA
	goto aB
aC:
	m.StepsLeft = b - 1
	cC = Fn3097(m, A, ah)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		a3 = A
		a4 = ah
		a5 = a1
		goto g
	}
	a2 = cC
	goto aD
aE:
	ai = a2
	goto b
t:
	a7 = e - 1
	if a7 != 0 {
		an = a7
		ao = u
		ap = aj
		goto d
	}
	a8 = 0
	a9 = 2
	goto u
x:
	bb = ao
	bc = e
	goto y
z:
	if uint32(r) <= uint32(w) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	as = cU
	at = w + 1
aG:
	cV = base.B2i32(at == r)
	if at == r {
		ay = cV
		B = r
		C = aq
		L = as
		c = ar
		goto F
	}
	bd = r
	be = as
	goto A
aF:
	as = 2
	at = w
	goto aG
C:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 2)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cX = m.G1
	if cX == bf {
		i = K
		j = f
		k = au
		l = av
		n = aw
		o = ax
		p = bf
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch B {
	case 0:
	case 1:
		bn = C
		bo = L
		goto K
	default:
		d = C
		h = L
		goto e
	}
	N = 4598323
	goto H
I:
	bg = 0
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	O = 16921912
	aA = 31
	bh = bg
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bi = bg
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	aB = bh
aM:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto aN
	}
	bl = O
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ay
		j = f
		k = B
		l = C
		n = N
		o = c
		p = 2
		goto a
	}
	aD = bm
	goto J
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	O = c6
	aA = c7
	bh = c8
	goto aI
aQ:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bk
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bm = 0
	goto h
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bi = df
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dh
	goto aM
aN:
	bk = 0
	m.StepsLeft = b - 1
	dj = Fn5906(m, aB, O, aA, bk)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aQ
	}
	bl = dj
	goto aO
aP:
	bm = bl
	goto h
L:
	bp = bo
	goto M
N:
	dz = m.G0
	bq = 16
	aE = dz - bq
	m.G0 = aE
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = br
	dA = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	dB = Fn6940(m, dA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + bq
	P = base.B2i32(dB == 0)
	goto O
P:
	if P != 0 {
		bG = P
		aL = B
		goto U
	}
	dD = base.B2i32(c == 2)
	if c == 2 {
		goto aR
	}
	bs = c
aS:
	Q = bs
	s = dD
	goto Q
aR:
	bs = d
	goto aS
R:
	aF = 0
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	x = Q
	bu = aF
aU:
	dM = m.G1
	if dM == 2 {
		goto aV
	}
	aG = aF
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	R = bu
	bw = aF
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	S = R
a0:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aG == bx) != 0 {
		goto a1
	}
	aH = x
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	D = aH
	by = S
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	aI = by
a6:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bA = D
a8:
	d4 = m.G1
	if d4 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = Q
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aK = aJ
	goto S
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	x = dK
	bu = dL
	goto aU
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aJ = 0
	goto c
aV:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aG = dS
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bv
	bw = bv & 32768
	goto aY
aZ:
	if bw != 0 {
		D = x
		by = R
		goto a4
	}
	S = int32(uint32(R)>>16) & 15
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3097(m, x, S)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = x
		bC = S
		bD = 0
		goto i
	}
	aH = dW
	goto a2
a3:
	aJ = aH
	goto c
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aI = d0
	goto a6
a7:
	m.StepsLeft = b - 1
	d2 = Fn3097(m, D, aI)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d3 = m.G1
	if d3 == bz {
		bB = D
		bC = aI
		bD = bz
		goto i
	}
	bA = d2
	goto a8
a9:
	aJ = bA
	goto c
T:
	bF = base.B2i32(s == 0)
	if s == 0 {
		E = aK
		y = bF
		bK = s
		goto X
	}
	W = 0
	aN = bF
	aO = s
	goto f
V:
	T = 2
	bH = base.B2i32(c != T)
	if c != T {
		W = T
		aN = bH
		aO = aL
		goto f
	}
	bI = T
	bJ = bH
	goto W
Y:
	U = bK
	bM = y
	goto Z
aa:
	bN = eh
	goto ab
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	bO = U
bb:
	F = bO
	goto ad
ba:
	m.StepsLeft = b - 1
	ek = Fn352(m, d, E)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = E
		j = y
		k = U
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	bO = ek
	goto bb
ae:
	m.StepsLeft = b - 1
	en = Fn435(m, F)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	V = en
	goto af
ag:
	m.StepsLeft = b - 1
	eq = Fn379(m, X, V, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = V
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aM = eq
	goto ah
ai:
	m.StepsLeft = b
	return aM
aj:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, W, aP, aP)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == aP {
		i = W
		j = aN
		k = aO
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, e, f int32
	var X, aQ, u, G, Y, b1, b2, b3, b4, b5, b6, b7, g, b8, Z, b9 int32
	var aa, ca, cb, aR, ab, aS, cc, cd, ac, aT, H, ad, ce, aU, ae, cf int32
	var cg, ch, ci, cj, aV, ck, cl, v, aW, cm, cn, co, cp, cq, cr, cs int32
	var af, ct, aX, I, aY, cu, J, cv, aZ, cw, cx, ag, cy, A, a0, cz int32
	var cA, ah, cB, cC, a1, cD, a2, cE, a3, a4, a5, cF, cG, cH, cI, cJ int32
	var cK, a6, cL, cM, cN, ai, cO, aj, cP, a7, a8, a9, ak, al, am, ba int32
	var cQ, an, ao, ap, cR, cS, bb, bc, r, aq, ar, w, cT, cU, as, at int32
	var cV, bd, be, K, au, av, aw, ax, cW, bf, cX, cY, ay, B, C, L int32
	var c, cZ, N, c0, bg, c1, c2, c3, c4, c5, az, c6, c7, c8, O, aA int32
	var bh, c9, da, db, dc, dd, de, df, bi, dg, dh, aB, di, bj, bk, dj int32
	var dk, bl, dl, dm, dn, do, dp, dq, dr, aC, ds, dt, du, bm, dv, aD int32
	var dw, bn, bo, dx, bp, d, h, dy, dz, bq, aE, br, dA, dB, P, dC int32
	var dD, bs, Q, s, dE, aF, dF, dG, dH, dI, dJ, bt, dK, dL, x, bu int32
	var dM, dN, dO, dP, dQ, dR, dS, aG, dT, bv, R, bw, dU, S, dV, bx int32
	var dW, dX, aH, dY, D, by, dZ, d0, aI, d1, d2, bz, d3, bA, d4, bB int32
	var bC, bD, d5, d6, d7, d8, d9, ea, bE, eb, ec, ed, aJ, ee, aK, ef int32
	var bF, bG, aL, eg, T, bH, bI, bJ, E, y, bK, eh, ei, bL, U, bM int32
	var bN, ej, ek, el, bO, F, em, en, eo, V, ep, eq, er, aM, es, W int32
	var aN, aO, et, aP, eu, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, t, eC, eD, eE int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	f = l1
	X = l2
	aQ = z
	u = z
	G = z
	Y = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 != 0 {
		goto n
	}
	Z = base.B2i32(e <= 0)
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	H = Z
	ad = Y
q:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto r
	}
	aj = ad
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	a8 = H
	a9 = u
u:
	ak = a8
	al = a9
	am = aj
v:
	ba = 0
	cQ = m.G1
	if cQ == ba {
		r = ak
		aq = al
		ar = am
		w = ba
		goto w
	}
	an = ak
	ao = al
	ap = am
d:
	cR = m.G1
	if cR != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cS
	bc = 1
y:
	r = an
	aq = bb
	ar = ap
	w = bc
w:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bd = w
	be = G
A:
	K = bd
	au = r
	av = aq
	aw = be
	ax = ar
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ay = K
	B = au
	C = av
	L = aw
	c = ax
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	N = L
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aD = C
J:
	dw = m.G1
	if dw == 0 {
		d = aD
		h = N
		goto e
	}
	bn = aD
	bo = N
K:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	bp = 4598323
M:
	d = bn
	h = bp
e:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = ay
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	Q = P
	s = B
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aK = Q
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = aK
	aL = s
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bI = bG
	bJ = f
W:
	E = bI
	y = bJ
	bK = aL
X:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto Y
	}
	bL = 2
	U = bL
	bM = base.B2i32(d == bL)
Z:
	if bM != 0 {
		goto aa
	}
	bN = 1
ab:
	if bN != 0 {
		goto ac
	}
	F = U
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	V = E
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aM = V
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	W = aM
	aN = y
	aO = F
f:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bU
	f = b0
	X = bV
	aQ = bW
	u = bX
	G = bY
	Y = bZ
	goto k
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	Z = aQ
	goto o
p:
	if Z == 0 {
		goto am
	}
	ac = 0
	if e < ac {
		K = e
		au = ac
		av = u
		aw = G
		ax = Y
		goto B
	}
	aT = 2
	ak = ac
	al = aT
	am = aT
	goto v
an:
	H = ca
	ad = aa
	goto q
am:
	aa = 2
	ca = *(*int32)(unsafe.Add(a, uint32(e<<(uint(aa)%32)+f-4)))
	cb = m.G0
	aR = 16
	ab = cb - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	cd = Fn6940(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aR
	if cd != 0 {
		goto an
	}
	an = e
	ao = u
	ap = aa
	goto d
r:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	v = H
	aW = ae
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	af = ae
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	I = aW
	aY = ae
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	J = I
av:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	ag = v
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	A = ag
	a0 = J
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	ah = a0
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(af == 1) != 0 {
		goto aC
	}
	a2 = A
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = ad
		p = 0
		goto a
	}
	aj = ai
	goto s
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = ck
	aW = cl
	goto ap
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	ai = 0
	goto b
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aX
	aY = aX & 32768
	goto at
au:
	if aY != 0 {
		A = v
		a0 = I
		goto az
	}
	J = int32(uint32(I)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cw = Fn3097(m, v, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = v
		a4 = J
		a5 = 0
		goto g
	}
	ag = cw
	goto ax
ay:
	ai = ag
	goto b
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ah = cA
	goto aB
aC:
	m.StepsLeft = b - 1
	cC = Fn3097(m, A, ah)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		a3 = A
		a4 = ah
		a5 = a1
		goto g
	}
	a2 = cC
	goto aD
aE:
	ai = a2
	goto b
t:
	a7 = e - 1
	if a7 != 0 {
		an = a7
		ao = u
		ap = aj
		goto d
	}
	a8 = 0
	a9 = 2
	goto u
x:
	bb = ao
	bc = e
	goto y
z:
	if uint32(r) <= uint32(w) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	as = cU
	at = w + 1
aG:
	cV = base.B2i32(at == r)
	if at == r {
		ay = cV
		B = r
		C = aq
		L = as
		c = ar
		goto F
	}
	bd = r
	be = as
	goto A
aF:
	as = 2
	at = w
	goto aG
C:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 2)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cX = m.G1
	if cX == bf {
		i = K
		j = f
		k = au
		l = av
		n = aw
		o = ax
		p = bf
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch B {
	case 0:
	case 1:
		bn = C
		bo = L
		goto K
	default:
		d = C
		h = L
		goto e
	}
	N = 4598323
	goto H
I:
	bg = 0
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	O = 16893317
	aA = 30
	bh = bg
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bi = bg
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	aB = bh
aM:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto aN
	}
	bl = O
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ay
		j = f
		k = B
		l = C
		n = N
		o = c
		p = 2
		goto a
	}
	aD = bm
	goto J
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	O = c6
	aA = c7
	bh = c8
	goto aI
aQ:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bk
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bm = 0
	goto h
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bi = df
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dh
	goto aM
aN:
	bk = 0
	m.StepsLeft = b - 1
	dj = Fn5906(m, aB, O, aA, bk)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aQ
	}
	bl = dj
	goto aO
aP:
	bm = bl
	goto h
L:
	bp = bo
	goto M
N:
	dz = m.G0
	bq = 16
	aE = dz - bq
	m.G0 = aE
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = br
	dA = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	dB = Fn6940(m, dA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + bq
	P = base.B2i32(dB == 0)
	goto O
P:
	if P != 0 {
		bG = P
		aL = B
		goto U
	}
	dD = base.B2i32(c == 2)
	if c == 2 {
		goto aR
	}
	bs = c
aS:
	Q = bs
	s = dD
	goto Q
aR:
	bs = d
	goto aS
R:
	aF = 0
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	x = Q
	bu = aF
aU:
	dM = m.G1
	if dM == 2 {
		goto aV
	}
	aG = aF
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	R = bu
	bw = aF
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	S = R
a0:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aG == bx) != 0 {
		goto a1
	}
	aH = x
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	D = aH
	by = S
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	aI = by
a6:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bA = D
a8:
	d4 = m.G1
	if d4 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = Q
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aK = aJ
	goto S
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	x = dK
	bu = dL
	goto aU
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aJ = 0
	goto c
aV:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aG = dS
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bv
	bw = bv & 32768
	goto aY
aZ:
	if bw != 0 {
		D = x
		by = R
		goto a4
	}
	S = int32(uint32(R)>>16) & 15
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3097(m, x, S)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = x
		bC = S
		bD = 0
		goto i
	}
	aH = dW
	goto a2
a3:
	aJ = aH
	goto c
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aI = d0
	goto a6
a7:
	m.StepsLeft = b - 1
	d2 = Fn3097(m, D, aI)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d3 = m.G1
	if d3 == bz {
		bB = D
		bC = aI
		bD = bz
		goto i
	}
	bA = d2
	goto a8
a9:
	aJ = bA
	goto c
T:
	bF = base.B2i32(s == 0)
	if s == 0 {
		E = aK
		y = bF
		bK = s
		goto X
	}
	W = 0
	aN = bF
	aO = s
	goto f
V:
	T = 2
	bH = base.B2i32(c != T)
	if c != T {
		W = T
		aN = bH
		aO = aL
		goto f
	}
	bI = T
	bJ = bH
	goto W
Y:
	U = bK
	bM = y
	goto Z
aa:
	bN = eh
	goto ab
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	bO = U
bb:
	F = bO
	goto ad
ba:
	m.StepsLeft = b - 1
	ek = Fn352(m, d, E)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = E
		j = y
		k = U
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	bO = ek
	goto bb
ae:
	m.StepsLeft = b - 1
	en = Fn438(m, F)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	V = en
	goto af
ag:
	m.StepsLeft = b - 1
	eq = Fn379(m, X, V, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = V
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aM = eq
	goto ah
ai:
	m.StepsLeft = b
	return aM
aj:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, W, aP, aP)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == aP {
		i = W
		j = aN
		k = aO
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, e, f int32
	var X, aQ, u, G, Y, b1, b2, b3, b4, b5, b6, b7, g, b8, Z, b9 int32
	var aa, ca, cb, aR, ab, aS, cc, cd, ac, aT, H, ad, ce, aU, ae, cf int32
	var cg, ch, ci, cj, aV, ck, cl, v, aW, cm, cn, co, cp, cq, cr, cs int32
	var af, ct, aX, I, aY, cu, J, cv, aZ, cw, cx, ag, cy, A, a0, cz int32
	var cA, ah, cB, cC, a1, cD, a2, cE, a3, a4, a5, cF, cG, cH, cI, cJ int32
	var cK, a6, cL, cM, cN, ai, cO, aj, cP, a7, a8, a9, ak, al, am, ba int32
	var cQ, an, ao, ap, cR, cS, bb, bc, r, aq, ar, w, cT, cU, as, at int32
	var cV, bd, be, K, au, av, aw, ax, cW, bf, cX, cY, ay, B, C, L int32
	var c, cZ, N, c0, bg, c1, c2, c3, c4, c5, az, c6, c7, c8, O, aA int32
	var bh, c9, da, db, dc, dd, de, df, bi, dg, dh, aB, di, bj, bk, dj int32
	var dk, bl, dl, dm, dn, do, dp, dq, dr, aC, ds, dt, du, bm, dv, aD int32
	var dw, bn, bo, dx, bp, d, h, dy, dz, bq, aE, br, dA, dB, P, dC int32
	var dD, bs, Q, s, dE, aF, dF, dG, dH, dI, dJ, bt, dK, dL, x, bu int32
	var dM, dN, dO, dP, dQ, dR, dS, aG, dT, bv, R, bw, dU, S, dV, bx int32
	var dW, dX, aH, dY, D, by, dZ, d0, aI, d1, d2, bz, d3, bA, d4, bB int32
	var bC, bD, d5, d6, d7, d8, d9, ea, bE, eb, ec, ed, aJ, ee, aK, ef int32
	var bF, bG, aL, eg, T, bH, bI, bJ, E, y, bK, eh, ei, bL, U, bM int32
	var bN, ej, ek, el, bO, F, em, en, eo, V, ep, eq, er, aM, es, W int32
	var aN, aO, et, aP, eu, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, t, eC, eD, eE int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	f = l1
	X = l2
	aQ = z
	u = z
	G = z
	Y = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 != 0 {
		goto n
	}
	Z = base.B2i32(e <= 0)
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	H = Z
	ad = Y
q:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto r
	}
	aj = ad
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	a8 = H
	a9 = u
u:
	ak = a8
	al = a9
	am = aj
v:
	ba = 0
	cQ = m.G1
	if cQ == ba {
		r = ak
		aq = al
		ar = am
		w = ba
		goto w
	}
	an = ak
	ao = al
	ap = am
d:
	cR = m.G1
	if cR != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cS
	bc = 1
y:
	r = an
	aq = bb
	ar = ap
	w = bc
w:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bd = w
	be = G
A:
	K = bd
	au = r
	av = aq
	aw = be
	ax = ar
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ay = K
	B = au
	C = av
	L = aw
	c = ax
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	N = L
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aD = C
J:
	dw = m.G1
	if dw == 0 {
		d = aD
		h = N
		goto e
	}
	bn = aD
	bo = N
K:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	bp = 4598323
M:
	d = bn
	h = bp
e:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = ay
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	Q = P
	s = B
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aK = Q
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = aK
	aL = s
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bI = bG
	bJ = f
W:
	E = bI
	y = bJ
	bK = aL
X:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto Y
	}
	bL = 2
	U = bL
	bM = base.B2i32(d == bL)
Z:
	if bM != 0 {
		goto aa
	}
	bN = 1
ab:
	if bN != 0 {
		goto ac
	}
	F = U
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	V = E
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aM = V
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	W = aM
	aN = y
	aO = F
f:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bU
	f = b0
	X = bV
	aQ = bW
	u = bX
	G = bY
	Y = bZ
	goto k
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	Z = aQ
	goto o
p:
	if Z == 0 {
		goto am
	}
	ac = 0
	if e < ac {
		K = e
		au = ac
		av = u
		aw = G
		ax = Y
		goto B
	}
	aT = 2
	ak = ac
	al = aT
	am = aT
	goto v
an:
	H = ca
	ad = aa
	goto q
am:
	aa = 2
	ca = *(*int32)(unsafe.Add(a, uint32(e<<(uint(aa)%32)+f-4)))
	cb = m.G0
	aR = 16
	ab = cb - aR
	m.G0 = ab
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	cd = Fn6940(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aR
	if cd != 0 {
		goto an
	}
	an = e
	ao = u
	ap = aa
	goto d
r:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	v = H
	aW = ae
ap:
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	af = ae
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	I = aW
	aY = ae
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	J = I
av:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	ag = v
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	A = ag
	a0 = J
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	ah = a0
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(af == 1) != 0 {
		goto aC
	}
	a2 = A
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = ad
		p = 0
		goto a
	}
	aj = ai
	goto s
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = ck
	aW = cl
	goto ap
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	ai = 0
	goto b
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aX
	aY = aX & 32768
	goto at
au:
	if aY != 0 {
		A = v
		a0 = I
		goto az
	}
	J = int32(uint32(I)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	cw = Fn3097(m, v, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = v
		a4 = J
		a5 = 0
		goto g
	}
	ag = cw
	goto ax
ay:
	ai = ag
	goto b
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ah = cA
	goto aB
aC:
	m.StepsLeft = b - 1
	cC = Fn3097(m, A, ah)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		a3 = A
		a4 = ah
		a5 = a1
		goto g
	}
	a2 = cC
	goto aD
aE:
	ai = a2
	goto b
t:
	a7 = e - 1
	if a7 != 0 {
		an = a7
		ao = u
		ap = aj
		goto d
	}
	a8 = 0
	a9 = 2
	goto u
x:
	bb = ao
	bc = e
	goto y
z:
	if uint32(r) <= uint32(w) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	as = cU
	at = w + 1
aG:
	cV = base.B2i32(at == r)
	if at == r {
		ay = cV
		B = r
		C = aq
		L = as
		c = ar
		goto F
	}
	bd = r
	be = as
	goto A
aF:
	as = 2
	at = w
	goto aG
C:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 2)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cX = m.G1
	if cX == bf {
		i = K
		j = f
		k = au
		l = av
		n = aw
		o = ax
		p = bf
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch B {
	case 0:
	case 1:
		bn = C
		bo = L
		goto K
	default:
		d = C
		h = L
		goto e
	}
	N = 4598323
	goto H
I:
	bg = 0
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	O = 16921844
	aA = 26
	bh = bg
aI:
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	bi = bg
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	aB = bh
aM:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto aN
	}
	bl = O
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ay
		j = f
		k = B
		l = C
		n = N
		o = c
		p = 2
		goto a
	}
	aD = bm
	goto J
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	O = c6
	aA = c7
	bh = c8
	goto aI
aQ:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bk
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bm = 0
	goto h
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bi = df
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dh
	goto aM
aN:
	bk = 0
	m.StepsLeft = b - 1
	dj = Fn5906(m, aB, O, aA, bk)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aQ
	}
	bl = dj
	goto aO
aP:
	bm = bl
	goto h
L:
	bp = bo
	goto M
N:
	dz = m.G0
	bq = 16
	aE = dz - bq
	m.G0 = aE
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = br
	dA = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	dB = Fn6940(m, dA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + bq
	P = base.B2i32(dB == 0)
	goto O
P:
	if P != 0 {
		bG = P
		aL = B
		goto U
	}
	dD = base.B2i32(c == 2)
	if c == 2 {
		goto aR
	}
	bs = c
aS:
	Q = bs
	s = dD
	goto Q
aR:
	bs = d
	goto aS
R:
	aF = 0
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	x = Q
	bu = aF
aU:
	dM = m.G1
	if dM == 2 {
		goto aV
	}
	aG = aF
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	R = bu
	bw = aF
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	S = R
a0:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aG == bx) != 0 {
		goto a1
	}
	aH = x
a2:
	dY = m.G1
	if dY == 0 {
		goto a3
	}
	D = aH
	by = S
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	aI = by
a6:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bA = D
a8:
	d4 = m.G1
	if d4 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		i = Q
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aK = aJ
	goto S
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bt)))
	dL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	x = dK
	bu = dL
	goto aU
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aJ = 0
	goto c
aV:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aG = dS
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bv
	bw = bv & 32768
	goto aY
aZ:
	if bw != 0 {
		D = x
		by = R
		goto a4
	}
	S = int32(uint32(R)>>16) & 15
	goto a0
a1:
	m.StepsLeft = b - 1
	dW = Fn3097(m, x, S)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bB = x
		bC = S
		bD = 0
		goto i
	}
	aH = dW
	goto a2
a3:
	aJ = aH
	goto c
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aI = d0
	goto a6
a7:
	m.StepsLeft = b - 1
	d2 = Fn3097(m, D, aI)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d3 = m.G1
	if d3 == bz {
		bB = D
		bC = aI
		bD = bz
		goto i
	}
	bA = d2
	goto a8
a9:
	aJ = bA
	goto c
T:
	bF = base.B2i32(s == 0)
	if s == 0 {
		E = aK
		y = bF
		bK = s
		goto X
	}
	W = 0
	aN = bF
	aO = s
	goto f
V:
	T = 2
	bH = base.B2i32(c != T)
	if c != T {
		W = T
		aN = bH
		aO = aL
		goto f
	}
	bI = T
	bJ = bH
	goto W
Y:
	U = bK
	bM = y
	goto Z
aa:
	bN = eh
	goto ab
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	bO = U
bb:
	F = bO
	goto ad
ba:
	m.StepsLeft = b - 1
	ek = Fn352(m, d, E)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = E
		j = y
		k = U
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	bO = ek
	goto bb
ae:
	m.StepsLeft = b - 1
	en = Fn439(m, F)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	V = en
	goto af
ag:
	m.StepsLeft = b - 1
	eq = Fn379(m, X, V, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = V
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aM = eq
	goto ah
ai:
	m.StepsLeft = b
	return aM
aj:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, W, aP, aP)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == aP {
		i = W
		j = aN
		k = aO
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn473(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a2, a3, a4, a5, a6, r, a7, a8, a9, ba, bb, bc, N, O, aA int32
	var s, aB, ae, bd, be, bf, bg, bh, bi, bj, t, bk, bl, af, d, k int32
	var bm, aC, aD, aE, bn, bo, ag, bp, bq, aF, br, P, g, bs, y, bt int32
	var bu, bv, bw, bx, z, by, bz, bA, bB, bC, u, aG, ah, aH, v, bD int32
	var bE, bF, bG, bH, bI, bJ, A, bK, bL, aI, aJ, Q, l, bM, aK, bN int32
	var bO, e, bP, w, bQ, bR, aL, aM, ai, B, C, bS, R, aj, ak, bT int32
	var aN, bU, bV, aO, bW, bX, al, bY, aP, bZ, am, aQ, aR, b0, b1, b2 int32
	var S, T, U, b3, b4, b5, V, W, X, Y, Z, b6, b7, b8, b9, ca int32
	var cb, D, cc, cd, ce, aS, aT, cf, f, cg, E, ch, ci, aU, aV, an int32
	var aa, h, cj, ab, ao, ap, ck, cl, cm, aW, cn, aX, co, c, cp, i int32
	var j, cq, cr, cs, ct, aY, aq, F, aZ, ar, ac, a0, cu, cv, n, o int32
	var p, a1, cw, as, at, au, av, cx, cy, cz, aw, cA, ax, ad, ay, az int32
	var cB, cC, cD, G, H, I, J, K, L, cE, cF, cG, cH, cI, cJ, x int32
	var cK, cL, cM int32
	var cN int64
	q = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	N = l0
	O = q
	aA = q
	s = q
	aB = q
	ae = q
j:
	bd = m.G1
	if bd == 2 {
		goto k
	}
	t = q
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	d = aA
	k = aB
n:
	bm = m.G1
	aC = 0
	if base.B2i32(bm == aC)|base.B2i32(t == aC) != 0 {
		goto o
	}
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	P = N
	g = ae
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	f = O
t:
	cg = m.G1
	if cg != 0 {
		goto u
	}
	E = f & 3
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	an = E
	aa = s
	h = k
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	ap = an
z:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	aW = ap
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	as = aW
	at = f
	au = aa
	av = h
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(t == 3) != 0 {
		goto G
	}
	aw = as
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	ax = aw
	ad = at
	ay = au
	az = av
e:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(t == 4) != 0 {
		goto J
	}
K:
	cD = m.G1
	if cD == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = a7
	O = bc
	aA = a8
	s = a9
	aB = ba
	ae = bb
	goto j
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = L
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = K
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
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
	t = bj
	goto l
m:
	bl = m.G0
	af = bl - 32
	m.G0 = af
	d = af
	k = af + 24
	goto n
o:
	aD = 0
	aE = 1
	m.StepsLeft = b - 1
	Fn514(m, k, N, aD, aE)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == aE {
		G = N
		H = O
		I = s
		J = k
		K = ae
		L = aD
		goto b
	}
	goto p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aF = 9
	br = base.I32_div_u_s(bq*aF+8, aF)
	P = br
	g = ag
	goto r
s:
	y = 0
	bt = m.G1
	if bt == 2 {
		goto M
	}
	u = P
	aG = y
	ah = y
	aH = y
	v = y
N:
	bD = m.G1
	if bD == 2 {
		goto O
	}
	A = y
P:
	bK = m.G1
	if bK == 0 {
		goto Q
	}
	Q = aG
	l = aH
R:
	bM = m.G1
	aK = 0
	if base.B2i32(bM == aK)|base.B2i32(A == aK) != 0 {
		goto S
	}
	e = ah
T:
	bP = m.G1
	if bP != 0 {
		goto U
	}
	w = base.B2i32(e == 0)
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	ai = w
	B = l
	C = v
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	ak = ai
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(A == 1) != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	aO = ak
ad:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto ae
	}
	al = e + 20
	if C&1 != 0 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(al)))
	aP = bY
ag:
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	am = al
	aQ = bZ & 8
ah:
	if aQ != 0 {
		goto ai
	}
	aR = 1
aj:
	if aR != 0 {
		goto ak
	}
al:
	b2 = m.G1
	if b2 == 0 {
		goto am
	}
	S = am
	T = B
	U = C
d:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(A == 3) != 0 {
		goto an
	}
ao:
	b5 = m.G1
	if b5 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cf = m.G1
	if cf == aT {
		G = P
		H = O
		I = s
		J = k
		K = g
		L = aT
		goto b
	}
	f = aS
	goto t
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	u = by
	aG = bz
	ah = bC
	aH = bA
	v = bB
	goto N
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = Z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	aS = 0
	goto f
O:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	A = bJ
	goto P
Q:
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = 1
	if uint32(u) <= uint32(aI) {
		goto aq
	}
	aJ = u
ar:
	Q = bL
	l = aJ<<2 + 16
	goto R
aq:
	aJ = aI
	goto ar
S:
	m.StepsLeft = b - 1
	bN = Fn2825(m, Q, l, 17175504)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		V = Q
		W = ah
		X = l
		Y = v
		Z = 0
		goto c
	}
	e = bN
	goto T
U:
	w = Q
	goto V
W:
	if w != 0 {
		S = w
		T = l
		U = v
		goto d
	}
	if e&3 != 0 {
		S = w
		T = l
		U = v
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR&31 != 12 {
		S = w
		T = l
		U = v
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = aL & -2
	ai = aM
	B = aM
	C = aL
	goto X
Y:
	R = ai
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 17175504 {
		aO = R
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if aj != 0 {
		R = aj
		goto as
	}
	ak = aj
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17175504)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bU = m.G1
	if bU == aN {
		V = ak
		W = e
		X = B
		Y = C
		Z = aN
		goto c
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	am = aO
	aQ = u
	goto ah
af:
	aP = al
	goto ag
ai:
	aR = bW
	goto aj
ak:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto at
	}
au:
	goto al
at:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		V = am
		W = e
		X = B
		Y = C
		Z = 2
		goto c
	}
	goto au
am:
	aS = e
	goto f
an:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16837940)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		V = S
		W = e
		X = T
		Y = U
		Z = 3
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	E = P
	goto v
w:
	if E != 0 {
		ax = E
		ad = f
		ay = s
		az = k
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if ci&31 != 12 {
		ax = E
		ad = f
		ay = s
		az = k
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = aU & -2
	an = aV
	aa = aU
	h = aV
	goto x
y:
	ab = an
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17175504 {
		aW = ab
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if ao != 0 {
		ab = ao
		goto av
	}
	ap = ao
	goto z
A:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17175504)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		G = ap
		H = f
		I = aa
		J = h
		K = g
		L = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aX = f + 20
	if aa&1 == 0 {
		goto aw
	}
	c = aX
ax:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	j = base.I32_extend16_s(i)
	switch i {
	case 0:
		goto ay
	case 1:
		goto g
	case 2:
		goto az
	case 3:
		goto h
	default:
	}
	switch i - 65533 {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
az:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ct
	if j <= 0 {
		goto aA
	}
	aY = -2
aB:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aY)
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = base.B2i32(uint32(aq) < uint32(F))
	if uint32(aq) < uint32(F) {
		goto aC
	}
	ar = F
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	ac = ar << 2
	if ac == 0 {
		n = ac
		o = F
		p = aZ
		goto a
	}
	a0 = 16
	base.MemoryCopy(m, c+a0, g+a0, ac)
	n = ac
	o = F
	p = aZ
a:
	a1 = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	cw = *(*int32)(unsafe.Add(a, uint32(a1)))
	cN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cN
	as = cw
	at = n
	au = o
	av = p
	goto F
aw:
	co = *(*int32)(unsafe.Add(a, uint32(aX)))
	c = co
	goto ax
g:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if j <= 0 {
		goto aE
	}
	cv = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cv)
	n = i
	o = j
	p = h
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if j <= 0 {
		goto aF
	}
	cs = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cs)
	n = i
	o = j
	p = h
	goto a
ay:
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cq)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	n = i
	o = j
	p = h
	goto a
aF:
	cr = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cr)
	n = i
	o = j
	p = h
	goto a
aA:
	aY = 2
	goto aB
aC:
	ar = aq
	goto aD
aE:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cu)
	n = i
	o = j
	p = h
	goto a
G:
	m.StepsLeft = b - 1
	cy = Fn511(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		G = as
		H = at
		I = au
		J = av
		K = g
		L = 3
		goto b
	}
	aw = cy
	goto H
I:
	m.G0 = d + 32
	m.StepsLeft = b
	return aw
J:
	m.StepsLeft = b - 1
	Fn2372(m, ad, 16837940)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		G = ax
		H = ad
		I = ay
		J = az
		K = g
		L = 4
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bp, bq, br, bs, bt, t, bu, bv, bw, bx, by, E, av, u, aw int32
	var v, bz, bA, bB, bC, bD, bE, bF, f, bG, bH, ax, d, i, bI, F int32
	var bJ, ay, az, aA, bK, bL, w, bM, aB, x, aC, aD, bN, G, H, I int32
	var g, ab, bO, J, bP, bQ, bR, bS, bT, K, bU, bV, bW, bX, L, ac int32
	var aE, aF, bY, bZ, b0, b1, b2, b3, b4, aG, b5, b6, b7, ad, ae, b8 int32
	var aH, b9, ca, aI, cb, cc, cd, ce, cf, cg, ch, N, ci, cj, ck, aJ int32
	var aK, cl, y, cm, aL, cn, co, aM, cp, cq, cr, aN, c, af, O, cs int32
	var ag, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC, cD, h, P, ah int32
	var Q, aO, aP, cE, cF, cG, cH, cI, cJ, cK, aQ, cL, cM, aR, R, e int32
	var cN, aS, aT, cO, aU, ai, aj, ak, cP, aV, cQ, cR, al, cS, cT, cU int32
	var am, cV, cW, cX, cY, cZ, c0, c1, k, c2, c3, c4, aW, c5, aX, c6 int32
	var c7, S, c8, T, c9, aY, U, da, an, l, aZ, a0, a1, a2, ao, a3 int32
	var a4, a5, ap, a6, a7, db, z, aq, dc, dd, A, B, de, a8, df, dg int32
	var dh, di, V, dj, W, dk, a9, X, dl, ar, n, ba, bb, bc, bd, as int32
	var be, bf, bg, at, bh, bi, dm, C, bj, Y, Z, dn, do, dp, bk, dq int32
	var dr, au, bl, bm, bn, ds, bo, dt, du, o, p, q, r, s, dv, dw int32
	var dx, dy, dz, dA, D, dB, dC, dD int32
	aa = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	E = l0
	av = l1
	u = l2
	aw = aa
	v = aa
k:
	bz = m.G1
	if bz == 2 {
		goto l
	}
	f = aa
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	d = av
	i = aw
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	F = E
q:
	bJ = m.G1
	ay = 0
	if base.B2i32(bJ == ay)|base.B2i32(f == ay) != 0 {
		goto r
	}
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	I = F
	g = u
	ab = i
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	y = I
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	c = y
	af = ab
	O = v
y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aX = af
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
	A = aX
	B = O
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	Y = c
	Z = g
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	bk = Y
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	au = bk
	bl = Z
	bm = A
	bn = B
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = bu
	av = by
	u = bv
	aw = bw
	v = bx
	goto k
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	m.StepsLeft = b
	return 0
l:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	f = bF
	goto m
n:
	bH = m.G0
	ax = bH - 32
	m.G0 = ax
	d = ax
	i = base.B2i32(2 <= uint32(E))
	goto o
p:
	if i != 0 {
		au = E
		bl = u
		bm = i
		bn = v
		goto K
	}
	F = d + 24
	goto q
r:
	az = 0
	aA = 1
	m.StepsLeft = b - 1
	Fn514(m, F, u, az, aA)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aA {
		o = F
		p = u
		q = i
		r = v
		s = az
		goto a
	}
	goto s
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM
	if w == 0 {
		goto O
	}
	aB = 82
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	switch x {
	case 0, 3:
		G = aB
		H = x
		goto f
	case 1, 2:
		aD = x
		goto P
	default:
	}
	aC = base.B2i32(x == 65533)
	if x == 65533 {
		G = aB
		H = aC
		goto f
	}
	aD = aC
P:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = bN*9 + 75
	H = aD
f:
	I = G
	g = w
	ab = H
	goto u
O:
	G = 74
	H = i
	goto f
v:
	J = 0
	bP = m.G1
	if bP == 2 {
		goto Q
	}
	L = J
	ac = I
	aE = J
	aF = J
R:
	bY = m.G1
	if bY == 2 {
		goto S
	}
	aG = J
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	ad = aE
	ae = aF
V:
	b8 = m.G1
	aH = 0
	if base.B2i32(b8 == aH)|base.B2i32(aG == aH) != 0 {
		goto W
	}
	aI = L
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = 1
	cl = m.G1
	if cl == aK {
		o = I
		p = g
		q = ab
		r = v
		s = aK
		goto a
	}
	y = aJ
	goto w
Q:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bU
	ac = bV
	aE = bX
	aF = bW
	goto R
Z:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ad
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aJ = 0
	goto g
S:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aG = b4
	goto T
U:
	b6 = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = b7
	ae = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn5881(m, ad, L, ac, ae)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Z
	}
	aI = b9
	goto X
Y:
	aJ = aI
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	aL = y + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if cn&32 != 0 {
		goto aa
	}
	aM = aL
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = cr * 9
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	c = aM
	af = aN
	O = cq
	goto y
aa:
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = co
	goto ab
z:
	ag = 0
	ct = m.G1
	if ct == 2 {
		goto ac
	}
	h = c
	P = O
	ah = 16915706
	Q = d
	aO = ag
	aP = ag
ad:
	cE = m.G1
	if cE == 2 {
		goto ae
	}
	aQ = ag
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	R = aO
	e = aP
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
	aj = P
	ak = R
aj:
	cP = m.G1
	aV = 0
	if base.B2i32(cP == aV)|base.B2i32(aQ == aV) != 0 {
		goto ak
	}
	al = ak
al:
	cS = m.G1
	if cS == 0 {
		goto am
	}
an:
	am = al
h:
	cV = m.G1
	if cV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G1
	if c5 == 1 {
		o = c
		p = g
		q = af
		r = O
		s = 2
		goto a
	}
	aX = aW
	goto A
ac:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = cy
	P = cz
	ah = cA
	Q = cB
	aO = cD
	aP = cC
	goto ad
ap:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	aW = 0
	goto i
ae:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aQ = cK
	goto af
ag:
	cM = m.G0
	aR = cM - 32
	m.G0 = aR
	R = base.B2i32(h == 0)
	e = aR
	goto ah
ai:
	if R == 0 {
		goto aq
	}
	aT = R
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	cO = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3467
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aU
	if h != 0 {
		goto as
	}
	ai = aU
at:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	aj = e + 4
	ak = aT
	goto aj
aq:
	aS = -1
	if P <= 0 {
		am = aS
		goto h
	}
	aT = aS
	goto ar
as:
	ai = P - 1
	goto at
ak:
	m.StepsLeft = b - 1
	cQ = Fn5797(m, aj, ah, Q)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ap
	}
	al = cQ
	goto al
am:
	if h == 0 {
		am = al
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(cU)
	goto an
ao:
	m.G0 = e + 32
	aW = am
	goto i
B:
	if c&3 == 0 {
		l = c
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c7 == 0 {
		goto au
	}
	S = c + 1
	if S&3 == 0 {
		l = S
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c8 == 0 {
		z = S
		goto c
	}
	T = c + 2
	if T&3 == 0 {
		l = T
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c9 == 0 {
		z = T
		goto c
	}
	aY = 3
	U = c + aY
	if U&aY == 0 {
		l = U
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if da == 0 {
		z = U
		goto c
	}
	an = c + 4
	if an&3 != 0 {
		z = an
		goto c
	}
	l = an
b:
	aZ = l - 5
	a0 = l - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ao = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ao
		goto av
	}
	a5 = a2
	ap = ao
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if db != 0 {
		a5 = a7
		ap = ap + a6
		goto aw
	}
	z = a7
c:
	aq = z - c
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	A = dd - aq
	B = aq + c
	goto C
au:
	aq = 0
	goto ax
D:
	a8 = 0
	m.StepsLeft = b - 1
	Fn520(m, g, B, A, a8, a8)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = c
		p = g
		q = A
		r = B
		s = 3
		goto a
	}
	goto E
F:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c&3 == 0 {
		n = c
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if di == 0 {
		goto ay
	}
	V = c + 1
	if V&3 == 0 {
		n = V
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dj == 0 {
		C = V
		goto e
	}
	W = c + 2
	if W&3 == 0 {
		n = W
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dk == 0 {
		C = W
		goto e
	}
	a9 = 3
	X = c + a9
	if X&a9 == 0 {
		n = X
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dl == 0 {
		C = X
		goto e
	}
	ar = c + 4
	if ar&3 != 0 {
		C = ar
		goto e
	}
	n = ar
d:
	ba = n - 5
	bb = n - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 4
	bd = ba + bc
	as = bb + bc
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	bf = -2139062144
	if (16843008-be|be)&bf == bf {
		ba = bd
		bb = as
		goto az
	}
	bg = bd
	at = as
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	bi = bg + bh
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dm != 0 {
		bg = bi
		at = at + bh
		goto aA
	}
	C = bi
e:
	bj = C - c
aB:
	Y = bj
	Z = dh
	goto G
ay:
	bj = 0
	goto aB
H:
	m.StepsLeft = b - 1
	do = Fn5882(m, Z, Y)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = Y
		p = Z
		q = A
		r = B
		s = 4
		goto a
	}
	bk = do
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	dr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.G0 = d + 32
	m.StepsLeft = b
	return dr
L:
	bo = 1
	m.StepsLeft = b - 1
	Fn6954(m, au, 0, bo)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bo {
		o = au
		p = bl
		q = bm
		r = bn
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn511(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, cU, cV, cW, cX, cY, V, cZ, c0, c1, c2, d, bR, W, bS, c3 int32
	var c4, c5, c6, c7, c8, c9, c, da, db, bT, dc, dd, D, j, de, df int32
	var bU, aX, bV, dg, dh, di, X, Y, dj, bW, bX, dk, dl, dm, dn, do int32
	var aY, dp, dq, dr, Z, aa, bY, ds, dt, du, dv, dw, dx, dy, bZ, dz int32
	var dA, b0, E, dB, b1, dC, dD, aZ, dE, dF, dG, dH, b2, dI, dJ, b3 int32
	var a0, dK, dL, dM, dN, dO, dP, a1, dQ, dR, dS, b4, dT, p, dU, b5 int32
	var ab, dV, a2, dW, dX, dY, dZ, d0, a3, d1, d2, d3, ac, b6, b7, d4 int32
	var d5, d6, d7, d8, d9, ea, ad, eb, ec, a4, k, ae, ed, b8, ee, ef int32
	var t, eg, eh, af, ei, ej, ag, ah, ek, b9, el, em, F, u, en, eo int32
	var ai, ep, eq, er, a5, a6, es, a7, a8, a9, ba, et, eu, ev, ew, ex int32
	var ey, bb, ez, eA, eB, ca, cb, eC, aj, eD, eE, eF, ak, bc, eG, eH int32
	var eI, v, cc, cd, eJ, eK, ce, bd, cf, eL, eM, eN, al, am, eO, cg int32
	var eP, eQ, eR, eS, eT, be, eU, eV, eW, an, ao, ch, eX, eY, eZ, e0 int32
	var e1, e2, e3, ci, e4, e5, cj, G, e6, ck, e7, e8, bf, e9, fa, fb int32
	var fc, cl, fd, fe, cm, bg, ff, fg, fh, fi, fj, fk, bh, fl, fm, fn int32
	var cn, fo, q, fp, co, ap, fq, bi, fr, fs, ft, fu, fv, bj, fw, fx int32
	var fy, aq, cp, cq, fz, fA, fB, fC, fD, fE, fF, ar, fG, fH, bk, l int32
	var as, fI, cr, fJ, fK, w, fL, fM, at, fN, fO, au, av, fP, cs, fQ int32
	var fR, H, x, fS, fT, aw, fU, fV, fW, bl, bm, fX, bn, bo, bp, bq int32
	var fY, fZ, f0, f1, f2, f3, br, f4, f5, f6, ct, f7, bs, f8, f9, ax int32
	var ay, ga, gb, gc, r, bt, cu, gd, ge, cv, bu, cw, gf, gg, gh, az int32
	var aA, gi, cx, gj, gk, gl, gm, gn, bv, gp, gq, gr, aB, aC, cy, gs int32
	var gt, gu, gv, gw, gx, gy, cz, gz, gA, cA, I, gB, cB, gC, gD, bw int32
	var gE, gF, gG, gH, cC, gI, gJ, cD, bx, gK, gL, gM, gN, gO, gP, by int32
	var gQ, gR, gS, cE, gT, s, gU, cF, aD, gV, bz, gW, gX, gY, gZ, g0 int32
	var bA, g1, g2, g3, aE, cG, cH, g4, g5, g6, g7, g8, g9, ha, aF, hb int32
	var hc, bB, n, aG, hd, cI, he, hf, y, hg, hh, aH, hi, hj, aI, aJ int32
	var hk, cJ, hl, hm, J, z, hn, ho, aK, hp, hq, hr, bC, bD, hs, bE int32
	var bF, bG, bH, ht, hu, hv, hw, hx, hy, bI, hz, hA, hB, cK, hC, bJ int32
	var hD, hE, aL, aM, hF, hG, hH, K, aN, aO, hI, hJ, cL, bK, cM, hK int32
	var hL, hM, bL, bM, hN, bN, hO, hP, hQ, hR, hS, L, hT, hU, hV, hW int32
	var hX, e, N, O, cN, A, hY, hZ, h0, h1, h2, h3, h4, P, h5, Q int32
	var h6, h7, bO, bP, h8, cO, h9, ia, B, ib, cP, ic, o, R, id, ie int32
	var ig, cQ, ih, ii, cR, ij, bQ, ik, il, aP, im, in, io, cS, cT, ip int32
	var S, aQ, aR, iq, ir, is, aS, aT, aU, aV, it, iu, iv, iw, ix, iy int32
	var T, iz, iA, iB, iC, C, iD, iE, f, g, h, i, iF, iG, iH, iI int32
	var iJ, iK, aW, iL, iM, iN int32
	_ = ie
	U = 0
	cU = m.G1
	if cU == 2 {
		goto v
	}
	d = l0
	bR = U
	W = U
	bS = U
w:
	c3 = m.G1
	if c3 == 2 {
		goto x
	}
	c = U
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	D = bR
	j = bS
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	X = D
	Y = W
C:
	dj = m.G1
	bW = 0
	if base.B2i32(dj == bW)|base.B2i32(c == bW) != 0 {
		goto D
	}
	p = X
E:
	dU = m.G1
	if dU == 0 {
		goto F
	}
	ab = Y
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	aj = p
I:
	eD = m.G1
	if eD == 0 {
		goto J
	}
	ak = d
	bc = aj
K:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 2) != 0 {
		goto L
	}
M:
	eI = m.G1
	if eI == 0 {
		goto N
	}
	v = ak
	cc = bc
	cd = ab
O:
	eJ = m.G1
	if eJ == 0 {
		goto P
	}
	al = cc
	am = cd
Q:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	q = al
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
	ap = am
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 4) != 0 {
		goto V
	}
	bs = q
W:
	f8 = m.G1
	if f8 == 0 {
		goto X
	}
	ax = v
	ay = bs
Y:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(c == 5) != 0 {
		goto Z
	}
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	r = ax
	bt = ay
	cu = ap
ac:
	gd = m.G1
	if gd == 0 {
		goto ad
	}
	az = bt
	aA = cu
ae:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 6) != 0 {
		goto af
	}
	s = az
ag:
	gU = m.G1
	if gU == 0 {
		goto ah
	}
	aD = aA
ai:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	bJ = s
ak:
	hD = m.G1
	if hD == 0 {
		goto al
	}
	aL = r
	aM = bJ
am:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(c == 8) != 0 {
		goto an
	}
ao:
	hH = m.G1
	if hH == 0 {
		goto ap
	}
	K = aL
	aN = aM
	aO = aD
e:
	hI = m.G1
	if hI == 0 {
		goto aq
	}
	bL = aN
	bM = aO
ar:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 9) != 0 {
		goto as
	}
at:
	C = K
b:
	iD = m.G1
	if iD == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = cZ
	bR = c2
	W = c0
	bS = c1
	goto w
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = i
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = f
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = j
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 16
	m.StepsLeft = b
	return 0
x:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c = c9
	goto y
z:
	db = m.G0
	bT = db - 48
	m.G0 = bT
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc)+12)))
	D = dd
	j = bT
	goto A
B:
	switch D {
	case 0:
	case 1, 2:
		C = d
		goto b
	case 3:
		v = d
		cc = D
		cd = W
		goto O
	default:
		r = d
		bt = D
		cu = W
		goto ac
	}
	df = m.G0
	bU = 16
	aX = df - bU
	m.G0 = aX
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bV
	dg = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	m.G0 = aX + bU
	di = *(*int32)(unsafe.Add(a, _consts[4]))
	X = dh
	Y = di
	goto C
D:
	bX = 0
	dk = m.G1
	if dk == 2 {
		goto av
	}
	Z = X
	aa = Y
	bY = bX
aw:
	ds = m.G1
	if ds == 2 {
		goto ax
	}
	bZ = bX
ay:
	dz = m.G1
	if dz == 0 {
		goto az
	}
	E = bY
aA:
	dB = m.G1
	b1 = 0
	if base.B2i32(dB == b1)|base.B2i32(bZ == b1) != 0 {
		goto aB
	}
	aZ = Z
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dT = m.G1
	if dT == 1 {
		f = d
		g = X
		h = Y
		i = 0
		goto a
	}
	p = b4
	goto E
av:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	dq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Z = dp
	aa = dq
	bY = dr
	goto aw
aE:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = E
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	b4 = 0
	goto j
ax:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bZ = dy
	goto ay
az:
	dA = m.G0
	b0 = dA - 16
	m.G0 = b0
	E = b0
	goto aA
aB:
	m.StepsLeft = b - 1
	dC = Fn2373(m, Z, 18012304)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aE
	}
	aZ = dC
	goto aC
aD:
	if aa == 3249 {
		goto aF
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dH+48)))
	if b2 == 0 {
		a0 = 2
		goto k
	}
	m.StepsLeft = b - 1
	dI = Fn6327(m, b2, aa, E+12)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dI != 0 {
		goto aG
	}
	b3 = 2
aH:
	a0 = b3
k:
	m.G0 = E + 16
	b4 = a0
	goto j
aF:
	dF = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+52)))
	a0 = dG
	goto k
aG:
	b3 = dJ
	goto aH
F:
	b5 = base.B2i32(p == 2)
	if p == 2 {
		K = d
		aN = p
		aO = b5
		goto e
	}
	ab = b5
	goto G
H:
	a2 = 0
	dW = m.G1
	if dW == 2 {
		goto aI
	}
	ac = p
	b6 = a2
	b7 = a2
aJ:
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	ad = a2
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	k = b6
	ae = b7
aN:
	ed = m.G1
	b8 = 0
	if base.B2i32(ed == b8)|base.B2i32(ad == b8) != 0 {
		goto aO
	}
	t = ac
aP:
	eg = m.G1
	if eg == 0 {
		goto aQ
	}
	af = ae
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	ag = t
	ah = k
aT:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(ad == 1) != 0 {
		goto aU
	}
aV:
	em = m.G1
	if em == 0 {
		goto aW
	}
	F = ag
	u = ah
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	ai = F
aZ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ad == 2) != 0 {
		goto a0
	}
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	a5 = ai
	a6 = u
l:
	es = m.G1
	if es == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cb = 1
	eC = m.G1
	if eC == cb {
		f = d
		g = p
		h = ab
		i = cb
		goto a
	}
	aj = ca
	goto I
aI:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ac = d1
	b6 = d3
	b7 = d2
	goto aJ
f:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ba
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a9
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	ca = 0
	goto m
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ad = ea
	goto aL
aM:
	ec = m.G0
	a4 = ec - 32
	m.G0 = a4
	k = a4
	ae = a4 + 28
	goto aN
aO:
	m.StepsLeft = b - 1
	ee = Fn4279(m, ac, ae)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		a7 = ac
		a8 = k
		a9 = ae
		ba = 0
		goto f
	}
	t = ee
	goto aP
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+28))
	af = base.B2i32(eh == 0)
	goto aR
aS:
	if af != 0 {
		F = t
		u = k
		goto aX
	}
	if 4294934527 < uint32(t) {
		a5 = t
		a6 = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	ej = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = ej
	ah = k + 16
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16943302, ah)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	el = m.G1
	if el == b9 {
		a7 = ag
		a8 = ah
		a9 = af
		ba = b9
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if uint32(F) < 65536 {
		a5 = F
		a6 = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = eo
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16943355, u)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		a7 = ai
		a8 = u
		a9 = af
		ba = 2
		goto f
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = a6 + 32
	ca = a5 & 65535
	goto m
J:
	eE = base.B2i32(aj&2 == 0)
	if aj&2 == 0 {
		C = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 16933674
	eF = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = eF
	bc = eE
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16810140, j)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = ak
		g = bc
		h = ab
		i = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eK = m.G0
	ce = 16
	bd = eK - ce
	m.G0 = bd
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cf
	eL = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+8)))
	m.G0 = bd + ce
	eN = *(*int32)(unsafe.Add(a, _consts[4]))
	al = eM
	am = eN
	goto Q
R:
	cg = 0
	eP = m.G1
	if eP == 2 {
		goto a4
	}
	an = al
	ao = am
	ch = cg
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	ci = cg
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	G = ch
a9:
	e6 = m.G1
	ck = 0
	if base.B2i32(e6 == ck)|base.B2i32(ci == ck) != 0 {
		goto ba
	}
	bf = an
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fo = m.G1
	if fo == 1 {
		f = v
		g = al
		h = am
		i = 3
		goto a
	}
	q = cn
	goto S
a4:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 12
	eT = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(be)))
	eV = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(be)+8))
	an = eU
	ao = eV
	ch = eW
	goto a5
bd:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = an
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = G
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	cn = 0
	goto n
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ci = e3
	goto a7
a8:
	e5 = m.G0
	cj = e5 - 16
	m.G0 = cj
	G = cj
	goto a9
ba:
	m.StepsLeft = b - 1
	e7 = Fn2373(m, an, 18012304)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bd
	}
	bf = e7
	goto bb
bc:
	if ao == 3249 {
		goto be
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	cl = *(*int32)(unsafe.Add(a, uint32(fc+48)))
	if cl == 0 {
		bg = 2
		goto o
	}
	m.StepsLeft = b - 1
	fd = Fn6327(m, cl, ao, G+12)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if fd != 0 {
		goto bf
	}
	cm = 2
bg:
	bg = cm
o:
	m.G0 = G + 16
	cn = bg
	goto n
be:
	fa = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+52)))
	bg = fb
	goto o
bf:
	cm = fe
	goto bg
T:
	co = base.B2i32(q == 2)
	if q == 2 {
		K = v
		aN = q
		aO = co
		goto e
	}
	ap = co
	goto U
V:
	bi = 0
	fr = m.G1
	if fr == 2 {
		goto bh
	}
	aq = q
	cp = bi
	cq = bi
bi:
	fz = m.G1
	if fz == 2 {
		goto bj
	}
	ar = bi
bk:
	fG = m.G1
	if fG == 0 {
		goto bl
	}
	l = cp
	as = cq
bm:
	fI = m.G1
	cr = 0
	if base.B2i32(fI == cr)|base.B2i32(ar == cr) != 0 {
		goto bn
	}
	w = aq
bo:
	fL = m.G1
	if fL == 0 {
		goto bp
	}
	at = as
bq:
	fN = m.G1
	if fN == 0 {
		goto br
	}
	au = w
	av = l
bs:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ar == 1) != 0 {
		goto bt
	}
bu:
	fR = m.G1
	if fR == 0 {
		goto bv
	}
	H = au
	x = av
bw:
	fS = m.G1
	if fS == 0 {
		goto bx
	}
	aw = H
by:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ar == 2) != 0 {
		goto bz
	}
bA:
	fW = m.G1
	if fW == 0 {
		goto bB
	}
	bl = aw
	bm = x
p:
	fX = m.G1
	if fX == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f7 = m.G1
	if f7 == 1 {
		f = v
		g = q
		h = ap
		i = 4
		goto a
	}
	bs = ct
	goto W
bh:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aq = fw
	cp = fy
	cq = fx
	goto bi
g:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bq
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bp
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	ct = 0
	goto q
bj:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ar = fF
	goto bk
bl:
	fH = m.G0
	bk = fH - 32
	m.G0 = bk
	l = bk
	as = bk + 28
	goto bm
bn:
	m.StepsLeft = b - 1
	fJ = Fn4279(m, aq, as)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		bn = aq
		bo = l
		bp = as
		bq = 0
		goto g
	}
	w = fJ
	goto bo
bp:
	fM = *(*int32)(unsafe.Add(a, uint32(l)+28))
	at = base.B2i32(fM == 0)
	goto bq
br:
	if at != 0 {
		H = w
		x = l
		goto bw
	}
	if 4294934527 < uint32(w) {
		bl = w
		bm = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	fO = *(*int32)(unsafe.Add(a, _consts[5]))
	au = fO
	av = l + 16
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16943302, av)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fQ = m.G1
	if fQ == cs {
		bn = au
		bo = av
		bp = at
		bq = cs
		goto g
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if uint32(H) < 65536 {
		bl = H
		bm = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	fT = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = fT
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16943355, x)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bn = aw
		bo = x
		bp = at
		bq = 2
		goto g
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.G0 = bm + 32
	ct = bl & 65535
	goto q
X:
	if bs&1 == 0 {
		C = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 16943268
	f9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = f9
	ay = j + 16
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16810140, ay)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = ax
		g = ay
		h = ap
		i = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if bt != 65533 {
		C = r
		goto b
	}
	ge = m.G0
	cv = 16
	bu = ge - cv
	m.G0 = bu
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cw
	gf = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+8)))
	m.G0 = bu + cv
	gh = *(*int32)(unsafe.Add(a, _consts[4]))
	az = gg
	aA = gh
	goto ae
af:
	cx = 0
	gj = m.G1
	if gj == 2 {
		goto bD
	}
	aB = az
	aC = aA
	cy = cx
bE:
	gs = m.G1
	if gs == 2 {
		goto bF
	}
	cz = cx
bG:
	gz = m.G1
	if gz == 0 {
		goto bH
	}
	I = cy
bI:
	gB = m.G1
	cB = 0
	if base.B2i32(gB == cB)|base.B2i32(cz == cB) != 0 {
		goto bJ
	}
	bw = aB
bK:
	gE = m.G1
	if gE == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gT = m.G1
	if gT == 1 {
		f = r
		g = az
		h = aA
		i = 6
		goto a
	}
	s = cE
	goto ag
bD:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bv)))
	gq = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aB = gp
	aC = gq
	cy = gr
	goto bE
bM:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aB
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = I
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	cE = 0
	goto r
bF:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cz = gy
	goto bG
bH:
	gA = m.G0
	cA = gA - 16
	m.G0 = cA
	I = cA
	goto bI
bJ:
	m.StepsLeft = b - 1
	gC = Fn2373(m, aB, 18012304)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bM
	}
	bw = gC
	goto bK
bL:
	if aC == 3249 {
		goto bN
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	cC = *(*int32)(unsafe.Add(a, uint32(gH+48)))
	if cC == 0 {
		bx = 2
		goto s
	}
	m.StepsLeft = b - 1
	gI = Fn6327(m, cC, aC, I+12)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if gI != 0 {
		goto bO
	}
	cD = 2
bP:
	bx = cD
s:
	m.G0 = I + 16
	cE = bx
	goto r
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+52)))
	bx = gG
	goto s
bO:
	cD = gJ
	goto bP
ah:
	cF = base.B2i32(s == 2)
	if s == 2 {
		K = r
		aN = s
		aO = cF
		goto e
	}
	aD = cF
	goto ai
aj:
	bz = 0
	gW = m.G1
	if gW == 2 {
		goto bQ
	}
	aE = s
	cG = bz
	cH = bz
bR:
	g4 = m.G1
	if g4 == 2 {
		goto bS
	}
	aF = bz
bT:
	hb = m.G1
	if hb == 0 {
		goto bU
	}
	n = cG
	aG = cH
bV:
	hd = m.G1
	cI = 0
	if base.B2i32(hd == cI)|base.B2i32(aF == cI) != 0 {
		goto bW
	}
	y = aE
bX:
	hg = m.G1
	if hg == 0 {
		goto bY
	}
	aH = aG
bZ:
	hi = m.G1
	if hi == 0 {
		goto b0
	}
	aI = y
	aJ = n
b1:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aF == 1) != 0 {
		goto b2
	}
b3:
	hm = m.G1
	if hm == 0 {
		goto b4
	}
	J = aI
	z = aJ
b5:
	hn = m.G1
	if hn == 0 {
		goto b6
	}
	aK = J
b7:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aF == 2) != 0 {
		goto b8
	}
b9:
	hr = m.G1
	if hr == 0 {
		goto ca
	}
	bC = aK
	bD = z
t:
	hs = m.G1
	if hs == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hC = m.G1
	if hC == 1 {
		f = r
		g = s
		h = aD
		i = 7
		goto a
	}
	bJ = cK
	goto ak
bQ:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 12
	g0 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aE = g1
	cG = g3
	cH = g2
	goto bR
h:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bH
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bE
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 12
	cK = 0
	goto u
bS:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aF = ha
	goto bT
bU:
	hc = m.G0
	bB = hc - 32
	m.G0 = bB
	n = bB
	aG = bB + 28
	goto bV
bW:
	m.StepsLeft = b - 1
	he = Fn4279(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		bE = aE
		bF = n
		bG = aG
		bH = 0
		goto h
	}
	y = he
	goto bX
bY:
	hh = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aH = base.B2i32(hh == 0)
	goto bZ
b0:
	if aH != 0 {
		J = y
		z = n
		goto b5
	}
	if 4294934527 < uint32(y) {
		bC = y
		bD = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	hj = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = hj
	aJ = n + 16
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn2345(m, aI, 16943302, aJ)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	hl = m.G1
	if hl == cJ {
		bE = aI
		bF = aJ
		bG = aH
		bH = cJ
		goto h
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	if uint32(J) < 65536 {
		bC = J
		bD = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	ho = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = ho
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16943355, z)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		bE = aK
		bF = z
		bG = aH
		bH = 2
		goto h
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.G0 = bD + 32
	cK = bC & 65535
	goto u
al:
	if bJ&1 == 0 {
		C = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 16943199
	hE = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = hE
	aM = j + 32
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16810140, aM)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = aL
		g = aM
		h = aD
		i = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hJ = m.G0
	cL = 16
	bK = hJ - cL
	m.G0 = bK
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = cM
	hK = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	m.G0 = bK + cL
	hM = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = hL
	bM = hM
	goto ar
as:
	bN = 0
	hO = m.G1
	if hO == 2 {
		goto cc
	}
	e = bL
	N = bM
	O = 1
	cN = bN
	A = bN
cd:
	hY = m.G1
	if hY == 2 {
		goto ce
	}
	P = bN
cf:
	h5 = m.G1
	if h5 != 0 {
		goto cg
	}
	Q = base.B2i32(e == 0)
ch:
	h6 = m.G1
	if h6 == 0 {
		goto ci
	}
	bP = Q
cj:
	h8 = m.G1
	cO = 0
	if base.B2i32(h8 == cO)|base.B2i32(P == cO) != 0 {
		goto ck
	}
	B = bP
cl:
	ib = m.G1
	if ib == 0 {
		goto cm
	}
	o = e
	R = A
cn:
	id = m.G1
	if id|R == 0 {
		goto co
	}
	ig = m.G1
	if o != 0 {
		goto cp
	}
	cQ = 1
cq:
	if cQ != 0 {
		goto cr
	}
	aP = o
cs:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(P == 2) != 0 {
		goto ct
	}
	cS = aP
cu:
	cT = cS
cv:
	ip = m.G1
	if ip == 0 {
		goto c
	}
	S = cT
	aQ = B
	aR = R
i:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(P == 3) != 0 {
		goto cw
	}
cx:
	is = m.G1
	if is == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iC = m.G1
	if iC == 1 {
		f = K
		g = bL
		h = bM
		i = 9
		goto a
	}
	goto at
cc:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 20
	hS = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(L)))
	hU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = hT
	N = hX
	O = hU
	cN = hV
	A = hW
	goto cd
d:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = aV
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aU
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	goto c
ce:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	P = h4
	goto cf
cg:
	Q = cN
	goto ch
ci:
	if Q != 0 {
		S = e
		aQ = Q
		aR = A
		goto i
	}
	if e&3 != 0 {
		S = e
		aQ = Q
		aR = A
		goto i
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bO = h7 & 8
	if bO != 0 {
		S = e
		aQ = bO
		aR = A
		goto i
	}
	bP = bO
	goto cj
ck:
	m.StepsLeft = b - 1
	h9 = Fn2373(m, e, 18012304)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		aS = e
		aT = bP
		aU = A
		aV = 0
		goto d
	}
	B = h9
	goto cl
cm:
	cP = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if N != 3249 {
		ic = *(*int32)(unsafe.Add(a, uint32(cP+48)))
		o = ic
		R = base.B2i32(O != 2)
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cP+52))) = O
	goto c
co:
	if o == 0 {
		cT = o
		goto cv
	}
	m.StepsLeft = b - 1
	ie = Fn6330(m, o, N)
	a = m.M
	b = m.StepsLeft
	goto c
cp:
	cQ = ig
	goto cq
cr:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(P == 1) != 0 {
		goto cz
	}
	bQ = o
cA:
	ik = m.G1
	if ik == 0 {
		goto cB
	}
cC:
	aP = bQ
	goto cs
cz:
	m.StepsLeft = b - 1
	ii = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	cR = 1
	ij = m.G1
	if ij == cR {
		aS = o
		aT = B
		aU = R
		aV = cR
		goto d
	}
	bQ = ii
	goto cA
cB:
	il = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(il+48))) = bQ
	goto cC
ct:
	m.StepsLeft = b - 1
	in = Fn6328(m, aP, N, O)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		aS = aP
		aT = B
		aU = R
		aV = 2
		goto d
	}
	cS = in
	goto cu
cw:
	m.StepsLeft = b - 1
	Fn2454(m, S)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		aS = S
		aT = aQ
		aU = aR
		aV = 3
		goto d
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	m.G0 = j + 48
	m.StepsLeft = b
	return iE
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, aP, b, e int32
	var B, C, D, O, n, aQ, aR, aS, aT, aU, aV, aW, E, aX, aY, o int32
	var aZ, p, a0, P, q, a1, F, h, Q, R, S, T, G, U, V, W int32
	var H, X, Y, a2, j, Z, r, k, a3, aa, a4, ab, s, t, a5, ac int32
	var a6, ad, a7, a8, I, a9, ba, ae, u, bb, af, ag, bc, bd, ah, ai int32
	var aj, J, K, be, L, bf, v, d, ak, al, bg, bh, bi, w, bj, am int32
	var bk, bl, an, bm, ao, bn, bo, x, i, ap, bp, aq, ar, bq, as, br int32
	var at, N, bs, au, bt, av, bu, l, y, aw, z, ax, bv, bw, bx, ay int32
	var by, az, aA, aB, aC, aD, bz, bA, bB, bC, bD, bE, g, bF, bG, bH int32
	A = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	b = l0
	e = l1
	B = l2
	C = l3
	D = l4
	O = A
	n = A
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	E = A
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	r = B
	k = O
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	s = r
	t = n
o:
	a5 = m.G1
	if t != 0 {
		goto p
	}
	ac = 1
q:
	if ac != 0 {
		goto r
	}
	u = s
s:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	ai = u
	aj = t
u:
	J = ai
	K = aj
d:
	be = m.G1
	if be != 0 {
		goto v
	}
	L = base.B2i32(k == 0)
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	v = K
y:
	d = e
	ak = L
	al = k
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = m.G1
	if bg == 0 {
		goto A
	}
	w = ak
B:
	bj = m.G1
	if w != 0 {
		goto C
	}
	am = 1
D:
	if am == 0 {
		goto e
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(E == 1) != 0 {
		goto E
	}
	ao = w
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
e:
	bo = m.G1
	if bo == 0 {
		goto H
	}
f:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aJ
	e = aP
	B = aK
	C = aL
	D = aM
	O = aN
	n = aO
	goto i
g:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aD
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aC
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 28
	m.StepsLeft = c
	return 0
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	E = aW
	goto k
l:
	if e&3 == 0 {
		h = e
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aY == 0 {
		goto J
	}
	o = e + 1
	if o&3 == 0 {
		h = o
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aZ == 0 {
		j = o
		goto b
	}
	p = e + 2
	if p&3 == 0 {
		h = p
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a0 == 0 {
		j = p
		goto b
	}
	P = 3
	q = e + P
	if q&P == 0 {
		h = q
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 == 0 {
		j = q
		goto b
	}
	F = e + 4
	if F&3 != 0 {
		j = F
		goto b
	}
	h = F
a:
	Q = h - 5
	R = h - 4
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = 4
	T = Q + S
	G = R + S
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = G
		goto K
	}
	W = T
	H = G
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 1
	Y = W + X
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a2 != 0 {
		W = Y
		H = H + X
		goto L
	}
	j = Y
b:
	Z = j - e
M:
	r = base.B2i32(B == 0)
	k = Z
	goto m
J:
	Z = 0
	goto M
n:
	if r != 0 {
		J = r
		K = n
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aa != 0 {
		J = aa
		K = n
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = ab
	t = base.B2i32(uint32(ab+5) < uint32(a4))
	goto o
p:
	ac = a5
	goto q
r:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(E == ad) != 0 {
		goto N
	}
	I = s
O:
	a9 = m.G1
	if a9 != 0 {
		goto P
	}
	if I == 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = ba
R:
	u = ae
	goto s
N:
	m.StepsLeft = c - 1
	a7 = Fn1221(m, b)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		az = e
		aA = s
		aB = k
		aC = t
		aD = 0
		goto g
	}
	I = a7
	goto O
P:
	ae = I
	goto R
Q:
	m.StepsLeft = c
	return 0
t:
	af = 1
	ag = u + af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	bc = 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ah = bd + af
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = ah
	aj = ag
	goto u
v:
	L = J
	goto w
x:
	if L != 0 {
		goto f
	}
	v = e + k
	goto y
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = base.B2i32(uint32(bi+5) < uint32(bh))
	goto B
C:
	am = bj
	goto D
E:
	m.StepsLeft = c - 1
	bl = Fn1221(m, b)
	a = m.M
	c = m.StepsLeft
	an = 1
	bm = m.G1
	if bm == an {
		az = d
		aA = w
		aB = al
		aC = v
		aD = an
		goto g
	}
	ao = bl
	goto F
G:
	if ao != 0 {
		goto e
	}
	m.StepsLeft = c
	return 0
H:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.I32_extend8_s(x)
	if 0 <= i {
		l = i
		y = d + 1
		goto c
	}
	if x&224 == 192 {
		goto S
	}
	if x&240 == 224 {
		goto T
	}
	if x&248 != 240 {
		z = d
		ax = i
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + N
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(i)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + N
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + N
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	l = bu
	y = d + 4
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(l)
	z = y
	ax = l
U:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv + 1
	bw = base.B2i32(z != v)
	if z != v {
		d = z
		ak = bw
		al = ax
		goto z
	}
	goto f
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 1
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(i)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	l = bp
	y = d + 2
	goto c
T:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + ar
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(i)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + ar
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = br
	y = d + 3
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	ay = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = base.B2i32(D != ay) & base.B2i32(by != ay)
	m.StepsLeft = c
	return 1
}
func Fn740(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bm, bn, bo, bp, bq, t, br, bs, bt, bu, bv, c, an, u, v int32
	var ao, bw, bx, by, bz, bA, bB, bC, d, bD, bE, ap, n, k, bF, bG int32
	var aq, ar, X, F, o, bH, G, Y, Z, bI, as, bJ, bK, at, bL, au int32
	var bM, av, bN, bO, e, w, x, bP, aw, bQ, bR, ax, bS, aa, bT, H int32
	var bU, bV, bW, bX, bY, bZ, ay, b0, b1, I, ab, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, az, aA, ac, ca, cb, aB, cc, cd, ce, cf, cg, ch, ci int32
	var aC, cj, ck, cl, aD, cm, l, cn, aE, y, J, co, aF, aG, cp, aH int32
	var cq, cr, cs, ct, cu, aI, cv, cw, K, aJ, cx, cy, cz, cA, cB, cC int32
	var cD, aK, cE, cF, L, cG, aL, ad, cH, cI, p, cJ, aM, cK, aN, cL int32
	var cM, cN, cO, cP, cQ, aO, cR, cS, cT, aP, cU, aQ, aR, ae, cV, aS int32
	var z, N, cW, aT, aU, cX, aV, cY, cZ, c0, c1, c2, aW, c3, c4, O int32
	var aX, c5, c6, c7, c8, c9, da, db, aY, dc, dd, P, de, aZ, af, df int32
	var dg, q, dh, a0, di, a1, dj, dk, dl, dm, dn, do, a2, dp, dq, dr int32
	var a3, ds, a4, A, B, dt, a5, C, a6, du, a7, dv, a8, dw, dx, dy int32
	var dz, dA, a9, dB, dC, Q, ba, dD, dE, dF, dG, dH, dI, dJ, bb, dK int32
	var dL, R, dM, bc, ag, dN, dO, r, dP, bd, dQ, be, dR, dS, dT, dU int32
	var dV, dW, bf, dX, dY, dZ, bg, d0, bh, ah, d1, S, d2, d3, d4, d5 int32
	var d6, d7, ai, d8, d9, ea, T, aj, ak, eb, ec, ed, ee, ef, eg, eh int32
	var ei, bi, bj, ej, ek, bk, el, em, en, eo, ep, eq, er, al, es, et int32
	var eu, bl, ev, am, ew, D, U, V, W, ex, ey, ez, f, g, h, i int32
	var j, eA, eB, eC, eD, eE, eF, E, eG, eH, eI int32
	s = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	c = l0
	an = s
	u = s
	v = s
	ao = s
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	d = s
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	n = an
	k = ao
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	X = n
	F = u
	o = v
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	Z = X
q:
	bI = m.G1
	as = 0
	if base.B2i32(bI == as)|base.B2i32(d == as) != 0 {
		goto r
	}
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	at = Z
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	e = c
	w = at
	x = F
w:
	bP = m.G1
	if w != 0 {
		goto x
	}
	aw = 1
y:
	if aw != 0 {
		goto z
	}
	H = w
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	l = H
C:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	y = x
	J = o
E:
	co = m.G1
	if co|J == 0 {
		goto F
	}
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	aQ = y
H:
	aR = J
	ae = aQ
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	z = ae
	N = aR
K:
	cW = m.G1
	if cW|N == 0 {
		goto L
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	a4 = z
N:
	A = N
	B = a4
O:
	dt = m.G1
	if dt != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+120))
	C = a5
	a6 = base.B2i32(1073741823 < uint32(a5))
Q:
	du = m.G1
	if a6|du == 0 {
		goto R
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	bh = C
T:
	ah = bh
U:
	d1 = m.G1
	if d1 == 0 {
		goto V
	}
	S = ah
W:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	am = S
Y:
	ew = m.G1
	if ew == 0 {
		goto Z
	}
	D = am
	U = l
	V = B
	W = A
b:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
ab:
	ez = m.G1
	if ez == 0 {
		goto ac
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
	t = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = br
	an = bv
	u = bu
	v = bs
	ao = bt
	goto i
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = j
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 20
	m.StepsLeft = b
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	d = bC
	goto k
l:
	bE = m.G0
	ap = bE - 16
	m.G0 = ap
	n = base.B2i32(c == 0)
	k = ap
	goto m
n:
	if n != 0 {
		D = c
		U = n
		V = u
		W = v
		goto b
	}
	if c&3 != 0 {
		D = c
		U = n
		V = u
		W = v
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		D = c
		U = n
		V = u
		W = v
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = aq & -2
	X = ar
	F = aq
	o = ar
	goto o
p:
	G = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17181080 {
		at = G
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if Y != 0 {
		G = Y
		goto ad
	}
	Z = Y
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, o, 17181080)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = Z
		h = F
		i = o
		j = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = c + 20
	if F&1 == 0 {
		goto ae
	}
	av = au
af:
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	e = av
	w = bO
	x = bN
	goto w
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bM
	goto af
x:
	aw = bP
	goto y
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 1) != 0 {
		goto ag
	}
	aa = w
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
aj:
	H = aa
	goto A
ag:
	m.StepsLeft = b - 1
	bR = Fn6292(m, 16838321, 4)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bS = m.G1
	if bS == ax {
		f = e
		g = w
		h = x
		i = o
		j = ax
		goto a
	}
	aa = bR
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[8])) = aa
	goto aj
B:
	bV = m.G1
	if bV == 2 {
		goto ak
	}
	I = x
	ab = H
al:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto am
	}
	az = 0
an:
	if base.B2i32(b2 == 0)|base.B2i32(az == 0) != 0 {
		goto ao
	}
	aB = I
ap:
	cc = m.G1
	if cc == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = m.G1
	if cm == 1 {
		f = e
		g = H
		h = x
		i = o
		j = 2
		goto a
	}
	l = aD
	goto C
ak:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	I = b0
	ab = b1
	goto al
ar:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ac
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = I
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aD = 0
	goto c
am:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	az = b9
	goto an
ao:
	aA = 1
	ac = 0
	m.StepsLeft = b - 1
	ca = Fn6891(m, I, ab, aA, ac, ac)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aA {
		goto ar
	}
	aB = ca
	goto ap
aq:
	aD = aB
	goto c
D:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+112))
	y = aE
	J = base.B2i32(1073741823 < uint32(aE))
	goto E
F:
	aF = 1
	aG = y << (uint(aF) % 32)
	aR = aG
	ae = aG | aF
	goto I
G:
	aH = 0
	cq = m.G1
	if cq == 2 {
		goto as
	}
	K = y
	aJ = aH
at:
	cx = m.G1
	if cx == 2 {
		goto au
	}
	aK = aH
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	L = aJ
ax:
	cG = m.G1
	aL = 0
	if base.B2i32(cG == aL)|base.B2i32(aK == aL) != 0 {
		goto ay
	}
	p = L
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		f = e
		g = l
		h = y
		i = J
		j = 3
		goto a
	}
	aQ = aP
	goto H
as:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aI)))
	cw = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	K = cv
	aJ = cw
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
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = K
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = L
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aP = 0
	goto d
au:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aK = cD
	goto av
aw:
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	L = cF
	goto ax
ay:
	ad = 1
	m.StepsLeft = b - 1
	cH = Fn1604(m, L, ad, ad)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == ad {
		goto aB
	}
	p = cH
	goto az
aA:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM&16384 != 0 {
		goto aC
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = K
	aN = 1
aD:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aN
	aP = p
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(p))) = aM&-16744449 | 32768
	aN = K
	goto aD
J:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	aS = *(*int32)(unsafe.Add(a, uint32(e)+116))
	z = aS
	N = base.B2i32(1073741823 < uint32(aS))
	goto K
L:
	aT = 1
	aU = z << (uint(aT) % 32)
	A = aU
	B = aU | aT
	goto O
M:
	aV = 0
	cY = m.G1
	if cY == 2 {
		goto aE
	}
	O = z
	aX = aV
aF:
	c5 = m.G1
	if c5 == 2 {
		goto aG
	}
	aY = aV
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	P = aX
aJ:
	de = m.G1
	aZ = 0
	if base.B2i32(de == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aK
	}
	q = P
aL:
	dh = m.G1
	if dh == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		f = e
		g = l
		h = z
		i = N
		j = 4
		goto a
	}
	a4 = a3
	goto N
aE:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	O = c3
	aX = c4
	goto aF
aN:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = P
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	a3 = 0
	goto e
aG:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aY = db
	goto aH
aI:
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	P = dd
	goto aJ
aK:
	af = 1
	m.StepsLeft = b - 1
	df = Fn1604(m, P, af, af)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == af {
		goto aN
	}
	q = df
	goto aL
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a0&16384 != 0 {
		goto aO
	}
	di = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(di))) = O
	a1 = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = a1
	a3 = q
	goto e
aO:
	*(*int32)(unsafe.Add(a, uint32(q))) = a0&-16744449 | 32768
	a1 = O
	goto aP
P:
	C = e
	a6 = A
	goto Q
R:
	a7 = 1
	ah = C<<(uint(a7)%32) | a7
	goto U
S:
	a8 = 0
	dw = m.G1
	if dw == 2 {
		goto aQ
	}
	Q = C
	ba = a8
aR:
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	bb = a8
aT:
	dK = m.G1
	if dK == 0 {
		goto aU
	}
	R = ba
aV:
	dM = m.G1
	bc = 0
	if base.B2i32(dM == bc)|base.B2i32(bb == bc) != 0 {
		goto aW
	}
	r = R
aX:
	dP = m.G1
	if dP == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		f = C
		g = l
		h = B
		i = A
		j = 5
		goto a
	}
	bh = bg
	goto T
aQ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(a9)))
	dC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Q = dB
	ba = dC
	goto aR
aZ:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Q
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = R
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bg = 0
	goto f
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bb = dJ
	goto aT
aU:
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	R = dL
	goto aV
aW:
	ag = 1
	m.StepsLeft = b - 1
	dN = Fn1604(m, R, ag, ag)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == ag {
		goto aZ
	}
	r = dN
	goto aX
aY:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if bd&16384 != 0 {
		goto a0
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Q
	be = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = be
	bg = r
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(r))) = bd&-16744449 | 32768
	be = Q
	goto a1
V:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	S = k + 4
	goto W
X:
	d3 = m.G1
	if d3 == 2 {
		goto a2
	}
	T = 3
	aj = S
	ak = l
a3:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto a4
	}
	bi = 0
a5:
	if base.B2i32(eb == 0)|base.B2i32(bi == 0) != 0 {
		goto a6
	}
	bk = T
a7:
	el = m.G1
	if el == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		f = S
		g = l
		h = B
		i = A
		j = 6
		goto a
	}
	am = bl
	goto Y
a2:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	T = d8
	aj = d9
	ak = ea
	goto a3
a9:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bj
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(al))) = T
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bl = 0
	goto g
a4:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bi = ei
	goto a5
a6:
	bj = 0
	m.StepsLeft = b - 1
	ej = Fn4439(m, T, aj, ak, bj)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a9
	}
	bk = ej
	goto a7
a8:
	bl = bk
	goto g
Z:
	m.G0 = k + 16
	m.StepsLeft = b
	return am
aa:
	m.StepsLeft = b - 1
	Fn2372(m, D, 16818145)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = D
		g = U
		h = V
		i = W
		j = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, e, L, N, O, j, ah, ai, aj, ak, al, be, bf, bg, bh, bi int32
	var bj, bk, k, bl, P, am, an, bm, Q, ao, bn, R, ap, q, f, r int32
	var s, l, bo, bp, n, bq, aq, ar, br, bs, bt, bu, bv, S, bw, bx int32
	var by, T, t, as, bz, u, bA, bB, bC, bD, bE, bF, bG, bH, at, bI int32
	var bJ, v, bK, bL, au, bM, av, bN, bO, bP, bQ, bR, bS, U, bT, bU int32
	var bV, aw, bW, i, bX, ax, ay, bY, bZ, b0, az, V, b1, b2, w, W int32
	var aA, aB, aC, b3, X, aD, b4, aE, Y, aF, o, b5, b6, x, y, b7 int32
	var Z, b8, b9, ca, cb, cc, z, cd, ce, cf, cg, A, B, aG, aH, ch int32
	var ci, cj, ck, cl, cm, cn, aI, co, aJ, cp, cq, aa, C, cr, aK, cs int32
	var ct, ab, cu, aL, cv, cw, cx, cy, cz, cA, cB, D, cC, cD, cE, aM int32
	var aN, cF, aO, ac, E, p, cG, cH, F, cI, cJ, cK, c, cL, aP, cM int32
	var cN, aQ, ad, aR, cO, aS, cP, cQ, cR, cS, cT, aT, cU, cV, ae, aU int32
	var cW, cX, cY, cZ, c0, c1, c2, aV, c3, c4, G, c5, af, ag, c6, aW int32
	var c7, c8, c9, da, db, dc, dd, de, aX, df, dg, dh, di, dj, H, I int32
	var J, K, dk, dl, dm, dn, do, dp, g, dq, dr, ds int32
	var aY, dt, du int64
	h = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	e = l0
	L = l1
	N = l2
	O = l3
	j = l4
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	k = h
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	q = ah
	f = ai
	r = aj
	s = ak
	l = al
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	n = q
n:
	bq = m.G1
	aq = 0
	if base.B2i32(bq == aq)|base.B2i32(k == aq) != 0 {
		goto o
	}
	i = r
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	x = n
	y = f
r:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aO = i
t:
	ac = x
	E = y
	p = aO
b:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	F = ac
v:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	c = F
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	aQ = c
	ad = E
	aR = p
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 40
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
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = a4
	L = bd
	N = a5
	O = a6
	j = a7
	ah = a8
	ai = a9
	aj = bb
	ak = ba
	al = bc
	goto h
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = K
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 40
	m.StepsLeft = b
	return 0
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto j
k:
	P = 0
	am = *(*int32)(unsafe.Add(a, uint32(e)+128))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= uint32(an) {
		goto D
	}
	Q = P
E:
	ao = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if 2 <= uint32(ao) {
		goto F
	}
	R = P
G:
	ap = Q + R
	q = base.B2i32(ap <= 0)
	f = Q
	r = P
	s = R
	l = ap
	goto l
D:
	bm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Q = bm
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	R = bn
	goto G
m:
	if q != 0 {
		ac = q
		E = f
		p = r
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+204))
	n = bp
	goto n
o:
	ar = 0
	br = m.G1
	if br == 2 {
		goto H
	}
	T = n
	t = l
	as = ar
I:
	bz = m.G1
	if bz != 0 {
		goto J
	}
	u = t<<2 + 8
K:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto L
	}
	at = ar
M:
	if base.B2i32(bA == 0)|base.B2i32(at == 0) != 0 {
		goto N
	}
	v = u
O:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		H = n
		I = f
		J = r
		K = 0
		goto a
	}
	i = aw
	goto p
Q:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	aw = 0
	goto c
H:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	by = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = bw
	t = bx
	as = by
	goto I
J:
	u = as
	goto K
L:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	at = bH
	goto M
N:
	m.StepsLeft = b - 1
	bI = Fn2944(m, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto Q
	}
	v = bI
	goto O
P:
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	au = bL + 8
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	av = v + 4
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	*(*int32)(unsafe.Add(a, uint32(au))) = v
	aw = av
	goto c
q:
	if 1073741824 <= uint32(f) {
		aQ = n
		ad = f
		aR = i
		goto z
	}
	ax = i + 4
	if f == 0 {
		goto d
	}
	ay = f << 2
	if ay == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	base.MemoryCopy(m, ax, b0, ay)
d:
	if 0 < s {
		goto R
	}
	o = f
S:
	b5 = base.B2i32(l <= o)
	if l <= o {
		ac = b5
		E = o
		p = i
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	x = b6
	y = o
	goto r
R:
	az = *(*int32)(unsafe.Add(a, uint32(e)+128))
	V = *(*int32)(unsafe.Add(a, uint32(az)))
	b1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	w = f
	W = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(b2+W<<(uint(aA)%32))))
	if uint32(V) < uint32(aA) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aC <= 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b3
	aD = aC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if aB == b4 {
		Y = w
		goto V
	}
	aE = aD - 1
	if aE != 0 {
		X = X + 4
		aD = aE
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = aB
	Y = w + 1
V:
	aF = W + 1
	if aF != s {
		w = Y
		W = aF
		goto T
	}
	o = Y
	goto S
s:
	Z = 0
	b8 = m.G1
	if b8 == 2 {
		goto W
	}
	A = x
	B = y
	aG = Z
	aH = Z
X:
	ch = m.G1
	if ch == 2 {
		goto Y
	}
	aI = Z
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	aa = aG
	C = aH
ab:
	cr = m.G1
	aK = 0
	if base.B2i32(cr == aK)|base.B2i32(aI == aK) != 0 {
		goto ac
	}
	ab = C
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cF = m.G1
	if cF == aN {
		H = x
		I = y
		J = i
		K = aN
		goto a
	}
	aO = aM
	goto t
W:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cd
	B = ce
	aG = cg
	aH = cf
	goto X
af:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aM = 0
	goto f
Y:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aI = cn
	goto Z
aa:
	aJ = 8
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aJ)))
	aa = B<<2 + aJ
	C = cq
	goto ab
ac:
	m.StepsLeft = b - 1
	cs = Fn2964(m, C, aa)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto af
	}
	ab = cs
	goto ad
ae:
	aL = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = ab
	aM = aL
	goto f
u:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+204))
	F = cH
	goto v
w:
	m.StepsLeft = b - 1
	cJ = Fn4221(m, F, 0, 40)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		H = F
		I = E
		J = p
		K = 2
		goto a
	}
	c = cJ
	goto x
y:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aY
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	dt = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	aP = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = aP + 1
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cM&32767 | cN<<15
	m.StepsLeft = b
	return c
A:
	aS = 0
	cP = m.G1
	if cP == 2 {
		goto ag
	}
	ae = 4
	aU = aS
ah:
	cW = m.G1
	if cW == 2 {
		goto ai
	}
	aV = aS
aj:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	af = ae
	ag = aU
al:
	c6 = m.G1
	aW = 0
	if base.B2i32(c6 == aW)|base.B2i32(aV == aW) != 0 {
		goto am
	}
an:
	c8 = m.G1
	if c8 == 0 {
		goto ao
	}
ap:
	di = m.G1
	if di == 1 {
		H = aQ
		I = ad
		J = aR
		K = 3
		goto a
	}
	goto B
ag:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	cV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ae = cU
	aU = cV
	goto ah
aq:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = af
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ag
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	goto ap
ai:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aV = c2
	goto aj
ak:
	c4 = m.G0
	G = c4 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	c5 = *(*int32)(unsafe.Add(a, _consts[10]))
	af = c5
	ag = G
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, af, 16929902, ag)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, a8, ab, e, c, f int32
	var ac, a9, ba, bb, bc, bd, be, bf, g, bg, bh, ad, d, w, bi, bj int32
	var ae, bk, bl, bm, bn, bo, bp, bq, x, br, bs, bt, bu, bv, bw, bx int32
	var by, af, ag, bz, bA, ah, bB, bC, bD, bE, bF, bG, ai, bH, bI, bJ int32
	var bK, bL, aj, bM, ak, h, bN, bO, N, bP, bQ, O, bR, y, bS, z int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, A, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, al, am, ca, cb, an, cc, cd, ce, cf, cg, ch, ao, ci, cj int32
	var ck, cl, cm, ap, cn, aq, B, co, C, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, D, cy, cz, cA, cB, cC, cD, cE, cF, ar, as, cG, cH, at int32
	var cI, cJ, cK, cL, cM, cN, au, cO, cP, cQ, cR, cS, av, cT, aw, E int32
	var cU, P, Q, R, ax, S, F, G, ay, az, aA, aB, aC, T, U, H int32
	var V, I, aD, aE, aF, aG, aH, aI, J, v, aJ, cV, cW, aK, cX, cY int32
	var cZ, c0, c1, aL, c2, c3, K, aM, c4, c5, c6, c7, c8, c9, da, aN int32
	var db, dc, L, dd, aO, W, de, df, j, dg, aP, dh, aQ, di, dj, dk int32
	var dl, dm, dn, aR, do, dp, dq, aS, dr, aT, X, ds, aU, aV, aW, dt int32
	var du, Y, dv, dw, dx, k, l, n, o, p, q, dy, dz, dA, dB, dC int32
	var dD, r, dE, dF, dG int32
	var dH, s, t, Z, aX, aY, u int64
	aa = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	ab = l0
	e = l1
	c = l2
	f = l3
	ac = aa
	s = 0
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	g = aa
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	d = ab
	w = ac
l:
	bi = m.G1
	if bi|w != 0 {
		goto m
	}
	h = f >> 1
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	O = f
r:
	bR = m.G1
	if bR != 0 {
		goto s
	}
	y = O & -3
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	z = y
v:
	bT = m.G1
	if bT|z != 0 {
		goto w
	}
	B = e >> 1
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	C = e
	t = s
z:
	cp = m.G1
	if cp|C != 0 {
		goto A
	}
	E = c >> 1
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	J = C
	v = B
D:
	aJ = 1
	cV = m.G1
	if cV|J == 0 {
		X = v<<(uint(aJ)%32) | aJ
		goto E
	}
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	aT = v
G:
	X = aT
E:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	aU = J
	aV = E
	aW = X
	aY = t
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	Y = d
K:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int64)(unsafe.Add(a, uint32(i)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = a4
	e = a8
	c = a5
	f = a6
	ac = a7
	s = dH
	goto h
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = q
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = u
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 28
	m.StepsLeft = b
	return 0
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	g = bf
	goto j
k:
	bh = m.G0
	ad = bh - 16
	m.G0 = ad
	d = ad
	w = base.B2i32(f&1 == 0)
	goto l
m:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(g == ae) != 0 {
		goto O
	}
	ak = w
P:
	h = ak
	goto n
O:
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	x = f
R:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto S
	}
	af = 0
T:
	if base.B2i32(br == 0)|base.B2i32(af == 0) != 0 {
		goto U
	}
	ah = x
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bM = m.G1
	if bM == 1 {
		k = d
		l = e
		n = c
		o = f
		p = w
		u = s
		q = 0
		goto a
	}
	ak = aj
	goto P
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	x = bq
	goto R
X:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ag
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ai
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ai
	aj = 0
	goto b
S:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	af = by
	goto T
U:
	ag = 0
	m.StepsLeft = b - 1
	bz = Fn4279(m, x, ag)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto X
	}
	ah = bz
	goto V
W:
	aj = ah
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto p
q:
	N = 1
	m.StepsLeft = b - 1
	bP = Fn6978(m, f, 60, N, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == N {
		k = d
		l = e
		n = c
		o = f
		p = h
		u = s
		q = N
		goto a
	}
	O = bP
	goto r
s:
	y = O
	goto t
u:
	if y != 0 {
		aU = e
		aV = c
		aW = y
		aY = s
		goto I
	}
	z = base.B2i32(e&1 == 0)
	goto v
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	aq = z
Z:
	B = aq
	goto x
Y:
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	A = e
ab:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ac
	}
	al = 0
ad:
	if base.B2i32(b2 == 0)|base.B2i32(al == 0) != 0 {
		goto ae
	}
	an = A
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cn = m.G1
	if cn == 1 {
		k = d
		l = e
		n = c
		o = z
		p = h
		u = s
		q = 2
		goto a
	}
	aq = ap
	goto Z
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	A = b1
	goto ab
ah:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = am
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + ao
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = A
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + ao
	ap = 0
	goto c
ac:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	al = b9
	goto ad
ae:
	am = 0
	m.StepsLeft = b - 1
	ca = Fn4279(m, A, am)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ah
	}
	an = ca
	goto af
ag:
	ap = an
	goto c
y:
	C = base.B2i32(c&1 == 0)
	t = base.I64_extend_i32_u(h)
	goto z
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 3) != 0 {
		goto ai
	}
	aw = c
aj:
	E = aw
	goto B
ai:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	D = c
al:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto am
	}
	ar = 0
an:
	if base.B2i32(cy == 0)|base.B2i32(ar == 0) != 0 {
		goto ao
	}
	at = D
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cT = m.G1
	if cT == 1 {
		k = d
		l = C
		n = c
		o = B
		p = h
		u = t
		q = 3
		goto a
	}
	aw = av
	goto aj
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	D = cx
	goto al
ar:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = as
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + au
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = D
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + au
	av = 0
	goto d
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ar = cF
	goto an
ao:
	as = 0
	m.StepsLeft = b - 1
	cG = Fn4279(m, D, as)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ar
	}
	at = cG
	goto ap
aq:
	av = at
	goto d
C:
	P = -2147483648
	if t != 0 {
		goto as
	}
	U = P
at:
	H = B
	V = 0
	I = P
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U&I != 0 {
		goto av
	}
	aE = V
aw:
	aF = 1
	aG = int32(uint32(H) >> (uint(aF) % 32))
	if H&aF != 0 {
		goto ax
	}
	aH = aG
ay:
	H = aH
	V = aE
	I = int32(uint32(I) >> 1)
	goto au
as:
	Q = P
	R = 3
	Z = t
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z&1 == 0 {
		T = Q
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(R&31<<2)+uint32(_consts[11])))
	S = 0
	F = Q
	G = -2147483648
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G&ax != 0 {
		goto aB
	}
	az = S
aC:
	aA = 1
	aB = int32(uint32(F) >> (uint(aA) % 32))
	if F&aA != 0 {
		goto aD
	}
	aC = aB
aE:
	S = az
	F = aC
	G = int32(uint32(G) >> 1)
	goto aA
aF:
	U = T
	goto at
e:
	aX = Z >> 1
	if aX != 0 {
		Q = T
		R = R + 1
		Z = aX
		goto az
	}
	goto aF
aB:
	ay = S ^ F
	if (G-1)&ax == 0 {
		T = ay
		goto e
	}
	az = ay
	goto aC
aD:
	aC = aB ^ -306674912
	goto aE
aG:
	aI = E ^ aD
	J = base.B2i32(1073741823 < uint32(aI))
	v = aI
	goto D
av:
	aD = H ^ V
	if (I-1)&U == 0 {
		goto aG
	}
	aE = aD
	goto aw
ax:
	aH = aG ^ -306674912
	goto ay
F:
	aK = 0
	cX = m.G1
	if cX == 2 {
		goto aH
	}
	K = v
	aM = aK
aI:
	c4 = m.G1
	if c4 == 2 {
		goto aJ
	}
	aN = aK
aK:
	db = m.G1
	if db == 0 {
		goto aL
	}
	L = aM
aM:
	dd = m.G1
	aO = 0
	if base.B2i32(dd == aO)|base.B2i32(aN == aO) != 0 {
		goto aN
	}
	j = L
aO:
	dg = m.G1
	if dg == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		k = d
		l = J
		n = E
		o = v
		p = h
		u = t
		q = 4
		goto a
	}
	aT = aS
	goto G
aH:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	K = c2
	aM = c3
	goto aI
aQ:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = L
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	aS = 0
	goto f
aJ:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aN = da
	goto aK
aL:
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	L = dc
	goto aM
aN:
	W = 1
	m.StepsLeft = b - 1
	de = Fn1604(m, L, W, W)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == W {
		goto aQ
	}
	j = de
	goto aO
aP:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP&16384 != 0 {
		goto aR
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = K
	aQ = 1
aS:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aQ
	aS = j
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(j))) = aP&-16744449 | 32768
	aQ = K
	goto aS
H:
	m.G0 = d + 16
	m.StepsLeft = b
	return X
J:
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = du
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16841727, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Y
		l = aU
		n = aV
		o = aW
		p = h
		u = aY
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1323(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, bQ, bR, N, aJ, ah int32
	var aK, ai, d, bS, bT, bU, bV, bW, bX, bY, h, bZ, aL, aM, aj, u int32
	var b0, aN, O, b1, b2, b3, b4, b5, ak, b6, b7, b8, e, C, aO, b9 int32
	var ca, cb, cc, cd, ce, cf, D, cg, v, ch, ci, aP, aQ, aR, w, x int32
	var cj, al, aS, ck, aT, cl, cm, cn, aU, co, E, aV, F, G, cp, aW int32
	var cq, cr, aX, am, an, cs, ct, P, cu, cv, cw, aY, aZ, a0, cx, cy int32
	var ao, cz, cA, cB, Q, R, S, T, cC, cD, cE, cF, cG, cH, ap, cI int32
	var cJ, cK, a1, cL, c, cM, a2, a3, cN, a4, cO, cP, U, H, f, cQ int32
	var aq, cR, cS, cT, cU, cV, ar, cW, cX, cY, p, a5, a6, cZ, c0, c1 int32
	var c2, c3, c4, c5, a7, c6, a8, a9, c7, V, W, c8, ba, as, c9, da int32
	var q, db, at, bb, dc, bc, bd, dd, de, df, dg, dh, di, au, dj, dk int32
	var dl, av, be, dm, X, dn, do, bf, dp, dq, bg, dr, ds, dt, Y, I int32
	var du, dv, dw, Z, dx, bh, r, aa, dy, aw, ab, dz, dA, dB, bi, dC int32
	var dD, ax, ay, dE, bj, bk, az, dF, bl, J, K, dG, bm, dH, y, dI int32
	var dJ, dK, dL, dM, z, dN, dO, dP, dQ, dR, dS, g, bn, aA, bo, bp int32
	var bq, dT, dU, dV, dW, dX, dY, dZ, br, d0, d1, d2, d3, bs, bt, d4 int32
	var aB, bu, aC, d5, bv, bw, ac, L, aD, bx, d6, d7, d8, aE, d9, by int32
	var ea, eb, ec, ed, aF, bz, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var A, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ad, ae, af, ag int32
	var ez, eA, eB, aG, eC, bA, bB, bC, bD, eD, aH, bE, bF, bG, eE, eF int32
	var aI, eG, eH, eI, i, j, k, l, n, o, eJ, eK, eL, eM, eN, eO int32
	var B, eP, eQ, eR int32
	s = 0
	bH = m.G1
	if bH == 2 {
		goto i
	}
	N = l0
	aJ = s
	ah = s
	aK = s
	ai = s
	d = s
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	h = s
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	aj = aJ
	u = aK
n:
	b0 = m.G1
	aN = 0
	if base.B2i32(b0 == aN)|base.B2i32(h == aN) != 0 {
		goto o
	}
	c = N
p:
	cM = m.G1
	if cM == 0 {
		goto q
	}
	U = aj
	H = ah
	f = ai
r:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	X = U
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
v:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	bg = X
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	Y = bg
	I = H
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	Z = Y
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	r = Z
	aa = I
D:
	dy = m.G1
	if dy == 0 {
		goto E
	}
	ab = aa
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	bi = r
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	ax = bi
	ay = ab
e:
	dE = m.G1
	if dE != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	bj = 17
K:
	bk = ay
	az = bj
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	J = az
	K = bk
N:
	dG = m.G1
	if K != 0 {
		goto O
	}
	bm = 1
P:
	if bm != 0 {
		goto Q
	}
	bA = J
	bB = K
	bC = f
	bD = d
R:
	eD = m.G1
	if eD == 0 {
		goto S
	}
	aH = bA
	bE = bB
	bF = bC
	bG = bD
T:
	eE = m.G1
	if eE == 0 {
		goto U
	}
	aI = c
V:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
X:
	eI = m.G1
	if eI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = bM
	aJ = bR
	ah = bN
	aK = bO
	ai = bP
	d = bQ
	goto j
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = o
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	m.StepsLeft = b
	return 0
k:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	h = bY
	goto l
m:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	aj = aL
	u = aM
	goto n
o:
	O = 0
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	e = N
	C = O
	aO = O
aa:
	b9 = m.G1
	if b9 == 2 {
		goto ab
	}
	D = O
ac:
	cg = m.G1
	if cg != 0 {
		goto ad
	}
	v = base.B2i32(e == 0)
ae:
	ch = m.G1
	if ch == 0 {
		goto af
	}
	aR = O
	w = C
	x = v
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
ai:
	ck = m.G1
	aT = 0
	if base.B2i32(ck == aT)|base.B2i32(D == aT) != 0 {
		goto aj
	}
ak:
	cm = m.G1
	if cm == 0 {
		goto al
	}
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	F = w
	G = x
c:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(D == 1) != 0 {
		goto ao
	}
ap:
	cr = m.G1
	if cr == 0 {
		goto aq
	}
	aX = e
	am = F
	an = G
ar:
	cs = m.G1
	if cs == 0 {
		goto as
	}
	P = aX
at:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 2) != 0 {
		goto au
	}
av:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
	aY = P
	aZ = am
	a0 = an
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	ao = aY
az:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(D == 3) != 0 {
		goto aA
	}
aB:
	cB = m.G1
	if cB == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		i = N
		j = aj
		k = ah
		l = ai
		n = d
		o = 0
		goto a
	}
	c = a1
	goto p
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e = b6
	C = b8
	aO = b7
	goto aa
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = T
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = Q
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = R
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	a1 = 0
	goto f
ab:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	D = cf
	goto ac
ad:
	v = aO
	goto ae
af:
	if v != 0 {
		F = C
		G = v
		goto c
	}
	if e&3 != 0 {
		F = C
		G = v
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if ci&31 != 12 {
		F = C
		G = v
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = aP & -2
	aR = aQ
	w = aP
	x = aQ
	goto ag
ah:
	al = aR
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17887312 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aS != 0 {
		al = aS
		goto aD
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2371(m, x, 17887312)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		Q = e
		R = w
		S = x
		T = 0
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aU = e + 20
	if w&1 == 0 {
		goto aE
	}
	E = aU
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV&1 == 0 {
		aX = E
		am = w
		an = x
		goto ar
	}
	if aV&64 != 0 {
		aY = E
		aZ = w
		a0 = x
		goto ax
	}
	a1 = E
	goto f
aE:
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	E = co
	goto aF
ao:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16861593)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cq = m.G1
	if cq == aW {
		Q = e
		R = F
		S = G
		T = aW
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ct = *(*int32)(unsafe.Add(a, _consts[12]))
	P = ct
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		Q = P
		R = am
		S = an
		T = 2
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = cy
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		Q = ao
		R = aZ
		S = a0
		T = 3
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 != 2 {
		goto aG
	}
	a4 = a2
aH:
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	U = 0 - a4
	H = cO
	f = cP
	goto r
aG:
	cN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = cN + a2
	goto aH
s:
	aq = 0
	cR = m.G1
	if cR == 2 {
		goto aI
	}
	p = U
	a5 = aq
	a6 = aq
aJ:
	cZ = m.G1
	if cZ == 2 {
		goto aK
	}
	a7 = aq
aL:
	c6 = m.G1
	if c6 == 0 {
		goto aM
	}
	V = a5
	W = a6
aN:
	c8 = m.G1
	ba = 0
	if base.B2i32(c8 == ba)|base.B2i32(a7 == ba) != 0 {
		goto aO
	}
	q = V
aP:
	db = m.G1
	if db == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = 1
	dm = m.G1
	if dm == be {
		i = c
		j = U
		k = H
		l = f
		n = d
		o = be
		goto a
	}
	X = av
	goto t
aI:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	cX = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	p = cW
	a5 = cX
	a6 = cY
	goto aJ
aR:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(au))) = p
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	av = 0
	goto d
aK:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a7 = c5
	goto aL
aM:
	if !(0 <= p+1073741824) {
		a9 = p >> 31
		c7 = *(*int32)(unsafe.Add(a, _consts[9]))
		V = c7
		W = a9 ^ p - a9
		goto aN
	}
	a8 = 1
	av = p<<(uint(a8)%32) | a8
	goto d
aO:
	as = 1
	m.StepsLeft = b - 1
	c9 = Fn1604(m, V, as, as)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == as {
		goto aR
	}
	q = c9
	goto aP
aQ:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if at&16384 != 0 {
		goto aS
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = W
	bc = at
	bd = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bd
	if p < 0 {
		goto aU
	}
aV:
	av = q
	goto d
aS:
	bb = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	bc = bb
	bd = W
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(q))) = bc & -8193
	goto aV
u:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	goto v
w:
	bf = 2
	m.StepsLeft = b - 1
	dp = Fn6978(m, f, H, bf, u)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = c
		j = X
		k = H
		l = f
		n = d
		o = bf
		goto a
	}
	bg = dp
	goto x
y:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	Y = c + 20
	I = dt
	goto z
A:
	m.StepsLeft = b - 1
	dv = m.T0[I].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = c
		j = Y
		k = I
		l = f
		n = d
		o = 3
		goto a
	}
	Z = dv
	goto B
C:
	if Z != 0 {
		aH = Z
		bE = I
		bF = f
		bG = d
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934593
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bh
	aa = base.B2i32(bh == 2)
	goto D
E:
	if aa != 0 {
		ax = r
		ay = aa
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aw != 0 {
		ax = r
		ay = aw
		goto e
	}
	ab = aw
	goto F
G:
	m.StepsLeft = b - 1
	dA = Fn5882(m, r, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = c
		j = r
		k = ab
		l = f
		n = d
		o = 4
		goto a
	}
	bi = dA
	goto H
I:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = ab
	az = dD | 16
	goto L
J:
	bj = ax
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+140))
	J = bl
	K = base.B2i32(bl == 0)
	goto N
O:
	bm = dG
	goto P
Q:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 5) != 0 {
		goto aW
	}
aX:
	es = m.G1
	if es == 0 {
		goto aY
	}
	ad = J
	ae = K
	af = f
	ag = d
aZ:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 6) != 0 {
		goto a0
	}
	aG = ad
a1:
	eC = m.G1
	if eC == 0 {
		goto a2
	}
a3:
	bA = aG
	bB = ae
	bC = af
	bD = ag
	goto R
aW:
	y = 0
	dI = m.G1
	if dI == 2 {
		goto a4
	}
	g = J
	bn = y
	aA = y
	bo = y
	bp = y
	bq = y
a5:
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	br = y
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	aB = bn
	bu = aA
	aC = bq
a9:
	d5 = m.G1
	if d5 == 0 {
		goto ba
	}
	bv = aB
	bw = bu
	ac = bp
bb:
	L = bv
	aD = bw
	bx = bo
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = m.G1
	if d6 == 0 {
		goto bd
	}
	aE = bx
be:
	d9 = m.G1
	by = 0
	if base.B2i32(d9 == by)|base.B2i32(br == by) != 0 {
		goto bf
	}
bg:
	eb = m.G1
	if eb == 0 {
		goto bh
	}
g:
	ef = m.G1
	if ef == 0 {
		goto bi
	}
h:
	er = m.G1
	if er == 1 {
		i = c
		j = J
		k = K
		l = f
		n = d
		o = 5
		goto a
	}
	goto aX
a4:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 24
	dM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = dN
	bn = dS
	aA = dO
	bo = dP
	bp = dQ
	bq = dR
	goto a5
bj:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aC
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 24
	goto h
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	br = dZ
	goto a7
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if d1 != 0 {
		goto bk
	}
	bs = aA
bl:
	bt = g + 60
	d4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	aB = base.B2i32(d4 <= 0)
	bu = bs
	aC = bt
	goto a9
bk:
	d2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	d3 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn2967(m, d2)
	a = m.M
	b = m.StepsLeft
	bs = d3
	goto bl
ba:
	if aB != 0 {
		goto g
	}
	bv = 16
	bw = 0
	ac = g + 48
	goto bb
bd:
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+L-16)))
	aE = d8
	goto be
bf:
	m.StepsLeft = b - 1
	Fn6694(m, aE)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bj
	}
	goto bg
bh:
	ec = *(*int32)(unsafe.Add(a, uint32(ac)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+L-12)))
	m.StepsLeft = b - 1
	Fn2967(m, ed)
	a = m.M
	b = m.StepsLeft
	aF = aD + 1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	ee = base.B2i32(aF < bz)
	if aF < bz {
		L = L + 24
		aD = aF
		bx = ee
		goto bc
	}
	goto g
bi:
	eg = *(*int32)(unsafe.Add(a, uint32(g+32)))
	m.StepsLeft = b - 1
	Fn2967(m, eg)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(g+48)))
	m.StepsLeft = b - 1
	Fn2967(m, eh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, g)
	a = m.M
	b = m.StepsLeft
	goto h
aY:
	et = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ad = ey
	ae = eu
	af = ev
	ag = ew
	goto aZ
a0:
	m.StepsLeft = b - 1
	eA = Fn6713(m, ad, ae, af, ag)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		i = c
		j = ad
		k = ae
		l = af
		n = ag
		o = 6
		goto a
	}
	aG = eA
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aG
	goto a3
S:
	m.G0 = u + 16
	m.StepsLeft = b
	return 1
U:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aI = eF
	goto V
W:
	m.StepsLeft = b - 1
	Fn1343(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = aI
		j = aH
		k = bE
		l = bF
		n = bG
		o = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bK, bL, bM, bN, bO, y, bP, bQ, bR, bS, k, z, R, aG, bT int32
	var bU, bV, bW, bX, bY, bZ, d, b0, b1, S, A, c, b2, T, aH, b3 int32
	var aI, U, aJ, b4, b5, b6, V, B, aK, aL, C, D, r, b7, aM, W int32
	var b8, b9, ca, cb, cc, l, cd, ce, cf, cg, ch, ci, X, Y, Z, E int32
	var aN, aO, cj, ck, cl, cm, cn, co, cp, aP, cq, cr, aa, aQ, ab, ac int32
	var cs, aR, ct, cu, aS, cv, cw, cx, cy, cz, cA, cB, n, cC, cD, cE int32
	var aT, cF, aU, cG, F, aV, G, ad, cH, ae, cI, cJ, cK, cL, cM, aW int32
	var cN, cO, s, aX, cP, cQ, cR, cS, cT, cU, cV, af, cW, cX, aY, t int32
	var aZ, cY, cZ, a0, c0, c1, c2, c3, ag, c4, a1, c5, c6, a2, a3, c7 int32
	var c8, c9, da, db, dc, a4, dd, de, df, a5, dg, dh, e, a6, o, di int32
	var H, dj, ah, dk, dl, dm, dn, do, a7, dp, dq, I, a8, dr, ds, dt int32
	var du, dv, dw, dx, a9, dy, ba, f, bb, dz, dA, dB, bc, dC, dD, ai int32
	var dE, bd, dF, dG, dH, dI, dJ, dK, dL, be, dM, dN, dO, bf, dP, bg int32
	var dQ, u, dR, bh, dS, dT, bi, dU, aj, bj, dV, bk, ak, bl, dW, dX int32
	var dY, al, J, bm, bn, K, v, L, dZ, am, d0, d1, d2, d3, d4, p int32
	var d5, d6, d7, d8, d9, ea, an, ao, ap, N, bo, bp, eb, ec, ed, ee int32
	var ef, eg, eh, bq, ei, ej, aq, br, ar, as, ek, bs, el, em, bt, en int32
	var eo, ep, eq, er, es, et, q, eu, ev, ew, bu, ex, bv, ey, at, bw int32
	var au, av, aw, ez, bx, ax, ay, eA, eB, O, eC, eD, eE, by, az, aA int32
	var eF, eG, P, eH, eI, eJ, aB, bz, bA, eK, aC, eL, eM, eN, eO, eP int32
	var bB, eQ, eR, w, bC, eS, eT, eU, eV, eW, eX, eY, aD, eZ, e0, bD int32
	var x, bE, e1, e2, bF, e3, e4, e5, e6, aE, e7, bG, e8, e9, bH, bI int32
	var fa, fb, fc, fd, fe, ff, bJ, fg, fh, fi, fj, fk, g, h, i, j int32
	var fl, fm, fn, fo, fp, fq, Q, fr, fs, ft int32
	aF = 0
	bK = m.G1
	if bK == 2 {
		goto i
	}
	k = l0
	z = l1
	R = l2
	aG = aF
j:
	bT = m.G1
	if bT == 2 {
		goto k
	}
	d = aF
l:
	b0 = m.G1
	if b0 == 0 {
		goto m
	}
	A = z
	c = aG
n:
	b2 = m.G1
	if b2 == 0 {
		goto o
	}
	C = k
	D = A
	r = R
p:
	b7 = m.G1
	aM = 0
	if base.B2i32(b7 == aM)|base.B2i32(d == aM) != 0 {
		goto q
	}
	aU = C
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	G = aU
	ad = D
t:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	dh = m.G1
	if dh == 0 {
		goto w
	}
	e = G
	a6 = ad
	o = r
x:
	di = m.G1
	if di != 0 {
		goto y
	}
	H = c + 12
z:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	bg = H
B:
	dQ = m.G1
	if dQ == 0 {
		goto C
	}
	K = e
	v = bg
	L = o
D:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	bv = K
F:
	ey = m.G1
	if ey == 0 {
		goto G
	}
	bw = bv
H:
	au = bw
	av = v
	aw = L
b:
	ez = m.G1
	if ez == 0 {
		goto I
	}
	bx = au
	ax = av
	ay = aw
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	O = bx
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	eE = m.G1
	if eE == 0 {
		goto O
	}
	by = O
	az = ax
	aA = ay
P:
	eF = m.G1
	if eF == 0 {
		goto Q
	}
	P = by
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	aB = P
	bz = az
	bA = aA
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
i:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = bP
	z = bS
	R = bQ
	aG = bR
	goto j
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = j
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	m.StepsLeft = b
	return
k:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	d = bZ
	goto l
m:
	b1 = m.G0
	S = b1 - 48
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = z
	A = base.B2i32(z != 2)
	c = S
	goto n
o:
	if A != 0 {
		e = k
		a6 = A
		o = R
		goto x
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16976656
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if aH&16 == T {
		goto Z
	}
	V = T
	B = aH
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	aK = B & 64
	if aK != 0 {
		bx = aK
		ax = V
		ay = B
		goto J
	}
	aL = c + 16
	C = aL
	D = aL
	r = B
	goto p
Z:
	b3 = m.G0
	aI = 16
	U = b3 - aI
	m.G0 = U
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aJ
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	b5 = Fn6941(m, b4)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aI
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	V = base.B2i32(base.B2i32(b5 != 0) != 0)
	B = b6
	goto aa
q:
	W = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	X = 906
	Y = C
	Z = 907
	E = D
	aN = W
	aO = W
ac:
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	aP = W
ae:
	cq = m.G1
	if cq == 0 {
		goto af
	}
	ab = aN
	ac = aO
ag:
	cs = m.G1
	aR = 0
	if base.B2i32(cs == aR)|base.B2i32(aP == aR) != 0 {
		goto ah
	}
	aS = E
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = m.G1
	if cF == 1 {
		g = C
		h = D
		i = r
		j = 0
		goto a
	}
	aU = aT
	goto r
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+20))
	X = cd
	Y = ce
	Z = cf
	E = cg
	aN = ci
	aO = ch
	goto ac
ak:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aT = 0
	goto c
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aP = cp
	goto ae
af:
	cr = m.G0
	aa = cr - 16
	m.G0 = aa
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aQ
	ab = aQ
	ac = aa
	goto ag
ah:
	m.StepsLeft = b - 1
	ct = Fn2501(m, ab, X, Y, Z, E)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ak
	}
	aS = ct
	goto ai
aj:
	m.G0 = ac + 16
	aT = aS
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aV = base.B2i32(F == 0)
	if F == 0 {
		au = F
		av = aV
		aw = r
		goto b
	}
	G = F
	ad = aV
	goto t
u:
	ae = 0
	cI = m.G1
	if cI == 2 {
		goto al
	}
	s = G
	aX = ae
am:
	cP = m.G1
	if cP == 2 {
		goto an
	}
	af = ae
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	t = aX
	aZ = ae
aq:
	cY = m.G1
	if cY == 0 {
		goto ar
	}
as:
	cZ = m.G1
	a0 = 0
	if base.B2i32(cZ == a0)|base.B2i32(af == a0) != 0 {
		goto at
	}
au:
	c1 = m.G1
	if c1 == 0 {
		goto av
	}
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
	ag = t
ay:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(af == 1) != 0 {
		goto az
	}
aA:
	c6 = m.G1
	if c6 == 0 {
		goto aB
	}
aC:
	a5 = 1
	dg = m.G1
	if dg == a5 {
		g = G
		h = ad
		i = r
		j = a5
		goto a
	}
	goto v
al:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aW)))
	cO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	s = cN
	aX = cO
	goto am
d:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a3
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = s
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	goto aC
an:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	af = cV
	goto ao
ap:
	cX = m.G0
	aY = cX - 16
	m.G0 = aY
	t = aY
	aZ = base.B2i32(4294967287 < uint32(s-9))
	goto aq
ar:
	if aZ != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	goto as
at:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, t)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		a2 = t
		a3 = 0
		goto d
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	c3 = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	ag = c3
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2494(m, ag, s)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c5 = m.G1
	if c5 == a1 {
		a2 = ag
		a3 = a1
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
	H = a6
	goto z
A:
	ah = 0
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	I = H
	a8 = ah
aE:
	dr = m.G1
	if dr == 2 {
		goto aF
	}
	a9 = ah
aG:
	dy = m.G1
	if dy == 0 {
		goto aH
	}
	f = a8
	bb = ah
aI:
	dz = m.G1
	if dz == 0 {
		goto aJ
	}
aK:
	dB = m.G1
	bc = 0
	if base.B2i32(dB == bc)|base.B2i32(a9 == bc) != 0 {
		goto aL
	}
	ai = f
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
aO:
	bd = ai
aP:
	dF = m.G1
	if dF == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dP = m.G1
	if dP == 1 {
		g = e
		h = H
		i = o
		j = 2
		goto a
	}
	bg = bf
	goto B
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(a7)))
	dq = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	I = dp
	a8 = dq
	goto aE
aR:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(be))) = I
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = f
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bf = 0
	goto e
aF:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a9 = dx
	goto aG
aH:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	f = ba
	bb = base.B2i32(ba == 0)
	goto aI
aJ:
	if bb != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if dA&31 == 5 {
		bd = f
		goto aP
	}
f:
	goto aK
aL:
	m.StepsLeft = b - 1
	dC = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aR
	}
	ai = dC
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	goto aO
aQ:
	bf = bd
	goto e
C:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto aS
	}
aT:
	bh = u + 16
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dS&32 != 0 {
		goto aU
	}
	bi = bh
aV:
	dU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj&16 == aj {
		goto aW
	}
	al = aj
	J = bj
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = al
	bm = J & 64
	if bm != 0 {
		by = bm
		az = al
		aA = J
		goto P
	}
	bn = c + 16
	K = bn
	v = bn
	L = J
	goto D
aS:
	dR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dR <= 0 {
		au = e
		av = u
		aw = o
		goto b
	}
	goto aT
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dT
	goto aV
aW:
	dV = m.G0
	bk = 16
	ak = dV - bk
	m.G0 = ak
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bl
	dW = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	dX = Fn6941(m, dW)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + bk
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(base.B2i32(dX != 0) != 0)
	J = dY
	goto aX
E:
	am = 0
	d0 = m.G1
	if d0 == 2 {
		goto aY
	}
	an = 906
	ao = K
	ap = 907
	N = v
	bo = am
	bp = am
aZ:
	eb = m.G1
	if eb == 2 {
		goto a0
	}
	bq = am
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
	ar = bo
	as = bp
a3:
	ek = m.G1
	bs = 0
	if base.B2i32(ek == bs)|base.B2i32(bq == bs) != 0 {
		goto a4
	}
	bt = N
a5:
	en = m.G1
	if en == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ex = m.G1
	if ex == 1 {
		g = K
		h = v
		i = L
		j = 3
		goto a
	}
	bv = bu
	goto F
aY:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 24
	d4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(p)+20))
	an = d5
	ao = d6
	ap = d7
	N = d8
	bo = ea
	bp = d9
	goto aZ
a7:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ar
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	bu = 0
	goto g
a0:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bq = eh
	goto a1
a2:
	ej = m.G0
	aq = ej - 16
	m.G0 = aq
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = br
	ar = br
	as = aq
	goto a3
a4:
	m.StepsLeft = b - 1
	el = Fn2501(m, ar, an, ao, ap, N)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto a7
	}
	bt = el
	goto a5
a6:
	m.G0 = as + 16
	bu = bt
	goto g
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if at != 0 {
		aB = at
		bz = v
		bA = L
		goto V
	}
	bw = at
	goto H
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return
K:
	eB = *(*int32)(unsafe.Add(a, _consts[13]))
	O = eB
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = O
		h = ax
		i = ay
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eG = *(*int32)(unsafe.Add(a, _consts[13]))
	P = eG
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = P
		h = az
		i = aA
		j = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aC = 0
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	w = aB
	bC = aC
a9:
	eS = m.G1
	if eS == 2 {
		goto ba
	}
	aD = aC
bb:
	eZ = m.G1
	if eZ == 0 {
		goto bc
	}
	x = bC
	bE = aC
bd:
	e1 = m.G1
	if e1 == 0 {
		goto be
	}
bf:
	e2 = m.G1
	bF = 0
	if base.B2i32(e2 == bF)|base.B2i32(aD == bF) != 0 {
		goto bg
	}
bh:
	e4 = m.G1
	if e4 == 0 {
		goto bi
	}
bj:
	e5 = m.G1
	if e5 == 0 {
		goto bk
	}
	aE = x
bl:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aD == 1) != 0 {
		goto bm
	}
bn:
	e9 = m.G1
	if e9 == 0 {
		goto bo
	}
bp:
	fj = m.G1
	if fj == 1 {
		g = aB
		h = bz
		i = bA
		j = 6
		goto a
	}
	goto X
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	eR = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	w = eQ
	bC = eR
	goto a9
h:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bI
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = w
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	goto bp
ba:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aD = eY
	goto bb
bc:
	e0 = m.G0
	bD = e0 - 16
	m.G0 = bD
	x = bD
	bE = base.B2i32(4294967287 < uint32(w-9))
	goto bd
be:
	if bE != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, x)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bH = x
		bI = 0
		goto h
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	e6 = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	aE = e6
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2494(m, aE, w)
	a = m.M
	b = m.StepsLeft
	bG = 1
	e8 = m.G1
	if e8 == bG {
		bH = aE
		bI = bG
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
func Fn1357(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16976656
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
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	bW = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bX = Fn6941(m, bW)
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
	R = 906
	S = x
	T = 907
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
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aG
	V = aG
	W = U
	goto ag
ah:
	m.StepsLeft = b - 1
	cl = Fn2501(m, V, R, S, T, z)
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
	Fn2365(m, 16883477, q)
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
	cV = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	aa = cV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2494(m, aa, p)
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
	du = Fn4447(m, f, 5, 16845851, 3377)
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
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = be
	dN = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	dO = Fn6941(m, dN)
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
	ag = 906
	ah = E
	ai = 907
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
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bl
	ak = bl
	al = aj
	goto a3
a4:
	m.StepsLeft = b - 1
	ec = Fn2501(m, ak, ag, ah, ai, F)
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
	es = *(*int32)(unsafe.Add(a, _consts[13]))
	I = es
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16798448, 0)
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
	ex = *(*int32)(unsafe.Add(a, _consts[13]))
	J = ex
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16798448, 0)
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
	Fn2365(m, 16883477, u)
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
	eX = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	as = eX
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2494(m, as, t)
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
func Fn1361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bb, bc, bd, be, bf, f, bg, bh, bi, bj, bk, bl, x, P, ak int32
	var al, Q, R, bm, bn, bo, bp, bq, br, bs, g, bt, bu, am, bv, y int32
	var c, bw, an, h, ao, ap, n, bx, by, bz, bA, aq, z, A, bB, ar int32
	var bC, bD, e, bE, o, bF, bG, as, bH, B, bI, at, bJ, bK, d, bL int32
	var au, C, D, bM, av, bN, bO, aw, ax, ay, S, bP, az, T, aA, bQ int32
	var bR, bS, aB, U, aC, aD, E, p, F, bT, V, bU, bV, bW, bX, bY int32
	var i, bZ, b0, b1, b2, b3, b4, W, X, Y, G, aE, aF, b5, b6, b7 int32
	var b8, b9, ca, cb, aG, cc, cd, Z, aH, aa, ab, ce, aI, cf, cg, aJ int32
	var ch, ci, cj, ck, cl, cm, cn, j, co, cp, cq, aK, cr, aL, cs, aM int32
	var aN, ct, aO, aP, aQ, H, cu, aR, aS, I, aT, cv, ac, aU, aV, aW int32
	var aX, J, K, L, N, cw, aY, ad, ae, af, cx, cy, O, cz, cA, cB int32
	var aZ, ag, a0, a1, cC, ah, cD, cE, cF, cG, cH, a2, cI, cJ, q, a3 int32
	var cK, cL, cM, cN, cO, cP, cQ, ai, cR, cS, a4, r, a5, cT, cU, a6 int32
	var cV, cW, cX, cY, aj, cZ, a7, c0, c1, a8, a9, c2, c3, c4, c5, c6 int32
	var c7, ba, c8, c9, da, db, dc, s, t, u, v, w, dd, de, df, dg int32
	var dh, di, k, dj, dk, dl int32
	l = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	x = l0
	P = l1
	ak = l
	al = l
	Q = l
	R = l
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	g = l
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	y = ak
	c = al
j:
	bw = m.G1
	if y != 0 {
		goto k
	}
	an = 1
l:
	if an == 0 {
		J = x
		K = y
		L = Q
		N = R
		goto b
	}
	h = x
	ao = y
	ap = Q
	n = R
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto n
	}
	z = ao
	A = ap
o:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(g == ar) != 0 {
		goto p
	}
	e = z
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	o = A
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	B = h
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	d = B
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	C = o
	D = n
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	E = e
	p = C
	F = D
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	aL = E
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	aO = aL
G:
	aP = aO
	aQ = p
	H = F
H:
	cu = m.G1
	if cu == 0 {
		goto I
	}
	aW = aP
	aX = aQ
J:
	J = d
	K = aW
	L = aX
	N = H
b:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	aY = J
	ad = K
	ae = L
	af = N
L:
	cx = m.G1
	if cx == 0 {
		goto M
	}
	O = aY
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	aZ = O
	ag = ad
	a0 = ae
	a1 = af
R:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
T:
	dc = m.G1
	if dc == 0 {
		goto U
	}
	m.StepsLeft = b
	return
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = bg
	P = bl
	ak = bh
	al = bi
	Q = bj
	R = bk
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = w
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	m.StepsLeft = b
	return
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	g = bs
	goto h
i:
	bu = m.G0
	am = bu - 48
	m.G0 = am
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	y = bv & 4
	c = am
	goto j
k:
	an = bw
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4097
	by = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	aq = c + 16
	z = aq
	A = aq
	goto o
p:
	m.StepsLeft = b - 1
	bC = Fn2498(m, 928, z, 929, A, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = h
		t = z
		u = A
		v = n
		w = 0
		goto a
	}
	e = bC
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	o = base.B2i32(e != 2)
	goto s
t:
	if o != 0 {
		d = h
		goto y
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	as = bG & 4
	if as != 0 {
		J = as
		K = e
		L = o
		N = n
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	B = bH
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16862125, 0)
	a = m.M
	b = m.StepsLeft
	at = 1
	bJ = m.G1
	if bJ == at {
		s = B
		t = e
		u = o
		v = n
		w = at
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = base.B2i32(au <= 0)
	D = au
	goto A
B:
	if C != 0 {
		aP = e
		aQ = C
		H = D
		goto H
	}
	av = e + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bN&32 != 0 {
		goto V
	}
	aw = av
W:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	S = ay & 16
	if S == ax {
		goto X
	}
	aB = ax
	U = ay
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	aC = U & 64
	if aC != 0 {
		aY = d
		ad = aC
		ae = U
		af = S
		goto L
	}
	aD = c + 16
	E = aD
	p = aD
	F = S
	goto C
V:
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bO
	goto W
X:
	bP = m.G0
	az = 16
	T = bP - az
	m.G0 = T
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aA
	bQ = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	bR = Fn6941(m, bQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + az
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = base.B2i32(base.B2i32(bR != 0) != 0)
	U = bS
	goto Y
D:
	V = 0
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	W = 906
	X = E
	Y = 907
	G = p
	aE = V
	aF = V
aa:
	b5 = m.G1
	if b5 == 2 {
		goto ab
	}
	aG = V
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	aa = aE
	ab = aF
ae:
	ce = m.G1
	aI = 0
	if base.B2i32(ce == aI)|base.B2i32(aG == aI) != 0 {
		goto af
	}
	aJ = G
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cr = m.G1
	if cr == 1 {
		s = d
		t = E
		u = p
		v = F
		w = 2
		goto a
	}
	aL = aK
	goto E
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	W = bZ
	X = b0
	Y = b1
	G = b2
	aE = b4
	aF = b3
	goto aa
ai:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aa
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	aK = 0
	goto c
ab:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aG = cb
	goto ac
ad:
	cd = m.G0
	Z = cd - 16
	m.G0 = Z
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aH
	aa = aH
	ab = Z
	goto ae
af:
	m.StepsLeft = b - 1
	cf = Fn2501(m, aa, W, X, Y, G)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ai
	}
	aJ = cf
	goto ag
ah:
	m.G0 = ab + 16
	aK = aJ
	goto c
F:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aM != 0 {
		aZ = d
		ag = aM
		a0 = p
		a1 = F
		goto R
	}
	aN = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	ct = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = ct
	goto G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = base.B2i32(aR == 2)
	if aS == 0 {
		goto aj
	}
	ac = aS
ak:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aV = base.B2i32(aU&4 == 0)
	if aU&4 == 0 {
		h = d
		ao = aV
		ap = ac
		n = H
		goto m
	}
	aW = aV
	aX = ac
	goto J
aj:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cv = base.B2i32(I < aT)
	if I < aT {
		J = d
		K = cv
		L = I
		N = H
		goto b
	}
	ac = I
	goto ak
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return
M:
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	O = cy
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = O
		t = ad
		u = ae
		v = af
		w = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ah = 0
	cD = m.G1
	if cD == 2 {
		goto al
	}
	q = ag
	a3 = ah
am:
	cK = m.G1
	if cK == 2 {
		goto an
	}
	ai = ah
ao:
	cR = m.G1
	if cR == 0 {
		goto ap
	}
	r = a3
	a5 = ah
aq:
	cT = m.G1
	if cT == 0 {
		goto ar
	}
as:
	cU = m.G1
	a6 = 0
	if base.B2i32(cU == a6)|base.B2i32(ai == a6) != 0 {
		goto at
	}
au:
	cW = m.G1
	if cW == 0 {
		goto av
	}
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	aj = r
ay:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ai == 1) != 0 {
		goto az
	}
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
aC:
	db = m.G1
	if db == 1 {
		s = aZ
		t = ag
		u = a0
		v = a1
		w = 4
		goto a
	}
	goto T
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	q = cI
	a3 = cJ
	goto am
d:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a9
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto aC
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ai = cQ
	goto ao
ap:
	cS = m.G0
	a4 = cS - 16
	m.G0 = a4
	r = a4
	a5 = base.B2i32(4294967287 < uint32(q-9))
	goto aq
ar:
	if a5 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto as
at:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, r)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a8 = r
		a9 = 0
		goto d
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	cY = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	aj = cY
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2494(m, aj, q)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c0 = m.G1
	if c0 == a7 {
		a8 = aj
		a9 = a7
		goto d
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, b, f, d int32
	var ak, al, U, a8, a9, ba, bb, bc, bd, be, q, bf, r, am, an, ao int32
	var bg, bh, ap, bi, g, i, aq, bj, ar, bk, bl, V, bm, C, bn, D int32
	var E, bo, as, bp, bq, F, at, br, bs, au, bt, av, aw, ax, s, j int32
	var G, bu, bv, ay, az, bw, t, bx, by, bz, bA, bB, u, bC, bD, bE int32
	var bF, bG, H, aA, aB, aC, aD, bH, bI, bJ, bK, bL, bM, bN, I, bO int32
	var bP, aE, aF, aG, W, bQ, bR, v, w, x, J, bS, aH, K, bT, aI int32
	var bU, bV, y, bW, aJ, k, aK, bX, aL, L, bY, bZ, aM, b0, l, b1 int32
	var X, b2, aN, b3, b4, Y, b5, b6, aO, b7, Z, aa, ab, ac, b8, b9 int32
	var ca, cb, cc, cd, z, ce, cf, cg, aP, aQ, ch, e, ci, aR, cj, ck int32
	var ad, cl, A, cm, cn, co, cp, cq, N, aS, cr, cs, ae, ct, aT, aU int32
	var n, af, cu, aV, cv, cw, B, ag, cx, ah, ai, aW, cy, cz, cA, O int32
	var aj, cB, P, Q, R, S, T, cC, cD, cE, cF, cG, cH, o, cI, cJ int32
	var cK int32
	p = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	b = l0
	f = l1
	d = l2
	ak = p
	al = p
	U = p
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	q = p
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	g = ak
	i = al
	aq = p
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	D = g
	E = U
o:
	bo = m.G1
	as = 0
	if base.B2i32(bo == as)|base.B2i32(q == as) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	aw = D
	ax = i
s:
	s = aw
	j = ax
	G = E
t:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto u
	}
	ay = base.B2i32(s != 2)
v:
	if ay != 0 {
		goto w
	}
	az = 1
x:
	if az != 0 {
		goto y
	}
	A = s
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aT = A
	aU = j
F:
	n = aT
	af = aU
d:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	ah = f
	ai = n
	aW = af
H:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
b:
	m.StepsLeft = c
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = a2
	f = a7
	d = a3
	ak = a4
	al = a5
	U = a6
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = T
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = c
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	q = be
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r <= 0 {
		goto e
	}
	if r < d {
		goto e
	}
	am = r - d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = an + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if bg&32 != 0 {
		goto L
	}
	ap = ao
M:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, ap+am, f, d)
	m.StepsLeft = c
	return
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = bi
	i = r
	aq = base.B2i32(r == 0)
	goto m
L:
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bh
	goto M
n:
	if aq != 0 {
		s = g
		j = i
		G = U
		goto t
	}
	ar = g + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bk&32 != 0 {
		goto N
	}
	V = ar
O:
	if g != 2 {
		goto P
	}
	C = 0
Q:
	if C != 0 {
		goto R
	}
S:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = bn
	E = C
	goto o
N:
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	V = bl
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = bm - i
	goto Q
R:
	base.MemoryCopy(m, V, i+V, C)
	goto S
p:
	m.StepsLeft = c - 1
	Fn5915(m, D, E)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = f
		Q = D
		R = i
		S = E
		T = 0
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = F + 16
	br = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if br&32 != 0 {
		goto T
	}
	au = at
U:
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	av = au + bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = F
	ax = av
	goto s
T:
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bs
	goto U
u:
	ay = j
	goto v
w:
	az = bu
	goto x
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
	e = s
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
	A = e
	goto z
V:
	t = 0
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	H = d
	aA = t
	aB = t
	aC = t
	aD = t
Z:
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	I = t
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	v = aA
	w = aB
	x = aC
	J = aD
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	K = H
af:
	bT = m.G1
	aI = 0
	if base.B2i32(bT == aI)|base.B2i32(I == aI) != 0 {
		goto ag
	}
	y = v
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	k = K
	aK = y
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	L = aK
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(I == 1) != 0 {
		goto am
	}
	l = L
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	X = w
ap:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(I == 2) != 0 {
		goto aq
	}
	Y = k
ar:
	b5 = m.G1
	if b5 == 0 {
		goto as
	}
at:
	aO = l
au:
	b7 = m.G1
	if b7 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = 1
	ch = m.G1
	if ch == aQ {
		P = f
		Q = s
		R = j
		S = G
		T = aQ
		goto a
	}
	e = aP
	goto W
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = bC
	aA = bG
	aB = bD
	aC = bE
	aD = bF
	goto Z
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ac
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = J
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aP = 0
	goto f
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	I = bN
	goto ab
ac:
	bP = m.G0
	aE = bP - 16
	m.G0 = aE
	aF = H + 17
	aG = 24
	if uint32(aG) < uint32(aF) {
		goto aw
	}
	W = aG
ax:
	m.StepsLeft = c - 1
	bQ = Fn2931(m, W)
	a = m.M
	c = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	v = base.B2i32(bQ == 0)
	w = W
	x = aE
	J = bR
	goto ad
aw:
	W = aF
	goto ax
ae:
	if v != 0 {
		k = H
		aK = v
		goto aj
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aH
	K = aH
	goto af
ag:
	m.StepsLeft = c - 1
	bU = Fn2814(m, K, J, 5, w)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		Z = K
		aa = v
		ab = w
		ac = 0
		goto c
	}
	y = bU
	goto ah
ai:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(y+16))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(y+12))) = aJ
	aO = y
	goto au
ak:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aL
	L = aL
	goto al
am:
	m.StepsLeft = c - 1
	bZ = Fn2814(m, L, J, 8197, 24)
	a = m.M
	c = m.StepsLeft
	aM = 1
	b0 = m.G1
	if b0 == aM {
		Z = k
		aa = L
		ab = w
		ac = aM
		goto c
	}
	l = bZ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = k
	*(*int64)(unsafe.Add(a, uint32(l+12))) = 0
	X = l + 16
	goto ap
aq:
	aN = 1
	m.StepsLeft = c - 1
	b3 = Fn2969(m, k, aN)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == aN {
		Z = k
		aa = l
		ab = X
		ac = 2
		goto c
	}
	Y = b3
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(b6)
	goto at
av:
	m.G0 = x + 16
	aP = aO
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	aR = e + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cj&32 != 0 {
		goto ay
	}
	ad = aR
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
g:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = cl
	af = ad
	goto d
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(aR)))
	ad = ck
	goto az
A:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cn == d {
		n = A
		af = j
		goto d
	}
	goto B
C:
	m.StepsLeft = c - 1
	Fn5963(m, A, d)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		P = f
		Q = A
		R = j
		S = G
		T = 2
		goto a
	}
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = N + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if cr&32 != 0 {
		goto aA
	}
	ae = aS
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	ct = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + ct
	aT = N
	aU = ae
	goto F
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(aS)))
	ae = cs
	goto aB
G:
	aV = n + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cv&32 != 0 {
		goto aC
	}
	B = aV
aD:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ag != 0 {
		goto aE
	}
aF:
	if d != 0 {
		goto aG
	}
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = cx
	ai = d + ag
	aW = B
	goto H
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = cw
	goto aD
aE:
	base.MemoryCopy(m, d+B, B, ag)
	goto aF
aG:
	base.MemoryCopy(m, B, f, d)
	goto aH
I:
	m.StepsLeft = c - 1
	Fn5915(m, ah, ai)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		P = ah
		Q = ai
		R = aW
		S = G
		T = 3
		goto a
	}
	goto J
K:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto b
	}
	if uint32(d) < uint32(O) {
		goto aI
	}
	aj = O
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O - aj
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + cB
	goto b
aI:
	aj = d
	goto aJ
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aN, aO, aP, aQ, aR, n, aS, aT, aU, aV, aW, aX, z, A, c int32
	var aj, g, e, aY, aZ, a0, a1, a2, a3, a4, k, a5, K, a6, L, B int32
	var a7, C, a8, o, D, a9, ba, ak, bb, bc, al, N, bd, be, am, an int32
	var ao, bf, ap, O, P, Z, bg, bh, aq, bi, aa, bj, Q, R, f, bk int32
	var ar, S, E, bl, as, bm, bn, bo, at, d, bp, au, p, bq, F, av int32
	var br, T, G, U, V, bs, bt, bu, ab, bv, h, l, i, j, bw, ac int32
	var bx, by, bz, aw, q, W, ad, ae, bA, af, bB, bC, ax, ay, az, H int32
	var ag, aA, I, X, bD, bE, aB, Y, bF, bG, bH, aC, ah, aD, aE, aF int32
	var aG, bI, ai, aH, aI, aJ, aK, aL, bJ, aM, bK, bL, r, s, t, u int32
	var v, w, x, bM, bN, bO, bP, bQ, bR, y, bS, bT, bU int32
	J = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	z = l0
	A = l1
	c = l2
	aj = J
	g = J
	e = J
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	k = J
g:
	a5 = m.G1
	if a5 != 0 {
		goto h
	}
	K = base.B2i32(2 <= uint32(z))
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	L = z
	B = K
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	o = L
	D = A
m:
	a9 = m.G1
	if a9|D == 0 {
		N = o >> 1
		goto n
	}
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(k == ak) != 0 {
		goto o
	}
	al = B
p:
	N = al
n:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	O = o
	P = D
	Z = N
r:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aa = O
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	Q = aa
	R = P
	f = Z
c:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	S = Q
	E = R
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	T = S
	G = E
	U = g
	V = e
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ab = T
A:
	bv = m.G1
	if bv == 0 {
		q = ab
		W = G
		ad = U
		ae = V
		goto B
	}
	h = ab
	l = G
	i = U
	j = V
a:
	bw = m.G1
	if bw != 0 {
		goto C
	}
	ac = 0
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aw = h
F:
	q = aw
	W = ac
	ad = i
	ae = j
B:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	ax = c
	ay = ad
	az = ae
H:
	H = q
	ag = W
	aA = ax
	I = ay
	X = az
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	Y = aA
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
	aC = H
M:
	ah = aC
	aD = ag
	aE = Y
	aF = I
	aG = X
N:
	bI = m.G1
	if bI == 0 {
		goto O
	}
	ai = ah
	aH = aD
	aI = aE
	aJ = f
	aK = aF
	aL = aG
P:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	bL = m.G1
	if bL == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = aS
	A = aX
	c = aT
	aj = aU
	g = aV
	e = aW
	goto e
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = x
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = w
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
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
	k = a4
	goto g
h:
	K = aj
	goto i
j:
	if K != 0 {
		ai = z
		aH = A
		aI = c
		aJ = K
		aK = g
		aL = e
		goto P
	}
	L = base.B2i32(z == 0)
	B = -1
	goto k
l:
	if L != 0 {
		Q = L
		R = A
		f = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = base.B2i32(C == 2)
	if C == 2 {
		Q = C
		R = a8
		f = B
		goto c
	}
	o = C
	D = base.B2i32(C&1 == 0)
	goto m
o:
	m.StepsLeft = b - 1
	bb = Fn4254(m, o)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		r = o
		s = D
		t = c
		u = B
		v = g
		w = e
		x = 0
		goto b
	}
	al = bb
	goto p
q:
	if N != 0 {
		Q = o
		R = D
		f = N
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[17]))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 0
	ao = base.B2i32(am&8192 == an)
	if ao == an {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = bf
U:
	O = be
	P = ap
	Z = ao
	goto r
T:
	ap = int32(uint32(am)>>15) & 127
	goto U
s:
	m.StepsLeft = b - 1
	bh = Fn1440(m, c, O, 0, P)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bi = m.G1
	if bi == aq {
		r = O
		s = P
		t = c
		u = Z
		v = g
		w = e
		x = aq
		goto b
	}
	aa = bh
	goto t
u:
	m.StepsLeft = b
	return aa
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	S = ar
	E = ar & 8192
	goto w
x:
	if E == 0 {
		goto V
	}
	bo = base.B2i32(S&4161536 != 32768)
	if S&4161536 != 32768 {
		h = bo
		l = E
		i = g
		j = e
		goto a
	}
	at = c + 12
W:
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	bp = base.B2i32(d == 0)
	if d == 0 {
		h = bp
		l = d
		i = g
		j = e
		goto a
	}
	au = d & 3
	if au != 0 {
		h = au
		l = d
		i = g
		j = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = base.B2i32(p&31 != 7)
	if p&31 != 7 {
		h = bq
		l = d
		i = p
		j = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	br = base.B2i32(F != av)
	if F != av {
		h = br
		l = d
		i = p
		j = F
		goto a
	}
	if f == 1 {
		goto X
	}
	T = f - 1
	G = d
	U = p
	V = F
	goto y
V:
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bm = base.B2i32(as != 1)
	if as != 1 {
		h = bm
		l = E
		i = g
		j = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+20)))
	at = bn
	goto W
X:
	H = d
	ag = d
	aA = c
	I = p
	X = F
	goto I
z:
	m.StepsLeft = b - 1
	bt = Fn1580(m, G, T)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		r = T
		s = G
		t = c
		u = f
		v = U
		w = V
		x = 2
		goto b
	}
	ab = bt
	goto A
C:
	ac = l
	goto D
E:
	m.StepsLeft = b - 1
	by = Fn1580(m, c, f)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		r = h
		s = ac
		t = c
		u = f
		v = i
		w = j
		x = 3
		goto b
	}
	aw = by
	goto F
G:
	af = base.B2i32(q == c)
	if base.B2i32(af == 0)&base.B2i32(q != W) != 0 {
		ah = q
		aD = W
		aE = af
		aF = ad
		aG = ae
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = af
	ay = bC
	az = bB
	goto H
J:
	if I&8192 != 0 {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aB = bE
Z:
	Y = aB
	goto K
Y:
	aB = int32(uint32(I)>>15) & 127
	goto Z
L:
	m.StepsLeft = b - 1
	bG = Fn1440(m, H, X, 0, Y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = H
		s = ag
		t = Y
		u = f
		v = I
		w = X
		x = 4
		goto b
	}
	aC = bG
	goto M
O:
	m.StepsLeft = b
	return ah
Q:
	aM = 1
	m.StepsLeft = b - 1
	Fn6954(m, ai, 0, aM)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aM {
		r = ai
		s = aH
		t = aI
		u = aJ
		v = aK
		w = aL
		x = 5
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b3 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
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
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cu = Fn2812(m, N, t, T, aW, U, aq)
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
	Fn2813(m, e)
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
	be = *(*int32)(unsafe.Add(a, _consts[0]))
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
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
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
	de = Fn2812(m, ac, Z, aa, bj, ab, az)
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
	Fn2813(m, f)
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
	dz = Fn2889(m, 0, 4)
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
	dE = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = dE
	O = bC
	goto I
aS:
	bC = l + 12
	goto aT
J:
	m.StepsLeft = b - 1
	dG = Fn1414(m, ai, c)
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
	Fn1418(m, d, 0, c, ak, d)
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
	Fn1480(m, l, z, c, aD, aD, aD)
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
func Fn1649(m *base.Module, l0 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, K, j, n, k, aN int32
	var aO, aP, aQ, aR, aS, aT, o, aU, p, aV, w, aW, L, aX, q, aY int32
	var N, O, aZ, a0, P, a1, Q, R, S, T, U, c, V, a2, a3, r int32
	var s, a4, a5, W, a6, f, a7, a8, a9, x, X, Y, y, Z, aa, ab int32
	var ac, ad, z, ae, g, af, ag, ah, ai, aj, ak, al, am, an, ao, ba int32
	var bb, ap, A, B, bc, bd, be, C, D, E, F, G, bf, bg, bh, bi int32
	var bj, bk, h, bl, bm, bn int32
	var bo, bp, d, aq, ar, t, u, H, as, I, at, l, au, av, aw, ax float64
	var ay, v, az, aA, aB, aC, aD, J float64
	i = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	d = l0
	K = i
	j = i
	n = i
	k = i
	aq = float64(0)
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	o = i
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	p = K
	t = aq
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	w = p
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	q = w
l:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(o == N) != 0 {
		goto m
	}
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	P = q
	H = t
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	T = P
	U = j
	at = H
r:
	c = T
	V = U
	l = at
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	r = V
	s = n
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	f = k
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	al = c
	am = r
	an = s
	ao = f
	aD = l
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	A = al
	B = am
A:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	bo = *(*float64)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*float64)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = bo
	K = aJ
	j = aM
	n = aK
	k = aL
	aq = bp
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*float64)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 32
	m.StepsLeft = b
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = aT
	goto f
g:
	ar = base.F64_abs(d)
	p = base.F64_eq(ar, math.Float64frombits(uint64(0x7ff0000000000000)))
	t = ar
	goto h
i:
	if p != 0 {
		al = p
		am = j
		an = n
		ao = k
		aD = t
		goto y
	}
	w = base.F64_ne(d, d)
	goto j
k:
	if w != 0 {
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		q = aX
		goto l
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto E
	}
	u = d
F:
	L = base.F64_ge(u, float64(1))
	if L != 0 {
		P = L
		H = u
		goto p
	}
	c = 0
	V = j
	l = u
	goto s
E:
	u = base.F64_neg(d)
	goto F
m:
	O = 0
	m.StepsLeft = b - 1
	Fn2345(m, q, 16898626, O)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		C = q
		D = j
		E = n
		F = k
		J = t
		G = O
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = 0
	as = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + 1
	I = base.F64_mul(as, float64(2.3283064365386963e-10))
	S = base.F64_ge(I, float64(1))
	if S != 0 {
		Q = R
		as = I
		goto G
	}
	T = R
	U = S
	at = I
	goto r
t:
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	r = a3
	s = base.F64_ge(d, float64(0))
	goto u
v:
	m.StepsLeft = b - 1
	a5 = Fn1604(m, r, c, s)
	a = m.M
	b = m.StepsLeft
	W = 1
	a6 = m.G1
	if a6 == W {
		C = c
		D = r
		E = s
		F = k
		J = l
		G = W
		goto a
	}
	f = a5
	goto w
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a8&64 != 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = a9
I:
	if c == 0 {
		goto b
	}
	X = c & 3
	if X == 0 {
		goto J
	}
	Y = c
	y = x + c<<2 - 4
	Z = X
	au = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = base.F64_mul(au, float64(4.294967296e+09))
	aa = base.I32_trunc_sat_f64_u(av)
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	aw = base.F64_sub(av, base.F64_convert_i32_u(aa))
	ab = 1
	ac = Y - ab
	ad = Z - ab
	if ad != 0 {
		Y = ac
		y = y - 4
		Z = ad
		au = aw
		goto K
	}
	z = ac
	ax = aw
L:
	if uint32(c) < 4 {
		goto b
	}
	ae = z
	g = x + z<<2 - 16
	ay = ax
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = float64(4.294967296e+09)
	az = base.F64_mul(ay, v)
	af = base.I32_trunc_sat_f64_u(az)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = af
	aA = base.F64_mul(base.F64_sub(az, base.F64_convert_i32_u(af)), v)
	ag = base.I32_trunc_sat_f64_u(aA)
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ag
	ah = 4
	aB = base.F64_mul(base.F64_sub(aA, base.F64_convert_i32_u(ag)), v)
	ai = base.I32_trunc_sat_f64_u(aB)
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = ai
	aC = base.F64_mul(base.F64_sub(aB, base.F64_convert_i32_u(ai)), v)
	aj = base.I32_trunc_sat_f64_u(aC)
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = ae - ah
	if ak != 0 {
		ae = ak
		g = g - 16
		ay = base.F64_sub(aC, base.F64_convert_i32_u(aj))
		goto M
	}
b:
	m.StepsLeft = b
	return f
H:
	x = f + 12
	goto I
J:
	z = c
	ax = l
	goto L
z:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	if base.F64_lt(d, float64(0)) != 0 {
		goto N
	}
	ap = 16777914
O:
	A = bb
	B = ap
	goto A
N:
	ap = 16777903
	goto O
B:
	m.StepsLeft = b - 1
	Fn2345(m, A, B, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		C = A
		D = B
		E = an
		F = ao
		J = aD
		G = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bu, bv, bw, bx, by, B, bz, bA, bB, bC, e, ai, aJ, C, bD int32
	var bE, bF, bG, bH, bI, bJ, i, bK, bL, D, E, F, bM, aK, aj, bN int32
	var bO, bP, bQ, bR, aL, bS, bT, G, aM, bU, bV, bW, bX, bY, bZ, b0 int32
	var aN, b1, aO, f, aP, b2, b3, b4, aQ, b5, b6, ak, b7, aR, b8, b9 int32
	var ca, cb, cc, cd, ce, aS, cf, cg, ch, aT, ci, aU, cj, ck, o, cl int32
	var aV, cm, cn, co, cp, cq, al, cr, cs, ct, H, am, aW, cu, cv, cw int32
	var cx, cy, cz, cA, aX, cB, cC, an, cD, aY, aZ, cE, cF, a0, cG, cH int32
	var cI, cJ, cK, cL, cM, ao, cN, cO, cP, a1, a2, cQ, p, cR, cS, cT int32
	var cU, cV, cW, q, cX, cY, cZ, c0, c1, ap, aq, a3, a4, ar, c2, c3 int32
	var c4, c5, c6, c7, c8, I, c9, da, J, db, dc, r, j, K, s, dd int32
	var a5, de, a6, df, dg, as, dh, L, di, N, dj, a7, dk, dl, dm, dn int32
	var do, O, dp, dq, dr, ds, P, at, au, av, dt, du, dv, dw, dx, dy int32
	var dz, dA, a8, a9, dB, dC, ba, dD, dE, dF, dG, dH, dI, dJ, Q, dK int32
	var dL, dM, bb, bc, dN, k, dO, aw, dP, bd, dQ, dR, ax, dS, dT, dU int32
	var be, R, dV, ay, az, aA, aB, aC, dW, dX, dY, dZ, d0, d1, t, d2 int32
	var d3, d4, bf, d5, u, d6, S, d7, d8, d9, ea, eb, T, ec, ed, ee int32
	var ef, l, bg, bh, g, eg, eh, ei, ej, ek, el, em, v, en, bi, bj int32
	var bk, eo, w, U, ep, bl, eq, bm, er, es, aD, et, h, eu, ev, bn int32
	var ew, c, ex, n, ey, ez, bo, bp, aE, V, W, eA, X, aF, aG, eB int32
	var eC, eD, bq, eE, br, eF, bs, Y, Z, aa, eG, eH, eI, ab, ac, ad int32
	var ae, af, eJ, eK, eL, eM, eN, eO, ag, eP, eQ, eR, aH, eS, aI, eT int32
	var eU, eV, bt, eW, x, y, z, A, eX, eY, eZ, e0, e1, e2, ah, e3 int32
	var e4, e5 int32
	d = 0
	bu = m.G1
	if bu == 2 {
		goto l
	}
	e = l0
	ai = l1
	aJ = d
	C = d
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	i = d
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	E = ai
	F = aJ
q:
	bM = m.G1
	aK = 0
	if base.B2i32(bM == aK)|base.B2i32(i == aK) != 0 {
		goto r
	}
	aU = E
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	o = aU
u:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	p = C
w:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	u = o
y:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	aI = e
A:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	bt = u
C:
	eW = m.G1
	if eW == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = bz
	ai = bC
	aJ = bA
	C = bB
	goto m
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = A
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = z
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	i = bJ
	goto o
p:
	bL = m.G0
	D = bL - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ai
	E = D + 12
	F = D
	goto q
r:
	aj = 0
	bN = m.G1
	if bN == 2 {
		goto E
	}
	G = E
	aM = aj
F:
	bU = m.G1
	if bU == 2 {
		goto G
	}
	aN = aj
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	f = aM
	aP = aj
J:
	b2 = m.G1
	if b2 == 0 {
		goto K
	}
L:
	b4 = m.G1
	aQ = 0
	if base.B2i32(b4 == aQ)|base.B2i32(aN == aQ) != 0 {
		goto M
	}
	ak = f
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
P:
	aR = ak
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		x = e
		y = E
		z = C
		A = 0
		goto a
	}
	aU = aT
	goto s
E:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	bT = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	G = bS
	aM = bT
	goto F
S:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = G
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = f
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aT = 0
	goto g
G:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aN = b0
	goto H
I:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	f = aO
	aP = base.B2i32(aO == 0)
	goto J
K:
	if aP != 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3&31 == 5 {
		aR = f
		goto Q
	}
h:
	goto L
M:
	m.StepsLeft = b - 1
	b5 = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto S
	}
	ak = b5
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	goto P
R:
	aT = aR
	goto g
t:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = ck
	goto u
v:
	aV = 0
	cm = m.G1
	if cm == 2 {
		goto T
	}
	H = 16836781
	am = 4
	aW = aV
U:
	cu = m.G1
	if cu == 2 {
		goto V
	}
	aX = aV
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	an = aW
Y:
	cD = m.G1
	aY = 0
	if base.B2i32(cD == aY)|base.B2i32(aX == aY) != 0 {
		goto Z
	}
	a0 = H
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = 1
	cQ = m.G1
	if cQ == a2 {
		x = e
		y = o
		z = C
		A = a2
		goto a
	}
	p = a1
	goto w
T:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	cs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(al)+8))
	H = cr
	am = cs
	aW = ct
	goto U
ac:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aZ
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = H
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	a1 = 0
	goto i
V:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aX = cA
	goto W
X:
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	an = cC
	goto Y
Z:
	aZ = 0
	m.StepsLeft = b - 1
	cE = Fn5906(m, an, H, am, aZ)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto ac
	}
	a0 = cE
	goto aa
ab:
	a1 = a0
	goto i
x:
	cS = m.G1
	if cS == 2 {
		goto ad
	}
	ap = o
	aq = p
	a3 = d
	a4 = d
	ar = d
ae:
	c2 = m.G1
	if c2 == 2 {
		goto af
	}
	I = d
ag:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	r = ap
	j = aq
	K = a3
	s = a4
ai:
	dd = m.G1
	if r != 0 {
		goto aj
	}
	a5 = 1
ak:
	if a5 != 0 {
		goto al
	}
	L = r
am:
	di = m.G1
	if di != 0 {
		goto an
	}
	N = K + 8
ao:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(I == 1) != 0 {
		goto ap
	}
	k = L
aq:
	dO = m.G1
	if dO != 0 {
		goto ar
	}
	aw = base.B2i32(k == 0)
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	ax = j
au:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(I == 2) != 0 {
		goto av
	}
	be = ax
aw:
	R = be
c:
	dV = m.G1
	if dV == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d5 = m.G1
	if d5 == 1 {
		x = e
		y = o
		z = p
		A = 2
		goto a
	}
	u = bf
	goto y
ad:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 20
	cW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	cY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = cX
	aq = c1
	a3 = cY
	a4 = cZ
	ar = c0
	goto ae
d:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aC
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	bf = 0
	goto j
af:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	I = c8
	goto ag
ah:
	da = m.G0
	J = da - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	db = *(*int32)(unsafe.Add(a, _consts[19]))
	dc = *(*int32)(unsafe.Add(a, _consts[20]))
	r = dc
	j = 0
	K = J
	s = db
	goto ai
aj:
	a5 = dd
	goto ak
al:
	de = m.G1
	a6 = 0
	if base.B2i32(de == a6)|base.B2i32(I == a6) != 0 {
		goto ay
	}
	as = r
az:
	dh = m.G1
	if dh == 0 {
		goto aA
	}
aB:
	L = as
	goto am
ay:
	m.StepsLeft = b - 1
	df = Fn6292(m, 16861489, 7)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ay = r
		az = j
		aA = s
		aB = ar
		aC = 0
		goto d
	}
	as = df
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[20])) = as
	goto aB
an:
	N = ar
	goto ao
ap:
	a7 = 2
	dk = m.G1
	if dk == a7 {
		goto aC
	}
	P = s
	at = L
	au = a7
	av = N
aD:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aE
	}
	a8 = 0
aF:
	if base.B2i32(dt == 0)|base.B2i32(a8 == 0) != 0 {
		goto aG
	}
	ba = P
aH:
	dD = m.G1
	if dD == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = 1
	dN = m.G1
	if dN == bc {
		ay = L
		az = j
		aA = s
		aB = N
		aC = bc
		goto d
	}
	k = bb
	goto aq
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	dq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = dp
	at = dq
	au = dr
	av = ds
	goto aD
aJ:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a9
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bb = 0
	goto k
aE:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a8 = dA
	goto aF
aG:
	a9 = 0
	m.StepsLeft = b - 1
	dB = Fn6990(m, P, at, au, av, 10, a9)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aJ
	}
	ba = dB
	goto aH
aI:
	bb = ba
	goto k
ar:
	aw = s
	goto as
at:
	if aw != 0 {
		R = j
		goto c
	}
	if k&3 != 0 {
		R = j
		goto c
	}
	bd = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dR = *(*int32)(unsafe.Add(a, _consts[19]))
	if dQ != dR {
		R = bd
		goto c
	}
	ax = bd
	goto au
av:
	m.StepsLeft = b - 1
	dT = Fn4016(m, k)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ay = k
		az = ax
		aA = aw
		aB = N
		aC = 2
		goto d
	}
	be = dT
	goto aw
ax:
	m.G0 = K + 16
	bf = R
	goto j
z:
	S = 0
	d7 = m.G1
	if d7 == 2 {
		goto aK
	}
	l = e
	bg = S
	bh = S
	g = S
aL:
	eg = m.G1
	if eg == 2 {
		goto aM
	}
	v = S
aN:
	en = m.G1
	if en == 0 {
		goto aO
	}
	w = bg
	U = bh
aP:
	ep = m.G1
	if w != 0 {
		goto aQ
	}
	bl = 1
aR:
	if bl != 0 {
		goto aS
	}
	h = w
aT:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(v == 1) != 0 {
		goto aU
	}
	c = l
aV:
	ex = m.G1
	if ex != 0 {
		goto aW
	}
	n = base.B2i32(c == 0)
aX:
	ey = m.G1
	if ey == 0 {
		goto aY
	}
	aE = h
	V = n
	W = g
aZ:
	eA = m.G1
	if eA == 0 {
		goto a0
	}
	aG = aE
a1:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(v == 2) != 0 {
		goto a2
	}
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
	bq = aG
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	Y = bq
	Z = V
	aa = W
e:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(v == 3) != 0 {
		goto a7
	}
a8:
	eI = m.G1
	if eI == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eS = m.G1
	if eS == 1 {
		x = e
		y = u
		z = p
		A = 3
		goto a
	}
	aI = aH
	goto A
aK:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(T)))
	ed = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = ec
	bg = ef
	bh = ed
	g = ee
	goto aL
b:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = af
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ab
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	aH = 0
	goto f
aM:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	v = em
	goto aN
aO:
	bi = base.B2i32(l != 2)
	if bi != 0 {
		eo = *(*int32)(unsafe.Add(a, _consts[21]))
		w = eo
		U = bi
		goto aP
	}
	bj = *(*int32)(unsafe.Add(a, _consts[22]))
	if bj != 0 {
		goto ba
	}
	bk = 18637072
bb:
	aH = bk
	goto f
ba:
	bk = bj
	goto bb
aQ:
	bl = ep
	goto aR
aS:
	eq = m.G1
	bm = 0
	if base.B2i32(eq == bm)|base.B2i32(v == bm) != 0 {
		goto bc
	}
	aD = w
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
bf:
	h = aD
	goto aT
bc:
	m.StepsLeft = b - 1
	er = Fn6292(m, 16889793, 13)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ab = l
		ac = w
		ad = U
		ae = g
		af = 0
		goto b
	}
	aD = er
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[21])) = aD
	goto bf
aU:
	m.StepsLeft = b - 1
	ev = Fn6840(m, l, h)
	a = m.M
	b = m.StepsLeft
	bn = 1
	ew = m.G1
	if ew == bn {
		ab = l
		ac = h
		ad = U
		ae = g
		af = bn
		goto b
	}
	c = ev
	goto aV
aW:
	n = U
	goto aX
aY:
	if n != 0 {
		Y = h
		Z = n
		aa = g
		goto e
	}
	if c&3 != 0 {
		Y = h
		Z = n
		aa = g
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if ez&31 != 12 {
		Y = h
		Z = n
		aa = g
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bp = bo & -2
	aE = bp
	V = bp
	W = bo
	goto aZ
a0:
	X = aE
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 17888572 {
		bq = X
		goto a5
	}
	aF = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if aF != 0 {
		X = aF
		goto bg
	}
	aG = aF
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2371(m, V, 17888572)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		ab = c
		ac = aG
		ad = V
		ae = W
		af = 2
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	br = c + 20
	if W&1 != 0 {
		goto bh
	}
	eF = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = eF
bi:
	aH = bs
	goto f
bh:
	bs = br
	goto bi
a7:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16778359)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		ab = c
		ac = Y
		ad = Z
		ae = aa
		af = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	eU = Fn7212(m, u, aI)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		x = aI
		y = u
		z = p
		A = 4
		goto a
	}
	bt = eU
	goto C
D:
	m.G0 = F + 16
	m.StepsLeft = b
	return bt
}
func Fn1881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bn, bo, bp, bq, br, C, bs, bt, bu, bv, bw, e, c, az, D int32
	var aA, bx, by, bz, bA, bB, bC, bD, g, bE, bF, aB, bG, L, r, bH int32
	var aC, bI, bJ, E, bK, aD, bL, bM, aE, bN, ac, bO, aF, bP, h, bQ int32
	var ad, bR, bS, bT, bU, bV, aG, bW, bX, ae, aH, bY, bZ, b0, b1, b2 int32
	var b3, b4, aI, b5, o, aJ, b6, b7, b8, t, N, aK, b9, u, aL, ca int32
	var cb, af, ag, cc, aM, aN, cd, ce, aO, cf, aP, ah, cg, ch, ci, cj int32
	var ck, cl, cm, aQ, cn, co, cp, F, cq, ai, cr, G, cs, aR, aS, aj int32
	var ct, ak, cu, cv, cw, cx, cy, aT, cz, cA, al, aU, cB, cC, cD, cE int32
	var cF, cG, cH, aV, cI, p, aW, cJ, cK, cL, v, O, aX, cM, w, aY int32
	var cN, cO, am, an, cP, aZ, a0, cQ, cR, a1, cS, a2, ao, cT, cU, cV int32
	var cW, cX, cY, cZ, a3, c0, c1, c2, H, c3, P, c4, a4, c5, c6, Q int32
	var R, c7, a5, c8, c9, ap, da, f, d, S, s, db, T, dc, U, dd int32
	var a6, de, V, aq, df, ar, dg, dh, di, dj, dk, a7, dl, dm, as, a8 int32
	var dn, do, dp, dq, dr, ds, dt, a9, du, q, ba, dv, dw, dx, x, W int32
	var bb, dy, y, bc, dz, dA, at, au, dB, bd, be, dC, dD, bf, dE, bg int32
	var av, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN, dO, I, dP, X, dQ int32
	var bi, Y, dR, dS, Z, dT, bj, dU, dV, aa, dW, bk, aw, dX, dY, ab int32
	var dZ, d0, d1, ax, d2, z, A, d3, d4, ay, d5, bl, d6, d7, bm, B int32
	var d8, i, j, k, l, n, d9, ea, eb, ec, ed, ee, J, ef, eg, eh int32
	var ei, ej, ek float64
	K = 0
	bn = m.G1
	if bn == 2 {
		goto u
	}
	e = l0
	c = l1
	az = K
	D = K
	aA = K
v:
	bx = m.G1
	if bx == 2 {
		goto w
	}
	g = K
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	L = az
	r = aA
z:
	bH = m.G1
	aC = 0
	if base.B2i32(bH == aC)|base.B2i32(g == aC) != 0 {
		goto A
	}
	E = L
B:
	bK = m.G1
	if E != 0 {
		goto C
	}
	aD = 1
D:
	if aD != 0 {
		goto E
	}
	aF = E
F:
	bP = m.G1
	if bP != 0 {
		goto G
	}
	h = 2
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	ai = D
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	G = ai
L:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	aj = G
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	P = aj
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	Q = e
	R = c
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ap = h
T:
	da = m.G1
	if da == 0 {
		B = ap
		goto b
	}
	f = Q
	d = R
	S = ap
	s = P
g:
	db = m.G1
	if db != 0 {
		goto U
	}
	T = d & 1
V:
	dc = m.G1
	if dc == 0 {
		goto W
	}
	U = T
X:
	dd = m.G1
	if dd == 0 {
		goto Y
	}
	aq = U
Z:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	X = aq
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	Y = X
h:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	Z = Y
ae:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	aa = Z
ag:
	dW = m.G1
	if aa != 0 {
		goto ah
	}
	bk = 1
ai:
	if bk == 0 {
		z = f
		A = aa
		goto f
	}
	aw = aa
aj:
	dX = m.G1
	if dX == 0 {
		goto ak
	}
	ab = f
al:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	ax = aw
an:
	d2 = m.G1
	if d2 == 0 {
		B = ax
		goto b
	}
	z = ab
	A = ax
f:
	d3 = m.G1
	if d3 == 0 {
		goto ao
	}
	ay = z
ap:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
	bm = A
ar:
	B = bm
b:
	d8 = m.G1
	if d8 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = bs
	c = bw
	az = bt
	D = bu
	aA = bv
	goto v
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = n
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	m.StepsLeft = b
	return 0
w:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	g = bD
	goto x
y:
	bF = m.G0
	aB = bF - 32
	m.G0 = aB
	bG = *(*int32)(unsafe.Add(a, _consts[23]))
	L = bG
	r = aB
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn4428(m, c, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		i = e
		j = c
		k = L
		l = D
		n = 0
		goto a
	}
	E = bI
	goto B
C:
	aD = bK
	goto D
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 1) != 0 {
		goto at
	}
	ac = E
au:
	bO = m.G1
	if bO == 0 {
		B = ac
		goto b
	}
	aF = ac
	goto F
at:
	m.StepsLeft = b - 1
	bM = Fn4238(m, e, c, 135)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bN = m.G1
	if bN == aE {
		i = e
		j = c
		k = E
		l = D
		n = aE
		goto a
	}
	ac = bM
	goto au
G:
	h = aF
	goto H
I:
	ad = 0
	bR = m.G1
	if bR == 2 {
		goto av
	}
	ae = e
	aH = ad
aw:
	bY = m.G1
	if bY == 2 {
		goto ax
	}
	aI = ad
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	t = ae
	N = aH
	aK = ad
aA:
	b9 = m.G1
	if b9 == 0 {
		goto aB
	}
	ag = N
aC:
	cc = m.G1
	aM = 0
	if base.B2i32(cc == aM)|base.B2i32(aI == aM) != 0 {
		goto aD
	}
	aO = t
aE:
	cf = m.G1
	if cf != 0 {
		goto aF
	}
	aP = base.B2i32(aO != 0)
aG:
	ah = aP
i:
	cg = m.G1
	if cg == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cq = m.G1
	if cq == 1 {
		i = e
		j = c
		k = h
		l = D
		n = 2
		goto a
	}
	ai = F
	goto J
av:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ae = bW
	aH = bX
	goto aw
aI:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = t
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ag
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	F = 0
	goto c
ax:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto ay
az:
	o = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if o&1 != 0 {
		goto j
	}
	aJ = o & 2
	if o == 0 {
		goto k
	}
	if aJ != 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	switch b6&31 - 4 {
	case 0:
		goto aJ
	default:
	case 6:
		goto j
	case 11:
		goto aK
	}
k:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	t = o
	N = b8 & 32
	aK = aJ
	goto aA
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	F = base.B2i32(b7 == 1)
	goto c
aJ:
	ei = *(*float64)(unsafe.Add(a, uint32(o+12)))
	F = base.F64_eq(ei, float64(0))
	goto c
j:
	F = base.B2i32(o == 1)
	goto c
aB:
	if N != 0 {
		af = N
		goto l
	}
	u = 0
	if base.B2i32(aK == u) == base.B2i32(t == u) {
		ah = u
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	if aL == ca {
		af = u
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	if cb == aL {
		ah = u
		goto i
	}
	af = u
l:
	ag = af
	goto aC
aD:
	aN = 1
	m.StepsLeft = b - 1
	cd = Fn6976(m, t, aN)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aN {
		goto aI
	}
	aO = cd
	goto aE
aF:
	aP = ag
	goto aG
aH:
	F = ah
	goto c
K:
	if ai == 0 {
		B = h
		goto b
	}
	G = base.B2i32(c == 0)
	goto L
M:
	if G != 0 {
		f = e
		d = c
		S = h
		s = G
		goto g
	}
	if c&3 != 0 {
		f = e
		d = c
		S = h
		s = G
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = base.B2i32(aR&31 != 14)
	if aR&31 != 14 {
		f = e
		d = c
		S = h
		s = aS
		goto g
	}
	aj = aS
	goto N
O:
	ak = 0
	cu = m.G1
	if cu == 2 {
		goto aL
	}
	al = c
	aU = ak
aM:
	cB = m.G1
	if cB == 2 {
		goto aN
	}
	aV = ak
aO:
	cI = m.G1
	if cI == 0 {
		goto aP
	}
	v = al
	O = aU
	aX = ak
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
	an = O
aS:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(aV == aZ) != 0 {
		goto aT
	}
	a1 = v
aU:
	cS = m.G1
	if cS != 0 {
		goto aV
	}
	a2 = base.B2i32(a1 != 0)
aW:
	ao = a2
m:
	cT = m.G1
	if cT == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c3 = m.G1
	if c3 == 1 {
		i = e
		j = c
		k = h
		l = aj
		n = 3
		goto a
	}
	P = H
	goto P
aL:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aT)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	al = cz
	aU = cA
	goto aM
aY:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = v
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = an
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	H = 0
	goto d
aN:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto aO
aP:
	p = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if p&1 != 0 {
		goto n
	}
	aW = p & 2
	if p == 0 {
		goto o
	}
	if aW != 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	switch cJ&31 - 4 {
	case 0:
		goto aZ
	default:
	case 6:
		goto n
	case 11:
		goto a0
	}
o:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	v = p
	O = cL & 32
	aX = aW
	goto aQ
a0:
	cK = *(*int32)(unsafe.Add(a, uint32(p+12)))
	H = base.B2i32(cK == 1)
	goto d
aZ:
	ej = *(*float64)(unsafe.Add(a, uint32(p+12)))
	H = base.F64_eq(ej, float64(0))
	goto d
n:
	H = base.B2i32(p == 1)
	goto d
aR:
	if O != 0 {
		am = O
		goto p
	}
	w = 0
	if base.B2i32(aX == w) == base.B2i32(v == w) {
		ao = w
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	if aY == cN {
		am = w
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
	if cO == aY {
		ao = w
		goto m
	}
	am = w
p:
	an = am
	goto aS
aT:
	a0 = 1
	m.StepsLeft = b - 1
	cQ = Fn6976(m, v, a0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a0 {
		goto aY
	}
	a1 = cQ
	goto aU
aV:
	a2 = an
	goto aW
aX:
	H = ao
	goto d
Q:
	if P == 0 {
		B = h
		goto b
	}
	a4 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(e+a4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c6
	Q = c5
	R = r + 16
	goto R
S:
	a5 = 1
	m.StepsLeft = b - 1
	c8 = Fn6978(m, Q, 135, a5, R)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a5 {
		i = Q
		j = R
		k = h
		l = P
		n = 4
		goto a
	}
	ap = c8
	goto T
U:
	T = S
	goto V
W:
	if T != 0 {
		z = f
		A = T
		goto f
	}
	U = base.B2i32(d == 0)
	goto X
Y:
	if U != 0 {
		Y = U
		goto h
	}
	a6 = d & 2
	if a6 != 0 {
		Y = a6
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	V = de&31 - 4
	switch V {
	case 0, 6, 11:
		z = f
		A = V
		goto f
	default:
		Y = V
		goto h
	case 10:
	}
	aq = V
	goto Z
aa:
	ar = 0
	dg = m.G1
	if dg == 2 {
		goto a1
	}
	as = d
	a8 = ar
a2:
	dn = m.G1
	if dn == 2 {
		goto a3
	}
	a9 = ar
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	x = as
	W = a8
	bb = ar
a6:
	dy = m.G1
	if dy == 0 {
		goto a7
	}
	au = W
a8:
	dB = m.G1
	bd = 0
	if base.B2i32(dB == bd)|base.B2i32(a9 == bd) != 0 {
		goto a9
	}
	bf = x
ba:
	dE = m.G1
	if dE != 0 {
		goto bb
	}
	bg = base.B2i32(bf != 0)
bc:
	av = bg
q:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dP = m.G1
	if dP == 1 {
		i = f
		j = d
		k = aq
		l = s
		n = 5
		goto a
	}
	X = I
	goto ab
a1:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(a7)))
	dm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	as = dl
	a8 = dm
	goto a2
be:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = x
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	I = 0
	goto e
a3:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a9 = dt
	goto a4
a5:
	q = *(*int32)(unsafe.Add(a, uint32(as+16)))
	if q&1 != 0 {
		goto r
	}
	ba = q & 2
	if q == 0 {
		goto s
	}
	if ba != 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	switch dv&31 - 4 {
	case 0:
		goto bf
	default:
	case 6:
		goto r
	case 11:
		goto bg
	}
s:
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	x = q
	W = dx & 32
	bb = ba
	goto a6
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(q+12)))
	I = base.B2i32(dw == 1)
	goto e
bf:
	ek = *(*float64)(unsafe.Add(a, uint32(q+12)))
	I = base.F64_eq(ek, float64(0))
	goto e
r:
	I = base.B2i32(q == 1)
	goto e
a7:
	if W != 0 {
		at = W
		goto t
	}
	y = 0
	if base.B2i32(bb == y) == base.B2i32(x == y) {
		av = y
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	if bc == dz {
		at = y
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, _consts[25]))
	if dA == bc {
		av = y
		goto q
	}
	at = y
t:
	au = at
	goto a8
a9:
	be = 1
	m.StepsLeft = b - 1
	dC = Fn6976(m, x, be)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == be {
		goto be
	}
	bf = dC
	goto ba
bb:
	bg = au
	goto bc
bd:
	I = av
	goto e
ac:
	bi = base.B2i32(X == 0)
	if X == 0 {
		aw = bi
		goto aj
	}
	z = f
	A = bi
	goto f
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = dS
	goto ae
af:
	bj = 0
	m.StepsLeft = b - 1
	dU = Fn6978(m, d, Z, bj, bj)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = f
		j = d
		k = Z
		l = s
		n = 6
		goto a
	}
	aa = dU
	goto ag
ah:
	bk = dW
	goto ai
ak:
	dY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ab = dY
	goto al
am:
	m.StepsLeft = b - 1
	d0 = Fn4238(m, ab, d, 135)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		i = ab
		j = d
		k = aw
		l = s
		n = 7
		goto a
	}
	ax = d0
	goto an
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	ay = d4
	goto ap
aq:
	bl = 1
	m.StepsLeft = b - 1
	d6 = Fn6978(m, ay, 135, bl, r)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bl {
		i = ay
		j = d
		k = A
		l = s
		n = 8
		goto a
	}
	bm = d6
	goto ar
as:
	m.G0 = r + 32
	m.StepsLeft = b
	return B
}
func Fn1922(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bV, bW, bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, l, aF int32
	var V, W, aG, X, Y, b7, b8, b9, ca, cb, cc, cd, h, ce, aH, Z int32
	var aa, d, cf, aI, C, cg, ch, ci, cj, ck, v, cl, cm, cn, co, cp int32
	var ab, D, aJ, ac, aK, cq, cr, cs, ct, cu, cv, cw, ad, cx, aL, ae int32
	var af, ag, cy, aM, cz, cA, n, cB, aN, cC, cD, aO, ah, cE, aP, cF int32
	var cG, aQ, aR, aS, cH, cI, cJ, cK, cL, cM, w, cN, cO, cP, aT, cQ int32
	var c, cR, aU, aV, cS, aW, aX, aY, aZ, cT, ai, cU, a0, a1, x, cV int32
	var cW, aj, a2, E, a3, y, a4, a5, a6, ak, a7, a8, a9, al, am, F int32
	var i, cX, cY, ba, cZ, G, c0, c1, bb, bc, bd, be, c2, an, c3, bf int32
	var ao, bg, c4, z, c5, c6, c7, A, c8, c9, bh, bi, bj, bk, da, ap int32
	var bl, H, db, aq, dc, dd, de, df, dg, ar, dh, di, dj, j, bm, bn int32
	var dk, dl, dm, dn, do, dp, dq, as, dr, ds, bo, at, I, dt, du, J int32
	var dv, bp, dw, dx, au, dy, dz, K, dA, bq, dB, dC, av, dD, br, bs int32
	var bt, bu, dE, dF, dG, dH, dI, dJ, aw, dK, dL, dM, dN, dO, dP, L int32
	var dQ, N, dR, B, dS, dT, dU, dV, dW, O, dX, dY, dZ, d0, P, bv int32
	var bw, bx, d1, d2, d3, d4, d5, d6, d7, by, d8, d9, ax, bz, bA, bB int32
	var bC, bD, ea, Q, eb, bE, R, bF, S, ec, bG, ed, bH, bI, bJ, bK int32
	var bL, ee, ay, az, ef, bM, eg, eh, ei, ej, ek, el, em, en, T, eo int32
	var ep, eq, er, bN, es, aA, e, et, bO, bP, aB, aC, eu, ev, ew, bQ int32
	var ex, aD, bR, ey, ez, eA, bS, bT, o, eB, eC, U, eD, eE, aE, eF int32
	var bU, eG, p, q, r, s, t, u, eH, eI, eJ, eK, eL, eM, k, eN int32
	var eO, eP int32
	f = 0
	bV = m.G1
	if bV == 2 {
		goto o
	}
	l = l0
	aF = f
	V = f
	W = f
	aG = f
	X = f
	Y = f
p:
	b7 = m.G1
	if b7 == 2 {
		goto q
	}
	h = f
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	aa = aF
	d = aG
t:
	cf = m.G1
	aI = 0
	if base.B2i32(cf == aI)|base.B2i32(h == aI) != 0 {
		goto u
	}
	c = X
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	al = aa
	am = V
	F = W
	i = Y
x:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	G = am
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	z = al
B:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	A = F
D:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	H = G
F:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	L = z
J:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
	N = L
L:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	bN = N
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	aA = bN
	e = H
Q:
	et = m.G1
	if et == 0 {
		goto R
	}
	aB = aA
	aC = A
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	bQ = l
U:
	ex = m.G1
	if ex == 0 {
		goto V
	}
	bT = e
W:
	o = bT
b:
	eB = m.G1
	if eB == 0 {
		goto X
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
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = b0
	aF = b1
	V = b6
	W = b2
	aG = b3
	X = b4
	Y = b5
	goto p
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = u
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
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
	h = cd
	goto r
s:
	aH = m.G0
	Z = aH - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = l
	aa = aH
	d = Z
	goto t
u:
	C = 0
	cg = m.G1
	if cg == 2 {
		goto Y
	}
	ab = 16824436
	D = d
	aJ = C
	ac = C
	aK = C
Z:
	cq = m.G1
	if cq == 2 {
		goto aa
	}
	ad = C
ab:
	cx = m.G1
	if cx == 0 {
		goto ac
	}
	af = aJ
	ag = aK
ad:
	cy = m.G1
	aM = 0
	if base.B2i32(cy == aM)|base.B2i32(ad == aM) != 0 {
		goto ae
	}
	n = af
af:
	cB = m.G1
	if cB == 0 {
		goto ag
	}
	ah = ac
ah:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ad == 1) != 0 {
		goto ai
	}
aj:
	cG = m.G1
	if cG == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = m.G1
	if cQ == 1 {
		p = aa
		q = V
		r = W
		s = X
		t = Y
		u = 0
		goto a
	}
	c = aT
	goto v
Y:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 20
	ck = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	co = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ab = cl
	D = cp
	aJ = cm
	ac = cn
	aK = co
	goto Z
d:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aS
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ag
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	aT = 0
	goto c
aa:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ad = cw
	goto ab
ac:
	aL = m.G0
	ae = aL - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = D
	af = aL
	ag = ae
	goto ad
ae:
	m.StepsLeft = b - 1
	cz = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aQ = af
		aR = ac
		aS = 0
		goto d
	}
	n = cz
	goto af
ag:
	aN = n + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cC&32 != 0 {
		goto al
	}
	aO = aN
am:
	ah = aO
	goto ah
al:
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cD
	goto am
ai:
	m.StepsLeft = b - 1
	Fn5799(m, n, ah, ab, D)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cF = m.G1
	if cF == aP {
		aQ = n
		aR = ah
		aS = aP
		goto d
	}
	goto aj
ak:
	m.G0 = ag + 16
	aT = n
	goto c
w:
	aU = 16
	aV = c + aU
	cS = m.G0
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	if aW != 0 {
		ai = aW
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cS-aU)+12)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		ai = aY
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	ai = cT
e:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cU&32 != 0 {
		goto an
	}
	a1 = aV
	x = c + 20
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(ai+316)))
	cW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = cW + a1
	a2 = base.B2i32(uint32(aj-3) <= uint32(x))
	if a2 == 0 {
		goto ap
	}
	a7 = aj
	a8 = x
	a9 = a2
aq:
	al = a7
	am = a8
	F = a9
	i = cV
	goto x
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a1 = a0
	x = a0 + 4
	goto ao
ap:
	E = x
	a3 = aj - x - 3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if uint32(y&-33-91) <= 4294967269 {
		goto as
	}
at:
	if uint32(y-91) < 4294967270 {
		goto au
	}
	a4 = y | 32
av:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(a4)
au:
	a5 = 1
	a6 = E + a5
	ak = a3 - a5
	if ak != 0 {
		E = a6
		a3 = ak
		goto ar
	}
	a7 = y
	a8 = a6
	a9 = ak
	goto aq
as:
	if uint32(y-58) < 4294967286 {
		a4 = 95
		goto av
	}
	goto at
y:
	m.StepsLeft = b - 1
	cY = Fn5880(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cZ = m.G1
	if cZ == ba {
		p = al
		q = am
		r = F
		s = c
		t = i
		u = ba
		goto a
	}
	G = cY
	goto z
A:
	c1 = m.G0
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	if bb != 0 {
		an = bb
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c1-16)+12)) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	if be == bd {
		an = bd
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(be+12)))
	an = c2
f:
	*(*int32)(unsafe.Add(a, uint32(an+316))) = 0
	c3 = m.G0
	bf = 16
	ao = c3 - bf
	m.G0 = ao
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bg
	c4 = *(*int32)(unsafe.Add(a, uint32(bg+76)))
	m.G0 = ao + bf
	z = c4
	goto B
C:
	m.StepsLeft = b - 1
	c6 = Fn4098(m, G)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		p = z
		q = G
		r = F
		s = c
		t = i
		u = 2
		goto a
	}
	A = c6
	goto D
E:
	c9 = m.G0
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
	if bh != 0 {
		ap = bh
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c9-16)+12)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		ap = bj
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	ap = da
g:
	bl = ap + 316
	*(*int32)(unsafe.Add(a, uint32(bl))) = i
	H = bl
	goto F
G:
	aq = 0
	dc = m.G1
	if dc == 2 {
		goto aw
	}
	j = z
	bm = aq
	bn = aq
ax:
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	as = aq
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	at = bm
	I = bn
aB:
	dt = m.G1
	if dt == 0 {
		goto aC
	}
	J = at
aD:
	dv = m.G1
	bp = 0
	if base.B2i32(dv == bp)|base.B2i32(as == bp) != 0 {
		goto aE
	}
	au = J
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	K = j
aH:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	av = K
h:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
i:
	dN = m.G1
	if dN == 1 {
		p = z
		q = H
		r = A
		s = c
		t = i
		u = 3
		goto a
	}
	goto H
aw:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	di = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	j = dh
	bm = dj
	bn = di
	goto ax
j:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bu
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bs
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = I
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto i
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	as = dq
	goto az
aA:
	ds = m.G0
	bo = ds - 16
	m.G0 = bo
	at = base.B2i32(j == 2)
	I = bo
	goto aB
aC:
	if at != 0 {
		av = j
		goto h
	}
	du = *(*int32)(unsafe.Add(a, _consts[28]))
	J = du
	goto aD
aE:
	m.StepsLeft = b - 1
	dw = Fn4428(m, j, J)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		bs = j
		bt = J
		bu = 0
		goto j
	}
	au = dw
	goto aF
aG:
	if au != 0 {
		av = j
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, _consts[29]))
	K = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dB = m.G1
	if dB == bq {
		bs = K
		bt = au
		bu = bq
		goto j
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(br+76))) = av
	m.G0 = I + 16
	goto i
I:
	dP = *(*int32)(unsafe.Add(a, _consts[27]))
	L = dP
	goto J
K:
	if L != 0 {
		bN = L
		goto O
	}
	N = d + 8
	goto L
M:
	B = 0
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	P = N
	bv = B
	bw = B
	bx = B
aN:
	d1 = m.G1
	if d1 == 2 {
		goto aO
	}
	by = B
aP:
	d8 = m.G1
	if d8 == 0 {
		goto aQ
	}
	bE = B
	R = bv
	bF = bw
	S = bx
aR:
	ec = m.G1
	if ec == 0 {
		goto aS
	}
	az = bF
aT:
	ef = m.G1
	bM = 0
	if base.B2i32(ef == bM)|base.B2i32(by == bM) != 0 {
		goto aU
	}
k:
	eh = m.G1
	if eh == 0 {
		goto aV
	}
l:
	er = m.G1
	if er == 1 {
		p = N
		q = H
		r = A
		s = c
		t = i
		u = 4
		goto a
	}
	goto N
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = dX
	bv = d0
	bw = dY
	bx = dZ
	goto aN
aW:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	goto l
aO:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	by = d7
	goto aP
aQ:
	d9 = m.G0
	ax = d9 - 16
	m.G0 = ax
	bz = *(*int32)(unsafe.Add(a, _consts[30]))
	bA = *(*int32)(unsafe.Add(a, _consts[27]))
	if bA != 0 {
		Q = bA
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		Q = bC
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	Q = ea
m:
	eb = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	bE = base.B2i32(Q != eb)
	R = ax
	bF = Q
	S = bz
	goto aR
aS:
	if bE == 0 {
		goto aX
	}
	bI = *(*int32)(unsafe.Add(a, _consts[27]))
	if bI != 0 {
		ay = bI
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		ay = bK
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	ay = ee
n:
	az = ay
	goto aT
aX:
	bG = S + 48
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = ed + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	goto k
aU:
	m.StepsLeft = b - 1
	Fn7437(m, az, S, P)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aW
	}
	goto k
aV:
	m.G0 = R + 16
	goto l
P:
	aA = base.B2i32(1 < uint32(A))
	e = -1
	goto Q
R:
	if aA != 0 {
		o = e
		goto b
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	if l == bO {
		o = e
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, _consts[31]))
	if bP == 0 {
		o = e
		goto b
	}
	aB = bP
	aC = d + 12
	goto S
T:
	m.StepsLeft = b - 1
	ev = Fn5818(m, aB, l, aC)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = aB
		q = e
		r = aC
		s = c
		t = i
		u = 5
		goto a
	}
	bQ = ev
	goto U
V:
	if bQ == 0 {
		o = e
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD < 0 {
		o = e
		goto b
	}
	bR = 4
	ey = *(*int32)(unsafe.Add(a, uint32(aD<<(uint(bR)%32))+uint32(_consts[32])))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+68)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez&16777215<<(uint(bR)%32))+uint32(_consts[33])))
	if eA != 0 {
		goto aY
	}
	bS = -1
aZ:
	bT = bS
	goto W
aY:
	bS = aD
	goto aZ
X:
	eC = *(*int32)(unsafe.Add(a, _consts[27]))
	if eC == 0 {
		goto a0
	}
a1:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
a0:
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	eD = *(*int32)(unsafe.Add(a, uint32(U+184)))
	eE = *(*int32)(unsafe.Add(a, uint32(U+44)))
	if eD == eE {
	}
	aE = U + 48
	eF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bU = eF - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bU
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if eG == 0 {
		goto a2
	}
a3:
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(U+44))) = 0
	goto a3
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bV, bW, bX, bY, bZ, u, b0, b1, b2, b3, b4, b5, c, d, f int32
	var a1, D, E, b6, b7, b8, b9, ca, cb, cc, g, cd, v, ce, cf, a2 int32
	var a3, w, ar, t, cg, Y, as, at, ch, a4, ci, cj, F, ck, a5, cl int32
	var x, cm, j, Z, cn, a6, co, cp, cq, cr, cs, a7, ct, cu, aa, a8 int32
	var cv, cw, cx, cy, cz, cA, cB, a9, cC, cD, au, cE, ba, cF, cG, bb int32
	var cH, cI, cJ, cK, cL, cM, cN, bc, cO, cP, cQ, bd, be, cR, h, cS int32
	var cT, ab, cU, av, cV, cW, cX, cY, cZ, G, c0, c1, c2, c3, c4, aw int32
	var ax, ac, bf, bg, c5, c6, c7, c8, c9, da, db, bh, dc, dd, ay, bi int32
	var de, df, dg, az, aA, dh, bj, di, dj, bk, dk, dl, dm, dn, do, dp int32
	var dq, H, dr, ds, dt, bl, du, k, dv, bm, dw, dx, aB, aC, dy, aD int32
	var dz, dA, dB, dC, dD, aE, dE, dF, dG, ad, aF, bn, dH, dI, dJ, dK int32
	var dL, dM, dN, bo, dO, dP, aG, dQ, bp, aH, dR, dS, bq, dT, dU, dV int32
	var dW, dX, dY, dZ, aI, d0, d1, d2, br, d3, ae, d4, af, d5, d6, d7 int32
	var d8, d9, ag, ea, eb, ec, ed, e, y, bs, I, ee, ef, eg, eh, ei int32
	var ej, ek, J, el, z, em, en, bt, bu, bv, K, A, eo, aJ, bw, ep int32
	var bx, eq, er, es, by, et, aK, ah, eu, ev, bz, ew, ex, L, N, ey int32
	var ez, eA, bA, bB, eB, eC, aL, eD, eE, eF, ai, aj, ak, al, eG, eH int32
	var eI, eJ, eK, eL, am, eM, eN, eO, bC, eP, an, eQ, eR, eS, O, eT int32
	var eU, bD, bE, eV, aM, eW, eX, eY, eZ, e0, P, e1, e2, e3, e4, e5 int32
	var i, aN, Q, bF, bG, e6, e7, e8, e9, fa, fb, fc, aO, fd, bH, bI int32
	var bJ, fe, bK, aP, ao, ff, bL, fg, fh, aQ, fi, bM, fj, fk, bN, bO int32
	var bP, bQ, fl, fm, fn, fo, fp, fq, R, fr, fs, ft, aR, fu, bR, bS int32
	var fv, fw, fx, bT, aS, bU, fy, fz, ap, aq, fA, fB, fC, aT, fD, S int32
	var T, B, U, V, W, fE, fF, fG, aU, aV, aW, aX, aY, aZ, fH, fI int32
	var a0, fJ, fK, fL, l, n, o, p, q, r, s, fM, fN, fO, fP, fQ int32
	var fR, C, fS, fT, fU int32
	X = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	c = l0
	d = l1
	f = l2
	a1 = X
	D = X
	E = X
n:
	b6 = m.G1
	if b6 == 2 {
		goto o
	}
	g = X
p:
	cd = m.G1
	if cd != 0 {
		goto q
	}
	v = base.B2i32(f == 0)
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	w = v
	ar = D
	t = E
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	at = ar
v:
	ch = m.G1
	a4 = 0
	if base.B2i32(ch == a4)|base.B2i32(g == a4) != 0 {
		goto w
	}
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	F = at
z:
	ck = m.G1
	if ck == 0 {
		goto A
	}
	j = f
	Z = w
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	h = F
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	ab = Z
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	k = t
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	aC = ab
J:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ae = aC
L:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	an = ae
N:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	O = an
P:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto Q
	}
	bD = base.B2i32(c <= 0)
R:
	if bD != 0 {
		goto S
	}
	bE = 1
T:
	if bE != 0 {
		goto U
	}
	bS = c
V:
	fv = m.G1
	if fv == 0 {
		goto W
	}
	ap = bS
	aq = d
X:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
	aT = ap
Z:
	fD = m.G1
	if fD == 0 {
		goto aa
	}
	S = aT
	T = aq
	B = j
	U = O
	V = h
	W = k
c:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto ab
	}
ac:
	fG = m.G1
	if fG == 0 {
		goto ad
	}
	aU = S
	aV = T
	aW = B
	aX = U
	aY = V
	aZ = W
g:
	fH = m.G1
	if fH == 0 {
		goto ae
	}
	a0 = aU
af:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(g == 9) != 0 {
		goto ag
	}
ah:
	fL = m.G1
	if fL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = b0
	d = b5
	f = b1
	a1 = b2
	D = b3
	E = b4
	goto n
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = s
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = r
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 24
	m.StepsLeft = b
	return 0
o:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	g = cc
	goto p
q:
	v = a1
	goto r
s:
	if v != 0 {
		S = c
		T = d
		B = f
		U = v
		V = D
		W = E
		goto c
	}
	if f&3 != 0 {
		S = c
		T = d
		B = f
		U = v
		V = D
		W = E
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if cf&31 != 12 {
		S = c
		T = d
		B = f
		U = v
		V = D
		W = E
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	a3 = a2 & -2
	w = a3
	ar = a3
	t = a2
	goto t
u:
	Y = ar
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17889240 {
		F = Y
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if as != 0 {
		Y = as
		goto aj
	}
	at = as
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, w, 17889240)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = c
		n = d
		o = f
		p = w
		q = at
		r = t
		s = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a5 = f + 20
	if t&1 == 0 {
		goto ak
	}
	x = a5
al:
	if x == 0 {
		aU = c
		aV = d
		aW = x
		aX = w
		aY = F
		aZ = t
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm == 10 {
		aU = c
		aV = d
		aW = x
		aX = w
		aY = F
		aZ = t
		goto g
	}
	j = x
	Z = c + 1
	goto B
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(a5)))
	x = cl
	goto al
C:
	a6 = 0
	co = m.G1
	if co == 2 {
		goto am
	}
	aa = Z
	a8 = a6
an:
	cv = m.G1
	if cv == 2 {
		goto ao
	}
	a9 = a6
ap:
	cC = m.G1
	if cC == 0 {
		goto aq
	}
	au = a8
ar:
	cE = m.G1
	ba = 0
	if base.B2i32(cE == ba)|base.B2i32(a9 == ba) != 0 {
		goto as
	}
	bb = aa
at:
	cH = m.G1
	if cH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = 1
	cR = m.G1
	if cR == be {
		l = c
		n = d
		o = j
		p = Z
		q = F
		r = t
		s = be
		goto a
	}
	h = bd
	goto D
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	cu = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aa = ct
	a8 = cu
	goto an
av:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = au
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	bd = 0
	goto h
ao:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a9 = cB
	goto ap
aq:
	cD = *(*int32)(unsafe.Add(a, _consts[17]))
	au = cD
	goto ar
as:
	m.StepsLeft = b - 1
	cF = Fn1414(m, au, aa)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto av
	}
	bb = cF
	goto at
au:
	bd = bb
	goto h
E:
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = cT
	goto F
G:
	av = 0
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	aw = ab
	ax = 4
	ac = 17889620
	bf = av
	bg = av
ax:
	c5 = m.G1
	if c5 == 2 {
		goto ay
	}
	bh = av
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	az = bf
	aA = bg
aB:
	dh = m.G1
	bj = 0
	if base.B2i32(dh == bj)|base.B2i32(bh == bj) != 0 {
		goto aC
	}
	bk = ac
aD:
	dk = m.G1
	if dk == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	du = m.G1
	if du == 1 {
		l = c
		n = d
		o = j
		p = ab
		q = h
		r = t
		s = 2
		goto a
	}
	k = bl
	goto H
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aw = c0
	ax = c1
	ac = c2
	bf = c4
	bg = c3
	goto ax
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = az
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	bl = 0
	goto i
ay:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bh = db
	goto az
aA:
	dd = m.G0
	ay = dd - 16
	m.G0 = ay
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bi
	de = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	df = *(*int32)(unsafe.Add(a, uint32(de+12)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+328)))
	az = dg
	aA = ay
	goto aB
aC:
	m.StepsLeft = b - 1
	di = Fn2826(m, az, aw, ax, ac)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	bk = di
	goto aD
aE:
	m.G0 = aA + 16
	bl = bk
	goto i
I:
	bm = k + 20
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if dw&1 == 0 {
		goto aG
	}
	aB = bm
aH:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 10
	aC = aB
	goto J
aG:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	aB = dx
	goto aH
K:
	aD = 0
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	ad = 1486
	aF = aD
	bn = aD
aJ:
	dH = m.G1
	if dH == 2 {
		goto aK
	}
	bo = aD
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	aG = bn
aN:
	dQ = m.G1
	bp = 0
	if base.B2i32(dQ == bp)|base.B2i32(bo == bp) != 0 {
		goto aO
	}
	bq = ad
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d3 = m.G1
	if d3 == 1 {
		l = c
		n = d
		o = j
		p = aC
		q = h
		r = k
		s = 3
		goto a
	}
	ae = br
	goto L
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ad = dE
	aF = dF
	bn = dG
	goto aJ
aR:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aH
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ad
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aG
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 12
	br = 0
	goto j
aK:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bo = dN
	goto aL
aM:
	dP = *(*int32)(unsafe.Add(a, _consts[35]))
	aG = dP
	goto aN
aO:
	aH = 0
	m.StepsLeft = b - 1
	dR = Fn7134(m, aG, 3185, aH, aH, ad, aF)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aR
	}
	bq = dR
	goto aP
aQ:
	br = bq
	goto j
M:
	af = 0
	d5 = m.G1
	if d5 == 2 {
		goto aS
	}
	e = k
	y = ae
	bs = af
	I = af
aT:
	ee = m.G1
	if ee == 2 {
		goto aU
	}
	J = af
aV:
	el = m.G1
	if el != 0 {
		goto aW
	}
	z = base.B2i32(e == 0)
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
	bv = af
	K = z
	A = I
aZ:
	eo = m.G1
	if eo == 0 {
		goto a0
	}
a1:
	ep = m.G1
	bx = 0
	if base.B2i32(ep == bx)|base.B2i32(J == bx) != 0 {
		goto a2
	}
a3:
	er = m.G1
	if er == 0 {
		goto a4
	}
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
	ah = K
a7:
	eu = m.G1
	if eu == 0 {
		goto a8
	}
a9:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(J == 1) != 0 {
		goto ba
	}
d:
	ex = m.G1
	if ex == 0 {
		goto bb
	}
	L = ah
	N = A
e:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(J == 2) != 0 {
		goto bc
	}
bd:
	eA = m.G1
	if eA == 0 {
		goto be
	}
	bA = L
	bB = N
bf:
	eB = m.G1
	if eB == 0 {
		goto bg
	}
	aL = e
bh:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(J == 3) != 0 {
		goto bi
	}
bj:
	eF = m.G1
	if eF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		l = c
		n = d
		o = j
		p = ae
		q = h
		r = k
		s = 4
		goto a
	}
	an = bC
	goto N
aS:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e = ea
	y = eb
	bs = ec
	I = ed
	goto aT
b:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = al
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	bC = 0
	goto k
aU:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	J = ek
	goto aV
aW:
	z = bs
	goto aX
aY:
	if z != 0 {
		L = z
		N = I
		goto e
	}
	if e&3 != 0 {
		L = z
		N = I
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if en&31 != 12 {
		L = z
		N = I
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bu = bt & -2
	bv = bu
	K = bu
	A = bt
	goto aZ
a0:
	aJ = bv
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 17889620 {
		goto a5
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if bw != 0 {
		aJ = bw
		goto bl
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2371(m, K, 17889620)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		ai = e
		aj = K
		ak = A
		al = 0
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	by = e + 20
	if A&1 == 0 {
		goto bm
	}
	aK = by
bn:
	if aK == 0 {
		bA = K
		bB = A
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
	ah = base.B2i32(y == 0)
	goto a7
bm:
	et = *(*int32)(unsafe.Add(a, uint32(by)))
	aK = et
	goto bn
a8:
	if ah != 0 {
		goto d
	}
	if y&3 != 0 {
		goto d
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2819(m, e, y)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ew = m.G1
	if ew == bz {
		ai = e
		aj = ah
		ak = A
		al = bz
		goto b
	}
	goto d
bb:
	bC = e
	goto k
bc:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16819572)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		ai = e
		aj = L
		ak = N
		al = 2
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	eC = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = eC
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16819560, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		ai = aL
		aj = bA
		ak = bB
		al = 3
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	eR = Fn1428(m, h, an)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		l = c
		n = d
		o = j
		p = an
		q = h
		r = k
		s = 5
		goto a
	}
	O = eR
	goto P
Q:
	bD = O
	goto R
S:
	bE = eT
	goto T
U:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 6) != 0 {
		goto bo
	}
	bR = c
bp:
	bS = bR
	goto V
bo:
	aM = 0
	eW = m.G1
	if eW == 2 {
		goto bq
	}
	i = h
	aN = d
	Q = c
	bF = aM
	bG = aM
br:
	e6 = m.G1
	if e6 == 2 {
		goto bs
	}
	aO = aM
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	aP = bF
	ao = bG
bv:
	ff = m.G1
	bL = 0
	if base.B2i32(ff == bL)|base.B2i32(aO == bL) != 0 {
		goto bw
	}
	aQ = aP
bx:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aO == 1) != 0 {
		goto by
	}
bz:
	fk = m.G1
	if fk == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fu = m.G1
	if fu == 1 {
		l = c
		n = d
		o = j
		p = O
		q = h
		r = k
		s = 6
		goto a
	}
	bR = aR
	goto bp
bq:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	e2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	i = e1
	aN = e2
	Q = e3
	bF = e5
	bG = e4
	goto br
l:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bQ
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bP
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	aR = 0
	goto f
bs:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aO = fc
	goto bt
bu:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = 0
	bJ = base.B2i32(bH&8192 == bI)
	if bJ == bI {
		goto bB
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bK = fe
bC:
	aP = bJ
	ao = bK
	goto bv
bB:
	bK = int32(uint32(bH)>>15) & 127
	goto bC
bw:
	m.StepsLeft = b - 1
	fg = Fn1429(m, i, Q)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bP = aP
		bQ = 0
		goto l
	}
	aQ = fg
	goto bx
by:
	m.StepsLeft = b - 1
	Fn1418(m, i, ao, Q, aN, aQ)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fj = m.G1
	if fj == bM {
		bP = aQ
		bQ = bM
		goto l
	}
	goto bz
bA:
	bN = Q + ao
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+12))) = bN
		aR = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bO&-4161537 | bN<<15
	aR = i
	goto f
W:
	fw = *(*int32)(unsafe.Add(a, uint32(j)))
	fx = m.G0
	bT = 16
	aS = fx - bT
	m.G0 = aS
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bU
	fy = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	m.StepsLeft = b - 1
	fz = Fn6940(m, fy)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + bT
	ap = base.B2i32(fz != 0)
	aq = fw
	goto X
Y:
	m.StepsLeft = b - 1
	fB = Fn4772(m, aq, h, ap)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		l = ap
		n = aq
		o = j
		p = O
		q = h
		r = k
		s = 7
		goto a
	}
	aT = fB
	goto Z
aa:
	m.StepsLeft = b
	return aT
ab:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16813920)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		l = S
		n = T
		o = B
		p = U
		q = V
		r = W
		s = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fI = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = fI
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, a0, 16813884, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		l = a0
		n = aV
		o = aW
		p = aX
		q = aY
		r = aZ
		s = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cd, ce, cf, cg, ch, r, ci, cj, ck, cl, cm, c, s, aZ, aj int32
	var ak, cn, co, cp, cq, cr, cs, ct, d, cu, F, cv, a0, cw, cx, a1 int32
	var al, a2, cy, cz, G, a3, H, t, cA, a4, cB, a5, am, cC, cD, cE int32
	var cF, cG, a6, cH, cI, p, a7, cJ, cK, cL, cM, cN, cO, cP, an, cQ int32
	var a8, I, a9, cR, J, cS, ba, cT, cU, ao, cV, u, bb, cW, cX, ap int32
	var cY, cZ, bc, c0, bd, c1, be, bf, bg, c2, c3, c4, c5, c6, c7, bh int32
	var c8, c9, da, aq, db, ar, dc, K, bi, bj, bk, L, N, O, dd, as int32
	var de, df, dg, dh, di, P, dj, dk, dl, dm, n, Q, bl, at, dn, do int32
	var dp, dq, dr, ds, dt, au, du, dv, R, dw, bm, dx, dy, j, dz, av int32
	var dA, dB, bn, dC, dD, bo, dE, bp, bq, br, dF, dG, dH, dI, dJ, dK int32
	var S, dL, dM, dN, aw, bs, dO, ax, dP, bt, bu, ay, dQ, bv, bw, bx int32
	var by, az, aA, aB, dR, q, dS, dT, dU, dV, dW, v, dX, dY, dZ, d0 int32
	var d1, bz, bA, bB, aC, T, d2, d3, d4, d5, d6, d7, d8, U, d9, ea int32
	var bC, eb, ec, w, V, W, ed, bD, ee, bE, ef, eg, aD, eh, X, ei int32
	var bF, Y, ej, ek, bG, el, x, em, bH, bI, aE, aF, en, eo, ep, bJ int32
	var eq, bK, er, aG, aH, aI, aJ, es, et, eu, ev, ew, ex, y, ey, ez int32
	var eA, bL, eB, bM, bN, k, bO, eC, eD, bP, aK, bQ, eE, eF, Z, aa int32
	var eG, bR, eH, bS, eI, eJ, eK, eL, eM, eN, eO, bT, eP, eQ, eR, eS int32
	var eT, eU, eV, bU, eW, eX, ab, eY, bV, bW, eZ, e0, bX, e1, e2, e3 int32
	var e4, e5, e6, bY, e7, e8, e9, fa, fb, bZ, fc, b0, l, fd, aL, fe int32
	var b1, ff, ac, fg, aM, fh, fi, fj, fk, fl, z, fm, fn, fo, fp, fq int32
	var aN, aO, ad, b2, b3, fr, fs, ft, fu, fv, fw, fx, b4, fy, fz, aP int32
	var b5, fA, fB, fC, aQ, aR, fD, b6, fE, fF, b7, fG, fH, fI, fJ, fK int32
	var fL, fM, A, fN, fO, fP, b8, fQ, o, fR, aS, fS, fT, b9, ae, fU int32
	var fV, fW, B, fX, fY, fZ, f0, ca, f1, af, aT, aU, aV, f2, f3, f4 int32
	var aW, ag, C, ah, f5, f6, f7, ai, f8, f9, ga, aX, gb, gc, gd, ge int32
	var gf, gg, gh, gi, aY, gj, gk, gl, gm, gn, gp, gq, gr, cb, gs, gt int32
	var gu, gv, gw, gx, gy, cc, gz, gA, gB, gC, gD, gE, gF, e, f, g int32
	var h, i, gG, gH, gI, gJ, gK, gL, D, gM, gN, gO int32
	E = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	c = l0
	s = l1
	aZ = l2
	aj = E
	ak = E
l:
	cn = m.G1
	if cn == 2 {
		goto m
	}
	d = E
n:
	cu = m.G1
	if cu != 0 {
		goto o
	}
	F = base.B2i32(c <= 0)
p:
	cv = m.G1
	if cv == 0 {
		goto q
	}
	G = F
	a3 = E
	H = aj
	t = ak
r:
	cA = m.G1
	a4 = 0
	if a3&base.B2i32(cA == a4) == a4 {
		goto s
	}
	L = G
	N = H
	O = t
t:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	ax = L
v:
	dP = m.G1
	if dP == 0 {
		bN = ax
		k = N
		bO = O
		goto w
	}
	bt = ax
	bu = N
	ay = O
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	bx = bt
	by = bu
z:
	az = bx
	aA = by
	aB = ay
A:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	bM = az
C:
	bN = bM
	k = aA
	bO = aB
w:
	eC = m.G1
	if eC == 0 {
		goto D
	}
	Z = bN
	aa = bO
E:
	eG = m.G1
	if aa != 0 {
		goto F
	}
	bR = 1
G:
	if bR != 0 {
		goto H
	}
	l = Z
I:
	fd = m.G1
	if fd == 0 {
		goto J
	}
	ac = aa
K:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	o = k
M:
	fR = m.G1
	if fR == 0 {
		goto N
	}
	ae = ac
O:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	B = c
Q:
	fX = m.G1
	if base.B2i32(fX == 0)&base.B2i32(l == 2) != 0 {
		goto R
	}
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	ca = B
T:
	f1 = m.G1
	if f1 == 0 {
		goto U
	}
	af = ca
	aT = l
	aU = o
	aV = ae
V:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
X:
	f4 = m.G1
	if f4 == 0 {
		goto Y
	}
	aW = af
	ag = aT
	C = aU
	ah = aV
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 8) != 0 {
		goto aa
	}
	ai = aW
ab:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
	aX = ai
ad:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 10) != 0 {
		goto ae
	}
af:
	gF = m.G1
	if gF == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c = ci
	s = cj
	aZ = ck
	aj = cm
	ak = cl
	goto l
a:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = i
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = g
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 20
	m.StepsLeft = b
	return 0
m:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	d = ct
	goto n
o:
	F = aZ
	goto p
q:
	if F != 0 {
		bt = F
		bu = aj
		ay = ak
		goto x
	}
	a0 = 2
	cw = *(*int32)(unsafe.Add(a, uint32(c<<(uint(a0)%32)+s-4)))
	cx = m.G0
	a1 = 16
	al = cx - a1
	m.G0 = al
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a2
	cy = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	cz = Fn6940(m, cy)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + a1
	G = c
	a3 = base.B2i32(cz == 0)
	H = a0
	t = cw
	goto r
s:
	cB = m.G1
	a5 = 0
	if base.B2i32(cB == a5)|base.B2i32(d == a5) != 0 {
		goto ah
	}
	ar = H
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	bj = G
	bk = t
ak:
	L = bj
	N = ar
	O = bk
	goto t
ah:
	am = 0
	cC = m.G1
	if cC == 2 {
		goto al
	}
	p = t
	a7 = am
am:
	cJ = m.G1
	if cJ == 2 {
		goto an
	}
	an = am
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	I = a7
	a9 = am
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	J = I
as:
	cS = m.G1
	ba = 0
	if base.B2i32(cS == ba)|base.B2i32(an == ba) != 0 {
		goto at
	}
	ao = p
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	u = ao
	bb = J
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	ap = bb
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(an == 1) != 0 {
		goto az
	}
	bd = u
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = m.G1
	if db == 1 {
		e = c
		f = G
		g = H
		h = t
		i = 0
		goto a
	}
	ar = aq
	goto ai
al:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(a6)))
	cI = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	p = cH
	a7 = cI
	goto am
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bg
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	aq = 0
	goto b
an:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	an = cP
	goto ao
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	I = a8
	a9 = a8 & 32768
	goto aq
ar:
	if a9 != 0 {
		u = p
		bb = I
		goto aw
	}
	J = int32(uint32(I)>>16) & 15
	goto as
at:
	m.StepsLeft = b - 1
	cT = Fn3097(m, p, J)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		be = p
		bf = J
		bg = 0
		goto f
	}
	ao = cT
	goto au
av:
	aq = ao
	goto b
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ap = cX
	goto ay
az:
	m.StepsLeft = b - 1
	cZ = Fn3097(m, u, ap)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c0 = m.G1
	if c0 == bc {
		be = u
		bf = ap
		bg = bc
		goto f
	}
	bd = cZ
	goto aA
aB:
	aq = bd
	goto b
aj:
	K = c - 1
	bi = base.B2i32(K == 0)
	if K == 0 {
		az = K
		aA = ar
		aB = bi
		goto A
	}
	bj = K
	bk = bi
	goto ak
u:
	as = 0
	de = m.G1
	if de == 2 {
		goto aC
	}
	n = L
	Q = s
	bl = as
	at = as
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	au = as
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	R = bl
aH:
	dw = m.G1
	bm = 0
	if base.B2i32(dw == bm)|base.B2i32(au == bm) != 0 {
		goto aI
	}
	j = R
aJ:
	dz = m.G1
	if dz != 0 {
		goto aK
	}
	av = base.B2i32(n <= 0)
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
aN:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
c:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = 1
	dO = m.G1
	if dO == bs {
		e = c
		f = L
		g = N
		h = O
		i = bs
		goto a
	}
	ax = aw
	goto v
aC:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = dj
	Q = dm
	bl = dk
	at = dl
	goto aD
g:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = br
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bq
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	aw = 0
	goto d
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	au = dt
	goto aF
aG:
	dv = *(*int32)(unsafe.Add(a, _consts[17]))
	R = dv
	goto aH
aI:
	m.StepsLeft = b - 1
	dx = Fn1414(m, R, n)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bp = R
		bq = at
		br = 0
		goto g
	}
	j = dx
	goto aJ
aK:
	av = at
	goto aL
aM:
	if av != 0 {
		goto c
	}
	if Q == 0 {
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1418(m, j, 0, n, Q, j)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dC = m.G1
	if dC == bn {
		bp = j
		bq = av
		br = bn
		goto g
	}
	goto aP
aQ:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if bo&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j+12))) = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bo&-4161537 | n<<15
	aw = j
	goto d
aR:
	aw = j
	goto d
y:
	bv = 2
	bw = base.B2i32(c < 0)
	if c < 0 {
		af = c
		aT = bw
		aU = bv
		aV = ay
		goto V
	}
	bx = bw
	by = bv
	goto z
B:
	q = 0
	dS = m.G1
	if dS == 2 {
		goto aS
	}
	bz = q
	bA = q
	bB = q
	aC = q
	T = q
aT:
	d2 = m.G1
	if d2 == 2 {
		goto aU
	}
	U = q
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
	w = bz
	V = bA
	W = bB
aX:
	ed = m.G1
	if V != 0 {
		goto aY
	}
	bD = 1
aZ:
	if bD != 0 {
		goto a0
	}
	X = w
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
	Y = V
a3:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(U == 1) != 0 {
		goto a4
	}
	x = X
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
	aE = Y
	aF = T
a7:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(U == 2) != 0 {
		goto a8
	}
	bJ = aC
a9:
	eq = m.G1
	if eq == 0 {
		goto ba
	}
bb:
	bK = x
bc:
	er = m.G1
	if er == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eB = m.G1
	if eB == 1 {
		e = c
		f = az
		g = aA
		h = aB
		i = 2
		goto a
	}
	bM = bL
	goto C
aS:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 20
	dW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bz = dX
	bA = dY
	bB = dZ
	aC = d1
	T = d0
	goto aT
e:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aJ
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aC
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	bL = 0
	goto h
aU:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	U = d8
	goto aV
aW:
	ea = m.G0
	bC = ea - 16
	m.G0 = bC
	eb = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	ec = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	w = eb
	V = base.B2i32(ec == 0)
	W = bC
	goto aX
aY:
	bD = ed
	goto aZ
a0:
	ee = m.G1
	bE = 0
	if base.B2i32(ee == bE)|base.B2i32(U == bE) != 0 {
		goto be
	}
	aD = w
bf:
	eh = m.G1
	if eh == 0 {
		bK = aD
		goto bc
	}
	X = aD
	goto a1
be:
	m.StepsLeft = b - 1
	ef = Fn2815(m, w, 8199, 24)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aG = w
		aH = V
		aI = T
		aJ = 0
		goto e
	}
	aD = ef
	goto bf
a2:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bF
	Y = bF
	goto a3
a4:
	m.StepsLeft = b - 1
	ek = Fn2814(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bG = 1
	el = m.G1
	if el == bG {
		aG = X
		aH = Y
		aI = T
		aJ = bG
		goto e
	}
	x = ek
	goto a5
a6:
	bH = x + 20
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = x + 12
	*(*int64)(unsafe.Add(a, uint32(bI))) = 0
	aE = bH
	aF = bI
	goto a7
a8:
	m.StepsLeft = b - 1
	eo = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aG = x
		aH = aE
		aI = aF
		aJ = 2
		goto e
	}
	bJ = eo
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bJ
	goto bb
bd:
	m.G0 = W + 16
	bL = bK
	goto h
D:
	eD = m.G0
	bP = 16
	aK = eD - bP
	m.G0 = aK
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bQ
	eE = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	m.StepsLeft = b - 1
	eF = Fn6941(m, eE)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bP
	Z = 2
	aa = base.B2i32(base.B2i32(eF != 0) == 0)
	goto E
F:
	bR = eG
	goto G
H:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 3) != 0 {
		goto bg
	}
	b0 = Z
bh:
	l = b0
	goto I
bg:
	bS = 0
	eI = m.G1
	if eI == 2 {
		goto bi
	}
	bT = bS
bj:
	eP = m.G1
	if eP == 2 {
		goto bk
	}
	bU = bS
bl:
	eW = m.G1
	if eW == 0 {
		goto bm
	}
	ab = bT
bn:
	eY = m.G1
	bV = 0
	if base.B2i32(eY == bV)|base.B2i32(bU == bV) != 0 {
		goto bo
	}
	bX = ab
bp:
	e1 = m.G1
	if e1 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fc = m.G1
	if fc == 1 {
		e = c
		f = Z
		g = k
		h = aa
		i = 3
		goto a
	}
	b0 = bZ
	goto bh
bi:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bT = eO
	goto bj
br:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bW
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bY = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + bY
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ab
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bY
	bZ = 0
	goto i
bk:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bU = eV
	goto bl
bm:
	eX = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = eX
	goto bn
bo:
	bW = 0
	m.StepsLeft = b - 1
	eZ = Fn4769(m, ab, bW)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto br
	}
	bX = eZ
	goto bp
bq:
	bZ = bX
	goto i
J:
	if k != 2 {
		goto bs
	}
bt:
	ff = *(*int32)(unsafe.Add(a, _consts[37]))
	ac = ff
	goto K
bs:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if aL&32768 == 0 {
		goto bu
	}
	fe = *(*int32)(unsafe.Add(a, uint32(k+28)))
	b1 = fe
bv:
	if b1 != 0 {
		aW = c
		ag = l
		C = k
		ah = aL
		goto Z
	}
	goto bt
bu:
	b1 = int32(uint32(aL)>>16) & 15
	goto bv
L:
	aM = 0
	fh = m.G1
	if fh == 2 {
		goto bw
	}
	aN = ac
	aO = 4
	ad = 17889812
	b2 = aM
	b3 = aM
bx:
	fr = m.G1
	if fr == 2 {
		goto by
	}
	b4 = aM
bz:
	fy = m.G1
	if fy == 0 {
		goto bA
	}
	aQ = b2
	aR = b3
bB:
	fD = m.G1
	b6 = 0
	if base.B2i32(fD == b6)|base.B2i32(b4 == b6) != 0 {
		goto bC
	}
	b7 = ad
bD:
	fG = m.G1
	if fG == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fQ = m.G1
	if fQ == 1 {
		e = c
		f = l
		g = k
		h = ac
		i = 4
		goto a
	}
	o = b8
	goto M
bw:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 20
	fl = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(z)))
	fn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aN = fm
	aO = fn
	ad = fo
	b2 = fq
	b3 = fp
	goto bx
bF:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aQ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	b8 = 0
	goto j
by:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	b4 = fx
	goto bz
bA:
	fz = m.G0
	aP = fz - 16
	m.G0 = aP
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b5
	fA = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA+12)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+328)))
	aQ = fC
	aR = aP
	goto bB
bC:
	m.StepsLeft = b - 1
	fE = Fn2826(m, aQ, aN, aO, ad)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bF
	}
	b7 = fE
	goto bD
bE:
	m.G0 = aR + 16
	b8 = b7
	goto j
N:
	aS = o + 20
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if fS&1 != 0 {
		goto bG
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aS)))
	b9 = fT
bH:
	*(*int32)(unsafe.Add(a, uint32(b9))) = 10
	ae = aS
	goto O
bG:
	b9 = aS
	goto bH
P:
	m.StepsLeft = b - 1
	fV = Fn2262(m, c, s, o)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		e = c
		f = l
		g = o
		h = ae
		i = 5
		goto a
	}
	B = fV
	goto Q
R:
	m.StepsLeft = b
	return B
S:
	m.StepsLeft = b - 1
	fZ = Fn2297(m, B, l)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = B
		f = l
		g = o
		h = ae
		i = 6
		goto a
	}
	ca = fZ
	goto T
U:
	m.StepsLeft = b
	return 2
W:
	m.StepsLeft = b - 1
	Fn6954(m, af, 0, -1)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		e = af
		f = aT
		g = aU
		h = aV
		i = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	f6 = Fn3137(m, C)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		e = aW
		f = ag
		g = C
		h = ah
		i = 8
		goto a
	}
	ai = f6
	goto ab
ac:
	m.StepsLeft = b - 1
	f9 = Fn1827(m, 16825688, ai)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		e = ai
		f = ag
		g = C
		h = ah
		i = 9
		goto a
	}
	aX = f9
	goto ad
ae:
	gc = m.G1
	if gc == 2 {
		goto bI
	}
	aY = aX
bJ:
	gj = m.G1
	gk = m.G1
	if gk == 2 {
		goto bK
	}
	cb = 0
bL:
	if base.B2i32(gj == 0)|base.B2i32(cb == 0) != 0 {
		goto bM
	}
bN:
	gt = m.G1
	if gt == 0 {
		goto bO
	}
bP:
	gE = m.G1
	if gE == 1 {
		e = aX
		f = ag
		g = C
		h = ah
		i = 10
		goto a
	}
	goto af
bI:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	aY = gi
	goto bJ
bQ:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + cc
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = aY
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + cc
	goto bP
bK:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cb = gr
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2486(m, aY, 6, 10)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto bQ
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2463(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, i int32
	var ai, t, aj, I, u, v, w, bl, bm, bn, bo, bp, bq, br, x, bs int32
	var ak, al, J, j, bt, am, k, bu, bv, bw, bx, by, p, bz, bA, bB int32
	var bC, bD, an, ao, ap, K, y, bE, bF, bG, bH, bI, bJ, bK, z, bL int32
	var bM, aq, bN, bO, q, A, B, bP, ar, bQ, as, bR, bS, L, bT, C int32
	var bU, at, D, bV, bW, au, bX, r, bY, av, aw, N, O, bZ, b0, b1 int32
	var ax, b2, ay, b3, P, Q, R, S, b4, b5, b6, b7, b8, b9, s, ca int32
	var cb, cc, az, cd, l, ce, E, cf, cg, F, ch, ci, aA, cj, aB, aC int32
	var ck, aD, n, aE, aF, T, U, aG, d, G, cl, V, aH, cm, cn, aI int32
	var c, W, aJ, aK, aL, aM, aN, o, X, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, co, g, cp, cq, cr, cs, ct, cu, a1, a2 int32
	var Y, a3, cv, Z, a4, a5, cw, a6, H, cx, cy, cz, a7, cA, cB, aa int32
	var ab, ac, ad, ae, af, ag, ah, cC, cD, cE, cF, cG, cH, h, cI, cJ int32
	var cK int32
	e = 0
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	i = l0
	ai = e
	t = e
	aj = e
	I = e
	u = e
	v = e
	w = e
g:
	bl = m.G1
	if bl == 2 {
		goto h
	}
	x = e
i:
	bs = m.G1
	if bs == 0 {
		goto j
	}
	J = ai
	j = aj
k:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(x == am) != 0 {
		goto l
	}
	l = I
m:
	ce = m.G1
	if ce != 0 {
		goto n
	}
	E = base.B2i32(i&2 == 0)
o:
	cf = m.G1
	if cf == 0 {
		goto p
	}
	F = E
q:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
	aB = F
s:
	aC = aB
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	n = aC
	aE = t
	aF = u
	T = v
	U = w
v:
	aG = i
	d = aE
	G = aF
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto x
	}
	H = aG
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(x == 2) != 0 {
		goto z
	}
	a7 = H
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
a:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bd
	ai = bk
	t = be
	aj = bf
	I = bg
	u = bh
	v = bi
	w = bj
	goto g
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ah
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ag
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 32
	m.StepsLeft = b
	return 0
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	x = br
	goto i
j:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	J = ak
	j = al
	goto k
l:
	k = 0
	bu = m.G1
	if bu == 2 {
		goto D
	}
	an = k
	ao = k
	ap = k
	K = k
	y = k
E:
	bE = m.G1
	if bE == 2 {
		goto F
	}
	z = k
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	q = an
	A = ao
	B = ap
I:
	bP = m.G1
	if A != 0 {
		goto J
	}
	ar = 1
K:
	if ar != 0 {
		goto L
	}
	C = q
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	D = A
O:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(z == 1) != 0 {
		goto P
	}
	r = C
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	N = D
	O = y
S:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(z == 2) != 0 {
		goto T
	}
	ax = K
U:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
W:
	ay = r
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		aa = i
		ab = J
		ac = t
		ad = I
		ae = u
		af = v
		ag = w
		ah = 0
		goto b
	}
	l = az
	goto m
D:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = bz
	ao = bA
	ap = bB
	K = bD
	y = bC
	goto E
c:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = S
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	az = 0
	goto d
F:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	z = bK
	goto G
H:
	bM = m.G0
	aq = bM - 16
	m.G0 = aq
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bO = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	q = bN
	A = base.B2i32(bO == 0)
	B = aq
	goto I
J:
	ar = bP
	goto K
L:
	bQ = m.G1
	as = 0
	if base.B2i32(bQ == as)|base.B2i32(z == as) != 0 {
		goto Z
	}
	L = q
aa:
	bT = m.G1
	if bT == 0 {
		ay = L
		goto X
	}
	C = L
	goto M
Z:
	m.StepsLeft = b - 1
	bR = Fn2815(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		P = q
		Q = A
		R = y
		S = 0
		goto c
	}
	L = bR
	goto aa
N:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = at
	D = at
	goto O
P:
	m.StepsLeft = b - 1
	bW = Fn2814(m, D, C, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bX = m.G1
	if bX == au {
		P = C
		Q = D
		R = y
		S = au
		goto c
	}
	r = bW
	goto Q
R:
	av = r + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = r + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	N = av
	O = aw
	goto S
T:
	m.StepsLeft = b - 1
	b0 = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		P = r
		Q = N
		R = O
		S = 2
		goto c
	}
	ax = b0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	goto W
Y:
	m.G0 = B + 16
	az = ay
	goto d
n:
	E = J
	goto o
p:
	if E != 0 {
		aC = E
		goto t
	}
	m.StepsLeft = b - 1
	cg = Fn6298(m, 154)
	a = m.M
	b = m.StepsLeft
	F = cg
	goto q
r:
	m.StepsLeft = b - 1
	ci = Fn1428(m, l, F)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cj = m.G1
	if cj == aA {
		aa = i
		ab = F
		ac = t
		ad = l
		ae = u
		af = v
		ag = w
		ah = aA
		goto b
	}
	aB = ci
	goto s
u:
	aD = int32(uint32(i) >> 2)
	n = aD
	aE = 0
	aF = 7
	T = i & 1
	U = aD * 12
	goto v
x:
	if T != 0 {
		goto ab
	}
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	aH = V + 20
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if cm&1 != 0 {
		goto ac
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cn
ad:
	c = aI + 8
	W = U + c
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == 0 {
		goto ae
	}
	aK = 1
	aL = aJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aK + 1
	aN = *(*int32)(unsafe.Add(a, uint32(aL*12+c)))
	if aN != 0 {
		aK = aM
		aL = aN
		goto af
	}
	o = aM
ag:
	if uint32(o) <= uint32(d) {
		goto a
	}
	X = o - 1
	if uint32(X) <= uint32(d) {
		Y = n
		goto e
	}
	if (d^-1+o)&7 != 0 {
		goto ah
	}
	aW = n
	aX = X
	aY = W
ai:
	if uint32(o-d-2) < 7 {
		Y = aW
		goto e
	}
	aZ = aX
	a0 = aY
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = 12
	cp = *(*int32)(unsafe.Add(a, uint32(co*g+c)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp*g+c)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq*g+c)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr*g+c)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs*g+c)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct*g+c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cu*g+c)))
	a2 = aZ - 8
	if uint32(d) < uint32(a2) {
		aZ = a2
		a0 = a1*g + c
		goto aj
	}
	Y = a1
e:
	a3 = 12
	cv = *(*int32)(unsafe.Add(a, uint32(Y*a3+c+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + a3
	Z = cv
ak:
	a4 = Z & 1
	a5 = a4 | Z<<3 | 10
	if a4 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cw = Fn6298(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = cw
am:
	H = a6
	goto y
ab:
	if n == 0 {
		goto a
	}
	if d == 0 {
		Z = n
		goto ak
	}
	goto a
ac:
	aI = aH
	goto ad
ae:
	o = 1
	goto ag
ah:
	aO = (o + G) & 7
	aP = X
	aQ = W
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aP - aR
	aT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aU = aT*12 + c
	aV = aO - aR
	if aV != 0 {
		aO = aV
		aP = aS
		aQ = aU
		goto an
	}
	aW = aT
	aX = aS
	aY = aU
	goto ai
al:
	a6 = a5<<8 | 14
	goto am
z:
	m.StepsLeft = b - 1
	cy = Fn1428(m, l, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aa = H
		ab = n
		ac = d
		ad = l
		ae = G
		af = T
		ag = U
		ah = 2
		goto b
	}
	a7 = cy
	goto A
B:
	aG = a7
	d = d + 1
	G = G + 7
	goto w
C:
	m.G0 = j + 16
	m.StepsLeft = b
	return l
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, f int32
	var h, n, S, T, ar, as, at, bm, bn, bo, bp, bq, br, bs, k, bt int32
	var bu, e, U, au, av, aw, V, bv, bw, ax, bx, W, X, o, c, E int32
	var F, by, ay, bz, bA, i, bB, bC, bD, bE, bF, bG, bH, az, bI, bJ int32
	var d, aA, bK, bL, Y, bM, bN, bO, bP, bQ, bR, bS, bT, aB, bU, aC int32
	var bV, Z, bW, aD, bX, bY, bZ, b0, b1, b2, b3, aE, b4, b5, b6, aF int32
	var aG, b7, l, b8, p, b9, ca, z, cb, A, cc, cd, ce, cf, cg, G int32
	var ch, ci, cj, ck, H, aH, aI, aJ, cl, cm, cn, co, cp, cq, cr, aK int32
	var cs, ct, aL, aM, aN, aO, cu, aP, aQ, aR, cv, cw, cx, aa, aS, ab int32
	var ac, ad, aT, aU, ae, cy, aV, cz, cA, cB, cC, cD, cE, cF, cG, I int32
	var cH, cI, cJ, aW, cK, af, cL, J, K, cM, aX, aY, ag, ah, cN, cO int32
	var cP, ai, cQ, cR, cS, aZ, a0, a1, aj, a2, L, q, N, cT, cU, ak int32
	var cV, a3, al, am, a4, cW, B, cX, cY, O, cZ, c0, C, c1, c2, c3 int32
	var c4, P, Q, R, c5, c6, c7, c8, c9, an, da, db, ao, dc, dd, de int32
	var df, dg, dh, di, dj, ap, dk, dl, dm, dn, do, dp, dq, a5, dr, a6 int32
	var ds, aq, dt, a7, du, dv, dw, dx, dy, dz, dA, a8, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, r, s, t, u, v, w, x, y, dK, dL, dM int32
	var dN, dO, dP, j, dQ, dR, dS int32
	_ = c6
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	f = l0
	h = l1
	n = l2
	S = l3
	T = l4
	ar = D
	as = D
	at = D
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	k = D
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	X = S
	o = T
	c = ar
	E = as
	F = at
n:
	by = m.G1
	ay = 0
	if base.B2i32(by == ay)|base.B2i32(k == ay) != 0 {
		goto o
	}
	i = X
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
r:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	l = E
t:
	b8 = m.G1
	if b8 != 0 {
		goto u
	}
	p = base.B2i32(l == 0)
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	z = f
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	af = n
z:
	cL = m.G1
	if cL == 0 {
		aj = z
		a2 = h
		L = af
		q = i
		N = o
		goto A
	}
	J = z
	K = af
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	ag = i
	ah = o
D:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	ai = h
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aZ = K
	a0 = ag
	a1 = ah
H:
	aj = J
	a2 = ai
	L = aZ
	q = a0
	N = a1
A:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	P = aj
	Q = a2
	R = q
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	an = P
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	ao = an
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	dH = m.G1
	if dH == 0 {
		goto S
	}
T:
	dI = m.G1
	if dI == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = be
	h = bl
	n = bf
	S = bg
	T = bh
	ar = bi
	as = bj
	at = bk
	goto j
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = y
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 32
	m.StepsLeft = b
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	k = bs
	goto l
m:
	bu = m.G0
	e = bu - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(f+au)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f+28)))
	V = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(V+44)))
	bw = *(*int32)(unsafe.Add(a, uint32(aw+au)))
	ax = base.B2i32(bv != bw)
	if ax == U {
		goto V
	}
	W = U
W:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	X = W
	o = av
	c = e
	E = ax
	F = V
	goto n
V:
	bx = *(*int32)(unsafe.Add(a, uint32(V+48)))
	W = bx
	goto W
o:
	m.StepsLeft = b - 1
	bz = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		r = f
		s = h
		t = n
		u = X
		v = o
		w = E
		x = F
		y = 0
		goto a
	}
	i = bz
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	goto r
s:
	bD = m.G1
	if bD == 2 {
		goto X
	}
	d = i
	aA = 0
Y:
	bK = m.G0
	bL = m.G1
	if bL != 0 {
		goto Z
	}
	Y = bK
aa:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	aB = 0
ac:
	if base.B2i32(bM == 0)|base.B2i32(aB == 0) != 0 {
		goto ad
	}
	aD = d
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	b7 = m.G1
	if b7 == aG {
		r = f
		s = h
		t = n
		u = i
		v = o
		w = E
		x = F
		y = aG
		goto a
	}
	l = aF
	goto t
ag:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = d
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aF = 0
	goto e
X:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	d = bI
	aA = bJ
	goto Y
Z:
	Y = aA
	goto aa
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aB = bT
	goto ac
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	switch bU {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	case 3:
		goto aj
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		goto ag
	}
	aD = Z
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	Z = -1
	goto c
aj:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = 2
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	Z = bV
	goto c
ai:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = 2
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aC
	Z = aC
	goto c
af:
	m.G0 = Y
	aF = aD
	goto e
u:
	p = F
	goto v
w:
	if p != 0 {
		J = f
		K = n
		goto B
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = ca
	goto x
y:
	A = 0
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	H = z
	aH = A
	aI = A
	aJ = A
al:
	cl = m.G1
	if cl == 2 {
		goto am
	}
	aK = A
an:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto ao
	}
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(H+aL)))
	aN = 16
	aO = aM + aN
	cu = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+aN)))
	cv = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	cw = *(*int32)(unsafe.Add(a, uint32(aQ+aL)))
	if cv == cw {
		goto ap
	}
	aa = aP
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(aM+20)))
	ab = cu
	ac = aS
	ad = aa
	aT = base.B2i32(aa == aS)
ar:
	if aT != 0 {
		goto as
	}
	aU = 1
at:
	ae = 0
	cy = m.G1
	if base.B2i32(cy == ae)|base.B2i32(aK == ae) != 0 {
		goto au
	}
	aV = ae
av:
	if aV != 0 {
		goto aw
	}
ax:
	cA = m.G1
	if cA == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		r = z
		s = h
		t = n
		u = i
		v = o
		w = l
		x = p
		y = 2
		goto a
	}
	af = aW
	goto z
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = ch
	aH = ck
	aI = ci
	aJ = cj
	goto al
az:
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
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aW = 0
	goto f
am:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aK = cr
	goto an
ao:
	ab = aH
	ac = aI
	ad = aJ
	aT = A
	goto ar
ap:
	cx = *(*int32)(unsafe.Add(a, uint32(aR+48)))
	aa = cx
	goto aq
as:
	aU = cs
	goto at
au:
	aV = aU
	goto av
aw:
	m.StepsLeft = b - 1
	Fn7443(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto az
	}
	goto ax
ay:
	aW = ab
	goto f
C:
	aX = J + 12
	aY = c + 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	ag = aX
	ah = aY
	goto D
E:
	m.StepsLeft = b - 1
	cO = m.T0[h].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		r = J
		s = h
		t = K
		u = ag
		v = ah
		w = l
		x = p
		y = 3
		goto a
	}
	ai = cO
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = 0
	a0 = cR
	a1 = cS
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = N
	cU = m.G0
	ak = cU - 16
	m.G0 = ak
	if q == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, _consts[30]))
	if cV != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn8210(m, q)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ak + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = *(*int32)(unsafe.Add(a, uint32(c0+76)))
	if C == 2 {
		goto g
	}
	if C == 0 {
		goto h
	}
	if C&3 != 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c1&31 == 1 {
		goto g
	}
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c2+76))) = 2
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = C
	Q = c4
	R = c3
	goto J
aA:
	a3 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a3 == 0 {
		goto aB
	}
	B = a3
aC:
	if B == 0 {
		O = B
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[44]))
	if cX != 0 {
		O = B
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn2890(m, cY, q)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	cZ = Fn2800(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, cZ, q)
	a = m.M
	b = m.StepsLeft
	goto d
aB:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	am = 0
	if al == am {
		O = am
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if a4 == 0 {
		O = am
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	B = cW
	goto aC
K:
	m.StepsLeft = b - 1
	c6 = m.T0[R].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		r = P
		s = Q
		t = L
		u = R
		v = N
		w = l
		x = p
		y = 4
		goto a
	}
	goto L
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c9+76))) = P
	an = base.B2i32(l == 0)
	goto N
O:
	if an != 0 {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = db
	goto P
Q:
	dd = m.G1
	if dd == 2 {
		goto aD
	}
	ap = ao
aE:
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	a5 = 0
aG:
	dr = m.G1
	if dr == 0 {
		goto aH
	}
	aq = ap
aI:
	dt = m.G1
	a7 = 0
	if base.B2i32(dt == a7)|base.B2i32(a5 == a7) != 0 {
		goto aJ
	}
aK:
	dv = m.G1
	if dv == 0 {
		goto aL
	}
aM:
	dG = m.G1
	if dG == 1 {
		r = ao
		s = Q
		t = L
		u = R
		v = N
		w = l
		x = p
		y = 5
		goto a
	}
	goto R
aD:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	ap = dj
	goto aE
aN:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + a8
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aq
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a8
	goto aM
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a5 = dq
	goto aG
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(a6+16))) = L
	ds = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	aq = ds
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn8012(m, aq)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.G0 = c + 48
	m.StepsLeft = b
	return dJ
}
func Fn2541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, a9, aj int32
	var R, S, T, U, ak, V, al, ba, bb, bc, bd, be, bf, bg, i, bh int32
	var am, an, bi, W, p, q, bj, ao, bk, ap, bl, bm, X, bn, j, aq int32
	var c, ar, as, g, bo, at, r, au, av, k, D, Y, bp, aw, bq, l int32
	var s, br, bs, bt, bu, bv, bw, ax, bx, by, E, Z, bz, bA, bB, bC int32
	var bD, bE, bF, bG, ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, aA int32
	var bQ, bR, bS, aB, aC, bT, F, bU, bV, bW, aD, bX, bY, aa, bZ, ab int32
	var aE, aF, ac, n, b0, ad, b1, b2, b3, b4, b5, aG, b6, b7, aH, aI int32
	var b8, b9, ca, cb, cc, cd, ce, aJ, cf, cg, aK, ch, G, H, ci, cj int32
	var aL, I, ck, aM, cl, cm, aN, ae, cn, co, cp, cq, cr, cs, ct, aO int32
	var cu, cv, cw, aP, cx, d, cy, cz, cA, cB, aQ, o, J, cC, K, cD int32
	var cE, L, t, u, cF, cG, cH, N, cI, aR, cJ, aS, aT, v, O, P int32
	var Q, aU, cK, aV, af, ag, ah, ai, cL, aW, cM, cN, w, x, y, z int32
	var A, B, C, cO, cP, cQ, cR, cS, cT, f, cU, cV, cW int32
	h = 0
	aX = m.G1
	if aX == 2 {
		goto k
	}
	aj = l0
	R = l1
	S = l2
	T = h
	U = h
	ak = h
	V = h
	al = h
l:
	ba = m.G1
	if ba == 2 {
		goto m
	}
	i = h
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	W = aj
	p = ak
	q = al
p:
	bj = m.G1
	if p != 0 {
		goto q
	}
	ao = 1
r:
	if ao != 0 {
		goto s
	}
	j = p
t:
	aq = W
	c = R
	ar = T
	as = U
	g = V
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto v
	}
	k = aq
	D = ar
	Y = as
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	l = D
	s = Y
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	F = k
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aD = F
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	aa = aD
E:
	bZ = m.G1
	if bZ == 0 {
		goto F
	}
	ac = aa
	n = s
G:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	d = l
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	o = ac
	J = g
K:
	cC = m.G1
	if cC == 0 {
		goto L
	}
	L = d
	t = n
	u = J
M:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	N = L
O:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	aS = o
	aT = N
Q:
	v = aS
	O = aT
	P = t
	Q = u
d:
	if v != 0 {
		goto R
	}
	aU = c + 16
S:
	cK = m.G1
	if cK != 0 {
		goto T
	}
	aV = aU
U:
	af = O
	ag = P
	ah = Q
	ai = aV
e:
	cL = m.G1
	if cL == 0 {
		goto V
	}
b:
	cN = m.G1
	if cN == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = a2
	R = a9
	S = a3
	T = a4
	U = a5
	ak = a6
	V = a7
	al = a8
	goto l
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = C
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 32
	m.StepsLeft = b
	return 0
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto n
o:
	am = m.G0
	an = am - 16
	m.G0 = an
	bi = *(*int32)(unsafe.Add(a, _consts[45]))
	W = am
	p = bi
	q = an
	goto p
q:
	ao = bj
	goto r
s:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(i == ap) != 0 {
		goto X
	}
	X = p
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
aa:
	j = X
	goto t
X:
	m.StepsLeft = b - 1
	bl = Fn6292(m, 16889841, 14)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		w = W
		x = R
		y = T
		z = U
		A = p
		B = V
		C = 0
		goto a
	}
	X = bl
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[45])) = X
	goto aa
v:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	r = c + 4
c:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	k = au
	D = av
	Y = base.B2i32(av&31 != 3)
	goto w
f:
	switch c {
	case 0:
		r = 18652948
		goto c
	default:
	case 2:
		goto ab
	case 6:
		goto ac
	}
	if c&1 != 0 {
		goto ad
	}
	at = 18654428
ae:
	r = at
	goto c
ac:
	r = 18652944
	goto c
ab:
	r = 18652940
	goto c
ad:
	at = 18652876
	goto ae
x:
	if Y != 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	aw = k & 3
	if aw != 0 {
		goto b
	}
	bq = base.B2i32(D&8192 == 0)
	if D&8192 == 0 {
		goto b
	}
	l = bq
	s = aw
	goto y
z:
	bs = m.G1
	if bs == 2 {
		goto af
	}
	E = k
	Z = j
ag:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto ah
	}
	ay = 0
ai:
	if base.B2i32(bz == 0)|base.B2i32(ay == 0) != 0 {
		goto aj
	}
	az = E
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = 1
	bT = m.G1
	if bT == aC {
		w = k
		x = c
		y = l
		z = s
		A = j
		B = g
		C = aC
		goto a
	}
	F = aB
	goto A
af:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	by = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	E = bx
	Z = by
	goto ag
am:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = Z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	aB = 0
	goto g
ah:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ay = bG
	goto ai
aj:
	m.StepsLeft = b - 1
	bH = Fn6838(m, E, Z, 2)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto am
	}
	az = bH
	goto ak
al:
	aB = az
	goto g
B:
	m.StepsLeft = b - 1
	bV = Fn1428(m, S, F)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = F
		x = c
		y = l
		z = s
		A = j
		B = g
		C = 2
		goto a
	}
	aD = bV
	goto C
D:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = base.B2i32(bY&1 == 0)
	goto E
F:
	if aa == 0 {
		goto an
	}
	aF = s
ao:
	af = l
	ag = aF
	ah = g
	ai = c + 16
	goto e
ap:
	ac = aE
	n = ab
	goto G
an:
	ab = c + 96
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aE != 0 {
		goto ap
	}
	aF = ab
	goto ao
H:
	ad = 0
	b1 = m.G1
	if b1 == 2 {
		goto aq
	}
	aH = ad
	aI = ad
ar:
	b8 = m.G1
	if b8 == 2 {
		goto as
	}
	aJ = ad
at:
	cf = m.G1
	if cf == 0 {
		goto au
	}
	G = aH
	H = aI
av:
	ci = m.G1
	if ci == 0 {
		goto aw
	}
	I = G
ax:
	ck = m.G1
	aM = 0
	if base.B2i32(ck == aM)|base.B2i32(aJ == aM) != 0 {
		goto ay
	}
	aN = I
az:
	ae = aN
h:
	cn = m.G1
	if cn == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cx = m.G1
	if cx == 1 {
		w = ac
		x = c
		y = l
		z = n
		A = j
		B = g
		C = 3
		goto a
	}
	d = aP
	goto I
aq:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = b6
	aI = b7
	goto ar
aB:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = H
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aP = 0
	goto i
as:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aJ = ce
	goto at
au:
	cg = m.G0
	aK = cg - 16
	m.G0 = aK
	ch = *(*int32)(unsafe.Add(a, _consts[22]))
	G = ch
	H = aK
	goto av
aw:
	if G == 0 {
		goto aC
	}
	cj = *(*int32)(unsafe.Add(a, _consts[46]))
	if cj == 0 {
		ae = G
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aL
	I = aL
	goto ax
aC:
	ae = 18637072
	goto h
ay:
	m.StepsLeft = b - 1
	cl = Fn7216(m, I)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aB
	}
	aN = cl
	goto az
aA:
	m.G0 = H + 16
	aP = ae
	goto i
J:
	if d == 0 {
		goto j
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if cz != 0 {
		goto j
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if cA == 0 {
		af = d
		ag = n
		ah = g
		ai = c + 16
		goto e
	}
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aQ = 0
	o = aQ
	J = base.B2i32(cB&1 == aQ)
	goto K
L:
	if J != 0 {
		v = o
		O = d
		P = n
		Q = J
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = base.B2i32(K == 0)
	if K == 0 {
		v = o
		O = d
		P = K
		Q = cD
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	L = cE
	t = K
	u = q + 12
	goto M
N:
	m.StepsLeft = b - 1
	cG = Fn5818(m, t, L, u)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		w = o
		x = c
		y = L
		z = t
		A = j
		B = u
		C = 4
		goto a
	}
	N = cG
	goto O
P:
	aR = base.B2i32(N == 0)
	if N == 0 {
		v = o
		O = aR
		P = t
		Q = u
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = cJ
	aT = aR
	goto Q
R:
	aU = v
	goto S
T:
	aV = c
	goto U
V:
	aW = ai + 4
	cM = *(*int32)(unsafe.Add(a, uint32(aW)))
	aq = aW
	c = cM
	ar = af
	as = ag
	g = ah
	goto u
W:
	m.G0 = q + 16
	m.StepsLeft = b
	return 0
}
func Fn2656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ci, cj, ck, cl, cm, F, cn, co, cp, cq, cr, g, c, bd, be int32
	var w, cs, ct, cu, cv, cw, cx, cy, f, cz, cA, bf, aK, p, cB, bg int32
	var cC, cD, G, cE, bh, cF, bi, cG, cH, aL, cI, H, cJ, aM, cK, cL int32
	var cM, cN, cO, I, cP, cQ, cR, cS, cT, ai, aN, aO, aP, aQ, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, bj, bk, c2, c3, bl, c4, c5, c6, c7, c8 int32
	var c9, da, J, db, dc, dd, bm, bn, de, aR, df, aj, dg, aS, dh, di int32
	var dj, dk, dl, bo, dm, dn, ak, bp, do, dp, dq, dr, ds, dt, du, bq int32
	var dv, br, s, bs, dw, dx, dy, bt, dz, dA, aT, dB, bu, dC, dD, dE int32
	var dF, dG, dH, dI, bv, dJ, dK, dL, bw, dM, bx, dN, dO, by, al, bz int32
	var dP, am, dQ, an, dR, dS, dT, dU, dV, ao, dW, dX, dY, dZ, d, bA int32
	var bB, K, d0, d1, d2, d3, d4, d5, d6, x, d7, d8, bC, bD, ap, aU int32
	var d9, bE, aV, ea, bF, eb, ec, h, ed, aq, ee, ar, bG, bH, L, aW int32
	var ef, eg, bI, eh, N, ei, ej, ek, as, at, el, em, en, bJ, t, y int32
	var z, A, eo, ep, eq, au, er, es, et, bK, eu, O, P, Q, R, S int32
	var ev, ew, ex, ey, ez, eA, av, eB, eC, eD, bL, eE, q, eF, r, eG int32
	var aX, eH, bM, eI, eJ, T, eK, bN, eL, eM, eN, aY, eO, U, eP, aZ int32
	var eQ, eR, eS, eT, eU, V, eV, eW, eX, eY, eZ, aw, a0, a1, a2, a3 int32
	var e0, e1, e2, e3, e4, e5, e6, e7, bO, bP, e8, e9, bQ, fa, fb, fc int32
	var fd, fe, ff, fg, W, fh, fi, fj, bR, fk, a4, fl, ax, fm, a5, fn int32
	var fo, fp, fq, fr, bS, fs, ft, ay, bT, fu, fv, fw, fx, fy, fz, fA int32
	var bU, fB, bV, u, bW, fC, fD, fE, bX, fF, fG, a6, fH, bY, fI, fJ int32
	var fK, fL, fM, fN, fO, bZ, fP, fQ, fR, b0, fS, b1, fT, fU, b2, az int32
	var a7, fV, aA, fW, fX, fY, fZ, f0, aB, f1, f2, f3, f4, e, b3, b4 int32
	var X, f5, f6, f7, f8, f9, ga, gb, B, gc, gd, b5, b6, aC, a8, ge int32
	var b7, a9, gf, b8, gg, gh, i, gi, aD, gj, aE, b9, ca, Y, ba, gk int32
	var gl, cb, gm, Z, gn, gp, gq, aF, aG, gr, gs, gt, cc, v, C, D int32
	var E, gu, gv, gw, aH, gx, gy, gz, cd, gA, aa, ab, ac, ad, ae, gB int32
	var gC, gD, gE, gF, gG, aI, gH, gI, gJ, ce, gK, cf, bb, aJ, gL, cg int32
	var ch, gM, gN, af, gO, gP, bc, gQ, gR, gS, gT, j, k, l, n, o int32
	var gU, gV, gW, gX, gY, gZ, ag, g0, g1, g2 int32
	_ = gR
	ah = 0
	ci = m.G1
	if ci == 2 {
		goto p
	}
	g = l0
	c = l1
	bd = ah
	be = ah
	w = ah
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	f = ah
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	aK = bd
	p = be
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	G = aK
w:
	cE = m.G1
	if G != 0 {
		goto x
	}
	bh = 1
y:
	if bh != 0 {
		goto z
	}
	H = G
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aR = g
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	aj = aR
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	bx = aj
G:
	dN = m.G1
	if dN == 0 {
		goto H
	}
	by = bx
I:
	al = by
	bz = H
J:
	dP = m.G1
	if dP != 0 {
		goto K
	}
	am = 2
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	q = al
N:
	eF = m.G1
	if eF != 0 {
		goto O
	}
	r = base.B2i32(c == 2)
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	aX = am
R:
	eH = m.G1
	if eH == 0 {
		goto S
	}
	T = aX
T:
	eK = m.G1
	if T != 0 {
		goto U
	}
	bN = 1
V:
	if bN != 0 {
		goto W
	}
	U = T
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	a4 = c
Z:
	fl = m.G1
	if fl == 0 {
		goto aa
	}
	ax = a4
ab:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	b1 = ax
ad:
	fT = m.G1
	if fT == 0 {
		goto ae
	}
	b2 = b1
af:
	az = b2
	a7 = U
ag:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cf = a7
ai:
	bb = az
	aJ = cf
aj:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	af = q
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	bc = bb
an:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
ap:
	gT = m.G1
	if gT == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = cn
	c = cr
	bd = co
	be = cp
	w = cq
	goto q
a:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = o
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = n
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 20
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
	f = cy
	goto s
t:
	cA = m.G0
	bf = cA - 16
	m.G0 = bf
	aK = base.B2i32(g == 0)
	p = bf
	goto u
v:
	if aK != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = base.B2i32(bg&31 == 5)
	if bg&31 == 5 {
		al = g
		bz = cC
		goto J
	}
f:
	cD = *(*int32)(unsafe.Add(a, _consts[47]))
	G = cD
	goto w
x:
	bh = cE
	goto y
z:
	cF = m.G1
	bi = 0
	if base.B2i32(cF == bi)|base.B2i32(f == bi) != 0 {
		goto ar
	}
	aL = G
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
au:
	H = aL
	goto A
ar:
	m.StepsLeft = b - 1
	cG = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = g
		k = c
		l = G
		n = w
		o = 0
		goto a
	}
	aL = cG
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[47])) = aL
	goto au
B:
	aM = 0
	cK = m.G1
	if cK == 2 {
		goto av
	}
	ai = g
	aN = H
	aO = aM
	aP = aM
	aQ = g
aw:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	bj = aM
ay:
	if base.B2i32(cU == 0)|base.B2i32(bj == 0) != 0 {
		goto az
	}
	bl = ai
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	de = m.G1
	if de == bn {
		j = g
		k = c
		l = H
		n = w
		o = bn
		goto a
	}
	aR = bm
	goto C
av:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ai = cP
	aN = cQ
	aO = cR
	aP = cS
	aQ = cT
	goto aw
aC:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bk
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aQ
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bm = 0
	goto g
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bj = c1
	goto ay
az:
	bk = 0
	m.StepsLeft = b - 1
	c2 = Fn6990(m, ai, aN, aO, aP, aQ, bk)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aC
	}
	bl = c2
	goto aA
aB:
	bm = bl
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aR
	aj = p + 8
	goto E
F:
	aS = 0
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	ak = aj
	bp = aS
aE:
	do = m.G1
	if do == 2 {
		goto aF
	}
	bq = aS
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
	s = bp
	bs = aS
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
aK:
	dy = m.G1
	bt = 0
	if base.B2i32(dy == bt)|base.B2i32(bq == bt) != 0 {
		goto aL
	}
	aT = s
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
aO:
	bu = aT
aP:
	dC = m.G1
	if dC == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		j = aj
		k = c
		l = H
		n = w
		o = 2
		goto a
	}
	bx = bw
	goto G
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bo)))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ak = dm
	bp = dn
	goto aE
aR:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = s
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bw = 0
	goto h
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bq = du
	goto aG
aH:
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = br
	bs = base.B2i32(br == 0)
	goto aI
aJ:
	if bs != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	if dx&31 == 5 {
		bu = s
		goto aP
	}
i:
	goto aK
aL:
	m.StepsLeft = b - 1
	dz = Fn4447(m, s, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aR
	}
	aT = dz
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT
	goto aO
aQ:
	bw = bu
	goto h
H:
	dO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = dO
	goto I
K:
	am = bz
	goto L
M:
	an = 0
	dR = m.G1
	if dR == 2 {
		goto aS
	}
	d = al
	bA = an
	bB = an
	K = an
aT:
	d0 = m.G1
	if d0 == 2 {
		goto aU
	}
	x = an
aV:
	d7 = m.G1
	if d7 == 0 {
		goto aW
	}
	ap = bA
	aU = bB
aX:
	d9 = m.G1
	if ap != 0 {
		goto aY
	}
	bE = 1
aZ:
	aV = 0
	ea = m.G1
	if base.B2i32(ea == aV)|base.B2i32(x == aV) != 0 {
		goto a0
	}
	bF = aV
a1:
	if bF != 0 {
		goto a2
	}
	h = aU
a3:
	ed = m.G1
	if ed != 0 {
		goto a4
	}
	aq = base.B2i32(h&-3 == 0)
a5:
	ee = m.G1
	if ee == 0 {
		goto a6
	}
	L = aq
	aW = K
a7:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(x == 1) != 0 {
		goto a8
	}
	N = aW
a9:
	ei = m.G1
	if ei == 0 {
		goto ba
	}
	as = L
	at = h
bb:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(x == 2) != 0 {
		goto bc
	}
	bJ = d
bd:
	t = bJ
	y = as
	z = at
	A = N
d:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(x == 3) != 0 {
		goto be
	}
	au = t
bf:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(x == 4) != 0 {
		goto bg
	}
	bK = au
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		j = al
		k = c
		l = am
		n = w
		o = 3
		goto a
	}
	q = bL
	goto N
aS:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = dW
	bA = dX
	bB = dZ
	K = dY
	goto aT
b:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = S
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bL = 0
	goto j
aU:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	x = d6
	goto aV
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = 127
	bD = int32(uint32(d8)>>22) & bC
	ap = base.B2i32(bD != bC)
	aU = bD
	goto aX
aY:
	bE = d9
	goto aZ
a0:
	bF = bE
	goto a1
a2:
	m.StepsLeft = b - 1
	eb = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		O = d
		P = ap
		Q = aU
		R = K
		S = 0
		goto b
	}
	h = eb
	goto a3
a4:
	aq = ap
	goto a5
a6:
	if aq != 0 {
		t = d
		y = aq
		z = h
		A = K
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	if ar == h {
		t = d
		y = ar
		z = h
		A = K
		goto d
	}
	m.StepsLeft = b - 1
	bG = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	bH = base.B2i32(bG == 0)
	if bG == 0 {
		t = d
		y = ar
		z = h
		A = bH
		goto d
	}
	L = ar
	aW = bH
	goto a7
a8:
	m.StepsLeft = b - 1
	eg = Fn5896(m, d)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eh = m.G1
	if eh == bI {
		O = d
		P = L
		Q = h
		R = aW
		S = bI
		goto b
	}
	N = eg
	goto a9
ba:
	if N != 0 {
		t = d
		y = L
		z = h
		A = N
		goto d
	}
	m.StepsLeft = b - 1
	ej = Fn1926(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ek = Fn1926(m, L)
	a = m.M
	b = m.StepsLeft
	as = ek
	at = ej
	goto bb
bc:
	m.StepsLeft = b - 1
	em = Fn5920(m, d, at, as)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		O = d
		P = as
		Q = at
		R = N
		S = 2
		goto b
	}
	bJ = em
	goto bd
be:
	m.StepsLeft = b - 1
	ep = Fn2636(m, t)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		O = t
		P = y
		Q = z
		R = A
		S = 3
		goto b
	}
	au = ep
	goto bf
bg:
	m.StepsLeft = b - 1
	es = Fn5926(m, au)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		O = au
		P = y
		Q = z
		R = A
		S = 4
		goto b
	}
	bK = es
	goto bh
bi:
	bL = bK
	goto j
O:
	r = w
	goto P
Q:
	if r != 0 {
		bb = c
		aJ = am
		goto aj
	}
	aX = base.B2i32(c == 0)
	goto R
S:
	if aX != 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	eI = base.B2i32(bM&31 == 5)
	if bM&31 == 5 {
		az = c
		a7 = eI
		goto ag
	}
k:
	eJ = *(*int32)(unsafe.Add(a, _consts[47]))
	T = eJ
	goto T
U:
	bN = eK
	goto V
W:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
	aY = T
bk:
	eO = m.G1
	if eO == 0 {
		goto bl
	}
bm:
	U = aY
	goto X
bj:
	m.StepsLeft = b - 1
	eM = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = q
		k = c
		l = T
		n = r
		o = 4
		goto a
	}
	aY = eM
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[47])) = aY
	goto bm
Y:
	aZ = 0
	eQ = m.G1
	if eQ == 2 {
		goto bn
	}
	aw = c
	a0 = U
	a1 = aZ
	a2 = aZ
	a3 = c
bo:
	e0 = m.G1
	e1 = m.G1
	if e1 == 2 {
		goto bp
	}
	bO = aZ
bq:
	if base.B2i32(e0 == 0)|base.B2i32(bO == 0) != 0 {
		goto br
	}
	bQ = aw
bs:
	fa = m.G1
	if fa == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fk = m.G1
	if fk == 1 {
		j = q
		k = c
		l = U
		n = r
		o = 5
		goto a
	}
	a4 = bR
	goto Z
bn:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(V)))
	eW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aw = eV
	a0 = eW
	a1 = eX
	a2 = eY
	a3 = eZ
	goto bo
bu:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bP
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 20
	bR = 0
	goto l
bp:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bO = e7
	goto bq
br:
	bP = 0
	m.StepsLeft = b - 1
	e8 = Fn6990(m, aw, a0, a1, a2, a3, bP)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bu
	}
	bQ = e8
	goto bs
bt:
	bR = bQ
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a4
	ax = p + 12
	goto ab
ac:
	a5 = 0
	fn = m.G1
	if fn == 2 {
		goto bv
	}
	ay = ax
	bT = a5
bw:
	fu = m.G1
	if fu == 2 {
		goto bx
	}
	bU = a5
by:
	fB = m.G1
	if fB == 0 {
		goto bz
	}
	u = bT
	bW = a5
bA:
	fC = m.G1
	if fC == 0 {
		goto bB
	}
bC:
	fE = m.G1
	bX = 0
	if base.B2i32(fE == bX)|base.B2i32(bU == bX) != 0 {
		goto bD
	}
	a6 = u
bE:
	fH = m.G1
	if fH == 0 {
		goto bF
	}
bG:
	bY = a6
bH:
	fI = m.G1
	if fI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fS = m.G1
	if fS == 1 {
		j = q
		k = ax
		l = U
		n = r
		o = 6
		goto a
	}
	b1 = b0
	goto ad
bv:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bS)))
	ft = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ay = fs
	bT = ft
	goto bw
bJ:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = u
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	b0 = 0
	goto m
bx:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bU = fA
	goto by
bz:
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = bV
	bW = base.B2i32(bV == 0)
	goto bA
bB:
	if bW != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)))
	if fD&31 == 5 {
		bY = u
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	fF = Fn4447(m, u, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bJ
	}
	a6 = fF
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	goto bG
bI:
	b0 = bY
	goto m
ae:
	fU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b2 = fU
	goto af
ah:
	aA = 0
	fW = m.G1
	if fW == 2 {
		goto bK
	}
	e = az
	b3 = aA
	b4 = aA
	X = aA
bL:
	f5 = m.G1
	if f5 == 2 {
		goto bM
	}
	B = aA
bN:
	gc = m.G1
	if gc == 0 {
		goto bO
	}
	aC = b3
	a8 = b4
bP:
	ge = m.G1
	if aC != 0 {
		goto bQ
	}
	b7 = 1
bR:
	a9 = 0
	gf = m.G1
	if base.B2i32(gf == a9)|base.B2i32(B == a9) != 0 {
		goto bS
	}
	b8 = a9
bT:
	if b8 != 0 {
		goto bU
	}
	i = a8
bV:
	gi = m.G1
	if gi != 0 {
		goto bW
	}
	aD = base.B2i32(i&-3 == 0)
bX:
	gj = m.G1
	if gj == 0 {
		goto bY
	}
	Y = aD
	ba = X
bZ:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(B == 1) != 0 {
		goto b0
	}
	Z = ba
b1:
	gn = m.G1
	if gn == 0 {
		goto b2
	}
	aF = Y
	aG = i
b3:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(B == 2) != 0 {
		goto b4
	}
	cc = e
b5:
	v = cc
	C = aF
	D = aG
	E = Z
e:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(B == 3) != 0 {
		goto b6
	}
	aH = v
b7:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(B == 4) != 0 {
		goto b8
	}
	cd = aH
b9:
	gA = m.G1
	if gA == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gK = m.G1
	if gK == 1 {
		j = q
		k = az
		l = a7
		n = r
		o = 7
		goto a
	}
	cf = ce
	goto ai
bK:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	e = f1
	b3 = f2
	b4 = f4
	X = f3
	goto bL
c:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = ae
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ad
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	ce = 0
	goto o
bM:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	B = gb
	goto bN
bO:
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = 127
	b6 = int32(uint32(gd)>>22) & b5
	aC = base.B2i32(b6 != b5)
	a8 = b6
	goto bP
bQ:
	b7 = ge
	goto bR
bS:
	b8 = b7
	goto bT
bU:
	m.StepsLeft = b - 1
	gg = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		aa = e
		ab = aC
		ac = a8
		ad = X
		ae = 0
		goto c
	}
	i = gg
	goto bV
bW:
	aD = aC
	goto bX
bY:
	if aD != 0 {
		v = e
		C = aD
		D = i
		E = X
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[48]))
	if aE == i {
		v = e
		C = aE
		D = i
		E = X
		goto e
	}
	m.StepsLeft = b - 1
	b9 = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	ca = base.B2i32(b9 == 0)
	if b9 == 0 {
		v = e
		C = aE
		D = i
		E = ca
		goto e
	}
	Y = aE
	ba = ca
	goto bZ
b0:
	m.StepsLeft = b - 1
	gl = Fn5896(m, e)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gm = m.G1
	if gm == cb {
		aa = e
		ab = Y
		ac = i
		ad = ba
		ae = cb
		goto c
	}
	Z = gl
	goto b1
b2:
	if Z != 0 {
		v = e
		C = Y
		D = i
		E = Z
		goto e
	}
	m.StepsLeft = b - 1
	gp = Fn1926(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gq = Fn1926(m, Y)
	a = m.M
	b = m.StepsLeft
	aF = gq
	aG = gp
	goto b3
b4:
	m.StepsLeft = b - 1
	gs = Fn5920(m, e, aG, aF)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		aa = e
		ab = aF
		ac = aG
		ad = Z
		ae = 2
		goto c
	}
	cc = gs
	goto b5
b6:
	m.StepsLeft = b - 1
	gv = Fn2636(m, v)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		aa = v
		ab = C
		ac = D
		ad = E
		ae = 3
		goto c
	}
	aH = gv
	goto b7
b8:
	m.StepsLeft = b - 1
	gy = Fn5926(m, aH)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aa = aH
		ab = C
		ac = D
		ad = E
		ae = 4
		goto c
	}
	cd = gy
	goto b9
ca:
	ce = cd
	goto o
ak:
	cg = 0
	ch = 1
	m.StepsLeft = b - 1
	gM = Fn2654(m, q, aJ, cg, ch, cg)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == ch {
		j = q
		k = bb
		l = aJ
		n = r
		o = 8
		goto a
	}
	af = gM
	goto al
am:
	gP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bc = gP
	goto an
ao:
	m.StepsLeft = b - 1
	gR = Fn5882(m, af, bc)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		j = af
		k = bc
		l = aJ
		n = r
		o = 9
		goto a
	}
	goto ap
aq:
	m.G0 = p + 16
	m.StepsLeft = b
	return af
}
func Fn2657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ch, ci, cj, ck, cl, F, cm, cn, co, cp, cq, g, c, be, bf int32
	var w, cr, cs, ct, cu, cv, cw, cx, f, cy, cz, bg, aK, p, cA, bh int32
	var cB, cC, G, cD, bi, cE, bj, cF, cG, aL, cH, H, cI, aM, cJ, cK int32
	var cL, cM, cN, I, cO, cP, cQ, cR, cS, ai, aN, aO, aP, aQ, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, bk, bl, c1, c2, bm, c3, c4, c5, c6, c7 int32
	var c8, c9, J, da, db, dc, bn, bo, dd, aR, de, aj, df, aS, dg, dh int32
	var di, dj, dk, bp, dl, dm, ak, bq, dn, do, dp, dq, dr, ds, dt, br int32
	var du, bs, s, bt, dv, dw, dx, bu, dy, dz, aT, dA, bv, dB, dC, dD int32
	var dE, dF, dG, dH, bw, dI, dJ, dK, bx, dL, by, dM, dN, bz, al, bA int32
	var dO, am, dP, an, dQ, dR, dS, dT, dU, ao, dV, dW, dX, dY, d, bB int32
	var bC, K, dZ, d0, d1, d2, d3, d4, d5, x, d6, d7, bD, bE, ap, aU int32
	var d8, bF, aV, d9, bG, ea, eb, h, ec, aq, ed, ar, bH, bI, L, aW int32
	var ee, ef, bJ, eg, N, eh, ei, ej, as, at, ek, el, em, bK, t, y int32
	var z, A, en, eo, ep, au, eq, er, es, bL, et, O, P, Q, R, S int32
	var eu, ev, ew, ex, ey, ez, av, eA, eB, eC, bM, eD, q, eE, r, eF int32
	var aX, eG, bN, eH, eI, T, eJ, bO, eK, eL, eM, aY, eN, U, eO, aZ int32
	var eP, eQ, eR, eS, eT, V, eU, eV, eW, eX, eY, aw, a0, a1, a2, a3 int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, bP, bQ, e7, e8, bR, e9, fa, fb int32
	var fc, fd, fe, ff, W, fg, fh, fi, bS, fj, a4, fk, ax, fl, a5, fm int32
	var fn, fo, fp, fq, bT, fr, fs, ay, bU, ft, fu, fv, fw, fx, fy, fz int32
	var bV, fA, bW, u, bX, fB, fC, fD, bY, fE, fF, a6, fG, bZ, fH, fI int32
	var fJ, fK, fL, fM, fN, b0, fO, fP, fQ, b1, fR, b2, fS, fT, b3, az int32
	var a7, fU, aA, fV, fW, fX, fY, fZ, aB, f0, f1, f2, f3, e, b4, b5 int32
	var X, f4, f5, f6, f7, f8, f9, ga, B, gb, gc, b6, b7, aC, a8, gd int32
	var b8, a9, ge, b9, gf, gg, i, gh, aD, gi, aE, ca, cb, Y, ba, gj int32
	var gk, cc, gl, Z, gm, gn, gp, aF, aG, gq, gr, gs, cd, v, C, D int32
	var E, gt, gu, gv, aH, gw, gx, gy, ce, gz, aa, ab, ac, ad, ae, gA int32
	var gB, gC, gD, gE, gF, aI, gG, gH, gI, cf, gJ, cg, bb, aJ, gK, bc int32
	var gL, gM, af, gN, gO, bd, gP, gQ, gR, gS, j, k, l, n, o, gT int32
	var gU, gV, gW, gX, gY, ag, gZ, g0, g1 int32
	_ = gQ
	ah = 0
	ch = m.G1
	if ch == 2 {
		goto p
	}
	g = l0
	c = l1
	be = ah
	bf = ah
	w = ah
q:
	cr = m.G1
	if cr == 2 {
		goto r
	}
	f = ah
s:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	aK = be
	p = bf
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	G = aK
w:
	cD = m.G1
	if G != 0 {
		goto x
	}
	bi = 1
y:
	if bi != 0 {
		goto z
	}
	H = G
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aR = g
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	aj = aR
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	by = aj
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	bz = by
I:
	al = bz
	bA = H
J:
	dO = m.G1
	if dO != 0 {
		goto K
	}
	am = 2
L:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	q = al
N:
	eE = m.G1
	if eE != 0 {
		goto O
	}
	r = base.B2i32(c == 2)
P:
	eF = m.G1
	if eF == 0 {
		goto Q
	}
	aX = am
R:
	eG = m.G1
	if eG == 0 {
		goto S
	}
	T = aX
T:
	eJ = m.G1
	if T != 0 {
		goto U
	}
	bO = 1
V:
	if bO != 0 {
		goto W
	}
	U = T
X:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	a4 = c
Z:
	fk = m.G1
	if fk == 0 {
		goto aa
	}
	ax = a4
ab:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	b2 = ax
ad:
	fS = m.G1
	if fS == 0 {
		goto ae
	}
	b3 = b2
af:
	az = b3
	a7 = U
ag:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cg = a7
ai:
	bb = az
	aJ = cg
aj:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	af = q
al:
	gN = m.G1
	if gN == 0 {
		goto am
	}
	bd = bb
an:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
ap:
	gS = m.G1
	if gS == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = cm
	c = cq
	be = cn
	bf = co
	w = cp
	goto q
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = o
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = n
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 20
	m.StepsLeft = b
	return 0
r:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	f = cx
	goto s
t:
	cz = m.G0
	bg = cz - 16
	m.G0 = bg
	aK = base.B2i32(g == 0)
	p = bg
	goto u
v:
	if aK != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = base.B2i32(bh&31 == 5)
	if bh&31 == 5 {
		al = g
		bA = cB
		goto J
	}
f:
	cC = *(*int32)(unsafe.Add(a, _consts[47]))
	G = cC
	goto w
x:
	bi = cD
	goto y
z:
	cE = m.G1
	bj = 0
	if base.B2i32(cE == bj)|base.B2i32(f == bj) != 0 {
		goto ar
	}
	aL = G
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
au:
	H = aL
	goto A
ar:
	m.StepsLeft = b - 1
	cF = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = g
		k = c
		l = G
		n = w
		o = 0
		goto a
	}
	aL = cF
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[47])) = aL
	goto au
B:
	aM = 0
	cJ = m.G1
	if cJ == 2 {
		goto av
	}
	ai = g
	aN = H
	aO = aM
	aP = aM
	aQ = g
aw:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	bk = aM
ay:
	if base.B2i32(cT == 0)|base.B2i32(bk == 0) != 0 {
		goto az
	}
	bm = ai
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = 1
	dd = m.G1
	if dd == bo {
		j = g
		k = c
		l = H
		n = w
		o = bo
		goto a
	}
	aR = bn
	goto C
av:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ai = cO
	aN = cP
	aO = cQ
	aP = cR
	aQ = cS
	goto aw
aC:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bl
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aQ
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	bn = 0
	goto g
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bk = c0
	goto ay
az:
	bl = 0
	m.StepsLeft = b - 1
	c1 = Fn6990(m, ai, aN, aO, aP, aQ, bl)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aC
	}
	bm = c1
	goto aA
aB:
	bn = bm
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aR
	aj = p + 8
	goto E
F:
	aS = 0
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	ak = aj
	bq = aS
aE:
	dn = m.G1
	if dn == 2 {
		goto aF
	}
	br = aS
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
	s = bq
	bt = aS
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
aK:
	dx = m.G1
	bu = 0
	if base.B2i32(dx == bu)|base.B2i32(br == bu) != 0 {
		goto aL
	}
	aT = s
aM:
	dA = m.G1
	if dA == 0 {
		goto aN
	}
aO:
	bv = aT
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = m.G1
	if dL == 1 {
		j = aj
		k = c
		l = H
		n = w
		o = 2
		goto a
	}
	by = bx
	goto G
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bp)))
	dm = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ak = dl
	bq = dm
	goto aE
aR:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ak
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = s
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bx = 0
	goto h
aF:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	br = dt
	goto aG
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = bs
	bt = base.B2i32(bs == 0)
	goto aI
aJ:
	if bt != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if dw&31 == 5 {
		bv = s
		goto aP
	}
i:
	goto aK
aL:
	m.StepsLeft = b - 1
	dy = Fn4447(m, s, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aR
	}
	aT = dy
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT
	goto aO
aQ:
	bx = bv
	goto h
H:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = dN
	goto I
K:
	am = bA
	goto L
M:
	an = 0
	dQ = m.G1
	if dQ == 2 {
		goto aS
	}
	d = al
	bB = an
	bC = an
	K = an
aT:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	x = an
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	ap = bB
	aU = bC
aX:
	d8 = m.G1
	if ap != 0 {
		goto aY
	}
	bF = 1
aZ:
	aV = 0
	d9 = m.G1
	if base.B2i32(d9 == aV)|base.B2i32(x == aV) != 0 {
		goto a0
	}
	bG = aV
a1:
	if bG != 0 {
		goto a2
	}
	h = aU
a3:
	ec = m.G1
	if ec != 0 {
		goto a4
	}
	aq = base.B2i32(h&-3 == 0)
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	L = aq
	aW = K
a7:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(x == 1) != 0 {
		goto a8
	}
	N = aW
a9:
	eh = m.G1
	if eh == 0 {
		goto ba
	}
	as = L
	at = h
bb:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(x == 2) != 0 {
		goto bc
	}
	bK = d
bd:
	t = bK
	y = as
	z = at
	A = N
d:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(x == 3) != 0 {
		goto be
	}
	au = t
bf:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(x == 4) != 0 {
		goto bg
	}
	bL = au
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		j = al
		k = c
		l = am
		n = w
		o = 3
		goto a
	}
	q = bM
	goto N
aS:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = dV
	bB = dW
	bC = dY
	K = dX
	goto aT
b:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = S
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bM = 0
	goto j
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	x = d5
	goto aV
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = 127
	bE = int32(uint32(d7)>>22) & bD
	ap = base.B2i32(bE != bD)
	aU = bE
	goto aX
aY:
	bF = d8
	goto aZ
a0:
	bG = bF
	goto a1
a2:
	m.StepsLeft = b - 1
	ea = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		O = d
		P = ap
		Q = aU
		R = K
		S = 0
		goto b
	}
	h = ea
	goto a3
a4:
	aq = ap
	goto a5
a6:
	if aq != 0 {
		t = d
		y = aq
		z = h
		A = K
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	if ar == h {
		t = d
		y = ar
		z = h
		A = K
		goto d
	}
	m.StepsLeft = b - 1
	bH = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		t = d
		y = ar
		z = h
		A = bI
		goto d
	}
	L = ar
	aW = bI
	goto a7
a8:
	m.StepsLeft = b - 1
	ef = Fn5896(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eg = m.G1
	if eg == bJ {
		O = d
		P = L
		Q = h
		R = aW
		S = bJ
		goto b
	}
	N = ef
	goto a9
ba:
	if N != 0 {
		t = d
		y = L
		z = h
		A = N
		goto d
	}
	m.StepsLeft = b - 1
	ei = Fn1926(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ej = Fn1926(m, L)
	a = m.M
	b = m.StepsLeft
	as = ej
	at = ei
	goto bb
bc:
	m.StepsLeft = b - 1
	el = Fn5920(m, d, at, as)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		O = d
		P = as
		Q = at
		R = N
		S = 2
		goto b
	}
	bK = el
	goto bd
be:
	m.StepsLeft = b - 1
	eo = Fn2636(m, t)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		O = t
		P = y
		Q = z
		R = A
		S = 3
		goto b
	}
	au = eo
	goto bf
bg:
	m.StepsLeft = b - 1
	er = Fn5926(m, au)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		O = au
		P = y
		Q = z
		R = A
		S = 4
		goto b
	}
	bL = er
	goto bh
bi:
	bM = bL
	goto j
O:
	r = w
	goto P
Q:
	if r != 0 {
		bb = c
		aJ = am
		goto aj
	}
	aX = base.B2i32(c == 0)
	goto R
S:
	if aX != 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = base.B2i32(bN&31 == 5)
	if bN&31 == 5 {
		az = c
		a7 = eH
		goto ag
	}
k:
	eI = *(*int32)(unsafe.Add(a, _consts[47]))
	T = eI
	goto T
U:
	bO = eJ
	goto V
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
	aY = T
bk:
	eN = m.G1
	if eN == 0 {
		goto bl
	}
bm:
	U = aY
	goto X
bj:
	m.StepsLeft = b - 1
	eL = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = q
		k = c
		l = T
		n = r
		o = 4
		goto a
	}
	aY = eL
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[47])) = aY
	goto bm
Y:
	aZ = 0
	eP = m.G1
	if eP == 2 {
		goto bn
	}
	aw = c
	a0 = U
	a1 = aZ
	a2 = aZ
	a3 = c
bo:
	eZ = m.G1
	e0 = m.G1
	if e0 == 2 {
		goto bp
	}
	bP = aZ
bq:
	if base.B2i32(eZ == 0)|base.B2i32(bP == 0) != 0 {
		goto br
	}
	bR = aw
bs:
	e9 = m.G1
	if e9 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fj = m.G1
	if fj == 1 {
		j = q
		k = c
		l = U
		n = r
		o = 5
		goto a
	}
	a4 = bS
	goto Z
bn:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	eV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aw = eU
	a0 = eV
	a1 = eW
	a2 = eX
	a3 = eY
	goto bo
bu:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bQ
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 20
	bS = 0
	goto l
bp:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bP = e6
	goto bq
br:
	bQ = 0
	m.StepsLeft = b - 1
	e7 = Fn6990(m, aw, a0, a1, a2, a3, bQ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bu
	}
	bR = e7
	goto bs
bt:
	bS = bR
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a4
	ax = p + 12
	goto ab
ac:
	a5 = 0
	fm = m.G1
	if fm == 2 {
		goto bv
	}
	ay = ax
	bU = a5
bw:
	ft = m.G1
	if ft == 2 {
		goto bx
	}
	bV = a5
by:
	fA = m.G1
	if fA == 0 {
		goto bz
	}
	u = bU
	bX = a5
bA:
	fB = m.G1
	if fB == 0 {
		goto bB
	}
bC:
	fD = m.G1
	bY = 0
	if base.B2i32(fD == bY)|base.B2i32(bV == bY) != 0 {
		goto bD
	}
	a6 = u
bE:
	fG = m.G1
	if fG == 0 {
		goto bF
	}
bG:
	bZ = a6
bH:
	fH = m.G1
	if fH == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		j = q
		k = ax
		l = U
		n = r
		o = 6
		goto a
	}
	b2 = b1
	goto ad
bv:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bT)))
	fs = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ay = fr
	bU = fs
	goto bw
bJ:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ay
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = u
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 8
	b1 = 0
	goto m
bx:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bV = fz
	goto by
bz:
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = bW
	bX = base.B2i32(bW == 0)
	goto bA
bB:
	if bX != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(u)))
	if fC&31 == 5 {
		bZ = u
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	fE = Fn4447(m, u, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bJ
	}
	a6 = fE
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	goto bG
bI:
	b1 = bZ
	goto m
ae:
	fT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = fT
	goto af
ah:
	aA = 0
	fV = m.G1
	if fV == 2 {
		goto bK
	}
	e = az
	b4 = aA
	b5 = aA
	X = aA
bL:
	f4 = m.G1
	if f4 == 2 {
		goto bM
	}
	B = aA
bN:
	gb = m.G1
	if gb == 0 {
		goto bO
	}
	aC = b4
	a8 = b5
bP:
	gd = m.G1
	if aC != 0 {
		goto bQ
	}
	b8 = 1
bR:
	a9 = 0
	ge = m.G1
	if base.B2i32(ge == a9)|base.B2i32(B == a9) != 0 {
		goto bS
	}
	b9 = a9
bT:
	if b9 != 0 {
		goto bU
	}
	i = a8
bV:
	gh = m.G1
	if gh != 0 {
		goto bW
	}
	aD = base.B2i32(i&-3 == 0)
bX:
	gi = m.G1
	if gi == 0 {
		goto bY
	}
	Y = aD
	ba = X
bZ:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(B == 1) != 0 {
		goto b0
	}
	Z = ba
b1:
	gm = m.G1
	if gm == 0 {
		goto b2
	}
	aF = Y
	aG = i
b3:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(B == 2) != 0 {
		goto b4
	}
	cd = e
b5:
	v = cd
	C = aF
	D = aG
	E = Z
e:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(B == 3) != 0 {
		goto b6
	}
	aH = v
b7:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(B == 4) != 0 {
		goto b8
	}
	ce = aH
b9:
	gz = m.G1
	if gz == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gJ = m.G1
	if gJ == 1 {
		j = q
		k = az
		l = a7
		n = r
		o = 7
		goto a
	}
	cg = cf
	goto ai
bK:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	e = f0
	b4 = f1
	b5 = f3
	X = f2
	goto bL
c:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ae
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ad
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 16
	cf = 0
	goto o
bM:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	B = ga
	goto bN
bO:
	gc = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = 127
	b7 = int32(uint32(gc)>>22) & b6
	aC = base.B2i32(b7 != b6)
	a8 = b7
	goto bP
bQ:
	b8 = gd
	goto bR
bS:
	b9 = b8
	goto bT
bU:
	m.StepsLeft = b - 1
	gf = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		aa = e
		ab = aC
		ac = a8
		ad = X
		ae = 0
		goto c
	}
	i = gf
	goto bV
bW:
	aD = aC
	goto bX
bY:
	if aD != 0 {
		v = e
		C = aD
		D = i
		E = X
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[48]))
	if aE == i {
		v = e
		C = aE
		D = i
		E = X
		goto e
	}
	m.StepsLeft = b - 1
	ca = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	cb = base.B2i32(ca == 0)
	if ca == 0 {
		v = e
		C = aE
		D = i
		E = cb
		goto e
	}
	Y = aE
	ba = cb
	goto bZ
b0:
	m.StepsLeft = b - 1
	gk = Fn5896(m, e)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gl = m.G1
	if gl == cc {
		aa = e
		ab = Y
		ac = i
		ad = ba
		ae = cc
		goto c
	}
	Z = gk
	goto b1
b2:
	if Z != 0 {
		v = e
		C = Y
		D = i
		E = Z
		goto e
	}
	m.StepsLeft = b - 1
	gn = Fn1926(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gp = Fn1926(m, Y)
	a = m.M
	b = m.StepsLeft
	aF = gp
	aG = gn
	goto b3
b4:
	m.StepsLeft = b - 1
	gr = Fn5920(m, e, aG, aF)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		aa = e
		ab = aF
		ac = aG
		ad = Z
		ae = 2
		goto c
	}
	cd = gr
	goto b5
b6:
	m.StepsLeft = b - 1
	gu = Fn2636(m, v)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aa = v
		ab = C
		ac = D
		ad = E
		ae = 3
		goto c
	}
	aH = gu
	goto b7
b8:
	m.StepsLeft = b - 1
	gx = Fn5926(m, aH)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		aa = aH
		ab = C
		ac = D
		ad = E
		ae = 4
		goto c
	}
	ce = gx
	goto b9
ca:
	cf = ce
	goto o
ak:
	bc = 1
	m.StepsLeft = b - 1
	gL = Fn2654(m, q, aJ, bc, bc, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == bc {
		j = q
		k = bb
		l = aJ
		n = r
		o = 8
		goto a
	}
	af = gL
	goto al
am:
	gO = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bd = gO
	goto an
ao:
	m.StepsLeft = b - 1
	gQ = Fn5882(m, af, bd)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		j = af
		k = bd
		l = aJ
		n = r
		o = 9
		goto a
	}
	goto ap
aq:
	m.G0 = p + 16
	m.StepsLeft = b
	return af
}
func Fn2734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bS, bT, bU, bV, bW, v, bX, bY, bZ, b0, b1, b2, e, q, aM int32
	var aN, y, r, b3, b4, b5, b6, b7, b8, b9, d, ca, cb, aO, c, H int32
	var cc, cd, aP, ce, cf, aQ, n, cg, ch, aR, ci, cj, ck, cl, cm, cn int32
	var co, o, cp, cq, cr, cs, ct, cu, cv, ab, cw, ac, cx, cy, aS, aT int32
	var aU, ad, cz, aV, cA, cB, cC, aW, cD, cE, aX, cF, cG, cH, cI, cJ int32
	var aY, cK, cL, cM, cN, cO, aZ, a0, cP, ae, cQ, cR, f, cS, a1, cT int32
	var cU, cV, cW, cX, cY, cZ, I, c0, c1, c2, c3, c4, c5, c6, J, c7 int32
	var a2, c8, a3, c9, da, K, db, a4, a5, dc, dd, af, de, a6, df, dg int32
	var dh, ag, di, dj, dk, ah, ai, dl, dm, dn, do, dp, a7, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, L, dz, a8, dA, dB, dC, a9, ba, dD, N int32
	var p, dE, dF, dG, dH, dI, dJ, aj, dK, dL, dM, O, ak, al, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, bb, bc, dV, dW, bd, dX, dY, dZ, d0, d1 int32
	var d2, d3, am, d4, d5, d6, be, d7, an, d8, ao, d9, s, bf, z, bg int32
	var ea, bh, A, t, eb, ec, ed, P, ee, ef, eg, eh, ei, ej, ap, ek int32
	var el, em, Q, aq, ar, en, eo, ep, eq, er, es, et, as, eu, bi, ev int32
	var ew, at, ex, bj, ey, ez, bk, bl, eA, eB, eC, eD, eE, eF, au, eG int32
	var eH, eI, eJ, eK, bm, B, eL, C, eM, bn, eN, eO, eP, eQ, eR, D int32
	var eS, eT, R, bo, eU, eV, eW, eX, eY, eZ, e0, av, e1, e2, u, bp int32
	var e3, aw, E, e4, bq, e5, e6, e7, e8, br, e9, fa, bs, fb, fc, fd int32
	var fe, ff, fg, F, fh, fi, fj, fk, fl, bt, fm, fn, fo, fp, fq, fr int32
	var fs, S, ft, fu, fv, fw, fx, fy, fz, T, fA, bu, fB, bv, fC, fD int32
	var U, fE, bw, bx, fF, fG, ax, fH, by, fI, fJ, fK, ay, fL, fM, fN int32
	var az, aA, fO, fP, fQ, fR, fS, bz, fT, fU, fV, fW, fX, fY, bA, V int32
	var fZ, W, f0, f1, f2, f3, f4, f5, aB, f6, f7, f8, X, aC, aD, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, bB, bC, gh, gi, bD, gj, gk, gl, gm int32
	var gn, gp, gq, aE, gr, gs, gt, bE, gu, aF, gv, gw, aG, gx, g, h int32
	var i, j, k, l, gy, gz, gA, gB, gC, gD, w, gE, gF, gG int32
	var bF, bG, aH, gH, gI, gJ, bH, aI, bI, gK, Y, gL, gM, gN, G, Z int64
	var gO, aa, aJ, bJ, bK, aK, bL, gP, bM, gQ, bN, aL, bO, bP, bQ, bR int64
	_ = e8
	x = 0
	bS = m.G1
	if bS == 2 {
		goto o
	}
	e = l0
	q = l1
	aM = x
	aN = x
	y = x
	r = x
p:
	b3 = m.G1
	if b3 == 2 {
		goto q
	}
	d = x
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	c = aM
	H = aN
t:
	cc = m.G1
	if cc|H != 0 {
		goto u
	}
	n = q >> 1
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ae = q
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	f = ae
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	L = y
F:
	dz = m.G1
	a8 = 0
	if L&base.B2i32(dz == a8) == a8 {
		goto G
	}
	ba = e
H:
	dD = m.G1
	if dD == 0 {
		goto I
	}
	N = ba
	p = L
J:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	an = N
L:
	d8 = m.G1
	if d8 != 0 {
		goto M
	}
	ao = base.B2i32(0 <= an)
N:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	s = n
P:
	bf = ao
	z = f
	bg = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = m.G1
	if ea == 0 {
		goto R
	}
	A = bf
	t = bg
S:
	eb = m.G1
	if eb == 0 {
		goto T
	}
	P = z
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
W:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	bm = A
	B = P
Y:
	eL = m.G1
	if eL == 0 {
		goto Z
	}
	C = bm
aa:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
ae:
	bA = C
	V = B
af:
	fZ = m.G1
	if fZ != 0 {
		goto ag
	}
	W = c + 40
ah:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	aF = W
aj:
	gv = m.G1
	if gv == 0 {
		goto ak
	}
al:
	aG = p
e:
	gx = m.G1
	if gx == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = bX
	q = b2
	aM = bY
	aN = bZ
	y = b0
	r = b1
	goto p
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = l
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 24
	m.StepsLeft = b
	return 0
q:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	d = b9
	goto r
s:
	cb = m.G0
	aO = cb - 48
	m.G0 = aO
	c = aO
	H = base.B2i32(q&1 == 0)
	goto t
u:
	cd = m.G1
	aP = 0
	if base.B2i32(cd == aP)|base.B2i32(d == aP) != 0 {
		goto an
	}
	aQ = H
ao:
	n = aQ
	goto v
an:
	m.StepsLeft = b - 1
	ce = Fn4254(m, q)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = e
		h = q
		i = H
		j = y
		k = r
		l = 0
		goto a
	}
	aQ = ce
	goto ao
w:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	goto x
y:
	aR = 0
	ci = m.G1
	if ci == 2 {
		goto ap
	}
	o = e
aq:
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	ab = aR
as:
	cw = m.G1
	if cw != 0 {
		goto at
	}
	ac = base.B2i32(o == 0)
au:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto av
	}
	if ac != 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if aS&2048 != 0 {
		goto b
	}
	aT = base.B2i32(aS&16415 != 16389)
aw:
	if aT != 0 {
		goto ax
	}
	aU = 1
ay:
	ad = 0
	cz = m.G1
	if base.B2i32(cz == ad)|base.B2i32(ab == ad) != 0 {
		goto az
	}
	aV = ad
aA:
	if aV != 0 {
		goto aB
	}
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
b:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ab == 1) != 0 {
		goto aE
	}
aF:
	cE = m.G1
	if cE == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cP = m.G1
	if cP == a0 {
		g = e
		h = q
		i = n
		j = y
		k = r
		l = a0
		goto a
	}
	ae = aZ
	goto z
ap:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	o = co
	goto aq
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aX
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aY
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = o
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aY
	aZ = 0
	goto f
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ab = cv
	goto as
at:
	ac = aR
	goto au
av:
	aT = ac
	goto aw
ax:
	aU = cx
	goto ay
az:
	aV = aU
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5918(m, o)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aX = 0
		goto g
	}
	goto aC
aD:
	aZ = o
	goto f
aE:
	m.StepsLeft = b - 1
	Fn2455(m, o)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cD = m.G1
	if cD == aW {
		aX = aW
		goto g
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cR = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	f = cR
	goto B
C:
	a1 = 0
	cT = m.G1
	if cT == 2 {
		goto aH
	}
	I = f
aI:
	c0 = m.G1
	if c0 == 2 {
		goto aJ
	}
	J = a1
aK:
	c7 = m.G1
	if c7 != 0 {
		goto aL
	}
	a2 = base.B2i32(I == 0)
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
	K = I
aO:
	db = m.G1
	a4 = 0
	if base.B2i32(db == a4)|base.B2i32(J == a4) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd == 0 {
		goto aR
	}
	af = K
aS:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(J == 1) != 0 {
		goto aT
	}
aU:
	dg = m.G1
	if dg == 0 {
		goto aV
	}
	ag = af
aW:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(J == 2) != 0 {
		goto aX
	}
aY:
	dk = m.G1
	if dk == 0 {
		goto aZ
	}
h:
	dv = m.G1
	if dv == 1 {
		g = e
		h = f
		i = n
		j = y
		k = r
		l = 2
		goto a
	}
	goto D
aH:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	I = cZ
	goto aI
c:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ai
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + a7
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ah
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + a7
	goto h
aJ:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	J = c6
	goto aK
aL:
	a2 = a1
	goto aM
aN:
	if a2 != 0 {
		da = *(*int32)(unsafe.Add(a, _consts[49]))
		K = da
		goto aO
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	c9 = base.B2i32(a3 < 0)
	if a3 < 0 {
		af = c9
		goto aS
	}
	goto h
aP:
	a5 = 0
	m.StepsLeft = b - 1
	Fn2345(m, K, 16834645, a5)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ah = K
		ai = a5
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	df = m.G1
	if df == a6 {
		ah = af
		ai = a6
		goto c
	}
	goto aU
aV:
	dh = *(*int32)(unsafe.Add(a, _consts[49]))
	ag = dh
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ah = ag
		ai = 2
		goto c
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dx = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dx
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	L = base.B2i32(dy&2 == 0)
	goto F
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(d == 3) != 0 {
		goto a0
	}
	a9 = e
a1:
	ba = a9
	goto H
a0:
	m.StepsLeft = b - 1
	dB = Fn3383(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = e
		h = f
		i = n
		j = L
		k = r
		l = 3
		goto a
	}
	a9 = dB
	goto a1
I:
	N = c + 40
	p = 1
	goto J
K:
	dF = m.G1
	if dF == 2 {
		goto a2
	}
	O = f
	ak = 1827
	al = N
a3:
	dN = m.G1
	dO = m.G1
	if dO == 2 {
		goto a4
	}
	bb = 0
a5:
	if base.B2i32(dN == 0)|base.B2i32(bb == 0) != 0 {
		goto a6
	}
	bd = O
a7:
	dX = m.G1
	if dX == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		g = N
		h = f
		i = n
		j = p
		k = r
		l = 4
		goto a
	}
	an = be
	goto L
a2:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	dL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	O = dK
	ak = dL
	al = dM
	goto a3
a9:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bc
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(am))) = O
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	be = 0
	goto i
a4:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bb = dU
	goto a5
a6:
	bc = 0
	m.StepsLeft = b - 1
	dV = Fn6455(m, O, ak, al, bc)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a9
	}
	bd = dV
	goto a7
a8:
	be = bd
	goto i
M:
	ao = an
	goto N
O:
	if ao != 0 {
		aG = p
		goto e
	}
	s = n & 4
	goto P
R:
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	A = bh
	t = bh - 2
	goto S
T:
	switch t {
	case 0, 4:
		goto ba
	default:
	case 25:
		bA = A
		V = z
		goto af
	}
	ed = *(*int32)(unsafe.Add(a, uint32(z+24)))
	P = ed
	goto U
ba:
	ec = base.B2i32(s == 0)
	if s == 0 {
		bm = ec
		B = z
		goto Y
	}
	aG = 0
	goto e
V:
	ef = m.G1
	if ef == 2 {
		goto bb
	}
	Q = 16838696
	aq = A
	ar = P
bc:
	en = m.G1
	if en == 2 {
		goto bd
	}
	as = 0
be:
	eu = m.G1
	bi = 0
	if base.B2i32(eu == bi)|base.B2i32(as == bi) != 0 {
		goto bf
	}
	at = Q
bg:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(as == 1) != 0 {
		goto bh
	}
bi:
	ez = m.G1
	if ez == 0 {
		goto bj
	}
bk:
	eJ = m.G1
	if eJ == 1 {
		g = A
		h = P
		i = s
		j = p
		k = t
		l = 5
		goto a
	}
	goto W
bb:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ap)))
	el = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Q = ek
	aq = el
	ar = em
	goto bc
j:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bl
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bk
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	goto bk
bd:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	as = et
	goto be
bf:
	m.StepsLeft = b - 1
	ev = Fn2451(m, Q, aq, ar)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bk = Q
		bl = 0
		goto j
	}
	at = ev
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2474(m, at)
	a = m.M
	b = m.StepsLeft
	bj = 1
	ey = m.G1
	if ey == bj {
		bk = at
		bl = bj
		goto j
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bF = 100000
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF
	C = c + 8
	goto aa
ab:
	bn = 0
	aH = 0
	eN = m.G1
	if eN == 2 {
		goto bl
	}
	R = C
	bo = bn
	bH = aH
	aI = aH
	bI = aH
bm:
	eU = m.G1
	if eU == 2 {
		goto bn
	}
	av = bn
bo:
	e1 = m.G1
	if e1 == 0 {
		goto bp
	}
	aw = R
	E = bo
	G = bH
	Z = bI
bq:
	e4 = m.G1
	bq = 0
	if base.B2i32(e4 == bq)|base.B2i32(av == bq) != 0 {
		goto br
	}
	aa = aI
bs:
	e6 = m.G1
	if e6 == 0 {
		goto bt
	}
	aL = G
	bO = Z
bu:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(av == 1) != 0 {
		goto bv
	}
bw:
	fa = m.G1
	if fa == 0 {
		goto bx
	}
k:
	fk = m.G1
	if fk == 1 {
		g = C
		h = B
		i = s
		j = p
		k = t
		l = 6
		goto a
	}
	goto ac
bl:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 32
	eR = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gH = *(*int64)(unsafe.Add(a, uint32(D)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(D)+16))
	gJ = *(*int64)(unsafe.Add(a, uint32(D)+24))
	R = eS
	bo = eT
	bH = gH
	aI = gJ
	bI = gI
	goto bm
l:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bs
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bQ
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 32
	goto k
bn:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	av = e0
	goto bo
bp:
	e2 = m.G0
	u = e2 - 48
	m.G0 = u
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = bp
	gK = *(*int64)(unsafe.Add(a, uint32(R)))
	Y = 0
	m.StepsLeft = b - 1
	Fn8222(m, u+16, gK, Y, 1000000000, Y)
	a = m.M
	b = m.StepsLeft
	gL = *(*int64)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = b - 1
	Fn8222(m, u, gL, Y, 1000, Y)
	a = m.M
	b = m.StepsLeft
	gM = *(*int64)(unsafe.Add(a, uint32(u)))
	gN = *(*int64)(unsafe.Add(a, uint32(u)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	aw = e3
	E = u
	G = gN
	Z = gM
	goto bq
br:
	m.StepsLeft = b - 1
	gO = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bP = G
		bQ = aI
		bR = Z
		bs = 0
		goto l
	}
	aa = gO
	goto bs
bt:
	aJ = G + Z
	if uint64(aJ) < uint64(G) {
		goto by
	}
	bJ = aJ
bz:
	bK = aa + bJ
	aK = -1
	if uint64(bK) < uint64(aa) {
		goto bA
	}
	bL = bK
bB:
	gP = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if gP != 0 {
		goto bC
	}
	bM = bL
bD:
	gQ = *(*int64)(unsafe.Add(a, uint32(E)+24))
	if gQ != 0 {
		goto bE
	}
	bN = bM
bF:
	aL = bN
	bO = aJ
	goto bu
by:
	bJ = -1
	goto bz
bA:
	bL = aK
	goto bB
bC:
	bM = aK
	goto bD
bE:
	bN = aK
	goto bF
bv:
	m.StepsLeft = b - 1
	e8 = Fn6439(m, aw, aL, 2)
	a = m.M
	b = m.StepsLeft
	br = 1
	e9 = m.G1
	if e9 == br {
		bP = aL
		bQ = aa
		bR = bO
		bs = br
		goto l
	}
	goto bw
bx:
	m.G0 = E + 48
	goto k
ad:
	bt = 0
	fm = m.G1
	if fm == 2 {
		goto bG
	}
	S = B
bH:
	ft = m.G1
	if ft == 2 {
		goto bI
	}
	T = bt
bJ:
	fA = m.G1
	if fA != 0 {
		goto bK
	}
	bu = base.B2i32(S == 0)
bL:
	fB = m.G1
	if fB == 0 {
		goto bM
	}
	U = S
bN:
	fE = m.G1
	bw = 0
	if base.B2i32(fE == bw)|base.B2i32(T == bw) != 0 {
		goto bO
	}
bP:
	fG = m.G1
	if fG == 0 {
		goto bQ
	}
	ax = U
bR:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(T == 1) != 0 {
		goto bS
	}
bT:
	fJ = m.G1
	if fJ == 0 {
		goto bU
	}
	ay = ax
bV:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(T == 2) != 0 {
		goto bW
	}
bX:
	fN = m.G1
	if fN == 0 {
		goto bY
	}
m:
	fY = m.G1
	if fY == 1 {
		g = C
		h = B
		i = s
		j = p
		k = t
		l = 7
		goto a
	}
	goto ae
bG:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	S = fs
	goto bH
d:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aA
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + bz
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = az
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + bz
	goto m
bI:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	T = fz
	goto bJ
bK:
	bu = bt
	goto bL
bM:
	if bu != 0 {
		fD = *(*int32)(unsafe.Add(a, _consts[49]))
		U = fD
		goto bN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S+8)))
	fC = base.B2i32(bv < 0)
	if bv < 0 {
		ax = fC
		goto bR
	}
	goto m
bO:
	bx = 0
	m.StepsLeft = b - 1
	Fn2345(m, U, 16834645, bx)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		az = U
		aA = bx
		goto d
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	by = 1
	fI = m.G1
	if fI == by {
		az = ax
		aA = by
		goto d
	}
	goto bT
bU:
	fK = *(*int32)(unsafe.Add(a, _consts[49]))
	ay = fK
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		az = ay
		aA = 2
		goto d
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	W = bA
	goto ah
ai:
	f1 = m.G1
	if f1 == 2 {
		goto bZ
	}
	X = V
	aC = 1827
	aD = W
b0:
	f9 = m.G1
	ga = m.G1
	if ga == 2 {
		goto b1
	}
	bB = 0
b2:
	if base.B2i32(f9 == 0)|base.B2i32(bB == 0) != 0 {
		goto b3
	}
	bD = X
b4:
	gj = m.G1
	if gj == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gu = m.G1
	if gu == 1 {
		g = W
		h = V
		i = s
		j = p
		k = t
		l = 8
		goto a
	}
	aF = bE
	goto aj
bZ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 12
	f5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	f7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	X = f6
	aC = f7
	aD = f8
	goto b0
b6:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bC
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = X
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	bE = 0
	goto n
b1:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bB = gg
	goto b2
b3:
	bC = 0
	m.StepsLeft = b - 1
	gh = Fn6455(m, X, aC, aD, bC)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto b6
	}
	bD = gh
	goto b4
b5:
	bE = bD
	goto n
ak:
	gw = base.B2i32(aF < 0)
	if aF < 0 {
		bf = gw
		z = V
		bg = t
		goto Q
	}
	goto al
am:
	m.G0 = c + 48
	m.StepsLeft = b
	return aG
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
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
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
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
	R = *(*int32)(unsafe.Add(a, _consts[0]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a1 == 0 {
		goto U
	}
	goto N
O:
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = a3 + 616
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a4 != 0 {
		aj = ai
		goto R
	}
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bc = Fn2956(m, j, e, b)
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
	Fn2957(m, j, e, b, E)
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
	bn = Fn8183(m, b, H, G, 4, 1840)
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
	W = 16823772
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3467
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
	bV = Fn5797(m, Y, W, J)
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
	cd = Fn2956(m, j, s, b)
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
	Fn2957(m, j, s, b, ac)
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
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, az, aA, aB, aC, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, d, g, z, o, af, p, q, h, r, i, aN, aO, aP, aQ, aR int32
	var aS, aT, s, aU, j, aV, aW, ag, ah, Y, A, B, aX, t, ai, Z int32
	var aa, ab, aY, aj, aZ, a0, ak, ac, a1, al, a2, C, am, a3, an, a4 int32
	var D, ad, ae, E, a5, a6, ao, a7, k, a8, ap, aq, ar, u, F, v int32
	var as, at, l, a9, au, ba, bb, av, n, aw, w, bc, bd, x, y, be int32
	var ax, bf, bg, bh, G, bi, bj, H, bk, I, J, K, L, N, O, P int32
	var bl, bm, bn, Q, R, S, T, U, V, W, X, bo, bp, bq, br, bs int32
	var bt, e, bu, bv, bw int32
	f = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	d = l0
	g = l1
	z = l2
	o = l3
	af = f
	p = f
	q = f
	h = f
	r = f
	i = f
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	s = f
j:
	aU = m.G1
	if aU != 0 {
		goto k
	}
	j = base.B2i32(d == 0)
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	Y = j
	A = p
	B = q
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	aa = Y
	ab = r
p:
	aY = m.G1
	aj = 0
	if base.B2i32(aY == aj)|base.B2i32(s == aj) != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	ak = aa
	ac = ab
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	D = g
	ad = ak
	ae = A
	E = B
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	k = h
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	aq = D
	ar = E
	u = ac
	F = i
z:
	v = aq
	as = ad
	at = ae
	l = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	x = as
	y = at
C:
	be = m.G1
	if y != 0 {
		goto D
	}
	ax = 1
E:
	if ax == 0 {
		H = x
		goto d
	}
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(s == 2) != 0 {
		goto F
	}
	G = x
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	H = G
d:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	I = v
	J = H
	K = y
	L = l
	N = k
	O = u
	P = F
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(s == 3) != 0 {
		goto J
	}
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 40
	aC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aD
	g = aM
	z = aE
	o = aF
	af = aG
	p = aH
	q = aI
	h = aK
	r = aJ
	i = aL
	goto h
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = X
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 40
	m.StepsLeft = b
	return 0
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	s = aT
	goto j
k:
	j = af
	goto l
m:
	if j != 0 {
		I = g
		J = j
		K = p
		L = q
		N = h
		O = r
		P = i
		goto c
	}
	if d&3 != 0 {
		I = g
		J = j
		K = p
		L = q
		N = h
		O = r
		P = i
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&31 != 12 {
		I = g
		J = j
		K = p
		L = q
		N = h
		O = r
		P = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	Y = ah
	A = ah
	B = ag
	goto n
o:
	t = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = base.B2i32(t == 17891756)
	if t == 17891756 {
		ak = t
		ac = ai
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if Z != 0 {
		t = Z
		goto M
	}
	aa = Z
	ab = ai
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, A, 17891756)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = g
		R = aa
		S = A
		T = B
		U = h
		V = ab
		W = i
		X = 0
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = d + 20
	if B&1 == 0 {
		goto N
	}
	C = al
O:
	am = *(*int32)(unsafe.Add(a, uint32(C+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am+20)))
	an = base.B2i32(a3 != z)
	if an == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = a4
	ad = C
	ae = an
	E = am
	goto v
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	C = a2
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o+4))) = g
	m.StepsLeft = b
	return 1
w:
	m.StepsLeft = b - 1
	a6 = Fn3319(m, D, E)
	a = m.M
	b = m.StepsLeft
	ao = 1
	a7 = m.G1
	if a7 == ao {
		Q = D
		R = ad
		S = ae
		T = E
		U = h
		V = ac
		W = i
		X = ao
		goto b
	}
	k = a6
	goto x
y:
	ap = 0
	aq = ap
	ar = ap
	u = k + 12
	F = k + 20
	goto z
B:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au&8192 == 0 {
		goto Q
	}
	if uint32(l) < uint32(int32(uint32(au)>>15)&127) {
		av = u
		goto e
	}
	m.StepsLeft = b
	return 0
a:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, _consts[52]))
	x = n
	y = base.B2i32(bc != bd)
	goto C
f:
	switch n {
	case 0:
		w = 18652948
		goto a
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if n&1 != 0 {
		goto T
	}
	aw = 18654428
U:
	w = aw
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(av+v)))
	if n == 0 {
		goto f
	}
	if n&3 != 0 {
		goto f
	}
	w = n + 4
	goto a
V:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	av = bb
	goto e
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if l < ba {
		goto V
	}
	m.StepsLeft = b
	return 0
S:
	w = 18652944
	goto a
R:
	w = 18652940
	goto a
T:
	aw = 18652876
	goto U
D:
	ax = be
	goto E
F:
	m.StepsLeft = b - 1
	bg = Fn3318(m, x, d, z, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = v
		R = x
		S = y
		T = l
		U = k
		V = u
		W = F
		X = 2
		goto b
	}
	G = bg
	goto G
H:
	bj = base.B2i32(G == 0)
	if G == 0 {
		H = bj
		goto d
	}
	m.StepsLeft = b
	return 1
I:
	v = v + 4
	as = H
	at = y
	l = l + 1
	goto A
J:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16866328)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		Q = I
		R = J
		S = K
		T = L
		U = N
		V = O
		W = P
		X = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aU, aV, aW, aX, aY, x, aZ, a0, a1, a2, j, ao, P, Q, a3 int32
	var a4, a5, a6, a7, a8, a9, c, ba, R, bb, ap, bc, bd, y, be, aq int32
	var S, bf, bg, T, bh, q, ar, bi, as, z, n, bj, at, i, bk, au int32
	var U, V, d, A, r, bl, av, bm, aw, bn, bo, bp, o, bq, ax, k int32
	var B, ay, az, br, bs, bt, C, bu, bv, aA, s, bw, aB, bx, aC, aD int32
	var by, aE, bz, bA, aF, W, X, bB, bC, D, bD, bE, bF, p, t, u int32
	var bG, bH, bI, aG, Y, Z, bJ, bK, E, bL, bM, bN, aa, F, G, bO int32
	var ab, bP, bQ, bR, bS, bT, aH, bU, bV, aI, aJ, bW, bX, bY, bZ, b0 int32
	var b1, b2, aK, b3, b4, ac, aL, ad, ae, b5, aM, b6, b7, b8, b9, ca int32
	var cb, cc, cd, aN, ce, cf, cg, ch, ci, cj, H, ck, cl, cm, aO, af int32
	var aP, cn, ag, co, cp, cq, cr, cs, ah, ct, cu, cv, l, aQ, aR, cw int32
	var cx, cy, cz, cA, cB, cC, I, cD, cE, cF, J, v, cG, aS, cH, cI int32
	var w, cJ, K, cK, cL, cM, L, cN, cO, aT, cP, ai, cQ, cR, cS, aj int32
	var ak, al, am, cT, cU, cV, cW, cX, cY, an, cZ, c0, c1, c2, c3, e int32
	var f, g, h, c4, c5, c6, c7, c8, c9, N, da, db, dc int32
	_ = cO
	O = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	j = l0
	ao = l1
	P = O
	Q = O
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	c = O
j:
	ba = m.G1
	if ba != 0 {
		goto k
	}
	R = base.B2i32(j == 0)
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	y = R
n:
	be = m.G1
	aq = 0
	if base.B2i32(be == aq)|base.B2i32(c == aq) != 0 {
		goto o
	}
	T = j
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	q = T
	ar = y
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	z = ar
	n = P
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	d = q
	A = z
	r = n
v:
	bl = m.G1
	if A != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
z:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if o == 0 {
		aG = d
		Y = o
		Z = r
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bq < 0 {
		aa = d
		F = o
		G = r
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o+12)))
	k = o
	B = ax
	ay = base.B2i32(ax&2 == 0)
D:
	if ay != 0 {
		goto E
	}
	az = 1
F:
	if az != 0 {
		goto G
	}
	s = B
H:
	bw = m.G1
	aB = 1
	bx = m.G1
	if bx != 0 {
		goto I
	}
	aC = base.B2i32(s&aB == 0)
J:
	if aC != 0 {
		goto K
	}
	aD = aB
L:
	if aD != 0 {
		goto M
	}
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	aF = d
	W = k
	X = s
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	D = aF
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(c == 4) != 0 {
		goto S
	}
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	p = D
	t = W
	u = X
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	aG = p
	Y = t
	Z = u
B:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	E = aG
Z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	aa = E
	F = Y
	G = Z
C:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 7) != 0 {
		goto ad
	}
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	H = aa
ag:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	aO = H
	af = F
	aP = G
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(c == 9) != 0 {
		goto al
	}
am:
	c3 = m.G1
	if c3 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = aZ
	ao = a2
	P = a0
	Q = a1
	goto h
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = h
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = Q
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	m.StepsLeft = b
	return 0
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = a9
	goto j
k:
	R = ao
	goto l
m:
	if R != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = base.B2i32(ap&31 == 11)
	if ap&31 == 11 {
		q = j
		ar = bc
		goto r
	}
d:
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	y = bd
	goto n
o:
	S = 0
	m.StepsLeft = b - 1
	bf = Fn6978(m, j, y, S, S)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		e = j
		f = y
		g = P
		h = S
		goto a
	}
	T = bf
	goto p
q:
	m.StepsLeft = b
	return T
s:
	as = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = as
	n = base.B2i32(as == 0)
	goto t
u:
	if n != 0 {
		aF = q
		W = z
		X = n
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	if at != 0 {
		goto ao
	}
	i = q
ap:
	bk = base.B2i32(i == 0)
	if i == 0 {
		p = i
		t = bk
		u = n
		goto b
	}
	au = i & 3
	if au != 0 {
		p = i
		t = au
		u = n
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = U & 2048
	if V != 0 {
		p = i
		t = U
		u = V
		goto b
	}
	d = i
	A = base.B2i32(U&16415 != 16389)
	r = V
	goto v
ao:
	i = at
	goto ap
w:
	av = bl
	goto x
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(c == 1) != 0 {
		goto aq
	}
ar:
	goto z
aq:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bn = m.G1
	if bn == aw {
		e = d
		f = A
		g = r
		h = aw
		goto a
	}
	goto ar
A:
	k = A
	B = r
	ay = Q
	goto D
E:
	az = bo
	goto F
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(c == 2) != 0 {
		goto as
	}
	C = B
at:
	bu = m.G1
	if bu != 0 {
		goto au
	}
	if C < 0 {
		aO = d
		af = k
		aP = C
		goto ak
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aA = bv
av:
	s = aA
	goto H
as:
	m.StepsLeft = b - 1
	bs = Fn3369(m, k)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		e = d
		f = k
		g = B
		h = 2
		goto a
	}
	C = bs
	goto at
au:
	aA = C
	goto av
I:
	aC = s
	goto J
K:
	aD = bw
	goto L
M:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(c == 3) != 0 {
		goto aw
	}
ax:
	goto N
aw:
	aE = 1
	m.StepsLeft = b - 1
	Fn3374(m, k, aE)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == aE {
		e = d
		f = k
		g = s
		h = 3
		goto a
	}
	goto ax
O:
	m.StepsLeft = b
	return d
Q:
	bC = *(*int32)(unsafe.Add(a, _consts[49]))
	D = bC
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		e = D
		f = W
		g = X
		h = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn2455(m, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		e = p
		f = t
		g = u
		h = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bK = *(*int32)(unsafe.Add(a, _consts[49]))
	E = bK
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		e = E
		f = Y
		g = Z
		h = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ab = 0
	bP = m.G1
	if bP == 2 {
		goto ay
	}
	aI = ab
	aJ = ab
az:
	bW = m.G1
	if bW == 2 {
		goto aA
	}
	aK = ab
aB:
	b3 = m.G1
	if b3 == 0 {
		goto aC
	}
	ad = aI
	ae = aJ
aD:
	b5 = m.G1
	aM = 0
	if base.B2i32(b5 == aM)|base.B2i32(aK == aM) != 0 {
		goto aE
	}
aF:
	b7 = m.G1
	if b7 == 0 {
		goto aG
	}
e:
	ch = m.G1
	if ch == 1 {
		e = aa
		f = F
		g = G
		h = 7
		goto a
	}
	goto ae
ay:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bV
	aJ = bU
	goto az
aH:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ae
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ad
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	goto e
aA:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aK = b2
	goto aB
aC:
	b4 = m.G0
	ac = b4 - 16
	m.G0 = ac
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aL
	ad = aL
	ae = ac
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn6440(m, ad)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aH
	}
	goto aF
aG:
	m.G0 = ae + 16
	goto e
af:
	cj = *(*int32)(unsafe.Add(a, _consts[49]))
	H = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, H, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		e = H
		f = F
		g = G
		h = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ag = 0
	co = m.G1
	if co == 2 {
		goto aI
	}
	l = af
	aQ = ag
	aR = ag
aJ:
	cw = m.G1
	if cw == 2 {
		goto aK
	}
	I = ag
aL:
	cD = m.G1
	if cD == 0 {
		goto aM
	}
	J = aQ
	v = aR
aN:
	cG = m.G1
	aS = 0
	if base.B2i32(cG == aS)|base.B2i32(I == aS) != 0 {
		goto aO
	}
	w = J
aP:
	cJ = m.G1
	if cJ != 0 {
		goto aQ
	}
	K = base.B2i32(v != 64)
aR:
	cK = m.G1
	if cK == 0 {
		goto aS
	}
	L = l
aT:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(I == 1) != 0 {
		goto aU
	}
aV:
	ai = L
f:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(I == 2) != 0 {
		goto aW
	}
aX:
	cS = m.G1
	if cS == 0 {
		goto aY
	}
aZ:
	c2 = m.G1
	if c2 == 1 {
		e = aO
		f = af
		g = aP
		h = 9
		goto a
	}
	goto am
aI:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	l = ct
	aQ = cv
	aR = cu
	goto aJ
c:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = am
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	goto aZ
aK:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	I = cC
	goto aL
aM:
	cE = *(*int32)(unsafe.Add(a, _consts[50]))
	cF = *(*int32)(unsafe.Add(a, uint32(l+24)))
	J = cF
	v = cE
	goto aN
aO:
	m.StepsLeft = b - 1
	cH = Fn2451(m, 16852249, v, J)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aj = l
		ak = J
		al = v
		am = 0
		goto c
	}
	w = cH
	goto aP
aQ:
	K = v
	goto aR
aS:
	if K != 0 {
		ai = l
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cL&131072 == 0 {
		ai = l
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, _consts[54]))
	L = cM
	goto aT
aU:
	m.StepsLeft = b - 1
	cO = Fn6853(m, w, L, 27)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cP = m.G1
	if cP == aT {
		aj = L
		ak = w
		al = K
		am = aT
		goto c
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2474(m, w)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aj = ai
		ak = w
		al = K
		am = 2
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bt, bu, bv, bw, bx, s, by, bz, bA, bB, bC, bD, y, c, d int32
	var aN, Y, I, bE, bF, bG, bH, bI, bJ, bK, e, bL, Z, bM, aO, bN int32
	var bO, bP, aP, aa, aQ, bQ, bR, J, K, bS, aR, L, bT, bU, bV, bW int32
	var bX, n, bY, bZ, b0, b1, b2, b3, b4, b5, ab, ac, ad, ae, af, aS int32
	var aT, aU, b6, b7, b8, b9, ca, cb, cc, aV, cd, ce, ag, ah, cf, cg int32
	var aW, N, ai, aj, ak, ch, aX, ci, cj, aY, ck, cl, cm, cn, co, cp int32
	var cq, o, cr, cs, ct, aZ, cu, al, cv, p, a0, am, cw, O, cx, a1 int32
	var cy, cz, a2, an, a3, cA, cB, z, A, P, cC, cD, ao, cE, cF, cG int32
	var cH, cI, a4, cJ, cK, t, a5, cL, cM, cN, cO, cP, cQ, cR, ap, cS int32
	var a6, Q, a7, cT, R, cU, a8, cV, cW, aq, cX, B, a9, cY, cZ, ar int32
	var c0, c1, ba, c2, bb, c3, bc, bd, be, c4, c5, c6, c7, c8, c9, bf int32
	var da, db, dc, as, bg, dd, S, de, bh, u, f, df, T, dg, U, bi int32
	var at, dh, V, q, v, r, di, bj, dj, dk, dl, C, dm, W, dn, do int32
	var dp, w, D, E, F, G, dq, bk, dr, ds, au, av, aw, ax, ay, dt int32
	var du, dv, bl, az, aA, aB, aC, dw, dx, X, dy, dz, dA, aD, aE, aF int32
	var aG, aH, dB, aI, dC, dD, dE, dF, dG, bm, dH, dI, bn, bo, dJ, dK int32
	var dL, dM, dN, dO, dP, bp, dQ, dR, aJ, bq, aK, aL, dS, br, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, bs, d1, d2, d3, d4, d5, d6, aM, d7, d8 int32
	var d9, g, h, i, j, k, l, ea, eb, ec, ed, ee, ef, x, eg, eh int32
	var ei int32
	H = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	y = l0
	c = l1
	d = l2
	aN = H
	Y = H
	I = H
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	e = H
l:
	bL = m.G1
	if bL != 0 {
		goto m
	}
	Z = base.B2i32(d == 0)
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	J = Z
	K = Y
p:
	bS = m.G1
	aR = 0
	if base.B2i32(bS == aR)|base.B2i32(e == aR) != 0 {
		goto q
	}
	al = y
r:
	cv = m.G1
	if cv == 0 {
		goto s
	}
	p = al
	a0 = J
	am = K
t:
	cw = m.G1
	if cw != 0 {
		goto u
	}
	O = base.B2i32(p <= 0)
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	z = O
	A = am
	P = I
x:
	cC = m.G1
	if cC|P == 0 {
		goto y
	}
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	S = P
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	u = p
	f = S
d:
	df = m.G1
	if df == 0 {
		goto C
	}
	V = u
	q = c
	v = z
	r = A
D:
	di = m.G1
	if V != 0 {
		goto E
	}
	bj = 1
F:
	if bj != 0 {
		goto G
	}
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	W = V
J:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	w = W
	D = q
	E = v
	F = r
	G = f
b:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	ds = m.G1
	if ds == 0 {
		goto P
	}
	au = w
	av = D
	aw = E
	ax = F
	ay = G
Q:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	dv = m.G1
	if dv == 0 {
		goto T
	}
	bl = au
	az = av
	aA = aw
	aB = ax
	aC = ay
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	X = bl
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aD = X
	aE = az
	aF = aA
	aG = aB
	aH = aC
aa:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	d5 = m.G1
	if d5 == 0 {
		goto ad
	}
	aM = aD
ae:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	d9 = m.G1
	if d9 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = by
	c = bD
	d = bz
	aN = bA
	Y = bB
	I = bC
	goto j
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = l
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = k
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	m.StepsLeft = b
	return 0
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto l
m:
	Z = aN
	goto n
o:
	if Z != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = base.B2i32(aO&31 == 11)
	if aO&31 == 11 {
		p = y
		a0 = bN
		am = Y
		goto t
	}
e:
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
	bP = m.G0
	aP = 16
	aa = bP - aP
	m.G0 = aa
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aQ
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bR = Fn6940(m, bQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aP
	J = bO
	K = base.B2i32(bR != 0)
	goto p
q:
	L = 0
	bT = m.G1
	if bT == 2 {
		goto ai
	}
	ab = d
	ac = J
	ad = y
	ae = c
	af = K
	aS = L
	aT = L
	aU = L
aj:
	b6 = m.G1
	if b6 == 2 {
		goto ak
	}
	aV = L
al:
	cd = m.G1
	if cd == 0 {
		goto am
	}
	N = af
	ai = aS
	aj = aT
	ak = aU
an:
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(aV == aX) != 0 {
		goto ao
	}
	aY = N
ap:
	ck = m.G1
	if ck == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = m.G1
	if cu == 1 {
		g = y
		h = c
		i = J
		j = K
		k = I
		l = 0
		goto a
	}
	al = aZ
	goto r
ai:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 32
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ab = bY
	ac = bZ
	ad = b0
	ae = b1
	af = b2
	aS = b5
	aT = b3
	aU = b4
	goto aj
ar:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ai
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 32
	aZ = 0
	goto f
ak:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aV = cc
	goto al
am:
	ce = m.G0
	ag = ce - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	cf = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	if af != 0 {
		goto as
	}
	aW = 1
at:
	N = aW
	ai = cg
	aj = ag
	ak = ah
	goto an
as:
	aW = 4
	goto at
ao:
	m.StepsLeft = b - 1
	ci = Fn7121(m, ak, ab, ac, ad, ae, N, ai)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ar
	}
	aY = ci
	goto ap
aq:
	m.G0 = aj + 16
	aZ = aY
	goto f
s:
	m.StepsLeft = b
	return al
u:
	O = a0
	goto v
w:
	if O != 0 {
		w = p
		D = c
		E = O
		F = am
		G = I
		goto b
	}
	a1 = 2
	cy = *(*int32)(unsafe.Add(a, uint32(p<<(uint(a1)%32)+c-4)))
	cz = m.G0
	a2 = 16
	an = cz - a2
	m.G0 = an
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a3
	cA = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	cB = Fn6940(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = an + a2
	z = cy
	A = a1
	P = cB
	goto x
y:
	u = p
	f = 2
	goto d
z:
	ao = 0
	cE = m.G1
	if cE == 2 {
		goto au
	}
	t = z
	a5 = ao
av:
	cL = m.G1
	if cL == 2 {
		goto aw
	}
	ap = ao
ax:
	cS = m.G1
	if cS == 0 {
		goto ay
	}
	Q = a5
	a7 = ao
az:
	cT = m.G1
	if cT == 0 {
		goto aA
	}
	R = Q
aB:
	cU = m.G1
	a8 = 0
	if base.B2i32(cU == a8)|base.B2i32(ap == a8) != 0 {
		goto aC
	}
	aq = t
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	B = aq
	a9 = R
aF:
	cY = m.G1
	if cY == 0 {
		goto aG
	}
	ar = a9
aH:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ap == 1) != 0 {
		goto aI
	}
	bb = B
aJ:
	c3 = m.G1
	if c3 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = 1
	dd = m.G1
	if dd == bg {
		g = p
		h = c
		i = z
		j = A
		k = P
		l = bg
		goto a
	}
	S = as
	goto A
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	cK = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	t = cJ
	a5 = cK
	goto av
g:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = be
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bc
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	as = 0
	goto c
aw:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ap = cR
	goto ax
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = a6
	a7 = a6 & 32768
	goto az
aA:
	if a7 != 0 {
		B = t
		a9 = Q
		goto aF
	}
	R = int32(uint32(Q)>>16) & 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cV = Fn3097(m, t, R)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		bc = t
		bd = R
		be = 0
		goto g
	}
	aq = cV
	goto aD
aE:
	as = aq
	goto c
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ar = cZ
	goto aH
aI:
	m.StepsLeft = b - 1
	c1 = Fn3097(m, B, ar)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c2 = m.G1
	if c2 == ba {
		bc = B
		bd = ar
		be = ba
		goto g
	}
	bb = c1
	goto aJ
aK:
	as = bb
	goto c
B:
	bh = p - 1
	if bh != 0 {
		u = bh
		f = S
		goto d
	}
	w = 0
	D = c
	E = z
	F = A
	G = S
	goto b
C:
	T = 1
	if 2 <= uint32(u) {
		goto aL
	}
	U = A
	bi = T
aM:
	if bi != u {
		w = u
		D = c
		E = T
		F = U
		G = f
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&2048 != 0 {
		au = at
		av = c
		aw = T
		ax = U
		ay = f
		goto Q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	V = base.B2i32(at&16415 != 16389)
	q = dh
	v = T
	r = U
	goto D
aL:
	dg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = dg
	bi = 2
	goto aM
E:
	bj = di
	goto F
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto aN
	}
aO:
	goto H
aN:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = V
		h = q
		i = v
		j = r
		k = f
		l = 2
		goto a
	}
	goto aO
I:
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if C == 0 {
		bl = C
		az = q
		aA = v
		aB = r
		aC = f
		goto U
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dm < 0 {
		aD = C
		aE = q
		aF = v
		aG = r
		aH = f
		goto aa
	}
	W = C
	goto J
K:
	m.StepsLeft = b - 1
	Fn3452(m, W, q, r, f)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = W
		h = q
		i = v
		j = r
		k = f
		l = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return d
N:
	bk = 1
	m.StepsLeft = b - 1
	Fn6954(m, w, bk, 2)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bk {
		g = w
		h = D
		i = E
		j = F
		k = G
		l = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = au
		h = av
		i = aw
		j = ax
		k = ay
		l = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dx = *(*int32)(unsafe.Add(a, _consts[49]))
	X = dx
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = X
		h = az
		i = aA
		j = aB
		k = aC
		l = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aI = 0
	dC = m.G1
	if dC == 2 {
		goto aP
	}
	bn = aI
	bo = aI
aQ:
	dJ = m.G1
	if dJ == 2 {
		goto aR
	}
	bp = aI
aS:
	dQ = m.G1
	if dQ == 0 {
		goto aT
	}
	aK = bn
	aL = bo
aU:
	dS = m.G1
	br = 0
	if base.B2i32(dS == br)|base.B2i32(bp == br) != 0 {
		goto aV
	}
aW:
	dU = m.G1
	if dU == 0 {
		goto aX
	}
h:
	d4 = m.G1
	if d4 == 1 {
		g = aD
		h = aE
		i = aF
		j = aG
		k = aH
		l = 7
		goto a
	}
	goto ac
aP:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bm)))
	dI = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = dI
	bo = dH
	goto aQ
aY:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aL
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aK
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	goto h
aR:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bp = dP
	goto aS
aT:
	dR = m.G0
	aJ = dR - 16
	m.G0 = aJ
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bq
	aK = bq
	aL = aJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn6440(m, aK)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aY
	}
	goto aW
aX:
	m.G0 = aL + 16
	goto h
ad:
	d6 = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = d6
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, aM, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = aM
		h = aE
		i = aF
		j = aG
		k = aH
		l = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3529(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = base.B2i32(q != aa)
	if q != aa {
		S = e
		az = ab
		goto ag
	}
	ac = ab
	goto an
v:
	m.StepsLeft = b - 1
	a0 = Fn3627(m, n)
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
	bn = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	F = Fn1438(m, bn, E)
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
	Fn2365(m, 16792454, o)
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
	Fn2455(m, j)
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
	bH = *(*int32)(unsafe.Add(a, _consts[49]))
	u = bH
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16834645, 0)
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
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = au
	O = au
	P = N
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn6440(m, O)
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
	cg = *(*int32)(unsafe.Add(a, _consts[49]))
	w = cg
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, w, 17892304, 0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[10]))
	x = cl
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16866542, 0)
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
	cq = *(*int32)(unsafe.Add(a, _consts[10]))
	y = cq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16793274, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[10]))
	T = cx
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16780477, l)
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
func Fn3752(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var z, ag, ah, ai, aj, A, j, ak, x, a1, a2, a3, a4, a5, a6, a7 int32
	var h, a8, a9, G, ba, bb, bc, H, B, c, k, l, I, bd, al, be int32
	var bf, J, bg, am, d, K, bh, bi, an, ao, ap, aq, V, W, X, Y int32
	var bj, ar, bk, bl, Z, L, bm, bn, bo, aa, bp, as, at, au, bq, br int32
	var av, ab, i, ac, bs, bt, N, O, P, Q, n, bu, bv, bw, aw, ad int32
	var ax, bx, by, C, ay, az, D, ae, bz, bA, o, R, bB, bC, bD, E int32
	var bE, F, bF, bG, aA, bH, bI, bJ, bK, bL, aB, bM, bN, S, aC, bO int32
	var bP, bQ, bR, bS, bT, bU, aD, bV, bW, T, bX, aE, af, bY, bZ, y int32
	var b0, aF, b1, aG, b2, b3, b4, b5, b6, b7, aH, b8, b9, ca, aI, cb int32
	var aJ, aK, U, cc, cd, ce, cf, aL, cg, aM, ch, p, q, r, s, t int32
	var u, v, w, ci, cj, ck, cl, cm, cn, g, co, cp, cq int32
	e = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	z = l0
	ag = e
	ah = e
	ai = e
	aj = e
	A = e
	j = e
	ak = e
	x = e
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	h = e
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	H = z
	B = ag
	c = ah
	k = ai
	l = aj
	I = ak
k:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(h == al) != 0 {
		goto l
	}
m:
	bf = m.G1
	if bf != 0 {
		goto n
	}
	J = base.B2i32(l <= 0)
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	d = J
	K = B
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	X = K
	Y = j
s:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	bl = m.G1
	if bl == 0 {
		goto v
	}
	Z = X
	L = Y
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aa = Z
y:
	bp = m.G1
	if bp == 0 {
		ab = d
		i = aa
		ac = L
		goto b
	}
	as = d
	at = aa
	au = L
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	av = at
B:
	ab = as
	i = av
	ac = au
b:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	N = ab
	O = k
	P = l
	Q = A
	n = ac
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
	ad = N
	ax = P
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	C = Q
J:
	ay = ad
	az = O
	D = ax
	ae = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto L
	}
	o = ay
	R = az
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
	E = R
O:
	bE = m.G1
	if bE != 0 {
		goto P
	}
	F = base.B2i32(1073741823 < uint32(o))
Q:
	bF = m.G1
	if F|bF != 0 {
		goto R
	}
	aK = 1
	U = o<<(uint(aK)%32) | aK
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
U:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
	aL = U
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
c:
	ch = m.G1
	if ch == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = aS
	ag = a0
	ah = aT
	ai = aU
	aj = aV
	A = aW
	j = aX
	ak = aY
	x = aZ
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = w
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 36
	m.StepsLeft = b
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto i
j:
	a9 = m.G0
	G = a9 - 32
	m.G0 = G
	ba = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	H = G + 28
	B = G + 24
	c = G
	k = ba
	l = bb
	I = bc
	goto k
l:
	m.StepsLeft = b - 1
	Fn3678(m, I, H, B)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		p = H
		q = B
		r = k
		s = l
		t = A
		u = j
		v = x
		w = 0
		goto a
	}
	goto m
n:
	J = H
	goto o
p:
	if J != 0 {
		as = J
		at = B
		au = j
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	d = am
	K = base.B2i32(am&255 == 14)
	goto q
r:
	if K != 0 {
		Z = K
		L = j
		goto w
	}
	bi = base.B2i32(d == 0)
	if d == 0 {
		V = bi
		W = j
		goto d
	}
	an = d & 3
	if an != 0 {
		V = an
		W = j
		goto d
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = base.B2i32(ap&31 == 20)
	if ap&31 == 20 {
		ab = d
		i = ao
		ac = aq
		goto b
	}
	V = ao
	W = aq
d:
	X = V
	Y = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn2348(m, d, 20)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bk = m.G1
	if bk == ar {
		p = d
		q = X
		r = k
		s = l
		t = A
		u = Y
		v = x
		w = ar
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	bn = Fn6285(m, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		p = d
		q = Z
		r = k
		s = l
		t = A
		u = L
		v = x
		w = 2
		goto a
	}
	aa = bn
	goto y
A:
	br = *(*int32)(unsafe.Add(a, _consts[57]))
	av = br
	goto B
C:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = l - 1
	O = c + 20
	P = k + 4
	Q = c + 16
	n = bt
	goto D
E:
	m.StepsLeft = b - 1
	Fn3753(m, i, n, N, P, O, Q)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		p = N
		q = i
		r = O
		s = P
		t = Q
		u = n
		v = x
		w = 3
		goto a
	}
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = base.B2i32(aw == 0)
	ax = aw
	goto H
I:
	if ad != 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = by
	goto J
L:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bA
	R = c + 20
	goto M
N:
	m.StepsLeft = b - 1
	bC = Fn3751(m, C, n, i, R)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		p = o
		q = i
		r = R
		s = D
		t = C
		u = n
		v = ae
		w = 4
		goto a
	}
	E = bC
	goto O
P:
	F = ae
	goto Q
R:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	aJ = o
aa:
	U = aJ
	goto S
Z:
	aA = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	S = o
	aC = aA
ac:
	bO = m.G1
	if bO == 2 {
		goto ad
	}
	aD = aA
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
	T = aC
ag:
	bX = m.G1
	aE = 0
	if base.B2i32(bX == aE)|base.B2i32(aD == aE) != 0 {
		goto ah
	}
	y = T
ai:
	b0 = m.G1
	if b0 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cb = m.G1
	if cb == 1 {
		p = o
		q = i
		r = E
		s = D
		t = C
		u = n
		v = F
		w = 5
		goto a
	}
	aJ = aI
	goto aa
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	bN = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	S = bM
	aC = bN
	goto ac
ak:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = S
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = T
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aI = 0
	goto e
ad:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aD = bU
	goto ae
af:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	T = bW
	goto ag
ah:
	af = 1
	m.StepsLeft = b - 1
	bY = Fn1604(m, T, af, af)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == af {
		goto ak
	}
	y = bY
	goto ai
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if aF&16384 != 0 {
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = S
	aG = 1
am:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = aG
	aI = y
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(y))) = aF&-16744449 | 32768
	aG = S
	goto am
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	goto U
V:
	m.StepsLeft = b - 1
	ce = Fn7131(m, 2, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		p = U
		q = i
		r = E
		s = D
		t = C
		u = n
		v = F
		w = 6
		goto a
	}
	aL = ce
	goto W
X:
	aM = D - 1
	if aM != 0 {
		ay = aL
		az = E
		D = aM
		ae = F
		goto K
	}
	goto c
Y:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
}
func Fn3890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, f, D, o, j, g, T, U, L, N, V, E, aC, aD, aE int32
	var aF, aG, aH, aI, k, aJ, aK, W, X, aL, aM, O, P, F, p, aN int32
	var Y, aO, aP, c, aQ, aR, Z, aa, ab, aS, aT, ac, aU, l, G, i int32
	var aV, aW, ad, aX, n, aY, aZ, ae, af, a0, H, I, q, a1, ag, a2 int32
	var a3, r, a4, Q, ah, a5, a6, J, s, K, a7, ai, a8, a9, t, ba int32
	var aj, R, bb, bc, S, ak, bd, be, bf, u, v, w, x, y, z, A int32
	var B, C, bg, bh, bi, bj, bk, bl, e, bm, bn, bo int32
	var al int64
	h = 0
	am = m.G1
	if am == 2 {
		goto b
	}
	f = l0
	D = l1
	o = l2
	j = l3
	g = l4
	T = h
	U = h
	L = h
	N = h
	V = h
	E = h
c:
	aC = m.G1
	if aC == 2 {
		goto d
	}
	k = h
e:
	aJ = m.G1
	if aJ == 0 {
		goto f
	}
	P = T
	F = U
	p = V
g:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(k == Y) != 0 {
		goto h
	}
	c = P
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	l = F
	G = L
	i = N
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	n = G
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	H = o
	I = j
	q = E
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	r = H
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	J = r
	s = I
	K = g
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 3) != 0 {
		goto t
	}
	t = K
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	S = J
	ak = t
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 4) != 0 {
		goto x
	}
y:
	bf = m.G1
	if bf == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 44
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ar
	D = aB
	o = as
	j = at
	g = au
	T = av
	U = aw
	L = ax
	N = ay
	V = az
	E = aA
	goto c
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = B
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 44
	m.StepsLeft = b
	return 0
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = aI
	goto e
f:
	aK = m.G0
	W = 16
	X = aK - W
	m.G0 = X
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aL&W != 0 {
		goto A
	}
	O = 0
B:
	P = O
	F = O + 44
	p = X
	goto g
A:
	aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	O = aM
	goto B
h:
	m.StepsLeft = b - 1
	aO = Fn3771(m, F, 36)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		u = o
		v = j
		w = g
		x = P
		y = F
		z = L
		A = N
		B = E
		C = 0
		goto a
	}
	c = aO
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Z = aR + 68
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	ab = c + 32
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = aS & 192
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aT)
	al = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = al
	*(*int64)(unsafe.Add(a, uint32(c+16))) = al
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aa
	ac = j + 20
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = ac
	G = aU
	i = j + 4
	goto k
l:
	m.StepsLeft = b - 1
	aW = Fn3877(m, f, G, i, 16928757)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aX = m.G1
	if aX == ad {
		u = o
		v = j
		w = g
		x = c
		y = l
		z = G
		A = i
		B = E
		C = ad
		goto a
	}
	n = aW
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if g != 0 {
		goto C
	}
	ae = -1
D:
	af = g + 20
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	H = a0
	I = ae
	q = af
	goto o
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = aZ >> 15
	goto D
p:
	ag = 0
	m.StepsLeft = b - 1
	a2 = Fn3767(m, f, I, H, 18, ag, ag)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		u = H
		v = I
		w = g
		x = c
		y = l
		z = n
		A = i
		B = q
		C = 2
		goto a
	}
	r = a2
	goto q
r:
	Q = D + 12
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = r
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	J = a5
	s = Q
	K = a6 >> 15
	goto s
t:
	ai = 1
	m.StepsLeft = b - 1
	a8 = Fn3770(m, f, K, J, 82, ai, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == ai {
		u = J
		v = s
		w = K
		x = c
		y = l
		z = n
		A = i
		B = q
		C = 3
		goto a
	}
	t = a8
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = t
	R = c + 28
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	S = bc
	ak = R
	goto w
x:
	m.StepsLeft = b - 1
	Fn3878(m, f, D, i, S, 0, 16833281, n)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		u = S
		v = s
		w = ak
		x = c
		y = l
		z = n
		A = i
		B = q
		C = 4
		goto a
	}
	goto y
z:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, i, g, k, l, y, z, A, R, S, T, B, aG, aH, aI int32
	var aJ, aK, aL, aM, C, aN, aO, n, D, U, f, o, E, h, V, aP int32
	var p, F, aQ, W, G, H, q, X, Y, Z, aa, I, J, ab, aR, ac int32
	var r, aS, ad, s, K, t, u, aT, v, L, ae, aU, aV, w, aW, aX int32
	var N, O, x, P, aY, af, aZ, a0, d, a1, a2, ag, ah, Q, a3, a4 int32
	var ai, a5, aj, a6, a7, ak, al, am, an, ao, a8, a9, ba, bb, bc, bd int32
	var e, be, bf, bg int32
	var ap int64
	_ = aT
	j = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	i = l0
	g = l1
	k = l2
	l = l3
	y = l4
	z = l5
	A = l6
	R = j
	S = j
	T = j
	B = j
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	C = j
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	O = R
	x = S
	P = T
j:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(C == af) != 0 {
		goto k
	}
	d = O
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	ai = x
n:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(C == 1) != 0 {
		goto o
	}
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 44
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = av
	g = aF
	k = aw
	l = ax
	y = ay
	z = az
	A = aB
	R = aC
	S = aD
	T = aE
	B = aA
	goto f
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ao
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 44
	m.StepsLeft = b
	return
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	C = aM
	goto h
i:
	aO = m.G0
	n = aO - 16
	m.G0 = n
	D = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	U = 8
	f = *(*int32)(unsafe.Add(a, uint32(k+U)))
	o = *(*int32)(unsafe.Add(a, uint32(g+60)))
	E = *(*int32)(unsafe.Add(a, uint32(o+U)))
	h = *(*int32)(unsafe.Add(a, uint32(g+112)))
	V = E + h<<2
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aP) <= uint32(f) {
		goto s
	}
	Z = h - 8
	if uint32(h) < uint32(Z) {
		goto t
	}
	aa = Z
u:
	I = h
	J = V - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(aa) {
		goto a
	}
	ab = I - 1
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(f) < uint32(aR) {
		I = ab
		J = J - 4
		goto v
	}
	w = ab
b:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = w
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if aW&16 != 0 {
		goto w
	}
	N = 0
x:
	O = N
	x = N + 44
	P = n
	goto j
a:
	ac = 8
	r = n + ac
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+ac)))
	s = 0
	K = aS - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(K-s)>>1) + s
	u = *(*int32)(unsafe.Add(a, uint32(ad+t<<2)))
	if f == u {
		goto z
	}
	aT = base.B2i32(uint32(u) < uint32(f))
	if uint32(u) < uint32(f) {
		goto A
	}
	v = s
B:
	if uint32(u) < uint32(f) {
		goto C
	}
	L = t - 1
D:
	if uint32(v) <= uint32(L) {
		s = v
		K = L
		goto y
	}
	ae = v - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + D
	aU = *(*int32)(unsafe.Add(a, uint32(ad+ae<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f - aU
E:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = aV - D
	goto b
s:
	p = h + 1
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(F) <= uint32(p) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p<<2+E)))
	if uint32(f) < uint32(aQ) {
		goto d
	}
	W = h + 9
	if uint32(W) < uint32(F) {
		goto F
	}
	G = F
G:
	if uint32(G) <= uint32(p) {
		goto a
	}
	H = h<<2 + E + 4
	q = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(f) < uint32(X) {
		goto I
	}
	if X == f {
		goto J
	}
	Y = q + 1
	if G != Y {
		H = H + 4
		q = Y
		goto H
	}
	goto a
F:
	G = W
	goto G
I:
	w = q - 1
	goto b
J:
	w = q
	goto b
t:
	aa = 0
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = D + t
	goto E
A:
	v = t + 1
	goto B
C:
	L = K
	goto D
w:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	N = aX
	goto x
k:
	m.StepsLeft = b - 1
	aZ = Fn3771(m, x, 36)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		am = O
		an = x
		ao = 0
		goto c
	}
	d = aZ
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ag = a2 + 68
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	ap = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ap
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ah
	Q = d + 32
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a4 = a3 & 192
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a4)
	ai = Q
	goto n
o:
	m.StepsLeft = b - 1
	Fn3833(m, i, g, k, l, d, y, z, B, A)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		am = d
		an = ai
		ao = aj
		goto c
	}
	goto p
q:
	ak = l + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = al
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(al+4))) = d
	m.G0 = P + 16
	goto r
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL, aM, aN, aO, aP, x int32
	var j, y, c, Y, Z, aa, ab, aQ, aR, aS, aT, aU, aV, aW, z, aX int32
	var aY, p, i, ac, d, q, A, e, ad, aZ, B, C, a0, ae, D, k int32
	var E, af, ag, ah, ai, aj, F, G, H, a1, ak, r, a2, al, s, I int32
	var t, u, a3, v, J, am, a4, an, l, K, ao, ap, a5, L, aq, N int32
	var ar, O, P, as, n, a6, o, w, a7, a8, at, au, Q, av, aw, R int32
	var S, T, a9, ax, ba, bb, U, V, W, bc, bd, X, be, ay, bf, bg int32
	var az, aA, aB, aC, bh, bi, bj, bk, bl, bm, h, bn, bo, bp int32
	_ = a3
	f = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	x = l0
	j = l1
	y = l2
	c = l3
	Y = f
	Z = f
	aa = f
	ab = f
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = f
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	L = j
	aq = Y
	N = Z
	ar = f
	O = aa
	P = f
	as = f
	n = ab
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	R = c
	S = aq
	T = N
k:
	a9 = m.G1
	ax = 0
	if base.B2i32(a9 == ax)|base.B2i32(z == ax) != 0 {
		goto l
	}
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	U = R
	V = S
	W = T
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	X = U
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(z == 1) != 0 {
		goto r
	}
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 32
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = aI
	j = aP
	y = aJ
	c = aK
	Y = aL
	Z = aM
	aa = aN
	ab = aO
	goto e
c:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aC
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = n
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = b
	return
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto g
h:
	aY = m.G0
	p = aY - 16
	m.G0 = p
	i = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	ac = 8
	d = *(*int32)(unsafe.Add(a, uint32(j+ac)))
	q = *(*int32)(unsafe.Add(a, uint32(c+60)))
	A = *(*int32)(unsafe.Add(a, uint32(q+ac)))
	e = *(*int32)(unsafe.Add(a, uint32(c+112)))
	ad = A + e<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(aZ) <= uint32(d) {
		goto v
	}
	ai = e - 8
	if uint32(e) < uint32(ai) {
		goto w
	}
	aj = ai
x:
	F = e
	G = ad - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(aj) {
		goto b
	}
	H = F - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(d) < uint32(a1) {
		F = H
		G = G - 4
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = H
	l = H + i
a:
	K = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ao = K & 2147483647
	ap = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(j+ap)))
	L = a5
	aq = ao
	N = 0
	ar = K - 1
	O = l
	P = K
	as = ao - ap
	n = p
	goto i
b:
	ak = 8
	r = p + ak
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q+ak)))
	s = 0
	I = a2 - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(I-s)>>1) + s
	u = *(*int32)(unsafe.Add(a, uint32(al+t<<2)))
	if d == u {
		goto A
	}
	a3 = base.B2i32(uint32(u) < uint32(d))
	if uint32(u) < uint32(d) {
		goto B
	}
	v = s
C:
	if uint32(u) < uint32(d) {
		goto D
	}
	J = t - 1
E:
	if uint32(v) <= uint32(J) {
		s = v
		I = J
		goto z
	}
	am = v - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = am + i
	a4 = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d - a4
F:
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = an - i
	l = an
	goto a
v:
	B = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(B) < uint32(C) {
		goto G
	}
H:
	l = e + i
	goto a
I:
	ae = e + 9
	if uint32(ae) < uint32(C) {
		goto J
	}
	D = C
K:
	if uint32(D) <= uint32(B) {
		goto b
	}
	k = e
	E = A + e<<2 + 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(d) < uint32(af) {
		goto M
	}
	if d == af {
		goto N
	}
	ah = k + 1
	if D-1 != ah {
		k = ah
		E = E + 4
		goto L
	}
	goto b
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	if uint32(a0) <= uint32(d) {
		goto I
	}
	goto H
J:
	D = ae
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = k
	l = k + i
	goto a
N:
	ag = k + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ag
	l = ag + i
	goto a
w:
	aj = 0
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = i + t
	goto F
B:
	v = t + 1
	goto C
D:
	J = I
	goto E
j:
	o = c
	w = N
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if P < 0 {
		goto P
	}
	at = ar
Q:
	au = *(*int32)(unsafe.Add(a, uint32(a7+at<<2)))
	if au != -1 {
		U = o
		V = au
		W = w
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	av = 0
	aw = base.B2i32(Q == av)
	if aw == av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	R = Q
	S = aw
	T = w
	goto k
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+92)))
	at = as + a8
	goto Q
R:
	o = Q
	w = w + 1
	goto O
l:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, n)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		az = R
		aA = S
		aB = T
		aC = 0
		goto c
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bd = *(*int32)(unsafe.Add(a, uint32(U+80)))
	X = bd - V
	goto q
r:
	m.StepsLeft = b - 1
	Fn3832(m, x, y, O, L, X, W)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bf = m.G1
	if bf == ay {
		az = X
		aA = V
		aB = W
		aC = ay
		goto c
	}
	goto s
t:
	m.G0 = n + 16
	goto u
}
func Fn4005(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bk, bl, bm, bn, bo, c, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, i, g, aD, C, aE, D, r, s, E, t, u, v int32
	var w, bC, bD, bE, bF, bG, bH, bI, F, bJ, bK, aF, bL, G, h, bM int32
	var bN, aG, aH, bO, aI, aJ, Z, aa, aK, bP, ab, ac, H, l, I, J int32
	var j, bQ, aL, bR, bS, ad, bT, ae, aM, bU, af, x, aN, aO, aP, aQ int32
	var aR, n, o, p, q, d, aS, ag, ah, ai, aj, bV, bW, bX, bY, bZ int32
	var ak, b0, aT, b1, y, aU, b2, aV, aW, aX, al, aY, aZ, am, a0, a1 int32
	var b3, a2, an, b4, ao, a3, b5, b6, z, K, A, k, B, b7, b8, a4 int32
	var b9, L, ca, a5, a6, N, ap, cb, a7, a8, a9, O, P, Q, R, S int32
	var T, U, V, W, X, Y, cc, ba, aq, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, cd, ce, cf, cg, ch, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, ci, cj, ck, cl, cm, cn, e, co, cp, cq int32
	var cr, cs, ct int64
	f = 0
	bk = m.G1
	if bk == 2 {
		goto f
	}
	i = l0
	g = l1
	aD = f
	C = f
	aE = f
	D = f
	r = f
	s = f
	E = f
	t = f
	u = f
	v = f
	w = f
g:
	bC = m.G1
	if bC == 2 {
		goto h
	}
	F = f
i:
	bJ = m.G1
	if bJ == 0 {
		goto j
	}
	G = aD
	h = aE
k:
	bM = m.G1
	if bM == 0 {
		goto l
	}
	H = G
	l = C
	I = D
	J = r
	j = E
m:
	bQ = m.G1
	aL = 0
	if base.B2i32(bQ == aL)|base.B2i32(F == aL) != 0 {
		goto n
	}
	ad = H
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	aO = g
	aP = ad
	aQ = I
	aR = J
	n = t
	o = u
	p = v
	q = w
q:
	d = aO
	aS = aP
	ag = l
	ah = aQ
	ai = aR
	aj = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if bV == 0 {
		goto s
	}
	z = aS
	K = ag
	A = ah
	k = ai
	B = aj
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(F == 1) != 0 {
		goto u
	}
	L = K
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	O = d
	P = z
	Q = L
	R = A
	S = k
	T = B
	U = j
	V = n
	W = o
	X = p
	Y = q
a:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	ba = O
	aq = P
	bb = Q
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	bh = W
	bi = X
	bj = Y
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(F == 2) != 0 {
		goto B
	}
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	m.StepsLeft = b
	return
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 52
	bo = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bp
	g = bB
	aD = bq
	C = br
	aE = bs
	D = bt
	r = bu
	s = bv
	E = bw
	t = bx
	u = by
	v = bz
	w = bA
	goto g
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aB
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 52
	m.StepsLeft = b
	return
h:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	F = bI
	goto i
j:
	bK = m.G0
	aF = bK - 16
	m.G0 = aF
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i+12))))
	G = base.B2i32(bL == g)
	h = aF
	goto k
l:
	if G != 0 {
		O = g
		P = G
		Q = C
		R = D
		S = r
		T = s
		U = E
		V = t
		W = u
		X = v
		Y = w
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aG = bN & 24
	if aG != 0 {
		O = g
		P = aG
		Q = C
		R = D
		S = r
		T = s
		U = E
		V = t
		W = u
		X = v
		Y = w
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, _consts[27]))
	if aI != 0 {
		ab = aI
		ac = r
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	aK = base.B2i32(aa == Z)
	if aa == Z {
		ab = Z
		ac = aK
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = bP
	ac = aK
c:
	H = ab + 36
	l = aH
	I = h + 12
	J = ac
	j = bO
	goto m
n:
	m.StepsLeft = b - 1
	bR = Fn5818(m, H, i, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ar = g
		as = H
		at = l
		au = I
		av = J
		aw = s
		ax = j
		ay = t
		az = u
		aA = v
		aB = w
		aC = 0
		goto b
	}
	ad = bR
	goto o
p:
	if ad == 0 {
		af = J
		x = g
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = base.B2i32(ae == 0)
	if ae == 0 {
		af = aM
		x = g
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = aM
	x = bU | g
d:
	aN = i + 12
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(g)
	aO = 0
	aP = x
	aQ = aN
	aR = af
	n = x | x<<5&768
	o = l + 86
	p = l + 88
	q = l + 80
	goto q
s:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bW&128 == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+24)))
	ak = bZ
F:
	b0 = base.B2i32(uint32(ak) <= uint32(d))
	if uint32(ak) <= uint32(d) {
		O = d
		P = b0
		Q = ag
		R = ah
		S = ai
		T = aj
		U = j
		V = n
		W = o
		X = p
		Y = q
		goto a
	}
	aT = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	y = *(*int32)(unsafe.Add(a, uint32(b1+60)))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	switch aU {
	case 0:
		ao = aT
		goto e
	case 1:
		goto G
	default:
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aV = y + (b2+aU<<3+15)&-8
	if d <= 53 {
		goto H
	}
	al = d - 54
	aY = aV + int32(uint32(al)>>9)*80
	aZ = aY + 48
	am = int32(uint32(al)>>6) & 7
	if am != 0 {
		goto I
	}
	a1 = 0
J:
	ct = *(*int64)(unsafe.Add(a, uint32(aZ+am<<3+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a2 = base.I32_wrap_i64(base.I64_popcnt(ct<<(uint(base.I64_extend_i32_u(al^-1))%64))) + (b3 + a1)
K:
	an = y + a2<<3
L:
	if an == 0 {
		ao = aT
		goto e
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(an+4))))
	ao = b4
e:
	a3 = j + d<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b6 = *(*int32)(unsafe.Add(a, _consts[58]))
	z = a3
	K = b6
	A = ao
	k = b5
	B = h + 12
	goto t
E:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = bX & 8191
	goto F
G:
	an = y + 8
	goto L
H:
	aW = 9
	aX = base.I32_div_s(d, aW)
	cr = *(*int64)(unsafe.Add(a, uint32(aV+aX<<3)))
	a2 = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u((d-aX*aW)*7))%64))) & 127
	goto K
I:
	cs = *(*int64)(unsafe.Add(a, uint32(aY+56)))
	a0 = 9
	a1 = base.I32_wrap_i64(int64(uint64(cs)>>(uint(base.I64_extend_i32_u(am*a0-a0))%64))) & 511
	goto J
u:
	m.StepsLeft = b - 1
	b8 = Fn5818(m, K, k, B)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b9 = m.G1
	if b9 == a4 {
		ar = d
		as = z
		at = K
		au = A
		av = k
		aw = B
		ax = j
		ay = n
		az = o
		aA = p
		aB = q
		aC = a4
		goto b
	}
	L = b8
	goto v
w:
	if L == 0 {
		ba = d
		aq = z
		bb = L
		bc = A
		bd = k
		be = B
		bf = j
		bg = n
		bh = o
		bi = p
		bj = q
		goto y
	}
	if A&n&65535 != 0 {
		goto M
	}
	a5 = 8
N:
	a6 = 12
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(N+a6)))
	cb = base.B2i32(ap != k)
	if ap != k {
		goto O
	}
	a7 = a6
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+N)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	d = a9 + d
	aS = a9
	ag = N
	ah = a8
	ai = cb
	aj = ap
	goto r
M:
	a5 = 12
	goto N
O:
	a7 = a5
	goto P
x:
	m.G0 = h + 16
	m.StepsLeft = b
	return
z:
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	goto A
B:
	m.StepsLeft = b - 1
	Fn2365(m, 16824023, h)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ar = ba
		as = aq
		at = bb
		au = bc
		av = bd
		aw = be
		ax = bf
		ay = bg
		az = bh
		aA = bi
		aB = bj
		aC = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var g, r, O, P, w, Q, x, y, z, aV, aW, aX, aY, aZ, a0, a1 int32
	var A, a2, a3, R, S, a4, h, B, f, a5, a6, T, a7, U, a8, V int32
	var W, X, Y, n, i, s, Z, aa, C, a9, ba, bb, bc, bd, j, k int32
	var t, be, bf, u, o, bg, ab, bh, bi, v, bj, bk, bl, ac, D, E int32
	var F, bm, bn, p, ad, ae, af, ag, bo, bp, ah, G, l, ai, aj, ak int32
	var al, bq, q, H, br, am, an, ao, I, ap, aq, J, ar, as, bs, at int32
	var K, bt, L, N, au, av, aw, ax, ay, bu, bv, az, bw, bx, aA, aB int32
	var aC, aD, aE, aF, aG, by, bz, bA, bB, bC, bD, d, bE, bF, bG int32
	var bH, bI, bJ int64
	e = 0
	aH = m.G1
	if aH == 2 {
		goto c
	}
	g = l0
	r = l1
	O = e
	P = e
	w = e
	Q = e
	x = e
	y = e
	z = e
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	A = e
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	h = O
	B = P
	f = Q
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	X = h
	Y = B
	n = x
	i = y
j:
	s = X
	Z = Y
	aa = w
	C = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	j = s
	k = Z
	t = aa
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	u = t
	o = C
o:
	bg = m.G1
	ab = 0
	if base.B2i32(bg == ab)|base.B2i32(A == ab) != 0 {
		goto p
	}
	v = u
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	ac = j
s:
	D = ac
	E = v
	F = o
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	af = D
	ag = E
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ah = af
x:
	G = ah
	l = k
	ai = ag
	aj = n
	ak = i
	al = F
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	N = G
	au = l
	av = ai
	aw = aj
	ax = ak
	ay = al
A:
	bu = m.G1
	if bu == 0 {
		goto B
	}
C:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(A == 1) != 0 {
		goto D
	}
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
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
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aM
	r = aU
	O = aN
	P = aO
	w = aP
	Q = aQ
	x = aR
	y = aS
	z = aT
	goto d
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aG
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 36
	m.StepsLeft = b
	return 0
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	A = a1
	goto f
g:
	a3 = m.G0
	R = a3 - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(S+84))))
	h = S
	B = base.B2i32(a4 < 0)
	f = R
	goto h
i:
	if B == 0 {
		goto G
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if a6&128 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+80)))
	U = a7 + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = U
	W = a8
I:
	X = 0
	Y = V
	n = g + 4
	i = W
	goto j
G:
	G = h
	l = r
	ai = w
	aj = x
	ak = y
	al = z
	goto y
H:
	T = *(*int32)(unsafe.Add(a, uint32(h+88)))
	V = T
	W = T & 8191
	goto I
l:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+s<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	j = bc
	k = s
	t = base.B2i32(bd&32 == 0)
	goto m
n:
	if t != 0 {
		D = j
		E = t
		F = C
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, _consts[58]))
	u = bf
	o = f + 12
	goto o
p:
	m.StepsLeft = b - 1
	bh = Fn5818(m, u, j, o)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		aA = j
		aB = k
		aC = u
		aD = n
		aE = i
		aF = o
		aG = 0
		goto a
	}
	v = bh
	goto q
r:
	if v == 0 {
		N = j
		au = k
		av = v
		aw = n
		ax = i
		ay = o
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ac = bl
	goto s
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[59]))))
	p = k + bn
	if uint32(p) <= uint32(r) {
		goto J
	}
	ae = E
K:
	af = p
	ag = ae
	goto v
J:
	ad = base.B2i32(uint32(p) < uint32(i))
	if uint32(p) < uint32(i) {
		s = p
		Z = k
		aa = ad
		C = F
		goto k
	}
	ae = ad
	goto K
w:
	bp = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = bp
	goto x
z:
	q = *(*int32)(unsafe.Add(a, uint32(G+60)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	switch H {
	case 0:
		L = H
		goto b
	case 1:
		goto L
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	am = (br+H<<3+15)&-8 + q
	if l <= 53 {
		goto M
	}
	I = l - 54
	ap = am + int32(uint32(I)>>9)*80
	aq = ap + 48
	J = int32(uint32(I)>>6) & 7
	if J != 0 {
		goto N
	}
	as = 0
O:
	bJ = *(*int64)(unsafe.Add(a, uint32(aq+J<<3+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = base.I32_wrap_i64(base.I64_popcnt(bJ<<(uint(base.I64_extend_i32_u(I^-1))%64))) + (bs + as)
P:
	K = at<<3 + q
Q:
	if K == 0 {
		goto R
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bt
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return L
L:
	K = q + 8
	goto Q
M:
	an = 9
	ao = base.I32_div_s(l, an)
	bH = *(*int64)(unsafe.Add(a, uint32(ao<<3+am)))
	at = base.I32_wrap_i64(int64(uint64(bH)>>(uint(base.I64_extend_i32_u((l-ao*an)*7))%64))) & 127
	goto P
N:
	bI = *(*int64)(unsafe.Add(a, uint32(ap+56)))
	ar = 9
	as = base.I32_wrap_i64(int64(uint64(bI)>>(uint(base.I64_extend_i32_u(J*ar-ar))%64))) & 511
	goto O
R:
	L = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	goto C
D:
	m.StepsLeft = b - 1
	Fn2365(m, 16824066, f)
	a = m.M
	b = m.StepsLeft
	az = 1
	bw = m.G1
	if bw == az {
		aA = N
		aB = au
		aC = av
		aD = aw
		aE = ax
		aF = ay
		aG = az
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bW, bX, bY, bZ, b0, r, b1, b2, b3, b4, b5, b6, c, s, e int32
	var o, aM, aN, b7, b8, b9, ca, cb, cc, cd, f, ce, aO, ad, P, ae int32
	var cf, cg, z, ch, aP, ci, aQ, af, cj, ck, cl, cm, cn, aR, co, cp int32
	var ag, ah, cq, cr, cs, ct, cu, cv, cw, ai, cx, aS, cy, cz, aj, cA int32
	var cB, aT, cC, t, cD, aU, aV, cE, cF, cG, cH, cI, cJ, aW, cK, cL int32
	var cM, aX, cN, A, cO, cP, B, cQ, cR, cS, cT, cU, C, cV, cW, cX int32
	var cY, cZ, ak, al, D, aY, aZ, c0, c1, c2, c3, c4, c5, c6, am, c7 int32
	var c8, an, a0, c9, ao, a1, Q, da, db, R, dc, a2, a3, dd, de, ap int32
	var df, dg, dh, di, aq, dj, dk, a4, dl, a5, dm, a6, a7, a8, dn, do int32
	var dp, dq, dr, ds, E, dt, du, dv, a9, ba, dw, g, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, bb, dG, dH, u, bc, dI, F, bd, S, be, bf int32
	var bg, dJ, dK, p, T, dL, dM, bh, dN, ar, as, dO, at, bi, dP, bj int32
	var bk, dQ, dR, dS, dT, dU, dV, dW, dX, au, dY, dZ, d0, d, d1, d2 int32
	var G, d3, bl, d4, av, d5, d6, d7, d8, d9, bm, ea, eb, aw, ax, ec int32
	var ed, ee, ef, eg, eh, ei, ay, ej, bn, ek, el, az, em, en, bo, eo int32
	var v, ep, bp, bq, eq, er, es, et, eu, ev, br, ew, ex, ey, bs, ez int32
	var H, eA, eB, I, eC, eD, eE, eF, eG, J, eH, eI, eJ, eK, eL, aA int32
	var aB, K, bt, bu, eM, eN, eO, eP, eQ, eR, eS, aC, eT, eU, aD, bv int32
	var eV, aE, bw, U, eW, eX, V, eY, bx, by, eZ, e0, aF, e1, e2, e3 int32
	var e4, aG, e5, e6, bz, e7, bA, e8, bB, bC, bD, e9, fa, fb, fc, fd int32
	var fe, L, ff, fg, fh, bE, fi, h, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, bF, fs, ft, w, bG, fu, N, bH, W, bI, bJ, bK, fv, fw, q int32
	var X, fx, fy, bL, fz, aH, aI, fA, aJ, bM, fB, bN, bO, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, bP, x, fM, fN, fO, bQ, fP, O, fQ int32
	var fR, Y, fS, fT, Z, fU, aa, fV, bR, fW, ab, fX, fY, aK, fZ, bS int32
	var bT, bU, bV, f0, f1, aL, f2, f3, f4, i, j, k, l, n, f5, f6 int32
	var f7, f8, f9, ga, y, gb, gc, gd int32
	ac = 0
	bW = m.G1
	if bW == 2 {
		goto r
	}
	c = l0
	s = l1
	e = l2
	o = l3
	aM = ac
	aN = ac
s:
	b7 = m.G1
	if b7 == 2 {
		goto t
	}
	f = ac
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	P = aM
	ae = aN
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	z = P
y:
	ch = m.G1
	if z != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	au = z
C:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	d = au
E:
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
	G = o
G:
	d3 = m.G1
	if G != 0 {
		goto H
	}
	bl = 1
I:
	if bl != 0 {
		goto J
	}
	x = G
K:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 7) != 0 {
		goto L
	}
	bQ = e
M:
	fP = m.G1
	if fP != 0 {
		goto N
	}
	O = base.B2i32(c == 0)
O:
	fQ = m.G1
	if fQ == 0 {
		goto P
	}
	Y = O
Q:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 8) != 0 {
		goto R
	}
S:
	Z = Y
d:
	fU = m.G1
	if fU != 0 {
		goto T
	}
	aa = base.B2i32(s == 0)
U:
	fV = m.G1
	if fV == 0 {
		goto V
	}
	ab = aa
W:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 9) != 0 {
		goto X
	}
Y:
	aK = ab
e:
	fZ = m.G1
	if fZ == 0 {
		goto Z
	}
	bS = aK
	bT = Z
	bU = x
	bV = d
aa:
	f0 = m.G1
	if f0 == 0 {
		goto ab
	}
	aL = bS
ac:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 10) != 0 {
		goto ad
	}
ae:
	f4 = m.G1
	if f4 == 0 {
		goto af
	}
	m.StepsLeft = b
	return
r:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b1
	s = b6
	e = b2
	o = b3
	aM = b4
	aN = b5
	goto s
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = n
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ae
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	m.StepsLeft = b
	return
t:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	f = cd
	goto u
v:
	aO = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if aO != -1 {
		goto ag
	}
	ad = 0
ah:
	P = base.B2i32(ad == 0)
	ae = ad
	goto w
ag:
	ad = aO
	goto ah
x:
	if P != 0 {
		bS = c
		bT = e
		bU = o
		bV = P
		goto aa
	}
	cg = *(*int32)(unsafe.Add(a, _consts[60]))
	z = cg
	goto y
z:
	aP = ch
	goto A
B:
	ci = m.G1
	aQ = 0
	if base.B2i32(ci == aQ)|base.B2i32(f == aQ) != 0 {
		goto ai
	}
	A = z
aj:
	cO = m.G1
	if cO == 0 {
		goto ak
	}
al:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
	g = A
an:
	dx = m.G1
	if dx == 0 {
		goto ao
	}
ap:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 2) != 0 {
		goto aq
	}
ar:
	au = g
	goto C
ai:
	af = 0
	cj = m.G1
	if cj == 2 {
		goto as
	}
	ag = af
	ah = af
at:
	cq = m.G1
	if cq == 2 {
		goto au
	}
	ai = af
av:
	cx = m.G1
	aS = 0
	if base.B2i32(cx == aS)|base.B2i32(ai == aS) != 0 {
		goto aw
	}
	aj = ah
ax:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ai == 1) != 0 {
		goto ay
	}
	t = ag
az:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		i = c
		j = e
		k = o
		l = z
		n = 0
		goto a
	}
	A = aX
	goto aj
as:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aR)))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ag = co
	ah = cp
	goto at
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aV
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ag
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aX = 0
	goto f
au:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ai = cw
	goto av
aw:
	m.StepsLeft = b - 1
	cy = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aU = ah
		aV = 0
		goto g
	}
	aj = cy
	goto ax
ay:
	m.StepsLeft = b - 1
	cB = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cC = m.G1
	if cC == aT {
		aU = aj
		aV = aT
		goto g
	}
	t = cB
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(t))) = 770
	aX = t
	goto f
ak:
	*(*int32)(unsafe.Add(a, _consts[60])) = A
	goto al
am:
	B = 0
	cQ = m.G1
	if cQ == 2 {
		goto aB
	}
	ak = B
	al = A
	D = 17899072
	aY = B
	aZ = B
aC:
	c0 = m.G1
	if c0 == 2 {
		goto aD
	}
	am = B
aE:
	c7 = m.G1
	if c7 == 0 {
		goto aF
	}
	ao = aY
	a1 = B
	Q = aZ
aG:
	da = m.G1
	if da == 0 {
		goto aH
	}
	R = ak
aI:
	dc = m.G1
	a2 = 0
	if base.B2i32(dc == a2)|base.B2i32(am == a2) != 0 {
		goto aJ
	}
aK:
	de = m.G1
	if de == 0 {
		goto aL
	}
	ap = R
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	aq = Q
aO:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(am == 1) != 0 {
		goto aP
	}
	a5 = D
aQ:
	dm = m.G1
	if dm == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	dw = m.G1
	if dw == ba {
		i = c
		j = e
		k = o
		l = A
		n = ba
		goto a
	}
	g = a9
	goto an
aB:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	cW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ak = cV
	al = cW
	D = cX
	aY = cZ
	aZ = cY
	goto aC
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a8
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ao
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	a9 = 0
	goto h
aD:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	am = c6
	goto aE
aF:
	c8 = m.G0
	an = c8 - 16
	m.G0 = an
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(D+60))))
	ao = an
	a1 = base.B2i32(c9&2 == 0)
	Q = a0
	goto aG
aH:
	if a1 != 0 {
		ap = ak
		goto aM
	}
	db = *(*int32)(unsafe.Add(a, _consts[29]))
	R = db
	goto aI
aJ:
	a3 = 0
	m.StepsLeft = b - 1
	Fn2345(m, R, 16887556, a3)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		a6 = R
		a7 = Q
		a8 = a3
		goto i
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+12)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+328)))
	aq = di
	goto aO
aP:
	m.StepsLeft = b - 1
	dk = Fn2823(m, aq, ap, 0, al, D, 24)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dl = m.G1
	if dl == a4 {
		a6 = ap
		a7 = aq
		a8 = a4
		goto i
	}
	a5 = dk
	goto aQ
aR:
	m.G0 = ao + 16
	a9 = a5
	goto h
ao:
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	goto ap
aq:
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	bb = 0
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
aV:
	dP = m.G1
	bj = 0
	if base.B2i32(dP == bj)|base.B2i32(bb == bj) != 0 {
		goto aW
	}
aX:
	dR = m.G1
	if dR == 0 {
		goto aY
	}
j:
	dX = m.G1
	if dX == 1 {
		i = c
		j = e
		k = o
		l = g
		n = 2
		goto a
	}
	goto ar
aZ:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bk
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	goto j
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bb = dF
	goto aT
aU:
	dH = m.G0
	u = dH - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	if g == 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc&30 != 2 {
		goto k
	}
	if bc&4096 != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	F = dI
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = F | 4096
	if bd == F {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == S {
		goto a1
	}
	be = S
a2:
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if F != S {
		F = S
		goto a0
	}
k:
	bf = *(*int32)(unsafe.Add(a, _consts[27]))
	if bf == 0 {
		goto a3
	}
	p = bf
a4:
	T = *(*int32)(unsafe.Add(a, uint32(p+132)))
	dL = *(*int32)(unsafe.Add(a, uint32(p+136)))
	if T != dL {
		goto a5
	}
	bh = p + 128
	dN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if T != 0 {
		goto a6
	}
	ar = 64
a7:
	m.StepsLeft = b - 1
	as = Fn8212(m, dN, ar<<2)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p+136))) = ar
	*(*int32)(unsafe.Add(a, uint32(bh))) = as
	dO = *(*int32)(unsafe.Add(a, uint32(p+132)))
	at = dO
	bi = as
a8:
	*(*int32)(unsafe.Add(a, uint32(p+132))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(bi+at<<2))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + 8
b:
	m.G0 = u + 16
	goto j
a1:
	be = bd
	goto a2
a3:
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bg
	dJ = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	p = dK
	goto a4
a5:
	dM = *(*int32)(unsafe.Add(a, uint32(p+128)))
	at = T
	bi = dM
	goto a8
a6:
	ar = T << 1
	goto a7
aW:
	bk = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778590, bk)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aZ
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	dZ = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		i = c
		j = e
		k = o
		l = au
		n = 3
		goto a
	}
	d = dZ
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	d2 = *(*int32)(unsafe.Add(a, _consts[60]))
	G = d2
	goto G
H:
	bl = d3
	goto I
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 4) != 0 {
		goto a9
	}
	H = G
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
bc:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 5) != 0 {
		goto bd
	}
	h = H
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
bg:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 6) != 0 {
		goto bh
	}
bi:
	fK = m.G1
	if fK != 0 {
		goto bj
	}
	fL = *(*int32)(unsafe.Add(a, _consts[60]))
	bP = fL
bk:
	x = bP
	goto K
a9:
	av = 0
	d5 = m.G1
	if d5 == 2 {
		goto bl
	}
	aw = av
	ax = av
bm:
	ec = m.G1
	if ec == 2 {
		goto bn
	}
	ay = av
bo:
	ej = m.G1
	bn = 0
	if base.B2i32(ej == bn)|base.B2i32(ay == bn) != 0 {
		goto bp
	}
	az = ax
bq:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(ay == 1) != 0 {
		goto br
	}
	v = aw
bs:
	ep = m.G1
	if ep == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ez = m.G1
	if ez == 1 {
		i = c
		j = e
		k = G
		l = d
		n = 4
		goto a
	}
	H = bs
	goto ba
bl:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bm)))
	eb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aw = ea
	ax = eb
	goto bm
m:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bq
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aw
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	bs = 0
	goto l
bn:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ay = ei
	goto bo
bp:
	m.StepsLeft = b - 1
	ek = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bp = ax
		bq = 0
		goto m
	}
	az = ek
	goto bq
br:
	m.StepsLeft = b - 1
	en = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	bo = 1
	eo = m.G1
	if eo == bo {
		bp = az
		bq = bo
		goto m
	}
	v = en
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = az
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(v))) = 770
	bs = v
	goto l
bb:
	*(*int32)(unsafe.Add(a, _consts[60])) = H
	goto bc
bd:
	I = 0
	eC = m.G1
	if eC == 2 {
		goto bu
	}
	aA = I
	aB = H
	K = 17899072
	bt = I
	bu = I
bv:
	eM = m.G1
	if eM == 2 {
		goto bw
	}
	aC = I
bx:
	eT = m.G1
	if eT == 0 {
		goto by
	}
	aE = bt
	bw = I
	U = bu
bz:
	eW = m.G1
	if eW == 0 {
		goto bA
	}
	V = aA
bB:
	eY = m.G1
	bx = 0
	if base.B2i32(eY == bx)|base.B2i32(aC == bx) != 0 {
		goto bC
	}
bD:
	e0 = m.G1
	if e0 == 0 {
		goto bE
	}
	aF = V
bF:
	e1 = m.G1
	if e1 == 0 {
		goto bG
	}
	aG = U
bH:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aC == 1) != 0 {
		goto bI
	}
	bA = K
bJ:
	e8 = m.G1
	if e8 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fi = m.G1
	if fi == 1 {
		i = c
		j = e
		k = H
		l = d
		n = 5
		goto a
	}
	h = bE
	goto be
bu:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 20
	eG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(J)))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aA = eH
	aB = eI
	K = eJ
	bt = eL
	bu = eK
	goto bv
o:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bD
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aE
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 20
	bE = 0
	goto n
bw:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aC = eS
	goto bx
by:
	eU = m.G0
	aD = eU - 16
	m.G0 = aD
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bv
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(K+60))))
	aE = aD
	bw = base.B2i32(eV&2 == 0)
	U = bv
	goto bz
bA:
	if bw != 0 {
		aF = aA
		goto bF
	}
	eX = *(*int32)(unsafe.Add(a, _consts[29]))
	V = eX
	goto bB
bC:
	by = 0
	m.StepsLeft = b - 1
	Fn2345(m, V, 16887556, by)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bB = V
		bC = U
		bD = by
		goto o
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	e2 = *(*int32)(unsafe.Add(a, uint32(U+28)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+328)))
	aG = e4
	goto bH
bI:
	m.StepsLeft = b - 1
	e6 = Fn2823(m, aG, aF, 0, aB, K, 24)
	a = m.M
	b = m.StepsLeft
	bz = 1
	e7 = m.G1
	if e7 == bz {
		bB = aF
		bC = aG
		bD = bz
		goto o
	}
	bA = e6
	goto bJ
bK:
	m.G0 = aE + 16
	bE = bA
	goto n
bf:
	*(*int32)(unsafe.Add(a, _consts[61])) = h
	goto bg
bh:
	fl = m.G1
	if fl == 2 {
		goto bL
	}
	bF = 0
bM:
	fs = m.G1
	if fs == 0 {
		goto bN
	}
bO:
	fB = m.G1
	bN = 0
	if base.B2i32(fB == bN)|base.B2i32(bF == bN) != 0 {
		goto bP
	}
bQ:
	fD = m.G1
	if fD == 0 {
		goto bR
	}
p:
	fJ = m.G1
	if fJ == 1 {
		i = c
		j = e
		k = h
		l = d
		n = 6
		goto a
	}
	goto bi
bS:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = bO
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	goto p
bL:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bF = fr
	goto bM
bN:
	ft = m.G0
	w = ft - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	if h == 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG&30 != 2 {
		goto q
	}
	if bG&4096 != 0 {
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	N = fu
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = N | 4096
	if bH == N {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == W {
		goto bU
	}
	bI = W
bV:
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if N != W {
		N = W
		goto bT
	}
q:
	bJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if bJ == 0 {
		goto bW
	}
	q = bJ
bX:
	X = *(*int32)(unsafe.Add(a, uint32(q+132)))
	fx = *(*int32)(unsafe.Add(a, uint32(q+136)))
	if X != fx {
		goto bY
	}
	bL = q + 128
	fz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if X != 0 {
		goto bZ
	}
	aH = 64
b0:
	m.StepsLeft = b - 1
	aI = Fn8212(m, fz, aH<<2)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(q+136))) = aH
	*(*int32)(unsafe.Add(a, uint32(bL))) = aI
	fA = *(*int32)(unsafe.Add(a, uint32(q+132)))
	aJ = fA
	bM = aI
b1:
	*(*int32)(unsafe.Add(a, uint32(q+132))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(bM+aJ<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = w + 8
c:
	m.G0 = w + 16
	goto p
bU:
	bI = bH
	goto bV
bW:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bK
	fv = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+12)))
	q = fw
	goto bX
bY:
	fy = *(*int32)(unsafe.Add(a, uint32(q+128)))
	aJ = X
	bM = fy
	goto b1
bZ:
	aH = X << 1
	goto b0
bP:
	bO = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778590, bO)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bS
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	bP = h
	goto bk
L:
	m.StepsLeft = b - 1
	fN = Fn5821(m, x, ae, d)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = c
		j = e
		k = x
		l = d
		n = 7
		goto a
	}
	bQ = fN
	goto M
N:
	O = bQ
	goto O
P:
	if O != 0 {
		Z = O
		goto d
	}
	if c&3 != 0 {
		Z = O
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = fR
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2819(m, Y, c)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		i = c
		j = Y
		k = x
		l = d
		n = 8
		goto a
	}
	goto S
T:
	aa = c
	goto U
V:
	if aa != 0 {
		aK = aa
		goto e
	}
	bR = s & 3
	if bR != 0 {
		aK = bR
		goto e
	}
	fW = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = fW
	goto W
X:
	m.StepsLeft = b - 1
	Fn2819(m, ab, s)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		i = ab
		j = Z
		k = x
		l = d
		n = 9
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b
	return
ab:
	f1 = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = f1
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16814190, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = aL
		j = bT
		k = bU
		l = bV
		n = 10
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ay, az, aA, aB, aC, w, aD, aE, aF, aG, x, Q, R, D, aH int32
	var aI, aJ, aK, aL, aM, aN, e, aO, aP, S, y, f, aQ, T, c, U int32
	var g, aR, V, d, aS, aT, aU, l, n, aV, W, X, aW, aX, aY, aZ int32
	var a0, Y, a1, a2, o, Z, a3, a4, a5, a6, a7, a8, a9, aa, ba, bb int32
	var E, z, bc, ab, bd, be, bf, ac, bg, bh, bi, bj, bk, bl, bm, ad int32
	var bn, bo, bp, ae, bq, A, br, bs, af, bt, bu, h, p, i, bv, bw int32
	var bx, q, by, ag, ah, F, G, H, bz, ai, bA, bB, bC, bD, bE, aj int32
	var bF, bG, I, J, bH, bI, bJ, bK, bL, bM, bN, bO, ak, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, al, bX, bY, bZ, b0, b1, B, am, an, b2, b3 int32
	var b4, b5, b6, b7, ao, b8, b9, K, r, ca, cb, cc, cd, ce, cf, cg int32
	var L, ch, ap, ci, cj, j, ck, cl, aq, cm, N, cn, ar, co, cp, as int32
	var at, au, cq, cr, cs, ct, cu, cv, av, cw, cx, cy, aw, cz, ax, O int32
	var cA, s, t, u, v, cB, cC, cD, cE, cF, cG, C, cH, cI, cJ int32
	var P, cK float64
	_ = bd
	k = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	x = l0
	Q = k
	R = k
	D = k
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	e = k
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	y = Q
	f = R
m:
	aQ = m.G1
	if y != 0 {
		goto n
	}
	T = 1
o:
	if T != 0 {
		goto p
	}
	F = x
	G = y
	H = D
q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	B = F
	am = G
	an = H
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
	ax = B
w:
	O = ax
c:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = aD
	Q = aG
	R = aE
	D = aF
	goto i
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = u
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	m.StepsLeft = b
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto k
l:
	aP = m.G0
	S = aP - 48
	m.G0 = S
	y = base.B2i32(x == 2)
	f = S
	goto m
n:
	T = aQ
	goto o
p:
	c = x
	U = y
	g = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	if aR == 0 {
		goto z
	}
	d = U
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	l = d
	n = g
C:
	aV = m.G1
	W = 0
	if base.B2i32(aV == W)|base.B2i32(e == W) != 0 {
		goto D
	}
	A = c
E:
	br = m.G1
	if br == 0 {
		goto F
	}
G:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	h = A
	p = l
	i = n
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	q = h
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	ah = p
N:
	F = q
	G = ah
	H = i
	goto q
z:
	V = 1
	if c&V != 0 {
		O = c >> (uint(V) % 32)
		goto c
	}
	d = base.B2i32(c == 0)
	goto A
B:
	if d != 0 {
		h = c
		p = d
		i = g
		goto b
	}
	if c&2 != 0 {
		h = c
		p = d
		i = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aT&31 - 4 {
	case 0:
	default:
		h = c
		p = d
		i = g
		goto b
	case 6:
		B = c
		am = d
		an = g
		goto u
	}
	P = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto O
	}
	if base.F64_gt(P, float64(-2.147483649e+09)) != 0 {
		O = base.I32_trunc_sat_f64_s(P)
		goto c
	}
O:
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	l = aU
	n = f + 16
	goto C
D:
	X = 0
	aW = m.G1
	if aW == 2 {
		goto P
	}
	o = n
	Z = X
Q:
	a3 = m.G1
	if a3 == 2 {
		goto R
	}
	aa = X
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	z = Z
U:
	bc = m.G1
	ab = 0
	if base.B2i32(bc == ab)|base.B2i32(aa == ab) != 0 {
		goto V
	}
W:
	bf = m.G1
	if bf == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G1
	if bq == 1 {
		s = c
		t = l
		u = n
		v = 0
		goto a
	}
	A = ae
	goto E
P:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = a1
	Z = a2
	goto Q
Y:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ae = 0
	goto d
R:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = a9
	goto S
T:
	bb = m.G0
	E = bb - 16
	m.G0 = E
	cK = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(E))) = cK
	z = E
	goto U
V:
	m.StepsLeft = b - 1
	bd = Fn5798(m, o, 24, 16847858, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto Y
	}
	goto W
X:
	m.StepsLeft = b - 1
	ac = Fn8195(m, o, 32)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto Z
	}
aa:
	m.G0 = z + 16
	ae = o
	goto d
Z:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bg)
	goto aa
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, l, 16819130, f)
	a = m.M
	b = m.StepsLeft
	af = 1
	bt = m.G1
	if bt == af {
		s = A
		t = l
		u = n
		v = af
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	bw = Fn4451(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		s = h
		t = p
		u = i
		v = 2
		goto a
	}
	q = bw
	goto L
M:
	ag = base.B2i32(q != 2)
	if q != 2 {
		c = q
		U = ag
		g = i
		goto y
	}
	ah = ag
	goto N
r:
	ai = 2
	bA = m.G1
	if bA == ai {
		goto ab
	}
	I = ai
	J = 16819297
ac:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	ak = 0
ae:
	if base.B2i32(bH == 0)|base.B2i32(ak == 0) != 0 {
		goto af
	}
ag:
	bQ = m.G1
	if bQ == 0 {
		goto ah
	}
ai:
	b0 = m.G1
	if b0 == 1 {
		s = F
		t = G
		u = H
		v = 3
		goto a
	}
	goto s
ab:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	bG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	I = bF
	J = bG
	goto ac
aj:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(al))) = I
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	goto ai
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2389(m, I, J, 16848005)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b3 = m.G1
	if b3 == 2 {
		goto ak
	}
	K = 0
	r = B
al:
	ca = m.G1
	if ca == 2 {
		goto am
	}
	L = k
an:
	ch = m.G1
	ap = 0
	if base.B2i32(ch == ap)|base.B2i32(L == ap) != 0 {
		goto ao
	}
	j = K
ap:
	ck = m.G1
	if ck == 0 {
		goto aq
	}
	N = r
ar:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto as
	}
at:
	cp = m.G1
	if cp == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		s = B
		t = am
		u = an
		v = 4
		goto a
	}
	ax = aw
	goto w
ak:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	K = b9
	r = b8
	goto al
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = au
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(av))) = at
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = as
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aw = 0
	goto e
am:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	L = cg
	goto an
ao:
	m.StepsLeft = b - 1
	ci = Fn1646(m, r, 16844216)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		as = K
		at = r
		au = 0
		goto f
	}
	j = ci
	goto ap
aq:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cl&32 != 0 {
		goto av
	}
	if 2147483648 < uint32(j) {
		goto g
	}
	aq = 0 - j
aw:
	aw = aq
	goto e
g:
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	N = cm
	goto ar
av:
	if 0 <= j {
		aq = j
		goto aw
	}
	goto g
as:
	m.StepsLeft = b - 1
	Fn2345(m, N, 16944231, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	co = m.G1
	if co == ar {
		as = j
		at = N
		au = ar
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = f + 48
	m.StepsLeft = b
	return O
}
func Fn4361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, b2, b3, b4, b5, b6, F, b7, b8, b9, n, f, aE, ca, cb, cc int32
	var cd, ce, cf, cg, l, ch, ci, aF, d, aa, cj, aG, aH, ck, cl, aI int32
	var G, z, cm, aJ, cn, co, cp, cq, A, cr, ab, cs, ct, ac, cu, ad int32
	var H, cv, cw, cx, cy, cz, cA, aK, cB, I, cC, cD, cE, cF, cG, cH int32
	var cI, ae, cJ, aL, cK, cL, cM, aM, aN, cN, aO, cO, cP, cQ, aP, cR int32
	var cS, cT, cU, cV, cW, aQ, cX, cY, cZ, c0, af, aR, c1, ag, aS, J int32
	var aT, c2, K, aU, ah, aV, aW, aX, aY, ai, L, aZ, a0, a1, aj, N int32
	var a2, a3, ak, a4, a5, O, a6, a7, a8, a9, al, am, c3, ba, c4, j int32
	var P, c5, an, c6, c7, c8, c9, da, o, db, dc, dd, de, df, dg, ao int32
	var Q, R, S, bb, bc, dh, di, dj, dk, dl, dm, dn, ap, do, dp, aq int32
	var bd, dq, dr, ds, T, U, ar, dt, be, bf, du, dv, k, dw, dx, bg int32
	var V, W, as, dy, bh, bi, bj, dz, bk, bl, bm, bn, dA, bo, dB, dC int32
	var bp, bq, br, bs, dD, dE, dF, dG, dH, dI, p, dJ, dK, dL, bt, dM int32
	var e, dN, dO, dP, dQ, B, q, dR, bu, bv, dS, bw, dT, dU, dV, dW int32
	var dX, dY, dZ, bx, d0, d1, d2, d3, d4, d5, d6, by, d7, d8, at, d9 int32
	var bz, bA, ea, eb, ec, ed, ee, ef, eg, bB, eh, ei, ej, ek, el, em int32
	var en, r, s, t, eo, ep, eq, er, es, et, X, eu, ev, ew int32
	var ex, u, ey, ez, au, eA, v, bC, bD, bE, bF, bG, bH, C, c, g float64
	var bI, bJ, bK, bL, bM, h, w, bN, bO, bP, i, D, bQ, x float64
	var E, av, y, bR, bS, bT, bU, aw, bV, bW, bX, ax, ay, az, bY, bZ int64
	var aA, aB, Y, aC, b0, aD, b1 int64
	Z = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	n = l0
	f = l1
	aE = Z
	u = float64(0)
p:
	ca = m.G1
	if ca == 2 {
		goto q
	}
	l = Z
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	d = aE
	aa = Z
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	aH = aa
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	G = n
	z = f
x:
	cm = m.G1
	aJ = 0
	if base.B2i32(cm == aJ)|base.B2i32(l == aJ) != 0 {
		goto y
	}
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	A = G
B:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	ac = z
D:
	cu = m.G1
	if cu == 0 {
		B = A
		q = ac
		D = u
		goto b
	}
	ad = A
	H = ac
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	bH = u
G:
	af = ad
	aR = H
	C = bH
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	aS = aR
J:
	J = af
	aT = aS
	c = C
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	a8 = J
	a9 = aT
	bP = c
M:
	al = a8
	am = a9
	i = bP
f:
	c3 = m.G1
	if c3 == 0 {
		goto N
	}
	j = al
	P = am
O:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
	e = P
Q:
	dN = m.G1
	if dN == 0 {
		goto R
	}
S:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	B = j
	q = e
	D = i
b:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	bu = B
	bv = q
	bQ = D
W:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
Y:
	en = m.G1
	if en == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ex = *(*float64)(unsafe.Add(a, uint32(F)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	n = b7
	f = b8
	aE = b9
	u = ex
	goto p
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = t
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = s
	*(*float64)(unsafe.Add(a, uint32(X)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = d
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = b
	return 0
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	l = cg
	goto r
s:
	ci = m.G0
	aF = ci - 16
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
	aT = aG
	c = base.F64_convert_i32_s(aG)
	goto K
w:
	if aH != 0 {
		goto g
	}
	if f&2 != 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cl&31 - 4 {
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
	ey = *(*float64)(unsafe.Add(a, uint32(aI)))
	af = n
	aR = aI
	C = ey
	goto H
y:
	m.StepsLeft = b - 1
	Fn4236(m, G, z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = G
		s = z
		x = u
		t = 0
		goto a
	}
	goto z
A:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = cq
	goto B
C:
	ab = 1
	m.StepsLeft = b - 1
	cs = Fn6978(m, A, 37, ab, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == ab {
		r = A
		s = z
		x = u
		t = ab
		goto a
	}
	ac = cs
	goto D
F:
	cw = m.G1
	if cw == 2 {
		goto ab
	}
	I = H
	au = float64(0)
ac:
	cC = m.G1
	if cC == 2 {
		goto ad
	}
	ae = 0
ae:
	cJ = m.G1
	aL = 0
	if base.B2i32(cJ == aL)|base.B2i32(ae == aL) != 0 {
		goto af
	}
	v = au
ag:
	cL = m.G1
	cM = m.G1
	if cM != 0 {
		goto ah
	}
	aM = base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000)))
ai:
	if aM != 0 {
		goto aj
	}
	aN = 1
ak:
	if aN != 0 {
		goto al
	}
	bE = v
am:
	cQ = m.G1
	if cQ == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c0 = m.G1
	if c0 == 1 {
		r = ad
		s = H
		x = u
		t = 2
		goto a
	}
	bH = bG
	goto G
ab:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	ez = *(*float64)(unsafe.Add(a, uint32(aK)+4))
	I = cB
	au = ez
	goto ac
i:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aP
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = I
	*(*float64)(unsafe.Add(a, uint32(aQ)+4)) = bF
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	bG = float64(0)
	goto h
ad:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ae = cI
	goto ae
af:
	m.StepsLeft = b - 1
	eA = Fn1651(m, I)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		bF = au
		aP = 0
		goto i
	}
	v = eA
	goto ag
ah:
	aM = I
	goto ai
aj:
	aN = cL
	goto ak
al:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ae == 1) != 0 {
		goto ao
	}
ap:
	cP = m.G1
	if cP != 0 {
		goto aq
	}
	if base.F64_lt(v, float64(0)) != 0 {
		goto ar
	}
	bC = math.Float64frombits(uint64(0x7ff0000000000000))
as:
	bD = bC
at:
	bE = bD
	goto am
ao:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cO = m.G1
	if cO == aO {
		bF = v
		aP = aO
		goto i
	}
	goto ap
aq:
	bD = v
	goto at
ar:
	bC = math.Float64frombits(uint64(0xfff0000000000000))
	goto as
an:
	bG = bE
	goto h
I:
	ag = base.F64_ne(C, C)
	if ag != 0 {
		al = af
		am = ag
		i = C
		goto f
	}
	aS = ag
	goto J
L:
	K = base.F64_eq(c, float64(0))
	if K != 0 {
		bu = J
		bv = K
		bQ = c
		goto W
	}
	g = *(*float64)(unsafe.Add(a, uint32(J+12)))
	if base.F64_eq(g, float64(0)) != 0 {
		w = g
		goto d
	}
	bI = base.F64_abs(c)
	bJ = math.Float64frombits(uint64(0x7ff0000000000000))
	bK = base.F64_abs(g)
	if base.F64_eq(bI, bJ)&base.F64_ne(bK, bJ) != 0 {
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
	aU = 2047
	ah = base.I32_wrap_i64(int64(uint64(y)>>52)) & aU
	if ah != aU {
		goto au
	}
j:
	bL = base.F64_mul(g, c)
	h = base.F64_div(bL, bL)
c:
	if base.F64_eq(bI, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		w = h
		goto d
	}
	if base.F64_eq(bK, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto av
	}
	w = h
d:
	a6 = base.F64_lt(base.F64_mul(c, w), float64(0))
	if a6 != 0 {
		goto aw
	}
	bN = w
ax:
	al = a6
	am = K
	i = bN
	goto f
av:
	a7 = base.F64_lt(base.F64_mul(c, h), float64(0))
	if a7 != 0 {
		goto ay
	}
	bO = h
az:
	a8 = a7
	a9 = K
	bP = bO
	goto M
au:
	bR = y << 1
	if uint64(bR) <= uint64(av) {
		goto aA
	}
	aV = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if ah == 0 {
		goto aB
	}
	L = ah
	aw = y&4503599627370495 | 4503599627370496
aC:
	if aV == 0 {
		goto aD
	}
	N = aV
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
	if av == bR {
		goto aH
	}
	bM = g
aI:
	h = bM
	goto c
aH:
	bM = base.F64_mul(g, float64(0))
	goto aI
aB:
	aW = 0
	bS = y << 12
	if 0 <= bS {
		goto aJ
	}
	ai = aW
aK:
	L = ai
	aw = y << (uint(base.I64_extend_i32_u(1-ai)) % 64)
	goto aC
aJ:
	bT = bS
	aX = aW
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX - 1
	bU = bT << 1
	if 0 <= bU {
		bT = bU
		aX = aY
		goto aL
	}
	ai = aY
	goto aK
aD:
	aZ = 0
	bV = E << 12
	if 0 <= bV {
		goto aM
	}
	aj = aZ
aN:
	N = aj
	ax = E << (uint(base.I64_extend_i32_u(1-aj)) % 64)
	goto aE
aM:
	bW = bV
	a0 = aZ
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 - 1
	bX = bW << 1
	if 0 <= bX {
		bW = bX
		a0 = a1
		goto aO
	}
	aj = a1
	goto aN
aF:
	ay = aw
	a2 = L
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = ay - ax
	if az < 0 {
		bY = ay
		goto l
	}
	if az != 0 {
		bY = az
		goto l
	}
	h = base.F64_mul(g, float64(0))
	goto c
aQ:
	aA = bZ
	ak = N
	goto aG
l:
	bZ = bY << 1
	a3 = a2 - 1
	if N < a3 {
		ay = bZ
		a2 = a3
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
	b1 = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(1-O)) % 64))
aU:
	h = base.F64_reinterpret_i64(b1 | y&int64(-9223372036854775807-1))
	goto c
aR:
	aC = Y
	a4 = ak
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = a4 - 1
	b0 = aC << 1
	if uint64(aC) < 2251799813685248 {
		aC = b0
		a4 = a5
		goto aV
	}
	aD = b0
	O = a5
	goto aS
aT:
	b1 = aD - 4503599627370496 | base.I64_extend_i32_u(O)<<52
	goto aU
aw:
	bN = base.F64_add(c, w)
	goto ax
ay:
	bO = base.F64_add(c, h)
	goto az
N:
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ba
	c4 = *(*int32)(unsafe.Add(a, _consts[62]))
	j = ba
	P = c4
	goto O
P:
	an = 0
	c6 = m.G1
	if c6 == 2 {
		goto aW
	}
	ao = j
	Q = P
	R = 4
	S = 20
	bb = an
	bc = an
aX:
	dh = m.G1
	if dh == 2 {
		goto aY
	}
	ap = an
aZ:
	do = m.G1
	if do == 0 {
		goto a0
	}
	T = ao
	U = bb
	ar = bc
a1:
	dt = m.G1
	be = 0
	if base.B2i32(dt == be)|base.B2i32(ap == be) != 0 {
		goto a2
	}
	k = T
a3:
	dw = m.G1
	dx = m.G1
	if dx != 0 {
		goto a4
	}
	bg = *(*int32)(unsafe.Add(a, uint32(U)+12))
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
	bi = V
	bj = bg
a5:
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bk = bi
	bl = bj
	bm = base.B2i32(dz&64 == 0)
a6:
	if bm != 0 {
		goto a7
	}
	bn = 1
a8:
	if bn != 0 {
		goto a9
	}
ba:
	dC = m.G1
	if dC == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dM = m.G1
	if dM == 1 {
		r = j
		s = P
		x = i
		t = 3
		goto a
	}
	e = bt
	goto Q
aW:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 24
	da = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	de = *(*int32)(unsafe.Add(a, uint32(o)+16))
	df = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = db
	Q = dg
	R = dc
	S = dd
	bb = de
	bc = df
	goto aX
n:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bs
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ar
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	bt = 0
	goto m
aY:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	ap = dn
	goto aZ
a0:
	dp = m.G0
	aq = dp - 16
	m.G0 = aq
	bd = 12
	dq = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+bd)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+328)))
	T = ds
	U = aq
	ar = aq + bd
	goto a1
a2:
	bf = 1
	m.StepsLeft = b - 1
	du = Fn2812(m, T, Q, R, bf, S, ar)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bf {
		bp = T
		bq = R
		br = S
		bs = 0
		goto n
	}
	k = du
	goto a3
a4:
	bk = R
	bl = S
	bm = Q
	goto a6
e:
	W = int32(uint32(bg-12) >> 2)
	as = 127
	dy = base.B2i32(uint32(W) < uint32(as))
	if uint32(W) < uint32(as) {
		goto bc
	}
	bh = as
bd:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bh<<19 | 1610612736
	bi = dy
	bj = W
	goto a5
bc:
	bh = W
	goto bd
a7:
	bn = dw
	goto a8
a9:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ap == 1) != 0 {
		goto be
	}
bf:
	goto ba
be:
	m.StepsLeft = b - 1
	Fn2813(m, k)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dB = m.G1
	if dB == bo {
		bp = k
		bq = bk
		br = bl
		bs = bo
		goto n
	}
	goto bf
bb:
	m.G0 = U + 16
	bt = k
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
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dO&8 != 0 {
		B = j
		q = e
		D = i
		goto b
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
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
	bw = 0
	dT = m.G1
	if dT == 2 {
		goto bg
	}
	bx = bw
bh:
	d0 = m.G1
	if d0 == 2 {
		goto bi
	}
	by = bw
bj:
	d7 = m.G1
	if d7 == 0 {
		goto bk
	}
	at = bx
bl:
	d9 = m.G1
	bz = 0
	if base.B2i32(d9 == bz)|base.B2i32(by == bz) != 0 {
		goto bm
	}
bn:
	eb = m.G1
	if eb == 0 {
		goto bo
	}
bp:
	em = m.G1
	if em == 1 {
		r = bu
		s = bv
		x = bQ
		t = 5
		goto a
	}
	goto Y
bg:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bx = dZ
	goto bh
bq:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bA
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bB
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = at
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bB
	goto bp
bi:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = d6
	goto bj
bk:
	d8 = *(*int32)(unsafe.Add(a, _consts[63]))
	at = d8
	goto bl
bm:
	bA = 0
	m.StepsLeft = b - 1
	Fn2345(m, at, 16921984, bA)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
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
func Fn4678(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, V, W, X, Y, Z, k, aa, ab, ac, b, e, t, ad, ae, af int32
	var ag, ah, ai, aj, f, ak, al, u, v, c, w, am, x, an, y, ao int32
	var z, l, ap, A, aq, ar, B, as, C, at, D, au, E, n, av, F int32
	var aw, ax, G, ay, H, az, I, aA, J, o, aB, aC, aD, K, aE, L int32
	var aF, N, aG, O, p, aH, aI, aJ, P, aK, Q, aL, R, aM, S, q int32
	var aN, aO, aP, r, aQ, aR, aS, T, aT, U, g, aU, h, i, aV, aW int32
	var aX, aY, aZ, a0, s, a1, a2, a3 int32
	j = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	b = l0
	e = l1
	t = j
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = j
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	c = t
	w = j
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	l = e
j:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(f == A) != 0 {
		goto k
	}
l:
	ar = m.G1
	if ar == 0 {
		g = 6
		goto b
	}
	B = l
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	n = B
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	ax = m.G1
	if ax == 0 {
		g = 6
		goto b
	}
	G = n
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	o = G
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	aD = m.G1
	if aD == 0 {
		g = 6
		goto b
	}
	K = o
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	p = K
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		g = 6
		goto b
	}
	P = p
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	q = P
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	aP = m.G1
	if aP == 0 {
		g = 6
		goto b
	}
	r = q
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	T = b
I:
	aT = m.G1
	if aT != 0 {
		goto J
	}
	U = 0
K:
	g = U
b:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b = aa
	e = ab
	t = ac
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = i
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	m.StepsLeft = d
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	f = aj
	goto f
g:
	al = m.G0
	u = al - 16
	m.G0 = u
	if uint32(e) <= 174 {
		goto M
	}
	v = int32(uint32(e)>>1) & 7
N:
	c = u
	w = v
	goto h
M:
	v = -1
	goto N
i:
	switch w {
	case 0:
		r = e
		goto G
	case 1:
		B = e
		goto m
	default:
		P = e
		goto B
	case 3:
		G = e
		goto r
	case 5:
	case 6:
		K = e
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	an = *(*int32)(unsafe.Add(a, uint32(b+40)))
	y = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an - y
	ao = *(*int32)(unsafe.Add(a, uint32(b+48)))
	z = ao - y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	l = z
	goto j
k:
	m.StepsLeft = d - 1
	Fn4572(m, b, c, 17996032)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		h = l
		i = 0
		goto a
	}
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	at = *(*int32)(unsafe.Add(a, uint32(b+40)))
	D = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at - D
	au = *(*int32)(unsafe.Add(a, uint32(b+48)))
	E = au - D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	n = E
	goto o
p:
	m.StepsLeft = d - 1
	Fn4572(m, b, c, 17996080)
	a = m.M
	d = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		h = n
		i = F
		goto a
	}
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	az = *(*int32)(unsafe.Add(a, uint32(b+40)))
	I = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az - I
	aA = *(*int32)(unsafe.Add(a, uint32(b+48)))
	J = aA - I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	o = J
	goto t
u:
	m.StepsLeft = d - 1
	Fn4572(m, b, c, 17996128)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		h = o
		i = 2
		goto a
	}
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	aF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	N = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF - N
	aG = *(*int32)(unsafe.Add(a, uint32(b+48)))
	O = aG - N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	p = O
	goto y
z:
	m.StepsLeft = d - 1
	Fn4572(m, b, c, 17996176)
	a = m.M
	d = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		h = p
		i = 3
		goto a
	}
	goto A
C:
	Q = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	aL = *(*int32)(unsafe.Add(a, uint32(b+40)))
	R = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL - R
	aM = *(*int32)(unsafe.Add(a, uint32(b+48)))
	S = aM - R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	q = S
	goto D
E:
	m.StepsLeft = d - 1
	Fn4572(m, b, c, 16863441)
	a = m.M
	d = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		h = q
		i = 4
		goto a
	}
	goto F
H:
	m.StepsLeft = d - 1
	aR = Fn4680(m, b, r)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = r
		i = 5
		goto a
	}
	T = aR
	goto I
J:
	U = T
	goto K
L:
	m.G0 = c + 16
	m.StepsLeft = d
	return g
}
func Fn4686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aF, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, aQ, d, n int32
	var P, Q, y, R, z, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, S int32
	var T, A, q, c, a0, r, e, U, V, a1, a2, a3, h, s, a4, t int32
	var a5, W, a6, X, a7, Y, Z, aa, a8, B, ab, ac, ad, ae, af, ag int32
	var C, D, a9, ah, E, u, ba, v, f, ai, aj, bb, bc, bd, i, w int32
	var be, x, bf, ak, bg, al, bh, am, an, ao, bi, F, ap, aq, ar, as int32
	var at, au, av, aw, bj, ax, ay, G, bk, H, j, az, aA, bl, bm, bn int32
	var o, I, bo, bp, bq, br, aB, aC, aD, bs, aE, bt, bu, J, K, L int32
	var N, O, bv, bw, bx, by, bz, bA, k, bB, bC, bD int32
	l = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	d = l0
	n = l1
	P = l
	Q = l
	y = l
	R = l
	z = l
e:
	aR = m.G1
	if aR == 2 {
		goto f
	}
	p = l
g:
	aY = m.G1
	if aY == 0 {
		goto h
	}
	A = P
	q = Q
	c = R
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	r = z
k:
	e = A
	U = q
	V = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	h = U
	s = V
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	t = s
p:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(p == W) != 0 {
		goto q
	}
r:
	X = t
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	ac = e
	ad = h
	ae = X
u:
	af = ac
	ag = ad
	C = ae
	D = r
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	E = af
	u = ag
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	v = D
z:
	f = E
	ai = u
	aj = C
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto B
	}
	i = ai
	w = aj
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	x = w
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto F
	}
G:
	al = x
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	aq = f
	ar = i
	as = al
J:
	at = aq
	au = ar
	av = as
	aw = v
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	ay = at
	G = au
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	H = aw
O:
	j = ay
	az = G
	aA = av
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	o = az
	I = aA
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
T:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
b:
	br = m.G1
	if br == 0 {
		goto V
	}
c:
	bu = m.G1
	if bu == 0 {
		goto W
	}
X:
	m.StepsLeft = b
	return
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aK
	n = aQ
	P = aL
	Q = aM
	y = aN
	R = aO
	z = aP
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = O
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = b
	return
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	p = aX
	goto g
h:
	aZ = m.G0
	S = aZ - 48
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, uint32(n+8)))
	A = T
	q = base.B2i32(uint32(T) < 2)
	c = S
	goto i
j:
	if q != 0 {
		af = A
		ag = q
		C = y
		D = z
		goto v
	}
	r = d + 241
	goto k
m:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = a3
	s = base.B2i32(a2&1 == 0)
	goto n
o:
	if s != 0 {
		X = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16862650
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15447
	t = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16973887, t)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		J = e
		K = h
		L = t
		N = r
		O = 0
		goto a
	}
	goto r
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = 0
	aa = base.B2i32(Y == Z)
	if aa == Z {
		goto Y
	}
	B = aa
Z:
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	ab = base.B2i32(1 < uint32(h))
	if 1 < uint32(h) {
		e = h
		U = ab
		V = B
		goto l
	}
	ac = h
	ad = ab
	ae = B
	goto u
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn2967(m, Y)
	a = m.M
	b = m.StepsLeft
	B = a8 << 2
	goto Z
w:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	E = ah
	u = base.B2i32(uint32(ah) < 2)
	goto x
y:
	if u != 0 {
		at = E
		au = u
		av = C
		aw = D
		goto K
	}
	v = d + 241
	goto z
B:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	i = bd
	w = base.B2i32(bc&1 == 0)
	goto C
D:
	if w != 0 {
		al = w
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16862650
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15447
	x = c + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16973887, x)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bg = m.G1
	if bg == ak {
		J = f
		K = i
		L = x
		N = v
		O = ak
		goto a
	}
	goto G
I:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = 0
	ao = base.B2i32(am == an)
	if ao == an {
		goto aa
	}
	F = ao
ab:
	m.StepsLeft = b - 1
	Fn2967(m, f)
	a = m.M
	b = m.StepsLeft
	ap = base.B2i32(1 < uint32(i))
	if 1 < uint32(i) {
		f = i
		ai = ap
		aj = F
		goto A
	}
	aq = i
	ar = ap
	as = F
	goto J
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn2967(m, am)
	a = m.M
	b = m.StepsLeft
	F = bi << 2
	goto ab
L:
	ax = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ay = ax
	G = base.B2i32(uint32(ax) < 2)
	goto M
N:
	if G != 0 {
		goto c
	}
	H = d + 241
	goto O
Q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	o = bn
	I = base.B2i32(bm&1 == 0)
	goto R
S:
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16862650
	*(*int32)(unsafe.Add(a, uint32(c))) = 15447
	goto T
U:
	m.StepsLeft = b - 1
	Fn4557(m, d, 16973887, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		J = j
		K = o
		L = I
		N = H
		O = 2
		goto a
	}
	goto b
V:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = 0
	aD = base.B2i32(aB == aC)
	if aD == aC {
		goto ac
	}
	aE = aD
ad:
	m.StepsLeft = b - 1
	Fn2967(m, j)
	a = m.M
	b = m.StepsLeft
	bt = base.B2i32(1 < uint32(o))
	if 1 < uint32(o) {
		j = o
		az = bt
		aA = aE
		goto P
	}
	goto c
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn2967(m, aB)
	a = m.M
	b = m.StepsLeft
	aE = bs << 2
	goto ad
W:
	m.StepsLeft = b - 1
	Fn2967(m, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 48
	goto X
}
func Fn4733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var c, v, aA, aB, aC, w, aD, aE, n, bI, bJ, bK, bL, bM, bN, bO int32
	var o, bP, bQ, aF, bR, bS, aG, bT, p, x, q, y, r, bU, aH, bV int32
	var bW, j, bX, z, bY, bZ, aI, ac, b0, k, b1, b2, b3, b4, b5, f int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, d, s, ad, A, ae, aJ, aK int32
	var aL, af, cf, cg, ch, ci, cj, ck, cl, ag, cm, cn, aM, co, cp, cq int32
	var aN, aO, cr, cs, B, C, ah, ai, ct, aP, cu, cv, aQ, cw, aR, cx int32
	var cy, aS, cz, cA, cB, D, aj, ak, al, cC, cD, aT, cE, aU, cF, aV int32
	var aW, aX, aY, aZ, cG, cH, cI, cJ, cK, cL, g, cM, cN, cO, a0, cP int32
	var cQ, l, cR, am, a1, a2, cS, cT, a3, a4, E, F, t, G, cU, a5 int32
	var cV, H, I, cW, cX, cY, cZ, c0, c1, an, c2, c3, c4, J, ao, ap int32
	var c5, c6, c7, c8, c9, da, db, dc, a6, a7, dd, de, a8, df, dg, dh int32
	var di, dj, dk, dl, aq, dm, dn, do, a9, dp, ar, dq, ba, bb, dr, bc int32
	var as, bd, ds, be, bf, dt, at, bg, K, L, u, au, av, du, bh, N int32
	var bi, dv, O, P, Q, dw, dx, dy, dz, dA, dB, aw, dC, dD, dE, R int32
	var ax, ay, dF, dG, dH, dI, dJ, dK, dL, dM, bj, bk, dN, dO, bl, dP int32
	var dQ, dR, dS, dT, dU, dV, az, dW, dX, dY, bm, dZ, S, d0, d1, d2 int32
	var bn, bo, bp, d3, d4, bq, br, bs, bt, d5, T, d6, U, V, W, X int32
	var Y, Z, aa, ab, d7, d8, d9, ea, eb, ec, h, ed, ee, ef int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto g
	}
	c = l0
	v = l1
	aA = i
	aB = i
	aC = i
	w = i
	aD = i
	aE = i
	n = i
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	o = i
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	p = aA
	x = aB
	q = aC
	y = aD
	r = aE
l:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(o == aH) != 0 {
		goto m
	}
	j = y
n:
	bX = m.G1
	if bX != 0 {
		goto o
	}
	z = base.B2i32(0 < j)
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	ac = v
r:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	l = ac
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	E = p
	F = z
	t = q
	G = w
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	H = E
	I = F
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ar = H
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
D:
	ba = ar
	bb = I
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	K = ba
	L = bb
	u = t
	au = G
	av = n
G:
	du = m.G1
	if du == 0 {
		goto H
	}
	O = K
	P = L
	Q = au
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	S = O
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	bn = S
	bo = P
	bp = Q
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	bq = bn
O:
	br = bq
	bs = bo
	bt = bp
P:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
R:
	T = l
b:
	d6 = m.G1
	if d6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 36
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bz
	v = bH
	aA = bA
	aB = bB
	aC = bC
	w = bD
	aD = bE
	aE = bF
	n = bG
	goto h
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ab
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 36
	m.StepsLeft = b
	return 0
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	o = bO
	goto j
k:
	bQ = m.G0
	aF = bQ - 16
	m.G0 = aF
	bR = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bS = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aG = c + 156
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = aG
	x = bS - 1
	q = bR
	y = bT
	r = aF
	goto l
m:
	m.StepsLeft = b - 1
	bV = Fn1960(m, x, q, y)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		U = v
		V = p
		W = x
		X = q
		Y = w
		Z = y
		aa = n
		ab = 0
		goto a
	}
	j = bV
	goto n
o:
	z = x
	goto p
q:
	if z != 0 {
		l = v
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	ac = aI
	goto r
s:
	k = 0
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	d = c
	s = k
	ad = 16932416
	A = r
	ae = k
	aJ = k
	aK = k
	aL = k
	af = k
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	ag = k
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	B = s
	C = aJ
	ah = aK
	ai = aL
Y:
	ct = m.G1
	aP = 0
	if base.B2i32(ct == aP)|base.B2i32(ag == aP) != 0 {
		goto Z
	}
	aQ = B
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	D = d
	aj = aQ
	ak = ae
	al = af
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ag == 1) != 0 {
		goto ad
	}
	aU = D
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
c:
	a0 = 1
	cP = m.G1
	if cP == a0 {
		U = ac
		V = p
		W = z
		X = q
		Y = w
		Z = j
		aa = n
		ab = a0
		goto a
	}
	goto t
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 36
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
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = b6
	s = ce
	ad = b7
	A = b8
	ae = b9
	aJ = ca
	aK = cb
	aL = cc
	af = cd
	goto U
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 36
	goto c
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ag = cl
	goto W
X:
	cn = m.G0
	aM = cn - 16
	m.G0 = aM
	if s != 0 {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aN = cp - cq
	aO = d + 144
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+180)))
	B = cs
	C = aM
	ah = aN
	ai = cr
	goto Y
ag:
	co = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aN = co
	aO = s + 8
	goto ah
Z:
	m.StepsLeft = b - 1
	cu = Fn3384(m, B)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aV = d
		aW = B
		aX = ae
		aY = af
		aZ = 0
		goto d
	}
	aQ = cu
	goto aa
ab:
	aR = d + 240
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	cy = cx | 4096
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aS = d + 260
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	cA = *(*int32)(unsafe.Add(a, uint32(d+152)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+156)))
	D = cB
	aj = aS
	ak = cz
	al = cA
	goto ac
ad:
	m.StepsLeft = b - 1
	cD = Fn2344(m, ak, al, ai, ah, D, ad, A)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cE = m.G1
	if cE == aT {
		aV = D
		aW = aj
		aX = ak
		aY = al
		aZ = aT
		goto d
	}
	aU = cD
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU
	m.G0 = C + 16
	goto c
u:
	T = -1
	goto b
w:
	am = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
	a2 = c + 124
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(cS+a1))) = uint8(l)
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = c + 108
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a3
	F = a4
	t = a2
	G = base.B2i32(cT < a4)
	goto x
y:
	if G != 0 {
		ba = E
		bb = F
		goto E
	}
	a5 = F << 1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	H = cV
	I = a5
	goto z
A:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	J = H
	ao = I
	ap = 1
aj:
	c5 = m.G1
	c6 = m.G1
	if c6 == 2 {
		goto ak
	}
	a6 = 0
al:
	if base.B2i32(c5 == 0)|base.B2i32(a6 == 0) != 0 {
		goto am
	}
	a8 = J
an:
	df = m.G1
	if df == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dp = m.G1
	if dp == 1 {
		U = l
		V = H
		W = I
		X = t
		Y = G
		Z = j
		aa = n
		ab = 2
		goto a
	}
	ar = a9
	goto B
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	J = c2
	ao = c3
	ap = c4
	goto aj
ap:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a7
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	a9 = 0
	goto e
ak:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a6 = dc
	goto al
am:
	a7 = 0
	m.StepsLeft = b - 1
	dd = Fn2965(m, J, ao, ap, a7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto ap
	}
	a8 = dd
	goto an
ao:
	a9 = a8
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	goto D
F:
	bc = 1
	as = j - bc
	bd = c + 40
	ds = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = as + ds
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if j == bc {
		T = l
		goto b
	}
	bf = c + 104
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	at = as + dt
	*(*int32)(unsafe.Add(a, uint32(bf))) = at
	bg = *(*int32)(unsafe.Add(a, uint32(c+108)))
	K = bg
	L = at
	u = as
	au = be
	av = base.B2i32(at < bg)
	goto G
H:
	if av != 0 {
		bn = K
		bo = L
		bp = au
		goto M
	}
	bh = K
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = bh << 1
	if N <= L {
		bh = N
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c+108))) = N
	bi = c + 124
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	O = N
	P = bi
	Q = dv
	goto I
J:
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	R = Q
	ax = O
	ay = 1
as:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto at
	}
	bj = 0
au:
	if base.B2i32(dF == 0)|base.B2i32(bj == 0) != 0 {
		goto av
	}
	bl = R
aw:
	dP = m.G1
	if dP == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dZ = m.G1
	if dZ == 1 {
		U = l
		V = O
		W = P
		X = u
		Y = Q
		Z = j
		aa = av
		ab = 3
		goto a
	}
	S = bm
	goto K
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	R = dC
	ax = dD
	ay = dE
	goto as
ay:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(az))) = R
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bm = 0
	goto f
at:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bj = dM
	goto au
av:
	bk = 0
	m.StepsLeft = b - 1
	dN = Fn2965(m, R, ax, ay, bk)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto ay
	}
	bl = dN
	goto aw
ax:
	bm = bl
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	d1 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	br = S
	bs = d2
	bt = d1
	goto P
N:
	d4 = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bq = d4
	goto O
Q:
	if u == 0 {
		T = l
		goto b
	}
	base.MemoryCopy(m, br+(bs-u), bt-j+1, u)
	goto R
S:
	m.G0 = r + 16
	m.StepsLeft = b
	return T
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, r, w, U, h, V, aw, W, X, Y, ax, Z int32
	var aa, ab, ac, bs, bt, bu, bv, bw, bx, by, x, bz, bA, ay, y, s int32
	var bB, az, i, aA, aB, k, l, o, aC, j, aD, t, z, e, n, bC int32
	var A, aE, bD, bE, bF, aF, B, bG, bH, aG, aH, aI, f, p, q, bI int32
	var aJ, ad, bJ, bK, bL, bM, bN, C, bO, bP, bQ, bR, ae, D, aK, aL int32
	var bS, bT, bU, bV, bW, bX, bY, aM, bZ, b0, af, ag, E, b1, aN, b2 int32
	var b3, aO, b4, b5, aP, b6, b7, b8, b9, ca, cb, F, cc, cd, ce, aQ int32
	var cf, G, cg, ch, ci, cj, ck, aR, cl, ah, H, cm, cn, aS, co, cp int32
	var cq, u, cr, aT, cs, ct, cu, aU, cv, I, cw, aV, aW, aX, aY, J int32
	var v, K, L, N, O, P, Q, R, S, T, cx, aZ, a0, ai, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, cy, cz, aj, cA, cB, cC, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, cD, cE, cF, cG, cH, cI, d, cJ int32
	var cK, cL int32
	_ = cn
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	r = l0
	w = l1
	U = l2
	h = l3
	V = g
	aw = g
	W = g
	X = g
	Y = g
	ax = g
	Z = g
	aa = g
	ab = g
	ac = g
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	x = g
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	y = aw
	s = ax
j:
	bB = m.G1
	if bB == 0 {
		goto k
	}
	i = y
	aA = Y
	aB = Z
	k = aa
	l = ab
	o = ac
l:
	aC = r
	j = U
	aD = V
	t = W
	z = X
	e = aA
	n = aB
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto n
	}
	f = aC
	p = aD
	q = z
o:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(x == aJ) != 0 {
		goto p
	}
	G = t
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	H = G
s:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	J = f
	v = j
	K = p
	L = i
	N = H
	O = q
	P = e
	Q = n
	R = k
	S = l
	T = o
a:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	aZ = J
	a0 = v
	ai = K
	a1 = L
	a2 = N
	a3 = O
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
	a8 = T
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	aj = aZ
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(x == 2) != 0 {
		goto A
	}
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 56
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = be
	w = br
	U = bf
	h = bg
	V = bh
	aw = bi
	W = bk
	X = bj
	Y = bl
	ax = bm
	Z = bn
	aa = bo
	ab = bp
	ac = bq
	goto f
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = av
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 56
	m.StepsLeft = b
	return 0
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	x = by
	goto h
i:
	bA = m.G0
	ay = bA - 16
	m.G0 = ay
	y = base.B2i32(h == 0)
	s = ay
	goto j
k:
	if y != 0 {
		J = r
		v = U
		K = V
		L = y
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = ac
		goto a
	}
	az = 0
	i = h + 12
	aA = az
	aB = az
	k = r + 68
	l = r + 80
	o = h + 20
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A&8192 == 0 {
		goto D
	}
	bF = base.B2i32(uint32(int32(uint32(A)>>15)&127) <= uint32(e))
	if uint32(int32(uint32(A)>>15)&127) <= uint32(e) {
		J = i
		v = j
		K = bF
		L = i
		N = t
		O = z
		P = e
		Q = n
		R = k
		S = l
		T = o
		goto a
	}
	aF = i
E:
	B = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bG&32 != 0 {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B+20)))
	aG = bH
G:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = 1
	f = B
	p = aH >> (uint(aI) % 32)
	q = aH | aI
	goto o
D:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	bD = base.B2i32(aE <= e)
	if aE <= e {
		J = bD
		v = j
		K = A
		L = i
		N = t
		O = z
		P = e
		Q = n
		R = k
		S = l
		T = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = bE
	goto E
F:
	aG = B + 12
	goto G
p:
	ad = 0
	bJ = m.G1
	if bJ == 2 {
		goto H
	}
	ae = w
	D = q
	aK = ad
	aL = ad
I:
	bS = m.G1
	if bS == 2 {
		goto J
	}
	aM = ad
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
	ag = aK
	E = aL
M:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(aM == aN) != 0 {
		goto N
	}
	aO = D
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		ak = f
		al = j
		am = p
		an = i
		ao = t
		ap = q
		aq = e
		ar = n
		as = k
		at = l
		au = o
		av = 0
		goto b
	}
	G = aQ
	goto q
H:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ae = bO
	D = bP
	aK = bR
	aL = bQ
	goto I
Q:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ag
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aQ = 0
	goto c
J:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aM = bY
	goto K
L:
	b0 = m.G0
	af = b0 - 16
	m.G0 = af
	ag = af + 12
	E = af
	goto M
N:
	m.StepsLeft = b - 1
	b2 = Fn3111(m, ae, D, ag)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto Q
	}
	aO = b2
	goto O
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.G0 = E + 16
	if aO != 0 {
		goto R
	}
	aP = 2
S:
	aQ = aP
	goto c
R:
	aP = b5
	goto S
r:
	if G&-3 != 0 {
		aZ = f
		a0 = j
		ai = p
		a1 = i
		a2 = G
		a3 = q
		a4 = e
		a5 = n
		a6 = k
		a7 = l
		a8 = o
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == ch {
		ah = 6
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if h != ci {
		ah = -1
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cj&32 != 0 {
		goto T
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aR = ck
U:
	cl = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	ah = cl
d:
	H = ah
	goto s
T:
	aR = f + 12
	goto U
t:
	m.StepsLeft = b - 1
	cn = Fn3127(m, w, q, H)
	a = m.M
	b = m.StepsLeft
	aS = 1
	co = m.G1
	if co == aS {
		ak = f
		al = j
		am = p
		an = i
		ao = H
		ap = q
		aq = e
		ar = n
		as = k
		at = l
		au = o
		av = aS
		goto b
	}
	goto u
v:
	cq = base.B2i32(p < j)
	if p < j {
		goto V
	}
	u = p
W:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if h != cr {
		goto X
	}
Y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ct&32 != 0 {
		goto Z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aU = cu
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	I = cv >> 1
	cw = base.B2i32(I < u)
	if I < u {
		goto ab
	}
	aV = I
ac:
	aW = I
	aX = aV
	aY = cw
ad:
	aC = aW
	j = aX
	aD = aY
	t = cq
	z = q
	e = e + 1
	n = n + 4
	goto m
V:
	u = j
	goto W
X:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = base.B2i32(aT != h)
	if aT != h {
		aW = f
		aX = u
		aY = cs
		goto ad
	}
	goto Y
Z:
	aU = f + 12
	goto aa
ab:
	aV = u
	goto ac
w:
	m.G0 = s + 16
	m.StepsLeft = b
	return v
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = cz
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16871330, s)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ak = aj
		al = a0
		am = ai
		an = a1
		ao = a2
		ap = a3
		aq = a4
		ar = a5
		as = a6
		at = a7
		au = a8
		av = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU, aV, aW, aX, o int32
	var j, g, af, ag, ah, ai, aj, aY, aZ, a0, a1, a2, a3, a4, p, a5 int32
	var a6, ak, al, a7, a8, a9, I, am, h, c, q, e, k, ba, J, an int32
	var K, ao, ap, bb, bc, aq, bd, ar, as, be, bf, L, bg, r, bh, at int32
	var N, s, bi, bj, au, bk, O, bl, av, P, Q, bm, bn, bo, aw, t int32
	var u, v, n, bp, R, ax, ay, bq, br, az, bs, aA, aB, aC, bt, S int32
	var bu, aD, aE, aF, d, aG, aH, aI, bv, T, aJ, U, V, bw, W, X int32
	var z, aK, bx, by, bz, Y, bA, Z, aa, ab, ac, bB, bC, A, B, C int32
	var D, E, F, G, bD, bE, bF, bG, bH, bI, i, bJ, bK, bL int32
	var bM, w, ad, x, bN, ae, bO, y, H int64
	l = 0
	aL = m.G1
	if aL == 2 {
		goto d
	}
	o = l0
	j = l1
	g = l2
	af = l
	ag = l
	ah = l
	ai = l
	aj = l
	w = 0
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	p = l
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	h = af
	c = ag
	q = ah
	e = ai
	k = aj
i:
	ba = m.G1
	if ba|k == 0 {
		goto j
	}
	bc = m.G1
	if g != 0 {
		goto k
	}
	aq = 1
l:
	if aq != 0 {
		goto m
	}
	r = o
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	s = h
	x = w
p:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	O = r
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	Q = O
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
	ae = x
v:
	bo = m.G1
	if bo != 0 {
		goto w
	}
	bO = *(*int64)(unsafe.Add(a, uint32(g)))
	aw = base.B2i32(uint64(ae) < uint64(bO))
x:
	t = Q
	u = s
	v = e
	y = ae
	n = aw
a:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	aB = t
	aC = u
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	aD = aB
	aE = aC
B:
	aF = aD
	d = aE
	aG = q
	aH = v
	aI = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto D
	}
	W = aF
	X = aG
	z = aH
	aK = aI
E:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 3) != 0 {
		goto F
	}
	Y = X
G:
	bA = m.G1
	if bA == 0 {
		goto H
	}
b:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 40
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bM = *(*int64)(unsafe.Add(a, uint32(f)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aQ
	j = aX
	g = aR
	af = aS
	ag = aT
	ah = aU
	ai = aV
	aj = aW
	w = bM
	goto e
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = G
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = H
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 40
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
	p = a4
	goto g
h:
	a6 = m.G0
	ak = a6 - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if al != 0 {
		goto J
	}
K:
	I = *(*int32)(unsafe.Add(a, uint32(j+68)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	h = I
	c = ak
	q = j - -64
	e = am
	k = base.B2i32(I == am)
	goto i
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+320))) = uint8(a9)
	goto K
j:
	J = 4
	an = h + J
	K = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ao = e + J
	ap = c + J
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(an))) = h
	bb = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(K))) = ap
	*(*int32)(unsafe.Add(a, uint32(h))) = h
	t = K
	u = h
	v = ao
	y = w
	n = 1
	goto a
k:
	aq = bc
	goto l
m:
	bd = m.G1
	ar = 0
	if base.B2i32(bd == ar)|base.B2i32(p == ar) != 0 {
		goto L
	}
	L = o
M:
	bg = m.G1
	if bg == 0 {
		t = L
		u = h
		v = e
		y = w
		n = 1
		goto a
	}
	r = L
	goto n
L:
	as = 0
	m.StepsLeft = b - 1
	be = Fn5114(m, o, j, as)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		A = o
		B = g
		C = h
		D = q
		E = e
		F = k
		H = w
		G = as
		goto c
	}
	L = be
	goto M
o:
	at = 0
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	N = base.B2i32(ad != 0)
	if N == at {
		t = r
		u = N
		v = e
		y = ad
		n = at
		goto a
	}
	s = N
	x = ad
	goto p
q:
	m.StepsLeft = b - 1
	bj = Fn5114(m, r, j, g)
	a = m.M
	b = m.StepsLeft
	au = 1
	bk = m.G1
	if bk == au {
		A = r
		B = g
		C = s
		D = q
		E = e
		F = k
		H = x
		G = au
		goto c
	}
	O = bj
	goto r
s:
	av = 0
	P = base.B2i32(O == av)
	if P == av {
		t = P
		u = s
		v = e
		y = x
		n = 1
		goto a
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	bN = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		A = Q
		B = g
		C = s
		D = q
		E = e
		F = k
		H = x
		G = 2
		goto c
	}
	ae = bN
	goto v
w:
	aw = g
	goto x
y:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = 0
	ay = base.B2i32(R == ax)
	if ay == ax {
		goto N
	}
	aA = ay
O:
	aB = aA
	aC = R
	goto z
N:
	bq = *(*int32)(unsafe.Add(a, uint32(R+28)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	az = br + 320
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bs)
	aA = az
	goto O
A:
	if k != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = base.B2i32(S == c+4)
	if S == c+4 {
		goto b
	}
	aD = bu
	aE = S
	goto B
D:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = 4
	U = d + aJ
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T+aJ))) = V
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	if d == 12 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	bw = *(*int32)(unsafe.Add(a, uint32(d-8)))
	W = bw
	X = T
	z = U
	aK = V
	goto E
F:
	m.StepsLeft = b - 1
	by = Fn5115(m, j, W)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		A = W
		B = n
		C = d
		D = X
		E = z
		F = aK
		H = y
		G = 3
		goto c
	}
	Y = by
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Z = 4
	aa = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = base.B2i32(ac != c+Z)
	if ac != c+Z {
		aF = bB
		d = ac
		aG = aa
		aH = z
		aI = ab
		goto C
	}
	goto b
I:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
}
func Fn5229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ce, cf, cg, ch, ci, p, cj, ck, cl, cm, cn, l, c, bh, O int32
	var h, co, cp, cq, cr, cs, ct, cu, n, cv, P, cw, bi, cx, cy, cz int32
	var ad, ae, cA, bj, cB, cC, aF, cD, i, bk, af, cE, cF, Q, cG, bl int32
	var f, aG, cH, cI, bm, bn, cJ, j, bo, cK, bp, bq, br, C, D, R int32
	var S, cL, bs, cM, cN, cO, cP, cQ, aH, cR, cS, d, bt, cT, cU, cV int32
	var cW, cX, cY, cZ, E, c0, aI, c1, c2, bu, bv, aJ, c3, bw, c4, c5 int32
	var bx, c6, c7, F, c8, c9, by, da, db, dc, dd, de, df, dg, dh, di int32
	var bz, dj, dk, bA, dl, T, U, dm, dn, do, dp, dq, dr, aK, ds, dt int32
	var du, bB, dv, dw, dx, V, dy, bC, dz, dA, dB, dC, dD, aL, dE, dF int32
	var e, bD, dG, dH, dI, dJ, dK, dL, dM, G, dN, aM, dO, dP, bE, bF int32
	var aN, dQ, bG, dR, dS, bH, dT, dU, H, dV, dW, bI, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, bJ, d6, d7, bK, d8, W, X, d9, ea, eb, ec int32
	var ed, ee, aO, ef, eg, eh, ei, ej, ag, Y, ah, ek, el, bL, aP, aQ int32
	var em, bM, aR, en, ai, eo, ep, eq, er, es, aj, et, eu, ev, bN, bO int32
	var bP, ew, ex, ey, ez, eA, eB, eC, aS, eD, eE, aT, bQ, eF, ak, al int32
	var aU, eG, bR, eH, eI, o, eJ, aV, eK, eL, eM, bS, eN, eO, bT, bU int32
	var bV, eP, eQ, eR, eS, eT, eU, am, eV, eW, eX, bW, eY, aW, eZ, I int32
	var bX, bY, bZ, e0, b0, e1, b1, e2, e3, e4, an, ao, ap, aq, e5, e6 int32
	var e7, aX, e8, J, Z, ar, as, at, e9, b2, fa, fb, fc, fd, fe, au int32
	var ff, fg, fh, fi, aY, aZ, a0, b3, fj, fk, fl, fm, fn, fo, fp, a1 int32
	var fq, fr, K, av, aw, q, fs, b4, ft, fu, fv, fw, a2, fx, a3, fy int32
	var fz, b5, fA, b6, b7, fB, fC, fD, fE, fF, fG, ax, fH, fI, fJ, b8 int32
	var fK, b9, fL, r, s, t, u, v, w, fM, fN, fO, fP, fQ, fR, x int32
	var fS, fT, fU int32
	var ca, fV, fW, k, g, fX, y, fY, fZ, a4, a5, f0, a6, a7, cb, f1 float64
	var aa, L, ay, f2, z, f3, f4, a8, a9, f5, ba, bb, cc, f6, ab, N float64
	var az, aA, aB, f7, cd, bc, bd, f8, aC, f9, be, bf, bg, aD, aE, A float64
	var B float64
	ac = 0
	ca = float64(0)
	ce = m.G1
	if ce == 2 {
		goto n
	}
	l = l0
	c = l1
	bh = ac
	O = ac
	h = ac
	k = ca
	g = ca
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	n = ac
q:
	cv = m.G1
	if cv != 0 {
		goto r
	}
	P = c & 1
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	ad = P
	ae = O
u:
	cA = m.G1
	bj = 0
	if base.B2i32(cA == bj)|base.B2i32(n == bj) != 0 {
		goto v
	}
	aF = l
w:
	cD = m.G1
	if cD == 0 {
		goto x
	}
	i = aF
	bk = ad
	af = ae
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	Q = bk
A:
	cG = m.G1
	if cG == 0 {
		goto B
	}
	f = Q
	aG = af
C:
	cH = m.G1
	if cH == 0 {
		goto D
	}
	R = aG
	S = h
E:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	ay = k
G:
	dw = m.G1
	if dw == 0 {
		goto H
	}
	V = i
I:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
	az = g
K:
	ej = m.G1
	if ej == 0 {
		bL = V
		aP = R
		aQ = S
		bc = az
		bd = base.F64_div(ay, az)
		goto L
	}
	ag = V
	Y = R
	ah = S
	aA = ay
	aB = az
i:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	cd = aA
N:
	bL = ag
	aP = Y
	aQ = ah
	bc = aB
	bd = cd
L:
	em = m.G1
	if em == 0 {
		goto O
	}
	aR = bL
	aC = bd
P:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(n == 4) != 0 {
		goto Q
	}
	aW = aR
R:
	eZ = m.G1
	if eZ == 0 {
		goto S
	}
	I = aW
	bX = f
	bY = aP
	bZ = aQ
	bf = aC
	bg = bc
T:
	e0 = m.G1
	if e0 == 0 {
		goto U
	}
	an = c
	ao = bX
	ap = bY
	aq = bZ
V:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(n == 5) != 0 {
		goto W
	}
	aX = I
X:
	e8 = m.G1
	if e8 == 0 {
		goto Y
	}
	J = aX
	Z = an
	ar = ao
	as = ap
	at = aq
	aD = bf
	aE = bg
h:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(n == 6) != 0 {
		goto Z
	}
	b9 = J
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 36
	ci = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fV = *(*float64)(unsafe.Add(a, uint32(p)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fW = *(*float64)(unsafe.Add(a, uint32(p)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = cj
	c = cn
	bh = ck
	O = cl
	h = cm
	k = fV
	g = fW
	goto o
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = w
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(x)+28)) = B
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 36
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
	n = cu
	goto q
r:
	P = bh
	goto s
t:
	if P == 0 {
		goto ac
	}
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cz = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ad = cz
	ae = cy
	goto u
ac:
	if c == 0 {
		J = l
		Z = c
		ar = P
		as = O
		at = h
		aD = k
		aE = g
		goto h
	}
	if c&2 != 0 {
		J = l
		Z = c
		ar = P
		as = O
		at = h
		aD = k
		aE = g
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = base.B2i32(bi&31 != 10)
	if bi&31 != 10 {
		i = l
		bk = cx
		af = O
		goto y
	}
	goto ad
v:
	m.StepsLeft = b - 1
	cB = Fn5230(m, l, ad, ae, c, 3, 42)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		r = l
		s = c
		t = ad
		u = ae
		v = h
		A = k
		B = g
		w = 0
		goto a
	}
	aF = cB
	goto w
x:
	m.StepsLeft = b
	return aF
z:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = cF&31 - 4
	goto A
B:
	switch Q {
	case 0:
	default:
		J = i
		Z = c
		ar = Q
		as = af
		at = h
		aD = k
		aE = g
		goto h
	case 11:
		I = i
		bX = Q
		bY = af
		bZ = h
		bf = k
		bg = g
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	f = bl
	aG = bl & 1
	goto C
D:
	if aG == 0 {
		goto ae
	}
af:
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bo = j & 1
	if bo != 0 {
		ag = i
		Y = j
		ah = bo
		aA = k
		aB = g
		goto i
	}
	cK = base.B2i32(j == 0)
	if j == 0 {
		C = j
		D = cK
		goto d
	}
	bp = j & 2
	if bp != 0 {
		C = j
		D = bp
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = base.B2i32(bq&31 == 10)
	if bq&31 == 10 {
		ag = i
		Y = j
		ah = br
		aA = k
		aB = g
		goto i
	}
	C = j
	D = br
d:
	R = C
	S = D
	goto E
ae:
	cI = base.B2i32(f == 0)
	if f == 0 {
		C = cI
		D = h
		goto d
	}
	bm = f & 2
	if bm != 0 {
		C = bm
		D = h
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = base.B2i32(bn&31 != 10)
	if bn&31 != 10 {
		C = cJ
		D = h
		goto d
	}
	goto af
F:
	bs = 0
	cM = m.G1
	if cM == 2 {
		goto ag
	}
	d = f
	bt = bs
	y = float64(0)
ah:
	cT = m.G1
	if cT == 2 {
		goto ai
	}
	E = bs
aj:
	c0 = m.G1
	if c0 != 0 {
		goto ak
	}
	aI = base.B2i32(d == 0)
al:
	c1 = m.G1
	if c1 == 0 {
		goto am
	}
	aJ = aI
an:
	c3 = m.G1
	bw = 0
	if base.B2i32(c3 == bw)|base.B2i32(E == bw) != 0 {
		goto ao
	}
ap:
	c5 = m.G1
	if c5 == 0 {
		goto aq
	}
	bx = aJ
ar:
	c6 = m.G1
	if c6 == 0 {
		goto as
	}
	F = bx
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
av:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(E == 1) != 0 {
		goto aw
	}
	a4 = y
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	a5 = a4
az:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(E == 2) != 0 {
		goto aA
	}
	a6 = a5
aB:
	de = m.G1
	if de == 0 {
		goto aC
	}
	a7 = a6
aD:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(E == 3) != 0 {
		goto aE
	}
aF:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
	cb = a7
aH:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(E == 4) != 0 {
		goto aI
	}
	bA = d
aJ:
	dl = m.G1
	if dl == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bB = 1
	dv = m.G1
	if dv == bB {
		r = i
		s = c
		t = f
		u = R
		v = S
		A = k
		B = g
		w = bB
		goto a
	}
	ay = L
	goto G
ag:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	cS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fX = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	d = cR
	bt = cS
	y = fX
	goto ah
e:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = U
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = T
	*(*float64)(unsafe.Add(a, uint32(aK)+8)) = aa
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	L = float64(0)
	goto b
ai:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	E = cZ
	goto aj
ak:
	aI = bt
	goto al
am:
	if aI == 0 {
		goto aL
	}
aM:
	bu = 0
	bv = base.B2i32(d&1 == bu)
	if bv == bu {
		goto aN
	}
	aJ = bv
	goto an
aL:
	c2 = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		bx = c2
		goto ar
	}
	goto aM
aN:
	L = base.F64_convert_i32_s(d >> 1)
	goto b
ao:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		T = aJ
		aa = y
		U = 0
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	F = c7&31 - 4
	goto at
au:
	switch F {
	case 0:
		goto aO
	case 1:
		a7 = y
		goto aD
	default:
		cb = y
		goto aH
	case 6:
	case 11:
		a5 = y
		goto az
	}
	goto av
aO:
	fY = *(*float64)(unsafe.Add(a, uint32(d+12)))
	L = fY
	goto b
aw:
	m.StepsLeft = b - 1
	fZ = Fn1650(m, d)
	a = m.M
	b = m.StepsLeft
	by = 1
	da = m.G1
	if da == by {
		T = F
		aa = y
		U = by
		goto e
	}
	a4 = fZ
	goto ax
ay:
	L = a4
	goto b
aA:
	m.StepsLeft = b - 1
	f0 = Fn4468(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		T = F
		aa = a5
		U = 2
		goto e
	}
	a6 = f0
	goto aB
aC:
	L = a6
	goto b
aE:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		T = F
		aa = a7
		U = 3
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bz = 4
	m.StepsLeft = b - 1
	dj = Fn4447(m, d, bz, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		T = F
		aa = cb
		U = bz
		goto e
	}
	bA = dj
	goto aJ
aK:
	f1 = *(*float64)(unsafe.Add(a, uint32(bA+12)))
	L = f1
	goto b
H:
	dx = *(*int32)(unsafe.Add(a, uint32(i+16)))
	V = dx
	goto I
J:
	bC = 0
	dz = m.G1
	if dz == 2 {
		goto aP
	}
	e = V
	bD = bC
	z = float64(0)
aQ:
	dG = m.G1
	if dG == 2 {
		goto aR
	}
	G = bC
aS:
	dN = m.G1
	if dN != 0 {
		goto aT
	}
	aM = base.B2i32(e == 0)
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	aN = aM
aW:
	dQ = m.G1
	bG = 0
	if base.B2i32(dQ == bG)|base.B2i32(G == bG) != 0 {
		goto aX
	}
aY:
	dS = m.G1
	if dS == 0 {
		goto aZ
	}
	bH = aN
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	H = bH
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
a4:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(G == 1) != 0 {
		goto a5
	}
	a8 = z
a6:
	dY = m.G1
	if dY == 0 {
		goto a7
	}
	a9 = a8
a8:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(G == 2) != 0 {
		goto a9
	}
	ba = a9
ba:
	d1 = m.G1
	if d1 == 0 {
		goto bb
	}
	bb = ba
bc:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(G == 3) != 0 {
		goto bd
	}
be:
	d4 = m.G1
	if d4 == 0 {
		goto bf
	}
	cc = bb
bg:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(G == 4) != 0 {
		goto bh
	}
	bK = e
bi:
	d8 = m.G1
	if d8 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ei = m.G1
	if ei == 1 {
		r = V
		s = c
		t = f
		u = R
		v = S
		A = ay
		B = g
		w = 2
		goto a
	}
	az = N
	goto K
aP:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	f2 = *(*float64)(unsafe.Add(a, uint32(aL)+8))
	e = dE
	bD = dF
	z = f2
	goto aQ
f:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = X
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = e
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = W
	*(*float64)(unsafe.Add(a, uint32(aO)+8)) = ab
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	N = float64(0)
	goto c
aR:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	G = dM
	goto aS
aT:
	aM = bD
	goto aU
aV:
	if aM == 0 {
		goto bk
	}
bl:
	bE = 0
	bF = base.B2i32(e&1 == bE)
	if bF == bE {
		goto bm
	}
	aN = bF
	goto aW
bk:
	dP = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		bH = dP
		goto a0
	}
	goto bl
bm:
	N = base.F64_convert_i32_s(e >> 1)
	goto c
aX:
	m.StepsLeft = b - 1
	Fn2388(m, e, 16795689)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		W = aN
		ab = z
		X = 0
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	H = dU&31 - 4
	goto a2
a3:
	switch H {
	case 0:
		goto bn
	case 1:
		bb = z
		goto bc
	default:
		cc = z
		goto bg
	case 6:
	case 11:
		a9 = z
		goto a8
	}
	goto a4
bn:
	f3 = *(*float64)(unsafe.Add(a, uint32(e+12)))
	N = f3
	goto c
a5:
	m.StepsLeft = b - 1
	f4 = Fn1650(m, e)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dX = m.G1
	if dX == bI {
		W = H
		ab = z
		X = bI
		goto f
	}
	a8 = f4
	goto a6
a7:
	N = a8
	goto c
a9:
	m.StepsLeft = b - 1
	f5 = Fn4468(m, e)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		W = H
		ab = a9
		X = 2
		goto f
	}
	ba = f5
	goto ba
bb:
	N = ba
	goto c
bd:
	m.StepsLeft = b - 1
	Fn2388(m, e, 16795689)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		W = H
		ab = bb
		X = 3
		goto f
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bJ = 4
	m.StepsLeft = b - 1
	d6 = Fn4447(m, e, bJ, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		W = H
		ab = cc
		X = bJ
		goto f
	}
	bK = d6
	goto bi
bj:
	f6 = *(*float64)(unsafe.Add(a, uint32(bK+12)))
	N = f6
	goto c
M:
	m.StepsLeft = b - 1
	f7 = Fn4295(m, f, Y)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		r = ag
		s = c
		t = f
		u = Y
		v = ah
		A = aA
		B = aB
		w = 3
		goto a
	}
	cd = f7
	goto N
O:
	bM = c + 12
	f8 = *(*float64)(unsafe.Add(a, uint32(bM)))
	aR = bM
	aC = base.F64_mul(bd, f8)
	goto P
Q:
	ai = 0
	eo = m.G1
	if eo == 2 {
		goto bo
	}
	be = aC
	bN = ai
	bO = ai
	bP = ai
bp:
	ew = m.G1
	if ew == 2 {
		goto bq
	}
	aS = ai
br:
	eD = m.G1
	if eD == 0 {
		goto bs
	}
	ak = bN
	al = bO
	aU = bP
bt:
	eG = m.G1
	bR = 0
	if base.B2i32(eG == bR)|base.B2i32(aS == bR) != 0 {
		goto bu
	}
	o = ak
bv:
	eJ = m.G1
	if eJ == 0 {
		goto bw
	}
	aV = al
bx:
	eK = m.G1
	if eK == 0 {
		goto by
	}
bz:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aS == 1) != 0 {
		goto bA
	}
g:
	eO = m.G1
	if eO == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eY = m.G1
	if eY == 1 {
		r = aR
		s = c
		t = f
		u = aP
		v = aQ
		A = aC
		B = bc
		w = 4
		goto a
	}
	aW = bW
	goto R
bo:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 20
	es = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(es)))
	f9 = *(*float64)(unsafe.Add(a, uint32(aj)))
	et = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	be = f9
	bN = ev
	bO = et
	bP = eu
	goto bp
k:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bV
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*float64)(unsafe.Add(a, uint32(am))) = be
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aU
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	bW = 0
	goto j
bq:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aS = eC
	goto br
bs:
	eE = m.G0
	aT = eE - 16
	m.G0 = aT
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bQ
	eF = *(*int32)(unsafe.Add(a, _consts[62]))
	ak = bQ
	al = eF
	aU = aT
	goto bt
bu:
	m.StepsLeft = b - 1
	eH = Fn2814(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bT = ak
		bU = al
		bV = 0
		goto k
	}
	o = eH
	goto bv
bw:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = be
	aV = base.B2i32(o == 0)
	goto bx
by:
	if aV != 0 {
		goto g
	}
	if o&3 != 0 {
		goto g
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eL&8 != 0 {
		goto g
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn6784(m, o)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eN = m.G1
	if eN == bS {
		bT = o
		bU = aV
		bV = bS
		goto k
	}
	goto g
bB:
	m.G0 = aU + 16
	bW = o
	goto j
S:
	m.StepsLeft = b
	return aW
U:
	b0 = 12
	e1 = *(*int32)(unsafe.Add(a, uint32(I+b0)))
	b1 = 16
	e2 = *(*int32)(unsafe.Add(a, uint32(I+b1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(c+b0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c+b1)))
	an = e4
	ao = e1
	ap = e2
	aq = e3
	goto V
W:
	m.StepsLeft = b - 1
	e6 = Fn5230(m, I, ao, ap, aq, an, 42)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		r = I
		s = an
		t = ao
		u = ap
		v = aq
		A = bf
		B = bg
		w = 5
		goto a
	}
	aX = e6
	goto X
Y:
	m.StepsLeft = b
	return aX
Z:
	b2 = 0
	fa = m.G1
	if fa == 2 {
		goto bC
	}
	aY = J
	aZ = Z
	a0 = 42
	b3 = b2
bD:
	fj = m.G1
	if fj == 2 {
		goto bE
	}
	a1 = b2
bF:
	fq = m.G1
	if fq == 0 {
		goto bG
	}
	av = aY
	aw = aZ
	q = b3
bH:
	fs = m.G1
	b4 = 0
	if base.B2i32(fs == b4)|base.B2i32(a1 == b4) != 0 {
		goto bI
	}
bJ:
	fu = m.G1
	if fu == 0 {
		goto bK
	}
	a2 = av
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(a1 == 1) != 0 {
		goto bM
	}
	b5 = aw
bN:
	fA = m.G1
	if fA == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fK = m.G1
	if fK == 1 {
		r = J
		s = Z
		t = ar
		u = as
		v = at
		A = aD
		B = aE
		w = 6
		goto a
	}
	b9 = b8
	goto aa
bC:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(au)))
	fg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aY = ff
	aZ = fg
	a0 = fh
	b3 = fi
	goto bD
m:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = b7
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = q
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	b8 = 0
	goto l
bE:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	a1 = fp
	goto bF
bG:
	fr = m.G0
	K = fr - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aY
	av = K + 12
	aw = K + 8
	q = K
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4236(m, av, aw)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		b6 = av
		b7 = 0
		goto m
	}
	goto bJ
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a2 = fw
	goto bL
bM:
	a3 = 1
	m.StepsLeft = b - 1
	fy = Fn6978(m, a2, a0, a3, q)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == a3 {
		b6 = a2
		b7 = a3
		goto m
	}
	b5 = fy
	goto bN
bO:
	m.G0 = q + 16
	b8 = b5
	goto l
ab:
	m.StepsLeft = b
	return b9
}
func Fn5296(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var b, d, av, O, aw, p, j, k, l, bk, bl, bm, bn, bo, bp, bq int32
	var n, br, bs, W, A, B, bt, ax, bu, ay, bv, bw, az, bx, aA, X int32
	var C, P, by, Y, Z, bz, aB, bA, aa, bB, aC, ab, D, Q, bC, ac int32
	var ad, bD, bE, ae, bF, aD, bG, bH, bI, aE, aF, aG, e, o, q, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, aH, bR, bS, g, bT, bU, E, af, bV int32
	var bW, bX, bY, F, aI, ag, bZ, b0, G, ah, b1, b2, b3, b4, b5, aJ int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, R, cf, aK, aL, aM, aN, cg int32
	var H, I, J, K, S, L, N, ch, T, ci, cj, ck, ai, cl, aO, aP int32
	var r, U, aj, cm, aQ, aR, cn, aS, ak, al, am, an, ao, ap, aq, co int32
	var ar, aT, aU, aV, aW, aX, aY, cp, aZ, cq, cr, cs, ct, cu, a0, cv int32
	var cw, as, a1, cx, cy, cz, cA, cB, cC, cD, a2, cE, cF, V, cG, at int32
	var au, cH, a3, cI, cJ, cK, cL, cM, cN, cO, cP, a4, cQ, cR, cS, cT int32
	var cU, s, t, u, v, w, x, y, z, cV, cW, cX, cY, cZ, c0, h int32
	var c1, c2, c3 int32
	var a5, c4, c5 int64
	i = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	b = l0
	d = l1
	av = i
	O = i
	aw = i
	p = i
	j = i
	k = i
	l = i
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	n = i
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	A = av
	B = aw
o:
	bt = m.G1
	if A != 0 {
		goto p
	}
	ax = 1
q:
	if ax == 0 {
		ak = d
		al = A
		am = O
		an = p
		ao = j
		ap = k
		aq = l
		goto c
	}
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(n == ay) != 0 {
		goto r
	}
	az = A
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	C = az
	P = O
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	Z = P
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	aa = Z
d:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	D = C
	Q = aa
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	ad = Q
C:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
E:
	ae = ad
e:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	e = D
	o = ae
	q = p
G:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	H = d
	I = e
	J = o
	K = q
	S = j
	L = k
	N = l
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	T = S
M:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	ai = I
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	aP = H
Q:
	r = aP
	U = ai
	aj = T
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	aS = r
T:
	ak = aS
	al = U
	am = J
	an = K
	ao = aj
	ap = L
	aq = N
c:
	co = m.G1
	if co == 0 {
		goto U
	}
	ar = ak
	aT = al
	aU = am
	aV = an
	aW = ao
	aX = ap
	aY = aq
V:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 5) != 0 {
		goto W
	}
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 36
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bb
	d = bj
	av = bc
	O = bd
	aw = be
	p = bf
	j = bg
	k = bh
	l = bi
	goto k
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = z
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = y
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = c
	return 0
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	n = bq
	goto m
n:
	bs = m.G0
	W = bs - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d
	A = base.B2i32(b == d)
	B = W
	goto o
p:
	ax = bt
	goto q
r:
	m.StepsLeft = c - 1
	bv = Fn4423(m, b, d)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		s = d
		t = A
		u = O
		v = p
		w = j
		x = k
		y = l
		z = 0
		goto a
	}
	az = bv
	goto s
t:
	aA = 12
	X = *(*int32)(unsafe.Add(a, uint32(d+aA)))
	*(*int32)(unsafe.Add(a, uint32(b+aA))) = X
	C = X
	P = base.B2i32(X == 0)
	goto u
v:
	if P != 0 {
		aa = P
		goto d
	}
	Y = C & 3
	if Y != 0 {
		aa = Y
		goto d
	}
	Z = Y
	goto w
x:
	m.StepsLeft = c - 1
	Fn2819(m, b, C)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bA = m.G1
	if bA == aB {
		s = d
		t = C
		u = Z
		v = p
		w = j
		x = k
		y = l
		z = aB
		goto a
	}
	goto y
z:
	aC = 16
	ab = *(*int32)(unsafe.Add(a, uint32(d+aC)))
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = ab
	D = ab
	Q = base.B2i32(ab == 0)
	goto A
B:
	if Q != 0 {
		ae = Q
		goto e
	}
	ac = D & 3
	if ac != 0 {
		ae = ac
		goto e
	}
	ad = ac
	goto C
D:
	m.StepsLeft = c - 1
	Fn2819(m, b, D)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		s = d
		t = D
		u = ad
		v = p
		w = j
		x = k
		y = l
		z = 2
		goto a
	}
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bG&32 != 0 {
		goto Z
	}
	aE = d + 36
	aF = aE
	aG = aE + aD<<2
aa:
	e = aD
	o = aF
	q = aG
	goto G
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bI = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aF = bH
	aG = bI
	goto aa
H:
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	aH = 0
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
ae:
	b5 = m.G1
	aJ = 0
	if base.B2i32(b5 == aJ)|base.B2i32(aH == aJ) != 0 {
		goto af
	}
ag:
	b7 = m.G1
	if b7 == 0 {
		goto ah
	}
f:
	cd = m.G1
	if cd == 1 {
		s = d
		t = e
		u = o
		v = q
		w = j
		x = k
		y = l
		z = 3
		goto a
	}
	goto I
ai:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	goto f
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aH = bQ
	goto ac
ad:
	bS = m.G0
	g = bS - 16
	m.G0 = g
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bT&32 != 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e<<1 <= bY {
		goto ak
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(g))) = a5
	m.StepsLeft = c - 1
	b0 = Fn5486(m, g, e)
	a = m.M
	c = m.StepsLeft
	if b0 != 0 {
		goto g
	}
	G = e << 2
	if G == 0 {
		goto h
	}
	ah = 0
	b1 = base.B2i32(G == ah)
	if b1 == ah {
		goto al
	}
am:
	if G == ah {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, b3, q, G)
h:
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = c5
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4 | 8192
b:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	m.G0 = g + 16
	goto f
g:
	goto ae
aj:
	m.StepsLeft = c - 1
	bU = Fn5486(m, b+36, e)
	a = m.M
	c = m.StepsLeft
	if bU != 0 {
		goto g
	}
	E = e << 2
	if E == 0 {
		goto b
	}
	af = 0
	bV = base.B2i32(E == af)
	if bV == af {
		goto an
	}
ao:
	if E == af {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+48)))
	base.MemoryCopy(m, bX, q, E)
	goto b
an:
	bW = *(*int32)(unsafe.Add(a, uint32(b+44)))
	base.MemoryCopy(m, bW, o, E)
	goto ao
ak:
	F = e << 2
	if F == 0 {
		goto b
	}
	aI = b + 36
	ag = 0
	bZ = base.B2i32(F == ag)
	if bZ == ag {
		goto ap
	}
aq:
	if F == ag {
		goto b
	}
	base.MemoryCopy(m, aI+e<<2, q, F)
	goto b
ap:
	base.MemoryCopy(m, aI, o, F)
	goto aq
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	base.MemoryCopy(m, b2, o, G)
	goto am
af:
	m.StepsLeft = c - 1
	Fn2804(m)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ai
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	R = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cf = base.B2i32(R == 0)
	if R == 0 {
		ak = cf
		al = e
		am = o
		an = R
		ao = j
		ap = k
		aq = l
		goto c
	}
	aK = b + 28
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = b + 20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+24)))
	H = aL
	I = cg
	J = aM
	K = R
	S = base.B2i32(aL <= aN)
	L = aK
	N = aN
	goto K
L:
	if S != 0 {
		r = H
		U = I
		aj = S
		goto R
	}
	T = b + 24
	goto M
N:
	m.StepsLeft = c - 1
	cj = Fn2965(m, I, H, 8, N)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		s = H
		t = I
		u = J
		v = K
		w = T
		x = L
		y = N
		z = 4
		goto a
	}
	ai = cj
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(T))) = ai
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	aP = aO
	goto Q
S:
	if 536870912 <= uint32(r) {
		ar = r
		aT = U
		aU = J
		aV = K
		aW = aj
		aX = L
		aY = N
		goto V
	}
	if r == 0 {
		goto i
	}
	aQ = r << 3
	if aQ == 0 {
		goto i
	}
	base.MemoryCopy(m, U, K, aQ)
i:
	aR = B + 12
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aR
	cn = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cn
	goto T
U:
	m.G0 = B + 16
	m.StepsLeft = c
	return b
W:
	aZ = 0
	cq = m.G1
	if cq == 2 {
		goto ar
	}
	as = 8
	a1 = aZ
as:
	cx = m.G1
	if cx == 2 {
		goto at
	}
	a2 = aZ
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
	at = as
	au = a1
aw:
	cH = m.G1
	a3 = 0
	if base.B2i32(cH == a3)|base.B2i32(a2 == a3) != 0 {
		goto ax
	}
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
aA:
	cT = m.G1
	if cT == 1 {
		s = ar
		t = aT
		u = aU
		v = aV
		w = aW
		x = aX
		y = aY
		z = 5
		goto a
	}
	goto X
ar:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	as = cv
	a1 = cw
	goto as
aB:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = at
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = au
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	goto aA
at:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a2 = cD
	goto au
av:
	cF = m.G0
	V = cF - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V))) = as
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ar
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	at = cG
	au = V
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn2345(m, at, 16929902, au)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl, bm, c, g int32
	var d, z, aC, aD, A, bn, bo, bp, bq, br, bs, bt, h, bu, bv, aE int32
	var u, i, bw, bx, aF, aG, Z, D, f, by, E, aa, ab, bz, aH, bA int32
	var bB, aI, bC, aJ, bD, ac, bE, ad, j, bF, aK, B, e, bG, F, bH int32
	var bI, aL, bJ, ae, bK, v, bL, G, bM, bN, H, bO, bP, bQ, bR, bS int32
	var bT, aM, bU, bV, I, af, bW, bX, bY, bZ, b0, b1, b2, b3, aN, b4 int32
	var b5, aO, b6, b7, b8, b9, ca, cb, cc, aP, cd, ce, cf, aQ, cg, ag int32
	var ch, aR, J, aS, ci, K, ah, ai, cj, ck, cl, L, aT, aU, cm, aV int32
	var aW, aX, aY, N, aZ, O, cn, co, a0, P, Q, cp, cq, cr, cs, ct int32
	var cu, aj, cv, cw, cx, ak, al, am, cy, cz, cA, cB, cC, cD, cE, cF int32
	var a1, cG, cH, cI, cJ, cK, cL, cM, cN, an, cO, cP, cQ, cR, R, a2 int32
	var ao, ap, cS, S, cT, aq, cU, cV, cW, cX, cY, w, cZ, c0, c1, c2 int32
	var c3, c4, ar, as, at, T, a3, a4, c5, c6, c7, c8, c9, da, db, a5 int32
	var dc, dd, au, a6, av, aw, de, a7, df, dg, a8, dh, di, dj, dk, dl int32
	var dm, dn, x, do, dp, dq, a9, dr, ba, ax, ay, az, aA, aB, ds, C int32
	var U, V, W, X, Y, dt, du, dv, l, n, o, p, q, r, s, dw int32
	var dx, dy, dz, dA, dB, t, dC, dD, dE int32
	_ = cG
	y = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	c = l0
	g = l1
	d = l2
	z = y
	aC = y
	aD = y
	A = y
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	h = y
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	u = aC
	i = aD
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	Z = z
	D = u
	f = A
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	ab = Z
p:
	bz = m.G1
	aH = 0
	if base.B2i32(bz == aH)|base.B2i32(h == aH) != 0 {
		goto q
	}
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	aI = ab
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	ad = aI
	j = D
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	B = g
	e = ad
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	F = c
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ae = F
B:
	bK = m.G1
	if bK == 0 {
		ax = ae
		ay = B
		az = d
		aA = e
		aB = f
		goto c
	}
	v = ae
C:
	bL = m.G1
	if bL != 0 {
		goto D
	}
	G = base.B2i32(uint32(e) < 4261412864)
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
	H = G
G:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	ag = H
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	K = v
	ah = ag
	ai = f
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	L = K
	aT = ah
	aU = ai
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	aX = aT
	aY = aU
Q:
	N = L
	aZ = aX
	O = aY
R:
	cn = m.G1
	if cn == 0 {
		goto S
	}
	P = aZ
	Q = d
T:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	R = N
	a2 = P
	ao = Q
	ap = O
W:
	cS = m.G1
	if cS != 0 {
		goto X
	}
	S = i + 4
Y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	ba = R
aa:
	ax = ba
	ay = S
	az = ao
	aA = e
	aB = ap
c:
	ds = m.G1
	if ds == 0 {
		goto ab
	}
	C = ax
	U = ay
	V = az
	W = aA
	X = j
	Y = aB
b:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	dv = m.G1
	if dv == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
g:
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
	c = bg
	g = bm
	d = bh
	z = bi
	aC = bj
	aD = bk
	A = bl
	goto h
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = s
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	m.StepsLeft = b
	return
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	h = bt
	goto j
k:
	bv = m.G0
	aE = bv - 16
	m.G0 = aE
	u = base.B2i32(c == 0)
	i = aE
	goto l
m:
	if u != 0 {
		C = c
		U = g
		V = d
		W = z
		X = u
		Y = A
		goto b
	}
	if c&3 != 0 {
		C = c
		U = g
		V = d
		W = z
		X = u
		Y = A
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		C = c
		U = g
		V = d
		W = z
		X = u
		Y = A
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	Z = aG
	D = aG
	f = aF
	goto n
o:
	E = Z
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 18004156 {
		aI = E
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if aa != 0 {
		E = aa
		goto af
	}
	ab = aa
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, D, 18004156)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		l = c
		n = g
		o = d
		p = ab
		q = D
		r = f
		s = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aJ = c + 20
	if f&1 == 0 {
		goto ag
	}
	ac = aJ
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	ad = ac
	j = base.B2i32(bE == 0)
	goto v
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ac = bD
	goto ah
w:
	if j != 0 {
		ax = c
		ay = g
		az = d
		aA = ad
		aB = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	B = base.B2i32(aK&2048 == 0)
	e = aK
	goto x
y:
	if B != 0 {
		v = c
		goto C
	}
	F = i + 4
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn5659(m, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bJ = m.G1
	if bJ == aL {
		l = F
		n = B
		o = d
		p = e
		q = j
		r = f
		s = aL
		goto a
	}
	ae = bI
	goto B
D:
	G = B
	goto E
F:
	if G != 0 {
		L = v
		aT = G
		aU = f
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, _consts[64]))
	H = bN
	goto G
H:
	bP = m.G1
	if bP == 2 {
		goto ai
	}
	I = v
	af = H
aj:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto ak
	}
	aN = 0
al:
	if base.B2i32(bW == 0)|base.B2i32(aN == 0) != 0 {
		goto am
	}
	aO = I
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		l = v
		n = H
		o = d
		p = e
		q = j
		r = f
		s = 2
		goto a
	}
	ag = aQ
	goto I
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	I = bU
	af = bV
	goto aj
ap:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = af
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	aQ = 0
	goto d
ak:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aN = b3
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn6838(m, I, af, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ap
	}
	aO = b4
	goto an
ao:
	aQ = aO
	goto d
J:
	aR = 1
	J = ag>>(uint(aR)%32) + aR
	aS = base.B2i32(uint32(J) < 1073741824)
	if uint32(J) < 1073741824 {
		N = v
		aZ = aS
		O = J
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, _consts[65]))
	K = ci
	ah = aS
	ai = J
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16801105, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = K
		n = ah
		o = d
		p = e
		q = j
		r = ai
		s = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(L))) = e&-2049 + 33554432
	aV = 127
	aW = base.B2i32(uint32(e) < 4227858432)
	if uint32(e) < 4227858432 {
		R = L
		a2 = aW
		ao = d
		ap = aV
		goto W
	}
	aX = aW
	aY = aV
	goto Q
S:
	co = *(*int32)(unsafe.Add(a, _consts[64]))
	a0 = 1
	P = O<<(uint(a0)%32) | a0
	Q = co
	goto T
U:
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	ak = N
	al = Q
	am = P
ar:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto as
	}
	a1 = 0
at:
	if base.B2i32(cy == 0)|base.B2i32(a1 == 0) != 0 {
		goto au
	}
e:
	cR = m.G1
	if cR == 1 {
		l = N
		n = P
		o = Q
		p = e
		q = j
		r = O
		s = 4
		goto a
	}
	goto V
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = cv
	al = cw
	am = cx
	goto ar
av:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	goto e
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a1 = cF
	goto at
au:
	m.StepsLeft = b - 1
	cG = Fn6854(m, ak, al, am)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto av
	}
	goto e
X:
	S = a2
	goto Y
Z:
	aq = 0
	cU = m.G1
	if cU == 2 {
		goto aw
	}
	ar = 3363
	as = S
	at = 3364
	T = R
	a3 = aq
	a4 = aq
ax:
	c5 = m.G1
	if c5 == 2 {
		goto ay
	}
	a5 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	av = a3
	aw = a4
aB:
	de = m.G1
	a7 = 0
	if base.B2i32(de == a7)|base.B2i32(a5 == a7) != 0 {
		goto aC
	}
	a8 = T
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		l = R
		n = S
		o = ao
		p = e
		q = j
		r = ap
		s = 5
		goto a
	}
	ba = a9
	goto aa
aw:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ar = cZ
	as = c0
	at = c1
	T = c2
	a3 = c4
	a4 = c3
	goto ax
aF:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = av
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	a9 = 0
	goto f
ay:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a5 = db
	goto az
aA:
	dd = m.G0
	au = dd - 16
	m.G0 = au
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a6
	av = a6
	aw = au
	goto aB
aC:
	m.StepsLeft = b - 1
	df = Fn2501(m, av, ar, as, at, T)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aF
	}
	a8 = df
	goto aD
aE:
	m.G0 = aw + 16
	a9 = a8
	goto f
ab:
	m.G0 = i + 16
	m.StepsLeft = b
	return
ac:
	m.StepsLeft = b - 1
	Fn2372(m, C, 16793575)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = C
		n = U
		o = V
		p = W
		q = X
		r = Y
		s = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bJ, bK, bL, bM, bN, e, bO, bP, bQ, bR, bS, bT, bU, bV, E int32
	var k, aC, aD, aE, aF, aG, W, bW, bX, bY, bZ, b0, b1, b2, l, b3 int32
	var b4, F, X, aH, aI, c, G, f, H, I, b5, aJ, Y, aK, aL, aM int32
	var Z, b6, b7, aN, b8, aa, ab, J, q, K, b9, aO, ca, cb, g, cc int32
	var cd, ce, cf, cg, ch, ci, aP, cj, ck, d, aQ, cl, cm, ac, cn, co int32
	var cp, cq, cr, cs, ct, cu, aR, cv, aS, cw, ad, cx, aT, cy, cz, cA int32
	var cB, cC, cD, cE, aU, cF, cG, cH, aV, aW, cI, h, cJ, n, cK, cL int32
	var z, cM, A, cN, cO, cP, cQ, cR, L, cS, cT, cU, cV, N, aX, aY int32
	var aZ, cW, cX, cY, cZ, c0, c1, c2, a0, c3, c4, a1, a2, a3, a4, c5 int32
	var a5, a6, a7, c6, c7, c8, ae, a8, af, ag, ah, a9, ba, ai, c9, bb int32
	var da, db, dc, dd, de, df, dg, dh, O, di, dj, dk, bc, dl, aj, dm int32
	var r, B, dn, bd, P, Q, do, be, bf, dp, ak, dq, dr, ds, dt, du int32
	var al, dv, dw, dx, C, bg, bh, dy, dz, dA, dB, dC, dD, dE, bi, dF int32
	var bj, dG, R, S, dH, bk, am, dI, dJ, o, dK, an, bl, dL, bm, bn int32
	var dM, dN, dO, dP, dQ, dR, ao, dS, dT, dU, bo, dV, bp, bq, ap, dW int32
	var aq, T, dX, dY, dZ, d0, d1, br, bs, ar, p, as, U, d2, d3, at int32
	var d4, bt, au, av, bu, d5, D, d6, d7, V, d8, aw, d9, bv, bw, bx int32
	var by, bz, bA, ax, ea, ay, bB, az, bC, bD, bE, eb, ec, ed, ee, ef int32
	var eg, eh, ei, aA, ej, ek, el, em, en, eo, ep, bF, eq, bG, er, aB int32
	var es, bH, et, eu, ev, ew, ex, ey, ez, bI, eA, eB, eC, eD, eE, eF int32
	var eG, s, t, u, v, w, x, y, eH, eI, eJ, eK, eL, eM, i, eN int32
	var eO, eP int32
	j = 0
	bJ = m.G1
	if bJ == 2 {
		goto h
	}
	E = l0
	k = l1
	aC = j
	aD = j
	aE = j
	aF = j
	aG = j
	W = j
i:
	bW = m.G1
	if bW == 2 {
		goto j
	}
	l = j
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	c = aC
	G = aD
	f = aE
	H = aF
	I = aG
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	ab = G
	J = H
	q = I
	K = W
o:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(l == aO) != 0 {
		goto p
	}
	g = ab
q:
	cc = m.G1
	if cc == 0 {
		goto r
	}
s:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	h = J
u:
	cJ = m.G1
	if cJ != 0 {
		goto v
	}
	n = base.B2i32(h == 0)
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	z = f
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	aj = k
A:
	dm = m.G1
	if dm == 0 {
		ar = aj
		p = g
		as = z
		U = q
		goto B
	}
	r = aj
	B = z
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	P = g
	Q = q
E:
	do = m.G1
	if do|P == 0 {
		goto F
	}
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	bp = P
H:
	bq = r
	ap = bp
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	aq = bq
	T = ap
K:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
M:
	dZ = m.G1
	if dZ == 0 {
		goto N
	}
	br = T
	bs = Q
O:
	ar = aq
	p = br
	as = B
	U = bs
B:
	d2 = m.G1
	if d2 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as+12))) = U
	d3 = m.G0
	at = d3 - 16
	m.G0 = at
	if p == 0 {
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[30]))
	if d4 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn8210(m, p)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = at + 16
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aw+20))) = d9
	if h != 0 {
		ay = ar
		bB = p
		az = aw
		bC = h
		bD = U
		bE = n
		goto R
	}
	bv = 1
S:
	bw = ar
	bx = p
	by = h
	bz = U
	bA = n
	ax = bv
T:
	ea = m.G1
	if ea == 0 {
		goto U
	}
	ay = bw
	bB = bx
	az = ax
	bC = by
	bD = bz
	bE = bA
R:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 5) != 0 {
		goto V
	}
W:
	eG = m.G1
	if eG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 32
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = bO
	k = bV
	aC = bP
	aD = bQ
	aE = bR
	aF = bS
	aG = bT
	W = bU
	goto i
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = y
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = x
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 32
	m.StepsLeft = b
	return 0
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	l = b2
	goto k
l:
	b4 = m.G0
	F = b4 - 48
	m.G0 = F
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = X
	aH = X + 20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = aI
	c = F
	G = aH
	f = X
	H = base.B2i32(E&3 == 0)
	I = aI
	goto m
n:
	aJ = 0
	if H == aJ {
		bw = k
		bx = G
		by = H
		bz = I
		bA = W
		ax = aJ
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I | 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(f+aK)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aM+aK)))
	aN = base.B2i32(b6 != b7)
	if aN == Y {
		goto Y
	}
	aa = Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa
	ab = aa
	J = aN
	q = aL
	K = Z
	goto o
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	aa = b8
	goto Z
p:
	m.StepsLeft = b - 1
	ca = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		s = k
		t = ab
		u = f
		v = J
		w = q
		x = K
		y = 0
		goto a
	}
	g = ca
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	goto s
t:
	ce = m.G1
	if ce == 2 {
		goto aa
	}
	d = g
	aQ = 0
ab:
	cl = m.G0
	cm = m.G1
	if cm != 0 {
		goto ac
	}
	ac = cl
ad:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto ae
	}
	aR = 0
af:
	if base.B2i32(cn == 0)|base.B2i32(aR == 0) != 0 {
		goto ag
	}
	aT = d
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = 1
	cI = m.G1
	if cI == aW {
		s = k
		t = g
		u = f
		v = J
		w = q
		x = K
		y = aW
		goto a
	}
	h = aV
	goto u
aj:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = d
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	aV = 0
	goto e
aa:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d = cj
	aQ = ck
	goto ab
ac:
	ac = aQ
	goto ad
ae:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aR = cu
	goto af
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	switch cv {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	case 3:
		goto am
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		goto aj
	}
	aT = ad
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	ad = -1
	goto d
am:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = 2
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	ad = cw
	goto d
al:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = 2
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aS
	ad = aS
	goto d
ai:
	m.G0 = ac
	aV = aT
	goto e
v:
	n = K
	goto w
x:
	if n != 0 {
		r = k
		B = f
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z = cL
	goto y
z:
	A = 0
	cN = m.G1
	if cN == 2 {
		goto an
	}
	N = z
	aX = A
	aY = A
	aZ = A
ao:
	cW = m.G1
	if cW == 2 {
		goto ap
	}
	a0 = A
aq:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto ar
	}
	a1 = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(N+a1)))
	a3 = 16
	a4 = a2 + a3
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+a3)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a7+44)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a6+a1)))
	if c6 == c7 {
		goto as
	}
	ae = a5
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	af = c5
	ag = a8
	ah = ae
	a9 = base.B2i32(ae == a8)
au:
	if a9 != 0 {
		goto av
	}
	ba = 1
aw:
	ai = 0
	c9 = m.G1
	if base.B2i32(c9 == ai)|base.B2i32(a0 == ai) != 0 {
		goto ax
	}
	bb = ai
ay:
	if bb != 0 {
		goto az
	}
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		s = k
		t = g
		u = z
		v = h
		w = q
		x = n
		y = 2
		goto a
	}
	aj = bc
	goto A
an:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	cT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cS
	aX = cV
	aY = cT
	aZ = cU
	goto ao
aC:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = af
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bc = 0
	goto f
ap:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto aq
ar:
	af = aX
	ag = aY
	ah = aZ
	a9 = A
	goto au
as:
	c8 = *(*int32)(unsafe.Add(a, uint32(a7+48)))
	ae = c8
	goto at
av:
	ba = c3
	goto aw
ax:
	bb = ba
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7443(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aC
	}
	goto aA
aB:
	bc = af
	goto f
D:
	bd = c + 16
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bd
	P = base.B2i32(r+1073741824 < 0)
	Q = bd
	goto E
F:
	be = 1
	bf = r << (uint(be) % 32)
	bq = bf
	ap = bf | be
	goto I
G:
	ak = 0
	dq = m.G1
	if dq == 2 {
		goto aD
	}
	C = r
	bg = ak
	bh = ak
aE:
	dy = m.G1
	if dy == 2 {
		goto aF
	}
	bi = ak
aG:
	dF = m.G1
	if dF == 0 {
		goto aH
	}
	R = bg
	S = bh
aI:
	dH = m.G1
	bk = 0
	if base.B2i32(dH == bk)|base.B2i32(bi == bk) != 0 {
		goto aJ
	}
	o = R
aK:
	dK = m.G1
	if dK == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dV = m.G1
	if dV == 1 {
		s = r
		t = P
		u = B
		v = h
		w = Q
		x = n
		y = 3
		goto a
	}
	bp = bo
	goto H
aD:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(al)+8))
	C = dv
	bg = dw
	bh = dx
	goto aE
aM:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = C
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = S
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	bo = 0
	goto g
aF:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bi = dE
	goto aG
aH:
	bj = C >> 31
	dG = *(*int32)(unsafe.Add(a, _consts[9]))
	R = dG
	S = bj ^ C - bj
	goto aI
aJ:
	am = 1
	m.StepsLeft = b - 1
	dI = Fn1604(m, R, am, am)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == am {
		goto aM
	}
	o = dI
	goto aK
aL:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an&16384 != 0 {
		goto aN
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = S
	bm = an
	bn = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bn
	if C < 0 {
		goto aP
	}
aQ:
	bo = o
	goto g
aN:
	bl = an&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	bm = bl
	bn = S
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(o))) = bm & -8193
	goto aQ
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	aq = 0
	T = c + 12
	goto K
L:
	m.StepsLeft = b - 1
	Fn7146(m, E, T)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		s = aq
		t = T
		u = B
		v = h
		w = Q
		x = n
		y = 4
		goto a
	}
	goto M
N:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	br = d1
	bs = d0
	goto O
P:
	bv = as
	goto S
Q:
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	if bt == 0 {
		goto aR
	}
	D = bt
aS:
	if D == 0 {
		V = D
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if d6 != 0 {
		V = D
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn2890(m, d7, p)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	d8 = Fn2800(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, d8, p)
	a = m.M
	b = m.StepsLeft
	goto c
aR:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	av = 0
	if au == av {
		V = av
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if bu == 0 {
		V = av
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	D = d5
	goto aS
U:
	m.G0 = c + 48
	m.StepsLeft = b
	return ax
V:
	ec = m.G1
	if ec == 2 {
		goto aT
	}
	aA = az
aU:
	ej = m.G1
	if ej == 2 {
		goto aV
	}
	bF = 0
aW:
	eq = m.G1
	if eq == 0 {
		goto aX
	}
	aB = aA
aY:
	es = m.G1
	bH = 0
	if base.B2i32(es == bH)|base.B2i32(bF == bH) != 0 {
		goto aZ
	}
a0:
	eu = m.G1
	if eu == 0 {
		goto a1
	}
a2:
	eF = m.G1
	if eF == 1 {
		s = ay
		t = bB
		u = az
		v = bC
		w = bD
		x = bE
		y = 5
		goto a
	}
	goto W
aT:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aA = ei
	goto aU
a3:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + bI
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = aB
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + bI
	goto a2
aV:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bF = ep
	goto aW
aX:
	bG = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(bG+16))) = ay
	er = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	aB = er
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8012(m, aB)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, an, ao, ap, aq, ar, g, as, at, au, av, aw, ax, ay, q, e int32
	var b, Q, R, D, E, az, aA, aB, aC, aD, aE, aF, l, aG, S, L int32
	var h, aH, aI, r, aJ, T, aK, U, V, aL, aM, s, aN, W, t, aO int32
	var aP, X, aQ, Y, aR, aS, Z, d, f, F, i, aT, aa, aU, ab, aV int32
	var aW, N, ac, ad, ae, G, O, n, aX, af, H, o, aY, aZ, a0, a1 int32
	var a2, a3, P, a4, a5, u, ag, j, a6, ah, I, J, a7, ai, a8, aj int32
	var ak, a9, v, ba, bb, bc, K, bd, be, bf, al, am, bg, bh, bi, w int32
	var x, y, z, A, B, C, bj, bk, bl, bm, bn, bo, k, bp, bq, br int32
	_ = bh
	p = 0
	an = m.G1
	if an == 2 {
		goto h
	}
	q = l0
	e = l1
	b = l2
	Q = p
	R = p
	D = p
	E = p
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	l = p
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	L = Q
	h = R
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	r = L
o:
	aJ = m.G1
	if r != 0 {
		goto p
	}
	T = 1
q:
	if T != 0 {
		goto r
	}
	t = e
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	Y = q
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	Z = r
w:
	d = Y
	f = t
	F = Z
	i = h
d:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	G = F
	O = D
	n = E
y:
	aX = m.G1
	if aX == 0 {
		goto z
	}
	H = G
	o = O
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
C:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	ah = H
F:
	I = ah
	J = o
e:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	v = d
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	K = f
J:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf | v&3158016
	al = base.B2i32(K == 0)
L:
	if al != 0 {
		goto M
	}
	am = 1
N:
	if am != 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = as
	e = ay
	b = at
	Q = au
	R = av
	D = aw
	E = ax
	goto i
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = C
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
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
	l = aF
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	L = base.B2i32(S&4096 == 0)
	h = S
	goto m
n:
	if L != 0 {
		r = h & 2048
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = aI
	f = e
	F = h
	i = h
	goto d
p:
	T = aJ
	goto q
r:
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(l == U) != 0 {
		goto Q
	}
	s = e
R:
	aN = m.G1
	if aN == 0 {
		goto S
	}
	t = s
	goto s
Q:
	V = 1
	m.StepsLeft = c - 1
	aL = Fn5886(m, q, e, V)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == V {
		w = q
		x = e
		y = r
		z = h
		A = D
		B = E
		C = 0
		goto a
	}
	s = aL
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	d = s
	f = s
	F = W
	i = W
	goto d
t:
	m.StepsLeft = c - 1
	aP = Fn5887(m, t)
	a = m.M
	c = m.StepsLeft
	X = 1
	aQ = m.G1
	if aQ == X {
		w = q
		x = t
		y = r
		z = h
		A = D
		B = E
		C = X
		goto a
	}
	Y = aP
	goto u
v:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = aS
	goto w
x:
	aa = 12288
	if F&aa == aa {
		goto T
	}
	ab = d + 16
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aV&32 == 0 {
		N = ab
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	N = aW
f:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = N
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac | 8192
	ad = 0
	ae = base.B2i32(b == ad)
	G = ac
	O = ae
	n = ae | base.B2i32(b&3 != ad)
	goto y
T:
	aU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	N = aU
	goto f
z:
	af = 0
	if base.B2i32(n == af)&base.B2i32(G < af) != 0 {
		I = G
		J = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	H = base.B2i32(d == 0)
	o = d & 3
	goto A
B:
	if H != 0 {
		goto b
	}
	if o != 0 {
		goto b
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn2819(m, b, d)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = d
		x = f
		y = H
		z = i
		A = o
		B = n
		C = 2
		goto a
	}
	goto b
E:
	if n == 0 {
		goto U
	}
V:
	a3 = m.G0
	P = a3 - 16
	m.G0 = P
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a4 == 0 {
		goto W
	}
X:
	m.G0 = P + 16
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&131072 != 0 {
		j = u
		goto c
	}
	if d == 0 {
		j = u
		goto c
	}
	if o != 0 {
		j = u
		goto c
	}
	ag = u | 131072
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	j = ag
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a6|j&262144 != 0 {
		I = j
		J = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j | 262144
	ah = j
	goto F
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 | 4096
	goto V
W:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a5
	goto X
G:
	ai = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(f+ai)))
	*(*int32)(unsafe.Add(a, uint32(b+ai))) = a8
	aj = i | 12288
	ak = 532676608
	if i&ak == ak {
		v = aj
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 | aj&535834624
	m.StepsLeft = c
	return
I:
	m.StepsLeft = c - 1
	bb = Fn1919(m, f)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		w = v
		x = f
		y = I
		z = i
		A = J
		B = n
		C = 3
		goto a
	}
	K = bb
	goto J
K:
	al = v
	goto L
M:
	am = bd
	goto N
O:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 4) != 0 {
		goto Y
	}
g:
	goto P
Y:
	m.StepsLeft = c - 1
	bh = Fn1948(m, b, K)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = v
		x = K
		y = I
		z = i
		A = J
		B = n
		C = 4
		goto a
	}
	goto g
	goto g
}
func Fn6024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, e, f, J int32
	var Y, Z, t, aO, aP, aQ, aR, aS, aT, aU, g, aV, aW, K, w, c int32
	var aX, aa, ab, ac, L, N, aY, ad, aZ, a0, O, a1, d, ae, a2, af int32
	var x, y, a3, ag, ah, z, A, a4, ai, a5, a6, aj, a7, ak, B, a8 int32
	var al, am, an, a9, ba, P, bb, bc, bd, ao, C, D, E, be, bf, bg int32
	var Q, bh, bi, ap, aq, j, R, u, bj, F, bk, bl, ar, bm, as, at int32
	var G, h, au, av, bn, bo, bp, aw, H, bq, ax, ay, br, bs, k, az int32
	var bt, bu, aA, S, bv, bw, bx, I, by, bz, bA, v, T, U, bB, bC int32
	var bD, bE, V, bF, bG, aB, W, X, aC, bH, bI, bJ, l, n, o, p int32
	var q, bK, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	e = l0
	f = l1
	J = s
	Y = s
	Z = s
	t = s
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	g = s
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = Y
	c = Z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = w
m:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(g == ad) != 0 {
		goto n
	}
	O = e
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	d = O
	ae = N
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	x = J
	y = ae
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	z = x
	A = y
v:
	a4 = m.G1
	if z != 0 {
		goto w
	}
	ai = 1
x:
	if ai != 0 {
		goto y
	}
	B = A
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	C = z
	D = B
	E = t
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	Q = C
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	aq = D
F:
	j = Q
	R = aq
	u = E
G:
	bj = m.G1
	if bj != 0 {
		goto H
	}
	F = base.B2i32(j == 3145728)
I:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto J
	}
	if F != 0 {
		aA = F
		S = R
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	G = at
	h = ar
	au = base.B2i32(at != as)
L:
	if au != 0 {
		goto M
	}
	av = 1
N:
	if av != 0 {
		goto O
	}
	H = G
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	aA = H
	S = h
K:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	I = aA
S:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
	v = I
	T = j
	U = S
b:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	W = v
	X = T
	aC = U
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aI
	f = aN
	J = aJ
	Y = aK
	Z = aL
	t = aM
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto i
j:
	aW = m.G0
	K = aW - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = e
	w = base.B2i32(e == 0)
	c = K
	goto k
l:
	if w != 0 {
		L = w
		goto c
	}
	aa = e & 3
	if aa != 0 {
		L = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = base.B2i32(ab&31 == 5)
	if ab&31 == 5 {
		d = e
		ae = ac
		goto r
	}
	L = ac
c:
	N = L
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = e
		n = J
		o = N
		p = t
		q = 0
		goto a
	}
	O = aZ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	x = af & 3145728
	y = af
	goto t
u:
	if x != 0 {
		j = x
		R = y
		u = t
		goto G
	}
	ag = 127
	ah = int32(uint32(y)>>22) & ag
	z = base.B2i32(ah != ag)
	A = ah
	goto v
w:
	ai = a4
	goto x
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	ak = A
ac:
	B = ak
	goto z
ab:
	m.StepsLeft = b - 1
	a6 = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a7 = m.G1
	if a7 == aj {
		l = d
		n = z
		o = A
		p = t
		q = aj
		goto a
	}
	ak = a6
	goto ac
A:
	al = d + 16
	am = 0
	if B < am {
		P = am
		goto d
	}
	an = B & 16777215
	a9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a9 <= an {
		P = 0
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[32])))
	P = ba
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&32 != 0 {
		goto ad
	}
	ao = al
ae:
	C = ao
	D = P
	E = bb
	goto B
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = bd
	goto ae
C:
	m.StepsLeft = b - 1
	bf = Fn5894(m, C, E, D)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = d
		n = C
		o = D
		p = E
		q = 2
		goto a
	}
	Q = bf
	goto D
E:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = Q | bi&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	goto F
H:
	F = d
	goto I
J:
	G = F
	h = R
	au = u
	goto L
M:
	av = bk
	goto N
O:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	aw = G
ag:
	H = aw
	goto P
af:
	m.StepsLeft = b - 1
	bo = Fn1919(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = G
		n = j
		o = h
		p = u
		q = 3
		goto a
	}
	aw = bo
	goto ag
Q:
	ax = 0
	if H < ax {
		k = ax
		goto e
	}
	ay = H & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[66]))
	if br <= ay {
		k = 0
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[32])))
	k = bs
e:
	if j == 1048576 {
		goto ah
	}
	bu = base.B2i32(k != f)
	if k != f {
		v = k
		T = bu
		U = h
		goto b
	}
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
ah:
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bt = base.B2i32(az == 1)
	if az == 1 {
		goto ai
	}
	v = k
	T = bt
	U = h
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	I = bx
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16945227, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		l = I
		n = j
		o = S
		p = u
		q = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bC = *(*int32)(unsafe.Add(a, _consts[67]))
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	if bD == f {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = bE
ak:
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if bF == v {
		goto al
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aB = bG
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	W = c + 16
	X = bC
	aC = V
	goto X
aj:
	V = 16939730
	goto ak
al:
	aB = 16939730
	goto am
Y:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16807212, W)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		l = W
		n = X
		o = aC
		p = u
		q = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6033(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF, aG, b, e, W int32
	var X, Y, Z, aH, aI, aJ, aK, aL, aM, aN, w, aO, aP, C, aa, x int32
	var c, f, g, aQ, o, ab, aR, D, l, aS, aT, aU, y, ac, z, aV int32
	var ad, E, F, ae, af, aW, ag, aX, ah, ai, G, aj, ak, H, r, s int32
	var al, am, I, J, K, L, aY, an, aZ, a0, h, i, j, k, a1, ao int32
	var ap, aq, ar, as, at, a2, A, t, u, v, a3, a4, a5, B, a6, a7 int32
	var au, a8, N, a9, O, P, ba, bb, bc, av, bd, Q, R, S, T, U int32
	var V, be, bf, bg, bh, bi, bj, p, bk, bl, bm int32
	q = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	b = l0
	e = l1
	W = q
	X = q
	Y = q
	Z = q
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	w = q
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	x = W
	c = X
	f = Y
	g = Z
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	I = b
	J = x
	K = f
	L = g
o:
	aY = m.G1
	an = 0
	if base.B2i32(aY == an)|base.B2i32(w == an) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	h = I
	i = J
	j = K
	k = L
a:
	a1 = m.G1
	if a1 != 0 {
		goto s
	}
	ao = 2097152
	ap = -1073733627
t:
	aq = h
	ar = i
	as = ao
	at = ap
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
w:
	A = aq
	t = ar
	u = at
	v = as
c:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	B = A
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(w == 1) != 0 {
		goto z
	}
	N = B
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	O = N
	P = e
C:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
	av = t
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aB
	e = aG
	W = aC
	X = aD
	Y = aE
	Z = aF
	goto i
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = V
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = U
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = d
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = aN
	goto k
l:
	aP = m.G0
	C = aP - 32
	m.G0 = C
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	x = base.B2i32(e <= aa)
	c = C
	f = -1065345019
	g = 1048576
	goto m
n:
	if x != 0 {
		H = x
		r = f
		s = g
		goto d
	}
	o = b + e
	if uint32(b) < uint32(o) {
		goto G
	}
H:
	if uint32(e) < 4 {
		F = b
		goto e
	}
	D = b & 3
	if D != 0 {
		goto I
	}
	y = b
J:
	ac = o - 3
	if uint32(ac) <= uint32(y) {
		F = y
		goto e
	}
	z = y
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = aV & -2139062144
	if ad != 0 {
		goto L
	}
	E = z + 4
	if uint32(E) < uint32(ac) {
		z = E
		goto K
	}
	F = E
e:
	ae = o - F
	switch ae - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto M
	default:
		H = ae
		r = f
		s = g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	if b != 0 {
		A = b
		t = H
		u = r
		v = s
		goto c
	}
	al = 16976656
	am = base.B2i32(e == 0)
	if e == 0 {
		A = al
		t = am
		u = r
		v = s
		goto c
	}
	I = al
	J = am
	K = r
	L = s
	goto o
G:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aR = base.B2i32(ab < 0)
	if ab < 0 {
		h = b
		i = aR
		j = f
		k = g
		goto a
	}
	goto H
L:
	G = int32(uint32(base.I32_ctz(ad))>>3) + z
	if G != 0 {
		goto N
	}
	aj = -1065345019
O:
	if G != 0 {
		goto P
	}
	ak = 1048576
Q:
	H = G
	r = aj
	s = ak
	goto d
I:
	l = b - D + 4
	switch D - 2 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(l-3))))
	if aS < 0 {
		h = b
		i = l
		j = f
		k = g
		goto a
	}
R:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l-2))))
	if aT < 0 {
		h = b
		i = l
		j = f
		k = g
		goto a
	}
S:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l-1))))
	if aU < 0 {
		h = b
		i = l
		j = f
		k = g
		goto a
	}
	y = l
	goto J
f:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o-1))))
	ai = base.B2i32(ah < 0)
	if ah < 0 {
		h = b
		i = ai
		j = f
		k = g
		goto a
	}
	aq = b
	ar = ai
	as = 1048576
	at = -1065345019
	goto u
g:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o-2))))
	aX = base.B2i32(ag < 0)
	if ag < 0 {
		h = b
		i = aX
		j = f
		k = g
		goto a
	}
	goto f
M:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o-3))))
	aW = base.B2i32(af < 0)
	if af < 0 {
		h = b
		i = aW
		j = f
		k = g
		goto a
	}
	goto g
N:
	aj = -1073733627
	goto O
P:
	ak = 2097152
	goto Q
p:
	m.StepsLeft = d - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	d = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = I
		R = e
		S = J
		T = K
		U = L
		V = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = k
	ap = j
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u | v
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(a5)
	B = c + 4
	goto y
z:
	m.StepsLeft = d - 1
	a7 = Fn5883(m, B)
	a = m.M
	d = m.StepsLeft
	au = 1
	a8 = m.G1
	if a8 == au {
		Q = B
		R = e
		S = t
		T = u
		U = v
		V = au
		goto b
	}
	N = a7
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	O = c + 4
	P = c + 30
	goto C
D:
	m.StepsLeft = d - 1
	bb = Fn5867(m, 18654384, O, P)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		Q = O
		R = P
		S = t
		T = u
		U = v
		V = 2
		goto b
	}
	av = bb
	goto E
F:
	m.G0 = c + 32
	m.StepsLeft = d
	return av
}
func Fn6331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, g, G, H, U, V, W, X, Y, Z, aa, aV, aW, aX, aY, aZ int32
	var a0, a1, I, a2, a3, ab, ac, J, i, ad, a4, ae, n, af, ag, s int32
	var h, K, a5, ah, t, u, a6, a7, L, j, a8, o, v, e, a9, ba int32
	var w, bb, N, ai, aj, bc, bd, O, ak, be, bf, P, al, bg, bh, am int32
	var k, bi, x, an, p, y, bj, ao, bk, bl, Q, bm, z, A, q, bn int32
	var ap, aq, ar, R, r, l, bo, bp, bq, B, br, bs, as, bt, S, bu int32
	var at, T, bv, C, bw, au, bx, av, by, aw, bz, ax, ay, az, aA, D int32
	var E, F, bA, aB, bB, aC, aD, aE, aF, bC, bD, bE, bF, bG, bH, d int32
	var bI, bJ, bK int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	g = l0
	G = l1
	H = l2
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	I = f
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	J = U
	i = Y
	ad = aa
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	ae = X
	n = Z
n:
	af = J
	ag = V
	s = W
	h = ae
	K = ad
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	t = af
	u = ag
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	o = t
	v = u
	e = s
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	w = v
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	p = o
	y = w
w:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(I == ao) != 0 {
		goto x
	}
	Q = e
y:
	bm = m.G1
	if bm == 0 {
		R = p
		r = y
		l = Q
		goto d
	}
	z = p
	A = y
	q = Q
a:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	aq = z
	ar = q
A:
	R = aq
	r = A
	l = ar
d:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	B = R
C:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
	S = B
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	ay = S
	az = r
	aA = l
G:
	D = ay
	E = az
	F = aA
b:
	bA = m.G1
	if bA == 0 {
		goto H
	}
c:
	bB = m.G1
	if bB == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 40
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aL
	G = aU
	H = aM
	U = aN
	V = aO
	W = aP
	X = aQ
	Y = aR
	Z = aS
	aa = aT
	goto h
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aF
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 40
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
	I = a1
	goto j
k:
	a3 = m.G0
	ab = a3 - 16
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	J = base.B2i32(ac <= 0)
	i = ab
	ad = ac
	goto l
m:
	if J != 0 {
		goto c
	}
	ae = 0
	n = g + 12
	goto n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	t = ah
	u = base.B2i32(ah == 0)
	goto q
r:
	if u != 0 {
		D = t
		E = u
		F = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 2
	j = *(*int32)(unsafe.Add(a, uint32(h+(a7<<(uint(L)%32)+t))))
	a8 = base.B2i32(uint32(j) < uint32(L))
	if uint32(j) < uint32(L) {
		D = j
		E = a8
		F = s
		goto b
	}
	o = j
	v = base.B2i32(uint32(j) < 350)
	e = int32(uint32(j) >> 1)
	goto s
t:
	if v != 0 {
		R = o
		r = v
		l = e
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[68]))
	w = base.B2i32(uint32(ba) <= uint32(e))
	goto u
v:
	if w != 0 {
		z = o
		A = w
		q = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	ai = int32(uint32(o) >> 10)
	aj = N + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bc&1 == 0 {
		goto K
	}
	O = aj
L:
	ak = 0
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(be) <= uint32(ai) {
		k = ak
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = *(*int32)(unsafe.Add(a, uint32(bf+ai<<2)))
	if P == 0 {
		k = ak
		goto f
	}
	al = P + 20
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bg&1 != 0 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bh
N:
	k = am + e&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	bi = base.B2i32(k == 0)
	if k == 0 {
		z = bi
		A = k
		q = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	an = base.B2i32(x == 0)
	if x == 0 {
		z = x
		A = an
		q = e
		goto a
	}
	p = x
	y = an
	goto w
K:
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	O = bd
	goto L
M:
	am = al
	goto N
x:
	m.StepsLeft = b - 1
	bk = Fn6285(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aC = p
		aD = y
		aE = e
		aF = 0
		goto e
	}
	Q = bk
	goto y
z:
	ap = q << 4
	aq = ap
	ar = ap | 15
	goto A
B:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(h+bp)))
	B = bq
	goto C
D:
	m.StepsLeft = b - 1
	bs = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l, B, H)
	a = m.M
	b = m.StepsLeft
	as = 1
	bt = m.G1
	if bt == as {
		aC = B
		aD = r
		aE = l
		aF = as
		goto e
	}
	S = bs
	goto E
F:
	at = S - 1
	switch at {
	case 0:
		goto c
	case 1:
	default:
		D = at
		E = r
		F = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	C = h + (T + bv<<2)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bw&1 == 0 {
		goto O
	}
P:
	av = g + 4
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = by - aw
	*(*int32)(unsafe.Add(a, uint32(T+h))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = bz & aw
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	ay = C
	az = ax
	aA = T
	goto G
O:
	au = g + 8
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bx - 1
	goto P
H:
	aB = K - 1
	if aB != 0 {
		af = D
		ag = E
		s = F
		h = h + 4
		K = aB
		goto o
	}
	goto c
I:
	m.G0 = i + 16
	goto J
}
func Fn6414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, aF, H, c int32
	var g, I, V, W, X, aG, aH, aI, aJ, aK, aL, aM, h, aN, Y, Z int32
	var aa, aO, aP, ab, z, u, v, i, aQ, aR, ac, aS, aT, ad, e, aU int32
	var A, aV, aW, ae, af, aX, ag, ah, J, B, l, aY, C, K, L, aZ int32
	var ai, a0, a1, aj, a2, ak, a3, d, a4, N, D, al, am, a5, O, an int32
	var ao, E, F, P, a6, a7, a8, ap, Q, R, S, a9, ba, G, bb, bc int32
	var bd, w, n, x, y, be, bf, bg, aq, T, ar, as, bh, bi, U, bj int32
	var bk, bl, o, p, q, r, s, t, bm, bn, bo, bp, bq, br, j, bs int32
	var bt, bu int32
	var at, bv int64
	k = 0
	au = m.G1
	if au == 2 {
		goto c
	}
	H = l0
	c = l1
	g = k
	I = k
	V = k
	W = k
	X = k
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	h = k
f:
	aN = m.G1
	if aN == 0 {
		goto g
	}
	z = H
	u = V
	v = W
	i = X
h:
	aQ = m.G1
	if aQ|z == 0 {
		e = v >> 1
		goto i
	}
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(h == ac) != 0 {
		goto j
	}
	ad = I
k:
	e = ad
i:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	A = base.B2i32(e <= 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	J = A
	B = g
	l = i
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	L = J
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	aj = L
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	E = aj
	F = c
	P = B
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	ap = E
	Q = F
	R = P
	S = l
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	G = ap
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	w = G
	n = Q
	x = R
	y = S
b:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	aq = w
	T = n
	ar = x
	as = y
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	U = aq
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = az
	c = aF
	g = aA
	I = aB
	V = aC
	W = aD
	X = aE
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 28
	m.StepsLeft = b
	return 0
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	h = aM
	goto f
g:
	Y = m.G0
	Z = 16
	aa = Y - Z
	m.G0 = aa
	aO = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP-12)))
	z = base.B2i32(ab&1 == 0)
	u = aa
	v = ab
	i = Y
	goto h
j:
	m.StepsLeft = b - 1
	aS = Fn4254(m, v)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = z
		p = c
		q = g
		r = I
		s = i
		t = 0
		goto a
	}
	ad = aS
	goto k
l:
	A = z
	goto m
n:
	if A != 0 {
		ap = A
		Q = c
		R = g
		S = i
		goto A
	}
	aW = base.B2i32(c == 0)
	if c == 0 {
		w = aW
		n = c
		x = g
		y = i
		goto b
	}
	ae = c & 3
	if ae != 0 {
		w = ae
		n = c
		x = g
		y = i
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = base.B2i32(af&31 != 12)
	if af&31 != 12 {
		w = aX
		n = c
		x = g
		y = i
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	J = ah
	B = ag
	l = ah
	goto o
p:
	C = J
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18008256 {
		aj = C
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if K != 0 {
		C = K
		goto P
	}
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, l, 18008256)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a0 = m.G1
	if a0 == ai {
		o = L
		p = c
		q = B
		r = e
		s = l
		t = ai
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = c + 20
	if B&1 == 0 {
		goto Q
	}
	d = ak
R:
	a4 = *(*int32)(unsafe.Add(a, _consts[30]))
	at = *(*int64)(unsafe.Add(a, uint32(a4+192)))
	N = d + 8
	bv = *(*int64)(unsafe.Add(a, uint32(N)))
	if at != bv {
		goto S
	}
	am = N
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a5 == 0 {
		aq = d
		T = c
		ar = am
		as = l
		goto J
	}
	O = d + 52
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	if an < e {
		goto U
	}
	ao = 0
V:
	E = d + 44
	F = ao
	P = O
	goto w
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = a3
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(N))) = at
	D = d + 44
	*(*int32)(unsafe.Add(a, uint32(d+48))) = D
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = al
	*(*int32)(unsafe.Add(a, uint32(d+40))) = al
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	am = D
	goto T
U:
	ao = e - an
	goto V
x:
	m.StepsLeft = b - 1
	Fn6397(m, E, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = E
		p = F
		q = P
		r = e
		s = l
		t = 2
		goto a
	}
	goto y
z:
	m.G0 = u + 16
	m.StepsLeft = b
	return v
B:
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	G = ba
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16849865, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		o = G
		p = Q
		q = R
		r = e
		s = S
		t = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn2372(m, n, 16851752)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		o = w
		p = n
		q = x
		r = e
		s = y
		t = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	bi = *(*int32)(unsafe.Add(a, _consts[29]))
	U = bi
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16876178, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		o = U
		p = T
		q = ar
		r = e
		s = as
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, aO, e, f, L int32
	var N, O, P, aP, aQ, aR, aS, aT, aU, aV, q, aW, aX, Q, R, aY int32
	var t, aZ, S, T, U, V, W, X, Y, Z, l, aa, g, i, n, a0 int32
	var a1, u, a2, ab, ac, a3, a4, D, a5, ad, ae, af, v, a6, ag, ah int32
	var c, d, E, a7, a8, w, a9, ai, aj, ak, F, ba, bb, al, bc, x int32
	var bd, h, r, be, bf, am, bg, bh, G, bi, bj, bk, an, ao, s, bl int32
	var bm, H, I, bn, J, K, bo, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, o, bp, aD, y, z, A, B, C, bq, br, bs int32
	var bt, bu, bv, p, bw, bx, by int32
	j = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	e = l0
	f = l1
	L = j
	N = j
	O = j
	P = j
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	q = j
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	l = L
	aa = j
	g = N
	i = O
	n = P
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	u = n
m:
	a2 = m.G1
	ab = 0
	if base.B2i32(a2 == ab)|base.B2i32(q == ab) != 0 {
		goto n
	}
	D = l
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	ae = D
q:
	af = ae
	v = u
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	c = e
	d = f
	E = af
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	w = E
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	F = w
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	x = c
z:
	bd = m.G1
	if bd == 0 {
		ao = x
		s = x >> 1
		goto A
	}
	h = x
	r = F
c:
	be = m.G1
	if be == 0 {
		goto B
	}
C:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
	G = r
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
	an = d
G:
	ao = h
	s = an
A:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	H = ao
	I = s
d:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	J = H
	K = I
e:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	aC = g
K:
	o = aC
a:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e = aJ
	f = aK
	L = aL
	N = aM
	O = aO
	P = aN
	goto g
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = C
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	m.StepsLeft = b
	return 0
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = aV
	goto i
j:
	aX = m.G0
	Q = aX - 32
	m.G0 = Q
	R = 20
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e+R))))
	t = 63
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(f+R))))
	S = 16
	T = *(*int32)(unsafe.Add(a, uint32(e+S)))
	U = 23
	V = *(*int32)(unsafe.Add(a, uint32(f+S)))
	W = 18
	X = 31
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	l = Y
	aa = base.B2i32(Y&Z&1 == 0)
	g = aY&t - aZ&t + (int32(uint32(T)>>(uint(U)%32))&t-int32(uint32(V)>>(uint(U)%32))&t)*60 + (int32(uint32(T)>>(uint(W)%32))&X-int32(uint32(V)>>(uint(W)%32))&X)*3600
	i = Q
	n = Z
	goto k
l:
	if aa != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
		u = i + 16
		goto m
	}
	a1 = base.B2i32(l != n)
	if l != n {
		af = a1
		v = n
		goto r
	}
	J = e
	K = f
	goto e
n:
	ac = 1
	m.StepsLeft = b - 1
	a3 = Fn6978(m, l, 140, ac, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ac {
		y = e
		z = f
		A = l
		B = u
		C = 0
		goto b
	}
	D = a3
	goto o
p:
	ad = D & -3
	if ad != 0 {
		J = e
		K = f
		goto e
	}
	ae = ad
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ag
	d = ah
	E = base.B2i32(ag&ah&1 == 0)
	goto t
u:
	if E != 0 {
		w = base.B2i32(c == 0)
		goto v
	}
	a8 = base.B2i32(c < d)
	if c < d {
		H = a8
		I = d
		goto d
	}
	o = g + 86400
	goto a
w:
	if w != 0 {
		h = c
		r = w
		goto c
	}
	ai = c & 3
	if ai != 0 {
		h = c
		r = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		h = c
		r = ak
		goto c
	}
	F = ak
	goto x
y:
	m.StepsLeft = b - 1
	bb = Fn1653(m, c, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bc = m.G1
	if bc == al {
		y = c
		z = d
		A = F
		B = v
		C = al
		goto b
	}
	x = bb
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	goto C
D:
	am = 1
	m.StepsLeft = b - 1
	bg = Fn6978(m, h, 135, am, i)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == am {
		y = h
		z = d
		A = r
		B = v
		C = 2
		goto b
	}
	G = bg
	goto E
F:
	m.StepsLeft = b - 1
	bj = Fn1615(m, G, h, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		y = h
		z = d
		A = G
		B = v
		C = 3
		goto b
	}
	an = bj
	goto G
H:
	bm = base.B2i32(s < 0)
	if s < 0 {
		H = bm
		I = s
		goto d
	}
	o = g + 86400
	goto a
I:
	o = g - 86400
	goto a
J:
	ap = 16
	aq = *(*int32)(unsafe.Add(a, uint32(J+ap)))
	ar = 9
	as = 15
	at = int32(uint32(aq)>>(uint(ar)%32)) & as
	au = *(*int32)(unsafe.Add(a, uint32(K+ap)))
	av = int32(uint32(au)>>(uint(ar)%32)) & as
	if at != av {
		goto M
	}
	ax = 13
	ay = 31
	az = int32(uint32(aq)>>(uint(ax)%32)) & ay
	aA = int32(uint32(au)>>(uint(ax)%32)) & ay
	if az == aA {
		o = g
		goto a
	}
	if uint32(az) < uint32(aA) {
		goto N
	}
	aB = 86400
O:
	aC = g + aB
	goto K
M:
	if uint32(at) < uint32(av) {
		goto P
	}
	aw = 86400
Q:
	o = g + aw
	goto a
P:
	aw = -86400
	goto Q
N:
	aB = -86400
	goto O
L:
	m.G0 = i + 32
	aD = 1
	m.StepsLeft = b
	return o<<(uint(aD)%32) | aD
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bj, bk, bl, bm, bn, e, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, T, U, A, o, B, L, ae, af, aC, aD, ag, bz, bA, bB int32
	var bC, bD, bE, bF, l, bG, bH, aE, V, j, bI, aF, aG, bJ, bK, f int32
	var bL, ah, bM, aH, ai, aI, W, X, N, bN, aJ, bO, bP, aK, bQ, aL int32
	var Y, bR, aM, p, Z, aj, aN, aO, d, bS, aa, c, ab, bT, bU, bV int32
	var C, bW, bX, q, D, bY, aP, ak, bZ, E, b0, b1, b2, b3, b4, F int32
	var b5, b6, b7, b8, b9, ca, h, aQ, al, aR, aS, aT, cb, cc, cd, ce int32
	var cf, cg, ch, aU, ci, cj, ck, cl, aV, aW, cm, am, aX, an, cn, aY int32
	var aZ, ac, O, ao, a0, co, cp, cq, ap, cr, a1, cs, ct, cu, cv, aq int32
	var a2, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, G, cG, cH, cI, cJ int32
	var cK, ar, cL, n, P, cM, a3, cN, cO, cP, k, cQ, as, cR, cS, cT int32
	var a4, Q, r, cU, at, au, H, cV, cW, I, cX, cY, cZ, c0, c1, J int32
	var c2, c3, c4, c5, c6, c7, i, a5, av, a6, a7, a8, c8, c9, da, db int32
	var dc, dd, de, a9, df, dg, dh, di, ba, bb, dj, aw, bc, ax, dk, bd int32
	var be, ad, R, ay, bf, dl, dm, dn, az, do, bg, dp, dq, dr, ds, aA int32
	var bh, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, K, dD, dE, dF, dG int32
	var dH, bi, aB, dI, s, t, u, v, w, x, y, z, dJ, dK, dL, dM int32
	var dN, dO, g, dP, dQ, dR int32
	S = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	T = l0
	U = l1
	A = l2
	o = l3
	B = l4
	L = l5
	ae = l6
	af = l7
	aC = S
	aD = S
	ag = S
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	l = S
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	V = aC
	j = aD
n:
	bI = m.G1
	aF = 0
	if base.B2i32(bI == aF)|base.B2i32(l == aF) != 0 {
		goto o
	}
	f = ag
p:
	bL = m.G1
	if bL != 0 {
		goto q
	}
	ah = base.B2i32(f == 0)
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	W = ah
	X = U
	N = V
t:
	bN = m.G1
	if N != 0 {
		goto u
	}
	aJ = 1
v:
	if aJ != 0 {
		goto w
	}
	Y = N
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	aM = W
	p = A
z:
	Z = aM
	aj = X
	aN = o
	aO = L
	d = Y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto B
	}
	aa = aj
	c = aN
	ab = aO
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	C = aa
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	q = Z
	D = ab
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	ak = C
I:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
K:
	cK = m.G1
	if cK == 0 {
		goto L
	}
	ar = ak
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	n = ar
	P = D
O:
	cM = m.G1
	if P != 0 {
		goto P
	}
	a3 = 1
Q:
	if a3 != 0 {
		goto R
	}
	as = P
S:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
	a4 = d
U:
	Q = as
	r = a4
b:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	at = n
	au = Q
	H = r
c:
	cV = m.G1
	if base.B2i32(cV == 0)&base.B2i32(B != H) != 0 {
		goto W
	}
X:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(l == 6) != 0 {
		goto Y
	}
Z:
	dH = m.G1
	if dH != 0 {
		goto aa
	}
	bi = 0
ab:
	aB = bi
d:
	dI = m.G1
	if dI == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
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
	bw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+40))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = bo
	U = by
	A = bp
	o = bq
	B = br
	L = bs
	ae = bt
	af = bu
	aC = bv
	aD = bw
	ag = bx
	goto j
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = z
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 44
	m.StepsLeft = b
	return 0
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	l = bF
	goto l
m:
	bH = m.G0
	aE = bH - 16
	m.G0 = aE
	V = 0
	j = aE
	goto n
o:
	aG = 0
	m.StepsLeft = b - 1
	bJ = Fn6687(m, T, U, aG)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		s = T
		t = U
		u = A
		v = o
		w = L
		x = V
		y = ag
		z = aG
		goto a
	}
	f = bJ
	goto p
q:
	ah = T
	goto r
s:
	if ah != 0 {
		aB = V
		goto d
	}
	aH = 1
	if uint32(o) <= uint32(aH) {
		goto ad
	}
	ai = o
ae:
	if B != 0 {
		goto af
	}
	aI = ai
ag:
	W = ai
	X = aI
	N = B
	goto t
ad:
	ai = aH
	goto ae
af:
	aI = L
	goto ag
u:
	aJ = bN
	goto v
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 1) != 0 {
		goto ah
	}
	aL = N
ai:
	Y = aL
	goto x
ah:
	m.StepsLeft = b - 1
	bP = Fn2944(m, W)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bQ = m.G1
	if bQ == aK {
		s = W
		t = X
		u = A
		v = o
		w = L
		x = N
		y = f
		z = aK
		goto a
	}
	aL = bP
	goto ai
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	aM = X + Y
	p = A + o
	goto z
B:
	aa = j + 12
	c = aj
	ab = j + 8
	goto C
D:
	m.StepsLeft = b - 1
	bU = Fn6695(m, f, aa, p, ab, Z, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		s = Z
		t = aa
		u = p
		v = c
		w = ab
		x = d
		y = f
		z = 2
		goto a
	}
	C = bU
	goto E
F:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = bX - d
	D = base.B2i32(C == 2)
	goto G
H:
	if D != 0 {
		ar = C
		goto M
	}
	aP = base.B2i32(C != 4)
	if C != 4 {
		at = aP
		au = D
		H = d
		goto c
	}
	ak = aP
	goto I
J:
	E = 0
	b0 = m.G1
	if b0 == 2 {
		goto aj
	}
	h = f
	aQ = E
	al = E
	aR = E
	aS = E
	aT = E
ak:
	cb = m.G1
	if cb == 2 {
		goto al
	}
	aU = E
am:
	ci = m.G1
	if ci == 0 {
		goto an
	}
	am = aQ
	aX = al
	an = aT
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
	aY = am
	aZ = aX
	ac = aS
aq:
	O = aY
	ao = aZ
	a0 = aR
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto as
	}
	ap = a0
at:
	cr = m.G1
	a1 = 0
	if base.B2i32(cr == a1)|base.B2i32(aU == a1) != 0 {
		goto au
	}
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
e:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
f:
	cJ = m.G1
	if cJ == 1 {
		s = q
		t = ak
		u = p
		v = c
		w = D
		x = d
		y = f
		z = 3
		goto a
	}
	goto K
aj:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = b5
	aQ = ca
	al = b6
	aR = b7
	aS = b8
	aT = b9
	goto ak
ay:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = an
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	goto f
al:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aU = ch
	goto am
an:
	cj = *(*int32)(unsafe.Add(a, uint32(h+52)))
	if cj != 0 {
		goto az
	}
	aV = al
aA:
	aW = h + 60
	cm = *(*int32)(unsafe.Add(a, uint32(aW)))
	am = base.B2i32(cm <= 0)
	aX = aV
	an = aW
	goto ao
az:
	ck = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn2967(m, ck)
	a = m.M
	b = m.StepsLeft
	aV = cl
	goto aA
ap:
	if am != 0 {
		goto e
	}
	aY = 16
	aZ = 0
	ac = h + 48
	goto aq
as:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+O-16)))
	ap = cq
	goto at
au:
	m.StepsLeft = b - 1
	Fn6694(m, ap)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ay
	}
	goto av
aw:
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+O-12)))
	m.StepsLeft = b - 1
	Fn2967(m, cv)
	a = m.M
	b = m.StepsLeft
	aq = ao + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	cw = base.B2i32(aq < a2)
	if aq < a2 {
		O = O + 24
		ao = aq
		a0 = cw
		goto ar
	}
	goto e
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(h+32)))
	m.StepsLeft = b - 1
	Fn2967(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(h+48)))
	m.StepsLeft = b - 1
	Fn2967(m, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, h)
	a = m.M
	b = m.StepsLeft
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(af))) = c
	aB = d
	goto d
N:
	if c < 0 {
		at = ar
		au = D
		H = d
		goto c
	}
	n = c << 1
	P = base.B2i32(B != d)
	goto O
P:
	a3 = cM
	goto Q
R:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 4) != 0 {
		goto aB
	}
	k = P
aC:
	cQ = m.G1
	if cQ == 0 {
		goto aD
	}
	as = k
	goto S
aB:
	m.StepsLeft = b - 1
	cO = Fn2944(m, n)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		s = q
		t = n
		u = p
		v = c
		w = P
		x = d
		y = f
		z = 4
		goto a
	}
	k = cO
	goto aC
aD:
	if c == 0 {
		Q = k
		r = k
		goto b
	}
	if c == 0 {
		Q = k
		r = k
		goto b
	}
	base.MemoryCopy(m, k, d, c)
	Q = k
	r = k
	goto b
T:
	m.StepsLeft = b - 1
	cS = Fn2962(m, d, n, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		s = q
		t = n
		u = p
		v = c
		w = as
		x = d
		y = f
		z = 5
		goto a
	}
	a4 = cS
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q + r
	Z = n + r
	aj = n
	aN = c
	aO = Q
	d = r
	goto A
W:
	m.StepsLeft = b - 1
	Fn2967(m, H)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	I = 0
	cX = m.G1
	if cX == 2 {
		goto aE
	}
	i = f
	a5 = I
	av = I
	a6 = I
	a7 = I
	a8 = I
aF:
	c8 = m.G1
	if c8 == 2 {
		goto aG
	}
	a9 = I
aH:
	df = m.G1
	if df == 0 {
		goto aI
	}
	aw = a5
	bc = av
	ax = a8
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	bd = aw
	be = bc
	ad = a7
aL:
	R = bd
	ay = be
	bf = a6
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto aN
	}
	az = bf
aO:
	do = m.G1
	bg = 0
	if base.B2i32(do == bg)|base.B2i32(a9 == bg) != 0 {
		goto aP
	}
aQ:
	dq = m.G1
	if dq == 0 {
		goto aR
	}
g:
	du = m.G1
	if du == 0 {
		goto aS
	}
h:
	dG = m.G1
	if dG == 1 {
		s = q
		t = at
		u = p
		v = c
		w = au
		x = H
		y = f
		z = 6
		goto a
	}
	goto Z
aE:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = c2
	a5 = c7
	av = c3
	a6 = c4
	a7 = c5
	a8 = c6
	goto aF
aT:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ax
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	goto h
aG:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a9 = de
	goto aH
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(i+52)))
	if dg != 0 {
		goto aU
	}
	ba = av
aV:
	bb = i + 60
	dj = *(*int32)(unsafe.Add(a, uint32(bb)))
	aw = base.B2i32(dj <= 0)
	bc = ba
	ax = bb
	goto aJ
aU:
	dh = *(*int32)(unsafe.Add(a, uint32(i+16)))
	di = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn2967(m, dh)
	a = m.M
	b = m.StepsLeft
	ba = di
	goto aV
aK:
	if aw != 0 {
		goto g
	}
	bd = 16
	be = 0
	ad = i + 48
	goto aL
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+R-16)))
	az = dn
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn6694(m, az)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aT
	}
	goto aQ
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+R-12)))
	m.StepsLeft = b - 1
	Fn2967(m, ds)
	a = m.M
	b = m.StepsLeft
	aA = ay + 1
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	dt = base.B2i32(aA < bh)
	if aA < bh {
		R = R + 24
		ay = aA
		bf = dt
		goto aM
	}
	goto g
aS:
	dv = *(*int32)(unsafe.Add(a, uint32(i+32)))
	m.StepsLeft = b - 1
	Fn2967(m, dv)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(i+48)))
	m.StepsLeft = b - 1
	Fn2967(m, dw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
aa:
	bi = H
	goto ab
ac:
	m.G0 = j + 16
	m.StepsLeft = b
	return aB
}
func Fn6742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bm, bn, bo, bp, bq, r, br, bs, bt, bu, bv, d, ax, s, t int32
	var u, bw, bx, by, bz, bA, bB, bC, e, bD, f, bE, bF, ay, az, Y int32
	var g, h, bG, v, aA, Z, aa, ab, bH, aB, bI, bJ, ac, E, bK, aC int32
	var bL, w, bM, c, ad, bN, bO, aD, ae, af, bP, bQ, bR, F, bS, ag int32
	var G, H, I, bT, bU, bV, J, bW, aE, bX, bY, bZ, b0, b1, aF, b2 int32
	var b3, K, aG, b4, ah, b5, b6, b7, b8, b9, ca, cb, cc, aH, cd, ce int32
	var ai, cf, aI, aJ, aK, cg, ch, aL, ci, cj, ck, cl, cm, cn, aM, co int32
	var cp, cq, aN, aO, cr, aP, cs, aj, ak, x, y, aQ, aR, aS, aT, al int32
	var am, aU, L, aV, aW, aX, aY, aZ, a0, an, ao, N, ct, O, P, ap int32
	var Q, cu, a1, cv, cw, cx, cy, cz, a2, cA, cB, R, a3, cC, aq, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, a4, cL, cM, ar, cN, a5, a6, a7, cO int32
	var cP, a8, cQ, cR, cS, cT, cU, cV, a9, cW, cX, cY, ba, cZ, S, c0 int32
	var c1, c2, T, U, c3, bb, c4, c5, c6, c7, c8, V, c9, da, db, dc int32
	var W, as, at, bc, dd, de, df, dg, dh, di, dj, bd, dk, dl, au, dm int32
	var be, dn, do, bf, dp, dq, dr, ds, dt, du, dv, X, dw, dx, dy, bg int32
	var dz, av, dA, i, z, A, B, C, dB, dC, dD, bh, bi, bj, bk, bl int32
	var dE, dF, aw, dG, dH, dI, j, k, l, n, o, p, dJ, dK, dL, dM int32
	var dN, dO, D, dP, dQ, dR int32
	q = 0
	bm = m.G1
	if bm == 2 {
		goto g
	}
	d = l0
	ax = q
	s = q
	t = q
	u = q
h:
	bw = m.G1
	if bw == 2 {
		goto i
	}
	e = q
j:
	bD = m.G1
	if bD != 0 {
		goto k
	}
	f = base.B2i32(d == 0)
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	Y = f
	g = s
	h = t
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	aa = Y
	ab = u
p:
	bH = m.G1
	aB = 0
	if base.B2i32(bH == aB)|base.B2i32(e == aB) != 0 {
		goto q
	}
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	ac = aa
	E = ab
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	c = d
	ad = ac
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	ag = ad
	G = g
	H = h
	I = E
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	J = ag
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	aP = J
B:
	cs = m.G1
	if cs != 0 {
		goto C
	}
	aj = G
	ak = 16918903
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if y != 0 {
		goto E
	}
	aQ = 0
F:
	if aQ == 0 {
		goto G
	}
	aT = 1
	if uint32((x-65)&255) < 26 {
		goto H
	}
	al = x
I:
	if uint32((y-65)&255) < 26 {
		goto J
	}
	am = y
K:
	if al == am&255 {
		aj = aj + aT
		ak = ak + aT
		goto D
	}
	if base.I32_extend8_s(am) < base.I32_extend8_s(al) {
		goto L
	}
	aU = -1
M:
	L = aU
N:
	if L != 0 {
		goto O
	}
	aV = 16777226
P:
	if L != 0 {
		goto Q
	}
	aW = 16918903
R:
	if L != 0 {
		goto S
	}
	aX = 3
T:
	aY = aW
	aZ = aV
	a0 = aX
U:
	an = aY
	ao = aZ
	N = a0
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
X:
	O = an
	P = N
	ap = ao
	Q = I
Y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	S = O
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	T = c
	U = ap
ac:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	av = T
ae:
	dA = m.G1
	if dA == 0 {
		goto af
	}
	i = av
	z = S
	A = P
	B = U
	C = Q
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
ah:
	dD = m.G1
	if dD == 0 {
		goto ai
	}
	bh = i
	bi = z
	bj = A
	bk = B
	bl = C
aj:
	dE = m.G1
	if dE == 0 {
		goto ak
	}
	aw = bh
al:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = br
	ax = bv
	s = bs
	t = bt
	u = bu
	goto h
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = p
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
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
	f = ax
	goto l
m:
	if f != 0 {
		i = d
		z = f
		A = s
		B = t
		C = u
		goto b
	}
	if d&3 != 0 {
		i = d
		z = f
		A = s
		B = t
		C = u
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 != 12 {
		i = d
		z = f
		A = s
		B = t
		C = u
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	az = ay & -2
	Y = az
	g = ay
	h = az
	goto n
o:
	v = Y
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = base.B2i32(v == 18010928)
	if v == 18010928 {
		ac = v
		E = aA
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Z != 0 {
		v = Z
		goto ap
	}
	aa = Z
	ab = aA
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, h, 18010928)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = d
		k = aa
		l = g
		n = h
		o = ab
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aC = d + 20
	if g&1 == 0 {
		goto aq
	}
	w = aC
ar:
	if w == 0 {
		bh = w
		bi = ac
		bj = g
		bk = h
		bl = E
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w+16)))
	c = w
	ad = base.B2i32(bM == 0)
	goto v
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = bL
	goto ar
w:
	if ad == 0 {
		goto as
	}
	aD = 16976656
	ae = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if ae == 0 {
		F = aD
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bP = *(*int32)(unsafe.Add(a, uint32(af+44)))
	if bP == 2 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af+4)))
	F = bR
c:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = aD
	G = F
	H = ae
	I = bS
	goto x
as:
	bO = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = bO
	P = g
	ap = h
	Q = E
	goto Y
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	F = bQ
	goto c
y:
	if I != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(H)))
		bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
		J = bV
		goto z
	}
	an = ag
	ao = 16913581
	N = 1
	goto V
A:
	aE = 0
	bX = m.G1
	if bX == 2 {
		goto au
	}
	K = J
	aG = aE
av:
	b4 = m.G1
	if b4 != 0 {
		goto aw
	}
	ah = 0
ax:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	aH = aE
az:
	if base.B2i32(b5 == 0)|base.B2i32(aH == 0) != 0 {
		goto aA
	}
	ai = K
aB:
	cf = m.G1
	if cf == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = 1
	cr = m.G1
	if cr == aO {
		j = c
		k = J
		l = G
		n = H
		o = I
		p = aO
		goto a
	}
	aP = aN
	goto B
aD:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ah
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	aN = 0
	goto d
au:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = b2
	aG = b3
	goto av
aw:
	ah = aG
	goto ax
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
aA:
	m.StepsLeft = b - 1
	cd = Fn1920(m, K)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aD
	}
	ai = cd
	goto aB
aC:
	aI = 0
	if aI < ai {
		goto aE
	}
	aJ = aI
aF:
	aK = aJ & 16777215
	cg = *(*int32)(unsafe.Add(a, _consts[66]))
	if aK < cg {
		goto aG
	}
	aL = ah
aH:
	aN = aL
	goto d
aE:
	aJ = ai
	goto aF
aG:
	ch = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[32])))
	aL = ch
	goto aH
C:
	aY = aP
	aZ = H
	a0 = G
	goto U
E:
	aQ = x
	goto F
G:
	if y&255 != 0 {
		goto aI
	}
	aR = 0
aJ:
	if x != 0 {
		goto aK
	}
	aS = aR
aL:
	L = aS
	goto N
aI:
	aR = -1
	goto aJ
aK:
	aS = 1
	goto aL
H:
	al = x | 32
	goto I
J:
	am = y | 32
	goto K
L:
	aU = 1
	goto M
O:
	aV = 16913581
	goto P
Q:
	aW = 16901459
	goto R
S:
	aX = 1
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = an
	*(*int32)(unsafe.Add(a, uint32(c+24))) = N
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ao
	goto X
Z:
	a1 = 0
	cv = m.G1
	if cv == 2 {
		goto aM
	}
	R = O
	a3 = a1
aN:
	cC = m.G1
	if cC != 0 {
		goto aO
	}
	aq = 0
aP:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto aQ
	}
	a4 = a1
aR:
	if base.B2i32(cD == 0)|base.B2i32(a4 == 0) != 0 {
		goto aS
	}
	ar = R
aT:
	cN = m.G1
	if cN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = O
		l = P
		n = ap
		o = Q
		p = 2
		goto a
	}
	S = ba
	goto aa
aV:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = R
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aq
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	ba = 0
	goto e
aM:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = cA
	a3 = cB
	goto aN
aO:
	aq = a3
	goto aP
aQ:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a4 = cK
	goto aR
aS:
	m.StepsLeft = b - 1
	cL = Fn1920(m, R)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aV
	}
	ar = cL
	goto aT
aU:
	a5 = 0
	if a5 < ar {
		goto aW
	}
	a6 = a5
aX:
	a7 = a6 & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[66]))
	if a7 < cO {
		goto aY
	}
	a8 = aq
aZ:
	ba = a8
	goto e
aW:
	a6 = ar
	goto aX
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(a7<<4)+uint32(_consts[32])))
	a8 = cP
	goto aZ
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	T = c2
	U = c1
	goto ac
ad:
	bb = 0
	c4 = m.G1
	if c4 == 2 {
		goto a0
	}
	W = U
	as = T
	at = S
	bc = bb
a1:
	dd = m.G1
	if dd == 2 {
		goto a2
	}
	bd = bb
a3:
	dk = m.G1
	if dk == 0 {
		goto a4
	}
	au = bc
a5:
	dm = m.G1
	be = 0
	if base.B2i32(dm == be)|base.B2i32(bd == be) != 0 {
		goto a6
	}
	bf = W
a7:
	dp = m.G1
	if dp == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dz = m.G1
	if dz == 1 {
		j = T
		k = S
		l = P
		n = U
		o = Q
		p = 3
		goto a
	}
	av = bg
	goto ae
a0:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	da = *(*int32)(unsafe.Add(a, uint32(V)+4))
	db = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = c9
	as = da
	at = db
	bc = dc
	goto a1
a9:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bg = 0
	goto f
a2:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bd = dj
	goto a3
a4:
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	au = dl
	goto a5
a6:
	m.StepsLeft = b - 1
	dn = Fn5881(m, au, W, as, at)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto a9
	}
	bf = dn
	goto a7
a8:
	bg = bf
	goto f
af:
	m.StepsLeft = b
	return av
ag:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16783022)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = i
		k = z
		l = A
		n = B
		o = C
		p = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dF = *(*int32)(unsafe.Add(a, _consts[29]))
	aw = dF
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16816364, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = aw
		k = bi
		l = bj
		n = bk
		o = bl
		p = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cN, cO, cP, cQ, cR, j, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var d, v, L, aa, E, aP, bz, N, O, c1, c2, c3, c4, c5, c6, c7 int32
	var f, c8, c9, bA, g, da, bB, aQ, db, dc, dd, de, df, dg, dh, h int32
	var di, dj, dk, dl, dm, dn, do, ab, dp, aR, dq, bC, bD, bE, dr, ds int32
	var bF, ac, dt, bG, du, dv, ad, dw, bH, dx, dy, ae, dz, bI, dA, dB int32
	var aS, aT, dC, dD, dE, dF, dG, bJ, dH, dI, dJ, dK, dL, dM, dN, af int32
	var dO, bK, bL, e, w, i, bM, aU, P, dP, dQ, ag, dR, dS, bN, dT int32
	var c, dU, bO, aV, dV, dW, dX, y, dY, ah, dZ, d0, bP, d1, ai, Q int32
	var d2, aj, d3, bQ, d4, d5, d6, d7, d8, ak, d9, ea, eb, ec, al, am int32
	var R, an, ed, ee, ef, eg, eh, ei, ej, S, ek, bR, el, em, z, en int32
	var aW, eo, ep, ao, eq, aX, k, er, es, bS, et, A, eu, ev, ap, ew int32
	var ex, ey, B, ez, eA, bT, bU, aq, eB, eC, eD, bV, eE, bW, C, eF int32
	var bX, bY, eG, ar, as, at, au, eH, eI, eJ, eK, eL, eM, av, eN, eO int32
	var eP, bZ, eQ, aw, eR, eS, eT, aY, eU, b0, b1, b2, F, G, eV, ax int32
	var eW, eX, eY, eZ, e0, T, e1, e2, e3, e4, e5, H, b3, b4, b5, aZ int32
	var e6, e7, e8, e9, fa, fb, fc, a0, fd, fe, b6, ff, fg, ay, U, D int32
	var fh, az, fi, b7, fj, b8, fk, b9, fl, ca, fm, a1, aA, fn, a2, fo int32
	var fp, V, fq, cb, fr, fs, ft, fu, fv, fw, fx, cc, cd, ce, fy, fz int32
	var fA, fB, fC, fD, W, fE, fF, fG, fH, fI, cf, a3, a4, a5, fJ, fK int32
	var cg, aB, fL, fM, fN, fO, fP, fQ, ch, fR, fS, a6, a7, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, ci, f1, f2, f3, f4, f5, f6, f7, f8, cj, f9 int32
	var ga, gb, gc, gd, aC, aD, aE, aF, aG, aH, ge, gf, a8, ck, gg, cl int32
	var gh, cm, aI, gi, cn, gj, gk, gl, gm, gn, co, gp, gq, a9, ba, gr int32
	var gs, gt, gu, gv, gw, gx, bb, gy, gz, I, gA, cp, gB, gC, bc, gD int32
	var cq, gE, gF, cr, gG, cs, ct, gH, cu, cv, gI, gJ, gK, gL, gM, gN int32
	var cw, gO, gP, gQ, cx, gR, aJ, gS, gT, aK, gU, gV, gW, gX, gY, X int32
	var gZ, g0, g1, g2, g3, Y, J, cy, cz, bd, g4, g5, g6, g7, g8, g9 int32
	var ha, aL, hb, hc, cA, hd, he, be, x, hf, aM, hg, cB, hh, hi, aN int32
	var hj, hk, aO, hl, hm, cC, hn, bf, ho, hp, hq, bg, bh, bi, hr, cD int32
	var hs, ht, hu, bj, bk, bl, bm, bn, hv, hw, hx, hy, hz, hA, Z, hB int32
	var hC, hD, hE, bo, bp, bq, br, bs, bt, bu, hF, bv, cE, cF, cG, cH int32
	var cI, cJ, hG, hH, bw, hI, hJ, hK, hL, hM, hN, cK, hO, hP, bx, by int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, cL, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, cM, h6, h7, h8, h9, ia, l, n, o, p, q, r, s, t, ib int32
	var ic, id, ie, ig, ih, u, ii, ij, ik int32
	var il, im, in, io, ip int64
	_, _, _, _, _ = fo, fp, ft, fv, hs
	K = 0
	cN = m.G1
	if cN == 2 {
		goto r
	}
	d = l0
	v = l1
	L = l2
	aa = l3
	E = l4
	aP = K
	bz = K
	N = K
	O = K
s:
	c1 = m.G1
	if c1 == 2 {
		goto t
	}
	f = K
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	g = bz
w:
	da = m.G1
	bB = 0
	if base.B2i32(da == bB)|base.B2i32(f == bB) != 0 {
		goto x
	}
y:
	dN = m.G1
	if dN != 0 {
		goto z
	}
	af = base.B2i32(v == 0)
A:
	dO = m.G1
	if dO == 0 {
		goto B
	}
	bL = af
	e = O
C:
	w = v
	i = L
	bM = E
	aU = bL
	P = N
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ag = bM
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	c = aU
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	aV = ag
J:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	y = aV
L:
	dY = m.G1
	if dY != 0 {
		goto M
	}
	ah = base.B2i32(y == 0)
N:
	dZ = m.G1
	if dZ == 0 {
		goto O
	}
	ai = y
	Q = ah
P:
	d2 = m.G1
	if d2 == 0 {
		goto Q
	}
	aj = ai
R:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	aw = aj
T:
	eR = m.G1
	if eR == 0 {
		goto U
	}
	b1 = aw
	b2 = Q
V:
	F = b1
	G = b2
g:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	a4 = F
	a5 = G
Z:
	fJ = m.G1
	if fJ == 0 {
		goto aa
	}
	aB = w
ab:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	gd = m.G1
	if gd == 0 {
		goto ae
	}
	aC = aB
	aD = i
	aE = a4
	aF = c
	aG = a5
	aH = e
af:
	ge = m.G1
	if ge == 0 {
		goto ag
	}
	aI = d
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	aJ = aI
aj:
	gS = m.G1
	if gS == 0 {
		goto ak
	}
al:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	bo = aJ
	bp = aC
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
h:
	hF = m.G1
	if hF == 0 {
		goto ao
	}
	bv = bo
	cE = bp
	cF = bq
	cG = br
	cH = bs
	cI = bt
	cJ = bu
ap:
	hG = m.G1
	if hG == 0 {
		goto aq
	}
	bw = cE
ar:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	ia = m.G1
	if ia == 0 {
		goto au
	}
	m.StepsLeft = b
	return
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 36
	cR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cS
	v = c0
	L = cT
	aa = cU
	E = cV
	aP = cW
	bz = cX
	N = cY
	O = cZ
	goto s
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = t
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 36
	m.StepsLeft = b
	return
t:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	f = c7
	goto u
v:
	c9 = m.G0
	bA = c9 - 16
	m.G0 = bA
	g = bA
	goto w
x:
	aQ = 0
	db = m.G1
	if db == 2 {
		goto av
	}
	h = d
aw:
	di = m.G1
	if di == 2 {
		goto ax
	}
	ab = aQ
ay:
	dp = m.G1
	if dp != 0 {
		goto az
	}
	aR = base.B2i32(h == 0)
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
	bD = aR
	bE = aQ
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
	ac = h
aE:
	dt = m.G1
	bG = 0
	if base.B2i32(dt == bG)|base.B2i32(ab == bG) != 0 {
		goto aF
	}
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
	ad = ac
aI:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(ab == 1) != 0 {
		goto aJ
	}
aK:
	dy = m.G1
	if dy == 0 {
		goto i
	}
	ae = ad
j:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ab == 2) != 0 {
		goto aL
	}
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
i:
	dM = m.G1
	if dM == 1 {
		l = d
		n = v
		o = L
		p = E
		q = aP
		r = N
		s = O
		t = 0
		goto a
	}
	goto y
av:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	h = dh
	goto aw
e:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aT
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bJ
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aS
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bJ
	goto i
ax:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ab = do
	goto ay
az:
	aR = aQ
	goto aA
aB:
	if aR != 0 {
		ae = h
		goto j
	}
	if h&3 != 0 {
		ae = h
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = bC
	bE = base.B2i32(bC&2048 == 0)
	goto aC
aD:
	if bE != 0 {
		ad = h
		goto aI
	}
	if bD&8223 == 8194 {
		goto aO
	}
	bF = h
aP:
	ac = bF
	goto aE
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(h+68)))
	bF = ds
	goto aP
aF:
	m.StepsLeft = b - 1
	Fn2455(m, ac)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aS = ac
		aT = 0
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn1752(m, ad)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dx = m.G1
	if dx == bH {
		aS = ad
		aT = bH
		goto e
	}
	goto aK
aL:
	bI = 2
	m.StepsLeft = b - 1
	Fn2348(m, ae, bI)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aS = ae
		aT = bI
		goto e
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	af = aP
	goto A
B:
	if af != 0 {
		aC = v
		aD = L
		aE = E
		aF = af
		aG = N
		aH = O
		goto af
	}
	bK = base.B2i32(v <= 0)
	if v <= 0 {
		bo = d
		bp = v
		bq = L
		br = E
		bs = bK
		bt = N
		bu = O
		goto h
	}
	bL = bK
	e = E ^ -1
	goto C
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dQ
	ag = g + 8
	goto F
G:
	m.StepsLeft = b - 1
	dS = Fn6310(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dT = m.G1
	if dT == bN {
		l = d
		n = w
		o = i
		p = ag
		q = aU
		r = P
		s = e
		t = bN
		goto a
	}
	c = dS
	goto H
I:
	bO = base.B2i32(c == 0)
	if c == 0 {
		bv = d
		cE = w
		cF = i
		cG = bO
		cH = c
		cI = P
		cJ = e
		goto ap
	}
	aV = bO
	goto J
K:
	m.StepsLeft = b - 1
	dW = Fn6875(m, d, c)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		l = d
		n = w
		o = i
		p = aV
		q = c
		r = P
		s = e
		t = 2
		goto a
	}
	y = dW
	goto L
M:
	ah = P
	goto N
O:
	if ah != 0 {
		a4 = y
		a5 = ah
		goto Z
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(y)))
	bP = e&d0 | aa
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	d1 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ai = base.B2i32(d1 != 10)
	Q = bP
	goto P
Q:
	if ai != 0 {
		F = ai
		G = Q
		goto g
	}
	aj = g + 12
	goto R
S:
	bQ = 0
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	al = d
	am = c
	R = aj
	an = bQ
aR:
	ed = m.G1
	if ed == 2 {
		goto aS
	}
	S = bQ
aT:
	ek = m.G1
	bR = 0
	if base.B2i32(ek == bR)|base.B2i32(S == bR) != 0 {
		goto aU
	}
	z = am
aV:
	en = m.G1
	if en != 0 {
		goto aW
	}
	aW = base.B2i32(z == 0)
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	aX = aW
	k = z
aZ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(S == 1) != 0 {
		goto a0
	}
	A = an
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	ap = aX
a3:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(S == 2) != 0 {
		goto a4
	}
	B = ap
a5:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	aq = B
a7:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(S == 3) != 0 {
		goto a8
	}
	bV = aq
a9:
	eE = m.G1
	if bV != 0 {
		goto ba
	}
	bW = 1
bb:
	if bW == 0 {
		bY = k
		goto bc
	}
	C = k
b:
	eF = m.G1
	if eF != 0 {
		goto bd
	}
	bX = 0
be:
	bY = bX
bc:
	eG = m.G1
	if eG == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		l = d
		n = w
		o = i
		p = aj
		q = c
		r = Q
		s = e
		t = 3
		goto a
	}
	aw = bZ
	goto T
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = d9
	am = ec
	R = ea
	an = eb
	goto aR
c:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = au
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bZ = 0
	goto k
aS:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	S = ej
	goto aT
aU:
	m.StepsLeft = b - 1
	el = Fn6875(m, al, am)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		ar = al
		as = am
		at = an
		au = 0
		goto c
	}
	z = el
	goto aV
aW:
	aW = al
	goto aX
aY:
	if aW != 0 {
		C = z
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ep != 10 {
		C = z
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eq = base.B2i32(ao == 0)
	if ao == 0 {
		C = ao
		goto b
	}
	aX = eq
	k = ao
	goto aZ
a0:
	m.StepsLeft = b - 1
	es = Fn2373(m, k, 18011624)
	a = m.M
	b = m.StepsLeft
	bS = 1
	et = m.G1
	if et == bS {
		ar = aX
		as = k
		at = an
		au = bS
		goto c
	}
	A = es
	goto a1
a2:
	ev = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ap = ev
	goto a3
a4:
	m.StepsLeft = b - 1
	ex = Fn2373(m, ap, 18011688)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		ar = ap
		as = k
		at = A
		au = 2
		goto c
	}
	B = ex
	goto a5
a6:
	if B != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	C = k
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	bU = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bU == 2 {
		C = k
		goto b
	}
	aq = bU
	goto a7
bg:
	il = *(*int64)(unsafe.Add(a, uint32(B+8)))
	eA = *(*int32)(unsafe.Add(a, _consts[30]))
	im = *(*int64)(unsafe.Add(a, uint32(eA+192)))
	if il == im {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	bT = B + 8
	*(*int64)(unsafe.Add(a, uint32(bT))) = 0
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 2
	C = bT
	goto b
a8:
	m.StepsLeft = b - 1
	eC = Fn6378(m, aq)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ar = aq
		as = k
		at = A
		au = 3
		goto c
	}
	bV = eC
	goto a9
ba:
	bW = eE
	goto bb
bd:
	bX = C
	goto be
bf:
	bZ = bY
	goto k
U:
	eS = base.B2i32(aw == 0)
	if aw == 0 {
		F = eS
		G = Q
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = eT + 32
	eU = *(*int32)(unsafe.Add(a, uint32(aY)))
	b0 = e&eU | aa
	*(*int32)(unsafe.Add(a, uint32(aY))) = b0
	b1 = aY
	b2 = b0
	goto V
W:
	ax = 0
	eW = m.G1
	if eW == 2 {
		goto bi
	}
	H = c
	b3 = d
	b4 = ax
	b5 = ax
	aZ = ax
bj:
	e6 = m.G1
	if e6 == 2 {
		goto bk
	}
	a0 = ax
bl:
	fd = m.G1
	if fd == 0 {
		goto bm
	}
	ay = b3
	U = b4
	D = b5
bn:
	fh = m.G1
	if fh == 0 {
		goto bo
	}
	az = ay
bp:
	fi = m.G1
	b7 = 0
	if base.B2i32(fi == b7)|base.B2i32(a0 == b7) != 0 {
		goto bq
	}
br:
	b8 = az
bs:
	fk = m.G1
	if fk == 0 {
		goto bt
	}
	a1 = b8
	aA = aZ
bu:
	fn = m.G1
	if fn == 0 {
		goto bv
	}
	V = a1
bw:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(a0 == 1) != 0 {
		goto bx
	}
by:
	fs = m.G1
	if fs == 0 {
		goto bz
	}
d:
	fw = m.G1
	if fw == 0 {
		goto bA
	}
l:
	fH = m.G1
	if fH == 1 {
		l = d
		n = w
		o = i
		p = F
		q = c
		r = G
		s = e
		t = 4
		goto a
	}
	goto X
bi:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	e2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	H = e1
	b3 = e2
	b4 = e5
	b5 = e3
	aZ = e4
	goto bj
m:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = ce
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = U
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	goto l
bk:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	a0 = fc
	goto bl
bm:
	fe = m.G0
	b6 = fe - 16
	m.G0 = b6
	ff = *(*int32)(unsafe.Add(a, _consts[30]))
	fg = *(*int32)(unsafe.Add(a, _consts[27]))
	ay = fg
	U = ff
	D = b6
	goto bn
bo:
	if ay != 0 {
		b8 = ay
		goto bs
	}
	az = D + 8
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn7436(m, az)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		cc = az
		cd = aZ
		ce = 0
		goto m
	}
	goto br
bt:
	b9 = U + 740
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
	ca = U + 720
	m.StepsLeft = b - 1
	fm = Fn6327(m, ca, H, D+12)
	a = m.M
	b = m.StepsLeft
	a1 = base.B2i32(fm == 0)
	aA = ca
	goto bu
bv:
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a2&1 == 0 {
		V = a2
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a2&-2))) = 0
	fo = 18655952
	in = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, _consts[70])) = in + 1
	m.StepsLeft = b - 1
	fp = Fn6330(m, aA, H)
	a = m.M
	b = m.StepsLeft
	goto d
bx:
	m.StepsLeft = b - 1
	Fn5859(m, V, 4024)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fr = m.G1
	if fr == cb {
		cc = V
		cd = aA
		ce = cb
		goto m
	}
	goto by
bz:
	ft = 18655952
	io = *(*int64)(unsafe.Add(a, _consts[70]))
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(V+12))))
	*(*int64)(unsafe.Add(a, _consts[70])) = io + ip
	fu = *(*int32)(unsafe.Add(a, uint32(U+736)))
	if fu == H {
		goto d
	}
	m.StepsLeft = b - 1
	fv = Fn6330(m, aA, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5850(m, V)
	a = m.M
	b = m.StepsLeft
	goto d
bA:
	fx = *(*int32)(unsafe.Add(a, _consts[27]))
	if fx == 0 {
		goto bB
	}
bC:
	m.G0 = D + 16
	goto l
bB:
	m.StepsLeft = b - 1
	Fn7439(m, D+8)
	a = m.M
	b = m.StepsLeft
	goto bC
Y:
	cf = i + 4
	a3 = w - 1
	if a3 != 0 {
		w = a3
		i = cf
		bM = F
		aU = c
		P = G
		goto D
	}
	bo = d
	bp = a3
	bq = cf
	br = F
	bs = c
	bt = G
	bu = e
	goto h
aa:
	if c&1 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	fK = Fn6298(m, c)
	a = m.M
	b = m.StepsLeft
	cg = fK
bE:
	aB = cg
	goto ab
bD:
	cg = c<<8 | 14
	goto bE
ac:
	fM = m.G1
	if fM == 2 {
		goto bF
	}
	a6 = d
	a7 = aB
bG:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bH
	}
	ci = 0
bI:
	if base.B2i32(fT == 0)|base.B2i32(ci == 0) != 0 {
		goto bJ
	}
bK:
	f2 = m.G1
	if f2 == 0 {
		goto bL
	}
bM:
	gc = m.G1
	if gc == 1 {
		l = d
		n = aB
		o = i
		p = a4
		q = c
		r = a5
		s = e
		t = 5
		goto a
	}
	goto ad
bF:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(ch)))
	fS = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	a6 = fR
	a7 = fS
	goto bG
bN:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = a6
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = a7
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	goto bM
bH:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	ci = f0
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4516(m, 16880052, a6, a7)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bN
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gf = m.G0
	a8 = gf - 16
	m.G0 = a8
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ck
	gg = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	m.StepsLeft = b - 1
	cl = Fn6958(m, gg)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto bO
	}
	cm = 0
bP:
	m.G0 = a8 + 16
	aI = cm
	goto ah
bO:
	gh = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	cm = gh
	goto bP
ai:
	cn = 0
	gj = m.G1
	if gj == 2 {
		goto bQ
	}
	a9 = aI
	ba = cn
bR:
	gr = m.G1
	if gr == 2 {
		goto bS
	}
	bb = cn
bT:
	gy = m.G1
	if gy == 0 {
		goto bU
	}
	I = a9
bV:
	gA = m.G1
	cp = 0
	if base.B2i32(gA == cp)|base.B2i32(bb == cp) != 0 {
		goto bW
	}
	bc = ba
bX:
	gD = m.G1
	if bc != 0 {
		goto bY
	}
	cq = 1
bZ:
	if cq != 0 {
		goto b0
	}
	ct = I
b1:
	gH = m.G1
	if gH == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gR = m.G1
	if gR == 1 {
		l = aI
		n = aC
		o = aD
		p = aE
		q = aF
		r = aG
		s = aH
		t = 6
		goto a
	}
	aJ = cx
	goto aj
bQ:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 8
	gn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(co)))
	gq = *(*int32)(unsafe.Add(a, uint32(co)+4))
	a9 = gp
	ba = gq
	goto bR
o:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cv
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = I
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = cu
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	cx = 0
	goto n
bS:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bb = gx
	goto bT
bU:
	m.StepsLeft = b - 1
	gz = Fn6283(m, a9)
	a = m.M
	b = m.StepsLeft
	I = gz
	goto bV
bW:
	m.StepsLeft = b - 1
	gB = Fn6026(m, I)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cu = ba
		cv = 0
		goto o
	}
	bc = gB
	goto bX
bY:
	cq = gD
	goto bZ
b0:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(bb == 1) != 0 {
		goto b3
	}
	cs = I
b4:
	ct = cs
	goto b1
b3:
	m.StepsLeft = b - 1
	gF = Fn6013(m, I)
	a = m.M
	b = m.StepsLeft
	cr = 1
	gG = m.G1
	if gG == cr {
		cu = bc
		cv = cr
		goto o
	}
	cs = gF
	goto b4
b2:
	cx = ct
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	goto al
am:
	aK = 0
	gU = m.G1
	if gU == 2 {
		goto b5
	}
	Y = 16878784
	J = g
	cy = aK
	cz = aK
	bd = aK
b6:
	g4 = m.G1
	if g4 == 2 {
		goto b7
	}
	aL = aK
b8:
	hb = m.G1
	if hb == 0 {
		goto b9
	}
	be = cy
	x = cz
ca:
	hf = m.G1
	if hf == 0 {
		goto cb
	}
	aM = be
cc:
	hg = m.G1
	cB = 0
	if base.B2i32(hg == cB)|base.B2i32(aL == cB) != 0 {
		goto cd
	}
	aN = aM
ce:
	hj = m.G1
	if hj == 0 {
		goto cf
	}
	aO = bd
cg:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(aL == 1) != 0 {
		goto ch
	}
	bf = J
ci:
	ho = m.G1
	if ho == 0 {
		goto cj
	}
	bg = Y
	bh = bf
	bi = aN
ck:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aL == 2) != 0 {
		goto cl
	}
p:
	hu = m.G1
	if hu == 0 {
		goto cm
	}
q:
	hE = m.G1
	if hE == 1 {
		l = aJ
		n = aC
		o = aD
		p = aE
		q = aF
		r = aG
		s = aH
		t = 7
		goto a
	}
	goto an
b5:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 20
	gY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	g0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = gZ
	J = g3
	cy = g0
	cz = g1
	bd = g2
	goto b6
f:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = bn
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bj
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bm
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 20
	goto q
b7:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aL = ha
	goto b8
b9:
	hc = m.G0
	cA = hc - 16
	m.G0 = cA
	m.StepsLeft = b - 1
	hd = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	be = base.B2i32(he&-3 == 0)
	x = cA
	goto ca
cb:
	if be != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	aM = x + 8
	goto cc
cd:
	m.StepsLeft = b - 1
	hh = Fn7181(m, aM)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		bj = Y
		bk = J
		bl = aM
		bm = bd
		bn = 0
		goto f
	}
	aN = hh
	goto ce
cf:
	hk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = hk
	goto cg
ch:
	m.StepsLeft = b - 1
	hm = Fn2352(m, 0, aN, aO, Y, J)
	a = m.M
	b = m.StepsLeft
	cC = 1
	hn = m.G1
	if hn == cC {
		bj = Y
		bk = J
		bl = aN
		bm = aO
		bn = cC
		goto f
	}
	bf = hm
	goto ci
cj:
	hp = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bf
	hq = *(*int32)(unsafe.Add(a, _consts[72]))
	bg = hp
	bh = hq
	bi = x + 12
	goto ck
cl:
	cD = 1
	m.StepsLeft = b - 1
	hs = Fn7065(m, bg, bh, cD, bi)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == cD {
		bj = bg
		bk = bh
		bl = bi
		bm = aO
		bn = 2
		goto f
	}
	goto p
cm:
	m.G0 = x + 16
	goto q
ao:
	m.G0 = g + 16
	m.StepsLeft = b
	return
aq:
	hH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bw = hH
	goto ar
as:
	hJ = m.G1
	if hJ == 2 {
		goto cn
	}
	bx = bv
	by = bw
co:
	hQ = m.G1
	hR = m.G1
	if hR == 2 {
		goto cp
	}
	cL = 0
cq:
	if base.B2i32(hQ == 0)|base.B2i32(cL == 0) != 0 {
		goto cr
	}
cs:
	hZ = m.G1
	if hZ == 0 {
		goto ct
	}
cu:
	h9 = m.G1
	if h9 == 1 {
		l = bv
		n = bw
		o = cF
		p = cG
		q = cH
		r = cI
		s = cJ
		t = 8
		goto a
	}
	goto at
cn:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cK)))
	hP = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	bx = hO
	by = hP
	goto co
cv:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bx
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = by
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 8
	goto cu
cp:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	cL = hX
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4516(m, 16880052, bx, by)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto cv
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7079(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bT, bU, bV, bW, bX, v, bY, bZ, b0, b1, b2, b3, d, c, a3 int32
	var a4, w, ai, b4, b5, b6, b7, b8, b9, ca, i, cb, cc, a5, E, t int32
	var cd, a6, ce, a7, aj, cf, cg, ch, ci, cj, ck, cl, h, cm, cn, co int32
	var cp, cq, cr, cs, N, ct, ak, cu, a8, a9, ba, cv, cw, bb, O, cx int32
	var bc, cy, cz, P, cA, bd, cB, cC, Q, cD, be, cE, cF, al, am, cG int32
	var cH, cI, cJ, cK, bf, cL, cM, cN, cO, cP, cQ, cR, R, cS, cT, S int32
	var cU, an, F, cV, ao, bg, cW, cX, ap, bh, cY, cZ, aq, bi, c0, c1 int32
	var bj, T, ar, as, bk, c2, c3, u, at, c4, U, c5, c6, c7, c8, c9 int32
	var G, da, db, dc, dd, de, H, x, bl, bm, au, df, dg, dh, di, dj int32
	var dk, dl, V, dm, dn, bn, do, dp, av, k, dq, W, dr, bo, ds, dt int32
	var X, du, dv, Y, dw, dx, bp, dy, aw, dz, dA, dB, ax, ay, az, dC int32
	var bq, dD, dE, dF, aA, aB, aC, aD, aE, dG, dH, dI, dJ, dK, dL, I int32
	var dM, dN, dO, br, dP, J, dQ, bs, dR, dS, e, dT, dU, bt, dV, Z int32
	var bu, bv, dW, dX, dY, K, dZ, aF, bw, y, d0, d1, aG, aH, bx, by int32
	var bz, aI, d2, bA, d3, d4, d5, bB, d6, d7, bC, bD, aa, ab, ac, d8 int32
	var d9, ea, bE, eb, bF, aJ, aK, aL, ec, ed, ad, ee, ef, eg, j, g int32
	var l, n, eh, ae, ei, aM, L, ej, aN, bG, ek, el, aO, bH, em, en int32
	var aP, bI, eo, ep, bJ, af, eq, aQ, bK, aR, er, aS, es, et, eu, ev int32
	var ew, aT, ex, ey, ez, f, aU, bL, eA, eB, eC, eD, eE, eF, eG, ag int32
	var eH, bM, z, bN, eI, aV, eJ, bO, bP, aW, eK, bQ, eL, eM, ah, eN int32
	var A, B, eO, eP, bR, eQ, bS, aX, aY, eR, eS, eT, aZ, a0, a1, eU int32
	var eV, eW, eX, eY, eZ, a2, e0, e1, e2, e3, e4, o, p, q, r, s int32
	var e5, e6, e7, e8, e9, fa, C, fb, fc, fd int32
	_ = dD
	D = 0
	bT = m.G1
	if bT == 2 {
		goto q
	}
	d = l0
	c = l1
	a3 = D
	a4 = D
	w = D
	ai = D
r:
	b4 = m.G1
	if b4 == 2 {
		goto s
	}
	i = D
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	E = a3
	t = a4
v:
	cd = m.G1
	if E != 0 {
		goto w
	}
	a6 = 1
x:
	if a6 != 0 {
		goto y
	}
	bF = d
	aJ = c
	aK = E
	aL = w
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	ad = bF
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 6) != 0 {
		goto C
	}
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	j = ad
	g = aJ
	l = aK
	n = aL
b:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	aR = g
G:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 7) != 0 {
		goto H
	}
I:
	e4 = m.G1
	if e4 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 24
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bY
	c = b3
	a3 = bZ
	a4 = b0
	w = b1
	ai = b2
	goto r
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = s
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	m.StepsLeft = b
	return
s:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto t
u:
	cc = m.G0
	a5 = cc - 16
	m.G0 = a5
	E = base.B2i32(d == 2)
	t = a5
	goto v
w:
	a6 = cd
	goto x
y:
	ce = m.G1
	a7 = 0
	if base.B2i32(ce == a7)|base.B2i32(i == a7) != 0 {
		goto K
	}
L:
	cR = m.G1
	if cR != 0 {
		goto M
	}
	R = c - 2897
N:
	cS = m.G1
	if cS == 0 {
		goto O
	}
	at = R
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	J = at
h:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
	e = w
T:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto U
	}
	if e == 0 {
		j = d
		g = c
		l = J
		n = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	Z = bt
	bu = base.B2i32(dV&15 != 11)
V:
	if bu != 0 {
		goto W
	}
	bv = 1
X:
	if bv != 0 {
		goto Y
	}
	y = Z
Z:
	d0 = m.G1
	if d0 == 0 {
		goto aa
	}
	aI = y
ab:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
ad:
	d4 = m.G1
	if d4 == 0 {
		goto ae
	}
	aa = d
	ab = c
	ac = aI
af:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
	bE = aa
ah:
	eb = m.G1
	if eb == 0 {
		goto ai
	}
	bF = bE
	aJ = ab
	aK = ac
	aL = e
	goto z
K:
	aj = 0
	cf = m.G1
	if cf == 2 {
		goto aj
	}
	h = d
ak:
	cm = m.G1
	if cm == 2 {
		goto al
	}
	N = aj
am:
	ct = m.G1
	if ct != 0 {
		goto an
	}
	ak = base.B2i32(h == 0)
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	a9 = ak
	ba = aj
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	O = h
as:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(N == bc) != 0 {
		goto at
	}
au:
	cz = m.G1
	if cz == 0 {
		goto av
	}
	P = O
aw:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(N == 1) != 0 {
		goto ax
	}
ay:
	cC = m.G1
	if cC == 0 {
		goto i
	}
	Q = P
j:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(N == 2) != 0 {
		goto az
	}
aA:
	cF = m.G1
	if cF == 0 {
		goto aB
	}
i:
	cQ = m.G1
	if cQ == 1 {
		o = d
		p = c
		q = E
		r = w
		s = 0
		goto a
	}
	goto L
aj:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	h = cl
	goto ak
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = am
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + bf
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = al
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bf
	goto i
al:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	N = cs
	goto am
an:
	ak = aj
	goto ao
ap:
	if ak != 0 {
		Q = h
		goto j
	}
	if h&3 != 0 {
		Q = h
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = a8
	ba = base.B2i32(a8&2048 == 0)
	goto aq
ar:
	if ba != 0 {
		P = h
		goto aw
	}
	if a9&8223 == 8194 {
		goto aC
	}
	bb = h
aD:
	O = bb
	goto as
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(h+68)))
	bb = cw
	goto aD
at:
	m.StepsLeft = b - 1
	Fn2455(m, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		al = O
		am = 0
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn1752(m, P)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cB = m.G1
	if cB == bd {
		al = P
		am = bd
		goto e
	}
	goto ay
az:
	be = 2
	m.StepsLeft = b - 1
	Fn2348(m, Q, be)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		al = Q
		am = be
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	R = E
	goto N
O:
	switch R {
	case 0, 16:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		J = R
		goto h
	default:
	}
	if c == 3281 {
		goto k
	}
	cT = base.B2i32(c != 3233)
	if c != 3233 {
		J = cT
		goto h
	}
k:
	S = 0
	cU = m.G0
	an = cU - 16
	if 174 < uint32(c) {
		goto aE
	}
	F = c
aF:
	if F == 0 {
		u = S
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(cV) <= uint32(F) {
		u = S
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	bg = ao + 20
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cW&1 == 0 {
		goto aG
	}
	ap = bg
aH:
	bh = int32(uint32(F) >> 9)
	cY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(cY) <= uint32(bh) {
		T = S
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(cZ+bh<<2)))
	if aq == 0 {
		T = S
		goto l
	}
	bi = aq + 20
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if c0&1 != 0 {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = c1
aJ:
	T = bj + F&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 12
	ar = 0
	if T == ar {
		u = ar
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if as == 0 {
		u = ar
		goto c
	}
	bk = as + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if c2&32 == 0 {
		u = bk
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = c3
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	at = u
	goto P
aE:
	F = int32(uint32(c) >> 4)
	goto aF
aG:
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	ap = cX
	goto aH
aI:
	bj = bi
	goto aJ
Q:
	U = 0
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	H = 16801772
	x = t
	bl = U
	bm = U
	au = U
aL:
	df = m.G1
	if df == 2 {
		goto aM
	}
	V = U
aN:
	dm = m.G1
	if dm == 0 {
		goto aO
	}
	av = bl
	k = bm
aP:
	dq = m.G1
	if dq == 0 {
		goto aQ
	}
	W = av
aR:
	dr = m.G1
	bo = 0
	if base.B2i32(dr == bo)|base.B2i32(V == bo) != 0 {
		goto aS
	}
	X = W
aT:
	du = m.G1
	if du == 0 {
		goto aU
	}
	Y = au
aV:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(V == 1) != 0 {
		goto aW
	}
	aw = x
aX:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	ax = H
	ay = aw
	az = X
aZ:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(V == 2) != 0 {
		goto a0
	}
m:
	dF = m.G1
	if dF == 0 {
		goto a1
	}
n:
	br = 1
	dP = m.G1
	if dP == br {
		o = d
		p = c
		q = at
		r = w
		s = br
		goto a
	}
	goto R
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	db = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+16))
	de = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = da
	x = de
	bl = db
	bm = dc
	au = dd
	goto aL
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aE
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aD
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	goto n
aM:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	V = dl
	goto aN
aO:
	dn = m.G0
	bn = dn - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	do = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	av = base.B2i32(dp == 2)
	k = bn
	goto aP
aQ:
	if av != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	W = k + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	ds = Fn7181(m, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aA = H
		aB = x
		aC = W
		aD = au
		aE = 0
		goto f
	}
	X = ds
	goto aT
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = dv
	goto aV
aW:
	m.StepsLeft = b - 1
	dx = Fn2352(m, 0, X, Y, H, x)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dy = m.G1
	if dy == bp {
		aA = H
		aB = x
		aC = X
		aD = Y
		aE = bp
		goto f
	}
	aw = dx
	goto aX
aY:
	dA = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	dB = *(*int32)(unsafe.Add(a, _consts[72]))
	ax = dA
	ay = dB
	az = k + 12
	goto aZ
a0:
	bq = 1
	m.StepsLeft = b - 1
	dD = Fn7065(m, ax, ay, bq, az)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bq {
		aA = ax
		aB = ay
		aC = az
		aD = Y
		aE = 2
		goto f
	}
	goto m
a1:
	m.G0 = k + 16
	goto n
S:
	bs = 0
	m.StepsLeft = b - 1
	dR = Fn7022(m, d, c, bs, bs)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		o = d
		p = c
		q = J
		r = w
		s = 2
		goto a
	}
	e = dR
	goto T
U:
	Z = J
	bu = ai
	goto V
W:
	bv = dT
	goto X
Y:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 3) != 0 {
		goto a2
	}
	K = Z
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	bw = K
a5:
	y = bw
	goto Z
a2:
	m.StepsLeft = b - 1
	dX = Fn7069(m, 2, e, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		o = d
		p = c
		q = Z
		r = e
		s = 3
		goto a
	}
	K = dX
	goto a3
a4:
	if K == 0 {
		j = d
		g = c
		l = K
		n = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aF == 0 {
		j = d
		g = c
		l = aF
		n = e
		goto b
	}
	bw = aF
	goto a5
aa:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch d1&15 - 7 {
	case 0:
		j = d
		g = c
		l = y
		n = e
		goto b
	default:
		bz = y
	case 4:
		goto a6
	}
a7:
	aI = bz
	goto ab
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aG == 0 {
		j = d
		g = c
		l = aG
		n = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if aH == 0 {
		j = d
		g = c
		l = aH
		n = e
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	by = base.B2i32(bx&15 == 7)
	if bx&15 == 7 {
		j = d
		g = c
		l = by
		n = e
		goto b
	}
	bz = by
	goto a7
ac:
	bA = 1
	m.StepsLeft = b - 1
	Fn7036(m, d, c, 7, 0, bA)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bA {
		o = d
		p = c
		q = aI
		r = e
		s = 4
		goto a
	}
	goto ad
ae:
	if c&1 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	d5 = Fn6298(m, c)
	a = m.M
	b = m.StepsLeft
	bB = d5
a9:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bB
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&8223 == 8194 {
		goto ba
	}
	bC = 3041
	bD = d
bb:
	aa = bD
	ab = bC
	ac = t + 12
	goto af
a8:
	bB = c<<8 | 14
	goto a9
ba:
	d7 = *(*int32)(unsafe.Add(a, uint32(d+68)))
	bC = 3057
	bD = d7
	goto bb
ag:
	m.StepsLeft = b - 1
	d9 = Fn7039(m, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		o = aa
		p = ab
		q = ac
		r = e
		s = 5
		goto a
	}
	bE = d9
	goto ah
ai:
	m.G0 = t + 16
	m.StepsLeft = b
	return
A:
	ed = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = ed
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16872854, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = ad
		p = aJ
		q = aK
		r = aL
		s = 6
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ae = 0
	ei = m.G0
	aM = ei - 16
	if 174 < uint32(g) {
		goto bc
	}
	L = g
bd:
	if L == 0 {
		aQ = ae
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(ej) <= uint32(L) {
		aQ = ae
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	bG = aN + 20
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if ek&1 == 0 {
		goto be
	}
	aO = bG
bf:
	bH = int32(uint32(L) >> 9)
	em = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(em) <= uint32(bH) {
		af = ae
		goto p
	}
	en = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(en+bH<<2)))
	if aP == 0 {
		af = ae
		goto p
	}
	bI = aP + 20
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aP+16))))
	if eo&1 != 0 {
		goto bg
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ep
bh:
	af = bJ + L&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aM + 12
	if af == 0 {
		goto bi
	}
	eq = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aQ = eq
o:
	bK = aQ
bj:
	aR = bK
	goto G
bc:
	L = int32(uint32(g) >> 4)
	goto bd
be:
	el = *(*int32)(unsafe.Add(a, uint32(bG)))
	aO = el
	goto bf
bg:
	bJ = bI
	goto bh
bi:
	bK = 0
	goto bj
H:
	aS = 0
	es = m.G1
	if es == 2 {
		goto bk
	}
	f = j
	aU = aR
	bL = aS
bl:
	eA = m.G1
	if eA == 2 {
		goto bm
	}
	ag = aS
bn:
	eH = m.G1
	if eH == 0 {
		goto bo
	}
	z = bL
	bN = aS
bp:
	eI = m.G1
	if eI == 0 {
		goto bq
	}
	aW = z
br:
	eK = m.G1
	bQ = 0
	if base.B2i32(eK == bQ)|base.B2i32(ag == bQ) != 0 {
		goto bs
	}
	ah = aW
bt:
	eN = m.G1
	if base.B2i32(eN == 0)&base.B2i32(ah != 10) != 0 {
		aX = f
		aY = ah
		goto bu
	}
	A = f
	B = ah
d:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(ag == 1) != 0 {
		goto bv
	}
	bS = B
bw:
	aX = A
	aY = bS
bu:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ag == 2) != 0 {
		goto bx
	}
by:
	eT = m.G1
	if eT == 0 {
		goto bz
	}
bA:
	e3 = m.G1
	if e3 == 1 {
		o = j
		p = aR
		q = l
		r = n
		s = 7
		goto a
	}
	goto I
bk:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	ey = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	f = ex
	aU = ez
	bL = ey
	goto bl
g:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = a1
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	goto bA
bm:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ag = eG
	goto bn
bo:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bM
	bN = base.B2i32(bM&8223 != 8194)
	goto bp
bq:
	if bN == 0 {
		goto bB
	}
	if f == 0 {
		A = f
		B = z
		goto d
	}
	if f&3 != 0 {
		A = f
		B = z
		goto d
	}
	bP = base.B2i32(z&31 != 3)
	if z&31 != 3 {
		A = f
		B = bP
		goto d
	}
	aW = bP
	goto br
bB:
	aV = *(*int32)(unsafe.Add(a, uint32(f+68)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eJ&30 == 2 {
		goto bC
	}
	bO = f
bD:
	A = bO
	B = aV
	goto d
bC:
	bO = aV
	goto bD
bs:
	m.StepsLeft = b - 1
	eL = Fn5890(m, 16943992, 41)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aZ = f
		a0 = aW
		a1 = 0
		goto g
	}
	ah = eL
	goto bt
bv:
	m.StepsLeft = b - 1
	eP = Fn5890(m, 16943804, 40)
	a = m.M
	b = m.StepsLeft
	bR = 1
	eQ = m.G1
	if eQ == bR {
		aZ = A
		a0 = B
		a1 = bR
		goto g
	}
	bS = eP
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2473(m, aY, aX, aU)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aZ = aX
		a0 = aY
		a1 = 2
		goto g
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var g, h, c, am, N, an, p, j, ao, a6, a7, a8, a9, ba, bb, bc int32
	var k, bd, ap, be, bf, q, l, O, bg, aq, bh, bi, ar, i, n, bj int32
	var as, P, bk, Q, at, R, au, bl, r, bm, S, bn, bo, av, bp, aw int32
	var bq, ax, ay, br, o, s, T, U, az, aA, V, bs, W, X, Y, t int32
	var bt, aB, bu, bv, aC, bw, Z, aD, bx, by, aa, bz, bA, u, v, w int32
	var x, y, z, A, bB, bC, aE, bD, ab, bE, ac, ad, B, ae, af, ag int32
	var ah, bF, aF, bG, bH, bI, bJ, bK, aG, bL, bM, ai, aH, bN, bO, bP int32
	var bQ, bR, bS, bT, aI, bU, bV, C, bW, aj, ak, bX, aJ, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aK, b6, b7, b8, b9, ca, aL, aM, aN, aO, aP int32
	var aQ, aR, cb, cc, al, cd, ce, cf, D, E, F, G, H, I, J, K int32
	var L, cg, ch, ci, cj, ck, cl, e, cm, cn, co int32
	var cp, cq int64
	f = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	g = l0
	h = l1
	c = l2
	am = f
	N = f
	an = f
	p = f
	j = f
	ao = f
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	k = f
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	q = am
	l = an
	O = ao
j:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(k == aq) != 0 {
		goto k
	}
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	i = q
	n = N
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	u = h
	v = c
	w = i
	x = n
	y = l
	z = p
	A = j
p:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	ab = v
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	ac = u
	ad = ab
	B = w
	ae = x
	af = y
	ag = z
	ah = A
t:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	aL = ac
	aM = ad
	aN = B
	aO = ae
	aP = af
	aQ = ag
	aR = ah
x:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	al = g
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aX
	h = a5
	c = aY
	am = aZ
	N = a0
	an = a1
	p = a2
	j = a3
	ao = a4
	goto f
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = L
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 36
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	k = bc
	goto h
i:
	ap = m.G0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	q = bf
	l = ap
	O = ap
	goto j
k:
	m.StepsLeft = b - 1
	Fn7259(m, h, c, q, -2)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = g
		E = h
		F = c
		G = q
		H = N
		I = l
		J = p
		K = j
		L = 0
		goto a
	}
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, uint32(c+24)))
	i = ar
	n = base.B2i32(ar == 0)
	goto n
o:
	if n == 0 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if 1073741824 <= uint32(o) {
		ac = h
		ad = c
		B = o
		ae = n
		af = l
		ag = p
		ah = j
		goto t
	}
	s = o << 2
	T = l - (s+15)&-16
	m.G0 = T
	U = h + 4
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if o == 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, T, az-s, s)
b:
	*(*int32)(unsafe.Add(a, uint32(U))) = (o^-1)<<2 + az
	aA = U
	V = T
E:
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(bs+W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+W)))
	t = *(*int32)(unsafe.Add(a, uint32(Y+W)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bt&1 == 0 {
		goto F
	}
G:
	aB = t + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if bu&1 == 0 {
		goto H
	}
	aC = aB
I:
	bw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Z != 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = by
c:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	bA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = aC
	v = bA
	w = bw
	x = aa
	y = V
	z = X
	A = bz
	goto p
D:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as&2048 != 0 {
		goto K
	}
	P = 0
	bk = m.G0
	Q = bk - 16
	m.G0 = Q
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	if at == P {
		goto L
	}
	r = at
M:
	if r != 0 {
		goto N
	}
O:
	S = r
d:
	m.StepsLeft = b - 1
	bn = Fn2800(m, S)
	a = m.M
	b = m.StepsLeft
	av = bn
P:
	m.StepsLeft = b - 1
	Fn2895(m, av, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + 16
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = bp
Q:
	if aw&8192 != 0 {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ax = bq
S:
	ay = h + 4
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = br - 8
	aA = n
	V = ax
	goto E
K:
	aw = as
	goto Q
T:
	bo = *(*int32)(unsafe.Add(a, uint32(r+328)))
	av = bo
	goto P
L:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	if R == 0 {
		S = P
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if au == 0 {
		S = P
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(au+12)))
	r = bl
	goto M
N:
	bm = *(*int32)(unsafe.Add(a, _consts[44]))
	if bm == 0 {
		goto T
	}
	goto O
R:
	ax = i + 12
	goto S
F:
	cp = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	cq = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if cp != cq {
		aL = Y
		aM = c
		aN = t
		aO = aA
		aP = V
		aQ = X
		aR = j
		goto x
	}
	goto G
H:
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bv
	goto I
J:
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aD&8192 == 0 {
		bx = *(*int32)(unsafe.Add(a, uint32(Z+12)))
		aa = bx
		goto c
	}
	aa = int32(uint32(aD)>>15) & 127
	goto c
q:
	m.StepsLeft = b - 1
	bC = Fn7192(m, g, u, w, x, y, A, v, z)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bD = m.G1
	if bD == aE {
		D = g
		E = u
		F = v
		G = w
		H = x
		I = y
		J = z
		K = A
		L = aE
		goto a
	}
	ab = bC
	goto r
s:
	m.G0 = O
	m.StepsLeft = b
	return ab
u:
	aF = 0
	bG = m.G1
	if bG == 2 {
		goto U
	}
	ai = 4
	aH = aF
V:
	bN = m.G1
	if bN == 2 {
		goto W
	}
	aI = aF
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	aj = ai
	ak = aH
Z:
	bX = m.G1
	aJ = 0
	if base.B2i32(bX == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aa
	}
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
ad:
	b9 = m.G1
	if b9 == 1 {
		D = g
		E = ac
		F = ad
		G = B
		H = ae
		I = af
		J = ag
		K = ah
		L = 2
		goto a
	}
	goto v
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ai = bL
	aH = bM
	goto V
ae:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aj
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ak
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	goto ad
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aI = bT
	goto X
Y:
	bV = m.G0
	C = bV - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	bW = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = bW
	ak = C
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16929902, ak)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cc = *(*int32)(unsafe.Add(a, _consts[65]))
	al = cc
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16811197, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		D = al
		E = aL
		F = aM
		G = aN
		H = aO
		I = aP
		J = aQ
		K = aR
		L = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bd, be, bf, bg, bh, c, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, k, h, o, aq, ar, i, as, x, L, l, bs, bt, bu, bv, bw int32
	var bx, by, y, bz, at, au, av, N, d, j, bA, bB, aw, p, bC, ax int32
	var ay, az, bD, aA, O, z, n, aB, A, B, bE, aC, bF, q, r, s int32
	var t, u, P, Q, R, S, T, bG, aD, bH, bI, U, bJ, aE, V, W int32
	var aF, aG, aH, bK, aI, aJ, aK, aL, v, aM, C, g, X, w, D, bL int32
	var bM, E, bN, Y, aN, aO, F, aP, G, aQ, H, bO, I, bP, bQ, bR int32
	var Z, aa, aR, aS, aT, aU, aV, ab, aW, ac, bS, aX, aY, J, ad, aZ int32
	var ae, af, K, bT, bU, a0, bV, ag, bW, a1, a2, a3, a4, bX, a5, bY int32
	var bZ, b0, b1, b2, b3, b4, a6, b5, b6, b7, b8, b9, ca, cb, a7, cc int32
	var cd, a8, a9, ah, ce, ba, bb, cf, cg, ch, ci, cj, ck, cl, bc, cm int32
	var cn, co, cp, cq, cr, cs, ai, aj, ak, al, am, an, ao, ap, ct, cu int32
	var cv, cw, cx, cy, e, cz, cA, cB int32
	f = 0
	bd = m.G1
	if bd == 2 {
		goto d
	}
	k = l0
	h = l1
	o = l2
	aq = f
	ar = f
	i = f
	as = f
	x = f
	L = f
	l = f
e:
	bs = m.G1
	if bs == 2 {
		goto f
	}
	y = f
g:
	bz = m.G1
	if bz == 0 {
		goto h
	}
	N = aq
	d = ar
	j = as
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	P = N
	Q = d
	R = i
	S = x
	T = l
k:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(y == aD) != 0 {
		goto l
	}
	U = k
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	aE = U
	V = P
	W = Q
	aF = R
	aG = S
	aH = T
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	aJ = V
	aK = aF
	aL = L
q:
	v = aE
	aM = aJ
	C = W
	g = aK
	X = aG
	w = aL
	D = aH
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	E = aM
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	ae = E
	af = C
	K = X
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	ag = v
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	a1 = ag
	a2 = ae
	a3 = af
	a4 = K
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(y == 2) != 0 {
		goto A
	}
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 40
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = bi
	h = br
	o = bj
	aq = bk
	ar = bl
	i = bm
	as = bn
	x = bo
	L = bp
	l = bq
	goto e
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ap
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
	m.StepsLeft = b
	return 0
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	y = by
	goto g
h:
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(h+at)))
	av = *(*int32)(unsafe.Add(a, uint32(au-at)))
	N = base.B2i32(av == 2)
	d = av
	j = au
	goto i
j:
	if N == 0 {
		goto D
	}
E:
	z = j - 8
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	A = aB & 8192
	if A != 0 {
		aE = k
		V = aB
		W = n
		aF = i
		aG = A
		aH = z
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bE = base.B2i32(128 < B)
	if 128 < B {
		q = bE
		r = n
		s = B
		t = A
		u = z
		goto a
	}
	aC = n + 20
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = k
	aM = aC
	C = n
	g = B
	X = A
	w = bF
	D = z
	goto r
a:
	P = q
	Q = r
	R = s
	S = t
	T = u
	goto k
D:
	bB = base.B2i32(d == 0)
	if d == 0 {
		q = bB
		r = d
		s = i
		t = x
		u = l
		goto a
	}
	aw = d & 3
	if aw != 0 {
		q = aw
		r = d
		s = i
		t = x
		u = l
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = base.B2i32(p&31 != 8)
	if p&31 != 8 {
		q = p
		r = d
		s = i
		t = bC
		u = l
		goto a
	}
	ax = p & 32768
	if ax == 0 {
		goto F
	}
	az = d + 28
	bD = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	O = bD
G:
	if O != 0 {
		q = aA
		r = O
		s = i
		t = ax
		u = l
		goto a
	}
	goto E
F:
	ay = int32(uint32(p) >> 16)
	aA = ay
	O = ay & 15
	goto G
l:
	m.StepsLeft = b - 1
	bH = Fn7273(m, k, h, o)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ai = k
		aj = P
		ak = Q
		al = R
		am = S
		an = L
		ao = T
		ap = 0
		goto b
	}
	U = bH
	goto m
n:
	m.StepsLeft = b
	return U
p:
	aI = int32(uint32(V) >> 15)
	aJ = aI
	aK = aI & 127
	aL = W + 12
	goto q
s:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(o+20))) = uint8(bM)
	E = base.B2i32(uint32(h) <= uint32(j+g<<2+28))
	goto t
u:
	if E != 0 {
		a1 = v
		a2 = E
		a3 = C
		a4 = X
		goto z
	}
	Y = j - 12
	if g <= 0 {
		J = Y
		ad = C
		goto c
	}
	aN = g & 3
	aO = 0
	if 4 <= uint32(g) {
		goto H
	}
	aS = Y
	aT = aO
I:
	aU = aN
	aV = aS
	ab = w + aT<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 4
	ac = aV + aW
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bS
	aX = ab + aW
	aY = aU - 1
	if aY != 0 {
		aU = aY
		aV = ac
		ab = aX
		goto J
	}
	J = ac
	ad = aX
c:
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(h+aZ))) = J + aZ
	ae = J
	af = ad
	K = Y
	goto v
H:
	F = aO
	aP = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + j
	aQ = 8
	H = F + w
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G-aQ))) = bO
	I = 4
	bP = *(*int32)(unsafe.Add(a, uint32(H+I)))
	*(*int32)(unsafe.Add(a, uint32(G-I))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(H+aQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*int32)(unsafe.Add(a, uint32(G+I))) = bR
	Z = F + 16
	aa = aP - I
	if 0-g&2147483644 != aa {
		F = Z
		aP = aa
		goto K
	}
	aR = Z + j - 12
	if aN == 0 {
		J = aR
		ad = Z
		goto c
	}
	aS = aR
	aT = 0 - aa
	goto I
w:
	m.StepsLeft = b - 1
	bU = Fn7318(m, v, h, o, g, D, K)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bV = m.G1
	if bV == a0 {
		ai = v
		aj = ae
		ak = af
		al = g
		am = K
		an = w
		ao = D
		ap = a0
		goto b
	}
	ag = bU
	goto x
y:
	m.StepsLeft = b
	return ag
A:
	a5 = 0
	bY = m.G1
	if bY == 2 {
		goto L
	}
	a6 = a5
M:
	b5 = m.G1
	if b5 == 2 {
		goto N
	}
	a7 = a5
O:
	cc = m.G1
	if cc == 0 {
		goto P
	}
	ah = a6
Q:
	ce = m.G1
	ba = 0
	if base.B2i32(ce == ba)|base.B2i32(a7 == ba) != 0 {
		goto R
	}
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
U:
	cr = m.G1
	if cr == 1 {
		ai = a1
		aj = a2
		ak = a3
		al = g
		am = a4
		an = w
		ao = D
		ap = 2
		goto b
	}
	goto B
L:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	a6 = b4
	goto M
V:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + bc
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ah
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + bc
	goto U
N:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	a7 = cb
	goto O
P:
	cd = m.G0
	a8 = cd - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	ah = a9
	goto Q
R:
	bb = 1
	m.StepsLeft = b - 1
	Fn6950(m, ah, bb)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == bb {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7416(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a6, a7, a8, a9, ba, F, bb, bc, bd, be, d, at, u, v, bf int32
	var bg, bh, bi, bj, bk, bl, w, bm, G, bn, au, av, bo, aw, ax, Y int32
	var H, I, bp, J, Z, aa, bq, ay, br, bs, az, bt, aA, ab, bu, aB int32
	var e, x, bv, K, bw, bx, by, p, aC, bz, aD, bA, ac, aE, bB, bC int32
	var ad, f, aF, ae, q, af, y, aG, ag, aH, aI, L, N, aJ, aK, bD int32
	var aL, bE, bF, aM, i, c, j, bG, bH, bI, ah, aN, aO, g, l, bJ int32
	var bK, bL, aP, aQ, bM, aR, aS, z, r, s, bN, O, P, ai, aj, bO int32
	var bP, aT, bQ, ak, bR, t, A, B, C, bS, bT, bU, aU, aV, aW, aX int32
	var bV, bW, aY, aZ, h, n, k, o, bX, al, Q, bY, am, D, bZ, an int32
	var a0, b0, b1, ao, a1, b2, b3, ap, a2, b4, b5, a3, R, b6, aq, ar int32
	var a4, as, b7, b8, b9, a5, ca, S, T, U, V, W, cb, cc, cd, ce int32
	var cf, cg, X, ch, ci, cj int32
	E = 0
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	d = l0
	at = E
	u = E
	v = E
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	w = E
n:
	bm = m.G1
	if bm != 0 {
		goto o
	}
	G = base.B2i32(d == 0)
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	Y = G
	H = u
	I = v
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	aa = Y
t:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(w == ay) != 0 {
		goto u
	}
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	az = aa
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	O = d
	P = az
	ai = H
	aj = I
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(w == 1) != 0 {
		goto A
	}
	ak = O
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	t = ak
	A = P
	B = ai
	C = aj
e:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	aU = t
	aV = A
	aW = B
	aX = C
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	aY = aU
	aZ = aW
I:
	h = aY
	n = aV
	k = aZ
	o = aX
a:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	as = n
K:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(w == 3) != 0 {
		goto L
	}
	a5 = h
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	be = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = bb
	at = be
	u = bc
	v = bd
	goto l
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = W
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	m.StepsLeft = b
	return 0
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	w = bl
	goto n
o:
	G = at
	goto p
q:
	if G != 0 {
		t = d
		A = G
		B = u
		C = v
		goto e
	}
	au = d & 3
	if au != 0 {
		t = d
		A = au
		B = u
		C = v
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = base.B2i32(av&31 != 12)
	if av&31 != 12 {
		t = d
		A = bo
		B = u
		C = v
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ax = aw & -2
	Y = ax
	H = ax
	I = aw
	goto r
s:
	J = Y
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 18013944 {
		az = J
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if Z != 0 {
		J = Z
		goto O
	}
	aa = Z
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, H, 18013944)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		S = d
		T = aa
		U = H
		V = I
		W = 0
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aA = d + 20
	ab = 2
	if I&1 != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bu
Q:
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = base.B2i32(x == 0)
	if x == 0 {
		r = ab
		s = bv
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch bw & 15 {
	case 0:
		goto R
	case 1:
		aM = x
		i = K
		goto g
	default:
		aN = x
		aO = K
	}
S:
	g = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	l = *(*int32)(unsafe.Add(a, uint32(aO+36)))
	bJ = base.B2i32(l == 0)
	if l == 0 {
		r = g
		s = bJ
		goto b
	}
	bK = base.B2i32(l == g)
	if l == g {
		z = bK
		goto d
	}
	bL = base.B2i32(g == 0)
	if g == 0 {
		z = bL
		goto d
	}
	aP = g & 3
	if aP != 0 {
		z = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = base.B2i32(aQ&8223 != 8194)
	if aQ&8223 != 8194 {
		z = bM
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+68)))
	aS = base.B2i32(aR == l)
	if aR == l {
		r = g
		s = aS
		goto b
	}
	z = aS
d:
	r = l
	s = z
b:
	bN = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = bN
	P = r
	ai = s
	aj = e
	goto z
P:
	aB = aA
	goto Q
T:
	bI = base.B2i32(f == 0)
	if f == 0 {
		r = ab
		s = bI
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ah == 0 {
		r = ab
		s = ah
		goto b
	}
	aN = f
	aO = ah
	goto S
g:
	c = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	j = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if j != 0 {
		goto U
	}
V:
	h = c
	n = c
	k = i
	o = e
	goto a
R:
	bx = *(*int32)(unsafe.Add(a, uint32(K+8)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	p = *(*int32)(unsafe.Add(a, uint32(by+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if p == 0 {
		goto h
	}
	if p&3 != 0 {
		goto h
	}
	if aC&31 == 5 {
		ac = p
		goto W
	}
h:
	if aC&8192 != 0 {
		goto X
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aD = bz
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	ac = bA
W:
	aE = ac + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if bB&32 != 0 {
		goto Z
	}
	ad = aE
aa:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if aF == 0 {
		goto ab
	}
	ae = 18014073
	q = ad
	af = 9
	y = aF
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y != aG {
		L = q
		N = y
		goto f
	}
	if aG == 0 {
		L = q
		N = y
		goto f
	}
	if af == 0 {
		L = q
		N = y
		goto f
	}
	ag = 1
	aH = q + ag
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aI != 0 {
		ae = ae + ag
		q = aH
		af = af - ag
		y = aI
		goto ac
	}
	L = aH
	N = 0
f:
	aJ = L
	aK = N
ad:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aL = aK - bD
	if aL != 0 {
		goto T
	}
	bE = base.B2i32(f == 0)
	if f == 0 {
		aU = f
		aV = bE
		aW = aL
		aX = e
		goto G
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aM = f
	i = bF
	goto g
X:
	aD = p + 12
	goto Y
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	ad = bC
	goto aa
ab:
	aJ = ad
	aK = 0
	goto ad
U:
	if j == c {
		h = j
		n = c
		k = i
		o = e
		goto a
	}
	if c == 0 {
		h = j
		n = c
		k = i
		o = e
		goto a
	}
	if c&3 != 0 {
		h = j
		n = c
		k = i
		o = e
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&8223 != 8194 {
		h = j
		n = c
		k = i
		o = e
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if bH != j {
		h = j
		n = c
		k = i
		o = e
		goto a
	}
	goto V
A:
	m.StepsLeft = b - 1
	bP = Fn7426(m, P, O)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bQ = m.G1
	if bQ == aT {
		S = O
		T = P
		U = ai
		V = aj
		W = aT
		goto c
	}
	ak = bP
	goto B
C:
	m.StepsLeft = b
	return ak
D:
	m.StepsLeft = b - 1
	Fn2372(m, t, 16825521)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		S = t
		T = A
		U = B
		V = C
		W = 2
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bW = *(*int32)(unsafe.Add(a, 8))
	aY = 2
	aZ = bW
	goto I
J:
	al = *(*int32)(unsafe.Add(a, uint32(k+32)))
	Q = 0
	bY = m.G0
	am = bY - 16
	if 174 < uint32(al) {
		goto ae
	}
	D = al
af:
	if D == 0 {
		aq = Q
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(bZ) <= uint32(D) {
		aq = Q
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	a0 = an + 20
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if b0&1 == 0 {
		goto ag
	}
	ao = a0
ah:
	a1 = int32(uint32(D) >> 9)
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(b2) <= uint32(a1) {
		R = Q
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(b3+a1<<2)))
	if ap == 0 {
		R = Q
		goto j
	}
	a2 = ap + 20
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if b4&1 != 0 {
		goto ai
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = b5
aj:
	R = a3 + D&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = am + 12
	if R == 0 {
		goto ak
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aq = b6
i:
	ar = aq
al:
	if ar != 0 {
		goto am
	}
	a4 = 2
an:
	as = a4
	goto K
ae:
	D = int32(uint32(al) >> 4)
	goto af
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ao = b1
	goto ah
ai:
	a3 = a2
	goto aj
ak:
	ar = 0
	goto al
am:
	a4 = ar
	goto an
L:
	m.StepsLeft = b - 1
	b8 = Fn7398(m, h, as)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		S = h
		T = as
		U = k
		V = o
		W = 3
		goto c
	}
	a5 = b8
	goto M
N:
	m.StepsLeft = b
	return a5
}
func Fn7503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, au, H, h, av, l, I, r, J, i, j, bf, bg, bh int32
	var bi, bj, bk, bl, n, bm, bn, aw, s, o, bo, bp, ax, ay, P, ai int32
	var t, bq, K, az, aj, ak, al, br, aA, bs, bt, Q, R, bu, aB, bv int32
	var am, bw, bx, S, k, by, bz, bA, bB, bC, bD, bE, bF, T, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, aC, aD, bO, bP, aE, bQ, bR, bS, bT, bU int32
	var bV, aF, bW, bX, bY, bZ, b0, aG, aH, b1, f, b2, b3, U, b4, aI int32
	var b5, b6, b7, b8, b9, V, ca, cb, cc, cd, an, ao, W, aJ, ce, cf int32
	var cg, ch, ci, cj, ck, aK, cl, cm, L, ap, aq, cn, aL, ar, co, cp int32
	var aM, cq, cr, cs, ct, cu, cv, cw, X, cx, cy, cz, aN, cA, aO, cB int32
	var aP, aQ, aR, u, N, aS, p, aT, v, aU, cC, aV, cD, cE, aW, cF int32
	var cG, q, Y, w, cH, cI, cJ, as, cK, cL, O, aX, cM, cN, cO, aY int32
	var at, cP, Z, aa, ab, ac, ad, ae, af, ag, ah, cQ, cR, cS, x, y int32
	var z, A, B, C, D, E, F, G, cT, cU, cV, cW, cX, cY, e, cZ int32
	var c0, c1 int32
	c = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	g = l0
	au = c
	H = c
	h = c
	av = c
	l = c
	I = c
	r = c
	J = c
	i = c
	j = c
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	n = c
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	s = au
	o = av
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	P = s
	ai = H
	t = I
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	ak = ai
	al = J
o:
	br = m.G1
	aA = 0
	if base.B2i32(br == aA)|base.B2i32(n == aA) != 0 {
		goto p
	}
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	Q = ak
	R = al
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	S = P
	k = r
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	f = l
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	U = S
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	aO = U
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	aQ = Q
	aR = t
	u = R
	N = i
C:
	aS = aO
	p = aQ
	aT = h
	v = aR
	aU = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto E
	}
	q = aS
	Y = aT
	w = aU
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	as = Y
H:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto I
	}
	O = base.B2i32(as == 0)
J:
	if O != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	at = q
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	Z = at
	aa = p
	ab = O
	ac = f
	ad = v
	ae = k
	af = u
	ag = N
	ah = w
b:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
Q:
	cS = m.G1
	if cS == 0 {
		goto R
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
	g = a4
	au = be
	H = a5
	h = a6
	av = a7
	l = ba
	I = a8
	r = a9
	J = bb
	i = bc
	j = bd
	goto g
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = G
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 44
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
	n = bl
	goto i
j:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	s = base.B2i32(g == 0)
	o = aw
	goto k
l:
	if s != 0 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	if g&3 != 0 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp&31 != 12 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ay = ax & -2
	P = ay
	ai = ay
	t = ax
	goto m
n:
	K = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = base.B2i32(K == 18014580)
	if K == 18014580 {
		Q = K
		R = az
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aj != 0 {
		K = aj
		goto S
	}
	ak = aj
	al = az
	goto o
p:
	m.StepsLeft = b - 1
	Fn2371(m, P, 18014580)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = P
		y = ak
		z = h
		A = l
		B = t
		C = r
		D = al
		E = i
		F = j
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = g + 20
	if t&1 == 0 {
		goto T
	}
	am = aB
U:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	S = bx << 1
	k = am
	goto u
T:
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	am = bv
	goto U
v:
	bz = m.G1
	if bz == 2 {
		goto V
	}
	T = S
W:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto X
	}
	aC = 0
Y:
	if base.B2i32(bG == 0)|base.B2i32(aC == 0) != 0 {
		goto Z
	}
	aE = T
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aH = 1
	b1 = m.G1
	if b1 == aH {
		x = S
		y = Q
		z = h
		A = l
		B = t
		C = k
		D = R
		E = i
		F = j
		G = aH
		goto a
	}
	f = aG
	goto w
V:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	T = bF
	goto W
ac:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aF
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aF
	aG = 0
	goto c
X:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aC = bN
	goto Y
Z:
	aD = 0
	m.StepsLeft = b - 1
	bO = Fn1414(m, aD, T)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ac
	}
	aE = bO
	goto aa
ab:
	aG = aE
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	U = b3
	goto y
z:
	aI = 0
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	an = U
	ao = 4295
	W = f
	aJ = aI
ae:
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aK = aI
ag:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	ap = ao
	aq = aJ
ai:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(aK == aL) != 0 {
		goto aj
	}
	aM = W
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cA = m.G1
	if cA == 1 {
		x = U
		y = Q
		z = h
		A = f
		B = t
		C = k
		D = R
		E = i
		F = j
		G = 2
		goto a
	}
	aO = aN
	goto A
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	an = ca
	ao = cb
	W = cc
	aJ = cd
	goto ae
am:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ar
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aq
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aN = 0
	goto d
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aK = ck
	goto ag
ah:
	cm = m.G0
	L = cm - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	ap = L + 8
	aq = L
	goto ai
aj:
	ar = 0
	m.StepsLeft = b - 1
	co = Fn5833(m, an, 3470, ar, ap, ar)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto am
	}
	aM = co
	goto ak
al:
	m.G0 = aq + 16
	aN = aM
	goto d
B:
	aP = 0
	aQ = aP
	aR = aP
	u = f + 12
	N = f + 20
	goto C
E:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV&8192 == 0 {
		goto an
	}
	if p < int32(uint32(aV)>>15)&127 {
		aW = u
		goto e
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 12
	m.G0 = o + 16
	m.StepsLeft = b
	return g
e:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = *(*int32)(unsafe.Add(a, uint32(aW+v)))
	q = cG
	Y = cF
	w = o + 8
	goto F
an:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD <= p {
		goto ao
	}
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	aW = cE
	goto e
G:
	m.StepsLeft = b - 1
	cI = Fn5818(m, Y, q, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		x = q
		y = p
		z = Y
		A = f
		B = v
		C = k
		D = u
		E = N
		F = w
		G = 3
		goto a
	}
	as = cI
	goto H
I:
	O = as
	goto J
K:
	aX = cK
	goto L
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	aY = q
aq:
	at = aY
	goto N
ap:
	m.StepsLeft = b - 1
	cN = Fn7129(m, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		x = q
		y = p
		z = O
		A = f
		B = v
		C = k
		D = u
		E = N
		F = w
		G = 4
		goto a
	}
	aY = cN
	goto aq
O:
	aS = at
	p = p + 2
	aT = O
	v = v + 8
	aU = w
	goto D
P:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16823213)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var g, j, G, H, k, h, Y, Z, B, aQ, aR, aS, aT, aU, aV, aW int32
	var n, aX, aY, I, C, c, aZ, J, a0, a1, a2, aa, ab, D, E, r int32
	var a3, ac, ad, a4, a5, ae, i, F, a6, a7, o, af, ag, l, K, L int32
	var N, O, a8, a9, ah, ba, ai, P, Q, d, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, aj, bk, ak, al, bl, bm, bn, am, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, R, S, T, U, bx, an, by, bz, bA, bB, bC, bD int32
	var bE, ao, bF, bG, bH, bI, bJ, bK, bL, ap, bM, bN, p, V, bO, aq int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var as, at, au, av, b4, aw, b5, b6, b7, b8, b9, ca, cb, ax, cc, cd int32
	var ce, cf, cg, ch, ci, ay, cj, ck, q, W, cl, az, cm, cn, co, cp int32
	var cq, cr, cs, ct, aA, cu, cv, cw, cx, cy, cz, cA, s, t, u, v int32
	var w, cB, cC, cD, cE, cF, cG, f, cH, cI, cJ int32
	var cK, x, cL, y, X, aB, z int64
	_, _ = bP, cm
	A = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	g = l0
	j = l1
	G = l2
	H = l3
	k = l4
	h = l5
	Y = A
	Z = A
	B = A
	x = 0
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = A
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	C = Y
	c = Z
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	D = h
	E = C
	r = B
k:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(n == ac) != 0 {
		goto l
	}
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	i = D
	F = E
	y = x
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	N = F
	O = r
q:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	ai = g
s:
	P = N
	Q = O
	d = ai
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	R = d
	S = i
	T = P
	U = Q
	X = y
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	as = R
	at = S
	au = T
	av = U
	aB = X
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 44
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cK = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aH
	j = aP
	G = aI
	H = aJ
	k = aK
	h = aL
	Y = aM
	Z = aN
	B = aO
	x = cK
	goto e
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = w
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 44
	m.StepsLeft = b
	return
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto g
h:
	aY = m.G0
	I = aY - 32
	m.G0 = I
	*(*uint8)(unsafe.Add(a, uint32(I)+31)) = uint8(h)
	C = base.B2i32(331 <= uint32(k))
	c = I
	goto i
j:
	if C != 0 {
		R = g
		S = h
		T = C
		U = B
		X = x
		goto z
	}
	J = k * 12
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))))
	if a0 != 1 {
		as = g
		at = h
		au = J
		av = B
		aB = x
		goto D
	}
	switch k - 145 {
	case 0, 9:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 31
I:
	D = c + 8
	E = J + 18015280
	r = c + 20
	goto k
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(a2)
	aa = base.B2i32(k == 154) & base.B2i32(uint32(h) < 16)
	if aa != 0 {
		goto J
	}
	ab = 2
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 29 + aa
	goto I
J:
	ab = 1
	goto K
l:
	ad = 1
	m.StepsLeft = b - 1
	Fn7580(m, D, g, E, r, ad)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ad {
		s = g
		t = D
		u = E
		v = r
		z = x
		w = 0
		goto a
	}
	goto m
n:
	cL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ae
	F = base.B2i32(ae == 0)
	y = cL
	goto o
p:
	if F != 0 {
		K = F
		L = r
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	o = *(*int32)(unsafe.Add(a, uint32(i+8)))
	af = a7 - o
	ag = i + o
	l = (-12 - ag) & 3
	if uint32(af) < uint32(l) {
		K = l
		L = o
		goto b
	}
	if uint32(af-l) < 24 {
		K = l
		L = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l + o + 24
	P = l
	Q = o
	d = l + (ag + 12)
	goto t
b:
	N = K
	O = L
	goto q
r:
	m.StepsLeft = b - 1
	a9 = Fn7533(m, g, 24, 4)
	a = m.M
	b = m.StepsLeft
	ah = 1
	ba = m.G1
	if ba == ah {
		s = g
		t = i
		u = N
		v = O
		z = y
		w = ah
		goto a
	}
	ai = a9
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto v
w:
	bd = m.G1
	if bd == 2 {
		goto L
	}
	aj = 0
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	bn = m.G1
	am = 0
	if base.B2i32(bn == am)|base.B2i32(aj == am) != 0 {
		goto P
	}
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
c:
	bv = m.G1
	if bv == 1 {
		s = d
		t = i
		u = P
		v = Q
		z = y
		w = 2
		goto a
	}
	goto x
S:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	goto c
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto M
N:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak == -1 {
		goto O
	}
	al = j + 4
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	if bl == 0 {
		goto T
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = d
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	goto U
P:
	m.StepsLeft = b - 1
	Fn7532(m)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto S
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c + 32
	m.StepsLeft = b
	return
A:
	an = 0
	by = m.G1
	if by == 2 {
		goto V
	}
	ao = an
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	ap = an
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	V = ao
aa:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(ap == aq) != 0 {
		goto ab
	}
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
ae:
	b2 = m.G1
	if b2 == 1 {
		s = R
		t = S
		u = T
		v = U
		z = X
		w = 3
		goto a
	}
	goto B
V:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ao = bE
	goto W
af:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ar
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ar
	goto ae
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ap = bL
	goto Y
Z:
	bN = m.G0
	p = bN - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(p))) = 16921212
	V = p
	goto aa
ab:
	m.StepsLeft = b - 1
	bP = Fn8169(m, 18622928, 16974679, V)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aw = 0
	b5 = m.G1
	if b5 == 2 {
		goto ag
	}
	ax = aw
ah:
	cc = m.G1
	if cc == 2 {
		goto ai
	}
	ay = aw
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	W = ax
al:
	cl = m.G1
	az = 0
	if base.B2i32(cl == az)|base.B2i32(ay == az) != 0 {
		goto am
	}
an:
	co = m.G1
	if co == 0 {
		goto ao
	}
ap:
	cz = m.G1
	if cz == 1 {
		s = as
		t = at
		u = au
		v = av
		z = aB
		w = 4
		goto a
	}
	goto F
ag:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ax = cb
	goto ah
aq:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aA
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = W
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aA
	goto ap
ai:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ay = ci
	goto aj
ak:
	ck = m.G0
	q = ck - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(q))) = 16856721
	W = q
	goto al
am:
	m.StepsLeft = b - 1
	cm = Fn8169(m, 18622928, 16974679, W)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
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
}
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, p, q, j, b, g, X, Y, Z, k, D, aP, aQ, aR, aS, aT int32
	var aU, aV, E, aW, aa, ab, ac, ad, F, G, r, H, I, aX, J, ae int32
	var s, af, t, ag, K, ah, u, h, ai, i, aY, aZ, aj, v, ak, L int32
	var a0, al, am, a1, a2, an, n, a3, l, N, O, a4, a5, w, x, P int32
	var Q, R, a6, a7, y, S, T, U, V, a8, a9, z, o, ba, ao, A int32
	var B, C, bb, ap, bc, bd, be, bf, bg, bh, bi, aq, bj, bk, bl, bm int32
	var bn, bo, bp, ar, bq, br, W, bs, as, at, bt, bu, bv, bw, bx, by int32
	var bz, bA, au, bB, bC, bD, bE, bF, av, bG, bH, aw, ax, ay, az, bI int32
	var bJ, bK, bL, bM, bN, d, bO, bP, bQ int32
	_ = bt
	f = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	p = l0
	q = l1
	j = l2
	b = l3
	g = l4
	X = f
	Y = f
	Z = f
	k = f
	D = f
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	E = f
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	F = f
	G = X
	r = Y
	H = f
	I = Z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	u = F
	h = r
	ai = H
	i = D
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	L = k
o:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(E == al) != 0 {
		goto p
	}
	an = L
q:
	n = an
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	A = h
	B = n
	C = i
a:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(E == 1) != 0 {
		goto t
	}
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	m.StepsLeft = e
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 40
	aE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = aF
	q = aG
	j = aH
	b = aI
	g = aJ
	X = aO
	Y = aK
	Z = aL
	k = aM
	D = aN
	goto g
c:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = az
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
	m.StepsLeft = e
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	E = aV
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = j + 6
	ac = ab + g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	F = ad
	G = ac
	r = aa
	H = base.B2i32(uint32(-2-ad) < uint32(aa))
	I = ab
	goto k
l:
	if H != 0 {
		A = r
		B = k
		C = D
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = 1
	s = r + (F + ae)
	if g == ae {
		K = s
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(s^-1) < uint32(af) {
		A = s
		B = k
		C = J
		goto a
	}
	t = af + s
	if g == 2 {
		K = t
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if uint32(t^-1) < uint32(ag) {
		A = t
		B = k
		C = J
		goto a
	}
	K = ag + t
d:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	u = ah
	h = K
	ai = base.B2i32(ah == 0)
	i = J
	goto m
n:
	if ai != 0 {
		ak = k
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aj = u + 8
	v = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(aZ-v) < uint32(h) {
		ak = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = h + v
	n = u + v + 12
	goto r
e:
	L = ak
	goto o
p:
	am = 1
	m.StepsLeft = e - 1
	a1 = Fn7533(m, q, h, am)
	a = m.M
	e = m.StepsLeft
	a2 = m.G1
	if a2 == am {
		aw = h
		ax = L
		ay = i
		az = 0
		goto c
	}
	an = a1
	goto q
s:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l != 0 {
		goto w
	}
x:
	N = l + n
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if O != 0 {
		goto y
	}
	w = N
z:
	if g == 1 {
		z = w
		o = l
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	P = x - l
	if P != 0 {
		goto A
	}
B:
	Q = w + P
	R = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if R != 0 {
		goto C
	}
	y = Q
D:
	if g == 2 {
		goto E
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	T = S - x
	if T != 0 {
		goto F
	}
G:
	U = y + T
	V = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if V == 0 {
		z = U
		o = S
		goto b
	}
	if V != 0 {
		goto H
	}
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	z = a9 + U
	o = S
b:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ao = ba - o + 1
	if ao != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.StepsLeft = e
	return
w:
	base.MemoryCopy(m, n, i, l)
	goto x
y:
	if O != 0 {
		goto L
	}
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = a5 + N
	goto z
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, N, a4, O)
	goto M
A:
	base.MemoryCopy(m, w, l+i, P)
	goto B
C:
	if R != 0 {
		goto N
	}
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	y = a7 + Q
	goto D
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryCopy(m, Q, a6, R)
	goto O
E:
	z = y
	o = x
	goto b
F:
	base.MemoryCopy(m, y, x+i, T)
	goto G
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	base.MemoryCopy(m, U, a8, V)
	goto I
J:
	base.MemoryCopy(m, z, o+i, ao)
	goto K
t:
	ap = 0
	bc = m.G1
	if bc == 2 {
		goto P
	}
	aq = ap
Q:
	bj = m.G1
	if bj == 2 {
		goto R
	}
	ar = ap
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
	W = aq
U:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(ar == as) != 0 {
		goto V
	}
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
Y:
	av = 1
	bG = m.G1
	if bG == av {
		aw = A
		ax = B
		ay = C
		az = av
		goto c
	}
	goto u
P:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aq = bi
	goto Q
Z:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + au
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = W
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + au
	goto Y
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ar = bp
	goto S
T:
	br = *(*int32)(unsafe.Add(a, _consts[76]))
	W = br
	goto U
V:
	at = 1
	m.StepsLeft = e - 1
	bt = Fn8174(m, 16965872, 33, at, W)
	a = m.M
	e = m.StepsLeft
	bu = m.G1
	if bu == at {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7716(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var l, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var w, g, ah, ai, A, t, aj, u, B, a1, a2, a3, a4, a5, a6, a7 int32
	var C, a8, a9, ak, al, ba, D, x, o, bb, bc, am, L, bd, h, N int32
	var b, y, be, bf, bg, v, E, an, j, bh, ao, O, P, Q, F, G int32
	var H, bi, ap, bj, bk, R, bl, f, aq, ar, as, bm, bn, d, c, p int32
	var bo, I, S, bp, at, bq, J, br, z, T, U, V, W, bs, bt, au int32
	var bu, av, X, K, bv, n, q, r, s, bw, Y, aw, ax, ay, az, aA int32
	var bx, aB, aC, aD, aE, aF, aG, by, aH, bz, bA, bB, bC, bD, bE, bF int32
	var aI, bG, bH, bI, bJ, bK, bL, bM, aJ, bN, bO, Z, bP, aK, aL, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, aM, bY, bZ, b0, b1, b2, b3, b4, aa int32
	var ab, ac, ad, ae, af, ag, b5, b6, b7, b8, b9, ca, k, cb, cc, cd int32
	var ce int64
	_ = bQ
	l = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	w = l0
	g = l1
	ah = l
	ai = l
	A = l
	t = l
	aj = l
	u = l
	B = l
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	C = l
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	D = ah
	x = ai
	o = aj
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	h = D
	N = x
	b = A
	y = B
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	F = N
	G = t
	H = u
n:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(C == ap) != 0 {
		goto o
	}
	R = h
p:
	bl = m.G1
	if bl == 0 {
		n = R
		q = F
		r = G
		s = H
		goto a
	}
	f = R
	aq = F
	ar = G
	as = H
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	d = aq
	c = ar
	p = as
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	V = f
	W = p
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
	av = V
w:
	X = W
	K = av
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
z:
	n = K
	q = d
	r = c
	s = X
a:
	bw = m.G1
	if bw == 0 {
		goto A
	}
B:
	Y = n
	aw = q
	ax = b
	ay = r
	az = s
	aA = y
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	aB = Y
	aC = aw
	aD = ax
	aE = ay
	aF = az
	aG = aA
E:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(C == 2) != 0 {
		goto F
	}
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	m.StepsLeft = e
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = aS
	g = a0
	ah = aT
	ai = aU
	A = aV
	t = aW
	aj = aX
	u = aY
	B = aZ
	goto f
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ag
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = af
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 36
	m.StepsLeft = e
	return
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	C = a7
	goto h
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ak = int32(uint32(a9) >> 6)
	al = ak - 1
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	D = ak
	x = base.B2i32(al == ba)
	o = al
	goto j
k:
	if x == 0 {
		goto I
	}
	if D == 0 {
		aB = D
		aC = x
		aD = A
		aE = t
		aF = u
		aG = B
		goto E
	}
	am = o << 1
	if o != 0 {
		goto J
	}
	L = 2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	h = bd
	N = am
	b = L << 3
	y = L
	goto l
I:
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	Y = bc
	aw = x
	ax = A
	ay = t
	az = u
	aA = B
	goto C
J:
	L = am
	goto K
m:
	if o != 0 {
		f = h
		aq = N
		ar = t
		as = u
		goto q
	}
	bf = base.B2i32(h == 0)
	if h == 0 {
		O = bf
		P = t
		Q = u
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	E = bg - v
	an = h + v
	j = (-12 - an) & 7
	bh = base.B2i32(uint32(E) < uint32(j))
	if uint32(E) < uint32(j) {
		O = v
		P = j
		Q = bh
		goto c
	}
	ao = base.B2i32(uint32(E-j) < uint32(b))
	if uint32(E-j) < uint32(b) {
		O = v
		P = j
		Q = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j + (v + b)
	n = j + (an + 12)
	q = v
	r = j
	s = ao
	goto a
c:
	F = O
	G = P
	H = Q
	goto n
o:
	m.StepsLeft = e - 1
	bj = Fn7533(m, w, b, 8)
	a = m.M
	e = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aa = h
		ab = F
		ac = b
		ad = G
		ae = H
		af = y
		ag = 0
		goto b
	}
	R = bj
	goto p
r:
	bn = *(*int32)(unsafe.Add(a, uint32(g+16)))
	d = bn
	c = o << 3
	p = base.B2i32(f == 0)
	goto s
t:
	if p == 0 {
		goto L
	}
	bq = base.B2i32(uint32(c) < uint32(b))
	if uint32(c) < uint32(b) {
		T = bq
		U = p
		goto d
	}
	n = d
	q = d
	r = c
	s = p
	goto a
d:
	V = T
	W = U
	goto u
M:
	J = (0 - S) & 7
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = br - I
	if uint32(z) < uint32(J) {
		T = f
		U = z
		goto d
	}
	if uint32(z-J) < uint32(b) {
		T = f
		U = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = J + (I + b)
	X = z
	K = J + S
	goto x
L:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	S = I + f + 12
	if S != d+c {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = I - c
	if !(uint32(bp-at) < uint32(b)) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = b + at
		n = d
		q = d
		r = c
		s = p
		goto a
	}
N:
	if uint32(c) < uint32(b) {
		goto M
	}
	n = d
	q = d
	r = c
	s = p
	goto a
v:
	m.StepsLeft = e - 1
	bt = Fn7533(m, w, b, 8)
	a = m.M
	e = m.StepsLeft
	au = 1
	bu = m.G1
	if bu == au {
		aa = V
		ab = d
		ac = b
		ad = c
		ae = W
		af = y
		ag = au
		goto b
	}
	av = bt
	goto w
y:
	if c == 0 {
		n = K
		q = d
		r = c
		s = X
		goto a
	}
	base.MemoryCopy(m, K, d, c)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = y
	*(*int32)(unsafe.Add(a, uint32(g+16))) = n
	goto B
D:
	ce = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(Y+o<<3))) = ce
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = e
	return
F:
	aH = 0
	bz = m.G1
	if bz == 2 {
		goto O
	}
	aI = aH
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	aJ = aH
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	Z = aI
T:
	bP = m.G1
	aK = 0
	if base.B2i32(bP == aK)|base.B2i32(aJ == aK) != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
X:
	b3 = m.G1
	if b3 == 1 {
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		af = aG
		ag = 2
		goto b
	}
	goto G
O:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aI = bF
	goto P
Y:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aM
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aM
	goto X
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aJ = bM
	goto R
S:
	bO = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = bO
	goto T
U:
	aL = 1
	m.StepsLeft = e - 1
	bQ = Fn8174(m, 16965872, 33, aL, Z)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == aL {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7873(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, b, h, ap, aq, ar, as, u, at, j, v, bd, be, bf, bg, bh int32
	var bi, bj, w, bk, bl, au, av, bm, aw, ax, x, d, y, z, i, bn int32
	var ay, bo, p, bp, O, bq, az, A, q, aA, P, aB, br, aC, Q, aD int32
	var B, C, R, D, bs, aE, bt, r, s, k, l, bu, bv, aF, aG, bw int32
	var S, n, E, o, bx, by, aH, bz, F, G, H, I, bA, bB, bC, bD int32
	var bE, bF, J, bG, bH, bI, bJ, K, T, U, V, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, aI, aJ, bS, bT, aK, bU, bV, bW, bX, bY, bZ, b0, L int32
	var b1, b2, b3, aL, aM, b4, W, b5, aN, aO, N, aP, aQ, aR, aS, b6 int32
	var b7, b8, b9, X, ca, aT, Y, Z, aa, cb, t, aU, cc, cd, ab, ac int32
	var aV, ad, ae, ce, cf, cg, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ch, ci, cj, ck, cl, cm, f, cn, co, cp int32
	var cq, aW, aX, cr int64
	g = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	b = l0
	h = l1
	ap = g
	aq = g
	ar = g
	as = g
	u = g
	at = g
	j = g
	v = g
f:
	bd = m.G1
	if bd == 2 {
		goto g
	}
	w = g
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	x = ap
	d = aq
	y = ar
	z = as
	i = at
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	B = d
	C = y
	R = u
	D = j
l:
	bs = m.G1
	aE = 0
	if base.B2i32(bs == aE)|base.B2i32(w == aE) != 0 {
		goto m
	}
n:
	r = B
	s = C
	k = R
	l = D
a:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	S = x
	n = r
	E = s
	o = z
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	F = S
	G = k
	H = l
	I = v
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	W = F
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	aO = G
v:
	N = W
	aP = n
	aQ = aO
	aR = H
	aS = I
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	Y = N
	Z = aP
	aa = o
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	ab = b
	ac = h
	aV = Y
	ad = E
	ae = aQ
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
b:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 40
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
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a3
	h = bc
	ap = a4
	aq = a5
	ar = a6
	as = a7
	u = a8
	at = a9
	j = ba
	v = bb
	goto f
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ao
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = an
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 40
	m.StepsLeft = c
	return 0
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	w = bj
	goto h
i:
	bl = m.G0
	au = bl - 16
	m.G0 = au
	av = h + 8
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = h + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	x = aw
	d = ax
	y = base.B2i32(bm-ax != 2)
	z = av
	i = au
	goto j
k:
	if y != 0 {
		r = d
		s = y
		k = u
		l = j
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bo = base.B2i32(ay != 95)
	if ay != 95 {
		r = d
		s = bo
		k = u
		l = j
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	bp = base.B2i32(p == 48)
	if p == 48 {
		r = d
		s = p
		k = bp
		l = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bq = base.B2i32(base.B2i32(uint32((p-48)&255) < 10) == 0)
	if base.B2i32(uint32((p-48)&255) < 10) == 0 {
		r = d
		s = bq
		k = O
		l = j
		goto a
	}
	az = 0
	A = d
	q = 2
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(q) < 8 {
		goto E
	}
	aA = 8
	cq = *(*int64)(unsafe.Add(a, uint32(A)))
	aW = cq ^ base.I64_extend_i32_u(az)*72340172838076673
	aX = -9187201950435737472
	if (72340172838076672-aW|aW)&aX == aX {
		A = A + aA
		q = q - aA
		goto D
	}
F:
	P = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = P + A
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if br == az {
		Q = aB
		goto H
	}
	aC = P + 1
	if q != aC {
		P = aC
		goto G
	}
I:
	Q = 0
H:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	if Q != 0 {
		goto J
	}
	aD = 2
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD
	cr = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = cr
	B = d - O
	C = b + 4
	R = O
	D = b + 276
	goto l
E:
	if q == 0 {
		goto I
	}
	goto F
J:
	aD = Q - d
	goto K
m:
	m.StepsLeft = c - 1
	Fn7582(m, C, D, B, 2, 213, i)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		af = b
		ag = h
		ah = x
		ai = B
		aj = C
		ak = z
		al = R
		am = D
		an = v
		ao = 0
		goto c
	}
	goto n
o:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = b + 32
	bw = *(*int32)(unsafe.Add(a, uint32(aG)))
	S = base.B2i32(aF != bw)
	n = bv
	E = aG
	o = aF
	goto p
q:
	if S != 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if by == n {
		aH = b + 40
		bz = *(*int32)(unsafe.Add(a, uint32(aH)))
		N = bz
		aP = aH
		aQ = k
		aR = l
		aS = v
		goto w
	}
L:
	F = b + 4
	G = b + 40
	H = b + 364
	I = n - o
	goto r
s:
	bB = m.G1
	if bB == 2 {
		goto M
	}
	K = F
	T = H
	U = o
	V = I
N:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto O
	}
	aI = 0
P:
	if base.B2i32(bK == 0)|base.B2i32(aI == 0) != 0 {
		goto Q
	}
	aK = K
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = 1
	b4 = m.G1
	if b4 == aM {
		af = b
		ag = h
		ah = F
		ai = n
		aj = E
		ak = o
		al = G
		am = H
		an = I
		ao = aM
		goto c
	}
	W = aL
	goto t
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bG
	T = bH
	U = bI
	V = bJ
	goto N
T:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aJ
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = V
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aL = 0
	goto d
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aI = bR
	goto P
Q:
	aJ = 0
	m.StepsLeft = c - 1
	bS = Fn7572(m, K, T, U, V, aJ)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto T
	}
	aK = bS
	goto R
S:
	aL = aK
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(G))) = W
	aN = b + 36
	*(*int32)(unsafe.Add(a, uint32(aN))) = n
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	aO = aN
	goto v
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(N) < uint32(b7) {
		goto U
	}
	X = 0
V:
	ca = *(*int32)(unsafe.Add(a, uint32(b+288)))
	aT = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	Y = base.B2i32(uint32(X) < uint32(aT))
	Z = aT
	aa = X
	goto y
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+N<<2)))
	X = b9
	goto V
z:
	if Y != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(aU) <= uint32(t) {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cc == 95 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ab = t - cd
	ac = aU - t
	aV = t
	ad = b + 4
	ae = b + 276
	goto A
B:
	m.StepsLeft = c - 1
	Fn7578(m, ad, ae, ab, ac, 210)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		af = ab
		ag = ac
		ah = aV
		ai = Z
		aj = ad
		ak = aa
		al = ae
		am = aR
		an = aS
		ao = 2
		goto c
	}
	goto b
C:
	m.G0 = i + 16
	m.StepsLeft = c
	return base.B2i32(uint32(Z) <= uint32(aa))
}
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, be, bf, k int32
	var c, y, U, t, V, W, u, bg, bh, bi, bj, bk, bl, bm, D, bn int32
	var bo, X, Y, bp, Z, l, v, bq, br, r, aa, ab, E, ac, ad, w int32
	var e, x, ae, z, bs, bt, F, af, ag, A, bu, ah, bv, bw, ai, s int32
	var bx, aj, G, B, ak, by, H, al, bz, am, I, an, bA, C, ao, ap int32
	var aq, J, ar, as, at, au, av, bB, bC, aw, ax, bD, ay, az, K, aA int32
	var n, f, aB, aC, aD, aE, aF, aG, aH, o, g, aI, bE, aJ, bF, p int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, d, aK, L, aL int32
	var h, aM, bS, aN, aO, bT, aP, bU, N, O, P, Q, bV, aQ, bW, bX int32
	var bY, bZ, b0, b1, b2, aR, b3, b4, b5, b6, b7, b8, b9, aS, ca, cb int32
	var R, cc, aT, aU, cd, ce, cf, cg, ch, ci, cj, ck, aV, cl, cm, cn int32
	var co, cp, aW, cq, cr, aX, aY, aZ, a0, a1, cs, ct, cu, cv, cw, cx int32
	var q, cy, cz, cA int32
	var a2, S, T, cB, cC, cD, cE, cF, cG int64
	_ = cd
	i = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	k = l0
	c = l1
	y = l2
	U = i
	t = i
	V = i
	W = i
	u = i
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	D = i
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	Z = U
	l = V
	v = W
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = i
	e = Z
	x = t
	ae = i
	z = u
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
p:
	bu = m.G1
	ah = 0
	if base.B2i32(bu == ah)|base.B2i32(D == ah) != 0 {
		goto q
	}
	ai = k
r:
	s = ai
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	ar = e
u:
	as = s
	at = ar
	au = x
	av = z
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	N = as
	O = at
	P = au
	Q = av
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(D == 1) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 32
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	k = a8
	c = a9
	y = ba
	U = bb
	t = bf
	V = bc
	W = bd
	u = be
	goto h
d:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a1
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aZ
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 32
	m.StepsLeft = b
	return
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = bm
	goto j
k:
	bo = m.G0
	X = bo - 16
	m.G0 = X
	Y = c + 12
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y
	l = X
	v = bp
	goto l
m:
	if v == 0 {
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if uint32(br) < uint32(int32(uint32(r)>>2)*3) {
		as = k
		at = r
		au = t
		av = u
		goto v
	}
	if r < 0 {
		N = k
		O = r
		P = t
		Q = u
		goto c
	}
	if 134217728 <= uint32(r) {
		N = k
		O = r
		P = t
		Q = u
		goto c
	}
	aa = 1
	ab = r << (uint(aa) % 32)
	E = ab
	ac = ab - aa
B:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ad
	e = E << 4
	x = ac
	ae = base.B2i32(ad == 0)
	z = E
	goto n
A:
	E = 16
	ac = 15
	goto B
o:
	if ae != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	F = *(*int32)(unsafe.Add(a, uint32(w+8)))
	af = bt - F
	ag = w + F
	A = (-12 - ag) & 7
	if uint32(af) < uint32(A) {
		goto e
	}
	if !(uint32(af-A) < uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(w+8))) = A + (e + F)
		s = A + (ag + 12)
		goto s
	}
e:
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn7533(m, k, e, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aX = k
		aY = e
		aZ = x
		a0 = z
		a1 = 0
		goto d
	}
	ai = bv
	goto r
t:
	if e != 0 {
		goto C
	}
D:
	if v == 0 {
		J = e
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aj == 0 {
		J = e
		goto f
	}
	G = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = v + G<<4
	ak = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ak != 0 {
		goto F
	}
	ap = B
G:
	aq = G + 1
	if aj != aq {
		G = aq
		goto E
	}
	J = ap
f:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = z
	*(*int32)(unsafe.Add(a, uint32(c+12))) = s
	ar = J
	goto u
C:
	base.MemoryFill(m, s, int32(0), e)
	goto D
F:
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a2 = *(*int64)(unsafe.Add(a, uint32(B)))
	H = x & base.I32_wrap_i64(a2)
	al = H<<4 + s
	bz = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bz != 0 {
		goto H
	}
	C = al
	ao = H
I:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(C))) = a2
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ak
	ap = ao
	goto G
H:
	am = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = x & (am + 1)
	an = I<<4 + s
	bA = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bA != 0 {
		am = I
		goto J
	}
	C = an
	ao = I
	goto I
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(bC+y<<3)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = S
	m.StepsLeft = b - 1
	T = Fn7943(m, base.I32_wrap_i64(S), base.I32_wrap_i64(int64(uint64(S)>>32)))
	a = m.M
	b = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = cB
	aw = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ay = bD - 1
	az = ay & base.I32_wrap_i64(T)
	K = ax + az<<4
	aA = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aA == 0 {
		h = K
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = 8
	aC = f - aB
	aD = 4
	aE = f - aD
	aF = 2
	aG = f - aF
	aH = aA
	o = K
	g = ax
	aI = az
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int64)(unsafe.Add(a, uint32(o)))
	if cC != T {
		d = g
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = bE + aH<<3
	bF = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	if bF != f {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	if base.B2i32(uint32(f) < 17) == 0 {
		goto L
	}
	if base.B2i32(uint32(f) < uint32(aB)) == 0 {
		goto M
	}
	if base.B2i32(uint32(f) < uint32(aD)) == 0 {
		goto N
	}
	if base.B2i32(uint32(f) < uint32(aF)) == 0 {
		goto O
	}
	if f != 1 {
		h = o
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ == bR {
		h = o
		goto b
	}
	d = g
a:
	aK = (aI + 1) & ay
	L = d + aK<<4
	aL = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aL != 0 {
		aH = aL
		o = L
		g = d
		aI = aK
		goto K
	}
	h = L
b:
	aM = h + 8
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bS == 0 {
		goto P
	}
Q:
	aP = h + 12
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bU + 1
	m.G0 = l + 16
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	bG = Fn7601(m, p, n, f)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		h = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = bH
	goto a
M:
	cD = *(*int64)(unsafe.Add(a, uint32(p)))
	cE = *(*int64)(unsafe.Add(a, uint32(n)))
	if cD != cE {
		d = g
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(p+aC)))
	cG = *(*int64)(unsafe.Add(a, uint32(n+aC)))
	if cF != cG {
		d = g
		goto a
	}
	h = o
	goto b
N:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bI != bJ {
		d = g
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p+aE)))
	bL = *(*int32)(unsafe.Add(a, uint32(n+aE)))
	if bK != bL {
		d = g
		goto a
	}
	h = o
	goto b
O:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if bM != bN {
		d = g
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(p+aG))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(n+aG))))
	if bO != bP {
		d = g
		goto a
	}
	h = o
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = y + aN
	aO = c + 16
	bT = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT + aN
	goto Q
x:
	aQ = 0
	bW = m.G1
	if bW == 2 {
		goto R
	}
	aR = aQ
S:
	b3 = m.G1
	if b3 == 2 {
		goto T
	}
	aS = aQ
U:
	ca = m.G1
	if ca == 0 {
		goto V
	}
	R = aR
W:
	cc = m.G1
	aT = 0
	if base.B2i32(cc == aT)|base.B2i32(aS == aT) != 0 {
		goto X
	}
Y:
	cf = m.G1
	if cf == 0 {
		goto Z
	}
aa:
	aW = 1
	cq = m.G1
	if cq == aW {
		aX = N
		aY = O
		aZ = P
		a0 = Q
		a1 = aW
		goto d
	}
	goto y
R:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aR = b2
	goto S
ab:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aV
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = R
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aV
	goto aa
T:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aS = b9
	goto U
V:
	cb = *(*int32)(unsafe.Add(a, _consts[76]))
	R = cb
	goto W
X:
	aU = 1
	m.StepsLeft = b - 1
	cd = Fn8174(m, 16965872, 33, aU, R)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aU {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, h, e, v, n, O, ad, P, ae, w, af, Q, x, aV int32
	var aW, aX, aY, aZ, a0, a1, l, a2, a3, ag, ah, y, i, z, a4, R int32
	var a5, S, A, T, j, a6, ai, B, C, aj, k, a7, ak, al, a8, a9 int32
	var U, ba, bb, am, bc, D, bd, an, be, bf, E, ao, ap, aq, ar, as int32
	var F, G, bg, at, au, H, f, bh, av, bi, bj, bk, I, bl, bm, aw int32
	var J, bn, ax, bo, bp, bq, br, V, K, L, bs, bt, ay, W, bu, N int32
	var az, aA, aB, X, Y, Z, aa, ab, ac, bv, bw, aC, aD, bx, by, bz int32
	var bA, bB, bC, bD, o, p, q, r, s, t, u, bE, bF, bG, bH, bI int32
	var bJ, d, bK, bL, bM int32
	var bN int64
	_, _ = by, bB
	g = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	h = l0
	e = l1
	v = l2
	n = l3
	O = l4
	ad = g
	P = g
	ae = g
	w = g
	af = g
	Q = g
	x = g
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	l = g
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	y = ad
	i = ae
	z = af
h:
	a4 = m.G1
	if a4 == 0 {
		goto i
	}
	A = y
	T = P
	j = Q
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	ai = T
	B = w
	C = x
l:
	aj = A
	k = ai
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	D = aj
o:
	bd = m.G1
	an = 0
	if base.B2i32(bd == an)|base.B2i32(l == an) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	ap = D
	aq = k
s:
	ar = ap
	as = aq
	F = B
	G = C
t:
	bg = m.G1
	if bg != 0 {
		goto u
	}
	at = 0
v:
	au = e
	H = ar
	f = at
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto x
	}
	I = au
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	J = I
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	K = J
	L = H
E:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
G:
	ay = K
	W = L
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	aA = ay
	aB = f
J:
	X = aA
	Y = W
	Z = aB
	aa = F
	ab = j
	ac = G
K:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto L
	}
	aC = base.B2i32(O == 0)
M:
	if aC != 0 {
		goto N
	}
	aD = 1
O:
	if aD != 0 {
		goto P
	}
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aJ
	e = aU
	v = aK
	n = aL
	O = aM
	ad = aN
	P = aO
	ae = aP
	w = aQ
	af = aR
	Q = aS
	x = aT
	goto d
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = u
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 48
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto f
g:
	a3 = m.G0
	ag = a3 - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h+240)))
	y = base.B2i32(ah == 0)
	i = ag
	z = ah
	goto h
i:
	if y != 0 {
		X = e
		Y = y
		Z = P
		aa = w
		ab = Q
		ac = x
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&8192 != 0 {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	S = a5
U:
	A = base.B2i32(S <= 0)
	T = R
	j = S
	goto j
T:
	S = int32(uint32(R)>>15) & 127
	goto U
k:
	if A != 0 {
		ar = A
		as = T
		F = w
		G = x
		goto t
	}
	ai = 0
	B = e + 12
	C = e + 20
	goto l
n:
	ak = -1
	al = *(*int32)(unsafe.Add(a, uint32(h+232)))
	if al == 0 {
		U = ak
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+216)))
	if uint32(a8) <= uint32(k) {
		U = ak
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(al+k<<2)))
	U = a9
b:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ba&32 != 0 {
		goto V
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	am = bb
W:
	bc = *(*int32)(unsafe.Add(a, uint32(am+U<<2)))
	D = bc
	goto o
V:
	am = B
	goto W
p:
	m.StepsLeft = b - 1
	Fn1426(m, v, k, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		o = e
		p = D
		q = k
		r = B
		s = j
		t = C
		u = 0
		goto a
	}
	goto q
r:
	E = k + 1
	ao = base.B2i32(j != E)
	if j != E {
		aj = ao
		k = E
		goto m
	}
	ap = ao
	aq = E
	goto s
u:
	at = as
	goto v
x:
	av = i + 8
	bi = *(*int32)(unsafe.Add(a, uint32(h+240)))
	if uint32(bi) <= uint32(f) {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+236)))
	bN = *(*int64)(unsafe.Add(a, uint32(bj+f<<3)))
	*(*int64)(unsafe.Add(a, uint32(av))) = bN
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = base.B2i32(bk == 0)
	goto y
X:
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	goto Y
z:
	if I != 0 {
		ay = I
		W = H
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = 1
	J = bm<<(uint(aw)%32) | aw
	goto A
B:
	m.StepsLeft = b - 1
	Fn1426(m, n, f, J)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bo = m.G1
	if bo == ax {
		o = J
		p = H
		q = f
		r = F
		s = j
		t = G
		u = ax
		goto a
	}
	goto C
D:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = 1
	K = f + V
	L = (bq+br)<<(uint(V)%32) | V
	goto E
F:
	m.StepsLeft = b - 1
	Fn1426(m, n, K, L)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = K
		p = L
		q = f
		r = F
		s = j
		t = G
		u = 2
		goto a
	}
	goto G
I:
	N = f + 1
	az = base.B2i32(z != N)
	if z != N {
		au = az
		H = W
		f = N
		goto w
	}
	aA = az
	aB = N
	goto J
L:
	aC = h
	goto M
N:
	aD = bv
	goto O
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 4) != 0 {
		goto ab
	}
ac:
	goto Q
Z:
	m.StepsLeft = b - 1
	by = Fn4430(m, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		t = ac
		u = 3
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	bB = Fn4430(m, n)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		t = ac
		u = 4
		goto a
	}
	goto ac
R:
	m.G0 = i + 16
	goto S
}
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, b, q int32
	var j, Q, R, S, T, aL, aM, aN, aO, aP, aQ, aR, B, aS, aT, aU int32
	var g, C, U, V, W, aV, r, D, k, s, X, Y, aW, Z, aa, aX int32
	var aY, aZ, a0, a1, l, a2, a3, a4, a5, a6, ab, ac, n, E, F, a7 int32
	var a8, a9, ba, bb, bc, bd, ad, be, bf, ae, af, o, G, bg, t, bh int32
	var ag, bi, bj, H, bk, bl, ah, I, bm, bn, bo, bp, bq, br, bs, p int32
	var bt, bu, bv, ai, bw, J, bx, u, by, aj, bz, bA, bB, bC, bD, v int32
	var bE, bF, bG, bH, K, L, N, ak, bI, bJ, bK, bL, bM, bN, bO, al int32
	var bP, bQ, h, O, w, x, bR, am, an, bS, bT, y, bU, ao, bV, ap int32
	var bW, bX, bY, bZ, b0, b1, z, b2, b3, b4, aq, ar, b5, as, i, b6 int32
	var at, b7, au, av, A, b8, aw, b9, P, ax, ay, ca, cb, cc, cd, ce int32
	var cf, f, cg, ch, ci int32
	d = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	b = l0
	q = l1
	j = l2
	Q = d
	R = d
	S = d
	T = d
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	B = d
i:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto j
	}
	aU = m.G0
	g = aU - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	V = 0
	W = j - base.B2i32(C != V)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = C
	D = U
	k = g
	s = aV
	X = base.B2i32(W == V)
k:
	if X != 0 {
		goto l
	}
	Y = 1
m:
	if Y != 0 {
		goto n
	}
	u = r
o:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
	as = u
q:
	i = as
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = aE
	q = aF
	j = aG
	Q = aH
	R = aK
	S = aI
	T = aJ
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ay
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	m.StepsLeft = c
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	B = aR
	goto i
j:
	r = Q
	D = R
	k = S
	s = T
	X = 0
	goto k
l:
	Y = aS
	goto m
n:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(B == Z) != 0 {
		goto t
	}
	J = r
u:
	bx = m.G1
	if bx == 0 {
		i = J
		goto r
	}
	u = J
	goto o
t:
	aa = 2
	aX = m.G1
	if aX == aa {
		goto v
	}
	ab = d
	ac = d
	n = aa
	E = s
	F = k
w:
	a7 = m.G1
	if a7 == 2 {
		goto x
	}
	ad = d
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	af = 0
	o = ab
	G = ac
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	t = G
C:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(ad == ag) != 0 {
		goto D
	}
	H = n
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	ah = t
G:
	I = ah
b:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		ax = r
		ay = 0
		goto a
	}
	J = ai
	goto u
v:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = a6
	ac = a5
	n = a4
	E = a2
	F = a3
	goto w
I:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	ai = 0
	goto c
x:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = bd
	goto y
z:
	bf = m.G0
	ae = bf - 16
	m.G0 = ae
	af = base.B2i32(0 <= n)
	o = ae
	G = -1
	goto A
B:
	if af != 0 {
		t = o + 12
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	I = G
	goto b
D:
	m.StepsLeft = c - 1
	bi = Fn8062(m, E, F, n, t)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto I
	}
	H = bi
	goto E
F:
	if H == 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
		ah = bl
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = H
	I = -1
	goto b
H:
	m.G0 = o + 16
	ai = I
	goto c
p:
	aj = 0
	bz = m.G1
	if bz == 2 {
		goto J
	}
	K = s
	L = D
	N = u
	ak = aj
K:
	bI = m.G1
	if bI == 2 {
		goto L
	}
	al = aj
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	O = L
	w = N
	x = ak
O:
	bR = m.G1
	am = 0
	if base.B2i32(bR == am)|base.B2i32(al == am) != 0 {
		goto P
	}
	y = w
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	b5 = m.G1
	if b5 == ar {
		ax = u
		ay = ar
		goto a
	}
	as = aq
	goto q
J:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = bE
	L = bF
	N = bG
	ak = bH
	goto K
S:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	aq = 0
	goto d
L:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	al = bO
	goto M
N:
	bQ = m.G0
	h = bQ - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	O = h + 8
	w = h + 4
	x = h
	goto O
P:
	an = 1
	m.StepsLeft = c - 1
	bS = Fn8062(m, K, O, an, w)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == an {
		goto S
	}
	y = bS
	goto Q
R:
	if y != 0 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ap = bV
U:
	m.G0 = x + 16
	aq = ap
	goto d
T:
	if y == 76 {
		goto V
	}
	ao = y
W:
	*(*int32)(unsafe.Add(a, _consts[50])) = ao
	ap = -1
	goto U
V:
	ao = 8
	goto W
s:
	at = 0
	if i <= at {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(i) <= uint32(av) {
		goto Y
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A + (i - av)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b8 != 0 {
		goto Z
	}
aa:
	P = j
e:
	m.G0 = k + 16
	m.StepsLeft = c
	return P
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto ab
	}
	au = 16
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 | au
	P = at
	goto e
ab:
	au = 32
	goto ac
Y:
	P = i
	goto e
Z:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + aw
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(q+j-aw))) = uint8(b9)
	goto aa
}
func Fn8165(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aY, aZ, a0, a1, a2, f, a3, a4, a5, a6, a7, z, V, u, g int32
	var h, a8, a9, ba, bb, bc, bd, be, e, bf, al, bg, A, B, bh, bi int32
	var C, bj, am, bk, bl, an, ao, v, bm, bn, D, bo, bp, E, bq, br int32
	var ap, bs, W, bt, aq, ar, X, bu, as, Y, F, bv, at, c, w, au int32
	var av, x, bw, aw, bx, G, y, by, bz, H, bA, ax, bB, bC, ay, bD int32
	var az, aA, aB, I, J, K, bE, bF, L, bG, aC, bH, aD, bI, N, O int32
	var P, Q, bJ, Z, aE, aF, aa, aG, aH, aI, bK, d, aJ, aK, ab, ac int32
	var bL, aL, bM, R, ad, bN, bO, S, bP, aM, bQ, bR, aN, bS, aO, ae int32
	var bT, aP, aQ, af, ag, ah, bU, bV, ai, bW, aR, bX, bY, aS, i, j int32
	var k, l, n, o, bZ, b0, b1, b2, b3, b4, p, b5, b6, b7 int32
	var b8, q, r, T, b9, aT, aU, aV, U, aW, aj, ak, ca, aX, s int64
	_ = ca
	t = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	z = l0
	V = t
	u = t
	g = t
	h = t
	q = 0
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	e = t
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	A = z
	B = V
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	C = A
l:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(e == am) != 0 {
		goto m
	}
	an = B
n:
	ao = C
	v = an
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	D = ao
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	E = D
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	W = E
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	aq = W | v
w:
	ar = W
	X = aq
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	Y = ar
	F = u
z:
	bv = m.G1
	if F != 0 {
		goto A
	}
	at = 1
B:
	if at != 0 {
		goto C
	}
	aF = Y
	aa = X
	aG = F
	aH = g
	aI = h
	aW = q
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	d = aF
	aJ = aa
	aK = aG
	ab = aH
	ac = aI
	aj = aW
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	R = aJ
	ad = aK
H:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	S = R
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aN = S
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	ae = aN
b:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	af = ae
	ag = ad
	ah = ab
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ai = af
	ak = aj
Q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
c:
	bY = m.G1
	if bY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = a3
	V = a7
	u = a4
	g = a5
	h = a6
	q = b8
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = o
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto h
i:
	if z != 0 {
		d = z
		aJ = V
		aK = u
		ab = g
		ac = h
		aj = q
		goto F
	}
	al = 0
	bg = *(*int32)(unsafe.Add(a, _consts[77]))
	A = base.B2i32(bg == al)
	B = al
	goto j
k:
	if A != 0 {
		ao = A
		v = B
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, _consts[77]))
	C = bi
	goto l
m:
	m.StepsLeft = b - 1
	bk = Fn8165(m, C)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = C
		j = B
		k = u
		l = g
		n = h
		s = q
		o = 0
		goto a
	}
	an = bk
	goto n
p:
	bn = *(*int32)(unsafe.Add(a, _consts[78]))
	D = base.B2i32(bn == 0)
	goto q
r:
	if D != 0 {
		ar = D
		X = v
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[78]))
	E = bp
	goto s
t:
	m.StepsLeft = b - 1
	br = Fn8165(m, E)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		i = E
		j = v
		k = u
		l = g
		n = h
		s = q
		o = ap
		goto a
	}
	W = br
	goto u
v:
	aq = v
	goto w
y:
	as = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = as
	F = base.B2i32(as == 0)
	goto z
A:
	at = bv
	goto B
C:
	c = Y
	w = X
	au = F
	av = g
	x = h
	r = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto U
	}
	G = au
	y = av
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	H = G
X:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
	ay = H
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	I = ay
	J = y
	K = x
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	L = I
	T = r
ad:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
	aT = T
af:
	aD = L
	aU = aT
ag:
	bI = m.G1
	if bI == 0 {
		goto ah
	}
ai:
	N = w
	O = aD
	P = J
	Q = K
	U = aU
d:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	aE = c
ak:
	aF = aE
	aa = N
	aG = O
	aH = P
	aI = Q
	aW = U
	goto D
U:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = base.B2i32(aw == bx)
	y = aw
	goto V
W:
	if G != 0 {
		N = w
		O = G
		P = y
		Q = x
		U = r
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = bz
	goto X
Y:
	ax = 0
	m.StepsLeft = b - 1
	bB = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, ax)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = c
		j = w
		k = H
		l = y
		n = x
		s = r
		o = 2
		goto a
	}
	ay = bB
	goto Z
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
		aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
		I = aA
		J = aB
		K = base.B2i32(aA == aB)
		goto ab
	}
	N = -1
	O = az
	P = y
	Q = x
	U = r
	goto d
ac:
	if K != 0 {
		aD = I
		aU = r
		goto ag
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = bF
	T = base.I64_extend_i32_s(I - J)
	goto ad
ae:
	aC = 1
	m.StepsLeft = b - 1
	b9 = m.T0[L].(func(*base.Module, int32, int64, int32) int64)(m, c, T, aC)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == aC {
		i = c
		j = w
		k = L
		l = J
		n = K
		s = T
		o = 3
		goto a
	}
	aT = b9
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aV
	goto ai
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z != 0 {
		c = Z
		w = N
		au = O
		av = P
		x = Q
		r = U
		goto T
	}
	aE = Z
	goto ak
E:
	m.StepsLeft = b
	return aa
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = base.B2i32(aL == bM)
	ad = aL
	goto H
I:
	if R != 0 {
		ae = R
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	S = bO
	goto J
K:
	aM = 0
	m.StepsLeft = b - 1
	bQ = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, aM)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = d
		j = S
		k = ad
		l = ab
		n = ac
		s = aj
		o = 4
		goto a
	}
	aN = bQ
	goto L
M:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aO != 0 {
		ae = aO
		goto b
	}
	m.StepsLeft = b
	return -1
N:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = base.B2i32(aP == aQ)
	ag = aP
	ah = aQ
	goto O
P:
	if af != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = bV
	ak = base.I64_extend_i32_s(ag - ah)
	goto Q
R:
	aR = 1
	m.StepsLeft = b - 1
	ca = m.T0[ai].(func(*base.Module, int32, int64, int32) int64)(m, d, ak, aR)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aR {
		i = d
		j = ai
		k = ag
		l = ah
		n = ac
		s = ak
		o = 5
		goto a
	}
	goto c
S:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aX
	m.StepsLeft = b
	return aS
}
