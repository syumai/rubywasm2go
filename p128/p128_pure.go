package p128

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p118"
	"unsafe"
)

func Fn160(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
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
func Fn162(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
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
func Fn164(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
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
func Fn166(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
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
func Fn187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ao, ap, aq, ar, as, s, at, au, av, aw, ax, c, d, B, U int32
	var e, ay, az, aA, aB, aC, aD, aE, f, aF, i, aG, C, D, t, aH int32
	var V, aI, W, aJ, aK, aL, X, E, aM, Y, Z, L, F, j, aN, G int32
	var N, O, aO, aa, aP, aQ, ab, aR, ac, aS, ad, aT, aU, P, ae, af int32
	var g, u, aV, aW, h, H, aX, aY, aZ, a0, I, a1, Q, ag, ah, ai int32
	var R, J, a2, aj, S, a3, a4, K, a5, a6, a7, k, v, w, x, y int32
	var a8, a9, ba, T, ak, al, am, an, bb, bc, bd, l, n, o, p, q int32
	var r, be, bf, bg, bh, bi, bj, z, bk, bl, bm int32
	A = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	d = l1
	B = A
	U = A
	e = A
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	f = A
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	D = B
	t = i
l:
	aH = m.G1
	if t != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	E = D
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	L = E
	F = t
	j = e
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	O = L
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	ab = O
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	g = ab
	u = F
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	H = d
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	I = H
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	ah = c
	ai = I
H:
	R = ah
	J = ai
d:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	aj = R
	S = J
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	K = aj
L:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	k = K
	v = S
	w = g
	x = u
	y = j
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	T = k
	ak = v
	al = w
	am = x
	an = y
S:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = at
	d = au
	B = av
	U = aw
	e = ax
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto h
i:
	i = U
	goto j
k:
	if i != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	if c&3 != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		k = c
		v = d
		w = C
		x = i
		y = e
		goto b
	}
	D = C
	t = base.B2i32(C&16415 != 16389)
	goto l
m:
	V = aH
	goto n
o:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(f == W) != 0 {
		goto W
	}
X:
	aK = m.G1
	if aK != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aL
Z:
	E = X
	goto p
W:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = c
		n = d
		o = D
		p = t
		q = e
		r = 0
		goto a
	}
	goto X
Y:
	X = D
	goto Z
q:
	if E&31 != 12 {
		T = c
		ak = d
		al = E
		am = t
		an = e
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	L = Z
	F = Z
	j = Y
	goto r
s:
	G = L
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25588736 {
		ab = G
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if N != 0 {
		G = N
		goto aa
	}
	O = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn5076(m, F, 25588736)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		l = c
		n = d
		o = O
		p = F
		q = j
		r = aa
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = c + 20
	if j&1 == 0 {
		goto ab
	}
	ad = ac
ac:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 != 12 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = aU & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27855536 {
		af = 6
		goto ae
	}
	ae = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ae != 0 {
		P = ae
		goto ad
	}
c:
	af = 0
ae:
	g = ad
	u = af
	goto z
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aS
	goto ac
A:
	if u == 0 {
		goto af
	}
	h = d
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = h
	if h == 0 {
		R = c
		J = h
		goto d
	}
	if h&3 != 0 {
		R = c
		J = h
		goto d
	}
	H = h
	goto B
af:
	if d != 6 {
		I = d
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aW
	goto ag
C:
	m.StepsLeft = b - 1
	Fn5606(m, c, H)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = c
		n = H
		o = g
		p = u
		q = j
		r = 2
		goto a
	}
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	m.StepsLeft = b
	return a0
G:
	Q = I & -3
	if Q != 0 {
		aj = Q
		S = I
		goto J
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ag
	ah = Q
	ai = ag
	goto H
I:
	m.StepsLeft = b
	return J
K:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a4
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25297491, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = K
		n = S
		o = g
		p = u
		q = j
		r = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5180(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		l = k
		n = v
		o = w
		p = x
		q = y
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn5077(m, T, 25258573)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = T
		n = ak
		o = al
		p = am
		q = an
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn606(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bM, bN, bO, bP, bQ, v, bR, bS, bT, bU, bV, d, aL, aM, w int32
	var x, bW, bX, bY, bZ, b0, b1, b2, e, b3, b4, aN, o, f, b5, b6 int32
	var aO, aP, ak, p, K, b7, L, al, am, b8, aQ, b9, ca, aR, cb, aS int32
	var an, cc, aT, N, aU, ao, O, g, cd, q, ce, cf, cg, ch, ci, y int32
	var cj, ck, cl, cm, cn, aV, aW, aX, ap, P, co, cp, cq, cr, cs, ct int32
	var cu, Q, cv, cw, aY, cx, cy, z, R, S, cz, aZ, cA, a0, cB, cC int32
	var aq, cD, T, cE, a1, U, cF, cG, a2, cH, A, cI, a3, a4, ar, as int32
	var cJ, cK, cL, a5, cM, a6, cN, at, au, av, aw, cO, cP, cQ, cR, cS int32
	var cT, B, cU, cV, cW, a7, a8, cX, h, cY, V, cZ, ax, c0, c1, c2 int32
	var c3, c4, C, c5, c6, c7, c8, D, c, a9, ba, c9, da, db, dc, dd int32
	var de, df, W, dg, dh, bb, di, X, r, dj, bc, bd, dk, dl, Y, dm int32
	var dn, E, do, dp, be, dq, Z, dr, bf, bg, bh, ds, dt, bi, bj, du int32
	var ay, dv, dw, az, aA, aB, dx, dy, dz, dA, dB, dC, F, dD, dE, dF int32
	var dG, dH, bk, aC, aa, dI, dJ, bl, ab, s, dK, aD, dL, dM, dN, dO int32
	var dP, ac, dQ, dR, dS, dT, ad, aE, bm, bn, dU, dV, dW, dX, dY, dZ int32
	var d0, bo, d1, d2, d3, aF, aG, d4, bp, d5, d6, bq, d7, d8, d9, ea int32
	var eb, ec, ed, ae, ee, ef, eg, br, eh, af, ei, ej, ek, bs, el, ag int32
	var em, en, eo, ep, eq, er, bt, es, et, ah, ai, eu, ev, ew, ex, ey int32
	var ez, eA, bu, eB, eC, eD, bv, eE, eF, eG, eH, eI, eJ, eK, bw, eL int32
	var eM, eN, eO, eP, bx, aH, by, bz, bA, bB, eQ, t, G, H, I, eR int32
	var eS, eT, bC, bD, bE, bF, eU, bG, eV, eW, eX, eY, eZ, e0, e1, bH int32
	var e2, e3, e4, e5, e6, e7, e8, bI, e9, fa, aI, fb, bJ, bK, fc, fd int32
	var fe, ff, fg, fh, fi, bL, fj, fk, fl, fm, fn, fo, fp, i, j, k int32
	var l, n, fq, fr, fs, ft, fu, fv, J, fw, fx, fy int32
	var fz, aJ, fA, fB, aj, fC, aK, fD int64
	u = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	d = l0
	aL = u
	aM = u
	w = u
	x = u
j:
	bW = m.G1
	if bW == 2 {
		goto k
	}
	e = u
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	o = aL
	f = aM
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	ak = o
	p = w
	K = x
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	am = ak
r:
	b8 = m.G1
	aQ = 0
	if base.B2i32(b8 == aQ)|base.B2i32(e == aQ) != 0 {
		goto s
	}
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	aR = am
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	ao = d
	O = aR
	g = K
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	h = p
z:
	cY = m.G1
	if cY != 0 {
		goto A
	}
	V = f + 8
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	aC = V
	aa = O
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
	bl = aa
H:
	ab = aC
	s = bl
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	af = ab
K:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	bs = af
M:
	el = m.G1
	if el != 0 {
		goto N
	}
	ag = f + 8
O:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	eP = m.G1
	if eP == 0 {
		goto R
	}
	by = ag
	bz = s
S:
	bA = by
	bB = bz
T:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	t = bA
	G = bB
	H = h
	I = g
c:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	eT = m.G1
	if eT == 0 {
		goto X
	}
	bC = t
	bD = G
	bE = H
	bF = I
Y:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	fp = m.G1
	if fp == 0 {
		goto ab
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
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bR
	aL = bV
	aM = bS
	w = bU
	x = bT
	goto j
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = n
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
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
	e = b2
	goto l
m:
	b4 = m.G0
	aN = b4 - 16
	m.G0 = aN
	o = base.B2i32(d == 0)
	f = aN
	goto n
o:
	if o != 0 {
		t = d
		G = o
		H = w
		I = x
		goto c
	}
	if d&3 != 0 {
		t = d
		G = o
		H = w
		I = x
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6&31 != 12 {
		t = d
		G = o
		H = w
		I = x
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = aO & -2
	ak = aP
	p = aP
	K = aO
	goto p
q:
	L = ak
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 25612324 {
		aR = L
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if al != 0 {
		L = al
		goto ac
	}
	am = al
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, p, 25612324)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = d
		j = am
		k = p
		l = K
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aS = d + 20
	an = K & 1
	if an != 0 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cc
ae:
	N = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = base.B2i32(N == 0)
	if N == 0 {
		bC = aU
		bD = an
		bE = p
		bF = N
		goto Y
	}
	ao = aU
	O = an
	g = N
	goto x
ad:
	aT = aS
	goto ae
y:
	q = 0
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aV = q
	aW = q
	aX = q
	ap = q
	P = q
ag:
	co = m.G1
	if co == 2 {
		goto ah
	}
	Q = q
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	z = aV
	R = aW
	S = aX
ak:
	cz = m.G1
	if R != 0 {
		goto al
	}
	aZ = 1
am:
	if aZ != 0 {
		goto an
	}
	T = z
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	U = R
aq:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(Q == 1) != 0 {
		goto ar
	}
	A = T
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
	ar = U
	as = P
au:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(Q == 2) != 0 {
		goto av
	}
	a5 = ap
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
ay:
	a6 = A
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = 1
	cX = m.G1
	if cX == a8 {
		i = ao
		j = O
		k = p
		l = g
		n = a8
		goto a
	}
	h = a7
	goto z
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aV = cj
	aW = cn
	aX = ck
	ap = cm
	P = cl
	goto ag
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ap
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	a7 = 0
	goto g
ah:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	Q = cu
	goto ai
aj:
	cw = m.G0
	aY = cw - 16
	m.G0 = aY
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cy = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	z = cx
	R = base.B2i32(cy == 0)
	S = aY
	goto ak
al:
	aZ = cz
	goto am
an:
	cA = m.G1
	a0 = 0
	if base.B2i32(cA == a0)|base.B2i32(Q == a0) != 0 {
		goto aB
	}
	aq = z
aC:
	cD = m.G1
	if cD == 0 {
		a6 = aq
		goto az
	}
	T = aq
	goto ao
aB:
	m.StepsLeft = b - 1
	cB = Fn5602(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		at = z
		au = R
		av = P
		aw = 0
		goto d
	}
	aq = cB
	goto aC
ap:
	m.StepsLeft = b - 1
	a1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a1
	U = a1
	goto aq
ar:
	m.StepsLeft = b - 1
	cG = Fn5601(m, U, T, 7, 24)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cH = m.G1
	if cH == a2 {
		at = T
		au = U
		av = P
		aw = a2
		goto d
	}
	A = cG
	goto as
at:
	a3 = A + 20
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = A + 12
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	ar = a3
	as = a4
	goto au
av:
	m.StepsLeft = b - 1
	cK = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		at = A
		au = ar
		av = as
		aw = 2
		goto d
	}
	a5 = cK
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5
	goto ay
aA:
	m.G0 = S + 16
	a7 = a6
	goto g
A:
	V = ao
	goto B
C:
	ax = 0
	c0 = m.G1
	if c0 == 2 {
		goto aD
	}
	D = V
	c = g
	a9 = ax
	ba = ax
	aJ = 0
aE:
	c9 = m.G1
	if c9 == 2 {
		goto aF
	}
	W = ax
aG:
	dg = m.G1
	if dg == 0 {
		goto aH
	}
	X = a9
	r = ba
aI:
	dj = m.G1
	bc = 0
	if base.B2i32(dj == bc)|base.B2i32(W == bc) != 0 {
		goto aJ
	}
	aj = aJ
aK:
	dl = m.G1
	if dl != 0 {
		goto aL
	}
	Y = base.B2i32(aj < 0)
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	E = Y
aO:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(W == 1) != 0 {
		goto aP
	}
	Z = r
aQ:
	dr = m.G1
	bf = 0
	if base.B2i32(dr == bf)&base.B2i32(bf <= Z) != 0 {
		bi = E
		bj = Z
		goto aR
	}
	bg = E
	bh = Z
aS:
	ds = m.G1
	if ds == 0 {
		goto aT
	}
	bi = bg
	bj = bh
aR:
	du = m.G1
	if du == 0 {
		goto aU
	}
aV:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(W == 2) != 0 {
		goto aW
	}
b:
	dG = m.G1
	if dG == 1 {
		i = V
		j = O
		k = h
		l = g
		n = 2
		goto a
	}
	goto D
aD:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 24
	c4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fz = *(*int64)(unsafe.Add(a, uint32(C)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = c5
	c = c8
	a9 = c6
	ba = c7
	aJ = fz
	goto aE
e:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aB
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	goto b
aF:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	W = df
	goto aG
aH:
	if c != 0 {
		bb = c + 44
		base.MemoryFill(m, bb, int32(0), int32(1024))
		di = *(*int32)(unsafe.Add(a, uint32(c)+4))
		X = di
		r = bb
		goto aI
	}
	m.StepsLeft = b - 1
	dh = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh))) = 28
	fA = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(D))) = fA
	goto b
aJ:
	bd = 0
	m.StepsLeft = b - 1
	fB = Fn12438(m, X, 0, bd)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		az = X
		aA = r
		aK = aJ
		aB = bd
		goto e
	}
	aj = fB
	goto aK
aL:
	Y = X
	goto aM
aN:
	if Y != 0 {
		bg = Y
		bh = r
		goto aS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = dn
	goto aO
aP:
	m.StepsLeft = b - 1
	dp = Fn12441(m, E, r, 1024)
	a = m.M
	b = m.StepsLeft
	be = 1
	dq = m.G1
	if dq == be {
		az = E
		aA = r
		aK = aj
		aB = be
		goto e
	}
	Z = dp
	goto aQ
aT:
	fC = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(D))) = fC
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dt | 2
	goto b
aU:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn248(m, D, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		az = bi
		aA = bj
		aK = aj
		aB = 2
		goto e
	}
	goto b
E:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = bk
	aa = base.B2i32(bk == 0)
	goto F
G:
	if aa != 0 {
		bA = aC
		bB = aa
		goto T
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = dJ
	goto H
J:
	aD = 0
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	ad = ab
	aE = s
	bm = aD
	bn = aD
aY:
	dU = m.G1
	if dU == 2 {
		goto aZ
	}
	bo = aD
a0:
	d1 = m.G1
	if d1 == 0 {
		goto a1
	}
	aF = bm
	aG = bn
a2:
	d4 = m.G1
	bp = 0
	if base.B2i32(d4 == bp)|base.B2i32(bo == bp) != 0 {
		goto a3
	}
	bq = ad
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		i = ab
		j = s
		k = h
		l = g
		n = 3
		goto a
	}
	af = br
	goto K
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dQ
	aE = dR
	bm = dT
	bn = dS
	goto aY
a6:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	br = 0
	goto h
aZ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bo = d0
	goto a0
a1:
	d2 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	d3 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aF = d2
	aG = d3
	goto a2
a3:
	m.StepsLeft = b - 1
	d5 = Fn9473(m, aF, ad, aE, aG)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a6
	}
	bq = d5
	goto a4
a5:
	br = bq
	goto h
L:
	m.StepsLeft = b - 1
	ej = Fn3984(m, h, af)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = af
		j = s
		k = h
		l = g
		n = 4
		goto a
	}
	bs = ej
	goto M
N:
	ag = bs
	goto O
P:
	en = m.G1
	if en == 2 {
		goto a7
	}
	ah = ag
	ai = g
a8:
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	bu = 0
ba:
	eB = m.G1
	if eB|ai == 0 {
		goto bb
	}
	eD = m.G1
	bv = 0
	if base.B2i32(eD == bv)|base.B2i32(bu == bv) != 0 {
		goto bc
	}
f:
	eO = m.G1
	if eO == 1 {
		i = ag
		j = s
		k = h
		l = g
		n = 5
		goto a
	}
	goto Q
a7:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	et = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ah = es
	ai = et
	goto a8
bd:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ah
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ai
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	goto f
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bu = eA
	goto ba
bb:
	m.StepsLeft = b - 1
	eC = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eC))) = 28
	fD = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fD
	goto f
bc:
	m.StepsLeft = b - 1
	Fn248(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bd
	}
	goto f
R:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aH != 0 {
		ab = aH
		s = bx
		goto I
	}
	by = aH
	bz = bx
	goto S
U:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
V:
	m.StepsLeft = b - 1
	Fn5077(m, t, 25237804)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		i = t
		j = G
		k = H
		l = I
		n = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bG = 0
	eV = m.G1
	if eV == 2 {
		goto be
	}
	bH = bG
bf:
	e2 = m.G1
	if e2 == 2 {
		goto bg
	}
	bI = bG
bh:
	e9 = m.G1
	if e9 == 0 {
		goto bi
	}
	aI = bH
bj:
	fb = m.G1
	bJ = 0
	if base.B2i32(fb == bJ)|base.B2i32(bI == bJ) != 0 {
		goto bk
	}
bl:
	fd = m.G1
	if fd == 0 {
		goto bm
	}
bn:
	fo = m.G1
	if fo == 1 {
		i = bC
		j = bD
		k = bE
		l = bF
		n = 7
		goto a
	}
	goto aa
be:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bH = e1
	goto bf
bo:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bK
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + bL
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = aI
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bL
	goto bn
bg:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bI = e8
	goto bh
bi:
	fa = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = fa
	goto bj
bk:
	bK = 0
	m.StepsLeft = b - 1
	Fn5036(m, aI, 25269732, bK)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bo
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, E, aC, u, aD int32
	var v, bK, bL, bM, bN, bO, bP, bQ, f, bR, bS, aE, d, i, bT, F int32
	var bU, aF, aG, aH, bV, bW, w, bX, aI, x, aJ, aK, bY, G, H, I int32
	var g, ac, bZ, J, b0, b1, b2, b3, b4, K, b5, b6, b7, b8, L, ad int32
	var aL, aM, b9, ca, cb, cc, cd, ce, cf, aN, cg, ch, ci, ae, af, cj int32
	var aO, ck, cl, aP, cm, cn, co, cp, cq, cr, cs, N, ct, cu, cv, aQ int32
	var aR, cw, y, cx, aS, cy, cz, aT, cA, cB, cC, aU, c, ag, O, cD int32
	var ah, cE, cF, cG, cH, cI, j, cJ, cK, cL, cM, cN, cO, h, P, ai int32
	var Q, aV, aW, cP, cQ, cR, cS, cT, cU, cV, aX, cW, cX, aY, R, e int32
	var cY, aZ, a0, cZ, a1, aj, ak, al, c0, a2, c1, c2, am, c3, c4, c5 int32
	var an, c6, c7, c8, c9, da, db, dc, k, dd, de, df, a3, dg, a4, dh int32
	var di, S, dj, T, dk, a5, U, dl, ao, l, a6, a7, a8, a9, ap, ba int32
	var bb, bc, aq, bd, be, dm, z, ar, dn, do, A, B, dp, bf, dq, dr int32
	var ds, dt, V, du, W, dv, bg, X, dw, as, n, bh, bi, bj, bk, at int32
	var bl, bm, bn, au, bo, bp, dx, C, bq, Y, Z, dy, dz, dA, br, dB int32
	var dC, av, bs, bt, bu, dD, bv, dE, dF, dG, dH, dI, aw, dJ, dK, dL int32
	var aa, ax, ay, dM, dN, dO, dP, dQ, dR, dS, az, dT, bw, dU, dV, aA int32
	var dW, bx, dX, dY, by, bz, dZ, d0, d1, d2, d3, d4, aB, d5, d6, d7 int32
	var d8, d9, o, p, q, r, s, ea, eb, ec, ed, ee, ef, D, eg, eh int32
	var ei int32
	ab = 0
	bA = m.G1
	if bA == 2 {
		goto k
	}
	E = l0
	aC = l1
	u = l2
	aD = ab
	v = ab
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	f = ab
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	d = aC
	i = aD
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	F = E
r:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(f == aF) != 0 {
		goto s
	}
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	I = F
	g = u
	ac = i
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	y = I
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	c = y
	ag = ac
	O = v
z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	a4 = ag
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	A = a4
	B = O
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	Y = c
	Z = g
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	br = Y
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	av = br
	bs = Z
	bt = A
	bu = B
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = bF
	aC = bJ
	u = bG
	aD = bH
	v = bI
	goto l
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = s
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	m.StepsLeft = b
	return 0
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	f = bQ
	goto n
o:
	bS = m.G0
	aE = bS - 32
	m.G0 = aE
	d = aE
	i = base.B2i32(2 <= uint32(E))
	goto p
q:
	if i != 0 {
		av = E
		bs = u
		bt = i
		bu = v
		goto L
	}
	F = d + 24
	goto r
s:
	aG = 0
	aH = 1
	m.StepsLeft = b - 1
	Fn626(m, F, u, aG, aH)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aH {
		o = F
		p = u
		q = i
		r = v
		s = aG
		goto a
	}
	goto t
u:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bX
	if w == 0 {
		goto P
	}
	aI = 82
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	switch x {
	case 0, 3:
		G = aI
		H = x
		goto f
	case 1, 2:
		aK = x
		goto Q
	default:
	}
	aJ = base.B2i32(x == 65533)
	if x == 65533 {
		G = aI
		H = aJ
		goto f
	}
	aK = aJ
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = bY*9 + 75
	H = aK
f:
	I = G
	g = w
	ac = H
	goto v
P:
	G = 74
	H = i
	goto f
w:
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	L = J
	ad = I
	aL = J
	aM = J
S:
	b9 = m.G1
	if b9 == 2 {
		goto T
	}
	aN = J
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	ae = aL
	af = aM
W:
	cj = m.G1
	aO = 0
	if base.B2i32(cj == aO)|base.B2i32(aN == aO) != 0 {
		goto X
	}
	aP = L
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = 1
	cw = m.G1
	if cw == aR {
		o = I
		p = g
		q = ac
		r = v
		s = aR
		goto a
	}
	y = aQ
	goto x
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = b5
	ad = b6
	aL = b8
	aM = b7
	goto S
aa:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aQ = 0
	goto g
T:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aN = cf
	goto U
V:
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	ci = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	ae = ch
	af = ci
	goto W
X:
	m.StepsLeft = b - 1
	ck = Fn9473(m, ae, L, ad, af)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aa
	}
	aP = ck
	goto Y
Z:
	aQ = aP
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	aS = y + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if cy&32 != 0 {
		goto ab
	}
	aT = aS
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = cC * 9
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	c = aT
	ag = aU
	O = cB
	goto z
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cz
	goto ac
A:
	ah = 0
	cE = m.G1
	if cE == 2 {
		goto ad
	}
	h = c
	P = O
	ai = 25333538
	Q = d
	aV = ah
	aW = ah
ae:
	cP = m.G1
	if cP == 2 {
		goto af
	}
	aX = ah
ag:
	cW = m.G1
	if cW == 0 {
		goto ah
	}
	R = aV
	e = aW
ai:
	cY = m.G1
	if cY == 0 {
		goto aj
	}
	ak = P
	al = R
ak:
	c0 = m.G1
	a2 = 0
	if base.B2i32(c0 == a2)|base.B2i32(aX == a2) != 0 {
		goto al
	}
	am = al
am:
	c3 = m.G1
	if c3 == 0 {
		goto an
	}
ao:
	an = am
h:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		o = c
		p = g
		q = ag
		r = O
		s = 2
		goto a
	}
	a4 = a3
	goto B
ad:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 24
	cI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = cJ
	P = cK
	ai = cL
	Q = cM
	aV = cO
	aW = cN
	goto ae
aq:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = al
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 24
	a3 = 0
	goto i
af:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aX = cV
	goto ag
ah:
	cX = m.G0
	aY = cX - 32
	m.G0 = aY
	R = base.B2i32(h == 0)
	e = aY
	goto ai
aj:
	if R == 0 {
		goto ar
	}
	a0 = R
as:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	cZ = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4427
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a1
	if h != 0 {
		goto at
	}
	aj = a1
au:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	ak = e + 4
	al = a0
	goto ak
ar:
	aZ = -1
	if P <= 0 {
		an = aZ
		goto h
	}
	a0 = aZ
	goto as
at:
	aj = P - 1
	goto au
al:
	m.StepsLeft = b - 1
	c1 = Fn9360(m, ak, ai, Q)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aq
	}
	am = c1
	goto am
an:
	if h == 0 {
		an = am
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(c5)
	goto ao
ap:
	m.G0 = e + 32
	a3 = an
	goto i
C:
	if c&3 == 0 {
		l = c
		goto b
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if di == 0 {
		goto av
	}
	S = c + 1
	if S&3 == 0 {
		l = S
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dj == 0 {
		z = S
		goto c
	}
	T = c + 2
	if T&3 == 0 {
		l = T
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dk == 0 {
		z = T
		goto c
	}
	a5 = 3
	U = c + a5
	if U&a5 == 0 {
		l = U
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dl == 0 {
		z = U
		goto c
	}
	ao = c + 4
	if ao&3 != 0 {
		z = ao
		goto c
	}
	l = ao
b:
	a6 = l - 5
	a7 = l - 4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 4
	a9 = a6 + a8
	ap = a7 + a8
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	bb = -2139062144
	if (16843008-ba|ba)&bb == bb {
		a6 = a9
		a7 = ap
		goto aw
	}
	bc = a9
	aq = ap
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 1
	be = bc + bd
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dm != 0 {
		bc = be
		aq = aq + bd
		goto ax
	}
	z = be
c:
	ar = z - c
ay:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	A = do - ar
	B = ar + c
	goto D
av:
	ar = 0
	goto ay
E:
	bf = 0
	m.StepsLeft = b - 1
	Fn723(m, g, B, A, bf, bf)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		o = c
		p = g
		q = A
		r = B
		s = 3
		goto a
	}
	goto F
G:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c&3 == 0 {
		n = c
		goto d
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dt == 0 {
		goto az
	}
	V = c + 1
	if V&3 == 0 {
		n = V
		goto d
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if du == 0 {
		C = V
		goto e
	}
	W = c + 2
	if W&3 == 0 {
		n = W
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dv == 0 {
		C = W
		goto e
	}
	bg = 3
	X = c + bg
	if X&bg == 0 {
		n = X
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dw == 0 {
		C = X
		goto e
	}
	as = c + 4
	if as&3 != 0 {
		C = as
		goto e
	}
	n = as
d:
	bh = n - 5
	bi = n - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	at = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = at
		goto aA
	}
	bn = bk
	au = at
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dx != 0 {
		bn = bp
		au = au + bo
		goto aB
	}
	C = bp
e:
	bq = C - c
aC:
	Y = bq
	Z = ds
	goto H
az:
	bq = 0
	goto aC
I:
	m.StepsLeft = b - 1
	dz = Fn9476(m, Z, Y)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = Y
		p = Z
		q = A
		r = B
		s = 4
		goto a
	}
	br = dz
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	dC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.G0 = d + 32
	m.StepsLeft = b
	return dC
M:
	bv = 0
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	aa = av
	ax = bv
	ay = 1
aE:
	dM = m.G1
	if dM == 2 {
		goto aF
	}
	az = bv
aG:
	dT = m.G1
	bw = 0
	if base.B2i32(dT == bw)|base.B2i32(az == bw) != 0 {
		goto aH
	}
	aA = aa
aI:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(az == 1) != 0 {
		goto aJ
	}
aK:
	dY = m.G1
	if dY == 0 {
		goto aL
	}
aM:
	d8 = m.G1
	if d8 == 1 {
		o = av
		p = bs
		q = bt
		r = bu
		s = 5
		goto a
	}
	goto N
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	dK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aa = dJ
	ax = dK
	ay = dL
	goto aE
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bz
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = by
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto aM
aF:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	az = dS
	goto aG
aH:
	m.StepsLeft = b - 1
	dU = Fn10800(m, aa, ax, ay)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		by = aa
		bz = 0
		goto j
	}
	aA = dU
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5210(m, aA)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dX = m.G1
	if dX == bx {
		by = aA
		bz = bx
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, T, x, y, z int32
	var g, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, n, c, o, aX, U int32
	var A, aY, aZ, a0, a1, a2, V, a3, a4, p, W, a5, a6, a7, a8, a9 int32
	var ba, bb, X, bc, Y, e, Z, bd, be, bf, aa, bg, bh, B, bi, ab int32
	var bj, bk, bl, bm, bn, bo, bp, ac, bq, br, bs, ad, bt, ae, bu, C int32
	var af, bv, bw, ag, ah, d, q, h, bx, r, by, s, bz, bA, bB, bC int32
	var bD, t, bE, bF, bG, bH, u, D, ai, aj, bI, bJ, bK, bL, bM, bN int32
	var bO, ak, bP, bQ, bR, E, F, bS, al, bT, bU, am, bV, bW, bX, bY int32
	var bZ, b0, b1, v, b2, b3, b4, an, ao, b5, i, b6, ap, b7, b8, G int32
	var aq, ar, H, I, w, as, at, au, av, b9, J, ca, aw, cb, ax, cc int32
	var ay, az, K, aA, aB, cd, ce, aC, aD, cf, cg, L, ch, ci, cj, N int32
	var O, P, Q, R, S, ck, cl, cm, cn, co, cp, j, cq, cr, cs int32
	k = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	T = l0
	x = l1
	y = k
	z = k
	g = k
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	l = k
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	c = T
	o = x
k:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(l == U) != 0 {
		goto l
	}
	ae = o
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	d = ae
	q = y
	h = z
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	r = q
q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	i = g
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	aC = r
	aD = i
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	L = c
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = aJ
	x = aN
	y = aK
	z = aL
	g = aM
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = S
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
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
	l = aU
	goto i
j:
	aW = m.G0
	n = aW - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	c = n
	o = n + 12
	goto k
l:
	A = 0
	aY = m.G1
	if aY == 2 {
		goto A
	}
	p = o
	W = A
B:
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	X = A
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	e = W
	Z = A
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
H:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(X == aa) != 0 {
		goto I
	}
	B = e
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
L:
	ab = B
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		N = c
		O = o
		P = y
		Q = z
		R = g
		S = 0
		goto a
	}
	ae = ad
	goto m
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = a3
	W = a4
	goto B
O:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	ad = 0
	goto b
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = bb
	goto D
E:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Y
	Z = base.B2i32(Y == 0)
	goto F
G:
	if Z != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be&31 == 5 {
		ab = e
		goto M
	}
c:
	goto H
I:
	m.StepsLeft = b - 1
	bg = Fn7622(m, e, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto O
	}
	B = bg
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto L
N:
	ad = ab
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = C + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bv&32 != 0 {
		goto P
	}
	ag = af
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = ah
	q = base.B2i32(1073741824 <= uint32(ah))
	h = ag
	goto o
P:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bw
	goto Q
p:
	if q != 0 {
		aC = q
		aD = g
		goto u
	}
	r = d << 1
	goto q
r:
	s = 0
	bz = m.G1
	if bz == 2 {
		goto R
	}
	u = s
	D = r
	ai = s
	aj = s
S:
	bI = m.G1
	if bI == 2 {
		goto T
	}
	ak = s
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	E = ai
	F = aj
W:
	bS = m.G1
	al = 0
	if base.B2i32(bS == al)|base.B2i32(ak == al) != 0 {
		goto X
	}
	am = u
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	b5 = m.G1
	if b5 == ao {
		N = c
		O = d
		P = r
		Q = h
		R = g
		S = ao
		goto a
	}
	i = an
	goto s
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bE
	D = bF
	ai = bH
	aj = bG
	goto S
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	an = 0
	goto d
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto U
V:
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	bR = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	E = bQ
	F = bR
	goto W
X:
	m.StepsLeft = b - 1
	bT = Fn9473(m, E, u, D, F)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	am = bT
	goto Y
Z:
	an = am
	goto d
t:
	ap = i + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b7&32 != 0 {
		goto ab
	}
	G = ap
ac:
	if d == 0 {
		goto e
	}
	aq = 0
	if d != 1 {
		goto ad
	}
	K = aq
ae:
	aA = G + K<<1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K+h))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>4))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ce)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return i
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = b8
	goto ac
ad:
	ar = 1
	H = aq
	I = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = G + I
	as = 1
	at = H + h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = 15
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au&av)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(w+as))) = uint8(b9)
	J = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(J)%32)))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ca)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aw&av)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(cb)
	ax = 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(J)%32)))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(w+ax))) = uint8(cc)
	ay = H + ax
	az = I + J
	if d<<(uint(ar)%32)&2147483644 != az {
		H = ay
		I = az
		goto af
	}
	if d&ar == 0 {
		goto e
	}
	K = ay
	goto ae
v:
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	L = cg
	goto w
x:
	m.StepsLeft = b - 1
	Fn5036(m, L, 25248527, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		N = L
		O = d
		P = aC
		Q = h
		R = aD
		S = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aY, aZ, a0, a1, a2, q, a3, a4, a5, a6, a7, a8, a9, t, r int32
	var x, G, am, H, I, ba, bb, bc, bd, be, bf, bg, e, bh, bi, an int32
	var h, bj, ao, bk, bl, c, bm, ap, J, f, bn, bo, aq, K, g, bp int32
	var bq, ar, br, d, bs, i, bt, L, N, bu, bv, bw, z, bx, as, O int32
	var by, at, bz, bA, bB, bC, bD, bE, bF, A, bG, bH, bI, bJ, bK, bL int32
	var bM, P, bN, au, bO, bP, Q, bQ, av, bR, bS, aw, ax, bT, bU, bV int32
	var bW, bX, ay, bY, bZ, b0, b1, b2, b3, b4, y, b5, b6, b7, R, b8 int32
	var az, S, b9, B, ca, T, cb, cc, cd, ce, cf, u, cg, ch, ci, cj int32
	var ck, cl, U, V, W, C, aA, aB, cm, cn, co, cp, cq, cr, cs, aC int32
	var ct, cu, X, aD, Y, Z, cv, aE, cw, cx, aF, cy, cz, cA, cB, cC int32
	var cD, cE, v, cF, cG, cH, aG, cI, aH, aI, aa, cJ, D, ab, ac, ad int32
	var cK, aJ, cL, cM, cN, cO, cP, ae, cQ, cR, cS, E, af, ag, cT, cU int32
	var cV, cW, cX, cY, cZ, ah, c0, aK, c1, c2, ai, c3, aL, c4, c5, aM int32
	var aN, c6, c7, c8, c9, da, db, aj, dc, dd, de, df, dg, aO, aP, aQ int32
	var aR, dh, aS, di, dj, dk, dl, dm, dn, do, F, dp, dq, dr, ds, dt int32
	var du, dv, ak, dw, aT, dx, dy, al, dz, aU, dA, dB, aV, aW, dC, dD int32
	var dE, dF, dG, aX, dH, dI, dJ, dK, dL, dM, dN, j, k, l, n, o int32
	var p, dO, dP, dQ, dR, dS, dT, s, dU, dV, dW int32
	w = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	t = l0
	r = l1
	x = l2
	G = w
	am = w
	H = w
	I = w
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	e = w
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	h = am
l:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(e == ao) != 0 {
		goto m
	}
	c = G
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	J = H
	f = I
p:
	bn = m.G1
	if bn|f == 0 {
		goto q
	}
	K = t
	g = J
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	d = K
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	i = r
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	N = d
x:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	z = N
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	O = z
B:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	y = O
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	R = c
G:
	b8 = m.G1
	if b8 == 0 {
		aI = y
		aa = R
		goto H
	}
	az = y
	S = R
I:
	b9 = m.G1
	if b9 != 0 {
		goto J
	}
	B = h + 8
K:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aH = S
M:
	aI = B
	aa = aH
H:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
	D = aI
	ab = i
	ac = aa
	ad = g
O:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	dg = m.G1
	if dg == 0 {
		goto R
	}
	aO = D
	aP = ab
	aQ = ac
	aR = ad
S:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	t = a3
	r = a9
	x = a4
	G = a6
	am = a5
	H = a7
	I = a8
	goto h
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = p
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = o
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 28
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto j
k:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	h = an
	goto l
m:
	m.StepsLeft = b - 1
	bk = Fn6284(m, x)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = t
		k = r
		l = G
		n = H
		o = I
		p = 0
		goto a
	}
	c = bk
	goto n
o:
	ap = 0
	J = ap
	f = base.B2i32(t <= ap)
	goto p
q:
	if t != 1 {
		D = t
		ab = r
		ac = c
		ad = J
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = bo & -3
	K = aq
	g = base.B2i32(aq == 0)
	goto r
s:
	m.StepsLeft = b - 1
	bq = Fn12418(m, c, 3, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	br = m.G1
	if br == ar {
		j = K
		k = r
		l = c
		n = g
		o = f
		p = ar
		goto a
	}
	d = bq
	goto t
u:
	if d == -1 {
		aO = d
		aP = r
		aQ = c
		aR = g
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	i = d & 4
	goto v
w:
	if g == 0 {
		goto W
	}
	if i == 0 {
		y = d
		goto b
	}
	L = d & -5
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	N = L
	goto x
W:
	if i != 0 {
		y = d
		goto b
	}
	L = d | 4
	goto X
y:
	m.StepsLeft = b - 1
	bv = Fn12418(m, c, 4, h)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = N
		k = i
		l = c
		n = g
		o = f
		p = 2
		goto a
	}
	z = bv
	goto z
A:
	as = base.B2i32(z != -1)
	if z != -1 {
		az = as
		S = c
		goto I
	}
	O = as
	goto B
C:
	at = 0
	bz = m.G1
	if bz == 2 {
		goto Y
	}
	A = at
Z:
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	P = at
ab:
	bN = m.G1
	au = 0
	if base.B2i32(bN == au)|base.B2i32(P == au) != 0 {
		goto ac
	}
	Q = A
ad:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(P == 1) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
ah:
	b3 = m.G1
	if b3 == 1 {
		j = O
		k = i
		l = c
		n = g
		o = f
		p = 3
		goto a
	}
	goto D
Y:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	A = bF
	goto Z
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ax
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ay
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ay
	goto ah
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	P = bM
	goto ab
ac:
	m.StepsLeft = b - 1
	bO = Fn5168(m, A)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		aw = A
		ax = 0
		goto c
	}
	Q = bO
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5210(m, Q)
	a = m.M
	b = m.StepsLeft
	av = 1
	bR = m.G1
	if bR == av {
		aw = Q
		ax = av
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	b6 = Fn11033(m, x)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = y
		k = i
		l = c
		n = g
		o = f
		p = 4
		goto a
	}
	R = b6
	goto G
J:
	B = az
	goto K
L:
	T = 0
	cb = m.G1
	if cb == 2 {
		goto ai
	}
	U = 453
	V = x
	W = 701
	C = B
	aA = T
	aB = T
aj:
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	aC = T
al:
	ct = m.G1
	if ct == 0 {
		goto am
	}
	Y = aA
	Z = aB
an:
	cv = m.G1
	aE = 0
	if base.B2i32(cv == aE)|base.B2i32(aC == aE) != 0 {
		goto ao
	}
	aF = C
ap:
	cy = m.G1
	if cy == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		j = B
		k = i
		l = S
		n = g
		o = f
		p = 5
		goto a
	}
	aH = aG
	goto M
ai:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+20))
	U = cg
	V = ch
	W = ci
	C = cj
	aA = cl
	aB = ck
	goto aj
ar:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	aG = 0
	goto d
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aC = cs
	goto al
am:
	cu = m.G0
	X = cu - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	Y = aD
	Z = X
	goto an
ao:
	m.StepsLeft = b - 1
	cw = Fn5253(m, Y, U, V, W, C)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ar
	}
	aF = cw
	goto ap
aq:
	m.G0 = Z + 16
	aG = aF
	goto d
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
P:
	aJ = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	E = D
	af = aJ
	ag = 1
at:
	cT = m.G1
	if cT == 2 {
		goto au
	}
	ah = aJ
av:
	c0 = m.G1
	aK = 0
	if base.B2i32(c0 == aK)|base.B2i32(ah == aK) != 0 {
		goto aw
	}
	ai = E
ax:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ah == 1) != 0 {
		goto ay
	}
az:
	c5 = m.G1
	if c5 == 0 {
		goto aA
	}
aB:
	df = m.G1
	if df == 1 {
		j = D
		k = ab
		l = ac
		n = ad
		o = f
		p = 6
		goto a
	}
	goto Q
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	E = cQ
	af = cR
	ag = cS
	goto at
e:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aN
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	goto aB
au:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ah = cZ
	goto av
aw:
	m.StepsLeft = b - 1
	c1 = Fn10800(m, E, af, ag)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aM = E
		aN = 0
		goto e
	}
	ai = c1
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5210(m, ai)
	a = m.M
	b = m.StepsLeft
	aL = 1
	c4 = m.G1
	if c4 == aL {
		aM = ai
		aN = aL
		goto e
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aS = 0
	di = m.G1
	if di == 2 {
		goto aC
	}
	F = aS
aD:
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	ak = aS
aF:
	dw = m.G1
	aT = 0
	if base.B2i32(dw == aT)|base.B2i32(ak == aT) != 0 {
		goto aG
	}
	al = F
aH:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ak == 1) != 0 {
		goto aI
	}
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
aL:
	dM = m.G1
	if dM == 1 {
		j = aO
		k = aP
		l = aQ
		n = aR
		o = f
		p = 7
		goto a
	}
	goto U
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	F = do
	goto aD
f:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aW
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + aX
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aV
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + aX
	goto aL
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ak = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dx = Fn5168(m, F)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		aV = F
		aW = 0
		goto f
	}
	al = dx
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5210(m, al)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dA = m.G1
	if dA == aU {
		aV = al
		aW = aU
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bp, bq, br, bs, bt, p, bu, bv, bw, bx, by, R, c, f, ax int32
	var ay, bz, bA, bB, bC, bD, bE, bF, g, bG, bH, i, az, bI, aA, w int32
	var d, S, bJ, aB, aC, bK, bL, bM, bN, bO, x, bP, bQ, bR, bS, T int32
	var U, q, aD, bT, bU, bV, bW, bX, bY, bZ, aE, b0, b1, V, W, b2 int32
	var aF, b3, b4, aG, b5, b6, b7, b8, b9, ca, cb, y, cc, cd, ce, aH int32
	var cf, aI, cg, aJ, z, h, ch, A, ci, aK, cj, ck, cl, cm, cn, B int32
	var co, cp, cq, cr, X, Y, r, aL, cs, ct, cu, cv, cw, cx, cy, aM int32
	var cz, cA, Z, aa, cB, aN, cC, cD, aO, cE, cF, cG, cH, cI, cJ, cK int32
	var C, cL, cM, cN, aP, aQ, cO, ab, cP, aR, cQ, cR, D, cS, aS, cT int32
	var cU, cV, cW, cX, E, cY, cZ, c0, c1, ac, ad, s, aT, c2, c3, c4 int32
	var c5, c6, c7, c8, aU, c9, da, ae, af, db, aV, dc, dd, aW, de, df int32
	var dg, dh, di, dj, dk, F, dl, dm, dn, aX, do, aY, aZ, dp, a0, dq int32
	var a1, G, dr, a2, ds, dt, du, dv, dw, H, dx, dy, dz, dA, ag, ah int32
	var t, a3, dB, dC, dD, dE, dF, dG, dH, a4, dI, dJ, ai, aj, dK, a5 int32
	var dL, dM, a6, dN, dO, dP, dQ, dR, dS, dT, I, dU, dV, dW, a7, dX int32
	var a8, dY, a9, J, e, dZ, u, d0, ak, d1, d2, ba, K, d3, al, bb int32
	var d4, d5, am, bc, d6, d7, an, bd, d8, d9, be, L, ea, ao, j, ap int32
	var bf, eb, ec, bg, aq, ar, as, ed, bh, ee, ef, eg, eh, ei, N, ej int32
	var ek, el, em, at, au, O, bi, en, eo, ep, eq, er, es, et, bj, eu int32
	var ev, av, aw, ew, bk, ex, ey, ez, eA, eB, eC, eD, eE, eF, P, eG int32
	var eH, eI, eJ, bl, bm, bn, eK, bo, eL, eM, eN, k, l, n, o, eO int32
	var eP, eQ, eR, eS, eT, v, eU, eV, eW int32
	_, _ = ex, eL
	Q = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	R = l0
	c = l1
	f = l2
	ax = Q
	ay = Q
l:
	bz = m.G1
	if bz == 2 {
		goto m
	}
	g = Q
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	w = R
	d = ax
	S = ay
p:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(g == aB) != 0 {
		goto q
	}
	aI = w
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	z = aI
	h = S
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	A = z
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ab = A
x:
	cP = m.G1
	if cP == 0 {
		aZ = ab
		goto y
	}
	aR = ab
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	D = aR
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aY = D
D:
	aZ = aY
y:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	G = aZ
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a8 = G
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	J = a8
	e = c
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	aq = J
	ar = e
	as = h
L:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bl = aq
	bm = ar
	bn = as
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = bu
	c = by
	f = bv
	ax = bw
	ay = bx
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = o
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	m.StepsLeft = b
	return 0
m:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	g = bF
	goto n
o:
	bH = m.G0
	i = bH - 80
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = R
	if az != 0 {
		goto S
	}
	aA = 25294007
T:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aA
	w = i - -64
	d = i
	S = az
	goto p
S:
	aA = 25256079
	goto T
q:
	aC = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	T = f
	U = 25384302
	q = w
	aD = aC
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	aE = aC
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	W = aD
Z:
	b2 = m.G1
	aF = 0
	if base.B2i32(b2 == aF)|base.B2i32(aE == aF) != 0 {
		goto aa
	}
	aG = q
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		k = w
		l = c
		n = S
		o = 0
		goto a
	}
	aI = aH
	goto r
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	T = bP
	U = bQ
	q = bR
	aD = bS
	goto V
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aH = 0
	goto c
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = bZ
	goto X
Y:
	b1 = m.G0
	V = b1 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	W = V
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn12397(m, T, U, q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	aG = b3
	goto ab
ac:
	m.G0 = W + 16
	aH = aG
	goto c
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = aJ
	h = base.B2i32(aJ == 0)
	goto t
u:
	if h != 0 {
		aR = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	A = d + 48
	goto v
w:
	aK = 0
	cj = m.G1
	if cj == 2 {
		goto ae
	}
	X = f
	Y = 25207857
	r = A
	aL = aK
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aM = aK
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	aa = aL
aj:
	cB = m.G1
	aN = 0
	if base.B2i32(cB == aN)|base.B2i32(aM == aN) != 0 {
		goto ak
	}
	aO = r
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cO = m.G1
	if cO == aQ {
		k = A
		l = c
		n = h
		o = aQ
		goto a
	}
	ab = aP
	goto x
ae:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = co
	Y = cp
	r = cq
	aL = cr
	goto af
an:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	aP = 0
	goto d
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aM = cy
	goto ah
ai:
	cA = m.G0
	Z = cA - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = r
	aa = Z
	goto aj
ak:
	m.StepsLeft = b - 1
	cC = Fn12397(m, X, Y, r)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto an
	}
	aO = cC
	goto al
am:
	m.G0 = aa + 16
	aP = aO
	goto d
A:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cR
	D = d + 32
	goto B
C:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ac = f
	ad = 25224280
	s = D
	aT = aS
ap:
	c2 = m.G1
	if c2 == 2 {
		goto aq
	}
	aU = aS
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	af = aT
at:
	db = m.G1
	aV = 0
	if base.B2i32(db == aV)|base.B2i32(aU == aV) != 0 {
		goto au
	}
	aW = s
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		k = D
		l = c
		n = h
		o = 2
		goto a
	}
	aY = aX
	goto D
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = cY
	ad = cZ
	s = c0
	aT = c1
	goto ap
ax:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	aX = 0
	goto e
aq:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aU = c8
	goto ar
as:
	da = m.G0
	ae = da - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = s
	af = ae
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn12397(m, ac, ad, s)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto ax
	}
	aW = dc
	goto av
aw:
	m.G0 = af + 16
	aX = aW
	goto e
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dq
	if a0 != 0 {
		goto ay
	}
	a1 = 25404065
az:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a1
	G = d + 16
	goto F
ay:
	a1 = a0
	goto az
G:
	a2 = 0
	ds = m.G1
	if ds == 2 {
		goto aA
	}
	ag = f
	ah = 25173079
	t = G
	a3 = a2
aB:
	dB = m.G1
	if dB == 2 {
		goto aC
	}
	a4 = a2
aD:
	dI = m.G1
	if dI == 0 {
		goto aE
	}
	aj = a3
aF:
	dK = m.G1
	a5 = 0
	if base.B2i32(dK == a5)|base.B2i32(a4 == a5) != 0 {
		goto aG
	}
	a6 = t
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dX = m.G1
	if dX == 1 {
		k = G
		l = c
		n = h
		o = 3
		goto a
	}
	a8 = a7
	goto H
aA:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ag = dx
	ah = dy
	t = dz
	a3 = dA
	goto aB
aJ:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	a7 = 0
	goto f
aC:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a4 = dH
	goto aD
aE:
	dJ = m.G0
	ai = dJ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	aj = ai
	goto aF
aG:
	m.StepsLeft = b - 1
	dL = Fn12397(m, ag, ah, t)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aJ
	}
	a6 = dL
	goto aH
aI:
	m.G0 = aj + 16
	a7 = a6
	goto f
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = base.B2i32(a9 == 2)
	e = a9
	goto J
K:
	if J != 0 {
		bl = J
		bm = e
		bn = h
		goto O
	}
	u = 0
	d0 = m.G0
	ak = d0 - 16
	if e == u {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d1&31 != 20 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	j = d2
g:
	ap = j + 16
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if eb&32 != 0 {
		goto aK
	}
	bg = ap
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	aq = ap
	ar = j
	as = bf
	goto L
b:
	if 44799 < uint32(e) {
		goto aM
	}
	ba = 8
aN:
	K = int32(uint32(e) >> (uint(ba) % 32))
	if K == 0 {
		ao = u
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(d3) <= uint32(K) {
		ao = u
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	bb = al + 20
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if d4&1 == 0 {
		goto aO
	}
	am = bb
aP:
	bc = int32(uint32(K) >> 9)
	d6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(d6) <= uint32(bc) {
		L = u
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d7+bc<<2)))
	if an == 0 {
		L = u
		goto i
	}
	bd = an + 20
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if d8&1 == 0 {
		goto aQ
	}
	be = bd
aR:
	L = be + K&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	if L == 0 {
		goto aS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ao = ea
h:
	j = ao
	goto g
aM:
	ba = 12
	goto aN
aO:
	d5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	am = d5
	goto aP
aQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = d9
	goto aR
aS:
	j = 0
	goto g
aK:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)))
	bg = ec
	goto aL
M:
	bh = 0
	ee = m.G1
	if ee == 2 {
		goto aT
	}
	at = f
	au = 25352455
	O = d
	bi = bh
aU:
	en = m.G1
	if en == 2 {
		goto aV
	}
	bj = bh
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aw = bi
aY:
	ew = m.G1
	bk = 0
	if base.B2i32(ew == bk)|base.B2i32(bj == bk) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		k = aq
		l = ar
		n = as
		o = 4
		goto a
	}
	goto N
aT:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	ek = *(*int32)(unsafe.Add(a, uint32(N)+4))
	el = *(*int32)(unsafe.Add(a, uint32(N)+8))
	em = *(*int32)(unsafe.Add(a, uint32(N)+12))
	at = ej
	au = ek
	O = el
	bi = em
	goto aU
a2:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	goto j
aV:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bj = et
	goto aW
aX:
	ev = m.G0
	av = ev - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	aw = av
	goto aY
aZ:
	m.StepsLeft = b - 1
	ex = Fn12397(m, at, au, O)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = aw + 16
	goto j
P:
	bo = 1
	m.StepsLeft = b - 1
	eL = Fn12637(m, 25403302, 2, bo, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bo {
		k = bl
		l = bm
		n = bn
		o = 5
		goto a
	}
	goto Q
R:
	m.G0 = d + 80
	m.StepsLeft = b
	return 0
}
func Fn1078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aI, aJ, aK, aL, aM, r, aN, aO, aP, aQ, aR, aS, c, e, w int32
	var ag, ah, x, aT, aU, aV, aW, aX, aY, aZ, g, a0, a1, ai, s, h int32
	var a2, a3, aj, ak, N, y, f, a4, E, O, P, a5, al, a6, a7, am int32
	var a8, an, a9, Q, F, i, j, ba, bb, bc, bd, be, bf, ao, bg, bh int32
	var d, R, bi, bj, bk, bl, bm, bn, bo, ap, bp, aq, bq, ar, br, bs int32
	var bt, as, bu, bv, bw, bx, by, bz, at, bA, bB, bC, au, av, bD, G int32
	var bE, H, bF, bG, bH, I, bI, z, A, B, C, bJ, bK, bL, J, S int32
	var T, U, bM, aw, bN, bO, bP, bQ, bR, V, bS, bT, bU, D, W, ax int32
	var bV, bW, bX, bY, bZ, b0, b1, X, b2, b3, K, ay, b4, az, aA, b5 int32
	var b6, b7, b8, Y, b9, aB, ca, cb, aC, aD, cc, cd, ce, cf, cg, ch int32
	var Z, ci, cj, ck, cl, cm, aa, ab, ac, ad, cn, co, L, cp, cq, cr int32
	var aE, aF, ae, aG, aH, cs, ct, cu, af, cv, cw, cx, k, l, n, o int32
	var p, q, cy, cz, cA, cB, cC, cD, t, cE, cF, cG int32
	var u int64
	v = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	c = l0
	e = l1
	w = v
	ag = v
	ah = v
	x = v
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	g = v
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	s = ag
	h = ah
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	N = w
	y = s
	f = x
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	P = N
n:
	a5 = m.G1
	al = 0
	if base.B2i32(a5 == al)|base.B2i32(g == al) != 0 {
		goto o
	}
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	am = P
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	F = e
	i = am
	j = y
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	G = F
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	H = G
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	I = H
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	z = I
	A = i
	B = j
	C = f
b:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	bL = m.G1
	if bL == 0 {
		goto D
	}
	J = z
	S = A
	T = B
	U = C
E:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	aa = J
	ab = S
	ac = T
	ad = U
I:
	cn = m.G1
	if cn == 0 {
		goto J
	}
	L = c
K:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	aE = L
	aF = aa
	ae = ab
	aG = ac
	aH = ad
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	af = aE
Q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 6) != 0 {
		goto R
	}
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aN
	e = aS
	w = aO
	ag = aP
	ah = aQ
	x = aR
	goto f
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = q
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = b
	return 0
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto h
i:
	a1 = m.G0
	ai = a1 + -64
	m.G0 = ai
	s = base.B2i32(c == 0)
	h = ai
	goto j
k:
	if s != 0 {
		z = e
		A = w
		B = s
		C = x
		goto b
	}
	if c&3 != 0 {
		z = e
		A = w
		B = s
		C = x
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		z = e
		A = w
		B = s
		C = x
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = aj & -2
	N = ak
	y = ak
	f = aj
	goto l
m:
	E = N
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 25644520 {
		am = E
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if O != 0 {
		E = O
		goto U
	}
	P = O
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, y, 25644520)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = c
		l = e
		n = P
		o = y
		p = f
		q = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = c + 20
	if f&1 == 0 {
		goto V
	}
	Q = an
W:
	if e&1 == 0 {
		J = e
		S = Q
		T = y
		U = f
		goto E
	}
	F = e >> 1
	i = Q
	j = h + 8
	goto t
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	Q = a9
	goto W
u:
	bb = m.G1
	if bb == 2 {
		goto X
	}
	d = j
	R = F
Y:
	bi = m.G1
	if bi == 2 {
		goto Z
	}
	ap = 0
aa:
	bp = m.G1
	if d != 0 {
		goto ab
	}
	aq = 1
ac:
	if aq != 0 {
		goto ad
	}
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 1
	bD = m.G1
	if bD == av {
		k = c
		l = F
		n = i
		o = j
		p = f
		q = av
		goto a
	}
	G = au
	goto v
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d = bg
	R = bh
	goto Y
ag:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(at))) = d
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = R
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	au = 0
	goto c
Z:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ap = bo
	goto aa
ab:
	aq = bp
	goto ac
ad:
	bq = m.G1
	ar = 0
	if base.B2i32(bq == ar)|base.B2i32(ap == ar) != 0 {
		goto ah
	}
ai:
	bs = m.G1
	if bs == 0 {
		goto aj
	}
	goto ae
ah:
	m.StepsLeft = b - 1
	Fn12541(m, 25178575, 25298794, 674, 25254598)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ag
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	as = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	au = as
	goto c
w:
	if G == 0 {
		aa = G
		ab = i
		ac = j
		ad = f
		goto I
	}
	H = h + 8
	goto x
y:
	m.StepsLeft = b - 1
	bG = Fn795(m, i, H)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = c
		l = H
		n = i
		o = j
		p = f
		q = 2
		goto a
	}
	I = bG
	goto z
A:
	if I == 0 {
		aE = c
		aF = I
		ae = i
		aG = j
		aH = f
		goto O
	}
	m.G0 = h - -64
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25214998)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		k = c
		l = z
		n = A
		o = B
		p = C
		q = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aw = 0
	bN = m.G1
	if bN == 2 {
		goto ak
	}
	D = J
	W = 21
	ax = aw
al:
	bV = m.G1
	if bV == 2 {
		goto am
	}
	X = aw
an:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto ao
	}
	K = base.B2i32(D != 10)
ap:
	if K != 0 {
		goto aq
	}
	ay = 1
ar:
	if ay != 0 {
		goto as
	}
at:
	b7 = m.G1
	if b7 == 0 {
		goto au
	}
	Y = K
av:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(X == 1) != 0 {
		goto aw
	}
ax:
	cb = m.G1
	if cb == 0 {
		goto ay
	}
az:
	cl = m.G1
	if cl == 1 {
		k = c
		l = J
		n = S
		o = T
		p = U
		q = 4
		goto a
	}
	goto G
ak:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	D = bS
	W = bT
	ax = bU
	goto al
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto az
am:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	X = b1
	goto an
ao:
	K = ax
	goto ap
aq:
	ay = b2
	goto ar
as:
	b4 = m.G1
	az = 0
	if base.B2i32(b4 == az)|base.B2i32(X == az) != 0 {
		goto aA
	}
aB:
	b6 = m.G1
	if b6 == 0 {
		goto aC
	}
	goto at
aA:
	aA = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, aA)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aC = K
		aD = aA
		goto d
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	b8 = Fn5080(m, D)
	a = m.M
	b = m.StepsLeft
	Y = b8
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5079(m, D, Y, W)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ca = m.G1
	if ca == aB {
		aC = Y
		aD = aB
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	L = co
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, L, 25178206, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = L
		l = aa
		n = ab
		o = ac
		p = ad
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ct = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	af = cu
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25208578, h)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		k = af
		l = aF
		n = ae
		o = aG
		p = aH
		q = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1348(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, b, at int32
	var au, av, aw, Q, R, br, bs, bt, bu, bv, bw, bx, g, by, bz, ax int32
	var ay, bA, t, d, A, h, bB, bC, bD, az, bE, aA, j, S, B, bF int32
	var aB, T, bG, bH, bI, bJ, bK, U, bL, bM, bN, u, aC, aD, bO, bP int32
	var bQ, bR, bS, bT, bU, aE, bV, bW, bX, bY, C, V, W, bZ, aF, b0 int32
	var b1, aG, b2, b3, b4, b5, b6, b7, b8, X, b9, ca, cb, aH, cc, D int32
	var cd, E, ce, Y, cf, Z, cg, ch, ci, cj, ck, aa, cl, cm, cn, k int32
	var aI, aJ, co, cp, cq, cr, cs, ct, cu, aK, cv, cw, aL, v, ab, cx int32
	var aM, aN, cy, ac, ad, cz, aO, cA, cB, ae, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, af, cK, cL, cM, aP, aQ, cN, F, cO, cP, G, H, cQ, aR int32
	var cR, cS, ag, cT, aS, aT, I, J, cU, cV, cW, w, x, cX, aU, cY int32
	var cZ, c0, c1, c2, K, c3, c4, c5, c6, L, ah, ai, aV, c7, c8, c9 int32
	var da, db, dc, dd, aW, de, df, aj, dg, aX, dh, di, aY, dj, dk, dl int32
	var dm, dn, do, dp, N, dq, dr, ds, aZ, dt, O, du, ak, dv, dw, dx int32
	var dy, dz, al, dA, dB, dC, l, a0, a1, dD, dE, dF, dG, dH, dI, dJ int32
	var a2, dK, dL, a3, y, am, dM, a4, a5, dN, an, ao, dO, a6, dP, dQ int32
	var ap, dR, dS, dT, dU, dV, dW, dX, dY, aq, dZ, d0, d1, a7, d2, ar int32
	var d3, d4, as, d5, a8, d6, d7, d8, z, P, a9, ba, d9, bb, bc, ea int32
	var bd, n, o, p, q, r, s, eb, ec, ed, ee, ef, eg, i, eh, ei int32
	var ej, be int32
	_ = d6
	e = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	b = l0
	at = e
	au = e
	av = e
	aw = e
	Q = e
	R = e
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	g = e
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	t = at
	d = au
	A = av
	h = aw
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	j = A
	S = Q
	B = R
o:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(g == aB) != 0 {
		goto p
	}
	D = t
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	Y = S
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	F = Y
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	G = D
	H = B
w:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	ag = G
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
A:
	aS = ag
	aT = j
	I = F
	J = H
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	w = aS
	x = aT
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	O = d
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	ar = w
H:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	as = x
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
L:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
N:
	m.StepsLeft = c
	return
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bk
	at = bq
	au = bl
	av = bm
	aw = bn
	Q = bo
	R = bp
	goto i
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = s
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 28
	m.StepsLeft = c
	return
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto k
l:
	bz = m.G0
	ax = bz - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = ay
	d = bA
	A = base.B2i32(ay == 0)
	h = ax
	goto m
n:
	if A != 0 {
		aS = t
		aT = A
		I = Q
		J = R
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	az = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = az + bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	j = bC
	S = aA
	B = az
	goto o
p:
	T = 0
	bG = m.G1
	if bG == 2 {
		goto O
	}
	u = t
	aC = T
	aD = T
P:
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	aE = T
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	C = u
	V = aC
	W = aD
T:
	bZ = m.G1
	aF = 0
	if base.B2i32(bZ == aF)|base.B2i32(aE == aF) != 0 {
		goto U
	}
	aG = C
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cc = m.G1
	if cc == 1 {
		n = t
		o = d
		p = j
		q = S
		r = B
		s = 0
		goto a
	}
	D = aH
	goto q
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	u = bL
	aC = bN
	aD = bM
	goto P
X:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aH = 0
	goto b
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aE = bU
	goto R
S:
	bW = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	C = bY
	V = bX
	W = bW
	goto T
U:
	m.StepsLeft = c - 1
	b0 = Fn9498(m, W, V, C)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto X
	}
	aG = b0
	goto V
W:
	aH = aG
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if E != 0 {
		goto Y
	}
Z:
	Y = E
	goto s
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(E+12)))
	m.StepsLeft = c - 1
	Fn5703(m, ce)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5703(m, E)
	a = m.M
	c = m.StepsLeft
	goto Z
t:
	Z = 0
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	k = 321
	aI = Z
	aJ = Z
ab:
	co = m.G1
	if co == 2 {
		goto ac
	}
	aK = Z
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	v = aI
	ab = aJ
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	ac = k
	ad = ab
ah:
	cz = m.G1
	aO = 0
	if base.B2i32(cz == aO)|base.B2i32(aK == aO) != 0 {
		goto ai
	}
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	ae = ad
c:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cN = m.G1
	if cN == aQ {
		n = D
		o = d
		p = j
		q = Y
		r = B
		s = aQ
		goto a
	}
	F = aP
	goto u
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	k = cl
	aI = cn
	aJ = cm
	goto ab
am:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = v
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	aP = 0
	goto d
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aK = cu
	goto ad
ae:
	cw = m.G0
	aL = cw - 16
	m.G0 = aL
	v = aL
	ab = base.B2i32(360 < uint32(k))
	goto af
ag:
	if ab != 0 {
		goto an
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[10]))))
	if aM != 0 {
		ae = aM + 28479259
		goto c
	}
an:
	aN = 28479460
	if k < 128 {
		ae = aN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = cy
	ad = aN
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn5036(m, ac, 25295409, v)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.G0 = v + 16
	aP = cD
	goto d
v:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	G = h + 16
	H = cP
	goto w
x:
	aR = 1
	m.StepsLeft = c - 1
	cR = Fn10834(m, H, F, aR, G)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == aR {
		n = G
		o = d
		p = j
		q = F
		r = H
		s = 2
		goto a
	}
	ag = cR
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	goto A
C:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = cW - d
	x = cV
	goto D
E:
	aU = 0
	cY = m.G1
	if cY == 2 {
		goto ao
	}
	L = d
	ah = w
	ai = x
	aV = aU
ap:
	c7 = m.G1
	if c7 == 2 {
		goto aq
	}
	aW = aU
ar:
	de = m.G1
	if de == 0 {
		goto as
	}
	aj = aV
at:
	dg = m.G1
	aX = 0
	if base.B2i32(dg == aX)|base.B2i32(aW == aX) != 0 {
		goto au
	}
	aY = L
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		n = w
		o = d
		p = x
		q = I
		r = J
		s = 3
		goto a
	}
	O = aZ
	goto F
ao:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = c3
	ah = c4
	ai = c5
	aV = c6
	goto ap
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	aZ = 0
	goto e
aq:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = dd
	goto ar
as:
	df = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = df
	goto at
au:
	m.StepsLeft = c - 1
	dh = Fn9473(m, aj, L, ah, ai)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto ax
	}
	aY = dh
	goto av
aw:
	aZ = aY
	goto e
G:
	ak = 0
	dv = m.G1
	if dv == 2 {
		goto ay
	}
	l = 357
	a0 = ak
	a1 = ak
az:
	dD = m.G1
	if dD == 2 {
		goto aA
	}
	a2 = ak
aB:
	dK = m.G1
	if dK == 0 {
		goto aC
	}
	y = a0
	am = a1
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	an = l
	ao = am
aF:
	dO = m.G1
	a6 = 0
	if base.B2i32(dO == a6)|base.B2i32(a2 == a6) != 0 {
		goto aG
	}
aH:
	dQ = m.G1
	if dQ == 0 {
		goto aI
	}
	ap = ao
f:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		n = w
		o = O
		p = x
		q = I
		r = J
		s = 4
		goto a
	}
	ar = a7
	goto H
ay:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	l = dA
	a0 = dC
	a1 = dB
	goto az
aK:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	a7 = 0
	goto g
aA:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	a2 = dJ
	goto aB
aC:
	dL = m.G0
	a3 = dL - 16
	m.G0 = a3
	y = a3
	am = base.B2i32(360 < uint32(l))
	goto aD
aE:
	if am != 0 {
		goto aL
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[10]))))
	if a4 != 0 {
		ap = a4 + 28479259
		goto f
	}
aL:
	a5 = 28479460
	if l < 128 {
		ap = a5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	dN = *(*int32)(unsafe.Add(a, _consts[6]))
	an = dN
	ao = a5
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn5036(m, an, 25295409, y)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.G0 = y + 16
	a7 = dS
	goto g
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	as = d4
	goto J
K:
	a8 = 1
	m.StepsLeft = c - 1
	d6 = Fn10834(m, as, ar, a8, h)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == a8 {
		n = ar
		o = O
		p = as
		q = I
		r = J
		s = 5
		goto a
	}
	goto L
M:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = 8
	be = 12
	ba = *(*int32)(unsafe.Add(a, uint32(z+be)))
	*(*int32)(unsafe.Add(a, uint32(P+a9))) = ba
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	d9 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(z+a9)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z+20))))
	*(*int32)(unsafe.Add(a, uint32(P+be))) = d9 + (bb + bc)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z+21))))
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bb - (bc + int32(uint32(ea)>>5)&1) - 2
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	m.G0 = h + 32
	goto N
}
func Fn1481(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, V, W, g, X, Y, Z, aa, ab, ac, ad, r int32
	var ae, v, h, af, ag, ah, ai, aj, i, ak, al, am, an, c, d, f int32
	var w, ao, ap, aq, ar, as, at, au, s, av, e, aw, ax, x, y, z int32
	var j, k, ay, t, A, az, B, aA, aB, aC, C, aD, D, l, n, aE int32
	var aF, u, aG, E, aH, aI, F, G, H, I, aJ, aK, aL, aM, aN, aO int32
	var o, aP, aQ, aR, J, aS, p, aT, aU, q, aV, K, aW, aX, L, aY int32
	var aZ, N, O, a0, a1, a2, a3, a4, P, a5, a6, a7, a8, a9 int32
	Q = m.G1
	if Q == 2 {
		goto e
	}
	g = l0
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	r = 0
h:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(r == v) != 0 {
		goto i
	}
	p = g
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	q = p
l:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(r == 1) != 0 {
		goto m
	}
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	L = q
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	g = W
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + P
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = N
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + P
	m.StepsLeft = b
	return 0
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto h
i:
	h = 0
	af = m.G1
	if af == 2 {
		goto r
	}
	c = g
	d = 25743500
	f = h
	w = h
s:
	ao = m.G1
	if ao == 2 {
		goto t
	}
	s = h
u:
	av = m.G1
	if av != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	z = h
	j = f
	k = e
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
A:
	az = m.G1
	B = 0
	if base.B2i32(az == B)|base.B2i32(s == B) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	l = j
	n = k
a:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	u = d
H:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(s == 1) != 0 {
		goto I
	}
J:
	aI = m.G1
	if aI == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		N = g
		O = 0
		goto b
	}
	p = J
	goto j
r:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ak
	d = al
	f = an
	w = am
	goto s
d:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	J = 0
	goto c
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto u
v:
	e = w
	goto w
x:
	if e != 0 {
		l = f
		n = e
		goto a
	}
	if c&3 != 0 {
		l = f
		n = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		l = f
		n = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	j = x
	k = y
	goto y
z:
	t = z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if A != 0 {
		t = A
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, k, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		F = d
		G = j
		H = k
		I = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = c + 20
	if j&1 != 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aD
N:
	J = D
	goto c
M:
	D = C
	goto N
G:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aF
	goto H
I:
	m.StepsLeft = b - 1
	Fn5077(m, c, u)
	a = m.M
	b = m.StepsLeft
	E = 1
	aH = m.G1
	if aH == E {
		F = u
		G = l
		H = n
		I = E
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p != 0 {
		L = p
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	q = aU
	goto l
m:
	m.StepsLeft = b - 1
	Fn5036(m, q, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aW = m.G1
	if aW == K {
		N = q
		O = K
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b
	return aZ
}
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var j, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad, d int32
	var f, x, y, z, A, B, C, ae, af, ag, ah, ai, aj, ak, D, al int32
	var r, c, am, an, E, l, ao, ap, F, G, H, o, I, J, K, s int32
	var h, t, u, n, p, aq, ar, as, v, at, L, au, av, N, aw, ax int32
	var ay, b, az, aA, q, O, w, P, e, aB, aC, aD, aE, aF, aG, aH int32
	var i, aI, aJ, aK int32
	var Q int64
	j = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	f = l1
	x = j
	y = j
	z = j
	A = j
	B = j
	C = j
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	D = j
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	r = x
	c = C
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	s = f
	h = r
	t = y
	u = z
	n = A
	p = B
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	v = u
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(D == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
b:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	P = c
q:
	e = P
a:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = W
	f = X
	x = Y
	y = ad
	z = Z
	A = aa
	B = ab
	C = ac
	goto d
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 32
	m.StepsLeft = k
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	D = ak
	goto f
g:
	r = base.B2i32(d == 0)
	c = -2
	goto h
i:
	if r != 0 {
		e = c
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if an == 0 {
		e = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l == 0 {
		e = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao != d {
		e = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 31 < uint32(ap-16180) {
		e = c
		goto a
	}
	if f < 0 {
		goto t
	}
	if uint32(f) < 48 {
		goto u
	}
	G = f
v:
	H = int32(uint32(f)>>4) + 5
	o = G
w:
	I = 8
	if o != 0 {
		goto x
	}
	J = 0
y:
	if J != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+56))
	s = K
	h = l
	t = E
	u = base.B2i32(K == 0)
	n = o
	p = H
	goto j
t:
	if uint32(f) < 4294967281 {
		e = c
		goto a
	}
	F = 0
	H = F
	o = F - f
	goto w
u:
	G = f & 15
	goto v
x:
	J = base.B2i32(uint32(I) <= uint32(o-I))
	goto y
k:
	if u == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	goto b
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = as
	goto l
z:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ar != n {
		goto B
	}
	goto A
m:
	m.StepsLeft = k - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, v, s)
	a = m.M
	k = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto s
	}
	goto n
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw == N {
		e = c
		goto a
	}
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		e = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b == 0 {
		e = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != d {
		e = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(aA-16180) {
		e = c
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = -4294967295
	w = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = q
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = O & 1
	goto D
r:
	m.StepsLeft = k
	return e
}
func Fn1821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, c, B, u int32
	var v, X, Y, aE, aF, aG, aH, aI, aJ, aK, d, aL, aM, Z, h, i int32
	var aN, aO, aa, ab, e, H, w, aP, C, I, J, aQ, ac, aR, aS, x int32
	var aT, ad, aU, D, aV, f, j, aW, K, aX, aY, aZ, a0, a1, ae, a2 int32
	var a3, E, af, a4, a5, a6, a7, a8, a9, ba, ag, bb, ah, k, ai, bc int32
	var bd, be, aj, bf, bg, ak, bh, bi, bj, bk, bl, bm, bn, bo, al, bp int32
	var bq, br, am, bs, bt, bu, L, N, bv, bw, an, bx, ao, l, y, z int32
	var A, by, bz, bA, ap, O, P, Q, bB, bC, F, bD, bE, bF, aq, R int32
	var S, T, bG, bH, G, bI, bJ, bK, U, ar, V, as, bL, bM, W, bN int32
	var bO, bP, n, o, p, q, r, bQ, bR, bS, bT, bU, bV, s, bW, bX int32
	var bY int32
	t = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	c = l0
	B = l1
	u = t
	v = t
	X = t
	Y = t
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = t
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	h = X
	i = Y
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	e = u
	H = v
	w = h
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	J = H
o:
	aQ = m.G1
	ac = 0
	if base.B2i32(aQ == ac)|base.B2i32(d == ac) != 0 {
		goto p
	}
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	x = J
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	f = c
	j = w
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	l = f
	y = e
	z = x
	A = j
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	ap = l
	O = y
	P = z
	Q = A
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	F = ap
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	aq = F
	R = O
	S = P
	T = Q
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	G = aq
J:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	bK = m.G1
	if bK == 0 {
		goto M
	}
	U = G
	ar = R
	V = S
	as = T
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	W = U
P:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = ay
	B = az
	u = aD
	v = aA
	X = aB
	Y = aC
	goto g
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = r
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto i
j:
	aM = m.G0
	Z = aM - 16
	m.G0 = Z
	h = base.B2i32(c == 0)
	i = Z
	goto k
l:
	if h != 0 {
		l = c
		y = u
		z = v
		A = h
		goto b
	}
	if c&3 != 0 {
		l = c
		y = u
		z = v
		A = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO&31 != 12 {
		l = c
		y = u
		z = v
		A = h
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = aa & -2
	e = aa
	H = ab
	w = ab
	goto m
n:
	C = H
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27705544 {
		x = C
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto T
	}
	J = I
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, w, 27705544)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		n = c
		o = e
		p = J
		q = w
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ad = c + 20
	if e&1 == 0 {
		goto U
	}
	D = ad
V:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aV&1 == 0 {
		ap = D
		O = e
		P = x
		Q = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	f = D
	j = i + 12
	goto u
U:
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = aU
	goto V
v:
	K = 0
	aX = m.G1
	if aX == 2 {
		goto W
	}
	E = j
	af = K
X:
	a4 = m.G1
	if a4 == 2 {
		goto Y
	}
	ag = K
Z:
	bb = m.G1
	if bb == 0 {
		goto aa
	}
	k = af
	ai = K
ab:
	bc = m.G1
	if bc == 0 {
		goto ac
	}
ad:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(ag == aj) != 0 {
		goto ae
	}
	ak = k
af:
	bh = m.G1
	if bh == 0 {
		goto ag
	}
c:
	bi = m.G1
	if bi == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bs = m.G1
	if bs == am {
		n = f
		o = e
		p = x
		q = j
		r = am
		goto a
	}
	goto w
W:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	E = a2
	af = a3
	goto X
ah:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(al))) = E
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = k
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	goto d
Y:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto Z
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	k = ah
	ai = base.B2i32(ah == 0)
	goto ab
ac:
	if ai != 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if bd&31 == 5 {
		goto c
	}
e:
	goto ad
ae:
	m.StepsLeft = b - 1
	bf = Fn7622(m, k, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ah
	}
	ak = bf
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	goto c
x:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bu&64 != 0 {
		aq = f
		R = e
		S = x
		T = j
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = L + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bv&32 != 0 {
		goto ai
	}
	an = N
aj:
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	ao = Fn1754(m, f+20, an, bx)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		U = f
		ar = N
		V = ao
		as = j
		goto N
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return B
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	an = bw
	goto aj
y:
	m.StepsLeft = b - 1
	Fn5077(m, l, 25238032)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		n = l
		o = y
		p = z
		q = A
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	F = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		n = F
		o = O
		p = P
		q = Q
		r = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	G = bH
	goto J
K:
	m.StepsLeft = b - 1
	Fn5036(m, G, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = G
		o = R
		p = S
		q = T
		r = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bM = *(*int32)(unsafe.Add(a, uint32(U)+44))
	W = bM
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1883(m, V, W)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = W
		o = ar
		p = V
		q = as
		r = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1963(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5, b6, h, aV, n int32
	var aW, aX, aY, b7, b8, b9, ca, cb, cc, cd, o, ce, an, aZ, a0, a1 int32
	var a2, d, C, e, p, a3, cf, q, cg, a4, ch, a5, i, ci, cj, ck int32
	var cl, cm, r, cn, co, cp, cq, cr, D, a6, a7, a8, a9, cs, ct, cu int32
	var cv, cw, cx, cy, E, cz, cA, ba, bb, bc, ao, cB, cC, s, t, u int32
	var F, cD, bd, G, cE, be, cF, cG, v, cH, bf, j, bg, cI, bh, H int32
	var cJ, cK, bi, cL, k, cM, ap, cN, I, cO, cP, aq, cQ, cR, bj, cS int32
	var ar, as, at, au, cT, cU, cV, cW, cX, cY, w, cZ, c0, c1, bk, c2 int32
	var av, c3, bl, c4, bm, J, x, c5, c6, K, c7, aw, c8, c9, da, db int32
	var dc, y, dd, de, df, dg, dh, f, L, ax, bn, ay, di, dj, dk, dl int32
	var dm, dn, do, N, dp, dq, O, P, Q, dr, bo, ds, dt, R, du, bp int32
	var dv, dw, dx, az, S, aA, T, dy, dz, bq, dA, U, dB, dC, br, dD int32
	var aB, aC, aD, aE, dE, dF, dG, dH, dI, dJ, z, dK, dL, dM, bs, bt int32
	var dN, aF, dO, aG, dP, aH, dQ, dR, dS, dT, dU, V, dV, dW, dX, dY int32
	var W, aI, bu, bv, dZ, d0, d1, d2, d3, d4, d5, bw, d6, d7, d8, aJ int32
	var aK, d9, bx, ea, eb, by, ec, ed, ee, ef, eg, eh, ei, X, ej, ek int32
	var el, bz, em, aL, en, A, aM, eo, bA, bB, B, bC, ep, bD, bE, aN int32
	var Y, eq, Z, er, es, et, eu, ev, aa, ew, ex, ey, ez, ab, aO, bF int32
	var bG, eA, eB, eC, eD, eE, eF, eG, bH, eH, eI, eJ, aP, aQ, eK, bI int32
	var eL, eM, bJ, eN, eO, eP, eQ, eR, eS, eT, ac, eU, eV, eW, bK, eX int32
	var ad, eY, bL, eZ, e0, aR, e1, e2, bM, ae, bN, e3, aS, e4, bO, af int32
	var bP, bQ, aT, bR, bS, bT, aU, e5, bU, ag, bV, ah, ai, aj, ak, al int32
	var am, e6, e7, e8, e9, fa, fb, l, fc, fd, fe int32
	c = 0
	bW = m.G1
	if bW == 2 {
		goto h
	}
	h = l0
	aV = c
	n = c
	aW = c
	aX = c
	aY = c
i:
	b7 = m.G1
	if b7 == 2 {
		goto j
	}
	o = c
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	a2 = c
	d = aV
	C = aW
	e = aX
	p = aY
	a3 = c
m:
	cf = m.G1
	if cf == 0 {
		goto n
	}
	q = h
o:
	cg = m.G1
	if q != 0 {
		goto p
	}
	a4 = 1
q:
	if a4 != 0 {
		goto r
	}
	bl = q
s:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	J = bl
	x = C
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	K = J
w:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	aF = K
y:
	dO = m.G1
	if dO == 0 {
		goto z
	}
	aG = aF
A:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aL = aG
C:
	en = m.G1
	if en == 0 {
		goto D
	}
	A = aL
	aM = x
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	bE = d
	aN = n
	Y = e
G:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(o == 3) != 0 {
		goto H
	}
	ad = aN
I:
	eY = m.G1
	if eY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = b1
	aV = b2
	n = b6
	aW = b3
	aX = b4
	aY = b5
	goto i
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = am
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aj
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
	m.StepsLeft = b
	return 0
j:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	o = cd
	goto k
l:
	an = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = h + 8
	a2 = aZ
	d = an
	C = a1
	e = aZ - a0
	p = a0
	a3 = base.B2i32(a1 != an)
	goto m
n:
	if a3 != 0 {
		A = h
		aM = C
		goto E
	}
	q = base.B2i32(a2 != p)
	goto o
p:
	a4 = cg
	goto q
r:
	ch = m.G1
	a5 = 0
	if base.B2i32(ch == a5)|base.B2i32(o == a5) != 0 {
		goto K
	}
	av = q
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	bl = av
	goto s
K:
	i = 0
	ci = m.G1
	if ci == 2 {
		goto N
	}
	D = i
	a6 = i
	a7 = i
	a8 = i
	a9 = i
O:
	cs = m.G1
	if cs == 2 {
		goto P
	}
	E = i
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
	s = a6
	t = a7
	u = a8
	F = a9
S:
	cD = m.G1
	if cD == 0 {
		goto T
	}
	G = D
U:
	cE = m.G1
	be = 0
	if base.B2i32(cE == be)|base.B2i32(E == be) != 0 {
		goto V
	}
	v = s
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	j = G
	bg = v
Y:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	H = bg
aa:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	k = H
ac:
	cM = m.G1
	if cM == 0 {
		goto ad
	}
	ap = t
ae:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(E == 2) != 0 {
		goto af
	}
	aq = j
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
ai:
	bj = k
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		ah = q
		ai = d
		aj = n
		ak = C
		al = e
		am = 0
		goto a
	}
	av = bk
	goto L
N:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	co = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = cn
	a6 = cr
	a7 = co
	a8 = cp
	a9 = cq
	goto O
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = au
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = F
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	bk = 0
	goto d
P:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	E = cy
	goto Q
R:
	cA = m.G0
	ba = cA - 16
	m.G0 = ba
	bb = D + 17
	bc = 24
	if uint32(bc) < uint32(bb) {
		goto al
	}
	ao = bc
am:
	m.StepsLeft = b - 1
	cB = Fn5755(m, ao)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.B2i32(cB == 0)
	t = ao
	u = ba
	F = cC
	goto S
al:
	ao = bb
	goto am
T:
	if s != 0 {
		j = D
		bg = s
		goto Y
	}
	m.StepsLeft = b - 1
	bd = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bd
	G = bd
	goto U
V:
	m.StepsLeft = b - 1
	cF = Fn5601(m, G, F, 5, t)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ar = G
		as = s
		at = t
		au = 0
		goto b
	}
	v = cF
	goto W
X:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bf
	bj = v
	goto aj
Z:
	m.StepsLeft = b - 1
	bh = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bh
	H = bh
	goto aa
ab:
	m.StepsLeft = b - 1
	cK = Fn5601(m, H, F, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cL = m.G1
	if cL == bi {
		ar = j
		as = H
		at = t
		au = bi
		goto b
	}
	k = cK
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = j
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 0
	ap = k + 16
	goto ae
af:
	I = 1
	m.StepsLeft = b - 1
	cO = Fn5803(m, I, j, I, I)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == I {
		ar = j
		as = k
		at = ap
		au = 2
		goto b
	}
	aq = cO
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(cR)
	goto ai
ak:
	m.G0 = u + 16
	bk = bj
	goto d
M:
	m.StepsLeft = b
	return av
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = base.B2i32(bm == 0)
	x = bm
	goto u
v:
	if J != 0 {
		aG = J
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = p - c6
	goto w
x:
	aw = 0
	c8 = m.G1
	if c8 == 2 {
		goto an
	}
	f = x
	L = K
	ax = e
	bn = aw
	ay = aw
ao:
	di = m.G1
	if di == 2 {
		goto ap
	}
	N = aw
aq:
	dp = m.G1
	if dp == 0 {
		goto ar
	}
	P = ax
	Q = bn
as:
	dr = m.G1
	bo = 0
	if base.B2i32(dr == bo)|base.B2i32(N == bo) != 0 {
		goto at
	}
	R = L
au:
	du = m.G1
	if du == 0 {
		goto av
	}
	S = R
	aA = P
	T = ay
aw:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(N == 1) != 0 {
		goto ax
	}
	U = aA
ay:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(N == 2) != 0 {
		goto az
	}
aA:
	br = U
aB:
	dD = m.G1
	if dD == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = 1
	dN = m.G1
	if dN == bt {
		ah = K
		ai = d
		aj = n
		ak = x
		al = e
		am = bt
		goto a
	}
	aF = bs
	goto y
an:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 20
	dc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	de = *(*int32)(unsafe.Add(a, uint32(y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = dd
	L = dh
	ax = de
	bn = df
	ay = dg
	goto ao
c:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aE
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aD
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bs = 0
	goto e
ap:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	N = do
	goto aq
ar:
	dq = m.G0
	O = dq - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ax
	P = O + 12
	Q = O
	goto as
at:
	m.StepsLeft = b - 1
	ds = Fn9592(m, f, L, P)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aB = L
		aC = P
		aD = ay
		aE = 0
		goto c
	}
	R = ds
	goto au
av:
	if R == 0 {
		goto aD
	}
	bp = f + 16
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dw&32 != 0 {
		goto aE
	}
	az = bp
aF:
	S = R - az
	aA = az
	T = dv
	goto aw
aD:
	br = 2
	goto aB
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(bp)))
	az = dx
	goto aF
ax:
	m.StepsLeft = b - 1
	dz = Fn9591(m, f, S, T)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dA = m.G1
	if dA == bq {
		aB = S
		aC = aA
		aD = T
		aE = bq
		goto c
	}
	U = dz
	goto ay
az:
	m.StepsLeft = b - 1
	Fn9571(m, U, f)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aB = S
		aC = U
		aD = T
		aE = 2
		goto c
	}
	goto aA
aC:
	m.G0 = Q + 16
	bs = br
	goto e
z:
	m.StepsLeft = b
	return aF
B:
	aH = 0
	dQ = m.G1
	if dQ == 2 {
		goto aG
	}
	W = p
	aI = e
	bu = aH
	bv = aH
aH:
	dZ = m.G1
	if dZ == 2 {
		goto aI
	}
	bw = aH
aJ:
	d6 = m.G1
	if d6 == 0 {
		goto aK
	}
	aJ = bu
	aK = bv
aL:
	d9 = m.G1
	bx = 0
	if base.B2i32(d9 == bx)|base.B2i32(bw == bx) != 0 {
		goto aM
	}
	by = W
aN:
	ec = m.G1
	if ec == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	em = m.G1
	if em == 1 {
		ah = aG
		ai = d
		aj = n
		ak = x
		al = e
		am = 2
		goto a
	}
	aL = bz
	goto C
aG:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(V)))
	dW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dV
	aI = dW
	bu = dY
	bv = dX
	goto aH
aP:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aJ
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	bz = 0
	goto f
aI:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bw = d5
	goto aJ
aK:
	d7 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	d8 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aJ = d7
	aK = d8
	goto aL
aM:
	m.StepsLeft = b - 1
	ea = Fn9473(m, aJ, W, aI, aK)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aP
	}
	by = ea
	goto aN
aO:
	bz = by
	goto f
D:
	m.StepsLeft = b
	return aL
F:
	bA = d
	bB = e
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	bD = bB + (bC - ep)
	if B != aM {
		bA = B
		bB = bD
		goto aQ
	}
	bE = B
	aN = bC
	Y = bD
	goto G
H:
	Z = 0
	er = m.G1
	if er == 2 {
		goto aR
	}
	ab = Z
	aO = Y
	bF = Z
	bG = Z
aS:
	eA = m.G1
	if eA == 2 {
		goto aT
	}
	bH = Z
aU:
	eH = m.G1
	if eH == 0 {
		goto aV
	}
	aP = bF
	aQ = bG
aW:
	eK = m.G1
	bI = 0
	if base.B2i32(eK == bI)|base.B2i32(bH == bI) != 0 {
		goto aX
	}
	bJ = ab
aY:
	eN = m.G1
	if eN == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eX = m.G1
	if eX == 1 {
		ah = A
		ai = bE
		aj = aN
		ak = aM
		al = Y
		am = 3
		goto a
	}
	ad = bK
	goto I
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ew
	aO = ex
	bF = ez
	bG = ey
	goto aS
a0:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aP
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	bK = 0
	goto g
aT:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bH = eG
	goto aU
aV:
	eI = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	eJ = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aP = eI
	aQ = eJ
	goto aW
aX:
	m.StepsLeft = b - 1
	eL = Fn9473(m, aP, ab, aO, aQ)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto a0
	}
	bJ = eL
	goto aY
aZ:
	bK = bJ
	goto g
J:
	bL = ad + 16
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if eZ&32 != 0 {
		goto a1
	}
	aR = bL
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = e2 - bM
	if ae != 0 {
		goto a3
	}
a4:
	bN = ae + aR
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	af = e4 - bO
	if af != 0 {
		goto a5
	}
a6:
	bP = Y - ae
	if uint32(af) < uint32(bP) {
		goto a7
	}
a8:
	m.StepsLeft = b
	return ad
a1:
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	aR = e0
	goto a2
a3:
	base.MemoryCopy(m, aR, bM, ae)
	goto a4
a5:
	base.MemoryCopy(m, bN, bO, af)
	goto a6
a7:
	bQ = aS
	aT = af
	bR = bP
	bS = bN
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = aT + bS
	aU = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	ag = e5 - bU
	if ag != 0 {
		goto ba
	}
bb:
	bV = bR - aT
	if uint32(ag) < uint32(bV) {
		bQ = aU
		aT = ag
		bR = bV
		bS = bT
		goto a9
	}
	goto a8
ba:
	base.MemoryCopy(m, bT, bU, ag)
	goto bb
}
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aM, aN, aO, aP, aQ, x, aR, aS, aT, aU, d, c, p, ad, aV int32
	var aW, aX, aY, aZ, a0, a1, e, a2, n, a3, a4, ae, af, ag, g, f int32
	var a5, L, ah, a6, ai, a7, a8, a9, aj, ba, y, bb, bc, N, q, ak int32
	var bd, be, bf, al, bg, am, z, bh, bi, bj, bk, bl, bm, an, bn, bo int32
	var A, O, bp, bq, br, bs, bt, bu, bv, bw, ao, P, bx, by, ap, bz int32
	var bA, bB, bC, bD, bE, bF, aq, bG, bH, bI, ar, bJ, r, bK, bL, B int32
	var bM, as, bN, bO, bP, bQ, bR, Q, bS, bT, bU, s, R, at, bV, bW int32
	var bX, bY, bZ, b0, b1, au, b2, b3, S, b4, av, b5, b6, aw, b7, b8 int32
	var b9, ca, cb, cc, cd, T, ce, cf, cg, ax, ch, U, ci, o, t, u int32
	var v, cj, ck, cl, V, C, D, E, cm, cn, co, cp, cq, cr, cs, ct int32
	var F, cu, cv, cw, cx, cy, cz, cA, W, cB, ay, cC, cD, G, cE, cF int32
	var az, cG, aA, cH, aB, aC, cI, cJ, cK, cL, cM, aD, cN, cO, cP, cQ int32
	var cR, aE, cS, H, cT, cU, cV, X, Y, Z, aa, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, I, c4, c5, c6, c7, c8, c9, da, ab, db, aF, dc, dd int32
	var J, de, df, aG, dg, aH, dh, aI, aJ, di, dj, dk, dl, dm, aK, dn int32
	var do, dp, dq, dr, aL, ds, ac, dt, du, dv, h, i, j, k, l, dw int32
	var dx, dy, dz, dA, dB, K, dC, dD, dE int32
	w = 0
	aM = m.G1
	if aM == 2 {
		goto i
	}
	d = l0
	c = l1
	p = w
	ad = w
j:
	aV = m.G1
	if aV == 2 {
		goto k
	}
	e = w
l:
	a2 = m.G1
	if a2 != 0 {
		goto m
	}
	n = base.B2i32(d == 0)
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	ag = w
	g = p
	f = n
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(e == ai) != 0 {
		goto s
	}
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	a9 = m.G1
	if a9 != 0 {
		goto w
	}
	aj = d + 20
	if g&1 == 0 {
		goto x
	}
	y = aj
y:
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+52)))
	if bc&2 != 0 {
		V = y
		C = c
		D = g
		E = f
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N == 0 {
		X = N
		Y = c
		Z = g
		aa = f
		goto A
	}
	q = N
	ak = base.B2i32(c&1 == 0)
B:
	bd = m.G1
	if ak|bd != 0 {
		goto C
	}
	z = c >> 1
D:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	r = q
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	B = z
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	U = r
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	o = U
	t = B
	u = g
	v = f
b:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	V = o
	C = t
	D = u
	E = v
z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	H = V
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
	X = H
	Y = C
	Z = D
	aa = E
A:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	ac = X
U:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
W:
	dv = m.G1
	if dv == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d = aR
	c = aS
	p = aU
	ad = aT
	goto j
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = l
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	m.StepsLeft = b
	return 0
k:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto l
m:
	n = ad
	goto n
o:
	if n != 0 {
		o = d
		t = c
		u = p
		v = n
		goto b
	}
	if d&3 != 0 {
		o = d
		t = c
		u = p
		v = n
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4&31 != 12 {
		o = d
		t = c
		u = p
		v = n
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = ae & -2
	ag = af
	g = ae
	f = af
	goto p
q:
	L = ag
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27706280 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if ah != 0 {
		L = ah
		goto Y
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27706280)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		h = d
		i = c
		j = g
		k = f
		l = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	q = d
	ak = f
	goto B
x:
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	y = ba
	goto y
C:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	am = c
aa:
	z = am
	goto D
Z:
	m.StepsLeft = b - 1
	bf = Fn7407(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bg = m.G1
	if bg == al {
		h = q
		i = c
		j = g
		k = f
		l = al
		goto a
	}
	am = bf
	goto aa
E:
	bi = m.G1
	if bi == 2 {
		goto ab
	}
	A = q
	O = z
ac:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto ad
	}
	ao = 0
ae:
	if base.B2i32(bp == 0)|base.B2i32(ao == 0) != 0 {
		goto af
	}
	ap = A
ag:
	bz = m.G1
	if bz == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		h = q
		i = z
		j = g
		k = f
		l = 2
		goto a
	}
	r = ar
	goto F
ab:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	bo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = bn
	O = bo
	goto ac
ai:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = P
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = O
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	ar = 0
	goto c
ad:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ao = bw
	goto ae
af:
	P = 0
	m.StepsLeft = b - 1
	bx = Fn2320(m, A, O, P, P)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ai
	}
	ap = bx
	goto ag
ah:
	ar = ap
	goto c
G:
	if r != 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[15]))
		B = bL
		goto H
	}
	m.StepsLeft = b
	return 2
I:
	as = 0
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	s = r
	R = B
	at = as
ak:
	bV = m.G1
	if bV == 2 {
		goto al
	}
	au = as
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	S = at
ao:
	b4 = m.G1
	av = 0
	if base.B2i32(b4 == av)|base.B2i32(au == av) != 0 {
		goto ap
	}
	aw = s
aq:
	b7 = m.G1
	if b7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		h = r
		i = B
		j = g
		k = f
		l = 3
		goto a
	}
	U = ax
	goto J
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	s = bS
	R = bT
	at = bU
	goto ak
as:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	ax = 0
	goto d
al:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	au = b1
	goto am
an:
	m.StepsLeft = b - 1
	b3 = Fn12676(m, s)
	a = m.M
	b = m.StepsLeft
	S = b3
	goto ao
ap:
	m.StepsLeft = b - 1
	b5 = Fn9664(m, s, S, R)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto as
	}
	aw = b5
	goto aq
ar:
	ax = aw
	goto d
K:
	m.StepsLeft = b
	return U
L:
	m.StepsLeft = b - 1
	Fn5077(m, o, 25181723)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		h = o
		i = t
		j = u
		k = v
		l = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cn = m.G1
	if cn == 2 {
		goto at
	}
	F = 25228925
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	W = 0
aw:
	cB = m.G1
	ay = 0
	if base.B2i32(cB == ay)|base.B2i32(W == ay) != 0 {
		goto ax
	}
	G = F
ay:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(W == 1) != 0 {
		goto az
	}
	aA = G
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		h = V
		i = C
		j = D
		k = E
		l = 5
		goto a
	}
	H = aE
	goto P
at:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	F = ct
	goto au
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aD
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aB
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aD
	aE = 0
	goto e
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	W = cA
	goto aw
ax:
	m.StepsLeft = b - 1
	cC = Fn9499(m, F)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aB = F
		aC = 0
		goto f
	}
	G = cC
	goto ay
az:
	m.StepsLeft = b - 1
	cF = Fn10566(m, G)
	a = m.M
	b = m.StepsLeft
	az = 1
	cG = m.G1
	if cG == az {
		aB = G
		aC = az
		goto f
	}
	aA = cF
	goto aA
aB:
	aE = aA
	goto e
Q:
	m.StepsLeft = b - 1
	Fn5036(m, H, 25263504, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		h = H
		i = C
		j = D
		k = E
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cX = m.G1
	if cX == 2 {
		goto aC
	}
	I = 25228925
aD:
	c4 = m.G1
	if c4 == 2 {
		goto aE
	}
	ab = 0
aF:
	db = m.G1
	aF = 0
	if base.B2i32(db == aF)|base.B2i32(ab == aF) != 0 {
		goto aG
	}
	J = I
aH:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	aH = J
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		h = X
		i = Y
		j = Z
		k = aa
		l = 7
		goto a
	}
	ac = aL
	goto U
aC:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	I = c3
	goto aD
h:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aJ
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aK
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aI
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aK
	aL = 0
	goto g
aE:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ab = da
	goto aF
aG:
	m.StepsLeft = b - 1
	dc = Fn9499(m, I)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aI = I
		aJ = 0
		goto h
	}
	J = dc
	goto aH
aI:
	m.StepsLeft = b - 1
	df = Fn10566(m, J)
	a = m.M
	b = m.StepsLeft
	aG = 1
	dg = m.G1
	if dg == aG {
		aI = J
		aJ = aG
		goto h
	}
	aH = df
	goto aJ
aK:
	aL = aH
	goto g
V:
	m.StepsLeft = b - 1
	Fn5036(m, ac, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = ac
		i = Y
		j = Z
		k = aa
		l = 8
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, O, P, Q, R, S, l, T, U, V, W, b, g, v, C, X int32
	var Y, Z, aa, ab, ac, ad, h, ae, n, af, w, d, o, ag, ah, x int32
	var ai, D, E, aj, ak, y, al, am, z, e, F, an, G, i, f, ao int32
	var ap, H, aq, ar, I, as, at, J, au, A, av, aw, K, p, ax, ay int32
	var az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, q, r, s int32
	var t, aL, aM, aN, aO, aP, aQ, u, aR, aS, aT int32
	var j float64
	var k, N int64
	_ = aD
	B = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	b = l0
	g = l1
	v = l2
	C = B
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	h = B
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	n = base.B2i32(g < 67)
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	d = v
	o = n
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	x = g
m:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(h == D) != 0 {
		goto n
	}
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	y = x
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	z = y
	e = d
	F = o
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	i = z
	f = F
u:
	ao = m.G1
	if ao != 0 {
		goto v
	}
	if f != 0 {
		goto b
	}
	if i&44 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = base.B2i32(ap < 32)
w:
	aq = m.G1
	if H|aq == 0 {
		goto x
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	A = i
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	K = A
B:
	p = K
C:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	az = m.G1
	if az == 0 {
		goto F
	}
G:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto b
	}
J:
	aG = m.G1
	if aG == 0 {
		goto K
	}
b:
	aI = m.G1
	if aI == 0 {
		goto L
	}
a:
	m.StepsLeft = c
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = T
	g = W
	v = U
	C = V
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = t
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = c
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = ad
	goto g
h:
	n = C
	goto i
j:
	if n != 0 {
		z = g
		e = v
		F = n
		goto s
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if w&4 != 0 {
		goto a
	}
	d = w
	o = w & 40
	goto k
l:
	if o != 0 {
		y = g
		goto q
	}
	ah = base.B2i32(d&2 == 0)
	if d&2 == 0 {
		goto a
	}
	x = ah
	goto m
n:
	E = 1
	m.StepsLeft = c - 1
	Fn2458(m, b, E)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == E {
		q = x
		r = d
		s = o
		t = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return
r:
	if 69 < uint32(y) {
		goto a
	}
	if d&32 == 0 {
		goto M
	}
N:
	am = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(am)
	m.StepsLeft = c
	return
M:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(j, float64(-9.223372036854775e+18)) == 0 {
		goto O
	}
	k = int64(-9223372036854775807 - 1)
P:
	if k == 9223372036854775807 {
		goto a
	}
	if base.F64_ne(base.F64_convert_i64_s(k), j) != 0 {
		goto a
	}
	N = 0
	if base.B2i32(k == N)&base.B2i32(base.I64_reinterpret_f64(j) < N) != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	goto N
O:
	if base.F64_gt(j, float64(9.223372036854775e+18)) != 0 {
		goto a
	}
	k = base.I64_trunc_sat_f64_s(j)
	goto P
t:
	if z != 66 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	i = G
	f = G & 2
	goto u
v:
	H = f
	goto w
x:
	ar = i & 45
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ar)
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	p = I
	goto C
y:
	m.StepsLeft = c - 1
	at = Fn2312(m, b, 32, 0)
	a = m.M
	c = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		q = i
		r = e
		s = f
		t = J
		goto c
	}
	A = at
	goto z
A:
	if A != 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = aw
	goto B
D:
	m.StepsLeft = c - 1
	Fn2722(m, p, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		q = p
		r = e
		s = f
		t = 2
		goto c
	}
	goto E
F:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(L)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aB = aA&64977 | 514
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aB)
	if e == L {
		goto b
	}
	goto G
H:
	m.StepsLeft = c - 1
	aD = Fn2403(m, b, e)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = p
		r = e
		s = f
		t = 3
		goto c
	}
	goto I
K:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aH)
	goto b
L:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aK = aJ & 65491
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto a
}
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, as, at, au, av, aw, q, ax, ay, az, aA, d, c, n, F, aB int32
	var aC, aD, aE, aF, aG, aH, G, aI, t, u, v, H, w, i, o, I int32
	var aJ, J, K, L, N, O, x, P, Q, r, aK, R, y, aL, S, T int32
	var aM, aN, z, aO, f, A, aP, j, k, U, V, W, aQ, aR, aS, B int32
	var X, aT, Y, Z, aU, aV, C, aa, aW, ab, ac, aX, aY, aZ, ad, ae int32
	var af, ag, p, ah, e, a0, a1, a2, a3, a4, a5, a6, s, a7, a8, a9 int32
	var ai, aj, D, ak, al, am, E, an int64
	var ao, ap, g, aq, h, ar float64
	l = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	d = l0
	c = l1
	n = l2
	F = l
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	G = l
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	w = F
	i = l
	o = l
	I = l
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	r = w
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	y = r
n:
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(G == S) != 0 {
		goto o
	}
	z = d
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	f = z
	A = y
c:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	ah = A
s:
	e = ah
a:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = ax
	c = ay
	n = az
	F = aA
	goto f
u:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = T
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	G = aH
	goto h
i:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	v = t | u
	if v&1 == 0 {
		w = v
		i = t
		o = u
		I = base.B2i32(v&44 == 0)
		goto j
	}
	H = 1
	m.StepsLeft = b
	return t&H - u&H
k:
	if I != 0 {
		r = base.B2i32(w&2 == 0)
		goto l
	}
	J = i & o
	if J&36 != 0 {
		goto v
	}
	if J&8 != 0 {
		goto w
	}
	if o&36 != 0 {
		goto x
	}
	x = 1
	if o&8 == 0 {
		e = x
		goto a
	}
	if i&36 == 0 {
		goto y
	}
	h = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(h, h) != 0 {
		goto z
	}
	if base.F64_lt(h, float64(-9.223372036854776e+18)) != 0 {
		goto A
	}
	if base.F64_ge(h, float64(9.223372036854776e+18)) != 0 {
		e = x
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	an = base.I64_trunc_sat_f64_s(h)
	if E < an {
		e = x
		goto a
	}
	if an < E {
		e = -1
		goto a
	}
	ar = base.F64_convert_i64_s(E)
	if base.F64_gt(ar, h) != 0 {
		goto B
	}
	P = 0
C:
	if base.F64_gt(h, ar) != 0 {
		goto D
	}
	Q = P
E:
	m.StepsLeft = b
	return Q
v:
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	if !(ai < aj) {
		m.StepsLeft = b
		return base.B2i32(aj < ai)
	}
	m.StepsLeft = b
	return -1
w:
	ao = *(*float64)(unsafe.Add(a, uint32(d)))
	ap = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(ao, ap) == 0 {
		m.StepsLeft = b
		return base.F64_gt(ao, ap)
	}
	m.StepsLeft = b
	return -1
x:
	if i&8 != 0 {
		goto F
	}
	O = -1
	if i&36 == 0 {
		e = O
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	if al < am {
		e = O
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(am < al)
F:
	K = 1
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		e = K
		goto a
	}
	if base.F64_lt(g, float64(-9.223372036854776e+18)) != 0 {
		e = K
		goto a
	}
	L = -1
	if base.F64_ge(g, float64(9.223372036854776e+18)) != 0 {
		e = L
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	ak = base.I64_trunc_sat_f64_s(g)
	if D < ak {
		e = L
		goto a
	}
	if ak < D {
		e = 1
		goto a
	}
	aq = base.F64_convert_i64_s(D)
	if base.F64_gt(g, aq) != 0 {
		goto G
	}
	N = base.F64_gt(aq, g)
H:
	m.StepsLeft = b
	return N
G:
	N = -1
	goto H
y:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b
	return -1
A:
	m.StepsLeft = b
	return -1
B:
	P = -1
	goto C
D:
	Q = 1
	goto E
m:
	if r != 0 {
		f = d
		A = r
		goto c
	}
	if o&2 == 0 {
		goto I
	}
	if i&2 == 0 {
		goto J
	}
	R = base.B2i32(n == 0)
	if n == 0 {
		f = d
		A = R
		goto c
	}
	y = R
	goto n
I:
	m.StepsLeft = b
	return 1
J:
	m.StepsLeft = b
	return -1
o:
	T = 0
	m.StepsLeft = b - 1
	aM = Fn2793(m, d, c, n, T)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto u
	}
	z = aM
	goto p
q:
	m.StepsLeft = b
	return z
r:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if (U|V)&1024 != 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k < j {
		goto L
	}
	ad = j
M:
	m.StepsLeft = b - 1
	ae = Fn12326(m, aY, aZ, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto N
	}
	af = k - j
O:
	ag = af
P:
	p = ag
b:
	ah = p
	goto s
K:
	W = V & 1024
	if W&U != 0 {
		goto Q
	}
	if W != 0 {
		goto R
	}
	if k <= 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = aV
	aa = k
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aW == 0 {
		goto T
	}
	p = 1
	goto b
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aQ - aR
	goto b
R:
	if 0 < j {
		goto U
	}
V:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aU - j
	goto b
U:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aS
	X = j
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aT != 0 {
		ag = -1
		goto P
	}
	Y = 1
	Z = X - Y
	if Z != 0 {
		B = B + Y
		X = Z
		goto W
	}
	goto V
d:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	p = k - aX
	goto b
T:
	ab = 1
	ac = aa - ab
	if ac != 0 {
		C = C + ab
		aa = ac
		goto S
	}
	goto d
L:
	ad = k
	goto M
N:
	af = ae
	goto O
t:
	m.StepsLeft = b
	return e
}
func Fn2830(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, d, e, H int32
	var I, J, K, aj, ak, al, am, an, ao, ap, k, aq, ar, L, N, as int32
	var O, at, au, P, Q, b, l, R, s, C, av, aw, t, n, ax, S int32
	var ay, az, h, aA, o, p, aB, aC, u, aD, aE, T, aF, U, aG, v int32
	var aH, aI, aJ, q, aK, V, aL, aM, aN, aO, r, aP, aQ, D, E, F int32
	var W, aR, G, X, aS, aT, w, aU, x, y, z, A, B, aV, aW, aX int32
	var aY, aZ, a0, i, a1, a2, a3 int32
	var a4, a5, j int64
	f = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	e = l1
	H = f
	I = f
	J = f
	K = f
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	k = f
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	b = H
	l = I
	R = f
	s = J
	C = K
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	t = l
	n = s
k:
	ax = m.G1
	S = 0
	if base.B2i32(ax == S)|base.B2i32(k == S) != 0 {
		goto l
	}
	h = t
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
o:
	o = h
	p = n
c:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	u = e
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	U = u
s:
	aG = m.G1
	if aG != 0 {
		goto t
	}
	v = b + 8
u:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	q = o
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	G = d
	X = v
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	w = q
b:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = ad
	e = ae
	H = af
	I = ag
	J = ai
	K = ah
	goto e
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	m.StepsLeft = c
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto g
h:
	ar = m.G0
	L = ar + -64
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = as
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(au)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	b = L
	l = O
	R = base.B2i32(Q == 0)
	s = Q
	C = P
	goto i
j:
	if R != 0 {
		o = l
		p = s
		goto c
	}
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+48)))
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(l)+36)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4 * a5
	aw = *(*int32)(unsafe.Add(a, uint32(s)+40))
	t = b + 8
	n = aw
	goto k
l:
	m.StepsLeft = c - 1
	ay = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, C, 11, t)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = d
		y = e
		z = t
		A = n
		B = 0
		goto a
	}
	h = ay
	goto m
n:
	if h == 12 {
		o = h
		p = n
		goto c
	}
	if h != 0 {
		w = h
		goto b
	}
	goto o
p:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	u = b + 8
	goto q
r:
	m.StepsLeft = c - 1
	aE = Fn2333(m, u, 2147483647)
	a = m.M
	c = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		x = d
		y = u
		z = o
		A = p
		B = T
		goto a
	}
	U = aE
	goto s
t:
	v = U
	goto u
v:
	m.StepsLeft = c - 1
	aI = Fn2370(m, v)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		x = d
		y = v
		z = o
		A = p
		B = 2
		goto a
	}
	q = aI
	goto w
x:
	if q == 0 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	r = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if aP != 0 {
		w = q
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+108))
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = aQ + 1
	D = *(*int32)(unsafe.Add(a, uint32(r)+96))
	if D != 0 {
		goto D
	}
	W = D
E:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+228))
	G = aR
	X = W
	goto y
C:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(V)+24)))
	aM = aL & 65533
	*(*uint16)(unsafe.Add(a, uint32(V)+24)) = uint16(aM)
	w = 0
	goto b
D:
	E = D
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if F != 0 {
		E = F
		goto F
	}
	W = F
	goto E
z:
	m.StepsLeft = c - 1
	Fn2572(m, G, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		x = G
		y = X
		z = q
		A = p
		B = 3
		goto a
	}
	goto A
B:
	m.G0 = b - -64
	m.StepsLeft = c
	return w
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, Q, R, S, T, i, U, V, W, X, Y, g, f, c, B int32
	var C, Z, aa, ab, ac, ad, ae, af, h, ag, ah, ai, p, q, aj, D int32
	var ak, al, e, am, an, r, ao, E, ap, aq, w, ar, as, F, G, at int32
	var au, av, H, s, d, aw, ax, ay, az, aA, aB, I, J, x, aC, aD int32
	var aE, y, aF, aG, t, aH, aI, u, aJ, aK, aL, z, aM, aN, aO, aP int32
	var aQ, K, L, N, O, aR, aS, A, aT, aU, aV, j, k, l, n, aW int32
	var aX, aY, aZ, a0, a1, o, a2, a3, a4 int32
	_, _ = aN, aP
	v = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	g = l0
	f = l1
	c = l2
	B = v
	C = v
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = v
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	p = B
	q = C
h:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(h == D) != 0 {
		goto i
	}
	e = p
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	r = g
l:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	w = r
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	s = w
	d = f
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	x = s
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	y = x
b:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	t = y
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	u = t
A:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	z = d
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	L = u
E:
	N = L
	O = z
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	A = N
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = U
	f = Y
	c = V
	B = W
	C = X
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = n
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = af
	goto f
g:
	if c != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(f)))
		ai = *(*int32)(unsafe.Add(a, uint32(c)))
		p = ai
		q = ah
		goto h
	}
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b - 1
	ak = Fn3168(m, g, f, p, q)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		j = g
		k = f
		l = p
		n = 0
		goto a
	}
	e = ak
	goto j
k:
	if e != 0 {
		w = g
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	r = an
	goto l
m:
	m.StepsLeft = b - 1
	Fn2831(m, r, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	ap = m.G1
	if ap == E {
		j = r
		k = f
		l = e
		n = E
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return f
q:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	F = as * 48
	if F != 0 {
		goto L
	}
M:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	av = at | au&64
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(av)
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	s = base.B2i32(H == 0)
	d = H
	goto r
L:
	G = 8
	base.MemoryCopy(m, e+q*48+G, c+G, F)
	goto M
s:
	if s != 0 {
		y = s
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ax) <= uint32(c) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ay) <= uint32(c) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aB
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return e
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(d)+552))
	J = base.B2i32(I == 0)
	if I == 0 {
		y = J
		goto b
	}
	x = J
	goto t
O:
	az = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn2242(m, d, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = x
		k = d
		l = e
		n = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return e
x:
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	t = base.B2i32(aG == 0)
	goto y
z:
	if t != 0 {
		N = t
		O = d
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	u = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = u
		k = d
		l = e
		n = 3
		goto a
	}
	z = aK
	goto C
D:
	aN = 28480488
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aO - z
	aP = 28480524
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	K = aQ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = K
	L = K
	goto E
G:
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	A = aS
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = A
		k = O
		l = e
		n = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return e
}
func Fn3043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bd, be, bf, bg, bh, g, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var G, c, X, Y, Z, aa, ab, ac, ad, br, bs, bt, bu, bv, bw, bx int32
	var ae, by, bz, af, H, o, bA, w, bB, bC, ag, bD, ah, ai, x, aj int32
	var ak, p, q, al, bE, am, an, y, I, r, bF, ao, n, bG, bH, ap int32
	var J, bI, aq, ar, bJ, bK, bL, bM, as, at, K, bN, au, bO, z, A int32
	var B, bP, bQ, av, L, aw, ax, bR, ay, bS, bT, bU, h, s, C, bV int32
	var bW, bX, f, az, D, aA, bY, aB, aC, N, bZ, aD, aE, O, b0, aF int32
	var P, b1, aG, aH, Q, b2, aI, aJ, R, b3, aK, S, b4, aL, aM, aN int32
	var T, b5, aO, i, j, b6, b7, u, b8, U, E, aP, V, aQ, e, W int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b9, a0, t, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, k, cj, ck, cl, a1 int32
	var v, F, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, d, bc int64
	l = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	G = l0
	c = l1
	X = l
	Y = l
	Z = l
	aa = l
	ab = l
	ac = l
	ad = l
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	ae = l
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	H = Z
	o = aa
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	ah = H
	ai = ab
	x = ad
p:
	aj = X
	ak = Y
	p = ah
	q = ai
	al = ac
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto r
	}
	y = aj
	I = ak
	r = al
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	K = I
u:
	bN = m.G1
	au = 0
	if base.B2i32(bN == au)|base.B2i32(ae == au) != 0 {
		goto v
	}
w:
	z = K
	A = q
	B = r
f:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	av = z
y:
	L = av
	aw = A
	ax = B
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
d:
	cc = m.G1
	if cc == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	G = bi
	c = bj
	X = bq
	Y = bk
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	goto j
F:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = y
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 36
	m.StepsLeft = b
	return
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ae = bx
	goto l
m:
	bz = m.G0
	af = bz - 16
	m.G0 = af
	H = base.B2i32(c == 0)
	o = af
	goto n
o:
	if H != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bB == 48 {
		goto G
	}
	ag = 0
H:
	bD = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bD)
	ah = w - 1
	ai = w
	x = ag
	goto p
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	ag = base.B2i32(bC&223 == 88)
	goto H
r:
	am = p + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	y = am
	I = an
	r = base.B2i32(an == 95)
	goto s
t:
	if r == 0 {
		goto I
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == 0 {
		goto J
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))))
	if bK&8 == 0 {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[21]))))
	as = bM & 8
	if as != 0 {
		z = as
		A = q
		B = r
		goto f
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	K = at
	goto u
I:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	ao = q + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bG = base.B2i32(n == 46)
	if n == 46 {
		J = bG
		goto h
	}
	bH = base.B2i32(n == 101)
	if n == 101 {
		J = bH
		goto h
	}
	ap = base.B2i32(n != 69)
	if n != 69 {
		L = n
		aw = ao
		ax = ap
		goto z
	}
	J = ap
h:
	bI = 154
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bI)
	z = n
	A = ao
	B = J
	goto f
J:
	if uint32((aq-58)&255) < 246 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	bJ = base.B2i32(uint32((ar-58)&255) < 246)
	if uint32((ar-58)&255) < 246 {
		goto g
	}
	z = bJ
	A = q
	B = r
	goto f
v:
	m.StepsLeft = b - 1
	Fn2311(m, G, 25372614, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto F
	}
	goto w
x:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	av = bQ
	goto y
A:
	ay = L & 255
	if ay != 0 {
		aj = ay
		ak = L
		p = y
		q = aw
		al = ax
		goto q
	}
	goto B
C:
	if x != 0 {
		goto K
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bU != 156 {
		goto d
	}
L:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = 0
	v = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C == 45 {
		goto M
	}
	switch C - 43 {
	case 0:
		goto N
	default:
		U = h
		E = C
		a2 = v
	case 5:
		goto O
	}
P:
	if uint32((E-58)&255) < 246 {
		t = s
		goto c
	}
	if E&255 == 48 {
		goto Q
	}
	e = U
	W = E
R:
	if 10 <= uint32((W-48)&255) {
		d = v
		goto a
	}
	a3 = base.I64_extend_i32_u(W) & 15
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((aR-48)&255) {
		d = a3
		goto a
	}
	a4 = a3*10 + base.I64_extend_i32_u(aR)&15
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((aS-48)&255) {
		d = a4
		goto a
	}
	a5 = a4*10 + base.I64_extend_i32_u(aS)&15
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 9 < uint32((aT-48)&255) {
		d = a5
		goto a
	}
	a6 = a5*10 + base.I64_extend_i32_u(aT)&15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 9 < uint32((aU-48)&255) {
		d = a6
		goto a
	}
	a7 = a6*10 + base.I64_extend_i32_u(aU)&15
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 9 < uint32((aV-48)&255) {
		d = a7
		goto a
	}
	a8 = a7*10 + base.I64_extend_i32_u(aV)&15
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if 9 < uint32((aW-48)&255) {
		d = a8
		goto a
	}
	a9 = a8*10 + base.I64_extend_i32_u(aW)&15
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if 9 < uint32((aX-48)&255) {
		d = a9
		goto a
	}
	ba = a9*10 + base.I64_extend_i32_u(aX)&15
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 9 < uint32((aY-48)&255) {
		d = ba
		goto a
	}
	bb = ba*10 + base.I64_extend_i32_u(aY)&15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 9 < uint32((aZ-48)&255) {
		d = bb
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if uint32((b9-48)&255) < 10 {
		t = s
		goto c
	}
	d = bb*10 + base.I64_extend_i32_u(aZ)&15
a:
	if 2147483647 < d+a2 {
		t = s
		goto c
	}
	if C == 45 {
		goto S
	}
	bc = d
T:
	a0 = base.I32_wrap_i64(bc)
U:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = a0
	t = 1
c:
	if t == 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cb | 2048
	goto d
K:
	bT = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
	goto L
e:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	U = u
	E = b8
	a2 = F
	goto P
M:
	u = h + 1
	F = -1
	goto e
N:
	u = h + 1
	F = v
	goto e
O:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bV|32 != 120 {
		u = h
		F = v
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[21]))))
	if bX&8 == 0 {
		u = h
		F = v
		goto e
	}
	f = h
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = f + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if D == 48 {
		f = az
		goto V
	}
	aA = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[21]))))
	if bY&8 == aA {
		i = aA
		j = s
		goto b
	}
	aB = 1
	aC = (int32(uint32(base.I32_extend8_s(D<<(uint(aB)%32)))>>7)&9 + D) & 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[21]))))
	if bZ&8 == 0 {
		i = aC
		j = aB
		goto b
	}
	aD = 4
	aE = (int32(uint32(base.I32_extend8_s(N<<1))>>7)&9+N)&15 | aC<<(uint(aD)%32)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+aD))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[21]))))
	if b0&8 == 0 {
		goto W
	}
	aF = (int32(uint32(base.I32_extend8_s(O<<1))>>7)&9+O)&15 | aE<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[21]))))
	if b1&8 == 0 {
		i = aF
		j = 3
		goto b
	}
	aG = 4
	aH = (int32(uint32(base.I32_extend8_s(P<<1))>>7)&9+P)&15 | aF<<(uint(aG)%32)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[21]))))
	if b2&8 == 0 {
		i = aH
		j = aG
		goto b
	}
	aI = 7
	aJ = (int32(uint32(base.I32_extend8_s(Q<<1))>>(uint(aI)%32))&9+Q)&15 | aH<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+aI))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[21]))))
	if b3&8 == 0 {
		goto X
	}
	aK = (int32(uint32(base.I32_extend8_s(R<<1))>>7)&9+R)&15 | aJ<<4
	a1 = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[21]))))
	if b4&a1 == 0 {
		i = aK
		j = 6
		goto b
	}
	aL = 7
	aM = 9
	aN = (int32(uint32(base.I32_extend8_s(S<<1))>>(uint(aL)%32))&aM+S)&15 | aK<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+aM))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[21]))))
	if b5&8 == 0 {
		i = aN
		j = aL
		goto b
	}
	aO = aN << 4
	if aO < 0 {
		t = s
		goto c
	}
	i = aO | (int32(uint32(base.I32_extend8_s(T<<1))>>7)&9+T)&15
	j = 8
b:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(az+j+1))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[21]))))
	if b7&8 == 0 {
		a0 = i
		goto U
	}
	t = s
	goto c
W:
	i = aE
	j = 2
	goto b
X:
	i = aJ
	j = 5
	goto b
Q:
	aP = U
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = aP + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aQ == 48 {
		aP = V
		goto Y
	}
	e = V
	W = aQ
	goto R
S:
	bc = 0 - d
	goto T
D:
	m.G0 = o + 16
	goto E
}
func Fn3173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aS, aT, aU, aV, aW, c, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, j, u, ai, aj, Q, R, S, T, ak, al, U, V, a9 int32
	var ba, bb, bc, bd, be, bf, p, bg, bh, W, bi, X, v, w, x, k int32
	var bj, am, an, bk, bl, f, bm, Y, bn, bo, ao, ap, aq, ar, as, g int32
	var at, l, n, q, au, bp, av, aw, bq, r, h, o, br, ax, bs, bt int32
	var ay, bu, Z, bv, az, bw, bx, y, by, aa, bz, bA, bB, bC, bD, z int32
	var bE, bF, bG, bH, A, i, s, aA, bI, bJ, bK, bL, bM, bN, bO, ab int32
	var bP, bQ, aB, t, aC, aD, bR, aE, bS, bT, B, bU, aF, aG, bV, ac int32
	var aH, bW, bX, bY, bZ, b0, ad, ae, b1, b2, aI, b3, aJ, C, b4, aK int32
	var aL, aM, b5, b6, b7, b8, b9, ca, D, cb, cc, cd, aN, ce, E, cf int32
	var cg, af, ch, ag, F, ci, cj, ck, aO, cl, aP, aQ, cm, cn, aR, ah int32
	var co, cp, G, H, I, J, K, L, N, O, P, cq, cr, cs, ct, cu int32
	var cv, d, cw, cx, cy int32
	e = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	j = l0
	u = l1
	ai = e
	aj = e
	Q = e
	R = e
	S = e
	T = e
	ak = e
	al = e
	U = e
	V = e
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	p = e
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	v = ai
	w = aj
	x = ak
	k = al
k:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(p == am) != 0 {
		goto l
	}
	f = R
m:
	bm = m.G1
	if bm != 0 {
		goto n
	}
	Y = base.B2i32(f == 0)
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	ao = Y
	ap = w
	aq = S
	ar = T
q:
	as = ao
	g = ap
	at = Q
	l = aq
	n = ar
	q = U
	au = V
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto s
	}
	r = as
	h = at
	o = au
t:
	br = m.G1
	if r != 0 {
		goto u
	}
	ax = 1
v:
	if ax != 0 {
		goto w
	}
	az = r
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	y = az
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	E = y
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	ag = E
	F = q
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(p == 3) != 0 {
		goto E
	}
	aO = h
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
H:
	aP = ag
	aQ = F
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
b:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 48
	aW = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aX
	u = a8
	ai = aY
	aj = aZ
	Q = a0
	R = a1
	S = a2
	T = a3
	ak = a4
	al = a5
	U = a6
	V = a7
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 48
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto i
j:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if W != 0 {
		goto L
	}
	X = 0
M:
	v = X + 1
	w = W
	x = bh
	k = X
	goto k
L:
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bi
	goto M
l:
	an = 1
	m.StepsLeft = b - 1
	bk = Fn3174(m, x, v, an)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == an {
		G = v
		H = w
		I = Q
		J = R
		K = S
		L = T
		N = U
		O = V
		P = 0
		goto a
	}
	f = bk
	goto m
n:
	Y = v
	goto o
p:
	if Y != 0 {
		goto b
	}
	bo = base.B2i32(k <= 0)
	if k <= 0 {
		goto b
	}
	ao = bo
	ap = w + 16
	aq = f + 20
	ar = 0
	goto q
s:
	av = g - 8
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+5)))
	r = base.B2i32(bq&2 == 0)
	h = aw
	o = av
	goto t
u:
	ax = br
	goto v
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 1) != 0 {
		goto N
	}
	Z = r
O:
	bv = m.G1
	if bv == 0 {
		aP = Z
		aQ = q
		goto I
	}
	az = Z
	goto x
N:
	m.StepsLeft = b - 1
	bt = Fn2514(m, j, h)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bu = m.G1
	if bu == ay {
		G = r
		H = g
		I = h
		J = f
		K = l
		L = n
		N = q
		O = o
		P = ay
		goto a
	}
	Z = bt
	goto O
y:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	y = bx - 1
	goto z
A:
	aa = 0
	bz = m.G1
	if bz == 2 {
		goto P
	}
	A = j
	i = u
	s = y
	aA = aa
Q:
	bI = m.G1
	if bI == 2 {
		goto R
	}
	ab = aa
S:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+44))
	t = aB
	aC = base.B2i32(aB == 0)
U:
	if aC != 0 {
		goto V
	}
	aD = 1
W:
	if aD != 0 {
		goto X
	}
	aG = t
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	ad = i
	ae = aG
aa:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ab == 1) != 0 {
		goto ab
	}
	aJ = ae
ac:
	C = aJ
c:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		G = y
		H = g
		I = h
		J = f
		K = l
		L = n
		N = q
		O = o
		P = 2
		goto a
	}
	E = aN
	goto B
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bE
	i = bF
	s = bG
	aA = bH
	goto Q
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aM
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aL
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aN = 0
	goto d
R:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ab = bO
	goto S
T:
	t = aA
	aC = aa
	goto U
V:
	aD = bP
	goto W
X:
	bR = m.G1
	aE = 0
	if base.B2i32(bR == aE)|base.B2i32(ab == aE) != 0 {
		goto ae
	}
	B = t
af:
	bU = m.G1
	if B != 0 {
		goto ag
	}
	aF = 1
ah:
	if aF == 0 {
		C = B
		goto c
	}
	aG = B
	goto Y
ae:
	m.StepsLeft = b - 1
	bS = Fn3175(m, A, t, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aK = i
		aL = t
		aM = 0
		goto e
	}
	B = bS
	goto af
ag:
	aF = bU
	goto ah
Z:
	ac = 0
	aH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bW <= s {
		C = ac
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if bX&2 != 0 {
		goto ai
	}
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(aH+s<<4+8)))
	ad = b0
	ae = ac
	goto aa
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 0 {
		C = ac
		goto c
	}
	goto aj
ab:
	m.StepsLeft = b - 1
	b2 = Fn2514(m, A, ad)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b3 = m.G1
	if b3 == aI {
		aK = ad
		aL = ae
		aM = aI
		goto e
	}
	aJ = b2
	goto ac
ad:
	aN = C
	goto d
C:
	if E == 0 {
		goto ak
	}
	af = E
al:
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	F = ch
	goto D
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = cg
	goto al
E:
	m.StepsLeft = b - 1
	cj = Fn3323(m, j, h, F)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = ag
		H = g
		I = h
		J = f
		K = l
		L = n
		N = F
		O = o
		P = 3
		goto a
	}
	aO = cj
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(n+cn))) = uint8(aR)
	ah = n + 1
	co = base.B2i32(ah != k)
	if ah != k {
		as = co
		g = g + 16
		at = aR
		l = l + 4
		n = ah
		q = aQ
		au = o
		goto r
	}
	goto b
K:
	m.StepsLeft = b
	return f
}
func Fn3208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var c, e, p, B, T, U, V, j, k, aF, aG, aH, aI, aJ, aK, aL int32
	var q, aM, aN, W, X, r, h, n, aO, aP, s, aQ, Y, aR, aS, b int32
	var aT, Z, aU, aV, aW, aa, t, u, v, aX, aY, ab, aZ, a0, ac, ad int32
	var ae, af, C, a1, w, ag, D, E, F, a2, a3, x, y, a4, ah, ai int32
	var aj, ak, al, am, an, ao, a5, z, G, o, H, I, J, a6, a7, K int32
	var a8, ap, a9, ba, aq, A, bb, L, N, O, P, Q, R, S, bc, bd int32
	var be, bf, bg, bh, g, bi, bj, bk int32
	var l int64
	i = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	c = l0
	e = l1
	p = l2
	B = l3
	T = i
	U = i
	V = i
	j = i
	k = i
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	q = i
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	r = T
	h = U
	n = V
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	s = r
k:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(q == Y) != 0 {
		goto l
	}
	b = s
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	t = h
	u = j
	v = k
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
q:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	ad = c
	ae = t
u:
	af = ad
	C = ae
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	w = af
	ag = b
	D = C
	E = u
	F = v
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ah = e
	ai = ag
z:
	aj = w
	ak = ah
	al = ai
	am = D
	an = E
	ao = F
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	z = aj
	G = ak
	o = al
	H = am
	I = an
	J = ao
c:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	K = z
D:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
	aq = o
F:
	A = aq
a:
	bb = m.G1
	if bb == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aw
	e = aE
	p = ax
	B = ay
	T = az
	U = aA
	V = aB
	j = aC
	k = aD
	goto e
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = S
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = R
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 36
	m.StepsLeft = d
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = aL
	goto g
h:
	aN = m.G0
	W = aN - 16
	m.G0 = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = X
	h = base.B2i32(X == 177)
	n = W
	goto i
j:
	if h != 0 {
		w = c
		ag = r
		D = h
		E = j
		F = k
		goto x
	}
	if r == 139 {
		aP = *(*int32)(unsafe.Add(a, uint32(c)))
		s = aP
		goto k
	}
	z = c
	G = e
	o = e
	H = h
	I = j
	J = k
	goto c
l:
	m.StepsLeft = d - 1
	aR = Fn2267(m, s, 52)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		L = c
		N = e
		O = s
		P = h
		Q = j
		R = k
		S = 0
		goto b
	}
	b = aR
	goto m
n:
	if b == 0 {
		aj = c
		ak = e
		al = b
		am = h
		an = j
		ao = k
		goto A
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aU = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aU)
	aV = 178
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	t = 131072
	u = aa
	v = base.B2i32(Z < aa)
	goto o
p:
	if v != 0 {
		af = c
		C = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	goto q
r:
	m.StepsLeft = d - 1
	Fn2311(m, c, 25360198, n)
	a = m.M
	d = m.StepsLeft
	ab = 1
	aZ = m.G1
	if aZ == ab {
		L = c
		N = e
		O = b
		P = t
		Q = u
		R = v
		S = ab
		goto b
	}
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = ac
	ae = ac | 131072
	goto u
w:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	A = b
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = a3 + p<<4 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+242)))
	if 2 <= uint32(a4) {
		goto H
	}
	if y != 0 {
		z = w
		G = x
		o = y
		H = D
		I = E
		J = F
		goto c
	}
	ah = x
	ai = y
	goto z
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	A = y
	goto a
B:
	A = 0
	goto a
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	K = a7
	goto D
E:
	ap = 0
	m.StepsLeft = d - 1
	a9 = Fn3070(m, K, o, ap, ap)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		L = K
		N = G
		O = o
		P = H
		Q = I
		R = J
		S = 2
		goto b
	}
	aq = a9
	goto F
G:
	m.G0 = n + 16
	m.StepsLeft = d
	return A
}
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, c, j, n int32
	var K, L, N, av, aw, ax, ay, az, aA, aB, o, aC, aD, O, P, p int32
	var q, d, aE, h, y, Q, R, aF, S, T, U, V, z, W, aG, f int32
	var r, s, aH, X, aI, aJ, t, aK, Y, aL, aM, Z, aN, A, aa, B int32
	var aO, ab, C, k, u, aP, ac, aQ, ad, ae, aR, af, e, aS, aT, ag int32
	var aU, v, aV, w, D, aW, x, E, ah, F, aX, aY, aZ, a0, ai, aj int32
	var a1, G, H, I, J, a2, a3, a4, a5, a6, a7, i, a8, a9, ba int32
	l = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	c = l0
	j = l1
	n = l2
	K = l
	L = l
	N = l
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	o = l
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	p = K
	q = L
	d = N
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	f = j
	r = p
	s = q
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	t = r
o:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(o == Y) != 0 {
		goto p
	}
	Z = t
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
	aa = Z
s:
	B = aa
c:
	aO = m.G1
	if aO != 0 {
		goto t
	}
	ab = f
u:
	C = f
	k = ab
	u = s
d:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	e = C
w:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	v = u
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	E = e
	ah = k
	F = v
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
C:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	ai = F
E:
	aj = ai
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ap
	j = au
	n = aq
	K = ar
	L = as
	N = at
	goto g
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = J
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = aB
	goto i
j:
	aD = m.G0
	O = aD - 32
	m.G0 = O
	P = 0
	p = P
	q = base.B2i32(j == P)
	d = O
	goto k
l:
	if q != 0 {
		C = j
		k = p
		u = q
		goto d
	}
	h = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y&532480 == 0 {
		W = y
		goto e
	}
	Q = 0
	R = base.B2i32(y&524288 == Q)
	if R == Q {
		goto I
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	T = base.B2i32(S != 114)
	if S != 114 {
		W = T
		goto e
	}
	U = T
	V = h + 12
J:
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	if z != 0 {
		h = z
		goto H
	}
	C = z
	k = p
	u = U
	goto d
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	f = h
	r = base.B2i32(aG&128 == 0)
	s = W
	goto m
I:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = R
	V = aF + 8
	goto J
n:
	if r != 0 {
		B = r
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aI = base.B2i32(X == 176)
	if X == 176 {
		B = aI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1432
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1433
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(aJ)
	t = d + 4
	goto o
p:
	m.StepsLeft = b - 1
	aL = Fn2466(m, t, f)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		G = f
		H = t
		I = s
		J = 0
		goto a
	}
	Z = aL
	goto q
r:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if A != 0 {
		E = f
		ah = A
		F = s
		goto A
	}
	aa = A
	goto s
t:
	ab = B
	goto u
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ac == 0 {
		goto K
	}
	ae = ac - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ae)
	aR = *(*int32)(unsafe.Add(a, uint32(ae&255<<2+c)+132))
	af = aR
L:
	e = af
	goto w
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	af = ad
	goto L
x:
	m.StepsLeft = b - 1
	aT = Fn3216(m, c, k, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aU = m.G1
	if aU == ag {
		G = e
		H = k
		I = u
		J = ag
		goto a
	}
	v = aT
	goto y
z:
	if e == v {
		goto M
	}
	w = 0
	if e == w {
		x = w
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(D) {
		x = w
		goto b
	}
	aW = D + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(D<<2+c)+132)) = e
	x = w
b:
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	aj = v
	goto F
M:
	x = e
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn3274(m, c, E, -1)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = E
		H = ah
		I = F
		J = 2
		goto a
	}
	ai = aZ
	goto E
G:
	m.G0 = d + 32
	m.StepsLeft = b
	return aj
}
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, g, i, u, v, G, H, I, J, K, L, al, am, an, ao, ap int32
	var aq, ar, j, as, at, N, O, au, B, c, h, C, av, aw, ax, ay int32
	var az, aA, w, x, y, D, aB, P, aC, aD, l, aE, k, aF, n, aG int32
	var aH, Q, aI, o, aJ, aK, z, aL, aM, aN, R, E, A, aO, aP, aQ int32
	var aR, S, p, aS, aT, aU, aV, T, U, V, aW, F, aX, q, r, s int32
	var t, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	g = l0
	i = l1
	u = l2
	v = l3
	G = f
	H = f
	I = f
	J = f
	K = f
	L = f
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	j = f
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	B = G
	c = H
	h = I
	C = J
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	w = B
	x = C
	y = K
	D = L
j:
	aB = m.G1
	P = 0
	if base.B2i32(aB == P)|base.B2i32(j == P) != 0 {
		goto k
	}
	l = w
l:
	aE = m.G1
	if aE != 0 {
		goto m
	}
	k = base.B2i32(l != 1)
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	n = i
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	o = l
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	z = n
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	R = o
v:
	E = z
	A = R
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	S = E
	p = A
C:
	aS = m.G1
	if aS|p&-3 == 0 {
		F = p
		goto b
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	aV = m.G1
	if aV != 0 {
		goto F
	}
	T = 1
G:
	U = p
	V = T
H:
	aW = m.G1
	if aW == 0 {
		goto I
	}
J:
	F = U
b:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 40
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ab
	i = ak
	u = ac
	v = ad
	G = ae
	H = af
	I = ag
	J = ah
	K = ai
	L = aj
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 40
	m.StepsLeft = b
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	j = ar
	goto f
g:
	at = m.G0
	N = at - 48
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O)+201)))
	B = 0
	c = N
	h = O
	C = au
	goto h
i:
	if C != 0 {
		F = B
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+v<<4)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+280))
	az = *(*int32)(unsafe.Add(a, uint32(h)+388))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+392))
	w = aA
	x = ax
	y = ay
	D = az
	goto j
k:
	m.StepsLeft = b - 1
	aC = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, w, 20, i, u, x, y)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		q = i
		r = w
		s = y
		t = 0
		goto a
	}
	l = aC
	goto l
m:
	k = y
	goto n
o:
	if k != 0 {
		S = i
		p = l
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	n = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	aH = Fn2272(m, 25201130, n)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		q = n
		r = l
		s = k
		t = Q
		goto a
	}
	o = aH
	goto r
s:
	if v == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	z = c + 16
	goto t
L:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aK < 3 {
		E = n
		A = o
		goto w
	}
	goto M
u:
	m.StepsLeft = b - 1
	aM = Fn2272(m, 25166063, z)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		q = z
		r = o
		s = k
		t = 2
		goto a
	}
	R = aM
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto y
z:
	m.StepsLeft = b - 1
	Fn2311(m, g, 25287235, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = E
		r = A
		s = k
		t = 3
		goto a
	}
	goto A
B:
	U = 1
	V = 23
	goto H
D:
	m.StepsLeft = b - 1
	Fn2311(m, g, 25229930, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		q = S
		r = p
		s = k
		t = 4
		goto a
	}
	goto E
F:
	T = h
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	goto J
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return F
}
func Fn3458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, d, c, I int32
	var J, K, L, aP, aQ, aR, aS, aT, aU, aV, v, aW, N, aX, w, g int32
	var O, aY, P, aZ, x, Q, a0, k, y, z, a1, R, S, T, e, U int32
	var a2, V, a3, W, X, a4, Y, l, A, B, a5, Z, a6, a7, a8, a9 int32
	var n, o, p, ba, aa, ab, bb, bc, C, bd, ac, ad, ae, af, be, bf int32
	var bg, bh, bi, ag, bj, q, ah, ai, D, r, s, aj, bk, bl, bm, ak int32
	var E, F, t, al, am, an, ao, ap, aq, ar, G, as, at, bn, bo, bp int32
	var u, H, bq, br, au, bs, av, bt, aw, j, bu, ax, ay, az, aA, aB int32
	var aC, aD, bv, bw, bx, by, bz, bA, h, bB, bC, bD int32
	i = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	d = l0
	c = l1
	I = i
	J = i
	K = i
	L = i
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	v = i
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	w = I
	g = J
	O = K
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	k = w
	y = O
	z = L
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	R = y
n:
	S = k
	T = g
	e = R
	U = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	l = S
	A = T
	B = U
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	n = l
	o = A
	p = B
s:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(v == aa) != 0 {
		goto t
	}
	C = n
u:
	bd = m.G1
	if C != 0 {
		goto v
	}
	ac = 1
w:
	if ac == 0 {
		j = o
		goto a
	}
	ad = C
	ae = o
	af = p
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	an = ad
	ao = ae
	ap = e
	aq = af
z:
	ar = an
	G = ao
	as = ap
	at = aq
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	u = d
	H = c
C:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(v == 1) != 0 {
		goto D
	}
	av = u
E:
	bt = m.G1
	if bt != 0 {
		goto F
	}
	aw = base.B2i32(av == 0)
G:
	j = aw
a:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aJ
	c = aO
	I = aK
	J = aL
	K = aM
	L = aN
	goto f
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aD
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aC
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = b
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	v = aV
	goto h
i:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	w = base.B2i32(N != aX)
	g = 0
	O = N
	goto j
k:
	if w != 0 {
		j = g
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if P != aZ {
		j = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	a0 = base.B2i32(x != Q)
	if x != Q {
		j = g
		goto a
	}
	k = base.B2i32(P == 0)
	y = a0
	z = x
	goto l
m:
	if k != 0 {
		ar = k
		G = g
		as = y
		at = z
		goto A
	}
	R = 0
	goto n
p:
	V = e << 1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+a3))))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(X+V))))
	Y = base.B2i32(W == a4)
	if Y != 0 {
		l = base.B2i32(W != 65534)
		A = Y
		B = X
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	if l != 0 {
		ad = l
		ae = A
		af = B
		goto x
	}
	Z = e << 4
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z+a6)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+Z)+8))
	n = a9
	o = 0
	p = a7
	goto s
t:
	ab = 0
	m.StepsLeft = b - 1
	bb = Fn3283(m, ab, p, n, -1)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ax = d
		ay = c
		az = n
		aA = o
		aB = e
		aC = p
		aD = ab
		goto b
	}
	C = bb
	goto u
v:
	ac = bd
	goto w
y:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+bf))))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+bh))))
	if bg != bi {
		goto I
	}
	ag = e << 2
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = *(*int32)(unsafe.Add(a, uint32(ag+bj)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+ag)))
	if ai == 0 {
		goto J
	}
	if q == 0 {
		goto K
	}
	D = ai
	r = q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == aj {
		goto M
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[22]))))
	if bl == bm {
		goto c
	}
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b
	return 0
d:
	t = e + 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	am = base.B2i32(uint32(t) < uint32(al))
	if uint32(t) < uint32(al) {
		S = am
		T = E
		e = t
		U = F
		goto o
	}
	an = am
	ao = E
	ap = t
	aq = F
	goto z
J:
	if q == 0 {
		E = q
		F = ah
		goto d
	}
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b
	return 0
c:
	ak = 1
	D = D + ak
	r = r + ak
	goto L
M:
	bk = base.B2i32(s == 0)
	if s == 0 {
		E = r
		F = bk
		goto d
	}
	goto c
B:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	u = bp
	H = bo
	goto C
D:
	m.StepsLeft = b - 1
	br = Fn3283(m, 0, H, u, -1)
	a = m.M
	b = m.StepsLeft
	au = 1
	bs = m.G1
	if bs == au {
		ax = u
		ay = H
		az = ar
		aA = G
		aB = as
		aC = at
		aD = au
		goto b
	}
	av = br
	goto E
F:
	aw = G
	goto G
H:
	m.StepsLeft = b
	return j
}
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var x, R, S, T, U, V, W, X, Y, l float64
	var e, c, a4, n, y, i, f, a5, a6, a7, Z, aa, ab, D, E, ac int32
	var ad, ae, af, F, o, ag, a8, a9, ah, ai, ba, aj, p, bb, bc, q int32
	var z, j, g, bd, be, bf, ak, al, am, G, H, an, ao, ap, aq, I int32
	var r, ar, bg, bh, as, at, bi, au, s, av, bj, aw, ax, ay, az, J int32
	var aA, t, aB, aC, aD, aE, bk, bl, aF, aG, aH, K, aI, bm, aJ, A int32
	var aK, B, bn, bo, L, aL, bp, u, C, k, h, bq, br, bs, aM, aN int32
	var aO, N, O, aP, aQ, aR, aS, P, v, aT, bt, bu, aU, aV, bv, aW int32
	var w, bw, bx, aX, aY, by, aZ, a0, bz, a1, Q, a2, a3, bA, d int32
	x = float64(0)
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + -16
	a4 = m.G0
	n = a4 - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e + -32
	y = l0
	i = 25280876
	f = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[23]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 48 {
		goto j
	}
	ab = aa - 49
	D = y
	E = ab
	ac = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32((ad-58)&255) < 246 {
		p = f
		goto b
	}
	ae = 1
	af = ac*10 + ad - 48
	if E&255 != 0 {
		D = D + ae
		E = E - ae
		ac = af
		goto k
	}
	F = y + ab&255 + 1
	o = af
l:
	if o < base.I32_extend8_s(a5-48) {
		p = f
		goto b
	}
	if a7 < o {
		p = f
		goto b
	}
	if Z == 0 {
		goto m
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Z != a9 {
		p = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah + ai
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = o
	aj = 1
	y = F + aj
	i = i + ai
	f = f + aj
	goto i
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
n:
	if p != 2 {
		d = 1
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bb == 58 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	t = l0 + 5
	l = x
e:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aD == 24 {
		goto p
	}
q:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aE)
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aD
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aF = bl & -2
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_add(l, base.F64_convert_i32_s(aB))
	if l2 == aE {
		goto r
	}
	aJ = t
s:
	A = aJ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	B = A + aK
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[21]))))
	if bo&aK != 0 {
		A = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	switch L - 43 {
	case 0:
		goto u
	default:
	case 2:
		aL = -1
		goto f
	}
	if L&223 == 90 {
		aZ = B
		a0 = aF
		goto g
	}
	d = base.B2i32(L != 0)
	goto a
b:
	goto n
j:
	F = y
	o = 0
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = o
	p = f + 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -20
	bc = m.G0
	q = bc - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e + -48
	z = l0 + 6
	j = 25280888
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	be = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[23]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if al == 48 {
		goto w
	}
	am = al - 49
	G = z
	H = am
	an = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((ao-58)&255) < 246 {
		s = g
		goto c
	}
	ap = 1
	aq = an*10 + ao - 48
	if H&255 != 0 {
		G = G + ap
		H = H - ap
		an = aq
		goto x
	}
	I = z + am&255 + 1
	r = aq
y:
	if r < base.I32_extend8_s(bd-48) {
		s = g
		goto c
	}
	if bf < r {
		s = g
		goto c
	}
	if ak == 0 {
		goto z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ak != bh {
		s = g
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as + at
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	au = 1
	z = I + au
	j = j + at
	g = g + au
	goto v
A:
	if s != 1 {
		d = 1
		goto a
	}
	av = l0 + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bj != 46 {
		t = av
		l = x
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32((aw-58)&255) < 246 {
		t = av
		l = x
		goto e
	}
	ax = l0 + 9
	ay = aw
	R = x
	S = float64(1)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = float64(10)
	az = 255
	U = base.F64_add(base.F64_add(base.F64_mul(R, T), base.F64_convert_i32_u(ay&az)), float64(-48))
	V = base.F64_mul(S, T)
	J = ax + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 245 < uint32((aA-58)&az) {
		ax = J
		ay = aA
		R = U
		S = V
		goto B
	}
	W = float64(0.999)
	X = base.F64_div(U, V)
	if base.F64_gt(X, W) != 0 {
		goto C
	}
	Y = X
D:
	t = J
	l = Y
	goto e
c:
	goto A
w:
	I = z
	r = 0
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar + 4
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = r
	s = g + 1
	goto c
C:
	Y = W
	goto D
p:
	if base.F64_ne(l, float64(0)) != 0 {
		d = 1
		goto a
	}
	if aC != 0 {
		d = 1
		goto a
	}
	if aB != 0 {
		d = 1
		goto a
	}
	goto q
r:
	aG = t - 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	K = aG + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[21]))))
	if bm&aH != 0 {
		aG = K
		goto E
	}
	if aI != 0 {
		d = 1
		goto a
	}
	aJ = K
	goto s
h:
	Q = a1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a3 = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[21]))))
	if bA&a3 != 0 {
		Q = Q + a3
		goto F
	}
	d = base.B2i32(a2 != 0)
	goto a
g:
	bz = a0&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(bz)
	a1 = aZ
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -4
	bp = m.G0
	u = bp - 16
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	C = B
	k = 25280884
	h = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	br = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[23]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN == 48 {
		goto H
	}
	aO = aN - 49
	N = C
	O = aO
	aP = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32((aQ-58)&255) < 246 {
		w = h
		goto d
	}
	aR = 1
	aS = aP*10 + aQ - 48
	if O&255 != 0 {
		N = N + aR
		O = O - aR
		aP = aS
		goto I
	}
	P = C + aO&255 + 1
	v = aS
J:
	if v < base.I32_extend8_s(bq-48) {
		w = h
		goto d
	}
	if bs < v {
		w = h
		goto d
	}
	if aM == 0 {
		goto K
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aM != bu {
		w = h
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aU + aV
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = v
	aW = 1
	C = P + aW
	k = k + aV
	h = h + aW
	goto G
u:
	aL = 1
	goto f
L:
	if w != 2 {
		d = 1
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aX = bw + bx*60
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aX * aL
	aY = A + 6
	if aX != 0 {
		a1 = aY
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aZ = aY
	a0 = by
	goto g
d:
	goto L
H:
	P = C
	v = 0
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aT + 4
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = v
	w = h + 1
	goto d
}
func Fn3713(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, ar, as, at, au, av, h, aw, ax, ay, az, aA, e, E, V, t int32
	var W, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, u, v, w, aK, X int32
	var aL, aM, q, aN, aO, b, aP, F, aQ, aR, Y, aS, G, aT, Z, H int32
	var I, aU, aV, aW, J, aX, K, aY, r, x, aZ, a0, f, y, a1, aa int32
	var a2, a3, a4, s, a5, a6, a7, z, a8, L, a9, ba, ab, bb, ac, N int32
	var bc, O, bd, be, bf, bg, bh, ad, bi, bj, d, A, bk, bl, bm, bn int32
	var bo, bp, bq, ae, br, bs, B, af, bt, bu, ag, C, bv, ah, bw, P int32
	var Q, R, bx, ai, by, bz, aj, bA, bB, bC, bD, bE, bF, bG, bH, ak int32
	var bI, bJ, bK, S, bL, T, bM, al, am, an, bN, ao, bO, ap, D, bP int32
	var i, j, k, l, n, bQ, bR, bS, bT, bU, bV, o, bW, bX, bY int32
	var bZ, U, b0, aq int64
	p = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	e = l0
	U = l1
	E = p
	V = p
	t = p
	W = p
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	g = p
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	v = V
	w = W
j:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(g == X) != 0 {
		goto k
	}
	q = E
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	b = v
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	Y = q
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	H = Y
	I = t
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	J = H
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	r = J
	x = I
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	f = e
	y = r
x:
	a1 = m.G1
	if y != 0 {
		goto y
	}
	aa = 1
z:
	if aa != 0 {
		goto A
	}
B:
	a4 = m.G1
	if a4 != 0 {
		goto C
	}
	s = 0
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	z = x
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	N = b
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
	T = s
J:
	bM = m.G1
	if bM == 0 {
		D = T
		goto b
	}
	al = f
	am = T
	an = N
K:
	bN = m.G1
	if bN == 0 {
		goto L
	}
M:
	ao = am
N:
	bO = m.G1
	if bO != 0 {
		goto O
	}
	ap = 0
P:
	D = ap
b:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bZ = *(*int64)(unsafe.Add(a, uint32(h)+4))
	e = aw
	U = bZ
	E = ay
	V = ax
	t = az
	W = aA
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 28
	m.StepsLeft = c
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto h
i:
	aJ = m.G0
	u = aJ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	v = u + 12
	w = u
	goto j
k:
	m.StepsLeft = c - 1
	aL = Fn3678(m, e, 3, v)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = e
		j = E
		k = v
		l = t
		n = 0
		goto a
	}
	q = aL
	goto l
m:
	if q != 0 {
		D = q
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b = aO
	goto n
o:
	F = 1
	m.StepsLeft = c - 1
	aQ = Fn2441(m, b, F, U)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == F {
		i = e
		j = q
		k = b
		l = t
		n = F
		goto a
	}
	Y = aQ
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+108))
	Z = aT + 1
	*(*int32)(unsafe.Add(a, uint32(G)+108)) = Z
	H = G
	I = Z
	goto r
s:
	m.StepsLeft = c - 1
	aV = Fn2299(m, b)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = e
		j = H
		k = b
		l = I
		n = 2
		goto a
	}
	J = aV
	goto t
u:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+108))
	*(*int32)(unsafe.Add(a, uint32(K)+108)) = aY - 1
	r = base.B2i32(J == 100)
	x = K
	goto v
w:
	if r != 0 {
		al = e
		am = r
		an = b
		goto K
	}
	if b == 0 {
		ao = r
		goto N
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	f = a0
	y = base.B2i32(b0 <= 0)
	goto x
y:
	aa = a1
	goto z
A:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
S:
	goto B
R:
	m.StepsLeft = c - 1
	Fn2308(m, f, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = f
		j = y
		k = b
		l = x
		n = 3
		goto a
	}
	goto S
C:
	s = y
	goto D
E:
	m.StepsLeft = c - 1
	a6 = Fn2309(m, b)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		i = f
		j = s
		k = b
		l = x
		n = 4
		goto a
	}
	z = a6
	goto F
G:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(a9)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ba = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	if z == L {
		goto T
	}
	ac = b
U:
	N = ac
	goto H
T:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	bb = base.B2i32(ab == 0)
	if ab == 0 {
		D = s
		goto b
	}
	ac = bb
	goto U
I:
	O = 0
	bd = m.G1
	if bd == 2 {
		goto V
	}
	d = f
	A = z
W:
	bk = m.G1
	if bk == 2 {
		goto X
	}
	ae = O
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	B = O
	af = O
aa:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	R = A
ac:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(ae == ai) != 0 {
		goto ad
	}
ae:
	bz = m.G1
	if bz == 0 {
		goto af
	}
	aj = R
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		i = f
		j = s
		k = N
		l = z
		n = 5
		goto a
	}
	T = S
	goto J
V:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d = bi
	A = bj
	goto W
ai:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = R
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	S = 0
	goto c
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = bq
	goto Y
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	B = bs
	af = base.B2i32(A == 3082)
	goto aa
ab:
	if af|B&255 == 0 {
		aj = A
		goto ag
	}
	bu = base.B2i32(B&255 == 0)
	if B&255 == 0 {
		Q = bu
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if ag != 0 {
		Q = ag
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(C)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+328))
	ah = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ah
	if ah == C {
		goto aj
	}
	P = C
ak:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(P)
	Q = P
d:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	R = Q
	goto ac
aj:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	P = bw
	goto ak
ad:
	m.StepsLeft = c - 1
	Fn2319(m, d, 7)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ai
	}
	goto ae
af:
	S = 7
	goto c
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	S = aj & bB
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = an
	goto M
O:
	ap = ao
	goto P
Q:
	m.G0 = w + 16
	m.StepsLeft = c
	return D
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, ap, aq, p int32
	var c, j, H, I, J, K, L, ar, as, at, au, av, aw, ax, N, ay int32
	var O, P, z, A, Q, R, az, aA, S, s, k, T, B, aB, U, aC int32
	var l, t, aD, aE, aF, aG, V, W, C, aH, u, D, aI, X, aJ, aK int32
	var E, aL, aM, Y, f, q, aN, F, aO, aP, Z, g, G, aa, v, aQ int32
	var aR, aS, aT, n, ab, ac, r, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var e, a3, a4, a5 int32
	var a6, a7, h, ad, a8, w, o, x, y, a9 int64
	i = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	p = l0
	c = l1
	j = l2
	h = l3
	H = i
	I = i
	J = i
	K = i
	L = i
	ad = 0
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	N = i
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	z = H
	A = I
	Q = J
	R = L
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	w = ad
m:
	S = z
	s = A
	k = Q
	T = K
	B = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto o
	}
	l = S
	t = T
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	u = k
	D = t
r:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(N == X) != 0 {
		goto s
	}
	E = l
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	Y = u
v:
	f = Y
	q = D
a:
	aN = m.G1
	if aN == 0 {
		goto w
	}
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	ac = j
z:
	r = ac
d:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 48
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aj
	c = aq
	j = ak
	h = a6
	H = al
	I = am
	J = an
	K = ao
	L = ap
	ad = a7
	goto g
B:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 48
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ax
	goto i
j:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = base.B2i32(O < P)
	A = c + 40
	Q = P
	R = O
	goto k
l:
	if z != 0 {
		a8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
		w = a8
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	r = aA
	goto d
o:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l = U
	t = aC
	goto p
q:
	if t != 0 {
		f = k
		q = t
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l)+24))
	aE = base.B2i32(w == o)
	if w == o {
		C = aE
		goto e
	}
	aF = base.B2i32(j == 0)
	if j == 0 {
		f = k
		q = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aG == 0 {
		goto C
	}
	W = base.B2i32(o <= h)
	if o <= h {
		f = k
		q = W
		goto a
	}
	C = W
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = aH
	D = C
	goto r
C:
	V = base.B2i32(o < h)
	if o < h {
		C = V
		goto e
	}
	f = k
	q = V
	goto a
s:
	m.StepsLeft = b - 1
	aJ = m.T0[u].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, l, j, h)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto B
	}
	E = aJ
	goto t
u:
	if E == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
		Y = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return E
w:
	F = B + 1
	aO = base.B2i32(F < f)
	if F < f {
		S = aO
		s = s + 4
		k = f
		T = q
		B = F
		goto n
	}
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f < 2 {
		r = Z
		goto d
	}
	g = Z
	G = c + 44
	aa = f - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aQ != 0 {
		n = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR != 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(v)+24))
	y = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aS == 0 {
		goto E
	}
	if x < y {
		n = g
		goto b
	}
	if y < x {
		goto c
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aT != 0 {
		n = g
		goto b
	}
c:
	n = v
b:
	ab = aa - 1
	if ab != 0 {
		g = n
		G = G + 4
		aa = ab
		goto D
	}
	ac = n
	goto z
E:
	if y < x {
		n = g
		goto b
	}
	if y <= x {
		goto F
	}
	goto c
A:
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	a9 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	m.StepsLeft = b
	return 0
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, o, af, ag, ah, ai, aj, t, u, d, K int32
	var L, ak, al, am, an, ao, ap, aq, e, ar, as, v, N, w, p, at int32
	var O, au, av, c, aw, ax, x, q, ay, P, az, Q, aA, y, aB, aC int32
	var f, aD, aE, aF, E, aG, aH, s, R, aI, aJ, aK, aL, aM, aN, S int32
	var z, A, aO, aP, B, aQ, aR, C, aS, aT, aU, F, aV, aW, aX, aY int32
	var aZ, T, U, V, W, a0, a1, G, a2, a3, X, a4, h, i, j, k int32
	var l, a5, a6, a7, a8, a9, ba, r, bb, bc, bd int32
	var be, Y, Z, g, bf, H, I, J, n int64
	_, _ = aW, aY
	D = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	t = l0
	u = l1
	d = l2
	K = D
	L = D
	Y = 0
c:
	ak = m.G1
	if ak == 2 {
		goto d
	}
	e = D
e:
	ar = m.G1
	if ar == 0 {
		goto f
	}
	w = K
	p = L
	g = Y
g:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(e == O) != 0 {
		goto h
	}
	c = t
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	x = u
	q = w
k:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	y = x
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	f = y
o:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	E = q
q:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto r
	}
	s = base.B2i32(E != 100)
s:
	if s != 0 {
		goto t
	}
	R = 1
u:
	if R != 0 {
		goto v
	}
	I = g
w:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	S = f
y:
	z = S
	A = s
	J = I
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	B = d
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	C = B
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 5) != 0 {
		goto E
	}
	F = A
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	U = C
H:
	V = U
	W = F
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	G = V
K:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
M:
	X = z
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	be = *(*int64)(unsafe.Add(a, uint32(o)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = af
	u = aj
	d = ag
	K = ah
	L = ai
	Y = be
	goto c
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = l
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return 0
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto e
f:
	as = m.G0
	v = as - 16
	m.G0 = v
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(v))) = Z
	w = N
	p = v
	g = Z
	goto g
h:
	m.StepsLeft = b - 1
	au = Fn2272(m, 25367637, p)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = t
		i = u
		j = d
		k = w
		n = g
		l = 0
		goto a
	}
	c = au
	goto i
j:
	if c != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(w)))
		x = ax
		q = p + 12
		goto k
	}
	X = 7
	goto N
l:
	P = 0
	m.StepsLeft = b - 1
	az = Fn2298(m, x, c, -1, 160, P, q, P)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aA = m.G1
	if aA == Q {
		h = c
		i = x
		j = d
		k = q
		n = g
		l = Q
		goto a
	}
	y = az
	goto m
n:
	if y != 0 {
		z = y
		A = q
		J = g
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = aC
	goto o
p:
	m.StepsLeft = b - 1
	aE = Fn2299(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = c
		i = f
		j = d
		k = q
		n = g
		l = 2
		goto a
	}
	E = aE
	goto q
r:
	s = E
	goto s
t:
	R = aG
	goto u
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	H = g
Q:
	aK = m.G1
	if aK == 0 {
		goto R
	}
S:
	I = H
	goto w
P:
	m.StepsLeft = b - 1
	bf = Fn2300(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		h = c
		i = f
		j = d
		k = s
		n = g
		l = 3
		goto a
	}
	H = bf
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	goto S
x:
	m.StepsLeft = b - 1
	aM = Fn2305(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = c
		i = f
		j = d
		k = s
		n = I
		l = 4
		goto a
	}
	S = aM
	goto y
A:
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	B = base.B2i32(aP == 0)
	goto B
C:
	if B != 0 {
		V = B
		W = A
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aR
	goto D
E:
	m.StepsLeft = b - 1
	aT = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = c
		i = z
		j = C
		k = A
		n = J
		l = 5
		goto a
	}
	F = aT
	goto F
G:
	aW = 28480488
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aX - F
	aY = 28480524
	aZ = *(*int32)(unsafe.Add(a, _consts[20]))
	T = aZ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = T
	U = T
	goto H
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[17]))
	G = a1
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = c
		i = z
		j = G
		k = W
		n = J
		l = 6
		goto a
	}
	goto M
O:
	m.G0 = p + 16
	m.StepsLeft = b
	return X
}
func Fn3890(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, U, V, W, X, v, Y, Z, aa, c, C, D, ab, ac, ad int32
	var ae, af, ag, ah, d, ai, E, j, e, aj, ak, k, al, am, l, an int32
	var F, ao, ap, w, aq, ar, as, at, au, G, H, I, av, aw, n, ax int32
	var J, ay, K, az, L, o, f, aA, aB, p, aC, aD, q, aE, aF, aG int32
	var x, aH, aI, aJ, aK, aL, N, O, P, aM, aN, r, aO, aP, y, aQ int32
	var aR, s, aS, aT, t, aU, aV, aW, z, aX, aY, aZ, a0, a1, Q, R int32
	var S, a2, a3, A, a4, a5, g, h, i, a6, a7, a8, a9, ba, bb, B int32
	var bc, bd, be int32
	_, _, _, _, _, _ = ar, at, aI, aK, aY, a0
	u = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	c = l0
	C = u
	D = u
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	d = u
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	j = C
	e = D
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	k = j
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	l = k
l:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(d == F) != 0 {
		goto m
	}
	w = l
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	H = w
p:
	I = H
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	n = I
s:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	K = n
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	o = K
	f = e
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	p = o
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	q = p
B:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	x = q
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	O = x
F:
	P = O
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	r = P
I:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
K:
	y = r
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	s = f
N:
	aS = m.G1
	if aS == 0 {
		goto O
	}
	t = s
P:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	z = t
R:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	R = z
T:
	S = R
U:
	a2 = m.G1
	if a2 == 0 {
		goto V
	}
	A = S
W:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
b:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Y
	C = aa
	D = Z
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = i
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto f
g:
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+144))
	j = base.B2i32(E == 0)
	e = E
	goto h
i:
	if j != 0 {
		K = j
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	k = base.B2i32(ak == 0)
	goto j
k:
	if k != 0 {
		I = k
		goto q
	}
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	l = am
	goto l
m:
	m.StepsLeft = b - 1
	ao = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		g = l
		h = e
		i = 0
		goto a
	}
	w = ao
	goto n
o:
	ar = 28480488
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = as - w
	at = 28480524
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	G = au - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = G
	H = G
	goto p
r:
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	n = aw
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	ay = m.G1
	if ay == J {
		g = n
		h = e
		i = J
		goto a
	}
	goto u
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+128))
	o = base.B2i32(L == 0)
	f = L
	goto x
y:
	if o != 0 {
		y = o
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	p = base.B2i32(aB == 0)
	goto z
A:
	if p != 0 {
		P = p
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	q = aD
	goto B
C:
	m.StepsLeft = b - 1
	aF = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		g = q
		h = f
		i = 2
		goto a
	}
	x = aF
	goto D
E:
	aI = 28480488
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aJ - x
	aK = 28480524
	aL = *(*int32)(unsafe.Add(a, _consts[20]))
	N = aL - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = N
	O = N
	goto F
H:
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	r = aN
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = r
		h = f
		i = 3
		goto a
	}
	goto K
M:
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	s = base.B2i32(aR == 0)
	goto N
O:
	if s != 0 {
		S = s
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	t = aT
	goto P
Q:
	m.StepsLeft = b - 1
	aV = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = y
		h = t
		i = 4
		goto a
	}
	z = aV
	goto R
S:
	aY = 28480488
	aZ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aZ - z
	a0 = 28480524
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = Q
	R = Q
	goto T
V:
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	A = a3
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = y
		h = A
		i = 5
		goto a
	}
	goto b
	goto b
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, aF, h, n, d int32
	var U, o, i, aG, aH, aI, aJ, aK, aL, aM, j, aN, aO, p, V, aP int32
	var A, W, G, B, H, aQ, X, aR, aS, Y, I, J, f, aT, Z, aU int32
	var aa, aV, C, e, aW, aX, ab, aY, c, aZ, D, a0, ac, a1, a2, E int32
	var a3, a4, K, k, q, r, s, a5, a6, a7, a8, ad, ae, af, ag, a9 int32
	var L, ah, ai, aj, ba, ak, bb, al, N, am, an, ao, ap, bc, aq, bd int32
	var be, bf, bg, bh, O, bi, bj, bk, F, P, Q, bl, bm, bn, bo, bp int32
	var bq, br, R, bs, ar, bt, bu, S, bv, as, bw, bx, at, au, by, bz int32
	var bA, bB, bC, bD, T, bE, bF, bG, bH, bI, t, u, v, w, x, y int32
	var bJ, bK, bL, bM, bN, bO, l, bP, bQ, bR int32
	z = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	h = l0
	n = l1
	d = l2
	U = z
	o = z
	i = z
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	j = z
g:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto h
	}
	p = base.B2i32(2 <= uint32(h))
i:
	if p != 0 {
		goto j
	}
	V = 1
k:
	if V != 0 {
		goto l
	}
	N = h
	am = n
	an = p
	ao = o
	ap = i
m:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 4) != 0 {
		goto n
	}
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aA
	n = aF
	d = aB
	U = aC
	o = aD
	i = aE
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = y
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto g
h:
	p = U
	goto i
j:
	V = aN
	goto k
l:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	B = h
	H = n
r:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(j == X) != 0 {
		goto s
	}
	Y = p
t:
	I = B
	J = H
	f = Y
b:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	C = I
	e = J
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	c = C
x:
	aZ = m.G1
	if aZ != 0 {
		goto y
	}
	D = base.B2i32(e <= 0)
z:
	a0 = m.G1
	if a0 == 0 {
		goto A
	}
	k = e
	q = f
	r = D
	s = i
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ad = k
	ae = q
	af = r
	ag = s
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	N = c
	am = ad
	an = ae
	ao = af
	ap = ag
	goto m
q:
	if h == 0 {
		I = h
		J = n
		f = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	W = 0
	G = base.B2i32(A&1 == W)
	if G != W {
		B = A
		H = G
		goto r
	}
	I = A
	J = G
	f = A >> 1
	goto b
s:
	m.StepsLeft = b - 1
	aR = Fn7407(m, B)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		t = B
		u = H
		v = p
		w = o
		x = i
		y = 0
		goto a
	}
	Y = aR
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&8192 != 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aa = aU
J:
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	C = aV
	e = aa
	goto v
I:
	aa = int32(uint32(Z)>>15) & 127
	goto J
w:
	m.StepsLeft = b - 1
	aX = Fn3964(m, C, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aY = m.G1
	if aY == ab {
		t = C
		u = e
		v = f
		w = o
		x = i
		y = ab
		goto a
	}
	c = aX
	goto x
y:
	D = o
	goto z
A:
	if D != 0 {
		ad = e
		ae = f
		af = D
		ag = i
		goto G
	}
	if f < 0 {
		goto K
	}
	a2 = base.I32_rem_u_s(f, e)
	E = a2
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a3&32 != 0 {
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	K = a4
N:
	k = e - E
	q = E
	r = K
	s = K + E<<2
	goto B
K:
	ac = -1
	a1 = base.I32_rem_u_s(f^ac, e)
	E = a1 ^ ac + e
	goto L
M:
	K = d + 12
	goto N
C:
	m.StepsLeft = b - 1
	Fn3968(m, c, 0, k, s, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		t = c
		u = k
		v = q
		w = r
		x = s
		y = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn3968(m, c, k, q, r, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = c
		u = k
		v = q
		w = r
		x = s
		y = 3
		goto a
	}
	goto F
H:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = 8192
	ai = L & ah
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&ah != 0 {
		goto O
	}
	if ai != 0 {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	al = bb
Q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = al
	m.StepsLeft = b
	return c
O:
	if ai != 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ak = ba
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj&-4161537 | ak<<15
	m.StepsLeft = b
	return c
R:
	ak = int32(uint32(L)>>15) & 127
	goto S
P:
	al = int32(uint32(L)>>15) & 127
	goto Q
n:
	aq = 0
	bd = m.G1
	if bd == 2 {
		goto T
	}
	F = N
	P = aq
	Q = 1
U:
	bl = m.G1
	if bl == 2 {
		goto V
	}
	R = aq
W:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(R == ar) != 0 {
		goto X
	}
	S = F
Y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(R == 1) != 0 {
		goto Z
	}
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
ac:
	bH = m.G1
	if bH == 1 {
		t = N
		u = am
		v = an
		w = ao
		x = ap
		y = 4
		goto a
	}
	goto o
T:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	F = bi
	P = bj
	Q = bk
	goto U
c:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = au
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto ac
V:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	R = br
	goto W
X:
	m.StepsLeft = b - 1
	bt = Fn10800(m, F, P, Q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		at = F
		au = 0
		goto c
	}
	S = bt
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5210(m, S)
	a = m.M
	b = m.StepsLeft
	as = 1
	bw = m.G1
	if bw == as {
		at = S
		au = as
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ai, aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, v, l int32
	var n, h, w, x, G, au, av, aw, ax, ay, az, aA, H, aB, aC, y int32
	var aD, I, aE, aF, i, aG, aH, aI, o, J, z, j, aJ, K, c, g int32
	var A, B, L, p, N, O, P, Q, q, R, e, S, T, U, V, C int32
	var D, E, W, X, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS int32
	var k, Y, r, Z, aT, aa, ab, F, ac, aU, ad, aV, s, ae, aW, af int64
	var aX, ag, ah, t int64
	u = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	v = l0
	l = l1
	n = l2
	h = l3
	w = l4
	x = u
	G = u
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	H = u
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	y = G
h:
	aD = m.G1
	I = 0
	if base.B2i32(aD == I)|base.B2i32(H == I) != 0 {
		goto i
	}
	i = x
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = an
	l = ao
	n = ap
	h = aq
	w = ar
	x = at
	G = as
	goto d
l:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 28
	m.StepsLeft = b
	return 0
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	H = aA
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	y = aC
	goto h
i:
	m.StepsLeft = b - 1
	aE = Fn4174(m, y, h, v)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto l
	}
	i = aE
	goto j
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aH&64 != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+16)))
	o = aI
n:
	if h == 0 {
		goto a
	}
	J = h << 2
	if J == 0 {
		goto a
	}
	base.MemoryFill(m, o, int32(0), J)
a:
	if uint32(l) < uint32(n) {
		goto o
	}
p:
	m.StepsLeft = b
	return i
m:
	o = i + 12
	goto n
o:
	k = base.I64_extend_i32_s(w)
	z = l
	j = 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Y = int64(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25]))))
	if 0 <= Y {
		goto r
	}
	W = j
s:
	X = z + 1
	if n != X {
		z = X
		j = W
		goto q
	}
	goto p
r:
	K = 0
	c = K
	g = j
	r = Y
	A = j
	B = K
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(c) {
		D = c
		t = r
		goto b
	}
	if (g-c)&3 != 0 {
		goto u
	}
	q = c
	F = r
v:
	if uint32(B+(j-1)-c) < 3 {
		D = q
		t = F
		goto b
	}
	R = q
	e = o + q<<2
	ac = F
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ad = k*aU + ac
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ad)
	S = 4
	T = e + S
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	s = 32
	ae = k*aV + int64(uint64(ad)>>(uint(s)%64))
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(ae)
	U = e + 8
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	af = k*aW + int64(uint64(ae)>>(uint(s)%64))
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(af)
	V = e + 12
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	ag = k*aX + int64(uint64(af)>>(uint(s)%64))
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(ag)
	ah = int64(uint64(ag) >> (uint(s) % 64))
	C = R + S
	if uint32(C) < uint32(g) {
		R = C
		e = e + 16
		ac = ah
		goto w
	}
	D = C
	t = ah
b:
	E = 1
	if t != 0 {
		c = D
		g = g + E
		r = t
		A = A + E
		B = B + E
		goto t
	}
	W = g
	goto s
u:
	L = c
	p = o + c<<2
	N = (A - c) & 3
	Z = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	aa = k*aT + Z
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(aa)
	O = 1
	P = L + O
	ab = int64(uint64(aa) >> 32)
	Q = N - O
	if Q != 0 {
		L = P
		p = p + 4
		N = Q
		Z = ab
		goto x
	}
	q = P
	F = ab
	goto v
}
func Fn4351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9383(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11437(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9383(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4347(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10052(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bQ, bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, ai int32
	var l, aV, aW, aX, aj, E, F, b3, b4, b5, b6, b7, b8, b9, n, ca int32
	var cb, G, aY, aZ, a0, cc, a1, ak, a2, al, H, o, R, cd, a3, S int32
	var ce, cf, cg, ch, ci, I, cj, ck, cl, cm, cn, am, T, a4, an, a5 int32
	var co, cp, cq, cr, cs, ct, cu, ao, cv, a6, ap, aq, ar, cw, a7, cx int32
	var cy, v, cz, a8, cA, cB, a9, as, cC, ba, cD, cE, bb, bc, bd, cF int32
	var cG, cH, cI, cJ, cK, J, cL, cM, cN, be, cO, d, cP, cQ, K, bf int32
	var cR, cS, bg, cT, bh, cU, bi, bj, p, q, h, bk, e, cV, cW, cX int32
	var bl, cY, U, cZ, at, c0, c1, c2, c3, c4, au, c5, c6, c7, V, W int32
	var L, c8, c9, da, db, dc, dd, de, i, df, bm, av, dg, dh, X, di int32
	var dj, bn, dk, c, dl, dm, N, dn, bo, do, dp, dq, bp, w, dr, ds int32
	var aw, dt, bq, br, Y, du, dv, dw, Z, dx, O, ax, dy, dz, dA, P int32
	var dB, dC, ay, dD, dE, dF, az, dG, bs, bt, bu, dH, dI, dJ, bv, aa int32
	var dK, r, s, t, u, dL, dM, dN, dO, dP, dQ, aA, dR, dS, dT, bw int32
	var dU, ab, dV, aB, dW, dX, dY, dZ, d0, aC, d1, d2, d3, aD, f, bx int32
	var d4, d5, d6, d7, d8, d9, ea, aE, eb, ec, aF, by, ac, ed, ee, ef int32
	var bz, eg, eh, aG, ei, ad, ej, ek, bA, el, bB, em, bC, bD, en, eo int32
	var ep, eq, er, es, aH, et, eu, ev, bE, ew, bF, ex, bG, aI, ey, ez int32
	var eA, aJ, eB, aK, aL, ae, aM, aN, eC, eD, aO, eE, bH, eF, eG, eH int32
	var eI, eJ, aP, eK, eL, eM, aQ, aR, bI, eN, eO, eP, eQ, eR, eS, eT int32
	var aS, eU, eV, Q, eW, af, ag, eX, bJ, eY, eZ, bK, e0, ah, e1, aT int32
	var e2, e3, bL, e4, bM, bN, e5, e6, e7, e8, e9, fa, aU, fb, fc, fd int32
	var bO, fe, bP, ff, x, y, z, A, B, C, D, fg, fh, fi, fj, fk int32
	var fl, j, fm, fn, fo int32
	k = 0
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	ai = l0
	l = l1
	aV = k
	aW = k
	aX = k
	aj = k
	E = k
	F = k
n:
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	n = k
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	al = ai
	H = aV
	o = aW
	R = aX
r:
	cd = m.G1
	a3 = 0
	if base.B2i32(cd == a3)|base.B2i32(n == a3) != 0 {
		goto s
	}
	d = aj
t:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto u
	}
	K = base.B2i32(o <= 0)
v:
	if K != 0 {
		goto w
	}
	bf = 1
x:
	if bf == 0 {
		aK = K
		aL = H
		ae = o
		aM = E
		aN = F
		goto d
	}
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	bh = K
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bi = bh
	bj = o
	p = E
	q = F
B:
	h = bi
	bk = H
	e = bj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto D
	}
	U = bk
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	ab = U
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	bF = ab
I:
	ex = m.G1
	if ex == 0 {
		goto J
	}
	aI = bF
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
	aJ = aI
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	aK = h
	aL = aJ
	ae = e
	aM = p
	aN = q
d:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	aO = aK
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
	bP = ae
R:
	ff = m.G1
	if ff == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 32
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = bV
	l = b2
	aV = bX
	aW = bW
	aX = bY
	aj = bZ
	E = b0
	F = b1
	goto n
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = D
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = C
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 32
	m.StepsLeft = b
	return 0
o:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	n = b9
	goto p
q:
	cb = m.G0
	G = cb - 16
	m.G0 = G
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY&8192 != 0 {
		goto T
	}
	a0 = l + 12
	cc = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = a0
	ak = cc
U:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 25209206
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	a2 = base.B2i32(1 < ak)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	al = a2
	H = a1
	o = ak
	R = G
	goto r
T:
	aZ = int32(uint32(aY) >> 15)
	a1 = aZ
	ak = aZ & 127
	goto U
s:
	S = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	am = 25200189
	T = R
	a4 = S
	an = S
	a5 = S
W:
	co = m.G1
	if co == 2 {
		goto X
	}
	ao = S
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aq = a4
	ar = a5
aa:
	cw = m.G1
	a7 = 0
	if base.B2i32(cw == a7)|base.B2i32(ao == a7) != 0 {
		goto ab
	}
	v = aq
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	as = an
ae:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ao == 1) != 0 {
		goto af
	}
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		x = al
		y = H
		z = o
		A = aj
		B = E
		C = F
		D = 0
		goto b
	}
	d = be
	goto t
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = cj
	T = cn
	a4 = ck
	an = cl
	a5 = cm
	goto W
f:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ar
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	be = 0
	goto e
X:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ao = cu
	goto Y
Z:
	a6 = m.G0
	ap = a6 - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T
	aq = a6
	ar = ap
	goto aa
ab:
	m.StepsLeft = b - 1
	cx = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		bb = aq
		bc = an
		bd = 0
		goto f
	}
	v = cx
	goto ac
ad:
	a8 = v + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cA&32 != 0 {
		goto ai
	}
	a9 = a8
aj:
	as = a9
	goto ae
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cB
	goto aj
af:
	m.StepsLeft = b - 1
	Fn9362(m, v, as, am, T)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cD = m.G1
	if cD == ba {
		bb = v
		bc = as
		bd = ba
		goto f
	}
	goto ag
ah:
	m.G0 = ar + 16
	be = v
	goto e
u:
	K = al
	goto v
w:
	bf = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn9518(m, d, 25384109, 2)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cT = m.G1
	if cT == bg {
		x = K
		y = H
		z = o
		A = d
		B = E
		C = F
		D = bg
		goto b
	}
	bh = cS
	goto z
A:
	bi = 0
	bj = o - 1
	p = l + 12
	q = l + 20
	goto B
D:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cW&32 != 0 {
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = cX
al:
	cY = *(*int32)(unsafe.Add(a, uint32(bl+h)))
	U = cY
	goto E
ak:
	bl = p
	goto al
F:
	at = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	V = U
	W = at
	L = at
an:
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	i = at
ap:
	df = m.G1
	bm = 0
	if base.B2i32(df == bm)|base.B2i32(i == bm) != 0 {
		goto aq
	}
	X = V
ar:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 1) != 0 {
		goto as
	}
	c = X
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	N = W
av:
	dn = m.G1
	if N != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
	w = N
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	aw = L
aB:
	dt = m.G1
	if dt|aw == 0 {
		goto aC
	}
	Y = aw
aD:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 3) != 0 {
		goto aE
	}
	Z = w
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	O = Z
	ax = Y
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 4) != 0 {
		goto aI
	}
	P = ax
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	ay = O
aL:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto aM
	}
	az = ay
aN:
	dG = m.G1
	if az != 0 {
		goto aO
	}
	bs = 1
aP:
	if bs == 0 {
		aa = c
		goto c
	}
	bt = az
	bu = P
aQ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 6) != 0 {
		goto aR
	}
	bv = c
aS:
	aa = bv
c:
	dK = m.G1
	if dK == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		x = h
		y = U
		z = e
		A = d
		B = p
		C = q
		D = 2
		goto b
	}
	ab = bw
	goto G
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = c5
	W = c7
	L = c6
	goto an
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = u
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bw = 0
	goto g
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	i = de
	goto ap
aq:
	av = 0
	m.StepsLeft = b - 1
	dg = Fn10953(m, V, 2865, av, av)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		r = V
		s = W
		t = L
		u = av
		goto a
	}
	X = dg
	goto ar
as:
	m.StepsLeft = b - 1
	dj = Fn9546(m, X)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		r = X
		s = W
		t = L
		u = bn
		goto a
	}
	c = dj
	goto at
au:
	m.StepsLeft = b - 1
	dm = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	N = dm
	goto av
aw:
	bo = dn
	goto ax
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto aU
	}
	bp = N
aV:
	w = bp
	goto az
aU:
	m.StepsLeft = b - 1
	dp = Fn4619(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = c
		s = N
		t = L
		u = 2
		goto a
	}
	bp = dp
	goto aV
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aw = base.B2i32(ds != 1)
	goto aB
aC:
	m.StepsLeft = b - 1
	bq = Fn4558(m, w)
	a = m.M
	b = m.StepsLeft
	br = base.B2i32(bq == 0)
	if bq == 0 {
		O = w
		ax = br
		goto aH
	}
	Y = br
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn9494(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		r = c
		s = w
		t = Y
		u = 3
		goto a
	}
	Z = dv
	goto aF
aG:
	if Z == 0 {
		bt = Z
		bu = Y
		goto aQ
	}
	aa = c
	goto c
aI:
	m.StepsLeft = b - 1
	dz = Fn4563(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = c
		s = O
		t = ax
		u = 4
		goto a
	}
	P = dz
	goto aJ
aK:
	dC = base.B2i32(O == P)
	if O == P {
		aa = c
		goto c
	}
	ay = dC
	goto aL
aM:
	m.StepsLeft = b - 1
	dE = Fn9494(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		r = c
		s = ay
		t = P
		u = 5
		goto a
	}
	az = dE
	goto aN
aO:
	bs = dG
	goto aP
aR:
	m.StepsLeft = b - 1
	dI = Fn9640(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		r = c
		s = bt
		t = bu
		u = 6
		goto a
	}
	bv = dI
	goto aS
aT:
	bw = aa
	goto g
H:
	aB = 0
	dW = m.G1
	if dW == 2 {
		goto aW
	}
	aD = d
	f = ab
	bx = aB
aX:
	d4 = m.G1
	if d4 == 2 {
		goto aY
	}
	aE = aB
aZ:
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	by = aB
	ac = bx
a1:
	ed = m.G1
	if ed == 0 {
		goto a2
	}
a3:
	ef = m.G1
	bz = 0
	if base.B2i32(ef == bz)|base.B2i32(aE == bz) != 0 {
		goto a4
	}
	aG = f
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
a7:
	ad = aG
a8:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 1) != 0 {
		goto a9
	}
	bB = ad
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		x = h
		y = ab
		z = e
		A = d
		B = p
		C = q
		D = 3
		goto b
	}
	bF = bE
	goto I
aW:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = d1
	f = d2
	bx = d3
	goto aX
i:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ac
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bE = 0
	goto h
aY:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto aZ
a0:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = f
	by = base.B2i32(f == 0)
	ac = aF
	goto a1
a2:
	if by != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee&31 == 5 {
		ad = f
		goto a8
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	eg = Fn7622(m, f, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bC = f
		bD = 0
		goto i
	}
	aG = eg
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aG
	goto a7
a9:
	m.StepsLeft = b - 1
	ek = Fn9607(m, aD, ad)
	a = m.M
	b = m.StepsLeft
	bA = 1
	el = m.G1
	if el == bA {
		bC = ad
		bD = bA
		goto i
	}
	bB = ek
	goto ba
bb:
	m.G0 = ac + 16
	bE = bB
	goto h
J:
	bG = base.B2i32(e == 0)
	if e == 0 {
		aK = h
		aL = bG
		ae = e
		aM = p
		aN = q
		goto d
	}
	aI = bG
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn9518(m, d, 25384331, 2)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		x = h
		y = aI
		z = e
		A = d
		B = p
		C = q
		D = 4
		goto b
	}
	aJ = ez
	goto M
N:
	h = h + 4
	bk = aJ
	e = e - 1
	goto C
O:
	eD = *(*int32)(unsafe.Add(a, _consts[28]))
	aO = eD
	goto P
Q:
	bH = 0
	eF = m.G1
	if eF == 2 {
		goto bc
	}
	aQ = aO
	aR = d
	bI = bH
bd:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aS = bH
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
	af = aR
	ag = bI
bh:
	eX = m.G1
	bJ = 0
	if base.B2i32(eX == bJ)|base.B2i32(aS == bJ) != 0 {
		goto bi
	}
	bK = af
bj:
	e0 = m.G1
	if e0 != 0 {
		goto bk
	}
	ah = ag + 8
bl:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aS == 1) != 0 {
		goto bm
	}
	bL = ah
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fe = m.G1
	if fe == 1 {
		x = aO
		y = aL
		z = ae
		A = d
		B = aM
		C = aN
		D = 5
		goto b
	}
	bP = bO
	goto R
bc:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	eL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = eK
	aR = eM
	bI = eL
	goto bd
l:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bN
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ag
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bO = 0
	goto k
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aS = eT
	goto bf
bg:
	eV = m.G0
	Q = eV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aR
	m.StepsLeft = b - 1
	eW = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eW
	af = Q + 8
	ag = Q
	goto bh
bi:
	m.StepsLeft = b - 1
	eY = Fn9568(m, af)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bM = af
		bN = 0
		goto l
	}
	bK = eY
	goto bj
bk:
	ah = bK
	goto bl
bm:
	aT = 1
	m.StepsLeft = b - 1
	e2 = Fn7613(m, aT, ah, aQ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == aT {
		bM = ah
		bN = aT
		goto l
	}
	bL = e2
	goto bn
bo:
	m.G0 = ag + 16
	bO = bL
	goto k
S:
	m.G0 = R + 16
	m.StepsLeft = b
	return bP
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, g, s, h, ai int32
	var aj, aZ, a0, a1, a2, a3, a4, a5, d, a6, a7, ak, w, x, a8, O int32
	var al, P, a9, am, an, ba, bb, bc, bd, be, Q, bf, bg, bh, y, R int32
	var S, bi, bj, bk, bl, bm, bn, bo, T, bp, ao, bq, br, U, bs, ap int32
	var bt, bu, aq, ar, bv, bw, bx, by, bz, bA, V, bB, bC, bD, bE, bF int32
	var z, bG, A, bH, bI, as, bJ, W, bK, t, B, bL, bM, u, bN, bO int32
	var bP, X, bQ, bR, bS, at, au, e, f, bT, av, C, bU, Y, bV, bW int32
	var bX, bY, bZ, p, b0, b1, b2, b3, b4, b5, Z, D, E, F, aw, ax int32
	var b6, b7, b8, b9, ca, cb, cc, aa, cd, ce, ab, ay, cf, cg, ch, G int32
	var H, ac, ci, az, aA, cj, ck, i, cl, cm, aB, I, J, ad, cn, aC int32
	var aD, aE, co, aF, aG, aH, aI, cp, aJ, cq, cr, aK, aL, aM, aN, cs int32
	var ct, cu, cv, cw, cx, q, cy, cz, cA, aO, cB, c, cC, K, cD, ae int32
	var af, cE, cF, ag, cG, L, cH, cI, cJ, cK, ah, cL, cM, cN, cO, cP int32
	var j, k, l, n, o, cQ, cR, cS, cT, cU, cV, v, cW, cX, cY int32
	N = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	g = l0
	s = l1
	h = l2
	ai = N
	aj = N
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	d = N
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	w = ai
	x = aj
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	P = w
p:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(d == am) != 0 {
		goto q
	}
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	z = P
t:
	bG = m.G1
	if bG != 0 {
		goto u
	}
	A = 1
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	W = z
x:
	bK = m.G1
	if bK == 0 {
		au = g
		e = A
		f = W
		goto y
	}
	t = A
	B = W
z:
	bL = m.G1
	if bL == 0 {
		goto A
	}
	u = g
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	X = B
D:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	at = t
F:
	au = u
	e = at
	f = X
y:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	C = au
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	c = C
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	K = h
L:
	cD = m.G1
	if cD == 0 {
		goto M
	}
	af = K
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	ag = af
e:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	L = ag
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
c:
	cK = m.G1
	if cK != 0 {
		goto V
	}
	ah = base.B2i32(c == 0)
W:
	cL = m.G1
	if cL == 0 {
		goto X
	}
Y:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
b:
	cP = m.G1
	if cP == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aU
	s = aY
	h = aV
	ai = aW
	aj = aX
	goto j
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = o
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = b
	return 0
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d = a5
	goto l
m:
	a7 = m.G0
	ak = a7 - 16
	m.G0 = ak
	w = base.B2i32(g <= 0)
	x = ak
	goto n
o:
	if w != 0 {
		al = w
		goto ab
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	switch g - 1 {
	case 0:
		z = O
		goto t
	case 1:
		t = s
		B = O
		goto z
	default:
		al = O
	}
ab:
	P = al
	goto p
q:
	an = 2
	ba = m.G1
	if ba == an {
		goto ac
	}
	y = g
	R = 1
	S = an
ad:
	bi = m.G1
	if bi == 2 {
		goto ae
	}
	T = 0
af:
	bp = m.G1
	ao = 0
	if base.B2i32(bp == ao)|base.B2i32(T == ao) != 0 {
		goto ag
	}
	U = y
ah:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(T == 1) != 0 {
		goto ai
	}
aj:
	bu = m.G1
	if bu == 0 {
		goto ak
	}
al:
	bE = m.G1
	if bE == 1 {
		j = g
		k = s
		l = h
		n = P
		o = 0
		goto a
	}
	goto r
ac:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = bf
	R = bg
	S = bh
	goto ad
f:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ar
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aq
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	goto al
ae:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	T = bo
	goto af
ag:
	m.StepsLeft = b - 1
	bq = Fn10800(m, y, R, S)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		aq = y
		ar = 0
		goto f
	}
	U = bq
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5210(m, U)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bt = m.G1
	if bt == ap {
		aq = U
		ar = ap
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = s
	goto v
w:
	m.StepsLeft = b - 1
	bI = Fn4491(m, z)
	a = m.M
	b = m.StepsLeft
	as = 1
	bJ = m.G1
	if bJ == as {
		j = g
		k = A
		l = h
		n = z
		o = as
		goto a
	}
	W = bI
	goto x
A:
	bM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = bM
	goto B
C:
	m.StepsLeft = b - 1
	bO = Fn4491(m, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = u
		k = t
		l = h
		n = B
		o = 2
		goto a
	}
	X = bO
	goto D
E:
	m.StepsLeft = b - 1
	bR = Fn4491(m, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = u
		k = t
		l = h
		n = X
		o = 3
		goto a
	}
	at = bR
	goto F
G:
	av = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	C = av
	goto H
I:
	Y = 0
	bV = m.G1
	if bV == 2 {
		goto am
	}
	Z = C
	D = h
	E = 14
	F = 20
	aw = Y
	ax = Y
an:
	b6 = m.G1
	if b6 == 2 {
		goto ao
	}
	aa = Y
ap:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
	G = Z
	H = aw
	ac = ax
ar:
	ci = m.G1
	az = 0
	if base.B2i32(ci == az)|base.B2i32(aa == az) != 0 {
		goto as
	}
	i = G
at:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto au
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if i&3 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I&31 != 26 {
		goto d
	}
	if I&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I & -131078
	aD = I
	aE = aB
av:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aF = aD
	aG = aE
	aH = base.B2i32(co&64 == 0)
aw:
	if aH != 0 {
		goto ax
	}
	aI = 1
ay:
	if aI != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		j = C
		k = e
		l = h
		n = f
		o = 4
		goto a
	}
	c = aO
	goto J
am:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = b0
	D = b5
	E = b1
	F = b2
	aw = b3
	ax = b4
	goto an
h:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aN
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ac
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aO = 0
	goto g
ao:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aa = cc
	goto ap
aq:
	ce = m.G0
	ab = ce - 16
	m.G0 = ab
	ay = 12
	cf = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+ay)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	G = ch
	H = ab
	ac = ab + ay
	goto ar
as:
	aA = 1
	m.StepsLeft = b - 1
	cj = Fn5599(m, G, D, E, aA, F, ac)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aA {
		aK = G
		aL = E
		aM = F
		aN = 0
		goto h
	}
	i = cj
	goto at
au:
	aF = E
	aG = F
	aH = D
	goto aw
d:
	J = int32(uint32(aB-12) >> 2)
	ad = 127
	cn = base.B2i32(uint32(J) < uint32(ad))
	if uint32(J) < uint32(ad) {
		goto aC
	}
	aC = ad
aD:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aC<<19 | 1610612736
	aD = cn
	aE = J
	goto av
aC:
	aC = J
	goto aD
ax:
	aI = cl
	goto ay
az:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(aa == 1) != 0 {
		goto aE
	}
aF:
	goto aA
aE:
	m.StepsLeft = b - 1
	Fn5600(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cq = m.G1
	if cq == aJ {
		aK = i
		aL = aF
		aM = aG
		aN = aJ
		goto h
	}
	goto aF
aB:
	m.G0 = H + 16
	aO = i
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	K = base.B2i32(f == 0)
	goto L
M:
	if K != 0 {
		ag = K
		goto e
	}
	ae = f & 3
	if ae != 0 {
		ag = ae
		goto e
	}
	af = ae
	goto N
O:
	m.StepsLeft = b - 1
	Fn5606(m, c, f)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = c
		k = e
		l = af
		n = f
		o = 5
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	L = base.B2i32(e == 0)
	goto R
S:
	if L != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5606(m, c, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = c
		k = e
		l = L
		n = f
		o = 6
		goto a
	}
	goto c
V:
	ah = e
	goto W
X:
	if ah != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cM&8 != 0 {
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = c
		k = ah
		l = L
		n = f
		o = 7
		goto a
	}
	goto b
aa:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn4532(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bg, bh, bi, bj, bk, af, bl, bm, bn, d, ax, ay, bo, bp, bq int32
	var br, bs, bt, bu, q, bv, bw, az, aA, aB, c, ag, r, bx, by, ah int32
	var bz, aC, ai, bA, bB, aD, aE, bC, aF, aG, bD, bE, bF, aH, B, bG int32
	var bH, bI, bJ, bK, s, bL, bM, bN, bO, bP, j, C, aI, aJ, aK, bQ int32
	var bR, bS, bT, bU, bV, bW, aj, bX, bY, h, aL, t, D, E, bZ, aM int32
	var b0, b1, u, b2, ak, b3, al, F, b4, b5, aN, G, aO, b6, am, b7 int32
	var b8, an, b9, aP, aQ, aR, ca, aS, aT, aU, cb, cc, cd, ce, cf, cg int32
	var v, ch, ci, cj, aV, ck, H, cl, aW, ao, cm, ap, w, cn, aX, aY int32
	var I, co, aZ, J, e, cp, a0, a1, a2, K, cq, x, cr, cs, ct, cu int32
	var cv, k, cw, cx, cy, cz, cA, cB, aq, l, L, a3, N, O, cC, cD int32
	var cE, cF, cG, cH, cI, y, cJ, cK, P, Q, i, cL, a4, cM, cN, a5 int32
	var cO, cP, R, cQ, a6, cR, cS, ar, a7, cT, cU, a8, a9, cV, S, T int32
	var U, cW, cX, cY, z, cZ, as, c0, c1, V, c2, c3, c4, W, c5, ba int32
	var X, Y, Z, aa, ab, c6, c7, c8, c9, da, db, n, dc, dd, de, bb int32
	var bc, df, at, dg, A, o, dh, bd, di, dj, be, bf, au, dk, f, g int32
	var dl, dm, av, dn, do, dp, ac, ad, ae, dq, dr, ds, dt, du, dv, aw int32
	var dw, dx, dy int32
	var dz float64
	p = 0
	bg = m.G1
	if bg == 2 {
		goto o
	}
	d = l0
	ax = p
	ay = p
p:
	bo = m.G1
	if bo == 2 {
		goto q
	}
	q = p
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	c = ax
	ag = p
	r = ay
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	ah = ag
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	aC = p
	ai = ah
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bF = m.G1
	aH = 0
	if base.B2i32(bF == aH)|base.B2i32(q == aH) != 0 {
		goto A
	}
	H = c
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	ao = H
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	w = ao
g:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	aY = w
G:
	I = aY
e:
	co = m.G1
	if co == 0 {
		goto H
	}
	J = d
	e = I
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	K = J
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 1) != 0 {
		goto L
	}
	at = e
M:
	dg = m.G1
	if dg == 0 {
		bf = K
		au = at
		goto N
	}
	A = K
	o = at
f:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	be = o
P:
	bf = A
	au = be
N:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	f = bf
	g = au
a:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	av = f
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 3) != 0 {
		goto T
	}
U:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d = bl
	ax = bm
	ay = bn
	goto p
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ae
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ac
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = r
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	m.StepsLeft = b
	return 0
q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto r
s:
	bw = m.G0
	az = 16
	aA = bw - az
	m.G0 = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d+az)))
	c = aB
	ag = base.B2i32(aB == 0)
	r = aA
	goto t
u:
	if ag != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&31 == 4 {
		f = d
		g = c
		goto a
	}
h:
	ah = c & 1
	goto v
w:
	if ah != 0 {
		w = c
		goto g
	}
	aC = base.B2i32(c == 0)
	ai = c & 2
	goto x
y:
	if aC != 0 {
		goto i
	}
	if ai != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bB&31 - 4 {
	case 0:
		ao = c
		goto D
	default:
	case 6:
		w = c
		goto g
	case 11:
		goto W
	}
i:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bC&32 != 0 {
		goto j
	}
	aF = 0
	if base.B2i32(ai == aF) == base.B2i32(c == aF) {
		f = d
		g = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG == bD {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[33]))
	if bE == aG {
		f = d
		g = c
		goto a
	}
j:
	goto z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(aD != 1)
	if aD != 1 {
		f = d
		g = aE
		goto a
	}
	I = aE
	goto e
A:
	B = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	j = c
	C = 1
	aI = B
	aJ = B
	aK = B
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	aj = B
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	t = aI
	D = aJ
	E = aK
ac:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(aj == aM) != 0 {
		goto ad
	}
	u = D
ae:
	b2 = m.G1
	if b2 != 0 {
		goto af
	}
	ak = base.B2i32(u == 0)
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	aO = u
ai:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(aj == 1) != 0 {
		goto aj
	}
	an = j
ak:
	b9 = m.G1
	if b9 != 0 {
		goto al
	}
	if an&-3 != 0 {
		goto am
	}
	aP = 0
an:
	aQ = aP
ao:
	aR = aQ
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ck = m.G1
	if ck == 1 {
		ac = d
		ad = c
		ae = 0
		goto b
	}
	H = aV
	goto B
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = bL
	C = bP
	aI = bM
	aJ = bN
	aK = bO
	goto Y
l:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aU
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aT
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aV = 0
	goto k
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aj = bW
	goto aa
ab:
	bY = m.G0
	h = bY - 32
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	t = h
	D = aL
	E = h + 8
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn10833(m, D, j, 140, E)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aS = D
		aT = E
		aU = 0
		goto l
	}
	u = b0
	goto ae
af:
	ak = E
	goto ag
ah:
	if ak != 0 {
		G = u
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if al == 0 {
		G = al
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(al+8)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&15 != 1 {
		G = F
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if b5 != 3678 {
		G = F
		goto c
	}
	if j == C {
		goto ar
	}
	aN = 0
as:
	aR = aN
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	aO = G
	goto ai
ar:
	aN = 6
	goto as
aj:
	am = 1
	m.StepsLeft = b - 1
	b7 = Fn10834(m, j, 140, am, t)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == am {
		aS = aO
		aT = ak
		aU = am
		goto l
	}
	an = b7
	goto ak
al:
	aQ = an
	goto ao
am:
	aP = 6
	goto an
aq:
	m.G0 = t + 32
	aV = aR
	goto k
C:
	aW = base.B2i32(H == 0)
	if H == 0 {
		f = d
		g = aW
		goto a
	}
	I = aW
	goto e
E:
	dz = *(*float64)(unsafe.Add(a, uint32(ao+12)))
	ap = base.F64_eq(dz, float64(0))
	if ap != 0 {
		I = ap
		goto e
	}
	f = d
	g = ap
	goto a
F:
	aX = base.B2i32(w != 1)
	if w != 1 {
		f = d
		g = aX
		goto a
	}
	aY = aX
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = base.B2i32(aZ == 0)
	e = aZ
	goto I
J:
	if J != 0 {
		A = J
		o = e
		goto f
	}
	a0 = e & 3
	if a0 != 0 {
		A = a0
		o = e
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		A = a2
		o = e
		goto f
	}
	K = a2
	goto K
L:
	x = 0
	cr = m.G1
	if cr == 2 {
		goto at
	}
	aq = e
	l = 10
	L = x
	a3 = x
	N = x
	O = x
au:
	cC = m.G1
	if cC == 2 {
		goto av
	}
	y = x
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	Q = aq
	i = a3
ay:
	cL = m.G1
	a4 = 0
	if base.B2i32(cL == a4)|base.B2i32(y == a4) != 0 {
		goto az
	}
	a5 = Q
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	R = a5
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 1) != 0 {
		goto aD
	}
aE:
	cS = m.G1
	if cS == 0 {
		goto aF
	}
	S = R
	T = N
	U = O
aG:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(y == 2) != 0 {
		goto aH
	}
	z = S
aI:
	cZ = m.G1
	if cZ != 0 {
		goto aJ
	}
	as = base.B2i32(L == 0)
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	V = z
aM:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 3) != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	W = V
m:
	c5 = m.G1
	if c5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bc = 1
	df = m.G1
	if df == bc {
		ac = K
		ad = e
		ae = bc
		goto b
	}
	at = bb
	goto M
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = cw
	l = cB
	L = cx
	a3 = cy
	N = cz
	O = cA
	goto au
d:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ab
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	bb = 0
	goto n
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	y = cI
	goto aw
ax:
	cK = m.G0
	P = cK - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	Q = P + 12
	i = P
	goto ay
az:
	m.StepsLeft = b - 1
	cM = Fn9568(m, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = Q
		Y = l
		Z = N
		aa = O
		ab = 0
		goto d
	}
	a5 = cM
	goto aA
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = cP
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9573(m, R)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		X = R
		Y = l
		Z = N
		aa = O
		ab = a6
		goto d
	}
	goto aE
aF:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = ar + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if cT&32 != 0 {
		goto aR
	}
	a8 = a7
aS:
	if L != 0 {
		goto aT
	}
	a9 = i + 8
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	S = cV
	T = a8
	U = a9
	goto aG
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cU
	goto aS
aT:
	a9 = 0
	goto aU
aH:
	m.StepsLeft = b - 1
	cX = Fn4208(m, T, S, U, 0, l, 7)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		X = S
		Y = l
		Z = T
		aa = U
		ab = 2
		goto d
	}
	z = cX
	goto aI
aJ:
	as = l
	goto aK
aL:
	if as != 0 {
		W = z
		goto m
	}
	if z != 2 {
		W = z
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = c1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4215(m, V)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		X = V
		Y = as
		Z = T
		aa = U
		ab = 3
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = i + 16
	if W == 2 {
		goto aV
	}
	ba = W
aW:
	bb = ba
	goto n
aV:
	ba = 1
	goto aW
O:
	bd = 0
	m.StepsLeft = b - 1
	di = Fn10834(m, o, 3489, bd, bd)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ac = A
		ad = o
		ae = 2
		goto b
	}
	be = di
	goto P
Q:
	m.G0 = r + 16
	m.StepsLeft = b
	return au
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	dm = *(*int32)(unsafe.Add(a, _consts[31]))
	av = dm
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25218568, r)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ac = av
		ad = g
		ae = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aW, aX, aY, aZ, a0, l, a1, a2, a3, a4, a5, f, P, d, am int32
	var an, a6, a7, a8, a9, ba, bb, bc, n, bd, be, ao, v, o, bf, i int32
	var bg, c, Q, bh, ap, R, bi, bj, aq, ar, bk, as, at, bl, bm, bn int32
	var au, w, bo, bp, bq, br, bs, p, bt, bu, bv, bw, bx, j, x, av int32
	var aw, ax, by, bz, bA, bB, bC, bD, bE, S, bF, bG, h, ay, q, y int32
	var z, bH, az, bI, bJ, r, bK, T, bL, U, A, bM, bN, aA, B, aB int32
	var bO, V, bP, bQ, W, bR, aC, aD, aE, bS, aF, aG, aH, bT, bU, bV int32
	var bW, bX, bY, s, bZ, b0, b1, aI, b2, C, b3, aJ, X, b4, Y, t int32
	var b5, aK, aL, D, b6, b7, b8, E, F, b9, ca, cb, cc, cd, ce, G int32
	var cf, cg, ch, ci, H, Z, aa, ab, cj, ck, cl, cm, cn, co, cp, cq int32
	var aM, aN, cr, cs, aO, ct, cu, cv, cw, cx, cy, cz, I, cA, cB, cC int32
	var aP, aQ, cD, ac, cE, ad, ae, cF, aR, cG, cH, cI, cJ, cK, af, cL int32
	var cM, cN, J, ag, ah, cO, cP, cQ, cR, cS, cT, cU, ai, cV, aS, cW int32
	var cX, aj, cY, aT, cZ, c0, aU, aV, c1, c2, c3, c4, c5, c6, ak, c7 int32
	var c8, c9, da, db, e, g, dc, dd, al, de, df, dg, K, L, N, O int32
	var dh, di, dj, dk, dl, dm, u, dn, do, dp int32
	var dq float64
	k = 0
	aW = m.G1
	if aW == 2 {
		goto m
	}
	f = l0
	P = l1
	d = l2
	am = k
	an = k
n:
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	n = k
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	v = am
	o = an
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	c = v
	Q = k
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	ap = k
	R = Q
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	bn = m.G1
	au = 0
	if base.B2i32(bn == au)|base.B2i32(n == au) != 0 {
		goto y
	}
	C = c
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	X = C
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	t = X
e:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	aL = t
E:
	D = aL
d:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
	E = d
	F = D
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	ac = F
I:
	cE = m.G1
	if cE == 0 {
		goto J
	}
	ad = E
	ae = ac
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	e = ad
	g = ae
a:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	al = f
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = a1
	P = a2
	d = a3
	am = a4
	an = a5
	goto n
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = O
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	m.StepsLeft = b
	return 0
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = bc
	goto p
q:
	be = m.G0
	ao = be - 16
	m.G0 = ao
	v = base.B2i32(2 <= uint32(f))
	o = ao
	goto r
s:
	if v != 0 {
		ad = d
		ae = v
		goto K
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&31 == 4 {
		e = d
		g = i
		goto a
	}
f:
	c = i
	Q = i & 1
	goto t
u:
	if Q != 0 {
		t = c
		goto e
	}
	ap = base.B2i32(c == 0)
	R = c & 2
	goto v
w:
	if ap != 0 {
		goto g
	}
	if R != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bj&31 - 4 {
	case 0:
		X = c
		goto B
	default:
	case 6:
		t = c
		goto e
	case 11:
		goto T
	}
g:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bk&32 != 0 {
		goto h
	}
	as = 0
	if base.B2i32(R == as) == base.B2i32(c == as) {
		e = d
		g = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	if at == bl {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	if bm == at {
		e = d
		g = c
		goto a
	}
h:
	goto x
T:
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ar = base.B2i32(aq != 1)
	if aq != 1 {
		e = d
		g = ar
		goto a
	}
	D = ar
	goto d
y:
	w = 0
	bo = m.G1
	if bo == 2 {
		goto U
	}
	j = c
	x = 1
	av = w
	aw = w
	ax = w
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	S = w
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	q = av
	y = aw
	z = ax
Z:
	bH = m.G1
	az = 0
	if base.B2i32(bH == az)|base.B2i32(S == az) != 0 {
		goto aa
	}
	r = y
ab:
	bK = m.G1
	if bK != 0 {
		goto ac
	}
	T = base.B2i32(r == 0)
ad:
	bL = m.G1
	if bL == 0 {
		goto ae
	}
	aB = r
af:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
	W = j
ah:
	bR = m.G1
	if bR != 0 {
		goto ai
	}
	if W&-3 != 0 {
		goto aj
	}
	aC = 0
ak:
	aD = aC
al:
	aE = aD
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b2 = m.G1
	if b2 == 1 {
		K = f
		L = d
		N = c
		O = 0
		goto b
	}
	C = aI
	goto z
U:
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
	j = bt
	x = bx
	av = bu
	aw = bv
	ax = bw
	goto V
j:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aH
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aG
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	aI = 0
	goto i
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	S = bE
	goto X
Y:
	bG = m.G0
	h = bG - 32
	m.G0 = h
	ay = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	q = h
	y = ay
	z = h + 8
	goto Z
aa:
	m.StepsLeft = b - 1
	bI = Fn10833(m, y, j, 140, z)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aF = y
		aG = z
		aH = 0
		goto j
	}
	r = bI
	goto ab
ac:
	T = z
	goto ad
ae:
	if T != 0 {
		B = r
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if U == 0 {
		B = U
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bM&15 != 1 {
		B = A
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bN != 3678 {
		B = A
		goto c
	}
	if j == x {
		goto ao
	}
	aA = 0
ap:
	aE = aA
	goto am
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	aB = B
	goto af
ao:
	aA = 6
	goto ap
ag:
	V = 1
	m.StepsLeft = b - 1
	bP = Fn10834(m, j, 140, V, q)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == V {
		aF = aB
		aG = T
		aH = V
		goto j
	}
	W = bP
	goto ah
ai:
	aD = W
	goto al
aj:
	aC = 6
	goto ak
an:
	m.G0 = q + 32
	aI = aE
	goto i
A:
	aJ = base.B2i32(C == 0)
	if C == 0 {
		e = d
		g = aJ
		goto a
	}
	D = aJ
	goto d
C:
	dq = *(*float64)(unsafe.Add(a, uint32(X+12)))
	Y = base.F64_eq(dq, float64(0))
	if Y != 0 {
		D = Y
		goto d
	}
	e = d
	g = Y
	goto a
D:
	aK = base.B2i32(t != 1)
	if t != 1 {
		e = d
		g = aK
		goto a
	}
	aL = aK
	goto E
F:
	b7 = *(*int32)(unsafe.Add(a, _consts[34]))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = b8
	F = b7
	goto G
H:
	ca = m.G1
	if ca == 2 {
		goto aq
	}
	H = E
	Z = F
	aa = f
	ab = P
ar:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto as
	}
	aM = 0
at:
	if base.B2i32(cj == 0)|base.B2i32(aM == 0) != 0 {
		goto au
	}
	aO = H
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = 1
	cD = m.G1
	if cD == aQ {
		K = f
		L = E
		N = F
		O = aQ
		goto b
	}
	ac = aP
	goto I
aq:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = cf
	Z = cg
	aa = ch
	ab = ci
	goto ar
ax:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aP = 0
	goto k
as:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = cq
	goto at
au:
	aN = 1
	m.StepsLeft = b - 1
	cr = Fn10867(m, H, Z, aa, ab, aN)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aN {
		goto ax
	}
	aO = cr
	goto av
aw:
	aP = aO
	goto k
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return ac
L:
	aR = 0
	cG = m.G1
	if cG == 2 {
		goto ay
	}
	J = f
	ag = aR
	ah = 1
az:
	cO = m.G1
	if cO == 2 {
		goto aA
	}
	ai = aR
aB:
	cV = m.G1
	aS = 0
	if base.B2i32(cV == aS)|base.B2i32(ai == aS) != 0 {
		goto aC
	}
	aj = J
aD:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ai == 1) != 0 {
		goto aE
	}
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
aH:
	da = m.G1
	if da == 1 {
		K = f
		L = ad
		N = ae
		O = 2
		goto b
	}
	goto M
ay:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = cL
	ag = cM
	ah = cN
	goto az
l:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aV
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	goto aH
aA:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ai = cU
	goto aB
aC:
	m.StepsLeft = b - 1
	cW = Fn10800(m, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aU = J
		aV = 0
		goto l
	}
	aj = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5210(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cZ = m.G1
	if cZ == aT {
		aU = aj
		aV = aT
		goto l
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	dd = *(*int32)(unsafe.Add(a, _consts[31]))
	al = dd
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25241519, o)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		K = al
		L = e
		N = g
		O = 3
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, i, c, B int32
	var C, D, E, an, ao, ap, aq, ar, as, at, q, au, av, j, F, r int32
	var aw, G, ax, ay, H, az, aA, I, J, aB, k, aC, s, l, n, aD int32
	var K, aE, L, N, aF, aG, O, aH, t, P, aI, o, u, v, h, e int32
	var aJ, Q, aK, aL, R, aM, aN, aO, aP, w, aQ, aR, aS, aT, S, aU int32
	var aV, x, aW, aX, aY, aZ, a0, a1, T, a2, a3, p, y, a4, a5, a6 int32
	var a7, a8, a9, ba, z, bb, U, bc, bd, A, be, V, bf, bg, W, X int32
	var bh, bi, bj, bk, bl, bm, Y, bn, bo, bp, Z, bq, br, aa, ab, bs int32
	var bt, bu, bv, bw, bx, f, by, bz, bA int32
	_ = aD
	g = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	i = l0
	c = l1
	B = g
	C = g
	D = g
	E = g
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	q = g
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	o = i
	u = B
	v = C
	h = D
	e = E
j:
	aJ = m.G1
	Q = 0
	if base.B2i32(aJ == Q)|base.B2i32(q == Q) != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	x = o
n:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = ah
	c = ai
	B = am
	C = aj
	D = ak
	E = al
	goto f
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto h
i:
	av = m.G0
	j = av - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	r = *(*int32)(unsafe.Add(a, uint32(F+28)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	G = 3
	if aw&G == G {
		goto r
	}
	H = r + 24
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = m.G0
	*(*int32)(unsafe.Add(a, uint32(az+104))) = aA - 4
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if J == I {
		goto s
	}
	l = J
t:
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	aD = base.B2i32(0 < l)
	if 0 < l {
		goto u
	}
	K = 100
v:
	aE = *(*int32)(unsafe.Add(a, uint32(n+K)))
	if 0 < l {
		goto w
	}
	L = 104
x:
	N = *(*int32)(unsafe.Add(a, uint32(n+L)))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = N
	*(*int32)(unsafe.Add(a, uint32(c+44))) = (aE - N) >> 2
	aF = *(*int32)(unsafe.Add(a, uint32(n+100)))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	O = 3
	if aG&O == O {
		t = I
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n+104)))
	t = aH
b:
	P = c + 196840
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37]))) = P
	*(*int32)(unsafe.Add(a, uint32(c+152))) = t
	aI = m.G0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = aI
	o = i + 196840
	u = j
	v = c + 262408
	h = P
	e = r
	goto j
r:
	ax = *(*int32)(unsafe.Add(a, uint32(r+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+100)))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = ay
	t = 0
	goto b
s:
	aB = m.G0
	k = aB - 16
	m.G0 = k
	m.StepsLeft = b - 1
	Fn10150(m, k+12)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(j+8) < uint32(aC) {
		goto y
	}
	s = -1
z:
	*(*int32)(unsafe.Add(a, _consts[36])) = s
	m.G0 = k + 16
	l = s
	goto t
y:
	s = 1
	goto z
u:
	K = 104
	goto v
w:
	L = 100
	goto x
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))))
	if aK == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = o
	R = h + 12
	*(*int32)(unsafe.Add(a, _consts[41])) = R
	m.StepsLeft = b - 1
	Fn12717(m, R)
	a = m.M
	b = m.StepsLeft
B:
	aM = m.G1
	if aM == 1 {
		aa = o
		ab = 0
		goto a
	}
	goto l
A:
	m.StepsLeft = b - 1
	Fn12720(m)
	a = m.M
	b = m.StepsLeft
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = uint8(aL)
	goto B
m:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if aP == 0 {
		aV = *(*int32)(unsafe.Add(a, _consts[43]))
		x = aV
		goto n
	}
	w = c + 48
	*(*int32)(unsafe.Add(a, uint32(e+24))) = w
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, _consts[29])) = w
	*(*int32)(unsafe.Add(a, uint32(aQ+228))) = w
	aR = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+36)))
	if e != aS {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[42]))
	if aT <= 0 {
		goto c
	}
	S = c - -64
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aU | 8
c:
	m.G0 = u + 16
	m.StepsLeft = b
	return
o:
	aX = m.G1
	if aX == 2 {
		goto C
	}
	p = x
	y = 25218657
D:
	a4 = m.G1
	if a4 == 2 {
		goto E
	}
	z = 0
F:
	bb = m.G1
	U = 0
	if base.B2i32(bb == U)|base.B2i32(z == U) != 0 {
		goto G
	}
	A = p
H:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(z == 1) != 0 {
		goto I
	}
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
L:
	Z = 1
	bq = m.G1
	if bq == Z {
		aa = x
		ab = Z
		goto a
	}
	goto p
C:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = a2
	y = a3
	goto D
d:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = X
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	goto L
E:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	z = ba
	goto F
G:
	m.StepsLeft = b - 1
	bc = Fn5162(m, p, y)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		W = p
		X = 0
		goto d
	}
	A = bc
	goto H
I:
	m.StepsLeft = b - 1
	Fn5210(m, A)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		W = A
		X = V
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4946(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, c int32
	var aq, o, p, q, i, f, g, aY, aZ, a0, a1, a2, a3, a4, r, a5 int32
	var j, a6, a7, ar, as, y, ag, k, a8, s, at, ah, ai, aj, a9, au int32
	var ba, bb, av, z, bc, aw, bd, ak, A, t, be, l, ax, ay, az, aA int32
	var aB, u, B, C, aC, n, v, aD, bf, aE, bg, bh, aF, bi, bj, D int32
	var w, bk, al, bl, bm, bn, bo, bp, E, bq, br, bs, bt, F, am, an int32
	var ao, bu, bv, bw, bx, by, bz, bA, bB, aG, aH, bC, bD, aI, bE, bF int32
	var bG, bH, bI, bJ, bK, G, bL, bM, bN, aJ, aK, bO, ap, bP, H, I int32
	var J, K, L, N, O, bQ, bR, P, bS, bT, bU, x, Q, R, S, T int32
	var U, V, W, bV, bW, bX, X, Y, Z, aa, ab, ac, ad, ae, af, bY int32
	var bZ, b0, b1, b2, b3, h, b4, b5, b6 int32
	d = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	c = l0
	aq = d
	o = d
	p = d
	q = d
	i = d
	f = d
	g = d
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	r = d
i:
	a5 = m.G1
	if a5 != 0 {
		goto j
	}
	j = base.B2i32(c == 0)
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	y = j
	ag = o
	k = p
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	ai = ag
	aj = q
o:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(r == au) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	av = ai
	z = aj
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	A = y
	t = av
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	az = A
	aA = t
	aB = k
	u = z
	B = i
	C = g
w:
	aC = az
	n = aA
	v = aB
	aD = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto y
	}
	D = aC
	w = aD
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	ap = D
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	H = ap
	I = n
	J = v
	K = u
	L = B
	N = w
	O = C
c:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	P = c
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	x = P
	Q = H
	R = I
	S = J
	T = K
	U = L
	V = N
	W = O
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aQ
	aq = aW
	o = aX
	p = aR
	q = aS
	i = aT
	f = aU
	g = aV
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ae
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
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
	r = a4
	goto i
j:
	j = aq
	goto k
l:
	if j != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	if c&3 != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	y = as
	ag = as
	k = ar
	goto m
n:
	s = ag
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(s == 27747876)
	if s == 27747876 {
		av = s
		z = at
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if ah != 0 {
		s = ah
		goto L
	}
	ai = ah
	aj = at
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, y, 27747876)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = c
		Y = y
		Z = ai
		aa = k
		ab = aj
		ac = i
		ad = f
		ae = g
		af = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	if k&1 == 0 {
		goto M
	}
	ak = aw
N:
	A = base.B2i32(ak == 0)
	t = ak
	goto u
M:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	ak = bd
	goto N
v:
	if A != 0 {
		H = A
		I = t
		J = k
		K = z
		L = i
		N = f
		O = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = base.B2i32(l == 10)
	if l == 10 {
		H = ax
		I = t
		J = k
		K = z
		L = l
		N = f
		O = g
		goto c
	}
	ay = 0
	az = ax
	aA = ay
	aB = ay
	u = l + 12
	B = l
	C = l + 20
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE&8192 == 0 {
		goto O
	}
	if uint32(n) < uint32(int32(uint32(aE)>>15)&127) {
		aF = u
		goto d
	}
P:
	m.StepsLeft = b
	return c
d:
	bi = *(*int32)(unsafe.Add(a, _consts[44]))
	bj = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	D = bj
	w = bi
	goto z
O:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg <= n {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bh
	goto d
A:
	al = 0
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	F = D
	am = w
	an = al
	ao = al
R:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto S
	}
	aG = al
T:
	if base.B2i32(bu == 0)|base.B2i32(aG == 0) != 0 {
		goto U
	}
	aI = F
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	bO = m.G1
	if bO == aK {
		X = c
		Y = D
		Z = n
		aa = v
		ab = u
		ac = B
		ad = w
		ae = C
		af = aK
		goto a
	}
	ap = aJ
	goto B
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bq
	am = br
	an = bs
	ao = bt
	goto R
X:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	aJ = 0
	goto e
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto T
U:
	aH = 0
	m.StepsLeft = b - 1
	bC = Fn10849(m, F, am, an, ao, 10, aH)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto X
	}
	aI = bC
	goto V
W:
	aJ = aI
	goto e
C:
	aC = ap
	n = n + 1
	v = v + 4
	aD = w
	goto x
D:
	bR = *(*int32)(unsafe.Add(a, _consts[28]))
	P = bR
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, P, 25185948, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		X = P
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25185982)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		X = x
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = U
		ad = V
		ae = W
		af = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, c int32
	var S, T, q, ar, as, r, s, a3, a4, a5, a6, a7, a8, a9, t, ba int32
	var bb, at, i, j, bc, bd, au, av, U, k, u, be, v, aw, V, W int32
	var X, bf, ax, bg, bh, C, D, bi, ay, bj, e, Y, bk, l, az, aA int32
	var bl, bm, Z, aa, bn, E, F, G, H, I, bo, aB, bp, bq, br, bs int32
	var bt, n, bu, bv, bw, bx, by, bz, ab, J, w, ac, ad, aC, bA, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, g, aD, K, af, x, bJ, aE, ag int32
	var bK, aF, aG, bL, bM, ah, bN, aH, ai, aj, bO, bP, aI, bQ, aJ, bR int32
	var aK, aL, aM, aN, bS, bT, bU, bV, bW, bX, o, bY, bZ, b0, aO, aP int32
	var b1, ak, b2, p, y, z, A, B, b3, b4, b5, al, am, an, ao, ap int32
	var b6, b7, aq, b8, b9, ca, L, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	h = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	c = l0
	S = l1
	T = l2
	q = h
	ar = h
	as = h
	r = h
	s = h
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	t = h
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	i = ar
	j = as
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	U = q
	k = i
	u = s
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	W = U
	X = r
p:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(t == ax) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	C = W
	D = X
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = c
	F = C
	G = k
	H = D
	I = u
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
	ak = E
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	p = ak
	y = F
	z = G
	A = H
	B = I
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	al = p
	am = y
	an = z
	ao = A
	ap = B
c:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = al
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aV
	S = a2
	T = aW
	q = aX
	ar = aY
	as = aZ
	r = a0
	s = a1
	goto h
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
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
	t = a9
	goto j
k:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	i = base.B2i32(c == 0)
	j = at
	goto l
m:
	if i != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	if c&3 != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	U = av
	k = av
	u = au
	goto n
o:
	v = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(v == 27747072)
	if v == 27747072 {
		C = v
		D = aw
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if V != 0 {
		v = V
		goto H
	}
	W = V
	X = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn5076(m, k, 27747072)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		L = c
		N = W
		O = k
		P = X
		Q = u
		R = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = c + 20
	if u&1 == 0 {
		goto I
	}
	e = ay
J:
	if e == 0 {
		al = e
		am = C
		an = k
		ao = D
		ap = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 10 {
		al = e
		am = C
		an = k
		ao = D
		ap = Y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	if l == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA&8192 != 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Z = bl
	aa = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(e+44)))
	E = bn
	F = aa
	G = bk
	H = Z
	I = Y
	goto v
I:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = bj
	goto J
K:
	az = 0
	Z = az
	aa = az
	goto d
L:
	Z = l + 12
	aa = int32(uint32(aA)>>15) & 127
	goto d
w:
	aB = 0
	bp = m.G1
	if bp == 2 {
		goto M
	}
	ab = I
	J = G
	w = S
	ac = T
	ad = E
	aC = aB
N:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	ae = aB
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
	K = ab
	af = ad
	x = aC
R:
	bJ = m.G1
	if K != 0 {
		goto S
	}
	aE = 1
T:
	ag = 0
	bK = m.G1
	if base.B2i32(bK == ag)|base.B2i32(ae == ag) != 0 {
		goto U
	}
	aF = ag
V:
	if aF != 0 {
		goto W
	}
	ah = af
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	ai = K
	aj = J
Z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(ae == 1) != 0 {
		goto aa
	}
	aJ = w
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = 1
	b1 = m.G1
	if b1 == aP {
		L = E
		N = F
		O = G
		P = H
		Q = I
		R = aP
		goto a
	}
	ak = aO
	goto x
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ab = bu
	J = bv
	w = bw
	ac = bx
	ad = by
	aC = bz
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aN
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aO = 0
	goto e
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto P
Q:
	bI = m.G0
	g = bI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	aD = 0
	K = base.B2i32(w == aD)
	af = aD
	x = g
	goto R
S:
	aE = bJ
	goto T
U:
	aF = aE
	goto V
W:
	aG = 0
	m.StepsLeft = b - 1
	bL = Fn8050(m, w, ac, aG, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aK = K
		aL = J
		aM = af
		aN = aG
		goto f
	}
	ah = bL
	goto X
Y:
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aH
	ai = x + 8
	aj = aH
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn11041(m, 5019, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bQ = m.G1
	if bQ == aI {
		aK = ai
		aL = aj
		aM = ah
		aN = aI
		goto f
	}
	aJ = bP
	goto ab
ac:
	m.G0 = x + 32
	aO = aJ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	m.StepsLeft = b
	return ak
z:
	m.StepsLeft = b - 1
	Fn5077(m, p, 25212517)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = p
		N = y
		O = z
		P = A
		Q = B
		R = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[28]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25212480, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		L = aq
		N = am
		O = an
		P = ao
		Q = ap
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5260(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9383(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11437(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9383(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4347(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10052(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn5324(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, c, q, aE, r, bF int32
	var bG, bH, bI, bJ, bK, bL, f, bM, p, bN, bO, aF, aG, W, d, v int32
	var bP, w, X, Y, bQ, aH, bR, bS, aI, bT, bU, aJ, bV, Z, aK, bW int32
	var x, g, aL, aM, bX, aN, aO, bY, bZ, b0, b1, b2, aa, b3, b4, b5 int32
	var y, ab, aP, b6, b7, b8, b9, ca, cb, cc, aQ, cd, ce, ac, cf, aR int32
	var aS, cg, ch, aT, ci, cj, ck, cl, cm, cn, co, ad, cp, cq, cr, aU int32
	var aV, cs, e, ct, cu, z, cv, A, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, cE, ae, aW, aX, aY, cF, cG, cH, cI, cJ, cK, cL, af, cM, cN int32
	var ag, cO, C, D, ah, E, cP, aZ, cQ, cR, F, cS, cT, a0, a1, cU int32
	var cV, a2, cW, a3, a4, cX, a5, a6, cY, cZ, c0, c1, c2, c3, G, c4 int32
	var c5, c6, a7, c7, H, c8, ai, c9, da, db, dc, dd, aj, de, df, dg int32
	var ak, h, a8, dh, di, dj, dk, dl, dm, dn, al, do, dp, am, a9, I int32
	var dq, dr, ds, ba, dt, du, an, dv, J, dw, dx, bb, dy, bc, dz, bd int32
	var be, dA, dB, dC, dD, dE, dF, ao, dG, dH, dI, bf, dJ, ap, dK, bg int32
	var dL, dM, bh, dN, dO, K, dP, aq, dQ, dR, dS, dT, dU, ar, dV, dW int32
	var dX, as, i, bi, dY, dZ, d0, d1, d2, d3, d4, at, d5, d6, au, bj int32
	var L, d7, d8, d9, bk, ea, eb, av, ec, N, ed, ee, bl, ef, bm, eg int32
	var bn, bo, eh, ei, ej, ek, el, em, aw, en, eo, ep, bp, eq, ax, er int32
	var bq, es, et, br, eu, O, ay, ev, az, ew, ex, ey, ez, eA, P, eB int32
	var eC, eD, eE, Q, aA, aB, aC, eF, eG, eH, eI, eJ, eK, eL, eM, bs int32
	var bt, eN, eO, bu, eP, eQ, eR, eS, eT, eU, eV, R, eW, eX, eY, bv int32
	var eZ, aD, e0, s, S, T, U, e1, e2, e3, j, k, l, n, o, e4 int32
	var e5, e6, e7, e8, e9, V, fa, fb, fc int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto m
	}
	c = l0
	q = t
	aE = t
	r = t
n:
	bF = m.G1
	if bF == 2 {
		goto o
	}
	f = t
p:
	bM = m.G1
	if bM != 0 {
		goto q
	}
	p = base.B2i32(c == 0)
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	W = q
	d = p
	v = r
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	Y = W
v:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(f == aH) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	aI = Y
z:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto A
	}
	aJ = c + 20
	if v&1 == 0 {
		goto B
	}
	Z = aJ
C:
	aK = Z + 4
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = Z
	g = aK
	aL = base.B2i32(bW == 2)
D:
	if aL != 0 {
		goto E
	}
	aM = 1
F:
	if aM != 0 {
		goto G
	}
	O = c
	ay = x
H:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto I
	}
	aD = O
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	s = aD
	S = ay
	T = d
	U = g
b:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 8) != 0 {
		goto L
	}
M:
	e3 = m.G1
	if e3 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	q = bE
	aE = bC
	r = bD
	goto n
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = o
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	m.StepsLeft = b
	return 0
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto p
q:
	p = aE
	goto r
s:
	if p != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	if c&3 != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO&31 != 12 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	W = aG
	d = aG
	v = aF
	goto t
u:
	w = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27748896 {
		aI = w
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if X != 0 {
		w = X
		goto O
	}
	Y = X
	goto v
w:
	m.StepsLeft = b - 1
	Fn5076(m, d, 27748896)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = c
		k = Y
		l = d
		n = v
		o = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x = aI
	g = v
	aL = d
	goto D
B:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = bV
	goto C
E:
	aM = bT
	goto F
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	e = x
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	z = c
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	H = z
U:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	ap = H
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	bh = ap
Y:
	dN = m.G1
	if dN == 0 {
		goto Z
	}
	K = bh
aa:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ax = K
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	br = ax
ae:
	eu = m.G1
	if eu == 0 {
		goto af
	}
	O = br
	ay = e
	goto H
P:
	aN = 2
	aO = 0
	bY = m.G1
	if bY == aN {
		goto ag
	}
	y = 25332956
	ab = aN
	aP = aO
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	aQ = aO
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	ac = aP
al:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(aQ == aR) != 0 {
		goto am
	}
	aT = y
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cs = m.G1
	if cs == aV {
		j = c
		k = x
		l = d
		n = g
		o = aV
		goto a
	}
	e = aU
	goto Q
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	y = b3
	ab = b4
	aP = b5
	goto ah
ap:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aS
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aU = 0
	goto c
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto aj
ak:
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = ce
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn9504(m, ac, y, ab, aS)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ap
	}
	aT = cg
	goto an
ao:
	aU = aT
	goto c
R:
	cu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = cu
	goto S
T:
	A = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	ae = z
	aW = A
	aX = A
	aY = A
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	af = A
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	C = ae
	D = aW
	ah = aX
	E = aY
av:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	F = C
ax:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	a0 = base.B2i32(F == 2)
az:
	if a0 != 0 {
		goto aA
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto aC
	}
	a4 = D
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		j = z
		k = e
		l = d
		n = g
		o = 2
		goto a
	}
	H = a7
	goto U
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ae = cB
	aW = cD
	aX = cE
	aY = cC
	goto ar
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a6
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a7 = 0
	goto d
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto at
au:
	cN = m.G0
	ag = cN - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	cO = Fn7578(m, ae)
	a = m.M
	b = m.StepsLeft
	C = cO
	D = 2
	ah = ag
	E = ag + 15
	goto av
aw:
	m.StepsLeft = b - 1
	cQ = Fn10559(m, C, E, 4920)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = C
		a6 = 0
		goto e
	}
	F = cQ
	goto ax
ay:
	a0 = E
	goto az
aA:
	a1 = cS
	goto aB
aC:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(af == 1) != 0 {
		goto aF
	}
	a3 = D
aG:
	a4 = a3
	goto aD
aF:
	m.StepsLeft = b - 1
	cV = Fn9513(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cW = m.G1
	if cW == a2 {
		a5 = F
		a6 = a2
		goto e
	}
	a3 = cV
	goto aG
aE:
	m.G0 = ah + 16
	a7 = a4
	goto d
V:
	ai = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	ak = e
	h = H
	a8 = ai
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	al = ai
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	a9 = ai
	I = a8
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
aO:
	ds = m.G1
	ba = 0
	if base.B2i32(ds == ba)|base.B2i32(al == ba) != 0 {
		goto aP
	}
	an = h
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
aS:
	J = an
aT:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aU
	}
	bc = J
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		j = H
		k = e
		l = d
		n = g
		o = 3
		goto a
	}
	ap = bf
	goto W
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	df = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = de
	h = df
	a8 = dg
	goto aI
g:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = be
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bf = 0
	goto f
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	al = dn
	goto aK
aL:
	dp = m.G0
	am = dp - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = h
	a9 = base.B2i32(h == 0)
	I = am
	goto aM
aN:
	if a9 != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if dr&31 == 5 {
		J = h
		goto aT
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	dt = Fn7622(m, h, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bd = h
		be = 0
		goto g
	}
	an = dt
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = an
	goto aS
aU:
	m.StepsLeft = b - 1
	dx = Fn9607(m, ak, J)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dy = m.G1
	if dy == bb {
		bd = J
		be = bb
		goto g
	}
	bc = dx
	goto aV
aW:
	m.G0 = I + 16
	bf = bc
	goto f
X:
	bg = 1
	m.StepsLeft = b - 1
	dL = Fn9518(m, e, 25335903, bg)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bg {
		j = ap
		k = e
		l = d
		n = g
		o = 4
		goto a
	}
	bh = dL
	goto Y
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	K = dO
	goto aa
ab:
	aq = 0
	dQ = m.G1
	if dQ == 2 {
		goto aX
	}
	as = e
	i = K
	bi = aq
aY:
	dY = m.G1
	if dY == 2 {
		goto aZ
	}
	at = aq
a0:
	d5 = m.G1
	if d5 == 0 {
		goto a1
	}
	bj = aq
	L = bi
a2:
	d7 = m.G1
	if d7 == 0 {
		goto a3
	}
a4:
	d9 = m.G1
	bk = 0
	if base.B2i32(d9 == bk)|base.B2i32(at == bk) != 0 {
		goto a5
	}
	av = i
a6:
	ec = m.G1
	if ec == 0 {
		goto a7
	}
a8:
	N = av
a9:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(at == 1) != 0 {
		goto ba
	}
	bm = N
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		j = K
		k = e
		l = d
		n = g
		o = 5
		goto a
	}
	ax = bp
	goto ac
aX:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = dV
	i = dW
	bi = dX
	goto aY
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = L
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bp = 0
	goto i
aZ:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	at = d4
	goto a0
a1:
	d6 = m.G0
	au = d6 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i
	bj = base.B2i32(i == 0)
	L = au
	goto a2
a3:
	if bj != 0 {
		goto k
	}
	if i&3 != 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d8&31 == 5 {
		N = i
		goto a9
	}
k:
	goto a4
a5:
	m.StepsLeft = b - 1
	ea = Fn7622(m, i, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bn = i
		bo = 0
		goto j
	}
	av = ea
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	goto a8
ba:
	m.StepsLeft = b - 1
	ee = Fn9607(m, as, N)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bn = N
		bo = bl
		goto j
	}
	bm = ee
	goto bb
bc:
	m.G0 = L + 16
	bp = bm
	goto i
ad:
	bq = 1
	m.StepsLeft = b - 1
	es = Fn9518(m, e, 25332089, bq)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bq {
		j = ax
		k = e
		l = d
		n = g
		o = 6
		goto a
	}
	br = es
	goto ae
af:
	m.StepsLeft = b
	return e
I:
	az = 0
	ew = m.G1
	if ew == 2 {
		goto bd
	}
	Q = O
	aA = 3473
	aB = az
	aC = az
be:
	eF = m.G1
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	bs = az
bg:
	if base.B2i32(eF == 0)|base.B2i32(bs == 0) != 0 {
		goto bh
	}
	bu = Q
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eZ = m.G1
	if eZ == 1 {
		j = O
		k = ay
		l = d
		n = g
		o = 7
		goto a
	}
	aD = bv
	goto J
bd:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(P)))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = eB
	aA = eC
	aB = eD
	aC = eE
	goto be
bk:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bv = 0
	goto l
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bs = eM
	goto bg
bh:
	bt = 1
	m.StepsLeft = b - 1
	eN = Fn10867(m, Q, aA, aB, aC, bt)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bt {
		goto bk
	}
	bu = eN
	goto bi
bj:
	bv = bu
	goto l
K:
	m.StepsLeft = b
	return aD
L:
	m.StepsLeft = b - 1
	Fn5077(m, s, 25214670)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = s
		k = S
		l = T
		n = U
		o = 8
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bw, bx, by, bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, n, ab, ac, ad, aK, ae, af, aL, ag, aM, ah, bM, bN, bO int32
	var bP, bQ, bR, bS, o, bT, bU, ai, g, aj, ak, bV, aN, p, bW, bX int32
	var bY, bZ, b0, t, b1, b2, b3, b4, b5, aO, aP, aQ, al, K, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, aR, cf, cg, u, N, O, ch, aS int32
	var ci, aT, cj, ck, am, cl, P, cm, aU, Q, cn, co, aV, cp, v, cq int32
	var aW, aX, an, ao, cr, cs, ct, aY, cu, aZ, cv, ap, aq, ar, as, cw int32
	var cx, cy, cz, cA, cB, w, cC, cD, cE, a0, cF, k, cG, a1, q, h int32
	var a2, j, a3, l, cH, R, S, cI, cJ, a4, a5, T, at, cK, au, cL int32
	var cM, cN, cO, cP, av, cQ, cR, cS, e, a6, a7, cT, cU, cV, cW, cX int32
	var cY, cZ, x, c0, c1, a8, U, r, c2, c3, c4, y, c5, a9, c6, ba int32
	var c7, c8, aw, c9, z, da, bb, db, bc, dc, ax, dd, V, de, df, dg int32
	var bd, dh, di, be, W, bf, dj, dk, dl, bg, dm, X, Y, Z, dn, do int32
	var dp, dq, dr, ds, ay, dt, du, dv, bh, bi, dw, az, dx, aA, dy, aa int32
	var aB, dz, dA, dB, i, dC, s, dD, bj, aC, dE, aD, dF, dG, dH, dI int32
	var dJ, bk, dK, dL, A, bl, dM, dN, dO, dP, dQ, dR, dS, aE, dT, dU int32
	var bm, B, bn, dV, dW, bo, dX, dY, dZ, d0, aF, d1, bp, d2, d3, bq int32
	var br, d4, d5, d6, d7, d8, d9, bs, ea, eb, ec, ed, ee, aG, ef, aH int32
	var aI, aJ, eg, bt, bu, bv, eh, ei, ej, C, D, E, F, G, H, I int32
	var J, ek, el, em, en, eo, ep, d, eq, er, es int32
	f = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	n = l0
	ab = l1
	ac = l2
	ad = f
	aK = f
	ae = f
	af = f
	aL = f
	ag = f
	aM = f
	ah = f
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	o = f
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	g = aK
	aj = aL
	ak = aM
n:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(o == aN) != 0 {
		goto o
	}
	k = ag
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	a1 = ae
	q = ah
r:
	h = n
	a2 = ad
	j = a1
	a3 = af
	l = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto t
	}
	T = a2
	at = a3
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	az = T
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	aa = az
	aB = at
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	i = aa
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	s = base.B2i32(i == 0)
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	aC = h
E:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	ee = m.G1
	if ee == 0 {
		goto H
	}
	aG = aC
I:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	aH = aG
	aI = i
	aJ = s
d:
	eg = m.G1
	if eg == 0 {
		goto K
	}
	bt = aH
	bu = aI
	bv = aJ
L:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 44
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
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bB
	ab = bL
	ac = bC
	ad = bD
	aK = bE
	ae = bF
	af = bG
	aL = bH
	ag = bJ
	aM = bI
	ah = bK
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = J
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 44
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
	o = bS
	goto l
m:
	bU = m.G0
	ai = bU - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	g = ai
	aj = 0
	ak = n + 12
	goto n
o:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto P
	}
	aO = p
	aP = p
	aQ = p
	al = p
	K = p
Q:
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	L = p
S:
	cd = m.G1
	if cd == 0 {
		goto T
	}
	u = aO
	N = aP
	O = aQ
U:
	ch = m.G1
	if N != 0 {
		goto V
	}
	aS = 1
W:
	if aS != 0 {
		goto X
	}
	P = u
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	Q = N
aa:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
	v = P
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	an = Q
	ao = K
ae:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(L == 2) != 0 {
		goto af
	}
	aY = al
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	aZ = v
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		C = n
		D = ad
		E = ae
		F = af
		G = aj
		H = ag
		I = ah
		J = 0
		goto a
	}
	k = a0
	goto p
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = b1
	aP = b5
	aQ = b2
	al = b4
	K = b3
	goto Q
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = as
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = al
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	a0 = 0
	goto e
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto S
T:
	ce = m.G0
	aR = ce - 16
	m.G0 = aR
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cg = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cf
	N = base.B2i32(cg == 0)
	O = aR
	goto U
V:
	aS = ch
	goto W
X:
	ci = m.G1
	aT = 0
	if base.B2i32(ci == aT)|base.B2i32(L == aT) != 0 {
		goto al
	}
	am = u
am:
	cl = m.G1
	if cl == 0 {
		aZ = am
		goto aj
	}
	P = am
	goto Y
al:
	m.StepsLeft = b - 1
	cj = Fn5602(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ap = u
		aq = N
		ar = K
		as = 0
		goto c
	}
	am = cj
	goto am
Z:
	m.StepsLeft = b - 1
	aU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	Q = aU
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn5601(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cp = m.G1
	if cp == aV {
		ap = P
		aq = Q
		ar = K
		as = aV
		goto c
	}
	v = co
	goto ac
ad:
	aW = v + 20
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = v + 12
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	an = aW
	ao = aX
	goto ae
af:
	m.StepsLeft = b - 1
	cs = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ap = v
		aq = an
		ar = ao
		as = 2
		goto c
	}
	aY = cs
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = aY
	goto ai
ak:
	m.G0 = O + 16
	a0 = aZ
	goto e
q:
	a1 = 0
	q = n + 20
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = R & 8192
	if S == 0 {
		goto an
	}
	if uint32(int32(uint32(R)>>15)&127) <= uint32(j) {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	a4 = ak
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+l)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
	T = a5
	at = S
	goto u
an:
	cI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cI <= j {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = cJ
	goto ao
v:
	au = 0
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	e = T
	a6 = au
	a7 = au
aq:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	x = au
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	U = a6
	r = a7
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	y = U
aw:
	c5 = m.G1
	if y != 0 {
		goto ax
	}
	a9 = 1
ay:
	if a9 != 0 {
		goto az
	}
	z = y
aA:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(x == 1) != 0 {
		goto aB
	}
	ax = e
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	V = ax
aE:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(x == 2) != 0 {
		goto aF
	}
	bd = V
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	be = bd
aI:
	W = be
	bf = z
aJ:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(x == 3) != 0 {
		goto aK
	}
	bg = W
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dw = m.G1
	if dw == bi {
		C = h
		D = T
		E = j
		F = at
		G = l
		H = k
		I = q
		J = bi
		goto a
	}
	az = bh
	goto w
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = cQ
	a6 = cS
	a7 = cR
	goto aq
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = Z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = r
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bh = 0
	goto f
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	x = cZ
	goto as
at:
	c1 = m.G0
	a8 = c1 - 16
	m.G0 = a8
	U = base.B2i32(e == 0)
	r = a8
	goto au
av:
	if U != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c3&31 == 5 {
		W = e
		bf = U
		goto aJ
	}
g:
	c4 = *(*int32)(unsafe.Add(a, _consts[45]))
	y = c4
	goto aw
ax:
	a9 = c5
	goto ay
az:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(x == ba) != 0 {
		goto aN
	}
	aw = y
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
aQ:
	z = aw
	goto aA
aN:
	m.StepsLeft = b - 1
	c7 = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		X = e
		Y = y
		Z = 0
		goto b
	}
	aw = c7
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[45])) = aw
	goto aQ
aB:
	bb = 0
	m.StepsLeft = b - 1
	db = Fn11015(m, e, z, bb, bb, e)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dc = m.G1
	if dc == bc {
		X = e
		Y = z
		Z = bc
		goto b
	}
	ax = db
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	V = r + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	df = Fn9568(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		X = V
		Y = z
		Z = 2
		goto b
	}
	bd = df
	goto aG
aH:
	di = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = di
	goto aI
aK:
	m.StepsLeft = b - 1
	dk = Fn5397(m, W)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		X = W
		Y = bf
		Z = 3
		goto b
	}
	bg = dk
	goto aL
aM:
	m.G0 = r + 16
	bh = bg
	goto f
x:
	aA = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = dy
	aB = aA
	goto y
z:
	m.StepsLeft = b - 1
	dA = Fn5394(m, k, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		C = h
		D = aa
		E = j
		F = aB
		G = l
		H = k
		I = q
		J = 2
		goto a
	}
	i = dA
	goto A
B:
	s = aB
	goto C
D:
	if s != 0 {
		aG = h
		goto I
	}
	bj = base.B2i32(i == -1)
	if i == -1 {
		bt = bj
		bu = i
		bv = s
		goto L
	}
	aC = bj
	goto E
F:
	aD = 0
	dF = m.G1
	if dF == 2 {
		goto aR
	}
	A = i
	bl = aD
aS:
	dM = m.G1
	if dM == 2 {
		goto aT
	}
	aE = aD
aU:
	dT = m.G1
	if dT == 0 {
		goto aV
	}
	B = bl
	bn = aD
aW:
	dV = m.G1
	if dV == 0 {
		goto aX
	}
aY:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(aE == bo) != 0 {
		goto aZ
	}
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
a2:
	dZ = m.G1
	if dZ == 0 {
		goto a3
	}
	aF = B
a4:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aE == 1) != 0 {
		goto a5
	}
a6:
	d3 = m.G1
	if d3 == 0 {
		goto a7
	}
a8:
	ed = m.G1
	if ed == 1 {
		C = aC
		D = i
		E = j
		F = s
		G = l
		H = k
		I = q
		J = 3
		goto a
	}
	goto G
aR:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	dL = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	A = dK
	bl = dL
	goto aS
h:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = br
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = A
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	goto a8
aT:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aE = dS
	goto aU
aV:
	dU = m.G0
	bm = dU - 16
	m.G0 = bm
	B = bm
	bn = base.B2i32(4294967287 < uint32(A-9))
	goto aW
aX:
	if bn != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, B)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bq = B
		br = 0
		goto h
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	d0 = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	aF = d0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5245(m, aF, A)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d2 = m.G1
	if d2 == bp {
		bq = aF
		br = bp
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	h = aG
	a2 = i
	j = j + 1
	a3 = s
	l = l + 4
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return k
M:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		C = bt
		D = bu
		E = j
		F = bv
		G = l
		H = k
		I = q
		J = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var h, ab, ac, O, P, ad, Q, R, S, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, aY, n, ae, o, af, v, g, p, aZ, ag, ah, a0, a1, T int32
	var a2, U, a3, q, r, c, ai, aj, ak, a4, s, a5, w, a6, x, a7 int32
	var y, a8, V, k, al, am, an, ao, W, ap, aq, ar, X, as, at, a9 int32
	var t, au, ba, i, Y, j, bb, bc, av, aw, bd, be, u, bf, bg, ax int32
	var bh, z, bi, bj, bk, A, B, bl, bm, bn, ay, bo, az, bp, aA, Z int32
	var C, D, E, bq, F, br, bs, bt, aa, bu, aB, bv, bw, G, H, I int32
	var J, K, L, N, bx, by, bz, bA, bB, bC, f, bD, bE, bF int32
	d = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	h = l0
	ab = d
	ac = d
	O = d
	P = d
	ad = d
	Q = d
	R = d
	S = d
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	l = d
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = ab
	g = ac
	p = ad
l:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(l == ag) != 0 {
		goto m
	}
	T = v
n:
	a2 = m.G1
	if a2 != 0 {
		goto o
	}
	U = base.B2i32(T == 0)
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	q = R
	r = S
r:
	c = T
	ai = U
	aj = P
	ak = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	i = ai
	Y = aj
	j = ak
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	u = Y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	z = i
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	A = c
	B = j
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	ay = A
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	aA = ay
E:
	Z = aA
	C = z
	D = u
	E = B
e:
	bq = m.G1
	if bq != 0 {
		goto F
	}
	F = g + 8
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
	aa = F
I:
	bu = m.G1
	if aa != 0 {
		goto J
	}
	aB = 1
K:
	if aB == 0 {
		c = aa
		ai = C
		aj = D
		ak = E
		goto s
	}
f:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 36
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
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aH
	ab = aP
	ac = aI
	O = aJ
	P = aK
	ad = aL
	Q = aM
	R = aN
	S = aO
	goto h
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 36
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto j
k:
	aY = m.G0
	n = aY - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	v = n + 8
	g = n
	p = ae
	goto l
m:
	ah = 0
	m.StepsLeft = b - 1
	a0 = Fn10151(m, 2598, v, -1, ah, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		G = v
		H = O
		I = P
		J = Q
		K = R
		L = S
		N = ah
		goto a
	}
	T = a0
	goto n
o:
	U = O
	goto p
q:
	if U != 0 {
		goto f
	}
	q = h + 20
	r = h + 16
	goto r
t:
	s = c + 9
	if s&3 == 0 {
		k = s
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a5 == 0 {
		goto M
	}
	w = c + 10
	if w&3 == 0 {
		k = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a6 == 0 {
		t = w
		goto c
	}
	x = c + 11
	if x&3 == 0 {
		k = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		t = x
		goto c
	}
	y = c + 12
	if y&3 == 0 {
		k = y
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 == 0 {
		t = y
		goto c
	}
	V = c + 13
	if V&3 != 0 {
		t = V
		goto c
	}
	k = V
b:
	al = k - 5
	am = k - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	W = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = W
		goto N
	}
	ar = ao
	X = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a9 != 0 {
		ar = at
		X = X + as
		goto O
	}
	t = at
c:
	au = t - s
P:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	i = s
	Y = base.B2i32(ba == 0)
	j = au
	goto u
M:
	au = 0
	goto P
v:
	if Y != 0 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bc != 46 {
		goto d
	}
	av = j - 1
	switch av {
	case 0:
		Z = c
		C = i
		D = av
		E = j
		goto e
	case 1:
		goto Q
	default:
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(p+12)))
	u = be
	goto w
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	bd = base.B2i32(aw == 46)
	if aw == 46 {
		Z = c
		C = i
		D = bd
		E = j
		goto e
	}
	goto d
x:
	m.StepsLeft = b - 1
	bg = Fn9520(m, i, j, u)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		G = c
		H = i
		I = u
		J = j
		K = q
		L = r
		N = ax
		goto a
	}
	z = bg
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	bj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	B = bj
	goto A
B:
	m.StepsLeft = b - 1
	bm = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, z, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		G = A
		H = z
		I = u
		J = B
		K = q
		L = r
		N = 2
		goto a
	}
	ay = bm
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = base.B2i32(az == 0)
	if az == 0 {
		goto f
	}
	aA = bp
	goto E
F:
	F = Z
	goto G
H:
	m.StepsLeft = b - 1
	bs = Fn10151(m, 2598, F, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		G = F
		H = C
		I = D
		J = E
		K = q
		L = r
		N = 3
		goto a
	}
	aa = bs
	goto I
J:
	aB = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bw
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn5503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, o, g int32
	var c, aj, ak, al, am, bi, bj, bk, bl, bm, bn, bo, h, bp, bq, an int32
	var ao, L, i, x, j, br, ap, aq, N, bs, ar, bt, bu, bv, bw, bx int32
	var by, bz, z, bA, bB, bC, bD, bE, bF, bG, bH, as, at, bI, bJ, au int32
	var bK, bL, bM, bN, bO, bP, av, bQ, bR, bS, bT, bU, aw, bV, ax, d int32
	var bW, A, bX, ay, O, P, bY, bZ, b0, b1, b2, b3, b4, b5, B, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, az, aA, ce, cf, aB, cg, ch, ci, cj int32
	var ck, cl, aC, cm, cn, co, cp, cq, aD, aE, cr, aF, y, k, cs, aG int32
	var ct, cu, cv, cw, cx, cy, cz, e, cA, cB, cC, cD, cE, cF, cG, Q int32
	var cH, R, cI, cJ, aH, aI, aJ, S, cK, aK, cL, cM, cN, aL, cO, cP int32
	var aM, cQ, cR, cS, cT, cU, aN, cV, cW, cX, cY, cZ, aO, c0, T, c1 int32
	var aP, c2, U, l, c3, aQ, c4, c5, c6, c7, c8, c9, da, C, db, dc int32
	var dd, de, df, dg, dh, D, di, aR, dj, aS, dk, dl, E, dm, aT, aU int32
	var dn, do, V, dp, aV, dq, dr, ds, W, dt, du, dv, X, Y, dw, dx int32
	var dy, dz, dA, aW, dB, dC, dD, dE, dF, dG, dH, aX, aY, F, Z, G int32
	var dI, aZ, dJ, dK, a0, H, I, dL, a1, dM, dN, aa, dO, dP, dQ, ab int32
	var J, dR, dS, dT, dU, dV, dW, ac, dX, dY, dZ, K, ad, ae, d0, d1 int32
	var d2, d3, d4, d5, d6, af, d7, a2, d8, d9, ag, ea, a3, eb, ec, a4 int32
	var a5, ed, ee, ef, eg, eh, ei, ah, ej, ek, el, em, en, ai, eo, p int32
	var q, r, s, t, u, v, ep, eq, er, es, et, eu, n, ev, ew, ex int32
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	o = l0
	g = l1
	c = l2
	aj = w
	ak = w
	al = w
	am = w
n:
	bi = m.G1
	if bi == 2 {
		goto o
	}
	h = w
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	L = aj
	i = ak
	x = al
	j = am
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	N = L
t:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(h == ar) != 0 {
		goto u
	}
	ax = N
v:
	d = ax
d:
	bW = m.G1
	if bW != 0 {
		goto w
	}
	A = base.B2i32(c == 2)
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	P = A
z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aF = x
B:
	y = P
	k = aF
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	T = o
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	U = T
	l = c
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	F = U
	Z = y
	G = j
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	H = F
	I = Z
L:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aa = H
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	ab = aa
	J = I
P:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	ai = J
f:
	eo = m.G1
	if eo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bb
	g = bh
	c = bc
	aj = be
	ak = bd
	al = bf
	am = bg
	goto n
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = v
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	m.StepsLeft = b
	return 0
o:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto p
q:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	ao = -1
	L = ao
	i = an
	x = ao
	j = base.B2i32(g == 2)
	goto r
s:
	if j != 0 {
		d = L
		goto d
	}
	ap = 0
	aq = base.B2i32(g&1 == ap)
	if aq != ap {
		N = aq
		goto t
	}
	d = g >> 1
	goto d
u:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	z = g
V:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto W
	}
	as = 0
X:
	if base.B2i32(bA == 0)|base.B2i32(as == 0) != 0 {
		goto Y
	}
	au = z
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G1
	if bV == 1 {
		p = o
		q = g
		r = c
		s = N
		t = x
		u = j
		v = 0
		goto a
	}
	ax = aw
	goto v
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto V
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + av
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + av
	aw = 0
	goto g
W:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto X
Y:
	at = 0
	m.StepsLeft = b - 1
	bI = Fn7433(m, z, at)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ab
	}
	au = bI
	goto Z
aa:
	aw = au
	goto g
w:
	A = g
	goto x
y:
	if A != 0 {
		y = A
		k = x
		goto e
	}
	ay = 0
	O = base.B2i32(c&1 == ay)
	if O != ay {
		P = O
		goto z
	}
	y = O
	k = c >> 1
	goto e
A:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	B = c
ad:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	az = 0
af:
	if base.B2i32(b6 == 0)|base.B2i32(az == 0) != 0 {
		goto ag
	}
	aB = B
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = 1
	cr = m.G1
	if cr == aE {
		p = o
		q = P
		r = c
		s = d
		t = x
		u = j
		v = aE
		goto a
	}
	aF = aD
	goto B
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	B = b5
	goto ad
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aA
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aC
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aC
	aD = 0
	goto h
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto af
ag:
	aA = 0
	m.StepsLeft = b - 1
	ce = Fn7433(m, B, aA)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aj
	}
	aB = ce
	goto ah
ai:
	aD = aB
	goto h
C:
	aG = 0
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	e = o
al:
	cA = m.G1
	if cA == 2 {
		goto am
	}
	Q = aG
an:
	cH = m.G1
	if cH != 0 {
		goto ao
	}
	R = base.B2i32(e == 0)
ap:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto aq
	}
	if R != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&2048 != 0 {
		goto b
	}
	aI = base.B2i32(aH&16415 != 16389)
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	S = 0
	cK = m.G1
	if base.B2i32(cK == S)|base.B2i32(Q == S) != 0 {
		goto au
	}
	aK = S
av:
	if aK != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
b:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c0 = m.G1
	if c0 == 1 {
		p = o
		q = y
		r = c
		s = d
		t = k
		u = j
		v = 2
		goto a
	}
	T = aO
	goto D
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	e = cz
	goto al
j:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aN
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aN
	aO = 0
	goto i
am:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	Q = cG
	goto an
ao:
	R = aG
	goto ap
aq:
	aI = R
	goto ar
as:
	aJ = cI
	goto at
au:
	aK = aJ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = 0
		goto j
	}
	goto ax
ay:
	aO = e
	goto i
az:
	m.StepsLeft = b - 1
	Fn5180(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cO = m.G1
	if cO == aL {
		aM = aL
		goto j
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = T + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aP
	l = c2
	goto F
G:
	aQ = 0
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	C = l
aD:
	db = m.G1
	if db == 2 {
		goto aE
	}
	D = aQ
aF:
	di = m.G1
	if di != 0 {
		goto aG
	}
	aR = base.B2i32(C == 0)
aH:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	E = C
aJ:
	dm = m.G1
	aT = 0
	if base.B2i32(dm == aT)|base.B2i32(D == aT) != 0 {
		goto aK
	}
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	V = E
aN:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(D == 1) != 0 {
		goto aO
	}
aP:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	W = V
aR:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(D == 2) != 0 {
		goto aS
	}
aT:
	dv = m.G1
	if dv == 0 {
		goto aU
	}
k:
	dG = m.G1
	if dG == 1 {
		p = U
		q = y
		r = l
		s = d
		t = k
		u = j
		v = 3
		goto a
	}
	goto H
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	C = da
	goto aD
c:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Y
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + aW
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = X
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aW
	goto k
aE:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	D = dh
	goto aF
aG:
	aR = aQ
	goto aH
aI:
	if aR != 0 {
		dl = *(*int32)(unsafe.Add(a, _consts[11]))
		E = dl
		goto aJ
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dk = base.B2i32(aS < 0)
	if aS < 0 {
		V = dk
		goto aN
	}
	goto k
aK:
	aU = 0
	m.StepsLeft = b - 1
	Fn5036(m, E, 25238149, aU)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		X = E
		Y = aU
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn10146(m)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dq = m.G1
	if dq == aV {
		X = V
		Y = aV
		goto c
	}
	goto aP
aQ:
	ds = *(*int32)(unsafe.Add(a, _consts[11]))
	W = ds
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5036(m, W, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = W
		Y = 2
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	aY = 2
	F = aX
	Z = aY
	G = base.B2i32(aX == aY)
	goto J
K:
	if G != 0 {
		ai = Z
		goto f
	}
	aZ = F + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if dJ&32 != 0 {
		goto aV
	}
	a0 = aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a0
	H = i + 4
	I = 1
	goto L
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = dK
	goto aW
M:
	a1 = 4
	m.StepsLeft = b - 1
	dM = Fn10151(m, 2784, H, -1, 0, a1)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = H
		q = I
		r = l
		s = d
		t = k
		u = G
		v = a1
		goto a
	}
	aa = dM
	goto N
O:
	if aa != -1 {
		ai = I
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, _consts[43]))
	dQ = *(*int32)(unsafe.Add(a, uint32(l+24)))
	ab = dP
	J = dQ
	goto P
Q:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	K = 25226813
	ad = ab
	ae = J
aY:
	d0 = m.G1
	if d0 == 2 {
		goto aZ
	}
	af = 0
a0:
	d7 = m.G1
	a2 = 0
	if base.B2i32(d7 == a2)|base.B2i32(af == a2) != 0 {
		goto a1
	}
	ag = K
a2:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(af == 1) != 0 {
		goto a3
	}
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	em = m.G1
	if em == 1 {
		p = ab
		q = J
		r = l
		s = d
		t = k
		u = G
		v = 5
		goto a
	}
	goto R
aX:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = dX
	ad = dY
	ae = dZ
	goto aY
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto a6
aZ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	af = d6
	goto a0
a1:
	m.StepsLeft = b - 1
	d8 = Fn5172(m, K, ad, ae)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		a4 = K
		a5 = 0
		goto l
	}
	ag = d8
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5210(m, ag)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eb = m.G1
	if eb == a3 {
		a4 = ag
		a5 = a3
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = i + 16
	m.StepsLeft = b
	return ai
}
func Fn5709(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aZ, a0, a1, a2, a3, w, a4, a5, a6, a7, k, i, ab, ac, a8 int32
	var a9, ba, bb, bc, bd, be, j, bf, bg, ad, bh, ae, af, d, h, bi int32
	var ag, ah, ai, G, bj, aj, ak, bk, bl, bm, bn, bo, al, bp, bq, H int32
	var x, br, bs, bt, bu, bv, bw, bx, am, by, bz, an, bA, ao, bB, bC int32
	var bD, bE, bF, bG, bH, bI, ap, bJ, bK, bL, bM, bN, c, bO, aq, bP int32
	var bQ, I, ar, J, as, K, bR, at, bS, au, l, bT, av, L, N, bU int32
	var aw, bV, bW, bX, bY, bZ, ax, b0, b1, O, y, b2, b3, b4, b5, b6 int32
	var b7, b8, ay, b9, ca, az, cb, aA, cc, cd, ce, cf, cg, ch, ci, cj int32
	var aB, ck, cl, cm, aC, cn, co, P, cp, Q, cq, R, aD, S, aE, cr int32
	var z, cs, T, ct, cu, aF, A, cv, B, cw, cx, cy, cz, cA, n, cB int32
	var cC, cD, cE, cF, o, e, aG, aH, aI, cG, cH, cI, cJ, cK, cL, cM int32
	var aJ, cN, cO, p, U, cP, cQ, C, aK, cR, aL, V, g, W, X, cS int32
	var aM, cT, cU, Y, cV, q, aN, Z, cW, aO, f, cX, cY, cZ, c0, c1 int32
	var c2, c3, r, c4, c5, c6, aP, c7, D, c8, aQ, c9, da, db, dc, dd int32
	var de, aR, df, dg, aa, E, dh, di, dj, dk, dl, dm, dn, aS, do, dp int32
	var aT, dq, aU, dr, ds, dt, du, dv, dw, dx, dy, aV, dz, dA, dB, dC int32
	var dD, aW, aX, dE, dF, dG, s, t, u, dH, dI, dJ, dK, dL, dM, F int32
	var dN, dO, dP int32
	var aY int64
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = l0
	i = l1
	ab = v
	ac = v
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	j = v
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	af = v
	d = ab
	h = ac
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	G = k
o:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(j == aj) != 0 {
		goto p
	}
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	c = G
c:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	N = c
t:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	P = N
d:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	A = P
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	D = A
A:
	c8 = m.G1
	if c8 == 0 {
		goto B
	}
C:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	aW = D
	aX = d
G:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	dG = m.G1
	if dG == 0 {
		goto J
	}
	m.StepsLeft = b
	return
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = a4
	i = a5
	ab = a6
	ac = a7
	goto i
b:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = u
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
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
	ad = bg - 16
	m.G0 = ad
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bh & 31
	af = base.B2i32(uint32(ae-1) < 15)
	d = ae
	h = ad
	goto m
n:
	if af != 0 {
		c = k
		goto c
	}
	if 31 < uint32(d) {
		P = k
		goto d
	}
	ag = int32(1) << (uint(d) % 32)
	if ag&337379328 != 0 {
		c = k
		goto c
	}
	ah = ag & -530448383
	if ah != 0 {
		N = ah
		goto t
	}
	ai = base.B2i32(d != 27)
	if d != 27 {
		P = ai
		goto d
	}
	G = ai
	goto o
p:
	ak = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	H = 25187172
	x = ak
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	am = ak
N:
	by = m.G1
	if by == 0 {
		goto O
	}
P:
	bA = m.G1
	ao = 0
	if base.B2i32(bA == ao)|base.B2i32(am == ao) != 0 {
		goto Q
	}
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
T:
	bM = m.G1
	if bM == 1 {
		s = G
		t = d
		u = 0
		goto b
	}
	goto q
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	H = bp
	x = bq
	goto L
U:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	goto T
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = bx
	goto N
O:
	bz = m.G0
	an = bz - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = x
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5064(m, H, x)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aq != bP {
		goto V
	}
	I = c + 16
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	au = Fn12690(m, 2004)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		aW = c
		aX = I
		goto G
	}
	l = au
e:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l+2000))) = bT
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	av = l
	L = 0
X:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(av+L<<2))) = i
	m.G0 = h + 16
	m.StepsLeft = b
	return
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bQ
	L = aq
	goto X
W:
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	as = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, uint32(K+2000)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bR
	at = c + 20
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(bS) <= uint32(J) {
		l = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	l = K
	goto e
u:
	aw = 0
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	O = 25186758
	y = aw
Z:
	b2 = m.G1
	if b2 == 2 {
		goto aa
	}
	ay = aw
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
ad:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(ay == aA) != 0 {
		goto ae
	}
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
ah:
	aC = 1
	cn = m.G1
	if cn == aC {
		s = N
		t = d
		u = aC
		goto b
	}
	goto v
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	O = b0
	y = b1
	goto Z
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	goto ah
aa:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ay = b8
	goto ab
ac:
	ca = m.G0
	az = ca - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = y
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5064(m, O, y)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Q = 0
	cq = m.G0
	R = cq - 16
	m.G0 = R
	aD = *(*int32)(unsafe.Add(a, _consts[26]))
	if aD == Q {
		goto aj
	}
	z = aD
ak:
	if z != 0 {
		goto al
	}
am:
	T = z
f:
	m.StepsLeft = b - 1
	ct = Fn5582(m, T)
	a = m.M
	b = m.StepsLeft
	aF = ct
an:
	m.G0 = R + 16
	A = aF
	goto y
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aF = cu
	goto an
aj:
	m.StepsLeft = b - 1
	S = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aE == 0 {
		T = Q
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	z = cr
	goto ak
al:
	cs = *(*int32)(unsafe.Add(a, _consts[46]))
	if cs == 0 {
		goto ao
	}
	goto am
z:
	B = 0
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	o = A
	e = i
	aG = B
	aH = B
	aI = B
aq:
	cG = m.G1
	if cG == 2 {
		goto ar
	}
	aJ = B
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	p = aG
	U = aH
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
	V = o
	g = p
	W = U
	X = aI
aw:
	cS = m.G1
	aM = 0
	if base.B2i32(cS == aM)|base.B2i32(aJ == aM) != 0 {
		goto ax
	}
	Y = V
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
	aO = g
aA:
	f = aO
a:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		s = A
		t = d
		u = 2
		goto b
	}
	D = aP
	goto A
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = cB
	e = cC
	aG = cF
	aH = cD
	aI = cE
	goto aq
aC:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	aP = 0
	goto g
ar:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aJ = cM
	goto as
at:
	cO = *(*int32)(unsafe.Add(a, uint32(o+536)))
	p = 0
	U = base.B2i32(uint32(e) < uint32(cO))
	goto au
av:
	if U != 0 {
		f = p
		goto a
	}
	if e&3 != 0 {
		f = p
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o+540)))
	if uint32(cQ) < uint32(e) {
		f = p
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o+524)))
	aK = 0
	if C != 0 {
		goto aD
	}
	aL = aK
aE:
	V = C
	g = aK
	W = C + 8
	X = aL
	goto aw
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = cR
	goto aE
ax:
	m.StepsLeft = b - 1
	cT = Fn12648(m, e, W, X, 4, 2799)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aC
	}
	Y = cT
	goto ay
az:
	if Y == 0 {
		f = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q == 0 {
		f = g
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q+18))))
	if aN == 0 {
		f = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(e) < uint32(Z) {
		f = g
		goto a
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(q+16))))
	if uint32(cW*aN+Z) <= uint32(e) {
		f = g
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(q+8)))
	aO = base.B2i32(uint64(aY*base.I64_extend_i32_u(e-Z)&281474976710655) < uint64(aY))
	goto aA
aB:
	aP = f
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	if D != 0 {
		goto aF
	}
	aQ = 25186709
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
	goto C
aF:
	aQ = 25187093
	goto aG
D:
	da = m.G1
	if da == 2 {
		goto aH
	}
	aa = 25208492
	E = h
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	aS = 0
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
aM:
	dq = m.G1
	aU = 0
	if base.B2i32(dq == aU)|base.B2i32(aS == aU) != 0 {
		goto aN
	}
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
aQ:
	dC = m.G1
	if dC == 1 {
		s = D
		t = d
		u = 3
		goto b
	}
	goto E
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aR)))
	dg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aa = df
	E = dg
	goto aI
aR:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aa
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = E
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	goto aQ
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aS = dn
	goto aK
aL:
	dp = m.G0
	aT = dp - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = E
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5064(m, aa, E)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aR
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		s = aW
		t = aX
		u = 4
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, c, v, w, aw, T, ax, o, p, q, r, bo, bp, bq, br, bs int32
	var bt, bu, x, bv, ay, i, k, bw, y, az, aA, aB, l, U, aC, f int32
	var aD, z, j, bx, aE, by, A, h, bz, bA, bB, B, s, bC, aF, bD int32
	var bE, C, bF, D, aG, V, bG, W, aH, X, aI, aJ, Y, aK, aL, aM int32
	var aN, n, E, Z, F, bH, aO, G, aP, aQ, aR, aS, bI, aa, ab, ac int32
	var ad, ae, af, ag, bJ, H, bK, aT, bL, bM, bN, bO, bP, I, bQ, bR int32
	var bS, bT, ah, ai, J, aU, bU, bV, bW, bX, bY, bZ, b0, aV, b1, b2 int32
	var t, aj, ak, b3, aW, al, b4, b5, aX, b6, b7, b8, b9, ca, cb, cc int32
	var K, cd, ce, cf, aY, aZ, cg, a0, L, N, u, O, P, Q, R, S int32
	var ch, a1, a2, a3, a4, a5, a6, a7, a8, ci, cj, am, ck, cl, cm, an int32
	var ao, ap, aq, ar, as, at, au, av, cn, co, cp, cq, cr, cs, e, ct int32
	var cu, cv int32
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	c = l0
	v = l1
	w = l2
	aw = g
	T = g
	ax = g
	o = g
	p = g
	q = g
	r = g
f:
	bo = m.G1
	if bo == 2 {
		goto g
	}
	x = g
h:
	bv = m.G1
	if bv == 0 {
		goto i
	}
	i = aw
	k = ax
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	az = T
	aA = k
	aB = q
	l = r
l:
	U = i
	aC = az
	f = aA
	aD = o
	z = p
	j = aB
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto n
	}
	A = aC
	h = aD
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	B = U
	s = A
q:
	bC = m.G1
	aF = 0
	if base.B2i32(bC == aF)|base.B2i32(x == aF) != 0 {
		goto r
	}
	C = z
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	aK = B
	aL = s
	aM = h
	aN = C
u:
	n = aK
	E = aL
	Z = aM
	F = aN
c:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	aQ = f
	aR = Z
	aS = j
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	aa = n
	ab = E
	ac = aQ
	ad = aR
	ae = F
	af = aS
	ag = l
y:
	bJ = m.G1
	if bJ != 0 {
		goto z
	}
	H = c + 16
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto B
	}
	a0 = ab
C:
	L = H
	N = aa
	u = a0
	O = ac
	P = ad
	Q = ae
	R = af
	S = ag
a:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	a1 = L
	a2 = N
	a3 = u
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	am = a1
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = be
	v = bn
	w = bf
	aw = bg
	T = bh
	ax = bi
	o = bj
	p = bl
	q = bk
	r = bm
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = av
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = b
	return 0
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	x = bu
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ay
	k = ay & 32768
	goto j
k:
	if k != 0 {
		aa = i
		ab = T
		ac = k
		ad = o
		ae = p
		af = q
		ag = r
		goto y
	}
	y = 0
	if i&983040 == y {
		L = c
		N = i
		u = y
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	if i&15728640 == 0 {
		L = c
		N = i
		u = y
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	az = y
	aA = c + 20
	aB = 0
	l = c + 16
	goto l
n:
	aE = j + l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	A = base.B2i32(by == 0)
	h = aE
	goto o
p:
	if A != 0 {
		n = U
		E = A
		Z = h
		F = z
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bB
	s = bA
	goto q
r:
	m.StepsLeft = b - 1
	bD = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, B, s, w)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		an = c
		ao = B
		ap = s
		aq = f
		ar = h
		as = z
		at = j
		au = l
		av = 0
		goto b
	}
	C = bD
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&32768 != 0 {
		a1 = c
		a2 = D
		a3 = s
		a4 = f
		a5 = h
		a6 = C
		a7 = j
		a8 = l
		goto E
	}
	aG = 0
	V = C - 1
	switch V {
	case 0, 2:
		L = c
		N = D
		u = aG
		O = f
		P = h
		Q = V
		R = j
		S = l
		goto a
	case 1:
	default:
		n = D
		E = aG
		Z = h
		F = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 10
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bG)
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	X = int32(uint32(W)>>(uint(aH)%32))&15 - 1
	aI = W & -983041
	aJ = X<<(uint(aH)%32) | aI
	if X != 0 {
		goto K
	}
	Y = W & -16711681
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aK = Y
	aL = aJ
	aM = X
	aN = aI
	goto u
K:
	Y = aJ
	goto L
v:
	aO = f + 8
	G = j + 1
	aP = base.B2i32(uint32(G) < uint32(int32(uint32(n)>>20)&15))
	if uint32(G) < uint32(int32(uint32(n)>>20)&15) {
		U = n
		aC = E
		f = aO
		aD = aP
		z = F
		j = G
		goto m
	}
	aQ = aO
	aR = aP
	aS = G
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	H = c
	goto A
B:
	aT = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	ah = H
	ai = v
	J = w
	aU = aT
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	aV = aT
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	aj = ai
	ak = aU
R:
	b3 = m.G1
	aW = 0
	if base.B2i32(b3 == aW)|base.B2i32(aV == aW) != 0 {
		goto S
	}
	aX = J
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cg = m.G1
	if cg == aZ {
		an = H
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		at = af
		au = ag
		av = aZ
		goto b
	}
	a0 = aY
	goto C
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = bQ
	ai = bR
	J = bS
	aU = bT
	goto N
V:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = al
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ah
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aY = 0
	goto d
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aV = b0
	goto P
Q:
	b2 = m.G0
	t = b2 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ai
	aj = t + 8
	ak = t
	goto R
S:
	al = 0
	m.StepsLeft = b - 1
	b4 = Fn9403(m, ah, 4430, al, aj, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto V
	}
	aX = b4
	goto T
U:
	m.G0 = ak + 16
	aY = aX
	goto d
D:
	m.StepsLeft = b
	return u
F:
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	am = cj
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25231524, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		an = am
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
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, T, U, V, W, X, v, Y, Z, aa, c, j, E, ab, ac, ad int32
	var ae, af, ag, ah, d, ai, l, aj, ak, n, al, F, am, an, k, ao int32
	var w, ap, o, aq, ar, G, as, e, at, f, H, p, q, I, J, K int32
	var L, au, N, x, av, aw, r, ax, ay, az, O, y, aA, aB, s, aC int32
	var aD, aE, P, z, aF, aG, t, aH, aI, aJ, Q, A, aK, aL, u, aM int32
	var aN, aO, R, S, aP, aQ, B, aR, aS, aT, g, h, i, aU, aV, aW int32
	var aX, aY, aZ, C, a0, a1, a2 int32
	D = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	j = l1
	E = D
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = D
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	l = base.B2i32(c == 2)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	n = l
k:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(d == F) != 0 {
		goto l
	}
	k = n
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	o = k
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	e = o
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	J = c
s:
	K = J
	L = e
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	N = K
	x = L
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	r = N
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	O = r
	y = x
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	s = O
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	P = s
	z = y
H:
	aF = m.G1
	if aF == 0 {
		goto I
	}
	t = P
J:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	aJ = m.G1
	if aJ == 0 {
		goto M
	}
	Q = t
	A = z
N:
	aK = m.G1
	if aK == 0 {
		goto O
	}
	u = Q
P:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	aO = m.G1
	if aO == 0 {
		goto S
	}
	R = u
	S = A
T:
	aP = m.G1
	if aP == 0 {
		goto U
	}
	B = R
V:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	aT = m.G1
	if aT == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Y
	j = aa
	E = Z
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto g
h:
	l = E
	goto i
j:
	if l != 0 {
		K = c
		L = l
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[47]))
	n = ak
	goto k
l:
	m.StepsLeft = b - 1
	am = Fn5974(m, c, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		g = c
		h = n
		i = 0
		goto a
	}
	k = am
	goto m
n:
	if k == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w&4096 != 0 {
		N = c
		x = k
		goto v
	}
	if w&4 != 0 {
		O = c
		y = k
		goto B
	}
	if k&-3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w | 4096
b:
	ap = *(*int32)(unsafe.Add(a, _consts[48]))
	o = ap
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn5974(m, c, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		g = c
		h = o
		i = G
		goto a
	}
	e = ar
	goto q
r:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 2 {
		p = f
		goto c
	}
	if f&4 != 0 {
		P = f
		z = e
		goto H
	}
	if f&4096 != 0 {
		Q = f
		A = e
		goto N
	}
	if e&-3 == 0 {
		p = f
		goto c
	}
	H = f | 4
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	p = H
c:
	q = 4100
	I = base.B2i32(p&q == q)
	if p&q == q {
		R = I
		S = e
		goto T
	}
	J = I
	goto s
u:
	m.StepsLeft = b
	return
w:
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	r = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn5036(m, r, 25280308, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		g = r
		h = x
		i = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	s = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn5036(m, s, 25292169, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = s
		h = y
		i = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	t = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn5036(m, t, 25280333, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = t
		h = z
		i = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = *(*int32)(unsafe.Add(a, _consts[28]))
	u = aL
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, u, 25292169, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = u
		h = A
		i = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	B = aQ
	goto V
W:
	m.StepsLeft = b - 1
	Fn5036(m, B, 25292169, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = B
		h = S
		i = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, bT, d, c, ad, aU int32
	var ae, bU, bV, bW, bX, bY, bZ, b0, e, b1, b2, af, f, b3, aV, x int32
	var b4, b5, b6, b7, b8, ag, b9, ca, cb, aW, aX, aY, cc, cd, ce, cf int32
	var cg, ch, ci, aZ, cj, ck, a0, cl, y, ah, r, cm, a1, a2, cn, co int32
	var cp, a3, a4, cq, cr, a5, ai, a6, z, aj, cs, a7, ct, cu, a8, cv int32
	var A, cw, cx, cy, cz, cA, cB, cC, cD, ak, cE, cF, cG, a9, cH, B int32
	var cI, i, cJ, C, cK, ba, bb, bc, al, cL, D, cM, cN, cO, cP, cQ int32
	var s, cR, cS, cT, cU, cV, j, E, am, bd, an, cW, cX, cY, cZ, c0 int32
	var c1, c2, F, c3, c4, G, H, I, c5, be, c6, c7, J, c8, bf, c9 int32
	var da, db, ao, K, ap, L, dc, dd, bg, de, N, df, dg, bh, dh, aq int32
	var ar, as, at, di, dj, dk, dl, dm, dn, t, do, dp, dq, bi, bj, dr int32
	var au, ds, O, dt, P, du, dv, dw, dx, bk, av, dy, Q, dz, aw, dA int32
	var dB, dC, dD, dE, R, dF, dG, dH, dI, S, ax, bl, bm, dJ, dK, dL int32
	var dM, dN, dO, dP, bn, dQ, dR, dS, ay, az, dT, bo, dU, dV, bp, dW int32
	var dX, dY, dZ, d0, d1, d2, T, d3, d4, d5, bq, d6, br, aA, d7, d8 int32
	var U, V, d9, ea, eb, ec, ed, ee, W, ef, eg, eh, ei, X, aB, aC int32
	var aD, ej, ek, el, em, en, eo, ep, eq, bs, bt, er, es, bu, et, eu int32
	var ev, ew, ex, ey, ez, Y, eA, eB, eC, bv, eD, bw, eE, aE, Z, aF int32
	var eF, eG, u, eH, bx, eI, eJ, eK, aG, eL, aa, eM, eN, by, aH, bz int32
	var eO, eP, aI, aJ, eQ, ab, eR, eS, eT, eU, eV, g, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, aK, aL, aM, aN, aO, bA, bB, bC, e4, e5, e6, e7 int32
	var e8, e9, fa, bD, fb, fc, aP, aQ, fd, fe, bE, ac, aR, aS, aT, ff int32
	var bF, fg, fh, bG, fi, fj, fk, fl, fm, fn, fo, h, fp, fq, fr, bH int32
	var fs, bI, bJ, ft, k, l, n, o, p, fu, fv, fw, fx, fy, fz, v int32
	var fA, fB, fC int32
	w = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	d = l0
	c = l1
	ad = w
	aU = w
	ae = w
k:
	bU = m.G1
	if bU == 2 {
		goto l
	}
	e = w
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	f = aU
o:
	b3 = m.G1
	aV = 0
	if base.B2i32(b3 == aV)|base.B2i32(e == aV) != 0 {
		goto p
	}
	B = ad
q:
	cI = m.G1
	if cI != 0 {
		goto r
	}
	i = base.B2i32(d != B)
s:
	cJ = m.G1
	if cJ == 0 {
		goto t
	}
	C = B
u:
	cK = m.G1
	if cK == 0 {
		goto v
	}
	al = C
w:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	au = al
y:
	ds = m.G1
	if ds == 0 {
		aA = au
		goto z
	}
	O = au
b:
	dt = m.G1
	if dt != 0 {
		goto A
	}
	P = base.B2i32(c&1 == 0)
B:
	du = m.G1
	if P|du != 0 {
		goto C
	}
	av = c >> 1
D:
	dy = m.G1
	if dy == 0 {
		goto E
	}
	Q = av
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	br = Q
H:
	aA = br
z:
	d7 = m.G1
	if d7 == 0 {
		goto I
	}
	U = aA
	V = i
J:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	bw = d
L:
	eE = m.G1
	if eE == 0 {
		bJ = c
		goto M
	}
	aE = bw
	Z = U
	aF = V
N:
	eF = m.G1
	if eF == 0 {
		goto O
	}
	u = c
P:
	eH = m.G1
	if u != 0 {
		goto Q
	}
	bx = 1
R:
	if bx != 0 {
		goto S
	}
	aa = u
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	aI = aE
	aJ = aF
V:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	bI = aa
X:
	bJ = bI
M:
	ft = m.G1
	if ft == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bP
	c = bT
	ad = bQ
	aU = bR
	ae = bS
	goto k
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = p
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 20
	m.StepsLeft = b
	return 0
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	e = b0
	goto m
n:
	b2 = m.G0
	af = b2 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = c
	f = af
	goto o
p:
	x = 0
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	aW = x
	aX = x
	aY = x
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	aZ = x
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	y = aW
	ah = aX
	r = aY
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	z = y
	aj = ah
ag:
	cs = m.G1
	a7 = 0
	if base.B2i32(cs == a7)|base.B2i32(aZ == a7) != 0 {
		goto ah
	}
	a8 = aj
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
ak:
	A = z
c:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cH = m.G1
	if cH == 1 {
		k = d
		l = c
		n = ad
		o = ae
		p = 0
		goto a
	}
	B = a9
	goto q
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aW = b9
	aX = cb
	aY = ca
	goto aa
am:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = r
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	a9 = 0
	goto e
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aZ = ci
	goto ac
ad:
	ck = m.G0
	a0 = ck - 16
	m.G0 = a0
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	y = 28502784
	ah = cl
	r = a0
	goto ae
af:
	if ah != 0 {
		A = y
		goto c
	}
	m.StepsLeft = b - 1
	a1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	co = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+32)))
	if cn == cp {
		A = y
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a3 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	a4 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	a5 = cr
ao:
	ai = a5 + 304
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a6 != 0 {
		A = ai
		goto c
	}
	z = ai
	aj = a6
	goto ag
an:
	a5 = a3
	goto ao
ah:
	m.StepsLeft = b - 1
	ct = Fn6350(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto am
	}
	a8 = ct
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	goto ak
al:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	m.G0 = r + 16
	a9 = cx
	goto e
r:
	i = ae
	goto s
t:
	if i != 0 {
		aE = d
		Z = B
		aF = i
		goto N
	}
	C = base.B2i32(c == 0)
	goto u
v:
	if C != 0 {
		O = C
		goto b
	}
	ba = c & 3
	if ba != 0 {
		O = ba
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = base.B2i32(bb&31 != 5)
	if bb&31 != 5 {
		O = bc
		goto b
	}
	al = bc
	goto w
x:
	D = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	j = c
	E = D
	am = 1
	bd = D
	an = D
aq:
	cW = m.G1
	if cW == 2 {
		goto ar
	}
	F = D
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	H = am
	I = bd
au:
	c5 = m.G1
	be = 0
	if base.B2i32(c5 == be)|base.B2i32(F == be) != 0 {
		goto av
	}
	J = E
aw:
	c8 = m.G1
	if c8 == 0 {
		goto ax
	}
	K = J
	ap = H
	L = an
ay:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(F == 1) != 0 {
		goto az
	}
	N = ap
aA:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(F == 2) != 0 {
		goto aB
	}
aC:
	bh = N
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = 1
	dr = m.G1
	if dr == bj {
		k = d
		l = c
		n = al
		o = i
		p = bj
		goto a
	}
	au = bi
	goto y
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = cR
	E = cV
	am = cS
	bd = cT
	an = cU
	goto aq
d:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = at
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = as
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	bi = 0
	goto f
ar:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	F = c2
	goto as
at:
	c4 = m.G0
	G = c4 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	H = G + 12
	I = G
	goto au
av:
	m.StepsLeft = b - 1
	c6 = Fn9592(m, j, E, H)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aq = E
		ar = H
		as = an
		at = 0
		goto d
	}
	J = c6
	goto aw
ax:
	if J == 0 {
		goto aF
	}
	bf = j + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if da&32 != 0 {
		goto aG
	}
	ao = bf
aH:
	K = J - ao
	ap = ao
	L = c9
	goto ay
aF:
	bh = 2
	goto aD
aG:
	db = *(*int32)(unsafe.Add(a, uint32(bf)))
	ao = db
	goto aH
az:
	m.StepsLeft = b - 1
	dd = Fn9591(m, j, K, L)
	a = m.M
	b = m.StepsLeft
	bg = 1
	de = m.G1
	if de == bg {
		aq = K
		ar = ap
		as = L
		at = bg
		goto d
	}
	N = dd
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn9571(m, N, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		aq = K
		ar = N
		as = L
		at = 2
		goto d
	}
	goto aC
aE:
	m.G0 = I + 16
	bi = bh
	goto f
A:
	P = O
	goto B
C:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 2) != 0 {
		goto aI
	}
	bk = P
aJ:
	av = bk
	goto D
aI:
	m.StepsLeft = b - 1
	dw = Fn7407(m, c)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = d
		l = c
		n = P
		o = i
		p = 2
		goto a
	}
	bk = dw
	goto aJ
E:
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(av)
	Q = f + 11
	goto F
G:
	aw = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	S = Q
	ax = 1
	bl = aw
	bm = aw
aL:
	dJ = m.G1
	if dJ == 2 {
		goto aM
	}
	bn = aw
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	ay = bl
	az = bm
aP:
	dT = m.G1
	bo = 0
	if base.B2i32(dT == bo)|base.B2i32(bn == bo) != 0 {
		goto aQ
	}
	bp = S
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d6 = m.G1
	if d6 == 1 {
		k = d
		l = c
		n = Q
		o = i
		p = 3
		goto a
	}
	br = bq
	goto H
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	dG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dF
	ax = dG
	bl = dI
	bm = dH
	goto aL
aT:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bq = 0
	goto g
aM:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bn = dP
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dS = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	ay = dR
	az = dS
	goto aP
aQ:
	m.StepsLeft = b - 1
	dU = Fn9473(m, ay, S, ax, az)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aT
	}
	bp = dU
	goto aR
aS:
	bq = bp
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	d8 = *(*int32)(unsafe.Add(a, _consts[50]))
	U = d8
	V = f + 12
	goto J
K:
	ea = m.G1
	if ea == 2 {
		goto aU
	}
	X = d
	aB = U
	aC = 1
	aD = V
aV:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto aW
	}
	bs = 0
aX:
	if base.B2i32(ej == 0)|base.B2i32(bs == 0) != 0 {
		goto aY
	}
	bu = X
aZ:
	et = m.G1
	if et == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eD = m.G1
	if eD == 1 {
		k = d
		l = c
		n = U
		o = V
		p = 4
		goto a
	}
	bw = bv
	goto L
aU:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	eg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = ef
	aB = eg
	aC = eh
	aD = ei
	goto aV
a1:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aD
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bv = 0
	goto h
aW:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bs = eq
	goto aX
aY:
	bt = 1
	m.StepsLeft = b - 1
	er = Fn10867(m, X, aB, aC, aD, bt)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bt {
		goto a1
	}
	bu = er
	goto aZ
a0:
	bv = bu
	goto h
O:
	eG = *(*int32)(unsafe.Add(a, _consts[49]))
	u = eG
	goto P
Q:
	bx = eH
	goto R
S:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 5) != 0 {
		goto a2
	}
	aG = u
a3:
	eL = m.G1
	if eL == 0 {
		goto a4
	}
a5:
	aa = aG
	goto T
a2:
	m.StepsLeft = b - 1
	eJ = Fn9946(m, 25297091, 4)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		k = aE
		l = u
		n = Z
		o = aF
		p = 5
		goto a
	}
	aG = eJ
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[49])) = aG
	goto a5
U:
	eN = m.G0
	by = 16
	aH = eN - by
	m.G0 = aH
	m.StepsLeft = b - 1
	bz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bz
	eO = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	eP = Fn10780(m, eO)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + by
	aI = f + 4
	aJ = base.B2i32(eP != 0)
	goto V
W:
	ab = 0
	eR = m.G1
	if eR == 2 {
		goto a6
	}
	aK = Z
	aL = aa
	aM = 1
	aN = aI
	aO = aJ
	bA = ab
	bB = ab
	bC = ab
a7:
	e4 = m.G1
	if e4 == 2 {
		goto a8
	}
	bD = ab
a9:
	fb = m.G1
	if fb == 0 {
		goto ba
	}
	ac = aO
	aR = bA
	aS = bB
	aT = bC
bb:
	ff = m.G1
	bF = 0
	if base.B2i32(ff == bF)|base.B2i32(bD == bF) != 0 {
		goto bc
	}
	bG = ac
bd:
	fi = m.G1
	if fi == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fs = m.G1
	if fs == 1 {
		k = aI
		l = aa
		n = Z
		o = aJ
		p = 6
		goto a
	}
	bI = bH
	goto X
a6:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 32
	eV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aK = eW
	aL = eX
	aM = eY
	aN = eZ
	aO = e0
	bA = e3
	bB = e1
	bC = e2
	goto a7
bf:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aR
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 32
	bH = 0
	goto i
a8:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bD = fa
	goto a9
ba:
	fc = m.G0
	aP = fc - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	fd = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	if aO != 0 {
		goto bg
	}
	bE = 1
bh:
	ac = bE
	aR = fe
	aS = aP
	aT = aQ
	goto bb
bg:
	bE = 4
	goto bh
bc:
	m.StepsLeft = b - 1
	fg = Fn11021(m, aT, aK, aL, aM, aN, ac, aR)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bf
	}
	bG = fg
	goto bd
be:
	m.G0 = aS + 16
	bH = bG
	goto i
Y:
	m.G0 = f + 16
	m.StepsLeft = b
	return bJ
}
func Fn6419(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aE, aF, aG, aH, aI, X, aJ, aK, d, Y, aL, aM, aN, aO, aP int32
	var aQ, aR, e, aS, k, aT, w, l, aU, Z, x, aV, aa, aW, aX, n int32
	var ab, ac, c, y, aY, ad, aZ, a0, a1, p, a2, z, A, a3, B, a4 int32
	var a5, a6, a7, a8, ae, a9, ba, af, ag, bb, bc, bd, be, bf, bg, bh int32
	var ah, bi, bj, q, bk, C, ai, bl, bm, D, E, r, bn, aj, bo, bp int32
	var F, bq, ak, br, bs, al, s, bt, bu, bv, bw, bx, by, bz, am, bA int32
	var bB, bC, G, bD, an, i, bE, bF, bG, bH, bI, bJ, H, bK, j, o int32
	var bL, bM, bN, ao, I, bO, bP, t, bQ, bR, bS, J, u, bT, K, bU int32
	var bV, bW, bX, bY, ap, bZ, b0, aq, ar, b1, b2, b3, b4, b5, b6, b7 int32
	var as, b8, b9, L, at, N, O, ca, au, cb, cc, cd, ce, cf, cg, ch int32
	var ci, av, cj, ck, cl, cm, cn, co, v, cp, cq, cr, P, Q, cs, R int32
	var ct, cu, cv, cw, cx, aw, cy, cz, ax, ay, cA, cB, cC, cD, cE, cF int32
	var cG, az, cH, cI, S, aA, T, U, cJ, aB, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aC, cS, cT, cU, cV, cW, cX, V, cY, cZ, c0, f, g, h int32
	var c1, c2, c3, c4, c5, c6, aD, c7, c8, c9 int32
	W = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = l0
	Y = W
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	e = W
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	k = base.B2i32(d == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	l = k
o:
	aU = m.G1
	if l != 0 {
		goto p
	}
	Z = 1
q:
	x = 0
	aV = m.G1
	if base.B2i32(aV == x)|base.B2i32(e == x) != 0 {
		goto r
	}
	aa = x
s:
	if aa != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	c = d
	y = l
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	p = y
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	A = p
C:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	an = A
E:
	i = an
e:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	H = c
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	j = H
	o = i
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	ao = j
	I = o
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	t = ao
P:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	J = t
	u = I
T:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	v = J
X:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	P = v
	Q = u
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	cW = m.G1
	if cW == 0 {
		goto ae
	}
	V = P
af:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = aJ
	Y = aK
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = h
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = f
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = g
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = aR
	goto k
l:
	k = Y
	goto m
n:
	if k != 0 {
		j = d
		o = k
		goto b
	}
	if d&3 != 0 {
		j = d
		o = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&2048 != 0 {
		j = d
		o = w
		goto b
	}
	l = base.B2i32(w&16415 != 16389)
	goto o
p:
	Z = aU
	goto q
r:
	aa = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = d
		g = l
		h = 0
		goto a
	}
	goto u
v:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		ao = n
		I = l
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ac = base.B2i32(ab < 0)
	if ab < 0 {
		J = n
		u = ac
		goto T
	}
	c = n
	y = ac
	goto w
x:
	m.StepsLeft = b - 1
	Fn6261(m, c)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aZ = m.G1
	if aZ == ad {
		f = c
		g = y
		h = ad
		goto a
	}
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+72)))
	p = a1
	goto A
B:
	if p != 0 {
		i = p
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if z != 0 {
		i = z
		goto e
	}
	A = z
	goto C
D:
	B = 0
	a4 = m.G1
	if a4 == 2 {
		goto aj
	}
	af = B
	ag = B
ak:
	bb = m.G1
	if bb == 2 {
		goto al
	}
	ah = B
am:
	bi = m.G1
	if bi == 0 {
		goto an
	}
	q = ag
ao:
	bk = m.G1
	if bk == 0 {
		goto ap
	}
	E = af
	r = q
aq:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ah == aj) != 0 {
		goto ar
	}
	F = E
as:
	bq = m.G1
	if bq == 0 {
		goto at
	}
	al = r
au:
	s = al
c:
	bt = m.G1
	if bt == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		f = c
		g = A
		h = 2
		goto a
	}
	an = G
	goto E
aj:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ba
	ag = a9
	goto ak
aw:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = r
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	G = 0
	goto d
al:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = bh
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, _consts[51]))
	q = bj
	goto ao
ap:
	if q != 0 {
		s = q
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	if !(0 <= C) {
		E = C
		r = 0
		goto aq
	}
	ai = C & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[53]))
	if ai < bl {
		goto ax
	}
	D = 0
ay:
	*(*int32)(unsafe.Add(a, _consts[51])) = D
	G = D
	goto d
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[54])))
	D = bm
	goto ay
ar:
	m.StepsLeft = b - 1
	bo = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto aw
	}
	F = bo
	goto as
at:
	if F < 0 {
		s = r
		goto c
	}
	ak = F & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[53]))
	if br <= ak {
		s = 0
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak<<4)+uint32(_consts[54])))
	al = bs
	goto au
av:
	G = s
	goto d
F:
	bF = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if bF == 0 {
		goto az
	}
aA:
	goto G
az:
	bG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bG < 0 {
		P = c
		Q = i
		goto ab
	}
	goto aA
H:
	m.StepsLeft = b - 1
	bI = Fn6523(m, c, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = i
		h = 3
		goto a
	}
	H = bI
	goto I
J:
	m.StepsLeft = b
	return H
K:
	m.StepsLeft = b - 1
	Fn5180(m, j)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		f = j
		g = o
		h = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	t = bP
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, t, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		f = t
		g = I
		h = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	K = 0
	bU = m.G1
	if bU == 2 {
		goto aB
	}
	aq = K
	ar = K
aC:
	b1 = m.G1
	if b1 == 2 {
		goto aD
	}
	as = K
aE:
	b8 = m.G1
	if b8 == 0 {
		goto aF
	}
	N = aq
	O = ar
aG:
	ca = m.G1
	au = 0
	if base.B2i32(ca == au)|base.B2i32(as == au) != 0 {
		goto aH
	}
aI:
	cc = m.G1
	if cc == 0 {
		goto aJ
	}
f:
	cm = m.G1
	if cm == 1 {
		f = J
		g = u
		h = 6
		goto a
	}
	goto V
aB:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = b0
	ar = bZ
	goto aC
aK:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = N
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto f
aD:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	as = b7
	goto aE
aF:
	b9 = m.G0
	L = b9 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = at
	N = at
	O = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn10145(m, N)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aK
	}
	goto aI
aJ:
	m.G0 = O + 16
	goto f
W:
	co = *(*int32)(unsafe.Add(a, _consts[11]))
	v = co
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, v, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		f = v
		g = u
		h = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	R = 0
	ct = m.G1
	if ct == 2 {
		goto aL
	}
	ax = R
	ay = R
aM:
	cA = m.G1
	if cA == 2 {
		goto aN
	}
	az = R
aO:
	cH = m.G1
	if cH == 0 {
		goto aP
	}
	T = ax
	U = ay
aQ:
	cJ = m.G1
	aB = 0
	if base.B2i32(cJ == aB)|base.B2i32(az == aB) != 0 {
		goto aR
	}
aS:
	cL = m.G1
	if cL == 0 {
		goto aT
	}
g:
	cV = m.G1
	if cV == 1 {
		f = P
		g = Q
		h = 8
		goto a
	}
	goto ad
aL:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = cz
	ay = cy
	goto aM
aU:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = U
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = T
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto g
aN:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	az = cG
	goto aO
aP:
	cI = m.G0
	S = cI - 16
	m.G0 = S
	m.StepsLeft = b - 1
	aA = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	T = aA
	U = S
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10145(m, T)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aU
	}
	goto aS
aT:
	m.G0 = U + 16
	goto g
ae:
	cX = *(*int32)(unsafe.Add(a, _consts[11]))
	V = cX
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, V, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = V
		g = Q
		h = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aF, aG, aH, aI, aJ, t, aK, aL, aM, aN, c, u, d, ac, aO int32
	var aP, aQ, aR, aS, aT, aU, e, aV, l, aW, E, v, aX, ad, F, aY int32
	var ae, aZ, a0, n, a1, w, a2, af, a3, a4, a5, a6, a7, a8, a9, f int32
	var ba, bb, bc, bd, be, bf, bg, k, bh, G, bi, bj, bk, bl, bm, ag int32
	var ah, H, bn, ai, aj, bo, bp, bq, br, x, bs, ak, bt, bu, I, bv int32
	var bw, bx, by, y, bz, bA, bB, al, bC, bD, J, bE, bF, bG, o, p int32
	var bH, bI, bJ, bK, bL, am, bM, bN, bO, bP, bQ, an, bR, bS, K, bT int32
	var bU, ao, L, q, bV, bW, bX, j, bY, ap, bZ, b0, b1, b2, aq, N int32
	var b3, r, s, b4, b5, b6, ar, O, b7, b8, z, b9, ca, cb, P, A int32
	var cc, Q, cd, ce, cf, cg, ch, as, ci, cj, at, au, ck, cl, cm, cn int32
	var co, cp, cq, av, cr, cs, R, aw, S, T, ct, ax, cu, cv, cw, cx int32
	var cy, cz, cA, cB, ay, cC, cD, cE, cF, cG, cH, B, cI, cJ, cK, U int32
	var az, cL, aA, cM, cN, cO, cP, cQ, V, cR, cS, cT, C, W, X, cU int32
	var cV, cW, cX, cY, cZ, c0, Y, c1, aB, c2, c3, Z, c4, aC, c5, c6 int32
	var aD, aE, c7, c8, c9, da, db, dc, aa, dd, de, df, dg, dh, g, h int32
	var i, di, dj, dk, dl, dm, dn, D, do, dp, dq int32
	ab = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	c = l0
	u = l1
	d = l2
	ac = ab
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	e = ab
j:
	aV = m.G1
	if aV != 0 {
		goto k
	}
	l = base.B2i32(d == 0)
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	v = l
n:
	aX = m.G1
	if v != 0 {
		goto o
	}
	ad = 1
p:
	F = 0
	aY = m.G1
	if base.B2i32(aY == F)|base.B2i32(e == F) != 0 {
		goto q
	}
	ae = F
r:
	if ae != 0 {
		goto s
	}
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	w = v
v:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	L = c
	q = w
z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	j = L
B:
	bY = m.G1
	if bY != 0 {
		goto C
	}
	if j&-3 == 0 {
		goto D
	}
	ap = base.B2i32(j&1 == 0)
E:
	bZ = m.G1
	if ap|bZ != 0 {
		goto F
	}
	N = j >> 1
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	r = N
	s = q
c:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	b6 = m.G1
	if b6 == 0 {
		goto K
	}
	ar = r
	O = s
L:
	b7 = m.G1
	if b7 == 0 {
		goto M
	}
	z = ar
N:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	P = z
	A = O
R:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	B = P
V:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	U = B
	az = A
Z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
ab:
	dh = m.G1
	if dh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aK
	u = aN
	d = aL
	ac = aM
	goto h
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = i
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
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
	e = aU
	goto j
k:
	l = ac
	goto l
m:
	if l != 0 {
		r = c
		s = l
		goto c
	}
	if d&3 != 0 {
		r = c
		s = l
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&2048 != 0 {
		r = c
		s = E
		goto c
	}
	v = base.B2i32(E&16415 != 16389)
	goto n
o:
	ad = aX
	goto p
q:
	ae = ad
	goto r
s:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = v
		i = 0
		goto a
	}
	goto t
u:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		ar = c
		O = n
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a1 < 0 {
		P = c
		A = n
		goto R
	}
	w = n
	goto v
w:
	af = 0
	a3 = m.G1
	if a3 == 2 {
		goto ad
	}
	f = w
ae:
	ba = m.G1
	if ba == 2 {
		goto af
	}
	k = af
ag:
	bh = m.G1
	if bh != 0 {
		goto ah
	}
	G = base.B2i32(f == 0)
ai:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto aj
	}
	if G != 0 {
		goto ak
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bk < 0 {
		I = f
		goto al
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if bl&2 == 0 {
		al = f
		goto am
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+56)))
	ag = base.B2i32(bm == 0)
an:
	if ag != 0 {
		goto ao
	}
	ah = 1
ap:
	H = 0
	bn = m.G1
	if base.B2i32(bn == H)|base.B2i32(k == H) != 0 {
		goto aq
	}
	ai = H
ar:
	if ai != 0 {
		goto as
	}
at:
	bp = m.G1
	if bp == 0 {
		goto d
	}
ak:
	bq = m.G1
	if bq == 0 {
		goto au
	}
	x = f
av:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 1) != 0 {
		goto aw
	}
ax:
	bu = m.G1
	if bu == 0 {
		goto ay
	}
	I = x
al:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto az
	}
aA:
	bx = m.G1
	if bx == 0 {
		goto aB
	}
	y = I
aC:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(k == 3) != 0 {
		goto aD
	}
aE:
	bB = m.G1
	if bB == 0 {
		goto aF
	}
	al = y
am:
	bC = m.G1
	if bC == 0 {
		goto aG
	}
	J = al
aH:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 4) != 0 {
		goto aI
	}
aJ:
	bG = m.G1
	if bG == 0 {
		goto aK
	}
d:
	an = 1
	bR = m.G1
	if bR == an {
		g = c
		h = w
		i = an
		goto a
	}
	goto x
ad:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	f = a9
	goto ae
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = p
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + am
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = o
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + am
	goto d
af:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	k = bg
	goto ag
ah:
	G = af
	goto ai
aj:
	ag = G
	goto an
ao:
	ah = bi
	goto ap
aq:
	ai = ah
	goto ar
as:
	aj = 1
	m.StepsLeft = b - 1
	Fn6267(m, f, aj)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == aj {
		o = f
		p = 0
		goto b
	}
	goto at
au:
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	x = br
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5036(m, x, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		o = x
		p = ak
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn10146(m)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = I
		p = 2
		goto b
	}
	goto aA
aB:
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	y = by
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5036(m, y, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = y
		p = 3
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	J = bD
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25248881, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = J
		p = 4
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	K = 2
	if uint32(K) <= uint32(c) {
		U = c
		az = K
		goto Z
	}
	bT = base.B2i32(c != 1)
	if c != 1 {
		goto aL
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = bU
aM:
	L = bT
	q = ao
	goto z
aL:
	ao = K
	goto aM
A:
	m.StepsLeft = b - 1
	bW = Fn6268(m, d, 5, q)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		g = L
		h = q
		i = 2
		goto a
	}
	j = bW
	goto B
C:
	ap = u
	goto E
D:
	m.StepsLeft = b
	return 2
F:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 3) != 0 {
		goto aN
	}
	aq = j
aO:
	N = aq
	goto G
aN:
	m.StepsLeft = b - 1
	b1 = Fn7407(m, j)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = j
		h = q
		i = 3
		goto a
	}
	aq = b1
	goto aO
H:
	m.StepsLeft = b
	return d & (N << 30 >> 31)
I:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = r
		h = s
		i = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	z = b8
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, z, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = z
		h = O
		i = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Q = 0
	cd = m.G1
	if cd == 2 {
		goto aP
	}
	at = Q
	au = Q
aQ:
	ck = m.G1
	if ck == 2 {
		goto aR
	}
	av = Q
aS:
	cr = m.G1
	if cr == 0 {
		goto aT
	}
	S = at
	T = au
aU:
	ct = m.G1
	ax = 0
	if base.B2i32(ct == ax)|base.B2i32(av == ax) != 0 {
		goto aV
	}
aW:
	cv = m.G1
	if cv == 0 {
		goto aX
	}
e:
	cF = m.G1
	if cF == 1 {
		g = P
		h = A
		i = 6
		goto a
	}
	goto T
aP:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	cj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = cj
	au = ci
	goto aQ
aY:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	goto e
aR:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	av = cq
	goto aS
aT:
	cs = m.G0
	R = cs - 16
	m.G0 = R
	m.StepsLeft = b - 1
	aw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	S = aw
	T = R
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10145(m, S)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aY
	}
	goto aW
aX:
	m.G0 = T + 16
	goto e
U:
	cH = *(*int32)(unsafe.Add(a, _consts[11]))
	B = cH
	goto V
W:
	m.StepsLeft = b - 1
	Fn5036(m, B, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = B
		h = A
		i = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aA = 0
	cM = m.G1
	if cM == 2 {
		goto aZ
	}
	C = U
	W = aA
	X = 1
a0:
	cU = m.G1
	if cU == 2 {
		goto a1
	}
	Y = aA
a2:
	c1 = m.G1
	aB = 0
	if base.B2i32(c1 == aB)|base.B2i32(Y == aB) != 0 {
		goto a3
	}
	Z = C
a4:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Y == 1) != 0 {
		goto a5
	}
a6:
	c6 = m.G1
	if c6 == 0 {
		goto a7
	}
a8:
	dg = m.G1
	if dg == 1 {
		g = U
		h = az
		i = 8
		goto a
	}
	goto ab
aZ:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	cS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	C = cR
	W = cS
	X = cT
	goto a0
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aE
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto a8
a1:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	Y = c0
	goto a2
a3:
	m.StepsLeft = b - 1
	c2 = Fn10800(m, C, W, X)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aD = C
		aE = 0
		goto f
	}
	Z = c2
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5210(m, Z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	c5 = m.G1
	if c5 == aC {
		aD = Z
		aE = aC
		goto f
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8, a9, c, Q int32
	var R, an, ao, t, u, ba, bb, bc, bd, be, bf, bg, f, bh, bi, ap int32
	var o, v, bj, bk, aq, ar, S, p, e, bl, D, T, U, bm, as, bn int32
	var bo, at, bp, au, av, bq, aw, d, V, br, E, bs, bt, bu, bv, bw int32
	var F, bx, by, bz, bA, W, ax, ay, az, bB, bC, bD, bE, bF, bG, bH int32
	var X, bI, bJ, Y, Z, bK, aA, aa, aB, aC, aD, bL, aE, w, ab, x int32
	var G, ac, H, bM, bN, aF, bO, bP, bQ, aG, aH, ad, I, ae, bR, J int32
	var af, ag, bS, aI, bT, bU, aJ, bV, aK, ah, bW, ai, aL, bX, aM, K int32
	var bY, aN, aO, aP, aQ, bZ, b0, b1, b2, b3, b4, L, b5, b6, b7, y int32
	var aR, b8, N, b9, O, q, ca, cb, cc, z, cd, ce, cf, cg, aS, ch int32
	var r, A, B, C, ci, cj, ck, aT, aj, ak, al, cl, cm, P, cn, co int32
	var cp, aU, aV, aW, aX, cq, cr, am, cs, ct, cu, h, i, j, k, l int32
	var cv, cw, cx, cy, cz, cA, n, cB, cC, cD int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto f
	}
	c = l0
	Q = l1
	R = l2
	an = s
	ao = s
	t = s
	u = s
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	f = s
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	o = an
	v = ao
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	S = o
	p = t
	e = u
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	U = S
o:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(f == as) != 0 {
		goto p
	}
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	at = U
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	d = c
	V = at
u:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	N = V
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	O = N
	q = p
y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	z = O
A:
	cd = m.G1
	if cd|z == 0 {
		aU = d
		aV = z
		aW = q
		aX = e
		goto B
	}
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	aS = d
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	r = aS
	A = z
	B = q
	C = e
c:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	aT = r
	aj = A
	ak = B
	al = C
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	P = aT
K:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	cp = m.G1
	if cp == 0 {
		goto N
	}
	aU = P
	aV = aj
	aW = ak
	aX = al
B:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	am = aU
P:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	cu = m.G1
	if cu == 0 {
		goto S
	}
	m.StepsLeft = b
	return
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a3
	Q = a9
	R = a4
	an = a5
	ao = a6
	t = a7
	u = a8
	goto g
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = l
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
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
	ap = bi - 16
	m.G0 = ap
	o = base.B2i32(c == 0)
	v = ap
	goto k
l:
	if o != 0 {
		r = c
		A = o
		B = t
		C = u
		goto c
	}
	if c&3 != 0 {
		r = c
		A = o
		B = t
		C = u
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		r = c
		A = o
		B = t
		C = u
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = aq & -2
	S = ar
	p = ar
	e = aq
	goto m
n:
	D = S
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27750592 {
		at = D
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if T != 0 {
		D = T
		goto T
	}
	U = T
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, p, 27750592)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = c
		i = U
		j = p
		k = e
		l = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	au = c + 20
	av = e & 1
	if av != 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = bq
V:
	d = aw
	V = av
	goto u
U:
	aw = au
	goto V
v:
	E = 0
	bs = m.G1
	if bs == 2 {
		goto W
	}
	W = d
	ax = E
	ay = E
	az = E
X:
	bB = m.G1
	if bB == 2 {
		goto Y
	}
	X = E
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	Y = ax
	Z = az
ab:
	bK = m.G1
	if Z != 0 {
		goto ac
	}
	aA = 1
ad:
	if aA == 0 {
		K = Y
		goto d
	}
	aa = W
	aB = Y
	aC = ay
	aD = Z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto af
	}
	x = aa
	G = aB
	ac = aC
	H = aD
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
ai:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(X == aF) != 0 {
		goto aj
	}
ak:
	bP = m.G1
	if bP == 0 {
		goto al
	}
am:
	bQ = m.G1
	if bQ == 0 {
		goto an
	}
	ad = G
	I = ac
	ae = H
ao:
	bR = m.G1
	if bR == 0 {
		goto ap
	}
	ag = ad
aq:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(X == 1) != 0 {
		goto ar
	}
as:
	bU = m.G1
	if bU == 0 {
		goto at
	}
	aJ = ag
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
	aM = aJ
aw:
	K = aM
d:
	bY = m.G1
	if bY == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = 1
	b8 = m.G1
	if b8 == aR {
		h = d
		i = V
		j = p
		k = e
		l = aR
		goto a
	}
	N = y
	goto w
W:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	W = bx
	ax = by
	ay = bA
	az = bz
	goto X
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aQ
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = x
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aO
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	y = 0
	goto b
Y:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	X = bH
	goto Z
aa:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	Y = 1
	Z = bJ & 128
	goto ab
ac:
	aA = bK
	goto ad
af:
	aE = 0
	w = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if w == 2 {
		K = aE
		goto d
	}
	if w == 0 {
		goto ay
	}
	if w&3 != 0 {
		goto az
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab&2048 != 0 {
		goto aA
	}
	x = w
	G = aE
	ac = ab
	H = ab&31 - 5
	goto ag
ay:
	y = 1
	goto b
az:
	y = 1
	goto b
aA:
	y = 1
	goto b
ah:
	switch H {
	case 0:
		K = G
		goto d
	default:
	case 7:
		goto am
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25218793)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aN = G
		aO = ac
		aP = H
		aQ = 0
		goto e
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aG = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aH = aG & -2
	ad = aH
	I = aG
	ae = aH
	goto ao
ap:
	J = ad
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27750592 {
		aJ = J
		goto au
	}
	af = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if af != 0 {
		J = af
		goto aB
	}
	ag = af
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5076(m, ae, 27750592)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bT = m.G1
	if bT == aI {
		aN = ag
		aO = I
		aP = ae
		aQ = aI
		goto e
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aK = x + 20
	ah = 1
	if I&ah == 0 {
		goto aC
	}
	ai = aK
aD:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	bX = base.B2i32(aL&128 == 0)
	if aL&128 == 0 {
		aa = ai
		aB = ah
		aC = I
		aD = bX
		goto ae
	}
	aM = ah
	goto aw
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	ai = bW
	goto aD
ax:
	y = K
	goto b
x:
	if N != 0 {
		aT = d
		aj = N
		ak = p
		al = e
		goto I
	}
	O = v + 12
	q = v + 8
	goto y
z:
	m.StepsLeft = b - 1
	cb = Fn6597(m, d, O, q)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		h = d
		i = O
		j = q
		k = e
		l = 2
		goto a
	}
	z = cb
	goto A
C:
	m.StepsLeft = b - 1
	cf = Fn6597(m, d, Q, R)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		h = d
		i = z
		j = q
		k = e
		l = 3
		goto a
	}
	aS = cf
	goto D
E:
	m.G0 = v + 16
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25218793)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = r
		i = A
		j = B
		k = C
		l = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cm = *(*int32)(unsafe.Add(a, _consts[55]))
	P = cm
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, P, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		h = P
		i = aj
		j = ak
		k = al
		l = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cr = *(*int32)(unsafe.Add(a, _consts[56]))
	am = cr
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = am
		i = aV
		j = aW
		k = aX
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6601(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, aJ, c, ag, x int32
	var ah, y, z, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, ai, k, d int32
	var aT, aU, aj, ak, T, E, g, aV, A, al, U, V, W, aW, am, aX int32
	var aY, an, X, aZ, ao, ap, a0, aq, e, Y, a1, a2, ar, a3, h, a4 int32
	var F, l, a5, a6, a7, Z, a8, B, a9, aa, as, ab, ba, at, n, o int32
	var G, p, bb, au, bc, bd, C, be, bf, bg, av, bh, bi, bj, bk, bl int32
	var H, bm, bn, bo, bp, ac, ad, I, aw, bq, br, bs, bt, bu, bv, bw int32
	var ax, bx, by, ae, af, bz, ay, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var J, bJ, bK, bL, bM, K, L, N, O, bN, D, P, Q, R, S, bO int32
	var bP, bQ, q, r, s, t, u, v, bR, bS, bT, bU, bV, bW, w, bX int32
	var bY, bZ int32
	_ = bA
	i = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	ag = i
	x = i
	ah = i
	y = i
	z = i
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	f = i
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	k = ag
	d = ah
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	T = k
	E = x
	g = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	V = T
	W = z
n:
	aW = m.G1
	am = 0
	if base.B2i32(aW == am)|base.B2i32(f == am) != 0 {
		goto o
	}
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	an = V
	X = W
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	e = an
	Y = E
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	h = c
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	F = Y
	l = X
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	Z = F
z:
	a8 = m.G1
	if a8 != 0 {
		goto A
	}
	B = base.B2i32(Z == 0)
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	n = e
	o = B
	G = g
	p = l
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	C = G
F:
	be = m.G1
	if be == 0 {
		goto G
	}
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	K = n
	L = o
	N = C
	O = p
b:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	D = h
	P = K
	Q = L
	R = N
	S = O
c:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aE
	ag = aJ
	x = aI
	ah = aF
	y = aG
	z = aH
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	f = aQ
	goto h
i:
	aS = m.G0
	ai = aS - 16
	m.G0 = ai
	k = base.B2i32(c == 0)
	d = ai
	goto j
k:
	if k != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	if c&3 != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	T = ak
	E = ak
	g = aj
	goto l
m:
	A = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.B2i32(A == 27750592)
	if A == 27750592 {
		an = A
		X = al
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if U != 0 {
		A = U
		goto O
	}
	V = U
	W = al
	goto n
o:
	m.StepsLeft = b - 1
	Fn5076(m, E, 27750592)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		q = c
		r = V
		s = E
		t = g
		u = W
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = c + 20
	ap = g & 1
	if ap != 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = a0
Q:
	e = aq
	Y = ap
	goto t
P:
	aq = ao
	goto Q
u:
	m.StepsLeft = b - 1
	a2 = Fn6600(m, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a3 = m.G1
	if a3 == ar {
		q = c
		r = e
		s = Y
		t = g
		u = X
		v = ar
		goto a
	}
	h = a2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	F = d + 12
	l = d + 8
	goto x
y:
	m.StepsLeft = b - 1
	a6 = Fn6597(m, e, F, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		q = h
		r = e
		s = F
		t = g
		u = l
		v = 2
		goto a
	}
	Z = a6
	goto z
A:
	B = Z
	goto B
C:
	if B != 0 {
		K = e
		L = B
		N = g
		O = l
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		K = e
		L = B
		N = aa
		O = l
		goto b
	}
	as = e + 4
	ab = *(*int32)(unsafe.Add(a, uint32(as)))
	ba = base.B2i32(uint32(ab) < 257)
	if uint32(ab) < 257 {
		goto R
	}
	at = 256
S:
	n = ba
	o = as
	G = aa
	p = at
	goto D
R:
	at = ab
	goto S
E:
	au = 0
	m.StepsLeft = b - 1
	bc = Fn6602(m, h, 16, G, p, au, au)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		q = h
		r = n
		s = o
		t = G
		u = p
		v = 3
		goto a
	}
	C = bc
	goto F
G:
	if n != 0 {
		K = n
		L = o
		N = C
		O = p
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf - 256
	goto H
I:
	av = 0
	bh = m.G1
	if bh == 2 {
		goto T
	}
	ac = C
	ad = 25359004
	I = d
	aw = av
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	ax = av
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	af = aw
Y:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(ax == ay) != 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		q = h
		r = n
		s = o
		t = C
		u = p
		v = 4
		goto a
	}
	goto J
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ac = bm
	ad = bn
	I = bo
	aw = bp
	goto U
ac:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	goto d
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ax = bw
	goto W
X:
	by = m.G0
	ae = by - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = I
	af = ae
	goto Y
Z:
	m.StepsLeft = b - 1
	bA = Fn9357(m, ac, ad, I)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = af + 16
	goto d
K:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
L:
	m.StepsLeft = b - 1
	Fn5077(m, D, 25218793)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = D
		r = P
		s = Q
		t = R
		u = S
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, h, d, K, i, q, L, aj, ak, al, am, a5, a6, a7, a8, a9 int32
	var ba, bb, k, bc, bd, N, an, O, be, P, f, ao, l, bf, ap, aq int32
	var ar, r, n, s, as, at, bg, Q, t, bh, au, av, bi, bj, bk, bl int32
	var bm, u, bn, bo, bp, bq, R, S, o, aw, br, bs, bt, bu, bv, bw int32
	var bx, ax, by, bz, T, U, bA, ay, bB, bC, az, bD, bE, bF, bG, bH int32
	var bI, bJ, v, bK, bL, bM, aA, bN, aB, aC, g, V, bO, w, bP, W int32
	var X, p, x, bQ, aD, bR, bS, bT, bU, bV, y, bW, bX, bY, bZ, Y int32
	var Z, z, aE, b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aa, ab, b9 int32
	var aG, ca, cb, cc, cd, ce, cf, cg, ch, ci, A, cj, ck, cl, aH, cm int32
	var cn, ac, ad, co, cp, cq, aI, B, cr, C, aJ, aK, aL, cs, ct, aM int32
	var cu, cv, cw, cx, cy, D, cz, cA, cB, cC, ae, af, E, aN, cD, cE int32
	var cF, cG, cH, cI, cJ, aO, cK, cL, ag, ah, cM, aP, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, F, cW, cX, cY, cZ, c0, ai, c1, c2, G, H int32
	var I, J, c3, c4, c5, c6, c7, c8, e, c9, da, db int32
	_, _, _ = ca, cp, cN
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = l0
	d = l1
	K = l2
	i = l3
	q = l4
	L = l5
	aj = j
	ak = j
	al = j
	am = j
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
	P = aj
	f = ak
	ao = al
	l = am
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	aq = K
	ar = L
m:
	r = aq
	n = q
	s = ar
	as = P
	at = ao
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto o
	}
	Q = as
	t = at
p:
	bh = m.G1
	au = 0
	if base.B2i32(bh == au)|base.B2i32(k == au) != 0 {
		goto q
	}
	aB = s
r:
	aC = aB
	g = Q
	V = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO != 0 {
		goto t
	}
	w = base.B2i32(uint32(i) <= uint32(n+g))
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	p = w
	x = V
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cn = m.G1
	if cn == 0 {
		aI = p
		B = x
		goto z
	}
	ac = p
	ad = x
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	aI = ac
	B = ad
z:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	aK = aI
	aL = g
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
b:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 40
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aV
	d = a4
	K = aW
	i = aX
	q = aY
	L = aZ
	aj = a0
	ak = a1
	al = a2
	am = a3
	goto g
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 40
	m.StepsLeft = b
	return 0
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
	N = bd - 48
	m.G0 = N
	an = (d + 16) & -16
	O = N - an
	m.G0 = O
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(d+O))) = uint8(be)
	P = base.B2i32(uint32(i) <= uint32(q))
	f = N
	ao = an
	l = O
	goto k
l:
	if P != 0 {
		goto b
	}
	if L != 0 {
		goto L
	}
	ap = 25377212
M:
	aq = K + q
	ar = ap
	goto m
L:
	ap = 25377213
	goto M
o:
	if d != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	Q = 0
	t = f + 32
	goto p
N:
	base.MemoryFill(m, l, int32(0), d)
	goto O
q:
	av = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	R = h
	S = s
	o = t
	aw = av
Q:
	br = m.G1
	if br == 2 {
		goto R
	}
	ax = av
S:
	by = m.G1
	if by == 0 {
		goto T
	}
	U = aw
U:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ax == ay) != 0 {
		goto V
	}
	az = o
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		G = s
		H = Q
		I = t
		J = 0
		goto a
	}
	aB = aA
	goto r
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = bn
	S = bo
	o = bp
	aw = bq
	goto Q
Y:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	aA = 0
	goto c
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ax = bx
	goto S
T:
	bz = m.G0
	T = bz - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	U = T
	goto U
V:
	m.StepsLeft = b - 1
	bB = Fn9357(m, R, S, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto Y
	}
	az = bB
	goto W
X:
	m.G0 = U + 16
	aA = az
	goto c
t:
	w = aC
	goto u
v:
	if w != 0 {
		ac = w
		ad = V
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	if uint32((W-32)&255) < 95 {
		goto Z
	}
	X = 46
aa:
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	p = f + 16
	x = X
	goto w
Z:
	X = W
	goto aa
x:
	aD = 0
	bR = m.G1
	if bR == 2 {
		goto ab
	}
	Y = h
	Z = 25171711
	z = p
	aE = aD
ac:
	b0 = m.G1
	if b0 == 2 {
		goto ad
	}
	aF = aD
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	ab = aE
ag:
	b9 = m.G1
	aG = 0
	if base.B2i32(b9 == aG)|base.B2i32(aF == aG) != 0 {
		goto ah
	}
ai:
	cc = m.G1
	if cc == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cm = m.G1
	if cm == aH {
		G = p
		H = g
		I = x
		J = aH
		goto a
	}
	goto y
ab:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = bW
	Z = bX
	z = bY
	aE = bZ
	goto ac
ak:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto d
ad:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ae
af:
	b8 = m.G0
	aa = b8 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = z
	ab = aa
	goto ag
ah:
	m.StepsLeft = b - 1
	ca = Fn9357(m, Y, Z, z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ak
	}
	goto ai
aj:
	m.G0 = ab + 16
	goto d
B:
	m.StepsLeft = b - 1
	cp = Fn9518(m, h, 25384367, 3)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		G = ac
		H = g
		I = ad
		J = 2
		goto a
	}
	goto C
D:
	C = g + 1
	aJ = base.B2i32(C != d)
	if C != d {
		aC = aJ
		g = C
		V = B
		goto s
	}
	aK = aJ
	aL = C
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto G
H:
	aM = 0
	cu = m.G1
	if cu == 2 {
		goto al
	}
	ae = h
	af = 25208532
	E = f
	aN = aM
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	aO = aM
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	ah = aN
aq:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(aO == aP) != 0 {
		goto ar
	}
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		G = aK
		H = aL
		I = B
		J = 3
		goto a
	}
	goto I
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = cz
	af = cA
	E = cB
	aN = cC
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
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ah
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	goto e
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aO = cJ
	goto ao
ap:
	cL = m.G0
	ag = cL - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ah = ag
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn9357(m, ae, af, E)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto au
	}
	goto as
at:
	m.G0 = ah + 16
	goto e
J:
	ai = d + n
	c1 = base.B2i32(uint32(ai) < uint32(i))
	if uint32(ai) < uint32(i) {
		r = d + r
		n = ai
		s = 25377212
		as = c1
		at = B
		goto n
	}
	goto b
K:
	m.G0 = f + 48
	m.StepsLeft = b
	return h
}
func Fn7003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, j, aB, aC, aD, aE, aF, f, c, g, O int32
	var P, aG, aH, aI, aJ, aK, aL, aM, q, aN, Q, R, S, T, U, h int32
	var d, V, r, W, X, aO, k, v, aP, Y, aQ, Z, aa, ab, w, x int32
	var ac, ad, ae, af, ag, ah, y, ai, aR, aj, ak, al, i, z, am, s int32
	var t, l, aS, n, aT, an, aU, aV, o, aW, ao, ap, aX, aY, aq, A int32
	var u, aZ, a0, ar, a1, B, a2, as, at, au, av, a3, C, D, E, F int32
	var a4, a5, G, a6, a7, a8, H, I, J, K, L, N, a9, ba, bb, bc int32
	var bd, be, p, bf, bg, bh int32
	e = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	f = l0
	c = l1
	g = l2
	O = e
	P = e
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	q = e
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	h = O
	d = P
	V = e
	r = e
	W = e
	X = e
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	s = g
	t = h
	l = d
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	n = s
m:
	aT = m.G1
	an = 0
	if base.B2i32(aT == an)|base.B2i32(q == an) != 0 {
		goto n
	}
	o = t
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	A = c
	u = l
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	B = A
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
u:
	as = B
	at = n
	au = o
	av = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	C = as
	D = at
	E = au
	F = av
b:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	G = f
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = aB
	c = aC
	g = aD
	O = aF
	P = aE
	goto e
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = aM
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = Q + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	h = R
	d = U
	V = U & 1
	r = Q
	W = S
	X = T
	goto i
j:
	if V == 0 {
		goto C
	}
	Y = r + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aQ) < uint32(Y) {
		C = c
		D = g
		E = h
		F = d
		goto b
	}
	i = int32(uint32(d) >> 1)
	z = Y
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	am = int32(uint32(i) >> 2)
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i << 20 & 3145728
	s = base.B2i32(uint32(i) < 52)
	t = i
	l = am
	goto k
D:
	Z = k - 1
	aa = 3
	ab = Z & aa
	if uint32(k-2) < uint32(aa) {
		goto E
	}
	w = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 4
	if x != Z&-4 {
		w = x
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+X-3)))
	ad = 16711935
	ae = base.I32_rotr(ac&ad, int32(8)) | base.I32_rotr(ac, int32(24))&ad
	if ab == 0 {
		i = ae
		z = v
		goto c
	}
	af = ae
	ag = w + 5
G:
	ah = af
	y = W + (ag + r)
	ai = ab
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aj = aR | ah<<8
	ak = 1
	al = ai - ak
	if al != 0 {
		ah = aj
		y = y + ak
		ai = al
		goto H
	}
	i = aj
	z = v
	goto c
C:
	if d != 0 {
		goto I
	}
	k = 9
J:
	v = r + k
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(v) <= uint32(aP) {
		goto D
	}
	C = c
	D = g
	E = h
	F = d
	goto b
I:
	k = base.I32_ctz(d) + 1
	goto J
E:
	af = int32(uint32(d) >> (uint(k) % 32))
	ag = 1
	goto G
l:
	if s != 0 {
		as = c
		at = s
		au = t
		av = l
		goto v
	}
	n = l - 12
	goto m
n:
	m.StepsLeft = b - 1
	aU = Fn6763(m, c, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		H = f
		I = c
		J = n
		K = t
		L = l
		N = 0
		goto a
	}
	o = aU
	goto o
p:
	ao = o + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aX = base.B2i32(ap&32 == 0)
	if ap&32 == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = aY
L:
	A = aX
	u = aq
	goto q
K:
	aq = ao
	goto L
r:
	m.StepsLeft = b - 1
	a0 = Fn4562(m, u)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a1 = m.G1
	if a1 == ar {
		H = f
		I = A
		J = n
		K = o
		L = u
		N = ar
		goto a
	}
	B = a0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto u
w:
	m.StepsLeft = b
	return
x:
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	G = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn5036(m, G, 25279124, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		H = G
		I = C
		J = D
		K = E
		L = F
		N = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bw, bx, by, bz, bA, e, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, n, af, o, ag, H, ah, ai, aI, I, aJ, bL, bM, bN, bO, bP int32
	var bQ, bR, h, bS, bT, aK, bU, bV, J, p, bW, bX, z, aL, g, aj int32
	var bY, aM, bZ, b0, b1, b2, b3, aN, b4, b5, K, ak, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, aO, aP, ce, cf, aQ, cg, aR, ch, ci, cj, ck, cl int32
	var cm, aS, cn, co, cp, aT, cq, al, cr, am, an, cs, L, ct, cu, cv int32
	var cw, cx, N, cy, cz, cA, cB, c, aU, q, aV, cC, cD, cE, cF, cG int32
	var cH, cI, ao, cJ, r, i, cK, cL, aW, aX, ap, A, B, cM, O, aq int32
	var ar, cN, aY, cO, cP, aZ, cQ, a0, as, cR, a1, a2, at, P, au, av int32
	var cS, C, Q, R, S, cT, a3, cU, cV, a4, a5, a6, a7, a8, cW, cX int32
	var cY, cZ, c0, c1, T, c2, c3, c4, a9, ba, c5, aw, c6, c7, ax, c8 int32
	var c9, bb, U, da, db, dc, V, dd, de, df, bc, j, k, dg, dh, W int32
	var di, dj, dk, dl, dm, X, dn, do, dp, dq, d, bd, s, be, dr, ds int32
	var dt, du, dv, dw, dx, ay, dy, t, l, dz, dA, bf, bg, az, D, E int32
	var dB, Y, aA, aB, dC, bh, dD, dE, bi, dF, bj, aC, dG, bk, bl, aD int32
	var Z, aE, aF, dH, F, aa, ab, ac, dI, bm, dJ, dK, bn, bo, bp, bq int32
	var br, dL, dM, dN, dO, dP, dQ, ad, dR, dS, dT, bs, dU, aG, dV, dW int32
	var bt, dX, aH, dY, dZ, d0, bu, d1, u, v, w, d2, d3, d4, d5, d6 int32
	var d7, f, d8, d9, ea int32
	var eb, x, bv, ae, y int64
	G = 0
	bw = m.G1
	if bw == 2 {
		goto l
	}
	n = l0
	af = l1
	o = l2
	ag = l3
	H = l4
	ah = l5
	ai = l6
	aI = G
	I = G
	aJ = G
	x = 0
m:
	bL = m.G1
	if bL == 2 {
		goto n
	}
	h = G
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	J = aI
	p = aJ
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	g = J
	aj = I
s:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(h == aM) != 0 {
		goto t
	}
	al = aj
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	an = al
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	aw = an
y:
	c6 = m.G1
	if c6 == 0 {
		goto z
	}
	U = aw
A:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	V = U
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	bc = g
E:
	j = bc
	k = V
b:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	ae = x
G:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	aG = j
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	aH = aG
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	bu = n
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 48
	bA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eb = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = bB
	af = bK
	o = bC
	ag = bD
	H = bE
	ah = bF
	ai = bG
	aI = bH
	I = bI
	aJ = bJ
	x = eb
	goto m
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = w
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = y
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 48
	m.StepsLeft = b
	return 0
n:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	h = bR
	goto o
p:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	bU = *(*int32)(unsafe.Add(a, _consts[27]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+572)))
	J = base.B2i32(bV&16 == 0)
	p = aK
	goto q
r:
	if J != 0 {
		j = J
		k = I
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[27]))
	z = *(*int32)(unsafe.Add(a, uint32(bX+560)))
	if o&-3 == 0 {
		j = z
		k = I
		goto b
	}
	aL = base.B2i32(z&-3 == 0)
	if z&-3 == 0 {
		j = z
		k = aL
		goto b
	}
	g = z
	aj = aL
	goto s
t:
	bZ = m.G1
	if bZ == 2 {
		goto O
	}
	K = g
	ak = o
P:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	aO = 0
R:
	if base.B2i32(b6 == 0)|base.B2i32(aO == 0) != 0 {
		goto S
	}
	aQ = K
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		u = g
		v = aj
		y = x
		w = 0
		goto a
	}
	al = aT
	goto u
O:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	K = b4
	ak = b5
	goto P
V:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ak
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aT = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aO = cd
	goto R
S:
	aP = 0
	m.StepsLeft = b - 1
	ce = Fn5973(m, K, ak, aP)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto V
	}
	aQ = ce
	goto T
U:
	if aQ != 0 {
		goto W
	}
	aR = 0
X:
	aT = aR
	goto e
W:
	aR = 6
	goto X
v:
	am = al & -3
	if am != 0 {
		j = g
		k = am
		goto b
	}
	an = am
	goto w
x:
	L = 0
	ct = m.G1
	if ct == 2 {
		goto Y
	}
	c = n
	aU = L
	q = L
	aV = L
Z:
	cC = m.G1
	if cC == 2 {
		goto aa
	}
	ao = L
ab:
	cJ = m.G1
	if cJ == 0 {
		goto ac
	}
	r = aU
	i = aV
ad:
	cK = m.G1
	if cK == 0 {
		goto ae
	}
	ap = r
	A = q
	B = i
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	ar = ap
ah:
	cN = m.G1
	aY = 0
	if base.B2i32(cN == aY)|base.B2i32(ao == aY) != 0 {
		goto ai
	}
aj:
	cP = m.G1
	if cP == 0 {
		goto ak
	}
	aZ = ar
al:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
	a1 = c
	a2 = aZ
an:
	at = a1
	P = a2
	au = A
	av = B
f:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
	C = at
	Q = P
	R = au
	S = av
c:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ao == 1) != 0 {
		goto ap
	}
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = 1
	c5 = m.G1
	if c5 == ba {
		u = g
		v = an
		y = x
		w = ba
		goto a
	}
	aw = a9
	goto y
Y:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c = cy
	aU = cz
	q = cB
	aV = cA
	goto Z
h:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a8
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a6
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	a9 = 0
	goto g
aa:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ao = cI
	goto ab
ac:
	r = 0
	i = base.B2i32(c == 2)
	goto ad
ae:
	if i != 0 {
		at = c
		P = r
		au = q
		av = i
		goto f
	}
	if c == 0 {
		C = c
		Q = r
		R = q
		S = i
		goto c
	}
	if c&3 != 0 {
		C = c
		Q = r
		R = q
		S = i
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL&31 != 12 {
		C = c
		Q = r
		R = q
		S = i
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aX = aW & -2
	ap = aX
	A = aW
	B = aX
	goto af
ag:
	O = ap
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27862028 {
		aZ = O
		goto al
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aq != 0 {
		O = aq
		goto as
	}
	ar = aq
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5076(m, B, 27862028)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		a4 = c
		a5 = ar
		a6 = A
		a7 = B
		a8 = 0
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a0 = c + 20
	as = A & 1
	if as != 0 {
		at = as
		P = a0
		au = A
		av = B
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = as
	a2 = cR
	goto an
ao:
	a9 = P
	goto g
ap:
	m.StepsLeft = b - 1
	Fn5077(m, C, 25306208)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cU = m.G1
	if cU == a3 {
		a4 = C
		a5 = Q
		a6 = R
		a7 = S
		a8 = a3
		goto h
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	ax = c7 + H - 1
	if ax < 0 {
		j = g
		k = ax
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[27]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+572)))
	if c9&8 != 0 {
		goto at
	}
	bb = ax
au:
	U = bb
	goto A
at:
	bb = 0
	goto au
B:
	m.StepsLeft = b - 1
	db = Fn10287(m, U)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		u = g
		v = U
		y = x
		w = 2
		goto a
	}
	V = db
	goto C
D:
	m.StepsLeft = b - 1
	de = Fn5990(m, g, o, V)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = g
		v = V
		y = x
		w = 3
		goto a
	}
	bc = de
	goto E
F:
	bv = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bv
	ae = bv
	goto G
H:
	W = 0
	di = m.G1
	if di == 2 {
		goto av
	}
	d = n
	bd = W
	s = W
	be = W
aw:
	dr = m.G1
	if dr == 2 {
		goto ax
	}
	ay = W
ay:
	dy = m.G1
	if dy == 0 {
		goto az
	}
	t = bd
	l = be
aA:
	dz = m.G1
	if dz == 0 {
		goto aB
	}
	az = t
	D = s
	E = l
aC:
	dB = m.G1
	if dB == 0 {
		goto aD
	}
	aB = az
aE:
	dC = m.G1
	bh = 0
	if base.B2i32(dC == bh)|base.B2i32(ay == bh) != 0 {
		goto aF
	}
aG:
	dE = m.G1
	if dE == 0 {
		goto aH
	}
	bi = aB
aI:
	dF = m.G1
	if dF == 0 {
		goto aJ
	}
	bk = d
	bl = bi
aK:
	aD = bk
	Z = bl
	aE = D
	aF = E
i:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	F = aD
	aa = Z
	ab = aE
	ac = aF
d:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ay == 1) != 0 {
		goto aM
	}
aN:
	dK = m.G1
	if dK == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = m.G1
	if dU == 1 {
		u = j
		v = k
		y = ae
		w = 4
		goto a
	}
	aG = bs
	goto I
av:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(X)))
	do = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	d = dn
	bd = do
	s = dq
	be = dp
	goto aw
k:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = br
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bp
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bs = 0
	goto j
ax:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ay = dx
	goto ay
az:
	t = 0
	l = base.B2i32(d == 2)
	goto aA
aB:
	if l != 0 {
		aD = d
		Z = t
		aE = s
		aF = l
		goto i
	}
	if d == 0 {
		F = d
		aa = t
		ab = s
		ac = l
		goto d
	}
	if d&3 != 0 {
		F = d
		aa = t
		ab = s
		ac = l
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if dA&31 != 12 {
		F = d
		aa = t
		ab = s
		ac = l
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bg = bf & -2
	az = bg
	D = bf
	E = bg
	goto aC
aD:
	Y = az
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 27862028 {
		bi = Y
		goto aI
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aA != 0 {
		Y = aA
		goto aP
	}
	aB = aA
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5076(m, E, 27862028)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bn = d
		bo = aB
		bp = D
		bq = E
		br = 0
		goto k
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bj = d + 20
	aC = D & 1
	if aC != 0 {
		aD = aC
		Z = bj
		aE = D
		aF = E
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = aC
	bl = dG
	goto aK
aL:
	bs = Z
	goto j
aM:
	m.StepsLeft = b - 1
	Fn5077(m, F, 25306208)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dJ = m.G1
	if dJ == bm {
		bn = F
		bo = aa
		bp = ab
		bq = ac
		br = bm
		goto k
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aG+20))))
	bt = base.I32_extend8_s(dW<<4) >> 6
	if 0 <= bt {
		goto aQ
	}
aR:
	aH = p + 8
	goto K
aQ:
	dX = base.I32_wrap_i64(ae)&65023 | bt<<9
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(dX)
	goto aR
L:
	m.StepsLeft = b - 1
	dZ = Fn7089(m, n, af, o, ag, H, ah, ai, 6, aH, 2)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		u = aH
		v = k
		y = ae
		w = 5
		goto a
	}
	bu = dZ
	goto M
N:
	m.G0 = p + 16
	m.StepsLeft = b
	return bu
}
func Fn7252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, l, u, aa int32
	var ab, ac, ad, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, e, ae, a4 int32
	var o, h, d, f, a5, af, ag, a6, a7, a8, a9, ba, v, bb, bc, bd int32
	var be, c, w, p, N, bf, bg, bh, bi, bj, bk, bl, ah, bm, bn, O int32
	var bo, ai, P, bp, aj, bq, br, Q, bs, bt, bu, bv, bw, bx, by, bz int32
	var x, bA, bB, bC, ak, bD, R, bE, y, bF, bG, al, bH, z, bI, S int32
	var bJ, am, A, q, bK, an, ao, ap, r, B, aq, C, bL, D, bM, bN int32
	var bO, T, bP, U, ar, as, V, at, au, av, W, bQ, aw, s, ax, ay int32
	var bR, az, aA, aB, t, E, aC, F, bS, G, bT, bU, bV, aD, bW, aE int32
	var aF, X, aG, Y, bX, aH, aI, bY, aJ, i, bZ, b0, b1, H, I, J int32
	var K, L, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	var Z int64
	k = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	l = l0
	u = l1
	aa = k
	ab = k
	ac = k
	ad = k
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	n = k
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	o = aa
	h = ab
	d = ac
	f = ad
j:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(n == af) != 0 {
		goto k
	}
	R = u
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	y = R
n:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	z = y
p:
	bI = m.G1
	if bI != 0 {
		goto q
	}
	S = base.B2i32(z == 0)
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	A = z
	q = S
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	ao = A
	ap = f
v:
	r = ao
	B = q
	aq = h
	C = ap
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL != 0 {
		goto x
	}
	D = d + 4
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	T = D
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	at = r
	au = B
	av = T
	W = C
C:
	bQ = m.G1
	if bQ == 0 {
		i = W
		goto a
	}
	aw = at
	s = au
	ax = av
	ay = W
D:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	aA = aw
	aB = ay
F:
	t = aA
	E = s
	aC = ax
	F = aB
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS != 0 {
		goto H
	}
	G = d + 4
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	aD = G
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	aG = E
	Y = F
M:
	bX = m.G1
	if bX == 0 {
		i = Y
		goto a
	}
	aH = aG
	aI = Y
N:
	bY = m.G1
	if bY != 0 {
		goto O
	}
	aJ = aH - 5
P:
	i = aJ
a:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = aP
	u = aU
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	goto f
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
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
	n = a1
	goto h
i:
	a3 = m.G0
	e = a3 - 160
	m.G0 = e
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = Z
	ae = 0
	base.MemoryFill(m, e+8, ae, int32(128))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	o = e + 136
	h = a4
	d = e
	f = ae
	goto j
k:
	ag = 0
	a6 = m.G1
	if a6 == 2 {
		goto R
	}
	c = o
	w = h
	p = u
	N = ag
S:
	bf = m.G1
	if bf == 2 {
		goto T
	}
	ah = ag
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	O = N
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	P = w
Y:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(ah == aj) != 0 {
		goto Z
	}
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	Q = P
c:
	bs = m.G1
	if bs == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		H = u
		I = o
		J = h
		K = f
		L = 0
		goto b
	}
	R = ak
	goto l
R:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = bb
	w = bc
	p = bd
	N = be
	goto S
ad:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = O
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ak = 0
	goto d
T:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ah = bl
	goto U
V:
	m.StepsLeft = b - 1
	bn = Fn4557(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	O = bn
	goto W
X:
	if w != 0 {
		Q = w
		goto c
	}
	ai = 25404065
	if p == 0 {
		Q = ai
		goto c
	}
	P = ai
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = O<<22 | -1073733627
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = p
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bt
	ak = c
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	y = d + 4
	goto n
o:
	m.StepsLeft = b - 1
	bG = Fn7253(m, y)
	a = m.M
	b = m.StepsLeft
	al = 1
	bH = m.G1
	if bH == al {
		H = y
		I = o
		J = h
		K = f
		L = al
		goto b
	}
	z = bG
	goto p
q:
	S = o
	goto r
s:
	if S != 0 {
		i = f
		goto a
	}
	am = base.I32_extend8_s(z)
	A = base.B2i32(am <= 0)
	q = am
	goto t
u:
	if A != 0 {
		aw = A
		s = q
		ax = h
		ay = f
		goto D
	}
	if 4 < uint32(q) {
		aH = q
		aI = f
		goto N
	}
	an = 0
	ao = an
	ap = an
	goto v
x:
	D = aq
	goto y
z:
	m.StepsLeft = b - 1
	bN = Fn7253(m, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		H = r
		I = B
		J = D
		K = C
		L = 2
		goto b
	}
	T = bN
	goto A
B:
	U = T << (uint(r) % 32)
	ar = int32(int64(C) | int64(U))
	as = r + 8
	V = B - 1
	if V != 0 {
		r = as
		B = V
		aq = U
		C = ar
		goto w
	}
	at = as
	au = V
	av = U
	W = ar
	goto C
E:
	if s <= -5 {
		goto ae
	}
	az = -1
	if 0 <= s {
		i = az
		goto a
	}
	aA = 0
	aB = az
	goto F
ae:
	i = s + 5
	goto a
H:
	G = aC
	goto I
J:
	m.StepsLeft = b - 1
	bU = Fn7253(m, G)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = t
		I = E
		J = G
		K = F
		L = 3
		goto b
	}
	aD = bU
	goto K
L:
	aE = aD << (uint(t) % 32)
	aF = int32(int64(aE) | int64(int32(int64(int32(255)<<(uint(t)%32))^int64(int32(-1)))&F))
	X = E + 1
	if X != 0 {
		t = t + 8
		E = X
		aC = aE
		F = aF
		goto G
	}
	aG = X
	Y = aF
	goto M
O:
	aJ = aI
	goto P
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l))) = b0 + b1
	m.G0 = d + 160
	m.StepsLeft = b
	return i
}
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, bd, c, w, t int32
	var i, aw, Q, be, bf, bg, bh, bi, bj, bk, k, bl, bm, R, ax, S int32
	var ay, bn, T, U, x, V, bo, j, az, aA, bp, W, d, y, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, g, e, z, f, bC, bD int32
	var A, bE, aB, X, bF, bG, bH, bI, bJ, B, bK, bL, bM, bN, C, Y int32
	var Z, aa, bO, bP, bQ, bR, bS, bT, bU, bV, aC, aD, bW, bX, aE, bY int32
	var bZ, b0, b1, b2, b3, b4, D, b5, b6, b7, aF, b8, n, b9, ab, ca int32
	var ac, cb, cc, cd, ce, cf, ad, cg, ch, ci, u, aG, aH, cj, ck, cl int32
	var cm, cn, co, cp, aI, cq, cr, cs, ae, af, ct, aJ, aK, cu, cv, aL int32
	var cw, cx, cy, cz, cA, cB, cC, ag, cD, cE, cF, aM, aN, cG, E, cH int32
	var ah, cI, cJ, cK, cL, cM, F, cN, cO, cP, cQ, G, ai, aj, ak, cR int32
	var cS, cT, cU, cV, cW, cX, cY, aO, aP, cZ, c0, aQ, c1, c2, c3, c4 int32
	var c5, c6, c7, H, c8, c9, da, aR, db, I, dc, h, dd, de, aS, v int32
	var df, J, al, aT, aU, am, aV, aW, dg, K, an, ao, dh, di, dj, dk int32
	var dl, dm, aX, dn, do, ap, aq, dp, dq, dr, ds, dt, du, dv, dw, aY int32
	var dx, dy, dz, dA, dB, dC, dD, dE, aZ, dF, dG, dH, dI, dJ, L, N int32
	var ar, dK, dL, dM, O, as, at, dN, dO, dP, dQ, dR, dS, a0, dT, dU int32
	var au, av, dV, dW, dX, dY, dZ, d0, d1, d2, a1, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, a2, eb, ec, ed, ee, ef, o, p, q, r, eg, eh, ei int32
	var ej, ek, el, s, em, en, eo int32
	P = 0
	a3 = m.G1
	if a3 == 2 {
		goto p
	}
	c = l0
	w = l1
	t = l2
	i = l3
	aw = P
	Q = P
q:
	be = m.G1
	if be == 2 {
		goto r
	}
	k = P
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	x = aw
	V = Q
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	z = x
	f = V
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	A = z
y:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(k == aB) != 0 {
		goto z
	}
	n = A
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ab = n
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	E = ab
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	I = E
G:
	dc = m.G1
	if base.B2i32(dc == 0)&base.B2i32(I == 10) != 0 {
		O = c
		as = I
		at = f
		goto e
	}
	h = I
H:
	dd = m.G1
	if dd == 0 {
		goto I
	}
	aT = c
	aU = f
J:
	am = aT
	aV = h
	aW = aU
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	K = am
	an = aV
	ao = aW
M:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
O:
	dJ = m.G1
	if dJ == 0 {
		goto P
	}
	L = K
	N = an
	ar = ao
Q:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
S:
	dM = m.G1
	if dM == 0 {
		goto T
	}
	O = L
	as = N
	at = ar
e:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = a8
	w = bd
	t = a9
	i = ba
	aw = bb
	Q = bc
	goto q
c:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = r
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
r:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto s
t:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Q
	U = bm & 31
g:
	x = base.B2i32(U == w)
	V = T
	goto u
f:
	R = base.I32_rotl(c, int32(31))
	ax = base.B2i32(5 < uint32(R))
	if ax == 0 {
		goto X
	}
	ay = ax
Y:
	T = ay
	U = c&1 | 20
	goto g
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[58])))
	T = S
	U = bn
	goto g
X:
	S = int32(base.Ui32(int32(43))>>(uint(R)%32)) & 1
	if S != 0 {
		goto Z
	}
	ay = S
	goto Y
v:
	if x != 0 {
		am = c
		aV = x
		aW = V
		goto K
	}
	j = 12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if az != 116 {
		goto aa
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aA != 111 {
		goto ab
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	W = 95 - bp
h:
	if W != 0 {
		g = j
		goto b
	}
	d = i + 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y == 105 {
		goto ac
	}
	switch y - 97 {
	case 0:
		goto ad
	default:
		g = j
	case 5:
		goto i
	case 7:
		goto ae
	case 15:
		goto af
	case 17:
		goto j
	case 18:
		goto ag
	}
b:
	e = g
a:
	z = base.B2i32(11 < uint32(e))
	f = e
	goto w
aa:
	W = 116 - az
	goto h
ab:
	W = 111 - aA
	goto h
j:
	m.StepsLeft = b - 1
	bB = Fn12669(m, 27758872, d)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		g = j
		goto b
	}
	g = 11
	goto b
i:
	m.StepsLeft = b - 1
	bA = Fn12669(m, 27758864, d)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		g = j
		goto b
	}
	e = 10
	goto a
d:
	if y == 105 {
		goto ah
	}
	switch y - 102 {
	case 0:
		goto i
	default:
		g = j
		goto b
	case 12:
		goto j
	}
ai:
	m.StepsLeft = b - 1
	by = Fn12669(m, 27758848, d)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto d
	}
	e = 8
	goto a
aj:
	m.StepsLeft = b - 1
	bx = Fn12669(m, 27758840, d)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto d
	}
	e = 7
	goto a
ak:
	m.StepsLeft = b - 1
	bw = Fn12669(m, 27758832, d)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto d
	}
	e = 6
	goto a
ac:
	m.StepsLeft = b - 1
	bq = Fn12669(m, 27758784, d)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto ak
	}
	e = 0
	goto a
af:
	m.StepsLeft = b - 1
	bv = Fn12669(m, 27758824, d)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		g = j
		goto b
	}
	e = 5
	goto a
ae:
	m.StepsLeft = b - 1
	bu = Fn12669(m, 27758816, d)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		g = j
		goto b
	}
	e = 4
	goto a
ag:
	m.StepsLeft = b - 1
	bs = Fn12669(m, 27758800, d)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	bt = Fn12669(m, 27758808, d)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto ai
	}
	e = 3
	goto a
ad:
	m.StepsLeft = b - 1
	br = Fn12669(m, 27758792, d)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto aj
	}
	e = 1
	goto a
al:
	e = 2
	goto a
ah:
	m.StepsLeft = b - 1
	bz = Fn12669(m, 27758856, d)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		g = j
		goto b
	}
	e = 9
	goto a
x:
	if z != 0 {
		ab = z
		goto C
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[59]))))
	A = bD
	goto y
z:
	X = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	C = c
	Y = A
	Z = X
	aa = X
an:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto ao
	}
	aC = X
ap:
	if base.B2i32(bO == 0)|base.B2i32(aC == 0) != 0 {
		goto aq
	}
	aE = C
ar:
	bY = m.G1
	if bY == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b8 = m.G1
	if b8 == 1 {
		o = c
		p = A
		q = f
		r = 0
		goto c
	}
	n = aF
	goto A
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bK
	Y = bL
	Z = bM
	aa = bN
	goto an
at:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aF = 0
	goto k
ao:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = bV
	goto ap
aq:
	aD = 0
	m.StepsLeft = b - 1
	bW = Fn10849(m, C, Y, Z, aa, 10, aD)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto at
	}
	aE = bW
	goto ar
as:
	aF = aE
	goto k
B:
	if n != 10 {
		h = n
		goto H
	}
	if uint32(f) <= 6 {
		K = c
		an = n
		ao = f
		goto M
	}
	O = c
	as = n
	at = f
	goto e
D:
	ac = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	u = i
	aG = ac
	aH = ac
av:
	cj = m.G1
	if cj == 2 {
		goto aw
	}
	aI = ac
ax:
	cq = m.G1
	if cq == 0 {
		goto ay
	}
	ae = aG
	af = aH
az:
	ct = m.G1
	aJ = 0
	if base.B2i32(ct == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aA
	}
	aL = u
aB:
	cw = m.G1
	if cw == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = 1
	cG = m.G1
	if cG == aN {
		o = c
		p = ab
		q = f
		r = aN
		goto c
	}
	E = aM
	goto E
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u = cg
	aG = ci
	aH = ch
	goto av
aD:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aK
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = u
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aM = 0
	goto l
aw:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aI = cp
	goto ax
ay:
	m.StepsLeft = b - 1
	cr = Fn12676(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	ae = cr
	af = cs
	goto az
aA:
	aK = 0
	m.StepsLeft = b - 1
	cu = Fn9945(m, u, ae, af, aK)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aD
	}
	aL = cu
	goto aB
aC:
	aM = aL
	goto l
F:
	ah = 0
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	G = c
	ai = E
	aj = ah
	ak = ah
aF:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto aG
	}
	aO = ah
aH:
	if base.B2i32(cR == 0)|base.B2i32(aO == 0) != 0 {
		goto aI
	}
	aQ = G
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G1
	if db == 1 {
		o = c
		p = E
		q = f
		r = 2
		goto c
	}
	I = aR
	goto G
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(F)))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cN
	ai = cO
	aj = cP
	ak = cQ
	goto aF
aL:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aP
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aR = 0
	goto m
aG:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aO = cY
	goto aH
aI:
	aP = 0
	m.StepsLeft = b - 1
	cZ = Fn10849(m, G, ai, aj, ak, 10, aP)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aL
	}
	aQ = cZ
	goto aJ
aK:
	aR = aQ
	goto m
I:
	if h == 0 {
		goto n
	}
	if h&3 != 0 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	J = f
	al = de & 31
o:
	if al != w {
		L = c
		N = h
		ar = J
		goto Q
	}
	aT = h
	aU = J
	goto J
n:
	aS = 1
	v = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(v) <= 5)&(int32(base.Ui32(int32(43))>>(uint(v)%32))&aS) == 0 {
		J = v
		al = h&aS | 20
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[58])))
	J = v
	al = df
	goto o
L:
	m.StepsLeft = b
	return am
N:
	di = m.G1
	if di == 2 {
		goto aM
	}
	ap = K
	aq = t
aN:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	aY = 0
aP:
	if base.B2i32(dp == 0)|base.B2i32(aY == 0) != 0 {
		goto aQ
	}
aR:
	dy = m.G1
	if dy == 0 {
		goto aS
	}
aT:
	dI = m.G1
	if dI == 1 {
		o = K
		p = an
		q = ao
		r = 3
		goto c
	}
	goto O
aM:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	do = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ap = dn
	aq = do
	goto aN
aU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ap
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aq
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto aT
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aY = dw
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5099(m, ap, aq, 25253025)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn5102(m, L, t, i, N)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = L
		p = N
		q = ar
		r = 4
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	au = O
	av = t
aW:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aX
	}
	a1 = 0
aY:
	if base.B2i32(dV == 0)|base.B2i32(a1 == 0) != 0 {
		goto aZ
	}
a0:
	d4 = m.G1
	if d4 == 0 {
		goto a1
	}
a2:
	ee = m.G1
	if ee == 1 {
		o = O
		p = as
		q = at
		r = 5
		goto c
	}
	goto V
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(a0)))
	dU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	au = dT
	av = dU
	goto aW
a3:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = au
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto a2
aX:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	a1 = d2
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5099(m, au, av, 25176511)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a7, a8, a9, ba, bb, l, bc, bd, be, bf, bg, bh, bi, az, c int32
	var s, g, n, h, i, bj, bk, bl, bm, bn, bo, bp, t, bq, z, br int32
	var aA, aB, aj, bs, aC, bt, bu, aD, bv, aE, u, o, bw, A, bx, aF int32
	var by, bz, bA, bB, bC, aG, bD, bE, T, aH, bF, ak, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, aI, bO, bP, al, bQ, aJ, bR, bS, am, bT, bU, bV int32
	var bW, bX, bY, aK, bZ, b0, b1, aL, aM, b2, j, b3, b4, b5, e, v int32
	var aN, aO, aP, an, w, p, k, b6, U, d, b7, b8, b9, x, V, ca int32
	var cb, cc, ao, aQ, cd, aR, B, W, f, ce, X, Y, ap, cf, aS, cg int32
	var ch, ci, cj, ck, aq, cl, cm, cn, Z, ar, aa, co, cp, cq, cr, cs int32
	var ct, cu, as, cv, aT, cw, cx, ab, cy, aU, cz, cA, aV, aW, cB, cC int32
	var cD, cE, cF, cG, at, cH, cI, cJ, aX, cK, aY, C, y, D, E, F int32
	var G, H, cL, ac, I, ad, ae, af, ag, ah, cM, aZ, cN, cO, cP, cQ int32
	var cR, au, cS, cT, cU, J, av, a0, cV, cW, cX, cY, cZ, c0, c1, aw int32
	var c2, c3, ai, a1, c4, a2, a3, c5, c6, c7, c8, ax, c9, a4, da, db int32
	var a5, a6, dc, dd, de, df, dg, dh, ay, di, dj, dk, dl, dm, K, L int32
	var N, O, P, Q, R, S, dn, do, dp, dq, dr, ds, q, dt, du, dv int32
	r = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	az = l0
	c = l1
	s = r
	g = r
	n = r
	h = r
	i = r
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	t = r
m:
	bq = m.G1
	if bq != 0 {
		goto n
	}
	z = base.B2i32(c == 0)
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	aj = z
q:
	bs = m.G1
	aC = 0
	if base.B2i32(bs == aC)|base.B2i32(t == aC) != 0 {
		goto r
	}
	aD = aj
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	u = aD
	o = s
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	A = n
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	j = i
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	aP = u
	an = o
	w = g
	p = A
	k = h
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	x = aP
	V = an
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
	ao = w
E:
	if x == ao {
		goto F
	}
	aQ = V
G:
	cd = m.G1
	if cd != 0 {
		goto H
	}
	aR = aQ
I:
	B = x
	W = V
	f = aR
c:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	Y = B
	ap = W
K:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(t == 3) != 0 {
		goto L
	}
	aY = c
M:
	C = Y
	y = aY
	D = ap
	E = f
	F = p
	G = k
	H = j
b:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	ac = C
	I = y
	ad = D
	ae = E
	af = F
	ag = G
	ah = H
d:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 4) != 0 {
		goto O
	}
P:
	dm = m.G1
	if dm == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 28
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = bc
	c = bi
	s = bd
	g = be
	n = bf
	h = bg
	i = bh
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = S
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = R
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 28
	m.StepsLeft = b
	return 0
l:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	t = bp
	goto m
n:
	z = az
	goto o
p:
	if z != 0 {
		ac = z
		I = c
		ad = s
		ae = g
		af = n
		ag = h
		ah = i
		goto d
	}
	if c&3 != 0 {
		ac = z
		I = c
		ad = s
		ae = g
		af = n
		ag = h
		ah = i
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = base.B2i32(aA&31 != 5)
	if aA&31 != 5 {
		ac = aB
		I = c
		ad = s
		ae = g
		af = n
		ag = h
		ah = i
		goto d
	}
	aj = aB
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn5398(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		K = aj
		L = c
		N = s
		O = g
		P = n
		Q = h
		R = i
		S = 0
		goto a
	}
	aD = bt
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = base.B2i32(aE <= 0)
	o = aE
	goto u
v:
	if u != 0 {
		C = u
		y = c
		D = o
		E = g
		F = n
		G = h
		H = i
		goto b
	}
	A = c + 16
	goto w
x:
	aF = 0
	by = m.G1
	if by == 2 {
		goto R
	}
	T = c
	aH = aF
S:
	bF = m.G1
	if bF != 0 {
		goto T
	}
	ak = 0
U:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto V
	}
	aI = aF
W:
	if base.B2i32(bG == 0)|base.B2i32(aI == 0) != 0 {
		goto X
	}
	al = T
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = 1
	b2 = m.G1
	if b2 == aM {
		K = u
		L = c
		N = o
		O = g
		P = A
		Q = h
		R = i
		S = aM
		goto a
	}
	j = aL
	goto y
aa:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = T
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ak
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	aL = 0
	goto e
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)))
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	T = bD
	aH = bE
	goto S
T:
	ak = aH
	goto U
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aI = bN
	goto W
X:
	m.StepsLeft = b - 1
	bO = Fn4561(m, T)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aa
	}
	al = bO
	goto Y
Z:
	if al < 0 {
		am = ak
		goto f
	}
	aJ = al & 16777215
	bR = *(*int32)(unsafe.Add(a, _consts[53]))
	if bR <= aJ {
		am = 0
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[54])))
	am = bS
f:
	aL = am
	goto e
z:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b4&32 != 0 {
		goto ab
	}
	e = A
ac:
	v = o + e
	if uint32(v) <= uint32(e) {
		C = u
		y = c
		D = o
		E = e
		F = e
		G = v
		H = j
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	aO = base.B2i32(aN != 47)
	if aN != 47 {
		C = aO
		y = c
		D = o
		E = e
		F = e
		G = v
		H = j
		goto b
	}
	aP = aO
	an = v
	w = e
	p = e
	k = v
	goto A
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	e = b5
	goto ac
B:
	U = an
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = U - 1
	if uint32(d) <= uint32(w) {
		B = d
		W = U
		f = w
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(U-2))))
	if b7 == 47 {
		U = d
		goto ad
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b8 == 47 {
		goto ae
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b9&532676608) < 12582912 {
		goto af
	}
	x = d
	V = d + 1
	goto C
ae:
	B = d
	W = d
	f = d
	goto c
af:
	B = d
	W = d
	f = d
	goto c
D:
	m.StepsLeft = b - 1
	cb = Fn8916(m, j, w, x, k)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		K = x
		L = c
		N = V
		O = w
		P = p
		Q = k
		R = j
		S = 2
		goto a
	}
	ao = cb
	goto E
F:
	aQ = x
	goto G
H:
	aR = ao
	goto I
J:
	X = f + base.B2i32(f == p)&base.B2i32(uint32(f) < uint32(k))
	if k == X {
		C = B
		y = c
		D = X
		E = f
		F = p
		G = k
		H = j
		goto b
	}
	Y = X - p
	ap = X
	goto K
L:
	aS = 0
	cg = m.G1
	if cg == 2 {
		goto ag
	}
	Z = c
	ar = aS
	aa = Y
ah:
	co = m.G1
	if co == 2 {
		goto ai
	}
	as = aS
aj:
	cv = m.G1
	aT = 0
	if base.B2i32(cv == aT)|base.B2i32(as == aT) != 0 {
		goto ak
	}
	ab = aa
al:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(as == 1) != 0 {
		goto am
	}
an:
	cA = m.G1
	if cA == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cK = m.G1
	if cK == 1 {
		K = Y
		L = c
		N = ap
		O = f
		P = p
		Q = k
		R = j
		S = 3
		goto a
	}
	aY = aX
	goto M
ag:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	cm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	Z = cl
	ar = cm
	aa = cn
	goto ah
h:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aW
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Z
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aV
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	aX = 0
	goto g
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	as = cu
	goto aj
ak:
	m.StepsLeft = b - 1
	cw = Fn9591(m, Z, ar, aa)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aV = aa
		aW = 0
		goto h
	}
	ab = cw
	goto al
am:
	m.StepsLeft = b - 1
	Fn9571(m, ab, Z)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cz = m.G1
	if cz == aU {
		aV = ab
		aW = aU
		goto h
	}
	goto an
ao:
	aX = ab
	goto g
N:
	m.StepsLeft = b
	return y
O:
	aZ = 0
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	J = I
	av = 5
	a0 = aZ
aq:
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	aw = aZ
as:
	c2 = m.G1
	c3 = m.G1
	if c3 != 0 {
		goto at
	}
	ai = base.B2i32(J != 10)
au:
	if ai != 0 {
		goto av
	}
	a1 = 1
aw:
	if a1 != 0 {
		goto ax
	}
ay:
	c7 = m.G1
	if c7 == 0 {
		goto az
	}
	ax = ai
aA:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aw == 1) != 0 {
		goto aB
	}
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
aE:
	dl = m.G1
	if dl == 1 {
		K = ac
		L = I
		N = ad
		O = ae
		P = af
		Q = ag
		R = ah
		S = 4
		goto a
	}
	goto P
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(au)))
	cT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(au)+8))
	J = cS
	av = cT
	a0 = cU
	goto aq
i:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a6
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a5
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	goto aE
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aw = c1
	goto as
at:
	ai = a0
	goto au
av:
	a1 = c2
	goto aw
ax:
	c4 = m.G1
	a2 = 0
	if base.B2i32(c4 == a2)|base.B2i32(aw == a2) != 0 {
		goto aF
	}
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	goto ay
aF:
	a3 = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, a3)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		a5 = ai
		a6 = a3
		goto i
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	c8 = Fn5080(m, J)
	a = m.M
	b = m.StepsLeft
	ax = c8
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5079(m, J, ax, av)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	da = m.G1
	if da == a4 {
		a5 = ax
		a6 = a4
		goto i
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, i, j int32
	var g, h, n, k, z, al, am, an, ao, ap, aq, ar, v, as, o, A int32
	var at, B, au, p, av, C, aw, ax, b, ay, D, w, E, az, aA, F int32
	var G, H, I, J, q, aB, aC, r, aD, aE, K, aF, c, aG, L, N int32
	var aH, aI, l, aJ, aK, aL, O, P, Q, R, aM, aN, aO, aP, aQ, aR int32
	var e, aS, aT, aU int32
	var S, aV, aW, x, y, aX, aY, s, t, T, U, V, W, aZ, a0, X int64
	var Y int64
	u = 0
	S = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	i = l0
	j = l1
	g = l2
	h = l3
	n = l4
	k = l5
	z = u
	x = S
	y = S
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	v = u
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = z
	A = u
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	p = o
	s = x
	t = y
j:
	av = m.G1
	C = 0
	if base.B2i32(av == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	b = p
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	G = g
	H = h
n:
	I = G
	J = H
	q = b
	U = s
	V = t
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	r = I
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	c = r
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
u:
	l = c
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 44
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aW = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ae
	j = ak
	g = af
	h = ag
	n = ah
	k = ai
	z = aj
	x = aV
	y = aW
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 44
	m.StepsLeft = f
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto f
g:
	o = j
	A = base.B2i32(g == 0)
	goto h
i:
	if A != 0 {
		I = g
		J = h
		q = o
		U = x
		V = y
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(o+4)))
	if h != 0 {
		goto x
	}
	B = g
y:
	aY = *(*int64)(unsafe.Add(a, uint32(B+12)))
	au = *(*int32)(unsafe.Add(a, uint32(i+204)))
	p = au
	s = aX
	t = aY
	goto j
x:
	B = h
	goto y
k:
	m.StepsLeft = f - 1
	aw = Fn7366(m, p, 19, 36, 4)
	a = m.M
	f = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		O = g
		P = h
		Q = p
		X = s
		Y = t
		R = 0
		goto a
	}
	b = aw
	goto l
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = T
	*(*int64)(unsafe.Add(a, uint32(b+12))) = T
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	D = 4
	*(*int64)(unsafe.Add(a, uint32(b+D))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	w = i + 208
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+D)))
	F = az&32767 | aA<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = F
	H = w
	goto n
p:
	if n != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(i+204)))
		r = aC
		goto q
	}
	l = q
	goto v
r:
	m.StepsLeft = f - 1
	aE = Fn7366(m, r, 21, 32, 4)
	a = m.M
	f = m.StepsLeft
	K = 1
	aF = m.G1
	if aF == K {
		O = r
		P = J
		Q = q
		X = U
		Y = V
		R = K
		goto a
	}
	c = aE
	goto s
t:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = W
	*(*int64)(unsafe.Add(a, uint32(c+12))) = W
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 5376
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = i + 208
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH&32767 | aI<<15
	goto u
w:
	if j == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK&32767 | aL&-32768
b:
	m.StepsLeft = f
	return l
}
func Fn7824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, i, k int32
	var e, l, o, p, q, an, ao, ap, aq, ar, as, at, r, au, av, n int32
	var aw, y, ax, ay, b, az, z, A, B, C, D, E, aA, aB, g, F int32
	var aC, G, H, aD, I, s, aE, aF, t, u, v, w, aG, aH, J, aI int32
	var c, aJ, x, K, L, N, O, P, Q, R, aK, S, aL, aM, T, U int32
	var V, W, X, Y, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	var Z, aW, aX, aa, aY, aZ, a0 int64
	j = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	i = l0
	k = l1
	e = l2
	l = j
	o = j
	p = j
	q = j
c:
	an = m.G1
	if an == 2 {
		goto d
	}
	r = j
e:
	au = m.G1
	if au == 0 {
		goto f
	}
	n = k
g:
	aw = m.G1
	y = 0
	if base.B2i32(aw == y)|base.B2i32(r == y) != 0 {
		goto h
	}
	b = l
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	g = n
	F = b
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	t = F
	u = o
	v = p
	w = q
m:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	c = t
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = ag
	k = am
	e = ah
	l = ai
	o = aj
	p = ak
	q = al
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 28
	m.StepsLeft = d
	return 0
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto e
f:
	if k != 0 {
		g = k
		F = l
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+204)))
	n = av
	goto g
h:
	m.StepsLeft = d - 1
	ax = Fn7366(m, n, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		T = n
		U = l
		V = o
		W = p
		X = q
		Y = 0
		goto a
	}
	b = ax
	goto i
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	z = 12
	aW = *(*int64)(unsafe.Add(a, uint32(e+z)))
	*(*int64)(unsafe.Add(a, uint32(b+z))) = aW
	A = 4
	B = e + A
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b+A))) = aX
	C = i + 208
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D + E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA&32767 | aB<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = E
	m.StepsLeft = d
	return b
l:
	G = g + 32
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto q
	}
	I = g
r:
	s = g + 28
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(i+204)))
	t = s
	u = aF
	v = I
	w = G
	goto m
q:
	aD = *(*int32)(unsafe.Add(a, uint32(H+28)))
	I = aD
	goto r
n:
	m.StepsLeft = d - 1
	aH = Fn7366(m, u, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		T = g
		U = t
		V = u
		W = v
		X = w
		Y = J
		goto a
	}
	c = aH
	goto o
p:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	x = 12
	K = e + x
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c+x))) = aY
	L = 4
	N = e + L
	aZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aZ
	O = i + 208
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P + Q
	R = 32
	*(*int32)(unsafe.Add(a, uint32(c+R))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	S = 28
	*(*int32)(unsafe.Add(a, uint32(c+S))) = Q
	*(*int32)(unsafe.Add(a, uint32(v+R))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+20))) = P
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL&32767 | aK<<15
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aM+S))) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g+x))) = a0
	m.StepsLeft = d
	return g
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, T, U, V, W, X, f, Y, Z, aa, ab, ac, ad, h, d, i int32
	var k, l, w, ae, af, ag, ah, ai, aj, ak, q, al, n, am, an, r int32
	var ao, o, s, ap, x, aq, ar, b, as, y, z, A, at, B, C, D int32
	var E, F, G, au, H, av, t, j, u, aw, ax, p, ay, az, I, aA int32
	var c, aB, J, K, aC, aD, L, N, aE, O, P, Q, aF, aG, aH, aI int32
	var aJ, aK, g, aL, aM, aN int32
	var R, aO, aP, S, aQ, aR, aS, aT, aU, aV int64
	v = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	h = l0
	d = l1
	i = l2
	k = l3
	l = l4
	w = v
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = v
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	n = base.B2i32(d == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	o = h
	s = n
j:
	ap = m.G1
	x = 0
	if base.B2i32(ap == x)|base.B2i32(q == x) != 0 {
		goto k
	}
	b = s
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	j = o
	u = b
a:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	p = u
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	c = p
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	L = d
s:
	N = L
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = Y
	d = Z
	i = aa
	k = ab
	l = ac
	w = ad
	goto d
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	m.StepsLeft = e
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = ak
	goto f
g:
	n = w
	goto h
i:
	if n != 0 {
		j = h
		u = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(uint32(an)>>8)&127 - 63
	switch r {
	case 0:
	default:
		j = h
		u = r
		goto a
	case 4:
		N = d
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h+204)))
	o = ao
	s = r
	goto j
k:
	m.StepsLeft = e - 1
	aq = Fn7366(m, o, 64, 36, 4)
	a = m.M
	e = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		O = o
		P = s
		Q = 0
		goto b
	}
	b = aq
	goto l
m:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = R
	*(*int64)(unsafe.Add(a, uint32(b+12))) = R
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16384
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&128 != 0 {
		goto v
	}
	B = y
	C = z
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = C&-32768 | B&32767
	D = 4
	aO = *(*int64)(unsafe.Add(a, uint32(d+D)))
	*(*int64)(unsafe.Add(a, uint32(b+D))) = aO
	E = 12
	aP = *(*int64)(unsafe.Add(a, uint32(d+E)))
	*(*int64)(unsafe.Add(a, uint32(b+E))) = aP
	F = 24
	G = d + F
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 20
	av = *(*int32)(unsafe.Add(a, uint32(d+H)))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	*(*int32)(unsafe.Add(a, uint32(b+32))) = t
	*(*int32)(unsafe.Add(a, uint32(b+H))) = av
	*(*int32)(unsafe.Add(a, uint32(b+F))) = au
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	m.StepsLeft = e
	return b
v:
	A = y | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	B = A
	C = at
	goto w
n:
	ax = *(*int32)(unsafe.Add(a, uint32(j+204)))
	p = ax
	goto o
p:
	m.StepsLeft = e - 1
	az = Fn7366(m, p, 67, 60, 4)
	a = m.M
	e = m.StepsLeft
	I = 1
	aA = m.G1
	if aA == I {
		O = j
		P = p
		Q = I
		goto b
	}
	c = az
	goto q
r:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = S
	*(*int64)(unsafe.Add(a, uint32(c+12))) = S
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 17152
	aQ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	J = j + 208
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC&32767 | aD<<15
	aS = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+28))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c+52))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = aV
	L = c
	goto s
u:
	m.StepsLeft = e
	return N
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var i, d, F, ad, ae, af, ag, ah, ai, a4, a5, a6, a7, a8, a9, ba int32
	var r, bb, bc, n, s, bd, aj, G, be, H, ak, I, al, bf, t, bg int32
	var J, bh, bi, am, bj, an, bk, ao, u, ap, bl, bm, aq, ar, bn, bo int32
	var K, bp, as, k, at, L, j, N, O, P, Q, bq, br, bs, o, bt int32
	var au, R, bu, av, bv, bw, bx, v, by, bz, bA, bB, bC, bD, aw, bE int32
	var bF, w, S, bG, bH, bI, bJ, bK, bL, bM, bN, ax, bO, bP, ay, bQ int32
	var bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, aA, aB, b0, p, b1, b2 int32
	var b3, T, b4, aC, aD, U, V, b5, x, b6, b7, b8, b9, ca, g, cb int32
	var cc, cd, ce, cf, cg, ch, ci, q, l, y, z, A, B, W, aE, cj int32
	var ck, cl, cm, cn, co, cp, X, cq, cr, C, aF, cs, ct, cu, aG, cv int32
	var D, aH, aI, cw, aJ, aK, cx, cy, Y, cz, E, cA, cB, aL, cC, aM int32
	var cD, aN, aO, cE, cF, cG, cH, cI, cJ, h, cK, cL, cM, Z, cN, aP int32
	var cO, aa, ab, ac, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	i = l0
	d = l1
	F = l2
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	r = f
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	k = d
	at = f
	L = ad
	j = ae
	N = af
	O = ag
	P = ah
	Q = ai
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	o = N
n:
	bt = m.G1
	if o != 0 {
		goto o
	}
	au = 1
p:
	R = 0
	bu = m.G1
	if base.B2i32(bu == R)|base.B2i32(r == R) != 0 {
		goto q
	}
	av = R
r:
	if av != 0 {
		goto s
	}
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	v = k
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	p = v
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	aC = p
	aD = o
z:
	U = aC
	V = aD
A:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
	aP = U
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = aV
	d = aW
	F = aX
	ad = a3
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	goto h
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ac
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 36
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = ba
	goto j
k:
	bc = m.G0
	n = bc - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = bd
F:
	if s&2048 != 0 {
		goto G
	}
	G = 0
	be = m.G0
	H = be - 16
	m.G0 = H
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	if ak == G {
		goto H
	}
	t = ak
I:
	if t != 0 {
		goto J
	}
K:
	J = t
c:
	m.StepsLeft = b - 1
	bh = Fn5582(m, J)
	a = m.M
	b = m.StepsLeft
	am = bh
L:
	m.StepsLeft = b - 1
	Fn5707(m, am, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + 16
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	an = bj
M:
	if an&8192 != 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ao = bk
O:
	u = i + 20
	ap = i + 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bl&1 == 0 {
		goto P
	}
	aq = u
Q:
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bn&1 == 0 {
		goto R
	}
	K = u
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	as = 0
	k = K
	at = base.B2i32(bp&8 == as)
	L = ar
	j = n
	N = as
	O = aq
	P = aj
	Q = ao
	goto l
E:
	aj = int32(uint32(s)>>15) & 127
	goto F
G:
	an = s
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(t+328)))
	am = bi
	goto L
H:
	m.StepsLeft = b - 1
	I = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	if I == 0 {
		J = G
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if al == 0 {
		J = G
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(al+12)))
	t = bf
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	if bg == 0 {
		goto T
	}
	goto K
N:
	ao = d + 12
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = bm
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	K = bo
	goto S
m:
	if at != 0 {
		U = k
		V = N
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	o = bs & 64
	goto n
o:
	au = bt
	goto p
q:
	av = au
	goto r
s:
	m.StepsLeft = b - 1
	Fn8041(m, i, k)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aa = k
		ab = o
		ac = 0
		goto a
	}
	goto t
u:
	bx = *(*int32)(unsafe.Add(a, _consts[60]))
	v = bx
	goto v
w:
	bz = m.G1
	if bz == 2 {
		goto U
	}
	w = i
	S = v
V:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	ax = 0
X:
	if base.B2i32(bG == 0)|base.B2i32(ax == 0) != 0 {
		goto Y
	}
	ay = w
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	b0 = m.G1
	if b0 == aB {
		aa = v
		ab = o
		ac = aB
		goto a
	}
	p = aA
	goto x
U:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = bE
	S = bF
	goto V
ab:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aA = 0
	goto d
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = bN
	goto X
Y:
	m.StepsLeft = b - 1
	bO = Fn10642(m, w, S, 2)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ab
	}
	ay = bO
	goto Z
aa:
	aA = ay
	goto d
y:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if b2&32 != 0 {
		goto ac
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	T = b3
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aC = T
	aD = b4
	goto z
ac:
	T = p + 12
	goto ad
B:
	x = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	q = L
	l = O
	y = P
	z = Q
	A = F
	B = x
	W = V
	aE = x
af:
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	X = x
ah:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto ai
	}
	C = l
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 3 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+20)))
	C = cu
	goto aj
b:
	cN = m.G1
	if cN == 1 {
		aa = U
		ab = V
		ac = 2
		goto a
	}
	aP = Z
	goto C
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 32
	ca = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+28))
	q = cb
	l = cc
	y = cd
	z = ce
	A = cf
	B = cg
	W = ch
	aE = ci
	goto af
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	Z = 0
	goto b
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ah
ai:
	D = aE
	aH = x
al:
	if aH != 0 {
		goto am
	}
	aI = 1
an:
	if aI != 0 {
		goto ao
	}
	E = q
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
	aM = E
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	D = aG
	aH = base.B2i32(cv&1 == 0)
	goto al
at:
	aG = 10
	goto f
ak:
	if aF == 2 {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aG = cs
	goto f
am:
	aI = cq
	goto an
ao:
	cw = m.G1
	aJ = 0
	if base.B2i32(cw == aJ)|base.B2i32(X == aJ) != 0 {
		goto au
	}
	Y = q
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	E = Y
	goto ap
au:
	aK = 0
	m.StepsLeft = b - 1
	cx = Fn11115(m, q, l, D, y, z, A, B, aK)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aN = q
		aO = aK
		goto e
	}
	Y = cx
	goto av
aw:
	Z = Y
	goto b
aq:
	m.StepsLeft = b - 1
	cB = Fn11116(m, E, l, D, y, z, A, B, W)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cC = m.G1
	if cC == aL {
		aN = E
		aO = aL
		goto e
	}
	aM = cB
	goto ar
as:
	Z = aM
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 4
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
}
func Fn8068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aJ, aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, g, P, c, e, Q, q, aj, ak, al, r, aY, aZ, a0, a1, a2 int32
	var a3, a4, n, a5, a6, R, am, o, S, D, a7, a8, an, ao, T, h int32
	var i, a9, E, U, V, ba, ap, bb, bc, aq, bd, ar, be, F, G, as int32
	var H, bf, bg, I, J, K, bh, bi, bj, bk, bl, bm, j, bn, bo, bp int32
	var bq, br, bs, bt, L, W, X, Y, Z, aa, ab, bu, bv, bw, bx, by int32
	var bz, bA, bB, at, bC, bD, au, bE, bF, bG, bH, bI, bJ, bK, k, bL int32
	var bM, bN, av, aw, bO, ac, bP, p, s, t, u, v, bQ, bR, bS, ad int32
	var ae, af, ag, ah, bT, bU, N, bV, bW, bX, ax, ay, az, aA, aB, aC int32
	var bY, aD, bZ, b0, b1, b2, b3, aE, b4, b5, ai, O, b6, b7, b8, b9 int32
	var ca, cb, cc, aF, cd, ce, aG, cf, aH, cg, ch, ci, cj, ck, cl, cm int32
	var cn, aI, co, cp, cq, cr, cs, w, x, y, z, A, B, C, ct, cu int32
	var cv, cw, cx, cy, f, cz, cA, cB int32
	l = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	g = l0
	P = l1
	c = l2
	e = l3
	Q = l4
	q = l
	aj = l
	ak = l
	al = l
	r = l
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	n = l
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	o = aj
	S = ak
	D = al
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	T = q
	h = o
	i = r
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	V = T
m:
	ba = m.G1
	ap = 0
	if base.B2i32(ba == ap)|base.B2i32(n == ap) != 0 {
		goto n
	}
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	aq = V
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	I = c
	J = e
	K = aq
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	ac = I
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	p = ac
	s = J
	t = K
	u = h
	v = i
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	ad = p
	ae = s
	af = t
	ag = u
	ah = v
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	N = g
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	ax = N
	ay = ad
	az = ae
	aA = af
	aB = ag
	aC = ah
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
H:
	cs = m.G1
	if cs == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 40
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aO
	P = aX
	c = aP
	e = aQ
	Q = aR
	q = aS
	aj = aT
	ak = aU
	al = aV
	r = aW
	goto e
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = C
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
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
	n = a4
	goto g
h:
	a6 = m.G0
	R = a6 - 16
	m.G0 = R
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = am
	o = base.B2i32(c == 0)
	S = R
	D = am
	goto i
j:
	if o != 0 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	if c&3 != 0 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8&31 != 12 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = an & -2
	T = ao
	h = ao
	i = an
	goto k
l:
	E = T
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27855664 {
		aq = E
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if U != 0 {
		E = U
		goto J
	}
	V = U
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, h, 27855664)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		w = g
		x = c
		y = e
		z = V
		A = h
		B = i
		C = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = c + 20
	if i&1 == 0 {
		goto K
	}
	F = ar
L:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 10 {
		ad = F
		ae = e
		af = G
		ag = h
		ah = i
		goto z
	}
	if e != 2 {
		goto M
	}
	as = 0
N:
	*(*int32)(unsafe.Add(a, uint32(D+80))) = as
	H = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if bf == 0 {
		ax = g
		ay = H
		az = e
		aA = G
		aB = h
		aC = i
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = H
	J = bg
	K = G
	goto s
K:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	F = be
	goto L
M:
	as = e
	goto N
t:
	bi = m.G1
	if bi == 2 {
		goto O
	}
	L = D
	W = K
	X = J
	Y = g
	Z = P
	aa = I
	ab = Q
P:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	at = 0
R:
	if base.B2i32(bu == 0)|base.B2i32(at == 0) != 0 {
		goto S
	}
	au = L
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	bO = m.G1
	if bO == aw {
		w = g
		x = I
		y = J
		z = K
		A = h
		B = i
		C = aw
		goto a
	}
	ac = av
	goto u
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+24))
	L = bn
	W = bo
	X = bp
	Y = bq
	Z = br
	aa = bs
	ab = bt
	goto P
V:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	av = 0
	goto c
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	at = bB
	goto R
S:
	m.StepsLeft = b - 1
	bC = Fn10858(m, L, W, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto V
	}
	au = bC
	goto T
U:
	av = au
	goto c
v:
	m.G0 = S + 16
	m.StepsLeft = b
	return ac
w:
	m.StepsLeft = b - 1
	Fn5077(m, p, 25282067)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		w = g
		x = p
		y = s
		z = t
		A = u
		B = v
		C = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bU
	goto B
C:
	m.StepsLeft = b - 1
	Fn5036(m, N, 25174792, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = N
		x = ad
		y = ae
		z = af
		A = ag
		B = ah
		C = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = 0
	bZ = m.G1
	if bZ == 2 {
		goto W
	}
	ai = 25345935
	O = aD
X:
	b6 = m.G1
	if b6 == 2 {
		goto Y
	}
	aF = aD
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
ab:
	cf = m.G1
	aH = 0
	if base.B2i32(cf == aH)|base.B2i32(aF == aH) != 0 {
		goto ac
	}
ad:
	ch = m.G1
	if ch == 0 {
		goto ae
	}
af:
	cr = m.G1
	if cr == 1 {
		w = ax
		x = ay
		y = az
		z = aA
		A = aB
		B = aC
		C = 4
		goto a
	}
	goto H
W:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ai = b4
	O = b5
	goto X
ag:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = O
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto af
Y:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aF = cc
	goto Z
aa:
	ce = m.G0
	aG = ce - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = O
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5064(m, ai, O)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ag
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, al, l int32
	var j, x, y, am, an, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, ao int32
	var a8, a9, P, ba, ap, d, c, Q, h, bb, bc, bd, z, aq, be, ar int32
	var R, as, bf, bg, n, bh, at, S, bi, bj, bk, bl, bm, e, bn, bo int32
	var bp, bq, br, bs, bt, bu, T, U, V, W, A, X, au, av, bv, bw int32
	var bx, by, bz, bA, bB, aw, bC, bD, B, o, bE, bF, ax, C, Y, Z int32
	var aa, bG, ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR int32
	var bS, aA, bT, ab, bU, D, aB, bV, bW, aC, ac, aD, bX, bY, E, bZ int32
	var b0, aE, b1, aF, F, p, b2, q, b3, b4, b5, G, ad, H, I, ae int32
	var b6, b7, b8, b9, ca, cb, J, cc, cd, ce, cf, K, af, ag, ah, cg int32
	var ch, ci, cj, ck, cl, cm, cn, aG, aH, co, cp, aI, cq, cr, cs, ct int32
	var cu, cv, cw, L, cx, cy, cz, aJ, cA, ai, cB, N, r, aj, cC, cD int32
	var aK, cE, cF, ak, cG, cH, cI, aL, aM, cJ, s, t, u, v, w, cK int32
	var cL, cM, cN, cO, cP, i, cQ, cR, cS int32
	O = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	al = l0
	l = l1
	j = l2
	x = l3
	y = l4
	am = O
	an = O
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = O
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	d = al
	c = l
	Q = am
	h = an
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	n = Q
m:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(k == at) != 0 {
		goto n
	}
	ab = d
o:
	bU = m.G1
	if bU == 0 {
		F = ab
		p = n
		goto p
	}
	D = ab
	aB = n
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	E = aB
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	aF = D
u:
	F = aF
	p = E
p:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	q = j
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	I = F
	ae = p
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ai = c
A:
	cB = m.G1
	if cB == 0 {
		aM = ai
		goto B
	}
	N = I
	r = ai
	aj = ae
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = N
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
	aL = r
I:
	aM = aL
B:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = aS
	l = aY
	j = aT
	x = aU
	y = aV
	am = aW
	an = aX
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = w
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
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
	k = a5
	goto i
j:
	a7 = m.G0
	ao = a7 - 16
	m.G0 = ao
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if a8&32 != 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	P = a9
L:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	ap = *(*int32)(unsafe.Add(a, uint32(P+4)))
	d = ap
	c = ba
	Q = base.B2i32(ap == 0)
	h = ao
	goto k
K:
	P = l + 12
	goto L
l:
	if Q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 != 12 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = bd & -2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27855536 {
		D = d
		aB = z
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if aq != 0 {
		z = aq
		goto M
	}
b:
	be = m.G0
	ar = 16
	R = be - ar
	m.G0 = R
	m.StepsLeft = b - 1
	as = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = as
	bf = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bg = Fn10780(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ar
	n = base.B2i32(bg != 0)
	goto m
n:
	S = 0
	bi = m.G1
	if bi == 2 {
		goto N
	}
	T = d
	U = 3569
	V = j
	W = x
	A = y
	X = n
	au = S
	av = S
O:
	bv = m.G1
	if bv == 2 {
		goto P
	}
	aw = S
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
	C = A
	Y = X
	Z = au
	aa = av
S:
	bG = m.G1
	ay = 0
	if base.B2i32(bG == ay)|base.B2i32(aw == ay) != 0 {
		goto T
	}
	az = C
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		s = d
		t = c
		u = j
		v = n
		w = 0
		goto a
	}
	ab = aA
	goto o
N:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 32
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = bn
	U = bo
	V = bp
	W = bq
	A = br
	X = bs
	au = bu
	av = bt
	goto O
W:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
	aA = 0
	goto d
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aw = bB
	goto Q
R:
	bD = m.G0
	B = bD - 16
	m.G0 = B
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	if A != 2 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	bE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	if X != 0 {
		goto Z
	}
	ax = 0
aa:
	C = o
	Y = ax
	Z = bF
	aa = B
	goto S
X:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(o+80))) = A
	goto Y
Z:
	ax = 3
	goto aa
T:
	m.StepsLeft = b - 1
	bH = Fn11021(m, C, T, U, V, W, Y, Z)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto W
	}
	az = bH
	goto U
V:
	m.G0 = aa + 16
	aA = az
	goto d
r:
	bW = m.G0
	aC = 16
	ac = bW - aC
	m.G0 = ac
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	bX = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bY = Fn10780(m, bX)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aC
	E = base.B2i32(bY != 0)
	goto s
t:
	m.StepsLeft = b - 1
	b0 = Fn8058(m, D, j, x, y, E)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b1 = m.G1
	if b1 == aE {
		s = D
		t = c
		u = j
		v = E
		w = aE
		goto a
	}
	aF = b0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	q = base.B2i32(c == 0)
	goto w
x:
	if q != 0 {
		H = p
		goto c
	}
	if c&3 != 0 {
		H = p
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 != 12 {
		H = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = b5 & -2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27855536 {
		N = F
		r = c
		aj = G
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ad != 0 {
		G = ad
		goto ab
	}
	H = ad
c:
	I = h + 12
	ae = H
	goto y
z:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	K = c
	af = 3569
	ag = 1
	ah = I
ad:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	aG = 0
af:
	if base.B2i32(cg == 0)|base.B2i32(aG == 0) != 0 {
		goto ag
	}
	aI = K
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		s = I
		t = c
		u = q
		v = ae
		w = 2
		goto a
	}
	ai = aJ
	goto A
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cc
	af = cd
	ag = ce
	ah = cf
	goto ad
aj:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aJ = 0
	goto e
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = cn
	goto af
ag:
	aH = 1
	m.StepsLeft = b - 1
	co = Fn10867(m, K, af, ag, ah, aH)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aH {
		goto aj
	}
	aI = co
	goto ah
ai:
	aJ = aI
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	goto E
F:
	aK = 1
	m.StepsLeft = b - 1
	cE = Fn3966(m, aK, h)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aK {
		s = N
		t = r
		u = q
		v = aj
		w = 3
		goto a
	}
	ak = cE
	goto G
H:
	m.StepsLeft = b - 1
	cH = Fn8056(m, r, ak, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		s = ak
		t = r
		u = q
		v = aj
		w = 4
		goto a
	}
	aL = cH
	goto I
J:
	m.G0 = h + 16
	m.StepsLeft = b
	return aM
}
func Fn8409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, c, t, ac, ad int32
	var u, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, ae, h, i, aX, aY int32
	var af, ag, O, d, e, aZ, z, P, Q, a0, ah, a1, a2, ai, a3, aj int32
	var a4, R, a5, a6, A, v, a7, ak, a8, a9, al, ba, S, bb, j, bc int32
	var bd, B, be, bf, C, bg, bh, bi, k, bj, am, an, bk, T, bl, bm int32
	var bn, bo, bp, U, bq, br, bs, w, ao, ap, bt, bu, bv, bw, bx, by int32
	var bz, aq, bA, ar, bB, D, E, bC, as, V, bD, bE, g, bF, W, at int32
	var bG, au, av, bH, bI, bJ, bK, bL, bM, X, bN, bO, bP, aw, bQ, Y int32
	var bR, ax, bS, F, bT, ay, bU, bV, bW, bX, bY, G, bZ, b0, b1, b2 int32
	var H, Z, aa, ab, b3, b4, b5, b6, b7, b8, b9, ca, az, aA, cb, cc int32
	var aB, cd, ce, cf, cg, ch, ci, cj, I, ck, cl, cm, aC, cn, aD, J int32
	var co, x, K, L, N, cp, cq, cr, l, n, o, p, q, cs, ct, cu int32
	var cv, cw, cx, y, cy, cz, cA int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	t = r
	ac = r
	ad = r
	u = r
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	f = r
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	h = ac
	i = ad
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	O = t
	d = i
	e = u
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	Q = O
o:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(f == ah) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	ai = Q
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	A = c
	v = ai
u:
	a7 = m.G1
	if v != 0 {
		goto v
	}
	ak = 1
w:
	if ak != 0 {
		goto x
	}
	j = v
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = A
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = B
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	k = C
E:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)&base.B2i32(am <= k+1073741824) != 0 {
		goto F
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	Y = k
H:
	bR = m.G1
	if bR == 0 {
		J = Y
		goto c
	}
	ax = Y
I:
	bS = m.G1
	if bS != 0 {
		goto J
	}
	F = h + 12
K:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aD = F
M:
	J = aD
c:
	co = m.G1
	if co == 0 {
		goto N
	}
	x = J
	K = j
	L = d
	N = e
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aJ
	t = aN
	ac = aK
	ad = aL
	u = aM
	goto g
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	f = aU
	goto i
j:
	aW = m.G0
	ae = aW - 16
	m.G0 = ae
	h = ae
	i = base.B2i32(c == 0)
	goto k
l:
	if i != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	if c&3 != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	O = ag
	d = ag
	e = af
	goto m
n:
	z = O
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27856336 {
		ai = z
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if P != 0 {
		z = P
		goto R
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, d, 27856336)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = c
		n = Q
		o = d
		p = e
		q = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = c + 20
	if e&1 == 0 {
		goto S
	}
	R = aj
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[61]))
	A = R
	v = a6
	goto u
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	R = a4
	goto T
v:
	ak = a7
	goto w
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	S = v
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
X:
	j = S
	goto y
U:
	m.StepsLeft = b - 1
	a9 = Fn9946(m, 25264155, 7)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		l = A
		n = v
		o = d
		p = e
		q = al
		goto a
	}
	S = a9
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[61])) = S
	goto X
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A+24))))
	B = base.B2i32(bd != 1)
	goto A
B:
	if B != 0 {
		ax = B
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = bf
	goto C
D:
	m.StepsLeft = b - 1
	bh = Fn7222(m, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = C
		n = j
		o = d
		p = e
		q = 2
		goto a
	}
	k = bh
	goto E
F:
	an = 1
	J = k<<(uint(an)%32) | an
	goto c
G:
	T = 0
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	w = k
	ao = T
	ap = T
Z:
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	aq = T
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	D = ao
	E = ap
ad:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(aq == as) != 0 {
		goto ae
	}
	g = D
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		l = k
		n = j
		o = d
		p = e
		q = 3
		goto a
	}
	Y = aw
	goto H
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	br = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	w = bq
	ao = br
	ap = bs
	goto Z
ah:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aw = 0
	goto d
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aq = bz
	goto ab
ac:
	ar = w >> 31
	bB = *(*int32)(unsafe.Add(a, _consts[24]))
	D = bB
	E = ar ^ w - ar
	goto ad
ae:
	V = 1
	m.StepsLeft = b - 1
	bD = Fn4174(m, D, V, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == V {
		goto ah
	}
	g = bD
	goto af
ag:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W&16384 != 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = E
	au = W
	av = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = av
	if w < 0 {
		goto ak
	}
al:
	aw = g
	goto d
ai:
	at = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = at
	av = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = au & -8193
	goto al
J:
	F = ax
	goto K
L:
	ay = 2
	bU = m.G1
	if bU == ay {
		goto am
	}
	H = ay
	Z = j
	aa = 1
	ab = F
an:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	az = 0
ap:
	if base.B2i32(b3 == 0)|base.B2i32(az == 0) != 0 {
		goto aq
	}
	aB = H
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		l = F
		n = j
		o = d
		p = e
		q = 4
		goto a
	}
	aD = aC
	goto M
am:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bZ
	Z = b0
	aa = b1
	ab = b2
	goto an
at:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aC = 0
	goto e
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	az = ca
	goto ap
aq:
	aA = 1
	m.StepsLeft = b - 1
	cb = Fn10867(m, H, Z, aa, ab, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aA {
		goto at
	}
	aB = cb
	goto ar
as:
	aC = aB
	goto e
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return J
O:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25264135)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = x
		n = K
		o = L
		p = N
		q = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ae, af, ag, ah, ai, o, aj, ak, al, am, an, s, t, e, C int32
	var O, ao, ap, aq, ar, as, at, au, f, av, aw, u, ax, P, ay, D int32
	var az, Q, aA, R, aB, S, E, c, d, aC, T, aD, aE, p, U, aF int32
	var aG, v, aH, aI, V, aJ, w, aK, aL, F, aM, aN, aO, x, aP, W int32
	var X, aQ, G, y, q, Y, aR, H, Z, aS, I, aT, aa, aU, ab, aV int32
	var ac, J, g, h, aW, aX, aY, z, ad, aZ, a0, A, a1, a2, a3, B int32
	var a4, a5, K, a6, a7, a8, L, a9, ba, i, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, r, bh, bi, bj int32
	N = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	s = l0
	t = l1
	e = l2
	C = l3
	O = N
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	f = N
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	u = O
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	E = s
	c = t
	d = u
j:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE != 0 {
		goto m
	}
	p = c + 4
n:
	U = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto p
	}
	v = U
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	w = v
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = w
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	x = F
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	X = x
y:
	aQ = m.G1
	if aQ == 0 {
		goto a
	}
	G = X
	y = c
	q = p
	Y = d
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	J = G
	g = y
	h = Y
B:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	aY = m.G1
	if aY != 0 {
		goto E
	}
	z = g + 4
F:
	ad = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	A = ad
I:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	B = A
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	K = B
M:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	L = K
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
a:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = aj
	t = an
	e = ak
	C = al
	O = am
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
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
	f = au
	goto f
g:
	aw = *(*int32)(unsafe.Add(a, uint32(t+92)))
	u = base.B2i32(aw == e)
	goto h
i:
	if u != 0 {
		G = s
		y = t
		q = e
		Y = u
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if P != 0 {
		goto Q
	}
	D = 0
R:
	az = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if az == 0 {
		goto a
	}
	Q = e + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	R = aA & 1
	if R != 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = aB
T:
	E = R
	c = S
	d = D
	goto j
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(P+12)))
	D = ay
	goto R
S:
	S = Q
	goto T
k:
	m.StepsLeft = b - 1
	Fn8468(m, d, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = E
		j = c
		k = e
		l = d
		n = 0
		goto b
	}
	goto l
m:
	p = e
	goto n
p:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	v = aG
	goto q
r:
	m.StepsLeft = b - 1
	aI = Fn8485(m, d, v, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		i = v
		j = c
		k = p
		l = d
		n = V
		goto b
	}
	w = aI
	goto s
t:
	aL = base.B2i32(w == 0)
	if w == 0 {
		goto a
	}
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	aN = Fn8325(m, d, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = F
		j = c
		k = p
		l = d
		n = 2
		goto b
	}
	x = aN
	goto w
x:
	W = base.B2i32(x != 10)
	if x != 10 {
		U = W
		goto o
	}
	X = W
	goto y
A:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(y+96))) = uint8(H)
	if C == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+92))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if Z != 0 {
		goto U
	}
	I = H
V:
	aT = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if aT == 0 {
		goto a
	}
	aa = q + 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	ab = aU & 1
	if ab != 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = aV
X:
	J = ab
	g = ac
	h = I
	goto B
U:
	aS = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	I = aS
	goto V
W:
	ac = aa
	goto X
C:
	m.StepsLeft = b - 1
	Fn8468(m, h, g)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = J
		j = g
		k = q
		l = h
		n = 3
		goto b
	}
	goto D
E:
	z = q
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = a0
	goto I
J:
	m.StepsLeft = b - 1
	a2 = Fn8485(m, h, A, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = A
		j = g
		k = z
		l = h
		n = 4
		goto b
	}
	B = a2
	goto K
L:
	a5 = base.B2i32(B == 0)
	if B == 0 {
		goto a
	}
	K = a5
	goto M
N:
	m.StepsLeft = b - 1
	a7 = Fn8325(m, h, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = K
		j = g
		k = z
		l = h
		n = 5
		goto b
	}
	L = a7
	goto O
P:
	ba = base.B2i32(L != 10)
	if L != 10 {
		ad = ba
		goto G
	}
	goto a
	goto a
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a1, a2, a3, a4, a5, n, a6, a7, a8, a9, ba, bb, c, x, y int32
	var ap, aq, z, bc, bd, be, bf, bg, bh, bi, d, bj, N, A, bk, O int32
	var ar, bl, as, P, at, bm, au, av, aw, Q, bn, ax, ay, bo, bp, bq int32
	var br, bs, R, bt, bu, bv, B, S, T, bw, bx, by, bz, bA, bB, bC int32
	var U, bD, az, bE, bF, V, bG, aA, bH, bI, aB, aC, bJ, bK, bL, bM int32
	var bN, bO, W, bP, bQ, bR, bS, bT, X, aD, C, bU, aE, Y, Z, bV int32
	var aa, bW, bX, bY, bZ, b0, aF, b1, b2, o, aG, b3, b4, b5, b6, b7 int32
	var b8, b9, ab, ca, aH, D, aI, cb, E, cc, aJ, cd, ce, ac, cf, s int32
	var aK, cg, ch, ad, ci, cj, aL, ck, aM, cl, aN, aO, aP, cm, cn, co int32
	var cp, cq, cr, aQ, cs, ct, cu, ae, aR, cv, aS, p, t, e, F, cw int32
	var cx, cy, u, cz, q, cA, aT, aU, v, G, cB, aV, cC, cD, cE, af int32
	var cF, g, cG, f, cH, H, cI, cJ, cK, ag, cL, I, ah, cM, aW, cN int32
	var cO, cP, cQ, cR, ai, cS, cT, cU, J, aj, ak, cV, cW, cX, cY, cZ int32
	var c0, c1, al, c2, aX, c3, c4, am, c5, aY, c6, c7, aZ, a0, c8, c9 int32
	var da, db, dc, dd, an, de, df, dg, dh, di, K, L, dj, dk, ao, dl int32
	var dm, dn, h, i, j, k, l, do, dp, dq, dr, ds, dt, r, du, dv int32
	var dw int32
	w = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	c = l0
	x = l1
	y = l2
	ap = w
	aq = w
	z = w
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	d = w
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	N = ap
	A = aq
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	Q = N
o:
	bn = m.G1
	ax = 0
	if base.B2i32(bn == ax)|base.B2i32(d == ax) != 0 {
		goto p
	}
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	X = Q
	aD = A
	C = z
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	Y = c
	Z = aD
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	aS = X
w:
	p = Y
	t = aS
	e = Z
	F = C
d:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	u = t
y:
	cz = m.G1
	if cz != 0 {
		goto z
	}
	q = base.B2i32(2 <= uint32(p))
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
	v = p
	G = u
C:
	cB = m.G1
	if G != 0 {
		goto D
	}
	aV = 1
E:
	if aV != 0 {
		goto F
	}
	g = v
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	H = G
I:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	ag = g
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	I = ag
	ah = H
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	di = m.G1
	if di == 0 {
		goto P
	}
	K = I
	L = ah
b:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	ao = K
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 24
	a5 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = a6
	x = bb
	y = a7
	ap = a8
	aq = a9
	z = ba
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = l
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	d = bi
	goto k
l:
	N = base.B2i32(c <= 0)
	A = 1
	goto m
n:
	if N == 0 {
		goto V
	}
	av = 0
	aw = base.B2i32(c < av)
	if aw == av {
		goto W
	}
	Q = aw
	goto o
V:
	O = 2
	ar = *(*int32)(unsafe.Add(a, uint32(c<<(uint(O)%32)+x-4)))
	bl = m.G0
	as = 16
	P = bl - as
	m.G0 = P
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = at
	bm = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	au = Fn10780(m, bm)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + as
	if au != 0 {
		X = O
		aD = au
		C = ar
		goto s
	}
	p = c
	t = O
	e = 0
	F = ar
	goto d
W:
	p = 0
	t = 2
	e = A
	F = z
	goto d
p:
	ay = 0
	bo = m.G1
	if bo == 2 {
		goto X
	}
	B = c
	S = ay
	T = -1
Y:
	bw = m.G1
	if bw == 2 {
		goto Z
	}
	U = ay
aa:
	bD = m.G1
	az = 0
	if base.B2i32(bD == az)|base.B2i32(U == az) != 0 {
		goto ab
	}
	V = B
ac:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(U == 1) != 0 {
		goto ad
	}
ae:
	bI = m.G1
	if bI == 0 {
		goto af
	}
ag:
	bS = m.G1
	if bS == 1 {
		h = c
		i = Q
		j = A
		k = z
		l = 0
		goto a
	}
	goto q
X:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	bu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	B = bt
	S = bu
	T = bv
	goto Y
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aC
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = T
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	goto ag
Z:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	U = bC
	goto aa
ab:
	m.StepsLeft = b - 1
	bE = Fn10800(m, B, S, T)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aB = B
		aC = 0
		goto e
	}
	V = bE
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5210(m, V)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bH = m.G1
	if bH == aA {
		aB = V
		aC = aA
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aE = c - 1
	Y = aE
	Z = base.B2i32(aE == 0)
	goto u
v:
	aa = 0
	bW = m.G1
	if bW == 2 {
		goto ah
	}
	o = C
	aG = aa
ai:
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	ab = aa
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	D = aG
	aI = aa
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	E = D
ao:
	cc = m.G1
	aJ = 0
	if base.B2i32(cc == aJ)|base.B2i32(ab == aJ) != 0 {
		goto ap
	}
	ac = o
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	s = ac
	aK = E
as:
	cg = m.G1
	if cg == 0 {
		goto at
	}
	ad = aK
au:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto av
	}
	aM = s
aw:
	cl = m.G1
	if cl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = 1
	cv = m.G1
	if cv == aR {
		h = Y
		i = X
		j = Z
		k = C
		l = aR
		goto a
	}
	aS = ae
	goto w
ah:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	o = b1
	aG = b2
	goto ai
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto ak
al:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	D = aH
	aI = aH & 32768
	goto am
an:
	if aI != 0 {
		s = o
		aK = D
		goto as
	}
	E = int32(uint32(D)>>16) & 15
	goto ao
ap:
	m.StepsLeft = b - 1
	cd = Fn5956(m, o, E)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aN = o
		aO = E
		aP = 0
		goto f
	}
	ac = cd
	goto aq
ar:
	ae = ac
	goto c
at:
	ch = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ad = ch
	goto au
av:
	m.StepsLeft = b - 1
	cj = Fn5956(m, s, ad)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ck = m.G1
	if ck == aL {
		aN = s
		aO = ad
		aP = aL
		goto f
	}
	aM = cj
	goto aw
ax:
	ae = aM
	goto c
x:
	m.StepsLeft = b - 1
	cx = Fn7380(m, t)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = p
		i = t
		j = e
		k = F
		l = 2
		goto a
	}
	u = cx
	goto y
z:
	q = F
	goto A
B:
	if q != 0 {
		I = p
		ah = u
		goto M
	}
	if u != 0 {
		goto ay
	}
	aT = 4142
az:
	if u == 1 {
		goto aA
	}
	aU = aT
aB:
	v = aU
	G = base.B2i32(e == 0)
	goto C
ay:
	aT = 4141
	goto az
aA:
	aU = 4140
	goto aB
D:
	aV = cB
	goto E
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	af = v
aD:
	cF = m.G1
	if cF == 0 {
		goto aE
	}
	g = af
	goto G
aC:
	m.StepsLeft = b - 1
	cD = m.T0[v].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = v
		i = G
		j = e
		k = q
		l = 3
		goto a
	}
	af = cD
	goto aD
aE:
	m.StepsLeft = b
	return af
H:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f&1 == 0 {
		goto aF
	}
aG:
	H = f
	goto I
aF:
	if f == 0 {
		K = g
		L = f
		goto b
	}
	if f&2 != 0 {
		K = g
		L = f
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if cH&31 != 10 {
		K = g
		L = f
		goto b
	}
	goto aG
J:
	m.StepsLeft = b - 1
	cJ = Fn8636(m, y, H, g)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		h = g
		i = H
		j = e
		k = q
		l = 4
		goto a
	}
	ag = cJ
	goto K
L:
	m.StepsLeft = b
	return ag
N:
	aW = 0
	cN = m.G1
	if cN == 2 {
		goto aH
	}
	J = I
	aj = aW
	ak = 1
aI:
	cV = m.G1
	if cV == 2 {
		goto aJ
	}
	al = aW
aK:
	c2 = m.G1
	aX = 0
	if base.B2i32(c2 == aX)|base.B2i32(al == aX) != 0 {
		goto aL
	}
	am = J
aM:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(al == 1) != 0 {
		goto aN
	}
aO:
	c7 = m.G1
	if c7 == 0 {
		goto aP
	}
aQ:
	dh = m.G1
	if dh == 1 {
		h = I
		i = ah
		j = e
		k = q
		l = 5
		goto a
	}
	goto O
aH:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	J = cS
	aj = cT
	ak = cU
	goto aI
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	goto aQ
aJ:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	al = c1
	goto aK
aL:
	m.StepsLeft = b - 1
	c3 = Fn10800(m, J, aj, ak)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aZ = J
		a0 = 0
		goto g
	}
	am = c3
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5210(m, am)
	a = m.M
	b = m.StepsLeft
	aY = 1
	c6 = m.G1
	if c6 == aY {
		aZ = am
		a0 = aY
		goto g
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = dk
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25218224, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		h = ao
		i = L
		j = e
		k = q
		l = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, c, g, ai, z, l, A, W, n, o, p, q, bi, bj, bk int32
	var bl, bm, bn, bo, r, bp, bq, B, br, aj, bs, i, j, bt, ak, al int32
	var bu, bv, bw, bx, by, am, bz, bA, C, an, bB, bC, bD, bE, bF, bG int32
	var bH, ao, bI, bJ, X, bK, ap, bL, bM, aq, bN, bO, bP, bQ, bR, bS int32
	var bT, ar, bU, bV, bW, as, bX, k, bY, D, bZ, b0, at, au, s, t int32
	var u, v, av, w, h, aw, b1, b2, Y, b3, Z, b4, b5, ax, ay, b6 int32
	var b7, aa, az, b8, E, F, b9, ca, cb, cc, cd, ce, ab, cf, cg, ch int32
	var G, ac, H, ci, cj, ck, cl, cm, cn, co, ad, cp, aA, cq, cr, I int32
	var cs, aB, ct, cu, aC, aD, cv, cw, cx, cy, cz, cA, ae, cB, cC, cD int32
	var aE, aF, cE, aG, x, y, cF, cG, cH, af, cI, aH, ag, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, cJ, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, cK, cL, ah, cM, cN, cO, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	g = l1
	ai = f
	z = f
	l = f
	A = f
	W = f
	n = f
	o = f
	p = f
	q = f
g:
	bi = m.G1
	if bi == 2 {
		goto h
	}
	r = f
i:
	bp = m.G1
	if bp == 0 {
		goto j
	}
	B = ai
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	i = B
	j = W
m:
	bt = m.G1
	ak = 0
	if base.B2i32(bt == ak)|base.B2i32(r == ak) != 0 {
		goto n
	}
	k = A
o:
	bY = m.G1
	if bY != 0 {
		goto p
	}
	D = base.B2i32(i <= g)
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	at = i
	au = D
	s = n
	t = o
	u = p
	v = q
s:
	av = g
	w = at
	h = au
	aw = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	Y = av
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	E = Y
	F = aw
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	aG = E
z:
	x = F
	y = aG
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	af = y
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aI = w
	aJ = h
D:
	aK = af
	aL = aI
	aM = aJ
	aN = x
	aO = s
	aP = t
	aQ = u
	aR = v
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = k
	aX = j
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	ah = c
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 44
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a7
	g = bh
	ai = a8
	z = a9
	l = ba
	A = bb
	W = bc
	n = bd
	o = be
	p = bf
	q = bg
	goto g
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = V
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 44
	m.StepsLeft = b
	return 0
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = bo
	goto i
j:
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = base.B2i32(bq == 0)
	goto k
l:
	if B != 0 {
		aS = g
		aT = B
		aU = z
		aV = l
		aW = A
		aX = W
		aY = n
		aZ = o
		a0 = p
		a1 = q
		goto G
	}
	aj = c + 28
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	i = bs
	j = aj
	goto m
n:
	al = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	C = i
	an = al
N:
	bB = m.G1
	if bB == 2 {
		goto O
	}
	ao = al
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	X = an
R:
	bK = m.G1
	ap = 0
	if base.B2i32(bK == ap)|base.B2i32(ao == ap) != 0 {
		goto S
	}
	aq = C
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		J = c
		K = g
		L = i
		N = z
		O = l
		P = A
		Q = j
		R = n
		S = o
		T = p
		U = q
		V = 0
		goto a
	}
	k = as
	goto o
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = bz
	an = bA
	goto N
V:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	as = 0
	goto c
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = bH
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	X = bJ
	goto R
S:
	m.StepsLeft = b - 1
	bL = Fn3964(m, X, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto V
	}
	aq = bL
	goto T
U:
	as = aq
	goto c
p:
	D = z
	goto q
r:
	if D != 0 {
		aK = g
		aL = i
		aM = D
		aN = l
		aO = n
		aP = o
		aQ = p
		aR = q
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	at = i - g
	au = g << 2
	s = b0
	t = c + 36
	u = c + 44
	v = c + 48
	goto s
u:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = b2 & 32
	goto v
w:
	if Y == 0 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+b5)))
	ay = base.B2i32(ax != -1)
	if ay == 0 {
		x = ay
		y = 2
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = ax
	az = b6
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(az+h)))
	E = aa
	F = b8 - aa
	goto x
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = Z
	az = t + b7<<2
	goto X
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c+h+36)))
	b4 = base.B2i32(Z != -1)
	if Z != -1 {
		goto Y
	}
	x = b4
	y = 2
	goto b
y:
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	G = s
	ac = E
	H = F
aa:
	ci = m.G1
	if ci == 2 {
		goto ab
	}
	ad = 0
ac:
	cp = m.G1
	aA = 0
	if base.B2i32(cp == aA)|base.B2i32(ad == aA) != 0 {
		goto ad
	}
	I = H
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto af
	}
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cE = m.G1
	if cE == aF {
		J = c
		K = E
		L = w
		N = h
		O = F
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = aF
		goto a
	}
	aG = aE
	goto z
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	G = cf
	ac = cg
	H = ch
	goto aa
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aD
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aC
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aE = 0
	goto d
ab:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ad = co
	goto ac
ad:
	m.StepsLeft = b - 1
	cq = Fn9591(m, G, ac, H)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aC = H
		aD = 0
		goto e
	}
	I = cq
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9571(m, I, G)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ct = m.G1
	if ct == aB {
		aC = I
		aD = aB
		goto e
	}
	goto ag
ah:
	aE = I
	goto d
A:
	m.StepsLeft = b - 1
	cG = Fn3984(m, k, y)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		J = c
		K = y
		L = w
		N = h
		O = x
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = 2
		goto a
	}
	af = cG
	goto B
C:
	aH = h + 4
	ag = w - 1
	if ag != 0 {
		av = af
		w = ag
		h = aH
		aw = x
		goto t
	}
	aI = ag
	aJ = aH
	goto D
F:
	m.StepsLeft = b
	return k
H:
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = cL
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		J = ah
		K = aS
		L = aT
		N = aU
		O = aV
		P = aW
		Q = aX
		R = aY
		S = aZ
		T = a0
		U = a1
		V = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, g, j, l, G, H, I, J, K, L, N, O, aE, aF, aG int32
	var aH, aI, aJ, aK, P, aL, Q, R, S, aM, o, s, t, T, aN, U int32
	var V, aO, u, aP, W, v, w, i, x, y, aQ, z, A, B, X, f int32
	var h, Y, aR, aS, Z, aT, C, aa, ab, D, aU, ac, aV, aW, n, aX int32
	var p, ad, aY, q, k, r, aZ, ae, af, E, F, a0, ag, ah, ai, aj int32
	var a1, ak, a2, al, am, an, a3, a4, a5, a6, a7, a8, e, a9, ba, bb int32
	c = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	g = l0
	j = l1
	l = l2
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	P = c
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	o = c
	s = H
	t = I
	T = c
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	v = o
	w = s
	i = t
	x = J
	y = N
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	z = G
	A = L
	B = O
m:
	X = v
	f = w
	h = x
	Y = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Z
	aa = base.B2i32(Z == aT)
p:
	if aa != 0 {
		goto q
	}
	ab = 1
r:
	D = 0
	aU = m.G1
	if base.B2i32(aU == D)|base.B2i32(P == D) != 0 {
		goto s
	}
	ac = D
t:
	if ac != 0 {
		goto u
	}
	n = C
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	ae = f
	af = h
x:
	E = ae
	F = af
a:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 44
	as = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g = at
	j = au
	l = av
	G = aD
	H = aw
	I = ax
	J = ay
	K = az
	L = aA
	N = aB
	O = aC
	goto e
z:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 44
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	P = aK
	goto g
h:
	Q = 24
	R = g + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+Q)))
	o = aM
	s = R
	t = base.B2i32(0 <= S)
	T = S
	goto i
j:
	if t == 0 {
		goto A
	}
	if o != T {
		goto b
	}
B:
	U = 28
	V = g + U
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	u = j + 32
	aP = *(*int32)(unsafe.Add(a, uint32(j+U)))
	W = u + aP
	v = base.B2i32(uint32(W) <= uint32(u))
	w = u
	i = W
	x = aO
	y = V
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	goto B
l:
	if v != 0 {
		E = w
		F = x
		goto a
	}
	z = l + 8
	A = g + 32
	B = l + 12
	goto m
o:
	C = Y
	aa = X
	goto p
q:
	ab = aR
	goto r
s:
	ac = ab
	goto t
u:
	m.StepsLeft = b - 1
	aV = Fn8907(m, f, i, l)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto z
	}
	n = aV
	goto v
w:
	if 24 < h+n {
		E = f
		F = h
		goto a
	}
	if n <= 0 {
		k = f
		r = h
		goto c
	}
	if uint32(i) <= uint32(f) {
		k = f
		r = h
		goto c
	}
	p = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = p + f
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(p+(h+A)))) = uint8(aY)
	q = p + 1
	if n <= q {
		goto D
	}
	if uint32(ad+1) < uint32(i) {
		p = q
		goto C
	}
D:
	k = q + f
	r = q + h
c:
	aZ = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		X = aZ
		f = k
		h = r
		Y = n
		goto n
	}
	ae = k
	af = r
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	if E != i {
		goto E
	}
	ah = 20
	ai = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = ai
	aj = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	ak = g + aj
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ai != 0 {
		goto F
	}
	al = 0
G:
	am = ak
	an = al
H:
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	goto b
E:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ag
	am = g + 12
	an = ag
	goto H
F:
	al = a1 | a2&2048
	goto G
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, o, i, w, g, N, O, P, Q, R, S, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, p, aL, W, x, y, z, aM, X int32
	var Y, q, A, B, C, Z, D, E, h, f, F, aN, aa, aO, G, H int32
	var aP, aQ, aR, r, aS, ab, aT, aU, ac, aV, aW, ad, j, k, aX, aY int32
	var s, aZ, ae, a0, a1, af, a2, ag, t, a3, a4, u, a5, a6, a7, ah int32
	var a8, ai, aj, v, a9, ak, al, l, n, ba, I, J, K, L, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj int32
	e = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	o = l0
	i = l1
	w = l2
	g = l3
	N = e
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
d:
	aE = m.G1
	if aE == 2 {
		goto e
	}
	p = e
f:
	aL = m.G1
	if aL == 0 {
		goto g
	}
	x = N
	y = P
	z = Q
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	X = y
	Y = R
	q = S
	A = T
	B = U
	C = V
j:
	Z = w
	D = x
	E = O
	h = X
	f = z
	F = Y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto l
	}
	G = Z
	H = F
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	r = G
o:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(p == ab) != 0 {
		goto p
	}
	ac = r
q:
	aV = m.G1
	if aV != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = aW
s:
	j = ac
	k = ad
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	s = E
v:
	aZ = m.G1
	if s != 0 {
		goto w
	}
	ae = 1
x:
	if ae != 0 {
		goto y
	}
	t = k
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	u = s
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	ah = u
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	ak = h
	al = f
F:
	l = ak
	n = al
a:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 52
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ar
	i = aD
	w = as
	g = at
	N = ax
	O = av
	P = au
	Q = aw
	R = ay
	S = az
	T = aA
	U = aB
	V = aC
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 52
	m.StepsLeft = b
	return 0
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(uint32(i) <= uint32(W))
	y = 0
	z = W
	goto h
i:
	if x != 0 {
		l = y
		n = z
		goto a
	}
	X = 0
	Y = w + 1
	q = g + 8
	A = g + 12
	B = g + 48
	C = g + 20
	goto j
l:
	aa = F - 1
	if aa == 0 {
		l = h
		n = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(aO != 1)
	H = aa
	goto m
n:
	if G != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(C)))
		r = aR
		goto o
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = aQ
	k = 1
	goto t
p:
	m.StepsLeft = b - 1
	aT = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, f, i, g)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		I = r
		J = D
		K = E
		L = 0
		goto b
	}
	ac = aT
	goto q
r:
	ad = D
	goto s
u:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	s = base.B2i32(k == aY)
	goto v
w:
	ae = aZ
	goto x
y:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	ag = k
I:
	t = ag
	goto z
H:
	m.StepsLeft = b - 1
	a1 = Fn8907(m, f, i, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	a2 = m.G1
	if a2 == af {
		I = j
		J = k
		K = s
		L = af
		goto b
	}
	ag = a1
	goto I
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	u = a4
	goto B
C:
	m.StepsLeft = b - 1
	a6 = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, j, 4, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		I = j
		J = t
		K = u
		L = 2
		goto b
	}
	ah = a6
	goto D
E:
	if ah == 0 {
		l = h
		n = f
		goto a
	}
	if 55 < uint32(j) {
		l = h
		n = f
		goto a
	}
	ai = base.B2i32(uint32(h) <= uint32(int32(uint32(-2147483601-j)>>3)))
	if ai == 0 {
		goto J
	}
	aj = h<<3 + j - 48
	v = t + f
	a9 = base.B2i32(uint32(v) < uint32(i))
	if uint32(v) < uint32(i) {
		Z = a9
		D = t
		E = ai
		h = aj
		f = v
		F = H
		goto k
	}
	ak = aj
	al = v
	goto F
J:
	m.StepsLeft = b
	return -1
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.StepsLeft = b
	return l
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var j, k, c, r, N, O, P, Q, z, aM, aN, aO, aP, aQ, aR, aS int32
	var A, aT, aU, e, o, aV, aW, s, aX, t, aY, R, u, aZ, B, l int32
	var S, T, U, V, C, W, X, Y, D, Z, aa, a0, p, ab, a1, a2 int32
	var v, w, a3, ac, a4, a5, n, a6, E, a7, ad, x, a8, ae, a9, af int32
	var ba, y, bb, ag, ah, F, bc, ai, d, aj, bd, G, be, ak, H, bf int32
	var bg, bh, bi, bj, al, am, an, bk, ao, ap, I, J, g, bl, aq, ar int32
	var K, L, bm, as, bn, at, au, av, aw, bo, bp, bq, br, bs, bt, h int32
	var bu, bv, bw int32
	var q, ax int64
	i = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	j = l0
	k = l1
	c = l2
	r = l3
	N = i
	O = i
	P = i
	Q = i
	z = i
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	A = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = N
	o = P
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = O
	w = Q
o:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(A == ac) != 0 {
		goto p
	}
	n = v
q:
	a6 = m.G1
	if a6 != 0 {
		goto r
	}
	E = base.B2i32(0 <= n)
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	x = c
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
	y = n
w:
	bb = m.G1
	if bb|y == 0 {
		al = x
		am = r
		an = y
		goto x
	}
	ag = x
	ah = r
	F = y
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	al = ag
	am = ah
	an = F
x:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	aq = an
	ar = o
B:
	K = aq
	L = ar
d:
	bm = m.G1
	if bm == 0 {
		goto C
	}
D:
	as = K
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aD
	k = aL
	c = aE
	r = aF
	N = aG
	O = aH
	P = aI
	Q = aJ
	z = aK
	goto i
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aw
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = av
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = aS
	goto k
l:
	m.StepsLeft = b - 1
	aU = Fn12690(m, 44)
	a = m.M
	b = m.StepsLeft
	e = aU
	o = 0
	goto m
n:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = q
	*(*int64)(unsafe.Add(a, uint32(e+12))) = q
	*(*int64)(unsafe.Add(a, uint32(e+20))) = q
	*(*int64)(unsafe.Add(a, uint32(e+28))) = q
	*(*int64)(unsafe.Add(a, uint32(e+36))) = q
	if c&3 == 0 {
		l = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		goto H
	}
	s = c + 1
	if s&3 == 0 {
		l = s
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		p = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		l = t
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		p = t
		goto c
	}
	R = 3
	u = c + R
	if u&R == 0 {
		l = u
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		p = u
		goto c
	}
	B = c + 4
	if B&3 != 0 {
		p = B
		goto c
	}
	l = B
b:
	S = l - 5
	T = l - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	C = T + U
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = C
		goto I
	}
	Y = V
	D = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a0 != 0 {
		Y = aa
		D = D + Z
		goto J
	}
	p = aa
c:
	ab = p - c
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	v = a2
	w = ab + c
	goto o
G:
	K = -5
	L = o
	goto d
H:
	ab = 0
	goto K
p:
	m.StepsLeft = b - 1
	a4 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 27889888, c, w)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		at = c
		au = v
		av = z
		aw = 0
		goto e
	}
	n = a4
	goto q
r:
	E = z
	goto s
t:
	if E != 0 {
		x = 0
		goto u
	}
	ad = k + 44
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(k+40))) = c
	ag = c
	ah = ad
	F = n
	goto y
v:
	ae = 0
	m.StepsLeft = b - 1
	a9 = Fn9020(m, e, n, ae, ae, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		at = x
		au = n
		av = E
		aw = af
		goto e
	}
	y = a9
	goto w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai == 0 {
		goto f
	}
	d = ai
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(aj-8) {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn8985(m, be)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12692(m, d)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		d = ak
		goto L
	}
f:
	K = F
	L = o
	goto d
a:
	m.StepsLeft = b - 1
	Fn12692(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bj)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12692(m, bi)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8985(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8985(m, bg)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	H = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if H == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn12692(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12692(m, H)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	switch aj {
	case 0:
	case 1:
		goto R
	default:
		goto a
	case 4:
		goto O
	case 5:
		goto Q
	case 6:
		goto P
	case 7:
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bd == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto a
	}
	if G == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12692(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	ao = -1
	switch am - 42 {
	case 0:
		I = al
		J = ao
	case 1:
		goto S
	default:
		as = -11
		goto E
	case 8:
		goto T
	}
g:
	m.StepsLeft = b - 1
	g = Fn12690(m, 44)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 5
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = ax
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+12))) = I
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ax
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bl
	aq = 0
	ar = g
	goto B
T:
	ap = 2
	I = ap
	J = ap
	goto g
S:
	I = 1
	J = ao
	goto g
U:
	m.StepsLeft = b
	return -5
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	goto D
F:
	m.StepsLeft = b
	return as
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ca, cb, cc, cd, ce, f, cf, cg, ch, ci, cj, ck, cl, c, g int32
	var e, a4, ao, a5, a6, cm, cn, co, cp, cq, cr, cs, h, ct, cu, ap int32
	var O, A, p, cv, cw, P, cx, Q, cy, a7, R, cz, aq, q, a8, a9 int32
	var ba, bb, ar, bc, bd, be, as, bf, bg, cA, B, at, au, av, cB, i int32
	var cC, bh, cD, aw, bi, S, ax, T, cE, bj, r, cF, cG, cH, cI, cJ int32
	var j, cK, cL, cM, cN, cO, cP, cQ, ay, C, az, bk, bl, U, V, cR int32
	var cS, cT, cU, cV, cW, cX, W, cY, cZ, bm, X, Y, c0, c1, Z, c2 int32
	var bn, bo, c3, c4, D, c5, bp, aa, c6, bq, c7, br, c8, k, c9, bs int32
	var da, bt, aA, aB, db, dc, dd, aC, de, aD, aE, aF, aG, aH, df, dg int32
	var dh, di, dj, dk, l, dl, dm, dn, bu, do, bv, n, d, bw, dp, ab int32
	var bx, dq, aI, s, dr, ac, ds, dt, du, dv, dw, E, dx, dy, dz, dA int32
	var dB, ad, ae, F, by, bz, dC, dD, dE, dF, dG, dH, dI, aJ, dJ, dK int32
	var aK, bA, aL, aM, dL, bB, bC, dM, dN, G, dO, aN, dP, dQ, bD, dR int32
	var dS, dT, bE, bF, bG, bH, dU, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var bI, bJ, d3, I, d4, d5, d6, d7, d8, d9, bK, ea, eb, af, aO, ec int32
	var ed, ee, ef, eg, eh, ei, ej, bL, ek, el, bM, em, en, eo, ep, eq int32
	var er, es, bN, et, eu, ev, bO, ew, ag, ex, bP, ey, ez, eA, eB, eC int32
	var aP, eD, eE, eF, ah, aQ, bQ, eG, eH, eI, eJ, eK, eL, eM, bR, eN int32
	var eO, aR, eP, bS, eQ, eR, bT, eS, eT, eU, eV, eW, eX, eY, aS, eZ int32
	var e0, e1, bU, e2, aT, e3, aU, e4, aV, bV, e5, bW, e6, ai, aj, ak int32
	var aW, aX, e7, al, e8, e9, fa, fb, fc, J, fd, fe, ff, fg, fh, am int32
	var an, K, bX, bY, fi, fj, fk, fl, fm, fn, fo, aY, fp, fq, aZ, bZ int32
	var a0, a1, fr, b0, b1, fs, ft, L, fu, a2, fv, fw, b2, fx, fy, fz int32
	var b3, b4, b5, b6, fA, fB, fC, fD, fE, fF, N, fG, fH, fI, b7, fJ int32
	var a3, fK, fL, fM, b8, b9, fN, t, u, v, w, x, y, fO, fP, fQ int32
	var fR, fS, fT, o, fU, fV, fW int32
	z = 0
	ca = m.G1
	if ca == 2 {
		goto p
	}
	c = l0
	g = l1
	e = l2
	a4 = z
	ao = z
	a5 = z
	a6 = z
q:
	cm = m.G1
	if cm == 2 {
		goto r
	}
	h = z
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	O = a4
	A = a5
	p = a6
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	au = O
	av = ao
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	S = au
	ax = av
	T = A
y:
	cE = m.G1
	bj = 0
	if base.B2i32(cE == bj)|base.B2i32(h == bj) != 0 {
		goto z
	}
	bv = ax
A:
	n = S
	d = bv
	bw = T
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	aI = c
	s = bw
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	I = aI
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	ag = g
H:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aT = n
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
	ai = I
	aj = ag
	ak = aT
	aW = d
	aX = s
L:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	a3 = ai
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	b8 = ak
P:
	b9 = b8
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 28
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cf
	g = cl
	e = cg
	a4 = ch
	ao = ci
	a5 = cj
	a6 = ck
	goto q
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = y
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 28
	m.StepsLeft = b
	return 0
r:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto s
t:
	cu = m.G0
	ap = cu - 16
	m.G0 = ap
	O = base.B2i32(e <= 0)
	A = ap
	p = ap
	goto u
v:
	if O != 0 {
		ai = c
		aj = g
		ak = O
		aW = ao
		aX = A
		goto L
	}
	if c&3 == 0 {
		q = c
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cw == 0 {
		goto S
	}
	P = c + 1
	if P&3 == 0 {
		q = P
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx == 0 {
		B = P
		goto c
	}
	Q = c + 2
	if Q&3 == 0 {
		q = Q
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy == 0 {
		B = Q
		goto c
	}
	a7 = 3
	R = c + a7
	if R&a7 == 0 {
		q = R
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cz == 0 {
		B = R
		goto c
	}
	aq = c + 4
	if aq&3 != 0 {
		B = aq
		goto c
	}
	q = aq
b:
	a8 = q - 5
	a9 = q - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 4
	bb = a8 + ba
	ar = a9 + ba
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	bd = -2139062144
	if (16843008-bc|bc)&bd == bd {
		a8 = bb
		a9 = ar
		goto T
	}
	be = bb
	as = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 1
	bg = be + bf
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cA != 0 {
		be = bg
		as = as + bf
		goto U
	}
	B = bg
c:
	at = B - c
V:
	au = at
	av = base.B2i32(at == 0)
	goto w
S:
	at = 0
	goto V
x:
	if av == 0 {
		goto W
	}
X:
	aw = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	bi = A - (aw+15)&-16
	m.G0 = bi
	n = aw
	d = bi
	bw = A
	goto B
Z:
	S = i
	ax = cD
	T = p + 12
	goto y
aa:
	cD = base.B2i32(1023 < uint32(i))
	if 1023 < uint32(i) {
		goto Z
	}
	aw = i
	goto Y
W:
	i = au
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+(c-1)))))
	if cC != 48 {
		goto aa
	}
	bh = i - 1
	if bh != 0 {
		i = bh
		goto ab
	}
	goto X
z:
	r = 0
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	ay = T
	C = S
	az = r
	bk = r
	bl = r
	U = r
	V = r
ad:
	cR = m.G1
	if cR == 2 {
		goto ae
	}
	W = r
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	X = bk
	Y = bl
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	Z = ay
aj:
	c2 = m.G1
	bn = 0
	if base.B2i32(c2 == bn)|base.B2i32(W == bn) != 0 {
		goto ak
	}
al:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	D = Z
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	aa = X
ap:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	k = aa
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	aA = U
	aB = V
at:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(W == 2) != 0 {
		goto au
	}
	aC = D
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		t = c
		u = g
		v = S
		w = ax
		x = T
		y = 0
		goto a
	}
	bv = bu
	goto A
ac:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 28
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = cK
	C = cQ
	az = cL
	bk = cM
	bl = cN
	U = cO
	V = cP
	goto ad
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aH
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	bu = 0
	goto e
ae:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	W = cX
	goto af
ag:
	cZ = m.G0
	bm = cZ - 16
	m.G0 = bm
	X = base.B2i32(0 <= C)
	Y = bm
	goto ah
ai:
	if X != 0 {
		D = ay
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[28]))
	Z = c1
	goto aj
ak:
	bo = 0
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25356664, bo)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aD = Z
		aE = X
		aF = U
		aG = V
		aH = bo
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	bp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bp
	aa = bp
	goto ap
aq:
	bq = 0
	m.StepsLeft = b - 1
	c7 = Fn5598(m, aa, bq, 32794, 1610612736, bq, 16)
	a = m.M
	b = m.StepsLeft
	br = 1
	c8 = m.G1
	if c8 == br {
		aD = D
		aE = aa
		aF = U
		aG = V
		aH = br
		goto d
	}
	k = c7
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5608(m, k)
	a = m.M
	b = m.StepsLeft
	bs = k + 12
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(da)
	bt = k + 4
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	aA = bs
	aB = bt
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn5775(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aD = D
		aE = k
		aF = aA
		aG = aB
		aH = 2
		goto d
	}
	aC = dc
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = C
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
	m.G0 = Y + 16
	bu = aC
	goto e
C:
	if e != 0 {
		goto ax
	}
ay:
	ab = n + (e ^ -1)
	if ab == 0 {
		goto f
	}
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, e+d, c+e+1, ab)
f:
	bx = n + d - 1
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dq)
	aI = bx
	s = ab
	goto D
ax:
	base.MemoryCopy(m, d, c, e)
	goto ay
E:
	ac = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	ad = d
	ae = g
	F = ac
	by = ac
	bz = ac
aA:
	dC = m.G1
	if dC == 2 {
		goto aB
	}
	aJ = ac
aC:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	aL = by
	aM = bz
aE:
	dL = m.G1
	bB = 0
	if base.B2i32(dL == bB)|base.B2i32(aJ == bB) != 0 {
		goto aF
	}
	G = ae
aG:
	dO = m.G1
	if dO != 0 {
		goto aH
	}
	aN = base.B2i32(F == 0)
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aJ == 1) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
g:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bJ = 1
	d3 = m.G1
	if d3 == bJ {
		t = aI
		u = g
		v = n
		w = d
		x = s
		y = bJ
		goto a
	}
	I = bI
	goto F
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dx
	ae = dB
	F = dy
	by = dz
	bz = dA
	goto aA
i:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bH
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aM
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bI = 0
	goto h
aB:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aJ = dI
	goto aC
aD:
	dK = m.G0
	aK = dK - 16
	m.G0 = aK
	if F != 0 {
		goto aP
	}
	bA = aK + 12
aQ:
	aL = aK
	aM = bA
	goto aE
aP:
	bA = 0
	goto aQ
aF:
	bC = 0
	m.StepsLeft = b - 1
	dM = Fn4208(m, ad, -1, aM, bC, ae, 7)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bF = ae
		bG = F
		bH = bC
		goto i
	}
	G = dM
	goto aG
aH:
	aN = F
	goto aI
aJ:
	if aN != 0 {
		goto g
	}
	if G != 2 {
		goto g
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5103(m, ad, 25364580)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dR = m.G1
	if dR == bD {
		bF = G
		bG = aN
		bH = bD
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = aL + 16
	if G == 2 {
		goto aR
	}
	bE = G
aS:
	bI = bE
	goto h
aR:
	bE = 1
	goto aS
G:
	d5 = m.G1
	if d5 == 2 {
		goto aT
	}
	af = 10
	aO = s
aU:
	ec = m.G1
	ed = m.G1
	if ed == 2 {
		goto aV
	}
	bL = 0
aW:
	if base.B2i32(ec == 0)|base.B2i32(bL == 0) != 0 {
		goto aX
	}
	bM = af
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ew = m.G1
	if ew == 1 {
		t = I
		u = g
		v = n
		w = d
		x = s
		y = 2
		goto a
	}
	ag = bO
	goto H
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bK)))
	eb = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	af = ea
	aO = eb
	goto aU
a0:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = af
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aO
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	bO = 0
	goto j
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bL = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn7415(m, af, aO)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a0
	}
	bM = ek
	goto aY
aZ:
	bO = bM
	goto j
I:
	bP = 0
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	ah = I
	aQ = ag
	bQ = bP
a2:
	eG = m.G1
	if eG == 2 {
		goto a3
	}
	bR = bP
a4:
	eN = m.G1
	if eN == 0 {
		goto a5
	}
	aR = bQ
a6:
	eP = m.G1
	bS = 0
	if base.B2i32(eP == bS)|base.B2i32(bR == bS) != 0 {
		goto a7
	}
	bT = ah
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		t = I
		u = ag
		v = n
		w = d
		x = s
		y = 3
		goto a
	}
	aT = bU
	goto J
a1:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ah = eD
	aQ = eE
	bQ = eF
	goto a2
ba:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ah
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	bU = 0
	goto k
a3:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bR = eM
	goto a4
a5:
	eO = *(*int32)(unsafe.Add(a, _consts[62]))
	aR = eO
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn8617(m, aR, ah, aQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto ba
	}
	bT = eQ
	goto a8
a9:
	bU = bT
	goto k
K:
	aU = p + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV
	if aV == bV {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	bW = aV + 4
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, e6, e5)
	a = m.M
	b = m.StepsLeft
l:
	b9 = aT
	goto Q
M:
	al = 0
	e8 = m.G1
	if e8 == 2 {
		goto bb
	}
	am = ai
	an = aj
	K = al
	bX = al
	bY = al
bc:
	fi = m.G1
	if fi == 2 {
		goto bd
	}
	aY = al
be:
	fp = m.G1
	if fp == 0 {
		goto bf
	}
	a0 = bX
	a1 = bY
bg:
	fr = m.G1
	b0 = 0
	if base.B2i32(fr == b0)|base.B2i32(aY == b0) != 0 {
		goto bh
	}
	L = an
bi:
	fu = m.G1
	if fu != 0 {
		goto bj
	}
	a2 = base.B2i32(K == 0)
bk:
	fv = m.G1
	if fv == 0 {
		goto bl
	}
bm:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aY == 1) != 0 {
		goto bn
	}
bo:
	fy = m.G1
	if fy == 0 {
		goto bp
	}
m:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		t = ai
		u = aj
		v = ak
		w = aW
		x = aX
		y = 4
		goto a
	}
	a3 = b7
	goto N
bb:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 20
	fc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(J)))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = fd
	an = fh
	K = fe
	bX = ff
	bY = fg
	goto bc
o:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = b6
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a1
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	b7 = 0
	goto n
bd:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aY = fo
	goto be
bf:
	fq = m.G0
	aZ = fq - 16
	m.G0 = aZ
	if K != 0 {
		goto br
	}
	bZ = aZ + 12
bs:
	a0 = aZ
	a1 = bZ
	goto bg
br:
	bZ = 0
	goto bs
bh:
	b1 = 0
	m.StepsLeft = b - 1
	fs = Fn4208(m, am, -1, a1, b1, an, 7)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		b4 = an
		b5 = K
		b6 = b1
		goto o
	}
	L = fs
	goto bi
bj:
	a2 = K
	goto bk
bl:
	if a2 != 0 {
		goto m
	}
	if L != 2 {
		goto m
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5103(m, am, 25364580)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fx = m.G1
	if fx == b2 {
		b4 = L
		b5 = a2
		b6 = b2
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = a0 + 16
	if L == 2 {
		goto bt
	}
	b3 = L
bu:
	b7 = b3
	goto n
bt:
	b3 = 1
	goto bu
O:
	m.StepsLeft = b - 1
	fL = Fn8657(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		t = a3
		u = aj
		v = ak
		w = aW
		x = aX
		y = 5
		goto a
	}
	b8 = fL
	goto P
R:
	m.G0 = p + 16
	m.StepsLeft = b
	return b9
}
func Fn9787(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, d, ac int32
	var o, p, ad, j, k, aO, aP, aQ, aR, aS, aT, aU, l, aV, ae, af int32
	var ag, q, aW, O, aX, aY, ah, D, aZ, P, ai, a0, a1, Q, aj, a2 int32
	var a3, R, ak, a4, a5, al, E, a6, S, T, g, U, n, a7, am, a8 int32
	var a9, r, ba, an, bb, bc, ao, bd, h, be, ap, s, F, t, bf, bg int32
	var bh, G, bi, bj, bk, u, c, aq, ar, V, bl, bm, as, at, H, I int32
	var bn, au, bo, bp, bq, av, J, br, aw, ax, bs, bt, W, ay, bu, v int32
	var K, L, X, Y, bv, bw, bx, N, by, bz, bA, az, aA, bB, bC, Z int32
	var aB, aa, ab, bD, bE, w, x, y, z, A, B, C, bF, bG, bH, bI int32
	var bJ, bK, i, bL, bM, bN int32
	e = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	d = l0
	ac = e
	o = e
	p = e
	ad = e
	j = e
	k = e
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	l = e
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	g = d
	U = ac
	n = ad
n:
	a7 = m.G1
	am = 0
	if base.B2i32(a7 == am)|base.B2i32(l == am) != 0 {
		goto o
	}
	r = U
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	c = g
	aq = r
	ar = o
	V = p
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	H = aq
	I = ar
v:
	bn = m.G1
	if H != 0 {
		goto w
	}
	au = 1
x:
	if au != 0 {
		goto y
	}
	J = I
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	v = H
	K = J
	L = V
	X = j
	Y = k
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
	N = K
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	aB = c
F:
	aa = aB
	ab = N
c:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aH
	ac = aN
	o = aM
	p = aI
	ad = aJ
	j = aK
	k = aL
	goto j
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto l
m:
	ae = m.G0
	af = 16
	ag = ae - af
	m.G0 = ag
	q = 0
	aW = m.G0
	O = aW - af
	if d == q {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 20 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	T = aY
d:
	g = T
	U = ae
	n = ag
	goto n
b:
	if 44799 < uint32(d) {
		goto H
	}
	ah = 8
I:
	D = int32(uint32(d) >> (uint(ah) % 32))
	if D == 0 {
		S = q
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(aZ) <= uint32(D) {
		S = q
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	ai = P + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if a0&1 == 0 {
		goto J
	}
	Q = ai
K:
	aj = int32(uint32(D) >> 9)
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(a2) <= uint32(aj) {
		E = q
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = *(*int32)(unsafe.Add(a, uint32(a3+aj<<2)))
	if R == 0 {
		E = q
		goto f
	}
	ak = R + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if a4&1 == 0 {
		goto L
	}
	al = ak
M:
	E = al + D&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = O + 12
	if E == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	S = a6
e:
	T = S
	goto d
H:
	ah = 12
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	Q = a1
	goto K
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a5
	goto M
N:
	T = 0
	goto d
o:
	m.StepsLeft = b - 1
	a8 = Fn9655(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = g
		x = U
		y = o
		z = p
		A = j
		B = k
		C = 0
		goto a
	}
	r = a8
	goto p
q:
	an = ba
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
	h = r
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	s = g
	F = o
	t = p
R:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	G = F
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	c = s
	aq = h
	ar = G
	V = t
	goto t
O:
	m.StepsLeft = b - 1
	bc = Fn9641(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		w = g
		x = r
		y = o
		z = p
		A = j
		B = k
		C = ao
		goto a
	}
	h = bc
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h+12)))
	s = h + 16
	F = ap + 1
	t = ap
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn9476(m, h, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		w = s
		x = h
		y = F
		z = t
		A = j
		B = k
		C = 2
		goto a
	}
	G = bg
	goto T
U:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bj&32 != 0 {
		goto V
	}
	u = s
W:
	if t == 0 {
		aa = u
		ab = G
		goto c
	}
	base.MemoryCopy(m, u+1, u, t)
	aa = u
	ab = G
	goto c
V:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	u = bk
	goto W
u:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	H = base.B2i32(at != as)
	I = at
	goto v
w:
	au = bn
	goto x
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
	av = I
Y:
	J = av
	goto z
X:
	m.StepsLeft = b - 1
	bp = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		w = c
		x = H
		y = I
		z = V
		A = j
		B = k
		C = 3
		goto a
	}
	av = bp
	goto Y
A:
	aw = 0
	if J < aw {
		W = aw
		goto g
	}
	ax = J & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[53]))
	if bs <= ax {
		W = 0
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[54])))
	W = bt
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	v = ay
	K = W
	L = c + 16
	X = bu
	Y = ay + 1
	goto B
C:
	m.StepsLeft = b - 1
	bw = Fn9473(m, X, 0, Y, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		w = c
		x = v
		y = K
		z = L
		A = X
		B = Y
		C = 4
		goto a
	}
	N = bw
	goto D
E:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz&32 != 0 {
		goto Z
	}
	az = L
aa:
	aA = N + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bB&32 != 0 {
		goto ab
	}
	Z = aA
ac:
	if v == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	base.MemoryCopy(m, Z+1, az, v)
h:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	aB = Z
	goto F
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	az = bA
	goto aa
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	Z = bC
	goto ac
G:
	bE = 58
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bE)
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
}
func Fn9811(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ai, aj, ak, al, am, p, an, ao, ap, aq, w, B, O, f, ar int32
	var as, at, au, av, aw, ax, e, ay, az, P, q, aA, Q, aB, aC, c int32
	var aD, n, aE, x, aF, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, aP int32
	var aQ, aR, aS, aT, R, aU, S, aV, C, aW, T, U, aX, aY, aZ, a0 int32
	var a1, a2, a3, V, a4, a5, a6, a7, a8, D, W, a9, r, ba, X, bb int32
	var bc, bd, y, be, bf, bg, s, bh, bi, bj, o, bk, bl, bm, t, bn int32
	var Y, bo, bp, Z, aa, ab, bq, E, F, G, br, bs, z, bt, bu, bv int32
	var ac, H, I, bw, bx, A, by, bz, bA, ad, ae, af, bB, bC, J, bD int32
	var bE, bF, g, h, i, j, bG, bH, bI, bJ, bK, bL, u, bM, bN, bO int32
	var bP, d, bQ, ag, K, L, N, ah, k int64
	v = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	w = l0
	B = v
	O = v
	d = 0
	f = v
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	e = v
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	q = O
i:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(e == Q) != 0 {
		goto j
	}
	c = w
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	n = base.B2i32(c&1 == 0)
m:
	aE = m.G1
	if n|aE == 0 {
		goto n
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	r = n
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	X = 1
r:
	if X == 0 {
		ac = c
		H = r
		N = d
		I = f
		goto s
	}
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	y = r
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	s = y
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	o = f
y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
	t = s
A:
	bn = m.G1
	Y = 0
	if base.B2i32(bn == Y)&base.B2i32(Y < t) != 0 {
		ad = c
		ae = t
		ah = d
		af = o
		goto B
	}
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
	ag = d
D:
	Z = c
	aa = t
	ab = o
	K = ag
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	E = Z
	F = aa
	L = K
	G = ab
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	z = E
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 7) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	ac = z
	H = F
	N = L
	I = G
s:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	A = ac
N:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 8) != 0 {
		goto O
	}
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	ad = A
	ae = H
	ah = N
	af = I
B:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	J = ad
S:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 9) != 0 {
		goto T
	}
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = an
	B = aq
	O = ao
	d = bP
	f = ap
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = j
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = ax
	goto g
h:
	az = m.G0
	P = az - 16
	m.G0 = P
	q = P
	goto i
j:
	m.StepsLeft = b - 1
	aB = Fn7627(m, w)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		g = w
		h = B
		k = d
		i = f
		j = 0
		goto a
	}
	c = aB
	goto k
l:
	n = B
	goto m
n:
	x = c >> 1
	if x < 0 {
		E = x
		F = n
		L = d
		G = f
		goto G
	}
	Z = x
	aa = n
	ab = f
	K = base.I64_extend_i32_u(x)
	goto E
o:
	aG = m.G1
	if aG == 2 {
		goto W
	}
	l = c
X:
	aN = m.G1
	if aN == 2 {
		goto Y
	}
	R = 0
Z:
	aU = m.G1
	if aU == 0 {
		goto aa
	}
	C = l
ab:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(R == T) != 0 {
		goto ac
	}
ad:
	aY = m.G1
	if aY == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 1
	a9 = m.G1
	if a9 == W {
		g = c
		h = n
		k = d
		i = f
		j = W
		goto a
	}
	r = D
	goto p
W:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	l = aM
	goto X
af:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = U
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + V
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + V
	D = 0
	goto b
Y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = aT
	goto Z
aa:
	if l&1 != 0 {
		goto ag
	}
	if l == 0 {
		goto c
	}
	if l&2 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S&31 != 10 {
		goto c
	}
	D = base.B2i32(S&8192 == 0)
	goto b
ag:
	D = int32(uint32(l) >> 31)
	goto b
c:
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aV
	goto ab
ac:
	U = 0
	m.StepsLeft = b - 1
	Fn5036(m, C, 25218600, U)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto af
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = ba
	goto r
t:
	m.StepsLeft = b - 1
	bc = Fn4217(m, -1)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = c
		h = r
		k = d
		i = f
		j = 2
		goto a
	}
	y = bc
	goto u
v:
	m.StepsLeft = b - 1
	bf = Fn7462(m, c, y)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = c
		h = y
		k = d
		i = f
		j = 3
		goto a
	}
	s = bf
	goto w
x:
	m.StepsLeft = b - 1
	bi = Fn4217(m, -1)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = c
		h = s
		k = d
		i = f
		j = 4
		goto a
	}
	o = bi
	goto y
z:
	m.StepsLeft = b - 1
	bl = Fn4189(m, s, c, o)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = c
		h = s
		k = d
		i = o
		j = 5
		goto a
	}
	t = bl
	goto A
C:
	m.StepsLeft = b - 1
	bQ = Fn7436(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = c
		h = t
		k = d
		i = o
		j = 6
		goto a
	}
	ag = bQ
	goto D
F:
	m.G0 = q + 16
	m.StepsLeft = b
	return K
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	bs = *(*int32)(unsafe.Add(a, _consts[28]))
	z = bs
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, z, 25284236, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = z
		h = F
		k = L
		i = G
		j = 7
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bx = *(*int32)(unsafe.Add(a, _consts[28]))
	A = bx
	goto N
O:
	m.StepsLeft = b - 1
	Fn5036(m, A, 25245953, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = A
		h = H
		k = N
		i = I
		j = 8
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bC
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25274273, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = J
		h = ae
		k = ah
		i = af
		j = 9
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bh, bi, bj, bk, bl, g, bm, bn, bo, bp, bq, br, bs, c, e int32
	var E, aj, ak, aD, h, bt, k, bu, bv, bw, bx, by, bz, bA, l, bB int32
	var aE, F, bC, bD, bE, bF, bG, G, bH, bI, bJ, bK, f, n, s, aF int32
	var bL, bM, bN, bO, bP, bQ, bR, al, bS, o, bT, bU, aG, aH, aI, H int32
	var I, bV, am, aJ, bW, aK, bX, bY, bZ, aL, b0, aM, J, K, b1, b2 int32
	var an, b3, aN, b4, b5, aO, aP, aQ, aR, b6, b7, b8, b9, ca, cb, L int32
	var cc, cd, ce, aS, cf, d, cg, aT, p, N, ch, q, ci, aU, ao, aV int32
	var cj, ck, cl, O, P, Q, R, t, i, cm, cn, aW, co, S, cp, aX int32
	var aY, aZ, T, U, a0, u, a1, cq, V, ap, cr, cs, a2, ct, W, X int32
	var Y, Z, cu, cv, cw, aa, cx, a3, a4, ab, ac, ad, ae, af, v, ag int32
	var cy, ah, aq, ar, as, at, au, av, cz, a5, cA, cB, cC, cD, cE, aw int32
	var cF, cG, cH, ai, ax, ay, cI, cJ, cK, cL, cM, cN, cO, az, cP, a6 int32
	var cQ, cR, aA, cS, a7, cT, cU, a8, a9, cV, cW, cX, cY, cZ, c0, aB int32
	var c1, c2, c3, c4, c5, ba, bb, bc, bd, be, bf, bg, c6, c7, aC, c8 int32
	var c9, da, w, x, y, z, A, B, C, D, db, dc, dd, de, df, dg int32
	var j, dh, di, dj int32
	r = 0
	bh = m.G1
	if bh == 2 {
		goto g
	}
	c = l0
	e = l1
	E = l2
	aj = r
	ak = r
	aD = r
	h = r
h:
	bt = m.G1
	if bt != 0 {
		goto i
	}
	k = 0
j:
	bu = m.G1
	if bu == 2 {
		goto k
	}
	l = r
l:
	bB = m.G1
	aE = 0
	if base.B2i32(bB == aE)|base.B2i32(l == aE) != 0 {
		goto m
	}
	d = ak
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	p = E
	N = aj
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	O = c
	P = e
	Q = p
	R = N
	t = k
	i = h
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	S = P
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	aY = S
	aZ = Q
	T = R
v:
	U = O
	a0 = aY
	u = aZ
	a1 = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto x
	}
	W = U
	X = a0
	Y = u
	Z = a1
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	aa = X
A:
	cx = m.G1
	if cx == 0 {
		goto B
	}
	a4 = aa
C:
	ab = W
	ac = a4
	ad = Y
	ae = T
	af = Z
	v = t
	ag = i
b:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	ah = ab
	aq = ac
	ar = ad
	as = ae
	at = af
	au = v
	av = ag
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	ba = ah
	bb = aq
	bc = ar
	bd = as
	be = at
	bf = au
	bg = av
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	aC = ba
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
M:
	da = m.G1
	if da == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	br = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bm
	e = bs
	E = bn
	aj = bo
	ak = bp
	aD = bq
	h = br
	goto h
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = D
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 28
	m.StepsLeft = b
	return 0
i:
	k = aD
	goto j
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	l = bA
	goto l
m:
	F = 0
	bC = m.G1
	if bC == 2 {
		goto O
	}
	f = E
	n = 27870368
	s = F
	aF = F
P:
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	al = F
R:
	bS = m.G1
	if bS != 0 {
		goto S
	}
	o = base.B2i32(f == 0)
T:
	bT = m.G1
	if bT == 0 {
		goto U
	}
	aI = F
	H = s
	I = o
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
X:
	bW = m.G1
	aK = 0
	if base.B2i32(bW == aK)|base.B2i32(al == aK) != 0 {
		goto Y
	}
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	J = H
	K = I
c:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	an = n
ae:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(al == 1) != 0 {
		goto af
	}
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cf = m.G1
	if cf == 1 {
		w = c
		x = e
		y = E
		z = aj
		A = ak
		B = k
		C = h
		D = 0
		goto a
	}
	d = aS
	goto n
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	bI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = bH
	n = bI
	s = bK
	aF = bJ
	goto P
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aR
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aP
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aS = 0
	goto d
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	al = bR
	goto R
S:
	o = aF
	goto T
U:
	if o != 0 {
		J = s
		K = o
		goto c
	}
	if f&3 != 0 {
		J = s
		K = o
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU&31 != 12 {
		J = s
		K = o
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aH = aG & -2
	aI = aH
	H = aG
	I = aH
	goto V
W:
	am = aI
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == am {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if aJ != 0 {
		am = aJ
		goto ai
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5076(m, I, n)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aO = n
		aP = H
		aQ = I
		aR = 0
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aL = f + 20
	if H&1 != 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = b0
ak:
	aS = aM
	goto d
aj:
	aM = aL
	goto ak
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	an = b2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5077(m, f, an)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b4 = m.G1
	if b4 == aN {
		aO = an
		aP = J
		aQ = K
		aR = aN
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aT = *(*int32)(unsafe.Add(a, uint32(d+180)))
	p = aT
	N = base.B2i32(aT == 0)
	goto p
q:
	if N != 0 {
		ab = c
		ac = e
		ad = p
		ae = N
		af = d
		v = k
		ag = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q&8192 != 0 {
		goto al
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aU = ci
am:
	if aU == 0 {
		ab = c
		ac = e
		ad = p
		ae = q
		af = d
		v = k
		ag = h
		goto b
	}
	ao = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		ah = c
		aq = e
		ar = ao
		as = q
		at = d
		au = k
		av = h
		goto E
	}
	aV = 6
	cj = base.B2i32(c == 0)
	if c == 0 {
		ab = cj
		ac = e
		ad = ao
		ae = q
		af = d
		v = aV
		ag = h
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, _consts[63]))
	O = 0
	P = cl
	Q = ao
	R = q
	t = aV
	i = ck
	goto r
al:
	aU = int32(uint32(q)>>15) & 127
	goto am
s:
	m.StepsLeft = b - 1
	cn = Fn7598(m, i, P)
	a = m.M
	b = m.StepsLeft
	aW = 1
	co = m.G1
	if co == aW {
		w = O
		x = P
		y = Q
		z = R
		A = d
		B = t
		C = i
		D = aW
		goto a
	}
	S = cn
	goto t
u:
	aX = base.B2i32(S == 0)
	if S == 0 {
		ba = O
		bb = aX
		bc = Q
		bd = R
		be = d
		bf = t
		bg = i
		goto I
	}
	aY = aX
	aZ = 0
	T = d + 180
	goto v
x:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if ap&8192 == 0 {
		goto an
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(u) {
		goto ao
	}
	a2 = V + 12
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(U+a2)))
	W = U + 4
	X = ct
	Y = u + 1
	Z = ap
	goto y
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(V+20)))
	a2 = cs
	goto ap
an:
	cr = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if u < cr {
		goto aq
	}
	m.StepsLeft = b
	return 0
ao:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	cv = Fn7598(m, X, i)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = W
		x = X
		y = Y
		z = T
		A = Z
		B = t
		C = i
		D = 2
		goto a
	}
	aa = cv
	goto A
B:
	a3 = base.B2i32(aa == 0)
	if aa == 0 {
		U = W
		a0 = a3
		u = Y
		a1 = Z
		goto w
	}
	a4 = a3
	goto C
D:
	m.StepsLeft = b
	return v
F:
	a5 = 0
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	ai = ah
	ax = a5
	ay = 1
as:
	cI = m.G1
	if cI == 2 {
		goto at
	}
	az = a5
au:
	cP = m.G1
	a6 = 0
	if base.B2i32(cP == a6)|base.B2i32(az == a6) != 0 {
		goto av
	}
	aA = ai
aw:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(az == 1) != 0 {
		goto ax
	}
ay:
	cU = m.G1
	if cU == 0 {
		goto az
	}
aA:
	c4 = m.G1
	if c4 == 1 {
		w = ah
		x = aq
		y = ar
		z = as
		A = at
		B = au
		C = av
		D = 3
		goto a
	}
	goto G
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	cG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ai = cF
	ax = cG
	ay = cH
	goto as
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a9
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	goto aA
at:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	az = cO
	goto au
av:
	m.StepsLeft = b - 1
	cQ = Fn10800(m, ai, ax, ay)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a8 = ai
		a9 = 0
		goto f
	}
	aA = cQ
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5210(m, aA)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cT = m.G1
	if cT == a7 {
		a8 = aA
		a9 = a7
		goto f
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = c7
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, aC, 25261390, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		w = aC
		x = bb
		y = bc
		z = bd
		A = be
		B = bf
		C = bg
		D = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10442(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, l, am, an, ao, ap, e, F, G, H, aq int32
	var ar, as, at, au, av, aw, n, ax, ay, I, J, K, L, v, o, w int32
	var h, az, N, aA, O, b, x, aB, P, Q, y, R, p, aC, S, T int32
	var U, q, aD, V, aE, aF, z, aG, f, i, aH, aI, A, aJ, aK, W int32
	var d, r, aL, aM, X, aN, aO, aP, Y, j, aQ, Z, s, aa, ab, ac int32
	var t, B, ad, k, aR, ae, af, ag, aS, aT, C, D, E, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	g = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = l0
	F = g
	G = g
	H = g
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	n = g
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	v = F
	o = G
	w = g
	h = H
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	N = w
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	b = v
	x = o
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = x
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	q = p
s:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(n == V) != 0 {
		goto t
	}
	z = b
u:
	aG = m.G1
	if aG == 0 {
		d = z
		r = q
		goto d
	}
	f = z
	i = q
b:
	aH = m.G1
	if aH == 0 {
		goto v
	}
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	W = f
y:
	d = W
	r = i
d:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto z
	}
	X = base.B2i32(d&1 == 0)
A:
	if aL|X != 0 {
		goto B
	}
	j = d >> 1
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	k = j
E:
	aR = m.G1
	if aR != 0 {
		goto F
	}
	ae = 253952
	if k&ae != ae {
		goto a
	}
	af = (k+512)&7680 | k&-253441
G:
	ag = af
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
a:
	aT = m.G1
	if aT == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = am
	F = ap
	G = an
	H = ao
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto i
j:
	ay = m.G0
	I = 16
	J = ay - I
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(e+I)))
	L = int32(uint32(K)>>9) & 15
	v = K
	o = L
	w = base.B2i32(11 < uint32(L))
	h = J
	goto k
l:
	if w != 0 {
		goto a
	}
	N = int32(1) << (uint(o) % 32) & 2640
	goto m
n:
	if N != 0 {
		k = v
		goto E
	}
	if o != 2 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	b = O
	x = base.B2i32(O&1 == 0)
	goto o
p:
	if x != 0 {
		p = base.B2i32(b == 0)
		goto q
	}
	P = 1
	Q = base.I32_rem_s(b>>(uint(P)%32), int32(400))
	y = Q << (uint(P) % 32)
	if Q < 0 {
		goto L
	}
	R = y
M:
	d = R | 1
	r = y
	goto d
L:
	R = y + 800
	goto M
r:
	if p != 0 {
		f = b
		i = p
		goto b
	}
	S = b & 2
	if S != 0 {
		f = b
		i = S
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		f = b
		i = U
		goto b
	}
	q = U
	goto s
t:
	m.StepsLeft = c - 1
	aE = Fn4261(m, b, 801)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		C = b
		D = q
		E = 0
		goto c
	}
	z = aE
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 801
	goto w
x:
	A = 1
	m.StepsLeft = c - 1
	aJ = Fn10834(m, f, 37, A, h)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == A {
		C = f
		D = i
		E = A
		goto c
	}
	W = aJ
	goto y
z:
	X = r
	goto A
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	Y = d
O:
	j = Y
	goto C
N:
	m.StepsLeft = c - 1
	aO = Fn7407(m, d)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		C = d
		D = r
		E = 2
		goto c
	}
	Y = aO
	goto O
D:
	Z = 0
	if j < Z {
		goto P
	}
	s = j
Q:
	if s&3 == 0 {
		goto R
	}
S:
	t = 28
e:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = int32(uint32(B)>>13) & 31
	if uint32(ad) <= uint32(t) {
		goto a
	}
	ag = (B+512)&7680 | (B&-261633 | (ad-t)<<13)
	goto H
P:
	s = Z - j
	goto Q
R:
	aa = 29
	ab = 100
	ac = base.I32_div_u_s(s, ab)
	if ac*ab != s {
		t = aa
		goto e
	}
	if ac&3 == 0 {
		t = aa
		goto e
	}
	goto S
F:
	af = k
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ag
	goto a
J:
	m.G0 = h + 16
	goto K
}
func Fn10500(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, bv, c, r, aA int32
	var aB, s, aa, bw, bx, by, bz, bA, bB, bC, f, bD, aC, aD, ab, g int32
	var bE, aE, I, bF, bG, bH, bI, bJ, J, bK, bL, bM, bN, h, aF, aG int32
	var aH, bO, bP, bQ, bR, bS, bT, bU, aI, bV, bW, ac, aJ, B, bX, bY int32
	var ad, K, ae, af, bZ, aK, b0, b1, L, b2, aL, b3, b4, ag, b5, b6 int32
	var b7, b8, b9, ca, N, cb, cc, cd, aM, ce, d, cf, t, cg, ch, aN int32
	var aO, ah, O, u, ci, P, ai, aj, cj, aP, ck, cl, Q, cm, aQ, aR int32
	var cn, aS, e, R, co, cp, S, cq, cr, cs, ct, cu, C, cv, cw, cx int32
	var cy, cz, ak, T, aT, al, aU, cA, cB, cC, cD, cE, cF, cG, am, cH int32
	var aV, an, ao, ap, cI, aW, cJ, cK, v, cL, aX, cM, cN, aY, aq, cO int32
	var aZ, cP, cQ, a0, a1, a2, cR, cS, cT, cU, cV, cW, D, cX, cY, cZ int32
	var a3, c0, ar, c1, a4, c2, c3, c4, U, w, x, c5, V, c6, c7, c8 int32
	var c9, da, E, db, dc, dd, de, df, as, W, a5, at, a6, dg, dh, di int32
	var dj, dk, dl, dm, au, dn, a7, av, aw, ax, do, a8, dp, dq, y, dr int32
	var a9, ds, dt, ba, ay, du, bb, dv, dw, bc, bd, be, dx, dy, dz, dA int32
	var dB, dC, F, dD, dE, dF, bf, dG, z, dH, dI, G, dJ, dK, dL, bg int32
	var dM, dN, bh, bi, az, bj, bk, dO, H, X, Y, Z, dP, dQ, dR, i int32
	var j, k, l, n, o, dS, dT, dU, dV, dW, dX, A, dY, dZ, d0 int32
	p = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	c = l0
	r = p
	aA = p
	aB = p
	s = p
	aa = p
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	f = p
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ab = aA
	g = aB
p:
	bE = m.G1
	aE = 0
	if base.B2i32(bE == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	d = aa
r:
	cf = m.G1
	if cf != 0 {
		goto s
	}
	t = base.B2i32(c == 0)
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	ah = r
	O = t
	u = s
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aj = ah
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	Q = aj
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	e = c
	R = O
D:
	co = m.G1
	if co == 0 {
		goto E
	}
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	ar = Q
H:
	c1 = m.G1
	if c1 == 0 {
		bi = e
		az = ar
		bj = R
		bk = u
		goto I
	}
	a4 = ar
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	U = a4
	w = R
	x = u
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	z = U
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	G = e
P:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	bh = G
T:
	bi = bh
	az = z
	bj = w
	bk = x
I:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	H = bi
	X = az
	Y = bj
	Z = bk
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	dR = m.G1
	if dR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bq
	r = bv
	aA = br
	aB = bs
	s = bt
	aa = bu
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = o
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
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
	aC = m.G0
	aD = aC - 32
	m.G0 = aD
	ab = aC
	g = aD
	goto p
q:
	I = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	h = c
	aF = I
	aG = I
	aH = I
Z:
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	aI = I
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	ad = h
	K = aF
	ae = aG
	af = aH
ad:
	bZ = m.G1
	aK = 0
	if base.B2i32(bZ == aK)|base.B2i32(aI == aK) != 0 {
		goto ae
	}
	L = K
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		i = c
		j = r
		k = ab
		l = s
		n = aa
		o = 0
		goto a
	}
	d = aM
	goto r
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	h = bK
	aF = bL
	aG = bN
	aH = bM
	goto Z
ah:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aM = 0
	goto d
aa:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto ab
ac:
	bW = m.G0
	ac = bW - 16
	m.G0 = ac
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	B = h + 4
b:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bY = Fn7578(m, bX)
	a = m.M
	b = m.StepsLeft
	ad = 0
	K = bY
	ae = ac + 15
	af = ac
	goto ad
e:
	switch h {
	case 0:
		B = 28506244
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if h&1 != 0 {
		goto ak
	}
	aJ = 28507740
al:
	B = aJ
	goto b
aj:
	B = 28506240
	goto b
ai:
	B = 28506236
	goto b
ak:
	aJ = 28506172
	goto al
ae:
	m.StepsLeft = b - 1
	b0 = Fn10559(m, K, ae, 4920)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	L = b0
	goto af
ag:
	if L == 2 {
		ag = ad
		goto f
	}
	aL = L + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if b3&32 == 0 {
		ag = aL
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = b4
f:
	m.G0 = af + 16
	aM = ag
	goto d
s:
	t = ab
	goto t
u:
	if t != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	if c&3 != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch&31 != 12 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aO = aN & -2
	ah = aO
	O = aO
	u = aN
	goto v
w:
	P = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27868992 {
		Q = P
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ai != 0 {
		P = ai
		goto am
	}
	aj = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn5076(m, O, 27868992)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ck = m.G1
	if ck == aP {
		i = c
		j = aj
		k = O
		l = u
		n = d
		o = aP
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = c + 20
	aR = u & 1
	if aR != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = cn
ao:
	e = aS
	R = aR
	goto D
an:
	aS = aQ
	goto ao
E:
	if e != 0 {
		a4 = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto F
G:
	S = 0
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	ak = 25331341
	T = g
	aT = S
	al = S
	aU = S
aq:
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	am = S
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	ao = aT
	ap = aU
au:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(am == aW) != 0 {
		goto av
	}
	v = ao
aw:
	cL = m.G1
	if cL == 0 {
		goto ax
	}
	aq = al
ay:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(am == 1) != 0 {
		goto az
	}
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c0 = m.G1
	if c0 == 1 {
		i = e
		j = Q
		k = R
		l = u
		n = d
		o = 2
		goto a
	}
	ar = a3
	goto H
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ak = cv
	T = cz
	aT = cw
	al = cx
	aU = cy
	goto aq
h:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ap
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	a3 = 0
	goto g
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	am = cG
	goto as
at:
	aV = m.G0
	an = aV - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = T
	ao = aV
	ap = an
	goto au
av:
	m.StepsLeft = b - 1
	cJ = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a0 = ao
		a1 = al
		a2 = 0
		goto h
	}
	v = cJ
	goto aw
ax:
	aX = v + 16
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cM&32 != 0 {
		goto aC
	}
	aY = aX
aD:
	aq = aY
	goto ay
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cN
	goto aD
az:
	m.StepsLeft = b - 1
	Fn9362(m, v, aq, ak, T)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		a0 = v
		a1 = aq
		a2 = aZ
		goto h
	}
	goto aA
aB:
	m.G0 = ap + 16
	a3 = v
	goto g
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	U = g + 16
	w = c4
	x = c3
	goto L
M:
	V = 0
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	as = 25378985
	W = U
	a5 = V
	at = V
	a6 = V
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	au = V
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	aw = a5
	ax = a6
aJ:
	do = m.G1
	a8 = 0
	if base.B2i32(do == a8)|base.B2i32(au == a8) != 0 {
		goto aK
	}
	y = aw
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	ay = at
aN:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		i = e
		j = U
		k = w
		l = x
		n = d
		o = 3
		goto a
	}
	z = bf
	goto N
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = db
	W = df
	a5 = dc
	at = dd
	a6 = de
	goto aF
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = be
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ax
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	bf = 0
	goto i
aG:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	au = dm
	goto aH
aI:
	a7 = m.G0
	av = a7 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W
	aw = a7
	ax = av
	goto aJ
aK:
	m.StepsLeft = b - 1
	dp = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bc = aw
		bd = at
		be = 0
		goto j
	}
	y = dp
	goto aL
aM:
	a9 = y + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ds&32 != 0 {
		goto aR
	}
	ba = a9
aS:
	ay = ba
	goto aN
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dt
	goto aS
aO:
	m.StepsLeft = b - 1
	Fn9362(m, y, ay, as, W)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dv = m.G1
	if dv == bb {
		bc = y
		bd = ay
		be = bb
		goto j
	}
	goto aP
aQ:
	m.G0 = ax + 16
	bf = y
	goto i
O:
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = dI
	goto P
Q:
	m.StepsLeft = b - 1
	Fn10476(m, w, x, G, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 4
		goto a
	}
	goto R
S:
	bg = 1
	m.StepsLeft = b - 1
	dM = Fn9518(m, z, 25332089, bg)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bg {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 5
		goto a
	}
	bh = dM
	goto T
U:
	m.G0 = g + 32
	m.StepsLeft = b
	return az
V:
	m.StepsLeft = b - 1
	Fn5077(m, H, 25172602)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = X
		k = Y
		l = Z
		n = d
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9383(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11437(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9383(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4347(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10052(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, I, J, K, L, N, h, O, P, Q, R, S, b, d, i, t int32
	var u, T, U, V, W, X, Y, Z, v, aa, ab, r, f, ac, ad, g int32
	var w, ae, x, y, z, af, A, B, ag, s, o, C, j, c, ah, ai int32
	var D, aj, ak, E, p, F, al, q, G, am, H, k, an, ao, ap, aq int32
	var ar, as, at, l, au, av, aw int32
	n = 0
	I = m.G1
	if I == 2 {
		goto g
	}
	b = l0
	d = l1
	i = l2
	t = n
	u = n
h:
	T = m.G1
	if T == 2 {
		goto i
	}
	v = n
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	r = n
	f = u
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	o = i
	C = r
	j = t
	c = f
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(v == D) != 0 {
		goto q
	}
d:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	H = c
s:
	k = H
a:
	an = m.G1
	if an == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = O
	d = P
	i = Q
	t = S
	u = R
	goto h
u:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	r = base.B2i32(ab&31 != 1)
	f = 10
	goto l
m:
	if r != 0 {
		k = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad != g&-1945632769 {
		k = f
		goto a
	}
	w = int32(uint32(g)>>19) & 127
	ae = *(*int32)(unsafe.Add(a, _consts[64]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ae+g&524287*20+17))))
	if uint32(x) < uint32(w) {
		goto v
	}
	y = x
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(y) <= uint32(z) {
		k = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = 524287
	B = af&A | g&2146959360
	if B == A {
		k = f
		goto a
	}
	if g&1610612736 != 0 {
		goto x
	}
	s = b
y:
	*(*int32)(unsafe.Add(a, uint32(s+z<<2+12))) = d
	o = B
	C = base.B2i32(d == 0)
	j = g
	c = s
	goto n
v:
	y = w
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ag
	goto y
o:
	if C != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	goto p
q:
	m.StepsLeft = e - 1
	Fn5606(m, c, d)
	a = m.M
	e = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	goto d
r:
	if o == j {
		goto b
	}
	E = o & 470286335
	if base.B2i32(b == 0)|b&3 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&31 != 26 {
		goto e
	}
	if p&127002 == 53274 {
		goto e
	}
	if j&268435456 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p & -131078
f:
	if b == c {
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 26 {
		goto c
	}
	if q&127002 == 53274 {
		goto c
	}
	if j&268435456 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q & -131078
b:
	H = d
	goto s
e:
	F = b + 8
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al&1677197312 | E
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 131072
	goto f
c:
	G = c + 8
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am&1677197312 | E
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = q | 131072
	goto b
t:
	m.StepsLeft = e
	return k
}
func Fn10819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9383(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11437(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9383(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4347(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10052(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn11034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW, v, y, ak int32
	var al, am, an, aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, ao, Q, a6 int32
	var ap, aq, c, f, d, z, A, a7, ar, a8, R, as, B, g, C, at int32
	var D, E, F, a9, au, e, ba, bb, S, bc, h, p, i, bd, av, be int32
	var T, aw, G, j, U, H, I, V, bf, W, x, bg, bh, ax, ay, X int32
	var az, bi, k, l, n, bj, aA, aB, bk, bl, bm, bn, bo, Y, bp, bq int32
	var br, J, Z, aa, bs, bt, bu, bv, bw, bx, by, ab, bz, aC, bA, bB int32
	var ac, bC, aD, bD, bE, aE, aF, bF, bG, bH, bI, bJ, bK, ad, bL, bM int32
	var bN, bO, bP, q, r, s, bQ, aG, aH, bR, bS, bT, bU, bV, ae, bW int32
	var bX, bY, K, af, ag, bZ, b0, b1, b2, b3, b4, b5, ah, b6, aI, b7 int32
	var b8, ai, b9, aJ, ca, cb, aK, aL, cc, cd, ce, cf, cg, ch, aj, ci int32
	var cj, ck, cl, cm, L, N, O, P, cn, co, cp, cq, cr, cs, t, ct int32
	var cu, cv int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	v = l0
	y = l1
	ak = u
	al = u
	am = u
	an = u
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = u
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	c = y
	f = ak
	d = al
	z = am
	A = an
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	D = c
	E = f
	F = d
m:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(w == au) != 0 {
		goto n
	}
	S = E
o:
	bc = m.G1
	if bc == 0 {
		ay = D
		X = S
		az = F
		goto p
	}
	h = D
	p = S
	i = F
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	H = h
	I = p
	V = i
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	ax = I
u:
	ay = H
	X = ax
	az = V
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	k = ay
	l = X
	n = az
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(w == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	q = k
	r = l
	s = n
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 3) != 0 {
		goto z
	}
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = aR
	y = aW
	ak = aS
	al = aT
	am = aU
	an = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = A
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = a3
	goto i
j:
	a5 = m.G0
	ao = 16
	Q = a5 - ao
	m.G0 = Q
	a6 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(a6+ao)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = y
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	c = base.B2i32(y != 10)
	f = ap
	d = aq & 2147418113
	z = Q
	A = aq
	goto k
l:
	if c != 0 {
		h = c
		p = f
		i = d
		goto q
	}
	if d == 858980353 {
		k = c
		l = f
		n = d
		goto a
	}
	if d == 1145307137 {
		k = c
		l = f
		n = d
		goto a
	}
	if A&2 == 0 {
		goto C
	}
	B = f
	g = d
D:
	if g == 858980353 {
		k = c
		l = B
		n = g
		goto a
	}
	if g == 1145307137 {
		k = c
		l = B
		n = g
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B-4)))
	at = base.B2i32(C == 0)
	if C == 0 {
		k = at
		l = C
		n = g
		goto a
	}
	D = at
	E = C
	F = g
	goto m
C:
	ar = f
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	R = a8 & -4
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if as&2 == 0 {
		ar = R
		goto E
	}
	B = R
	g = as & 2147418113
	goto D
n:
	e = 0
	m.StepsLeft = b - 1
	ba = Fn11032(m, v, E, e, e, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		L = D
		N = E
		O = F
		P = e
		goto c
	}
	S = ba
	goto o
r:
	if i == 858980353 {
		q = h
		r = p
		s = i
		goto b
	}
	if i == 1145307137 {
		q = h
		r = p
		s = i
		goto b
	}
	if A&2 == 0 {
		goto F
	}
	G = p
	j = i
G:
	if j == 858980353 {
		q = h
		r = G
		s = j
		goto b
	}
	if j == 1145307137 {
		q = h
		r = G
		s = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(G-4)))
	if U == 0 {
		q = h
		r = U
		s = j
		goto b
	}
	H = z + 12
	I = U
	V = j
	goto s
F:
	av = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(av-4)))
	T = be & -4
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw&2 == 0 {
		av = T
		goto H
	}
	G = T
	j = aw & 2147418113
	goto G
t:
	W = 1
	x = 0
	m.StepsLeft = b - 1
	bg = Fn11032(m, v, I, W, H, x, x, x, x, x)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == W {
		L = H
		N = I
		O = V
		P = W
		goto c
	}
	ax = bg
	goto u
v:
	m.G0 = z + 16
	m.StepsLeft = b
	return X
w:
	aA = 2
	aB = 0
	bk = m.G1
	if bk == aA {
		goto I
	}
	J = 25235144
	Z = aA
	aa = aB
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ab = aB
L:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(ab == aC) != 0 {
		goto M
	}
	ac = J
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bO = m.G1
	if bO == 1 {
		L = k
		N = l
		O = n
		P = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	J = bp
	Z = bq
	aa = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aF
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto R
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn11132(m, J, Z, aa)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aE = J
		aF = 0
		goto d
	}
	ac = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn5210(m, ac)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		aE = ac
		aF = aD
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aG = 2
	aH = 0
	bR = m.G1
	if bR == aG {
		goto S
	}
	K = 25235144
	af = aG
	ag = aH
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ah = aH
V:
	b6 = m.G1
	aI = 0
	if base.B2i32(b6 == aI)|base.B2i32(ah == aI) != 0 {
		goto W
	}
	ai = K
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ah == 1) != 0 {
		goto Y
	}
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if cl == 1 {
		L = q
		N = r
		O = s
		P = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	K = bW
	af = bX
	ag = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aL
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto ab
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ah = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn11132(m, K, af, ag)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aK = K
		aL = 0
		goto e
	}
	ai = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5210(m, ai)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ca = m.G1
	if ca == aJ {
		aK = ai
		aL = aJ
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, ah, ai, aj, ak, al, v, am, an, w, x, j, y, z, A int32
	var ao, e, k, ap, g, aq, l, n, B, o, C, ar, D, E, F, h int32
	var G, c, H, p, I, f, as, at, au, av, q, J, K, L, d, N int32
	var O, r, P, Q, s, R, S, t, T, U, aw, V, W, ax, ay, az int32
	var aA, aB, aC, aD, X, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, Z int32
	var aa, u, aN, ab, ac, aO, aP, aQ, aR, aS, aT, aU, ad, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var ae, i int64
	af = m.G1
	if af == 2 {
		goto b
	}
	v = 0
c:
	am = m.G1
	if am == 0 {
		goto d
	}
e:
	aw = m.G1
	V = 0
	if base.B2i32(aw == V)|base.B2i32(v == V) != 0 {
		goto f
	}
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	m.StepsLeft = b
	return 0
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	v = al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(an+w)))
	j = *(*int32)(unsafe.Add(a, uint32(x+w)))
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(j+y)))
	ae = *(*int64)(unsafe.Add(a, uint32(z+y)))
	A = base.I32_wrap_i64(ae)
	if A&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(ae)>>40)) & 255
k:
	k = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g&1 != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	l = aq
m:
	n = 4
	B = l1 + n
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	C = 8
	ar = *(*int32)(unsafe.Add(a, uint32(j+C)))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(j+D)))
	F = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	h = 2
	G = o - F<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(B))) = G - n
	c = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	H = 28
	p = c - H
	I = l<<(uint(h)%32) + G
	f = I + k<<(uint(h)%32)
	as = *(*int32)(unsafe.Add(a, uint32(E+n)))
	if uint32(f+as<<(uint(h)%32)+H) < uint32(p) {
		goto n
	}
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(A+4)))
	e = ao
	goto k
l:
	l = int32(uint32(g)>>1) & 7
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	q = k - e
	if q <= 0 {
		goto a
	}
	J = q & 7
	K = 2
	if uint32(e-k) <= 4294967288 {
		goto o
	}
	P = 0
p:
	Q = 2
	s = o + (e<<(uint(K)%32) + l<<(uint(K)%32) + P<<(uint(Q)%32) - F<<(uint(Q)%32))
	R = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	S = R - 1
	if S != 0 {
		s = s + 4
		R = S
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	t = 8
	T = f + t
	*(*int32)(unsafe.Add(a, uint32(T))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(c-t))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	U = 12
	*(*int32)(unsafe.Add(a, uint32(c-U))) = T
	*(*int32)(unsafe.Add(a, uint32(c-20))) = ar
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + U
	*(*int32)(unsafe.Add(a, uint32(c-16))) = au
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = p
	m.StepsLeft = b
	return 10
o:
	L = 0
	d = I + e<<2
	N = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d+24))) = i
	*(*int64)(unsafe.Add(a, uint32(d+16))) = i
	O = 8
	*(*int64)(unsafe.Add(a, uint32(d+O))) = i
	r = N - O
	if r != L-q&2147483640 {
		d = d + 32
		N = r
		goto r
	}
	if J == 0 {
		goto a
	}
	P = 0 - r
	goto p
f:
	W = 0
	ax = m.G1
	if ax == 2 {
		goto s
	}
	X = W
t:
	aE = m.G1
	if aE == 2 {
		goto u
	}
	Y = W
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	u = X
x:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(Y == ab) != 0 {
		goto y
	}
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 1 {
		goto i
	}
	goto g
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = aD
	goto t
C:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + ad
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + ad
	goto B
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Y = aK
	goto v
w:
	aM = m.G0
	Z = aM - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	u = aa
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn10792(m, u, ac)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == ac {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC, e, i int32
	var A, B, k, C, R, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, D int32
	var p, d, aM, w, x, aN, S, aO, aP, T, g, y, aQ, aR, E, U int32
	var V, j, F, G, aS, aT, W, aU, X, H, c, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, Y, a4, Z, aa, a5, a6, a7, ab, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, I, J, K, bh, ac, bi, bj, bk, bl, bm, bn int32
	var bo, ad, bp, bq, br, bs, bt, bu, bv, ae, bw, bx, n, L, by, af int32
	var bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, bL, bM, bN int32
	var ah, ai, aj, bO, ak, bP, bQ, bR, bS, bT, bU, bV, al, bW, bX, bY int32
	var bZ, b0, b1, b2, am, b3, b4, o, N, b5, an, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ao, ce, cf, cg, ch, ci, cj, ck, q, r, s, t, cl int32
	var cm, cn, co, cp, cq, h, cr, cs, ct int32
	var cu, z, ap, O, cv, u, P, aq, v int64
	_, _ = bz, b6
	Q = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	e = l0
	i = l1
	A = l2
	B = l3
	k = l4
	C = l5
	R = Q
	z = 0
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	l = Q
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	p = C
	d = R
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	w = k
	x = p
	O = z
k:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(l == S) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	g = w
	y = x
	u = O
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	G = y
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	X = e
s:
	H = G
	c = X
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	I = c
	J = g
	K = H
	P = u
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	ah = I
	ai = J
	aj = K
	aq = P
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aw
	i = aC
	A = ax
	B = ay
	k = az
	C = aA
	R = aB
	z = cu
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto g
h:
	aL = m.G0
	D = aL - 48
	m.G0 = D
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(C)
	p = base.B2i32(331 <= uint32(k))
	d = D
	goto i
j:
	if p != 0 {
		I = e
		J = k
		K = p
		P = z
		goto z
	}
	if k != 247 {
		ah = e
		ai = k
		aj = p
		aq = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	ap = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 47
	w = d + 8
	x = d + 16
	O = ap
	goto k
l:
	m.StepsLeft = b - 1
	Fn11633(m, w, e, 27876308, x, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		q = e
		r = w
		s = x
		v = O
		t = 0
		goto a
	}
	goto m
n:
	cv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	g = T
	y = base.B2i32(T == 0)
	u = cv
	goto o
p:
	if y != 0 {
		F = y
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	U = aR - E
	V = g + E
	j = (-12 - V) & 3
	if uint32(U) < uint32(j) {
		F = j
		goto b
	}
	if uint32(U-j) < 24 {
		F = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = j + E + 24
	H = j
	c = j + (V + 12)
	goto t
b:
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	aT = Fn11565(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		q = e
		r = g
		s = G
		v = u
		t = W
		goto a
	}
	X = aT
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 247
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	Y = 0
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
K:
	a7 = m.G1
	ab = 0
	if base.B2i32(a7 == ab)|base.B2i32(Y == ab) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
c:
	bf = m.G1
	if bf == 1 {
		q = c
		r = g
		s = H
		v = u
		t = 2
		goto a
	}
	goto x
O:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	goto c
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Y = a3
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == -1 {
		goto K
	}
	aa = i + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a5 == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn11665(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 48
	m.StepsLeft = b
	return
A:
	ac = 0
	bi = m.G1
	if bi == 2 {
		goto R
	}
	ad = ac
S:
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ae = ac
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	L = ad
W:
	by = m.G1
	af = 0
	if base.B2i32(by == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	bM = m.G1
	if bM == 1 {
		q = I
		r = J
		s = K
		v = P
		t = 3
		goto a
	}
	goto B
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ad = bo
	goto S
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ag
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ag
	goto aa
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ae = bv
	goto U
V:
	bx = m.G0
	n = bx - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(n))) = 25339891
	L = n
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn12631(m, 28475104, 25402088, L)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = 0
	bP = m.G1
	if bP == 2 {
		goto ac
	}
	al = ak
ad:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	am = ak
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	N = al
ah:
	b5 = m.G1
	an = 0
	if base.B2i32(b5 == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 1 {
		q = ah
		r = ai
		s = aj
		v = aq
		t = 4
		goto a
	}
	goto F
ac:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = bV
	goto ad
am:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ao
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ao
	goto al
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	am = b2
	goto af
ag:
	b4 = m.G0
	o = b4 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(o))) = 25263776
	N = o
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn12631(m, 28475104, 25402088, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, aG, e int32
	var h, C, D, o, p, R, S, aH, aI, aJ, aK, aL, aM, aN, k, aO int32
	var aP, T, w, i, aQ, E, aR, x, y, aS, U, V, aT, aU, W, g int32
	var z, aV, aW, F, X, Y, j, G, H, aX, aY, Z, aZ, aa, I, c int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ab, a9, ac, ad, ba, bb, bc int32
	var ae, bd, be, bf, bg, bh, bi, bj, bk, bl, J, K, L, bm, af, bn int32
	var bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA, ah, bB int32
	var bC, l, N, bD, ai, bE, bF, bG, bH, bI, bJ, bK, bL, aj, bM, bN int32
	var bO, bP, bQ, bR, bS, ak, al, am, bT, an, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, b1, b2, b3, b4, b5, b6, b7, ap, b8, b9, n, O, ca, aq int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ar, cj, ck, cl, cm, cn, co, cp int32
	var q, r, s, t, cq, cr, cs, ct, cu, cv, f, cw, cx, cy int32
	var cz, A, as, P, cA, u, Q, at, v int64
	_, _ = bE, cb
	B = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	e = l0
	h = l1
	C = l2
	D = l3
	o = l4
	p = l5
	R = B
	S = B
	A = 0
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	k = B
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	w = R
	i = S
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	x = p
	y = w
	P = A
k:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(k == U) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	g = x
	z = y
	u = P
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	H = z
q:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aa = e
s:
	I = H
	c = aa
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	J = c
	K = g
	L = I
	Q = u
z:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	ak = J
	al = K
	am = L
	at = Q
D:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 40
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = az
	h = aG
	C = aA
	D = aB
	o = aC
	p = aD
	R = aE
	S = aF
	A = cz
	goto e
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = t
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 40
	m.StepsLeft = b
	return
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto g
h:
	aP = m.G0
	T = aP - 16
	m.G0 = T
	w = base.B2i32(331 <= uint32(o))
	i = T
	goto i
j:
	if w != 0 {
		J = e
		K = p
		L = w
		Q = A
		goto z
	}
	E = o * 12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[65]))))
	if aR != 4 {
		ak = e
		al = p
		am = E
		at = A
		goto D
	}
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	x = E + 27873344
	y = i + 8
	P = as
	goto k
l:
	V = 1
	m.StepsLeft = b - 1
	Fn11633(m, i, e, x, y, V)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == V {
		q = e
		r = x
		s = y
		v = P
		t = 0
		goto a
	}
	goto m
n:
	cA = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	g = W
	z = base.B2i32(W == 0)
	u = cA
	goto o
p:
	if z != 0 {
		G = z
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, uint32(g+8)))
	X = aW - F
	Y = g + F
	j = (-12 - Y) & 3
	if uint32(X) < uint32(j) {
		G = j
		goto b
	}
	if uint32(X-j) < 24 {
		G = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F + j + 24
	I = j
	c = j + (Y + 12)
	goto t
b:
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	aY = Fn11565(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aZ = m.G1
	if aZ == Z {
		q = e
		r = g
		s = H
		v = u
		t = Z
		goto a
	}
	aa = aY
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	ab = 0
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
K:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ab == ae) != 0 {
		goto L
	}
M:
	be = m.G1
	if be == 0 {
		goto N
	}
c:
	bk = m.G1
	if bk == 1 {
		q = c
		r = g
		s = I
		v = u
		t = 2
		goto a
	}
	goto x
O:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	goto c
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto I
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac == -1 {
		goto K
	}
	ad = h + 4
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ba == 0 {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(ad))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn11665(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = i + 16
	m.StepsLeft = b
	return
A:
	af = 0
	bn = m.G1
	if bn == 2 {
		goto R
	}
	ag = af
S:
	bu = m.G1
	if bu == 2 {
		goto T
	}
	ah = af
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	N = ag
W:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(ah == ai) != 0 {
		goto X
	}
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
aa:
	bR = m.G1
	if bR == 1 {
		q = J
		r = K
		s = L
		v = Q
		t = 3
		goto a
	}
	goto B
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = bt
	goto S
ab:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + aj
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = N
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + aj
	goto aa
T:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ah = bA
	goto U
V:
	bC = m.G0
	l = bC - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(l))) = 25339891
	N = l
	goto W
X:
	m.StepsLeft = b - 1
	bE = Fn12631(m, 28475104, 25402088, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	an = 0
	bU = m.G1
	if bU == 2 {
		goto ac
	}
	ao = an
ad:
	b1 = m.G1
	if b1 == 2 {
		goto ae
	}
	ap = an
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	O = ao
ah:
	ca = m.G1
	aq = 0
	if base.B2i32(ca == aq)|base.B2i32(ap == aq) != 0 {
		goto ai
	}
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
al:
	co = m.G1
	if co == 1 {
		q = ak
		r = al
		s = am
		v = at
		t = 4
		goto a
	}
	goto F
ac:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ao = b0
	goto ad
am:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ar
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = O
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + ar
	goto al
ae:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ap = b7
	goto af
ag:
	b9 = m.G0
	n = b9 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(n))) = 25263776
	O = n
	goto ah
ai:
	m.StepsLeft = b - 1
	cb = Fn12631(m, 28475104, 25402088, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, as, at, au, av, aw, f, ax, ay, az, aA, aB, aC, aD, e int32
	var i, B, C, j, p, R, aE, aF, aG, aH, aI, aJ, aK, k, aL, aM int32
	var D, S, d, aN, w, x, aO, T, aP, aQ, U, g, y, aR, aS, l int32
	var V, W, z, E, F, aT, aU, X, aV, Y, G, c, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, Z, a5, aa, ab, a6, a7, a8, ac, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, H, I, J, bi, ad, bj, bk, bl, bm, bn int32
	var bo, bp, ae, bq, br, bs, bt, bu, bv, bw, af, bx, by, n, K, bz int32
	var ag, bA, bB, bC, bD, bE, bF, bG, bH, ah, bI, bJ, bK, bL, bM, bN int32
	var bO, ai, aj, ak, bP, al, bQ, bR, bS, bT, bU, bV, bW, am, bX, bY int32
	var bZ, b0, b1, b2, b3, an, b4, b5, o, L, b6, ao, b7, b8, b9, ca int32
	var cb, cc, cd, ce, ap, cf, cg, ch, ci, cj, ck, cl, q, r, s, t int32
	var cm, cn, co, cp, cq, cr, h, cs, ct, cu int32
	var cv, A, aq, N, cw, u, O, ar, v int64
	_, _ = bA, b7
	P = l6
	Q = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	e = l0
	i = l1
	B = l2
	C = l3
	j = l4
	p = l5
	R = Q
	A = 0
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	k = Q
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	S = P
	d = R
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	w = j
	x = p
	N = A
k:
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(k == T) != 0 {
		goto l
	}
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	g = w
	y = x
	u = N
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	F = y
q:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	Y = e
s:
	G = F
	c = Y
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	H = c
	I = g
	J = G
	O = u
z:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bO = m.G1
	if bO == 0 {
		goto C
	}
	ai = H
	aj = I
	ak = J
	ar = O
D:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 36
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ax
	i = aD
	B = ay
	C = az
	j = aA
	p = aB
	R = aC
	A = cv
	goto e
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = t
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 36
	m.StepsLeft = b
	return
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
	D = aM - 48
	m.G0 = D
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(P)
	S = base.B2i32(331 <= uint32(j))
	d = D
	goto i
j:
	if S != 0 {
		H = e
		I = j
		J = p
		O = A
		goto z
	}
	if j != 282 {
		ai = e
		aj = j
		ak = p
		ar = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 47
	w = d + 8
	x = d + 16
	N = aq
	goto k
l:
	m.StepsLeft = b - 1
	Fn11633(m, w, e, 27876728, x, 2)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		q = e
		r = w
		s = x
		v = N
		t = 0
		goto a
	}
	goto m
n:
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	g = U
	y = base.B2i32(U == 0)
	u = cw
	goto o
p:
	if y != 0 {
		E = y
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = *(*int32)(unsafe.Add(a, uint32(g+8)))
	V = aS - l
	W = g + l
	z = (-12 - W) & 3
	if uint32(V) < uint32(z) {
		E = l
		goto b
	}
	if uint32(V-z) < 24 {
		E = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l + z + 24
	G = l
	c = z + (W + 12)
	goto t
b:
	F = E
	goto q
r:
	m.StepsLeft = b - 1
	aU = Fn11565(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		q = e
		r = g
		s = F
		v = u
		t = X
		goto a
	}
	Y = aU
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 282
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	Z = 0
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
K:
	a8 = m.G1
	ac = 0
	if base.B2i32(a8 == ac)|base.B2i32(Z == ac) != 0 {
		goto L
	}
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
c:
	bg = m.G1
	if bg == 1 {
		q = c
		r = g
		s = G
		v = u
		t = 2
		goto a
	}
	goto x
O:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	goto c
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Z = a4
	goto I
J:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa == -1 {
		goto K
	}
	ab = i + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a6 == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn11665(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 48
	m.StepsLeft = b
	return
A:
	ad = 0
	bj = m.G1
	if bj == 2 {
		goto R
	}
	ae = ad
S:
	bq = m.G1
	if bq == 2 {
		goto T
	}
	af = ad
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	K = ae
W:
	bz = m.G1
	ag = 0
	if base.B2i32(bz == ag)|base.B2i32(af == ag) != 0 {
		goto X
	}
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
aa:
	bN = m.G1
	if bN == 1 {
		q = H
		r = I
		s = J
		v = O
		t = 3
		goto a
	}
	goto B
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ae = bp
	goto S
ab:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ah
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ah
	goto aa
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	af = bw
	goto U
V:
	by = m.G0
	n = by - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(n))) = 25339891
	K = n
	goto W
X:
	m.StepsLeft = b - 1
	bA = Fn12631(m, 28475104, 25402088, K)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	al = 0
	bQ = m.G1
	if bQ == 2 {
		goto ac
	}
	am = al
ad:
	bX = m.G1
	if bX == 2 {
		goto ae
	}
	an = al
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	L = am
ah:
	b6 = m.G1
	ao = 0
	if base.B2i32(b6 == ao)|base.B2i32(an == ao) != 0 {
		goto ai
	}
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
al:
	ck = m.G1
	if ck == 1 {
		q = ai
		r = aj
		s = ak
		v = ar
		t = 4
		goto a
	}
	goto F
ac:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	am = bW
	goto ad
am:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + ap
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + ap
	goto al
ae:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	an = b3
	goto af
ag:
	b5 = m.G0
	o = b5 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(o))) = 25263776
	L = o
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn12631(m, 28475104, 25402088, L)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, e, i int32
	var E, F, j, p, T, aM, aN, aO, aP, aQ, aR, aS, k, aT, aU, U int32
	var c, V, aV, W, X, w, x, G, Y, aW, H, aX, Z, aa, y, z int32
	var aY, ab, aZ, a0, ac, g, A, a1, a2, l, ad, ae, B, I, J, a3 int32
	var a4, af, a5, ag, K, d, a6, a7, a8, a9, ba, bb, bc, bd, be, ah int32
	var bf, ai, aj, bg, bh, bi, ak, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var L, N, O, bs, al, bt, bu, bv, bw, bx, by, bz, am, bA, bB, bC int32
	var bD, bE, bF, bG, an, bH, bI, n, P, bJ, ao, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, ap, bS, bT, bU, bV, bW, bX, bY, aq, ar, as, bZ, at int32
	var b0, b1, b2, b3, b4, b5, b6, au, b7, b8, b9, ca, cb, cc, cd, av int32
	var ce, cf, o, Q, cg, aw, ch, ci, cj, ck, cl, cm, cn, co, ax, cp int32
	var cq, cr, cs, ct, cu, cv, q, r, s, t, cw, cx, cy, cz, cA, cB int32
	var h, cC, cD, cE int32
	var cF, C, ay, R, cG, u, S, az, v int64
	_, _ = bK, ch
	D = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	e = l0
	i = l1
	E = l2
	F = l3
	j = l4
	p = l5
	T = D
	C = 0
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	k = D
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	c = T
	V = D
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	y = j
	z = p
	R = C
k:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(k == ab) != 0 {
		goto l
	}
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	g = y
	A = z
	u = R
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	J = A
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ag = e
s:
	K = J
	d = ag
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	L = d
	N = g
	O = K
	S = u
z:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aq = L
	ar = N
	as = O
	az = S
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cF = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aF
	i = aL
	E = aG
	F = aH
	j = aI
	p = aJ
	T = aK
	C = cF
	goto e
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	k = aS
	goto g
h:
	aU = m.G0
	U = aU - 48
	m.G0 = U
	c = U
	V = base.B2i32(331 <= uint32(j))
	goto i
j:
	if V != 0 {
		L = e
		N = j
		O = p
		S = C
		goto z
	}
	if j != 313 {
		aq = e
		ar = j
		as = p
		az = C
		goto D
	}
	ay = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	W = c + 37
	X = l6 >> 31
	w = l6 ^ X - X
	x = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 10
	Y = base.I32_div_u_s(w, G)
	aW = w - Y*G | 48
	*(*uint8)(unsafe.Add(a, uint32(W-x&255+G))) = uint8(aW)
	H = x + 1
	if 9 < uint32(w) {
		w = Y
		x = H
		goto H
	}
	if l6 < 0 {
		goto I
	}
	Z = H
J:
	aa = Z & 255
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c - aa + 48
	y = c + 8
	z = c + 16
	R = ay
	goto k
I:
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(W-H&255+10))) = uint8(aX)
	Z = x + 2
	goto J
l:
	m.StepsLeft = b - 1
	Fn11633(m, y, e, 27877100, z, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		q = e
		r = y
		s = z
		v = R
		t = 0
		goto a
	}
	goto m
n:
	cG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ac
	A = base.B2i32(ac == 0)
	u = cG
	goto o
p:
	if A != 0 {
		I = A
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ad = a2 - l
	ae = g + l
	B = (-12 - ae) & 3
	if uint32(ad) < uint32(B) {
		I = l
		goto b
	}
	if uint32(ad-B) < 24 {
		I = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l + B + 24
	K = l
	d = B + (ae + 12)
	goto t
b:
	J = I
	goto q
r:
	m.StepsLeft = b - 1
	a4 = Fn11565(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a5 = m.G1
	if a5 == af {
		q = e
		r = g
		s = J
		v = u
		t = af
		goto a
	}
	ag = a4
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 313
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto v
w:
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	ah = 0
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(ah == ak) != 0 {
		goto O
	}
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
c:
	bq = m.G1
	if bq == 1 {
		q = d
		r = g
		s = K
		v = u
		t = 2
		goto a
	}
	goto x
R:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	goto c
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ah = be
	goto L
M:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == -1 {
		goto N
	}
	aj = i + 4
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bg == 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	goto T
O:
	m.StepsLeft = b - 1
	Fn11665(m)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto R
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c + 48
	m.StepsLeft = b
	return
A:
	al = 0
	bt = m.G1
	if bt == 2 {
		goto U
	}
	am = al
V:
	bA = m.G1
	if bA == 2 {
		goto W
	}
	an = al
X:
	bH = m.G1
	if bH == 0 {
		goto Y
	}
	P = am
Z:
	bJ = m.G1
	ao = 0
	if base.B2i32(bJ == ao)|base.B2i32(an == ao) != 0 {
		goto aa
	}
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
ad:
	bX = m.G1
	if bX == 1 {
		q = L
		r = N
		s = O
		v = S
		t = 3
		goto a
	}
	goto B
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	am = bz
	goto V
ae:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ap
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ap
	goto ad
W:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	an = bG
	goto X
Y:
	bI = m.G0
	n = bI - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(n))) = 25339891
	P = n
	goto Z
aa:
	m.StepsLeft = b - 1
	bK = Fn12631(m, 28475104, 25402088, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ae
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	at = 0
	b0 = m.G1
	if b0 == 2 {
		goto af
	}
	au = at
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	av = at
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	Q = au
ak:
	cg = m.G1
	aw = 0
	if base.B2i32(cg == aw)|base.B2i32(av == aw) != 0 {
		goto al
	}
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cu = m.G1
	if cu == 1 {
		q = aq
		r = ar
		s = as
		v = az
		t = 4
		goto a
	}
	goto F
af:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	au = b6
	goto ag
ap:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + ax
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Q
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + ax
	goto ao
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	av = cd
	goto ai
aj:
	cf = m.G0
	o = cf - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(o))) = 25263776
	Q = o
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn12631(m, 28475104, 25402088, Q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, D, c, h, W, ah, ai, aj, u, v, w, aX, aY, aZ, a0, a1 int32
	var a2, a3, i, a4, a5, E, ak, al, X, F, G, a6, am, a7, a8, a9 int32
	var x, ba, an, bb, ao, bc, bd, be, ap, bf, H, I, J, K, bg, bh int32
	var bi, aq, L, N, O, bj, P, bk, bl, bm, j, bn, Y, bo, bp, Q int32
	var bq, br, bs, R, bt, Z, bu, bv, bw, bx, by, S, bz, bA, bB, bC int32
	var d, y, k, ar, bD, bE, bF, bG, bH, bI, bJ, aa, bK, bL, bM, as int32
	var bN, bO, l, at, bP, bQ, n, bR, bS, bT, au, bU, av, aw, T, z int32
	var ax, ay, bV, az, bW, bX, bY, aA, U, bZ, b0, A, ab, b1, b2, aB int32
	var B, C, b3, b4, b5, ac, ad, ae, af, b6, aC, b7, aD, aE, aF, aG int32
	var aH, b8, b9, ca, cb, cc, cd, V, ce, cf, cg, ch, ag, ci, o, p int32
	var q, r, s, t, cj, ck, cl, cm, cn, co, f, cp, cq, cr int32
	var cs int64
	g = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	D = l0
	c = l1
	h = l2
	W = l3
	ah = g
	ai = g
	aj = g
	u = g
	v = g
	w = g
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	i = g
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	X = ah
	F = ai
	G = aj
l:
	a6 = m.G1
	am = 0
	if base.B2i32(a6 == am)|base.B2i32(i == am) != 0 {
		goto m
	}
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	x = X
p:
	ba = m.G1
	if x != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	H = x
	I = u
	J = v
	K = w
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
z:
	aq = H
	L = I
	N = J
	O = K
A:
	bj = m.G1
	if bj != 0 {
		goto B
	}
	P = c + 184
C:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	j = P
E:
	bn = m.G1
	if bn != 0 {
		goto F
	}
	Y = base.B2i32(h != 2)
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	Q = Y
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	R = j
K:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	ag = R
e:
	ci = m.G1
	if ci == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 40
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = aN
	c = aW
	h = aO
	W = aP
	ah = aQ
	ai = aR
	aj = aS
	u = aT
	v = aU
	w = aV
	goto h
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = t
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 40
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
	i = a3
	goto j
k:
	a5 = m.G0
	E = a5 - 16
	m.G0 = E
	ak = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ak
	al = c + 196
	cs = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cs
	X = ak
	F = E
	G = al
	goto l
m:
	m.StepsLeft = b - 1
	Fn11936(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = h
		p = X
		q = u
		r = v
		s = w
		t = 0
		goto b
	}
	goto n
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	x = base.B2i32(a9 != 45)
	goto p
q:
	an = ba
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		aq = x
		L = u
		N = v
		O = w
		goto A
	}
	goto t
P:
	m.StepsLeft = b - 1
	Fn11936(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bc = m.G1
	if bc == ao {
		o = h
		p = x
		q = u
		r = v
		s = w
		t = ao
		goto b
	}
	goto Q
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+172)))
	H = ap
	I = c + 4
	J = c + 276
	K = ap - bf
	goto v
w:
	m.StepsLeft = b - 1
	Fn11631(m, I, J, K, 0, 60)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = h
		p = H
		q = I
		r = J
		s = K
		t = 2
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+188))) = H
	goto z
B:
	P = aq
	goto C
D:
	m.StepsLeft = b - 1
	bl = Fn12096(m, c, 0, F, P)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = h
		p = P
		q = L
		r = N
		s = O
		t = 3
		goto b
	}
	j = bl
	goto E
F:
	Y = h
	goto G
H:
	if Y != 0 {
		ag = j
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if bp != 3 {
		ag = j
		goto e
	}
	Q = (W + 1) & 65535
	goto I
J:
	m.StepsLeft = b - 1
	br = Fn12091(m, c, j, Q)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		o = Q
		p = j
		q = L
		r = N
		s = O
		t = 4
		goto b
	}
	R = br
	goto K
L:
	Z = 0
	bu = m.G1
	if bu == 2 {
		goto R
	}
	d = c
	y = R
	k = 1
	ar = Z
S:
	bD = m.G1
	if bD == 2 {
		goto T
	}
	aa = Z
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	l = ar
	at = Z
W:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto X
	}
	switch l {
	case 0:
		goto Y
	default:
		B = k
		C = l
	case 8:
		goto Z
	case 9:
		goto aa
	}
c:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	ac = d
	ad = y
	ae = B
	af = C
ac:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(aa == 1) != 0 {
		goto ad
	}
a:
	ch = m.G1
	if ch == 1 {
		o = Q
		p = R
		q = L
		r = N
		s = O
		t = 5
		goto b
	}
	goto M
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d = bz
	y = bA
	k = bB
	ar = bC
	goto S
f:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aG
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	goto a
T:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aa = bJ
	goto U
V:
	if k != 0 {
		goto ae
	}
af:
	bM = *(*int32)(unsafe.Add(a, uint32(d+320)))
	as = bM << 3
	bN = *(*int32)(unsafe.Add(a, uint32(d+316)))
	bO = *(*int32)(unsafe.Add(a, uint32(as+bN)))
	l = bO - 16
	at = as
	goto W
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(d+196)))
	if bL == 54 {
		goto a
	}
	goto af
d:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	aB = A
ah:
	B = aB
	C = ab
	goto c
X:
	T = k
	z = l
	ax = at
ai:
	if ax != 0 {
		goto aj
	}
	ay = 1
ak:
	if ay != 0 {
		goto al
	}
	U = T
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	A = U
	ab = z
	goto d
aa:
	bU = base.B2i32(k == 0)
	if k == 0 {
		B = bU
		C = l
		goto c
	}
	av = d + 196
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	T = aw
	z = av
	ax = base.B2i32(aw != 15)
	goto ai
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	au = bT - 3
	switch au {
	case 0, 8:
		goto a
	default:
		B = au
		C = l
		goto c
	}
Z:
	n = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bR = base.B2i32(17 < uint32(n))
	if 17 < uint32(n) {
		A = n
		ab = bR
		goto d
	}
	bS = base.B2i32(int32(1)<<(uint(n)%32)&165896 == 0)
	if int32(1)<<(uint(n)%32)&165896 == 0 {
		A = n
		ab = bS
		goto d
	}
	goto a
aj:
	ay = bP
	goto ak
al:
	bV = m.G1
	az = 0
	if base.B2i32(bV == az)|base.B2i32(aa == az) != 0 {
		goto ao
	}
ap:
	bX = m.G1
	if bX != 0 {
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = bY
ar:
	U = aA
	goto am
ao:
	m.StepsLeft = b - 1
	Fn11936(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aD = d
		aE = y
		aF = T
		aG = z
		aH = 0
		goto f
	}
	goto ap
aq:
	aA = T
	goto ar
an:
	b0 = base.B2i32(U == 17)
	if U == 17 {
		goto a
	}
	B = b0
	C = z
	goto c
ag:
	b2 = base.B2i32(A == 54)
	if A == 54 {
		goto a
	}
	aB = b2
	goto ah
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ac = d + 276
	ad = b5
	ae = d + 4
	af = b4
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11631(m, ae, ac, af, ad, 299)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b7 = m.G1
	if b7 == aC {
		aD = ac
		aE = ad
		aF = ae
		aG = af
		aH = aC
		goto f
	}
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	m.G0 = F + 16
	goto O
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, j, ag, k, au, G, H, x, I, J, K, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, L, bi, ah, bj, bk, av, bl, N, ai, B, d int32
	var e, f, bm, C, bn, O, aw, ax, ay, l, g, az, aj, bo, n, bp int32
	var aA, bq, br, bs, bt, bu, bv, bw, aB, bx, aC, aD, by, bz, aE, bA int32
	var bB, aF, bC, bD, aG, aH, bE, bF, bG, ak, bH, aI, bI, bJ, bK, bL int32
	var bM, bN, bO, D, bP, y, bQ, al, P, aJ, am, an, ao, bR, aK, aL int32
	var Q, aM, bS, aN, E, bT, R, aO, aP, aQ, o, z, p, aR, bU, S int32
	var bV, bW, aS, bX, F, bY, T, aT, ap, aq, bZ, ar, as, at, U, b0 int32
	var b1, V, W, X, b2, b3, q, r, s, t, u, v, w, b4, b5, Y int32
	var Z, aa, ab, ac, ad, ae, af, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	i = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	j = l0
	ag = l1
	k = l2
	au = i
	G = i
	H = i
	x = i
	I = i
	J = i
	K = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	A = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	L = au
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	N = L
	ai = G
	B = H
	d = I
	e = J
	f = K
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ax = N
	ay = ai
	l = B
q:
	g = ax
	az = ay
	aj = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto s
	}
	n = l - g
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(A == aA) != 0 {
		goto u
	}
	y = n
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	am = g
	an = y
	ao = aj
x:
	bR = m.G1
	if bR == 0 {
		q = am
		r = an
		s = l
		t = ao
		u = d
		v = e
		w = f
		goto a
	}
	aK = am
	aL = an
	Q = l
	aM = ao
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	aP = aK
	aQ = aL
	o = Q
	z = aM
A:
	p = aP
	aR = aQ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU != 0 {
		goto C
	}
	S = o - p
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	F = S
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	ap = p
	aq = F
H:
	bZ = m.G1
	if bZ == 0 {
		q = ap
		r = aq
		s = o
		t = z
		u = d
		v = e
		w = f
		goto a
	}
	ar = ap
	as = aq
	at = o
	U = z
e:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	V = ar
	W = as
	X = at
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(A == 2) != 0 {
		goto K
	}
L:
	q = V
	r = W
	s = X
	t = U
	u = d
	v = e
	w = f
a:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(A == 3) != 0 {
		goto M
	}
f:
	m.StepsLeft = b
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aZ
	ag = a8
	k = a0
	au = a1
	G = a2
	H = a3
	x = a4
	I = a5
	J = a6
	K = a7
	goto i
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = af
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ae
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 40
	m.StepsLeft = b
	return
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	A = bf
	goto k
l:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	L = base.B2i32(bh != 144)
	goto m
n:
	if L != 0 {
		q = L
		r = G
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if ah&24 != 0 {
		q = ah
		r = G
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(j+172)))
	av = k + 28
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	N = base.B2i32(ah&4 == 0)
	ai = av
	B = k + 40
	d = bj
	e = bk
	f = bl
	goto o
p:
	if N != 0 {
		aK = N
		aL = ai
		Q = B
		aM = x
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = *(*int32)(unsafe.Add(a, uint32(B+4)))
	O = bn + C
	aw = base.B2i32(uint32(O) <= uint32(C))
	if uint32(O) <= uint32(C) {
		q = C
		r = aw
		s = O
		t = x
		u = d
		v = e
		w = f
		goto a
	}
	ax = C
	ay = aw
	l = O
	goto q
s:
	n = az
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aB = 0
O:
	bx = m.G1
	aC = 0
	if base.B2i32(bx == aC)&base.B2i32(aC <= n) != 0 {
		goto P
	}
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aB == aI) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bP = m.G1
	if bP == 1 {
		Y = g
		Z = n
		aa = l
		ab = aj
		ac = d
		ad = e
		ae = f
		af = 0
		goto c
	}
	y = D
	goto v
T:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	D = 0
	goto b
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aB = bw
	goto O
P:
	aD = 0
	if n == aD {
		ak = aD
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[66]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[67]))))
	if aE == 0 {
		goto U
	}
	if n == 1 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[66]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bB+aE<<4)+uint32(_consts[67]))))
	if aF == 0 {
		goto V
	}
	if n == 2 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[66]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aF<<4)+uint32(_consts[67]))))
	if aG == 0 {
		goto W
	}
	if n == 3 {
		goto d
	}
	aH = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[66]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aG<<(uint(aH)%32))+uint32(_consts[67]))))
	if bG == 0 {
		ak = aH
		goto g
	}
d:
	ak = 0
g:
	D = ak
	goto b
U:
	D = 1
	goto b
V:
	D = 2
	goto b
W:
	D = 3
	goto b
Q:
	m.StepsLeft = b - 1
	Fn12541(m, 25342085, 25298827, 365, 25246073)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = base.B2i32(y == 0)
	if y == 0 {
		ar = g
		as = y
		at = l
		U = al
		goto e
	}
	P = g + y
	aJ = base.B2i32(uint32(P) < uint32(l))
	if uint32(P) < uint32(l) {
		g = P
		az = aJ
		aj = al
		goto r
	}
	am = P
	an = aJ
	ao = al
	goto x
z:
	aN = *(*int32)(unsafe.Add(a, uint32(j+336)))
	E = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = bT + E
	aO = base.B2i32(uint32(R) <= uint32(E))
	if uint32(R) <= uint32(E) {
		q = E
		r = aO
		s = R
		t = aN
		u = d
		v = e
		w = f
		goto a
	}
	aP = E
	aQ = aO
	o = R
	z = aN
	goto A
C:
	S = aR
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn11647(m, z, p, S)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		Y = p
		Z = S
		aa = o
		ab = z
		ac = d
		ad = e
		ae = f
		af = aS
		goto c
	}
	F = bW
	goto F
G:
	if F == 0 {
		ar = p
		as = F
		at = o
		U = z
		goto e
	}
	T = p + F
	aT = base.B2i32(uint32(T) < uint32(o))
	if uint32(T) < uint32(o) {
		p = T
		aR = aT
		goto B
	}
	ap = T
	aq = aT
	goto H
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(j+172)))
	V = j + 4
	W = d + e - b1
	X = j + 276
	goto J
K:
	m.StepsLeft = b - 1
	Fn11631(m, V, X, W, f, 169)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		Y = V
		Z = W
		aa = X
		ab = U
		ac = d
		ad = e
		ae = f
		af = 2
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn12106(m, j, ag, k)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		Y = q
		Z = r
		aa = s
		ab = t
		ac = u
		ad = v
		ae = w
		af = 3
		goto c
	}
	goto f
	goto f
}
func Fn12157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, aM, aN, aO, aP, aQ, c, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, h, i, j, k, S, T, U, V, W, X, Y, Z int32
	var aa, a4, a5, a6, a7, a8, a9, ba, x, bb, bc, n, ab, bd, ac, ad int32
	var ae, af, y, ag, ah, ai, be, l, b, z, A, o, B, p, q, C int32
	var D, bf, r, bg, aj, E, bh, bi, bj, bk, bl, s, bm, bn, bo, bp int32
	var t, u, F, ak, bq, br, bs, bt, bu, bv, bw, al, bx, am, g, an int32
	var by, bz, G, ao, ap, v, bA, aq, ar, bB, bC, as, H, bD, bE, bF int32
	var bG, bH, bI, bJ, w, bK, bL, bM, bN, bO, at, au, bP, av, aw, ax int32
	var ay, I, J, K, L, bQ, az, bR, aA, N, O, P, Q, bS, R, bT int32
	var aB, bU, aC, bV, aD, aE, aF, aG, aH, aI, aJ, aK, bW, bX, bY, bZ int32
	var b0, b1, d, b2, b3, b4 int32
	var aL, b5, b6, b7, b8 int64
	e = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	k = l3
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	x = e
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	l = h
	b = S
	z = T
	A = U
	o = V
	B = W
	p = X
	q = Y
	C = Z
	D = aa
i:
	bf = m.G1
	if bf == 0 {
		goto j
	}
	r = A
k:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(x == aj) != 0 {
		goto l
	}
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	av = r
	aw = o
	ax = p
	ay = q
o:
	I = av
	J = aw
	K = ax
	L = ay
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	N = i
	O = j
	P = k
	Q = I
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
	aC = l
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 52
	aQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = aR
	i = aS
	j = aT
	k = aU
	S = aV
	T = a3
	U = aW
	V = aX
	W = aY
	X = aZ
	Y = a0
	Z = a1
	aa = a2
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 52
	m.StepsLeft = f
	return 0
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	x = ba
	goto g
h:
	bc = m.G0
	n = bc - 80
	m.G0 = n
	ab = h + 28
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bd + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = k + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = i + 4
	y = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = ae - y
	ag = h + 172
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = y - ah
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = ai
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	l = be
	b = n
	z = ag
	A = y
	o = ae
	B = ac
	p = ah
	q = ai
	C = ad
	D = af
	goto i
j:
	if j != 0 {
		r = b - -64
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	I = A
	J = o
	K = p
	L = q
	goto p
l:
	E = 0
	bh = m.G1
	if bh == 2 {
		goto v
	}
	t = r
	u = l
	F = j
	ak = E
w:
	bq = m.G1
	if bq == 2 {
		goto x
	}
	al = E
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	g = ak
	an = E
A:
	by = m.G1
	if by == 0 {
		goto B
	}
C:
	bA = m.G1
	aq = 0
	if base.B2i32(bA == aq)|base.B2i32(al == aq) != 0 {
		goto D
	}
	as = g
E:
	H = as
F:
	bD = m.G1
	if bD == 0 {
		goto G
	}
b:
	bN = m.G1
	if bN == 1 {
		aD = i
		aE = j
		aF = k
		aG = r
		aH = o
		aI = p
		aJ = q
		aK = 0
		goto a
	}
	goto m
v:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bm
	u = bp
	F = bn
	ak = bo
	goto w
H:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	goto b
x:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	al = bw
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	g = am
	an = base.B2i32(am == 0)
	goto A
B:
	if an != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	G = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ao = bz - G
	ap = g + G
	v = (-12 - ap) & 3
	if uint32(ao) < uint32(v) {
		goto c
	}
	if !(uint32(ao-v) < 4) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = v + G + 4
		H = v + (ap + 12)
		goto F
	}
c:
	goto C
D:
	ar = 4
	m.StepsLeft = f - 1
	bB = Fn11565(m, u, ar, ar)
	a = m.M
	f = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto H
	}
	as = bB
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	goto b
n:
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	av = at
	aw = bP
	ax = au
	ay = at - au
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	az = 8
	bR = *(*int32)(unsafe.Add(a, uint32(i+az)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR - I
	aA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J - aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA - K
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	N = b + 32
	O = b + 24
	P = b + 16
	Q = b + az
	goto r
s:
	R = 0
	m.StepsLeft = f - 1
	bT = Fn11685(m, l, B, R, N, R, O, R, P, Q, b)
	a = m.M
	f = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		aD = N
		aE = O
		aF = P
		aG = Q
		aH = J
		aI = K
		aJ = L
		aK = aB
		goto a
	}
	aC = bT
	goto t
u:
	m.G0 = b + 80
	m.StepsLeft = f
	return aC
}
func Fn12254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, C, D, E, F, f, G, H, I, J, K, L, c, i, n, o int32
	var p, j, N, O, P, Q, R, S, T, U, u, V, W, q, X, r int32
	var Y, v, w, g, s, e, x, t, y, z, Z, A, aa, ab, k, l int32
	var b, ac, ad, ae, af, ag, ah, h, ai, aj, ak int32
	B = m.G1
	if B == 2 {
		goto e
	}
	c = l0
	i = l1
	n = l2
	o = l3
	p = l4
	j = l5
f:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto g
	}
	u = 0
h:
	if base.B2i32(N == 0)|base.B2i32(u == 0) != 0 {
		goto i
	}
	q = j
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 24
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = G
	i = H
	n = I
	o = J
	p = K
	j = L
	goto f
l:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 24
	m.StepsLeft = d
	return 0
g:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	u = U
	goto h
i:
	m.StepsLeft = d - 1
	V = Fn12252(m, c, i, n, o, p, j)
	a = m.M
	d = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto l
	}
	q = V
	goto j
k:
	switch q + 2 {
	case 0, 1:
		b = q
		goto a
	default:
	case 3:
		goto m
	case 4, 5:
		goto n
	}
	switch i - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		b = 0
	}
a:
	m.StepsLeft = d
	return b
n:
	m.StepsLeft = d
	return 1
m:
	r = 1
	if i != 2 {
		b = r
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 95 {
		b = r
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if v == 48 {
		b = r
		goto a
	}
	m.StepsLeft = d
	return base.B2i32(uint32((v-48)&255) < 10) ^ 1
b:
	m.StepsLeft = d
	return l
d:
	if e != 10794 {
		goto r
	}
	l = 1
	goto b
q:
	t = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch y - 15676 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if y != 23899 {
		k = t
		goto c
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+1))))
	k = base.B2i32(ab == 15709)
c:
	b = k
	goto a
p:
	g = 1
	s = 0
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(e) <= 15933 {
		goto u
	}
	if e <= 32288 {
		goto v
	}
	if e == 32289 {
		b = g
		goto a
	}
	if e != 32317 {
		l = s
		goto b
	}
	b = g
	goto a
o:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch w - 33 {
	case 0, 4, 5, 9, 10, 12, 14, 27, 29, 61, 63, 91:
		b = 1
		goto a
	default:
	}
	m.StepsLeft = d
	return base.B2i32(w == 126)
u:
	x = e - 15649
	if 29 < uint32(x) {
		goto d
	}
	if int32(1)<<(uint(x)%32)&939524097 == 0 {
		goto d
	}
	b = g
	goto a
v:
	if e == 15934 {
		b = g
		goto a
	}
	if e != 23899 {
		l = s
		goto b
	}
	b = g
	goto a
s:
	A = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	if aa != 15933 {
		k = t
		goto c
	}
	b = A
	goto a
t:
	z = 1
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+z))))
	if Z != 15677 {
		k = t
		goto c
	}
	b = z
	goto a
r:
	if e != 15420 {
		l = s
		goto b
	}
	b = g
	goto a
}
func Fn12587(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float64(-1.9082149292705877e-10)
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(g, p), f)
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
m:
	l = base.F64_mul(y, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float64(0)
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	i = 1
	f = float64(1.9082149292705877e-10)
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
	goto m
}
