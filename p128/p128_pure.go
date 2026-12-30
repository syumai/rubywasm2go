package p128

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p118"
	"unsafe"
)

func Fn198(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, aJ, d, I, T int32
	var U, i, J, aK, aL, aM, aN, aO, aP, aQ, l, aR, aS, p, aT, q int32
	var r, f, aU, V, W, aV, aW, aX, aY, aZ, s, a0, a1, a2, a3, t int32
	var K, L, N, a4, a5, a6, a7, a8, a9, ba, bb, X, Y, bc, bd, Z int32
	var be, bf, bg, bh, bi, bj, bk, u, bl, bm, bn, aa, bo, c, bp, n int32
	var bq, O, br, v, w, bs, ab, bt, ac, bu, bv, bw, bx, by, ad, bz int32
	var bA, g, ae, bB, bC, bD, bE, bF, bG, bH, af, bI, bJ, P, bK, bL int32
	var Q, bM, ag, ah, bN, bO, ai, aj, bP, bQ, bR, bS, bT, bU, bV, ak int32
	var bW, bX, bY, al, am, bZ, x, b0, b1, an, y, R, b2, ao, b3, ap int32
	var aq, e, z, A, b4, b5, b6, ar, B, as, at, b7, b8, b9, ca, au int32
	var S, cb, cc, cd, av, aw, ax, ay, ce, o, C, D, cf, cg, ch, E int32
	var F, G, H, ci, cj, ck, cl, cm, cn, j, co, cp, cq int32
	k = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	d = l0
	I = l1
	T = k
	U = k
	i = k
	J = k
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	l = k
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	q = I
	r = T
	f = U
j:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(l == V) != 0 {
		goto k
	}
	c = q
l:
	bp = m.G1
	if bp != 0 {
		goto m
	}
	n = base.B2i32(c == 0)
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	v = n
	w = i
p:
	bs = m.G1
	if w != 0 {
		goto q
	}
	ab = 1
r:
	if ab != 0 {
		goto s
	}
	y = c
	R = v
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	e = y
	z = R
	A = w
v:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto w
	}
	if z != 0 {
		ax = e
		ay = z
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = ar
	as = base.B2i32(uint32(e) <= uint32(b6-ar))
y:
	if as != 0 {
		goto z
	}
	at = 1
A:
	if at != 0 {
		goto B
	}
	S = B
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	aw = e
E:
	ax = aw
	ay = S
x:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	o = ax
	C = ay
	D = A
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	m.StepsLeft = b
	return
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aE
	I = aJ
	T = aF
	U = aG
	i = aH
	J = aI
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = H
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = J
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	l = aQ
	goto h
i:
	aS = m.G0
	p = aS - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aT
	r = p + 4
	f = p
	goto j
k:
	W = 2
	aV = m.G1
	if aV == W {
		goto J
	}
	t = q
	K = 1
	L = r
	N = W
K:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	X = 0
M:
	if base.B2i32(a4 == 0)|base.B2i32(X == 0) != 0 {
		goto N
	}
	Z = t
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		E = q
		F = r
		G = i
		H = 0
		goto a
	}
	c = aa
	goto l
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a0
	K = a1
	L = a2
	N = a3
	goto K
Q:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	aa = 0
	goto c
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = bb
	goto M
N:
	Y = 0
	m.StepsLeft = b - 1
	bc = Fn6421(m, t, K, L, N, Y)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Q
	}
	Z = bc
	goto O
P:
	aa = Z
	goto c
m:
	n = r
	goto n
o:
	if n != 0 {
		o = c
		C = n
		D = i
		goto b
	}
	if c&3 != 0 {
		o = c
		C = n
		D = i
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&31 != 5 {
		o = c
		C = O
		D = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = O
	w = base.B2i32(br == 0)
	goto p
q:
	ab = bs
	goto r
s:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 1) != 0 {
		goto R
	}
	x = c
S:
	b0 = m.G1
	if b0 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	an = b1
U:
	y = x
	R = an
	goto t
R:
	ac = 0
	bu = m.G1
	if bu == 2 {
		goto V
	}
	g = c
	ae = ac
W:
	bB = m.G1
	if bB == 2 {
		goto X
	}
	af = ac
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	P = ae
aa:
	bK = m.G1
	if bK == 0 {
		goto ab
	}
	Q = P
ac:
	bM = m.G1
	ag = 0
	if base.B2i32(bM == ag)|base.B2i32(af == ag) != 0 {
		goto ad
	}
	ai = g
ae:
	aj = ai
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bZ = m.G1
	if bZ == am {
		E = c
		F = v
		G = w
		H = am
		goto a
	}
	x = al
	goto S
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = bz
	ae = bA
	goto W
ah:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	al = 0
	goto d
X:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	af = bH
	goto Y
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	P = base.B2i32(bJ&18432 == 2048)
	goto aa
ab:
	if P != 0 {
		aj = g
		goto af
	}
	m.StepsLeft = b - 1
	bL = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	Q = bL
	goto ac
ad:
	ah = 1
	m.StepsLeft = b - 1
	bN = Fn7532(m, Q, g, ah)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ah {
		goto ah
	}
	ai = bN
	goto ae
ag:
	al = aj
	goto d
T:
	an = v
	goto U
u:
	ao = y + 16
	if R&8192 != 0 {
		goto ai
	}
	ap = ao
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = aq
	z = base.B2i32(aq == 0)
	A = ap
	goto v
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = b3
	goto aj
w:
	B = z
	as = J
	goto y
z:
	at = b4
	goto A
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 2) != 0 {
		goto ak
	}
al:
	b9 = m.G1
	if b9 != 0 {
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = ca
an:
	S = au
	goto C
ak:
	m.StepsLeft = b - 1
	Fn192(m, d, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		E = e
		F = B
		G = A
		H = 2
		goto a
	}
	goto al
am:
	au = B
	goto an
D:
	if e != 0 {
		goto ao
	}
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = cd + e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	aw = av
	goto E
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cc+S, A, e)
	goto ap
F:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn3996(m, o, 5)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		E = o
		F = C
		G = D
		H = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn333(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aq, ar, as, at, au, i, av, aw, ax, ay, az, c, j, S, T int32
	var k, aA, aB, aC, aD, aE, aF, aG, f, aH, aI, U, g, l, aJ, aK int32
	var V, W, E, d, e, aL, x, F, G, aM, X, aN, aO, Y, aP, Z int32
	var aa, aQ, H, aR, I, ab, ac, aS, y, ad, J, n, aT, ae, aU, aV int32
	var aW, aX, aY, K, aZ, a0, a1, z, L, af, a2, a3, a4, a5, a6, a7 int32
	var a8, ag, a9, ba, N, bb, ah, bc, bd, ai, be, bf, bg, bh, bi, bj int32
	var bk, O, bl, bm, bn, aj, ak, bo, P, bp, al, o, bq, br, p, bs int32
	var am, bt, bu, bv, Q, bw, A, bx, by, an, bz, bA, ao, R, ap, bB int32
	var q, B, C, D, bC, bD, bE, r, s, t, u, v, bF, bG, bH, bI int32
	var bJ, bK, w, bL, bM, bN int32
	h = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	c = l0
	j = h
	S = h
	T = h
	k = h
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = h
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	g = S
	l = T
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	E = j
	d = g
	e = k
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	G = E
m:
	aM = m.G1
	X = 0
	if base.B2i32(aM == X)|base.B2i32(f == X) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	Y = G
q:
	aP = m.G1
	if aP != 0 {
		goto r
	}
	Z = c + 20
	aa = 1
	if e&aa == 0 {
		goto s
	}
	H = Z
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = H
	ab = aa
	ac = base.B2i32(aR&128 == 0)
u:
	aS = m.G1
	if ac|aS == 0 {
		goto v
	}
	J = I
	n = ab
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	P = J
y:
	bp = m.G1
	if bp == 0 {
		R = P
		ap = n
		goto z
	}
	al = P
	o = n
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	p = al
C:
	bs = m.G1
	if p != 0 {
		goto D
	}
	am = 1
E:
	if am != 0 {
		goto F
	}
	A = p
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
I:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ao = A
K:
	R = ao
	ap = o
z:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	q = R
	B = ap
	C = d
	D = e
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = av
	j = az
	S = aw
	T = ax
	k = ay
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	f = aG
	goto g
h:
	aI = m.G0
	U = aI - 16
	m.G0 = U
	g = base.B2i32(c == 0)
	l = U
	goto i
j:
	if g != 0 {
		q = c
		B = j
		C = g
		D = k
		goto b
	}
	if c&3 != 0 {
		q = c
		B = j
		C = g
		D = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		q = c
		B = j
		C = g
		D = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = V & -2
	E = W
	d = W
	e = V
	goto k
l:
	x = E
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17201076 {
		Y = x
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if F != 0 {
		x = F
		goto P
	}
	G = F
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, d, 17201076)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		r = c
		s = G
		t = d
		u = e
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	I = c
	ab = Y
	ac = d
	goto u
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	H = aQ
	goto t
v:
	y = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ad = base.B2i32(y&1 == 0)
	if y&1 == 0 {
		al = ad
		o = y
		goto A
	}
	J = ad
	n = y
	goto w
x:
	ae = 0
	aU = m.G1
	if aU == 2 {
		goto Q
	}
	z = n
	L = 2000000001
	af = ae
R:
	a2 = m.G1
	if a2 == 2 {
		goto S
	}
	ag = ae
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	N = af
V:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(ag == ah) != 0 {
		goto W
	}
	ai = z
X:
	be = m.G1
	if be == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bo = m.G1
	if bo == ak {
		r = J
		s = n
		t = d
		u = e
		v = ak
		goto a
	}
	P = aj
	goto y
Q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	z = aZ
	L = a0
	af = a1
	goto R
Z:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	aj = 0
	goto c
S:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ag = a8
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	N = ba
	goto V
W:
	m.StepsLeft = b - 1
	bc = Fn6870(m, N, z, L)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Z
	}
	ai = bc
	goto X
Y:
	aj = ai
	goto c
B:
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	p = br
	goto C
D:
	am = bs
	goto E
F:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 2) != 0 {
		goto aa
	}
	Q = p
ab:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
ad:
	A = Q
	goto G
aa:
	m.StepsLeft = b - 1
	bu = Fn7939(m, 16835376, 3)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		r = p
		s = o
		t = d
		u = e
		v = 2
		goto a
	}
	Q = bu
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2000000001
	goto I
J:
	an = 1
	m.StepsLeft = b - 1
	bz = Fn8625(m, o, A, an, l)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == an {
		r = A
		s = o
		t = d
		u = e
		v = 3
		goto a
	}
	ao = bz
	goto K
L:
	m.G0 = l + 16
	m.StepsLeft = b
	return R
M:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16871513)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = q
		s = B
		t = C
		u = D
		v = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, g, W, X, Y, Z, aa, ab, e, i, z int32
	var F, G, A, ac, ad, ae, af, ag, ah, ai, j, aj, ak, H, al, k int32
	var d, am, I, an, J, ao, ap, B, aq, n, ar, f, as, C, at, au int32
	var c, av, o, aw, ax, D, K, p, L, ay, az, q, r, aA, N, aB int32
	var aC, E, aD, O, s, t, aE, aF, P, aG, aH, Q, u, aI, v, w int32
	var x, y, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR int32
	l = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	e = l0
	i = l1
	z = l2
	F = l
	G = l
	A = l
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	j = l
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	k = F
	d = G
j:
	am = m.G1
	if k != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
	n = k
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	f = A
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	c = n
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	o = i
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	q = o
	r = f
v:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	E = q
x:
	aD = m.G1
	if E != 0 {
		goto y
	}
	O = 1
z:
	if O == 0 {
		u = e
		goto b
	}
	s = E
	t = r
c:
	aE = m.G1
	if aE == 0 {
		goto A
	}
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	Q = e
D:
	u = Q
b:
	aI = m.G1
	if aI == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = W
	i = ab
	z = X
	F = Y
	G = Z
	A = aa
	goto f
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto h
i:
	ak = m.G0
	H = ak - 48
	m.G0 = H
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	k = al
	d = H
	goto j
k:
	I = am
	goto l
m:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(j == J) != 0 {
		goto G
	}
	B = k
H:
	aq = m.G1
	if aq == 0 {
		goto I
	}
J:
	n = B
	goto n
G:
	m.StepsLeft = b - 1
	ao = Fn7939(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = i
		w = k
		x = A
		y = 0
		goto a
	}
	B = ao
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[3])) = B
	goto J
o:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 426895435
	f = d + 32
	goto p
q:
	C = 1
	m.StepsLeft = b - 1
	at = Fn8625(m, e, n, C, f)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == C {
		v = i
		w = n
		x = f
		y = C
		goto a
	}
	c = at
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	o = base.B2i32(c == 0)
	goto t
u:
	if o != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o
	L = ax & 31
K:
	switch L - 10 {
	case 0:
		s = p
		t = f
		goto c
	default:
	case 5:
		goto L
	case 11:
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	q = az
	r = d + 16
	goto v
L:
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ay != 1 {
		s = p
		t = f
		goto c
	}
	u = e
	goto b
M:
	if 2 <= uint32(c) {
		s = p
		t = f
		goto c
	}
	u = e
	goto b
d:
	D = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(D)%32)&43 != 0 {
		goto O
	}
	K = 0
P:
	if K != 0 {
		goto N
	}
	p = D
	L = c&1 | 20
	goto K
O:
	K = base.B2i32(uint32(D) <= 5)
	goto P
w:
	N = 1
	m.StepsLeft = b - 1
	aB = Fn8625(m, c, q, N, r)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == N {
		v = q
		w = c
		x = r
		y = 2
		goto a
	}
	E = aB
	goto x
y:
	O = aD
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 426895435
	goto B
C:
	P = 1
	m.StepsLeft = b - 1
	aG = Fn8625(m, e, 37, P, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == P {
		v = s
		w = c
		x = t
		y = 3
		goto a
	}
	Q = aG
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(z))) = u >> 1
	m.G0 = d + 48
	goto F
}
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, h, k, i, l, ai, aj, s, t, u, v, aQ, aR, aS, aT, aU int32
	var aV, aW, n, aX, aY, ak, d, O, aZ, a0, al, a1, a2, am, o, a3 int32
	var w, a4, a5, a6, an, a7, ao, x, a8, ap, a9, ba, bb, bc, bd, X int32
	var be, bf, c, aq, bg, bh, bi, bj, bk, bl, bm, p, bn, Y, bo, bp int32
	var ar, as, Z, bq, at, br, bs, au, bt, bu, q, bv, bw, av, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, aw, bG, bH, ax, bI, y, z, bJ, bK int32
	var bL, bM, bN, bO, aa, bP, bQ, bR, bS, bT, P, Q, R, S, T, U int32
	var bU, bV, bW, ab, bX, bY, bZ, ac, V, ad, b0, b1, b2, b3, ay, az int32
	var b4, A, B, C, D, E, F, G, H, I, J, b5, b6, b7, b8, b9 int32
	var ca, f, cb, cc, cd int32
	var ce, K, cf, j, cg, ch, ae, af, ci, ag, ah, aA, cj, L, r, W float64
	var N float64
	g = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	h = l0
	k = l1
	i = l2
	l = l3
	ai = g
	aj = g
	s = g
	t = g
	u = g
	v = g
	K = float64(0)
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = g
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	d = ai
	O = aj
i:
	aZ = m.G1
	if aZ|O != 0 {
		goto j
	}
	o = k >> 1
k:
	a3 = m.G1
	if a3 != 0 {
		goto l
	}
	w = base.B2i32(i&1 == 0)
m:
	a4 = m.G1
	if w|a4 != 0 {
		goto n
	}
	x = i >> 1
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 2) != 0 {
		goto p
	}
	W = K
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	P = l
	Q = w
	R = s
	S = t
	T = u
	U = v
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 3) != 0 {
		goto t
	}
	ab = h
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	ac = ab
	V = o
	ad = x
w:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 4) != 0 {
		goto x
	}
y:
	b2 = m.G1
	if b2 != 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = b3
A:
	az = ay
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 48
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aG
	k = aP
	i = aH
	l = aI
	ai = aJ
	aj = aK
	s = aL
	t = aM
	u = aN
	v = aO
	K = ce
	goto e
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = J
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = I
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = b
	return 0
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
	ak = aY - 32
	m.G0 = ak
	d = ak
	O = base.B2i32(k&1 == 0)
	goto i
j:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(n == al) != 0 {
		goto D
	}
	am = k
E:
	o = am
	goto k
D:
	m.StepsLeft = b - 1
	a1 = Fn5901(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = h
		B = k
		C = i
		D = l
		E = O
		F = s
		G = t
		H = u
		I = v
		N = K
		J = 0
		goto b
	}
	am = a1
	goto E
l:
	w = O
	goto m
n:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	ao = i
G:
	x = ao
	goto o
F:
	m.StepsLeft = b - 1
	a6 = Fn5901(m, i)
	a = m.M
	b = m.StepsLeft
	an = 1
	a7 = m.G1
	if a7 == an {
		A = h
		B = o
		C = i
		D = l
		E = w
		F = s
		G = t
		H = u
		I = v
		N = K
		J = an
		goto b
	}
	ao = a6
	goto G
p:
	ap = 0
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	c = l
	aq = ap
	j = float64(0)
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	p = ap
K:
	bn = m.G1
	if bn != 0 {
		goto L
	}
	Y = base.B2i32(c == 0)
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	Z = Y
O:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(p == at) != 0 {
		goto P
	}
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	au = Z
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	q = au
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
W:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 1) != 0 {
		goto X
	}
	ae = j
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	af = ae
aa:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
	ag = af
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
	ah = ag
ae:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 3) != 0 {
		goto af
	}
ag:
	bE = m.G1
	if bE == 0 {
		goto ah
	}
	aA = ah
ai:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 4) != 0 {
		goto aj
	}
	ax = c
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bS = m.G1
	if bS == 1 {
		A = h
		B = o
		C = x
		D = l
		E = w
		F = s
		G = t
		H = u
		I = v
		N = K
		J = 2
		goto b
	}
	W = r
	goto q
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cf = *(*float64)(unsafe.Add(a, uint32(X)+8))
	c = be
	aq = bf
	j = cf
	goto I
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = L
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	r = float64(0)
	goto a
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = bm
	goto K
L:
	Y = aq
	goto M
N:
	if Y == 0 {
		goto am
	}
an:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto ao
	}
	Z = as
	goto O
am:
	bp = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bp
		goto S
	}
	goto an
ao:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
P:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = Z
		L = j
		z = 0
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	q = bu&31 - 4
	goto U
V:
	switch q {
	case 0:
		goto ap
	case 1:
		ah = j
		goto ae
	default:
		aA = j
		goto ai
	case 6:
	case 11:
		af = j
		goto aa
	}
	goto W
ap:
	cg = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = cg
	goto a
X:
	m.StepsLeft = b - 1
	ch = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bx = m.G1
	if bx == av {
		y = q
		L = j
		z = av
		goto c
	}
	ae = ch
	goto Y
Z:
	r = ae
	goto a
ab:
	m.StepsLeft = b - 1
	ci = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		y = q
		L = af
		z = 2
		goto c
	}
	ag = ci
	goto ac
ad:
	r = ag
	goto a
af:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		y = q
		L = ah
		z = 3
		goto c
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aw = 4
	m.StepsLeft = b - 1
	bG = Fn6094(m, c, aw, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		y = q
		L = aA
		z = aw
		goto c
	}
	ax = bG
	goto ak
al:
	cj = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	r = cj
	goto a
r:
	P = d + 28
	Q = d + 20
	R = d + 16
	S = d + 12
	T = d + 8
	U = d + 4
	goto s
t:
	m.StepsLeft = b - 1
	bV = Fn351(m, h, o, x, W, P, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		A = h
		B = o
		C = x
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		N = W
		J = 3
		goto b
	}
	ab = bV
	goto u
v:
	if ab == 0 {
		az = 2
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = bZ
	V = bY
	ad = d + 24
	goto w
x:
	m.StepsLeft = b - 1
	Fn363(m, ac, V, ad)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = ac
		B = V
		C = ad
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		N = W
		J = 4
		goto b
	}
	goto y
z:
	ay = V
	goto A
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return az
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, d, c, u int32
	var aA, aB, aC, bx, by, bz, bA, bB, bC, bD, e, bE, bF, aD, bG, C int32
	var bH, D, bI, aE, E, bJ, Y, h, aF, aG, aH, aI, Z, aJ, aK, aL int32
	var aa, aM, aN, bK, v, ab, aO, ac, F, i, bL, bM, G, bN, aP, bO int32
	var bP, bQ, bR, bS, H, bT, bU, bV, bW, I, ad, ae, af, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, aQ, b5, b6, aR, b7, b8, b9, ca, cb, cc, cd int32
	var J, ce, cf, cg, aS, ch, K, ci, cj, aT, aU, ck, aV, ag, L, cl int32
	var cm, aW, cn, j, co, cp, cq, cr, cs, ct, cu, cv, N, cw, cx, cy int32
	var cz, O, ah, ai, aj, cA, cB, cC, cD, cE, cF, cG, cH, aX, cI, cJ int32
	var aY, cK, cL, cM, cN, cO, cP, cQ, P, cR, cS, cT, aZ, cU, Q, cV int32
	var k, a0, l, cW, R, cX, ak, cY, a1, al, am, a2, cZ, w, c0, c1 int32
	var S, c2, a3, an, f, c3, c4, c5, n, c6, c7, c8, c9, da, db, dc int32
	var dd, T, de, df, dg, dh, U, ao, ap, aq, di, dj, dk, dl, dm, dn int32
	var do, dp, a4, dq, dr, a5, ds, dt, du, dv, dw, dx, dy, V, dz, dA int32
	var dB, a6, dC, x, dD, ar, a7, dE, W, dF, dG, dH, dI, dJ, dK, dL int32
	var X, dM, dN, dO, dP, dQ, dR, dS, as, dT, a8, dU, dV, dW, dX, dY int32
	var at, dZ, d0, d1, y, a9, ba, d2, d3, d4, d5, d6, d7, d8, au, d9 int32
	var ea, bb, eb, ec, z, A, ed, av, aw, ee, bc, ef, eg, ax, eh, ei int32
	var bd, ej, be, ek, bf, bg, el, em, en, eo, ep, eq, ay, er, es, et int32
	var bh, eu, az, ev, bi, ew, ex, bj, bk, ey, ez, eA, eB, eC, bl, eD int32
	var eE, eF, eG, eH, eI, eJ, o, eK, p, q, r, s, eL, eM, eN, eO int32
	var eP, eQ, t, eR, eS, eT int32
	_ = eb
	B = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	c = l1
	u = l2
	aA = B
	aB = B
	aC = B
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	e = B
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	ac = aA
	F = aB
	i = aC
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	G = ac
t:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(e == aP) != 0 {
		goto u
	}
	K = G
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	ag = K
	L = F
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	j = ag
z:
	co = m.G1
	if co == 0 {
		goto A
	}
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	Q = j
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	k = i
F:
	a0 = Q
	l = L
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto H
	}
	an = a0
	f = l
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	n = an
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
M:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	x = n
O:
	dD = m.G1
	if dD == 0 {
		goto P
	}
	ar = x
	a7 = f
Q:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	o = ar
b:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = br
	c = bw
	u = bs
	aA = bt
	aB = bu
	aC = bv
	goto n
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = s
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 24
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	e = bD
	goto p
q:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(aD)
	if c&3 == aD {
		h = c
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bG == 0 {
		goto V
	}
	C = c + 1
	if C&3 == 0 {
		h = C
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bH == 0 {
		v = C
		goto d
	}
	D = c + 2
	if D&3 == 0 {
		h = D
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bI == 0 {
		v = D
		goto d
	}
	aE = 3
	E = c + aE
	if E&aE == 0 {
		h = E
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bJ == 0 {
		v = E
		goto d
	}
	Y = c + 4
	if Y&3 != 0 {
		v = Y
		goto d
	}
	h = Y
c:
	aF = h - 5
	aG = h - 4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	Z = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = Z
		goto W
	}
	aL = aI
	aa = Z
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bK != 0 {
		aL = aN
		aa = aa + aM
		goto X
	}
	v = aN
d:
	ab = v - c
Y:
	aO = 0
	ac = aO
	F = base.B2i32(ab == aO)
	i = ab
	goto r
V:
	ab = 0
	goto Y
s:
	if F != 0 {
		o = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	G = bM
	goto t
u:
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	I = G
	ad = 100
	ae = c
	af = u
aa:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	aQ = 0
ac:
	if base.B2i32(bX == 0)|base.B2i32(aQ == 0) != 0 {
		goto ad
	}
	aR = I
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		p = G
		q = F
		r = i
		s = 0
		goto a
	}
	K = aS
	goto v
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bT
	ad = bU
	ae = bV
	af = bW
	goto aa
ag:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	aS = 0
	goto g
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aQ = b4
	goto ac
ad:
	m.StepsLeft = b - 1
	b5 = Fn450(m, I, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ag
	}
	aR = b5
	goto ae
af:
	aS = aR
	goto g
w:
	if K != 0 {
		o = K
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aT == 0 {
		goto ah
	}
	aV = aT
ai:
	ag = aV
	L = 1024
	goto x
ah:
	aU = 0
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	if ck != 68 {
		o = aU
		goto b
	}
	aV = aU
	goto ai
y:
	m.StepsLeft = b - 1
	cm = Fn4592(m, 1024)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cn = m.G1
	if cn == aW {
		p = ag
		q = L
		r = i
		s = aW
		goto a
	}
	j = cm
	goto z
A:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto B
C:
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	O = j
	ah = 1024
	ai = c
	aj = u
ak:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto al
	}
	aX = 0
am:
	if base.B2i32(cA == 0)|base.B2i32(aX == 0) != 0 {
		goto an
	}
	aY = O
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G1
	if cU == 1 {
		p = j
		q = L
		r = i
		s = 2
		goto a
	}
	Q = aZ
	goto D
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cw
	ah = cx
	ai = cy
	aj = cz
	goto ak
aq:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aZ = 0
	goto h
al:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aX = cH
	goto am
an:
	m.StepsLeft = b - 1
	cI = Fn450(m, O, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aq
	}
	aY = cI
	goto ao
ap:
	aZ = aY
	goto h
E:
	if Q != 0 {
		o = Q
		goto b
	}
	k = i << 10
	goto F
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = m.G0
	ak = cX - 16
	m.G0 = ak
	if R == 0 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
	if cY != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn9849(m, R)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ak + 16
	a3 = base.B2i32(uint32(k) <= uint32(l))
	if uint32(k) <= uint32(l) {
		ar = a3
		a7 = l
		goto Q
	}
	an = a3
	f = l << 1
	goto I
ar:
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a1 == 0 {
		goto as
	}
	w = a1
at:
	if w == 0 {
		S = w
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if c0 != 0 {
		S = w
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn4538(m, c1, R)
	a = m.M
	b = m.StepsLeft
	goto f
e:
	m.StepsLeft = b - 1
	c2 = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, c2, R)
	a = m.M
	b = m.StepsLeft
	goto f
as:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	am = 0
	if al == am {
		S = am
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if a2 == 0 {
		S = am
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	w = cZ
	goto at
J:
	m.StepsLeft = b - 1
	c4 = Fn4592(m, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		p = an
		q = f
		r = k
		s = 3
		goto a
	}
	n = c4
	goto K
L:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	goto M
N:
	c9 = m.G1
	if c9 == 2 {
		goto au
	}
	U = n
	ao = f
	ap = c
	aq = u
av:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aw
	}
	a4 = 0
ax:
	if base.B2i32(di == 0)|base.B2i32(a4 == 0) != 0 {
		goto ay
	}
	a5 = U
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dC = m.G1
	if dC == 1 {
		p = n
		q = f
		r = k
		s = 4
		goto a
	}
	x = a6
	goto O
au:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	df = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = de
	ao = df
	ap = dg
	aq = dh
	goto av
aB:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aq
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	a6 = 0
	goto i
aw:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a4 = dp
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn450(m, U, ao, ap, aq)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aB
	}
	a5 = dq
	goto az
aA:
	a6 = a5
	goto i
P:
	if x != 0 {
		o = x
		goto b
	}
	a0 = x
	l = f
	goto G
R:
	W = 0
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	X = c
aD:
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	as = W
aF:
	dT = m.G1
	a8 = 0
	if base.B2i32(dT == a8)|base.B2i32(as == a8) != 0 {
		goto aG
	}
	az = X
aH:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
aJ:
	ex = m.G1
	if ex == 0 {
		goto aK
	}
aL:
	eI = m.G1
	if eI == 1 {
		p = ar
		q = a7
		r = k
		s = 5
		goto a
	}
	goto S
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	X = dL
	goto aD
j:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bk
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bl
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bj
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bl
	goto aL
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	as = dS
	goto aF
aG:
	dU = m.G1
	if dU == 2 {
		goto aM
	}
	y = X
	a9 = W
	ba = W
aN:
	d2 = m.G1
	if d2 == 2 {
		goto aO
	}
	au = W
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	z = a9
	A = ba
aR:
	ed = m.G1
	if ed == 0 {
		goto aS
	}
	aw = y
aT:
	ee = m.G1
	bc = 0
	if base.B2i32(ee == bc)|base.B2i32(au == bc) != 0 {
		goto aU
	}
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	ax = aw
aX:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(au == 1) != 0 {
		goto aY
	}
	be = A
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eu = m.G1
	if eu == 1 {
		bj = X
		bk = 0
		goto j
	}
	az = bh
	goto aH
aM:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	d0 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	y = dZ
	a9 = d1
	ba = d0
	goto aN
l:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bg
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bf
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	bh = 0
	goto k
aO:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	au = d8
	goto aP
aQ:
	ea = m.G0
	bb = ea - 16
	m.G0 = bb
	eb = 18890484
	ec = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	z = bb
	A = ec
	goto aR
aS:
	if A != 0 {
		ax = y
		goto aX
	}
	if y != 0 {
		goto a1
	}
	av = 17013876
a2:
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	aw = av
	goto aT
a1:
	av = y
	goto a2
aU:
	m.StepsLeft = b - 1
	Fn4013(m, 16952056, z)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bf = aw
		bg = 0
		goto l
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	ei = Fn4092(m, A, ax)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ej = m.G1
	if ej == bd {
		bf = ax
		bg = bd
		goto l
	}
	be = ei
	goto aZ
a0:
	m.G0 = z + 16
	bh = be
	goto k
aI:
	m.StepsLeft = b - 1
	Fn4122(m, az)
	a = m.M
	b = m.StepsLeft
	bi = 1
	ew = m.G1
	if ew == bi {
		bj = az
		bk = bi
		goto j
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b
	return o
}
func Fn456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bT, bU, bV, bW, bX, v, bY, bZ, b0, b1, b2, aW, as, N, O int32
	var P, b3, b4, b5, b6, b7, b8, b9, i, ca, cb, Q, c, R, cc, aX int32
	var at, cd, ce, cf, cg, ch, aY, ci, cj, S, aZ, ck, cl, cm, cn, co int32
	var cp, cq, a0, cr, a1, j, a2, cs, ct, cu, a3, cv, cw, au, cx, a4 int32
	var cy, cz, cA, cB, cC, cD, cE, a5, cF, cG, cH, a6, cI, a7, cJ, cK int32
	var T, cL, av, cM, cN, cO, cP, cQ, aw, cR, cS, cT, U, a8, ax, cU int32
	var cV, cW, cX, cY, cZ, c0, V, c1, c2, a9, w, c3, ba, c4, c5, x int32
	var c6, W, c7, X, c8, c9, da, Y, db, bb, dc, dd, Z, de, df, dg int32
	var ay, dh, di, dj, az, aA, aB, dk, dl, dm, dn, do, dp, aC, dq, dr int32
	var ds, bc, dt, du, aa, bd, dv, dw, f, be, g, dx, bf, y, bg, bh int32
	var z, dy, bi, A, bj, bk, B, dz, aD, C, bl, bm, D, dA, bn, bo int32
	var d, e, h, dB, ab, aE, dC, bp, bq, br, bs, aF, aG, ac, l, n int32
	var ad, bt, dD, bu, bv, aH, E, ae, o, p, dE, af, dF, bw, dG, dH int32
	var dI, dJ, dK, aI, dL, dM, dN, ag, aJ, ah, dO, dP, dQ, dR, dS, dT int32
	var dU, aK, dV, bx, dW, dX, ai, dY, by, dZ, d0, bz, bA, d1, d2, d3 int32
	var d4, d5, d6, aL, d7, d8, d9, bB, ea, aM, eb, bC, bD, ec, F, aj int32
	var ed, ak, ee, ef, eg, eh, ei, aN, ej, ek, el, G, bE, bF, em, en int32
	var eo, ep, eq, er, es, H, et, eu, bG, bH, k, bI, I, ev, ew, ex int32
	var bJ, ey, ez, aO, eA, al, eB, J, eC, eD, bK, eE, am, eF, bL, eG int32
	var an, eH, eI, eJ, aP, eK, aQ, eL, eM, eN, ao, ap, aq, eO, eP, eQ int32
	var eR, eS, eT, aR, eU, eV, eW, bM, eX, ar, eY, bN, eZ, e0, bO, bP int32
	var aS, aT, aU, e1, bQ, aV, e2, e3, e4, bR, bS, e5, q, r, s, t int32
	var u, e6, e7, e8, e9, fa, fb, K, fc, fd, fe int32
	var ff int64
	L = 0
	bT = m.G1
	if bT == 2 {
		goto q
	}
	aW = l0
	as = l1
	N = L
	O = L
	P = L
r:
	b3 = m.G1
	if b3 == 2 {
		goto s
	}
	i = L
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	c = aW
	R = as
v:
	cc = m.G1
	aX = 0
	if base.B2i32(cc == aX)|base.B2i32(i == aX) != 0 {
		goto w
	}
	a7 = R
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	T = a7
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	du = m.G1
	if du == 0 {
		goto C
	}
	E = T
	ae = N
	o = O
	p = P
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	af = ae
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	aM = E
H:
	eb = m.G1
	if eb == 0 {
		goto I
	}
J:
	bC = aM
	bD = af
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	F = bC
	aj = bD
M:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ar = aj
O:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	aS = F
	aT = ar
	aU = o
S:
	e1 = m.G1
	if e1 == 0 {
		goto T
	}
	aV = aS
U:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
	bR = aV
W:
	bS = bR
X:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = bY
	as = b2
	N = bZ
	O = b0
	P = b1
	goto r
b:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = u
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = t
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	m.StepsLeft = b
	return 0
s:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	i = b9
	goto t
u:
	cb = m.G0
	Q = cb - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = as
	c = Q
	R = Q + 28
	goto v
w:
	at = 0
	cd = m.G1
	if cd == 2 {
		goto Z
	}
	S = R
	aZ = at
aa:
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	a0 = at
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	j = aZ
	a2 = at
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
ag:
	cu = m.G1
	a3 = 0
	if base.B2i32(cu == a3)|base.B2i32(a0 == a3) != 0 {
		goto ah
	}
	au = j
ai:
	cx = m.G1
	if cx == 0 {
		goto aj
	}
ak:
	a4 = au
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		q = R
		r = N
		s = O
		t = P
		u = 0
		goto b
	}
	a7 = a6
	goto x
Z:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	cj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	S = ci
	aZ = cj
	goto aa
an:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = j
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	a6 = 0
	goto f
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	a0 = cq
	goto ac
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	j = a1
	a2 = base.B2i32(a1 == 0)
	goto ae
af:
	if a2 != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if ct&31 == 5 {
		a4 = j
		goto al
	}
g:
	goto ag
ah:
	m.StepsLeft = b - 1
	cv = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto an
	}
	au = cv
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(S))) = au
	goto ak
am:
	a6 = a4
	goto f
y:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = cK
	goto z
A:
	av = 0
	cM = m.G1
	if cM == 2 {
		goto ao
	}
	U = T
	a8 = av
	ax = av
ap:
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	V = av
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	w = a8
at:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(V == ba) != 0 {
		goto au
	}
	x = U
av:
	c6 = m.G1
	if c6 != 0 {
		goto aw
	}
	W = base.B2i32(x == -1)
ax:
	c7 = m.G1
	if c7 == 0 {
		goto ay
	}
	Y = x
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(V == 1) != 0 {
		goto aA
	}
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	Z = Y
h:
	de = m.G1
	if de == 0 {
		goto aD
	}
	ay = Z
aE:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(V == 2) != 0 {
		goto aF
	}
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
i:
	bc = 1
	dt = m.G1
	if dt == bc {
		q = T
		r = N
		s = O
		t = P
		u = bc
		goto b
	}
	goto B
ao:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aw)))
	cS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	U = cR
	a8 = cT
	ax = cS
	goto ap
e:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aB
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aA
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	goto i
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	V = c0
	goto ar
as:
	c2 = m.G0
	a9 = c2 - 16
	m.G0 = a9
	w = a9
	goto at
au:
	m.StepsLeft = b - 1
	c4 = Fn3568(m, U)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		az = U
		aA = ax
		aB = 0
		goto e
	}
	x = c4
	goto av
aw:
	W = ax
	goto ax
ay:
	if W != 0 {
		da = *(*int32)(unsafe.Add(a, _consts[10]))
		Y = da
		goto az
	}
	if 3 <= uint32(x) {
		goto aI
	}
aJ:
	m.G0 = w + 16
	goto i
aI:
	m.StepsLeft = b - 1
	X = Fn3575(m, x)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if c8 != 1 {
		Z = X
		goto h
	}
	m.StepsLeft = b - 1
	c9 = Fn3565(m, X)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		Z = X
		goto h
	}
	goto aJ
aA:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dc = m.G1
	if dc == bb {
		az = Y
		aA = W
		aB = bb
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	df = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	dg = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = dg
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 16816984, w)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		az = ay
		aA = W
		aB = 2
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = aa + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if dv&32 != 0 {
		goto aK
	}
	f = bd
aL:
	be = 0
	g = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if f&3 == be {
		goto j
	}
	if g == 0 {
		goto j
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dx == 0 {
		goto aM
	}
	bf = 1
	y = g - bf
	bg = 0
	bh = base.B2i32(y != bg)
	z = f + bf
	if z&3 == bg {
		d = z
		e = y
		h = bh
		goto a
	}
	if y == 0 {
		d = z
		e = y
		h = bh
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dy == 0 {
		l = z
		n = y
		goto c
	}
	bi = 2
	A = g - bi
	bj = 0
	bk = base.B2i32(A != bj)
	B = f + bi
	if B&3 == bj {
		d = B
		e = A
		h = bk
		goto a
	}
	if A == 0 {
		d = B
		e = A
		h = bk
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dz == 0 {
		l = B
		n = A
		goto c
	}
	aD = 3
	C = g - aD
	bl = 0
	bm = base.B2i32(C != bl)
	D = f + aD
	if D&aD == bl {
		d = D
		e = C
		h = bm
		goto a
	}
	if C == 0 {
		d = D
		e = C
		h = bm
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dA == 0 {
		l = D
		n = C
		goto c
	}
	bn = 4
	bo = g - bn
	d = f + bn
	e = bo
	h = base.B2i32(bo != 0)
a:
	if h == 0 {
		goto k
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dB == 0 {
		aG = d
		ac = e
		goto l
	}
	if uint32(e) < 4 {
		aG = d
		ac = e
		goto l
	}
	ab = d
	aE = e
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	bp = dC ^ 0
	bq = -2139062144
	if (16843008-bp|bp)&bq != bq {
		l = ab
		n = aE
		goto c
	}
	br = 4
	bs = ab + br
	aF = aE - br
	if 3 < uint32(aF) {
		ab = bs
		aE = aF
		goto aN
	}
	aG = bs
	ac = aF
l:
	if ac == 0 {
		goto k
	}
	l = aG
	n = ac
c:
	ad = l
	bt = n
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 0 == dD {
		goto aP
	}
	bu = 1
	bv = bt - bu
	if bv != 0 {
		ad = ad + bu
		bt = bv
		goto aO
	}
k:
	aH = 0
aQ:
	E = aa
	ae = f
	o = aH
	p = base.B2i32(aH == 0)
	goto D
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = dw
	goto aL
j:
	d = f
	e = g
	h = base.B2i32(g != be)
	goto a
aM:
	l = f
	n = g
	goto c
aP:
	aH = ad
	goto aQ
E:
	if p != 0 {
		bC = E
		bD = ae
		goto K
	}
	af = o - ae
	goto F
G:
	bw = 0
	dG = m.G1
	if dG == 2 {
		goto aR
	}
	ag = E
	aJ = bw
	ah = af
aS:
	dO = m.G1
	if dO == 2 {
		goto aT
	}
	aK = bw
aU:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aK == bx) != 0 {
		goto aV
	}
	ai = ah
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aK == 1) != 0 {
		goto aX
	}
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ea = m.G1
	if ea == 1 {
		q = E
		r = af
		s = o
		t = p
		u = 2
		goto b
	}
	aM = bB
	goto H
aR:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aI)))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ag = dL
	aJ = dM
	ah = dN
	goto aS
n:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bA
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ag
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bz
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bB = 0
	goto m
aT:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aK = dU
	goto aU
aV:
	m.StepsLeft = b - 1
	dW = Fn7622(m, ag, aJ, ah)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bz = ah
		bA = 0
		goto n
	}
	ai = dW
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn7608(m, ai, ag)
	a = m.M
	b = m.StepsLeft
	by = 1
	dZ = m.G1
	if dZ == by {
		bz = ai
		bA = by
		goto n
	}
	goto aY
aZ:
	bB = ai
	goto m
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	goto J
L:
	F = c + 20
	aj = c + 28
	goto M
N:
	ak = 0
	ee = m.G1
	if ee == 2 {
		goto a0
	}
	G = aj
	bE = ak
	bF = ak
a1:
	em = m.G1
	if em == 2 {
		goto a2
	}
	H = ak
a3:
	et = m.G1
	if et == 0 {
		goto a4
	}
	k = bE
	bI = ak
	I = bF
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
a7:
	ex = m.G1
	bJ = 0
	if base.B2i32(ex == bJ)|base.B2i32(H == bJ) != 0 {
		goto a8
	}
	aO = k
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
bb:
	al = aO
bc:
	eB = m.G1
	if eB != 0 {
		goto bd
	}
	J = I + 12
be:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(H == 1) != 0 {
		goto bf
	}
	am = al
bg:
	eF = m.G1
	if eF == 0 {
		goto bh
	}
	an = am
bi:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(H == 2) != 0 {
		goto bj
	}
bk:
	eJ = m.G1
	if eJ == 0 {
		goto bl
	}
	aP = an
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	aQ = aP
bo:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(H == 3) != 0 {
		goto bp
	}
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eX = m.G1
	if eX == 1 {
		q = F
		r = aj
		s = o
		t = p
		u = 3
		goto b
	}
	ar = bM
	goto O
a0:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	ek = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	G = ej
	bE = ek
	bF = el
	goto a1
d:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aq
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ao
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = I
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	bM = 0
	goto o
a2:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	H = es
	goto a3
a4:
	eu = m.G0
	bG = eu - 16
	m.G0 = bG
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	k = bH
	bI = base.B2i32(bH == 0)
	I = bG
	goto a5
a6:
	if bI != 0 {
		goto p
	}
	if k&3 != 0 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)))
	if ew&31 == 5 {
		al = k
		goto bc
	}
p:
	goto a7
a8:
	m.StepsLeft = b - 1
	ey = Fn6094(m, k, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		ao = G
		ap = k
		aq = 0
		goto d
	}
	aO = ey
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	goto bb
bd:
	J = G
	goto be
bf:
	m.StepsLeft = b - 1
	eD = Fn7614(m, al, J)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eE = m.G1
	if eE == bK {
		ao = J
		ap = al
		aq = bK
		goto d
	}
	am = eD
	goto bg
bh:
	if am != 0 {
		aP = am
		goto bm
	}
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	eG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eG != 0 {
		aQ = bL
		goto bo
	}
	an = bL
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		ao = J
		ap = an
		aq = 2
		goto d
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = I + 16
	bM = aP
	goto o
bp:
	m.StepsLeft = b - 1
	Fn3993(m, aQ, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		ao = J
		ap = aQ
		aq = 3
		goto d
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bN = 1
	m.StepsLeft = b - 1
	Fn516(m, F, ar, 0, bN)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bN {
		q = F
		r = ar
		s = o
		t = p
		u = 4
		goto b
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = 2
	aS = bP
	aT = bO
	aU = base.B2i32(bO == bP)
	goto S
T:
	if aU != 0 {
		bS = aS
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	ff = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ff
	aV = bQ
	goto U
V:
	m.StepsLeft = b - 1
	e3 = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		q = aV
		r = aT
		s = aU
		t = p
		u = 5
		goto b
	}
	bR = e3
	goto W
Y:
	m.G0 = c + 32
	m.StepsLeft = b
	return bS
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, V, W, X, Y, Z, i, aa, ab, ac, ad, ae, b, e, d, z int32
	var A, af, ag, ah, ai, aj, ak, al, t, am, B, n, f, an, C, u int32
	var D, ao, ap, aq, E, F, G, H, I, j, J, K, ar, as, o, v int32
	var g, k, at, au, L, av, p, q, aw, N, ax, ay, O, w, az, aA int32
	var P, aB, Q, aC, h, r, x, aD, y, R, aE, aF, S, T, U, aG int32
	var aH, aI, aJ, aK, aL, l, aM, aN, aO int32
	s = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	b = l0
	e = l1
	d = l2
	z = s
	A = s
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = s
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	n = z
	f = A
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	o = e
	v = d
	g = n
	k = f
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	p = o
	q = v
n:
	aw = m.G1
	N = 0
	if base.B2i32(aw == N)|base.B2i32(t == N) != 0 {
		goto o
	}
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	O = p
	w = q
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	Q = b
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	h = Q
	r = w
	x = k
b:
	aD = m.G1
	if aD == 0 {
		goto v
	}
a:
	m.StepsLeft = c
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = aa
	e = ae
	d = ab
	z = ac
	A = ad
	goto f
c:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = U
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	m.StepsLeft = c
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto h
i:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	n = B
	f = base.I32_extend16_s(B)
	goto j
k:
	switch n {
	case 0:
		goto w
	case 1:
		h = b
		r = d
		x = f
		goto b
	case 2:
		goto x
	case 3:
		goto d
	default:
	}
	switch n - 65533 {
	case 0:
		goto d
	default:
	case 2:
		h = b
		r = d
		x = f
		goto b
	}
x:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	E = 0
	if E < f {
		goto y
	}
	F = E - d
z:
	if 0 < F {
		goto A
	}
	G = -2
B:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(H) < uint32(I) {
		goto C
	}
	j = I
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	J = e + 16
	K = j << 2
	if K != 0 {
		goto E
	}
F:
	if d == -10 {
		goto a
	}
	ar = base.B2i32(d == 10)
	if d == 10 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = base.B2i32(uint32(as) <= uint32(j))
	v = ar
	g = j
	k = J
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u < f {
		goto G
	}
	D = u - d
H:
	if 0 < D {
		goto I
	}
	ap = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ap)
	m.StepsLeft = c
	return
w:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	m.StepsLeft = c
	return
G:
	D = d
	goto H
I:
	ao = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ao)
	m.StepsLeft = c
	return
y:
	F = d
	goto z
A:
	G = 2
	goto B
C:
	j = H
	goto D
E:
	base.MemoryCopy(m, b+16, J, K)
	goto F
m:
	if o != 0 {
		O = o
		w = v
		goto r
	}
	if g != 0 {
		goto J
	}
	L = 0
K:
	av = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	p = av
	q = L
	goto n
J:
	au = *(*int32)(unsafe.Add(a, uint32(k+g<<2-4)))
	L = au
	goto K
o:
	m.StepsLeft = c - 1
	Fn545(m, b, g, q, p)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		S = p
		T = q
		U = 0
		goto c
	}
	goto p
q:
	m.StepsLeft = c
	return
s:
	m.StepsLeft = c - 1
	aA = Fn546(m, b, 0)
	a = m.M
	c = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		S = O
		T = w
		U = P
		goto c
	}
	Q = aA
	goto t
u:
	m.StepsLeft = c
	return
v:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	if y < x {
		goto L
	}
	R = y - r
M:
	if 0 < R {
		goto N
	}
	aF = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(aF)
	goto a
L:
	R = r
	goto M
N:
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(aE)
	m.StepsLeft = c
	return
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, n int32
	var I, c, v, aa, ab, ac, J, a1, a2, a3, a4, a5, a6, a7, i, a8 int32
	var a9, ad, ba, w, j, e, bb, bc, ae, af, bd, be, bf, bg, bh, ag int32
	var bi, bj, x, ah, bk, bl, bm, bn, bo, bp, bq, ai, br, bs, y, bt int32
	var aj, K, bu, bv, k, bw, ak, bx, al, by, bz, bA, bB, bC, bD, am int32
	var bE, bF, bG, an, bH, ao, ap, o, bI, bJ, L, bK, bL, z, bM, N int32
	var bN, A, bO, O, bP, bQ, bR, bS, bT, P, bU, bV, bW, B, aq, ar int32
	var bX, bY, bZ, b0, b1, b2, b3, as, b4, at, C, h, b5, au, Q, R int32
	var S, b6, av, b7, b8, D, b9, ca, aw, ax, ay, cb, az, cc, aA, cd int32
	var ce, cf, cg, ch, ci, T, cj, ck, cl, aB, cm, f, cn, co, aC, aD int32
	var p, E, aE, aF, cp, aG, cq, cr, cs, ct, cu, aH, cv, cw, F, aI int32
	var cx, U, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG, cH, V, cI, aK int32
	var cJ, cK, W, cL, cM, cN, cO, cP, cQ, aL, cR, cS, cT, aM, cU, X int32
	var cV, G, Y, cW, cX, cY, Z, cZ, aN, H, c0, c1, q, r, s, t int32
	var u, c2, c3, c4, c5, c6, c7, g, c8, c9, da int32
	l = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	n = l0
	I = l1
	c = l2
	v = l3
	aa = l
	ab = l
	ac = l
	J = l
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	i = l
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	w = aa
	j = ab
	e = ac
m:
	bb = m.G1
	if bb|w != 0 {
		goto n
	}
	ap = 1
	o = c<<(uint(ap)%32) | ap
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
q:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	z = n
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	N = z
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	A = N
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	f = j
y:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	p = aD
	E = aC
	aE = base.B2i32(uint32(aD) <= uint32(c))
A:
	if aE != 0 {
		goto B
	}
	aF = 1
C:
	if aF != 0 {
		goto D
	}
	H = p
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
b:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aT
	I = a0
	c = aU
	v = aV
	aa = aW
	ab = aX
	ac = aY
	J = aZ
	goto i
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = u
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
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
	i = a7
	goto k
l:
	a9 = m.G0
	ad = a9 - 16
	m.G0 = ad
	ba = *(*int32)(unsafe.Add(a, _consts[13]))
	w = base.B2i32(1073741823 < uint32(c))
	j = ba
	e = ad
	goto m
n:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(i == ae) != 0 {
		goto H
	}
	ao = w
I:
	o = ao
	goto o
H:
	af = 0
	bd = m.G1
	if bd == 2 {
		goto J
	}
	x = c
	ah = af
K:
	bk = m.G1
	if bk == 2 {
		goto L
	}
	ai = af
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	y = ah
O:
	bt = m.G1
	aj = 0
	if base.B2i32(bt == aj)|base.B2i32(ai == aj) != 0 {
		goto P
	}
	k = y
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		q = n
		r = c
		s = w
		t = j
		u = 0
		goto a
	}
	ao = an
	goto I
J:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = bi
	ah = bj
	goto K
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(am))) = x
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	an = 0
	goto c
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto M
N:
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	y = bs
	goto O
P:
	K = 1
	m.StepsLeft = b - 1
	bu = Fn3252(m, y, K, K)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == K {
		goto S
	}
	k = bu
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak&16384 != 0 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = x
	al = 1
U:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = al
	an = k
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(k))) = ak&-16744449 | 32768
	al = x
	goto U
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	goto q
r:
	L = 1
	m.StepsLeft = b - 1
	bK = Fn8625(m, n, j, L, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == L {
		q = n
		r = c
		s = o
		t = j
		u = L
		goto a
	}
	z = bK
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	N = base.B2i32(z == 2)
	goto u
v:
	if N != 0 {
		goto b
	}
	A = e + 12
	goto w
x:
	O = 0
	bP = m.G1
	if bP == 2 {
		goto V
	}
	B = A
	aq = O
	ar = O
W:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	as = O
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	C = aq
	h = ar
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	S = C
ac:
	b6 = m.G1
	av = 0
	if base.B2i32(b6 == av)|base.B2i32(as == av) != 0 {
		goto ad
	}
	D = h
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	aw = S
ag:
	ax = aw
	ay = D
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		q = A
		r = c
		s = o
		t = j
		u = 2
		goto a
	}
	f = aB
	goto y
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	B = bU
	aq = bW
	ar = bV
	goto W
aj:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(T))) = B
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	aB = 0
	goto d
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto Y
Z:
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	C = base.B2i32(at == 0)
	h = at
	goto aa
ab:
	if C != 0 {
		R = C
		goto e
	}
	au = h & 3
	if au != 0 {
		R = au
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&31 == 5 {
		ax = Q
		ay = h
		goto ah
	}
	R = Q
e:
	S = R
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aj
	}
	D = b7
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	aw = ca
	goto ag
ai:
	az = ay + 16
	if ax&8192 != 0 {
		goto ak
	}
	aA = az
al:
	aB = aA
	goto d
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cc
	goto al
z:
	p = A
	E = o
	aE = J
	goto A
B:
	aF = cn
	goto C
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 3) != 0 {
		goto am
	}
	X = E
an:
	cV = m.G1
	if cV == 0 {
		goto ao
	}
	G = p
	Y = c
ap:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 4) != 0 {
		goto aq
	}
	Z = G
ar:
	cZ = m.G1
	if cZ != 0 {
		goto as
	}
	aN = Z - f
at:
	H = aN
	goto E
am:
	aG = 0
	cq = m.G1
	if cq == 2 {
		goto au
	}
	F = E
	aI = aG
av:
	cx = m.G1
	if cx != 0 {
		goto aw
	}
	U = 0
ax:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto ay
	}
	aJ = aG
az:
	if base.B2i32(cy == 0)|base.B2i32(aJ == 0) != 0 {
		goto aA
	}
	V = F
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		q = p
		r = c
		s = E
		t = f
		u = 3
		goto a
	}
	X = aM
	goto an
aD:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = F
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = U
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aM = 0
	goto f
au:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	cw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	F = cv
	aI = cw
	goto av
aw:
	U = aI
	goto ax
ay:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aJ = cF
	goto az
aA:
	m.StepsLeft = b - 1
	cG = Fn3568(m, F)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aD
	}
	V = cG
	goto aB
aC:
	if V < 0 {
		W = U
		goto g
	}
	aK = V & 16777215
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if cJ <= aK {
		W = 0
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[16])))
	W = cK
g:
	aM = W
	goto f
ao:
	G = p + f
	Y = c + f
	goto ap
aq:
	m.StepsLeft = b - 1
	cX = Fn7109(m, X, f, Y, G)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		q = G
		r = Y
		s = X
		t = f
		u = 4
		goto a
	}
	Z = cX
	goto ar
as:
	aN = Z
	goto at
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	if H == 0 {
		goto b
	}
	base.MemoryCopy(m, I, f, H)
	goto b
G:
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bJ, bK, bL, bM, bN, e, bO, bP, bQ, bR, bS, bT, bU, bV, g int32
	var d, c, x, aG, aH, aI, Y, bW, bX, bY, bZ, b0, b1, b2, o, b3 int32
	var b4, aJ, aK, y, h, i, b5, z, Z, aa, ab, aL, p, q, aM, aN int32
	var aO, ac, ad, ae, aP, aQ, aR, aS, af, ag, ah, aT, r, s, aU, aV int32
	var aW, ai, aj, ak, aX, aY, aZ, a0, j, b6, al, am, b7, a1, a2, b8 int32
	var b9, ca, cb, cc, an, cd, ce, cf, A, ao, a3, cg, ch, ci, cj, ck int32
	var cl, cm, a4, cn, co, ap, cp, a5, cq, cr, a6, cs, ct, cu, cv, cw int32
	var cx, cy, aq, cz, cA, cB, a7, cC, t, cD, cE, B, cF, C, cG, a8 int32
	var D, cH, ar, k, a9, ba, bb, bc, as, bd, be, bf, at, bg, bh, cI int32
	var u, bi, cJ, E, v, cK, bj, cL, cM, cN, cO, cP, F, cQ, cR, cS int32
	var cT, G, au, av, bk, cU, cV, cW, cX, cY, cZ, c0, bl, c1, c2, aw int32
	var c3, bm, c4, c5, bn, c6, c7, c8, c9, da, db, dc, H, dd, de, df int32
	var bo, bp, dg, I, dh, di, J, dj, K, dk, bq, L, dl, ax, l, br int32
	var bs, bt, bu, ay, bv, bw, bx, az, by, bz, dm, w, bA, dn, N, O int32
	var do, bB, dp, dq, dr, ds, dt, P, du, dv, dw, dx, Q, aA, aB, bC int32
	var dy, dz, dA, dB, dC, dD, dE, bD, dF, dG, aC, dH, bE, dI, dJ, bF int32
	var dK, dL, dM, dN, dO, dP, dQ, R, dR, dS, dT, bG, dU, aD, dV, dW int32
	var aE, dX, bH, dY, dZ, d0, bI, aF, d1, S, T, U, V, W, X, d2 int32
	var d3, d4, d5, d6, d7, f, d8, d9, ea int32
	_ = dY
	n = 0
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	g = l0
	d = l1
	c = l2
	x = l3
	aG = n
	aH = n
	aI = n
	Y = n
n:
	bW = m.G1
	if bW == 2 {
		goto o
	}
	o = n
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	y = aG
	h = aH
	i = aI
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	al = x
	am = i
t:
	b7 = m.G1
	a1 = 0
	if base.B2i32(b7 == a1)|base.B2i32(o == a1) != 0 {
		goto u
	}
	t = am
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	E = y
	v = Y
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	I = d
z:
	dh = m.G1
	if dh == 0 {
		goto A
	}
	N = g
	O = E
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aD = N
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	aE = aD
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	d0 = m.G1
	if d0 != 0 {
		goto I
	}
	bI = -1
J:
	aF = bI
g:
	d1 = m.G1
	if d1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
	g = bO
	d = bV
	c = bP
	x = bQ
	aG = bR
	aH = bS
	aI = bT
	Y = bU
	goto n
b:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = X
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	m.StepsLeft = b
	return 0
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	o = b2
	goto p
q:
	b4 = m.G0
	aJ = b4 - 16
	m.G0 = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = aK - 70
	h = aJ
	i = aK
	goto r
s:
	switch y {
	case 0:
		af = i
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		j = i
		goto a
	case 14:
		Z = i
		goto i
	default:
	}
	z = i - 102
	switch z {
	case 0:
		af = z
		goto h
	default:
		j = z
	case 14:
		Z = z
		goto i
	}
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+256))
	al = b6
	am = j
	goto t
h:
	if x != 5 {
		j = af
		goto a
	}
	ag = c
	ah = 16872869
	aT = 5
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if s != 0 {
		goto M
	}
	aU = 0
N:
	if aU == 0 {
		goto O
	}
	if uint32((r-65)&255) < 26 {
		goto P
	}
	ai = r
Q:
	if uint32((s-65)&255) < 26 {
		goto R
	}
	aj = s
S:
	if ai == aj&255 {
		goto T
	}
	if base.I32_extend8_s(aj) < base.I32_extend8_s(ai) {
		goto U
	}
	aY = -1
V:
	aZ = aY
W:
	a0 = aZ
X:
	if a0 != 0 {
		j = af
		goto a
	}
	aF = 0
	goto g
i:
	if x != 4 {
		j = Z
		goto a
	}
	aa = c
	ab = 16866700
	aL = 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if q != 0 {
		goto Z
	}
	aM = 0
aa:
	if aM == 0 {
		goto ab
	}
	if uint32((p-65)&255) < 26 {
		goto ac
	}
	ac = p
ad:
	if uint32((q-65)&255) < 26 {
		goto ae
	}
	ad = q
af:
	if ac == ad&255 {
		goto ag
	}
	if base.I32_extend8_s(ad) < base.I32_extend8_s(ac) {
		goto ah
	}
	aQ = -1
ai:
	aR = aQ
aj:
	aS = aR
ak:
	if aS != 0 {
		j = Z
		goto a
	}
	aF = 1
	goto g
Z:
	aM = p
	goto aa
ab:
	if q&255 != 0 {
		goto al
	}
	aN = 0
am:
	if p != 0 {
		goto an
	}
	aO = aN
ao:
	aS = aO
	goto ak
al:
	aN = -1
	goto am
an:
	aO = 1
	goto ao
ac:
	ac = p | 32
	goto ad
ae:
	ad = q | 32
	goto af
ag:
	ae = 1
	aP = aL - ae
	if aP == 0 {
		aR = 0
		goto aj
	}
	aa = aa + ae
	ab = ab + ae
	aL = aP
	goto Y
ah:
	aQ = 1
	goto ai
M:
	aU = r
	goto N
O:
	if s&255 != 0 {
		goto ap
	}
	aV = 0
aq:
	if r != 0 {
		goto ar
	}
	aW = aV
as:
	a0 = aW
	goto X
ap:
	aV = -1
	goto aq
ar:
	aW = 1
	goto as
P:
	ai = r | 32
	goto Q
R:
	aj = s | 32
	goto S
T:
	ak = 1
	aX = aT - ak
	if aX == 0 {
		aZ = 0
		goto W
	}
	ag = ag + ak
	ah = ah + ak
	aT = aX
	goto L
U:
	aY = 1
	goto V
u:
	a2 = 0
	b8 = m.G1
	if b8 == 2 {
		goto at
	}
	A = 16815997
	ao = 24
	a3 = a2
au:
	cg = m.G1
	if cg == 2 {
		goto av
	}
	a4 = a2
aw:
	cn = m.G1
	if cn == 0 {
		goto ax
	}
	ap = a3
ay:
	cp = m.G1
	a5 = 0
	if base.B2i32(cp == a5)|base.B2i32(a4 == a5) != 0 {
		goto az
	}
	a6 = A
aA:
	cs = m.G1
	if cs == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cC = m.G1
	if cC == 1 {
		S = g
		T = d
		U = y
		V = am
		W = Y
		X = 0
		goto b
	}
	t = a7
	goto v
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	ce = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(an)+8))
	A = cd
	ao = ce
	a3 = cf
	goto au
aC:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a7 = 0
	goto j
av:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a4 = cm
	goto aw
ax:
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = co
	goto ay
az:
	m.StepsLeft = b - 1
	cq = Fn7552(m, ap, A, ao, 2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aC
	}
	a6 = cq
	goto aA
aB:
	a7 = a6
	goto j
w:
	if d&3 == 0 {
		k = d
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cE == 0 {
		goto aD
	}
	B = d + 1
	if B&3 == 0 {
		k = B
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cF == 0 {
		u = B
		goto d
	}
	C = d + 2
	if C&3 == 0 {
		k = C
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cG == 0 {
		u = C
		goto d
	}
	a8 = 3
	D = d + a8
	if D&a8 == 0 {
		k = D
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cH == 0 {
		u = D
		goto d
	}
	ar = d + 4
	if ar&3 != 0 {
		u = ar
		goto d
	}
	k = ar
c:
	a9 = k - 5
	ba = k - 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	as = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = as
		goto aE
	}
	bf = bc
	at = as
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cI != 0 {
		bf = bh
		at = at + bg
		goto aF
	}
	u = bh
d:
	bi = u - d
aG:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+156))
	E = bi
	v = cJ
	goto x
aD:
	bi = 0
	goto aG
y:
	bj = 0
	cL = m.G1
	if cL == 2 {
		goto aH
	}
	G = d
	au = E
	av = v
	bk = bj
aI:
	cU = m.G1
	if cU == 2 {
		goto aJ
	}
	bl = bj
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	aw = bk
aM:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(bl == bm) != 0 {
		goto aN
	}
	bn = G
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = 1
	dg = m.G1
	if dg == bp {
		S = g
		T = d
		U = E
		V = t
		W = v
		X = bp
		goto b
	}
	I = bo
	goto z
aH:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cQ
	au = cR
	av = cS
	bk = cT
	goto aI
aQ:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aw
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bo = 0
	goto k
aJ:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bl = c0
	goto aK
aL:
	c2 = *(*int32)(unsafe.Add(a, _consts[17]))
	aw = c2
	goto aM
aN:
	m.StepsLeft = b - 1
	c4 = Fn7527(m, aw, G, au, av)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aQ
	}
	bn = c4
	goto aO
aP:
	bo = bn
	goto k
A:
	if c&3 == 0 {
		l = c
		goto e
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if di == 0 {
		goto aR
	}
	J = c + 1
	if J&3 == 0 {
		l = J
		goto e
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dj == 0 {
		w = J
		goto f
	}
	K = c + 2
	if K&3 == 0 {
		l = K
		goto e
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dk == 0 {
		w = K
		goto f
	}
	bq = 3
	L = c + bq
	if L&bq == 0 {
		l = L
		goto e
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dl == 0 {
		w = L
		goto f
	}
	ax = c + 4
	if ax&3 != 0 {
		w = ax
		goto f
	}
	l = ax
e:
	br = l - 5
	bs = l - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 4
	bu = br + bt
	ay = bs + bt
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = ay
		goto aS
	}
	bx = bu
	az = ay
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	bz = bx + by
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dm != 0 {
		bx = bz
		az = az + by
		goto aT
	}
	w = bz
f:
	bA = w - c
aU:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+156))
	N = dn
	O = bA
	goto B
aR:
	bA = 0
	goto aU
C:
	bB = 0
	dp = m.G1
	if dp == 2 {
		goto aV
	}
	Q = c
	aA = O
	aB = N
	bC = bB
aW:
	dy = m.G1
	if dy == 2 {
		goto aX
	}
	bD = bB
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	aC = bC
a0:
	dH = m.G1
	bE = 0
	if base.B2i32(dH == bE)|base.B2i32(bD == bE) != 0 {
		goto a1
	}
	bF = Q
a2:
	dK = m.G1
	if dK == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dU = m.G1
	if dU == 1 {
		S = N
		T = I
		U = O
		V = t
		W = v
		X = 2
		goto b
	}
	aD = bG
	goto D
aV:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = du
	aA = dv
	aB = dw
	bC = dx
	goto aW
a4:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bG = 0
	goto l
aX:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bD = dE
	goto aY
aZ:
	dG = *(*int32)(unsafe.Add(a, _consts[17]))
	aC = dG
	goto a0
a1:
	m.StepsLeft = b - 1
	dI = Fn7527(m, aC, Q, aA, aB)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto a4
	}
	bF = dI
	goto a2
a3:
	bG = bF
	goto l
E:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	dW = *(*int32)(unsafe.Add(a, _consts[18]))
	aE = dW
	goto F
G:
	bH = 3
	m.StepsLeft = b - 1
	dY = Fn8625(m, al, aE, bH, h)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		S = aE
		T = I
		U = O
		V = t
		W = v
		X = bH
		goto b
	}
	goto H
I:
	bI = c
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return aF
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, aO, aP, aQ, aR, aS, aT, aU, N, h, b0, i, O int64
	var b, j, b1, aV, aW, aX, P, aY, aZ, a0, a1, a2, a3, a4, a5, Q int32
	var W, v, X, a6, Y, a7, Z, w, aa, k, ab, x, ac, y, ad, l int32
	var ae, a8, a9, ba, b2, bb, bc, bd, be, R, af, t, ag, z, ah, bf int32
	var ai, aj, ak, n, al, A, am, o, an, B, ao, bg, ap, bh, C, S int32
	var bi, b3, b4, bj, aq, ar, bk, bl, b5, bm, bn, bo, bp, b6, D, bq int32
	var br, bs, bt, bu, bv, bw, bx, T, as, E, at, by, au, bz, av, F int32
	var aw, p, ax, G, ay, H, az, q, aA, bA, bB, bC, b7, bD, bE, bF int32
	var bG, U, aB, u, aC, I, aD, bH, aE, aF, aG, r, aH, J, aI, s int32
	var aJ, K, aK, bI, aL, bJ, L, V, bK, b8, b9, bL, aM, aN, bM, bN int32
	var ca, bO, bP, bQ, bR, bS, d, f, g, bT, bU, bV, bW, bX, bY, bZ int32
	if l1 != 0 {
		e = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		aO = 56
		aP = 65280
		aQ = 40
		aR = 16711680
		aS = 24
		aT = 4278190080
		aU = 8
		N = e<<(uint(aO)%64) | e&aP<<(uint(aQ)%64) | (e&aR<<(uint(aS)%64) | e&aT<<(uint(aU)%64)) | (int64(uint64(e)>>(uint(aU)%64))&aT | int64(uint64(e)>>(uint(aS)%64))&aR | (int64(uint64(e)>>(uint(aQ)%64))&aP | int64(uint64(e)>>(uint(aO)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
		b = l0 + 40
		j = int32(uint32(base.I32_wrap_i64(e))>>3) & 63
		if j != 0 {
			b1 = 128
			*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(b1)
			aV = j + 1
			if uint32(j) <= 55 {
				aW = 55 - j
				if aW == 0 {
					O = N
				} else {
					base.MemoryFill(m, b+aV, int32(0), aW)
					O = N
				}
			} else {
				if j == 63 {
				} else {
					aX = j ^ 63
					if aX == 0 {
					} else {
						base.MemoryFill(m, b+aV, int32(0), aX)
					}
				}
				P = l0 + 40
				aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
				W = a0
				X = 0
				Y = aY
				Z = a2
				aa = a3
				ab = aZ
				ac = a1
				ad = a4
				ae = a5
				Q = W
				v = X
				a6 = Y
				a7 = Z
				w = aa
				k = ab
				x = ac
				y = ad
				l = ae
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					a8 = *(*int32)(unsafe.Add(a, uint32(b+v)))
					a9 = 16711935
					ba = base.I32_rotr(a8&a9, int32(8)) | base.I32_rotr(a8, int32(24))&a9
					*(*int32)(unsafe.Add(a, uint32(l0+v+40))) = ba
					b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
					bb = b2 + (a7 + (base.I32_rotl(k, int32(26)) ^ base.I32_rotl(k, int32(21)) ^ base.I32_rotl(k, int32(7))) + (x ^ (x^Q)&k) + ba)
					bc = bb + (base.I32_rotl(l, int32(30)) ^ base.I32_rotl(l, int32(19)) ^ base.I32_rotl(l, int32(10)) + (l&(y^w) ^ w&y))
					bd = a6 + bb
					be = v + 4
					if be != 64 {
						W = k
						X = be
						Y = w
						Z = x
						aa = y
						ab = bd
						ac = Q
						ad = l
						ae = bc
						Q = W
						v = X
						a6 = Y
						a7 = Z
						w = aa
						k = ab
						x = ac
						y = ad
						l = ae
						continue
					}
					break
					break
				}
				af = k
				ag = 30
				ah = l
				ai = x
				ak = 17313232
				al = bd
				am = Q
				an = bc
				ao = y
				ap = w
				R = af
				t = ag
				z = ah
				bf = ai
				aj = ak
				n = al
				A = am
				o = an
				B = ao
				bg = ap
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					bh = 14
					C = 15
					S = 2
					bi = P + (t-bh)&C<<(uint(S)%32)
					b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
					b4 = *(*int32)(unsafe.Add(a, uint32(P+(t-5)&C<<(uint(S)%32))))
					bj = 13
					aq = *(*int32)(unsafe.Add(a, uint32(P+(t-bj)&C<<(uint(S)%32))))
					ar = *(*int32)(unsafe.Add(a, uint32(P+t&C<<(uint(S)%32))))
					bk = 10
					bl = b3 + (b4 + (base.I32_rotl(aq, int32(25)) ^ base.I32_rotl(aq, bh) ^ int32(uint32(aq)>>3)) + (base.I32_rotl(ar, C) ^ base.I32_rotl(ar, bj) ^ int32(uint32(ar)>>(uint(bk)%32))))
					*(*int32)(unsafe.Add(a, uint32(bi))) = bl
					b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
					bm = b5 + (bf + (base.I32_rotl(n, int32(26)) ^ base.I32_rotl(n, int32(21)) ^ base.I32_rotl(n, int32(7))) + (A ^ (A^R)&n)) + bl
					bn = base.I32_rotl(o, int32(30)) ^ base.I32_rotl(o, int32(19)) ^ base.I32_rotl(o, bk) + (o&(z^B) ^ z&B) + bm
					bo = bm + bg
					bp = t + 1
					if bp != 78 {
						af = n
						ag = bp
						ah = o
						ai = A
						ak = aj + 4
						al = bo
						am = R
						an = bn
						ao = z
						ap = B
						R = af
						t = ag
						z = ah
						bf = ai
						aj = ak
						n = al
						A = am
						o = an
						B = ao
						bg = ap
						continue
					}
					break
					break
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A + a2
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R + a1
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + a0
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bo + aZ
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + aY
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + a3
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + a4
				*(*int32)(unsafe.Add(a, uint32(l0))) = bn + a5
				h = 0
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
				*(*int64)(unsafe.Add(a, uint32(b))) = h
				b0 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				O = b0
			}
		} else {
			i = 0
			*(*int64)(unsafe.Add(a, uint32(b))) = i
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
			b6 = 128
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b6)
			O = N
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+96)) = O
		D = l0 + 40
		bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		bx = *(*int32)(unsafe.Add(a, uint32(l0)))
		as = bs
		at = 0
		au = bq
		av = bu
		aw = bv
		ax = br
		ay = bt
		az = bw
		aA = bx
		T = as
		E = at
		by = au
		bz = av
		F = aw
		p = ax
		G = ay
		H = az
		q = aA
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			bA = *(*int32)(unsafe.Add(a, uint32(D+E)))
			bB = 16711935
			bC = base.I32_rotr(bA&bB, int32(8)) | base.I32_rotr(bA, int32(24))&bB
			*(*int32)(unsafe.Add(a, uint32(l0+E+40))) = bC
			b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
			bD = b7 + (bz + (base.I32_rotl(p, int32(26)) ^ base.I32_rotl(p, int32(21)) ^ base.I32_rotl(p, int32(7))) + (G ^ (G^T)&p) + bC)
			bE = bD + (base.I32_rotl(q, int32(30)) ^ base.I32_rotl(q, int32(19)) ^ base.I32_rotl(q, int32(10)) + (q&(H^F) ^ F&H))
			bF = by + bD
			bG = E + 4
			if bG != 64 {
				as = p
				at = bG
				au = F
				av = G
				aw = H
				ax = bF
				ay = T
				az = q
				aA = bE
				T = as
				E = at
				by = au
				bz = av
				F = aw
				p = ax
				G = ay
				H = az
				q = aA
				continue
			}
			break
			break
		}
		aB = p
		aC = 30
		aD = q
		aE = G
		aG = 17313232
		aH = bF
		aI = T
		aJ = bE
		aK = H
		aL = F
		U = aB
		u = aC
		I = aD
		bH = aE
		aF = aG
		r = aH
		J = aI
		s = aJ
		K = aK
		bI = aL
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			bJ = 14
			L = 15
			V = 2
			bK = D + (u-bJ)&L<<(uint(V)%32)
			b8 = *(*int32)(unsafe.Add(a, uint32(bK)))
			b9 = *(*int32)(unsafe.Add(a, uint32(D+(u-5)&L<<(uint(V)%32))))
			bL = 13
			aM = *(*int32)(unsafe.Add(a, uint32(D+(u-bL)&L<<(uint(V)%32))))
			aN = *(*int32)(unsafe.Add(a, uint32(D+u&L<<(uint(V)%32))))
			bM = 10
			bN = b8 + (b9 + (base.I32_rotl(aM, int32(25)) ^ base.I32_rotl(aM, bJ) ^ int32(uint32(aM)>>3)) + (base.I32_rotl(aN, L) ^ base.I32_rotl(aN, bL) ^ int32(uint32(aN)>>(uint(bM)%32))))
			*(*int32)(unsafe.Add(a, uint32(bK))) = bN
			ca = *(*int32)(unsafe.Add(a, uint32(aF)))
			bO = ca + (bH + (base.I32_rotl(r, int32(26)) ^ base.I32_rotl(r, int32(21)) ^ base.I32_rotl(r, int32(7))) + (J ^ (J^U)&r)) + bN
			bP = base.I32_rotl(s, int32(30)) ^ base.I32_rotl(s, int32(19)) ^ base.I32_rotl(s, bM) + (s&(I^K) ^ I&K) + bO
			bQ = bO + bI
			bR = u + 1
			if bR != 78 {
				aB = r
				aC = bR
				aD = s
				aE = J
				aG = aF + 4
				aH = bQ
				aI = U
				aJ = bP
				aK = I
				aL = K
				U = aB
				u = aC
				I = aD
				bH = aE
				aF = aG
				r = aH
				J = aI
				s = aJ
				K = aK
				bI = aL
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J + bu
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U + bt
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + bs
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bQ + br
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + bq
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I + bv
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + bw
		*(*int32)(unsafe.Add(a, uint32(l0))) = bP + bx
		bS = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = 16711935
		f = 8
		g = 24
		*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(bS&d, f) | base.I32_rotr(bS, g)&d
		bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(bT&d, f) | base.I32_rotr(bT, g)&d
		bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.I32_rotr(bU&d, f) | base.I32_rotr(bU, g)&d
		bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_rotr(bV&d, f) | base.I32_rotr(bV, g)&d
		bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = base.I32_rotr(bW&d, f) | base.I32_rotr(bW, g)&d
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_rotr(bX&d, f) | base.I32_rotr(bX, g)&d
		bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = base.I32_rotr(bY&d, f) | base.I32_rotr(bY, g)&d
		bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = base.I32_rotr(bZ&d, f) | base.I32_rotr(bZ, g)&d
	} else {
	}
	base.MemoryFill(m, l0, int32(0), int32(104))
	m.StepsLeft = c
	return 1
}
func Fn1024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aR, aS, aT, aU, aV, x, aW, aX, aY, aZ, c, y, o, ab, a0 int32
	var a1, a2, a3, a4, a5, a6, d, a7, a8, P, p, a9, ac, ad, ba, bb int32
	var bc, bd, be, bf, bg, e, bh, bi, bj, bk, bl, bm, bn, Q, bo, R int32
	var bp, bq, ae, af, ag, S, br, ah, bs, bt, bu, ai, bv, bw, aj, bx int32
	var by, bz, bA, bB, ak, bC, bD, bE, bF, bG, al, bH, am, bI, z, bJ int32
	var T, bK, bL, bM, bN, bO, an, bP, bQ, A, ao, bR, bS, bT, bU, bV int32
	var bW, bX, ap, bY, aq, g, ar, bZ, b0, b1, as, b2, b3, U, b4, at int32
	var b5, b6, b7, b8, b9, ca, cb, au, cc, cd, ce, av, aw, cf, ax, cg int32
	var t, ch, V, W, q, B, ci, ay, cj, ck, cl, C, cm, cn, co, cp int32
	var cq, D, cr, cs, ct, cu, f, r, u, az, cv, cw, cx, cy, cz, cA int32
	var cB, X, cC, s, cD, cE, aA, aB, aC, E, F, cF, Y, aD, cG, aE int32
	var cH, cI, cJ, aF, cK, aG, G, H, cL, cM, Z, cN, aH, cO, cP, aI int32
	var aJ, aK, aL, cQ, cR, cS, cT, cU, cV, I, cW, cX, cY, aM, cZ, h int32
	var c0, J, c1, aN, i, K, c2, c3, c4, c5, c6, aO, L, c7, v, w int32
	var c8, c9, da, aP, aQ, db, dc, aa, dd, de, df, j, k, l, n, dg int32
	var dh, di, dj, dk, dl, N, dm, dn, do int32
	O = 0
	aR = m.G1
	if aR == 2 {
		goto l
	}
	c = l0
	y = l1
	o = O
	ab = O
m:
	a0 = m.G1
	if a0 == 2 {
		goto n
	}
	d = O
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	p = ab
q:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
	am = y
s:
	bI = m.G1
	if bI != 0 {
		goto t
	}
	z = p + 12
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	ax = z
w:
	cg = m.G1
	if cg != 0 {
		goto x
	}
	t = base.B2i32(c == 0)
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	q = t
	B = o
A:
	ci = m.G1
	if q != 0 {
		goto B
	}
	ay = 1
C:
	if ay != 0 {
		goto D
	}
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	h = B
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	i = q
	K = h
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
K:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	aO = i
O:
	L = aO
e:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	v = L
	w = K
b:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	aP = v
	aQ = w
T:
	db = m.G1
	if db == 0 {
		goto U
	}
	aa = c
V:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aW
	y = aZ
	o = aX
	ab = aY
	goto m
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	m.StepsLeft = b
	return 0
n:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d = a6
	goto o
p:
	a8 = m.G0
	P = a8 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = y
	p = P
	goto q
r:
	ad = 0
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	e = c
aa:
	bh = m.G1
	if bh == 2 {
		goto ab
	}
	Q = ad
ac:
	bo = m.G1
	if bo != 0 {
		goto ad
	}
	R = base.B2i32(e == 0)
ae:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto af
	}
	if R != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae&2048 != 0 {
		goto c
	}
	af = base.B2i32(ae&16415 != 16389)
ag:
	if af != 0 {
		goto ah
	}
	ag = 1
ai:
	S = 0
	br = m.G1
	if base.B2i32(br == S)|base.B2i32(Q == S) != 0 {
		goto aj
	}
	ah = S
ak:
	if ah != 0 {
		goto al
	}
am:
	bt = m.G1
	if bt == 0 {
		goto an
	}
c:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(Q == 1) != 0 {
		goto ao
	}
ap:
	bw = m.G1
	if bw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = m.G1
	if bH == 1 {
		j = c
		k = y
		l = o
		n = 0
		goto a
	}
	am = al
	goto s
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto aa
g:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aj
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + ak
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = e
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ak
	al = 0
	goto f
ab:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Q = bn
	goto ac
ad:
	R = ad
	goto ae
af:
	af = R
	goto ag
ah:
	ag = bp
	goto ai
aj:
	ah = ag
	goto ak
al:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		aj = 0
		goto g
	}
	goto am
an:
	al = e
	goto f
ao:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bv = m.G1
	if bv == ai {
		aj = ai
		goto g
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = am
	goto u
v:
	T = 0
	bK = m.G1
	if bK == 2 {
		goto ar
	}
	A = z
	ao = T
as:
	bR = m.G1
	if bR == 2 {
		goto at
	}
	ap = T
au:
	bY = m.G1
	if bY == 0 {
		goto av
	}
	g = ao
	ar = T
aw:
	bZ = m.G1
	if bZ == 0 {
		goto ax
	}
ay:
	b1 = m.G1
	as = 0
	if base.B2i32(b1 == as)|base.B2i32(ap == as) != 0 {
		goto az
	}
	U = g
aA:
	b4 = m.G1
	if b4 == 0 {
		goto aB
	}
aC:
	at = U
aD:
	b5 = m.G1
	if b5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = 1
	cf = m.G1
	if cf == aw {
		j = c
		k = z
		l = o
		n = aw
		goto a
	}
	ax = av
	goto w
ar:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = bP
	ao = bQ
	goto as
aF:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	av = 0
	goto h
at:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ap = bX
	goto au
av:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aq
	ar = base.B2i32(aq == 0)
	goto aw
ax:
	if ar != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b0&31 == 5 {
		at = g
		goto aD
	}
i:
	goto ay
az:
	m.StepsLeft = b - 1
	b2 = Fn6094(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto aF
	}
	U = b2
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	goto aC
aE:
	av = at
	goto h
x:
	t = ax
	goto y
z:
	if t != 0 {
		v = t
		w = o
		goto b
	}
	if c&3 != 0 {
		v = t
		w = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = V & 2048
	if W != 0 {
		v = V
		w = W
		goto b
	}
	q = base.B2i32(V&16415 != 16389)
	B = W
	goto A
B:
	ay = ci
	goto C
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 2) != 0 {
		goto aG
	}
aH:
	goto E
aG:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = c
		k = q
		l = B
		n = 2
		goto a
	}
	goto aH
F:
	C = 0
	cm = m.G1
	if cm == 2 {
		goto aI
	}
	f = c
	r = 17317276
	u = C
	az = C
aJ:
	cv = m.G1
	if cv == 2 {
		goto aK
	}
	X = C
aL:
	cC = m.G1
	if cC != 0 {
		goto aM
	}
	s = base.B2i32(f == 0)
aN:
	cD = m.G1
	if cD == 0 {
		goto aO
	}
	aC = C
	E = u
	F = s
aP:
	cF = m.G1
	if cF == 0 {
		goto aQ
	}
aR:
	cG = m.G1
	aE = 0
	if base.B2i32(cG == aE)|base.B2i32(X == aE) != 0 {
		goto aS
	}
aT:
	cI = m.G1
	if cI == 0 {
		goto aU
	}
aV:
	cJ = m.G1
	if cJ == 0 {
		goto aW
	}
	G = E
	H = F
d:
	cL = m.G1
	if cL == 0 {
		goto aX
	}
	Z = r
aY:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(X == 1) != 0 {
		goto aZ
	}
a0:
	cP = m.G1
	if cP == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = q
		l = B
		n = 3
		goto a
	}
	h = aM
	goto G
aI:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f = cr
	r = cs
	u = cu
	az = ct
	goto aJ
k:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aL
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aJ
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aM = 0
	goto j
aK:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	X = cB
	goto aL
aM:
	s = az
	goto aN
aO:
	if s != 0 {
		G = u
		H = s
		goto d
	}
	if f&3 != 0 {
		G = u
		H = s
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if cE&31 != 12 {
		G = u
		H = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = aA & -2
	aC = aB
	E = aA
	F = aB
	goto aP
aQ:
	Y = aC
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == Y {
		goto aV
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aD != 0 {
		Y = aD
		goto a2
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4019(m, F, r)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aI = r
		aJ = E
		aK = F
		aL = 0
		goto k
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	aF = f + 20
	if E&1 != 0 {
		goto a3
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cK
a4:
	aM = aG
	goto j
a3:
	aG = aF
	goto a4
aX:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = cM
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4020(m, f, Z)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cO = m.G1
	if cO == aH {
		aI = Z
		aJ = G
		aK = H
		aL = aH
		goto k
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if h == 0 {
		aP = q
		aQ = h
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if c1&2048 != 0 {
		goto a5
	}
	aN = 3
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aN
	i = J
	K = base.B2i32(J == 0)
	goto I
a5:
	aN = 1
	goto a6
J:
	if K != 0 {
		L = i
		goto e
	}
	if i&3 != 0 {
		L = i
		goto e
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn4467(m, c, i)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = c
		k = i
		l = K
		n = 4
		goto a
	}
	goto M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aO = c6
	goto O
P:
	m.G0 = p + 16
	m.StepsLeft = b
	return L
Q:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = c
		k = v
		l = w
		n = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dc = *(*int32)(unsafe.Add(a, _consts[20]))
	aa = dc
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = aa
		k = aP
		l = aQ
		n = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bj, bk, bl, bm, bn, w, bo, bp, bq, br, bs, o, g, x, aB int32
	var aC, bt, bu, bv, bw, bx, by, bz, h, bA, bB, aa, aD, bC, ab, aE int32
	var bD, bE, S, p, bF, bG, ac, aF, bH, aG, bI, bJ, aH, bK, y, bL int32
	var aI, ad, bM, bN, bO, bP, bQ, s, bR, bS, bT, bU, bV, bW, T, ae int32
	var af, ag, ah, aJ, bX, bY, bZ, b0, b1, b2, b3, aK, b4, b5, ai, b6 int32
	var aL, b7, b8, aM, b9, ca, cb, cc, cd, ce, cf, t, cg, ch, ci, aN int32
	var cj, aj, ck, e, aO, cl, f, cm, cn, aP, co, aQ, cp, aR, cq, z int32
	var cr, aS, cs, ct, cu, cv, cw, aT, cx, cy, c, aU, cz, cA, cB, cC int32
	var cD, cE, cF, u, cG, A, cH, ak, B, cI, aV, al, cJ, aW, cK, cL int32
	var cM, aX, cN, q, cO, cP, cQ, aY, cR, C, cS, cT, cU, am, cV, cW int32
	var U, cX, cY, cZ, an, ao, c0, c1, ap, c2, c3, c4, D, E, F, c5 int32
	var c6, c7, c8, c9, da, aZ, db, dc, dd, a0, de, V, df, dg, dh, G int32
	var di, a1, a2, aq, H, dj, dk, dl, a3, dm, I, dn, a4, do, dp, dq int32
	var dr, ds, a5, dt, du, d, a6, dv, dw, dx, dy, dz, dA, dB, v, dC int32
	var J, dD, ar, K, dE, a7, as, dF, a8, dG, dH, dI, a9, dJ, r, dK int32
	var dL, dM, ba, dN, L, dO, dP, dQ, at, dR, dS, W, dT, dU, dV, au int32
	var av, dW, dX, aw, dY, dZ, d0, N, O, P, d1, d2, d3, d4, d5, d6 int32
	var bb, d7, d8, d9, bc, ea, X, eb, ec, ed, Q, ee, bd, be, ax, ay int32
	var Y, az, ef, bf, bg, bh, bi, eg, eh, aA, ei, ej, ek, i, j, k int32
	var l, n, el, em, en, eo, ep, eq, R, er, es, et int32
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto l
	}
	o = l0
	g = l1
	x = l2
	aB = Z
	aC = Z
m:
	bt = m.G1
	if bt == 2 {
		goto n
	}
	h = Z
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	S = aB
	p = aC
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	y = S
s:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(h == aI) != 0 {
		goto t
	}
	aj = x
u:
	ck = m.G1
	if ck == 0 {
		ax = o
		ay = g
		Y = aj
		az = y
		goto f
	}
	e = aj
	aO = y
v:
	cl = m.G1
	if cl != 0 {
		goto w
	}
	f = p + 4
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aQ = o
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	z = aQ
B:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	V = g
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	G = V
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	a2 = z
H:
	aq = a2
	H = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	a3 = aq
K:
	dm = m.G1
	if dm != 0 {
		goto L
	}
	I = p + 4
M:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	X = H
O:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	Q = X
Q:
	ee = m.G1
	if ee == 0 {
		goto R
	}
	be = I
S:
	ax = be
	ay = Q
	Y = e
	az = f
f:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bf = ax
	bg = ay
	bh = Y
	bi = az
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aA = bf
W:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	br = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = bo
	g = bs
	x = bp
	aB = bq
	aC = br
	goto m
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = n
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = p
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 20
	m.StepsLeft = b
	return 0
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto o
p:
	bB = m.G0
	aa = 16
	aD = bB - aa
	m.G0 = aD
	bC = m.G0
	ab = bC - aa
	m.G0 = ab
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aE
	bD = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bE = Fn8588(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aa
	S = base.B2i32(bE != 0)
	p = aD
	goto q
r:
	if S != 0 {
		e = x
		aO = S
		goto v
	}
	bG = m.G0
	ac = bG - 16
	m.G0 = ac
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aF
	bH = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn8605(m, bH)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto aa
	}
	aH = 0
ab:
	m.G0 = ac + 16
	m.StepsLeft = b - 1
	bK = Fn7945(m, aH)
	a = m.M
	b = m.StepsLeft
	y = bK
	goto s
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	aH = bJ
	goto ab
t:
	ad = 0
	bM = m.G1
	if bM == 2 {
		goto ac
	}
	T = x
	ae = y
	af = o
	ag = g
	ah = ad
	aJ = ad
ad:
	bX = m.G1
	if bX == 2 {
		goto ae
	}
	aK = ad
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	ai = aJ
ah:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(aK == aL) != 0 {
		goto ai
	}
	aM = T
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cj = m.G1
	if cj == 1 {
		i = o
		j = g
		k = x
		l = y
		n = 0
		goto a
	}
	aj = aN
	goto u
ac:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	T = bR
	ae = bS
	af = bT
	ag = bU
	ah = bV
	aJ = bW
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ai
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aN = 0
	goto g
ae:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aK = b3
	goto af
ag:
	m.StepsLeft = b - 1
	b5 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ai = b5
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn3843(m, T, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto al
	}
	aM = b7
	goto aj
ak:
	aN = aM
	goto g
w:
	f = aO
	goto x
y:
	m.StepsLeft = b - 1
	cn = Fn1074(m, e, f, o, g)
	a = m.M
	b = m.StepsLeft
	aP = 1
	co = m.G1
	if co == aP {
		i = o
		j = g
		k = e
		l = f
		n = aP
		goto a
	}
	aQ = cn
	goto z
A:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = base.B2i32(aR == 0)
	if aR == 0 {
		bf = cq
		bg = g
		bh = e
		bi = f
		goto U
	}
	z = p + 4
	goto B
C:
	aS = 0
	cs = m.G1
	if cs == 2 {
		goto am
	}
	c = e
	aU = aS
an:
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	u = aS
ap:
	cG = m.G1
	if cG != 0 {
		goto aq
	}
	A = base.B2i32(c == 0)
ar:
	cH = m.G1
	if cH == 0 {
		goto as
	}
	B = A
at:
	cI = m.G1
	if B != 0 {
		goto au
	}
	aV = 1
av:
	al = 0
	cJ = m.G1
	if base.B2i32(cJ == al)|base.B2i32(u == al) != 0 {
		goto aw
	}
	aW = al
ax:
	if aW != 0 {
		goto ay
	}
az:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 1) != 0 {
		goto aA
	}
	q = B
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	C = q
d:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(u == 2) != 0 {
		goto aD
	}
aE:
	cU = m.G1
	if cU == 0 {
		goto aF
	}
	am = C
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	U = c
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(u == 3) != 0 {
		goto aJ
	}
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
	an = U
	ao = am
h:
	c0 = m.G1
	if c0 == 0 {
		goto aM
	}
	ap = an
aN:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 4) != 0 {
		goto aO
	}
aP:
	c4 = m.G1
	if c4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		i = z
		j = g
		k = e
		l = f
		n = 2
		goto a
	}
	V = a0
	goto D
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aT)))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c = cx
	aU = cy
	goto an
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = F
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = D
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = E
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	a0 = 0
	goto i
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	u = cF
	goto ap
aq:
	A = aU
	goto ar
as:
	if A != 0 {
		C = A
		goto d
	}
	if c&3 != 0 {
		C = A
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&2048 != 0 {
		C = ak
		goto d
	}
	B = base.B2i32(ak&16415 != 16389)
	goto at
au:
	aV = cI
	goto av
aw:
	aW = aV
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		D = c
		E = B
		F = 0
		goto b
	}
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn4021(m, c, 17317276)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cN = m.G1
	if cN == aX {
		D = c
		E = B
		F = aX
		goto b
	}
	q = cM
	goto aB
aC:
	if q == 0 {
		am = q
		goto aG
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cP&1 == 0 {
		an = c
		ao = q
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	cR = base.B2i32(aY&1 == 0)
	if aY&1 == 0 {
		an = cR
		ao = q
		goto h
	}
	a0 = q
	goto i
aD:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		D = c
		E = C
		F = 2
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cW = *(*int32)(unsafe.Add(a, _consts[20]))
	U = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		D = U
		E = am
		F = 3
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	c1 = *(*int32)(unsafe.Add(a, _consts[20]))
	ap = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		D = ap
		E = ao
		F = 4
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	dg = Fn1075(m, z, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = z
		j = V
		k = e
		l = f
		n = 3
		goto a
	}
	G = dg
	goto F
G:
	a1 = base.B2i32(G == 2)
	if G == 2 {
		ax = a1
		ay = G
		Y = e
		az = f
		goto f
	}
	a2 = a1
	goto H
J:
	m.StepsLeft = b - 1
	dk = Fn8777(m, H)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = aq
		j = H
		k = e
		l = f
		n = 4
		goto a
	}
	a3 = dk
	goto K
L:
	I = a3
	goto M
N:
	a4 = 0
	do = m.G1
	if do == 2 {
		goto aR
	}
	d = e
	a6 = a4
aS:
	dv = m.G1
	if dv == 2 {
		goto aT
	}
	v = a4
aU:
	dC = m.G1
	if dC != 0 {
		goto aV
	}
	J = base.B2i32(d == 0)
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	K = J
aY:
	dE = m.G1
	if K != 0 {
		goto aZ
	}
	a7 = 1
a0:
	as = 0
	dF = m.G1
	if base.B2i32(dF == as)|base.B2i32(v == as) != 0 {
		goto a1
	}
	a8 = as
a2:
	if a8 != 0 {
		goto a3
	}
a4:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(v == 1) != 0 {
		goto a5
	}
	r = K
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	L = r
e:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(v == 2) != 0 {
		goto a8
	}
a9:
	dQ = m.G1
	if dQ == 0 {
		goto ba
	}
	at = L
bb:
	dR = m.G1
	if dR == 0 {
		goto bc
	}
	W = d
bd:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(v == 3) != 0 {
		goto be
	}
bf:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
	au = W
	av = at
j:
	dW = m.G1
	if dW == 0 {
		goto bh
	}
	aw = au
bi:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(v == 4) != 0 {
		goto bj
	}
bk:
	d0 = m.G1
	if d0 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ea = m.G1
	if ea == 1 {
		i = I
		j = H
		k = e
		l = f
		n = 5
		goto a
	}
	X = bc
	goto O
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a5)))
	du = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	d = dt
	a6 = du
	goto aS
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = N
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = O
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bc = 0
	goto k
aT:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	v = dB
	goto aU
aV:
	J = a6
	goto aW
aX:
	if J != 0 {
		L = J
		goto e
	}
	if d&3 != 0 {
		L = J
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar&2048 != 0 {
		L = ar
		goto e
	}
	K = base.B2i32(ar&16415 != 16389)
	goto aY
aZ:
	a7 = dE
	goto a0
a1:
	a8 = a7
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		N = d
		O = K
		P = 0
		goto c
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	dI = Fn4021(m, d, 17317276)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dJ = m.G1
	if dJ == a9 {
		N = d
		O = K
		P = a9
		goto c
	}
	r = dI
	goto a6
a7:
	if r == 0 {
		at = r
		goto bb
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dL&1 == 0 {
		au = d
		av = r
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	dN = base.B2i32(ba&1 == 0)
	if ba&1 == 0 {
		au = dN
		av = r
		goto j
	}
	bc = r
	goto k
a8:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		N = d
		O = L
		P = 2
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	dS = *(*int32)(unsafe.Add(a, _consts[20]))
	W = dS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		N = W
		O = at
		P = 3
		goto c
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dX = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = dX
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		N = aw
		O = av
		P = 4
		goto c
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	ec = Fn1075(m, I, X)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = I
		j = X
		k = e
		l = f
		n = 6
		goto a
	}
	Q = ec
	goto Q
R:
	bd = base.B2i32(Q != 2)
	if Q != 2 {
		aq = bd
		H = Q
		goto I
	}
	be = bd
	goto S
T:
	m.G0 = p + 16
	m.StepsLeft = b
	return Y
V:
	eh = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = eh
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, aA, 16876453, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		i = aA
		j = bg
		k = bh
		l = bi
		n = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, am int32
	var k, t, c, E, F, G, H, I, B, an, ao, ap, aq, ar, as, at int32
	var l, au, C, J, K, u, n, d, f, i, av, L, N, o, p, aw int32
	var O, ax, ay, v, az, P, aA, aB, Q, aC, aD, j, w, R, S, x int32
	var aE, aF, q, T, aG, aH, aI, aJ, aK, U, aL, aM, D, V, W, X int32
	var r, s, aN, Y, y, z, A, aO, aP, aQ, aR, aS, aT, g, aU, aV int32
	var aW int32
	h = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	k = l0
	t = l1
	c = l2
	E = h
	F = h
	G = h
	H = h
	I = h
	B = h
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	l = h
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	u = E
	n = F
	d = G
	f = H
	i = I
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	o = u
	p = B
k:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(l == O) != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay != 0 {
		goto n
	}
	v = o + n
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	S = v
	x = p
s:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto t
	}
	q = base.B2i32(f <= 0)
u:
	if q != 0 {
		goto v
	}
	T = 1
w:
	if T != 0 {
		goto x
	}
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
	W = q
	X = x
A:
	r = W
	s = X
b:
	aN = m.G1
	if aN == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = *(*int32)(unsafe.Add(a, uint32(e)+32))
	k = ae
	t = af
	c = ag
	E = ah
	F = am
	G = ai
	H = aj
	I = ak
	B = al
	goto e
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = A
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 36
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	l = at
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = base.B2i32(c <= C)
	n = K
	d = J
	f = C - K
	i = C
	goto i
j:
	if u != 0 {
		S = u
		x = B
		goto s
	}
	L = 0
	if f < L {
		goto D
	}
	N = n
E:
	o = c - N
	p = L
	goto k
D:
	N = i
	goto E
l:
	m.StepsLeft = b - 1
	Fn7609(m, d, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = o
		z = p
		A = 0
		goto a
	}
	goto m
n:
	v = o
	goto o
p:
	m.StepsLeft = b - 1
	Fn7561(m, d, v)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		y = v
		z = p
		A = P
		goto a
	}
	goto q
r:
	Q = d + 16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aC&32 != 0 {
		goto F
	}
	j = Q
G:
	if 0 <= f {
		r = j
		s = p
		goto b
	}
	w = 0
	R = w - f
	if R == w {
		r = j
		s = w
		goto b
	}
	base.MemoryCopy(m, c+j, j+i, R)
	r = j
	s = w
	goto b
F:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = aD
	goto G
t:
	q = S
	goto u
v:
	T = aE
	goto w
x:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
I:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
K:
	goto y
H:
	m.StepsLeft = b - 1
	Fn7609(m, d, f)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		y = q
		z = x
		A = 2
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn7561(m, d, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = q
		z = x
		A = 3
		goto a
	}
	goto K
z:
	U = d + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aL&32 != 0 {
		goto L
	}
	D = U
M:
	if f <= c {
		goto c
	}
	V = f - c
	if V == 0 {
		goto c
	}
	base.MemoryFill(m, D+n, int32(0), V)
c:
	W = D
	X = i - c
	goto A
L:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	D = aM
	goto M
B:
	if c != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	goto C
N:
	if t != 0 {
		goto P
	}
	Y = r
Q:
	base.MemoryCopy(m, r+s, Y, c)
	goto O
P:
	Y = t
	goto Q
}
func Fn1486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aP, aQ, aR, aS, aT, t, aU, aV, aW, aX, aY, c, d, an, u int32
	var v, aZ, a0, a1, a2, a3, a4, a5, f, a6, o, a7, a8, ao, ap, g int32
	var V, e, a9, H, W, X, ba, aq, bb, bc, ar, bd, as, Y, w, be int32
	var bf, I, p, bg, at, bh, bi, bj, bk, bl, au, bm, bn, J, av, bo int32
	var bp, bq, br, bs, bt, bu, aw, bv, bw, ax, x, bx, by, Z, ay, bz int32
	var aa, az, ab, bA, aA, bB, bC, ac, bD, bE, bF, bG, bH, bI, bJ, aB int32
	var bK, bL, bM, aC, aD, bN, y, bO, K, aE, bP, bQ, bR, bS, bT, q int32
	var bU, bV, bW, bX, bY, bZ, z, ad, L, ae, aF, aG, b0, b1, b2, b3 int32
	var b4, b5, b6, af, b7, b8, r, N, O, ag, b9, aH, aI, ca, cb, ah int32
	var cc, cd, ai, ce, cf, aJ, cg, aK, ch, aL, aM, aN, ci, cj, ck, cl int32
	var cm, cn, s, co, cp, cq, aO, cr, P, cs, ct, cu, A, B, C, D int32
	var cv, cw, cx, aj, ak, al, am, cy, cz, Q, cA, cB, cC, R, E, S int32
	var T, U, cD, cE, cF, h, i, j, k, l, n, cG, cH, cI, cJ, cK int32
	var cL, F, cM, cN, cO int32
	G = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	c = l0
	d = l1
	an = G
	u = G
	v = G
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	f = G
k:
	a6 = m.G1
	if a6 != 0 {
		goto l
	}
	o = base.B2i32(c == 0)
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	g = o
	V = u
	e = v
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	X = V
q:
	ba = m.G1
	aq = 0
	if base.B2i32(ba == aq)|base.B2i32(f == aq) != 0 {
		goto r
	}
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	ar = X
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	I = g
	p = ar
w:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	y = I
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	P = d
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	A = P
	B = y
	C = p
	D = e
b:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	cx = m.G1
	if cx == 0 {
		goto G
	}
	aj = A
	ak = B
	al = C
	am = D
H:
	cy = m.G1
	if cy == 0 {
		goto I
	}
	Q = c
J:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	cC = m.G1
	if cC == 0 {
		goto M
	}
	R = Q
	E = aj
	S = ak
	T = al
	U = am
c:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aU
	d = aY
	an = aV
	u = aW
	v = aX
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto k
l:
	o = an
	goto m
n:
	if o != 0 {
		A = d
		B = o
		C = u
		D = v
		goto b
	}
	if c&3 != 0 {
		A = d
		B = o
		C = u
		D = v
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8&31 != 12 {
		A = d
		B = o
		C = u
		D = v
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = ao & -2
	g = ap
	V = ap
	e = ao
	goto o
p:
	H = V
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17924852 {
		ar = H
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if W != 0 {
		H = W
		goto Q
	}
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924852)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = c
		i = d
		j = g
		k = X
		l = e
		n = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	as = c + 20
	if e&1 == 0 {
		goto R
	}
	w = as
S:
	if d == 0 {
		R = c
		E = d
		S = g
		T = w
		U = e
		goto c
	}
	if d&3 != 0 {
		R = c
		E = d
		S = g
		T = w
		U = e
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be&31 != 5 {
		R = c
		E = d
		S = g
		T = w
		U = e
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	I = bf
	p = w
	goto w
R:
	Y = *(*int32)(unsafe.Add(a, uint32(as)))
	if Y == 0 {
		aj = d
		ak = g
		al = Y
		am = e
		goto H
	}
	w = Y
	goto S
x:
	at = 0
	bh = m.G1
	if bh == 2 {
		goto T
	}
	J = I
	av = at
U:
	bo = m.G1
	if bo == 2 {
		goto V
	}
	aw = at
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	x = av
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	ab = J
aa:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(aw == aA) != 0 {
		goto ab
	}
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	ac = ab
d:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	bN = m.G1
	if bN == aD {
		h = c
		i = d
		j = I
		k = p
		l = e
		n = aD
		goto a
	}
	y = aC
	goto y
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	bn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	J = bm
	av = bn
	goto U
af:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ab
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = x
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	aC = 0
	goto e
V:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aw = bu
	goto W
X:
	bw = m.G0
	ax = bw - 16
	m.G0 = ax
	x = ax
	goto Y
Z:
	if J == 0 {
		goto ag
	}
	by = *(*int32)(unsafe.Add(a, uint32(J+68)))
	Z = by & 16777215
	ay = base.B2i32(255 < uint32(Z))
	if ay == 0 {
		goto ah
	}
	az = ay
ai:
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	ab = az
	goto aa
ag:
	ac = 2
	goto d
ah:
	bz = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	aa = Fn3087(m, bz, Z)
	a = m.M
	b = m.StepsLeft
	if aa != 2 {
		ac = aa
		goto d
	}
	az = aa
	goto ai
ab:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, x)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = x + 16
	aC = ac
	goto e
z:
	K = 0
	aE = 2
	bP = m.G1
	if bP == aE {
		goto aj
	}
	z = d
	ad = y
	L = K
	ae = aE
	aF = K
	aG = K
ak:
	b0 = m.G1
	if b0 == 2 {
		goto al
	}
	af = K
am:
	b7 = m.G1
	if b7 == 0 {
		goto an
	}
	N = ad
	O = aF
	ag = aG
ao:
	b9 = m.G1
	aH = 0
	if base.B2i32(b9 == aH)|base.B2i32(af == aH) != 0 {
		goto ap
	}
	ah = N
aq:
	cc = m.G1
	if cc == 0 {
		goto ar
	}
	ai = L
as:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(af == 1) != 0 {
		goto at
	}
	aK = z
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cr = m.G1
	if cr == 1 {
		h = c
		i = d
		j = y
		k = p
		l = e
		n = 2
		goto a
	}
	P = aO
	goto A
aj:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = bU
	ad = bZ
	L = bV
	ae = bW
	aF = bX
	aG = bY
	goto ak
g:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aN
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ag
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	aO = 0
	goto f
al:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	af = b6
	goto am
an:
	b8 = m.G0
	r = b8 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	N = r + 12
	O = r
	ag = r + 8
	goto ao
ap:
	aI = 1
	m.StepsLeft = b - 1
	ca = Fn8362(m, aI, N, ag, L, ae)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aI {
		aL = N
		aM = L
		aN = 0
		goto g
	}
	ah = ca
	goto aq
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ai = cd
	goto as
at:
	m.StepsLeft = b - 1
	cf = Fn8363(m, ai, z, ah)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cg = m.G1
	if cg == aJ {
		aL = ah
		aM = ai
		aN = aJ
		goto g
	}
	aK = cf
	goto au
av:
	m.G0 = O + 16
	aO = aK
	goto f
B:
	m.StepsLeft = b - 1
	Fn1506(m, p, P)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = c
		i = P
		j = y
		k = p
		l = e
		n = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return c
E:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = c
		i = A
		j = B
		k = C
		l = D
		n = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cz = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = cz
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = Q
		i = aj
		j = ak
		k = al
		l = am
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn3996(m, E, 5)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = R
		i = E
		j = S
		k = T
		l = U
		n = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1514(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aE, aF, aG, aH, aI, A, aJ, aK, aL, aM, c, q, r, V, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, W, aV, X, i, aW, aX, Y, Z int32
	var J, u, d, aY, B, K, L, aZ, aa, a0, a1, ab, a2, a3, ac, N int32
	var O, ad, h, j, ae, af, a4, P, a5, a6, a7, a8, a9, ba, bb, e int32
	var bc, bd, be, bf, bg, bh, bi, ag, bj, Q, ah, v, ai, aj, ak, s int32
	var C, D, E, al, bk, R, am, F, G, S, bl, bm, bn, an, ao, bo int32
	var bp, ap, bq, br, bs, bt, bu, bv, bw, bx, aq, by, bz, bA, bB, bC int32
	var ar, bD, bE, bF, bG, as, bH, bI, bJ, bK, bL, bM, bN, at, bO, bP int32
	var bQ, bR, bS, bT, bU, au, bV, bW, H, bX, av, bY, bZ, T, b0, b1 int32
	var b2, b3, b4, b5, aw, b6, b7, b8, b9, ca, ax, cb, f, cc, cd, ce int32
	var t, cf, cg, ch, ay, az, aA, ci, w, x, y, cj, ck, cl, aB, aC int32
	var aD, cm, cn, U, co, cp, cq, k, l, n, o, p, cr, cs, ct, cu int32
	var cv, cw, I, cx, cy, cz int32
	var cA int64
	_, _ = bq, cg
	z = 0
	aE = m.G1
	if aE == 2 {
		goto j
	}
	c = l0
	q = z
	r = z
	V = z
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	g = z
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	i = V
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	J = q
	u = r
	d = i
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	L = J
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(g == aa) != 0 {
		goto t
	}
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	ab = L
w:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto x
	}
	ac = c + 20
	if u&1 == 0 {
		goto y
	}
	O = ac
z:
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	h = O
	j = ad
	ae = base.B2i32(ad&-3 == 0)
A:
	if ae != 0 {
		goto B
	}
	af = 1
C:
	if af == 0 {
		t = j
		goto b
	}
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	f = j
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
K:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	t = f
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	ay = h
	az = t
	aA = d
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	w = ay
	x = az
	y = aA
d:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	aB = w
	aC = x
	aD = y
U:
	cm = m.G1
	if cm == 0 {
		goto V
	}
	U = c
W:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aJ
	q = aK
	r = aM
	V = aL
	goto k
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = p
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	m.StepsLeft = b
	return 0
l:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto m
n:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&2048 == W {
		X = W
		goto aa
	}
f:
	X = 6
aa:
	i = X
	goto o
p:
	if i != 0 {
		ay = q
		az = r
		aA = i
		goto P
	}
	if c == 0 {
		w = q
		x = r
		y = i
		goto d
	}
	if c&3 != 0 {
		w = q
		x = r
		y = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		w = q
		x = r
		y = i
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	J = Z
	u = Y
	d = Z
	goto q
r:
	B = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17924916 {
		ab = B
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if K != 0 {
		B = K
		goto ab
	}
	L = K
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, d, 17924916)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = L
		n = u
		o = d
		p = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h = ab
	j = u
	ae = d
	goto A
y:
	N = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N == 0 {
		aB = N
		aC = u
		aD = d
		goto U
	}
	O = N
	goto z
B:
	af = a2
	goto C
D:
	P = 0
	a5 = m.G1
	if a5 == 2 {
		goto ac
	}
	e = j
ad:
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	ag = P
af:
	bj = m.G1
	if bj == 0 {
		goto ag
	}
ah:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(ag == ap) != 0 {
		goto ai
	}
aj:
	bs = m.G1
	if bs == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bD = m.G1
	if bD == ar {
		k = c
		l = h
		n = j
		o = d
		p = ar
		goto a
	}
	goto E
ac:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	e = bb
	goto ad
ak:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + aq
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = e
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + aq
	goto g
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ag = bi
	goto af
ag:
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&-33519616 != 0 {
		goto c
	}
	ah = 15
	v = int32(uint32(Q)>>20) & ah
	ai = int32(uint32(Q)>>16) & ah
	if v == ai {
		goto c
	}
	if v == 0 {
		goto e
	}
	aj = e + 20
	ak = e + 16
	s = P
	C = P
	D = 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = C + 1
	al = C + ak
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bk != 0 {
		ao = s
		goto h
	}
	if uint32(E) < uint32(s) {
		goto am
	}
	R = E
an:
	if uint32(v) <= uint32(R) {
		goto e
	}
	if uint32(D) < uint32(s) {
		goto ao
	}
	am = D
ap:
	F = aj + am<<3
	G = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = G + ak
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bl != 0 {
		goto ar
	}
	an = G + 1
	if uint32(an) < uint32(v) {
		F = F + 8
		G = an
		goto aq
	}
e:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bo&-15728641 | ai<<20
c:
	goto ah
h:
	if v != E {
		s = ao
		C = E
		D = D + 1
		goto al
	}
	goto e
am:
	R = s
	goto an
ao:
	am = s
	goto ap
ar:
	cA = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(aj+C<<3))) = cA
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(F))) = 10
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bn)
	ao = G + 1
	goto h
ai:
	m.StepsLeft = b - 1
	bq = Fn6077(m, e)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ak
	}
	goto aj
F:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bF&-3 != 0 {
		t = j
		goto b
	}
	goto G
H:
	as = 0
	bH = m.G1
	if bH == 2 {
		goto as
	}
	at = as
at:
	bO = m.G1
	if bO == 2 {
		goto au
	}
	au = as
av:
	bV = m.G1
	if bV == 0 {
		goto aw
	}
	H = at
ax:
	bX = m.G1
	av = 0
	if base.B2i32(bX == av)|base.B2i32(au == av) != 0 {
		goto ay
	}
	T = H
az:
	b0 = m.G1
	if b0 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cb = m.G1
	if cb == 1 {
		k = c
		l = h
		n = j
		o = d
		p = 2
		goto a
	}
	f = ax
	goto I
as:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	at = bN
	goto at
aB:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aw
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = H
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aw
	ax = 0
	goto i
au:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = bU
	goto av
aw:
	bW = *(*int32)(unsafe.Add(a, _consts[23]))
	H = bW
	goto ax
ay:
	m.StepsLeft = b - 1
	bY = Fn4463(m, H, 8, 40)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto aB
	}
	T = bY
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(T+12))) = 2
	ax = T
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	if f == 0 {
		t = f
		goto b
	}
	if f&3 != 0 {
		t = f
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn4467(m, c, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = c
		l = h
		n = f
		o = d
		p = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	cg = Fn6077(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = c
		l = h
		n = t
		o = d
		p = 4
		goto a
	}
	goto O
Q:
	m.StepsLeft = b
	return c
R:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16778620)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = c
		l = w
		n = x
		o = y
		p = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cn = *(*int32)(unsafe.Add(a, _consts[12]))
	U = cn
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = U
		l = aB
		n = aC
		o = aD
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1547(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ab, ac, ad, ae, af, w, ag, ah, ai, d, j, G, aj, ak, al int32
	var am, an, ao, ap, k, aq, f, ar, as, H, I, J, g, h, at, x int32
	var K, au, L, av, aw, ax, N, y, O, p, ay, az, aA, aB, aC, aD int32
	var aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, P, z, aO, aP, aQ int32
	var aR, aS, A, aT, aU, aV, c, Q, R, aW, aX, aY, aZ, a0, a1, a2 int32
	var S, a3, a4, T, B, q, a5, a6, a7, U, a8, a9, r, C, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, D, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, V, bu, bv, bw, bx, by, W, bz, bA, i, l, n, bB int32
	var bC, bD, X, Y, Z, bE, bF, E, bG, bH, bI, s, t, u, v, bJ int32
	var bK, bL, bM, bN, bO, F, bP, bQ, bR int32
	var aa int64
	o = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	d = l0
	j = o
	G = o
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	k = o
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	f = base.B2i32(d == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	J = o
	g = j
	h = f
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(k == L) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = d
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	i = p
	l = g
	n = h
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	X = i
	Y = l
	Z = n
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	E = X
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = ag
	j = ai
	G = ah
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = v
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto h
i:
	f = G
	goto j
k:
	if f != 0 {
		i = d
		l = j
		n = f
		goto b
	}
	if d&3 != 0 {
		i = d
		l = j
		n = f
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 != 12 {
		i = d
		l = j
		n = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = H & -2
	J = I
	g = H
	h = I
	goto l
m:
	x = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924980 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if K != 0 {
		x = K
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17924980)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		s = d
		t = g
		u = h
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	N = d + 20
	if g&1 == 0 {
		goto H
	}
	O = N
I:
	p = O
	goto t
H:
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	if y == 0 {
		X = y
		Y = g
		Z = h
		goto A
	}
	O = y
	goto I
u:
	az = m.G1
	if az == 2 {
		goto J
	}
	e = p
K:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto L
	}
	P = 0
M:
	if base.B2i32(aG == 0)|base.B2i32(P == 0) != 0 {
		goto N
	}
O:
	bn = m.G1
	if bn == 0 {
		goto P
	}
c:
	W = 1
	bz = m.G1
	if bz == W {
		s = p
		t = g
		u = h
		v = W
		goto a
	}
	goto v
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto K
Q:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + V
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = e
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + V
	goto c
L:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto M
N:
	z = 0
	aO = m.G1
	if aO == 2 {
		goto R
	}
	c = e
	Q = z
	R = z
S:
	aW = m.G1
	if aW == 2 {
		goto T
	}
	S = z
U:
	a3 = m.G1
	if a3 == 0 {
		goto V
	}
	T = Q
	B = R
W:
	q = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto Y
	}
Z:
	a7 = m.G1
	U = 0
	if base.B2i32(a7 == U)|base.B2i32(S == U) != 0 {
		goto aa
	}
ab:
	a9 = m.G1
	if a9 == 0 {
		goto ac
	}
ad:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
d:
	bm = m.G1
	if bm == 1 {
		goto Q
	}
	goto O
R:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aT
	Q = aU
	R = aV
	goto S
af:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	goto d
T:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	S = a2
	goto U
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = a4
	B = c + 8
	goto W
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if a6 == q+8 {
		goto ag
	}
ah:
	goto Z
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto ah
aa:
	m.StepsLeft = b - 1
	Fn1416(m, q)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto af
	}
	goto ab
ac:
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if r == B {
		goto ad
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	q = C
	goto X
ae:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(e)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+356)) = 8589934594
	bo = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bo
	goto c
w:
	m.StepsLeft = b
	return 2
x:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16828775)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		s = i
		t = l
		u = n
		v = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	E = bF
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		s = E
		t = Y
		u = Z
		v = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1548(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, c, d, X int32
	var n, o, p, aU, aV, aW, aX, aY, aZ, a0, h, a1, i, a2, a3, Y int32
	var Z, J, Q, e, a4, q, aa, R, S, T, a5, ab, a6, a7, r, s int32
	var a8, ac, ad, K, ae, af, ag, U, j, a9, ah, ba, bb, bc, bd, be int32
	var bf, bg, ai, bh, bi, bj, bk, bl, bm, bn, aj, bo, bp, L, bq, ak int32
	var br, bs, V, bt, bu, bv, bw, bx, by, al, bz, bA, bB, bC, bD, am int32
	var an, bE, t, bF, bG, N, bH, ao, ap, u, v, aq, O, bI, bJ, bK int32
	var ar, w, as, at, bL, bM, bN, bO, au, P, av, aw, ax, ay, az, aA int32
	var aB, aC, bP, k, x, y, z, A, B, bQ, bR, bS, aD, aE, aF, aG int32
	var aH, aI, bT, bU, W, bV, bW, bX, C, D, E, F, G, H, I, bY int32
	var bZ, b0, b1, b2, b3, l, b4, b5, b6 int32
	_ = bM
	f = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	c = l0
	d = f
	X = f
	n = f
	o = f
	p = f
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	h = f
g:
	a1 = m.G1
	if a1 != 0 {
		goto h
	}
	i = base.B2i32(c == 0)
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	J = i
	Q = n
	e = o
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	S = Q
	T = p
m:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(h == ab) != 0 {
		goto n
	}
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	r = S
	s = T
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	U = c
	j = J
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	t = d
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	N = U
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	ao = N
	ap = r
y:
	u = ao
	v = ap
	aq = e
	O = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+372))
	ar = *(*int32)(unsafe.Add(a, uint32(bK+u)))
	w = ar
	as = base.B2i32(ar == 2)
B:
	if as != 0 {
		goto C
	}
	at = 1
D:
	if at != 0 {
		goto E
	}
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	aw = u
	ax = v
	ay = O
H:
	az = aw
	aA = ax
	aB = w
	aC = ay
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	k = az
	x = t
	y = j
	z = aA
	A = aB
	B = aC
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	aD = k
	aE = x
	aF = y
	aG = z
	aH = A
	aI = B
N:
	bT = m.G1
	if bT == 0 {
		goto O
	}
	W = aD
P:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
R:
	bX = m.G1
	if bX == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = aO
	d = aT
	X = aP
	n = aQ
	o = aR
	p = aS
	goto e
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = I
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return 0
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	h = a0
	goto g
h:
	i = X
	goto i
j:
	if i != 0 {
		k = c
		x = d
		y = i
		z = n
		A = o
		B = p
		goto b
	}
	if c&3 != 0 {
		k = c
		x = d
		y = i
		z = n
		A = o
		B = p
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		k = c
		x = d
		y = i
		z = n
		A = o
		B = p
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	J = Z
	Q = Z
	e = Y
	goto k
l:
	q = Q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = base.B2i32(q == 17924980)
	if q == 17924980 {
		r = q
		s = aa
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if R != 0 {
		q = R
		goto T
	}
	S = R
	T = aa
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, J, 17924980)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		C = c
		D = d
		E = J
		F = S
		G = e
		H = T
		I = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	ad = e & 1
	if ad == 0 {
		goto U
	}
	af = ad
	ag = ac
V:
	U = af
	j = ag
	goto s
U:
	K = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(K == 0)
	if K == 0 {
		aD = ae
		aE = d
		aF = K
		aG = r
		aH = e
		aI = s
		goto N
	}
	af = ae
	ag = K
	goto V
t:
	ah = 0
	ba = m.G1
	if ba == 2 {
		goto W
	}
	ai = ah
X:
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	aj = ah
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	L = ai
ab:
	bq = m.G1
	ak = 0
	if base.B2i32(bq == ak)|base.B2i32(aj == ak) != 0 {
		goto ac
	}
	V = L
ad:
	bt = m.G1
	if bt == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = 1
	bE = m.G1
	if bE == an {
		C = U
		D = d
		E = j
		F = r
		G = e
		H = s
		I = an
		goto a
	}
	t = am
	goto u
W:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto X
af:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + al
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + al
	am = 0
	goto c
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aj = bn
	goto Z
aa:
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	L = bp
	goto ab
ac:
	m.StepsLeft = b - 1
	br = Fn4463(m, L, 8, 40)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto af
	}
	V = br
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 2
	am = V
	goto c
v:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+372))
	N = base.B2i32(bG == 0)
	goto w
x:
	if N != 0 {
		az = N
		aA = r
		aB = e
		aC = s
		goto I
	}
	ao = 4
	ap = -255
	goto y
A:
	w = aq
	as = O
	goto B
C:
	at = bI
	goto D
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
ah:
	goto F
ag:
	m.StepsLeft = b - 1
	bM = Fn4775(m, t, v, w)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		C = u
		D = t
		E = j
		F = v
		G = w
		H = O
		I = 2
		goto a
	}
	goto ah
G:
	au = u + 4
	P = v + 2
	av = base.B2i32(P != 257)
	if P != 257 {
		u = au
		v = P
		aq = w
		O = av
		goto z
	}
	aw = au
	ax = P
	ay = av
	goto H
J:
	m.StepsLeft = b
	return t
K:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16828775)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		C = k
		D = x
		E = y
		F = z
		G = A
		H = B
		I = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	W = bU
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		C = W
		D = aE
		E = aF
		F = aG
		G = aH
		H = aI
		I = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1552(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aj, ak, al, am, an, w, ao, ap, aq, ar, c, o, S, p, as int32
	var at, au, av, aw, ax, ay, f, az, l, aA, aB, T, U, H, x, d int32
	var aC, y, I, J, aD, V, aE, aF, z, aG, W, X, A, Y, Z, aa int32
	var e, K, aH, aI, ab, aJ, B, aK, aL, C, ac, D, ad, aM, aN, q int32
	var aO, aP, aQ, aR, aS, aT, r, aU, ae, af, E, L, aV, n, s, t int32
	var u, aW, aX, aY, ag, N, O, P, aZ, a0, F, a1, a2, a3, Q, R int32
	var ah, ai, a4, a5, a6, g, h, i, j, k, a7, a8, a9, ba, bb, bc int32
	var G, bd, be, bf int32
	_ = aP
	v = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	c = l0
	o = v
	S = v
	p = v
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	f = v
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	l = base.B2i32(c == 0)
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	H = o
	x = l
	d = p
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	J = H
l:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(f == V) != 0 {
		goto m
	}
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	z = J
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	e = c
	K = x
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	B = z
t:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto u
	}
	C = base.B2i32(B < 0)
v:
	if C != 0 {
		goto w
	}
	ac = 1
x:
	if ac != 0 {
		goto y
	}
	E = B
	L = C
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	n = e
	s = E
	t = L
	u = d
b:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	ag = n
	N = s
	O = t
	P = u
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	F = ag
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	Q = F
	R = N
	ah = O
	ai = P
K:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ao
	o = ar
	S = ap
	p = aq
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = b
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	f = ay
	goto f
g:
	l = S
	goto h
i:
	if l != 0 {
		n = c
		s = o
		t = l
		u = p
		goto b
	}
	if c&3 != 0 {
		n = c
		s = o
		t = l
		u = p
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		n = c
		s = o
		t = l
		u = p
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	H = U
	x = U
	d = T
	goto j
k:
	y = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17924980 {
		z = y
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if I != 0 {
		y = I
		goto O
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, x, 17924980)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		g = c
		h = J
		i = x
		j = d
		k = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = c + 20
	X = d & 1
	if X == 0 {
		goto P
	}
	Z = W
	aa = X
Q:
	e = Z
	K = aa
	goto r
P:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = base.B2i32(A == 0)
	if A == 0 {
		ag = A
		N = z
		O = Y
		P = d
		goto E
	}
	Z = A
	aa = Y
	goto Q
s:
	m.StepsLeft = b - 1
	aI = Fn1524(m, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aJ = m.G1
	if aJ == ab {
		g = e
		h = z
		i = K
		j = d
		k = ab
		goto a
	}
	B = aI
	goto t
u:
	C = K
	goto v
w:
	ac = aK
	goto x
y:
	D = B
	ad = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto S
	}
	q = ad
T:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
V:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	r = D
X:
	aU = m.G1
	if aU == 0 {
		goto Y
	}
	af = q
Z:
	E = r
	L = af
	goto z
S:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+356))
	q = aN
	goto T
U:
	m.StepsLeft = b - 1
	aP = Fn8777(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = e
		h = D
		i = q
		j = d
		k = 2
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	aS = Fn1524(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = e
		h = D
		i = q
		j = d
		k = 3
		goto a
	}
	r = aS
	goto X
Y:
	ae = base.B2i32(0 <= r)
	if 0 <= r {
		D = r
		ad = ae
		goto R
	}
	af = ae
	goto Z
A:
	if E != -1 {
		Q = e
		R = E
		ah = L
		ai = d
		goto K
	}
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16828775)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = n
		h = s
		i = t
		j = u
		k = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	F = a0
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = F
		h = N
		i = O
		j = P
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn1551(m, Q, R)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = Q
		h = R
		i = ah
		j = ai
		k = 6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1653(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, x, aE, aF, aG, aH, c, p, Y, q, aI int32
	var aJ, aK, aL, aM, aN, aO, d, aP, l, aQ, aR, Z, aa, L, e, f int32
	var aS, y, N, O, aT, ab, aU, aV, r, aW, ac, aX, n, aY, aZ, a0 int32
	var z, a1, ad, a2, a3, a4, a5, a6, a7, a8, ae, a9, ba, bb, bc, bd int32
	var be, bf, af, bg, bh, A, bi, ag, bj, bk, P, bl, bm, bn, bo, bp int32
	var bq, ah, br, bs, bt, bu, bv, ai, aj, bw, s, bx, by, B, bz, bA int32
	var bB, ak, bC, o, t, u, v, bD, bE, bF, Q, C, D, E, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, F, bO, bP, bQ, bR, bS, bT, bU, R, bV int32
	var al, bW, bX, G, bY, bZ, am, b0, an, b1, ao, ap, b2, b3, b4, b5 int32
	var b6, aq, b7, b8, b9, ca, cb, ar, cc, H, cd, ce, cf, S, T, U int32
	var V, cg, ch, ci, cj, ck, cl, cm, cn, I, co, cp, cq, cr, cs, ct int32
	var cu, W, cv, as, cw, cx, J, cy, cz, at, cA, au, cB, av, aw, cC int32
	var cD, cE, cF, cG, ax, cH, cI, cJ, cK, cL, ay, cM, X, cN, cO, cP int32
	var g, h, i, j, k, cQ, cR, cS, cT, cU, cV, K, cW, cX, cY int32
	w = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	c = l0
	p = w
	Y = w
	q = w
i:
	aI = m.G1
	if aI == 2 {
		goto j
	}
	d = w
k:
	aP = m.G1
	if aP != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	L = p
	e = l
	f = q
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	O = L
q:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(d == ab) != 0 {
		goto r
	}
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	r = O
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	z = c
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	s = r
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	B = z
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	ak = B
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	o = ak
	t = s
	u = e
	v = f
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	Q = o
	C = t
	D = u
	E = v
H:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	H = Q
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	S = H
	T = C
	U = D
	V = E
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	X = S
P:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
R:
	cP = m.G1
	if cP == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aE
	p = aH
	Y = aF
	q = aG
	goto i
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = k
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	m.StepsLeft = b
	return 0
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto k
l:
	l = Y
	goto m
n:
	if l != 0 {
		o = c
		t = p
		u = l
		v = q
		goto b
	}
	if c&3 != 0 {
		o = c
		t = p
		u = l
		v = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 != 12 {
		o = c
		t = p
		u = l
		v = q
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	L = aa
	e = aa
	f = Z
	goto o
p:
	y = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17925240 {
		r = y
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if N != 0 {
		y = N
		goto T
	}
	O = N
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17925240)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		g = c
		h = O
		i = e
		j = f
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = c + 20
	if f&1 == 0 {
		goto U
	}
	n = ac
V:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+52)))
	if aZ&2 != 0 {
		Q = n
		C = r
		D = e
		E = f
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a0 == 0 {
		S = n
		T = r
		U = e
		V = f
		goto N
	}
	z = n
	goto w
U:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = aX
	goto V
x:
	ad = 0
	a2 = m.G1
	if a2 == 2 {
		goto W
	}
	ae = ad
X:
	a9 = m.G1
	if a9 == 2 {
		goto Y
	}
	af = ad
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	A = ae
ab:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(af == ag) != 0 {
		goto ac
	}
	P = A
ad:
	bl = m.G1
	if bl == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bw = m.G1
	if bw == aj {
		g = z
		h = r
		i = e
		j = f
		k = aj
		goto a
	}
	s = ai
	goto y
W:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ae = a8
	goto X
af:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ah
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = A
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + ah
	ai = 0
	goto c
Y:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	af = bf
	goto Z
aa:
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
	A = bh
	goto ab
ac:
	m.StepsLeft = b - 1
	bj = Fn4463(m, A, 8, 40)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto af
	}
	P = bj
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 2
	ai = P
	goto c
z:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	B = by
	goto A
B:
	m.StepsLeft = b - 1
	bA = Fn1655(m, s, B)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = B
		h = s
		i = e
		j = f
		k = 2
		goto a
	}
	ak = bA
	goto C
D:
	m.StepsLeft = b
	return s
E:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16793025)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = o
		h = t
		i = u
		j = v
		k = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bH = m.G1
	if bH == 2 {
		goto ag
	}
	F = 16839278
ah:
	bO = m.G1
	if bO == 2 {
		goto ai
	}
	R = 0
aj:
	bV = m.G1
	al = 0
	if base.B2i32(bV == al)|base.B2i32(R == al) != 0 {
		goto ak
	}
	G = F
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(R == 1) != 0 {
		goto am
	}
	an = G
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		g = Q
		h = C
		i = D
		j = E
		k = 4
		goto a
	}
	H = ar
	goto J
ag:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	F = bN
	goto ah
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ap
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aq
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ao
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aq
	ar = 0
	goto d
ai:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	R = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	bW = Fn7547(m, F)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ao = F
		ap = 0
		goto e
	}
	G = bW
	goto al
am:
	m.StepsLeft = b - 1
	bZ = Fn8435(m, G)
	a = m.M
	b = m.StepsLeft
	am = 1
	b0 = m.G1
	if b0 == am {
		ao = G
		ap = am
		goto e
	}
	an = bZ
	goto an
ao:
	ar = an
	goto d
K:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		g = H
		h = C
		i = D
		j = E
		k = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	I = 16839278
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	W = 0
as:
	cv = m.G1
	as = 0
	if base.B2i32(cv == as)|base.B2i32(W == as) != 0 {
		goto at
	}
	J = I
au:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 1) != 0 {
		goto av
	}
	au = J
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		g = S
		h = T
		i = U
		j = V
		k = 6
		goto a
	}
	X = ay
	goto P
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	I = cn
	goto aq
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aw
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + ax
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = av
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + ax
	ay = 0
	goto f
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	W = cu
	goto as
at:
	m.StepsLeft = b - 1
	cw = Fn7547(m, I)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		av = I
		aw = 0
		goto g
	}
	J = cw
	goto au
av:
	m.StepsLeft = b - 1
	cz = Fn8435(m, J)
	a = m.M
	b = m.StepsLeft
	at = 1
	cA = m.G1
	if cA == at {
		av = J
		aw = at
		goto g
	}
	au = cz
	goto aw
ax:
	ay = au
	goto f
Q:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = X
		h = T
		i = U
		j = V
		k = 7
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, ah, b, d int32
	var j, x, H, I, y, ai, aj, ak, al, am, an, ao, g, ap, aq, J int32
	var k, z, ar, K, as, A, l, at, au, L, B, av, aw, N, C, ax int32
	var h, i, ay, az, O, P, D, aA, Q, aB, aC, R, aD, n, aE, aF int32
	var o, aG, S, aH, aI, aJ, p, aK, aL, T, E, aM, aN, aO, aP, F int32
	var aQ, U, G, aR, V, aS, aT, aU, q, r, s, t, u, v, aV, aW int32
	var aX, aY, aZ, a0, f, a1, a2, a3 int32
	_ = aS
	w = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	b = l0
	d = l1
	j = l2
	x = l3
	H = w
	I = w
	y = w
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	g = w
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	k = H
	z = I
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	A = k
	l = y
k:
	at = m.G1
	if at|l != 0 {
		goto l
	}
	C = 0
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
o:
	h = C
	i = l
c:
	ay = m.G1
	if ay == 0 {
		goto p
	}
q:
	az = m.G1
	if az|d == 0 {
		goto r
	}
	D = j
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	aC = m.G1
	if aC == 0 {
		goto a
	}
	R = D
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	n = R
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	o = d
z:
	aG = m.G1
	if o != 0 {
		goto A
	}
	S = 1
B:
	if S != 0 {
		goto C
	}
	E = o
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
F:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	F = E
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	G = b
J:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
a:
	aU = m.G1
	if aU == 0 {
		goto L
	}
M:
	m.StepsLeft = c
	return
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ab
	d = ah
	j = ac
	x = ad
	H = ae
	I = af
	y = ag
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = v
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = c
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto g
h:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = base.B2i32(d == 3082)
	z = J
	goto i
j:
	if k != 0 {
		h = k
		i = y
		goto c
	}
	if d&251 != 10 {
		h = k
		i = y
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(K)+68))
	A = K
	l = as
	goto k
l:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(g == L) != 0 {
		goto N
	}
	N = A
O:
	C = N
	goto m
N:
	B = 0
	m.StepsLeft = c - 1
	av = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, A, B, B)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		q = b
		r = d
		s = j
		t = A
		u = l
		v = B
		goto b
	}
	N = av
	goto O
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto o
p:
	if j != 0 {
		n = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+312))
	P = base.B2i32(O == 0)
	if O == 0 {
		R = P
		goto v
	}
	D = P
	goto s
t:
	m.StepsLeft = c - 1
	Fn1732(m, b, d)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aB = m.G1
	if aB == Q {
		q = b
		r = d
		s = D
		t = h
		u = i
		v = Q
		goto b
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	goto a
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	o = aF
	goto z
A:
	S = aG
	goto B
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	p = o
Q:
	aK = m.G1
	if aK == 0 {
		goto R
	}
	T = p
S:
	E = T
	goto D
P:
	m.StepsLeft = c - 1
	aI = Fn1739(m, b)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		q = b
		r = o
		s = n
		t = h
		u = i
		v = 2
		goto b
	}
	p = aI
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	aL = base.B2i32(p == 0)
	if p == 0 {
		goto a
	}
	T = aL
	goto S
E:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	goto F
G:
	m.StepsLeft = c - 1
	aO = Fn1740(m, b, n, x)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		q = b
		r = E
		s = n
		t = h
		u = i
		v = 3
		goto b
	}
	F = aO
	goto H
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if U == 0 {
		goto a
	}
	G = U
	goto J
K:
	V = 1
	m.StepsLeft = c - 1
	aS = Fn1729(m, G, F, -1, V, 1149)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == V {
		q = G
		r = F
		s = n
		t = h
		u = i
		v = 4
		goto b
	}
	goto a
L:
	m.G0 = z + 16
	goto M
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ap, aq, ar, as, at, i, au, av, aw, ax, ay, c, o, p, Q int32
	var R, az, aA, aB, aC, aD, aE, aF, q, aG, aH, e, aI, aJ, f, A int32
	var aK, S, aL, aM, T, r, h, aN, aO, B, U, aP, aQ, V, j, aR int32
	var C, aS, aT, aU, aV, aW, s, aX, aY, aZ, d, W, X, a0, a1, a2 int32
	var a3, a4, a5, a6, t, a7, Y, k, u, a8, Z, a9, aa, ba, bb, D int32
	var bc, E, bd, be, ab, bf, ac, g, bg, bh, bi, ad, bj, bk, bl, bm int32
	var bn, ae, af, bo, bp, bq, F, G, br, bs, bt, bu, bv, bw, v, bx int32
	var by, bz, H, ag, bA, I, bB, w, x, bC, bD, ah, ai, J, bE, bF int32
	var K, bG, bH, bI, bJ, bK, aj, bL, ak, L, bM, bN, bO, al, am, l int32
	var bP, an, bQ, N, O, P, bR, bS, bT, bU, bV, bW, n, bX, bY, bZ int32
	var b0, ao, b1, y int64
	z = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	o = l1
	p = l2
	Q = z
	R = z
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	q = z
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	f = Q
	A = R
k:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(q == S) != 0 {
		goto l
	}
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	r = o
	h = p
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	j = r
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	I = h
s:
	bB = m.G1
	if bB == 0 {
		ai = j
		J = I
		goto t
	}
	w = j
	x = I
b:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	ah = x
v:
	ai = w
	J = ah
t:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	K = ai
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	L = K
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	bO = m.G1
	if bO == 0 {
		goto C
	}
a:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = au
	o = ay
	p = av
	Q = aw
	R = ax
	goto g
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto i
j:
	aH = m.G0
	e = aH - 112
	m.G0 = e
	aI = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 70
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
	f = e
	A = e + 8
	goto k
l:
	m.StepsLeft = b - 1
	Fn1673(m, A, o, p)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		N = o
		O = p
		P = 0
		goto c
	}
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = base.B2i32(T == 0)
	h = T
	goto o
p:
	if r != 0 {
		w = r
		x = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aO))) = uint8(B)
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = base.B2i32(U == B)
	if U == B {
		w = aP
		x = h
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	V = aQ & 4
	if V != 0 {
		w = V
		x = h
		goto b
	}
	j = f + 8
	goto q
r:
	C = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	d = j
	W = C
	X = C
	ao = 0
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	t = C
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	k = W
	u = X
	y = ao
J:
	a8 = m.G1
	if u != 0 {
		goto K
	}
	Z = 1
L:
	if Z != 0 {
		goto M
	}
	E = k
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(t == 1) != 0 {
		goto O
	}
	ac = E
P:
	g = ac
Q:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto R
	}
	if g != 0 {
		goto S
	}
	bm = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = base.B2i32(bn == 0)
T:
	if ae != 0 {
		goto U
	}
	af = 1
V:
	if af != 0 {
		goto W
	}
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bA = m.G1
	if bA == ag {
		N = j
		O = h
		P = ag
		goto c
	}
	I = H
	goto s
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = aX
	W = aZ
	X = aY
	ao = b0
	goto F
e:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = G
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	H = 0
	goto d
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto H
I:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	k = Y
	u = base.B2i32(Y == 0)
	y = b1 + 1
	goto J
K:
	Z = a8
	goto L
M:
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(t == aa) != 0 {
		goto Z
	}
	D = k
aa:
	bc = m.G1
	if bc == 0 {
		g = D
		goto Q
	}
	E = D
	goto N
Z:
	m.StepsLeft = b - 1
	ba = Fn1684(m, k, y)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = k
		G = 0
		goto e
	}
	D = ba
	goto aa
O:
	m.StepsLeft = b - 1
	be = Fn1669(m, y)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		F = E
		G = ab
		goto e
	}
	ac = be
	goto P
R:
	ae = u
	goto T
S:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = bi + 1
	if ad != 0 {
		goto ab
	}
ac:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bl = bk | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	H = g
	goto d
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, g, bj, ad)
	goto ac
U:
	af = bg
	goto V
W:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 2) != 0 {
		goto ad
	}
ae:
	goto X
ad:
	m.StepsLeft = b - 1
	Fn1680(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		F = g
		G = 2
		goto e
	}
	goto ae
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	H = g
	goto d
u:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = bD
	goto v
w:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	K = base.B2i32(bF != 7)
	goto x
y:
	if K != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bH != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bI != 0 {
		goto a
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bK {
		goto af
	}
ag:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(aj)
	bL = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bL + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if ak == aj {
		goto a
	}
	L = ak
	goto z
af:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto ag
A:
	m.StepsLeft = b - 1
	Fn1725(m, L, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		N = L
		O = J
		P = 2
		goto c
	}
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 7
	am = *(*int32)(unsafe.Add(a, uint32(al)+164))
	if am == 0 {
		goto a
	}
	l = am
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = bP + 1
	an = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if an != 0 {
		l = an
		goto ah
	}
	goto a
D:
	m.G0 = f + 112
	m.StepsLeft = b
	return J
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, J, K, L, N, O, e, P, Q, R, S, T, U, V, l, n int32
	var d, b, x, y, z, W, X, Y, Z, aa, ab, ac, i, ad, ae, A int32
	var af, w, f, o, ag, B, p, ah, q, ai, C, aj, ak, D, al, E int32
	var am, r, F, an, ao, G, ap, aq, H, ar, s, as, at, I, t, au int32
	var av, aw, j, ax, ay, az, aA, aB, aC, aD, h, aE, u, v, aF, aG int32
	var aH, aI, aJ, aK, g, aL, aM, aN int32
	var aO, aP int64
	k = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	l = l0
	n = l1
	d = l2
	b = l3
	x = k
	y = k
	z = k
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	i = k
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	w = x
	f = y
	o = z
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	p = w
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
	q = p
l:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(i == C) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		h = q
		goto a
	}
	D = q
o:
	al = m.G1
	if al != 0 {
		goto p
	}
	E = d + 8
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = E
	F = base.B2i32(am < E)
q:
	an = m.G1
	if F|an == 0 {
		goto r
	}
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	s = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	I = s
v:
	t = I
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	j = t
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	h = j
a:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	U = *(*int32)(unsafe.Add(a, uint32(e)+24))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = P
	n = V
	d = Q
	b = R
	x = S
	y = T
	z = U
	goto d
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = v
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 28
	m.StepsLeft = c
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = ac
	goto f
g:
	ae = m.G0
	A = ae - 16
	m.G0 = A
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(af)
	w = 7
	f = A
	o = base.B2i32(2147483390 < uint32(d))
	goto h
i:
	if o != 0 {
		h = w
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(B)+48)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(B)+36)))
	p = base.B2i32(uint64(base.I64_extend_i32_u(n)+base.I64_extend_i32_u(d)) <= uint64(aO*aP))
	goto j
k:
	if p != 0 {
		D = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 88161
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838181
	q = 11
	goto l
m:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, f)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		u = q
		v = 0
		goto b
	}
	goto n
p:
	r = D
	F = o
	goto q
r:
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ao)
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	t = G
	goto w
s:
	m.StepsLeft = c - 1
	aq = Fn1726(m, b, r, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	ar = m.G1
	if ar == H {
		u = r
		v = H
		goto b
	}
	s = aq
	goto t
u:
	if s != 0 {
		h = s
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = at
	goto v
x:
	m.StepsLeft = c - 1
	av = Fn1868(m, l, n, d, t, 0)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		u = t
		v = 2
		goto b
	}
	j = av
	goto y
z:
	if j == 0 {
		goto E
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aA&144 == 0 {
		goto F
	}
G:
	goto A
E:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	az = 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(az)
	h = 0
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB == 0 {
		h = j
		goto a
	}
	goto G
B:
	m.StepsLeft = c - 1
	Fn1789(m, b)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = j
		v = 3
		goto b
	}
	goto C
D:
	m.G0 = f + 16
	m.StepsLeft = c
	return h
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, n, o, p, q, r, s, t, u, e, v, f, w, x int32
	var y, z, g, h, i, A, b, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, c, j int64
	switch l1 {
	case 0, 11:
		l = 1
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(l)
		return
	case 1:
		C = int64(*(*int8)(unsafe.Add(a, uint32(l0))))
		n = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(n)
		*(*int64)(unsafe.Add(a, uint32(l2))) = C
		return
	case 2:
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		p = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		q = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(q)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(o | p<<8)
		return
	case 3:
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		t = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		u = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(u)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(r | (s<<8 | t<<16))
		return
	case 4:
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		v = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(v)
		f = 16711935
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(base.I32_rotr(e, int32(24))&f | base.I32_rotr(e&f, int32(8)))
		return
	case 5:
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		x = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		D = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		E = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		F = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		G = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		y = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(y)
		*(*int64)(unsafe.Add(a, uint32(l2))) = D | (F<<16 | G<<24 | E<<8) | base.I64_extend_i32_u(w|x<<8)<<32
		return
	case 6:
		H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
		I = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
		J = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		N = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		O = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		P = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
		z = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(z)
		*(*int64)(unsafe.Add(a, uint32(l2))) = H + (O<<48 | P<<56 | N<<40 | L<<32 | K<<24 | J<<16 | I<<8)
		return
	case 7:
		Q = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
		R = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		S = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
		T = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		U = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		V = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		W = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		X = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
		c = Q + (R<<48 | S<<56 | T<<40 | U<<32 | V<<24 | W<<16 | X<<8)
		*(*int64)(unsafe.Add(a, uint32(l2))) = c
		g = 8
		if c&4503599627370495 != 0 {
			h = 1
		} else {
			h = g
		}
		j = 9218868437227405312
		if c&j != j {
			i = g
		} else {
			i = h
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
		return
	case 8, 9:
		A = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(A)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l1 - 8)
		return
	case 10:
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
		k = 1025
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(k)
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l0
		b = 1
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32(l1-12) >> (uint(b) % 32))
		B = int32(*(*uint16)(unsafe.Add(a, uint32(l1&b<<(uint(b)%32))+uint32(_consts[24]))))
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(B)
		return
	}
}
func Fn1925(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, L, N, O, P, u, Q, R, S, c, k, D, T, U, V int32
	var W, X, Y, Z, e, aa, ab, i, ac, E, ad, ae, af, F, ag, v int32
	var ah, ai, w, aj, ak, l, al, G, am, n, j, an, o, x, d, ao int32
	var ap, aq, p, y, ar, q, as, at, r, au, av, aw, z, ax, ay, az int32
	var aA, aB, H, I, J, aC, aD, s, aE, aF, A, B, aG, aH, aI, f int32
	var g, h, aJ, aK, aL, aM, aN, aO, C, aP, aQ, aR int32
	_, _ = ay, aA
	t = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	k = t
	D = t
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	e = t
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	i = D
i:
	ac = m.G1
	E = 0
	if base.B2i32(ac == E)|base.B2i32(e == E) != 0 {
		goto j
	}
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	v = k
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	w = i
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	x = v
	d = w
q:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	q = x
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	r = q
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	z = r
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	I = z
A:
	J = I
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	s = J
D:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	A = s
	B = d
b:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = Q
	k = S
	D = R
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = h
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	m.StepsLeft = b
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = ab
	goto i
j:
	m.StepsLeft = b - 1
	Fn1699(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		f = k
		g = i
		h = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	af = Fn1926(m, c, 0)
	a = m.M
	b = m.StepsLeft
	F = 1
	ag = m.G1
	if ag == F {
		f = k
		g = i
		h = F
		goto a
	}
	v = af
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = ai
	goto o
p:
	if w == 0 {
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al < 0 {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	j = l
K:
	an = *(*int32)(unsafe.Add(a, uint32(j)+36))
	o = an - 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = o
	if o != 0 {
		A = o
		B = j
		goto b
	}
	x = o
	d = j
	goto q
c:
	if n == 0 {
		A = v
		B = n
		goto b
	}
	j = n
	goto K
J:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ak
	goto c
r:
	m.StepsLeft = b - 1
	Fn1927(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		f = x
		g = d
		h = 2
		goto a
	}
	goto s
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)+44))
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if y != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = p
M:
	if p != 0 {
		goto N
	}
O:
	ar = *(*int32)(unsafe.Add(a, _consts[26]))
	q = base.B2i32(ar == 0)
	goto u
L:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = p
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = y
	goto O
v:
	if q != 0 {
		J = q
		goto B
	}
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	r = at
	goto w
x:
	m.StepsLeft = b - 1
	av = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = r
		g = d
		h = 3
		goto a
	}
	z = av
	goto y
z:
	ay = 18699368
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = az - z
	aA = 18699404
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	H = aB - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = H
	I = H
	goto A
C:
	aD = *(*int32)(unsafe.Add(a, _consts[30]))
	s = aD
	goto D
E:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = s
		g = d
		h = 4
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn1928(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		f = A
		g = B
		h = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return 0
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, j int32
	var h, u, l, b, C, D, E, ap, aq, ar, as, at, au, av, v, aw int32
	var ax, F, G, ay, n, d, g, H, az, I, aA, o, aB, J, aC, aD int32
	var K, aE, aF, L, w, p, aG, aH, q, N, k, O, aI, aJ, x, aK int32
	var r, P, aL, Q, R, S, aM, s, T, y, aN, z, aO, A, aP, aQ int32
	var U, aR, B, aS, V, aT, aU, W, t, aV, X, Y, Z, aa, ab, aW int32
	var aX, aY, aZ, a0, a1, f, a2, a3, a4 int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	j = l0
	h = l1
	u = l2
	l = l3
	b = l4
	C = i
	D = i
	E = i
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	v = i
f:
	aw = m.G1
	if aw != 0 {
		goto g
	}
	ax = m.G0
	F = ax - 16
	m.G0 = F
	G = 1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = G
	d = ay
	g = F
	H = base.B2i32(uint32(G) < uint32(h))
h:
	az = m.G1
	I = 0
	if H&base.B2i32(az == I) == I {
		goto i
	}
	w = j
	p = h
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	s = w
	T = l
	y = n
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	A = s
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
	B = A
p:
	aS = m.G1
	if aS == 0 {
		t = B
		goto a
	}
	V = B
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	W = V
s:
	t = W
a:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	j = ah
	h = ai
	u = aj
	l = ak
	b = al
	C = ao
	D = am
	E = an
	goto d
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 32
	m.StepsLeft = c
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto f
g:
	n = C
	d = D
	g = E
	H = i
	goto h
i:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	o = j
v:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(v == J) != 0 {
		goto w
	}
x:
	aD = m.G1
	if aD == 0 {
		t = o
		goto a
	}
	K = o
y:
	aE = m.G1
	if aE != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	L = base.B2i32(aF != 0)
A:
	w = K
	p = L
	goto j
u:
	if h != 0 {
		K = j
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 78884
	*(*int32)(unsafe.Add(a, uint32(g))) = 16838181
	o = 11
	goto v
w:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, g)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		X = o
		Y = h
		Z = l
		aa = n
		ab = 0
		goto b
	}
	goto x
z:
	L = h
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aH = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != 0 {
		goto B
	}
	Q = q
	R = n
	S = q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	s = base.B2i32(u == 0)
	T = Q
	y = R
	goto l
B:
	k = N
	O = q
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if p == aI {
		goto E
	}
	r = O
F:
	P = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if P != 0 {
		k = P
		O = r
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = r
	R = r | 1
	S = aL
	goto C
E:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	x = 32
	aK = aJ | x
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(x)
	r = x
	goto F
m:
	if s != 0 {
		V = s
		goto q
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aO != 0 {
		t = z
		goto a
	}
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	aQ = Fn2084(m, d)
	a = m.M
	c = m.StepsLeft
	U = 1
	aR = m.G1
	if aR == U {
		X = A
		Y = p
		Z = T
		aa = y
		ab = U
		goto b
	}
	B = aQ
	goto p
r:
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aU)
	W = 0
	goto s
t:
	m.G0 = g + 16
	m.StepsLeft = c
	return t
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, an, ao, ap, aq, ar, d, as, at, au, av, aw, f, b, g, T int32
	var U, ax, ay, az, aA, aB, aC, aD, o, aE, V, p, h, aF, q, aG int32
	var W, aH, aI, x, aJ, X, Y, y, aK, aL, Z, z, aM, aN, aO, aP int32
	var A, aa, aQ, i, j, r, aR, ab, aS, aT, ac, aU, s, aV, ad, ae int32
	var B, k, aW, af, C, ag, ah, aX, aY, D, E, F, t, ai, aZ, a0 int32
	var a1, aj, u, a2, G, H, I, J, K, L, a3, a4, a5, a6, a7, a8 int32
	var e, a9, ba, bb int32
	var bc, bd, l, N, ak, be, al, bf, n, v, O, P, Q, am, R, S int64
	w = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	f = l0
	b = l1
	g = l2
	l = l3
	T = w
	U = w
	N = 0
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = w
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	p = T
	h = U
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	q = p
k:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	x = h
m:
	aJ = m.G1
	if x != 0 {
		goto n
	}
	X = 1
o:
	if X == 0 {
		u = q
		goto a
	}
	Y = q
	y = x
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	i = f
	j = g
	n = l
	r = Y
	v = N
r:
	aR = m.G1
	if j != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	B = j
	k = r
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	D = i
	E = b
	F = B
	Q = n
	t = k
	ai = y
	am = v
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	aj = t
z:
	u = aj
a:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 36
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = as
	b = aw
	g = at
	l = bc
	T = au
	U = av
	N = bd
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = S
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 36
	m.StepsLeft = c
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto g
h:
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	p = base.B2i32(V == 0)
	h = V
	goto i
j:
	if p != 0 {
		Y = p
		y = h
		goto p
	}
	q = 266
	goto k
l:
	m.StepsLeft = c - 1
	aH = m.T0[h].(func(*base.Module, int32) int32)(m, 201)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		G = f
		H = b
		I = g
		R = l
		J = q
		K = h
		S = N
		L = 0
		goto b
	}
	x = aH
	goto m
n:
	X = aJ
	goto o
q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aL != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	ak = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+24))
	be = int64(*(*int32)(unsafe.Add(a, uint32(aM)+192)))
	if be < ak {
		A = z
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO < 3 {
		A = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = aP
c:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	al = base.I64_extend_i32_s(aa)
	bf = base.I64_rem_s(l, al)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = aa
	j = aQ
	n = bf
	r = 0
	v = al
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto C
s:
	ab = aR
	goto t
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
	s = j
E:
	aV = m.G1
	if aV != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s != 0 {
		goto G
	}
	ad = 7
H:
	ae = ad
I:
	B = s
	k = ae
	goto v
D:
	m.StepsLeft = c - 1
	aT = Fn1669(m, v)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aU = m.G1
	if aU == ac {
		G = i
		H = b
		I = j
		R = n
		J = r
		K = y
		S = v
		L = ac
		goto b
	}
	s = aT
	goto E
F:
	ae = r
	goto I
G:
	ad = 0
	goto H
w:
	if n == 0 {
		u = k
		goto a
	}
	if k != 0 {
		u = k
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = base.I32_wrap_i64(n)
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = i - C
	if O < base.I64_extend_i32_s(ag)+P {
		goto J
	}
	ah = ag
K:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	D = ah
	E = aY
	F = C + B
	Q = P
	t = af
	ai = C
	am = O
	goto x
J:
	ah = base.I32_wrap_i64(O - P)
	goto K
y:
	m.StepsLeft = c - 1
	a0 = m.T0[E].(func(*base.Module, int32, int32, int32, int64) int32)(m, t, F, D, Q)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		G = D
		H = E
		I = F
		R = Q
		J = t
		K = ai
		S = am
		L = 2
		goto b
	}
	aj = a0
	goto z
A:
	m.StepsLeft = c
	return u
}
func Fn2184(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var a, c, i, s, t, f, j, k, u, v, w, x, y, z, l, n int32
	var o, A, B, C, D, e, h, g, E, p, q, r int32
	a = 0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = l0 + a
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch i - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto e
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto f
	default:
	}
	switch i - 194 {
	case 0:
		goto g
	default:
	case 31:
		goto h
	case 32:
		goto i
	case 33:
		goto j
	case 45:
		goto k
	}
a:
	m.StepsLeft = d
	return a
l:
	e = a + 2
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = l0 + e
	g = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if g != 226 {
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h+1))))
	if E != 128 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h+2))))
	if p&254 == 168 {
		goto o
	}
c:
	e = e + 1
	goto m
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if D != 160 {
		goto a
	}
	a = a + 2
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if B != 154 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if C != 128 {
		goto a
	}
	a = a + 3
	goto b
i:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	switch z - 128 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
j:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if x != 128 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if y != 128 {
		goto a
	}
	a = a + 3
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if v != 187 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if w != 191 {
		goto a
	}
	a = a + 3
	goto b
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	switch s - 42 {
	case 0:
		goto r
	default:
		goto a
	case 5:
		goto l
	}
e:
	a = a + 1
	goto b
r:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if t == 0 {
		goto a
	}
	f = a + 4
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j-1))))
	if k != 47 {
		goto t
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j-2))))
	if u == 42 {
		a = f
		goto b
	}
u:
	f = f + 1
	goto s
t:
	if k == 0 {
		goto a
	}
	goto u
q:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if A != 159 {
		goto a
	}
	a = a + 3
	goto b
p:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if 0 <= base.I32_extend8_s(l) {
		goto a
	}
	n = l & 255
	if 139 <= uint32(n) {
		goto v
	}
w:
	a = a + 3
	goto b
v:
	o = n - 168
	if 7 < uint32(o) {
		goto a
	}
	if int32(1)<<(uint(o)%32)&131 == 0 {
		goto a
	}
	goto w
d:
	a = q + base.B2i32(r != 0)
	goto b
o:
	q = e + 2
	r = p
	goto d
n:
	if 13 < uint32(g) {
		goto c
	}
	if int32(1)<<(uint(g)%32)&9217 == 0 {
		goto c
	}
	q = e
	r = g
	goto d
}
func Fn2196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aQ, aR, aS, aT, aU, l, aV, aW, aX, aY, aZ, a0, h, e, N int32
	var u, ac, O, a1, a2, a3, a4, a5, a6, a7, n, a8, a9, v, ba, ad int32
	var ae, bb, bc, o, bd, be, i, bf, P, af, Q, ag, bg, R, c, d int32
	var ah, bh, bi, G, ai, aj, bj, bk, bl, bm, bn, bo, ak, al, am, bp int32
	var bq, br, bs, w, S, H, bt, an, ao, ap, aq, bu, I, j, bv, ar int32
	var bw, J, K, bx, T, by, bz, U, bA, as, at, bB, bC, V, au, f int32
	var W, k, bD, bE, p, bF, av, bG, aw, bH, bI, bJ, bK, bL, ax, bM int32
	var bN, q, X, bO, bP, bQ, bR, bS, bT, bU, Y, bV, bW, ay, bX, x int32
	var az, aA, bY, aB, bZ, b0, b1, b2, b3, Z, b4, aC, b5, g, aa, b6 int32
	var b7, b8, b9, aD, ca, aE, ab, cb, aF, cc, cd, aG, aH, y, ce, aI int32
	var aJ, aK, aL, cf, cg, ch, ci, cj, ck, aM, cl, cm, cn, co, cp, cq int32
	var cr, L, cs, aN, ct, cu, z, r, A, cv, cw, cx, aO, aP, cy, B int32
	var C, D, E, F, cz, cA, cB, cC, cD, cE, s, cF, cG, cH int32
	_ = ct
	t = 0
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	h = l0
	e = l1
	N = t
	u = t
	ac = t
	O = t
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	n = t
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	v = ac
o:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(n == ad) != 0 {
		goto p
	}
	o = N
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	i = O
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	I = o
	j = u
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	J = e
	K = I
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	U = J
y:
	bA = m.G1
	if bA == 0 {
		z = U
		r = K
		A = j
		goto e
	}
	as = U
	at = K
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	au = at
B:
	f = as
	W = au
	k = j
g:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	p = W
D:
	bF = m.G1
	if p != 0 {
		goto E
	}
	av = 1
F:
	if av != 0 {
		goto G
	}
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	L = f
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
L:
	z = L
	r = p
	A = k
e:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 4) != 0 {
		goto M
	}
N:
	cx = m.G1
	if cx != 0 {
		goto O
	}
	aO = 1
P:
	aP = aO
Q:
	cy = m.G1
	if cy == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = aV
	e = a0
	N = aW
	u = aX
	ac = aY
	O = aZ
	goto k
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = F
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = E
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	n = a7
	goto m
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = a9
	goto o
p:
	ae = 0
	m.StepsLeft = b - 1
	bb = Fn2183(m, h, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = e
		C = N
		D = u
		E = O
		F = ae
		goto d
	}
	o = bb
	goto q
r:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+35)))
	i = be
	goto s
t:
	if i != 0 {
		f = e
		W = o
		k = u
		goto g
	}
	if o <= 0 {
		f = e
		W = o
		k = u
		goto g
	}
	P = o - 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	Q = P + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(P+v+af))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[32]))))
	if bg != 0 {
		P = Q
		goto S
	}
	if ag == 0 {
		goto T
	}
	R = Q + v
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = R + c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ah - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto U
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto V
	default:
	}
	switch ah - 194 {
	case 0:
		goto W
	default:
	case 31:
		goto X
	case 32:
		goto Y
	case 33:
		goto Z
	case 45:
		goto aa
	}
a:
	aq = c + Q
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v+aq))))
	I = base.B2i32(bu == 0)
	j = aq
	goto u
T:
	m.StepsLeft = b
	return 0
ab:
	w = c + 2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + w
	H = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if H != 226 {
		goto ad
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if bt != 128 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if an&254 == 168 {
		goto ae
	}
f:
	w = w + 1
	goto ac
W:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bs != 160 {
		goto a
	}
	c = c + 2
	goto b
X:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bq != 154 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if br != 128 {
		goto a
	}
	c = c + 3
	goto b
Y:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch bo - 128 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		goto a
	}
Z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bm != 128 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bn != 128 {
		goto a
	}
	c = c + 3
	goto b
aa:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bk != 187 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bl != 191 {
		goto a
	}
	c = c + 3
	goto b
V:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch bh - 42 {
	case 0:
		goto ah
	default:
		goto a
	case 5:
		goto ab
	}
U:
	c = c + 1
	goto b
ah:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bi == 0 {
		goto a
	}
	G = c + 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = R + G
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai-1))))
	if aj != 47 {
		goto aj
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ai-2))))
	if bj == 42 {
		c = G
		goto b
	}
ak:
	G = G + 1
	goto ai
aj:
	if aj == 0 {
		goto a
	}
	goto ak
ag:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bp != 159 {
		goto a
	}
	c = c + 3
	goto b
af:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= base.I32_extend8_s(ak) {
		goto a
	}
	al = ak & 255
	if 139 <= uint32(al) {
		goto al
	}
am:
	c = c + 3
	goto b
al:
	am = al - 168
	if 7 < uint32(am) {
		goto a
	}
	if int32(1)<<(uint(am)%32)&131 == 0 {
		goto a
	}
	goto am
h:
	c = ao + base.B2i32(ap != 0)
	goto b
ae:
	ao = w + 2
	ap = an
	goto h
ad:
	if 13 < uint32(H) {
		goto f
	}
	if int32(1)<<(uint(H)%32)&9217 == 0 {
		goto f
	}
	ao = w
	ap = H
	goto h
v:
	if I != 0 {
		as = e
		at = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = j
	ar = base.B2i32(e == 0)
	if e == 0 {
		z = e
		r = ar
		A = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bw
	K = ar
	goto w
x:
	T = 1
	m.StepsLeft = b - 1
	by = Fn1729(m, J, 16923905, -1, T, -1)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == T {
		B = J
		C = K
		D = j
		E = i
		F = T
		goto d
	}
	U = by
	goto y
A:
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+37)) = uint8(bC)
	V = 0
	if V < j {
		aP = V
		goto Q
	}
	au = V
	goto B
C:
	bE = base.B2i32(f == 0)
	if f == 0 {
		z = f
		r = bE
		A = k
		goto e
	}
	p = base.B2i32(i == 0)
	goto D
E:
	av = bF
	goto F
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(n == 2) != 0 {
		goto an
	}
ao:
	cp = m.G1
	if cp == 0 {
		z = f
		r = p
		A = k
		goto e
	}
	goto H
an:
	aw = 0
	bH = m.G1
	if bH == 2 {
		goto ap
	}
	q = f
	X = aw
aq:
	bO = m.G1
	if bO == 2 {
		goto ar
	}
	Y = aw
as:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto at
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+17)))
	x = ay
	az = base.B2i32(bX&144 == 0)
au:
	if az != 0 {
		goto av
	}
	aA = 1
aw:
	if aA != 0 {
		goto ax
	}
ay:
	b2 = m.G1
	if b2 == 0 {
		goto az
	}
aA:
	Z = x
aB:
	b4 = m.G1
	if b4 == 0 {
		goto aC
	}
	g = q
	aa = Z
aD:
	b6 = m.G1
	if b6 == 0 {
		goto aE
	}
	ab = aa
aF:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Y == 1) != 0 {
		goto aG
	}
aH:
	cd = m.G1
	if cd == 0 {
		goto aI
	}
c:
	co = m.G1
	if co == 1 {
		B = f
		C = p
		D = k
		E = i
		F = 2
		goto d
	}
	goto ao
ap:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	bN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	q = bM
	X = bN
	goto aq
i:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aL
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	goto c
ar:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	Y = bU
	goto as
at:
	x = X
	az = X
	goto au
av:
	aA = bV
	goto aw
ax:
	bY = m.G1
	aB = 0
	if base.B2i32(bY == aB)|base.B2i32(Y == aB) != 0 {
		goto aJ
	}
aK:
	b0 = m.G1
	if b0 == 0 {
		goto aL
	}
	goto ay
aJ:
	m.StepsLeft = b - 1
	Fn1730(m, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aJ = q
		aK = x
		aL = 0
		goto i
	}
	goto aK
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = b1
	goto aB
az:
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(b3)
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 7
	aC = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+83)))
	g = aC
	aa = b5
	goto aD
aE:
	if aa != 0 {
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if b7 != 0 {
		goto c
	}
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < b9 {
		goto aM
	}
aN:
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aD)
	ca = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = ca + 1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if aE == aD {
		goto c
	}
	ab = aE
	goto aF
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto aN
aG:
	m.StepsLeft = b - 1
	Fn1725(m, ab, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cc = m.G1
	if cc == aF {
		aJ = g
		aK = ab
		aL = aF
		goto i
	}
	goto aH
aI:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 7
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+164))
	if aH == 0 {
		goto c
	}
	y = aH
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 7
	ce = *(*int32)(unsafe.Add(a, uint32(y)+40))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ce + 1
	aI = *(*int32)(unsafe.Add(a, uint32(y)+164))
	if aI != 0 {
		y = aI
		goto aO
	}
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	L = cr
	goto J
K:
	aN = 1
	m.StepsLeft = b - 1
	ct = Fn1729(m, L, 16923905, -1, aN, -1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aN {
		B = L
		C = p
		D = k
		E = i
		F = 3
		goto d
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn2185(m, h)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		B = z
		C = r
		D = A
		E = i
		F = 4
		goto d
	}
	goto N
O:
	aO = r
	goto P
R:
	m.StepsLeft = b
	return aP
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aK, aL, aM, aN, aO, N, aP, aQ, j, O, aR, aS, aT, aU, aV int32
	var aW, aX, P, aY, aZ, Q, a0, R, d, a1, S, a2, k, T, x, l int32
	var f, y, c, e, U, V, a3, W, X, a4, Y, Z, a5, o, aa, z int32
	var A, ab, ac, ad, a6, a7, p, ae, q, af, B, C, ag, ah, ai, a8 int32
	var a9, r, aj, s, ak, D, E, al, am, an, ba, bb, t, ao, ap, bc int32
	var g, F, G, h, aq, ar, u, bd, as, at, H, I, au, av, v, i int32
	var aw, ax, be, bf, bg, bh, bi, bj, bk, bl, J, K, ay, az, L, aA int32
	var aB, bm, bn, aC, aD, aE, aF, aG, w, bo, aH, bp, aI, bq, br, bs int32
	var bt, bu, bv, bw, bx, aJ, by, bz, bA int32
	_ = bd
	n = 0
	aK = m.G1
	if aK == 2 {
		goto m
	}
	j = l0
	O = n
n:
	aR = m.G1
	if aR == 2 {
		goto o
	}
	P = n
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	R = n
	d = O
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
t:
	bp = m.G1
	aI = 0
	if base.B2i32(bp == aI)|base.B2i32(P == aI) != 0 {
		goto u
	}
a:
	br = m.G1
	if br == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = aP
	O = aQ
	goto n
x:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = d
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	m.StepsLeft = b
	return
o:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	P = aX
	goto p
q:
	aZ = m.G0
	Q = aZ - 16
	m.G0 = Q
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	R = a0
	d = Q
	goto r
s:
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != 0 {
		goto y
	}
	k = 0
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T == 0 {
		l = k
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if x <= k {
		l = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	l = x
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y&4096 != 0 {
		goto A
	}
	if f == 0 {
		w = l
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < g {
		goto B
	}
	aF = l
	aG = y
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aG
	w = aF
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = w + 1
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(bo)+140))
	if w < aH {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	goto t
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	k = a2
	goto z
A:
	c = d + 12
	if f != 0 {
		goto D
	}
E:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = bc
	goto c
D:
	e = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if U == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= a3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if W == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= a4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X
e:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= a5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa <= 0 {
		goto g
	}
	z = o + 8
	A = aa
	ab = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac == 0 {
		p = A
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= a6 {
		p = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = a7
h:
	ae = ab + 1
	if ae < p {
		z = z + 16
		A = p
		ab = ae
		goto G
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if q == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af <= 0 {
		goto i
	}
	B = q + 8
	C = af
	ag = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah == 0 {
		r = C
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= a8 {
		r = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	r = a9
j:
	aj = ag + 1
	if aj < r {
		B = B + 16
		C = r
		ag = aj
		goto H
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if s == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak <= 0 {
		goto k
	}
	D = s + 8
	E = ak
	al = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if am == 0 {
		t = E
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= ba {
		t = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	t = bb
l:
	ao = al + 1
	if ao < t {
		D = D + 16
		E = t
		al = ao
		goto I
	}
k:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ap != 0 {
		e = ap
		goto F
	}
	goto E
B:
	F = f + 8
	G = g
	h = l
	aq = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if ar != 0 {
		goto K
	}
	H = G
	I = h
L:
	au = aq + 1
	if au < H {
		F = F + 16
		G = H
		h = I
		aq = au
		goto J
	}
	av = g & 3
	v = 0
	if 4 <= uint32(g) {
		goto M
	}
	ay = v
	az = v
N:
	L = f + az<<4 + 8
	aA = ay
	aB = av
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aC = bn | aA
	aD = aB - 1
	if aD != 0 {
		L = L + 16
		aA = aC
		aB = aD
		goto O
	}
	aE = aC
P:
	aF = I
	aG = y | aE&4194824
	goto C
K:
	u = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	bd = base.B2i32(h < u)
	if h < u {
		goto Q
	}
	as = G
R:
	if h < u {
		goto S
	}
	at = h
T:
	H = as
	I = at
	goto L
Q:
	as = g
	goto R
S:
	at = u
	goto T
M:
	i = f + 56
	aw = v
	ax = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(i-16)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(i-32)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i-48)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	J = bf | (bh | (bj | (bl | aw)))
	K = ax + 4
	if g&2147483644 != K {
		i = i - -64
		aw = J
		ax = K
		goto U
	}
	if av == 0 {
		aE = J
		goto P
	}
	ay = J
	az = K
	goto N
u:
	m.StepsLeft = b - 1
	Fn1725(m, j, 16970054, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto x
	}
	goto a
v:
	m.G0 = d + 16
	goto w
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a4, a5, a6, a7, a8, j, a9, ba, bb, bc, bd, be, bf, k, p int32
	var l, q, au, av, aw, bg, bh, bi, bj, bk, bl, bm, A, bn, ax, bo int32
	var d, B, e, bp, bq, ay, az, aA, C, D, E, br, bs, F, bt, aB int32
	var bu, bv, bw, aC, aD, S, bx, G, H, n, I, T, by, aE, bz, aF int32
	var aG, J, t, h, r, aH, bA, aI, bB, K, L, bC, bD, N, bE, U int32
	var bF, bG, bH, bI, bJ, u, bK, bL, bM, bN, f, c, v, aJ, bO, bP int32
	var bQ, bR, bS, bT, bU, O, bV, aK, bW, i, aL, bX, bY, bZ, b0, b1 int32
	var aM, b2, b3, s, b4, aN, b5, aO, b6, b7, b8, P, aP, b9, ca, cb int32
	var V, W, cc, aQ, w, cd, aR, X, Y, Z, aa, ce, cf, cg, ch, ci int32
	var cj, x, ck, cl, cm, ab, aS, cn, ac, co, aT, cp, ad, ae, af, ag int32
	var aU, aV, aW, cq, cr, cs, Q, ct, aX, cu, cv, cw, cx, cy, ah, cz int32
	var cA, cB, R, y, ai, cC, cD, cE, cF, cG, cH, cI, aj, cJ, aY, cK int32
	var cL, g, cM, cN, aZ, cO, cP, cQ, cR, a0, a1, cS, cT, cU, cV, cW int32
	var cX, ak, cY, cZ, c0, al, c1, a2, c2, am, an, ao, ap, aq, ar, as int32
	var c3, c4, c5, c6, c7, c8, o, c9, da, db int32
	var dc, a3, at int64
	z = 0
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = l0
	p = l1
	l = l2
	q = l3
	au = z
	av = z
	aw = z
k:
	bg = m.G1
	if bg == 2 {
		goto l
	}
	A = z
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	d = au
	B = av
	e = aw
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	C = p
	D = d
	E = B
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	F = k
s:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(A == aB) != 0 {
		goto t
	}
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	aC = e
w:
	aD = F
	S = aC
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	G = aD
	H = C
	n = D
	I = E
	T = S
f:
	by = m.G1
	if by == 0 {
		goto z
	}
	aF = I
	aG = T
A:
	J = G
	t = H
	h = n
	r = aF
	aH = aG
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	K = l
	L = aH
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	N = J
F:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
	ac = N
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	aT = ac
J:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	ae = aT
	af = t
	ag = K
	aU = h
	aV = r
	aW = L
L:
	cq = m.G1
	if cq == 0 {
		goto M
	}
	Q = ae
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(A == 2) != 0 {
		goto O
	}
	a2 = Q
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = a9
	p = bf
	l = ba
	q = bb
	au = bc
	av = bd
	aw = be
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = as
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ar
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 28
	m.StepsLeft = b
	return
l:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	A = bm
	goto m
n:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+52))
	d = bo
	B = base.B2i32(ax == 0)
	e = ax
	goto o
p:
	if B != 0 {
		G = k
		H = p
		n = d
		I = B
		T = e
		goto f
	}
	bq = base.B2i32(d == 0)
	if d == 0 {
		G = k
		H = p
		n = d
		I = bq
		T = e
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay < e {
		J = k
		t = p
		h = d
		r = ay
		aH = e
		goto B
	}
	az = d + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az+e<<4-16)))
	C = aA
	D = az
	E = base.B2i32(aA == 0)
	goto q
r:
	if E != 0 {
		aD = k
		S = e
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	F = bs
	goto s
t:
	m.StepsLeft = b - 1
	Fn1664(m, F, C)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		am = F
		an = C
		ao = l
		ap = D
		aq = E
		ar = e
		as = 0
		goto a
	}
	goto u
v:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aC = bw
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(D+S<<4-16))) = q
	m.StepsLeft = b
	return
z:
	aE = base.B2i32(n == 0)
	if n == 0 {
		ae = G
		af = H
		ag = l
		aU = n
		aV = I
		aW = aE
		goto L
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = bz
	aG = aE
	goto A
C:
	aI = r + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(aI)
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = base.B2i32(r < bB)
	L = aI
	goto D
E:
	if K != 0 {
		aT = J
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	N = bD
	goto F
G:
	U = 0
	bF = m.G1
	if bF == 2 {
		goto S
	}
	f = N
	c = h
	v = q
	aJ = U
	a3 = 0
T:
	bO = m.G1
	if bO == 2 {
		goto U
	}
	O = U
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	i = aJ
	aL = U
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	at = a3
Z:
	b1 = m.G1
	aM = 0
	if base.B2i32(b1 == aM)|base.B2i32(O == aM) != 0 {
		goto aa
	}
	s = i
ab:
	b4 = m.G1
	if s != 0 {
		goto ac
	}
	aN = 1
ad:
	if aN == 0 {
		w = s
		goto ae
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(O == 1) != 0 {
		goto af
	}
ag:
	b7 = m.G1
	b8 = m.G1
	if b8 != 0 {
		goto ah
	}
	P = base.B2i32(v == 0)
ai:
	if P != 0 {
		goto aj
	}
	aP = 1
ak:
	if aP != 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	V = P
	W = s
g:
	cc = m.G1
	if cc != 0 {
		goto ao
	}
	aQ = V
ap:
	w = aQ
ae:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = 1
	cn = m.G1
	if cn == aS {
		am = N
		an = t
		ao = K
		ap = h
		aq = r
		ar = L
		as = aS
		goto a
	}
	ac = ab
	goto H
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dc = *(*int64)(unsafe.Add(a, uint32(u)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bK
	c = bN
	v = bL
	aJ = bM
	a3 = dc
	goto T
c:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aa
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = at
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	ab = 0
	goto b
U:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK << 1
	bW = *(*int32)(unsafe.Add(a, uint32(f)+380))
	i = aK<<5 | 8
	aL = base.B2i32(uint32(bW) <= uint32(c))
	goto X
Y:
	if aL != 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(bY) <= uint32(c) {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(c) < uint32(bZ) {
		goto d
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint32(i) <= uint32(b0) {
		V = c
		W = i
		goto g
	}
d:
	at = base.I64_extend_i32_u(i)
	goto Z
ar:
	if 129 <= uint32(i) {
		goto d
	}
	V = c
	W = i
	goto g
aa:
	m.StepsLeft = b - 1
	b2 = Fn1685(m, f, c, at)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		Y = c
		Z = i
		aa = 0
		goto c
	}
	s = b2
	goto ab
ac:
	aN = b4
	goto ad
af:
	m.StepsLeft = b - 1
	Fn1864(m, f, c)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b6 = m.G1
	if b6 == aO {
		Y = c
		Z = s
		aa = aO
		goto c
	}
	goto ag
ah:
	P = c
	goto ai
aj:
	aP = b7
	goto ak
al:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(O == 2) != 0 {
		goto as
	}
at:
	goto am
as:
	m.StepsLeft = b - 1
	Fn1664(m, f, v)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		Y = P
		Z = s
		aa = 2
		goto c
	}
	goto at
an:
	ab = 0
	goto b
ao:
	aQ = W
	goto ap
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	X = w + aR<<4
	*(*int32)(unsafe.Add(a, uint32(X+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(X+8))) = v
	ab = w
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = ac
	m.StepsLeft = b
	return
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	ad = h + r<<4
	*(*int32)(unsafe.Add(a, uint32(ad+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ad+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = h
	m.StepsLeft = b
	return
M:
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+8)) = uint16(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	Q = cs
	goto N
O:
	aX = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	R = Q
	y = q
	ai = aX
av:
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	aj = aX
ax:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(aj == aY) != 0 {
		goto ay
	}
	g = ai
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
aB:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(aj == 1) != 0 {
		goto aC
	}
aD:
	cP = m.G1
	if cP == 0 {
		goto aE
	}
aF:
	cQ = m.G1
	if cQ == 0 {
		goto aG
	}
h:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c1 = m.G1
	if c1 == 1 {
		am = Q
		an = af
		ao = ag
		ap = aU
		aq = aV
		ar = aW
		as = 2
		goto a
	}
	a2 = al
	goto P
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	R = cz
	y = cB
	ai = cA
	goto av
i:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a1
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = R
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = a0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	al = 0
	goto e
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aj = cI
	goto ax
ay:
	m.StepsLeft = b - 1
	cK = Fn1684(m, R, 72)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		a0 = ai
		a1 = 0
		goto i
	}
	g = cK
	goto az
aA:
	if g != 0 {
		goto aF
	}
	if y == 0 {
		goto h
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1664(m, R, y)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cO = m.G1
	if cO == aZ {
		a0 = g
		a1 = aZ
		goto i
	}
	goto aD
aE:
	al = g
	goto e
aG:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	goto h
aH:
	al = g
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = a2
	goto R
}
func Fn2457(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, K, L, N, O, P, i, Q, R, S, T, U, d, f, C, D int32
	var E, V, W, X, Y, Z, aa, ab, j, ac, ad, g, y, ae, z, e int32
	var o, af, p, ag, F, ah, ai, G, aj, ak, H, q, r, al, am, s int32
	var an, ao, I, ap, aq, A, ar, as, k, at, au, av, aw, B, ax, ay int32
	var az, b, aA, aB, aC, t, aD, u, v, w, x, aE, aF, aG, aH, aI int32
	var aJ, l, aK, aL, aM int32
	var J, h int64
	_ = ao
	n = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	d = l0
	f = l1
	C = n
	D = n
	E = n
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	j = n
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	z = C
	e = D
	o = E
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	p = z
j:
	ag = m.G1
	F = 0
	if base.B2i32(ag == F)|base.B2i32(j == F) != 0 {
		goto k
	}
	G = p
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	q = G
	r = o
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	s = r
p:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
t:
	A = s
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	k = q
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	av = m.G1
	if av == 0 {
		goto z
	}
	B = d
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	b = k
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
E:
	t = b
b:
	aD = m.G1
	if aD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = Q
	f = U
	C = R
	D = S
	E = T
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = c
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto f
g:
	ad = m.G0
	g = ad - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1161
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1162
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ae)
	z = y
	e = g
	o = base.B2i32(f == y)
	goto h
i:
	if o != 0 {
		t = z
		goto b
	}
	p = e + 4
	goto j
k:
	m.StepsLeft = c - 1
	ah = Fn1844(m, p, f)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = d
		v = p
		w = o
		x = 0
		goto a
	}
	G = ah
	goto l
m:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if ak == 0 {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
		q = H
		r = base.B2i32(uint32(H) < 2)
		goto n
	}
	t = f
	goto b
o:
	if r != 0 {
		A = r
		goto u
	}
	am = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(am)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1188
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1189
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	s = e + 4
	goto p
q:
	m.StepsLeft = c - 1
	ao = Fn1844(m, s, f)
	a = m.M
	c = m.StepsLeft
	I = 1
	ap = m.G1
	if ap == I {
		u = d
		v = q
		w = s
		x = I
		goto a
	}
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(q)
	goto t
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	k = as
	goto w
x:
	m.StepsLeft = c - 1
	Fn1664(m, k, f)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = d
		v = k
		w = A
		x = 2
		goto a
	}
	goto y
z:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aw
	goto A
B:
	m.StepsLeft = c - 1
	ay = Fn1684(m, B, 52)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = B
		v = k
		w = A
		x = 3
		goto a
	}
	b = ay
	goto C
D:
	if b != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
		aB = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aB)
		aC = 122
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
		goto E
	}
	t = 0
	goto b
F:
	m.G0 = e + 32
	m.StepsLeft = c
	return t
}
func Fn3023(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, N, O, P, Q, R, l, S, T, U, V, c, w, x, y, W int32
	var X, Y, Z, aa, ab, ac, e, ad, C, ae, af, D, f, n, d, ag int32
	var ah, o, ai, aj, p, ak, al, E, am, z, an, ao, ap, aq, ar, F int32
	var G, H, as, at, q, au, av, r, aw, ax, s, ay, az, aA, I, aB int32
	var aC, t, aD, aE, u, aF, aG, aH, A, aI, aJ, aK, aL, aM, J, K int32
	var L, aN, aO, B, aP, aQ, aR, g, h, i, j, aS, aT, aU, aV, aW int32
	var aX, v, aY, aZ, a0 int32
	_, _, _, _ = ao, aq, aJ, aL
	k = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	c = l0
	w = k
	x = k
	y = k
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	e = k
e:
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(e == C) != 0 {
		goto f
	}
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	f = w
	n = x
	d = y
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	o = n
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	p = o
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	z = p
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	G = z
q:
	H = G
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	q = H
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	r = q
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	s = f
y:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	I = s
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	t = I
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	u = t
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	A = u
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	K = A
I:
	L = K
J:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	B = L
L:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = S
	w = V
	x = T
	y = U
	goto c
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = j
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto e
f:
	m.StepsLeft = b - 1
	Fn3024(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		g = w
		h = x
		i = y
		j = 0
		goto a
	}
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = c + 56
	n = base.B2i32(D == 0)
	d = D
	goto i
j:
	if n != 0 {
		r = n
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	o = base.B2i32(ah == 0)
	goto k
l:
	if o != 0 {
		H = o
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[27]))
	p = aj
	goto m
n:
	m.StepsLeft = b - 1
	al = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	am = m.G1
	if am == E {
		g = f
		h = p
		i = d
		j = E
		goto a
	}
	z = al
	goto o
p:
	ao = 18699368
	ap = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ap - z
	aq = 18699404
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	F = ar - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = F
	G = F
	goto q
s:
	at = *(*int32)(unsafe.Add(a, _consts[30]))
	q = at
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		g = f
		h = q
		i = d
		j = 2
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = ax
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn1720(m, s)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		g = s
		h = r
		i = d
		j = 3
		goto a
	}
	I = az
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	t = base.B2i32(aC == 0)
	goto C
D:
	if t != 0 {
		L = t
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	u = aE
	goto E
F:
	m.StepsLeft = b - 1
	aG = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		g = u
		h = r
		i = d
		j = 4
		goto a
	}
	A = aG
	goto G
H:
	aJ = 18699368
	aK = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aK - A
	aL = 18699404
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	J = aM - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = J
	K = J
	goto I
K:
	aO = *(*int32)(unsafe.Add(a, _consts[30]))
	B = aO
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = B
		h = r
		i = d
		j = 5
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return 0
}
func Fn3027(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, c, E, F, G int32
	var H, al, am, an, ao, ap, aq, ar, u, as, v, at, au, av, I, J int32
	var w, aw, i, j, ax, ay, x, y, z, K, az, aA, L, A, N, f int32
	var l, O, B, d, P, C, aB, Q, n, D, aC, aD, R, aE, aF, o int32
	var k, aG, S, aH, T, aI, aJ, p, aK, aL, q, aM, aN, U, aO, r int32
	var aP, aQ, V, W, X, aR, aS, aT, Y, Z, aU, aV, aW, aX, aY, aZ int32
	var g, a0, a1, a2 int32
	var a3, aa, s, t int64
	h = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	E = h
	F = h
	G = h
	H = h
	aa = 0
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	u = h
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	B = E
	d = F
	P = G
	C = H
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	n = B
	D = P
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	o = n
	k = D
	t = aa
n:
	aG = m.G1
	if k != 0 {
		goto o
	}
	S = 1
p:
	if S == 0 {
		q = k
		goto b
	}
	aH = m.G1
	T = 0
	if base.B2i32(aH == T)|base.B2i32(u == T) != 0 {
		goto q
	}
	p = k
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	q = p
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	r = o
u:
	aP = m.G1
	if aP != 0 {
		goto v
	}
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+64)) = uint32(t)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	V = aQ
x:
	W = r
	X = V
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
c:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ag
	E = ak
	F = ah
	G = ai
	H = aj
	aa = a3
	goto f
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = ar
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if at != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+72))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	I = v + av*104
	J = *(*int32)(unsafe.Add(a, uint32(I)+152))
	if J != 0 {
		goto C
	}
	w = 0
D:
	aw = *(*int32)(unsafe.Add(a, uint32(I)+156))
	i = aw - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = base.B2i32(j < 0)
	if j < 0 {
		l = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i < j {
		goto E
	}
	x = j
F:
	if x != 0 {
		goto G
	}
H:
	f = 0
I:
	if 0 <= f {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	l = f
a:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	B = base.B2i32(i == O)
	d = i
	P = l
	C = w
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b
	return 0
C:
	w = J + 1
	goto D
E:
	x = i
	goto F
G:
	y = ay
	z = w
	K = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	L = az - aA
	if L != 0 {
		f = L
		goto I
	}
	A = 1
	N = K - A
	if N != 0 {
		y = y + A
		z = z + A
		K = N
		goto L
	}
	goto H
J:
	if f != 0 {
		l = f
		goto a
	}
	if i <= j {
		l = f
		goto a
	}
	goto K
k:
	if B != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = Q
	D = base.B2i32(uint32(Q) < uint32(d))
	goto l
m:
	if D == 0 {
		goto M
	}
	if n != 0 {
		goto N
	}
	R = 64
O:
	s = base.I64_extend_i32_s(R)
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(s) < uint64(base.I64_extend_i32_u(d)) {
		s = s << 1
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, _consts[33]))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = aF
	k = aE
	t = s
	goto n
M:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = aD
	X = 0
	goto y
N:
	R = n
	goto O
o:
	S = aG
	goto p
q:
	m.StepsLeft = b - 1
	aI = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		Y = k
		Z = 0
		goto d
	}
	p = aI
	goto r
s:
	aL = base.B2i32(p == 0)
	if p == 0 {
		q = aL
		goto b
	}
	m.StepsLeft = b
	return 7
t:
	m.StepsLeft = b - 1
	aN = Fn1672(m, o, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	aO = m.G1
	if aO == U {
		Y = q
		Z = U
		goto d
	}
	r = aN
	goto u
v:
	V = q
	goto x
w:
	m.StepsLeft = b
	return 7
z:
	if d != 0 {
		goto Q
	}
R:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d + aS
	goto c
Q:
	base.MemoryCopy(m, W+X, C, d)
	goto R
A:
	m.StepsLeft = b
	return 0
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, h int32
	var i, j, O, P, as, Q, at, ba, bb, bc, bd, be, bf, bg, k, bh int32
	var bi, au, bj, D, e, bk, av, R, bl, bm, bn, bo, bp, q, bq, br int32
	var bs, bt, bu, S, T, E, aw, ax, bv, bw, bx, by, bz, bA, bB, ay int32
	var bC, bD, U, az, bE, bF, bG, V, W, bH, aA, bI, bJ, aB, bK, bL int32
	var bM, bN, bO, bP, bQ, r, bR, bS, bT, aC, bU, l, bV, aD, bW, bX int32
	var X, c, bY, bZ, aE, b0, s, b1, b2, Y, b3, b4, b5, b6, b7, F int32
	var G, H, b8, I, b9, ca, cb, cc, cd, n, ce, cf, cg, ch, ci, cj int32
	var Z, J, aa, t, ab, aF, ck, cl, cm, cn, co, cp, cq, ac, cr, cs int32
	var g, ad, K, ae, u, ct, aG, af, cu, aH, aI, cv, cw, ag, cx, aJ int32
	var ah, ai, cy, cz, aK, cA, aL, cB, aM, aN, aO, aP, cC, cD, cE, cF int32
	var cG, cH, o, cI, cJ, cK, aQ, cL, aR, cM, cN, aj, cO, cP, ak, L int32
	var cQ, al, v, cR, am, aS, cS, cT, an, aT, cU, cV, ao, aU, cW, cX int32
	var aV, N, ap, aq, aW, cY, cZ, p, ar, c0, c1, c2, c3, c4, w, x int32
	var y, z, A, B, c5, c6, c7, c8, c9, da, f, db, dc, dd int32
	C = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	h = l0
	i = l1
	j = l2
	O = l3
	P = l4
	as = C
	Q = C
	at = C
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	k = C
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	D = as
	e = at
l:
	bk = m.G1
	av = 0
	if base.B2i32(bk == av)|base.B2i32(k == av) != 0 {
		goto m
	}
	l = Q
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	c = D
p:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	s = l
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
t:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	F = h
	G = i
	H = j
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 3) != 0 {
		goto y
	}
	aR = F
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	aj = aR
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	ar = s
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a2
	i = a9
	j = a3
	O = a4
	P = a5
	as = a6
	Q = a8
	at = a7
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 32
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
	k = bg
	goto j
k:
	bi = m.G0
	au = bi - 16
	m.G0 = au
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
	D = bj
	e = au
	goto l
m:
	R = 0
	bl = m.G1
	if bl == 2 {
		goto J
	}
	S = D
	T = 128
	E = 17964340
	aw = R
	ax = R
K:
	bv = m.G1
	if bv == 2 {
		goto L
	}
	ay = R
M:
	bC = m.G1
	if bC == 0 {
		goto N
	}
	V = aw
	W = ax
O:
	bH = m.G1
	aA = 0
	if base.B2i32(bH == aA)|base.B2i32(ay == aA) != 0 {
		goto P
	}
	aB = E
Q:
	bK = m.G1
	if bK == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		w = h
		x = i
		y = j
		z = D
		A = Q
		B = 0
		goto a
	}
	l = aC
	goto n
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	S = bq
	T = br
	E = bs
	aw = bu
	ax = bt
	goto K
S:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = V
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	aC = 0
	goto c
L:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ay = bB
	goto M
N:
	bD = m.G0
	U = bD - 16
	m.G0 = U
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	bE = *(*int32)(unsafe.Add(a, uint32(az+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+328)))
	V = bG
	W = U
	goto O
P:
	m.StepsLeft = b - 1
	bI = Fn4474(m, V, S, T, E)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto S
	}
	aB = bI
	goto Q
R:
	m.G0 = W + 16
	aC = aB
	goto c
o:
	aD = l + 20
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bW&1 == 0 {
		goto T
	}
	X = aD
U:
	*(*int32)(unsafe.Add(a, uint32(X)+120)) = base.B2i32(P&-3 != 0)
	c = X
	goto p
T:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	X = bX
	goto U
q:
	m.StepsLeft = b - 1
	bZ = Fn3047(m, l, h, O, i, j)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		w = h
		x = i
		y = j
		z = c
		A = l
		B = aE
		goto a
	}
	s = bZ
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	goto t
u:
	Y = 2
	m.StepsLeft = b - 1
	Fn3048(m, c, Y, Y, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		w = h
		x = i
		y = j
		z = c
		A = s
		B = Y
		goto a
	}
	goto v
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = b7
	G = b5
	H = b6
	goto x
y:
	I = 0
	b9 = m.G1
	if b9 == 2 {
		goto V
	}
	Z = F
	J = G
	aa = I
	t = 1633
	ab = H
	aF = I
W:
	ck = m.G1
	if ck == 2 {
		goto X
	}
	ac = I
Y:
	cr = m.G1
	if cr == 0 {
		goto Z
	}
	K = Z
	ae = aa
	u = aF
aa:
	ct = m.G1
	if K != 0 {
		goto ab
	}
	aG = 1
ac:
	af = 0
	cu = m.G1
	if base.B2i32(cu == af)|base.B2i32(ac == af) != 0 {
		goto ad
	}
	aH = af
ae:
	if aH != 0 {
		goto af
	}
	ag = ae
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	ah = K
	ai = J
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ac == 1) != 0 {
		goto aj
	}
	aL = t
ak:
	cB = m.G1
	if cB == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cL = m.G1
	if cL == 1 {
		w = F
		x = G
		y = H
		z = c
		A = s
		B = 3
		goto a
	}
	aR = aQ
	goto z
V:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Z = ce
	J = cf
	aa = cg
	t = ch
	ab = ci
	aF = cj
	goto W
e:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = u
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aQ = 0
	goto d
X:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ac = cq
	goto Y
Z:
	cs = m.G0
	g = cs - 32
	m.G0 = g
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	K = base.B2i32(t == ad)
	ae = ad
	u = g
	goto aa
ab:
	aG = ct
	goto ac
ad:
	aH = aG
	goto ae
af:
	aI = 0
	m.StepsLeft = b - 1
	cv = Fn6413(m, t, ab, aI, -1)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aM = K
		aN = J
		aO = ae
		aP = aI
		goto e
	}
	ag = cv
	goto ag
ah:
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aJ
	ah = u + 8
	ai = aJ
	goto ai
aj:
	m.StepsLeft = b - 1
	cz = Fn8784(m, 4743, ah, ag, ai)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cA = m.G1
	if cA == aK {
		aM = ah
		aN = ai
		aO = ag
		aP = aK
		goto e
	}
	aL = cz
	goto ak
al:
	m.G0 = u + 32
	aQ = aL
	goto d
A:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = cN
	goto B
C:
	if aj != 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = 0
	cQ = m.G0
	al = cQ - 16
	if 174 < uint32(ak) {
		goto am
	}
	v = ak
an:
	if v == 0 {
		p = L
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(cR) <= uint32(v) {
		p = L
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	aS = am + 20
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cS&1 == 0 {
		goto ao
	}
	an = aS
ap:
	aT = int32(uint32(v) >> 9)
	cU = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(cU) <= uint32(aT) {
		N = L
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(cV+aT<<2)))
	if ao == 0 {
		N = L
		goto f
	}
	aU = ao + 20
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cW&1 != 0 {
		goto aq
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cX
ar:
	N = aV + v&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = al + 12
	ap = 0
	if N == ap {
		p = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if aq == 0 {
		p = ap
		goto b
	}
	aW = aq + 16
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if cY&32 == 0 {
		p = aW
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	p = cZ
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ar = cP
	goto D
am:
	v = int32(uint32(ak) >> 4)
	goto an
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	an = cT
	goto ap
aq:
	aV = aU
	goto ar
E:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 16846775, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		w = aj
		x = G
		y = H
		z = c
		A = ar
		B = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.G0 = e + 16
	m.StepsLeft = b
	return c4
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, aR, n int32
	var z, P, Q, R, S, T, U, aS, aT, aU, aV, aW, aX, aY, A, aZ int32
	var V, W, X, o, B, Y, Z, i, s, a0, aa, ab, a1, a2, ac, ad int32
	var h, t, a3, ae, af, ag, C, D, a4, ah, E, a5, a6, a7, a8, a9 int32
	var j, ba, bb, bc, bd, be, bf, u, v, F, w, G, ai, bg, p, bh int32
	var bi, bj, bk, bl, bm, bn, H, bo, aj, I, bp, bq, d, br, bs, ak int32
	var q, bt, J, K, al, bu, L, am, bv, an, bw, bx, ao, ap, aq, ar int32
	var by, bz, bA, bB, bC, bD, k, bE, bF, bG, as, bH, at, c, au, bI int32
	var x, bJ, av, r, bK, aw, bL, bM, bN, ax, bO, y, bP, bQ, ay, bR int32
	var N, bS, az, l, bT, O, bU, aA, aB, bV, aC, aD, aE, bW, bX, bY int32
	var bZ, b0, b1, f, b2, b3, b4 int32
	g = 0
	aF = m.G1
	if aF == 2 {
		goto i
	}
	n = l0
	z = l1
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	A = g
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	W = R
	X = S
	o = T
	B = U
n:
	Y = P
	Z = Q
	i = W
	s = X
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	h = Y
	t = Z
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	D = t
s:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(A == ah) != 0 {
		goto t
	}
	at = h
u:
	c = at
	au = D
v:
	bI = m.G1
	if bI != 0 {
		goto w
	}
	x = base.B2i32(c == 0)
x:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	y = x
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
	N = y
B:
	bS = m.G1
	if N != 0 {
		goto C
	}
	az = 1
D:
	if az == 0 {
		aB = c
		goto E
	}
	l = N
a:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	O = c
b:
	bU = m.G1
	if bU != 0 {
		goto G
	}
	aA = 2
H:
	aB = aA
E:
	bV = m.G1
	if bV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 32
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = aK
	z = aR
	P = aL
	Q = aM
	R = aN
	S = aO
	T = aP
	U = aQ
	goto j
c:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aE
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
	m.StepsLeft = b
	return 0
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	A = aY
	goto l
m:
	V = 0
	W = V
	X = V
	o = n + 12
	B = n + 20
	goto n
p:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa&8192 == 0 {
		goto J
	}
	if uint32(int32(uint32(aa)>>15)&127) <= uint32(i) {
		O = o
		goto b
	}
	ac = o
K:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+s)))
	h = ad
	t = base.B2i32(ad == 0)
	goto q
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = a2
	goto K
J:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = base.B2i32(i < ab)
	if i < ab {
		goto L
	}
	O = a1
	goto b
r:
	if t != 0 {
		C = t
		goto d
	}
	ae = h & 3
	if ae != 0 {
		C = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = base.B2i32(af&31 == 7)
	if af&31 == 7 {
		c = h
		au = ag
		goto v
	}
	C = ag
d:
	D = C
	goto s
t:
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	u = h
	v = 7
	F = 16781400
	w = 3361
	G = E
	ai = E
N:
	bg = m.G1
	if bg != 0 {
		goto O
	}
	p = 2
P:
	bh = m.G1
	if bh == 2 {
		goto Q
	}
	H = E
R:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(H == aj) != 0 {
		goto S
	}
	d = G
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	L = v
	am = p
V:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(H == 1) != 0 {
		goto W
	}
X:
	bx = m.G1
	if bx == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		aC = h
		aD = D
		aE = 0
		goto c
	}
	at = as
	goto u
f:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	as = 0
	goto e
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	u = ba
	v = bb
	F = bc
	w = bd
	G = be
	ai = bf
	goto N
O:
	p = ai
	goto P
Q:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	H = bn
	goto R
S:
	I = 0
	m.StepsLeft = b - 1
	bp = Fn8762(m, u, w, I, I)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		ao = v
		ap = p
		aq = G
		ar = I
		goto f
	}
	d = bp
	goto T
U:
	switch d - 2 {
	case 0, 8:
		al = p
		goto Z
	default:
	}
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	J = p
	K = bs & 31
h:
	if K != v {
		goto aa
	}
	al = d
Z:
	as = al
	goto e
aa:
	m.StepsLeft = b - 1
	bu = Fn7947(m, w)
	a = m.M
	b = m.StepsLeft
	L = bu
	am = J
	goto V
g:
	ak = 1
	q = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&ak) == 0 {
		J = q
		K = d&ak | 20
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[37])))
	J = q
	K = bt
	goto h
W:
	m.StepsLeft = b - 1
	Fn4040(m, u, F, L, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bw = m.G1
	if bw == an {
		ao = L
		ap = am
		aq = d
		ar = an
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	x = au
	goto x
y:
	if x != 0 {
		l = x
		goto a
	}
	av = c & 3
	if av != 0 {
		l = av
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = base.B2i32(r&31 != 7)
	if r&31 != 7 {
		l = bK
		goto a
	}
	if r&8192 == 0 {
		goto ab
	}
	bN = base.B2i32(r&4128768 == 0)
	if r&4128768 == 0 {
		l = bN
		goto a
	}
	ax = c + 12
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	y = bO
	goto z
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bL = base.B2i32(aw <= 1)
	if aw <= 1 {
		l = bL
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ax = bM
	goto ac
A:
	m.StepsLeft = b - 1
	bQ = Fn3123(m, y, z)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bR = m.G1
	if bR == ay {
		aC = c
		aD = y
		aE = ay
		goto c
	}
	N = bQ
	goto B
C:
	az = bS
	goto D
F:
	Y = c
	Z = l
	i = i + 1
	s = s + 4
	goto o
G:
	aA = O
	goto H
I:
	m.StepsLeft = b
	return aB
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aP, aQ, aR, aS, aT, B, aU, aV, aW, aX, C, V, c, i, aY int32
	var aZ, a0, a1, a2, a3, a4, g, a5, ao, D, d, a6, a7, a8, W, X int32
	var E, ap, aq, Y, Z, aa, a9, ar, ba, bb, as, at, au, bc, av, ab int32
	var ac, ad, bd, be, F, bf, ae, bg, bh, aw, bi, e, f, r, bj, bk int32
	var G, s, ax, ay, bl, bm, bn, af, bo, bp, bq, br, bs, t, bt, bu int32
	var bv, bw, bx, H, I, u, ag, az, by, bz, bA, bB, bC, bD, bE, v int32
	var bF, w, bG, aA, x, J, bH, bI, aB, bJ, bK, aC, h, bL, aD, bM int32
	var y, ah, bN, aE, K, L, N, bO, bP, aF, bQ, ai, bR, O, aj, ak int32
	var bS, aG, bT, bU, aH, aI, aJ, bV, bW, al, bX, bY, bZ, P, Q, R int32
	var S, b0, b1, b2, b3, b4, b5, z, b6, b7, b8, aK, b9, A, ca, aL int32
	var cb, aM, T, cc, cd, ce, am, aN, aO, cf, j, k, l, cg, ch, ci int32
	var n, o, p, q, cj, ck, cl, cm, cn, co, U, cp, cq, cr int32
	_ = cd
	an = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	C = l0
	V = l1
	c = l2
	i = an
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	g = an
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	D = C
	d = V
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	Y = D
	Z = d
	aa = i
l:
	a9 = m.G1
	ar = 0
	if base.B2i32(a9 == ar)|base.B2i32(g == ar) != 0 {
		goto m
	}
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	as = Y
	at = Z
	au = aa
p:
	bc = m.G1
	if bc != 0 {
		goto q
	}
	av = c + 12
r:
	ab = at
	ac = au
	ad = av
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	F = ad
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	aw = ab
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	e = F
	f = aw
	r = ac
y:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto z
	}
	if c == 0 {
		j = e
		k = f
		l = r
		goto b
	}
	if c&3 != 0 {
		j = e
		k = f
		l = r
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		j = e
		k = f
		l = G
		goto b
	}
	s = G
	ax = base.B2i32(G&16415 != 16389)
A:
	if ax != 0 {
		goto B
	}
	ay = 1
C:
	if ay != 0 {
		goto D
	}
E:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	A = e
G:
	ca = m.G1
	if ca == 0 {
		goto H
	}
	T = f
I:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	am = A
	aN = T
	aO = s
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	j = am
	k = aN
	l = aO
b:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	ci = m.G1
	if ci == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = aU
	V = aX
	c = aV
	i = aW
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = p
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto h
i:
	if C != 0 {
		e = C
		f = V
		r = i
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ao & 8192
	d = ao
	goto j
k:
	if D == 0 {
		goto Q
	}
	W = d & 4161536
	if W != 0 {
		as = W
		at = d
		au = i
		goto p
	}
	X = W
R:
	if c == 0 {
		j = X
		k = d
		l = i
		goto b
	}
	E = c & 3
	if E|d&2048 != 0 {
		j = X
		k = d
		l = E
		goto b
	}
	ap = 2
	aq = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		am = ap
		aN = aq
		aO = E
		goto L
	}
	Y = ap
	Z = aq
	aa = E
	goto l
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a7 == 0 {
		X = D
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ab = d
	ac = i
	ad = a8
	goto s
m:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = Y
		o = Z
		p = aa
		q = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return 2
q:
	av = as
	goto r
t:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	F = be
	goto u
v:
	ae = 1
	m.StepsLeft = b - 1
	bg = Fn3082(m, c, ae)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == ae {
		n = F
		o = ab
		p = ac
		q = ae
		goto a
	}
	aw = bg
	goto w
x:
	m.StepsLeft = b
	return F
z:
	s = r
	ax = r
	goto A
B:
	ay = bj
	goto C
D:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	goto E
S:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = e
		o = f
		p = s
		q = 2
		goto a
	}
	goto T
F:
	af = 0
	bo = m.G1
	if bo == 2 {
		goto U
	}
	H = e
	I = f
	u = c
	ag = af
	az = af
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	v = af
X:
	bF = m.G1
	if bF != 0 {
		goto Y
	}
	w = base.B2i32(2 <= uint32(H))
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	x = H
	J = I
ab:
	bH = m.G1
	if bH|J == 0 {
		h = x >> 1
		goto ac
	}
	bI = m.G1
	aB = 0
	if base.B2i32(bI == aB)|base.B2i32(v == aB) != 0 {
		goto ad
	}
	aC = w
ae:
	h = aC
ac:
	bL = m.G1
	if bL == 0 {
		goto af
	}
	K = x
	L = J
	N = h
ag:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(v == 1) != 0 {
		goto ah
	}
	ai = K
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	O = ai
	aj = L
	ak = N
ak:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
am:
	bU = m.G1
	if bU == 0 {
		goto an
	}
	aH = O
	aI = aj
	aJ = ak
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	al = aH
aq:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 3) != 0 {
		goto ar
	}
as:
	bZ = m.G1
	if bZ == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b9 = m.G1
	if b9 == 1 {
		n = e
		o = f
		p = s
		q = 3
		goto a
	}
	A = aK
	goto G
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = bt
	I = bx
	u = bu
	ag = bv
	az = bw
	goto V
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = S
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = R
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	aK = 0
	goto d
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	v = bE
	goto X
Y:
	w = az
	goto Z
aa:
	if w != 0 {
		O = H
		aj = I
		ak = w
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	x = aA
	J = base.B2i32(aA&1 == 0)
	goto ab
ad:
	m.StepsLeft = b - 1
	bJ = Fn5901(m, x)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		P = x
		Q = J
		R = w
		S = 0
		goto c
	}
	aC = bJ
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if aD&8192 != 0 {
		goto au
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u+12)))
	y = bM
av:
	if h <= y {
		goto aw
	}
	ah = y
ax:
	bN = *(*int32)(unsafe.Add(a, _consts[38]))
	if ag != 0 {
		goto ay
	}
	aE = 0
az:
	K = aE
	L = ah
	N = bN
	goto ag
au:
	y = int32(uint32(aD)>>15) & 127
	goto av
aw:
	if h < 0 {
		aH = y
		aI = h
		aJ = h
		goto ao
	}
	ah = h
	goto ax
ay:
	aE = y - ah
	goto az
ah:
	m.StepsLeft = b - 1
	bP = Fn3089(m, u, N, K, L)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		P = K
		Q = L
		R = N
		S = aF
		goto c
	}
	ai = bP
	goto ai
aj:
	aK = ai
	goto d
al:
	aG = 1
	m.StepsLeft = b - 1
	Fn8601(m, O, 0, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aG {
		P = O
		Q = aj
		R = ak
		S = 2
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	al = bW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16864446, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		P = al
		Q = aI
		R = aJ
		S = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL&8192 != 0 {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aM = cb
aB:
	T = aM
	goto I
aA:
	aM = int32(uint32(aL)>>15) & 127
	goto aB
J:
	m.StepsLeft = b - 1
	cd = Fn3082(m, c, T)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = A
		o = T
		p = s
		q = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = b
	return am
N:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = j
		o = k
		p = l
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3173(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aL, aM, aN, aO, aP, ad, aQ, aR, n, ae, aS, aT, aU, aV, aW int32
	var aX, aY, d, aZ, a0, af, G, ag, a1, a2, v, a3, a4, H, ah, a5 int32
	var ai, a6, a7, w, a8, aj, x, a9, ak, y, ba, bb, bc, bd, be, i int32
	var bf, bg, bh, bi, bj, bk, z, I, J, K, L, al, bl, bm, bn, bo int32
	var bp, bq, br, am, bs, bt, N, bu, an, bv, bw, ao, bx, by, bz, bA int32
	var bB, bC, bD, j, bE, bF, bG, ap, bH, O, bI, c, aq, bJ, o, bK int32
	var P, p, bL, ar, bM, as, bN, bO, bP, bQ, at, bR, au, A, bS, bT int32
	var q, bU, av, bV, bW, bX, Q, bY, B, bZ, r, b0, b1, b2, b3, b4 int32
	var k, b5, b6, b7, b8, b9, ca, R, C, S, s, T, aw, cb, cc, cd int32
	var ce, cf, cg, ch, U, ci, cj, e, V, D, W, t, ck, ax, X, cl int32
	var ay, az, cm, cn, Y, co, aA, Z, aa, cp, cq, aB, cr, aC, cs, aD int32
	var aE, aF, aG, ct, cu, cv, cw, cx, cy, l, cz, cA, cB, aH, cC, E int32
	var cD, cE, cF, aI, ab, aJ, cG, u, F, cH, cI, cJ, f, g, h, cK int32
	var cL, cM, cN, cO, cP, aK, cQ, cR, cS int32
	ac = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	n = l0
	ae = ac
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = ac
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	v = ae
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	x = v
m:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(d == ak) != 0 {
		goto n
	}
	O = n
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	c = O
	aq = x
q:
	bJ = m.G1
	if bJ != 0 {
		goto r
	}
	o = base.B2i32(c == 0)
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	p = o
u:
	bL = m.G1
	if p != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	A = p
C:
	bS = m.G1
	if bS == 0 {
		goto D
	}
	q = A
E:
	bU = m.G1
	if q != 0 {
		goto F
	}
	av = 1
G:
	if av != 0 {
		goto H
	}
	B = q
I:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	E = B
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	aI = c
M:
	ab = aI
	aJ = E
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	u = ab
	F = aJ
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	n = aQ
	ae = aR
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = f
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = g
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
	goto i
j:
	a0 = m.G0
	af = 16
	G = a0 - af
	m.G0 = G
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ag
	a1 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	a2 = Fn8588(m, a1)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + af
	v = base.B2i32(a2 != 0)
	goto k
l:
	if v != 0 {
		c = n
		aq = v
		goto q
	}
	a4 = m.G0
	H = a4 - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	ai = Fn8605(m, a5)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto S
	}
	w = 0
T:
	m.G0 = H + 16
	if w&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	a8 = Fn7945(m, w)
	a = m.M
	b = m.StepsLeft
	aj = a8
V:
	x = aj
	goto m
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	w = a7
	goto T
U:
	aj = w<<8 | 14
	goto V
n:
	y = 0
	ba = m.G1
	if ba == 2 {
		goto W
	}
	z = n
	I = x
	J = y
	K = y
	L = 1637
	al = y
X:
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	am = y
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	N = al
ab:
	bu = m.G1
	an = 0
	if base.B2i32(bu == an)|base.B2i32(am == an) != 0 {
		goto ac
	}
	ao = z
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		f = n
		g = x
		h = 0
		goto a
	}
	O = ap
	goto o
W:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = bf
	I = bg
	J = bh
	K = bi
	L = bj
	al = bk
	goto X
af:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	ap = 0
	goto c
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = br
	goto Z
aa:
	m.StepsLeft = b - 1
	bt = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	N = bt
	goto ab
ac:
	m.StepsLeft = b - 1
	bv = Fn3843(m, z, I, J, K, L, N)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto af
	}
	ao = bv
	goto ad
ae:
	ap = ao
	goto c
p:
	m.StepsLeft = b
	return O
r:
	o = aq
	goto s
t:
	if o != 0 {
		u = c
		F = o
		goto b
	}
	if c&3 != 0 {
		u = c
		F = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&2048 != 0 {
		u = c
		F = P
		goto b
	}
	p = base.B2i32(P&16415 != 16389)
	goto u
v:
	ar = bL
	goto w
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 1) != 0 {
		goto ag
	}
ah:
	goto y
ag:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	as = 1
	bN = m.G1
	if bN == as {
		f = c
		g = p
		h = as
		goto a
	}
	goto ah
z:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = c
		g = p
		h = 2
		goto a
	}
	goto A
B:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&8192 != 0 {
		goto ai
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	au = bR
aj:
	A = base.B2i32(au < 2)
	goto C
ai:
	au = int32(uint32(at)>>15) & 127
	goto aj
D:
	if A != 0 {
		ab = c
		aJ = A
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, _consts[39]))
	q = bT
	goto E
F:
	av = bU
	goto G
H:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	Q = q
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
an:
	B = Q
	goto I
ak:
	m.StepsLeft = b - 1
	bW = Fn7939(m, 16781043, 7)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = c
		g = q
		h = 3
		goto a
	}
	Q = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[39])) = Q
	goto an
J:
	r = 0
	b0 = m.G1
	if b0 == 2 {
		goto ao
	}
	R = c
	C = B
	S = r
	s = 1745
	T = r
	aw = r
ap:
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	U = r
ar:
	ci = m.G1
	if ci == 0 {
		goto as
	}
	D = R
	W = S
	t = aw
at:
	ck = m.G1
	if D != 0 {
		goto au
	}
	ax = 1
av:
	X = 0
	cl = m.G1
	if base.B2i32(cl == X)|base.B2i32(U == X) != 0 {
		goto aw
	}
	ay = X
ax:
	if ay != 0 {
		goto ay
	}
	Y = W
az:
	co = m.G1
	if co == 0 {
		goto aA
	}
	Z = D
	aa = C
aB:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(U == 1) != 0 {
		goto aC
	}
	aC = s
aD:
	cs = m.G1
	if cs == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		f = c
		g = B
		h = 4
		goto a
	}
	E = aH
	goto K
ao:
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
	C = b6
	S = b7
	s = b8
	T = b9
	aw = ca
	goto ap
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	aH = 0
	goto d
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	U = ch
	goto ar
as:
	cj = m.G0
	e = cj - 32
	m.G0 = e
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	D = base.B2i32(s == V)
	W = V
	t = e
	goto at
au:
	ax = ck
	goto av
aw:
	ay = ax
	goto ax
ay:
	az = 0
	m.StepsLeft = b - 1
	cm = Fn6413(m, s, T, az, -1)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aD = D
		aE = C
		aF = W
		aG = az
		goto e
	}
	Y = cm
	goto az
aA:
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aA
	Z = t + 8
	aa = aA
	goto aB
aC:
	m.StepsLeft = b - 1
	cq = Fn8784(m, 4743, Z, Y, aa)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cr = m.G1
	if cr == aB {
		aD = Z
		aE = aa
		aF = Y
		aG = aB
		goto e
	}
	aC = cq
	goto aD
aE:
	m.G0 = t + 32
	aH = aC
	goto d
L:
	m.StepsLeft = b - 1
	cE = Fn3125(m, c, E)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		f = c
		g = E
		h = 5
		goto a
	}
	aI = cE
	goto M
O:
	m.StepsLeft = b
	return ab
P:
	m.StepsLeft = b - 1
	Fn4103(m, u)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		f = u
		g = F
		h = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ag, ah, ai, aj, ak, l, al, am, an, ao, b, u, v, L, ap int32
	var aq, ar, as, at, au, av, n, aw, ax, N, O, h, ay, w, az, P int32
	var Q, R, d, o, x, p, aA, i, S, j, aB, T, U, V, y, q int32
	var W, aC, X, Y, z, Z, aa, r, k, aD, ab, ac, aE, aF, A, aG int32
	var B, C, aH, D, aI, aJ, E, aK, ad, ae, f, g, e, aL, af, F int32
	var G, aM, aN, aO, H, I, J, K, aP, aQ, aR, aS, aT, aU, s, aV int32
	var aW, aX int32
	t = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	b = l0
	u = l1
	v = l2
	L = t
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	n = t
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	O = t
	h = L
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	w = u
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	r = w
	k = v
n:
	aD = m.G1
	ab = 0
	if base.B2i32(aD == ab)|base.B2i32(n == ab) != 0 {
		goto o
	}
	A = r
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	C = A
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	E = b
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	ae = k
v:
	f = E
	g = C
	e = ae
a:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	af = f
	F = g
	G = e
x:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = al
	u = am
	v = an
	L = ao
	goto f
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = c
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	n = av
	goto h
i:
	ax = m.G0
	N = ax - 32
	m.G0 = N
	O = base.B2i32(b == 2)
	h = N
	goto j
k:
	if O != 0 {
		af = b
		F = u
		G = v
		goto x
	}
	w = base.B2i32(b&1 == 0)
	goto l
m:
	if w == 0 {
		goto B
	}
	if b == 0 {
		goto c
	}
	if b&2 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&31 != 10 {
		goto c
	}
	if d&16384 == 0 {
		goto C
	}
	i = 0
	S = d & 16744448
	if S == i {
		f = b
		g = d
		e = i
		goto a
	}
	j = b + 12
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB != 0 {
		z = j
		goto d
	}
	if S == 32768 {
		f = j
		g = d
		e = i
		goto a
	}
	T = int32(uint32(d)>>15) & 511
	if T == 0 {
		f = j
		g = d
		e = i
		goto a
	}
	U = j
	V = i
	y = T
D:
	q = y<<2 + U - 4
	W = y
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if aC != 0 {
		z = q
		goto d
	}
	X = q - 4
	Y = W - 1
	if Y != 0 {
		q = X
		W = Y
		goto E
	}
	f = X
	g = d
	e = V
	goto a
B:
	P = 1
	Q = b >> 31
	if P < b {
		goto F
	}
	R = Q
G:
	f = b
	g = Q
	e = R
	goto a
F:
	R = P
	goto G
c:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	r = h + 16
	k = aa
	goto n
d:
	if d&8192 != 0 {
		goto H
	}
	Z = -1
I:
	f = z
	g = d
	e = Z
	goto a
C:
	o = 0
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x == o {
		f = b
		g = d
		e = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if aA != 0 {
		z = p
		goto d
	}
	if x != 1 {
		U = p
		V = o
		y = x
		goto D
	}
	f = p
	g = d
	e = o
	goto a
H:
	Z = 1
	goto I
o:
	ac = 1
	m.StepsLeft = c - 1
	aE = Fn8625(m, b, 62, ac, r)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == ac {
		H = b
		I = r
		J = k
		K = 0
		goto b
	}
	A = aE
	goto p
q:
	B = A & -3
	if B != 0 {
		f = b
		g = B
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	C = B
	goto r
s:
	D = 1
	m.StepsLeft = c - 1
	aI = Fn8625(m, b, 60, D, h)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == D {
		H = b
		I = C
		J = k
		K = D
		goto b
	}
	E = aI
	goto t
u:
	if E&-3 != 0 {
		goto J
	}
	ad = 0
K:
	ae = ad
	goto v
J:
	ad = -1
	goto K
w:
	m.G0 = h + 32
	m.StepsLeft = c
	return e
y:
	m.StepsLeft = c - 1
	Fn3479(m, F, G, 16850235)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		H = af
		I = F
		J = G
		K = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ba, bb, bc, bd, be, v, bf, bg, bh, bi, bj, f, e, as, ab int32
	var w, bk, bl, bm, bn, bo, bp, bq, x, br, G, bs, bt, bu, at, ac int32
	var au, bv, bw, y, H, bx, by, av, ad, bz, bA, bB, bC, bD, aw, bE int32
	var bF, l, ax, bG, bH, bI, bJ, bK, bL, bM, ae, bN, ay, I, az, bO int32
	var J, bP, aA, bQ, bR, af, bS, z, aB, bT, bU, ag, bV, bW, aC, bX int32
	var aD, bY, aE, aF, aG, bZ, b0, b1, b2, b3, b4, aH, b5, b6, b7, ah int32
	var b8, K, b9, aI, i, c, ca, aJ, cb, cc, aK, L, N, d, n, cd int32
	var aL, ce, ai, cf, cg, ch, ci, cj, O, ck, cl, cm, cn, P, aM, Q int32
	var aN, co, cp, cq, cr, cs, ct, cu, aj, cv, cw, ak, j, al, cx, aO int32
	var aP, cy, cz, am, cA, an, cB, cC, R, S, cD, cE, ao, cF, aQ, cG int32
	var cH, cI, aR, ap, cJ, aS, aT, aU, cK, cL, cM, cN, cO, cP, T, cQ int32
	var cR, cS, aV, aW, cT, aX, A, cU, cV, aY, o, B, C, D, E, cW int32
	var aZ, a0, cX, cY, aq, p, g, q, r, cZ, a1, a2, s, t, h, u int32
	var k, c0, a3, a4, ar, a5, a6, c1, a7, c2, c3, c4, a8, a9, c5, U int32
	var V, W, X, Y, Z, c6, c7, c8, c9, da, db, F, dc, dd, de int32
	aa = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	f = l0
	e = l1
	as = l2
	ab = aa
	w = aa
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	x = aa
n:
	br = m.G1
	if br != 0 {
		goto o
	}
	G = base.B2i32(f <= 0)
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	y = G
	H = ab
r:
	bx = m.G1
	if bx|H == 0 {
		goto s
	}
	by = m.G1
	av = 0
	if base.B2i32(by == av)|base.B2i32(x == av) != 0 {
		goto t
	}
	K = H
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	i = f
	c = K
e:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	L = i
	N = e
	d = y
	n = w
x:
	cd = m.G1
	if L != 0 {
		goto y
	}
	aL = 1
z:
	if aL != 0 {
		goto A
	}
	A = N
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	o = L
	B = A
	C = d
	D = c
	E = n
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(x == 2) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	aq = o
	p = B
	g = C
	q = D
	r = E
f:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	a2 = aq
H:
	s = a2
	t = p
	h = g
	u = q
	k = r
a:
	c0 = m.G1
	if c0 != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, _consts[40]))
	ar = a4
	a5 = a3
	a6 = base.B2i32(a3 != a4)
J:
	c1 = m.G1
	a7 = 0
	if base.B2i32(a6|c1 == a7)&base.B2i32(k == 10) == a7 {
		goto K
	}
	a9 = h
L:
	c5 = m.G1
	if c5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bf
	e = bj
	as = bg
	ab = bh
	w = bi
	goto l
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = Z
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Y
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	m.StepsLeft = b
	return 0
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	x = bq
	goto n
o:
	G = as
	goto p
q:
	if G != 0 {
		o = f
		B = e
		C = G
		D = ab
		E = w
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f<<2+e-4)))
	bu = m.G0
	at = 16
	ac = bu - at
	m.G0 = ac
	au = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = au
	bv = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bw = Fn8587(m, bv)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + at
	y = bt
	H = bw
	goto r
s:
	i = f
	c = 2
	goto e
t:
	ad = 0
	bz = m.G1
	if bz == 2 {
		goto N
	}
	l = y
	ax = ad
O:
	bG = m.G1
	if bG == 2 {
		goto P
	}
	ae = ad
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	I = ax
	az = ad
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	J = I
U:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(ae == aA) != 0 {
		goto V
	}
	af = l
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	z = af
	aB = J
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	ag = aB
aa:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(ae == 1) != 0 {
		goto ab
	}
	aD = z
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		U = f
		V = e
		W = y
		X = H
		Y = w
		Z = 0
		goto b
	}
	K = ah
	goto u
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	l = bE
	ax = bF
	goto O
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ah = 0
	goto d
P:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ae = bM
	goto Q
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	I = ay
	az = ay & 32768
	goto S
T:
	if az != 0 {
		z = l
		aB = I
		goto Y
	}
	J = int32(uint32(I)>>16) & 15
	goto U
V:
	m.StepsLeft = b - 1
	bQ = Fn4745(m, l, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aE = l
		aF = J
		aG = 0
		goto g
	}
	af = bQ
	goto W
X:
	ah = af
	goto d
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ag = bU
	goto aa
ab:
	m.StepsLeft = b - 1
	bW = Fn4745(m, z, ag)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		aE = z
		aF = ag
		aG = aC
		goto g
	}
	aD = bW
	goto ac
ad:
	ah = aD
	goto d
v:
	aI = f - 1
	if aI != 0 {
		i = aI
		c = K
		goto e
	}
	o = 0
	B = e
	C = y
	D = K
	E = w
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(i) {
		goto ae
	}
	aK = 10
af:
	L = base.B2i32(c == 2)
	N = 1
	d = aJ
	n = aK
	goto x
ae:
	cb = base.B2i32(i != 2)
	if i != 2 {
		o = i
		B = e
		C = aJ
		D = c
		E = cb
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aK = cc
	goto af
y:
	aL = cd
	goto z
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(x == 1) != 0 {
		goto ag
	}
	aX = N
ah:
	A = aX
	goto B
ag:
	ai = 0
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	P = c
	aM = ai
	Q = 1
	aN = ai
aj:
	co = m.G1
	if co == 2 {
		goto ak
	}
	aj = ai
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	j = aM
	al = aN
an:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(aj == aO) != 0 {
		goto ao
	}
	am = P
ap:
	cA = m.G1
	if cA != 0 {
		goto aq
	}
	an = base.B2i32(am == 0)
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	R = an
	S = Q
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	ao = R
av:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(aj == 1) != 0 {
		goto aw
	}
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
az:
	cI = m.G1
	if cI != 0 {
		goto aA
	}
	aR = 0
aB:
	ap = aR
h:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = 1
	cT = m.G1
	if cT == aW {
		U = L
		V = N
		W = d
		X = c
		Y = n
		Z = aW
		goto b
	}
	aX = aV
	goto ah
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ck
	aM = cn
	Q = cm
	aN = cl
	goto aj
j:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aU
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = al
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aV = 0
	goto i
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aj = cu
	goto al
am:
	cw = m.G0
	ak = cw - 16
	m.G0 = ak
	j = ak
	al = ak + 12
	goto an
ao:
	aP = 1
	m.StepsLeft = b - 1
	cy = Fn3477(m, P, 17977476, aP, al)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aP {
		aS = P
		aT = Q
		aU = 0
		goto j
	}
	am = cy
	goto ap
aq:
	an = am
	goto ar
as:
	if an != 0 {
		ap = Q
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = cC
	S = 1
	goto at
au:
	switch R {
	case 0:
		goto az
	default:
	case 6:
		ap = S
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 16838567
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	cE = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = cE
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 17977440, j)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cG = m.G1
	if cG == aQ {
		aS = ao
		aT = S
		aU = aQ
		goto j
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aR = S
	goto aB
aC:
	m.G0 = j + 16
	aV = ap
	goto i
C:
	cV = base.B2i32(d == 0)
	if d == 0 {
		aq = cV
		p = A
		g = d
		q = c
		r = n
		goto f
	}
	aY = d & 3
	if aY != 0 {
		aq = aY
		p = A
		g = d
		q = c
		r = n
		goto f
	}
	s = d + 4
	t = A
	h = d
	u = c
	k = n
	goto a
D:
	aZ = 1
	a0 = 2
	m.StepsLeft = b - 1
	Fn8601(m, o, aZ, a0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aZ {
		U = o
		V = B
		W = C
		X = D
		Y = E
		Z = a0
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	switch g {
	case 0:
		s = 18725124
		t = p
		h = g
		u = q
		k = r
		goto a
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if g&1 != 0 {
		goto aF
	}
	a1 = 18726620
aG:
	a2 = a1
	goto H
aE:
	s = 18725120
	t = p
	h = g
	u = q
	k = r
	goto a
aD:
	s = 18725116
	t = p
	h = g
	u = q
	k = r
	goto a
aF:
	a1 = 18725052
	goto aG
I:
	ar = s
	a5 = u
	a6 = u
	goto J
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(x == 3) != 0 {
		goto aH
	}
	a8 = h
aI:
	a9 = a8
	goto L
aH:
	m.StepsLeft = b - 1
	c3 = Fn3522(m, ar, h, k, t)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		U = ar
		V = t
		W = h
		X = a5
		Y = k
		Z = 3
		goto b
	}
	a8 = c3
	goto aI
M:
	m.StepsLeft = b
	return a9
}
func Fn3572(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, o, af, ag, ah, ai, b, g, H, I, aj int32
	var ak, al, am, an, ao, ap, p, aq, ar, J, q, k, as, at, K, L int32
	var au, x, av, r, aw, f, N, ax, y, ay, az, O, aA, aB, l, h int32
	var P, Q, aC, R, aD, aE, s, aF, S, T, t, aG, aH, z, aI, e int32
	var d, aJ, aK, U, aL, i, aM, A, aN, V, aO, W, X, u, v, n int32
	var aP, B, Y, Z, aQ, aR, C, aS, aT, aU, D, E, F, G, aV, aW int32
	var aX, aY, aZ, a0, w, a1, a2, a3 int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	b = l0
	g = j
	H = j
	I = j
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	p = j
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	q = H
	k = I
i:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto j
	}
	if q != 0 {
		e = g
		d = q
		goto a
	}
	K = b & 3
	if K != 0 {
		e = g
		d = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	au = base.B2i32(L&31 != 12)
	if L&31 != 12 {
		e = g
		d = au
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	av = base.B2i32(x&-2 != 17965872)
	if x&-2 != 17965872 {
		e = g
		d = av
		goto a
	}
	r = b + 20
	if x&1 == 0 {
		goto k
	}
	f = r
l:
	N = 0
	if f != 0 {
		goto m
	}
	y = N
n:
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	if y < ay {
		goto o
	}
	O = N
p:
	if O != f {
		e = f
		d = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+68)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA&16777215<<4)+uint32(_consts[41])))
	l = f
	h = r
	P = aB
q:
	if P != 0 {
		goto r
	}
	Q = 1
s:
	if Q != 0 {
		goto t
	}
	t = l
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	e = t
	d = h
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	i = e
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	W = b
	X = d
z:
	u = W
	v = i
	n = X
b:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	B = u
	Y = v
	Z = n
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	C = B
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = af
	g = ai
	H = ag
	I = ah
	goto e
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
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
	p = ap
	goto g
h:
	ar = m.G0
	J = ar - 16
	m.G0 = J
	q = base.B2i32(b == 0)
	k = J
	goto i
j:
	l = g
	h = q
	P = j
	goto q
k:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	f = aw
	goto l
m:
	ax = *(*int32)(unsafe.Add(a, uint32(f+68)))
	y = ax & 16777215
	goto n
o:
	az = *(*int32)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[16])))
	O = az
	goto p
r:
	Q = as
	goto s
t:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(p == R) != 0 {
		goto H
	}
	s = l
I:
	aF = m.G1
	if aF == 0 {
		goto J
	}
	T = s
K:
	t = T
	goto u
H:
	m.StepsLeft = c - 1
	aD = Fn3567(m, l)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		D = b
		E = l
		F = h
		G = 0
		goto c
	}
	s = aD
	goto I
J:
	S = base.B2i32(s < 0)
	if s < 0 {
		e = S
		d = h
		goto a
	}
	T = S
	goto K
v:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	z = aH & 1
	if z != 0 {
		u = z
		v = t
		n = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	u = z
	v = t
	n = aI
	goto b
w:
	m.StepsLeft = c - 1
	aK = Fn3573(m, b)
	a = m.M
	c = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		D = b
		E = e
		F = d
		G = U
		goto c
	}
	i = aK
	goto x
y:
	if i < 0 {
		B = b
		Y = i
		Z = d
		goto B
	}
	A = i & 16777215
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	if aN <= A {
		u = A
		v = i
		n = 0
		goto b
	}
	V = A << 4
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	W = V + 18713540
	X = aO
	goto z
A:
	m.G0 = k + 16
	m.StepsLeft = c
	return n
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	C = aR
	goto D
E:
	m.StepsLeft = c - 1
	Fn3993(m, C, 16997558, k)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		D = C
		E = Y
		F = Z
		G = 2
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, R, S, T, U, V, g, W, X, Y, Z, aa, H, c, d, o int32
	var I, ab, ac, ad, ae, af, ag, ah, h, ai, aj, J, A, i, ak, j int32
	var al, B, am, p, k, an, q, K, ao, ap, C, D, E, r, aq, L int32
	var ar, as, l, at, au, N, av, f, aw, ax, ay, s, az, aA, t, aB int32
	var F, O, P, G, aC, aD, aE, u, aF, Q, e, aG, v, w, x, y int32
	var aH, aI, aJ, aK, aL, aM, n, aN, aO, aP int32
	z = 0
	R = m.G1
	if R == 2 {
		goto h
	}
	H = l0
	c = l1
	d = l2
	o = z
	I = z
i:
	ab = m.G1
	if ab == 2 {
		goto j
	}
	h = z
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	A = H
	i = I
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	E = A
	r = o
o:
	aq = m.G1
	L = 0
	if base.B2i32(aq == L)|base.B2i32(h == L) != 0 {
		goto p
	}
	l = E
q:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	f = r
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	s = c
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	P = s
	G = f
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	u = G
c:
	aF = m.G1
	if aF != 0 {
		goto A
	}
	Q = 2
B:
	e = Q
a:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = W
	c = aa
	d = X
	o = Y
	I = Z
	goto i
b:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = y
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
	m.StepsLeft = b
	return 0
j:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = ah
	goto k
l:
	aj = m.G0
	J = aj - 16
	m.G0 = J
	A = base.B2i32(c == 0)
	i = J
	goto m
n:
	if A != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = 2
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	if 20 < uint32(B) {
		e = j
		goto a
	}
	if int32(1)<<(uint(B)%32)&1050720 != 0 {
		p = j
		goto e
	}
	if B != 12 {
		e = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if am&-2 != 17965872 {
		e = j
		goto a
	}
	p = j
e:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	k = 2
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	q = an & 31
	if 20 < uint32(q) {
		e = k
		goto a
	}
	if int32(1)<<(uint(q)%32)&1050720 != 0 {
		C = q
		D = k
		goto g
	}
	if q != 12 {
		e = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ao = base.B2i32(K&-2 != 17965872)
	if K&-2 != 17965872 {
		e = k
		goto a
	}
	C = ao
	D = k
g:
	E = C
	r = D
	goto o
d:
	if c&255 != 14 {
		u = o
		goto c
	}
	p = o
	goto e
f:
	ap = base.B2i32(d&255 != 14)
	if d&255 != 14 {
		u = p
		goto c
	}
	C = ap
	D = p
	goto g
p:
	m.StepsLeft = b - 1
	ar = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		v = E
		w = c
		x = r
		y = 0
		goto b
	}
	l = ar
	goto q
r:
	m.StepsLeft = b - 1
	au = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	N = 1
	av = m.G1
	if av == N {
		v = l
		w = c
		x = r
		y = N
		goto b
	}
	f = au
	goto s
t:
	m.StepsLeft = b - 1
	ax = Fn3601(m, c, d, l, f)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = l
		w = c
		x = f
		y = 2
		goto b
	}
	s = ax
	goto u
v:
	if s == 0 {
		u = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s+68)))
	t = aA & 16777215
	if uint32(t) <= 255 {
		goto D
	}
	O = f
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	P = t
	G = O
	goto w
D:
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	F = Fn3087(m, aB, t)
	a = m.M
	b = m.StepsLeft
	if F != 2 {
		e = F
		goto a
	}
	O = F
	goto E
x:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, i)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		v = l
		w = P
		x = G
		y = 3
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = u
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return e
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, o, e int32
	var p, aL, Z, z, q, bO, bP, bQ, bR, bS, bT, bU, r, bV, bW, aM int32
	var aa, aN, bX, bY, A, bZ, b0, ab, aO, b1, aP, b2, b3, B, aQ, aR int32
	var aS, b4, aT, aU, ac, C, b5, aV, aW, b6, b7, b8, b9, ca, h, cb int32
	var cc, cd, ce, cf, cg, D, ad, ae, af, ag, aX, ch, ci, cj, ck, cl int32
	var cm, cn, aY, co, cp, ah, cq, aZ, cr, cs, a0, ct, cu, cv, cw, cx int32
	var cy, cz, i, cA, cB, cC, a1, cD, ai, cE, s, aj, E, cF, j, cG int32
	var cH, cI, cJ, cK, t, cL, cM, cN, cO, cP, a2, a3, a4, ak, F, cQ int32
	var cR, cS, cT, cU, cV, cW, G, cX, cY, a5, cZ, c0, u, H, I, c1 int32
	var a6, c2, a7, c3, c4, al, c5, J, c6, a8, K, c7, c8, a9, c9, v int32
	var da, ba, bb, am, an, db, dc, dd, bc, de, bd, df, ao, ap, aq, ar int32
	var dg, dh, di, dj, dk, dl, w, dm, dn, do, be, bf, dp, c, dq, dr int32
	var bg, as, bh, ds, dt, L, du, bi, dv, dw, dx, dy, dz, k, dA, dB int32
	var dC, dD, dE, dF, at, N, x, au, av, bj, dG, dH, dI, dJ, dK, dL int32
	var dM, aw, dN, dO, f, bk, O, ax, y, dP, bl, ay, dQ, bm, bn, dR int32
	var dS, az, dT, bo, aA, aB, dU, dV, bp, dW, bq, dX, br, bs, bt, bu int32
	var dY, dZ, d0, d1, d2, d3, l, d4, d5, d6, bv, d7, bw, d8, aC, d9 int32
	var aD, aE, bx, by, ea, P, aF, bz, aG, aH, eb, ec, bA, bB, ed, aI int32
	var Q, ee, ef, eg, eh, aJ, ei, R, aK, ej, S, T, U, V, W, X int32
	var Y, ek, el, em, en, eo, ep, g, eq, er, es int32
	_ = ef
	n = 0
	bC = m.G1
	if bC == 2 {
		goto h
	}
	o = l0
	e = l1
	p = l2
	aL = n
	Z = n
	z = n
	q = n
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	r = n
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	A = aL
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	ac = A
	C = Z
o:
	b5 = m.G1
	aV = 0
	if base.B2i32(b5 == aV)|base.B2i32(r == aV) != 0 {
		goto p
	}
	ai = o
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	s = ai
	aj = ac
	E = C
s:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	c = z
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	L = aj
w:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	bw = s
y:
	d8 = m.G1
	if d8 == 0 {
		goto z
	}
	aE = bw
	bx = e
	by = E
A:
	ea = m.G1
	if ea == 0 {
		goto B
	}
	P = L
	aF = q
C:
	bz = aE
	aG = bx
	aH = by
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto E
	}
	aI = bz
	Q = aG
F:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
c:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bH
	e = bN
	p = bI
	aL = bJ
	Z = bK
	z = bL
	q = bM
	goto i
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = Y
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 28
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	r = bU
	goto k
l:
	bW = m.G0
	aM = 16
	aa = bW - aM
	m.G0 = aa
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	bY = Fn8588(m, bX)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aM
	A = base.B2i32(bY != 0)
	goto m
n:
	if A != 0 {
		s = o
		aj = A
		E = Z
		goto s
	}
	b0 = m.G0
	ab = b0 - 16
	m.G0 = ab
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
	b1 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn8605(m, b1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto K
	}
	B = 0
L:
	m.G0 = ab + 16
	aQ = 0
	aR = base.B2i32(B&1 == aQ)
	if aR == aQ {
		goto M
	}
	m.StepsLeft = b - 1
	b4 = Fn7945(m, B)
	a = m.M
	b = m.StepsLeft
	aT = aR
	aU = b4
N:
	ac = aT
	C = aU
	goto o
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+32)))
	B = b3
	goto L
M:
	aS = B << 8
	aT = aS
	aU = aS | 14
	goto N
p:
	aW = 0
	b6 = m.G1
	if b6 == 2 {
		goto O
	}
	D = p
	ad = C
	ae = o
	af = e
	ag = 1976
	aX = aW
P:
	ch = m.G1
	if ch == 2 {
		goto Q
	}
	aY = aW
R:
	co = m.G1
	if co == 0 {
		goto S
	}
	ah = aX
T:
	cq = m.G1
	aZ = 0
	if base.B2i32(cq == aZ)|base.B2i32(aY == aZ) != 0 {
		goto U
	}
	a0 = D
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		S = o
		T = e
		U = ac
		V = C
		W = z
		X = q
		Y = 0
		goto a
	}
	ai = a1
	goto q
O:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = cb
	ad = cc
	ae = cd
	af = ce
	ag = cf
	aX = cg
	goto P
X:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	a1 = 0
	goto d
Q:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aY = cn
	goto R
S:
	m.StepsLeft = b - 1
	cp = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ah = cp
	goto T
U:
	m.StepsLeft = b - 1
	cr = Fn3843(m, D, ad, ae, af, ag, ah)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto X
	}
	a0 = cr
	goto V
W:
	a1 = a0
	goto d
r:
	m.StepsLeft = b
	return ai
t:
	j = 0
	cG = m.G1
	if cG == 2 {
		goto Y
	}
	a2 = j
	a3 = j
	a4 = j
	ak = j
	F = j
Z:
	cQ = m.G1
	if cQ == 2 {
		goto aa
	}
	G = j
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	u = a2
	H = a3
	I = a4
ad:
	c1 = m.G1
	if H != 0 {
		goto ae
	}
	a6 = 1
af:
	if a6 != 0 {
		goto ag
	}
	J = u
ah:
	c6 = m.G1
	if c6 == 0 {
		goto ai
	}
	K = H
aj:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(G == 1) != 0 {
		goto ak
	}
	v = J
al:
	da = m.G1
	if da == 0 {
		goto am
	}
	am = K
	an = F
an:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(G == 2) != 0 {
		goto ao
	}
	bc = ak
ap:
	de = m.G1
	if de == 0 {
		goto aq
	}
ar:
	bd = v
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = 1
	dp = m.G1
	if dp == bf {
		S = s
		T = e
		U = aj
		V = E
		W = z
		X = q
		Y = bf
		goto a
	}
	c = be
	goto u
Y:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a2 = cL
	a3 = cM
	a4 = cN
	ak = cP
	F = cO
	goto Z
b:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ar
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ak
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	be = 0
	goto e
aa:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	G = cW
	goto ab
ac:
	cY = m.G0
	a5 = cY - 16
	m.G0 = a5
	cZ = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	c0 = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cZ
	H = base.B2i32(c0 == 0)
	I = a5
	goto ad
ae:
	a6 = c1
	goto af
ag:
	c2 = m.G1
	a7 = 0
	if base.B2i32(c2 == a7)|base.B2i32(G == a7) != 0 {
		goto au
	}
	al = u
av:
	c5 = m.G1
	if c5 == 0 {
		bd = al
		goto as
	}
	J = al
	goto ah
au:
	m.StepsLeft = b - 1
	c3 = Fn4463(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		ao = u
		ap = H
		aq = F
		ar = 0
		goto b
	}
	al = c3
	goto av
ai:
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a8
	K = a8
	goto aj
ak:
	m.StepsLeft = b - 1
	c8 = Fn4462(m, K, J, 7, 24)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	c9 = m.G1
	if c9 == a9 {
		ao = J
		ap = K
		aq = F
		ar = a9
		goto b
	}
	v = c8
	goto al
am:
	ba = v + 20
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = v + 12
	*(*int64)(unsafe.Add(a, uint32(bb))) = 0
	am = ba
	an = bb
	goto an
ao:
	m.StepsLeft = b - 1
	dc = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ao = v
		ap = am
		aq = an
		ar = 2
		goto b
	}
	bc = dc
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = bc
	goto ar
at:
	m.G0 = I + 16
	be = bd
	goto e
v:
	dr = m.G0
	bg = 16
	as = dr - bg
	m.G0 = as
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bh
	ds = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	m.StepsLeft = b - 1
	dt = Fn8587(m, ds)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bg
	L = base.B2i32(dt != 0)
	goto w
x:
	bi = 0
	dv = m.G1
	if dv == 2 {
		goto aw
	}
	at = p
	N = 3169
	x = 1973
	au = c
	av = L
	bj = bi
ax:
	dG = m.G1
	if dG == 2 {
		goto ay
	}
	aw = bi
az:
	dN = m.G1
	if dN == 0 {
		goto aA
	}
	O = at
	ax = av
	y = bj
aB:
	dP = m.G1
	if O != 0 {
		goto aC
	}
	bl = 1
aD:
	ay = 0
	dQ = m.G1
	if base.B2i32(dQ == ay)|base.B2i32(aw == ay) != 0 {
		goto aE
	}
	bm = ay
aF:
	if bm != 0 {
		goto aG
	}
	az = ax
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	aA = O
	aB = N
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aw == 1) != 0 {
		goto aK
	}
	bq = x
aL:
	dX = m.G1
	if dX == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d7 = m.G1
	if d7 == 1 {
		S = s
		T = e
		U = L
		V = E
		W = c
		X = q
		Y = 2
		goto a
	}
	bw = bv
	goto y
aw:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	at = dA
	N = dB
	x = dC
	au = dD
	av = dE
	bj = dF
	goto ax
g:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bu
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	bv = 0
	goto f
ay:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aw = dM
	goto az
aA:
	dO = m.G0
	f = dO - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	bk = 0
	O = base.B2i32(x == bk)
	ax = bk
	y = f
	goto aB
aC:
	bl = dP
	goto aD
aE:
	bm = bl
	goto aF
aG:
	bn = 0
	m.StepsLeft = b - 1
	dR = Fn6413(m, x, au, bn, -1)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		br = O
		bs = N
		bt = ax
		bu = bn
		goto g
	}
	az = dR
	goto aH
aI:
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bo
	aA = y + 8
	aB = bo
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn8784(m, 4743, aA, az, aB)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dW = m.G1
	if dW == bp {
		br = aA
		bs = aB
		bt = az
		bu = bp
		goto g
	}
	bq = dV
	goto aL
aM:
	m.G0 = y + 32
	bv = bq
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 != 0 {
		goto aN
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = d9
aO:
	aE = base.B2i32(aD == 0)
	bx = aD
	by = aC
	goto A
aN:
	aD = int32(uint32(aC)>>15) & 127
	goto aO
B:
	if aE != 0 {
		goto c
	}
	P = c + 12
	aF = c + 20
	goto C
E:
	if aH&8192 != 0 {
		goto aP
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aF)))
	bA = ec
aQ:
	bB = aG - 1
	ed = *(*int32)(unsafe.Add(a, uint32(bA+bB<<2)))
	aI = ed
	Q = bB
	goto F
aP:
	bA = P
	goto aQ
G:
	m.StepsLeft = b - 1
	ef = Fn8777(m, aI)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		S = aI
		T = Q
		U = P
		V = aH
		W = c
		X = aF
		Y = 3
		goto a
	}
	goto H
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 != 0 {
		goto aR
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)))
	R = ei
aS:
	if R < Q {
		goto aT
	}
	aK = Q
aU:
	if aK != 0 {
		bz = R
		aG = aK
		aH = aJ
		goto D
	}
	goto c
aR:
	R = int32(uint32(aJ)>>15) & 127
	goto aS
aT:
	aK = R
	goto aU
J:
	m.StepsLeft = b
	return p
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bb, bc, bd, be, bf, w, bg, bh, bi, bj, o, p, Q, aw, bk int32
	var bl, bm, bn, bo, bp, bq, c, br, bs, ax, R, ay, bt, bu, i, bv int32
	var bw, x, bx, az, by, bz, k, bA, bB, q, bC, aA, bD, bE, bF, bG int32
	var bH, bI, bJ, aB, bK, bL, bM, bN, bO, bP, bQ, aC, bR, bS, y, bT int32
	var aD, aE, bU, bV, aF, bW, bX, bY, bZ, b0, b1, aG, b2, b3, b4, b5 int32
	var b6, aH, aI, b7, r, b8, b9, ca, cb, cc, cd, S, ce, cf, cg, z int32
	var T, A, ch, ci, cj, ck, cl, cm, cn, U, co, aJ, cp, cq, cr, aK int32
	var cs, ct, aL, cu, cv, cw, cx, cy, cz, V, cA, cB, cC, aM, cD, W int32
	var cE, s, B, aN, cF, aO, cG, cH, C, t, X, cI, cJ, cK, D, cL int32
	var cM, E, cN, cO, cP, cQ, cR, cS, Y, cT, cU, cV, F, Z, G, cW int32
	var cX, cY, cZ, c0, c1, c2, aa, c3, aP, c4, c5, c6, aQ, c7, c8, aR int32
	var c9, da, db, dc, dd, de, ab, df, dg, dh, aS, di, aT, h, aU, H int32
	var dj, dk, u, dl, dm, dn, do, dp, dq, ac, dr, ds, dt, I, ad, ae int32
	var du, dv, dw, dx, dy, dz, dA, af, dB, aV, dC, dD, dE, aW, dF, dG int32
	var aX, dH, dI, dJ, dK, dL, dM, ag, dN, dO, dP, dQ, dR, J, dS, dT int32
	var dU, dV, dW, l, dX, dY, dZ, d0, d1, d2, ah, K, ai, L, aj, aY int32
	var d3, d4, d5, d6, d7, d8, d9, ak, ea, eb, j, al, N, am, v, ec int32
	var aZ, an, ed, a0, a1, ee, ef, ao, eg, a2, ap, aq, eh, ei, a3, ej int32
	var ek, a4, a5, a6, a7, el, em, en, eo, ep, eq, n, er, es, et, eu int32
	var ev, O, ar, as, ew, a8, ex, ey, at, a9, ba, ez, au, eA, eB, d int32
	var e, f, g, eC, eD, eE, eF, eG, eH, P, eI, eJ, eK int32
	_, _, _, _ = cr, c6, dE, ei
	av = 0
	bb = m.G1
	if bb == 2 {
		goto k
	}
	o = l0
	p = l1
	Q = l2
	aw = av
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	c = av
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	i = aw
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	x = o
r:
	bx = m.G1
	az = 0
	if base.B2i32(bx == az)|base.B2i32(c == az) != 0 {
		goto s
	}
	k = x
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	q = p
v:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	r = i
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	W = q
z:
	cE = m.G1
	if cE == 0 {
		h = k
		aU = W
		H = r
		goto A
	}
	s = k
	B = W
	aN = r
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	C = s
	t = B
	X = aN
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(c == 3) != 0 {
		goto E
	}
	D = C
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	E = X
H:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(c == 4) != 0 {
		goto I
	}
	aT = t
J:
	h = D
	aU = aT
	H = E
A:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	u = aU
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
N:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 6) != 0 {
		goto O
	}
P:
	ev = m.G1
	if ev == 0 {
		goto Q
	}
	O = h
	ar = u
	as = H
R:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 7) != 0 {
		goto S
	}
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
	at = O
	a9 = ar
	ba = as
V:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(c == 8) != 0 {
		goto W
	}
X:
	eB = m.G1
	if eB == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = bg
	p = bj
	Q = bh
	aw = bi
	goto l
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = g
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = f
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	m.StepsLeft = b
	return 0
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	c = bq
	goto n
o:
	bs = m.G0
	ax = 16
	R = bs - ax
	m.G0 = R
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bu = Fn8588(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ax
	i = base.B2i32(base.B2i32(bu != 0) == 0)
	goto p
q:
	if i != 0 {
		s = o
		B = p
		aN = i
		goto B
	}
	if o != 0 {
		O = o
		ar = p
		as = i
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, _consts[42]))
	x = bw
	goto r
s:
	m.StepsLeft = b - 1
	by = Fn6068(m, x)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		d = x
		e = p
		f = i
		g = 0
		goto a
	}
	k = by
	goto t
u:
	bB = *(*int32)(unsafe.Add(a, _consts[43]))
	q = bB
	goto v
w:
	aA = 0
	bD = m.G1
	if bD == 2 {
		goto Z
	}
	aB = aA
aa:
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	aC = aA
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	y = aB
ae:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(aC == aD) != 0 {
		goto af
	}
	aF = y
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = 1
	b7 = m.G1
	if b7 == aI {
		d = k
		e = q
		f = i
		g = aI
		goto a
	}
	r = aH
	goto x
Z:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = bJ
	goto aa
ai:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aG
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = y
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aG
	aH = 0
	goto b
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aC = bQ
	goto ac
ad:
	bS = *(*int32)(unsafe.Add(a, _consts[44]))
	y = bS
	goto ae
af:
	aE = 0
	m.StepsLeft = b - 1
	bU = Fn6416(m, y, aE)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ai
	}
	aF = bU
	goto ag
ah:
	aH = aF
	goto b
y:
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	z = k
	T = q
	A = r
ak:
	ch = m.G1
	if ch == 2 {
		goto al
	}
	U = 0
am:
	co = m.G1
	aJ = 0
	if base.B2i32(co == aJ)|base.B2i32(U == aJ) != 0 {
		goto an
	}
ao:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		d = k
		e = q
		f = r
		g = 2
		goto a
	}
	W = aM
	goto z
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	cf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+8))
	z = ce
	T = cf
	A = cg
	goto ak
d:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = A
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	aM = 0
	goto c
al:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	U = cn
	goto am
an:
	m.StepsLeft = b - 1
	Fn8498(m, z)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aL = 0
		goto d
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	cr = Fn8501(m, z, T, A)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cs = m.G1
	if cs == aK {
		aL = aK
		goto d
	}
	goto aq
ar:
	aM = A
	goto c
C:
	aO = base.B2i32(s != 1)
	if s != 1 {
		at = s
		a9 = B
		ba = aO
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	cH = *(*int32)(unsafe.Add(a, _consts[42]))
	C = cH
	t = cG
	X = aO
	goto D
E:
	m.StepsLeft = b - 1
	cJ = Fn6068(m, C)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		d = C
		e = t
		f = X
		g = 3
		goto a
	}
	D = cJ
	goto F
G:
	cM = *(*int32)(unsafe.Add(a, _consts[45]))
	E = cM
	goto H
I:
	cO = m.G1
	if cO == 2 {
		goto as
	}
	F = D
	Z = E
	G = t
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	aa = 0
av:
	c3 = m.G1
	aP = 0
	if base.B2i32(c3 == aP)|base.B2i32(aa == aP) != 0 {
		goto aw
	}
ax:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aa == 1) != 0 {
		goto ay
	}
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	di = m.G1
	if di == 1 {
		d = D
		e = t
		f = E
		g = 4
		goto a
	}
	aT = aS
	goto J
as:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	F = cT
	Z = cU
	G = cV
	goto at
f:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aR
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = F
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = G
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	aS = 0
	goto e
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aa = c2
	goto av
aw:
	m.StepsLeft = b - 1
	Fn8498(m, F)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aR = 0
		goto f
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	c6 = Fn8501(m, F, Z, G)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c7 = m.G1
	if c7 == aQ {
		aR = aQ
		goto f
	}
	goto az
aA:
	aS = G
	goto e
K:
	dk = *(*int32)(unsafe.Add(a, _consts[46]))
	u = dk
	goto L
M:
	dm = m.G1
	if dm == 2 {
		goto aB
	}
	I = h
	ad = u
	ae = Q
aC:
	du = m.G1
	if du == 2 {
		goto aD
	}
	af = 0
aE:
	dB = m.G1
	aV = 0
	if base.B2i32(dB == aV)|base.B2i32(af == aV) != 0 {
		goto aF
	}
aG:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(af == 1) != 0 {
		goto aH
	}
aI:
	dG = m.G1
	if dG == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		d = h
		e = u
		f = H
		g = 5
		goto a
	}
	goto N
aB:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	I = dr
	ad = ds
	ae = dt
	goto aC
h:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aX
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = I
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	goto g
aD:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	af = dA
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8498(m, I)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aX = 0
		goto h
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	dE = Fn8501(m, I, ad, ae)
	a = m.M
	b = m.StepsLeft
	aW = 1
	dF = m.G1
	if dF == aW {
		aX = aW
		goto h
	}
	goto aI
O:
	J = 0
	dS = m.G1
	if dS == 2 {
		goto aJ
	}
	ah = h
	K = 3281
	ai = J
	L = 2036
	aj = h
	aY = J
aK:
	d3 = m.G1
	if d3 == 2 {
		goto aL
	}
	ak = J
aM:
	ea = m.G1
	if ea == 0 {
		goto aN
	}
	N = ah
	am = ai
	v = aY
aO:
	ec = m.G1
	if N != 0 {
		goto aP
	}
	aZ = 1
aQ:
	an = 0
	ed = m.G1
	if base.B2i32(ed == an)|base.B2i32(ak == an) != 0 {
		goto aR
	}
	a0 = an
aS:
	if a0 != 0 {
		goto aT
	}
	ao = am
aU:
	eg = m.G1
	if eg == 0 {
		goto aV
	}
	ap = N
	aq = K
aW:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ak == 1) != 0 {
		goto aX
	}
aY:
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
		d = h
		e = u
		f = H
		g = 6
		goto a
	}
	goto P
aJ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ah = dX
	K = dY
	ai = dZ
	L = d0
	aj = d1
	aY = d2
	goto aK
j:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = a7
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	goto i
aL:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ak = d9
	goto aM
aN:
	eb = m.G0
	j = eb - 32
	m.G0 = j
	al = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	N = base.B2i32(L == al)
	am = al
	v = j
	goto aO
aP:
	aZ = ec
	goto aQ
aR:
	a0 = aZ
	goto aS
aT:
	a1 = 0
	m.StepsLeft = b - 1
	ee = Fn6413(m, L, aj, a1, -1)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		a4 = N
		a5 = K
		a6 = am
		a7 = a1
		goto j
	}
	ao = ee
	goto aU
aV:
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = a2
	ap = v + 8
	aq = a2
	goto aW
aX:
	m.StepsLeft = b - 1
	ei = Fn8784(m, 4743, ap, ao, aq)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	ej = m.G1
	if ej == a3 {
		a4 = ap
		a5 = aq
		a6 = ao
		a7 = a3
		goto j
	}
	goto aY
aZ:
	m.G0 = v + 32
	goto i
Q:
	m.StepsLeft = b
	return h
S:
	a8 = 0
	m.StepsLeft = b - 1
	Fn8601(m, O, a8, a8)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		d = O
		e = ar
		f = as
		g = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	au = 1
	m.StepsLeft = b - 1
	Fn8601(m, at, au, au)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == au {
		d = at
		e = a9
		f = ba
		g = 8
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bC, bD, bE, bF, bG, s, bH, bI, bJ, bK, bL, bM, aK, J, c int32
	var d, aL, p, bN, bO, bP, bQ, bR, bS, bT, e, bU, bV, aM, z, A int32
	var bW, bX, aN, ac, bY, bZ, b0, b1, b2, K, b3, b4, b5, b6, q, L int32
	var aO, ad, b7, b8, b9, ca, cb, cc, cd, ae, ce, cf, N, cg, aP, ch int32
	var ci, f, cj, af, ck, cl, aQ, cm, cn, aR, co, aS, aT, aU, cp, cq int32
	var cr, cs, ct, cu, O, cv, cw, cx, ag, cy, t, cz, aV, ah, cA, u int32
	var cB, cC, cD, cE, cF, P, cG, cH, cI, cJ, ai, aW, aX, aY, cK, cL int32
	var cM, cN, cO, cP, cQ, aj, cR, cS, aZ, Q, ak, cT, a0, a1, a2, v int32
	var w, a3, al, R, a4, cU, a5, cV, am, a6, S, B, an, ao, C, D int32
	var ap, aq, cW, a7, a8, cX, cY, T, a9, cZ, ar, c0, U, as, c1, c2 int32
	var ba, c3, bb, bc, bd, c4, c5, c6, c7, c8, c9, V, da, db, dc, be int32
	var bf, dd, at, de, bg, au, df, dg, E, dh, di, dj, av, dk, W, X int32
	var dl, g, dm, dn, do, dp, dq, F, dr, ds, dt, du, dv, aw, ax, bh int32
	var bi, bj, dw, dx, dy, dz, dA, dB, dC, ay, dD, dE, bk, az, aA, dF int32
	var bl, bm, bn, bo, x, aB, aC, aD, bp, dG, bq, dH, aE, br, Y, aF int32
	var aG, G, aH, dI, bs, bt, dJ, dK, Z, dL, aa, dM, bu, dN, bv, dO int32
	var bw, bx, dP, dQ, dR, dS, dT, dU, H, dV, dW, dX, by, dY, bz, r int32
	var h, dZ, d0, d1, i, d2, I, d3, d4, d5, bA, d6, d7, ab, d8, d9 int32
	var ea, bB, eb, aI, ec, ed, ee, ef, j, k, l, n, o, eg, eh, ei int32
	var ej, ek, el, y, em, en, eo int32
	_ = ed
	aJ = 0
	bC = m.G1
	if bC == 2 {
		goto o
	}
	aK = l0
	J = l1
	c = l2
	d = l3
	aL = l4
	p = aJ
p:
	bN = m.G1
	if bN == 2 {
		goto q
	}
	e = aJ
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	z = aK
	A = aL
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
v:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(e == aN) != 0 {
		goto w
	}
	t = z
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	ah = c
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	at = ah
B:
	de = m.G1
	if de == 0 {
		r = t
		h = at
		goto f
	}
	bg = t
	au = at
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	E = bg
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	av = au
G:
	dk = m.G1
	if dk == 0 {
		r = E
		h = av
		goto f
	}
	W = E
	X = av
g:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	bz = X
I:
	r = W
	h = bz
f:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	i = d
K:
	d2 = m.G1
	if d2 != 0 {
		goto L
	}
	I = base.B2i32(i == 0)
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	ab = r
Q:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	bB = ab
S:
	eb = m.G1
	if eb == 0 {
		goto h
	}
	aI = bB
T:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
h:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = bH
	J = bM
	c = bI
	d = bJ
	aL = bK
	p = bL
	goto p
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = o
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto r
s:
	bV = m.G0
	aM = bV - 16
	m.G0 = aM
	z = 2
	A = aM
	goto t
u:
	switch c {
	case 0:
		W = z
		X = c
		goto g
	case 1:
		bg = z
		au = c
		goto C
	default:
	}
	goto v
w:
	ac = 0
	bY = m.G1
	if bY == 2 {
		goto W
	}
	q = c
	L = d
	aO = ac
	ad = ac
X:
	b7 = m.G1
	if b7 == 2 {
		goto Y
	}
	ae = ac
Z:
	ce = m.G1
	if ce == 0 {
		goto aa
	}
	N = aO
ab:
	cg = m.G1
	aP = 0
	if base.B2i32(cg == aP)|base.B2i32(ae == aP) != 0 {
		goto ac
	}
	f = N
ad:
	cj = m.G1
	if cj != 0 {
		goto ae
	}
	af = base.B2i32(q <= 0)
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
ah:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ae == 1) != 0 {
		goto ai
	}
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
d:
	co = m.G1
	if co == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		j = z
		k = c
		l = d
		n = p
		o = 0
		goto a
	}
	t = ag
	goto x
W:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	q = b3
	L = b6
	aO = b4
	ad = b5
	goto X
i:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aU
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aT
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	ag = 0
	goto e
Y:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ae = cd
	goto Z
aa:
	cf = *(*int32)(unsafe.Add(a, _consts[38]))
	N = cf
	goto ab
ac:
	m.StepsLeft = b - 1
	ch = Fn3063(m, N, q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aS = N
		aT = ad
		aU = 0
		goto i
	}
	f = ch
	goto ad
ae:
	af = ad
	goto af
ag:
	if af != 0 {
		goto d
	}
	if L == 0 {
		goto d
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3067(m, f, 0, q, L, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cm = m.G1
	if cm == aQ {
		aS = f
		aT = af
		aU = aQ
		goto i
	}
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR&-4161537 | q<<15
	ag = f
	goto e
al:
	ag = f
	goto e
y:
	aV = base.B2i32(c < 2)
	if c < 2 {
		W = t
		X = aV
		goto g
	}
	ah = aV
	goto z
A:
	u = 0
	cB = m.G1
	if cB == 2 {
		goto am
	}
	ai = t
	aW = u
	aX = u
	aY = u
an:
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	aj = u
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	v = ai
	w = aW
	a3 = u
	al = aX
	R = aY
	a4 = u
ar:
	cU = m.G1
	if cU == 0 {
		goto as
	}
	ap = v
	aq = w
at:
	cW = m.G1
	a7 = 0
	if base.B2i32(cW == a7)|base.B2i32(aj == a7) != 0 {
		goto au
	}
av:
	cY = m.G1
	if cY == 0 {
		goto aw
	}
	T = ap
	a9 = aq
ax:
	cZ = m.G1
	if cZ != 0 {
		goto ay
	}
	ar = R + 12
az:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aj == 1) != 0 {
		goto aA
	}
	ba = T
aB:
	c3 = m.G1
	if c3 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = 1
	dd = m.G1
	if dd == bf {
		j = t
		k = ah
		l = d
		n = p
		o = bf
		goto a
	}
	at = be
	goto B
am:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ai = cG
	aW = cH
	aX = cJ
	aY = cI
	goto an
k:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bd
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bb
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = al
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	be = 0
	goto j
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aj = cQ
	goto ap
aq:
	cS = m.G0
	aZ = 16
	Q = cS - aZ
	m.G0 = Q
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	cT = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cT+aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a1 & 2147418113
	v = a0
	w = a2
	a3 = base.B2i32(a2 == 858980353)
	al = ak
	R = Q
	a4 = a1
	goto ar
as:
	if a3 != 0 {
		C = v
		D = w
		goto b
	}
	if w == 1145307137 {
		C = v
		D = w
		goto b
	}
	if a4&2 == 0 {
		goto aD
	}
	S = v
	B = w
aE:
	if B == 858980353 {
		C = S
		D = B
		goto b
	}
	an = base.B2i32(B == 1145307137)
	if B == 1145307137 {
		C = S
		D = an
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(S-4)))
	if ao != 0 {
		T = ao
		a9 = an
		goto ax
	}
	C = ao
	D = an
b:
	ap = C
	aq = D
	goto at
aD:
	a5 = v
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	am = cV & -4
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a6&2 == 0 {
		a5 = am
		goto aF
	}
	S = am
	B = a6 & 2147418113
	goto aE
au:
	a8 = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, a8)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bb = ap
		bc = aq
		bd = a8
		goto k
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ar = a9
	goto az
aA:
	U = 1
	as = 0
	m.StepsLeft = b - 1
	c1 = Fn8776(m, al, T, U, ar, as, as, as, U)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == U {
		bb = T
		bc = ar
		bd = U
		goto k
	}
	ba = c1
	goto aB
aC:
	m.G0 = R + 16
	be = ba
	goto j
D:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	E = dg
	goto E
F:
	m.StepsLeft = b - 1
	di = Fn8777(m, E)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = E
		k = au
		l = d
		n = p
		o = 2
		goto a
	}
	av = di
	goto G
H:
	g = 0
	dm = m.G1
	if dm == 2 {
		goto aG
	}
	aw = g
	ax = g
	bh = g
	bi = g
	bj = g
aH:
	dw = m.G1
	if dw == 2 {
		goto aI
	}
	ay = g
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
	bo = g
	x = bh
	aB = bi
	aC = g
	aD = bj
	bp = g
aL:
	dG = m.G1
	if dG == 0 {
		goto aM
	}
	aH = x
aN:
	dI = m.G1
	bs = 0
	if base.B2i32(dI == bs)|base.B2i32(ay == bs) != 0 {
		goto aO
	}
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
	Z = aH
aR:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ay == 1) != 0 {
		goto aS
	}
	bv = Z
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dY = m.G1
	if dY == 1 {
		j = W
		k = X
		l = d
		n = p
		o = 3
		goto a
	}
	bz = by
	goto I
aG:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	ds = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	du = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aw = dr
	ax = ds
	bh = dt
	bi = dv
	bj = du
	goto aH
m:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bx
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	by = 0
	goto l
aI:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ay = dC
	goto aJ
aK:
	dE = m.G0
	bk = 16
	az = dE - bk
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	dF = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(dF+bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bm & 2147418113
	bo = base.B2i32(bn == 858980353)
	x = bl
	aB = aA
	aC = bn
	aD = az
	bp = bm
	goto aL
aM:
	if bo != 0 {
		G = x
		goto c
	}
	if aC == 1145307137 {
		G = x
		goto c
	}
	if bp&2 == 0 {
		goto aV
	}
	Y = x
	aF = aC
aW:
	if aF == 858980353 {
		G = Y
		goto c
	}
	if aF == 1145307137 {
		G = Y
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	if aG != 0 {
		Z = aG
		goto aR
	}
	G = aG
c:
	aH = G
	goto aN
aV:
	bq = x
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	aE = dH & -4
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if br&2 == 0 {
		bq = aE
		goto aX
	}
	Y = aE
	aF = br & 2147418113
	goto aW
aO:
	bt = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bt)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bw = aH
		bx = bt
		goto m
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aa = 0
	m.StepsLeft = b - 1
	dM = Fn8776(m, aB, Z, aw, ax, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dN = m.G1
	if dN == bu {
		bw = Z
		bx = bu
		goto m
	}
	bv = dM
	goto aT
aU:
	m.G0 = aD + 16
	by = bv
	goto l
J:
	m.StepsLeft = b - 1
	d0 = Fn4760(m, J, h)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		j = r
		k = h
		l = d
		n = p
		o = 4
		goto a
	}
	i = d0
	goto K
L:
	I = p
	goto M
N:
	if I != 0 {
		goto n
	}
	if i&3 != 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d4&31 == 7 {
		aI = r
		goto T
	}
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	goto O
P:
	bA = 1
	m.StepsLeft = b - 1
	d6 = Fn3065(m, bA, A)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bA {
		j = r
		k = h
		l = i
		n = I
		o = 5
		goto a
	}
	ab = d6
	goto Q
R:
	m.StepsLeft = b - 1
	d9 = Fn4775(m, J, h, ab)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = ab
		k = h
		l = i
		n = I
		o = 6
		goto a
	}
	bB = d9
	goto S
U:
	m.StepsLeft = b - 1
	ed = Fn3077(m, i, aI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aI
		k = h
		l = i
		n = I
		o = 7
		goto a
	}
	goto h
V:
	m.G0 = A + 16
	m.StepsLeft = b
	return 2
}
func Fn3926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Y, Z, aa, ab, ac, o, ad, ae, af, ag, ah, c, f, x, L int32
	var d, ai, aj, ak, al, am, an, ao, e, ap, g, aq, y, z, p, ar int32
	var N, as, O, at, au, av, P, A, aw, Q, R, D, q, h, ax, B int32
	var E, F, ay, S, az, aA, T, aB, U, aC, r, G, C, aD, aE, aF int32
	var aG, s, t, u, aH, aI, aJ, H, I, J, aK, aL, aM, V, W, X int32
	var aN, aO, K, aP, aQ, aR, i, j, k, l, n, aS, aT, aU, aV, aW int32
	var aX, v, aY, aZ, a0 int32
	w = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	f = l1
	x = w
	L = w
	d = w
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	e = w
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	z = x
	p = g
k:
	ar = m.G1
	if p != 0 {
		goto l
	}
	N = 1
m:
	if N != 0 {
		goto n
	}
	A = z
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	D = A
	q = p
	h = d
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	F = D
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	T = F
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	G = T
	C = q
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
b:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	s = G
	t = C
	u = h
c:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	H = s
	I = t
	J = u
G:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	V = H
	W = I
	X = J
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	K = c
M:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c = ad
	f = ae
	x = af
	L = ag
	d = ah
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	goto g
h:
	g = L
	goto i
j:
	if g != 0 {
		s = x
		t = g
		u = d
		goto c
	}
	if c&3 != 0 {
		s = x
		t = g
		u = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&2048 != 0 {
		s = y
		t = g
		u = d
		goto c
	}
	z = y
	p = base.B2i32(y&16415 != 16389)
	goto k
l:
	N = ar
	goto m
n:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(e == O) != 0 {
		goto Q
	}
R:
	au = m.G1
	if au != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av
T:
	A = P
	goto o
Q:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		i = c
		j = z
		k = p
		l = d
		n = 0
		goto a
	}
	goto R
S:
	P = z
	goto T
p:
	if A&31 != 12 {
		H = A
		I = p
		J = d
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	D = R
	q = R
	h = Q
	goto q
r:
	B = D
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17966264 {
		T = B
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if E != 0 {
		B = E
		goto U
	}
	F = E
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17966264)
	a = m.M
	b = m.StepsLeft
	S = 1
	az = m.G1
	if az == S {
		i = c
		j = F
		k = q
		l = h
		n = S
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	U = c + 20
	if h&1 == 0 {
		goto V
	}
	r = U
W:
	if r == 0 {
		V = r
		W = q
		X = h
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	G = r
	C = base.B2i32(f == 0)
	goto y
V:
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	r = aC
	goto W
z:
	if C != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4467(m, c, f)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = c
		j = G
		k = C
		l = h
		n = 2
		goto a
	}
	goto b
C:
	m.StepsLeft = b
	return c
D:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = c
		j = s
		k = t
		l = u
		n = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16823592)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		i = c
		j = H
		k = I
		l = J
		n = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	K = aO
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16823580, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = K
		j = V
		k = W
		l = X
		n = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ae, af, ag, ah, ai, s, aj, ak, al, am, an, c, Q, t, u int32
	var R, ao, ap, aq, ar, as, at, au, d, av, aw, S, g, A, ax, ay int32
	var T, U, B, G, h, az, C, H, I, aA, V, aB, aC, J, aD, W int32
	var aE, e, aF, D, aG, X, E, f, i, j, aH, Y, aI, aJ, Z, aK int32
	var aa, aL, ab, ac, F, aM, aN, ad, aO, aP, v, aQ, aR, aS, aT, k int32
	var w, x, y, aU, aV, aW, K, L, N, O, aX, aY, P, aZ, a0, a1 int32
	var l, n, o, p, q, a2, a3, a4, a5, a6, a7, z, a8, a9, ba int32
	_ = aR
	r = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = l0
	Q = r
	t = r
	u = r
	R = r
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	d = r
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	g = Q
	A = R
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	B = g
	G = t
	h = u
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	I = G
m:
	aA = m.G1
	V = 0
	if base.B2i32(aA == V)|base.B2i32(d == V) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	J = I
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	E = c
	f = B
	i = J
	j = h
s:
	aH = m.G1
	if j != 0 {
		goto t
	}
	Y = 1
u:
	if Y != 0 {
		goto v
	}
	ac = E
w:
	F = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto y
	}
z:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	v = F
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aT = m.G1
	if aT == 0 {
		F = v
		goto x
	}
	k = v
	w = f
	x = i
	y = j
b:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	K = k
	L = w
	N = x
	O = y
c:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	P = K
I:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	am = *(*int32)(unsafe.Add(a, uint32(s)+16))
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aj
	Q = an
	t = ak
	u = al
	R = am
	goto e
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = q
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = A
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	d = au
	goto g
h:
	aw = m.G0
	S = aw - 16
	m.G0 = S
	g = base.B2i32(c == 0)
	A = S
	goto i
j:
	if g != 0 {
		k = c
		w = g
		x = t
		y = u
		goto b
	}
	if c&3 != 0 {
		k = c
		w = g
		x = t
		y = u
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		k = c
		w = g
		x = t
		y = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	B = U
	G = U
	h = T
	goto k
l:
	C = G
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17966708 {
		J = C
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if H != 0 {
		C = H
		goto M
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, B, 17966708)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		l = c
		n = B
		o = I
		p = h
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if h&1 == 0 {
		goto N
	}
	e = W
O:
	aF = base.B2i32(e == 0)
	if e == 0 {
		K = aF
		L = e
		N = J
		O = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aG = base.B2i32(D == 10)
	if D == 10 {
		K = aG
		L = e
		N = D
		O = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 2
	f = X
	i = D
	j = base.B2i32(X == 10)
	goto s
N:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	e = aE
	goto O
t:
	Y = aH
	goto u
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
	aa = E
Q:
	aL = m.G1
	if aL != 0 {
		goto R
	}
	ab = f
S:
	ac = ab
	goto w
P:
	m.StepsLeft = b - 1
	aJ = Fn8777(m, f)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aK = m.G1
	if aK == Z {
		l = E
		n = f
		o = i
		p = j
		q = Z
		goto a
	}
	aa = aJ
	goto Q
R:
	ab = aa
	goto S
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = F
	goto z
A:
	ad = 1
	m.StepsLeft = b - 1
	aO = Fn8625(m, i, 3569, ad, A)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == ad {
		l = F
		n = f
		o = i
		p = j
		q = 2
		goto a
	}
	v = aO
	goto B
C:
	m.StepsLeft = b - 1
	aR = Fn8777(m, v)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		l = v
		n = f
		o = i
		p = j
		q = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16830321)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		l = k
		n = w
		o = x
		p = y
		q = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	P = aY
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16830286, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = P
		n = L
		o = N
		p = O
		q = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, g, av, aw, ax, ay, az, aA, c, d, y int32
	var z, S, n, aB, aC, aD, aE, aF, aG, aH, h, aI, i, aJ, aK, T int32
	var U, V, A, e, aL, J, W, aM, X, aN, aO, aP, Y, aQ, Z, aa int32
	var aR, K, o, B, aS, aT, aU, ab, aV, ac, j, aW, p, aX, C, k int32
	var ad, aY, aZ, L, a0, a1, a2, a3, a4, N, a5, a6, a7, q, ae, af int32
	var a8, a9, ba, bb, bc, bd, be, ag, bf, ah, bg, D, E, bh, ai, O int32
	var bi, bj, f, bk, P, aj, bl, ak, al, bm, bn, bo, bp, bq, br, Q int32
	var bs, bt, bu, am, bv, an, F, bw, bx, by, ao, ap, R, bz, r, G int32
	var H, I, bA, bB, bC, s, t, u, v, w, bD, bE, bF, bG, bH, bI int32
	var l, bJ, bK, bL int32
	x = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	c = l0
	d = l1
	y = l2
	z = l3
	S = x
	n = x
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	h = x
g:
	aI = m.G1
	if aI != 0 {
		goto h
	}
	i = base.B2i32(c == 0)
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	V = x
	A = i
	e = n
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
m:
	aM = m.G1
	X = 0
	if base.B2i32(aM == X)|base.B2i32(h == X) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	o = c
	B = A
s:
	aS = m.G1
	if aS|B == 0 {
		j = o >> 1
		goto t
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	ac = o
v:
	j = ac
t:
	aW = m.G1
	if aW != 0 {
		goto w
	}
	p = base.B2i32(j <= 0)
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	C = j
	k = d
z:
	ad = 1
	aY = m.G1
	if aY|C == 0 {
		F = k<<(uint(ad)%32) | ad
		goto A
	}
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	an = C
C:
	F = an
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	by = m.G1
	if by != 0 {
		goto F
	}
	ao = 0
G:
	ap = F
	R = ao
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	r = ap
	G = R
	H = p
	I = e
b:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = av
	d = aw
	y = ax
	z = ay
	S = az
	n = aA
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = b
	return 0
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = aH
	goto g
h:
	i = S
	goto i
j:
	if i != 0 {
		r = c
		G = d
		H = i
		I = n
		goto b
	}
	if c&3 != 0 {
		r = c
		G = d
		H = i
		I = n
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		r = c
		G = d
		H = i
		I = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	V = U
	A = U
	e = T
	goto k
l:
	J = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17966328 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if W != 0 {
		J = W
		goto M
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17966328)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		s = c
		t = d
		u = A
		v = e
		w = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = c + 20
	if e&1 == 0 {
		goto N
	}
	Z = Y
O:
	m.StepsLeft = b - 1
	aa = Fn3087(m, y, z)
	a = m.M
	b = m.StepsLeft
	if aa == 2 {
		goto P
	}
	K = aa
Q:
	o = K
	B = base.B2i32(K&1 == 0)
	goto s
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aQ
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	K = aR
	goto Q
u:
	m.StepsLeft = b - 1
	aU = Fn5901(m, o)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aV = m.G1
	if aV == ab {
		s = o
		t = d
		u = B
		v = e
		w = ab
		goto a
	}
	ac = aU
	goto v
w:
	p = B
	goto x
y:
	if p != 0 {
		ap = j
		R = d
		goto H
	}
	C = base.B2i32(1073741824 < uint32(j))
	k = j - 1
	goto z
B:
	L = 0
	a0 = m.G1
	if a0 == 2 {
		goto R
	}
	q = k
	ae = L
	af = L
S:
	a8 = m.G1
	if a8 == 2 {
		goto T
	}
	ag = L
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	D = ae
	E = af
W:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(ag == ai) != 0 {
		goto X
	}
	f = D
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		s = C
		t = k
		u = p
		v = e
		w = 2
		goto a
	}
	an = am
	goto C
R:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	q = a5
	ae = a6
	af = a7
	goto S
aa:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	am = 0
	goto c
T:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = be
	goto U
V:
	ah = q >> 31
	bg = *(*int32)(unsafe.Add(a, _consts[14]))
	D = bg
	E = ah ^ q - ah
	goto W
X:
	O = 1
	m.StepsLeft = b - 1
	bi = Fn3252(m, D, O, O)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == O {
		goto aa
	}
	f = bi
	goto Y
Z:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&16384 != 0 {
		goto ab
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	ak = P
	al = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = al
	if q < 0 {
		goto ad
	}
ae:
	am = f
	goto c
ab:
	aj = P&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = aj
	al = E
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = ak & -8193
	goto ae
D:
	m.StepsLeft = b - 1
	Fn3075(m, y, z, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		s = F
		t = k
		u = p
		v = e
		w = 3
		goto a
	}
	goto E
F:
	ao = k
	goto G
I:
	m.StepsLeft = b
	return R
J:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16778307)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		s = r
		t = G
		u = H
		v = I
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4002(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bD, bE, bF, bG, bH, s, bI, bJ, bK, bL, bM, j, q, aJ, aK int32
	var aa, bN, bO, bP, bQ, bR, bS, bT, f, bU, bV, aL, bW, y, g, bX int32
	var aM, bY, bZ, b0, b1, b2, b3, b4, z, b5, b6, b7, b8, b9, ca, cb int32
	var cc, aN, aO, cd, ce, aP, cf, cg, ch, ci, cj, ck, aQ, cl, cm, cn int32
	var co, cp, aR, cq, A, cr, cs, d, ct, cu, cv, cw, cx, cy, aS, cz int32
	var cA, ab, B, cB, cC, cD, cE, cF, cG, cH, cI, aT, ac, cJ, cK, C int32
	var cL, aU, cM, aV, cN, cO, cP, cQ, cR, cS, aW, cT, cU, cV, aX, aY int32
	var cW, r, cX, cY, aZ, a0, cZ, ad, c0, c1, c2, c3, c4, ae, c5, c6 int32
	var c7, af, a1, a2, c8, c9, da, db, dc, dd, de, a3, df, dg, ag, dh int32
	var D, ah, E, di, a4, dj, dk, ai, dl, dm, a5, dn, do, dp, dq, dr int32
	var ds, aj, dt, du, dv, a6, dw, F, dx, a7, a8, a9, dy, dz, dA, G int32
	var H, I, dB, dC, dD, dE, dF, dG, J, dH, dI, dJ, dK, K, ak, al int32
	var am, dL, dM, dN, dO, dP, dQ, dR, dS, ba, bb, dT, dU, bc, dV, dW int32
	var dX, dY, dZ, d0, d1, L, d2, d3, d4, bd, d5, be, d6, N, t, an int32
	var d7, d8, O, d9, ea, eb, ec, ed, P, ee, ef, eg, eh, c, bf, ao int32
	var u, ei, ej, ek, el, em, en, eo, Q, ep, R, eq, er, bg, S, T int32
	var es, bh, et, eu, e, ev, U, ew, ex, bi, V, W, ey, ez, bj, eA int32
	var bk, eB, eC, bl, bm, bn, bo, bp, eD, bq, br, bs, bt, eE, eF, ap int32
	var eG, eH, eI, aq, ar, as, at, au, eJ, eK, eL, eM, eN, eO, X, eP int32
	var eQ, eR, bu, eS, v, eT, eU, Y, eV, eW, eX, bv, eY, eZ, e0, av int32
	var aw, ax, e1, bw, Z, e2, e3, e4, e5, e6, h, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ay, az, aA, aB, aC, bx, by, bz, ff, fg, fh, fi, fj int32
	var fk, fl, bA, fm, fn, aD, aE, fo, fp, bB, aF, aG, aH, aI, fq, bC int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, i, fA, fB, fC, fD, fE, k int32
	var l, n, o, p, fF, fG, fH, fI, fJ, fK, w, fL, fM, fN int32
	_ = fr
	x = 0
	bD = m.G1
	if bD == 2 {
		goto l
	}
	j = l0
	q = l1
	aJ = x
	aK = x
	aa = x
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	f = x
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	y = aJ
	g = aK
q:
	bX = m.G1
	aM = 0
	if base.B2i32(bX == aM)|base.B2i32(f == aM) != 0 {
		goto r
	}
	A = y
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	d = aa
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	r = A
w:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto x
	}
	aZ = base.B2i32(r == 0)
y:
	if aZ != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	a9 = r
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	G = j
	H = q
	I = a9
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	be = G
G:
	d6 = m.G1
	if d6 == 0 {
		goto c
	}
	N = be
	t = H
	an = I
H:
	d7 = m.G1
	if d7 == 0 {
		goto I
	}
J:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	v = N
L:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	Y = an
N:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	bv = v
P:
	eY = m.G1
	if eY == 0 {
		goto Q
	}
	av = bv
	aw = t
	ax = Y
R:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
c:
	fE = m.G1
	if fE == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
l:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = bI
	q = bM
	aJ = bJ
	aK = bK
	aa = bL
	goto m
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = p
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	m.StepsLeft = b
	return
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto o
p:
	bV = m.G0
	aL = bV - 16
	m.G0 = aL
	bW = *(*int32)(unsafe.Add(a, _consts[47]))
	y = bW
	g = aL
	goto q
r:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	z = y
W:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto X
	}
	aN = 0
Y:
	if base.B2i32(b5 == 0)|base.B2i32(aN == 0) != 0 {
		goto Z
	}
	aP = z
aa:
	cf = m.G1
	if cf == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		k = j
		l = q
		n = y
		o = aa
		p = 0
		goto a
	}
	A = aR
	goto s
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	z = b4
	goto W
ac:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aQ
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = z
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aQ
	aR = 0
	goto d
X:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aN = cc
	goto Y
Z:
	aO = 1
	m.StepsLeft = b - 1
	cd = Fn3433(m, z, aO, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aO {
		goto ac
	}
	aP = cd
	goto aa
ab:
	aR = aP
	goto d
t:
	cs = *(*int32)(unsafe.Add(a, _consts[48]))
	d = cs
	goto u
v:
	cu = m.G1
	if cu == 2 {
		goto ad
	}
	ab = A
	B = d
ae:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto af
	}
	aT = 0
ag:
	if base.B2i32(cB == 0)|base.B2i32(aT == 0) != 0 {
		goto ah
	}
	C = B
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	cW = m.G1
	if cW == aY {
		k = j
		l = q
		n = A
		o = d
		p = aY
		goto a
	}
	r = aX
	goto w
ad:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	cA = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ab = cz
	B = cA
	goto ae
ak:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ab
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = B
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aX = 0
	goto e
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aT = cI
	goto ag
ah:
	ac = 0
	m.StepsLeft = b - 1
	cJ = Fn8669(m, ab, B, ac, ac)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ak
	}
	C = cJ
	goto ai
aj:
	if C == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aU == 0 {
		goto f
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cM&15 != 7 {
		aV = C
		goto al
	}
f:
	aV = 0
al:
	aX = aV
	goto e
x:
	aZ = d
	goto y
z:
	a0 = cX
	goto A
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 2) != 0 {
		goto am
	}
	F = r
an:
	dx = m.G1
	if dx == 0 {
		goto ao
	}
	a8 = F
ap:
	a9 = a8
	goto C
am:
	ad = 0
	c0 = m.G1
	if c0 == 2 {
		goto aq
	}
	af = r
	a1 = ad
	a2 = ad
ar:
	c8 = m.G1
	if c8 == 2 {
		goto as
	}
	a3 = ad
at:
	df = m.G1
	if df == 0 {
		goto au
	}
	D = af
	ah = a1
	E = a2
av:
	di = m.G1
	a4 = 0
	if base.B2i32(di == a4)|base.B2i32(a3 == a4) != 0 {
		goto aw
	}
	ai = D
ax:
	dl = m.G1
	if dl == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = m.G1
	if dw == 1 {
		k = j
		l = q
		n = r
		o = d
		p = 2
		goto a
	}
	F = a6
	goto an
aq:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = c5
	a1 = c7
	a2 = c6
	goto ar
az:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	a6 = 0
	goto g
as:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a3 = de
	goto at
au:
	dg = m.G0
	ag = dg - 16
	m.G0 = ag
	dh = *(*int32)(unsafe.Add(a, uint32(af+8)))
	D = dh
	ah = ag + 12
	E = ag
	goto av
aw:
	m.StepsLeft = b - 1
	dj = Fn6426(m, D, ah)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto az
	}
	ai = dj
	goto ax
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.G0 = E + 16
	if ai != dm {
		goto aA
	}
	a5 = 0
aB:
	a6 = a5 ^ ai
	goto g
aA:
	a5 = -1
	goto aB
ao:
	a7 = base.B2i32(F != 1)
	if F != 1 {
		N = j
		t = q
		an = a7
		goto H
	}
	a8 = a7
	goto ap
D:
	dz = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	dA = *(*int32)(unsafe.Add(a, _consts[48]))
	G = dA
	H = g + 12
	I = dz
	goto E
F:
	dC = m.G1
	if dC == 2 {
		goto aC
	}
	K = I
	ak = G
	al = 1
	am = H
aD:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	ba = 0
aF:
	if base.B2i32(dL == 0)|base.B2i32(ba == 0) != 0 {
		goto aG
	}
	bc = K
aH:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d5 = m.G1
	if d5 == 1 {
		k = G
		l = H
		n = I
		o = d
		p = 3
		goto a
	}
	be = bd
	goto G
aC:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = dH
	ak = dI
	al = dJ
	am = dK
	goto aD
aJ:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	bd = 0
	goto h
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ba = dS
	goto aF
aG:
	bb = 1
	m.StepsLeft = b - 1
	dT = Fn8649(m, K, ak, al, am, bb)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bb {
		goto aJ
	}
	bc = dT
	goto aH
aI:
	bd = bc
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	goto J
K:
	O = 0
	d9 = m.G1
	if d9 == 2 {
		goto aK
	}
	c = 1
	bf = O
	ao = O
	u = O
aL:
	ei = m.G1
	if ei == 2 {
		goto aM
	}
	Q = O
aN:
	ep = m.G1
	if ep != 0 {
		goto aO
	}
	R = base.B2i32(c < 0)
aP:
	eq = m.G1
	if eq == 0 {
		goto aQ
	}
	S = R
	T = ao
aR:
	es = m.G1
	bh = 0
	if base.B2i32(es == bh)|base.B2i32(Q == bh) != 0 {
		goto aS
	}
	e = S
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	U = T
aV:
	ew = m.G1
	if ew == 0 {
		goto aW
	}
	V = U
	W = u
aX:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(Q == 1) != 0 {
		goto aY
	}
	bk = c
aZ:
	eB = m.G1
	if eB == 0 {
		goto a0
	}
	bm = bk
a1:
	bn = bm
	bo = V
	bp = W
a2:
	eD = m.G1
	if eD == 0 {
		goto a3
	}
	bq = bn
	br = e
	bs = bo
	bt = bp
a4:
	eE = m.G1
	if eE == 0 {
		goto a5
	}
	ap = bq
a6:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(Q == 2) != 0 {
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
i:
	eS = m.G1
	if eS == 1 {
		k = N
		l = t
		n = an
		o = d
		p = 4
		goto a
	}
	v = bu
	goto L
aK:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	ef = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = ee
	bf = eh
	ao = ef
	u = eg
	goto aL
b:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = au
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aq
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = at
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bu = 0
	goto i
aM:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	Q = eo
	goto aN
aO:
	R = bf
	goto aP
aQ:
	if R != 0 {
		bq = c
		br = R
		bs = ao
		bt = u
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, _consts[23]))
	if 4 < uint32(c) {
		goto j
	}
	if uint32(c) <= 2 {
		goto j
	}
	bg = c<<3 + 20
ba:
	S = er
	T = bg
	goto aR
j:
	bg = 40
	goto ba
aS:
	m.StepsLeft = b - 1
	et = Fn4463(m, S, 8, T)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aq = c
		ar = S
		as = T
		at = u
		au = 0
		goto b
	}
	e = et
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	U = base.B2i32(uint32(c) < 5)
	goto aV
aW:
	if U != 0 {
		bn = c
		bo = U
		bp = u
		goto a2
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if ex&16777216 != 0 {
		goto bb
	}
	bi = 17968704
bc:
	V = e + 16
	W = bi
	goto aX
bb:
	bi = 17968592
	goto bc
aY:
	m.StepsLeft = b - 1
	ez = Fn7450(m, V, W, c)
	a = m.M
	b = m.StepsLeft
	bj = 1
	eA = m.G1
	if eA == bj {
		aq = c
		ar = e
		as = V
		at = W
		au = bj
		goto b
	}
	bk = ez
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = eC | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	bm = bl
	goto a1
a3:
	bu = e
	goto i
a5:
	eF = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = eF
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aq = ap
		ar = br
		as = bs
		at = bt
		au = 2
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	eU = *(*int32)(unsafe.Add(a, _consts[49]))
	Y = eU
	goto N
O:
	m.StepsLeft = b - 1
	eW = Fn4775(m, v, Y, t)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = v
		l = t
		n = Y
		o = d
		p = 5
		goto a
	}
	bv = eW
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, _consts[48]))
	e0 = *(*int32)(unsafe.Add(a, _consts[47]))
	av = e0
	aw = eZ
	ax = g + 4
	goto R
S:
	bw = 2
	Z = 0
	e2 = m.G1
	if e2 == bw {
		goto bd
	}
	ay = av
	az = aw
	aA = bw
	aB = ax
	aC = 1
	bx = Z
	by = Z
	bz = Z
be:
	ff = m.G1
	if ff == 2 {
		goto bf
	}
	bA = Z
bg:
	fm = m.G1
	if fm == 0 {
		goto bh
	}
	aF = aC
	aG = bx
	aH = by
	aI = bz
bi:
	fq = m.G1
	bC = 0
	if base.B2i32(fq == bC)|base.B2i32(bA == bC) != 0 {
		goto bj
	}
bk:
	ft = m.G1
	if ft == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fD = m.G1
	if fD == 1 {
		k = av
		l = aw
		n = ax
		o = d
		p = 6
		goto a
	}
	goto c
bd:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 32
	e6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ay = e7
	az = e8
	aA = e9
	aB = fa
	aC = fb
	bx = fe
	by = fc
	bz = fd
	goto be
bm:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 32
	goto k
bf:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bA = fl
	goto bg
bh:
	fn = m.G0
	aD = fn - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	fo = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+12)))
	if aC != 0 {
		goto bn
	}
	bB = 1
bo:
	aF = bB
	aG = fp
	aH = aD
	aI = aE
	goto bi
bn:
	bB = 4
	goto bo
bj:
	m.StepsLeft = b - 1
	fr = Fn8768(m, aI, ay, az, aA, aB, aF, aG)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bm
	}
	goto bk
bl:
	m.G0 = aH + 16
	goto k
T:
	m.G0 = g + 16
	goto U
}
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, by, bz, bA, bB, bC, E, bD, bE, bF, bG, u, F, G, aM, bH int32
	var bI, bJ, bK, bL, bM, bN, h, bO, bP, aN, aO, i, c, bQ, aP, aQ int32
	var aR, bR, H, ae, af, ag, ah, ai, bS, aS, bT, bU, I, e, J, bV int32
	var bW, K, bX, bY, bZ, b0, b1, L, b2, b3, b4, b5, N, aj, ak, al int32
	var b6, b7, b8, b9, ca, cb, cc, am, cd, ce, O, cf, aT, aU, cg, ch int32
	var v, ci, cj, ck, cl, an, ao, ap, cm, cn, aV, co, aW, cp, aX, aY int32
	var aZ, a0, a1, cq, cr, cs, ct, cu, cv, P, cw, cx, cy, a2, a3, cz int32
	var aq, cA, cB, Q, w, cC, cD, cE, R, cF, S, k, cG, ar, cH, cI int32
	var cJ, cK, cL, l, cM, cN, cO, cP, cQ, cR, j, T, as, U, a4, a5 int32
	var cS, cT, cU, cV, cW, cX, cY, a6, cZ, c0, a7, V, d, c1, a8, a9 int32
	var c2, ba, at, au, av, c3, bb, c4, c5, aw, c6, c7, c8, ax, c9, da int32
	var db, dc, dd, de, df, n, dg, dh, di, bc, dj, bd, dk, x, dl, ay int32
	var dm, dn, do, dp, dq, W, dr, ds, dt, du, f, y, be, bf, dv, dw int32
	var dx, dy, dz, dA, dB, o, dC, dD, dE, z, X, dF, bg, dG, dH, Y int32
	var dI, dJ, p, dK, dL, bh, dM, g, dN, az, dO, aA, bi, aB, dP, dQ int32
	var dR, aC, dS, aD, bj, dT, bk, Z, dU, dV, dW, dX, aE, dY, dZ, d0 int32
	var A, B, C, D, d1, d2, d3, d4, d5, d6, aa, d7, d8, d9, bl, ea int32
	var aF, eb, bm, bn, bo, ec, ed, bp, bq, ab, br, ee, aG, ef, bs, eg int32
	var eh, ei, ej, ek, aH, el, em, en, ac, aI, aJ, eo, ep, eq, er, es int32
	var et, eu, ev, bt, bu, ew, ex, bv, ey, ez, eA, eB, eC, eD, eE, aK int32
	var eF, eG, eH, bw, eI, bx, eJ, q, r, s, t, eK, eL, eM, eN, eO int32
	var eP, ad, eQ, eR, eS int32
	aL = 0
	by = m.G1
	if by == 2 {
		goto k
	}
	u = l0
	F = l1
	G = l2
	aM = aL
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	h = aL
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	i = G
	c = aM
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	ag = u
	ah = F
	ai = i
r:
	bS = m.G1
	aS = 0
	if base.B2i32(bS == aS)|base.B2i32(h == aS) != 0 {
		goto s
	}
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	I = ag
	e = ah
	J = ai
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aq = I
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	Q = aq
	w = J
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	R = Q
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	S = R
	k = w
F:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	bd = S
H:
	dk = m.G1
	if dk != 0 {
		goto I
	}
	x = c + 31
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aF = e
L:
	eb = m.G1
	if eb == 0 {
		bq = x
		ab = aF
		br = k
		goto M
	}
	bm = x
	bn = aF
	bo = k
N:
	ec = m.G1
	if ec == 0 {
		goto O
	}
	bp = bn
P:
	bq = bm
	ab = bp
	br = bo
M:
	ee = m.G1
	if ee != 0 {
		goto Q
	}
	aG = c + 20
R:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	bx = ab
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = bD
	F = bG
	G = bE
	aM = bF
	goto l
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = t
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	m.StepsLeft = b
	return 0
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	h = bN
	goto n
o:
	bP = m.G0
	aN = bP - 48
	m.G0 = aN
	if G != 0 {
		goto V
	}
	aO = 2
W:
	i = aO
	c = aN
	goto p
V:
	aO = G
	goto W
q:
	if F != 0 {
		I = u
		e = F
		J = i
		goto v
	}
	if i == 2 {
		H = 17013876
		ae = i
		goto c
	}
	aP = i + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aR = base.B2i32(aQ&32 == 0)
	if aQ&32 == 0 {
		H = aP
		ae = aR
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aP)))
	H = bR
	ae = aR
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if u != 0 {
		goto X
	}
	af = 16965343
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = af
	ah = H
	ai = ae
	goto r
X:
	af = u
	goto Y
s:
	m.StepsLeft = b - 1
	Fn4013(m, 16952085, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = ag
		r = ah
		s = ai
		t = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	goto x
y:
	K = 0
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	N = I
	aj = K
	ak = K
	al = K
aa:
	b6 = m.G1
	if b6 == 2 {
		goto ab
	}
	am = K
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	O = N
ae:
	cf = m.G1
	aT = 0
	if base.B2i32(cf == aT)|base.B2i32(am == aT) != 0 {
		goto af
	}
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	v = O
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	an = aj
	ao = ak
	ap = al
ak:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(am == 1) != 0 {
		goto al
	}
	aW = v
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = 1
	cz = m.G1
	if cz == a3 {
		q = I
		r = e
		s = J
		t = a3
		goto a
	}
	aq = a2
	goto z
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = b2
	aj = b5
	ak = b3
	al = b4
	goto aa
e:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a1
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aY
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	a2 = 0
	goto d
ab:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	am = cc
	goto ac
ad:
	if N != 0 {
		v = N
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	O = ce
	goto ae
af:
	aU = 0
	m.StepsLeft = b - 1
	Fn3993(m, O, 16845420, aU)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aX = O
		aY = aj
		aZ = ak
		a0 = al
		a1 = aU
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cj = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	ck = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	an = ck
	ao = cl
	ap = cj
	goto ak
al:
	m.StepsLeft = b - 1
	cn = Fn7527(m, ap, v, an, ao)
	a = m.M
	b = m.StepsLeft
	aV = 1
	co = m.G1
	if co == aV {
		aX = v
		aY = an
		aZ = ao
		a0 = ap
		a1 = aV
		goto e
	}
	aW = cn
	goto am
an:
	a2 = aW
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	cB = *(*int32)(unsafe.Add(a, _consts[50]))
	Q = cB
	w = c + 44
	goto B
C:
	m.StepsLeft = b - 1
	cD = Fn7464(m, Q, e, w)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		q = Q
		r = e
		s = w
		t = 2
		goto a
	}
	R = cD
	goto D
E:
	if R != 0 {
		bm = R
		bn = e
		bo = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	S = c + 31
	k = c + 16
	goto F
G:
	ar = 0
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	j = S
	T = 13
	as = 16904115
	U = k
	a4 = ar
	a5 = ar
ap:
	cS = m.G1
	if cS == 2 {
		goto aq
	}
	a6 = ar
ar:
	cZ = m.G1
	if cZ == 0 {
		goto as
	}
	V = a4
	d = a5
at:
	c1 = m.G1
	if c1 == 0 {
		goto au
	}
	au = T
	av = V
av:
	c3 = m.G1
	bb = 0
	if base.B2i32(c3 == bb)|base.B2i32(a6 == bb) != 0 {
		goto aw
	}
	aw = av
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
az:
	ax = aw
f:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		q = S
		r = e
		s = k
		t = 3
		goto a
	}
	bd = bc
	goto H
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	j = cM
	T = cN
	as = cO
	U = cP
	a4 = cR
	a5 = cQ
	goto ap
aB:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = av
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bc = 0
	goto g
aq:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a6 = cY
	goto ar
as:
	c0 = m.G0
	a7 = c0 - 32
	m.G0 = a7
	V = base.B2i32(j == 0)
	d = a7
	goto at
au:
	if V == 0 {
		goto aC
	}
	a9 = V
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	c2 = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4155
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba
	if j != 0 {
		goto aE
	}
	at = ba
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	au = d + 4
	av = a9
	goto av
aC:
	a8 = -1
	if T <= 0 {
		ax = a8
		goto f
	}
	a9 = a8
	goto aD
aE:
	at = T - 1
	goto aF
aw:
	m.StepsLeft = b - 1
	c4 = Fn7443(m, au, as, U)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aB
	}
	aw = c4
	goto ax
ay:
	if j == 0 {
		ax = aw
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	goto az
aA:
	m.G0 = d + 32
	bc = ax
	goto g
I:
	x = bd
	goto J
K:
	ay = 0
	dm = m.G1
	if dm == 2 {
		goto aG
	}
	f = e
	y = x
	be = ay
	bf = ay
aH:
	dv = m.G1
	if dv == 2 {
		goto aI
	}
	o = ay
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	z = be
	X = bf
aL:
	dF = m.G1
	bg = 0
	if base.B2i32(dF == bg)|base.B2i32(o == bg) != 0 {
		goto aM
	}
	Y = y
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	p = X
aP:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 1) != 0 {
		goto aQ
	}
	g = Y
aR:
	dN = m.G1
	if dN != 0 {
		goto aS
	}
	az = base.B2i32(f != 26)
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	aB = az
aV:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(o == 2) != 0 {
		goto aW
	}
	aC = aB
aX:
	dS = m.G1
	if dS == 0 {
		Z = aC
		goto aY
	}
	aD = aC
h:
	bj = 1
	dT = m.G1
	if dT != 0 {
		goto aZ
	}
	bk = f<<(uint(bj)%32) | bj
a0:
	Z = bk
aY:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(o == 3) != 0 {
		goto a1
	}
a2:
	dW = m.G1
	if dW == 0 {
		goto a3
	}
	aE = Z
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(o == 4) != 0 {
		goto a5
	}
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		q = x
		r = e
		s = k
		t = 4
		goto a
	}
	aF = bl
	goto L
aG:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	du = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = dr
	y = du
	be = ds
	bf = dt
	goto aH
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = D
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = C
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bl = 0
	goto i
aI:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	o = dB
	goto aJ
aK:
	dD = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	dE = Fn9840(m, y)
	a = m.M
	b = m.StepsLeft
	z = dD
	X = dE
	goto aL
aM:
	m.StepsLeft = b - 1
	dG = Fn7939(m, y, X)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		A = y
		B = z
		C = X
		D = 0
		goto b
	}
	Y = dG
	goto aN
aO:
	dJ = *(*int32)(unsafe.Add(a, _consts[52]))
	p = dJ
	goto aP
aQ:
	m.StepsLeft = b - 1
	dL = Fn3424(m, z, Y, p)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dM = m.G1
	if dM == bh {
		A = Y
		B = z
		C = p
		D = bh
		goto b
	}
	g = dL
	goto aR
aS:
	az = z
	goto aT
aU:
	if az != 0 {
		goto a8
	}
	aA = 18720248
a9:
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	aD = aA
	goto h
ba:
	bi = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		aD = bi
		goto h
	}
	aB = bi
	goto aV
a8:
	if f != 6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = g
	aA = 18720244
	goto a9
aW:
	m.StepsLeft = b - 1
	dQ = Fn3269(m, f)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		A = g
		B = aB
		C = p
		D = 2
		goto b
	}
	aC = dQ
	goto aX
aZ:
	bk = aD
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn8558(m, g, 16836610, Z)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		A = g
		B = Z
		C = p
		D = 3
		goto b
	}
	goto a2
a3:
	dX = *(*int32)(unsafe.Add(a, _consts[50]))
	aE = dX
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn7471(m, aE, f, g)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		A = g
		B = aE
		C = p
		D = 4
		goto b
	}
	goto a6
a7:
	bl = g
	goto i
O:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = ed
	goto P
Q:
	aG = bq
	goto R
S:
	bs = 2
	eg = m.G1
	if eg == bs {
		goto bb
	}
	ac = bs
	aI = aG
	aJ = ab
bc:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto bd
	}
	bt = 0
be:
	if base.B2i32(eo == 0)|base.B2i32(bt == 0) != 0 {
		goto bf
	}
	bv = ac
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eI = m.G1
	if eI == 1 {
		q = aG
		r = ab
		s = br
		t = 5
		goto a
	}
	bx = bw
	goto T
bb:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ac = el
	aI = em
	aJ = en
	goto bc
bi:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bu
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bw = 0
	goto j
bd:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bt = ev
	goto be
bf:
	bu = 0
	m.StepsLeft = b - 1
	ew = Fn6086(m, ac, aI, aJ, bu)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bi
	}
	bv = ew
	goto bg
bh:
	bw = bv
	goto j
U:
	m.G0 = c + 48
	m.StepsLeft = b
	return bx
}
func Fn4374(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, a1, a2, a3, a4, i, a5, a6, a7, a8, a9, t, ai, aj, u int32
	var v, ba, bb, bc, bd, be, bf, bg, f, bh, ak, al, F, d, bi, am int32
	var an, bj, bk, bl, bm, bn, bo, bp, e, bq, br, bs, bt, bu, bv, bw int32
	var G, bx, H, by, bz, ao, ap, aq, I, bA, ar, bB, bC, bD, as, bE int32
	var bF, at, bG, bH, bI, bJ, bK, au, bL, bM, bN, bO, bP, av, bQ, J int32
	var bR, aw, bS, K, c, bT, ax, bU, bV, bW, bX, bY, bZ, b0, w, b1 int32
	var b2, b3, b4, b5, b6, b7, x, b8, ay, b9, az, ca, cb, y, cc, aA int32
	var aB, cd, ce, L, cf, aC, cg, ch, ci, N, cj, ck, cl, O, P, cm int32
	var cn, co, cp, cq, aD, cr, cs, ct, cu, cv, aE, cw, cx, aF, aG, Q int32
	var g, j, cy, aH, cz, cA, aI, z, cB, cC, cD, A, cE, cF, cG, B int32
	var cH, R, cI, cJ, cK, cL, cM, k, cN, cO, cP, cQ, cR, S, T, C int32
	var aJ, aK, cS, cT, cU, cV, cW, cX, cY, aL, cZ, c0, U, aM, c1, c2 int32
	var c3, V, W, c4, aN, c5, c6, aO, c7, c8, c9, da, db, dc, dd, l int32
	var de, df, dg, aP, dh, D, di, aQ, dj, dk, X, aR, aS, dl, aT, Y int32
	var aU, dm, aV, Z, dn, do, dp, aa, ab, dq, dr, ds, dt, du, dv, ac int32
	var dw, dx, dy, E, ad, ae, dz, dA, dB, dC, dD, dE, dF, af, dG, aW int32
	var dH, dI, ag, dJ, aX, dK, dL, aY, aZ, dM, dN, dO, dP, dQ, dR, ah int32
	var dS, dT, dU, dV, dW, n, o, p, q, r, dX, dY, dZ, d0, d1, d2 int32
	var s, d3, d4, d5 int32
	h = 0
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	t = l0
	ai = h
	aj = h
	u = h
	v = h
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	f = h
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	F = ai
	d = aj
n:
	bi = m.G1
	am = 0
	if base.B2i32(bi == am)|base.B2i32(f == am) != 0 {
		goto o
	}
	J = t
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	K = J
	c = F
r:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	Q = K
	g = u
	j = v
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	z = Q
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	A = z
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	B = A
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	D = B
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	aT = c
F:
	Y = D
	aU = aT
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	aV = Y
	Z = aU
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
	aa = aV
	ab = Z
K:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	dW = m.G1
	if dW == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = a5
	ai = a9
	aj = a6
	u = a7
	v = a8
	goto j
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = r
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	m.StepsLeft = b
	return 0
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto l
m:
	ak = m.G0
	al = ak - 160
	m.G0 = al
	F = ak
	d = al
	goto n
o:
	an = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	e = t
P:
	bq = m.G1
	if bq == 2 {
		goto Q
	}
	G = an
R:
	bx = m.G1
	if bx != 0 {
		goto S
	}
	H = base.B2i32(e == 0)
T:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto U
	}
	if H != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao&2048 != 0 {
		goto b
	}
	ap = base.B2i32(ao&16415 != 16389)
V:
	if ap != 0 {
		goto W
	}
	aq = 1
X:
	I = 0
	bA = m.G1
	if base.B2i32(bA == I)|base.B2i32(G == I) != 0 {
		goto Y
	}
	ar = I
Z:
	if ar != 0 {
		goto aa
	}
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(G == 1) != 0 {
		goto ad
	}
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		n = t
		o = F
		p = u
		q = v
		r = 0
		goto a
	}
	J = av
	goto p
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto P
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = at
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + au
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = e
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + au
	av = 0
	goto d
Q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	G = bw
	goto R
S:
	H = an
	goto T
U:
	ap = H
	goto V
W:
	aq = by
	goto X
Y:
	ar = aq
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		at = 0
		goto e
	}
	goto ab
ac:
	av = e
	goto d
ad:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		at = as
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = J + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	K = aw
	c = bS
	goto r
s:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ag
	}
	w = c
ah:
	b1 = m.G1
	if b1 == 2 {
		goto ai
	}
	x = ax
aj:
	b8 = m.G1
	if b8 != 0 {
		goto ak
	}
	ay = base.B2i32(w == 0)
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	y = w
an:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(x == aA) != 0 {
		goto ao
	}
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	L = y
ar:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 1) != 0 {
		goto as
	}
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	N = L
av:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(x == 2) != 0 {
		goto aw
	}
ax:
	cl = m.G1
	if cl == 0 {
		goto ay
	}
f:
	aE = 1
	cw = m.G1
	if cw == aE {
		n = K
		o = c
		p = u
		q = v
		r = aE
		goto a
	}
	goto t
ag:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	w = b0
	goto ah
c:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = P
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aD
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aD
	goto f
ai:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	x = b7
	goto aj
ak:
	ay = ax
	goto al
am:
	if ay != 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[20]))
		y = cb
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ca = base.B2i32(az < 0)
	if az < 0 {
		L = ca
		goto ar
	}
	goto f
ao:
	aB = 0
	m.StepsLeft = b - 1
	Fn3993(m, y, 16848498, aB)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		O = y
		P = aB
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cg = m.G1
	if cg == aC {
		O = L
		P = aC
		goto c
	}
	goto at
au:
	ci = *(*int32)(unsafe.Add(a, _consts[20]))
	N = ci
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, N, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		O = N
		P = 2
		goto c
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aG = 2
	Q = aG
	g = aF
	j = base.B2i32(aF == aG)
	goto v
w:
	if j != 0 {
		Y = Q
		aU = c
		goto G
	}
	aH = g + 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cz&32 != 0 {
		goto az
	}
	aI = aH
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 8
	z = d + 152
	goto x
az:
	cA = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cA
	goto aA
y:
	m.StepsLeft = b - 1
	cC = Fn8092(m, 2504, z, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		n = z
		o = c
		p = g
		q = j
		r = 2
		goto a
	}
	A = cC
	goto z
A:
	cF = base.B2i32(A == -1)
	if A == -1 {
		aV = cF
		Z = c
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, _consts[54]))
	B = cG
	goto B
C:
	R = 0
	cI = m.G1
	if cI == 2 {
		goto aB
	}
	S = B
	T = 152
	C = 17967944
	aJ = R
	aK = R
aC:
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	aL = R
aE:
	cZ = m.G1
	if cZ == 0 {
		goto aF
	}
	V = aJ
	W = aK
aG:
	c4 = m.G1
	aN = 0
	if base.B2i32(c4 == aN)|base.B2i32(aL == aN) != 0 {
		goto aH
	}
	aO = C
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		n = B
		o = c
		p = g
		q = j
		r = 3
		goto a
	}
	D = aP
	goto D
aB:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 20
	cM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	S = cN
	T = cO
	C = cP
	aJ = cR
	aK = cQ
	goto aC
aK:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	aP = 0
	goto g
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aL = cY
	goto aE
aF:
	c0 = m.G0
	U = c0 - 16
	m.G0 = U
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aM
	c1 = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+328)))
	V = c3
	W = U
	goto aG
aH:
	m.StepsLeft = b - 1
	c5 = Fn4474(m, V, S, T, C)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aK
	}
	aO = c5
	goto aI
aJ:
	m.G0 = W + 16
	aP = aO
	goto g
E:
	aQ = D + 20
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if dj&1 == 0 {
		goto aL
	}
	X = aQ
aM:
	aR = 144
	base.MemoryCopy(m, X, d+8, aR)
	aS = X + aR
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dl)
	aT = aS
	goto F
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	X = dk
	goto aM
H:
	m.G0 = d + 160
	m.StepsLeft = b
	return Y
J:
	do = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	dp = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = dp
	ab = do
	goto K
L:
	dr = m.G1
	if dr == 2 {
		goto aN
	}
	E = 16798666
	ad = aa
	ae = ab
aO:
	dz = m.G1
	if dz == 2 {
		goto aP
	}
	af = 0
aQ:
	dG = m.G1
	aW = 0
	if base.B2i32(dG == aW)|base.B2i32(af == aW) != 0 {
		goto aR
	}
	ag = E
aS:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(af == 1) != 0 {
		goto aT
	}
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
aW:
	dV = m.G1
	if dV == 1 {
		n = aa
		o = ab
		p = g
		q = j
		r = 4
		goto a
	}
	goto M
aN:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	E = dw
	ad = dx
	ae = dy
	goto aO
h:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aZ
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto aW
aP:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	af = dF
	goto aQ
aR:
	m.StepsLeft = b - 1
	dH = Fn4099(m, E, ad, ae)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aY = E
		aZ = 0
		goto h
	}
	ag = dH
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4122(m, ag)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dK = m.G1
	if dK == aX {
		aY = ag
		aZ = aX
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, d, l, X, Y, aR int32
	var aS, aT, aU, aV, aW, aX, e, aY, aZ, Z, n, q, a0, aa, a1, ab int32
	var a2, z, a3, a4, ac, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, be int32
	var bf, bg, bh, bi, A, bj, B, bk, bl, ad, ae, af, C, bm, ag, bn int32
	var bo, bp, ah, bq, br, ai, bs, bt, bu, bv, bw, aj, bx, by, bz, bA int32
	var bB, ak, al, bC, D, bD, bE, c, bF, am, bG, bH, bI, bJ, bK, bL int32
	var bM, r, bN, bO, bP, bQ, bR, bS, bT, s, bU, an, bV, ao, bW, bX int32
	var t, bY, ap, aq, bZ, b0, E, b1, ar, b2, b3, b4, F, b5, b6, b7 int32
	var G, H, b8, b9, ca, cb, cc, as, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, at, au, cm, cn, co, av, cp, aw, I, cq, cr, cs, ct, cu, cv int32
	var J, cw, cx, cy, u, K, L, cz, cA, cB, cC, cD, cE, cF, cG, ax int32
	var ay, cH, cI, az, cJ, cK, cL, cM, cN, cO, cP, N, cQ, cR, cS, aA int32
	var cT, v, cU, cV, aB, cW, cX, w, cY, cZ, c0, aC, c1, c2, c3, O int32
	var P, c4, c5, c6, c7, c8, c9, Q, da, db, dc, x, R, S, dd, de int32
	var df, dg, dh, di, dj, T, dk, aD, dl, dm, U, dn, aE, do, dp, aF int32
	var aG, dq, dr, ds, dt, du, dv, V, dw, dx, dy, dz, dA, h, i, j int32
	var dB, dC, dD, dE, dF, dG, p, dH, dI, dJ int32
	var dK, W, dL, aH, g, k int64
	y = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	d = l0
	l = l1
	X = y
	Y = y
	W = 0
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	e = y
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	n = X
	q = Y
n:
	a0 = m.G1
	if a0|q == 0 {
		goto o
	}
	a1 = m.G1
	ab = 0
	if base.B2i32(a1 == ab)|base.B2i32(e == ab) != 0 {
		goto p
	}
	aH = W
q:
	z = l
	g = aH
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
t:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	D = z
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	c = D
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto A
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	at = base.B2i32(cl&2 == 0)
B:
	if at != 0 {
		goto C
	}
	au = 1
D:
	if au != 0 {
		goto E
	}
	aB = d
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	w = aB
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	aC = w
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	O = aC
	P = c
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dK = *(*int64)(unsafe.Add(a, uint32(o)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aN
	l = aQ
	X = aO
	Y = aP
	W = dK
	goto j
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = j
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = k
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	e = aX
	goto l
m:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	n = Z
	q = base.B2i32(l&1 == 0)
	goto n
o:
	aa = l >> 1
	z = aa
	g = base.I64_extend_i32_s(aa)
	goto r
p:
	m.StepsLeft = b - 1
	dL = Fn5928(m, l)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = d
		i = l
		k = W
		j = 0
		goto a
	}
	aH = dL
	goto q
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = g
	goto t
u:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto R
	}
	f = d
S:
	bc = m.G1
	if bc == 2 {
		goto T
	}
	A = ac
U:
	bj = m.G1
	if bj != 0 {
		goto V
	}
	B = base.B2i32(f == 0)
W:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto X
	}
	if B != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if ad&2048 != 0 {
		goto b
	}
	ae = base.B2i32(ad&16415 != 16389)
Y:
	if ae != 0 {
		goto Z
	}
	af = 1
aa:
	C = 0
	bm = m.G1
	if base.B2i32(bm == C)|base.B2i32(A == C) != 0 {
		goto ab
	}
	ag = C
ac:
	if ag != 0 {
		goto ad
	}
ae:
	bo = m.G1
	if bo == 0 {
		goto af
	}
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(A == 1) != 0 {
		goto ag
	}
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bC = m.G1
	if bC == al {
		h = d
		i = z
		k = g
		j = al
		goto a
	}
	D = ak
	goto v
R:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto S
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + aj
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = f
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + aj
	ak = 0
	goto d
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	A = bi
	goto U
V:
	B = ac
	goto W
X:
	ae = B
	goto Y
Z:
	af = bk
	goto aa
ab:
	ag = af
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn7564(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ai = 0
		goto e
	}
	goto ae
af:
	ak = f
	goto d
ag:
	m.StepsLeft = b - 1
	Fn4103(m, f)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = ah
		goto e
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bE = *(*int32)(unsafe.Add(a, uint32(D+12)))
	c = bE
	goto x
y:
	am = 0
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	r = c
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	s = am
am:
	bU = m.G1
	if bU != 0 {
		goto an
	}
	an = base.B2i32(r == 0)
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	t = r
aq:
	bY = m.G1
	ap = 0
	if base.B2i32(bY == ap)|base.B2i32(s == ap) != 0 {
		goto ar
	}
as:
	b0 = m.G1
	if b0 == 0 {
		goto at
	}
	E = t
au:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(s == 1) != 0 {
		goto av
	}
aw:
	b3 = m.G1
	if b3 == 0 {
		goto ax
	}
	F = E
ay:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 2) != 0 {
		goto az
	}
aA:
	b7 = m.G1
	if b7 == 0 {
		goto aB
	}
f:
	ci = m.G1
	if ci == 1 {
		h = d
		i = c
		k = g
		j = 2
		goto a
	}
	goto z
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = bM
	goto ak
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = H
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + as
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = G
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + as
	goto f
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	s = bT
	goto am
an:
	an = am
	goto ao
ap:
	if an != 0 {
		bX = *(*int32)(unsafe.Add(a, _consts[20]))
		t = bX
		goto aq
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bW = base.B2i32(ao < 0)
	if ao < 0 {
		E = bW
		goto au
	}
	goto f
ar:
	aq = 0
	m.StepsLeft = b - 1
	Fn3993(m, t, 16848498, aq)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		G = t
		H = aq
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b2 = m.G1
	if b2 == ar {
		G = E
		H = ar
		goto c
	}
	goto aw
ax:
	b4 = *(*int32)(unsafe.Add(a, _consts[20]))
	F = b4
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3993(m, F, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		G = F
		H = 2
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	at = q
	goto B
C:
	au = cj
	goto D
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto aC
	}
	av = d
aD:
	cp = m.G1
	if cp == 0 {
		goto aE
	}
	I = av
aF:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto aG
	}
	v = I
aH:
	cU = m.G1
	if cU == 0 {
		goto aI
	}
	aB = v
	goto F
aC:
	m.StepsLeft = b - 1
	cn = Fn5031(m, d, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		h = d
		i = c
		k = g
		j = 3
		goto a
	}
	av = cn
	goto aD
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	I = aw
	goto aF
aG:
	cr = m.G1
	if cr == 2 {
		goto aJ
	}
	u = c
	K = 2514
	L = n
aK:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aL
	}
	ax = 0
aM:
	if base.B2i32(cz == 0)|base.B2i32(ax == 0) != 0 {
		goto aN
	}
	az = u
aO:
	cJ = m.G1
	if cJ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cT = m.G1
	if cT == 1 {
		h = I
		i = c
		k = g
		j = 4
		goto a
	}
	v = aA
	goto aH
aJ:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	u = cw
	K = cx
	L = cy
	goto aK
aQ:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ay
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aA = 0
	goto g
aL:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ax = cG
	goto aM
aN:
	ay = 0
	m.StepsLeft = b - 1
	cH = Fn8102(m, u, K, L, ay)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aQ
	}
	az = cH
	goto aO
aP:
	aA = az
	goto g
aI:
	cV = base.B2i32(v < 0)
	if v < 0 {
		aC = cV
		goto L
	}
	m.G0 = n + 16
	m.StepsLeft = b
	return 1
G:
	cX = *(*int32)(unsafe.Add(a, _consts[20]))
	w = cX
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = w
		i = c
		k = g
		j = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	O = c3
	P = c2
	goto N
O:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	x = 16871261
	R = O
	S = P
aS:
	dd = m.G1
	if dd == 2 {
		goto aT
	}
	T = 0
aU:
	dk = m.G1
	aD = 0
	if base.B2i32(dk == aD)|base.B2i32(T == aD) != 0 {
		goto aV
	}
	U = x
aW:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(T == 1) != 0 {
		goto aX
	}
aY:
	dp = m.G1
	if dp == 0 {
		goto aZ
	}
a0:
	dz = m.G1
	if dz == 1 {
		h = O
		i = P
		k = g
		j = 6
		goto a
	}
	goto P
aR:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	db = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	x = da
	R = db
	S = dc
	goto aS
h:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aG
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	goto a0
aT:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	T = dj
	goto aU
aV:
	m.StepsLeft = b - 1
	dl = Fn4099(m, x, R, S)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aF = x
		aG = 0
		goto h
	}
	U = dl
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4122(m, U)
	a = m.M
	b = m.StepsLeft
	aE = 1
	do = m.G1
	if do == aE {
		aF = U
		aG = aE
		goto h
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, ai, aj, ak, al, k, am, an, ao, ap, aq, d, c, e, R int32
	var f, ar, as, at, au, av, aw, ax, i, ay, az, l, S, aA, T, aB int32
	var aC, n, aD, aE, U, V, J, g, h, aF, A, K, L, aG, W, aH int32
	var aI, o, aJ, X, aK, p, aL, Y, Z, B, N, C, D, aM, E, O int32
	var P, aN, aO, aP, aa, aQ, Q, aR, ab, ac, ad, ae, af, ag, aS, j int32
	var q, r, s, aT, aU, aV, F, G, H, I, aW, aX, aY, t, u, v int32
	var w, x, aZ, a0, a1, a2, a3, a4, y, a5, a6, a7 int32
	z = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	d = l0
	c = l1
	e = z
	R = z
	f = z
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	i = z
g:
	ay = m.G1
	az = m.G1
	if az != 0 {
		goto h
	}
	l = base.B2i32(d == c)
i:
	if l != 0 {
		goto j
	}
	S = 1
k:
	if S != 0 {
		goto l
	}
	ad = c
	ae = e
	af = l
	ag = f
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	j = ad
	q = ae
	r = af
	s = ag
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 3) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	F = j
	G = q
	H = r
	I = s
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 4) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = am
	c = aq
	e = an
	R = ao
	f = ap
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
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
	i = ax
	goto g
h:
	l = R
	goto i
j:
	S = ay
	goto k
l:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(i == T) != 0 {
		goto u
	}
	n = l
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	J = e
	g = n
	h = f
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	L = J
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	o = L
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	B = c
	N = o
	C = g
	D = h
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	P = N
H:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	aa = P
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	ac = aa
N:
	ad = B
	ae = ac
	af = C
	ag = D
	goto m
u:
	m.StepsLeft = b - 1
	aB = Fn6070(m, d, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		t = c
		u = e
		v = l
		w = f
		x = 0
		goto a
	}
	n = aB
	goto v
w:
	if c == 0 {
		j = c
		q = e
		r = n
		s = f
		goto b
	}
	if c&3 != 0 {
		j = c
		q = e
		r = n
		s = f
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 12 {
		j = c
		q = e
		r = n
		s = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	J = V
	g = V
	h = U
	goto x
y:
	A = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17967944 {
		o = A
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if K != 0 {
		A = K
		goto O
	}
	L = K
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	W = 1
	aH = m.G1
	if aH == W {
		t = c
		u = L
		v = g
		w = h
		x = W
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	X = c + 20
	if h&1 == 0 {
		goto P
	}
	p = X
Q:
	if d == 0 {
		F = p
		G = o
		H = g
		I = h
		goto c
	}
	if d&3 != 0 {
		F = p
		G = o
		H = g
		I = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 != 12 {
		F = p
		G = o
		H = g
		I = h
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Z = Y & -2
	B = p
	N = Z
	C = Z
	D = Y
	goto F
P:
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	p = aK
	goto Q
G:
	E = N
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17967944 {
		aa = E
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if O != 0 {
		E = O
		goto R
	}
	P = O
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, C, 17967944)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = B
		u = P
		v = C
		w = D
		x = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Q = d + 20
	if D&1 != 0 {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	ab = aR
T:
	base.MemoryCopy(m, ab, B, int32(152))
	ac = Q
	goto N
S:
	ab = Q
	goto T
n:
	m.StepsLeft = b
	return d
o:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16798736)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		t = j
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16798736)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		t = F
		u = G
		v = H
		w = I
		x = 4
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4525(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, f, z, A, ac, ad, ae int32
	var af, ag, ah, ai, B, aj, ak, C, l, b, al, n, D, o, E, F int32
	var am, d, G, an, g, p, ao, ap, H, aq, ar, as, at, I, au, J int32
	var av, q, K, L, aw, N, O, ax, r, ay, P, Q, az, aA, aB, aC int32
	var aD, h, aE, aF, aG, aH, s, t, u, R, aI, aJ, aK, aL, aM, aN int32
	var aO, S, aP, aQ, e, v, w, aR, T, x, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, y int32
	var bc, bd, be int32
	_ = aS
	j = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = l0
	z = j
	A = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	B = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	l = z
	b = A
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	r = l
k:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(B == P) != 0 {
		goto l
	}
a:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = Z
	z = ab
	A = aa
	goto e
o:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = c
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = ai
	goto g
h:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	l = base.B2i32(f == 0)
	b = C
	goto i
j:
	if l != 0 {
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == n {
		goto p
	}
	d = D
q:
	G = d + 156
	if d != 0 {
		goto r
	}
s:
	g = d
	p = G
b:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ao == 1 {
		goto t
	}
u:
	if g == 0 {
		goto v
	}
	I = g + 328
w:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	J = au
x:
	q = p
	K = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if L != 0 {
		goto z
	}
	N = 0
A:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(O)
	ax = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ax)
	r = b + 4
	goto k
B:
	av = *(*int32)(unsafe.Add(a, uint32(d+328)))
	q = G
	K = av
	goto y
p:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	E = 156
	if o == 0 {
		g = n
		p = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if F == 0 {
		g = n
		p = E
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(F+12)))
	d = am
	goto q
r:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == 0 {
		goto B
	}
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	H = ap + 616
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if aq != 0 {
		I = H
		goto w
	}
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	J = at
	goto x
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	N = aw
	goto A
l:
	Q = 0
	az = m.G1
	if az == 2 {
		goto C
	}
	s = f
	t = 2534
	u = r
	R = Q
D:
	aI = m.G1
	if aI == 2 {
		goto E
	}
	S = Q
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	v = t
	w = R
H:
	aR = m.G1
	T = 0
	if base.B2i32(aR == T)|base.B2i32(S == T) != 0 {
		goto I
	}
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto o
	}
	goto a
C:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = aE
	t = aF
	u = aG
	R = aH
	goto D
L:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = x
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	goto c
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto F
G:
	aQ = m.G0
	e = aQ - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	v = e + 8
	w = e
	goto H
I:
	x = 0
	m.StepsLeft = c - 1
	aS = Fn7479(m, s, 4158, x, v, x)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto L
	}
	goto J
K:
	m.G0 = w + 16
	goto c
m:
	m.G0 = b + 16
	goto n
}
func Fn4554(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, at, au, b int32
	var F, G, H, I, J, K, L, av, aw, ax, ay, az, aA, aB, N, aC int32
	var O, P, aD, Q, u, v, w, x, aE, R, S, T, y, z, U, V int32
	var A, p, aF, aG, W, aH, j, l, aI, X, aJ, B, aK, Y, q, r int32
	var aL, Z, aM, aN, k, aO, aP, d, aQ, n, o, aa, ab, aR, C, aS int32
	var D, aT, ac, ad, e, f, aU, E, ae, af, ag, aV, ah, s, aW, aX int32
	var aY, aZ, a0, a1, a2, i, a3, a4, a5 int32
	var t int64
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	b = l0
	F = g
	G = g
	H = g
	I = g
	J = g
	K = g
	L = g
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	N = g
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	u = F
	v = G
	w = H
	x = K
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	S = w
	T = I
	y = J
	z = L
j:
	U = u
	V = v
	A = S
	p = T
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = m.G1
	if aF == 0 {
		goto l
	}
	j = U
	l = V
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	q = j
	r = l
o:
	aL = m.G1
	Z = 0
	if base.B2i32(aL == Z)|base.B2i32(N == Z) != 0 {
		goto p
	}
	k = q
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	ac = k
	ad = r
s:
	e = ac
	f = ad
a:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	ag = e
u:
	aV = m.G1
	if aV != 0 {
		goto v
	}
	ah = 0
w:
	s = ah
b:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 32
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = *(*int32)(unsafe.Add(a, uint32(h)+24))
	at = *(*int32)(unsafe.Add(a, uint32(h)+28))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = an
	F = au
	G = ao
	H = ap
	I = aq
	J = as
	K = ar
	L = at
	goto d
y:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
	m.StepsLeft = c
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	N = aB
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = O + 584
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	u = Q
	v = base.B2i32(aD == Q)
	w = O
	x = P
	goto h
i:
	if v != 0 {
		s = u
		goto b
	}
	R = 0
	S = R
	T = R
	y = b & 3
	z = w + 580
	goto j
l:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	W = *(*int32)(unsafe.Add(a, uint32(p+aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(W+536)))
	j = W
	l = base.B2i32(uint32(b) < uint32(aH))
	goto m
n:
	if l != 0 {
		e = j
		f = l
		goto a
	}
	if y != 0 {
		e = j
		f = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+540)))
	aJ = base.B2i32(uint32(X) < uint32(b))
	if uint32(X) < uint32(b) {
		e = j
		f = aJ
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+524)))
	if B != 0 {
		goto z
	}
	Y = 0
A:
	q = Y
	r = B + 8
	goto o
z:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = aK
	goto A
p:
	m.StepsLeft = c - 1
	aM = Fn9821(m, b, r, q, 4, 2528)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto y
	}
	k = aM
	goto q
r:
	aP = base.B2i32(k == 0)
	if k == 0 {
		e = k
		f = aP
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = base.B2i32(d == 0)
	if d == 0 {
		e = d
		f = aQ
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+18))))
	if n == 0 {
		e = d
		f = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(b) < uint32(o) {
		e = d
		f = n
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+16))))
	ab = base.B2i32(uint32(o+aa*n) <= uint32(b))
	if uint32(o+aa*n) <= uint32(b) {
		e = d
		f = ab
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(d+8)))
	aR = base.B2i32(uint64(t) <= uint64(t*base.I64_extend_i32_u(b-o)&281474976710655))
	if uint64(t) <= uint64(t*base.I64_extend_i32_u(b-o)&281474976710655) {
		e = aR
		f = ab
		goto a
	}
	C = 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aS & 31
	if 30 < uint32(D) {
		s = C
		goto b
	}
	aT = base.B2i32(int32(1)<<(uint(D)%32)&1610612737 == 0)
	if int32(1)<<(uint(D)%32)&1610612737 == 0 {
		s = C
		goto b
	}
	ac = C
	ad = aT
	goto s
t:
	E = A + 1
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = base.B2i32(uint32(E) < uint32(ae))
	if uint32(E) < uint32(ae) {
		U = af
		V = f
		A = E
		p = p + 12
		goto k
	}
	ag = af
	goto u
v:
	ah = ag
	goto w
x:
	m.StepsLeft = c
	return s
}
func Fn4834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, a1, a2, a3, a4, a5, K, a6, a7, a8, o, ad, L, a9, ba, bb int32
	var bc, bd, be, bf, f, bg, bh, ae, N, af, bi, bj, u, bk, bl, O int32
	var ag, bm, ah, bn, bo, v, ai, aj, bp, ak, w, P, bq, al, x, br int32
	var bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, y, Q, R, S, T int32
	var am, bC, bD, bE, bF, bG, bH, bI, an, bJ, bK, U, bL, ao, bM, bN int32
	var ap, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aq, bY, V, bZ int32
	var c, ar, as, b0, b1, at, b2, z, au, A, B, b3, C, b4, b5, b6 int32
	var b7, b8, i, b9, ca, cb, cc, cd, ce, j, D, E, av, aw, ax, cf int32
	var cg, ch, ci, cj, ck, cl, W, cm, cn, F, ay, az, co, cp, cq, G int32
	var p, X, cr, aA, aB, cs, ct, e, cu, cv, aC, k, Y, H, Z, cw int32
	var aD, aE, aF, aG, cx, aH, aI, aJ, aK, aL, cy, aM, cz, cA, aN, aO int32
	var aP, aQ, aR, cB, cC, cD, cE, cF, cG, l, cH, cI, cJ, aS, aT, cK int32
	var d, cL, cM, aU, aV, cN, aW, aX, aa, cO, cP, cQ, n, cR, aY, cS int32
	var aZ, I, cT, a0, cU, cV, cW, cX, ab, cY, cZ, c0, q, r, s, t int32
	var c1, c2, c3, c4, c5, c6, ac, c7, c8, c9 int32
	J = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	o = l0
	ad = J
	L = J
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	f = J
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	u = ad
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	w = u
	P = L
o:
	bq = m.G1
	al = 0
	if base.B2i32(bq == al)|base.B2i32(f == al) != 0 {
		goto p
	}
	V = o
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	c = V
	ar = w
	as = P
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	A = ar
	B = as
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	d = A
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aa = B
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	n = aa
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	I = c
C:
	cT = m.G1
	if I != 0 {
		goto D
	}
	a0 = 1
E:
	if a0 == 0 {
		goto b
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ab = I
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = a6
	ad = a8
	L = a7
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = s
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto k
l:
	bh = m.G0
	ae = 16
	N = bh - ae
	m.G0 = N
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn8588(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	u = base.B2i32(bj != 0)
	goto m
n:
	if u != 0 {
		c = o
		ar = u
		as = L
		goto s
	}
	bl = m.G0
	O = bl - 16
	m.G0 = O
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn8605(m, bm)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto L
	}
	v = 0
M:
	m.G0 = O + 16
	ai = 0
	aj = base.B2i32(v&1 == ai)
	if aj == ai {
		goto N
	}
	m.StepsLeft = b - 1
	bp = Fn7945(m, v)
	a = m.M
	b = m.StepsLeft
	ak = bp
O:
	w = ak
	P = aj
	goto o
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	v = bo
	goto M
N:
	ak = v<<8 | 14
	goto O
p:
	x = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	y = o
	Q = w
	R = x
	S = x
	T = 2622
	am = x
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	an = x
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	U = am
U:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto V
	}
	ap = y
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		q = o
		r = w
		s = P
		t = 0
		goto a
	}
	V = aq
	goto q
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = bw
	Q = bx
	R = by
	S = bz
	T = bA
	am = bB
	goto Q
Y:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aq = 0
	goto d
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto S
T:
	m.StepsLeft = b - 1
	bK = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn3843(m, y, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto Y
	}
	ap = bM
	goto W
X:
	aq = ap
	goto d
r:
	m.StepsLeft = b
	return V
t:
	b1 = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&32768 == 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	z = b2
aa:
	if 4 < uint32(z) {
		goto e
	}
	if uint32(z) <= 2 {
		goto e
	}
	au = z<<3 + 20
ab:
	A = au
	B = b1
	goto u
e:
	au = 40
	goto ab
Z:
	z = int32(uint32(at)>>16) & 15
	goto aa
v:
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	j = B
	D = 8
	E = A
	av = C
	aw = C
	ax = C
ad:
	cf = m.G1
	if cf == 2 {
		goto ae
	}
	W = C
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	G = av
	p = aw
	X = ax
ah:
	cr = m.G1
	aA = 0
	if base.B2i32(cr == aA)|base.B2i32(W == aA) != 0 {
		goto ai
	}
	e = E
aj:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if e&3 != 0 {
		Y = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&31 != 26 {
		Y = k
		goto c
	}
	if k&127002 == 53274 {
		Y = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k & -131078
	aE = k
	aF = aC
	aG = p
al:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aH = aE
	aI = aF
	aJ = aG
	aK = base.B2i32(cx&64 == 0)
am:
	if aK != 0 {
		goto an
	}
	aL = 1
ao:
	if aL != 0 {
		goto ap
	}
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cK = m.G1
	if cK == aT {
		q = c
		r = A
		s = B
		t = aT
		goto a
	}
	d = aS
	goto w
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	D = ce
	E = ca
	av = cb
	aw = cc
	ax = cd
	goto ad
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aR
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aS = 0
	goto f
ae:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	W = cl
	goto af
ag:
	cn = m.G0
	F = cn - 16
	m.G0 = F
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ay
	az = 12
	co = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+az)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	G = F
	p = cq
	X = F + az
	goto ah
ai:
	aB = 1
	m.StepsLeft = b - 1
	cs = Fn4460(m, p, j, D, aB, E, X)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == aB {
		aN = j
		aO = D
		aP = E
		aQ = p
		aR = 0
		goto g
	}
	e = cs
	goto aj
ak:
	aH = j
	aI = D
	aJ = p
	aK = j
	goto am
c:
	H = int32(uint32(aC-12) >> 2)
	Z = 127
	cw = base.B2i32(uint32(H) < uint32(Z))
	if uint32(H) < uint32(Z) {
		goto as
	}
	aD = Z
at:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aD<<19 | 1610612736
	aE = Y
	aF = H
	aG = cw
	goto al
as:
	aD = H
	goto at
an:
	aL = cu
	goto ao
ap:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 1) != 0 {
		goto au
	}
av:
	goto aq
au:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cz = m.G1
	if cz == aM {
		aN = aH
		aO = aI
		aP = e
		aQ = aJ
		aR = aM
		goto g
	}
	goto av
ar:
	m.G0 = G + 16
	aS = e
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = 0
	aV = base.B2i32(cM&128 == aU)
	if aV == aU {
		goto aw
	}
	aX = aV
ax:
	aa = aX
	goto y
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cN | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = aW
	goto ax
z:
	m.StepsLeft = b - 1
	cP = Fn4746(m, d, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		q = c
		r = d
		s = aa
		t = 2
		goto a
	}
	n = cP
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&32768 == 0 {
		goto ay
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aZ = cS
az:
	I = base.B2i32(aZ == 0)
	goto C
ay:
	aZ = int32(uint32(aY)>>16) & 15
	goto az
D:
	a0 = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn4734(m, n, 2756, n)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = I
		r = d
		s = n
		t = 3
		goto a
	}
	goto G
H:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX&-33521664 != 32768 {
		goto b
	}
	ab = d + 16
	goto I
J:
	m.StepsLeft = b - 1
	Fn7491(m, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = ab
		r = d
		s = n
		t = 4
		goto a
	}
	goto b
K:
	m.StepsLeft = b
	return n
}
func Fn4836(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, a1, a2, a3, a4, a5, K, a6, a7, a8, o, ad, L, a9, ba, bb int32
	var bc, bd, be, bf, f, bg, bh, ae, N, af, bi, bj, u, bk, bl, O int32
	var ag, bm, ah, bn, bo, v, ai, aj, bp, ak, w, P, bq, al, x, br int32
	var bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, y, Q, R, S, T int32
	var am, bC, bD, bE, bF, bG, bH, bI, an, bJ, bK, U, bL, ao, bM, bN int32
	var ap, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aq, bY, V, bZ int32
	var c, ar, as, b0, b1, at, b2, z, au, A, B, b3, C, b4, b5, b6 int32
	var b7, b8, i, b9, ca, cb, cc, cd, ce, j, D, E, av, aw, ax, cf int32
	var cg, ch, ci, cj, ck, cl, W, cm, cn, F, ay, az, co, cp, cq, G int32
	var p, X, cr, aA, aB, cs, ct, e, cu, cv, aC, k, Y, H, Z, cw int32
	var aD, aE, aF, aG, cx, aH, aI, aJ, aK, aL, cy, aM, cz, cA, aN, aO int32
	var aP, aQ, aR, cB, cC, cD, cE, cF, cG, l, cH, cI, cJ, aS, aT, cK int32
	var d, cL, cM, aU, aV, cN, aW, aX, aa, cO, cP, cQ, n, cR, aY, cS int32
	var aZ, I, cT, a0, cU, cV, cW, cX, ab, cY, cZ, c0, q, r, s, t int32
	var c1, c2, c3, c4, c5, c6, ac, c7, c8, c9 int32
	J = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	o = l0
	ad = J
	L = J
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	f = J
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	u = ad
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	w = u
	P = L
o:
	bq = m.G1
	al = 0
	if base.B2i32(bq == al)|base.B2i32(f == al) != 0 {
		goto p
	}
	V = o
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	c = V
	ar = w
	as = P
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	A = ar
	B = as
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	d = A
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aa = B
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	n = aa
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	I = c
C:
	cT = m.G1
	if I != 0 {
		goto D
	}
	a0 = 1
E:
	if a0 == 0 {
		goto b
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ab = I
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = a6
	ad = a8
	L = a7
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = s
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto k
l:
	bh = m.G0
	ae = 16
	N = bh - ae
	m.G0 = N
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn8588(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	u = base.B2i32(bj != 0)
	goto m
n:
	if u != 0 {
		c = o
		ar = u
		as = L
		goto s
	}
	bl = m.G0
	O = bl - 16
	m.G0 = O
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn8605(m, bm)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto L
	}
	v = 0
M:
	m.G0 = O + 16
	ai = 0
	aj = base.B2i32(v&1 == ai)
	if aj == ai {
		goto N
	}
	m.StepsLeft = b - 1
	bp = Fn7945(m, v)
	a = m.M
	b = m.StepsLeft
	ak = bp
O:
	w = ak
	P = aj
	goto o
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	v = bo
	goto M
N:
	ak = v<<8 | 14
	goto O
p:
	x = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	y = o
	Q = w
	R = x
	S = x
	T = 2622
	am = x
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	an = x
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	U = am
U:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto V
	}
	ap = y
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		q = o
		r = w
		s = P
		t = 0
		goto a
	}
	V = aq
	goto q
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = bw
	Q = bx
	R = by
	S = bz
	T = bA
	am = bB
	goto Q
Y:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aq = 0
	goto d
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto S
T:
	m.StepsLeft = b - 1
	bK = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn3843(m, y, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto Y
	}
	ap = bM
	goto W
X:
	aq = ap
	goto d
r:
	m.StepsLeft = b
	return V
t:
	b1 = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&32768 == 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	z = b2
aa:
	if 4 < uint32(z) {
		goto e
	}
	if uint32(z) <= 2 {
		goto e
	}
	au = z<<3 + 20
ab:
	A = au
	B = b1
	goto u
e:
	au = 40
	goto ab
Z:
	z = int32(uint32(at)>>16) & 15
	goto aa
v:
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	j = B
	D = 8
	E = A
	av = C
	aw = C
	ax = C
ad:
	cf = m.G1
	if cf == 2 {
		goto ae
	}
	W = C
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	G = av
	p = aw
	X = ax
ah:
	cr = m.G1
	aA = 0
	if base.B2i32(cr == aA)|base.B2i32(W == aA) != 0 {
		goto ai
	}
	e = E
aj:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if e&3 != 0 {
		Y = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&31 != 26 {
		Y = k
		goto c
	}
	if k&127002 == 53274 {
		Y = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k & -131078
	aE = k
	aF = aC
	aG = p
al:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aH = aE
	aI = aF
	aJ = aG
	aK = base.B2i32(cx&64 == 0)
am:
	if aK != 0 {
		goto an
	}
	aL = 1
ao:
	if aL != 0 {
		goto ap
	}
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cK = m.G1
	if cK == aT {
		q = c
		r = A
		s = B
		t = aT
		goto a
	}
	d = aS
	goto w
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	D = ce
	E = ca
	av = cb
	aw = cc
	ax = cd
	goto ad
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aR
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aS = 0
	goto f
ae:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	W = cl
	goto af
ag:
	cn = m.G0
	F = cn - 16
	m.G0 = F
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ay
	az = 12
	co = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+az)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	G = F
	p = cq
	X = F + az
	goto ah
ai:
	aB = 1
	m.StepsLeft = b - 1
	cs = Fn4460(m, p, j, D, aB, E, X)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == aB {
		aN = j
		aO = D
		aP = E
		aQ = p
		aR = 0
		goto g
	}
	e = cs
	goto aj
ak:
	aH = j
	aI = D
	aJ = p
	aK = j
	goto am
c:
	H = int32(uint32(aC-12) >> 2)
	Z = 127
	cw = base.B2i32(uint32(H) < uint32(Z))
	if uint32(H) < uint32(Z) {
		goto as
	}
	aD = Z
at:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aD<<19 | 1610612736
	aE = Y
	aF = H
	aG = cw
	goto al
as:
	aD = H
	goto at
an:
	aL = cu
	goto ao
ap:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 1) != 0 {
		goto au
	}
av:
	goto aq
au:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cz = m.G1
	if cz == aM {
		aN = aH
		aO = aI
		aP = e
		aQ = aJ
		aR = aM
		goto g
	}
	goto av
ar:
	m.G0 = G + 16
	aS = e
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = 0
	aV = base.B2i32(cM&128 == aU)
	if aV == aU {
		goto aw
	}
	aX = aV
ax:
	aa = aX
	goto y
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cN | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = aW
	goto ax
z:
	m.StepsLeft = b - 1
	cP = Fn4746(m, d, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		q = c
		r = d
		s = aa
		t = 2
		goto a
	}
	n = cP
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&32768 == 0 {
		goto ay
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aZ = cS
az:
	I = base.B2i32(aZ == 0)
	goto C
ay:
	aZ = int32(uint32(aY)>>16) & 15
	goto az
D:
	a0 = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn4734(m, n, 2623, n)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = I
		r = d
		s = n
		t = 3
		goto a
	}
	goto G
H:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX&-33521664 != 32768 {
		goto b
	}
	ab = d + 16
	goto I
J:
	m.StepsLeft = b - 1
	Fn7491(m, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = ab
		r = d
		s = n
		t = 4
		goto a
	}
	goto b
K:
	m.StepsLeft = b
	return n
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aX, aY, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, a8, h, q int32
	var d, Z, aa, ab, ac, a9, ba, bb, bc, bd, be, bf, r, bg, bh, ad int32
	var bi, ae, bj, i, bk, af, ag, ah, ai, x, y, j, s, bl, aj, z int32
	var bm, bn, bo, bp, bq, k, br, bs, bt, bu, bv, bw, l, A, B, ak int32
	var al, am, bx, by, bz, bA, bB, bC, bD, Q, bE, bF, C, an, ao, bG int32
	var bH, bI, D, t, R, bJ, ap, aq, bK, bL, e, bM, bN, ar, n, S int32
	var E, T, bO, as, at, au, av, bP, aw, ax, ay, az, aA, bQ, aB, bR int32
	var bS, aC, aD, aE, aF, aG, bT, bU, bV, bW, bX, bY, o, bZ, b0, b1 int32
	var aH, b2, c, b3, b4, aI, aJ, b5, aK, aL, U, b6, b7, aM, b8, u int32
	var b9, ca, F, aN, G, v, aO, aP, cb, cc, H, w, cd, ce, cf, V int32
	var cg, aQ, W, aR, aS, aT, aU, aV, aW, ch, ci, X, cj, Y, ck, cl int32
	var cm, I, J, K, L, N, O, P, cn, co, cp, cq, cr, cs, g, ct int32
	var cu, cv int32
	p = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	h = l0
	q = l1
	d = l2
	Z = p
	aa = p
	ab = p
	ac = p
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	r = p
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	x = Z
	y = aa
	j = ab
	s = ac
l:
	bl = m.G1
	aj = 0
	if base.B2i32(bl == aj)|base.B2i32(r == aj) != 0 {
		goto m
	}
	c = x
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	U = y
p:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	u = d
r:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto s
	}
	F = base.B2i32(h <= 0)
t:
	if F != 0 {
		goto u
	}
	aN = 1
v:
	if aN != 0 {
		goto w
	}
	aT = h
	aU = q
	aV = F
	aW = s
x:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	X = aT
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	Y = X
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(r == 3) != 0 {
		goto C
	}
c:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = a2
	q = a8
	d = a3
	Z = a4
	aa = a5
	ab = a6
	ac = a7
	goto h
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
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
	r = bf
	goto j
k:
	bh = m.G0
	ad = bh - 16
	m.G0 = ad
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&32768 == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	i = bj
F:
	bk = base.B2i32(4 < uint32(i))
	if 4 < uint32(i) {
		ag = bk
		goto d
	}
	af = base.B2i32(uint32(i) <= 2)
	if uint32(i) <= 2 {
		ag = af
		goto d
	}
	ah = af
	ai = i<<3 + 20
G:
	x = ai
	y = bi
	j = ad
	s = ah
	goto l
d:
	ah = ag
	ai = 40
	goto G
E:
	i = int32(uint32(ae)>>16) & 15
	goto F
m:
	z = 0
	bm = m.G1
	if bm == 2 {
		goto H
	}
	l = y
	A = 8
	B = x
	ak = z
	al = z
	am = z
I:
	bx = m.G1
	if bx == 2 {
		goto J
	}
	Q = z
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	D = ak
	t = al
	R = am
M:
	bJ = m.G1
	ap = 0
	if base.B2i32(bJ == ap)|base.B2i32(Q == ap) != 0 {
		goto N
	}
	e = B
O:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e&3 != 0 {
		S = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		S = n
		goto b
	}
	if n&127002 == 53274 {
		S = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	at = n
	au = ar
	av = t
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aw = at
	ax = au
	ay = av
	az = base.B2i32(bP&64 == 0)
R:
	if az != 0 {
		goto S
	}
	aA = 1
T:
	if aA != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		I = h
		J = q
		K = d
		L = x
		N = y
		O = s
		P = 0
		goto a
	}
	c = aH
	goto n
H:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = br
	A = bw
	B = bs
	ak = bt
	al = bu
	am = bv
	goto I
f:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aG
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aH = 0
	goto e
J:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Q = bD
	goto K
L:
	bF = m.G0
	C = bF - 16
	m.G0 = C
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = an
	ao = 12
	bG = *(*int32)(unsafe.Add(a, uint32(an+28)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+ao)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	D = C
	t = bI
	R = C + ao
	goto M
N:
	aq = 1
	m.StepsLeft = b - 1
	bK = Fn4460(m, t, l, A, aq, B, R)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aq {
		aC = l
		aD = A
		aE = B
		aF = t
		aG = 0
		goto f
	}
	e = bK
	goto O
P:
	aw = l
	ax = A
	ay = t
	az = l
	goto R
b:
	E = int32(uint32(ar-12) >> 2)
	T = 127
	bO = base.B2i32(uint32(E) < uint32(T))
	if uint32(E) < uint32(T) {
		goto X
	}
	as = T
Y:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = as<<19 | 1610612736
	at = S
	au = E
	av = bO
	goto Q
X:
	as = E
	goto Y
S:
	aA = bM
	goto T
U:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(Q == 1) != 0 {
		goto Z
	}
aa:
	goto V
Z:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bR = m.G1
	if bR == aB {
		aC = aw
		aD = ax
		aE = e
		aF = ay
		aG = aB
		goto f
	}
	goto aa
W:
	m.G0 = D + 16
	aH = e
	goto e
o:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aI = 0
	aJ = base.B2i32(b4&128 == aI)
	if aJ == aI {
		goto ab
	}
	aL = aJ
ac:
	U = aL
	goto p
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = b5 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = aK
	goto ac
q:
	m.StepsLeft = b - 1
	b7 = Fn4746(m, c, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b8 = m.G1
	if b8 == aM {
		I = h
		J = q
		K = d
		L = c
		N = U
		O = s
		P = aM
		goto a
	}
	u = b7
	goto r
s:
	F = U
	goto t
u:
	aN = b9
	goto v
w:
	G = h
	v = q
	aO = F
	aP = s
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	H = aO
	w = aP
af:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
	V = H
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	aR = G
	aS = v
aj:
	aT = aR
	aU = aS
	aV = V
	aW = w
	goto x
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cc
	H = j + 12
	w = j + 8
	goto af
ag:
	m.StepsLeft = b - 1
	ce = Fn4767(m, u, H, w)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		I = G
		J = v
		K = u
		L = c
		N = H
		O = w
		P = 2
		goto a
	}
	V = ce
	goto ah
ai:
	aQ = v + 4
	W = G - 1
	if W != 0 {
		G = W
		v = aQ
		aO = V
		aP = w
		goto ad
	}
	aR = W
	aS = aQ
	goto aj
y:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	X = base.B2i32(ci&-33521664 != 32768)
	goto z
A:
	if X != 0 {
		goto c
	}
	Y = c + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn7491(m, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		I = Y
		J = aU
		K = u
		L = c
		N = aV
		O = aW
		P = 3
		goto a
	}
	goto c
D:
	m.G0 = j + 16
	m.StepsLeft = b
	return u
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, az, aA, aB, aC, aD, o, aE, aF, aG, aH, aI, h, J, c, ae int32
	var af, aJ, aK, aL, aM, aN, aO, aP, g, aQ, aR, K, w, e, aS, ag int32
	var aT, ah, x, aU, ai, aV, aj, L, ak, aW, aX, y, d, aY, z, aZ int32
	var al, N, a0, am, p, a1, a2, a3, a4, a5, q, a6, a7, a8, a9, ba int32
	var r, i, an, ao, O, bb, bc, bd, be, bf, bg, bh, A, bi, bj, ap int32
	var bk, bl, P, f, bm, B, bn, aq, bo, bp, C, bq, br, D, bs, bt int32
	var ar, bu, Q, bv, bw, bx, R, S, T, by, as, bz, bA, bB, U, V int32
	var W, X, Y, bC, bD, bE, bF, bG, bH, s, bI, bJ, bK, bL, bM, bN int32
	var t, bO, at, bP, bQ, E, bR, bS, bT, bU, Z, bV, F, bW, u, bX int32
	var bY, bZ, au, b0, G, b1, b2, aa, b3, b4, av, ab, ac, H, b5, ad int32
	var aw, ax, b6, ay, b7, b8, j, k, l, n, b9, ca, cb, cc, cd, ce int32
	var v, cf, cg, ch int32
	_ = bz
	I = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	h = l0
	J = l1
	c = l2
	ae = I
	af = I
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	g = I
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	w = ae
	e = af
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	x = w
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	y = h
	d = x
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	z = y
r:
	aZ = m.G1
	if z != 0 {
		goto s
	}
	al = 1
t:
	N = 0
	a0 = m.G1
	if base.B2i32(a0 == N)|base.B2i32(g == N) != 0 {
		goto u
	}
	am = N
v:
	if am != 0 {
		goto w
	}
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	t = z
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	bQ = m.G1
	if bQ == 0 {
		aa = t
		goto c
	}
	E = t
C:
	bR = m.G1
	if bR|d == 0 {
		ab = E
		ac = d
		H = 6
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	Z = E
E:
	bV = m.G1
	if bV != 0 {
		goto F
	}
	F = base.B2i32(Z == 0)
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	u = F
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	bZ = m.G1
	if bZ == 0 {
		aa = u
		goto c
	}
	au = u
L:
	b0 = m.G1
	if b0 != 0 {
		goto M
	}
	G = e + 8
N:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	aa = G
c:
	b3 = m.G1
	if b3 != 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = b4
R:
	ab = aa
	ac = d
	H = av
d:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
	ad = ab
	aw = H
	ax = ac
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = aE
	J = aI
	c = aF
	ae = aG
	af = aH
	goto h
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto j
k:
	aR = m.G0
	K = aR - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	w = base.B2i32(2 <= uint32(h))
	e = K
	goto l
m:
	if w != 0 {
		ad = h
		aw = c
		ax = w
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = aT
Y:
	x = ah
	goto n
X:
	ah = int32(uint32(ag)>>16) & 15
	goto Y
o:
	ai = 0
	if x == ai {
		ab = h
		ac = x
		H = ai
		goto d
	}
	aV = m.G0
	aj = 16
	L = aV - aj
	m.G0 = L
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ak
	aW = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	aX = Fn8588(m, aW)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aj
	y = base.B2i32(h == 0)
	d = base.B2i32(aX != 0)
	goto p
q:
	if y != 0 {
		E = y
		goto C
	}
	z = base.B2i32(d == 0)
	goto r
s:
	al = aZ
	goto t
u:
	am = al
	goto v
w:
	p = 0
	a1 = m.G1
	if a1 == 2 {
		goto Z
	}
	r = 16898753
	i = p
	an = p
	ao = p
	O = p
aa:
	bb = m.G1
	if bb == 2 {
		goto ab
	}
	A = p
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	P = an
	f = ao
ae:
	bm = m.G1
	if bm == 0 {
		goto af
	}
	B = P
ag:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(A == aq) != 0 {
		goto ah
	}
	C = B
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
	D = O
ak:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(A == 1) != 0 {
		goto al
	}
	Q = i
am:
	bv = m.G1
	if bv == 0 {
		goto an
	}
	R = r
	S = Q
	T = C
ao:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(A == 2) != 0 {
		goto ap
	}
e:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
f:
	bL = m.G1
	if bL == 1 {
		j = z
		k = c
		l = d
		n = 0
		goto a
	}
	goto x
Z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = a6
	i = ba
	an = a7
	ao = a8
	O = a9
	goto aa
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = Y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto f
ab:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	A = bh
	goto ac
ad:
	bj = m.G0
	ap = bj - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	bk = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	P = base.B2i32(bl == 2)
	f = ap
	goto ae
af:
	if P != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	B = f + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	bo = Fn8830(m, B)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		U = r
		V = i
		W = B
		X = O
		Y = 0
		goto b
	}
	C = bo
	goto ai
aj:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = br
	goto ak
al:
	m.StepsLeft = b - 1
	bt = Fn4000(m, 0, C, D, r, i)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bu = m.G1
	if bu == ar {
		U = r
		V = i
		W = C
		X = D
		Y = ar
		goto b
	}
	Q = bt
	goto am
an:
	bw = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	bx = *(*int32)(unsafe.Add(a, _consts[48]))
	R = bw
	S = bx
	T = f + 12
	goto ao
ap:
	as = 1
	m.StepsLeft = b - 1
	bz = Fn8712(m, R, S, as, T)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == as {
		U = R
		V = S
		W = T
		X = D
		Y = 2
		goto b
	}
	goto e
aq:
	m.G0 = f + 16
	goto f
y:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN
	t = e + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2766, t)
	a = m.M
	b = m.StepsLeft
	at = 1
	bP = m.G1
	if bP == at {
		j = t
		k = c
		l = d
		n = at
		goto a
	}
	goto B
D:
	m.StepsLeft = b - 1
	bT = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = E
		k = c
		l = d
		n = 2
		goto a
	}
	Z = bT
	goto E
F:
	F = Z
	goto G
H:
	if F != 0 {
		au = F
		goto L
	}
	u = e + 8
	goto I
J:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2767, u)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = u
		k = c
		l = d
		n = 3
		goto a
	}
	goto K
M:
	G = au
	goto N
O:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2768, G)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		j = G
		k = c
		l = d
		n = 4
		goto a
	}
	goto P
Q:
	av = c
	goto R
S:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
U:
	ay = 1
	m.StepsLeft = b - 1
	Fn8601(m, ad, 0, ay)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ay {
		j = ad
		k = aw
		l = ax
		n = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4931(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, b0, b1, b2, b3, b4, E, b5, b6, b7, b8, ak, F, r, aT, b9 int32
	var ca, cb, cc, cd, ce, cf, e, cg, ch, G, H, o, ci, aU, al, cj int32
	var ck, cl, cm, cn, aV, co, cp, I, aW, cq, cr, cs, ct, cu, cv, cw int32
	var aX, cx, aY, k, aZ, cy, cz, cA, a0, cB, cC, am, cD, a1, cE, cF int32
	var cG, cH, cI, cJ, cK, a2, cL, cM, cN, a3, cO, a4, cP, cQ, J, cR int32
	var K, cS, cT, cU, cV, cW, s, cX, cY, cZ, c0, c1, c, p, an, a5 int32
	var ao, c2, c3, c4, c5, c6, c7, c8, t, c9, da, a6, f, db, a7, dc int32
	var dd, q, de, df, u, dg, dh, a8, di, dj, a9, dk, ap, aq, dl, dm int32
	var ba, dn, ar, do, as, v, dp, dq, dr, L, N, ds, dt, du, bb, at int32
	var bc, dv, dw, au, dx, dy, dz, O, P, Q, R, S, dA, dB, dC, dD int32
	var dE, dF, w, dG, dH, dI, bd, be, dJ, d, dK, bf, dL, bg, dM, av int32
	var bh, T, aw, dN, ax, dO, dP, dQ, dR, dS, bi, dT, dU, ay, bj, dV int32
	var az, dW, dX, dY, dZ, d0, d1, d2, d3, bk, d4, d5, aA, d6, bl, d7 int32
	var d8, aB, d9, ea, eb, ec, ed, ee, bm, ef, eg, eh, bn, ei, l, ej int32
	var ek, U, el, V, em, x, en, eo, ep, eq, er, W, es, et, eu, ev int32
	var X, bo, bp, bq, ew, ex, ey, ez, eA, eB, eC, br, eD, eE, aC, bs int32
	var bt, bu, bv, bw, eF, Y, eG, bx, Z, by, aa, eH, bz, eI, bA, bB int32
	var bC, bD, bE, eJ, aD, aE, eK, bF, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ab, eT, eU, eV, eW, aF, eX, y, eY, eZ, e0, e1, e2, e3, e4, n int32
	var e5, e6, e7, e8, e9, fa, fb, fc, bG, fd, fe, bH, aG, ff, aH, bI int32
	var aI, aJ, fg, bJ, fh, bK, z, fi, fj, fk, fl, fm, bL, fn, fo, fp int32
	var fq, fr, aK, fs, A, ft, fu, ac, fv, fw, fx, fy, fz, ad, fA, fB int32
	var fC, fD, ae, aL, aM, aN, fE, fF, fG, fH, fI, fJ, fK, aO, fL, fM int32
	var af, fN, bM, bN, fO, fP, B, fQ, fR, fS, fT, aP, aQ, aR, fU, fV int32
	var bO, fW, bP, fX, bQ, bR, bS, bT, bU, fY, fZ, f0, f1, f2, f3, ag int32
	var f4, f5, f6, bV, f7, bW, C, f8, f9, ah, ga, gb, aS, gc, bX, gd int32
	var ge, gf, gg, ai, gh, gi, bY, bZ, gj, gk, gl, g, h, i, j, gm int32
	var gn, gp, gq, gr, gs, aj, gt, gu, gv int32
	D = 0
	b0 = m.G1
	if b0 == 2 {
		goto r
	}
	ak = l0
	F = D
	r = D
	aT = D
s:
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	e = D
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	H = ak
	o = aT
w:
	ci = m.G1
	aU = 0
	if base.B2i32(ci == aU)|base.B2i32(e == aU) != 0 {
		goto x
	}
	a4 = H
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	J = a4
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	d = J
C:
	dK = m.G1
	if dK == 0 {
		goto D
	}
	aw = F
E:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	l = r
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	U = aw
I:
	el = m.G1
	if el == 0 {
		goto J
	}
	V = U
K:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	aF = V
N:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	A = aF
P:
	ft = m.G1
	if ft|A != 0 {
		goto Q
	}
	C = 2
R:
	f8 = m.G1
	if f8 == 0 {
		goto S
	}
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	ai = l
V:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto W
	}
	bY = base.B2i32(ai == 2)
X:
	if bY != 0 {
		goto Y
	}
	bZ = 1
Z:
	if bZ != 0 {
		goto aa
	}
ab:
	gl = m.G1
	if gl == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ak = b5
	F = b7
	r = b8
	aT = b6
	goto s
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = j
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = i
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 16
	m.StepsLeft = b
	return 0
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	e = cf
	goto u
v:
	ch = m.G0
	G = ch - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ak
	H = G + 8
	o = G
	goto w
x:
	al = 0
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	I = H
	aW = al
ae:
	cq = m.G1
	if cq == 2 {
		goto af
	}
	aX = al
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	k = aW
	aZ = al
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
ak:
	cA = m.G1
	a0 = 0
	if base.B2i32(cA == a0)|base.B2i32(aX == a0) != 0 {
		goto al
	}
	am = k
am:
	cD = m.G1
	if cD == 0 {
		goto an
	}
ao:
	a1 = am
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		g = H
		h = F
		i = r
		j = 0
		goto a
	}
	a4 = a3
	goto y
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I = co
	aW = cp
	goto ae
ar:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = I
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = k
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	a3 = 0
	goto f
af:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aX = cw
	goto ag
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	k = aY
	aZ = base.B2i32(aY == 0)
	goto ai
aj:
	if aZ != 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if cz&31 == 5 {
		a1 = k
		goto ap
	}
g:
	goto ak
al:
	m.StepsLeft = b - 1
	cB = Fn6094(m, k, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto ar
	}
	am = cB
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	goto ao
aq:
	a3 = a1
	goto f
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = cQ
	goto A
B:
	K = 0
	cS = m.G1
	if cS == 2 {
		goto as
	}
	c = J
	p = 16878833
	an = K
	a5 = K
	ao = K
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	t = K
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	f = a5
ax:
	db = m.G1
	a7 = 0
	if base.B2i32(db == a7)|base.B2i32(t == a7) != 0 {
		goto ay
	}
	q = an
az:
	de = m.G1
	if de == 0 {
		goto aA
	}
	u = ao
aB:
	dg = m.G1
	if dg == 0 {
		goto aC
	}
	aq = q
aD:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(t == 1) != 0 {
		goto aE
	}
	ar = c
aF:
	do = m.G1
	if do == 0 {
		goto aG
	}
	as = ar
	v = aq
h:
	dp = m.G1
	if dp == 0 {
		goto aH
	}
	L = as
	N = p
aI:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(t == 2) != 0 {
		goto aJ
	}
aK:
	du = m.G1
	if du == 0 {
		goto aL
	}
	bb = L
	at = N
	bc = v
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	au = bb
aO:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(t == 3) != 0 {
		goto aP
	}
aQ:
	dz = m.G1
	if dz == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = 1
	dJ = m.G1
	if dJ == be {
		g = J
		h = F
		i = r
		j = be
		goto a
	}
	d = bd
	goto C
as:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 20
	cW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cX
	p = c1
	an = cY
	a5 = cZ
	ao = c0
	goto at
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = S
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = R
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 20
	bd = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	t = c8
	goto av
aw:
	da = m.G0
	a6 = da - 32
	m.G0 = a6
	f = a6
	goto ax
ay:
	m.StepsLeft = b - 1
	dc = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		O = c
		P = p
		Q = an
		R = ao
		S = 0
		goto b
	}
	q = dc
	goto az
aA:
	df = *(*int32)(unsafe.Add(a, uint32(q+12)))
	u = base.B2i32(df != 1)
	goto aB
aC:
	if u != 0 {
		as = c
		v = q
		goto h
	}
	m.StepsLeft = b - 1
	dh = Fn3565(m, q)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		as = c
		v = q
		goto h
	}
	a8 = c + 16
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if di&32 != 0 {
		goto aS
	}
	a9 = a8
aT:
	dk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ap = Fn9830(m, a9, 0, dk)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		bb = c
		at = p
		bc = ap
		goto aM
	}
	aq = ap
	goto aD
aS:
	dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dj
	goto aT
aE:
	m.StepsLeft = b - 1
	dm = Fn7617(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dn = m.G1
	if dn == ba {
		O = c
		P = p
		Q = aq
		R = u
		S = ba
		goto b
	}
	ar = dm
	goto aF
aG:
	m.G0 = f + 32
	bd = ar
	goto i
aH:
	dq = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dq
	dr = *(*int32)(unsafe.Add(a, _consts[12]))
	L = dr
	N = f + 16
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16816955, N)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		O = L
		P = N
		Q = v
		R = u
		S = 2
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	dw = *(*int32)(unsafe.Add(a, _consts[12]))
	au = dw
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16868106, f)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		O = au
		P = at
		Q = bc
		R = u
		S = 3
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dL = base.B2i32(bf != 84)
	if bf != 84 {
		T = dL
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dM = base.B2i32(bg != 90)
	if bg != 90 {
		T = dM
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if av != 0 {
		T = av
		goto d
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = bh
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(bh)
	T = av
d:
	aw = T
	goto E
F:
	ax = 0
	dO = m.G1
	if dO == 2 {
		goto aU
	}
	ay = ax
	bj = ax
aV:
	dV = m.G1
	if dV != 0 {
		goto aW
	}
	az = 0
aX:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto aY
	}
	bk = ax
aZ:
	if base.B2i32(dW == 0)|base.B2i32(bk == 0) != 0 {
		goto a0
	}
	aA = ay
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ei = m.G1
	if ei == 1 {
		g = d
		h = aw
		i = r
		j = 2
		goto a
	}
	l = bn
	goto G
aU:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bi)))
	dU = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ay = dU
	bj = dT
	goto aV
a3:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = az
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ay
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	bn = 0
	goto j
aW:
	az = bj
	goto aX
aY:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bk = d3
	goto aZ
a0:
	m.StepsLeft = b - 1
	d4 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto a3
	}
	aA = d4
	goto a1
a2:
	if aA < 0 {
		aB = az
		goto k
	}
	bl = aA & 16777215
	d7 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d7 <= bl {
		aB = 0
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[16])))
	aB = d8
k:
	bn = aB
	goto j
H:
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	U = ek
	goto I
J:
	if U != 0 {
		aF = U
		goto N
	}
	V = o + 12
	goto K
L:
	x = 0
	en = m.G1
	if en == 2 {
		goto a4
	}
	X = V
	bo = x
	bp = x
	bq = x
a5:
	ew = m.G1
	if ew == 2 {
		goto a6
	}
	br = x
a7:
	eD = m.G1
	if eD == 0 {
		goto a8
	}
	bx = x
	Z = bo
	by = bp
	aa = bq
a9:
	eH = m.G1
	if eH == 0 {
		goto ba
	}
	aE = by
bb:
	eK = m.G1
	bF = 0
	if base.B2i32(eK == bF)|base.B2i32(br == bF) != 0 {
		goto bc
	}
l:
	eM = m.G1
	if eM == 0 {
		goto bd
	}
m:
	eW = m.G1
	if eW == 1 {
		g = d
		h = V
		i = l
		j = 3
		goto a
	}
	goto M
a4:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	et = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = es
	bo = ev
	bp = et
	bq = eu
	goto a5
be:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	goto m
a6:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	br = eC
	goto a7
a8:
	eE = m.G0
	aC = eE - 16
	m.G0 = aC
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	if bt != 0 {
		Y = bt
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bu
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	if bw == bv {
		Y = bv
		goto n
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	Y = eF
n:
	eG = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	bx = base.B2i32(Y != eG)
	Z = aC
	by = Y
	aa = bs
	goto a9
ba:
	if bx == 0 {
		goto bf
	}
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	if bB != 0 {
		aD = bB
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		aD = bD
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	aD = eJ
o:
	aE = aD
	goto bb
bf:
	bz = aa + 48
	eI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = eI + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(X))) = bA
	goto l
bc:
	m.StepsLeft = b - 1
	Fn9086(m, aE, aa, X)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto be
	}
	goto l
bd:
	m.G0 = Z + 16
	goto m
O:
	y = 0
	eY = m.G1
	if eY == 2 {
		goto bg
	}
	n = d
bh:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bi
	}
	bG = y
bj:
	if base.B2i32(e5 == 0)|base.B2i32(bG == 0) != 0 {
		goto bk
	}
bl:
	fe = m.G1
	if fe == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fs = m.G1
	if fs == 1 {
		g = d
		h = aF
		i = l
		j = 4
		goto a
	}
	A = aK
	goto P
bg:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	n = e4
	goto bh
bn:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + bL
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = n
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + bL
	aK = 0
	goto e
bi:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bG = fc
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bn
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	bH = Fn9834(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == bH {
		goto bo
	}
	aG = bH - n
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aG+n))))
	if ff != 0 {
		z = y
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	if aH == 0 {
		z = y
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bI == 0 {
		z = y
		goto c
	}
	aI = bI
	aJ = aH + 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fg = Fn9842(m, n, aI, aG)
	a = m.M
	b = m.StepsLeft
	if fg == 0 {
		goto bq
	}
br:
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bK != 0 {
		aI = bK
		aJ = aJ + 4
		goto bp
	}
	z = y
c:
	aK = z
	goto e
bo:
	aK = 0
	goto e
bs:
	z = bJ + 1
	goto c
bq:
	bJ = aI + aG
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fh == 61 {
		goto bs
	}
	goto br
Q:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(e == 5) != 0 {
		goto bt
	}
	bW = A
bu:
	C = bW
	goto R
bt:
	ac = 0
	fv = m.G1
	if fv == 2 {
		goto bv
	}
	ae = A
	aL = ac
	aM = ac
	aN = ac
bw:
	fE = m.G1
	if fE == 2 {
		goto bx
	}
	aO = ac
by:
	fL = m.G1
	if fL == 0 {
		goto bz
	}
	af = ae
bA:
	fN = m.G1
	bM = 0
	if base.B2i32(fN == bM)|base.B2i32(aO == bM) != 0 {
		goto bB
	}
bC:
	fP = m.G1
	if fP == 0 {
		goto bD
	}
	B = af
bE:
	fQ = m.G1
	if fQ == 0 {
		goto bF
	}
	aP = aL
	aQ = aM
	aR = aN
bG:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(aO == 1) != 0 {
		goto bH
	}
	bP = B
bI:
	fX = m.G1
	if fX == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f7 = m.G1
	if f7 == 1 {
		g = d
		h = A
		i = l
		j = 5
		goto a
	}
	bW = bV
	goto bu
bv:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)))
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fA
	aL = fD
	aM = fB
	aN = fC
	goto bw
q:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bU
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bR
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	bV = 0
	goto p
bx:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	aO = fK
	goto by
bz:
	if ae != 0 {
		B = ae
		goto bE
	}
	fM = *(*int32)(unsafe.Add(a, _consts[12]))
	af = fM
	goto bA
bB:
	bN = 0
	m.StepsLeft = b - 1
	Fn3993(m, af, 16845420, bN)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		bQ = af
		bR = aL
		bS = aM
		bT = aN
		bU = bN
		goto q
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	fR = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	fS = Fn9840(m, B)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, _consts[21]))
	aP = fS
	aQ = fT
	aR = fR
	goto bG
bH:
	m.StepsLeft = b - 1
	fV = Fn7527(m, aR, B, aP, aQ)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fW = m.G1
	if fW == bO {
		bQ = B
		bR = aP
		bS = aQ
		bT = aR
		bU = bO
		goto q
	}
	bP = fV
	goto bI
bJ:
	bV = bP
	goto p
S:
	f9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if f9 == 0 {
		goto bK
	}
bL:
	goto T
bK:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ga = *(*int32)(unsafe.Add(a, uint32(ah+184)))
	gb = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	if ga == gb {
	}
	aS = ah + 48
	gc = *(*int32)(unsafe.Add(a, uint32(aS)))
	bX = gc - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bX
	gd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gd == 0 {
		goto bM
	}
bN:
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(ah+44))) = 0
	goto bN
U:
	m.StepsLeft = b - 1
	gf = Fn4806(m, C, l)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		g = d
		h = C
		i = l
		j = 6
		goto a
	}
	ai = gf
	goto V
W:
	bY = C
	goto X
Y:
	bZ = gh
	goto Z
aa:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 7) != 0 {
		goto bO
	}
bP:
	goto ab
bO:
	m.StepsLeft = b - 1
	Fn4803(m, d, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = d
		h = C
		i = ai
		j = 7
		goto a
	}
	goto bP
ac:
	m.G0 = o + 16
	m.StepsLeft = b
	return ai
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, i, j int32
	var k, Y, Z, aa, ab, aV, aW, aX, aY, aZ, a0, a1, p, a2, a3, K int32
	var ac, L, a4, a5, N, c, q, u, O, a6, a7, l, a8, ad, ae, a9 int32
	var ba, bb, bc, bd, r, be, bf, bg, bh, bi, P, Q, v, s, af, bj int32
	var bk, bl, bm, bn, bo, bp, R, bq, br, ag, d, bs, ah, ai, bt, bu int32
	var w, bv, bw, bx, aj, by, ak, bz, al, am, bA, bB, bC, bD, bE, bF int32
	var t, bG, bH, bI, an, bJ, e, bK, ao, ap, S, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, x, bT, bU, bV, bW, bX, bY, bZ, b0, aq, ar, b1, b2 int32
	var as, b3, b4, b5, b6, b7, b8, at, b9, ca, cb, cc, cd, au, av, ce int32
	var T, cf, f, y, z, cg, aw, ax, ch, ci, ay, A, B, cj, az, ck int32
	var aA, cl, cm, cn, co, cp, U, cq, cr, cs, C, V, aB, ct, cu, cv int32
	var cw, cx, cy, cz, aC, cA, cB, aD, n, cC, aE, aF, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, W, cN, cO, cP, cQ, cR, cS, X, cT, aG int32
	var cU, cV, aH, D, cW, E, F, G, H, I, J, cX, cY, cZ, c0, c1 int32
	var c2, h, c3, c4, c5 int32
	var aI, c6 int64
	o = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	i = l0
	j = l1
	k = l2
	Y = o
	Z = o
	aa = o
	ab = o
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	p = o
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	c = Y
	q = Z
	u = aa
	O = ab
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = u
o:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(p == ad) != 0 {
		goto p
	}
	e = q
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	S = i
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	T = S
u:
	cf = m.G1
	if cf == 0 {
		D = T
		goto b
	}
	f = T
	y = e
	z = l
c:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	A = j
	B = k
w:
	cj = m.G1
	if A != 0 {
		goto x
	}
	az = 1
y:
	if az != 0 {
		goto z
	}
A:
	cS = m.G1
	if cS != 0 {
		goto B
	}
	X = c + 20
C:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	aH = f
E:
	D = aH
b:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aO
	j = aU
	k = aP
	Y = aQ
	Z = aR
	aa = aS
	ab = aT
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = J
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 28
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = a1
	goto k
l:
	a3 = m.G0
	K = a3 - 48
	m.G0 = K
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ac
	L = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(L+248)))
	if a4 != 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L+244)))
	N = a5
H:
	c = K
	q = N
	u = base.B2i32(N == 2)
	O = L
	goto m
G:
	N = 2
	goto H
n:
	if u != 0 {
		f = i
		y = q
		z = u
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	l = a7
	goto o
p:
	ae = 0
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	P = q
	Q = l
	v = j
	s = k
	af = ae
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	R = ae
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	d = af
N:
	bs = m.G1
	ah = 0
	if base.B2i32(bs == ah)|base.B2i32(R == ah) != 0 {
		goto O
	}
	w = v
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
R:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(R == 1) != 0 {
		goto S
	}
	ak = s
T:
	bz = m.G1
	if bz == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		E = i
		F = j
		G = k
		H = q
		I = l
		J = 0
		goto a
	}
	e = an
	goto q
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = be
	Q = bi
	v = bf
	s = bg
	af = bh
	goto J
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
	an = 0
	goto d
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	R = bp
	goto L
M:
	br = m.G0
	ag = br - 32
	m.G0 = ag
	d = ag
	goto N
O:
	ai = 0
	m.StepsLeft = b - 1
	bt = Fn5320(m, v, s, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		al = v
		am = ai
		goto e
	}
	w = bt
	goto P
Q:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	goto R
S:
	m.StepsLeft = b - 1
	bx = Fn4150(m, 4043, d, 4044, w)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		al = w
		am = aj
		goto e
	}
	ak = bx
	goto T
U:
	m.G0 = d + 32
	an = ak
	goto d
r:
	if e == 10 {
		f = i
		y = e
		z = l
		goto c
	}
	ao = 0
	ap = base.B2i32(e&1 == ao)
	if ap != ao {
		S = ap
		goto s
	}
	if !(e < 0) {
		D = int32(uint32(e) >> 1)
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0 - e>>1
	D = -1
	goto b
t:
	bM = m.G1
	if bM == 2 {
		goto V
	}
	x = e
W:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto X
	}
	aq = 0
Y:
	if base.B2i32(bT == 0)|base.B2i32(aq == 0) != 0 {
		goto Z
	}
	as = x
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	ce = m.G1
	if ce == av {
		E = S
		F = j
		G = k
		H = e
		I = l
		J = av
		goto a
	}
	T = au
	goto u
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	x = bS
	goto W
ac:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + at
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = x
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + at
	au = 0
	goto f
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto Y
Z:
	ar = 0
	m.StepsLeft = b - 1
	b1 = Fn5926(m, x, ar)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ac
	}
	as = b1
	goto aa
ab:
	au = as
	goto f
v:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	ax = 8
	ch = *(*int32)(unsafe.Add(a, uint32(O+ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ci = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	ay = *(*int32)(unsafe.Add(a, uint32(f+128)))
	A = base.B2i32(ay == 2)
	B = ay
	goto w
x:
	az = cj
	goto y
z:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(p == 2) != 0 {
		goto ad
	}
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
ag:
	goto A
ad:
	aA = 0
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	C = c
	V = B
	aB = aA
ai:
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	aC = aA
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	n = aB
am:
	cC = m.G1
	aE = 0
	if base.B2i32(cC == aE)|base.B2i32(aC == aE) != 0 {
		goto an
	}
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
g:
	cQ = m.G1
	if cQ == 1 {
		E = f
		F = A
		G = B
		H = y
		I = z
		J = 2
		goto a
	}
	goto ae
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	C = cq
	V = cr
	aB = cs
	goto ai
aq:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = n
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	goto g
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aC = cz
	goto ak
al:
	cB = m.G0
	aD = cB - 16
	m.G0 = aD
	n = aD
	goto am
an:
	aF = 1
	m.StepsLeft = b - 1
	Fn8228(m, n, V, aF)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aF {
		goto aq
	}
	goto ao
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = c6
	cG = base.I32_div_s(cF, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(cG)
	m.G0 = n + 16
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	goto ag
B:
	X = A
	goto C
D:
	aG = 1
	m.StepsLeft = b - 1
	cU = Fn8102(m, f, 2823, X, aG)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aG {
		E = f
		F = X
		G = B
		H = y
		I = z
		J = 3
		goto a
	}
	aH = cU
	goto E
F:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
}
func Fn5046(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, c, d int32
	var at, T, U, V, A, be, bf, bg, bh, bi, bj, bk, j, bl, bm, B int32
	var bn, bo, au, bp, bq, av, C, o, f, br, aw, bs, bt, D, W, bu int32
	var ax, X, bv, ay, Y, bw, bx, by, bz, bA, az, bB, bC, aA, aB, bD int32
	var bE, bF, bG, bH, bI, bJ, aC, bK, bL, E, bM, Z, aD, bN, bO, aa int32
	var ab, F, bP, aE, bQ, bR, ac, bS, aF, bT, bU, aG, G, bV, bW, bX int32
	var bY, bZ, b0, b1, aH, b2, b3, b4, ad, b5, ae, b6, b7, aI, p, q int32
	var b8, k, b9, ca, aJ, cb, l, cc, aK, af, cd, ag, H, I, ah, ai int32
	var ce, aL, cf, cg, aj, ch, aM, aN, aO, aP, aQ, aR, aS, ci, ak, al int32
	var J, K, am, L, an, cj, aT, ck, cl, cm, cn, co, N, cp, cq, cr int32
	var cs, n, ao, ap, aq, ct, cu, cv, cw, cx, cy, cz, r, cA, aU, cB int32
	var cC, g, cD, aV, cE, cF, aW, cG, cH, aX, cI, cJ, O, cK, cL, cM int32
	var aY, cN, P, Q, R, cO, cP, cQ, cR, cS, cT, S, cU, cV, cW, aZ int32
	var cX, ar, cY, cZ, c0, c1, c2, c3, c4, c5, as, c6, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, dh, di, dj, dk, a1, dl, dm, dn, do int32
	var dp, dq, dr, s, t, u, v, w, x, y, z, ds, dt, du, dv, dw int32
	var dx, h, dy, dz, dA int32
	i = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	d = l1
	at = i
	T = i
	U = i
	V = i
	A = i
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	j = i
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	B = at
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	av = B
	C = T
	o = U
	f = V
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	D = av
	W = C
o:
	bu = m.G1
	if D != 0 {
		goto p
	}
	ax = 1
q:
	X = 0
	bv = m.G1
	if base.B2i32(bv == X)|base.B2i32(j == X) != 0 {
		goto r
	}
	ay = X
s:
	if ay != 0 {
		goto t
	}
	ae = D
u:
	b6 = m.G1
	if b6 != 0 {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aI = b7
w:
	p = W
	q = aI
x:
	b8 = m.G1
	if b8 != 0 {
		goto y
	}
	k = c + 84
z:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	l = o
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	H = c
	I = d
	ah = q
	ai = p
D:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aj = I
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
H:
	aM = H
	aN = aj
	aO = ah
	aP = ai
	aQ = l
	aR = f
	aS = k
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	ak = aM
	al = aN
	J = aO
	K = aP
	am = aQ
	L = aR
	an = aS
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
	ar = ak
M:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	dr = m.G1
	if dr == 0 {
		goto P
	}
	m.StepsLeft = b
	return
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	d = bd
	at = a8
	T = a9
	U = ba
	V = bb
	A = bc
	goto g
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = z
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 28
	m.StepsLeft = b
	return
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto i
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c+84)))
	B = bm
	goto k
l:
	if B != 0 {
		aM = c
		aN = d
		aO = B
		aP = T
		aQ = U
		aR = V
		aS = A
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+76)))
	au = c + 72
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+80)))
	av = au
	C = bp
	o = bq
	f = bo & -28673
	goto m
n:
	if C != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(C+4)))
		bt = *(*int32)(unsafe.Add(a, uint32(c+68)))
		D = bt
		W = bs
		goto o
	}
	aw = 17013876
	p = aw
	q = aw
	goto x
p:
	ax = bu
	goto q
r:
	ay = ax
	goto s
t:
	Y = 0
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	aA = Y
	aB = Y
R:
	bD = m.G1
	if bD == 2 {
		goto S
	}
	aC = Y
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	E = aB
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	ab = aA
	F = E
X:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(aC == aE) != 0 {
		goto Y
	}
	ac = ab
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	aG = F
ab:
	G = aG
c:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G1
	if b5 == 1 {
		s = c
		t = d
		u = D
		v = W
		w = o
		x = f
		y = A
		z = 0
		goto a
	}
	ae = ad
	goto u
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	bC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bC
	aB = bB
	goto R
ad:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = F
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ab
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	ad = 0
	goto d
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aC = bJ
	goto T
U:
	bL = *(*int32)(unsafe.Add(a, _consts[60]))
	E = bL
	goto V
W:
	if E != 0 {
		G = E
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	if !(0 <= Z) {
		ab = Z
		F = 0
		goto X
	}
	aD = Z & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[15]))
	if aD < bN {
		goto ae
	}
	aa = 0
af:
	*(*int32)(unsafe.Add(a, _consts[60])) = aa
	ad = aa
	goto d
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[16])))
	aa = bO
	goto af
Y:
	m.StepsLeft = b - 1
	bQ = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ad
	}
	ac = bQ
	goto Z
aa:
	if ac < 0 {
		G = F
		goto c
	}
	aF = ac & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[15]))
	if bT <= aF {
		G = 0
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[16])))
	aG = bU
	goto ab
ac:
	ad = G
	goto d
v:
	aI = ae
	goto w
y:
	k = A
	goto z
A:
	m.StepsLeft = b - 1
	ca = Fn8360(m, p, q, f, o)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cb = m.G1
	if cb == aJ {
		s = c
		t = d
		u = q
		v = p
		w = o
		x = f
		y = k
		z = aJ
		goto a
	}
	l = ca
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		ak = c
		al = d
		J = q
		K = p
		am = l
		L = f
		an = k
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	aK = c + 100
	af = 131072
	cd = base.B2i32(af < d)
	if af < d {
		goto ag
	}
	ag = af
ah:
	*(*int32)(unsafe.Add(a, uint32(aK))) = ag
	H = c + 88
	I = ag
	ah = aK
	ai = cd
	goto D
ag:
	ag = d
	goto ah
E:
	aL = 1
	m.StepsLeft = b - 1
	cf = Fn4537(m, I, aL)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aL {
		s = H
		t = I
		u = ah
		v = ai
		w = l
		x = f
		y = k
		z = 2
		goto a
	}
	aj = cf
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	goto H
J:
	m.StepsLeft = b
	return
L:
	aT = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	n = K
	ao = J
	ap = L
	aq = aT
aj:
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	r = aT
al:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(r == aU) != 0 {
		goto am
	}
	g = aq
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 1) != 0 {
		goto ao
	}
ap:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto aq
	}
	aX = n
ar:
	cI = m.G1
	if cI == 0 {
		goto as
	}
	O = aX
at:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(r == 3) != 0 {
		goto au
	}
	aY = O
av:
	cN = m.G1
	if cN == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		s = ak
		t = al
		u = J
		v = K
		w = am
		x = L
		y = an
		z = 3
		goto a
	}
	ar = aZ
	goto M
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	cq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = cp
	ao = cs
	ap = cq
	aq = cr
	goto aj
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = R
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aZ = 0
	goto e
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	r = cz
	goto al
am:
	m.StepsLeft = b - 1
	cB = Fn7551(m, 16976865, 26)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		P = n
		Q = aq
		R = 0
		goto b
	}
	g = cB
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8356(m, n, ao, ap, g)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cE = m.G1
	if cE == aV {
		P = n
		Q = g
		R = aV
		goto b
	}
	goto ap
aq:
	aW = 1
	m.StepsLeft = b - 1
	cG = Fn7565(m, g, 16976825, aW)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aW {
		P = n
		Q = g
		R = 2
		goto b
	}
	aX = cG
	goto ar
as:
	cJ = *(*int32)(unsafe.Add(a, _consts[62]))
	O = cJ
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn3997(m, O, g)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		P = O
		Q = g
		R = 3
		goto b
	}
	aY = cL
	goto av
aw:
	aZ = aY
	goto e
N:
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	as = ar
ay:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	a0 = 0
aA:
	if base.B2i32(c6 == 0)|base.B2i32(a0 == 0) != 0 {
		goto aB
	}
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
aE:
	dq = m.G1
	if dq == 1 {
		s = ar
		t = al
		u = J
		v = K
		w = am
		x = L
		y = an
		z = 4
		goto a
	}
	goto O
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	as = c5
	goto ay
aF:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + a1
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = as
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + a1
	goto aE
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a0 = dd
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4134(m, as, 6, 10)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, i, j int32
	var k, Y, Z, aa, ab, aT, aU, aV, aW, aX, aY, aZ, p, a0, a1, K int32
	var ac, L, a2, a3, N, c, q, u, O, a4, a5, l, a6, ad, ae, a7 int32
	var a8, a9, ba, bb, r, bc, bd, be, bf, bg, P, Q, v, s, af, bh int32
	var bi, bj, bk, bl, bm, bn, R, bo, bp, ag, d, bq, ah, br, bs, w int32
	var bt, bu, bv, ai, bw, aj, bx, ak, al, by, bz, bA, bB, bC, bD, t int32
	var bE, bF, bG, am, bH, e, bI, an, ao, S, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, x, bR, bS, bT, bU, bV, bW, bX, bY, ap, aq, bZ, b0, ar int32
	var b1, b2, b3, b4, b5, b6, as, b7, b8, b9, ca, cb, at, au, cc, T int32
	var cd, f, y, z, ce, av, aw, cf, cg, ax, A, B, ch, ay, ci, az int32
	var cj, ck, cl, cm, cn, U, co, cp, cq, C, V, aA, cr, cs, ct, cu int32
	var cv, cw, cx, aB, cy, cz, aC, n, cA, aD, aE, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, W, cL, cM, cN, cO, cP, cQ, X, cR, cS, cT int32
	var aF, D, cU, E, F, G, H, I, J, cV, cW, cX, cY, cZ, c0, h int32
	var c1, c2, c3 int32
	var aG, c4 int64
	o = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	i = l0
	j = l1
	k = l2
	Y = o
	Z = o
	aa = o
	ab = o
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	p = o
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	c = Y
	q = Z
	u = aa
	O = ab
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	l = u
o:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(p == ad) != 0 {
		goto p
	}
	e = q
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	S = i
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	T = S
u:
	cd = m.G1
	if cd == 0 {
		D = T
		goto b
	}
	f = T
	y = e
	z = l
c:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	A = j
	B = k
w:
	ch = m.G1
	if A != 0 {
		goto x
	}
	ay = 1
y:
	if ay != 0 {
		goto z
	}
A:
	cQ = m.G1
	if cQ != 0 {
		goto B
	}
	X = c + 20
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	aF = f
E:
	D = aF
b:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aM
	j = aS
	k = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	goto i
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 28
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	p = aZ
	goto k
l:
	a1 = m.G0
	K = a1 - 48
	m.G0 = K
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ac
	L = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(L+248)))
	if a2 != 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L+244)))
	N = a3
H:
	c = K
	q = N
	u = base.B2i32(N == 2)
	O = L
	goto m
G:
	N = 2
	goto H
n:
	if u != 0 {
		f = i
		y = q
		z = u
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	l = a5
	goto o
p:
	ae = 0
	a7 = m.G1
	if a7 == 2 {
		goto I
	}
	P = q
	Q = l
	v = j
	s = k
	af = ae
J:
	bh = m.G1
	if bh == 2 {
		goto K
	}
	R = ae
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	d = af
N:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(R == ah) != 0 {
		goto O
	}
	w = v
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
R:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(R == 1) != 0 {
		goto S
	}
	aj = s
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		E = i
		F = j
		G = k
		H = q
		I = l
		J = 0
		goto a
	}
	e = am
	goto q
I:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = bc
	Q = bg
	v = bd
	s = be
	af = bf
	goto J
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = al
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	am = 0
	goto d
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	R = bn
	goto L
M:
	bp = m.G0
	ag = bp - 32
	m.G0 = ag
	d = ag
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn5320(m, v, s, 128)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ak = v
		al = 0
		goto e
	}
	w = br
	goto P
Q:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	goto R
S:
	m.StepsLeft = b - 1
	bv = Fn4150(m, 4045, d, 4044, w)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bw = m.G1
	if bw == ai {
		ak = w
		al = ai
		goto e
	}
	aj = bv
	goto T
U:
	m.G0 = d + 32
	am = aj
	goto d
r:
	if e == 10 {
		f = i
		y = e
		z = l
		goto c
	}
	an = 0
	ao = base.B2i32(e&1 == an)
	if ao != an {
		S = ao
		goto s
	}
	if !(e < 0) {
		D = int32(uint32(e) >> 1)
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0 - e>>1
	D = -1
	goto b
t:
	bK = m.G1
	if bK == 2 {
		goto V
	}
	x = e
W:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto X
	}
	ap = 0
Y:
	if base.B2i32(bR == 0)|base.B2i32(ap == 0) != 0 {
		goto Z
	}
	ar = x
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = 1
	cc = m.G1
	if cc == au {
		E = S
		F = j
		G = k
		H = e
		I = l
		J = au
		goto a
	}
	T = at
	goto u
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	x = bQ
	goto W
ac:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aq
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + as
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + as
	at = 0
	goto f
X:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ap = bY
	goto Y
Z:
	aq = 0
	m.StepsLeft = b - 1
	bZ = Fn5926(m, x, aq)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ac
	}
	ar = bZ
	goto aa
ab:
	at = ar
	goto f
v:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	aw = 8
	cf = *(*int32)(unsafe.Add(a, uint32(O+aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cg = *(*int32)(unsafe.Add(a, uint32(f+aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cg
	ax = *(*int32)(unsafe.Add(a, uint32(f+128)))
	A = base.B2i32(ax == 2)
	B = ax
	goto w
x:
	ay = ch
	goto y
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(p == 2) != 0 {
		goto ad
	}
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
ag:
	goto A
ad:
	az = 0
	cj = m.G1
	if cj == 2 {
		goto ah
	}
	C = c
	V = B
	aA = az
ai:
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	aB = az
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	n = aA
am:
	cA = m.G1
	aD = 0
	if base.B2i32(cA == aD)|base.B2i32(aB == aD) != 0 {
		goto an
	}
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
g:
	cO = m.G1
	if cO == 1 {
		E = f
		F = A
		G = B
		H = y
		I = z
		J = 2
		goto a
	}
	goto ae
ah:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	cp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	C = co
	V = cp
	aA = cq
	goto ai
aq:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	goto g
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aB = cx
	goto ak
al:
	cz = m.G0
	aC = cz - 16
	m.G0 = aC
	n = aC
	goto am
an:
	aE = 1
	m.StepsLeft = b - 1
	Fn8228(m, n, V, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aE {
		goto aq
	}
	goto ao
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = c4
	cE = base.I32_div_s(cD, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(cE)
	m.G0 = n + 16
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	goto ag
B:
	X = A
	goto C
D:
	m.StepsLeft = b - 1
	cS = Fn8102(m, f, 3016, X, 2)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		E = f
		F = X
		G = B
		H = y
		I = z
		J = 3
		goto a
	}
	aF = cS
	goto E
F:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, g, C, D, E, ag, ah, ai, aj, ak, al, a9, ba, bb, bc, bd int32
	var be, bf, F, bg, bh, am, r, bi, an, bj, bk, G, bl, s, t, H int32
	var l, n, bm, bn, o, j, bo, ao, ap, bp, I, u, bq, aq, br, J int32
	var K, L, v, bs, ar, k, bt, bu, bv, bw, bx, e, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, p, w, N, q, as, at, au, av, aw, bH, bI int32
	var bJ, bK, bL, bM, bN, x, bO, bP, O, ax, bQ, P, bR, ay, Q, R int32
	var y, S, T, bS, az, aA, bT, bU, h, bV, bW, z, bX, bY, aB, bZ int32
	var b0, b1, b2, b3, b4, b5, U, V, W, b6, b7, b8, b9, ca, cb, f int32
	var cc, cd, ce, cf, cg, aC, aD, aE, aF, aG, aH, X, aI, Y, A, ch int32
	var Z, aJ, aa, B, ci, aK, aL, ab, cj, ac, ad, ae, af, aM, ck, aN int32
	var cl, cm, aO, aP, aQ, aR, aS, aT, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	i = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	g = l0
	C = l1
	D = l2
	E = l3
	ag = i
	ah = i
	ai = i
	aj = i
	ak = i
	al = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	F = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	s = ag
	t = ah
	H = aj
	l = ak
	n = al
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	J = E
	K = t
	L = ai
	v = H
o:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(F == ar) != 0 {
		goto p
	}
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	aE = J
	aF = s
	aG = v
s:
	aH = aE
	X = aF
	aI = K
	Y = L
	A = aG
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	ae = aH
	af = aI
	aM = A
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(F == 1) != 0 {
		goto w
	}
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
z:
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = aZ
	C = a0
	D = a1
	E = a2
	ag = a8
	ah = a3
	ai = a4
	aj = a5
	ak = a6
	al = a7
	goto i
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aT
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aP
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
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
	F = bf
	goto k
l:
	bh = m.G0
	am = bh - 16
	m.G0 = am
	r = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(r+86))))
	an = bi & 32
	if an != 0 {
		goto A
	}
	G = r
B:
	bl = *(*int32)(unsafe.Add(a, uint32(G+8)))
	s = an
	t = G
	H = r
	l = bl
	n = am
	goto m
A:
	bj = *(*int32)(unsafe.Add(a, uint32(r+108)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	G = bk
	goto B
n:
	if l == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t+24)))
	o = bn
	j = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if bo == E {
		goto E
	}
	ao = o + 4
	ap = j + 1
	if l != ap {
		o = ao
		j = ap
		goto D
	}
	I = ao
	u = -1
e:
	bq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = bq - -64
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	J = aq
	K = I
	L = u
	v = br
	goto o
C:
	I = t
	u = -1
	goto e
E:
	bp = base.B2i32(0 <= j)
	if 0 <= j {
		aH = bp
		X = s
		aI = o
		Y = j
		A = H
		goto t
	}
	I = o
	u = j
	goto e
p:
	k = 0
	bt = m.G1
	if bt == 2 {
		goto F
	}
	p = g
	w = v
	N = 16906367
	q = n
	as = k
	at = k
	au = k
	av = k
	aw = k
G:
	bH = m.G1
	if bH == 2 {
		goto H
	}
	x = k
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	Q = as
	R = at
	y = au
	S = av
	T = aw
K:
	bS = m.G1
	az = 0
	if base.B2i32(bS == az)|base.B2i32(x == az) != 0 {
		goto L
	}
	h = q
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	z = w
O:
	bX = m.G1
	if bX == 0 {
		goto P
	}
Q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(x == 1) != 0 {
		goto R
	}
a:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(x == 2) != 0 {
		goto S
	}
T:
	b2 = m.G1
	if b2 == 0 {
		goto b
	}
U:
	b3 = m.G1
	if b3 == 0 {
		goto V
	}
b:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
f:
	cf = m.G1
	if cf == 1 {
		aO = J
		aP = s
		aQ = K
		aR = L
		aS = v
		aT = 0
		goto d
	}
	goto q
F:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 36
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = by
	w = bG
	N = bz
	q = bA
	as = bB
	at = bC
	au = bD
	av = bE
	aw = bF
	goto G
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = W
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 36
	goto f
H:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	x = bN
	goto I
J:
	bP = m.G0
	O = bP - 16
	m.G0 = O
	ax = p + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	bR = Fn5667(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = q
	if P != 6 {
		goto X
	}
	ay = 0
Y:
	Q = P
	R = O
	y = ax
	S = ay
	T = bR
	goto K
X:
	ay = P
	goto Y
L:
	aA = 0
	m.StepsLeft = b - 1
	bT = Fn3992(m, S, T, w, -1, aA, N, q)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		U = w
		V = q
		W = aA
		goto c
	}
	h = bT
	goto M
N:
	switch Q {
	case 0:
		goto U
	default:
		goto b
	case 2:
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = h
	z = base.B2i32(h == 0)
	goto O
P:
	if z != 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4467(m, p, h)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bZ = m.G1
	if bZ == aB {
		U = z
		V = h
		W = aB
		goto c
	}
	goto a
S:
	m.StepsLeft = b - 1
	Fn4161(m, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		U = z
		V = h
		W = 2
		goto c
	}
	goto T
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 6
	goto b
W:
	m.G0 = R + 16
	goto f
r:
	aC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+86))))
	aE = aD
	aF = aD & 32
	aG = aC
	goto s
u:
	Z = 0
	if X == Z {
		ac = Z
		ad = A
		goto g
	}
	aJ = g
	aa = Z
	B = A
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B+108)))
	if ci == aJ {
		ac = aa
		ad = B
		goto g
	}
	aK = aa + 1
	aL = *(*int32)(unsafe.Add(a, uint32(B+104)))
	ab = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86))))
	if cj&32 != 0 {
		aJ = aL
		aa = aK
		B = ab
		goto Z
	}
	ac = aK
	ad = ab
g:
	ae = l - Y
	af = ac
	aM = ad
	goto v
w:
	m.StepsLeft = b - 1
	Fn5423(m, g, C, D, ae, af)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cl = m.G1
	if cl == aN {
		aO = ae
		aP = X
		aQ = af
		aR = Y
		aS = aM
		aT = aN
		goto d
	}
	goto x
y:
	m.G0 = n + 16
	goto z
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, at, au, av, aw, ax, i, ay, az, aA, aB, aC, aD, d, e, I int32
	var S, T, U, aE, aF, aG, aH, aI, aJ, aK, f, aL, aM, V, W, X int32
	var Y, aN, w, x, s, t, aO, aP, Z, aQ, j, y, aR, aa, aS, aT int32
	var g, aU, aV, h, aW, aX, ab, aY, z, aZ, a0, A, a1, ac, a2, a3 int32
	var a4, a5, a6, B, a7, a8, a9, ba, J, K, C, ad, bb, bc, bd, be int32
	var bf, bg, bh, L, bi, bj, D, bk, ae, bl, bm, E, af, bn, N, bo int32
	var ag, bp, bq, ah, ai, aj, br, bs, bt, bu, bv, bw, F, bx, by, bz int32
	var ak, bA, c, bB, al, bC, O, G, H, bD, u, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, P, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var am, bY, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, b8, b9, ca, ao int32
	var cb, ap, aq, Q, ar, as, cc, cd, R, ce, cf, cg, k, l, n, o int32
	var p, q, ch, ci, cj, ck, cl, cm, r, cn, co, cp int32
	v = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	d = l0
	e = l1
	I = l2
	S = v
	T = v
	U = v
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	f = v
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	w = I
	x = S
	s = T
	t = U
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	j = w
	y = x
n:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(f == aa) != 0 {
		goto o
	}
	g = y
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	h = s
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	z = d
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	A = j
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	c = z
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	G = e
	H = A
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	u = G
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	ao = u
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	ap = c
	aq = ao
	Q = H
	ar = g
	as = h
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	R = ap
L:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ay
	e = aD
	I = az
	S = aA
	T = aB
	U = aC
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto j
k:
	aM = m.G0
	V = aM - 16
	m.G0 = V
	W = 4
	X = (I-1)&-4 + W
	Y = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	aN = *(*int32)(unsafe.Add(a, uint32(Y+W)))
	w = X
	x = Y
	s = base.B2i32(uint32(aN) <= uint32(X))
	t = V
	goto l
m:
	if s != 0 {
		ap = d
		aq = e
		Q = w
		ar = x
		as = s
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = aP + w
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	j = Z
	y = aQ
	goto n
o:
	m.StepsLeft = b - 1
	aS = Fn5435(m, d, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		k = d
		l = e
		n = j
		o = y
		p = s
		q = 0
		goto a
	}
	g = aS
	goto p
q:
	aV = *(*int32)(unsafe.Add(a, uint32(j+12)))
	h = aV
	goto r
s:
	m.StepsLeft = b - 1
	aX = Fn5435(m, d, h)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aY = m.G1
	if aY == ab {
		k = d
		l = e
		n = j
		o = g
		p = h
		q = ab
		goto a
	}
	z = aX
	goto t
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	A = a0
	goto v
w:
	ac = 0
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	J = g
	K = z
	C = A
	ad = ac
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	L = ac
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	D = ad
U:
	bk = m.G1
	ae = 0
	if base.B2i32(bk == ae)|base.B2i32(L == ae) != 0 {
		goto V
	}
	E = D
W:
	if C != 0 {
		goto X
	}
	af = 0
Y:
	bn = m.G1
	if bn != 0 {
		goto Z
	}
	N = af
aa:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		k = z
		l = e
		n = A
		o = g
		p = h
		q = 2
		goto a
	}
	c = ak
	goto x
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	J = a7
	K = ba
	C = a8
	ad = a9
	goto Q
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ak = 0
	goto c
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	L = bh
	goto S
T:
	bj = *(*int32)(unsafe.Add(a, _consts[64]))
	D = bj
	goto U
V:
	m.StepsLeft = b - 1
	bl = Fn6068(m, D)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ah = C
		ai = D
		aj = 0
		goto d
	}
	E = bl
	goto W
X:
	af = 6
	goto Y
Z:
	N = C
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6816(m, E, J, K, N)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bp = m.G1
	if bp == ag {
		ah = N
		ai = E
		aj = ag
		goto d
	}
	goto ac
ad:
	ak = E
	goto c
y:
	al = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if al < 0 {
		goto ae
	}
	O = al
af:
	G = base.B2i32(O&64 == 0)
	H = O
	goto z
ae:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
e:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	O = bC
	goto af
A:
	if G != 0 {
		ao = G
		goto H
	}
	u = base.B2i32(c == 0)
	goto B
C:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bF&8 != 0 {
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = c
		l = u
		n = H
		o = g
		p = h
		q = 3
		goto a
	}
	goto b
F:
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	P = c
ah:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	am = 0
aj:
	if base.B2i32(bQ == 0)|base.B2i32(am == 0) != 0 {
		goto ak
	}
al:
	bZ = m.G1
	if bZ == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		k = c
		l = u
		n = H
		o = g
		p = h
		q = 4
		goto a
	}
	goto G
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = bP
	goto ah
am:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + an
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = P
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + an
	goto f
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	am = bX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn6630(m, P)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto am
	}
	goto al
I:
	m.G0 = t + 16
	m.StepsLeft = b
	return c
K:
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	cd = *(*int32)(unsafe.Add(a, _consts[63]))
	R = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16891188, t)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = R
		l = aq
		n = Q
		o = ar
		p = as
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cn, co, cp, cq, cr, o, cs, ct, cu, cv, cw, l, A, aa, ab int32
	var ac, cx, cy, cz, cA, cB, cC, cD, d, cE, a7, n, cF, cG, cH, cI int32
	var cJ, p, cK, cL, cM, cN, cO, a8, a9, ba, ad, B, cP, cQ, cR, cS int32
	var cT, cU, cV, C, cW, cX, bb, cY, cZ, q, D, E, c0, bc, c1, bd int32
	var c2, c3, ae, c4, F, c5, be, G, c6, c7, bf, c8, r, c9, bg, bh int32
	var af, ag, da, db, dc, bi, dd, bj, de, ah, ai, aj, ak, df, dg, dh int32
	var di, dj, dk, s, dl, dm, dn, bk, do, c, dp, bl, dq, dr, bm, al int32
	var H, ds, am, t, dt, an, bn, du, dv, ao, bo, dw, dx, ap, bp, dy int32
	var dz, bq, I, dA, aq, br, J, e, dB, dC, bs, dD, bt, dE, bu, ar int32
	var K, dF, bv, f, bw, dG, L, dH, bx, dI, by, as, N, dJ, at, u int32
	var dK, au, bz, dL, dM, av, bA, dN, dO, aw, bB, dP, dQ, bC, O, dR int32
	var ax, bD, dS, dT, bE, ay, P, dU, az, v, dV, aA, bF, dW, dX, aB int32
	var bG, dY, dZ, aC, bH, d0, d1, bI, Q, d2, aD, bJ, R, d3, bK, d4 int32
	var d5, d6, d7, d8, aE, d9, ea, eb, aF, aG, bL, ec, ed, ee, ef, eg int32
	var eh, ei, bM, ej, ek, S, T, aH, el, bN, bO, em, en, bP, eo, ep int32
	var eq, er, es, et, eu, aI, ev, ew, ex, bQ, ey, aJ, ez, aK, bR, bS int32
	var aL, eA, aM, eB, aN, eC, aO, bT, eD, eE, aP, eF, eG, bU, aQ, bV int32
	var eH, eI, bW, U, eJ, bX, bY, aR, aS, eK, bZ, eL, eM, eN, eO, eP int32
	var aT, eQ, eR, eS, V, aU, b0, eT, eU, eV, eW, eX, eY, eZ, b1, e0 int32
	var e1, aV, e2, b2, b3, e3, e4, b4, e5, e6, e7, e8, e9, fa, fb, aW int32
	var fc, fd, fe, b5, ff, b6, w, x, fg, b7, fh, fi, fj, fk, fl, aX int32
	var fm, fn, fo, aY, aZ, b8, fp, fq, fr, fs, ft, fu, fv, b9, fw, fx int32
	var W, X, a0, fy, ca, cb, fz, fA, cc, fB, fC, fD, fE, fF, fG, fH int32
	var a1, fI, fJ, fK, cd, fL, a2, fM, ce, cf, fN, fO, fP, fQ, fR, a3 int32
	var fS, fT, fU, Y, a4, cg, fV, fW, fX, fY, fZ, f0, f1, ch, f2, f3 int32
	var a5, f4, ci, cj, f5, f6, ck, f7, f8, f9, ga, gb, gc, gd, a6, ge int32
	var gf, gg, cl, gh, Z, gi, gj, gk, cm, gl, g, h, i, j, k, gm int32
	var gn, gp, gq, gr, gs, y, gt, gu, gv int32
	z = 0
	cn = m.G1
	if cn == 2 {
		goto p
	}
	l = l0
	A = l1
	aa = z
	ab = z
	ac = z
q:
	cx = m.G1
	if cx == 2 {
		goto r
	}
	d = z
s:
	cE = m.G1
	a7 = 0
	if base.B2i32(cE == a7)|base.B2i32(d == a7) != 0 {
		goto t
	}
	c = ab
u:
	dp = m.G1
	if dp == 0 {
		goto v
	}
	J = aa
	e = ac
w:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	bt = J
y:
	dE = m.G1
	if dE == 0 {
		goto z
	}
	ar = l
	K = bt
A:
	dF = m.G1
	if K != 0 {
		goto B
	}
	bv = 1
C:
	if bv != 0 {
		goto D
	}
	bS = ar
	aL = K
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	aR = bS
	aS = aL
G:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	b6 = aR
I:
	w = aS
	x = b6
c:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	a2 = x
K:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	Z = a2
M:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	cm = Z
O:
	gl = m.G1
	if gl == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = cs
	A = cw
	aa = ct
	ab = cu
	ac = cv
	goto q
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = k
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 20
	m.StepsLeft = b
	return 0
r:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	d = cD
	goto s
t:
	n = 0
	cF = m.G1
	if cF == 2 {
		goto Q
	}
	a8 = n
	a9 = n
	ba = n
	ad = n
	B = n
R:
	cP = m.G1
	if cP == 2 {
		goto S
	}
	C = n
T:
	cW = m.G1
	if cW == 0 {
		goto U
	}
	q = a8
	D = a9
	E = ba
V:
	c0 = m.G1
	if D != 0 {
		goto W
	}
	bc = 1
X:
	if bc != 0 {
		goto Y
	}
	F = q
Z:
	c5 = m.G1
	if c5 == 0 {
		goto aa
	}
	G = D
ab:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(C == 1) != 0 {
		goto ac
	}
	r = F
ad:
	c9 = m.G1
	if c9 == 0 {
		goto ae
	}
	af = G
	ag = B
af:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(C == 2) != 0 {
		goto ag
	}
	bi = ad
ah:
	dd = m.G1
	if dd == 0 {
		goto ai
	}
aj:
	bj = r
ak:
	de = m.G1
	if de == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	do = m.G1
	if do == 1 {
		g = l
		h = aa
		i = ab
		j = ac
		k = 0
		goto a
	}
	c = bk
	goto u
Q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a8 = cK
	a9 = cL
	ba = cM
	ad = cO
	B = cN
	goto R
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ad
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bk = 0
	goto d
S:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	C = cV
	goto T
U:
	cX = m.G0
	bb = cX - 16
	m.G0 = bb
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	cZ = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	q = cY
	D = base.B2i32(cZ == 0)
	E = bb
	goto V
W:
	bc = c0
	goto X
Y:
	c1 = m.G1
	bd = 0
	if base.B2i32(c1 == bd)|base.B2i32(C == bd) != 0 {
		goto am
	}
	ae = q
an:
	c4 = m.G1
	if c4 == 0 {
		bj = ae
		goto ak
	}
	F = ae
	goto Z
am:
	m.StepsLeft = b - 1
	c2 = Fn4463(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ah = q
		ai = D
		aj = B
		ak = 0
		goto b
	}
	ae = c2
	goto an
aa:
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = be
	G = be
	goto ab
ac:
	m.StepsLeft = b - 1
	c7 = Fn4462(m, G, F, 7, 24)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c8 = m.G1
	if c8 == bf {
		ah = F
		ai = G
		aj = B
		ak = bf
		goto b
	}
	r = c7
	goto ad
ae:
	bg = r + 20
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = r + 12
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	af = bg
	ag = bh
	goto af
ag:
	m.StepsLeft = b - 1
	db = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ah = r
		ai = af
		aj = ag
		ak = 2
		goto b
	}
	bi = db
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bi
	goto aj
al:
	m.G0 = E + 16
	bk = bj
	goto d
v:
	bl = A + 84
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	dr = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bm = 4
	al = *(*int32)(unsafe.Add(a, uint32(dq+dr<<2-bm)))
	H = 0
	ds = m.G0
	am = ds - 16
	if 174 < uint32(al) {
		goto ao
	}
	t = al
ap:
	if t == 0 {
		aq = H
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(dt) <= uint32(t) {
		aq = H
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	bn = an + 20
	du = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if du&1 == 0 {
		goto aq
	}
	ao = bn
ar:
	bo = int32(uint32(t) >> 9)
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(dw) <= uint32(bo) {
		I = H
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(dx+bo<<2)))
	if ap == 0 {
		I = H
		goto f
	}
	bp = ap + 20
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if dy&1 != 0 {
		goto as
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dz
at:
	I = bq + t&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = am + 12
	if I == 0 {
		goto au
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aq = dA
e:
	br = aq
av:
	J = br
	e = bl
	goto w
ao:
	t = int32(uint32(al) >> (uint(bm) % 32))
	goto ap
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(bn)))
	ao = dv
	goto ar
as:
	bq = bp
	goto at
au:
	br = 0
	goto av
x:
	m.StepsLeft = b - 1
	dC = Fn3077(m, c, J)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dD = m.G1
	if dD == bs {
		g = l
		h = J
		i = c
		j = e
		k = bs
		goto a
	}
	bt = dC
	goto y
z:
	bu = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ar = bu
	K = base.B2i32(bu == 0)
	goto A
B:
	bv = dF
	goto C
D:
	f = ar
	bw = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto ax
	}
	R = bw
ay:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 2) != 0 {
		goto az
	}
	aJ = R
aA:
	ez = m.G1
	if ez == 0 {
		goto aB
	}
	bR = f
aC:
	bS = bR
	aL = aJ
	goto E
ax:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if L != 37 {
		goto aD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bE = 4
	ay = *(*int32)(unsafe.Add(a, uint32(dS+dT<<2-bE)))
	P = 0
	dU = m.G0
	az = dU - 16
	if 174 < uint32(ay) {
		goto aE
	}
	v = ay
aF:
	if v == 0 {
		aD = P
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(dV) <= uint32(v) {
		aD = P
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	bF = aA + 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aA+16))))
	if dW&1 == 0 {
		goto aG
	}
	aB = bF
aH:
	bG = int32(uint32(v) >> 9)
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(dY) <= uint32(bG) {
		Q = P
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(dZ+bG<<2)))
	if aC == 0 {
		Q = P
		goto h
	}
	bH = aC + 20
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+16))))
	if d0&1 != 0 {
		goto aI
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = d1
aJ:
	Q = bI + v&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = az + 12
	if Q == 0 {
		goto aK
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aD = d2
g:
	bJ = aD
aL:
	R = bJ
	goto ay
aD:
	if L != 42 {
		aR = f
		aS = L
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A+84)))
	bx = 16
	dI = *(*int32)(unsafe.Add(a, uint32(f+bx)))
	by = 4
	as = *(*int32)(unsafe.Add(a, uint32(dH+dI<<2-by)))
	N = 0
	dJ = m.G0
	at = dJ - bx
	if 174 < uint32(as) {
		goto aM
	}
	u = as
aN:
	if u == 0 {
		ax = N
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(dK) <= uint32(u) {
		ax = N
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	bz = au + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dL&1 == 0 {
		goto aO
	}
	av = bz
aP:
	bA = int32(uint32(u) >> 9)
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(dN) <= uint32(bA) {
		O = N
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(dO+bA<<2)))
	if aw == 0 {
		O = N
		goto j
	}
	bB = aw + 20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if dP&1 != 0 {
		goto aQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dQ
aR:
	O = bC + u&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = at + 12
	if O == 0 {
		goto aS
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ax = dR
i:
	bD = ax
aT:
	w = L
	x = bD
	goto c
aM:
	u = int32(uint32(as) >> (uint(by) % 32))
	goto aN
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = dM
	goto aP
aQ:
	bC = bB
	goto aR
aS:
	bD = 0
	goto aT
aE:
	v = int32(uint32(ay) >> (uint(bE) % 32))
	goto aF
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(bF)))
	aB = dX
	goto aH
aI:
	bI = bH
	goto aJ
aK:
	bJ = 0
	goto aL
az:
	bK = 0
	d4 = m.G1
	if d4 == 2 {
		goto aU
	}
	aF = c
	aG = R
	bL = bK
aV:
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	bM = bK
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	T = aG
	aH = bL
aZ:
	el = m.G1
	bN = 0
	if base.B2i32(el == bN)|base.B2i32(bM == bN) != 0 {
		goto a0
	}
	bP = T
a1:
	eo = m.G1
	if eo == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		g = f
		h = R
		i = c
		j = e
		k = 2
		goto a
	}
	aJ = bQ
	goto aA
aU:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ea = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = d9
	aG = ea
	bL = eb
	goto aV
a3:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bQ = 0
	goto k
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bM = ei
	goto aX
aY:
	ek = m.G0
	S = ek - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aG
	T = S + 12
	aH = S
	goto aZ
a0:
	bO = 1
	m.StepsLeft = b - 1
	em = Fn3084(m, bO, T, aF)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bO {
		goto a3
	}
	bP = em
	goto a1
a2:
	m.G0 = aH + 16
	bQ = bP
	goto k
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aK != 0 {
		f = aK
		bw = aJ
		goto aw
	}
	bR = aK
	goto aC
F:
	aM = 0
	eB = m.G0
	aN = eB - 16
	eC = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(eC) <= 154 {
		bX = aM
		goto a4
	}
	aO = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	bT = aO + 20
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	if eD&1 == 0 {
		goto a5
	}
	aP = bT
a6:
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(eF) <= 0 {
		U = aM
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	bU = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(eG+bU)))
	if aQ == bU {
		U = aM
		goto l
	}
	bV = aQ + 20
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if eH&1 != 0 {
		goto a7
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eI
a8:
	U = bW + 1240
l:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aN + 12
	if U == 0 {
		goto a9
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bX = eJ
a4:
	bY = bX
ba:
	w = aL
	x = bY
	goto c
a5:
	eE = *(*int32)(unsafe.Add(a, uint32(bT)))
	aP = eE
	goto a6
a7:
	bW = bV
	goto a8
a9:
	bY = 0
	goto ba
H:
	bZ = 0
	eL = m.G1
	if eL == 2 {
		goto bb
	}
	V = 16957738
	aU = 3
	b0 = bZ
bc:
	eT = m.G1
	if eT == 2 {
		goto bd
	}
	b1 = bZ
be:
	e0 = m.G1
	if e0 == 0 {
		goto bf
	}
	aV = b0
bg:
	e2 = m.G1
	b2 = 0
	if base.B2i32(e2 == b2)|base.B2i32(b1 == b2) != 0 {
		goto bh
	}
	b4 = V
bi:
	e5 = m.G1
	if e5 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		g = aR
		h = aS
		i = c
		j = e
		k = 3
		goto a
	}
	b6 = b5
	goto I
bb:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 12
	eP = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	V = eQ
	aU = eR
	b0 = eS
	goto bc
bk:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b3
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = V
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	b5 = 0
	goto m
bd:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	b1 = eZ
	goto be
bf:
	e1 = *(*int32)(unsafe.Add(a, _consts[17]))
	aV = e1
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	e3 = Fn7552(m, aV, V, aU, b3)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bk
	}
	b4 = e3
	goto bi
bj:
	b5 = b4
	goto m
J:
	b7 = 0
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	aY = c
	aZ = x
	b8 = b7
bm:
	fp = m.G1
	if fp == 2 {
		goto bn
	}
	b9 = b7
bo:
	fw = m.G1
	if fw == 0 {
		goto bp
	}
	X = aZ
	a0 = b8
bq:
	fy = m.G1
	ca = 0
	if base.B2i32(fy == ca)|base.B2i32(b9 == ca) != 0 {
		goto br
	}
	cc = X
bs:
	fB = m.G1
	if fB == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		g = x
		h = w
		i = c
		j = e
		k = 4
		goto a
	}
	a2 = cd
	goto K
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aX)))
	fn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = fm
	aZ = fn
	b8 = fo
	goto bm
bu:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	cd = 0
	goto n
bn:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	b9 = fv
	goto bo
bp:
	fx = m.G0
	W = fx - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aZ
	X = W + 12
	a0 = W
	goto bq
br:
	cb = 1
	m.StepsLeft = b - 1
	fz = Fn3084(m, cb, X, aY)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cb {
		goto bu
	}
	cc = fz
	goto bs
bt:
	m.G0 = a0 + 16
	cd = cc
	goto n
L:
	ce = 2
	cf = 0
	fN = m.G1
	if fN == ce {
		goto bv
	}
	Y = 16945407
	a4 = ce
	cg = cf
bw:
	fV = m.G1
	if fV == 2 {
		goto bx
	}
	ch = cf
by:
	f2 = m.G1
	if f2 == 0 {
		goto bz
	}
	a5 = cg
bA:
	f4 = m.G1
	ci = 0
	if base.B2i32(f4 == ci)|base.B2i32(ch == ci) != 0 {
		goto bB
	}
	ck = Y
bC:
	f7 = m.G1
	if f7 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gh = m.G1
	if gh == 1 {
		g = a2
		h = w
		i = c
		j = e
		k = 5
		goto a
	}
	Z = cl
	goto M
bv:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	fT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	Y = fS
	a4 = fT
	cg = fU
	goto bw
bE:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cj
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	cl = 0
	goto o
bx:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ch = f1
	goto by
bz:
	f3 = *(*int32)(unsafe.Add(a, _consts[17]))
	a5 = f3
	goto bA
bB:
	cj = 0
	m.StepsLeft = b - 1
	f5 = Fn7552(m, a5, Y, a4, cj)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bE
	}
	ck = f5
	goto bC
bD:
	cl = ck
	goto o
N:
	m.StepsLeft = b - 1
	gj = Fn3107(m, c, Z)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = Z
		h = w
		i = c
		j = e
		k = 6
		goto a
	}
	cm = gj
	goto O
P:
	m.StepsLeft = b
	return cm
}
func Fn5646(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var I, ap, aq, ar, as, at, z, au, av, g, J, aw, ax, ay, az, aA int32
	var aB, aC, A, aD, B, aE, p, aF, K, aG, L, aH, aI, b, aJ, i int32
	var N, O, P, v, h, c, Q, q, R, aK, aL, aM, r, s, w, x int32
	var C, S, T, U, V, W, aN, j, k, l, n, D, aO, aP, X, aQ int32
	var d, aR, o, Y, Z, aa, E, aS, aT, ab, ac, aU, aV, aW, aX, aY int32
	var aZ, F, a0, a1, a2 int32
	var a3, ad, ae, y, af, G, t, a4, a5, ag, a6, ah, ai, e, u, a7 int64
	var a8, aj, a9, ak, al, H, am, an, ao int64
	I = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	g = l0
	J = I
	ad = 0
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	A = I
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	B = J
	y = ad
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	p = B
	G = y
m:
	aF = m.G1
	if p != 0 {
		goto n
	}
	K = 1
o:
	if K != 0 {
		goto p
	}
	D = p
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(A == 1) != 0 {
		goto r
	}
	d = D
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	al = G
u:
	E = d
	H = al
b:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	an = H
w:
	ao = an
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = au
	J = av
	ad = a3
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ac
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = G
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = f
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	A = aC
	goto i
j:
	ae = *(*int64)(unsafe.Add(a, uint32(g+16)))
	B = base.B2i32(ae&1 == 0)
	y = ae
	goto k
l:
	if B != 0 {
		ao = y
		goto x
	}
	af = y & 12288
	p = base.B2i32(af == 0)
	G = af
	goto m
n:
	K = aF
	goto o
p:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(A == L) != 0 {
		goto z
	}
	b = p
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	D = b
	goto q
z:
	m.StepsLeft = f - 1
	aH = Fn4592(m, 40)
	a = m.M
	f = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		ab = p
		ac = 0
		goto c
	}
	b = aH
	goto A
B:
	t = *(*int64)(unsafe.Add(a, uint32(g+16)))
	i = base.I32_wrap_i64(t)
	if i&1 == 0 {
		goto C
	}
	a6 = int64(uint64(t) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(i) >> 24)
	N = 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(int64(uint64(t)>>32)) & N
	O = base.I32_wrap_i64(int64(uint64(t)>>40)) & N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(i)>>8) & 65535
	ah = t & 16384
	if ah == 0 {
		goto D
	}
	P = O - 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	ai = ah
F:
	v = b + 24
	h = 0
	e = *(*int64)(unsafe.Add(a, uint32(g+16)))
	c = base.I32_wrap_i64(e)
	if e&1 == 0 {
		goto G
	}
	Q = g + 17
H:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if c&1 == 0 {
		goto I
	}
	w = base.I32_wrap_i64(int64(uint64(e)>>48)) & 255
	if q&16 != 0 {
		goto J
	}
	x = h
K:
	C = int32(uint32(c)>>1) & 127
	if q&32 == 0 {
		j = h
		k = x
		l = w
		n = C
		goto a
	}
	S = base.I32_wrap_i64(int64(uint64(e) >> 8))
	T = base.I32_wrap_i64(int64(uint64(e)>>56)) + int32(uint32(c)>>24) + base.I32_wrap_i64(int64(uint64(e)>>32))&255 + int32(uint32(S)>>2)&1
	if S&16 == 0 {
		j = T
		k = x
		l = w
		n = C
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(e)>>48))&255 + T + 1
	k = x
	l = w
	n = C
a:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	E = b
	H = ai
	goto b
C:
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ai = ag
	goto F
D:
	P = 0
	goto E
G:
	Q = c
	goto H
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c+36)))
	j = aN
	k = W
	l = r
	n = s
	goto a
L:
	U = 32
	V = *(*int32)(unsafe.Add(a, uint32(c+U)))
	if q&U == 0 {
		j = h
		k = V
		l = r
		n = s
		goto a
	}
	W = V
	goto d
I:
	if c == -24 {
		r = h
		s = 0
		goto e
	}
	R = 0
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aK&48 == R {
		r = h
		s = R
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = aL
	s = aM
e:
	if q&16 != 0 {
		goto L
	}
	if q&32 != 0 {
		W = h
		goto d
	}
	j = h
	k = h
	l = r
	n = s
	goto a
J:
	x = base.I32_wrap_i64(int64(uint64(e)>>56)) + int32(uint32(c)>>24) + base.I32_wrap_i64(int64(uint64(e)>>32))&255 + int32(uint32(c)>>10)&1 + w
	goto K
r:
	m.StepsLeft = f - 1
	aP = Fn4592(m, 24)
	a = m.M
	f = m.StepsLeft
	X = 1
	aQ = m.G1
	if aQ == X {
		ab = D
		ac = X
		goto c
	}
	d = aP
	goto s
t:
	u = *(*int64)(unsafe.Add(a, uint32(g+16)))
	o = base.I32_wrap_i64(u)
	if o&1 == 0 {
		goto M
	}
	a9 = int64(uint64(u) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(a9)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(o) >> 24)
	Y = 255
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_wrap_i64(int64(uint64(u)>>32)) & Y
	Z = base.I32_wrap_i64(int64(uint64(u)>>40)) & Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(o)>>8) & 65535
	ak = u & 16384
	if ak == 0 {
		goto N
	}
	aa = Z - 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	al = ak
	goto u
M:
	a7 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a8
	aj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	E = d
	H = aj
	goto b
N:
	aa = 0
	goto O
v:
	am = base.I64_extend_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(g+16))) = am
	an = am
	goto w
y:
	m.StepsLeft = f
	return base.I32_wrap_i64(ao)
}
func Fn5794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, c, d, af int32
	var ag, O, P, aU, aV, aW, aX, aY, aZ, a0, g, a1, a2, ah, ai, a3 int32
	var Q, a4, z, R, h, a5, o, a6, aj, a7, a8, i, a9, ak, al, ba int32
	var bb, A, am, bc, p, S, B, e, bd, be, j, q, bf, bg, an, bh int32
	var C, bi, bj, D, E, T, bk, bl, bm, bn, bo, bp, ao, bq, br, F int32
	var U, bs, bt, bu, bv, bw, bx, by, bz, ap, bA, bB, aq, bC, bD, bE int32
	var bF, bG, bH, bI, ar, bJ, bK, bL, as, bM, at, bN, bO, au, av, V int32
	var bP, aw, bQ, G, H, bR, I, bS, bT, bU, bV, bW, J, bX, bY, bZ int32
	var b0, K, W, X, Y, b1, b2, b3, b4, b5, b6, b7, Z, b8, b9, L int32
	var ca, ax, ay, cb, cc, r, cd, ce, cf, cg, aa, ab, ac, ch, ci, az int32
	var cj, aA, ck, aB, aC, aD, aE, aF, cl, cm, cn, co, cp, cq, N, cr int32
	var cs, ct, aG, cu, s, cv, cw, ad, ae, cx, cy, cz, aH, cA, cB, aI int32
	var k, cC, t, u, v, w, x, y, cD, cE, cF, cG, cH, cI, l, cJ int32
	var cK, cL int32
	_ = cy
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	c = l0
	d = l1
	af = n
	ag = n
	O = n
	P = n
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	g = n
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	R = af
	h = ag
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	o = R
p:
	a6 = m.G1
	aj = 0
	if base.B2i32(a6 == aj)|base.B2i32(g == aj) != 0 {
		goto q
	}
	i = c
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	p = i
	S = o
	B = O
	e = P
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	j = S
	q = B
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	C = p
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	D = C
	E = j
	T = q
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	at = D
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
D:
	au = at
	av = E
	V = T
E:
	bP = m.G1
	if bP == 0 {
		goto F
	}
	G = au
	H = av
G:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	s = H
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	ad = G
	ae = d
K:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	aH = s
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	aI = aH
P:
	k = aI
a:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aO
	d = aT
	af = aP
	ag = aQ
	O = aR
	P = aS
	goto j
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	m.StepsLeft = b
	return 0
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto l
m:
	a2 = m.G0
	ah = a2 - 16
	m.G0 = ah
	if c&3 != 0 {
		goto R
	}
	ai = c
S:
	if ai == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = a3 & 31
	if 20 < uint32(Q) {
		goto c
	}
	if int32(1)<<(uint(Q)%32)&1050720 != 0 {
		goto U
	}
	if Q != 12 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a4&-2 != 17965872 {
		goto c
	}
	z = 1
d:
	R = z
	h = ah
	goto n
R:
	ai = 0
	goto S
T:
	z = base.B2i32(c&255 == 14)
	goto d
c:
	z = 0
	goto d
U:
	z = 1
	goto d
o:
	if R != 0 {
		o = 2
		goto p
	}
	k = 2
	goto a
q:
	m.StepsLeft = b - 1
	a7 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = c
		u = d
		v = o
		w = O
		x = P
		y = 0
		goto b
	}
	i = a7
	goto r
s:
	if i <= 0 {
		k = o
		goto a
	}
	ak = 0
	if i < ak {
		A = ak
		goto e
	}
	al = i & 16777215
	ba = *(*int32)(unsafe.Add(a, _consts[15]))
	if ba <= al {
		A = 0
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[16])))
	A = bb
e:
	if A == 0 {
		k = o
		goto a
	}
	switch i - 1 {
	case 0:
		goto V
	case 1:
		k = 0
		goto a
	default:
	}
	am = d + 131
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	p = d + 80
	S = am
	B = base.B2i32(bc != 1)
	e = A
	goto t
V:
	k = 6
	goto a
u:
	if B != 0 {
		D = p
		E = S
		T = B
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = be
	q = h + 12
	goto v
w:
	m.StepsLeft = b - 1
	bg = Fn7464(m, p, j, q)
	a = m.M
	b = m.StepsLeft
	an = 1
	bh = m.G1
	if bh == an {
		t = p
		u = d
		v = j
		w = q
		x = e
		y = an
		goto b
	}
	C = bg
	goto x
y:
	bj = base.B2i32(C == 0)
	if C == 0 {
		au = bj
		av = j
		V = q
		goto E
	}
	aH = j
	goto N
A:
	bl = m.G1
	if bl == 2 {
		goto W
	}
	F = D
	U = 1
X:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	ap = 0
Z:
	if base.B2i32(bs == 0)|base.B2i32(ap == 0) != 0 {
		goto aa
	}
	aq = F
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		t = D
		u = d
		v = E
		w = T
		x = e
		y = 2
		goto b
	}
	at = as
	goto B
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	br = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	F = bq
	U = br
	goto X
ad:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	as = 0
	goto f
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = bz
	goto Z
aa:
	m.StepsLeft = b - 1
	bA = Fn7450(m, F, 18082744, U)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ad
	}
	aq = bA
	goto ab
ac:
	as = aq
	goto f
C:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bO)
	goto D
F:
	aw = e + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = aw
	H = bQ
	goto G
H:
	I = 0
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	K = H
	W = I
	X = I
	Y = I
af:
	b1 = m.G1
	if b1 == 2 {
		goto ag
	}
	Z = I
ah:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
	L = K
aj:
	ca = m.G1
	ax = 0
	if base.B2i32(ca == ax)|base.B2i32(Z == ax) != 0 {
		goto ak
	}
al:
	cc = m.G1
	if cc == 0 {
		goto am
	}
	r = L
an:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	aa = W
	ab = X
	ac = Y
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(Z == 1) != 0 {
		goto aq
	}
	aA = r
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cu = m.G1
	if cu == 1 {
		t = G
		u = d
		v = H
		w = V
		x = e
		y = 3
		goto b
	}
	s = aG
	goto I
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bX
	W = b0
	X = bY
	Y = bZ
	goto af
h:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aF
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aG = 0
	goto g
ag:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Z = b7
	goto ah
ai:
	if K != 0 {
		r = K
		goto an
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	L = b9
	goto aj
ak:
	ay = 0
	m.StepsLeft = b - 1
	Fn3993(m, L, 16845420, ay)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aB = L
		aC = W
		aD = X
		aE = Y
		aF = ay
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ce = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	cf = Fn9840(m, r)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, _consts[21]))
	aa = cf
	ab = cg
	ac = ce
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn7527(m, ac, r, aa, ab)
	a = m.M
	b = m.StepsLeft
	az = 1
	cj = m.G1
	if cj == az {
		aB = r
		aC = aa
		aD = ab
		aE = ac
		aF = az
		goto h
	}
	aA = ci
	goto ar
as:
	aG = aA
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = cw
	ae = d + 80
	goto K
L:
	m.StepsLeft = b - 1
	cy = Fn7467(m, ae, ad, s)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		t = ad
		u = ae
		v = s
		w = V
		x = e
		y = 4
		goto b
	}
	goto M
O:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = cB
	goto P
Q:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
}
func Fn5929(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, V, W, X, Y, aP int32
	var aQ, aR, aS, aT, aU, aV, f, aW, aX, Z, g, c, F, d, aY, o int32
	var aZ, a0, h, a1, a2, p, q, a3, aa, ab, a4, a5, a6, a7, a8, ac int32
	var a9, ba, r, ad, bb, bc, bd, be, bf, bg, bh, ae, bi, bj, O, G int32
	var bk, af, bl, bm, bn, ag, bo, bp, bq, br, bs, bt, bu, ah, bv, bw int32
	var bx, ai, by, H, bz, bA, aj, bB, bC, s, I, J, bD, bE, bF, bG int32
	var bH, bI, ak, bJ, t, bK, bL, bM, bN, bO, bP, bQ, P, bR, al, bS int32
	var bT, bU, bV, Q, bW, am, bX, bY, an, ao, bZ, b0, b1, b2, b3, b4 int32
	var ap, b5, b6, b7, b8, b9, i, u, j, ca, cb, cc, k, cd, aq, ar int32
	var ce, K, L, N, cf, as, at, au, cg, av, ch, ci, cj, ck, cl, aw int32
	var cm, cn, R, S, co, cp, cq, cr, cs, ct, cu, cv, ax, cw, cx, cy int32
	var cz, cA, cB, cC, cD, ay, cE, cF, cG, cH, cI, v, w, x, y, cJ int32
	var cK, cL, cM, cN, cO, z, cP, cQ, cR int32
	var cS, az, e, aA, cT, T, cU, A, aB, aC, aD, U, l, aE, B, aF int64
	var C int64
	var D, cV float64
	_ = bl
	E = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	V = l0
	W = E
	X = E
	Y = E
	az = 0
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	f = E
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	g = X
m:
	c = V
	F = W
	d = Y
	e = az
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto o
	}
	o = F
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	h = o
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	p = h
	q = d
t:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(f == aa) != 0 {
		goto u
	}
	H = c
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	s = H
	I = p
	J = q
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	U = e
D:
	b9 = m.G1
	if b9 == 0 {
		K = s
		L = I
		N = J
		B = U
		goto b
	}
	i = s
	u = I
	j = J
	l = U
c:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	k = i
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	ar = u
H:
	ce = m.G1
	if ce != 0 {
		goto I
	}
	aE = base.I64_extend_i32_s(k >> 1)
J:
	K = k
	L = ar
	N = j
	B = aE
b:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	as = K
	at = L
	au = N
	aF = B
L:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cI = m.G1
	if cI == 0 {
		goto O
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
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	V = aL
	W = aM
	X = aN
	Y = aO
	az = cS
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = y
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	m.StepsLeft = b
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto k
l:
	aX = m.G0
	Z = aX - 48
	m.G0 = Z
	g = Z
	goto m
o:
	if c == 2 {
		as = c
		at = F
		au = d
		aF = e
		goto L
	}
	if c&1 == 0 {
		o = base.B2i32(c == 0)
		goto p
	}
	K = c
	L = F
	N = d
	B = base.I64_extend_i32_s(c >> 1)
	goto b
q:
	if o != 0 {
		i = c
		u = o
		j = d
		l = e
		goto c
	}
	if c&2 != 0 {
		i = c
		u = o
		j = d
		l = e
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	h = a0&31 - 4
	goto r
s:
	switch h {
	case 0:
	default:
		i = c
		u = h
		j = d
		l = e
		goto c
	case 6:
		s = c
		I = h
		J = d
		goto B
	}
	D = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(D, float64(1.8446744073709552e+19)) == 0 {
		goto d
	}
	if base.F64_ge(D, float64(-9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto P
	}
	aA = base.I64_trunc_sat_f64_s(D)
Q:
	K = c
	L = h
	N = d
	B = aA
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	p = a2
	q = g + 16
	goto t
P:
	aA = base.I64_trunc_sat_f64_u(D)
	goto Q
u:
	ab = 0
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	r = q
	ad = ab
S:
	bb = m.G1
	if bb == 2 {
		goto T
	}
	ae = ab
U:
	bi = m.G1
	if bi == 0 {
		goto V
	}
	G = ad
W:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		v = c
		w = p
		x = q
		C = e
		y = 0
		goto a
	}
	H = ai
	goto v
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = a9
	ad = ba
	goto S
aa:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = r
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = G
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	ai = 0
	goto e
T:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = bh
	goto U
V:
	bj = m.G0
	O = bj - 16
	m.G0 = O
	cV = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(O))) = cV
	G = O
	goto W
X:
	m.StepsLeft = b - 1
	bl = Fn7444(m, r, 24, 16863056, G)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto aa
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	ag = Fn9833(m, r, 32)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto ab
	}
ac:
	m.G0 = G + 16
	ai = r
	goto e
ab:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bo)
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16858909, g)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bB = m.G1
	if bB == aj {
		v = H
		w = p
		x = q
		C = e
		y = aj
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	t = s
	T = 0
ae:
	bK = m.G1
	if bK == 2 {
		goto af
	}
	P = 0
ag:
	bR = m.G1
	al = 0
	if base.B2i32(bR == al)|base.B2i32(P == al) != 0 {
		goto ah
	}
	A = T
ai:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
	Q = t
ak:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 1) != 0 {
		goto al
	}
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		v = s
		w = I
		x = J
		C = e
		y = 2
		goto a
	}
	U = aD
	goto D
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	cT = *(*int64)(unsafe.Add(a, uint32(ak)+4))
	t = bJ
	T = cT
	goto ae
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ao
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aD = 0
	goto f
af:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	P = bQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cU = Fn3296(m, t, 16858976)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		an = t
		aC = T
		ao = 0
		goto g
	}
	A = cU
	goto ai
aj:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bU&32 != 0 {
		goto ao
	}
	if 9223372036854775808 < uint64(A) {
		goto ap
	}
	aB = 0 - A
aq:
	aD = aB
	goto f
ap:
	bV = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = bV
	goto ak
ao:
	aB = A
	goto aq
al:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16858953, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bX = m.G1
	if bX == am {
		an = Q
		aC = A
		ao = am
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	cb = Fn6098(m, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = i
		w = u
		x = j
		C = l
		y = 3
		goto a
	}
	k = cb
	goto F
G:
	aq = base.B2i32(k&1 == 0)
	if k&1 == 0 {
		c = k
		F = aq
		d = j
		e = l
		goto n
	}
	ar = aq
	goto H
I:
	aE = l
	goto J
K:
	m.G0 = g + 48
	m.StepsLeft = b
	return B
M:
	av = 2
	ch = m.G1
	if ch == av {
		goto ar
	}
	R = av
	S = 16829761
as:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto at
	}
	ax = 0
au:
	if base.B2i32(co == 0)|base.B2i32(ax == 0) != 0 {
		goto av
	}
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 1 {
		v = as
		w = at
		x = au
		C = aF
		y = 4
		goto a
	}
	goto N
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aw)))
	cn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	R = cm
	S = cn
	goto as
az:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	goto ay
at:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ax = cv
	goto au
av:
	m.StepsLeft = b - 1
	Fn4037(m, R, S, 16863268)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, a1, n, f int32
	var c, o, I, ac, ad, a2, a3, a4, a5, a6, a7, a8, p, a9, ba, ae int32
	var e, q, bb, af, h, ag, ah, bc, ai, j, d, bd, be, bf, bg, bh int32
	var aj, ak, bi, r, J, bj, al, am, an, ao, K, ap, L, s, t, u int32
	var aq, bk, ar, as, v, bl, w, N, bm, at, bn, bo, x, O, bp, bq int32
	var br, bs, bt, au, av, bu, y, P, bv, aw, ax, ay, az, Q, aA, R int32
	var z, A, B, aB, bw, aC, aD, aE, S, aF, T, U, bx, C, aG, aH int32
	var aI, by, aJ, k, D, E, bz, aK, V, F, bA, bB, G, H, bC, aL int32
	var bD, bE, aM, aN, aO, aP, bF, bG, W, bH, bI, bJ, X, Y, Z, aa int32
	var ab, bK, bL, bM, bN, bO, bP, i, bQ, bR, bS int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	n = l0
	f = l1
	c = l2
	o = l3
	I = l
	ac = l
	ad = l
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	p = l
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	e = ac
	q = ad
j:
	bb = m.G1
	if q != 0 {
		goto k
	}
	af = 1
l:
	if af == 0 {
		k = n
		D = I
		E = q
		goto a
	}
	h = n
	ag = I
	ah = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	j = ag
	d = ah
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	w = h
	N = j
q:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(p == at) != 0 {
		goto r
	}
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	x = w
	O = N
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	aF = O
w:
	T = x
	U = aF
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	aH = T
	aI = d
z:
	by = m.G1
	if by != 0 {
		goto A
	}
	aJ = f
B:
	k = aJ
	D = U
	E = aI
a:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	aK = k
	V = D
	F = E
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	G = aK
	H = f
F:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	aM = G
	aN = H
	aO = V
	aP = F
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	W = aM
L:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(p == 2) != 0 {
		goto M
	}
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = aV
	f = aW
	c = aX
	o = aY
	I = a1
	ac = aZ
	ad = a0
	goto f
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ab
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
	m.StepsLeft = b
	return 0
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	p = a8
	goto h
i:
	ba = m.G0
	ae = ba - 32
	m.G0 = ae
	e = ae
	q = base.B2i32(uint32(f) <= uint32(n))
	goto j
k:
	af = bb
	goto l
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	j = ai - 33
	d = ai
	goto o
p:
	switch j {
	case 0:
		goto P
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28:
		k = h
		D = j
		E = d
		goto a
	case 27, 29:
		x = h
		O = j
		goto u
	default:
	}
	if d != 95 {
		k = h
		D = j
		E = d
		goto a
	}
P:
	be = 17978230
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if bf == c&255 {
		goto Q
	}
	bg = 17978231
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bh == c&255 {
		s = bg
		t = 10
		goto c
	}
	aj = 9
	ak = 17978232
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bi == c&255 {
		ap = ak
		L = aj
		goto R
	}
	r = ak
	J = aj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	al = bj ^ c&255*16843009
	am = -2139062144
	if (16843008-al|al)&am != am {
		s = r
		t = J
		goto c
	}
	an = 4
	ao = r + an
	K = J - an
	if 3 < uint32(K) {
		r = ao
		J = K
		goto S
	}
	ap = ao
	L = K
R:
	if L == 0 {
		goto T
	}
	s = ap
	t = L
c:
	u = s
	aq = t
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if c&255 == bk {
		goto V
	}
	ar = 1
	as = aq - ar
	if as != 0 {
		u = u + ar
		aq = as
		goto U
	}
T:
	v = 0
W:
	if v != 0 {
		T = h
		U = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17978230
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	w = bl
	N = v
	goto q
Q:
	s = be
	t = 11
	goto c
V:
	v = u
	goto W
r:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16813097, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		X = w
		Y = f
		Z = N
		aa = d
		ab = 0
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bq = 17978230
	br = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if br == c&255 {
		goto X
	}
	bs = 17978231
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bt == c&255 {
		z = bs
		A = 10
		goto d
	}
	au = 9
	av = 17978232
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bu == c&255 {
		aA = av
		R = au
		goto Y
	}
	y = av
	P = au
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = bv ^ c&255*16843009
	ax = -2139062144
	if (16843008-aw|aw)&ax != ax {
		z = y
		A = P
		goto d
	}
	ay = 4
	az = y + ay
	Q = P - ay
	if 3 < uint32(Q) {
		y = az
		P = Q
		goto Z
	}
	aA = az
	R = Q
Y:
	if R == 0 {
		goto aa
	}
	z = aA
	A = R
d:
	B = z
	aB = A
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c&255 == bw {
		goto ac
	}
	aC = 1
	aD = aB - aC
	if aD != 0 {
		B = B + aC
		aB = aD
		goto ab
	}
aa:
	aE = 0
ad:
	if aE == 0 {
		aK = x
		V = O
		F = d
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S != 0 {
		aM = x
		aN = f
		aO = S
		aP = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	aF = S
	goto w
X:
	z = bq
	A = 11
	goto d
ac:
	aE = B
	goto ad
y:
	C = T + 1
	aG = base.B2i32(f != C)
	if f != C {
		h = C
		ag = U
		ah = aG
		goto m
	}
	aH = C
	aI = aG
	goto z
A:
	aJ = aH
	goto B
C:
	m.G0 = e + 32
	m.StepsLeft = b
	return k
E:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 17978230
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	G = bB
	H = e + 16
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16813097, H)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		X = G
		Y = H
		Z = V
		aa = F
		ab = aL
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bG = *(*int32)(unsafe.Add(a, _consts[65]))
	W = bG
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16979321, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		X = W
		Y = aN
		Z = aO
		aa = aP
		ab = 2
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bh, bi, bj, bk, bl, p, bm, bn, bo, bp, bq, br, j, q, x int32
	var ar, as, at, bs, bt, bu, bv, bw, bx, by, r, bz, bA, au, av, k int32
	var y, e, bB, aw, bC, ax, bD, bE, s, bF, ay, bG, bH, H, bI, l int32
	var bJ, bK, bL, bM, bN, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c int32
	var z, V, I, W, az, aA, aB, X, bX, bY, bZ, b0, b1, b2, b3, Y int32
	var b4, b5, aC, b6, b7, b8, aD, aE, b9, ca, J, K, Z, aa, cb, aF int32
	var cc, cd, aG, ce, aH, cf, cg, aI, ch, ci, cj, L, ab, ac, ad, ck int32
	var cl, aJ, cm, aK, cn, aL, aM, aN, aO, aP, co, cp, cq, cr, cs, ct int32
	var g, cu, cv, cw, aQ, cx, ae, af, cy, aR, aS, ag, cz, aT, t, aU int32
	var aV, cA, aW, cB, A, u, cC, cD, v, cE, cF, cG, n, cH, aX, cI int32
	var aY, N, cJ, o, cK, cL, cM, cN, cO, h, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, d, B, ah, O, ai, aZ, a0, a1, aj, cY, cZ, c0, c1 int32
	var c2, c3, c4, ak, c5, c6, a2, c7, c8, c9, a3, a4, da, db, P, Q int32
	var al, am, dc, a5, dd, de, a6, df, a7, dg, dh, a8, di, dj, dk, R int32
	var an, ao, ap, dl, dm, a9, dn, ba, do, bb, bc, bd, be, bf, dp, dq int32
	var dr, ds, dt, du, i, dv, dw, dx, dy, dz, S, aq, dA, dB, T, U int32
	var dC, bg, dD, C, D, E, F, dE, dF, dG, dH, dI, dJ, w, dK, dL int32
	var dM int32
	G = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	j = l0
	q = l1
	x = l2
	ar = G
	as = G
	at = G
i:
	bs = m.G1
	if bs == 2 {
		goto j
	}
	r = G
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	k = ar
	y = as
	e = at
m:
	bB = m.G1
	if y != 0 {
		goto n
	}
	aw = 1
o:
	if aw == 0 {
		ae = k
		af = y
		goto c
	}
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(r == ax) != 0 {
		goto p
	}
	s = y
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	H = k
s:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	ae = H
	af = s
c:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	aS = q
	ag = ae
w:
	cz = m.G1
	if ag != 0 {
		goto x
	}
	aT = 1
y:
	if aT != 0 {
		goto z
	}
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bm
	q = br
	x = bn
	ar = bo
	as = bp
	at = bq
	goto i
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = F
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = e
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	m.StepsLeft = b
	return
j:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	r = by
	goto k
l:
	bA = m.G0
	au = bA - 32
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, uint32(q+24)))
	k = av
	y = base.B2i32(av == 0)
	e = au
	goto m
n:
	aw = bB
	goto o
p:
	m.StepsLeft = b - 1
	bD = Fn6357(m, j, k, x)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		C = q
		D = k
		E = y
		F = 0
		goto a
	}
	s = bD
	goto q
r:
	if s == 0 {
		ae = k
		af = s
		goto c
	}
	ay = 4
	bG = *(*int32)(unsafe.Add(a, uint32(k+ay)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+ay)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	H = e + 16
	goto s
t:
	l = 0
	bJ = m.G1
	if bJ == 2 {
		goto D
	}
	c = j
	z = l
	V = 16977622
	I = H
	W = l
	az = l
	aA = l
	aB = l
	X = l
E:
	bX = m.G1
	if bX == 2 {
		goto F
	}
	Y = l
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	J = z
	K = az
	Z = aA
	aa = aB
I:
	cb = m.G1
	aF = 0
	if base.B2i32(cb == aF)|base.B2i32(Y == aF) != 0 {
		goto J
	}
	aG = J
K:
	ce = m.G1
	if ce == 0 {
		goto L
	}
	L = c
	ab = aG
	ac = W
	ad = X
M:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(Y == 1) != 0 {
		goto N
	}
	aK = L
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
d:
	aQ = 1
	cx = m.G1
	if cx == aQ {
		C = q
		D = H
		E = s
		F = aQ
		goto a
	}
	goto u
D:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 36
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bO
	z = bW
	V = bP
	I = bQ
	W = bR
	az = bS
	aA = bT
	aB = bU
	X = bV
	goto E
e:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aP
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 36
	goto d
F:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Y = b3
	goto G
H:
	b5 = m.G0
	aC = b5 - 16
	m.G0 = aC
	if z != 0 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aD = b7 - b8
	aE = c + 144
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ca = *(*int32)(unsafe.Add(a, uint32(c+180)))
	J = ca
	K = aC
	Z = aD
	aa = b9
	goto I
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aD = b6
	aE = z + 8
	goto R
J:
	m.StepsLeft = b - 1
	cc = Fn5032(m, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aL = c
		aM = J
		aN = W
		aO = X
		aP = 0
		goto e
	}
	aG = cc
	goto K
L:
	aH = c + 240
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cg = cf | 4096
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	aI = c + 260
	ch = *(*int32)(unsafe.Add(a, uint32(aI)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+152)))
	cj = *(*int32)(unsafe.Add(a, uint32(c+156)))
	L = cj
	ab = aI
	ac = ch
	ad = ci
	goto M
N:
	m.StepsLeft = b - 1
	cl = Fn3992(m, ac, ad, aa, Z, L, V, I)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cm = m.G1
	if cm == aJ {
		aL = L
		aM = ab
		aN = ac
		aO = ad
		aP = aJ
		goto e
	}
	aK = cl
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK
	m.G0 = K + 16
	goto d
v:
	aR = *(*int32)(unsafe.Add(a, uint32(q+32)))
	aS = aR
	ag = base.B2i32(aR == 0)
	goto w
x:
	aT = cz
	goto y
z:
	t = aS
	aU = ag
	aV = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto T
	}
	A = aU
	u = aV
U:
	cC = m.G1
	if cC == 0 {
		goto V
	}
	v = A
W:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	n = u
Y:
	cH = m.G1
	if cH == 0 {
		goto Z
	}
	N = v
aa:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(r == 3) != 0 {
		goto ab
	}
ac:
	dz = m.G1
	if dz == 0 {
		T = N
		U = n
		goto b
	}
	S = N
	aq = n
ad:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(r == 4) != 0 {
		goto ae
	}
af:
	T = S
	U = aq
b:
	dC = m.G1
	if dC == 0 {
		goto ag
	}
ah:
	goto A
T:
	aW = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	A = aW
	u = int32(uint32(cB)>>8)&127 - 63
	goto U
V:
	switch u {
	case 0:
	case 1:
		S = A
		aq = u
		goto ad
	default:
		T = A
		U = u
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A+24)))
	v = cD
	goto W
X:
	m.StepsLeft = b - 1
	cF = Fn6357(m, j, v, x)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		C = t
		D = v
		E = u
		F = 2
		goto a
	}
	n = cF
	goto Y
Z:
	if n == 0 {
		T = v
		U = n
		goto b
	}
	aX = 4
	cI = *(*int32)(unsafe.Add(a, uint32(v+aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(cI+aX)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	N = aY
	goto aa
ab:
	o = 0
	cK = m.G1
	if cK == 2 {
		goto ai
	}
	d = j
	B = o
	ah = 16977622
	O = e
	ai = o
	aZ = o
	a0 = o
	a1 = o
	aj = o
aj:
	cY = m.G1
	if cY == 2 {
		goto ak
	}
	ak = o
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
	P = B
	Q = aZ
	al = a0
	am = a1
an:
	dc = m.G1
	a5 = 0
	if base.B2i32(dc == a5)|base.B2i32(ak == a5) != 0 {
		goto ao
	}
	a6 = P
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	R = d
	an = a6
	ao = ai
	ap = aj
ar:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ak == 1) != 0 {
		goto as
	}
	ba = R
at:
	do = m.G1
	if do == 0 {
		goto au
	}
f:
	dy = m.G1
	if dy == 1 {
		C = t
		D = N
		E = n
		F = 3
		goto a
	}
	goto ac
ai:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = cP
	B = cX
	ah = cQ
	O = cR
	ai = cS
	aZ = cT
	a0 = cU
	a1 = cV
	aj = cW
	goto aj
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bf
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = be
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 36
	goto f
ak:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ak = c4
	goto al
am:
	c6 = m.G0
	a2 = c6 - 16
	m.G0 = a2
	if B != 0 {
		goto av
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a3 = c8 - c9
	a4 = d + 144
aw:
	da = *(*int32)(unsafe.Add(a, uint32(a4)))
	db = *(*int32)(unsafe.Add(a, uint32(d+180)))
	P = db
	Q = a2
	al = a3
	am = da
	goto an
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	a3 = c7
	a4 = B + 8
	goto aw
ao:
	m.StepsLeft = b - 1
	dd = Fn5032(m, P)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bb = d
		bc = P
		bd = ai
		be = aj
		bf = 0
		goto g
	}
	a6 = dd
	goto ap
aq:
	a7 = d + 240
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	dh = dg | 4096
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	a8 = d + 260
	di = *(*int32)(unsafe.Add(a, uint32(a8)))
	dj = *(*int32)(unsafe.Add(a, uint32(d+152)))
	dk = *(*int32)(unsafe.Add(a, uint32(d+156)))
	R = dk
	an = a8
	ao = di
	ap = dj
	goto ar
as:
	m.StepsLeft = b - 1
	dm = Fn3992(m, ao, ap, am, al, R, ah, O)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dn = m.G1
	if dn == a9 {
		bb = R
		bc = an
		bd = ao
		be = ap
		bf = a9
		goto g
	}
	ba = dm
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(an))) = ba
	m.G0 = Q + 16
	goto f
ae:
	m.StepsLeft = b - 1
	Fn6352(m, j, S, x)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		C = t
		D = S
		E = aq
		F = 4
		goto a
	}
	goto af
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(t+32)))
	if bg != 0 {
		t = bg
		aU = T
		aV = U
		goto S
	}
	goto ah
B:
	m.G0 = e + 32
	goto C
}
func Fn6428(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, p, at, au, av, aw, O, P, Q, x, ax int32
	var ay, az, aA, aB, aC, aD, q, aE, aF, y, R, aG, r, z, S, A int32
	var T, aH, B, U, V, C, aI, i, d, c, s, aJ, W, j, g, X int32
	var Y, aK, aL, aM, Z, aN, aO, aa, t, e, aP, ab, aQ, aR, k, aS int32
	var o, aT, ac, ad, ae, aU, af, D, E, F, aV, ag, aW, u, v, aX int32
	var aY, ah, aZ, G, a0, ai, a1, aj, ak, l, n, h, a2, al, am, an int32
	var a3, a4, H, a5, a6, a7, I, J, K, L, N, a8, a9, ba, bb, bc int32
	var bd, w, be, bf, bg int32
	var bh int64
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	O = f
	P = f
	Q = f
	x = f
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	q = f
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	d = O
	c = P
	s = Q
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	j = s
	g = x
	X = f
	Y = f
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	t = d
	e = j
m:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(q == ab) != 0 {
		goto n
	}
	k = g
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	ac = t
	ad = e
	ae = k
q:
	aU = m.G1
	if aU != 0 {
		goto r
	}
	af = 1
s:
	D = ac
	E = af
	F = ae
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	u = D
	v = E
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	G = u
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	ak = F
z:
	l = G
	n = v
	h = ak
a:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	al = l
	am = n
	an = h
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	H = c
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	O = at
	P = au
	Q = av
	x = aw
	goto e
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = N
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = aD
	goto g
h:
	aF = m.G0
	y = aF - 32
	m.G0 = y
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	aG = *(*int32)(unsafe.Add(a, uint32(R+8)))
	r = 0
	z = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	A = S & 2147418113
	if A == 858980353 {
		i = r
		goto b
	}
	if A == 1145307137 {
		i = r
		goto b
	}
	if S&2 == 0 {
		goto H
	}
	V = z
	C = A
I:
	if C == 858980353 {
		i = r
		goto b
	}
	if C == 1145307137 {
		i = r
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V-4)))
	i = aI
b:
	d = i
	c = y
	s = base.B2i32(i == 0)
	goto i
H:
	T = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T-4)))
	B = aH & -4
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U&2 == 0 {
		T = B
		goto J
	}
	V = B
	C = U & 2147418113
	goto I
j:
	if s != 0 {
		al = d
		am = s
		an = x
		goto B
	}
	W = d & 3
	j = 0
	g = -1
	X = W - 1
	Y = W
	goto k
l:
	switch X {
	case 0:
		D = d
		E = j
		F = g
		goto t
	default:
	case 2:
		ac = d
		ad = j
		ae = g
		goto q
	}
	if d&255 == 14 {
		l = d
		n = j
		h = g
		goto a
	}
	if Y == 0 {
		goto K
	}
L:
	aM = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aM)
	Z = d + 20
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if aN&1 == 0 {
		goto M
	}
	aa = Z
N:
	t = c + 28
	e = aa
	goto m
K:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 == 20 {
		l = d
		n = j
		h = g
		goto a
	}
	goto L
M:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aO
	goto N
n:
	m.StepsLeft = b - 1
	aQ = Fn6424(m, e, t)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		I = t
		J = c
		K = e
		L = g
		N = 0
		goto c
	}
	k = aQ
	goto o
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aT&2 != 0 {
		goto O
	}
	if o != -1 {
		l = o
		n = e
		h = k
		goto a
	}
P:
	l = o
	n = e
	h = k ^ -1
	goto a
O:
	if o != k {
		goto P
	}
	l = o
	n = e
	h = k
	goto a
r:
	af = ad
	goto s
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	ag = D & -4
	bh = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW
	u = c + 12
	v = c + 28
	goto v
w:
	m.StepsLeft = b - 1
	aY = Fn6424(m, u, v)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		I = u
		J = c
		K = v
		L = F
		N = ah
		goto c
	}
	G = aY
	goto x
y:
	ai = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a1 == ai {
		goto Q
	}
	aj = 0
R:
	ak = aj ^ G
	goto z
Q:
	aj = ai
	goto R
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
C:
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	H = a4
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16845497, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		I = al
		J = H
		K = am
		L = an
		N = 2
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ai, aj, ak, al, am, p, an, ao, ap, aq, H, I, J, K, ar int32
	var as, at, au, av, aw, ax, x, i, c, y, z, A, ay, L, az, aA int32
	var q, aB, N, B, f, d, aC, aD, aE, j, C, aF, e, aG, O, P int32
	var Q, k, r, l, g, aH, D, R, aI, S, aJ, aK, aL, T, aM, U int32
	var aN, V, h, aO, W, aP, aQ, aR, X, Y, Z, aa, aS, ab, E, F int32
	var s, G, aT, t, n, u, v, aU, ac, aV, aW, ad, ae, af, ag, ah int32
	var aX, aY, aZ, a0, a1, a2, w, a3, a4, a5 int32
	o = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	H = l1
	I = o
	J = o
	K = o
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	x = o
h:
	i = l0
	c = H
	y = I
	z = J
	A = K
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto i
	}
	B = i
	f = y
	d = A
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	Q = B
	k = c
	r = f
	l = z
	g = d
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	X = k
	Y = r
	Z = l
	aa = g
t:
	aS = m.G1
	if aS != 0 {
		goto u
	}
	ab = 0
v:
	E = X
	F = Y
	s = ab
	G = aa
c:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	t = E
	n = F
	u = s
	v = G
a:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(x == 1) != 0 {
		goto x
	}
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = an
	I = ao
	J = aq
	K = ap
	goto f
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ah
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	x = ax
	goto h
i:
	L = i + 20
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if az&1 == 0 {
		goto A
	}
	q = L
B:
	if c != 0 {
		goto C
	}
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = N
	f = q
	d = base.B2i32(N == 3)
	goto j
A:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	q = aA
	goto B
C:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(aB&512 == 0)
	goto D
k:
	if d == 0 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = aE
	y = f
	A = d
	goto b
F:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aF != 3545 {
		E = c
		F = C
		s = j
		G = d
		goto c
	}
	if c != 0 {
		goto G
	}
H:
	e = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if e == 0 {
		t = c
		n = e
		u = j
		v = d
		goto a
	}
	if e&3 != 0 {
		t = c
		n = e
		u = j
		v = d
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG&31 != 12 {
		t = c
		n = e
		u = j
		v = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16)))
	P = O & -2
	Q = P
	k = O
	r = e
	l = j
	g = P
	goto l
E:
	switch B - 1 {
	case 0:
		goto F
	case 1:
		X = c
		Y = f
		Z = z
		aa = d
		goto t
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	m.StepsLeft = b
	return aD
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto H
m:
	D = Q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 18074624 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if R != 0 {
		D = R
		goto I
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18074624)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		ad = k
		ae = r
		af = l
		ag = g
		ah = 0
		goto d
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	T = r + 20
	if k&1 != 0 {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aM
K:
	aN = *(*int32)(unsafe.Add(a, uint32(U+16)))
	V = aN
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(V+8)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	W = aO & 15
	if W != 6 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+8)))
	V = aR
	goto L
J:
	U = T
	goto K
M:
	switch W {
	case 0:
		goto N
	default:
		E = k
		F = h
		s = l
		G = g
		goto c
	case 4:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = aQ
	c = 0
	y = h
	z = l
	A = g
	goto b
N:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b
	return aP
u:
	ab = Z
	goto v
w:
	m.StepsLeft = b
	return s
x:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16892237)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aV = m.G1
	if aV == ac {
		ad = t
		ae = n
		af = u
		ag = v
		ah = ac
		goto d
	}
	goto y
z:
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
	var D, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, f, E, F, ac int32
	var ad, aZ, a0, a1, a2, a3, a4, a5, o, a6, a7, c, ae, s, a8, af int32
	var a9, G, ba, ag, ah, ai, aj, bb, t, ak, al, H, am, an, bc, ao int32
	var I, ap, bd, be, bf, bg, bh, aq, bi, J, u, p, bj, K, L, q int32
	var h, bk, ar, bl, bm, N, bn, bo, O, bp, as, at, au, g, av, i int32
	var aw, bq, j, ax, br, bs, ay, az, bt, k, d, bu, aA, bv, aB, bw int32
	var bx, by, P, bz, bA, bB, bC, bD, Q, bE, bF, bG, e, R, aC, bH int32
	var bI, bJ, bK, bL, bM, bN, S, bO, bP, bQ, bR, v, bS, T, aD, bT int32
	var w, U, V, l, bU, aE, bV, bW, W, bX, bY, aF, bZ, X, Y, aG int32
	var aH, aI, Z, aa, b0, b1, aJ, b2, aK, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, ab, b9, ca, cb, cc, cd, ce, cf, x, cg, aN, aO, ch, y, z int32
	var A, B, C, ci, cj, ck, cl, cm, cn, r, co, cp, cq int32
	_ = b1
	D = 0
	aP = m.G1
	if aP == 2 {
		goto l
	}
	f = l0
	E = l1
	F = l3
	ac = D
	ad = D
m:
	aZ = m.G1
	if aZ == 2 {
		goto n
	}
	o = D
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	K = E
	L = F
	q = ac
	h = ad
q:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(o == ar) != 0 {
		goto r
	}
	N = f
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	O = N
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	at = O
	au = L
w:
	g = at
	av = K
	i = au
	aw = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto y
	}
	k = av
	d = aw
z:
	bu = m.G1
	if k != 0 {
		goto A
	}
	aA = 1
B:
	if aA != 0 {
		goto C
	}
D:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
f:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	x = d
d:
	cg = m.G1
	if cg != 0 {
		goto I
	}
	aN = 0
J:
	aO = aN
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = aU
	E = aV
	F = aW
	ac = aY
	ad = aX
	goto m
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = C
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return 0
n:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	o = a5
	goto o
p:
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ae)
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3721
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	a8 = base.B2i32(f == s)
	if f == s {
		u = a8
		p = s
		goto e
	}
	af = f & 3
	if af != 0 {
		u = af
		p = 0
		goto e
	}
	a9 = m.G0
	G = a9 - 16
	m.G0 = G
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if ag != 0 {
		t = ag
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aj == ai {
		t = ai
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	t = bb
g:
	ak = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	m.G0 = G + 16
	al = base.B2i32(base.B2i32(ak == t) == 0)
	if base.B2i32(ak == t) == 0 {
		u = al
		p = 0
		goto e
	}
	H = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = am + 584
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if bc == H {
		J = H
		goto h
	}
	ao = 0
	I = ao
	ap = ao
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if bd == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(am+580)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+I)))
	bg = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+36)))
	if bf == bh {
		goto i
	}
	aq = ap + 1
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(aq) < uint32(bi) {
		I = I + 12
		ap = aq
		goto M
	}
	J = H
h:
	u = al
	p = J
e:
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bj)
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(p)
	K = u
	L = p
	q = ae
	h = c
	goto q
N:
	J = 1
	goto h
i:
	goto N
r:
	m.StepsLeft = b - 1
	bl = Fn6663(m, f, h)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		y = f
		z = K
		A = L
		B = q
		C = 0
		goto b
	}
	N = bl
	goto s
t:
	if N != 0 {
		aO = q
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = base.B2i32(bo == 0)
	goto u
v:
	if O != 0 {
		x = q
		goto d
	}
	as = 0
	at = as
	au = as
	goto w
y:
	j = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax&8192 == 0 {
		goto O
	}
	if uint32(int32(uint32(ax)>>15)&127) <= uint32(g) {
		x = j
		goto d
	}
	ay = j + 12
P:
	az = *(*int32)(unsafe.Add(a, uint32(ay+i)))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	k = base.B2i32(bt&31 != 7)
	d = az
	goto z
O:
	br = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if br <= g {
		x = j
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ay = bs
	goto P
A:
	aA = bu
	goto B
C:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
R:
	bx = m.G1
	if bx == 0 {
		goto f
	}
	goto D
Q:
	m.StepsLeft = b - 1
	Fn3058(m, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bw = m.G1
	if bw == aB {
		y = g
		z = k
		A = i
		B = d
		C = aB
		goto b
	}
	goto R
E:
	P = 0
	bz = m.G1
	if bz == 2 {
		goto S
	}
	e = d
	R = P
	aC = P
T:
	bH = m.G1
	if bH == 2 {
		goto U
	}
	S = P
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	v = aC
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	V = R
	l = v
Z:
	bU = m.G1
	aE = 0
	if base.B2i32(bU == aE)|base.B2i32(S == aE) != 0 {
		goto aa
	}
	W = V
ab:
	bX = m.G1
	if bX == 0 {
		goto ac
	}
	aH = W
	aI = l
ad:
	Z = aH
	aa = aI
j:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto ae
	}
a:
	cc = m.G1
	if cc == 1 {
		y = g
		z = k
		A = i
		B = d
		C = 2
		goto b
	}
	goto f
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e = bE
	R = bG
	aC = bF
	goto T
k:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aM
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aK
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto a
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = bN
	goto V
W:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP&31 != 1 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn4491(m, e)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(bR == 0)
	goto X
Y:
	if v != 0 {
		Z = R
		aa = v
		goto j
	}
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&31 != 26 {
		goto c
	}
	if T&127002 == 53274 {
		goto c
	}
	if T&131072 != 0 {
		goto af
	}
	aD = 1610612736
ag:
	w = aD
ah:
	U = w & 335544320
	if U != 0 {
		Z = U
		aa = w
		goto j
	}
	V = U
	l = w
	goto Z
c:
	bT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = bT
	goto ah
af:
	aD = 1879048193
	goto ag
aa:
	m.StepsLeft = b - 1
	bV = Fn7400(m, l)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aK = V
		aL = l
		aM = 0
		goto k
	}
	W = bV
	goto ab
ac:
	if W&67108864 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[70]))
	aF = bY + l&524287*20
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	X = int32(uint32(l)>>19) & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aF+17))))
	if uint32(Y) < uint32(X) {
		goto ai
	}
	aG = Y
aj:
	if uint32(aG) <= uint32(bZ) {
		goto a
	}
	aH = Y
	aI = X
	goto ad
ai:
	aG = X
	goto aj
ae:
	m.StepsLeft = b - 1
	b1 = Fn4481(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	b2 = m.G1
	if b2 == aJ {
		aK = Z
		aL = aa
		aM = aJ
		goto k
	}
	goto a
F:
	m.StepsLeft = b - 1
	Fn6630(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		y = g
		z = k
		A = i
		B = d
		C = 3
		goto b
	}
	goto G
H:
	g = g + 1
	av = k
	i = i + 4
	aw = d
	goto x
I:
	aN = x
	goto J
L:
	m.G0 = h + 32
	m.StepsLeft = b
	return aO
}
func Fn6749(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aD, aE, aF, aG, aH, s, aI, aJ, aK, aL, c, Y, Z, e, aM int32
	var aN, aO, aP, aQ, aR, aS, f, aT, aU, aa, g, D, aV, E, ab, F int32
	var ac, ad, aW, n, ae, aX, G, H, aY, aZ, I, af, ag, a0, ah, ai int32
	var a1, a2, t, d, a3, aj, a4, a5, a6, u, a7, ak, a8, a9, ba, v int32
	var bb, bc, bd, al, be, o, am, bf, bg, bh, bi, p, bj, an, bk, bl int32
	var ao, bm, J, bn, K, ap, L, aq, bo, w, bp, N, bq, br, ar, as int32
	var at, bs, bt, x, bu, au, bv, O, bw, P, bx, Q, av, R, aw, by int32
	var y, bz, S, bA, bB, ax, ay, bC, T, bD, q, U, bE, bF, bG, bH int32
	var bI, az, bJ, l, z, V, bK, aA, A, aB, B, aC, bL, bM, bN, W int32
	var bO, bP, bQ, X, bR, bS, h, i, j, k, bT, bU, bV, bW, bX, bY int32
	var C, bZ, b0, b1 int32
	r = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	Y = r
	Z = r
	e = r
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	f = r
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	t = Y
	d = Z
m:
	a3 = m.G1
	aj = 0
	if base.B2i32(a3 == aj)|base.B2i32(f == aj) != 0 {
		goto n
	}
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	u = t
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	v = u
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	bd = m.G1
	al = 1
	be = m.G1
	if be != 0 {
		goto x
	}
	o = al
y:
	if o != 0 {
		goto z
	}
	am = al
A:
	if am != 0 {
		goto B
	}
	ao = o
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	x = ao
E:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
G:
	O = x
d:
	bw = m.G1
	if bw == 0 {
		goto H
	}
	T = O
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	aA = c
	A = T
	aB = e
K:
	B = aA
	aC = aB
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto M
	}
	W = aC
N:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
c:
	bS = m.G1
	if bS == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = aI
	Y = aJ
	Z = aK
	e = aL
	goto i
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = k
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	m.StepsLeft = b
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto k
l:
	aU = m.G0
	aa = 16
	g = aU - aa
	m.G0 = g
	D = 0
	aV = m.G0
	E = aV - aa
	m.G0 = E
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == D {
		goto T
	}
	n = ab
U:
	ae = n + 156
	if n != 0 {
		goto V
	}
W:
	G = ae
	H = n
e:
	m.StepsLeft = b - 1
	aY = Fn4448(m, H)
	a = m.M
	b = m.StepsLeft
	I = G
	af = aY
X:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		goto Y
	}
	ah = 0
Z:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(ai)
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(ai)
	a1 = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a1)
	m.G0 = E + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	t = a2
	d = g
	goto m
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(n+328)))
	I = ae
	af = aZ
	goto X
T:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	ac = 156
	if F == 0 {
		G = ac
		H = D
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if ad == 0 {
		G = ac
		H = D
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	n = aW
	goto U
V:
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	if aX == 0 {
		goto aa
	}
	goto W
Y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	ah = a0
	goto Z
n:
	m.StepsLeft = b - 1
	Fn4515(m, d, t)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = c
		i = t
		j = e
		k = 0
		goto a
	}
	goto o
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+256)))
	u = a6
	goto q
r:
	m.StepsLeft = b - 1
	Fn4515(m, d, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a8 = m.G1
	if a8 == ak {
		h = c
		i = u
		j = e
		k = ak
		goto a
	}
	goto s
t:
	ba = *(*int32)(unsafe.Add(a, uint32(c+80)))
	v = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn4515(m, d, v)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		h = c
		i = v
		j = e
		k = 2
		goto a
	}
	goto w
x:
	o = v
	goto y
z:
	am = bd
	goto A
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	bh = m.G1
	if bh == 0 {
		goto ad
	}
	p = o
ae:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	bl = m.G1
	if bl == 0 {
		O = p
		goto d
	}
	ao = p
	goto C
ab:
	m.StepsLeft = b - 1
	Fn6616(m, d, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = c
		i = o
		j = e
		k = 3
		goto a
	}
	goto ac
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	p = d + 12
	goto ae
af:
	an = 1
	m.StepsLeft = b - 1
	Fn4524(m, an, p)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == an {
		h = c
		i = p
		j = e
		k = 4
		goto a
	}
	goto ag
D:
	J = 0
	bn = m.G0
	K = bn - 16
	m.G0 = K
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap == J {
		goto ah
	}
	w = ap
ai:
	if w != 0 {
		goto aj
	}
ak:
	N = w
f:
	m.StepsLeft = b - 1
	bq = Fn4448(m, N)
	a = m.M
	b = m.StepsLeft
	ar = bq
al:
	as = 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ar+as))))
	m.G0 = K + as
	bs = base.B2i32(int32(uint32(at)>>7) == 0)
	if int32(uint32(at)>>7) == 0 {
		O = bs
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bt
	x = d + 12
	goto E
am:
	br = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ar = br
	goto al
ah:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	if L == 0 {
		N = J
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if aq == 0 {
		N = J
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	w = bo
	goto ai
aj:
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	if bp == 0 {
		goto am
	}
	goto ak
F:
	au = 1
	m.StepsLeft = b - 1
	Fn4524(m, au, x)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == au {
		h = c
		i = x
		j = e
		k = 5
		goto a
	}
	goto G
H:
	P = 0
	bx = m.G0
	Q = bx - 16
	m.G0 = Q
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	if av == P {
		goto an
	}
	y = av
ao:
	if y != 0 {
		goto ap
	}
aq:
	S = y
g:
	m.StepsLeft = b - 1
	bA = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	ax = bA
ar:
	ay = 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ax+ay))))
	m.G0 = Q + ay
	T = int32(uint32(bC) >> 7)
	goto I
as:
	bB = *(*int32)(unsafe.Add(a, uint32(y+328)))
	ax = bB
	goto ar
an:
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	if R == 0 {
		S = P
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if aw == 0 {
		S = P
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	y = by
	goto ao
ap:
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	if bz == 0 {
		goto as
	}
	goto aq
J:
	if T == 0 {
		goto at
	}
au:
	z = c + 108
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	bK = base.B2i32(V == z)
	if V == z {
		goto c
	}
	aA = V
	A = z
	aB = bK
	goto K
at:
	q = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	if bE == q {
		goto av
	}
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(U+584)))
	if bG != 0 {
		l = q
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[71]))
	if bH != 0 {
		l = q
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if bI&1 != 0 {
		l = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+32)))
	if az == 0 {
		l = 1
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(az+332)))
	l = base.B2i32(bJ == 0)
b:
	if l == 0 {
		goto c
	}
	goto au
av:
	bF = *(*int32)(unsafe.Add(a, uint32(U+24)))
	if bF != 1 {
		l = q
		goto b
	}
	goto aw
M:
	bM = *(*int32)(unsafe.Add(a, uint32(B-8)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	W = bN
	goto N
O:
	m.StepsLeft = b - 1
	Fn4515(m, d, W)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = B
		i = A
		j = W
		k = 6
		goto a
	}
	goto P
Q:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	bR = base.B2i32(A != X)
	if A != X {
		B = X
		aC = bR
		goto L
	}
	goto c
R:
	m.G0 = d + 16
	goto S
}
func Fn6772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, d, e, N int32
	var O, o, p, aj, ak, al, am, an, ao, ap, g, aq, ar, P, c, h int32
	var as, at, Q, R, H, z, A, au, B, I, J, av, S, aw, ax, T int32
	var ay, U, az, K, V, aA, aB, W, aC, L, i, j, k, aD, aE, X int32
	var aF, q, aG, r, aH, aI, aJ, C, aK, aL, aM, s, D, E, F, G int32
	var aN, aO, aP, t, u, v, w, x, y, aQ, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY int32
	n = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	d = l0
	e = l1
	N = n
	O = n
	o = n
	p = n
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	g = n
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	c = N
	h = O
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	H = h
	z = o
	A = p
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	J = H
l:
	av = m.G1
	S = 0
	if base.B2i32(av == S)|base.B2i32(g == S) != 0 {
		goto m
	}
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	T = J
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	L = d
	i = T
	j = z
	k = A
r:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	q = L
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	r = e
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	C = q
x:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	s = C
	D = r
	E = i
	F = j
	G = k
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ad
	e = ai
	N = ae
	O = af
	o = ag
	p = ah
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = ap
	goto f
g:
	ar = m.G0
	P = ar - 32
	m.G0 = P
	c = P
	h = base.B2i32(d == 0)
	goto h
i:
	if h != 0 {
		s = d
		D = e
		E = h
		F = o
		G = p
		goto b
	}
	if d&3 != 0 {
		s = d
		D = e
		E = h
		F = o
		G = p
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&31 != 12 {
		s = d
		D = e
		E = h
		F = o
		G = p
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = Q & -2
	H = R
	z = Q
	A = R
	goto j
k:
	B = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18075296 {
		T = B
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if I != 0 {
		B = I
		goto E
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, A, 18075296)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		t = d
		u = e
		v = J
		w = z
		x = A
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = d + 20
	if z&1 == 0 {
		goto F
	}
	K = U
G:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	W = K + 4
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	L = W
	i = V
	j = aB
	k = aC
	goto r
F:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	K = az
	goto G
s:
	m.StepsLeft = b - 1
	aE = Fn3065(m, 2, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aF = m.G1
	if aF == X {
		t = L
		u = e
		v = i
		w = j
		x = k
		y = X
		goto a
	}
	q = aE
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	r = c + 16
	goto v
w:
	m.StepsLeft = b - 1
	aI = Fn6637(m, i, q, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		t = q
		u = r
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	C = aI
	goto x
y:
	m.StepsLeft = b - 1
	Fn6633(m, r, C, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		t = C
		u = r
		v = i
		w = j
		x = k
		y = 3
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	m.G0 = c + 32
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16874355)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = s
		u = D
		v = E
		w = F
		x = G
		y = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6904(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aT, aU, aV, aW, aX, j, aY, aZ, a0, a1, a2, a3, h, u, am int32
	var an, ao, ap, a4, a5, a6, a7, a8, a9, ba, k, bb, bc, aq, ar, D int32
	var R, i, bd, S, be, E, T, bf, as, bg, bh, g, bi, at, c, U int32
	var bj, bk, au, av, aw, F, bl, ax, bm, bn, bo, bp, bq, V, br, bs int32
	var bt, l, v, ay, bu, bv, bw, bx, by, bz, bA, G, bB, az, bC, H int32
	var aA, bD, aB, bE, bF, W, bG, d, bH, I, bI, bJ, bK, bL, aC, bM int32
	var X, bN, n, bO, bP, bQ, aD, bR, Y, Z, aa, bS, bT, bU, bV, bW int32
	var bX, ab, bY, bZ, b0, J, aE, b1, ac, b2, o, K, b3, L, b4, aF int32
	var b5, b6, aG, w, ad, b7, aH, e, aI, b8, b9, ca, aJ, cb, cc, cd int32
	var ce, cf, ae, cg, ch, ci, p, x, aK, cj, ck, cl, cm, cn, co, cp int32
	var N, cq, aL, cr, O, aM, cs, aN, ct, cu, af, cv, f, cw, P, cx int32
	var cy, cz, cA, aO, cB, ag, cC, q, cD, cE, cF, aP, cG, ah, ai, aj int32
	var cH, cI, cJ, cK, cL, cM, ak, cN, cO, cP, Q, cQ, al, cR, r, cS int32
	var cT, aQ, cU, cV, aR, aS, cW, cX, y, z, A, B, C, cY, cZ, c0 int32
	var c1, c2, c3, s, c4, c5, c6 int32
	t = 0
	aT = m.G1
	if aT == 2 {
		goto k
	}
	h = l0
	u = l1
	am = t
	an = t
	ao = t
	ap = t
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	k = t
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	D = am
	R = an
	i = ap
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	E = R
	T = ao
r:
	bf = m.G1
	as = 0
	if base.B2i32(bf == as)|base.B2i32(k == as) != 0 {
		goto s
	}
	g = E
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	c = D
	U = T
v:
	bj = m.G1
	if bj|U == 0 {
		goto w
	}
	F = U
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	ac = c
z:
	b2 = m.G1
	if b2 == 0 {
		w = ac
		ad = F
		goto A
	}
	o = ac
	K = F
d:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	L = K
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aG = o
E:
	w = aG
	ad = L
A:
	b7 = m.G1
	if b7 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	e = aH
	aI = aH & 1
G:
	b8 = m.G1
	if aI|b8 == 0 {
		goto H
	}
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
	al = e
K:
	cR = m.G1
	if cR == 0 {
		aS = al
		goto L
	}
	r = al
e:
	cS = m.G1
	if cS == 0 {
		goto M
	}
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
	aR = r
P:
	aS = aR
L:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
f:
	cX = m.G1
	if cX == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = aY
	u = a3
	am = aZ
	an = a0
	ao = a1
	ap = a2
	goto l
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = C
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	m.StepsLeft = b
	return
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto n
o:
	bc = m.G0
	aq = bc - 32
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ar
	R = base.B2i32(ar == 3)
	i = aq
	goto p
q:
	if R != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	be = base.B2i32(S == 3)
	if S == 3 {
		goto f
	}
	E = S
	T = be
	goto r
s:
	m.StepsLeft = b - 1
	bg = Fn6868(m, D, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		y = h
		z = D
		A = E
		B = T
		C = 0
		goto a
	}
	g = bg
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	c = at
	U = at & 1
	goto v
w:
	bk = base.B2i32(c == 0)
	if c == 0 {
		o = c
		K = bk
		goto d
	}
	au = c & 2
	if au != 0 {
		o = c
		K = au
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = base.B2i32(av&31 != 10)
	if av&31 != 10 {
		o = c
		K = aw
		goto d
	}
	F = aw
	goto x
y:
	ax = 0
	bm = m.G1
	if bm == 2 {
		goto T
	}
	l = c
	v = g
	ay = ax
U:
	bu = m.G1
	if bu == 2 {
		goto V
	}
	G = ax
W:
	bB = m.G1
	az = 1
	bC = m.G1
	if bC != 0 {
		goto X
	}
	H = base.B2i32(l&az == 0)
Y:
	if H != 0 {
		goto Z
	}
	aA = az
aa:
	if aA != 0 {
		goto ab
	}
	d = l
ac:
	bH = m.G1
	if bH != 0 {
		goto ad
	}
	I = base.B2i32(d == 0)
ae:
	bI = m.G1
	if bI == 0 {
		goto af
	}
ag:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(G == 1) != 0 {
		goto ah
	}
	X = d
ai:
	bN = m.G1
	if bN == 0 {
		goto aj
	}
	n = X
g:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(G == 2) != 0 {
		goto ak
	}
	aD = n
al:
	bR = m.G1
	if bR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = 1
	b1 = m.G1
	if b1 == aE {
		y = h
		z = c
		A = g
		B = F
		C = aE
		goto a
	}
	ac = J
	goto z
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	bs = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	l = br
	v = bt
	ay = bs
	goto U
h:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aa
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	J = 0
	goto b
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	G = bA
	goto W
X:
	H = ay
	goto Y
Z:
	aA = bB
	goto aa
ab:
	bD = m.G1
	aB = 0
	if base.B2i32(bD == aB)|base.B2i32(G == aB) != 0 {
		goto an
	}
	W = l
ao:
	bG = m.G1
	if bG == 0 {
		goto ap
	}
	d = W
	goto ac
an:
	m.StepsLeft = b - 1
	bE = Fn5912(m, l, v, 3697)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Y = l
		Z = H
		aa = 0
		goto h
	}
	W = bE
	goto ao
ap:
	J = W
	goto b
ad:
	I = H
	goto ae
af:
	if I != 0 {
		n = d
		goto g
	}
	if d&2 != 0 {
		n = d
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 != 10 {
		n = d
		goto g
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	bL = Fn3321(m, d, v)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bM = m.G1
	if bM == aC {
		Y = d
		Z = I
		aa = aC
		goto h
	}
	X = bL
	goto ai
aj:
	J = X
	goto b
ak:
	m.StepsLeft = b - 1
	bP = Fn5943(m, n, v)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		Y = n
		Z = I
		aa = 2
		goto h
	}
	aD = bP
	goto al
am:
	J = aD
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	L = i + 16
	goto C
D:
	aF = 1
	m.StepsLeft = b - 1
	b5 = Fn8625(m, o, 3697, aF, L)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == aF {
		y = h
		z = o
		A = g
		B = L
		C = 2
		goto a
	}
	aG = b5
	goto E
F:
	e = h
	aI = w
	goto G
H:
	if e == 0 {
		r = e
		goto e
	}
	if e&2 != 0 {
		r = e
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b9&31 != 10 {
		r = e
		goto e
	}
	goto I
J:
	aJ = 0
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	p = e
	x = g
	aK = aJ
ar:
	cj = m.G1
	if cj == 2 {
		goto as
	}
	N = aJ
at:
	cq = m.G1
	aL = 1
	cr = m.G1
	if cr != 0 {
		goto au
	}
	O = base.B2i32(p&aL == 0)
av:
	if O != 0 {
		goto aw
	}
	aM = aL
ax:
	if aM != 0 {
		goto ay
	}
	f = p
az:
	cw = m.G1
	if cw != 0 {
		goto aA
	}
	P = base.B2i32(f == 0)
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
aD:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(N == 1) != 0 {
		goto aE
	}
	ag = f
aF:
	cC = m.G1
	if cC == 0 {
		goto aG
	}
	q = ag
i:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
	aP = q
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = m.G1
	if cQ == 1 {
		y = e
		z = w
		A = g
		B = ad
		C = 3
		goto a
	}
	al = Q
	goto K
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	p = cg
	x = ci
	aK = ch
	goto ar
j:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aj
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	Q = 0
	goto c
as:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	N = cp
	goto at
au:
	O = aK
	goto av
aw:
	aM = cq
	goto ax
ay:
	cs = m.G1
	aN = 0
	if base.B2i32(cs == aN)|base.B2i32(N == aN) != 0 {
		goto aK
	}
	af = p
aL:
	cv = m.G1
	if cv == 0 {
		goto aM
	}
	f = af
	goto az
aK:
	m.StepsLeft = b - 1
	ct = Fn5912(m, p, x, 3697)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ah = p
		ai = O
		aj = 0
		goto j
	}
	af = ct
	goto aL
aM:
	Q = af
	goto c
aA:
	P = O
	goto aB
aC:
	if P != 0 {
		q = f
		goto i
	}
	if f&2 != 0 {
		q = f
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy&31 != 10 {
		q = f
		goto i
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cA = Fn3321(m, f, x)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cB = m.G1
	if cB == aO {
		ah = f
		ai = P
		aj = aO
		goto j
	}
	ag = cA
	goto aF
aG:
	Q = ag
	goto c
aH:
	m.StepsLeft = b - 1
	cE = Fn5943(m, q, x)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ah = q
		ai = P
		aj = 2
		goto j
	}
	aP = cE
	goto aI
aJ:
	Q = aP
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto N
O:
	aQ = 1
	m.StepsLeft = b - 1
	cU = Fn8625(m, r, 3697, aQ, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aQ {
		y = r
		z = w
		A = g
		B = ad
		C = 4
		goto a
	}
	aR = cU
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	goto f
R:
	m.G0 = i + 32
	goto S
}
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, am, t, c int32
	var F, L, G, u, N, an, ao, ap, aq, ar, as, at, i, au, av, O int32
	var P, Q, aw, R, d, j, ax, v, ay, S, T, az, aA, k, aB, w int32
	var aC, x, y, aD, U, aE, H, z, aF, I, aG, V, W, aH, X, e int32
	var f, aI, A, aJ, aK, aL, B, aM, C, aN, D, E, aO, aP, Y, Z int32
	var aQ, J, aR, aS, K, aa, aT, aU, aV, aW, n, o, p, q, r, s int32
	var aX, aY, aZ, a0, a1, a2, h, a3, a4, a5 int32
	l = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	t = l0
	c = l1
	F = l2
	L = l
	G = l
	u = l
	N = l
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	i = l
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	d = L
	j = N
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	v = t
j:
	ay = m.G1
	S = 0
	if base.B2i32(ay == S)|base.B2i32(i == S) != 0 {
		goto k
	}
l:
	aA = m.G1
	if aA == 0 {
		goto b
	}
	k = v
m:
	aB = m.G1
	if aB != 0 {
		goto n
	}
	w = base.B2i32(uint32(d) <= uint32(c))
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	x = w
	y = u
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	H = x
	z = y
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	e = c
	f = d
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	A = k
x:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	aL = m.G1
	if aL == 0 {
		goto b
	}
	B = A
A:
	aM = m.G1
	if aM != 0 {
		goto B
	}
	C = base.B2i32(uint32(f) <= uint32(e))
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	D = B
	E = C
E:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	Y = D
	Z = E
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	K = Y
	aa = e
J:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
b:
	aW = m.G1
	if aW == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+20))
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	t = ag
	c = ah
	F = ai
	L = aj
	G = ak
	u = am
	N = al
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = s
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	i = at
	goto f
g:
	av = m.G0
	O = av - 16
	m.G0 = O
	P = 58
	m.StepsLeft = b - 1
	Q = Fn9834(m, c, P)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aw == P {
		goto P
	}
	R = 0
Q:
	d = R
	j = O
	goto h
P:
	R = Q
	goto Q
i:
	if d != 0 {
		k = t
		goto m
	}
	v = t + 20
	goto j
k:
	T = 0
	m.StepsLeft = b - 1
	Fn7220(m, 16851582, v, c, T)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = v
		o = c
		p = d
		q = G
		r = u
		s = T
		goto a
	}
	goto l
n:
	w = G
	goto o
p:
	if w != 0 {
		H = w
		z = u
		goto t
	}
	x = k + 20
	y = d - c
	goto q
r:
	m.StepsLeft = b - 1
	Fn7220(m, 16851582, x, c, y)
	a = m.M
	b = m.StepsLeft
	U = 1
	aE = m.G1
	if aE == U {
		n = k
		o = c
		p = d
		q = x
		r = y
		s = U
		goto a
	}
	goto s
u:
	I = d + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aG == 0 {
		goto b
	}
	V = 58
	m.StepsLeft = b - 1
	W = Fn9834(m, I, V)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aH == V {
		goto R
	}
	X = 0
S:
	e = I
	f = X
	goto v
R:
	X = W
	goto S
w:
	if f != 0 {
		B = k
		goto A
	}
	A = k + 28
	goto x
y:
	m.StepsLeft = b - 1
	Fn7220(m, 16851634, A, e, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		n = A
		o = e
		p = f
		q = H
		r = z
		s = 2
		goto a
	}
	goto z
B:
	C = H
	goto C
D:
	if C != 0 {
		Y = B
		Z = C
		goto H
	}
	D = B + 28
	E = f - e
	goto E
F:
	m.StepsLeft = b - 1
	Fn7220(m, 16851634, D, e, E)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		n = D
		o = e
		p = f
		q = E
		r = z
		s = 3
		goto a
	}
	goto G
I:
	J = f + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aR == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	K = aS
	aa = J
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16815971, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = K
		o = aa
		p = f
		q = Z
		r = z
		s = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = j + 16
	goto O
}
func Fn7328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aQ, aR, aS, aT, aU, l, aV, aW, aX, aY, aZ, n, L, af, ag int32
	var d, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, N, ah, a9, O, ai int32
	var ba, bb, y, e, bc, bd, P, aj, be, ak, bf, bg, z, al, am, an int32
	var bh, ao, ap, o, A, bi, aq, B, bj, bk, bl, bm, bn, g, bo, bp int32
	var bq, br, bs, bt, C, Q, R, S, T, ar, bu, bv, bw, bx, by, bz int32
	var bA, as, bB, bC, U, bD, at, bE, bF, au, bG, bH, bI, bJ, bK, bL int32
	var bM, h, bN, bO, bP, av, bQ, V, bR, c, i, W, bS, aw, bT, bU int32
	var bV, bW, bX, bY, bZ, ax, b0, b1, b2, b3, b4, b5, b6, ay, b7, b8 int32
	var D, b9, az, ca, cb, X, cc, cd, ce, cf, cg, ch, aA, ci, cj, ck int32
	var cl, cm, aB, aC, cn, j, co, aD, p, E, cp, aE, Y, cq, aF, aG int32
	var cr, aH, aI, Z, F, q, cs, G, aa, ab, ct, cu, cv, aJ, cw, ac int32
	var cx, aK, cy, aL, ad, H, cz, cA, cB, cC, aM, ae, aN, aO, aP, cD int32
	var r, I, J, K, cE, cF, cG, s, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, x, cN, cO, cP int32
	k = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	n = l0
	L = k
	af = k
	ag = k
	d = k
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	f = k
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	y = af
	e = ag
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	o = L
	A = y
n:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(f == aq) != 0 {
		goto o
	}
	V = n
p:
	bR = m.G1
	if bR == 0 {
		ae = V
		aN = o
		aO = A
		aP = d
		goto q
	}
	c = V
	i = o
	W = A
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	j = W
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	Z = i
	F = j
	q = d
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	ab = Z
x:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	aJ = ab
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	ad = aJ
	H = F
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	aM = c
H:
	ae = aM
	aN = ad
	aO = H
	aP = q
q:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	r = ae
	I = aN
	J = aO
	K = aP
c:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = aV
	L = aW
	af = aZ
	ag = aX
	d = aY
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = b
	return 0
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto j
k:
	a8 = m.G0
	N = 16
	ah = a8 - N
	m.G0 = ah
	a9 = m.G0
	O = a9 - N
	m.G0 = O
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	ba = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	m.StepsLeft = b - 1
	bb = Fn8588(m, ba)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + N
	y = base.B2i32(bb != 0)
	e = ah
	goto l
m:
	if y != 0 {
		c = n
		i = L
		W = y
		goto r
	}
	bd = m.G0
	P = bd - 16
	m.G0 = P
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	ak = Fn8605(m, be)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto M
	}
	z = 0
N:
	m.G0 = P + 16
	al = 0
	am = base.B2i32(z&1 == al)
	if am == al {
		goto O
	}
	m.StepsLeft = b - 1
	bh = Fn7945(m, z)
	a = m.M
	b = m.StepsLeft
	ao = am
	ap = bh
P:
	o = ap
	A = ao
	goto n
M:
	bf = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+32)))
	z = bg
	goto N
O:
	an = z << 8
	ao = an
	ap = an | 14
	goto P
o:
	B = 0
	bj = m.G1
	if bj == 2 {
		goto Q
	}
	C = n
	Q = o
	R = B
	S = B
	T = 4111
	ar = B
R:
	bu = m.G1
	if bu == 2 {
		goto S
	}
	as = B
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
	U = ar
V:
	bD = m.G1
	at = 0
	if base.B2i32(bD == at)|base.B2i32(as == at) != 0 {
		goto W
	}
	au = C
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		s = n
		t = o
		u = A
		v = d
		w = 0
		goto a
	}
	V = av
	goto p
Q:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = bo
	Q = bp
	R = bq
	S = br
	T = bs
	ar = bt
	goto R
Z:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	av = 0
	goto d
S:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	as = bA
	goto T
U:
	m.StepsLeft = b - 1
	bC = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto V
W:
	m.StepsLeft = b - 1
	bE = Fn3843(m, C, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto Z
	}
	au = bE
	goto X
Y:
	av = au
	goto d
s:
	aw = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	ax = aw
ab:
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	ay = aw
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	D = ax
af:
	b9 = m.G1
	az = 0
	if base.B2i32(b9 == az)|base.B2i32(ay == az) != 0 {
		goto ag
	}
	X = D
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	cn = m.G1
	if cn == aC {
		s = c
		t = i
		u = W
		v = d
		w = aC
		goto a
	}
	j = aB
	goto t
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ax = bZ
	goto ab
aj:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aA
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = D
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	aB = 0
	goto e
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ay = b6
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, _consts[23]))
	D = b8
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn4463(m, D, 8, 40)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aj
	}
	X = ca
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 2
	aB = X
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	p = c + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == 0 {
		goto ak
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if cp&8220 != 0 {
		goto al
	}
	aF = E
am:
	aG = aF
an:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	if c == 0 {
		r = c
		I = i
		J = j
		K = d
		goto c
	}
	if c&3 != 0 {
		r = c
		I = i
		J = j
		K = d
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr&31 != 12 {
		r = c
		I = i
		J = j
		K = d
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aI = aH & -2
	Z = aI
	F = aI
	q = aH
	goto v
f:
	switch c {
	case 0:
		p = 18725124
		goto b
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if c&1 != 0 {
		goto aq
	}
	aD = 18726620
ar:
	p = aD
	goto b
ap:
	p = 18725120
	goto b
ao:
	p = 18725116
	goto b
aq:
	aD = 18725052
	goto ar
ak:
	aG = 0
	goto an
al:
	aE = E
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aE+20)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if cq&8220 != 0 {
		aE = Y
		goto as
	}
	aF = Y
	goto am
w:
	G = Z
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18081180 {
		aJ = G
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if aa != 0 {
		G = aa
		goto at
	}
	ab = aa
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, F, 18081180)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		s = c
		t = ab
		u = F
		v = q
		w = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = c + 20
	if q&1 != 0 {
		goto au
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	aK = cx
av:
	cy = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if cy == 18081244 {
		goto aw
	}
	aL = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	ad = ac
	H = e + 4
	goto D
au:
	aK = ac
	goto av
aw:
	aL = 6
	goto ax
E:
	m.StepsLeft = b - 1
	Fn7304(m, c, 4112, H)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = c
		t = ad
		u = H
		v = q
		w = 3
		goto a
	}
	goto F
G:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = cC
	goto H
I:
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
J:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16796388)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		s = r
		t = I
		u = J
		v = K
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, Q, R, S, T, s, U, V, W, X, Y, Z, e, o, D int32
	var E, F, t, aa, ab, ac, ad, ae, af, ag, f, ah, ai, G, aj, ak int32
	var y, p, g, al, H, am, an, A, ao, ap, w, I, aq, ar, J, as int32
	var d, at, au, c, av, aw, ax, q, ay, az, z, aA, aB, aC, r, aD int32
	var aE, aF, aG, x, aH, aI, aJ, aK, aL, K, aM, B, L, N, C, O int32
	var aN, aO, aP, aQ, h, i, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ int32
	_, _ = aE, aO
	v = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	e = l0
	o = l1
	D = v
	E = v
	F = v
	t = v
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	f = v
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	y = D
	p = E
	g = F
h:
	al = m.G1
	H = 0
	if base.B2i32(al == H)|base.B2i32(f == H) != 0 {
		goto i
	}
	A = y
j:
	ao = m.G1
	ap = m.G1
	if ap != 0 {
		goto k
	}
	w = base.B2i32(A == 0)
l:
	if w != 0 {
		goto m
	}
	I = 1
n:
	if I != 0 {
		goto o
	}
	B = e
	L = o
	N = w
	C = g
	O = t
p:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 7) != 0 {
		goto q
	}
b:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	X = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = U
	o = Z
	D = V
	E = W
	F = X
	t = Y
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 24
	m.StepsLeft = b
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto f
g:
	ai = m.G0
	G = ai - 16
	m.G0 = G
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	y = ak
	p = G
	g = aj
	goto h
i:
	m.StepsLeft = b - 1
	am = Fn6075(m, e, y)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		h = e
		i = o
		j = y
		k = g
		l = t
		n = 0
		goto a
	}
	A = am
	goto j
k:
	w = A
	goto l
m:
	I = ao
	goto n
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	d = w
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	c = o
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	q = t
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	z = e
z:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	r = z
D:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	x = g
H:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 6) != 0 {
		goto K
	}
	K = r
L:
	aM = m.G1
	if aM == 0 {
		goto b
	}
	B = K
	L = c
	N = d
	C = x
	O = q
	goto p
s:
	m.StepsLeft = b - 1
	ar = Fn4481(m, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		h = e
		i = o
		j = w
		k = g
		l = t
		n = J
		goto a
	}
	d = ar
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(o+8)))
	c = au
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn4760(m, c, d)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		h = e
		i = c
		j = d
		k = g
		l = t
		n = 2
		goto a
	}
	q = aw
	goto x
y:
	switch q {
	case 0:
		goto b
	default:
		r = e
		goto D
	case 6:
	}
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	z = az
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16796932, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		h = z
		i = c
		j = d
		k = g
		l = q
		n = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	aE = Fn4775(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = r
		i = c
		j = d
		k = g
		l = q
		n = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	x = p + 4
	goto H
I:
	m.StepsLeft = b - 1
	Fn7304(m, r, 4116, x)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		h = r
		i = c
		j = d
		k = x
		l = q
		n = 5
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	aK = Fn4775(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = r
		i = c
		j = d
		k = x
		l = q
		n = 6
		goto a
	}
	K = aK
	goto L
q:
	m.StepsLeft = b - 1
	aO = Fn7327(m, C, B)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		h = B
		i = L
		j = N
		k = C
		l = O
		n = 7
		goto a
	}
	goto b
r:
	m.G0 = p + 16
	m.StepsLeft = b
	return 0
}
func Fn7380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, af, ag, ah, ai, aj, o, ak, al, am, an, ao, p, c, L, N int32
	var d, ap, aq, ar, as, at, au, av, e, aw, O, F, f, y, ax, P int32
	var ay, az, G, aA, g, aB, z, A, q, aC, Q, aD, R, aE, aF, aG int32
	var S, B, aH, T, U, H, r, s, aI, C, I, J, aJ, aK, aL, V int32
	var aM, W, aN, X, D, E, aO, aP, aQ, Y, Z, aa, ab, aR, t, h int32
	var u, v, aS, aT, aU, ac, K, ad, ae, aV, aW, aX, i, j, k, l int32
	var n, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6 int32
	_ = aP
	x = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	p = l0
	c = l1
	L = x
	N = x
	d = x
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = x
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	f = L
	y = N
h:
	ax = m.G1
	P = 0
	if base.B2i32(ax == P)|base.B2i32(e == P) != 0 {
		goto i
	}
	G = p
j:
	aA = m.G1
	if aA != 0 {
		goto k
	}
	g = G & -3
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	A = g
	q = f
n:
	aC = m.G1
	if q != 0 {
		goto o
	}
	Q = 1
p:
	if Q != 0 {
		goto q
	}
	B = A
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	H = B
	r = q
	s = d
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	J = H
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	V = J
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	D = V
	E = c
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	Y = D
	Z = E
	aa = r
	ab = s
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	t = Y
	h = Z
	u = aa
	v = ab
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	ac = t
	K = h
	ad = u
	ae = v
J:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ak
	c = ao
	L = al
	N = am
	d = an
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = av
	goto f
g:
	O = m.G0
	F = O - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	f = O
	y = F
	goto h
i:
	m.StepsLeft = b - 1
	ay = Fn8777(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		i = p
		j = c
		k = f
		l = d
		n = 0
		goto a
	}
	G = ay
	goto j
k:
	g = G
	goto l
m:
	if g != 0 {
		Y = g
		Z = c
		aa = f
		ab = d
		goto E
	}
	if c == 0 {
		t = g
		h = c
		u = f
		v = d
		goto b
	}
	if c&3 != 0 {
		t = g
		h = c
		u = f
		v = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		t = z
		h = c
		u = f
		v = d
		goto b
	}
	A = z
	q = base.B2i32(z&16415 != 16389)
	goto n
o:
	Q = aC
	goto p
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
O:
	aF = m.G1
	if aF != 0 {
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aG
Q:
	B = S
	goto r
N:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aE = m.G1
	if aE == R {
		i = A
		j = c
		k = q
		l = d
		n = R
		goto a
	}
	goto O
P:
	S = A
	goto Q
s:
	if B&31 != 12 {
		ac = B
		K = c
		ad = q
		ae = d
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	H = U
	r = U
	s = T
	goto t
u:
	C = H
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18081180 {
		V = C
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if I != 0 {
		C = I
		goto R
	}
	J = I
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, r, 18081180)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = J
		j = c
		k = r
		l = s
		n = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	W = c + 20
	if s&1 != 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aN
T:
	D = X
	E = y + 12
	goto B
S:
	X = W
	goto T
C:
	m.StepsLeft = b - 1
	aP = Fn7502(m, D, E)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = D
		j = E
		k = r
		l = s
		n = 3
		goto a
	}
	goto D
F:
	m.G0 = y + 16
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn4103(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = t
		j = h
		k = u
		l = v
		n = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn4020(m, K, 16796388)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = ac
		j = K
		k = ad
		l = ae
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aF, aG, aH, aI, aJ, q, aK, aL, aM, aN, aO, x, r, d, ac int32
	var y, aP, aQ, aR, aS, aT, aU, aV, f, aW, aX, ad, e, aY, ae, aZ int32
	var a0, i, a1, a2, s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc int32
	var c, af, ag, Q, R, bd, be, bf, bg, bh, bi, bj, z, bk, ah, A int32
	var B, bl, ai, bm, aj, bn, bo, g, bp, C, S, D, E, bq, ak, al int32
	var F, G, br, am, bs, bt, an, bu, ao, T, bv, bw, ap, bx, aq, ar int32
	var U, V, by, bz, bA, bB, as, j, bC, at, W, X, Y, Z, aa, bD int32
	var bE, bF, bG, bH, bI, u, bJ, bK, bL, au, bM, bN, bO, av, aw, H int32
	var I, bP, ax, bQ, bR, bS, ay, J, bT, az, aA, bU, bV, K, bW, h int32
	var p, bX, L, bY, v, bZ, b0, b1, aB, b2, N, b3, b4, b5, O, b6 int32
	var b7, aC, b8, b9, aD, aE, ca, cb, cc, ab, cd, ce, cf, k, l, n int32
	var o, cg, ch, ci, cj, ck, cl, w, cm, cn, co int32
	P = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	x = l0
	r = l1
	d = l2
	ac = P
	y = P
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = P
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	e = ac
k:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(f == ae) != 0 {
		goto l
	}
	i = x
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	H = r
	I = y
s:
	bP = m.G1
	if I != 0 {
		goto t
	}
	ax = 1
u:
	if ax != 0 {
		goto v
	}
	J = H
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	h = J
	p = I
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	L = i
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	v = L
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	b1 = m.G1
	if b1 == 0 {
		aC = v
		goto F
	}
	aB = v
G:
	b2 = m.G1
	if b2 != 0 {
		goto H
	}
	N = e + 12
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	O = N
K:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	aC = O
F:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	aE = aC
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
	ab = aE
Q:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = aK
	r = aO
	d = aL
	ac = aM
	y = aN
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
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
	aX = m.G0
	ad = aX - 16
	m.G0 = ad
	e = ad
	goto k
l:
	m.StepsLeft = b - 1
	aZ = Fn7830(m, x, r, 24576)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = x
		l = r
		n = y
		o = 0
		goto a
	}
	i = aZ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	goto o
p:
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto U
	}
	c = d
	af = s
	ag = s
	Q = s
	R = s
V:
	bd = m.G1
	if bd == 2 {
		goto W
	}
	z = s
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	A = af
	B = ag
Z:
	bl = m.G1
	if B != 0 {
		goto aa
	}
	ai = 1
ab:
	if ai == 0 {
		j = A
		goto b
	}
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(z == aj) != 0 {
		goto ac
	}
ad:
	bo = m.G1
	if bo == 0 {
		goto ae
	}
	C = A
	S = B
	D = Q
	E = R
af:
	bq = m.G1
	if bq == 0 {
		goto ag
	}
	F = C
	G = S
ah:
	br = m.G1
	if G != 0 {
		goto ai
	}
	am = 1
aj:
	if am != 0 {
		goto ak
	}
	T = F
al:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	aq = T
	ar = G
an:
	U = aq
	V = ar
ao:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(z == 2) != 0 {
		goto ap
	}
aq:
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	as = U
as:
	j = as
b:
	bC = m.G1
	at = 3145728
	if base.B2i32(bC == 0)&base.B2i32(j&at == at) != 0 {
		goto at
	}
d:
	au = 1
	bM = m.G1
	if bM == au {
		k = i
		l = r
		n = y
		o = au
		goto a
	}
	goto q
U:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	af = bc
	ag = a9
	Q = bb
	R = ba
	goto V
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aa
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Y
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	goto d
W:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	z = bj
	goto X
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah
	B = base.B2i32(ah&1074288640 == 0)
	goto Z
aa:
	ai = bl
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn7531(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		W = A
		X = B
		Y = Q
		Z = R
		aa = 0
		goto c
	}
	goto ad
ae:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&8192 == 0 {
		j = g
		goto b
	}
	if c == 0 {
		j = g
		goto b
	}
	if c&3 != 0 {
		j = g
		goto b
	}
	if g&1073745920 == 0 {
		j = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	C = g
	S = 1
	D = base.B2i32(uint32(g&532676608) < 12582912)
	E = bp
	goto af
ag:
	if D != 0 {
		U = C
		V = S
		goto ao
	}
	ak = 127
	al = int32(uint32(C)>>22) & ak
	F = al
	G = base.B2i32(al != ak)
	goto ah
ai:
	am = br
	goto aj
ak:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(z == 1) != 0 {
		goto au
	}
	ao = F
av:
	T = ao
	goto al
au:
	m.StepsLeft = b - 1
	bt = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		W = F
		X = G
		Y = D
		Z = E
		aa = an
		goto c
	}
	ao = bt
	goto av
am:
	m.StepsLeft = b - 1
	bw = Fn3575(m, T)
	a = m.M
	b = m.StepsLeft
	ap = bw + 12
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	ar = bx
	goto an
ap:
	m.StepsLeft = b - 1
	Fn7521(m, c, E, 0, V)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		W = U
		X = V
		Y = D
		Z = E
		aa = 2
		goto c
	}
	goto aq
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bB
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = j & -3145729
	goto d
r:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	av = 127
	aw = int32(uint32(bO)>>22) & av
	H = aw
	I = base.B2i32(aw != av)
	goto s
t:
	ax = bP
	goto u
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ay = H
ax:
	J = ay
	goto w
aw:
	m.StepsLeft = b - 1
	bR = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = i
		l = H
		n = I
		o = 2
		goto a
	}
	ay = bR
	goto ax
x:
	az = 0
	if J < az {
		K = az
		goto e
	}
	aA = J & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[15]))
	if bU <= aA {
		K = 0
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[16])))
	K = bV
e:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K+71))))
	h = K
	p = bW & 1
	goto y
z:
	if p != 0 {
		aE = i
		goto O
	}
	L = base.B2i32(uint32(i) < 4194304)
	goto A
B:
	if L != 0 {
		aB = L
		goto G
	}
	v = e + 12
	goto C
D:
	m.StepsLeft = b - 1
	Fn7831(m, d, d, v, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		k = v
		l = h
		n = p
		o = 3
		goto a
	}
	goto E
H:
	N = aB
	goto I
J:
	m.StepsLeft = b - 1
	b4 = Fn7832(m, d, N, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		k = N
		l = h
		n = p
		o = 4
		goto a
	}
	O = b4
	goto K
L:
	m.StepsLeft = b - 1
	Fn7584(m, d, O)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = O
		l = h
		n = p
		o = 5
		goto a
	}
	goto M
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	if b9&262144 != 0 {
		goto ay
	}
	aD = 2
az:
	m.StepsLeft = b
	return aD
ay:
	aD = d
	goto az
P:
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	cc = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = cc
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16816346, e)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = ab
		l = h
		n = p
		o = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7880(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aT, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, a3, s, af, G int32
	var H, ag, w, a4, a5, a6, a7, a8, a9, ba, f, bb, ah, ai, I, u int32
	var bc, aj, J, bd, be, bf, bg, bh, ak, bi, bj, al, K, bk, bl, bm int32
	var bn, bo, bp, bq, L, br, bs, x, bt, am, bu, bv, d, bw, bx, N int32
	var by, bz, an, bA, bB, bC, ao, ap, aq, bD, bE, bF, bG, bH, bI, ar int32
	var bJ, bK, bL, as, bM, c, bN, at, au, O, y, bO, av, g, i, P int32
	var z, bP, Q, bQ, bR, bS, bT, bU, R, bV, bW, bX, v, aw, ax, bY int32
	var bZ, b0, b1, b2, b3, b4, ay, b5, b6, b7, S, T, b8, az, b9, ca int32
	var aA, cb, cc, cd, ce, cf, cg, ch, U, ci, cj, ck, aB, aC, cl, h int32
	var cm, cn, co, cp, cq, cr, aD, cs, ct, A, V, cu, cv, cw, cx, cy int32
	var cz, cA, cB, aE, aF, cC, cD, aG, cE, aH, cF, cG, cH, cI, cJ, cK int32
	var aI, cL, cM, cN, aJ, cO, W, cP, X, B, cQ, cR, cS, aK, cT, Y int32
	var aL, aM, aN, Z, aa, C, D, cU, cV, cW, e, cX, aO, E, cY, aP int32
	var cZ, ab, ac, c0, c1, F, c2, aQ, ad, aR, aS, c3, c4, ae, c5, c6 int32
	var c7, j, k, l, n, o, p, c8, c9, da, db, dc, dd, t, de, df int32
	var dg int32
	_ = bz
	q = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	s = l0
	af = q
	G = q
	H = q
	ag = q
	w = q
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	f = q
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	I = af
	u = ag
l:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(f == aj) != 0 {
		goto m
	}
	c = H
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	O = I
	y = G
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	av = s
r:
	g = av
	i = O
	P = y
	z = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	h = P
u:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	W = z
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	B = W
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aK = i
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
	aM = g
	aN = aK
C:
	Z = aM
	aa = aN
	C = h
	D = B
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	e = aa
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	E = Z
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	ac = E
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	F = ac
b:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	aQ = F
	ad = e
	aR = C
	aS = D
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	ae = aQ
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	c7 = m.G1
	if c7 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = aY
	af = a3
	G = aZ
	H = a0
	ag = a1
	w = a2
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = p
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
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
	f = ba
	goto j
k:
	ah = m.G0
	ai = ah - 16
	m.G0 = ai
	I = ah
	u = ai
	goto l
m:
	J = 0
	bd = m.G1
	if bd == 2 {
		goto T
	}
	al = J
	K = J
U:
	bk = m.G1
	if bk == 2 {
		goto V
	}
	L = J
W:
	br = m.G1
	if br == 0 {
		goto X
	}
	x = al
Y:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(L == am) != 0 {
		goto Z
	}
	d = x
aa:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
	N = K
ac:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(L == 1) != 0 {
		goto ad
	}
ae:
	bB = m.G1
	if bB == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
		j = s
		k = I
		l = G
		n = H
		o = w
		p = 0
		goto a
	}
	c = as
	goto n
T:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = bi
	K = bj
	goto U
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aq
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	as = 0
	goto c
V:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	L = bq
	goto W
X:
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	x = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	bu = Fn4463(m, x, 8, 40)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		ao = x
		ap = K
		aq = 0
		goto d
	}
	d = bu
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx | 16777216
	N = d + 16
	goto ac
ad:
	m.StepsLeft = b - 1
	bz = Fn7450(m, N, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bA = m.G1
	if bA == an {
		ao = d
		ap = N
		aq = an
		goto d
	}
	goto ae
af:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	as = d
	goto c
o:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = at
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	O = au
	y = base.B2i32(au == at)
	goto p
q:
	if y != 0 {
		Z = s
		aa = O
		C = y
		D = w
		goto D
	}
	av = s + 4
	goto r
t:
	Q = 0
	bQ = m.G1
	if bQ == 2 {
		goto ag
	}
	v = i
	aw = Q
	ax = Q
ah:
	bY = m.G1
	if bY == 2 {
		goto ai
	}
	ay = Q
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	S = aw
	T = ax
al:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(ay == az) != 0 {
		goto am
	}
	aA = v
an:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	cl = m.G1
	if cl == aC {
		j = g
		k = i
		l = P
		n = c
		o = z
		p = aC
		goto a
	}
	h = aB
	goto u
ag:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	v = bV
	aw = bX
	ax = bW
	goto ah
ap:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aB = 0
	goto e
ai:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ay = b4
	goto aj
ak:
	m.StepsLeft = b - 1
	b6 = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[75]))
	S = b6
	T = b7
	goto al
am:
	m.StepsLeft = b - 1
	b9 = Fn7961(m, v, S, T)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ap
	}
	aA = b9
	goto an
ao:
	aB = aA
	goto e
v:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	A = c
	V = h
ar:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto as
	}
	aE = 0
at:
	if base.B2i32(cu == 0)|base.B2i32(aE == 0) != 0 {
		goto au
	}
	aG = A
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		j = g
		k = i
		l = h
		n = c
		o = z
		p = 2
		goto a
	}
	W = aJ
	goto w
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(aD)))
	ct = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	A = cs
	V = ct
	goto ar
ax:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aF
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = A
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = V
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aJ = 0
	goto f
as:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aE = cB
	goto at
au:
	aF = 0
	m.StepsLeft = b - 1
	cC = Fn4759(m, A, V, aF)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ax
	}
	aG = cC
	goto av
aw:
	if aG != 0 {
		goto ay
	}
	aH = 0
az:
	aJ = aH
	goto f
ay:
	aH = 6
	goto az
x:
	X = W & -3
	if X != 0 {
		aQ = g
		ad = i
		aR = h
		aS = X
		goto N
	}
	B = X
	goto y
z:
	m.StepsLeft = b - 1
	cR = Fn4775(m, c, h, 6)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = g
		k = i
		l = h
		n = c
		o = B
		p = 3
		goto a
	}
	aK = cR
	goto A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = g + 4
	if Y != 0 {
		g = aL
		i = Y
		P = h
		z = B
		goto s
	}
	aM = aL
	aN = Y
	goto C
E:
	m.StepsLeft = b - 1
	cV = Fn4785(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		j = Z
		k = aa
		l = C
		n = c
		o = D
		p = 4
		goto a
	}
	e = cV
	goto F
G:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aO
	E = base.B2i32(e == aO)
	goto H
I:
	if E != 0 {
		F = E
		goto b
	}
	aP = e & 3
	if aP != 0 {
		F = aP
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ab = cZ & 8
	if ab != 0 {
		F = ab
		goto b
	}
	ac = ab
	goto J
K:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		j = ac
		k = e
		l = C
		n = c
		o = D
		p = 5
		goto a
	}
	goto L
M:
	m.G0 = u + 16
	m.StepsLeft = b
	return e
O:
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = c4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16816190, u)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		j = ae
		k = ad
		l = aR
		n = c
		o = aS
		p = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, cO, cP, cQ, cR, cS, v, cT, cU, cV, cW, cX, cY, aa, ab, ac int32
	var bG, p, bH, cZ, c0, c1, c2, c3, c4, c5, f, c6, c7, bI, bJ, bK int32
	var k, ad, w, c8, bL, c9, da, db, dc, dd, de, df, ae, dg, dh, di int32
	var dj, dk, dl, dm, dn, bM, do, dp, bN, dq, dr, ds, dt, du, dv, bO int32
	var dw, dx, dy, dz, dA, bP, dB, c, dC, af, dD, dE, dF, dG, dH, ag int32
	var dI, dJ, dK, dL, aT, bQ, aU, aV, dM, dN, dO, dP, dQ, dR, dS, ah int32
	var dT, dU, ai, aj, x, dV, bR, dW, dX, ak, dY, bS, dZ, al, am, d0 int32
	var d1, bT, d2, an, d3, d4, d5, bU, d6, aW, aX, aY, aZ, d7, d8, d9 int32
	var ea, eb, ec, ao, ed, ee, ef, bV, bW, eg, a0, eh, ei, G, bX, ej int32
	var a1, ek, el, em, en, eo, a2, ep, eq, er, d, bY, bZ, es, et, eu int32
	var ev, ew, ex, ey, H, ez, eA, b0, a3, I, eB, eC, b1, b2, b3, ap int32
	var eD, b4, eE, eF, a4, eG, y, b5, eH, b6, eI, q, J, eJ, eK, b7 int32
	var eL, aq, eM, a5, ar, eN, eO, eP, b8, a6, b9, eQ, a7, ca, eR, eS int32
	var a8, eT, eU, eV, as, at, au, eW, eX, eY, eZ, e0, e1, a9, e2, e3 int32
	var e4, cb, e5, e, e6, av, e7, e8, e9, fa, fb, K, fc, fd, fe, ff int32
	var fg, r, L, cc, cd, ce, fh, fi, fj, fk, fl, fm, fn, aw, fo, fp int32
	var cf, cg, N, ax, O, fq, ch, fr, ci, fs, ft, ay, fu, fv, fw, az int32
	var ba, fx, z, fy, fz, cj, fA, bb, fB, ck, fC, fD, fE, cl, fF, bc int32
	var fG, cm, aA, fH, bd, be, bf, fI, fJ, fK, fL, fM, fN, P, fO, fP int32
	var fQ, cn, fR, bg, fS, Q, fT, fU, aB, fV, fW, fX, fY, fZ, R, f0 int32
	var f1, f2, f3, f4, S, A, co, cp, bh, f5, f6, f7, f8, f9, ga, gb int32
	var aC, gc, gd, cq, ge, gf, bi, l, gg, aD, gh, cr, gi, gj, aE, gk int32
	var gl, aF, gm, gn, cs, gp, bj, gq, gr, gs, bk, bl, bm, gt, ct, gu int32
	var gv, gw, bn, bo, bp, bq, br, gx, gy, gz, gA, gB, gC, T, gD, gE int32
	var gF, gG, gH, gI, cu, aG, gJ, aH, gK, gL, gM, gN, gO, U, gP, gQ int32
	var gR, gS, gT, V, bs, cv, bt, bu, gU, gV, gW, gX, gY, gZ, g0, s int32
	var g1, g2, aI, aJ, W, g3, cw, g4, g5, n, g6, g7, o, t, g8, g9 int32
	var ha, hb, cx, hc, cy, hd, bv, he, hf, hg, aK, hh, hi, hj, aL, hk int32
	var hl, hm, aM, hn, ho, hp, bw, hq, hr, hs, B, C, D, E, ht, hu int32
	var hv, hw, hx, hy, X, hz, hA, hB, hC, aN, hD, hE, hF, cz, hG, hH int32
	var hI, hJ, hK, aO, hL, hM, hN, hO, aP, u, aQ, cA, hP, hQ, hR, hS int32
	var hT, hU, hV, bx, hW, hX, cB, Y, hY, cC, hZ, h0, h1, h2, by, h3 int32
	var h4, cD, bz, h5, h6, cE, h7, h8, cF, cG, cH, h9, ia, ib, ic, id int32
	var ie, aR, ig, ih, ii, ij, ik, cI, cJ, il, im, in, io, ip, iq, bA int32
	var ir, is, it, aS, bB, bC, iu, iv, iw, ix, iy, iz, iA, bD, iB, cK int32
	var iC, iD, bE, iE, cL, iF, iG, cM, cN, iH, iI, iJ, iK, iL, iM, bF int32
	var iN, iO, iP, iQ, iR, g, h, i, j, iS, iT, iU, iV, iW, iX, F int32
	var iY, iZ, i0 int32
	_, _ = gu, h6
	Z = 0
	cO = m.G1
	if cO == 2 {
		goto v
	}
	aa = l0
	ab = l1
	ac = l2
	bG = Z
	p = Z
	bH = Z
w:
	cZ = m.G1
	if cZ == 2 {
		goto x
	}
	f = Z
y:
	c6 = m.G1
	if c6 == 0 {
		goto z
	}
	k = aa
	ad = bG
	w = bH
A:
	c8 = m.G1
	bL = 0
	if base.B2i32(c8 == bL)|base.B2i32(f == bL) != 0 {
		goto B
	}
	c = ab
C:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	a0 = ad
E:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto F
	}
	G = base.B2i32(a0 == 0)
G:
	if G != 0 {
		goto H
	}
	bX = 1
I:
	if bX != 0 {
		goto J
	}
	cI = G
	cJ = p
K:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 8) != 0 {
		goto L
	}
M:
	iR = m.G1
	if iR == 0 {
		goto N
	}
	m.StepsLeft = b
	return
v:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 24
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = cT
	ab = cY
	ac = cU
	bG = cV
	p = cW
	bH = cX
	goto w
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = j
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = w
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	m.StepsLeft = b
	return
x:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	f = c5
	goto y
z:
	c7 = m.G0
	bI = c7 - 16
	m.G0 = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[76]))
	if aa != 0 {
		goto O
	}
	bK = bJ
P:
	k = bK
	ad = bJ
	w = bI
	goto A
O:
	bK = aa
	goto P
B:
	c9 = m.G1
	if c9 == 2 {
		goto Q
	}
	ae = ab
R:
	dg = m.G1
	dh = m.G1
	if dh == 2 {
		goto S
	}
	bM = 0
T:
	if base.B2i32(dg == 0)|base.B2i32(bM == 0) != 0 {
		goto U
	}
	bN = ae
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dB = m.G1
	if dB == 1 {
		g = ab
		h = ad
		i = p
		j = 0
		goto a
	}
	c = bP
	goto C
Q:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ae = df
	goto R
X:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bO
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ae
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bO
	bP = 0
	goto i
S:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bM = dn
	goto T
U:
	m.StepsLeft = b - 1
	do = Fn6094(m, ae, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto X
	}
	bN = do
	goto V
W:
	bP = bN
	goto i
D:
	af = 0
	dD = m.G1
	if dD == 2 {
		goto Y
	}
	aT = c
	bQ = af
	aU = af
	aV = af
Z:
	dM = m.G1
	if dM == 2 {
		goto aa
	}
	ah = af
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	aj = aT
	x = bQ
ad:
	dV = m.G1
	bR = 0
	if base.B2i32(dV == bR)|base.B2i32(ah == bR) != 0 {
		goto ae
	}
	ak = aU
af:
	dY = m.G1
	if dY == 0 {
		goto ag
	}
	al = aj
	am = aV
ah:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(ah == 1) != 0 {
		goto ai
	}
	an = al
aj:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ah == 2) != 0 {
		goto ak
	}
	bU = an
al:
	d6 = m.G1
	if d6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bW = 1
	eg = m.G1
	if eg == bW {
		g = c
		h = ad
		i = p
		j = bW
		goto a
	}
	a0 = bV
	goto E
Y:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aT = dI
	bQ = dJ
	aU = dL
	aV = dK
	goto Z
d:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aZ
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aX
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bV = 0
	goto j
aa:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ah = dS
	goto ab
ac:
	dU = m.G0
	ai = dU - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aT
	aj = ai + 12
	x = ai
	goto ad
ae:
	m.StepsLeft = b - 1
	dW = Fn7611(m, aj)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aW = aj
		aX = aU
		aY = aV
		aZ = 0
		goto d
	}
	ak = dW
	goto af
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	al = bS
	am = dZ
	goto ah
ai:
	m.StepsLeft = b - 1
	d1 = Fn3570(m, al)
	a = m.M
	b = m.StepsLeft
	bT = 1
	d2 = m.G1
	if d2 == bT {
		aW = al
		aX = ak
		aY = am
		aZ = bT
		goto d
	}
	an = d1
	goto aj
ak:
	m.StepsLeft = b - 1
	d4 = Fn7935(m, ak, am, an, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aW = an
		aX = ak
		aY = am
		aZ = 2
		goto d
	}
	bU = d4
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = x + 12
	m.G0 = x + 16
	bV = base.B2i32(bU == 10)
	goto j
F:
	G = a0
	goto G
H:
	bX = eh
	goto I
J:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 2) != 0 {
		goto an
	}
	e = G
ao:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 3) != 0 {
		goto ap
	}
	bg = p
aq:
	fS = m.G1
	if fS != 0 {
		goto ar
	}
	Q = base.B2i32(bg == 0)
as:
	fT = m.G1
	if fT == 0 {
		goto at
	}
au:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
aw:
	gH = m.G1
	if gH == 0 {
		goto ax
	}
	aG = Q
ay:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	aN = aG
aB:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 6) != 0 {
		goto aC
	}
aD:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 7) != 0 {
		goto aE
	}
aF:
	ik = m.G1
	if ik == 0 {
		goto aG
	}
	cI = e
	cJ = aN
	goto K
an:
	a1 = 0
	ek = m.G1
	if ek == 2 {
		goto aH
	}
	d = c
	bY = a1
	bZ = a1
aI:
	es = m.G1
	if es == 2 {
		goto aJ
	}
	H = a1
aK:
	ez = m.G1
	if ez == 0 {
		goto aL
	}
	a3 = bY
	I = bZ
aM:
	eB = m.G1
	if eB|a3 == 0 {
		goto aN
	}
	ap = a3
aO:
	eD = m.G1
	b4 = 0
	if base.B2i32(eD == b4)|base.B2i32(H == b4) != 0 {
		goto aP
	}
	a4 = d
aQ:
	eG = m.G1
	if eG == 0 {
		a6 = a4
		b9 = ap
		goto aR
	}
	y = a4
	b5 = ap
aS:
	eH = m.G1
	if eH == 0 {
		goto aT
	}
	q = y
	J = b5
e:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(H == 1) != 0 {
		goto aU
	}
	aq = J
aV:
	eM = m.G1
	if base.B2i32(eM == 0)&base.B2i32(aq == 2) != 0 {
		a7 = q
		ca = aq
		goto aW
	}
	a5 = q
	ar = aq
aX:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(H == 2) != 0 {
		goto aY
	}
	b8 = a5
aZ:
	a6 = b8
	b9 = ar
aR:
	eQ = m.G1
	if eQ == 0 {
		goto a0
	}
	a7 = a6
	ca = b9
aW:
	eR = m.G1
	if eR == 0 {
		goto a1
	}
	a8 = a7
a2:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(H == 3) != 0 {
		goto a3
	}
a4:
	eV = m.G1
	if eV == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		g = c
		h = G
		i = p
		j = 2
		goto a
	}
	e = cb
	goto ao
aH:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(a2)))
	eq = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	er = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	d = ep
	bY = er
	bZ = eq
	goto aI
c:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = au
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = as
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = I
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	cb = 0
	goto k
aJ:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	H = ey
	goto aK
aL:
	eA = m.G0
	b0 = eA - 16
	m.G0 = b0
	a3 = base.B2i32(d&255 == 14)
	I = b0
	goto aM
aN:
	eC = base.B2i32(d == 0)
	if d == 0 {
		q = d
		J = eC
		goto e
	}
	b1 = d & 3
	if b1 != 0 {
		q = d
		J = b1
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = base.B2i32(b2&31 != 20)
	if b2&31 != 20 {
		y = d
		b5 = b3
		goto aS
	}
	ap = b3
	goto aO
aP:
	m.StepsLeft = b - 1
	eE = Fn7932(m, d)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		as = d
		at = ap
		au = 0
		goto c
	}
	a4 = eE
	goto aQ
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	eI = base.B2i32(b6&31 != 5)
	if b6&31 != 5 {
		q = y
		J = eI
		goto e
	}
	a5 = y
	ar = y
	goto aX
aU:
	m.StepsLeft = b - 1
	eK = Fn6096(m, q, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eL = m.G1
	if eL == b7 {
		as = q
		at = J
		au = b7
		goto c
	}
	aq = eK
	goto aV
aY:
	m.StepsLeft = b - 1
	eO = Fn7941(m, ar)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		as = a5
		at = ar
		au = 2
		goto c
	}
	b8 = eO
	goto aZ
a0:
	m.G0 = I + 16
	cb = a6
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	eS = *(*int32)(unsafe.Add(a, _consts[10]))
	a8 = eS
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3993(m, a8, 16860708, I)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		as = a8
		at = ca
		au = 3
		goto c
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	av = 0
	e7 = m.G1
	if e7 == 2 {
		goto a6
	}
	r = k
	L = e
	cc = av
	cd = av
	ce = av
a7:
	fh = m.G1
	if fh == 2 {
		goto a8
	}
	aw = av
a9:
	fo = m.G1
	if fo == 0 {
		goto ba
	}
	N = cc
	ax = cd
	O = ce
bb:
	fq = m.G1
	if ax != 0 {
		goto bc
	}
	ch = 1
bd:
	if ch == 0 {
		aA = N
		goto f
	}
	fr = m.G1
	ci = 0
	if base.B2i32(fr == ci)|base.B2i32(aw == ci) != 0 {
		goto be
	}
	ay = ax
bf:
	fu = m.G1
	if fu == 0 {
		goto bg
	}
	az = N
	ba = ay
bh:
	fx = m.G1
	if fx == 0 {
		goto bi
	}
	z = az
bj:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aw == 1) != 0 {
		goto bk
	}
	bb = ba
bl:
	fB = m.G1
	if bb != 0 {
		goto bm
	}
	ck = 1
bn:
	if ck == 0 {
		bc = z
		goto l
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aw == 2) != 0 {
		goto bo
	}
	cl = r
bp:
	fF = m.G1
	if cl|fF == 0 {
		aA = z
		goto f
	}
	bc = z
l:
	fG = m.G1
	if fG != 0 {
		goto bq
	}
	cm = 6
br:
	aA = cm
f:
	fH = m.G1
	if fH == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		g = c
		h = e
		i = p
		j = 3
		goto a
	}
	bg = cn
	goto aq
a6:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	fd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	r = fc
	L = fg
	cc = fd
	cd = fe
	ce = ff
	goto a7
g:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bf
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = O
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	cn = 0
	goto m
a8:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aw = fn
	goto a9
ba:
	fp = m.G0
	cf = fp - 16
	m.G0 = cf
	cg = 0
	N = cg
	ax = base.B2i32(r == cg)
	O = cf
	goto bb
bc:
	ch = fq
	goto bd
be:
	m.StepsLeft = b - 1
	fs = Fn8548(m, r, L, O)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bd = N
		be = ax
		bf = 0
		goto g
	}
	ay = fs
	goto bf
bg:
	fv = base.B2i32(ay == 0)
	if ay == 0 {
		aA = N
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	az = base.B2i32(fw != 10)
	ba = fv
	goto bh
bi:
	if az != 0 {
		bc = az
		goto l
	}
	z = 0
	goto bj
bk:
	m.StepsLeft = b - 1
	fz = Fn8529(m, r, L, 0)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fA = m.G1
	if fA == cj {
		bd = z
		be = ba
		bf = cj
		goto g
	}
	bb = fz
	goto bl
bm:
	ck = fB
	goto bn
bo:
	m.StepsLeft = b - 1
	fD = Fn8527(m, r, L)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		bd = z
		be = bb
		bf = 2
		goto g
	}
	cl = fD
	goto bp
bq:
	cm = bc
	goto br
bs:
	m.G0 = O + 16
	cn = aA
	goto m
ar:
	Q = bg
	goto as
at:
	if Q != 0 {
		aN = Q
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	goto au
av:
	aB = 0
	fV = m.G1
	if fV == 2 {
		goto bt
	}
	S = 16994809
	A = w
	co = aB
	cp = aB
	bh = aB
bu:
	f5 = m.G1
	if f5 == 2 {
		goto bv
	}
	aC = aB
bw:
	gc = m.G1
	if gc == 0 {
		goto bx
	}
	bi = co
	l = cp
by:
	gg = m.G1
	if gg == 0 {
		goto bz
	}
	aD = bi
bA:
	gh = m.G1
	cr = 0
	if base.B2i32(gh == cr)|base.B2i32(aC == cr) != 0 {
		goto bB
	}
	aE = aD
bC:
	gk = m.G1
	if gk == 0 {
		goto bD
	}
	aF = bh
bE:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(aC == 1) != 0 {
		goto bF
	}
	bj = A
bG:
	gq = m.G1
	if gq == 0 {
		goto bH
	}
	bk = S
	bl = bj
	bm = aE
bI:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aC == 2) != 0 {
		goto bJ
	}
n:
	gw = m.G1
	if gw == 0 {
		goto bK
	}
o:
	gG = m.G1
	if gG == 1 {
		g = c
		h = e
		i = Q
		j = 4
		goto a
	}
	goto aw
bt:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 20
	fZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(R)))
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = f0
	A = f4
	co = f1
	cp = f2
	bh = f3
	goto bu
h:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = br
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bq
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 20
	goto o
bv:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	aC = gb
	goto bw
bx:
	gd = m.G0
	cq = gd - 16
	m.G0 = cq
	m.StepsLeft = b - 1
	ge = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bi = base.B2i32(gf == 2)
	l = cq
	goto by
bz:
	if bi != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	aD = l + 8
	goto bA
bB:
	m.StepsLeft = b - 1
	gi = Fn8830(m, aD)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bn = S
		bo = A
		bp = aD
		bq = bh
		br = 0
		goto h
	}
	aE = gi
	goto bC
bD:
	gl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = gl
	goto bE
bF:
	m.StepsLeft = b - 1
	gn = Fn4000(m, 0, aE, aF, S, A)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gp = m.G1
	if gp == cs {
		bn = S
		bo = A
		bp = aE
		bq = aF
		br = cs
		goto h
	}
	bj = gn
	goto bG
bH:
	gr = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bj
	gs = *(*int32)(unsafe.Add(a, _consts[48]))
	bk = gr
	bl = gs
	bm = l + 12
	goto bI
bJ:
	ct = 1
	m.StepsLeft = b - 1
	gu = Fn8712(m, bk, bl, ct, bm)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == ct {
		bn = bk
		bo = bl
		bp = bm
		bq = aF
		br = 2
		goto h
	}
	goto n
bK:
	m.G0 = l + 16
	goto o
ax:
	if e&1 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	gI = Fn7945(m, e)
	a = m.M
	b = m.StepsLeft
	cu = gI
bM:
	aG = cu
	goto ay
bL:
	cu = e<<8 | 14
	goto bM
az:
	aH = 0
	gK = m.G1
	if gK == 2 {
		goto bN
	}
	V = k
	bs = aG
	cv = aH
	bt = aH
	bu = aH
bO:
	gU = m.G1
	if gU == 2 {
		goto bP
	}
	s = aH
bQ:
	g1 = m.G1
	if g1 == 0 {
		goto bR
	}
	aJ = bs
	W = cv
bS:
	g3 = m.G1
	cw = 0
	if base.B2i32(g3 == cw)|base.B2i32(s == cw) != 0 {
		goto bT
	}
	n = aJ
bU:
	g6 = m.G1
	if g6 == 0 {
		goto bV
	}
	o = bt
	t = bu
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
bY:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(s == 1) != 0 {
		goto bZ
	}
	cy = n
b0:
	hd = m.G1
	if hd == 0 {
		goto b1
	}
	bv = cy
b2:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(s == 2) != 0 {
		goto b3
	}
	aK = bv
b4:
	hh = m.G1
	if hh == 0 {
		goto b5
	}
	aL = aK
b6:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(s == 3) != 0 {
		goto b7
	}
b8:
	hm = m.G1
	if hm == 0 {
		goto b9
	}
	aM = aL
p:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(s == 4) != 0 {
		goto ca
	}
	bw = aM
cb:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(s == 5) != 0 {
		goto cc
	}
cd:
	hs = m.G1
	if hs == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hC = m.G1
	if hC == 1 {
		g = c
		h = e
		i = aG
		j = 5
		goto a
	}
	goto aA
bN:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 20
	gO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(U)))
	gQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = gP
	bs = gT
	cv = gQ
	bt = gR
	bu = gS
	goto bO
b:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = E
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = D
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 20
	goto q
bP:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	s = g0
	goto bQ
bR:
	g2 = m.G0
	aI = g2 - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bs
	aJ = aI + 12
	W = aI
	goto bS
bT:
	m.StepsLeft = b - 1
	g4 = Fn7957(m, aJ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		B = aJ
		C = bt
		D = bu
		E = 0
		goto b
	}
	n = g4
	goto bU
bV:
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	o = g7
	t = base.B2i32(n == 0)
	goto bW
bX:
	if t != 0 {
		bv = n
		goto b2
	}
	m.StepsLeft = b - 1
	g9 = Fn7951(m, n)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		aM = n
		goto p
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	hb = Fn8533(m, V, n)
	a = m.M
	b = m.StepsLeft
	cx = 1
	hc = m.G1
	if hc == cx {
		B = n
		C = o
		D = t
		E = cx
		goto b
	}
	cy = hb
	goto b0
b1:
	m.G0 = W + 16
	goto q
b3:
	m.StepsLeft = b - 1
	hf = Fn7964(m, o)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		B = bv
		C = o
		D = t
		E = 2
		goto b
	}
	aK = hf
	goto b4
b5:
	hi = base.B2i32(aK == 0)
	if aK == 0 {
		aM = hi
		goto p
	}
	hj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aL = hj
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn8546(m, V, aL)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		B = aL
		C = o
		D = t
		E = 3
		goto b
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	ho = Fn7536(m, 16877972, 49)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		B = aM
		C = o
		D = t
		E = 4
		goto b
	}
	bw = ho
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4121(m, bw, V, o)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		B = bw
		C = o
		D = t
		E = 5
		goto b
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn8433(m, ac, k, c)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		g = c
		h = e
		i = aN
		j = 6
		goto a
	}
	goto aD
aE:
	cz = 0
	hG = m.G1
	if hG == 2 {
		goto cf
	}
	aP = k
	u = e
	aQ = ac
	cA = cz
cg:
	hP = m.G1
	if hP == 2 {
		goto ch
	}
	bx = cz
ci:
	hW = m.G1
	if hW == 0 {
		goto cj
	}
	Y = cA
ck:
	hY = m.G1
	cC = 0
	if base.B2i32(hY == cC)|base.B2i32(bx == cC) != 0 {
		goto cl
	}
cm:
	h0 = m.G1
	if h0 == 0 {
		goto cn
	}
	by = aQ
co:
	h3 = m.G1
	if h3 == 0 {
		goto cp
	}
	bz = u
cq:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(bx == 1) != 0 {
		goto cr
	}
r:
	h8 = m.G1
	if h8 == 0 {
		goto cs
	}
s:
	ij = m.G1
	if ij == 1 {
		g = c
		h = e
		i = aN
		j = 7
		goto a
	}
	goto aF
cf:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 16
	hK = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(aO)))
	hM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = hL
	u = hM
	aQ = hN
	cA = hO
	goto cg
t:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = cH
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Y
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	goto s
ch:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	bx = hV
	goto ci
cj:
	hX = m.G0
	cB = hX - 16
	m.G0 = cB
	Y = cB
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn8523(m, aP, u, aQ)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		cF = u
		cG = aQ
		cH = 0
		goto t
	}
	goto cm
cn:
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+200))))
	by = base.B2i32(h2&1 == 0)
	goto co
cp:
	if by != 0 {
		goto r
	}
	if u&1 != 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	h4 = Fn7945(m, u)
	a = m.M
	b = m.StepsLeft
	cD = h4
cu:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cD
	bz = Y + 12
	goto cq
ct:
	cD = u<<8 | 14
	goto cu
cr:
	m.StepsLeft = b - 1
	h6 = Fn8686(m, aP, 2929, bz)
	a = m.M
	b = m.StepsLeft
	cE = 1
	h7 = m.G1
	if h7 == cE {
		cF = bz
		cG = by
		cH = cE
		goto t
	}
	goto r
cs:
	m.G0 = Y + 16
	goto s
aG:
	m.G0 = w + 16
	m.StepsLeft = b
	return
L:
	im = m.G1
	if im == 2 {
		goto cv
	}
	aS = 16793641
	bB = k
	bC = c
cw:
	iu = m.G1
	if iu == 2 {
		goto cx
	}
	bD = 0
cy:
	iB = m.G1
	cK = 0
	if base.B2i32(iB == cK)|base.B2i32(bD == cK) != 0 {
		goto cz
	}
	bE = aS
cA:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(bD == 1) != 0 {
		goto cB
	}
cC:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
cE:
	iQ = m.G1
	if iQ == 1 {
		g = c
		h = cI
		i = cJ
		j = 8
		goto a
	}
	goto M
cv:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bA)))
	is = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aS = ir
	bB = is
	bC = it
	goto cw
u:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = cN
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cM
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	goto cE
cx:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	bD = iA
	goto cy
cz:
	m.StepsLeft = b - 1
	iC = Fn7538(m, aS)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		cM = aS
		cN = 0
		goto u
	}
	bE = iC
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn4121(m, bE, bB, bC)
	a = m.M
	b = m.StepsLeft
	cL = 1
	iF = m.G1
	if iF == cL {
		cM = bE
		cN = cL
		goto u
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, u, v, w, D int32
	var P, aj, ak, al, am, an, ao, ap, e, aq, ar, o, f, as, Q, at int32
	var au, av, aw, ax, x, ay, az, aA, aB, c, y, p, E, aC, aD, aE int32
	var aF, aG, aH, aI, R, aJ, aK, F, aL, S, G, aM, T, aN, aO, H int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, aZ, U, a0, d, a1 int32
	var a2, V, A, g, a3, W, I, J, a4, X, a5, B, a6, C, a7, a8 int32
	var a9, q, ba, r, bb, K, L, bc, bd, be, h, bf, bg, bh, bi, bj int32
	var s, bk, bl, bm, Y, bn, i, j, k, l, bo, bp, bq, br, bs, bt int32
	var t, bu, bv, bw int32
	var N int64
	O = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	u = l0
	v = l1
	w = l2
	D = l3
	P = O
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	e = O
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	f = P
l:
	as = m.G1
	Q = 0
	if base.B2i32(as == Q)|base.B2i32(e == Q) != 0 {
		goto m
	}
	d = w
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	A = u
	g = v
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	J = A
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	B = J
b:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	C = B
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	q = d
x:
	ba = m.G1
	if ba != 0 {
		goto y
	}
	r = base.B2i32(q&1 == 0)
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	L = q
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	h = L
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	s = h
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	Y = s
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = ae
	v = ai
	w = af
	D = ag
	P = ah
	goto h
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = l
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto j
k:
	ar = m.G0
	o = ar - 32
	m.G0 = o
	N = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(o))) = N
	f = o
	goto l
m:
	at = m.G1
	if at == 2 {
		goto O
	}
	c = f
	y = u
	p = v
	E = w
P:
	aC = m.G1
	if aC == 2 {
		goto Q
	}
	R = 0
R:
	aJ = m.G1
	if aJ == 0 {
		goto S
	}
	F = E
T:
	aL = m.G1
	if aL == 0 {
		goto U
	}
	G = y
V:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(R == T) != 0 {
		goto W
	}
X:
	aO = m.G1
	if aO == 0 {
		goto Y
	}
	H = G
d:
	aP = m.G1
	if aP == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G1
	if a0 == 1 {
		i = u
		j = v
		k = w
		l = 0
		goto a
	}
	d = U
	goto n
O:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = ay
	y = az
	p = aA
	E = aB
	goto P
aa:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = F
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	U = 0
	goto e
Q:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	R = aI
	goto R
S:
	m.StepsLeft = b - 1
	aK = Fn3564(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	F = aK
	goto T
U:
	if y != 0 {
		H = y
		goto d
	}
	S = 17013876
	if p == 0 {
		H = S
		goto d
	}
	G = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = F<<22 | -1073733627
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = p
	*(*int32)(unsafe.Add(a, uint32(c+16))) = H
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aQ
	U = c
	goto e
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = D | a2&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	A = base.B2i32(d == 0)
	g = V
	goto p
q:
	if A != 0 {
		B = A
		goto b
	}
	W = d & 3
	if W != 0 {
		B = W
		goto b
	}
	I = g & 2048
	if I != 0 {
		B = I
		goto b
	}
	J = I
	goto r
s:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a5 = m.G1
	if a5 == X {
		i = J
		j = g
		k = d
		l = X
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	C = f + 24 | 1
	goto v
w:
	m.StepsLeft = b - 1
	a8 = Fn7513(m, 18691688, C, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		i = C
		j = g
		k = d
		l = 2
		goto a
	}
	q = a8
	goto x
y:
	r = C
	goto z
A:
	if r != 0 {
		h = q
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(q&-2)))
	if K&255 == 14 {
		s = K
		goto c
	}
	L = K
	goto B
C:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = r
		j = g
		k = L
		l = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if h == 0 {
		goto f
	}
	if h&2 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg&31 == 20 {
		s = h
		goto c
	}
f:
	goto H
I:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = r
		j = g
		k = h
		l = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	bl = Fn7932(m, s)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		i = r
		j = g
		k = s
		l = 5
		goto a
	}
	Y = bl
	goto M
N:
	m.G0 = f + 32
	m.StepsLeft = b
	return Y
}
func Fn7958(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, at, au, av, aw, ax, o, ay, az, aA, aB, aC, c, U, V, W int32
	var G, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, p, X, w, x, f int32
	var aM, Y, aN, aO, g, aP, j, aQ, y, aR, z, Z, H, I, aS, aa int32
	var aT, aU, k, J, aV, ab, ac, ad, e, ae, aW, af, ag, aX, K, ah int32
	var ai, aj, ak, al, L, N, A, aY, l, h, B, aZ, O, a0, a1, a2 int32
	var a3, a4, am, a5, a6, d, an, a7, a8, a9, ba, bb, bc, bd, ao, be int32
	var C, ap, bf, bg, P, Q, bh, aq, bi, bj, ar, D, bk, bl, bm, bn int32
	var bo, bp, bq, as, br, bs, bt, E, bu, F, bv, bw, bx, by, R, S int32
	var T, bz, bA, bB, q, r, s, t, u, bC, bD, bE, bF, bG, bH, v int32
	var bI, bJ, bK int32
	n = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	c = l0
	U = n
	V = n
	W = n
	G = n
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	i = n
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	w = U
	x = V
	f = W
m:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(i == Y) != 0 {
		goto n
	}
	g = w
o:
	aP = m.G1
	if aP != 0 {
		goto p
	}
	j = base.B2i32(g == 0)
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	y = x
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	H = g
	I = y
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	k = H
	J = I
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	ad = J
A:
	e = k
	ae = ad
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	aj = c
	ak = e
	al = ae
D:
	L = aj
	N = ak
	A = al
d:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	l = L
	h = N
	B = A
e:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	F = B
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
I:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	by = m.G1
	if by == 0 {
		goto L
	}
	R = l
	S = h
	T = F
f:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = ay
	U = aC
	V = az
	W = aA
	G = aB
	goto i
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = u
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto k
l:
	aL = m.G0
	p = aL - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c
	X = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = X
	w = p + 24 | 1
	x = X
	f = p
	goto m
n:
	m.StepsLeft = b - 1
	aN = Fn7512(m, 18691688, w)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		q = c
		r = w
		s = x
		t = G
		u = 0
		goto a
	}
	g = aN
	goto o
p:
	j = G
	goto q
r:
	if j != 0 {
		L = c
		N = g
		A = x
		goto d
	}
	y = base.B2i32(g&1 == 0)
	goto s
t:
	if y != 0 {
		k = g
		J = y
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	Z = base.B2i32(z&255 == 14)
	if z&255 == 14 {
		e = z
		ae = Z
		goto B
	}
	H = z
	I = Z
	goto u
v:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aT = m.G1
	if aT == aa {
		q = c
		r = H
		s = I
		t = j
		u = aa
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if k&2 != 0 {
		R = c
		S = k
		T = J
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = base.B2i32(ab&31 != 20)
	if ab&31 != 20 {
		R = c
		S = k
		T = ac
		goto f
	}
	ad = ac
	goto A
C:
	if e&255 == 14 {
		goto P
	}
	af = e & 3
	if af != 0 {
		l = c
		h = e
		B = af
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = base.B2i32(ag&31 != 20)
	if ag&31 != 20 {
		l = c
		h = e
		B = aX
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ah = K & -15
	if ah != 0 {
		goto Q
	}
	ai = 0
R:
	aj = ah
	ak = K
	al = ai
	goto D
P:
	L = c
	N = e
	A = int32(uint32(e) >> 8)
	goto d
Q:
	ai = K
	goto R
E:
	m.G0 = f + 32
	m.StepsLeft = b
	return A
F:
	O = 0
	a0 = m.G1
	if a0 == 2 {
		goto S
	}
	d = h
	an = O
T:
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	ao = O
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	C = an
	ap = O
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	Q = C
Z:
	bh = m.G1
	aq = 0
	if base.B2i32(bh == aq)|base.B2i32(ao == aq) != 0 {
		goto aa
	}
	ar = Q
ab:
	D = ar
c:
	bk = m.G1
	if bk == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		q = l
		r = h
		s = B
		t = j
		u = 2
		goto a
	}
	F = E
	goto G
S:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = a5
	an = a6
	goto T
ad:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	E = 0
	goto b
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ao = bd
	goto V
W:
	if d == 2 {
		goto ae
	}
	if d&1 != 0 {
		goto af
	}
	C = 16849216
	ap = base.B2i32(d&254 == 14)
	goto X
ae:
	E = 16850255
	goto b
af:
	E = 16829761
	goto b
Y:
	if ap != 0 {
		D = C
		goto c
	}
	if d == 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg&31 == 20 {
		D = C
		goto c
	}
g:
	if d == 6 {
		goto ag
	}
	P = 16872869
ah:
	switch d {
	case 0, 6:
		D = P
		goto c
	default:
	}
	Q = P
	goto Z
ag:
	P = 16866700
	goto ah
aa:
	m.StepsLeft = b - 1
	bi = Fn8440(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ad
	}
	ar = bi
	goto ab
ac:
	E = D
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	goto I
J:
	m.StepsLeft = b - 1
	Fn4013(m, 16880771, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = l
		r = h
		s = F
		t = j
		u = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = R
		r = S
		s = T
		t = j
		u = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7980(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, j, n, F, G, H, I, J, K, L, t, u, az, aA, aB int32
	var aC, aD, aE, aF, v, aG, aH, N, O, w, x, g, aI, P, Q, R int32
	var k, S, T, f, U, h, y, aJ, V, i, o, aK, aL, z, W, X int32
	var aM, p, A, aN, Y, aO, aP, q, aQ, l, aR, aS, aT, r, aU, B int32
	var aV, aW, Z, aX, aY, aa, aZ, ab, s, C, a0, a1, D, E, a2, a3 int32
	var ac, ad, ae, a4, af, a5, ag, ah, ai, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	j = l0
	n = l1
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
	t = 2589
	u = 2588
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	v = e
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	w = F
	x = G
	g = I
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	Q = x
	R = J
	k = K
	S = L
k:
	T = w
	f = Q
	U = H
	h = R
	y = S
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	i = T
	o = U
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	p = i
	A = o
p:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(v == Y) != 0 {
		goto q
	}
	q = p
r:
	aQ = m.G1
	if aQ != 0 {
		goto s
	}
	l = base.B2i32(q != 4)
t:
	aR = m.G1
	if aR == 0 {
		goto u
	}
	r = q
v:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	Z = r
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	ab = l
z:
	s = Z
	C = ab
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	D = s
	E = C
b:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	ac = D
D:
	ad = ac
	ae = E
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
a:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 44
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ao
	n = ay
	F = aq
	G = ar
	H = as
	I = at
	J = au
	K = av
	L = aw
	t = ap
	u = ax
	goto e
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ai
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 44
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = aF
	goto g
h:
	aH = m.G0
	N = aH - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(O <= 0)
	x = O
	g = N
	goto i
j:
	if w != 0 {
		goto a
	}
	P = 0
	Q = P
	R = x - 1
	k = j + 12
	S = P
	goto k
m:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	i = V
	o = base.B2i32(V == 0)
	goto n
o:
	if o != 0 {
		D = i
		E = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	z = 2
	W = *(*int32)(unsafe.Add(a, uint32(f+aL<<(uint(z)%32)+i)))
	X = base.B2i32(uint32(W) < uint32(z))
	if uint32(W) < uint32(z) {
		D = i
		E = X
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+f)))
	p = aM
	A = X
	goto p
q:
	m.StepsLeft = b - 1
	aO = m.T0[u].(func(*base.Module, int32, int32) int32)(m, p, n)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		ag = p
		ah = A
		ai = 0
		goto c
	}
	q = aO
	goto r
s:
	l = A
	goto t
u:
	if l != 0 {
		s = q
		C = l
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = *(*int32)(unsafe.Add(a, uint32(f+aS)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aT
	r = g + 12
	goto v
w:
	B = 1
	m.StepsLeft = b - 1
	aV = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, n, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == B {
		ag = r
		ah = l
		ai = B
		goto c
	}
	Z = aV
	goto x
y:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = f + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ
	ab = aa
	goto z
B:
	a1 = base.B2i32(s == 1)
	if s == 1 {
		goto a
	}
	if h != 0 {
		ad = a1
		ae = C
		goto E
	}
	goto a
C:
	a3 = base.B2i32(h == 0)
	if h == 0 {
		goto a
	}
	ac = a3
	goto D
F:
	af = 1
	T = ad
	f = f + 4
	U = ae
	h = h - af
	y = y + af
	goto l
G:
	m.G0 = g + 16
	goto H
}
func Fn7992(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, i, t, B, C, D, E, F, G, H, u, as, at, au, av, aw int32
	var ax, ay, I, az, aA, J, v, K, aB, aC, w, aD, x, f, j, aE int32
	var L, N, O, k, l, g, P, Q, y, aF, R, h, n, aG, aH, z int32
	var S, T, aI, o, p, aJ, U, aK, aL, A, aM, V, W, aN, q, aO int32
	var aP, X, aQ, Y, aR, Z, aa, ab, r, s, aS, ac, aT, aU, aV, aW int32
	var aX, aY, aZ, d, a0, a1, a2 int32
	e = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	i = l0
	t = l1
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	u = e
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	I = e
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	x = i
	f = C
	j = E
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	N = x
	O = F
	k = G
	l = H
j:
	g = N
	P = B
	Q = D
	y = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto l
	}
	h = P
	n = Q
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	o = h
	p = n
o:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(I == U) != 0 {
		goto p
	}
	A = o
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	aa = A
	ab = p
s:
	r = aa
	s = ab
b:
	aS = m.G1
	if aS == 0 {
		goto t
	}
a:
	aT = m.G1
	if aT == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 40
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ai
	t = ar
	B = ak
	C = al
	D = am
	E = an
	F = ao
	G = ap
	H = aq
	u = aj
	goto d
w:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 40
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
	I = ay
	goto f
g:
	aA = m.G0
	J = 16
	v = aA - J
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	K = i + 20
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+J))))
	if aB&1 == 0 {
		goto x
	}
	w = K
y:
	aD = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = base.B2i32(aD == 0)
	f = w
	j = v
	goto h
x:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	w = aC
	goto y
i:
	if x != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L <= 0 {
		goto a
	}
	N = 0
	O = L
	k = f + 12
	l = f + 8
	goto j
l:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	h = R
	n = base.B2i32(R == 0)
	goto m
n:
	if n != 0 {
		r = h
		s = n
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	z = 2
	S = *(*int32)(unsafe.Add(a, uint32(h+(aH<<(uint(z)%32)+g))))
	T = base.B2i32(uint32(S) < uint32(z))
	if uint32(S) < uint32(z) {
		r = h
		s = T
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+h)))
	o = aI
	p = T
	goto o
p:
	m.StepsLeft = b - 1
	aK = m.T0[t].(func(*base.Module, int32, int32) int32)(m, o, u)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto w
	}
	A = aK
	goto q
r:
	V = A - 1
	switch V {
	case 0:
		goto a
	case 1:
	default:
		r = V
		s = p
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	q = W + (aN<<2 + g)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO&1 == 0 {
		goto z
	}
A:
	X = f + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ - Y
	*(*int32)(unsafe.Add(a, uint32(g+W))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = aR & Y
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	aa = q
	ab = Z
	goto s
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP - 1
	goto A
t:
	ac = y - 1
	if ac != 0 {
		g = g + 4
		P = r
		Q = s
		y = ac
		goto k
	}
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	goto v
}
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, al, am, g int32
	var c, D, E, l, N, O, n, an, ao, ap, aq, ar, as, at, o, au int32
	var av, P, h, p, aw, ax, Q, R, F, i, t, ay, u, G, H, az int32
	var S, aA, aB, T, aC, U, aD, d, aE, v, aF, w, I, aG, aH, V int32
	var aI, J, aJ, j, q, r, s, aK, aL, aM, K, W, X, Y, aN, aO int32
	var L, aP, aQ, aR, x, y, z, A, B, C, aS, aT, aU, aV, aW, aX int32
	var f, aY, aZ, a0 int32
	var Z, a1 int64
	k = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	g = l0
	c = l1
	D = l2
	E = l3
	l = k
	N = k
	O = k
	n = k
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	o = k
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	h = N
	p = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	F = l
	i = h
	t = n
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	H = F
l:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(o == S) != 0 {
		goto m
	}
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	T = H
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	w = T
	I = t
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	J = c
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	j = J
	q = w
	r = i
	s = I
b:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	aM = m.G1
	if aM == 0 {
		goto x
	}
	K = j
	W = q
	X = r
	Y = s
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	L = g
A:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = af
	c = am
	D = ag
	E = ah
	l = ai
	N = aj
	O = ak
	n = al
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 32
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	o = at
	goto f
g:
	av = m.G0
	P = av - 16
	m.G0 = P
	h = base.B2i32(c == 0)
	p = P
	goto h
i:
	if h != 0 {
		j = c
		q = l
		r = h
		s = n
		goto b
	}
	if c&3 != 0 {
		j = c
		q = l
		r = h
		s = n
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		j = c
		q = l
		r = h
		s = n
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	F = R
	i = R
	t = Q
	goto j
k:
	u = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18085216 {
		T = u
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if G != 0 {
		u = G
		goto E
	}
	H = G
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, i, 18085216)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		x = g
		y = c
		z = H
		A = i
		B = t
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = c + 20
	if t&1 == 0 {
		goto F
	}
	d = U
G:
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = *(*int64)(unsafe.Add(a, uint32(aE+192)))
	v = d + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(v)))
	if Z != a1 {
		goto H
	}
I:
	aF = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aF == 0 {
		K = c
		W = d
		X = i
		Y = v
		goto y
	}
	w = d
	I = v
	goto r
F:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	d = aD
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(v))) = Z
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto I
s:
	m.StepsLeft = b - 1
	aH = Fn8040(m, g, c, w, D, E)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		x = g
		y = c
		z = w
		A = i
		B = I
		C = V
		goto a
	}
	J = aH
	goto t
u:
	m.G0 = p + 16
	m.StepsLeft = b
	return J
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16867787)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = g
		y = j
		z = q
		A = r
		B = s
		C = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	L = aO
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16895963, p)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		x = L
		y = K
		z = W
		A = X
		B = Y
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, f, c, N int32
	var O, n, o, an, ao, ap, aq, ar, as, at, p, au, av, P, g, q int32
	var aw, ax, ay, Q, az, aA, R, S, F, h, v, i, aB, w, G, H int32
	var aC, T, aD, aE, U, aF, V, aG, d, aH, x, aI, y, I, aJ, aK int32
	var W, aL, J, aM, r, j, s, t, u, aN, aO, aP, X, K, Y, Z int32
	var aa, aQ, aR, L, aS, aT, aU, z, A, B, C, D, E, aV, aW, aX int32
	var aY, aZ, a0, k, a1, a2, a3 int32
	var ab, a4 int64
	l = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	f = l0
	c = l1
	N = l
	O = l
	n = l
	o = l
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	p = l
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	g = N
	q = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	F = f
	h = g
	v = n
	i = o
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	H = F
l:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(p == T) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	U = H
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	y = U
	I = v
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	J = c
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	r = y
	j = J
	s = h
	t = I
	u = i
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	X = r
	K = j
	Y = s
	Z = t
	aa = u
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	L = X
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ah
	c = am
	N = ai
	O = aj
	n = ak
	o = al
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = E
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	p = at
	goto f
g:
	av = m.G0
	P = av - 16
	m.G0 = P
	g = base.B2i32(c == 0)
	q = P
	goto h
i:
	if g != 0 {
		r = f
		j = c
		s = g
		t = n
		u = o
		goto b
	}
	if c&3 != 0 {
		r = f
		j = c
		s = g
		t = n
		u = o
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		r = f
		j = c
		s = g
		t = n
		u = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Q = 16
	az = *(*int32)(unsafe.Add(a, uint32(ay+Q)))
	aA = *(*int32)(unsafe.Add(a, uint32(az-12)))
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	S = R & -2
	F = S
	h = S
	v = R
	i = aA
	goto j
k:
	w = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18085216 {
		U = w
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if G != 0 {
		w = G
		goto E
	}
	H = G
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18085216)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		z = H
		A = c
		B = h
		C = v
		D = i
		E = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = c + 20
	if v&1 == 0 {
		goto F
	}
	d = V
G:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = *(*int64)(unsafe.Add(a, uint32(aH+192)))
	x = d + 8
	a4 = *(*int64)(unsafe.Add(a, uint32(x)))
	if ab != a4 {
		goto H
	}
I:
	aI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aI == 0 {
		X = d
		K = c
		Y = h
		Z = x
		aa = i
		goto y
	}
	y = d
	I = x
	goto r
F:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	d = aG
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto I
s:
	m.StepsLeft = b - 1
	aK = Fn8042(m, c, y, i)
	a = m.M
	b = m.StepsLeft
	W = 1
	aL = m.G1
	if aL == W {
		z = y
		A = c
		B = h
		C = I
		D = i
		E = W
		goto a
	}
	J = aK
	goto t
u:
	m.G0 = q + 16
	m.StepsLeft = b
	return J
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16867787)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		z = r
		A = j
		B = s
		C = t
		D = u
		E = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	L = aR
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16895963, q)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		z = L
		A = K
		B = Y
		C = Z
		D = aa
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, O, c, W int32
	var n, o, p, av, aw, ax, ay, az, aA, aB, q, aC, h, aD, aE, X int32
	var Y, P, e, f, aF, r, Z, Q, R, S, aG, aa, aH, aI, ab, s int32
	var aJ, ac, aK, i, d, aL, ad, ae, y, z, A, T, B, aM, C, U int32
	var V, aN, af, aO, aP, ag, aQ, ah, aR, ai, aj, j, t, u, v, w int32
	var aS, aT, aU, x, D, E, F, G, aV, aW, aX, H, I, J, K, L int32
	var N, aY, aZ, a0, a1, a2, a3, k, a4, a5, a6 int32
	var a7, a8, a9 int64
	l = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	O = l0
	c = l1
	W = l
	n = l
	o = l
	p = l
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	q = l
g:
	aC = m.G1
	if aC != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	P = h
	e = o
	f = p
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	R = P
	S = n
m:
	aG = m.G1
	aa = 0
	if base.B2i32(aG == aa)|base.B2i32(q == aa) != 0 {
		goto n
	}
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	ab = R
	s = S
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	y = c
	z = ab
	A = s
	T = e
	B = f
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	V = T
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	ag = V
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	j = y
	t = z
	u = A
	v = ag
	w = B
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	x = j
	D = t
	E = u
	F = v
	G = w
c:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = ap
	c = aq
	W = ar
	n = au
	o = as
	p = at
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto g
h:
	h = W
	goto i
j:
	if h != 0 {
		j = c
		t = h
		u = n
		v = o
		w = p
		goto b
	}
	if c&3 != 0 {
		j = c
		t = h
		u = n
		v = o
		w = p
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 12 {
		j = c
		t = h
		u = n
		v = o
		w = p
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	P = Y
	e = X
	f = Y
	goto k
l:
	r = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.B2i32(r == 18085408)
	if r == 18085408 {
		ab = r
		s = Z
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if Q != 0 {
		r = Q
		goto G
	}
	R = Q
	S = Z
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, f, 18085408)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = c
		I = R
		J = S
		K = e
		L = f
		N = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	if e&1 == 0 {
		goto H
	}
	i = ac
I:
	d = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if d == 0 {
		x = d
		D = i
		E = s
		F = e
		G = f
		goto c
	}
	if d&3 != 0 {
		x = d
		D = i
		E = s
		F = e
		G = f
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 != 12 {
		x = d
		D = i
		E = s
		F = e
		G = f
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ae = ad & -2
	y = d
	z = i
	A = ae
	T = ae
	B = ad
	goto s
H:
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	i = aK
	goto I
t:
	C = T
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18084512 {
		ag = C
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if U != 0 {
		C = U
		goto J
	}
	V = U
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, A, 18084512)
	a = m.M
	b = m.StepsLeft
	af = 1
	aO = m.G1
	if aO == af {
		H = y
		I = z
		J = A
		K = V
		L = B
		N = af
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ah = y + 20
	if B&1 != 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aR
L:
	a7 = *(*int64)(unsafe.Add(a, uint32(ai)))
	if a7 == 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(z+8)))
	a9 = *(*int64)(unsafe.Add(a, uint32(O+32)))
	if a8 == a9 {
		goto N
	}
	aj = 0
O:
	m.StepsLeft = b
	return aj
K:
	ai = ah
	goto L
M:
	m.StepsLeft = b
	return 0
N:
	aj = 6
	goto O
A:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16820694)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		H = j
		I = t
		J = u
		K = v
		L = w
		N = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16782526)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		H = x
		I = D
		J = E
		K = F
		L = G
		N = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8100(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, n, T, U, V, aS int32
	var aT, aU, aV, aW, aX, aY, j, aZ, K, W, X, Y, Z, aa, ab, ac int32
	var o, L, e, ad, p, a0, a1, a2, a3, q, r, a4, ae, a5, a6, af int32
	var a7, ag, s, a8, ah, a9, N, f, ba, t, bb, bc, bd, be, bf, u int32
	var bg, bh, bi, bj, d, g, k, ai, bk, bl, bm, bn, bo, bp, bq, O int32
	var br, h, bs, bt, aj, ak, al, v, w, bu, P, am, bv, an, bw, bx int32
	var by, ao, bz, ap, x, y, bA, bB, Q, bC, aq, bD, bE, ar, as, at int32
	var au, bF, bG, bH, bI, bJ, bK, z, bL, bM, bN, av, aw, bO, c, bP int32
	var bQ, ax, A, bR, bS, ay, bT, az, B, C, bU, bV, D, bW, bX, aA int32
	var bY, aB, R, aC, bZ, aD, aE, aF, aG, aH, aI, b0, b1, S, b2, b3 int32
	var b4, b5, E, F, G, H, I, b6, b7, b8, b9, ca, cb, J, cc, cd int32
	var ce int32
	i = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	n = l0
	T = i
	U = i
	V = i
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	j = i
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	o = n
	L = T
	e = U
	ad = i
	p = V
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	q = o
	r = L
m:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(j == ae) != 0 {
		goto n
	}
	af = q
o:
	a7 = m.G1
	if a7 == 0 {
		goto c
	}
	ag = af
	s = r
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	N = ag
	f = p
r:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	c = N
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	A = s
v:
	bR = m.G1
	if bR == 0 {
		goto w
	}
	B = A
	C = e
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	D = C
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
B:
	aA = D
C:
	bY = m.G1
	if bY == 0 {
		goto D
	}
	aE = c
	aF = B
E:
	aG = aE
	aH = aF
	aI = aA
F:
	b0 = m.G1
	if b0 == 0 {
		goto G
	}
	S = aG
H:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aO
	T = aP
	U = aR
	V = aQ
	goto g
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = I
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = E
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = G
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	j = aY
	goto i
j:
	K = 4
	W = *(*int32)(unsafe.Add(a, uint32(n+K)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+K)))
	*(*int32)(unsafe.Add(a, uint32(X+K))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+140)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+244)))
	o = Z
	L = ab
	e = ac
	ad = base.B2i32(ac == 2)
	p = aa
	goto k
l:
	if ad != 0 {
		ag = o
		s = L
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	q = a1
	r = a3
	goto m
n:
	m.StepsLeft = b - 1
	a5 = Fn7284(m, e, q, r)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		E = q
		F = r
		G = e
		H = p
		I = 0
		goto a
	}
	af = a5
	goto o
q:
	ah = s + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	N = ah
	f = a9
	goto r
s:
	t = 0
	bb = m.G1
	if bb == 2 {
		goto M
	}
	d = f
	g = 18089328
	k = t
	ai = t
N:
	bk = m.G1
	if bk == 2 {
		goto O
	}
	O = t
P:
	br = m.G1
	if br != 0 {
		goto Q
	}
	h = base.B2i32(d == 0)
R:
	bs = m.G1
	if bs == 0 {
		goto S
	}
	al = t
	v = k
	w = h
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
V:
	bv = m.G1
	an = 0
	if base.B2i32(bv == an)|base.B2i32(O == an) != 0 {
		goto W
	}
X:
	bx = m.G1
	if bx == 0 {
		goto Y
	}
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	x = v
	y = w
b:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	Q = g
ac:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(O == 1) != 0 {
		goto ad
	}
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = 1
	bO = m.G1
	if bO == aw {
		E = N
		F = s
		G = e
		H = f
		I = aw
		goto a
	}
	c = av
	goto t
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = bg
	g = bh
	k = bj
	ai = bi
	goto N
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = au
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = as
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	av = 0
	goto d
O:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	O = bq
	goto P
Q:
	h = ai
	goto R
S:
	if h != 0 {
		x = k
		y = h
		goto b
	}
	if d&3 != 0 {
		x = k
		y = h
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&31 != 12 {
		x = k
		y = h
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = aj & -2
	al = ak
	v = aj
	w = ak
	goto T
U:
	P = al
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == P {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if am != 0 {
		P = am
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4019(m, w, g)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ar = g
		as = v
		at = w
		au = 0
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ao = d + 20
	if v&1 != 0 {
		goto ah
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bz
ai:
	av = ap
	goto d
ah:
	ap = ao
	goto ai
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = bB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4020(m, d, Q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bD = m.G1
	if bD == aq {
		ar = Q
		as = x
		at = y
		au = aq
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	ax = 3
	A = base.B2i32(bQ&ax == ax)
	goto v
w:
	if A != 0 {
		aG = c
		aH = A
		aI = e
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ay = bS + 16
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT | 2
	az = *(*int32)(unsafe.Add(a, uint32(c+192)))
	B = az
	C = base.B2i32(az == 0)
	goto x
y:
	if C != 0 {
		aA = C
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+196)))
	D = bV
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		E = c
		F = B
		G = D
		H = f
		I = 2
		goto a
	}
	goto B
D:
	aB = c + 160
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = 1
	if uint32(R&3-aC) <= uint32(aC) {
		goto aj
	}
ak:
	aD = f & -3
	if aD != 0 {
		goto c
	}
	aE = aD
	aF = R
	goto E
aj:
	bZ = R & 252
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bZ)
	goto ak
G:
	b1 = *(*int32)(unsafe.Add(a, _consts[77]))
	S = b1
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16903783, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		E = S
		F = aH
		G = aI
		H = f
		I = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return 2
}
func Fn8242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, cc, cd, ce, cf, cg, t, ch, ci, cj, ck, ab, d, a3, aw, cl int32
	var c, cm, cn, co, cp, cq, cr, cs, n, ct, a4, u, cu, cv, cw, cx int32
	var cy, v, cz, cA, cB, cC, cD, e, w, x, a5, a6, cE, cF, cG, cH int32
	var cI, cJ, cK, ac, cL, cM, a7, o, y, cN, cO, a8, a9, ax, z, A int32
	var cP, ad, ay, az, cQ, ba, cR, cS, bb, cT, bc, cU, ae, cV, B, C int32
	var D, cW, bd, cX, cY, be, bf, bg, cZ, c0, c1, aA, c2, c3, c4, aB int32
	var aC, aD, aE, c5, c6, c7, c8, c9, da, E, db, dc, dd, bh, de, p int32
	var df, aF, dg, dh, di, af, bi, aG, dj, F, dk, dl, dm, dn, do, G int32
	var dp, dq, dr, ds, dt, f, H, I, bj, bk, du, dv, dw, dx, dy, dz int32
	var dA, ag, dB, dC, bl, q, J, dD, dE, bm, bn, aH, K, L, dF, ah int32
	var aI, aJ, dG, bo, dH, dI, bp, dJ, bq, dK, ai, dL, N, O, P, dM int32
	var br, dN, dO, bs, bt, bu, dP, dQ, dR, aK, dS, dT, dU, aL, aM, aN int32
	var aO, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, bv, bw, d4, r, d5 int32
	var aj, d6, bx, by, bz, ak, d7, bA, d8, d9, ea, eb, ec, aP, ed, bB int32
	var ee, ef, eg, eh, ei, ej, ek, bC, el, bD, em, al, en, bE, bF, eo int32
	var ep, g, eq, bG, bH, bI, er, bJ, es, et, eu, ev, ew, ex, ey, aQ int32
	var ez, eA, eB, aR, eC, aS, eD, bK, bL, eE, bM, aT, s, eF, am, eG int32
	var bN, eH, bO, eI, eJ, eK, eL, eM, aU, eN, bP, eO, eP, eQ, eR, eS int32
	var eT, eU, bQ, eV, bR, eW, an, eX, bS, bT, eY, eZ, h, e0, bU, bV int32
	var bW, e1, bX, e2, e3, e4, e5, e6, e7, e8, aV, e9, fa, fb, aW, fc int32
	var aX, fd, bY, fe, bZ, ao, ff, fg, fh, fi, fj, fk, b0, fl, fm, ap int32
	var aY, fn, fo, fp, fq, fr, fs, ft, fu, b1, fv, fw, b2, fx, fy, fz int32
	var fA, fB, fC, fD, b3, fE, fF, fG, b4, fH, b5, R, fI, S, T, U int32
	var V, W, fJ, fK, fL, fM, fN, fO, X, fP, fQ, fR int32
	var fS, aq, b6, ar, as, Y, fT, fU, k, b7, b8, i, aZ, a0, b9, at int64
	var au, Z, fV, fW, l, ca, cb, j, a1, a2, aa int64
	av = 0
	cc = m.G1
	if cc == 2 {
		goto n
	}
	ab = l0
	d = l1
	a3 = av
	aw = av
	aq = 0
o:
	cl = m.G1
	if cl != 0 {
		goto p
	}
	c = 0
q:
	cm = m.G1
	if cm == 2 {
		goto r
	}
	n = av
s:
	ct = m.G1
	a4 = 0
	if base.B2i32(ct == a4)|base.B2i32(n == a4) != 0 {
		goto t
	}
	p = aw
u:
	df = m.G1
	if df != 0 {
		goto v
	}
	aF = base.B2i32(d == 0)
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	aG = aF
y:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	r = d
A:
	d5 = m.G1
	if d5 == 0 {
		goto B
	}
	aj = aG
	ar = aq
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	ak = aj
	Y = ar
E:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aS = c
G:
	eD = m.G1
	if eD == 0 {
		aT = ak
		s = aS
		a0 = Y
		goto i
	}
	bK = ak
	bL = aS
	aZ = Y
H:
	eE = m.G1
	if eE != 0 {
		goto I
	}
	bM = base.I32_wrap_i64(aZ)
J:
	aT = bK
	s = bM
	a0 = aZ
i:
	eF = m.G1
	if eF == 0 {
		goto K
	}
	am = aT
	at = a0
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	Z = at
N:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	aX = r
P:
	fd = m.G1
	if fd == 0 {
		ao = aX
		a2 = Z
		goto j
	}
	bY = aX
	a1 = Z
Q:
	fe = m.G1
	if fe != 0 {
		goto R
	}
	bZ = base.I32_wrap_i64(a1)
S:
	ao = bZ
	a2 = a1
j:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 4) != 0 {
		goto T
	}
	b5 = s
U:
	R = b5
b:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	fS = *(*int64)(unsafe.Add(a, uint32(t)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = ch
	d = ck
	a3 = ci
	aw = cj
	aq = fS
	goto o
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = W
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = V
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 24
	m.StepsLeft = b
	return 0
p:
	c = a3
	goto q
r:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	n = cs
	goto s
t:
	u = 0
	cu = m.G1
	if cu == 2 {
		goto W
	}
	e = ab
	w = u
	x = u
	a5 = u
	a6 = u
X:
	cE = m.G1
	if cE == 2 {
		goto Y
	}
	ac = u
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	o = a5
	y = a6
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
	ax = w
	z = x
	A = o
ad:
	cP = m.G1
	if cP == 0 {
		goto ae
	}
	az = ax
af:
	cQ = m.G1
	ba = 0
	if base.B2i32(cQ == ba)|base.B2i32(ac == ba) != 0 {
		goto ag
	}
ah:
	cS = m.G1
	if cS == 0 {
		goto ai
	}
	bb = az
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	B = bb
	C = z
	D = A
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ac == 1) != 0 {
		goto al
	}
am:
	cY = m.G1
	if cY == 0 {
		goto an
	}
	be = B
	bf = C
	bg = D
ao:
	cZ = m.G1
	if cZ == 0 {
		goto ap
	}
	aA = be
aq:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ac == 2) != 0 {
		goto ar
	}
as:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	de = m.G1
	if de == 1 {
		S = ab
		T = d
		U = c
		V = aw
		aa = aq
		W = 0
		goto a
	}
	p = bh
	goto u
W:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e = cz
	w = cA
	x = cD
	a5 = cB
	a6 = cC
	goto X
d:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aE
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aC
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bh = 0
	goto k
Y:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ac = cK
	goto Z
aa:
	cM = m.G0
	a7 = cM - 16
	m.G0 = a7
	o = base.B2i32(e == 0)
	y = a7
	goto ab
ac:
	if o != 0 {
		B = w
		C = x
		D = o
		goto c
	}
	if e&3 != 0 {
		B = w
		C = x
		D = o
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO&31 != 12 {
		B = w
		C = x
		D = o
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a9 = a8 & -2
	ax = a9
	z = a8
	A = a9
	goto ad
ae:
	ad = ax
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18085776 {
		bb = ad
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if ay != 0 {
		ad = ay
		goto au
	}
	az = ay
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, A, 18085776)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aB = az
		aC = z
		aD = A
		aE = 0
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bc = e + 20
	if z&1 == 0 {
		goto av
	}
	ae = bc
aw:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if cV&14336 == 6144 {
		be = ae
		bf = z
		bg = A
		goto ao
	}
	m.G0 = y + 16
	bh = ae
	goto k
av:
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = cU
	goto aw
al:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16877298)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cX = m.G1
	if cX == bd {
		aB = B
		aC = C
		aD = D
		aE = bd
		goto d
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	c1 = Fn6057(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	aA = c0
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, aA, 16996176, y)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aB = aA
		aC = bf
		aD = bg
		aE = 2
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aF = ab
	goto w
x:
	if aF != 0 {
		R = c
		goto b
	}
	if d&3 != 0 {
		R = c
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if dh&31 != 12 {
		R = c
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(d+16)))
	af = di & -2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 18085776 {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if bi != 0 {
		af = bi
		goto ax
	}
	R = c
	goto b
ay:
	aG = af
	goto y
z:
	F = 0
	dk = m.G1
	if dk == 2 {
		goto az
	}
	f = d
	H = F
	I = F
	bj = F
	bk = F
aA:
	du = m.G1
	if du == 2 {
		goto aB
	}
	ag = F
aC:
	dB = m.G1
	if dB == 0 {
		goto aD
	}
	q = bj
	J = bk
aE:
	dD = m.G1
	if dD == 0 {
		goto aF
	}
	aH = H
	K = I
	L = q
aG:
	dF = m.G1
	if dF == 0 {
		goto aH
	}
	aJ = aH
aI:
	dG = m.G1
	bo = 0
	if base.B2i32(dG == bo)|base.B2i32(ag == bo) != 0 {
		goto aJ
	}
aK:
	dI = m.G1
	if dI == 0 {
		goto aL
	}
	bp = aJ
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	N = bp
	O = K
	P = L
e:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ag == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
	bs = N
	bt = O
	bu = P
aR:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
	aK = bs
aT:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ag == 2) != 0 {
		goto aU
	}
aV:
	dU = m.G1
	if dU == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = 1
	d4 = m.G1
	if d4 == bw {
		S = aG
		T = d
		U = c
		V = p
		aa = aq
		W = bw
		goto a
	}
	r = bv
	goto A
az:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(G)+16))
	f = dp
	H = dq
	I = dt
	bj = dr
	bk = ds
	goto aA
f:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = aO
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aM
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bv = 0
	goto l
aB:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ag = dA
	goto aC
aD:
	dC = m.G0
	bl = dC - 16
	m.G0 = bl
	q = base.B2i32(f == 0)
	J = bl
	goto aE
aF:
	if q != 0 {
		N = H
		O = I
		P = q
		goto e
	}
	if f&3 != 0 {
		N = H
		O = I
		P = q
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if dE&31 != 12 {
		N = H
		O = I
		P = q
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bn = bm & -2
	aH = bn
	K = bm
	L = bn
	goto aG
aH:
	ah = aH
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 18085776 {
		bp = ah
		goto aM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aI != 0 {
		ah = aI
		goto aX
	}
	aJ = aI
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4019(m, L, 18085776)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aL = aJ
		aM = K
		aN = L
		aO = 0
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bq = f + 20
	if K&1 == 0 {
		goto aY
	}
	ai = bq
aZ:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+28))))
	if dL&14336 == 6144 {
		bs = ai
		bt = K
		bu = L
		goto aR
	}
	m.G0 = J + 16
	bv = ai
	goto l
aY:
	dK = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = dK
	goto aZ
aO:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16877298)
	a = m.M
	b = m.StepsLeft
	br = 1
	dN = m.G1
	if dN == br {
		aL = N
		aM = O
		aN = P
		aO = br
		goto f
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dQ = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	dR = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	aK = dQ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, aK, 16996176, J)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		aL = aK
		aM = bt
		aN = bu
		aO = 2
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b6 = *(*int64)(unsafe.Add(a, uint32(p)))
	aj = base.B2i32(b6&1 == 0)
	ar = b6
	goto C
D:
	if aj != 0 {
		bK = aj
		bL = c
		aZ = ar
		goto H
	}
	as = ar >> 1
	bx = base.B2i32(2147483647 < uint64(as+1073741824))
	if bx != 0 {
		ak = bx
		Y = as
		goto E
	}
	by = 1
	bz = base.I32_wrap_i64(as) << (uint(by) % 32)
	aT = bz
	s = bz | by
	a0 = as
	goto i
F:
	bA = 0
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	k = Y
	bB = bA
	b7 = 0
a1:
	ee = m.G1
	if ee == 2 {
		goto a2
	}
	bC = bA
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	al = bB
	i = b7
a5:
	en = m.G1
	bE = 0
	if base.B2i32(en == bE)|base.B2i32(bC == bE) != 0 {
		goto a6
	}
	g = al
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eC = m.G1
	if eC == 1 {
		S = ak
		T = r
		U = c
		V = p
		aa = Y
		W = 2
		goto a
	}
	aS = aR
	goto G
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 20
	ec = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ec)))
	fT = *(*int64)(unsafe.Add(a, uint32(aP)))
	fU = *(*int64)(unsafe.Add(a, uint32(aP)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	k = fT
	bB = ed
	b7 = fU
	goto a1
a9:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = k
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(aQ)+12)) = i
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 20
	aR = 0
	goto g
a2:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bC = ek
	goto a3
a4:
	if !(uint64(k+1073741824) <= 2147483647) {
		b8 = k >> 63
		em = *(*int32)(unsafe.Add(a, _consts[14]))
		al = em
		i = b8 ^ k - b8
		goto a5
	}
	bD = 1
	aR = base.I32_wrap_i64(k)<<(uint(bD)%32) | bD
	goto g
a6:
	bF = 1
	m.StepsLeft = b - 1
	eo = Fn3252(m, al, 2, bF)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bF {
		goto a9
	}
	g = eo
	goto a7
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if bG&16384 != 0 {
		goto ba
	}
	er = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(er))) = i
	if 4294967296 <= uint64(i) {
		goto bb
	}
	bJ = base.B2i32(base.I32_wrap_i64(i) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bJ
bd:
	if k < 0 {
		goto be
	}
bf:
	aR = g
	goto g
ba:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto bg
	}
	bH = 0
bh:
	if 4294967296 <= uint64(i) {
		goto bi
	}
	bI = bH
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bG&-16744449 | bI
	goto bd
bg:
	bH = 32768
	goto bh
bi:
	bI = 65536
	goto bj
bb:
	bJ = 2
	goto bc
be:
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = es & -8193
	goto bf
I:
	bM = bL
	goto J
K:
	b9 = *(*int64)(unsafe.Add(a, uint32(r)))
	am = base.B2i32(b9&1 == 0)
	at = b9
	goto L
M:
	if am != 0 {
		bY = r
		a1 = at
		goto Q
	}
	au = at >> 1
	if !(uint64(au+1073741824) <= 2147483647) {
		Z = au
		goto N
	}
	bN = 1
	ao = base.I32_wrap_i64(au)<<(uint(bN)%32) | bN
	a2 = au
	goto j
O:
	bO = 0
	eI = m.G1
	if eI == 2 {
		goto bk
	}
	l = Z
	bP = bO
	ca = 0
bl:
	eO = m.G1
	if eO == 2 {
		goto bm
	}
	bQ = bO
bn:
	eV = m.G1
	if eV == 0 {
		goto bo
	}
	an = bP
	j = ca
bp:
	eX = m.G1
	bS = 0
	if base.B2i32(eX == bS)|base.B2i32(bQ == bS) != 0 {
		goto bq
	}
	h = an
br:
	e0 = m.G1
	if e0 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fc = m.G1
	if fc == 1 {
		S = am
		T = r
		U = s
		V = p
		aa = Z
		W = 3
		goto a
	}
	aX = aW
	goto P
bk:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eM)))
	fV = *(*int64)(unsafe.Add(a, uint32(aU)))
	fW = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	l = fV
	bP = eN
	ca = fW
	goto bl
bt:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = l
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = j
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	aW = 0
	goto h
bm:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bQ = eU
	goto bn
bo:
	if !(uint64(l+1073741824) <= 2147483647) {
		cb = l >> 63
		eW = *(*int32)(unsafe.Add(a, _consts[14]))
		an = eW
		j = cb ^ l - cb
		goto bp
	}
	bR = 1
	aW = base.I32_wrap_i64(l)<<(uint(bR)%32) | bR
	goto h
bq:
	bT = 1
	m.StepsLeft = b - 1
	eY = Fn3252(m, an, 2, bT)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bT {
		goto bt
	}
	h = eY
	goto br
bs:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if bU&16384 != 0 {
		goto bu
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = j
	if 4294967296 <= uint64(j) {
		goto bv
	}
	bX = base.B2i32(base.I32_wrap_i64(j) != 0)
bw:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bX
bx:
	if l < 0 {
		goto by
	}
bz:
	aW = h
	goto h
bu:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto bA
	}
	bV = 0
bB:
	if 4294967296 <= uint64(j) {
		goto bC
	}
	bW = bV
bD:
	*(*int32)(unsafe.Add(a, uint32(h))) = bU&-16744449 | bW
	goto bx
bA:
	bV = 32768
	goto bB
bC:
	bW = 65536
	goto bD
bv:
	bX = 2
	goto bw
by:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e2 & -8193
	goto bz
R:
	bZ = bY
	goto S
T:
	fg = m.G1
	if fg == 2 {
		goto bE
	}
	ap = s
	aY = ao
bF:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bG
	}
	b1 = 0
bH:
	if base.B2i32(fn == 0)|base.B2i32(b1 == 0) != 0 {
		goto bI
	}
	b2 = ap
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fH = m.G1
	if fH == 1 {
		S = am
		T = ao
		U = s
		V = p
		aa = a2
		W = 4
		goto a
	}
	b5 = b4
	goto U
bE:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(b0)))
	fm = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ap = fl
	aY = fm
	goto bF
bL:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ap
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aY
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	b4 = 0
	goto m
bG:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	b1 = fu
	goto bH
bI:
	m.StepsLeft = b - 1
	fv = Fn3123(m, ap, aY)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bL
	}
	b2 = fv
	goto bJ
bK:
	b4 = b2
	goto m
V:
	m.StepsLeft = b
	return R
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, aK, aL, aM, aN, aO, w, aP, aQ, aR, aS, aT, h, d, i, c int32
	var ae, aU, aV, aW, aX, aY, aZ, a0, j, a1, H, a2, s, a3, a4, a5 int32
	var k, a6, af, a7, a8, e, a9, ba, ag, bb, f, bc, I, bd, ah, O int32
	var x, be, ai, bf, bg, bh, bi, bj, aj, bk, bl, J, ak, bm, P, bn int32
	var bo, bp, bq, br, bs, bt, bu, al, bv, bw, Q, bx, am, by, bz, R int32
	var bA, bB, bC, bD, bE, bF, an, bG, bH, bI, ao, bJ, S, bK, bL, bM int32
	var ap, bN, bO, K, y, z, bP, bQ, bR, T, bS, aq, U, bT, t, bU int32
	var bV, bW, bX, bY, u, bZ, b0, b1, b2, b3, b4, g, ar, V, as, at int32
	var au, b5, b6, b7, b8, b9, ca, cb, av, cc, cd, ce, cf, aw, ax, cg int32
	var W, ay, X, ch, az, aA, L, A, Y, aB, ci, cj, ck, Z, cl, aC int32
	var cm, cn, co, cp, aa, aD, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var v, cA, cB, cC, cD, aE, aF, aG, cE, B, C, D, E, F, cF, cG int32
	var cH, N, ab, ac, aH, aI, cI, cJ, cK, aJ, cL, l, n, o, p, q int32
	var r, cM, cN, cO, cP, cQ, cR, G, cS, cT, cU int32
	ad = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	h = l0
	d = l1
	i = l2
	c = l3
	ae = ad
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	j = ad
j:
	a1 = m.G1
	if a1 != 0 {
		goto k
	}
	H = base.B2i32(c == 2)
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	s = H
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	k = s
p:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(j == af) != 0 {
		goto q
	}
	e = c
r:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	f = i
t:
	bc = m.G1
	if bc != 0 {
		goto u
	}
	I = base.B2i32(f == 0)
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	O = I
	x = d
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	S = O
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	K = S
	y = x
	z = e
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	T = K
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	U = T
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	aE = U
	aF = y
	aG = z
I:
	cE = m.G1
	if cE == 0 {
		goto J
	}
	B = aE
	C = aF
	D = f
	E = aG
	F = k
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
L:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	N = B
	ab = C
	ac = D
	aH = E
	aI = F
N:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 6) != 0 {
		goto O
	}
	aJ = N
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = aP
	d = aT
	i = aQ
	c = aR
	ae = aS
	goto h
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = r
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = q
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	j = a0
	goto j
k:
	H = ae
	goto l
m:
	if H != 0 {
		N = h
		ab = d
		ac = i
		aH = c
		aI = H
		goto N
	}
	s = base.B2i32(c == 0)
	goto n
o:
	if s != 0 {
		B = h
		C = d
		D = i
		E = c
		F = s
		goto b
	}
	if c&3 != 0 {
		B = h
		C = d
		D = i
		E = c
		F = s
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&2079 != 2056 {
		B = h
		C = d
		D = i
		E = c
		F = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[78]))
	k = a5
	goto p
q:
	m.StepsLeft = b - 1
	a7 = Fn4760(m, c, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		l = h
		n = d
		o = i
		p = c
		q = k
		r = 0
		goto a
	}
	e = a7
	goto r
s:
	m.StepsLeft = b - 1
	ba = Fn8334(m, h, d, i)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bb = m.G1
	if bb == ag {
		l = h
		n = d
		o = i
		p = e
		q = k
		r = ag
		goto a
	}
	f = ba
	goto t
u:
	I = h
	goto v
w:
	if I != 0 {
		aE = I
		aF = d
		aG = e
		goto I
	}
	ah = base.B2i32(e != 2)
	if ah != 0 {
		O = ah
		x = e + 16
		goto x
	}
	m.StepsLeft = b
	return f
y:
	ai = 0
	bf = m.G1
	if bf == 2 {
		goto R
	}
	J = e
	ak = ai
S:
	bm = m.G1
	if bm != 0 {
		goto T
	}
	P = 0
U:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto V
	}
	al = ai
W:
	if base.B2i32(bn == 0)|base.B2i32(al == 0) != 0 {
		goto X
	}
	Q = J
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		l = O
		n = x
		o = f
		p = e
		q = k
		r = 2
		goto a
	}
	S = ao
	goto z
aa:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(an))) = J
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = P
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	ao = 0
	goto c
R:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	J = bk
	ak = bl
	goto S
T:
	P = ak
	goto U
V:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	al = bu
	goto W
X:
	m.StepsLeft = b - 1
	bv = Fn3568(m, J)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto aa
	}
	Q = bv
	goto Y
Z:
	if Q < 0 {
		R = P
		goto d
	}
	am = Q & 16777215
	by = *(*int32)(unsafe.Add(a, _consts[15]))
	if by <= am {
		R = 0
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[16])))
	R = bz
d:
	ao = R
	goto c
A:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bL&32 != 0 {
		goto ab
	}
	ap = x
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(S+4)))
	K = bO
	y = ap
	z = bN
	goto B
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = bM
	goto ac
C:
	m.StepsLeft = b - 1
	bQ = Fn8357(m, f, y, z, K)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		l = K
		n = y
		o = f
		p = z
		q = k
		r = 3
		goto a
	}
	T = bQ
	goto D
E:
	aq = base.B2i32(T == -1)
	if aq != 0 {
		U = aq
		goto F
	}
	m.StepsLeft = b
	return f
G:
	t = 0
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	g = f
	ar = t
	V = t
	as = t
	at = t
	au = t
ae:
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	av = t
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	W = ar
	ay = V
	X = au
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	az = W
	aA = ay
	L = at
ak:
	A = az
	Y = aA
	aB = as
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto am
	}
	Z = aB
an:
	cl = m.G1
	aC = 0
	if base.B2i32(cl == aC)|base.B2i32(av == aC) != 0 {
		goto ao
	}
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
e:
	cr = m.G1
	if cr == 0 {
		goto ar
	}
f:
	cD = m.G1
	if cD == 1 {
		l = U
		n = y
		o = f
		p = z
		q = k
		r = 4
		goto a
	}
	goto H
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = bZ
	ar = b4
	V = b0
	as = b1
	at = b2
	au = b3
	goto ae
as:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = X
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	goto f
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	av = cb
	goto ag
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if cd != 0 {
		goto at
	}
	aw = V
au:
	ax = g + 60
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	W = base.B2i32(cg <= 0)
	ay = aw
	X = ax
	goto ai
at:
	ce = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cf = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn4615(m, ce)
	a = m.M
	b = m.StepsLeft
	aw = cf
	goto au
aj:
	if W != 0 {
		goto e
	}
	az = 16
	aA = 0
	L = g + 48
	goto ak
am:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+A-16)))
	Z = ck
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8341(m, Z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto as
	}
	goto ap
aq:
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+A-12)))
	m.StepsLeft = b - 1
	Fn4615(m, cp)
	a = m.M
	b = m.StepsLeft
	aa = Y + 1
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	cq = base.B2i32(aa < aD)
	if aa < aD {
		A = A + 24
		Y = aa
		aB = cq
		goto al
	}
	goto e
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(g+32)))
	m.StepsLeft = b - 1
	Fn4615(m, cs)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(g+48)))
	m.StepsLeft = b - 1
	Fn4615(m, ct)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
J:
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b - 1
	Fn4013(m, 16857052, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		l = B
		n = C
		o = D
		p = E
		q = F
		r = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	cJ = Fn8334(m, N, ab, ac)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		l = N
		n = ab
		o = ac
		p = aH
		q = aI
		r = 6
		goto a
	}
	aJ = cJ
	goto P
Q:
	m.StepsLeft = b
	return aJ
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var x, y, N, k, l, n, q, Y, Z, aK, aL, aM, aN, aO, aP, aQ int32
	var O, aR, aS, g, P, b, aa, z, aT, aU, aV, A, B, C, aW, ab int32
	var Q, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, r, s int32
	var o, e, R, ac, S, a9, ba, bb, bc, bd, be, bf, t, bg, bh, bi int32
	var D, bj, ad, bk, bl, i, bm, bn, u, bo, bp, ae, bq, E, br, bs int32
	var af, ag, bt, bu, bv, T, bw, U, bx, by, bz, bA, bB, ah, ai, bC int32
	var F, G, H, I, J, bD, bE, bF, bG, bH, bI, j, bJ, bK, bL, aj int32
	var bM, ak, bN, bO, bP, al, am, p, K, V, L, bQ, W, bR, v, X int32
	var an, bS, bT, ao, bU, ap, bV, aq, ar, as, at, au, av, bW, bX, bY int32
	var bZ, b0, b1, f, b2, b3, b4 int32
	w = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	x = l0
	y = l1
	N = l2
	k = l3
	l = l4
	n = l5
	q = l6
	Y = w
	Z = w
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	O = w
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	b = Y
	aa = w
	z = Z
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	A = k
	B = n
	C = z
l:
	aW = m.G1
	ab = 0
	if base.B2i32(aW == ab)|base.B2i32(O == ab) != 0 {
		goto m
	}
	ak = l
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	al = A
	am = C
p:
	p = al
	K = ak
	V = B
	L = am
b:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	X = y
	an = V
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(O == 1) != 0 {
		goto s
	}
	ap = p
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	x = aB
	y = aC
	N = aD
	k = aE
	l = aF
	n = aG
	q = aH
	Y = aI
	Z = aJ
	goto f
c:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = av
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = c
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto h
i:
	aS = m.G0
	g = aS - 96
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4695
	*(*int64)(unsafe.Add(a, uint32(g))) = 42962300954
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = k
	if q != 0 {
		goto v
	}
	P = 0
w:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = P
	b = g
	aa = base.B2i32(k < 129)
	z = P
	goto j
v:
	P = 64
	goto w
k:
	if aa != 0 {
		p = k
		K = l
		V = n
		L = z
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV&15 != 0 {
		p = k
		K = l
		V = n
		L = z
		goto b
	}
	A = b + 80
	B = b + 88
	C = b + 92
	goto l
m:
	Q = 0
	aX = m.G1
	if aX == 2 {
		goto x
	}
	r = A
	s = l
	o = B
	e = C
	R = q
	ac = Q
	S = Q
y:
	a9 = m.G1
	if a9 == 2 {
		goto z
	}
	t = Q
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	D = ac
C:
	bj = m.G1
	ad = 0
	if base.B2i32(bj == ad)|base.B2i32(t == ad) != 0 {
		goto D
	}
	i = D
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	u = S
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 1) != 0 {
		goto H
	}
	E = s
I:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	af = base.B2i32(R == 0)
K:
	if af != 0 {
		goto L
	}
	ag = 1
M:
	if ag != 0 {
		goto N
	}
	U = e
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
Q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
	ah = U
S:
	ai = ah
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		aq = y
		ar = A
		as = l
		at = B
		au = C
		av = 0
		goto c
	}
	ak = aj
	goto n
x:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = a2
	s = a8
	o = a3
	e = a4
	R = a5
	ac = a6
	S = a7
	goto y
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = J
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = I
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
	aj = 0
	goto d
z:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	t = bf
	goto A
B:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bh | 1
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	D = bi
	goto C
D:
	m.StepsLeft = c - 1
	bk = Fn3069(m, D)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		F = s
		G = e
		H = D
		I = S
		J = 0
		goto a
	}
	i = bk
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	u = bn
	goto G
H:
	m.StepsLeft = c - 1
	bp = Fn3079(m, i, s, u)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		F = s
		G = e
		H = i
		I = u
		J = ae
		goto a
	}
	E = bp
	goto I
J:
	af = E
	goto K
L:
	ag = br
	goto M
N:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
	T = e
W:
	bw = m.G1
	if bw == 0 {
		ai = T
		goto T
	}
	U = T
	goto O
V:
	m.StepsLeft = c - 1
	bu = Fn3080(m, i)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		F = E
		G = e
		H = i
		I = u
		J = 2
		goto a
	}
	T = bu
	goto W
P:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = by | 64
	goto Q
R:
	m.StepsLeft = c - 1
	bA = Fn4742(m)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		F = E
		G = U
		H = i
		I = u
		J = 3
		goto a
	}
	ah = bA
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = ai
	aj = r
	goto d
o:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = bP
	am = bO
	goto p
q:
	W = x + 80
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+73)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(base.B2i32(q != v))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 44
	X = b + 52
	an = W
	goto r
s:
	m.StepsLeft = c - 1
	bT = Fn8700(m, x, X, K)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bU = m.G1
	if bU == ao {
		aq = X
		ar = p
		as = K
		at = an
		au = L
		av = ao
		goto c
	}
	ap = bT
	goto t
u:
	m.G0 = b + 96
	m.StepsLeft = c
	return ap
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, C, D int32
	var d, c, ah, E, ai, aP, aQ, aR, aS, aT, aU, aV, F, aW, aX, aj int32
	var u, G, aY, ak, al, aZ, a0, g, a1, H, a2, I, am, a3, n, v int32
	var J, a4, K, L, a5, a6, o, T, U, h, a7, V, a8, W, N, a9 int32
	var an, ba, ao, bb, X, bc, ap, i, w, bd, aq, be, bf, O, bg, ar int32
	var bh, bi, e, j, bj, P, Q, R, S, x, y, Y, p, bk, bl, as int32
	var bm, z, bn, A, bo, Z, at, au, av, aw, bp, ax, q, r, s, k int32
	var t, bq, ay, az, aA, aB, aC, br, bs, bt, aa, ab, ac, ad, ae, af int32
	var ag, bu, bv, bw, bx, by, bz, l, bA, bB, bC int32
	B = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	C = l0
	D = l1
	d = l2
	c = l3
	ah = B
	E = B
	ai = B
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	F = B
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	u = ah
	G = ai
m:
	aY = m.G1
	ak = 0
	if base.B2i32(aY == ak)|base.B2i32(F == ak) != 0 {
		goto n
	}
	g = D
o:
	a1 = m.G1
	if a1 != 0 {
		goto p
	}
	H = base.B2i32(g == 0)
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	n = H
	v = u
	J = E
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	x = n
	y = d
	Y = v
	p = J
u:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(F == 1) != 0 {
		goto v
	}
	z = Y
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	at = x
	au = y
	av = z
	aw = p
y:
	bp = m.G1
	if bp != 0 {
		goto z
	}
	ax = g
A:
	q = at
	r = au
	s = c
	k = ax
	t = aw
b:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	ay = q
	az = r
	aA = s
	aB = k
	aC = t
C:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(F == 2) != 0 {
		goto D
	}
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = aI
	D = aO
	d = aJ
	c = aK
	ah = aL
	E = aM
	ai = aN
	goto i
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ag
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = G
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 28
	m.StepsLeft = b
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	F = aV
	goto k
l:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	u = 0
	G = aj
	goto m
n:
	al = 0
	m.StepsLeft = b - 1
	aZ = Fn8669(m, C, D, c, al)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		aa = C
		ab = D
		ac = d
		ad = c
		ae = u
		af = E
		ag = al
		goto c
	}
	g = aZ
	goto o
p:
	H = C
	goto q
r:
	if H != 0 {
		q = H
		r = d
		s = c
		k = u
		t = E
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	am = base.B2i32(I == 0)
	if I == 0 {
		q = I
		r = d
		s = c
		k = u
		t = am
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	n = a3&15 - 7
	v = 0
	J = am
	goto s
t:
	switch n {
	case 0:
		q = n
		r = d
		s = c
		k = v
		t = J
		goto b
	default:
		at = n
		au = d
		av = v
		aw = J
		goto y
	case 4:
	}
	if d == 0 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = K
	L = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	o = a5 + a6<<(uint(L)%32)
	T = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if uint32(o) <= uint32(T) {
		P = o
		Q = d
		R = T
		S = L
		goto d
	}
	U = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(U+16)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a7&128 == 0 {
		goto I
	}
	V = U + 28
	if uint32(V) < uint32(o) {
		U = V
		goto H
	}
	P = o
	Q = h
	R = V
	S = L
d:
	x = P
	y = Q
	Y = R
	p = S
	goto u
G:
	P = n
	Q = d
	R = v
	S = 2
	goto d
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a8&2 == 0 {
		goto J
	}
	ap = h
K:
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(ap-8)))
	if w == i {
		e = i
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	switch int32(uint32(bd)>>12)&31 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		e = i
	case 5:
		goto N
	}
a:
	j = e
e:
	if j == 0 {
		ay = o
		az = h
		aA = c
		aB = j
		aC = L
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	P = o
	Q = h
	R = j
	S = bj
	goto d
J:
	W = h
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(W-8)))
	if N == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	switch int32(uint32(a9)>>12)&31 - 1 {
	case 0:
		e = N
		goto a
	default:
	case 5:
		goto P
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(W-4)))
	X = bb & -4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bc&2 == 0 {
		W = X
		goto O
	}
	ap = X
	goto K
P:
	an = *(*int32)(unsafe.Add(a, uint32(N+8)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ba&15 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if ao != 0 {
		e = ao
		goto a
	}
	goto f
M:
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if O == 0 {
		e = i
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	switch int32(uint32(bg)>>12)&31 - 1 {
	case 0:
		goto Q
	default:
		e = i
		goto a
	case 5:
		goto R
	}
L:
	j = w
	goto e
N:
	aq = *(*int32)(unsafe.Add(a, uint32(w+8)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if be&15 != 0 {
		e = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	j = bf
	goto e
Q:
	e = O
	goto a
R:
	ar = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bh&15 != 0 {
		e = i
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	j = bi
	goto e
v:
	m.StepsLeft = b - 1
	bl = Fn8716(m, p, g, c)
	a = m.M
	b = m.StepsLeft
	as = 1
	bm = m.G1
	if bm == as {
		aa = x
		ab = g
		ac = y
		ad = c
		ae = Y
		af = p
		ag = as
		goto c
	}
	z = bl
	goto w
x:
	if z == 0 {
		Z = c
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A == 0 {
		Z = A
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bo&15 != 7 {
		q = x
		r = y
		s = A
		k = z
		t = p
		goto b
	}
	Z = A
g:
	q = x
	r = y
	s = Z
	k = 0
	t = p
	goto b
z:
	ax = av
	goto A
B:
	m.G0 = G + 16
	m.StepsLeft = b
	return k
D:
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		aa = ay
		ab = g
		ac = az
		ad = aA
		ae = aB
		af = aC
		ag = 2
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, br, bs, bt, bu, bv, r, bw, bx, by, bz, bA, B, ab, ac, C int32
	var aL, bB, bC, bD, bE, bF, bG, bH, s, bI, bJ, aM, g, bK, ad, aN int32
	var t, D, E, bL, F, ae, bM, aO, aP, bN, af, aQ, bO, aR, bP, bQ int32
	var G, H, bR, ag, u, bS, ah, aS, bT, bU, ai, aT, bV, bW, aj, aU int32
	var bX, bY, aV, I, ak, al, aW, bZ, b0, h, am, an, ao, b1, aX, J int32
	var b2, b3, b4, b5, b6, v, b7, b8, b9, ca, cb, w, l, aY, aZ, ap int32
	var cc, cd, ce, cf, cg, ch, ci, K, cj, ck, a0, cl, cm, aq, e, cn int32
	var L, co, a1, cp, cq, N, cr, cs, O, ct, cu, a2, cv, ar, cw, cx int32
	var cy, as, at, au, cz, a3, cA, cB, cC, av, aw, ax, ay, az, cD, cE int32
	var cF, cG, cH, cI, x, cJ, cK, cL, cM, cN, cO, a4, n, P, o, cP int32
	var a5, a6, cQ, aA, a7, cR, y, cS, aB, Q, cT, a8, cU, a9, cV, aC int32
	var cW, ba, i, z, cX, bb, cY, cZ, R, c0, bc, c1, c2, c, p, bd int32
	var c3, be, j, f, q, c4, bf, c5, c6, c7, c8, aD, c9, da, db, dc int32
	var dd, S, de, df, dg, dh, k, T, bg, aE, di, dj, dk, dl, dm, dn int32
	var do, aF, dp, dq, U, dr, bh, ds, dt, d, du, aG, dv, dw, bi, dx int32
	var dy, bj, dz, bk, bl, bm, dA, dB, dC, dD, dE, dF, V, dG, dH, dI int32
	var aH, dJ, bn, aI, aJ, W, dK, bo, bp, bq, dL, dM, dN, X, Y, Z int32
	var aa, dO, dP, dQ, dR, dS, dT, A, dU, dV, dW int32
	_ = cA
	aK = 0
	br = m.G1
	if br == 2 {
		goto o
	}
	B = l0
	ab = l1
	ac = l2
	C = l3
	aL = aK
p:
	bB = m.G1
	if bB == 2 {
		goto q
	}
	s = aK
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	g = aL
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	t = B
	D = ab
	E = ac
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	am = t
	an = D
	ao = E
x:
	b1 = m.G1
	aX = 0
	if base.B2i32(b1 == aX)|base.B2i32(s == aX) != 0 {
		goto y
	}
z:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	a4 = am
B:
	n = a4
	P = an
	o = ao
d:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	j = n
	f = P
	q = o
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)&base.B2i32(j == 1) != 0 {
		goto G
	}
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	bn = j
I:
	aI = f
	aJ = q
	W = bn
j:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	bo = W
	bp = aI
	bq = aJ
K:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(s == 3) != 0 {
		goto L
	}
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B = bw
	ab = bA
	ac = bx
	C = by
	aL = bz
	goto p
c:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aa
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	m.StepsLeft = b
	return 0
q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	s = bH
	goto r
s:
	bJ = m.G0
	aM = bJ - 16
	m.G0 = aM
	g = aM
	goto t
u:
	if B != 0 {
		j = B
		f = ab
		q = ac
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	t = ad
	D = aN
	E = base.B2i32(aN == -28)
	goto v
w:
	if E != 0 {
		n = t
		P = D
		o = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(D+36)))
	ae = base.B2i32(F == 0)
	if F == 0 {
		n = t
		P = F
		o = ae
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bM+84))))
	aP = base.B2i32(aO&31 != 1)
	if aO&31 != 1 {
		n = t
		P = aP
		o = ae
		goto d
	}
	bN = m.G0
	af = bN - 16
	m.G0 = af
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aQ
	bO = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8605(m, bO)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto O
	}
	G = 0
P:
	m.G0 = af + 16
	H = 0
	bR = m.G0
	ag = bR - 16
	if 174 < uint32(G) {
		goto Q
	}
	u = G
R:
	if u == 0 {
		h = H
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(bS) <= uint32(u) {
		h = H
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	aS = ah + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if bT&1 == 0 {
		goto S
	}
	ai = aS
T:
	aT = int32(uint32(u) >> 9)
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bV) <= uint32(aT) {
		I = H
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bW+aT<<2)))
	if aj == 0 {
		I = H
		goto k
	}
	aU = aj + 20
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if bX&1 != 0 {
		goto U
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = bY
V:
	I = aV + u&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ag + 12
	ak = 0
	if I == ak {
		h = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if al == 0 {
		h = ak
		goto b
	}
	aW = al + 16
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if bZ&32 == 0 {
		h = aW
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	h = b0
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	am = h
	an = aP
	ao = ae
	goto x
O:
	bP = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+32)))
	G = bQ
	goto P
Q:
	u = int32(uint32(G) >> 4)
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(aS)))
	ai = bU
	goto T
U:
	aV = aU
	goto V
y:
	J = 0
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	w = 16798468
	l = g
	aY = J
	aZ = J
	ap = J
X:
	cc = m.G1
	if cc == 2 {
		goto Y
	}
	K = J
Z:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
	aq = aY
	e = aZ
ab:
	cn = m.G1
	if cn == 0 {
		goto ac
	}
	L = aq
ad:
	co = m.G1
	a1 = 0
	if base.B2i32(co == a1)|base.B2i32(K == a1) != 0 {
		goto ae
	}
	N = L
af:
	cr = m.G1
	if cr == 0 {
		goto ag
	}
	O = ap
ah:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(K == 1) != 0 {
		goto ai
	}
	ar = l
aj:
	cw = m.G1
	if cw == 0 {
		goto ak
	}
	as = w
	at = ar
	au = N
al:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(K == 2) != 0 {
		goto am
	}
l:
	cC = m.G1
	if cC == 0 {
		goto an
	}
m:
	cM = m.G1
	if cM == 1 {
		X = am
		Y = an
		Z = ao
		aa = 0
		goto c
	}
	goto z
W:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = b7
	l = cb
	aY = b8
	aZ = b9
	ap = ca
	goto X
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = az
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ay
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	goto m
Y:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	K = ci
	goto Z
aa:
	ck = m.G0
	a0 = ck - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	cl = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aq = base.B2i32(cm == 2)
	e = a0
	goto ab
ac:
	if aq != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	L = e + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	cp = Fn8830(m, L)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = w
		aw = l
		ax = L
		ay = ap
		az = 0
		goto e
	}
	N = cp
	goto af
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = cs
	goto ah
ai:
	m.StepsLeft = b - 1
	cu = Fn4000(m, 0, N, O, w, l)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cv = m.G1
	if cv == a2 {
		av = w
		aw = l
		ax = N
		ay = O
		az = a2
		goto e
	}
	ar = cu
	goto aj
ak:
	cx = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	cy = *(*int32)(unsafe.Add(a, _consts[48]))
	as = cx
	at = cy
	au = e + 12
	goto al
am:
	a3 = 1
	m.StepsLeft = b - 1
	cA = Fn8712(m, as, at, a3, au)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == a3 {
		av = as
		aw = at
		ax = au
		ay = O
		az = 2
		goto e
	}
	goto l
an:
	m.G0 = e + 16
	goto m
A:
	cO = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = cO
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	a5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cQ&128 != 0 {
		goto ao
	}
	y = a6
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cS&2 == 0 {
		goto aq
	}
	ba = y
ar:
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(ba-8)))
	if z == i {
		c = i
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	switch int32(uint32(cX)>>12)&31 - 1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
		c = i
	case 5:
		goto au
	}
a:
	p = c
f:
	if p == 0 {
		bo = p
		bp = y
		bq = o
		goto K
	}
	bd = p + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = C | c3&240
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(be)
	aI = be
	aJ = o
	W = 2
	goto j
ao:
	aA = a5 + 44
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cR&128 != 0 {
		aA = aA + 28
		goto av
	}
	y = a7
	goto ap
aq:
	aB = y
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aB-8)))
	if Q == 0 {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch int32(uint32(cT)>>12)&31 - 1 {
	case 0:
		c = Q
		goto a
	default:
	case 5:
		goto ax
	}
g:
	cV = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	aC = cV & -4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cW&2 == 0 {
		aB = aC
		goto aw
	}
	ba = aC
	goto ar
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cU&15 != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	if a9 != 0 {
		c = a9
		goto a
	}
	goto g
at:
	R = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if R == 0 {
		c = i
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	switch int32(uint32(c0)>>12)&31 - 1 {
	case 0:
		goto ay
	default:
		c = i
		goto a
	case 5:
		goto az
	}
as:
	p = z
	goto f
au:
	bb = *(*int32)(unsafe.Add(a, uint32(z+8)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cY&15 != 0 {
		c = i
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	p = cZ
	goto f
ay:
	c = R
	goto a
az:
	bc = *(*int32)(unsafe.Add(a, uint32(R+8)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if c1&15 != 0 {
		c = i
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	p = c2
	goto f
E:
	m.StepsLeft = b - 1
	Fn8754(m, q, j, f, C)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c5 = m.G1
	if c5 == bf {
		X = j
		Y = f
		Z = q
		aa = bf
		goto c
	}
	goto F
G:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = f
	aJ = q
	W = c7
	goto j
H:
	aD = 0
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	k = j
	T = f
	bg = aD
	aE = aD
aB:
	di = m.G1
	if di == 2 {
		goto aC
	}
	aF = aD
aD:
	dp = m.G1
	if dp == 0 {
		goto aE
	}
	U = bg
aF:
	dr = m.G1
	bh = 0
	if base.B2i32(dr == bh)|base.B2i32(aF == bh) != 0 {
		goto aG
	}
	d = U
aH:
	du = m.G1
	if du != 0 {
		goto aI
	}
	aG = base.B2i32(k <= 0)
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
aL:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(aF == 1) != 0 {
		goto aM
	}
aN:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
h:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dJ = m.G1
	if dJ == 1 {
		X = j
		Y = f
		Z = q
		aa = 2
		goto c
	}
	bn = aH
	goto I
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(S)))
	df = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = de
	T = dh
	bg = df
	aE = dg
	goto aB
n:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bm
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bl
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	aH = 0
	goto i
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aF = do
	goto aD
aE:
	dq = *(*int32)(unsafe.Add(a, _consts[38]))
	U = dq
	goto aF
aG:
	m.StepsLeft = b - 1
	ds = Fn3063(m, U, k)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		bk = U
		bl = aE
		bm = 0
		goto n
	}
	d = ds
	goto aH
aI:
	aG = aE
	goto aJ
aK:
	if aG != 0 {
		goto h
	}
	if T == 0 {
		goto h
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, k, T, d)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dx = m.G1
	if dx == bi {
		bk = d
		bl = aG
		bm = bi
		goto n
	}
	goto aN
aO:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj&-4161537 | k<<15
	aH = d
	goto i
aP:
	aH = d
	goto i
J:
	m.G0 = g + 16
	m.StepsLeft = b
	return W
L:
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		X = bo
		Y = bp
		Z = bq
		aa = 3
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, az, aA, aB, aC, aD, l, aE, aF, aG, aH, aI, c, e, n, U int32
	var F, aJ, aK, aL, aM, aN, aO, aP, f, aQ, t, aR, u, d, V, G int32
	var o, W, aS, aT, X, Y, Z, H, I, v, aU, aa, aV, aW, aX, aY int32
	var aZ, a0, a1, w, a2, a3, a4, a5, a6, a7, a8, a9, ab, p, ba, bb int32
	var ac, bc, bd, be, bf, bg, bh, ad, bi, bj, bk, bl, bm, ae, bn, x int32
	var bo, bp, bq, br, y, q, bs, bt, z, bu, bv, af, bw, J, bx, K int32
	var L, N, by, bz, bA, bB, bC, bD, bE, bF, A, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, ag, r, bO, bP, ah, bQ, bR, bS, bT, bU, bV, ai, bW int32
	var bX, bY, bZ, b0, aj, b1, ak, B, g, C, b2, b3, b4, b5, b6, b7 int32
	var O, b8, b9, ca, D, P, Q, cb, cc, cd, ce, cf, cg, ch, R, ci int32
	var al, cj, ck, cl, am, cm, cn, an, co, cp, cq, cr, cs, ct, S, cu int32
	var cv, cw, cx, cy, cz, cA, cB, ao, ap, aq, cC, ar, cD, cE, cF, cG int32
	var cH, cI, cJ, as, cK, cL, cM, cN, cO, cP, cQ, at, cR, cS, au, av int32
	var T, cT, aw, ax, cU, cV, cW, cX, cY, cZ, c0, ay, c1, c2, c3, c4 int32
	var c5, c6, c7, h, i, j, k, c8, c9, da, db, dc, dd, s, de, df int32
	var dg int32
	_, _, _ = bv, cl, cz
	E = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	e = l1
	n = l3
	U = E
	F = E
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	f = E
i:
	aQ = m.G1
	if aQ != 0 {
		goto j
	}
	t = base.B2i32(e == 0)
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	H = e
	I = t
	v = F
m:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(f == aa) != 0 {
		goto n
	}
	x = I
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	y = H
	q = v
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	z = y
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	J = z
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	K = J
	L = x
	N = q
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ak = L
z:
	B = K
	g = ak
	C = N
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ao = B
	ap = g
	aq = C
G:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = aE
	e = aF
	n = aG
	U = aH
	F = aI
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = k
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return 0
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aP
	goto i
j:
	t = U
	goto k
l:
	if t != 0 {
		K = e
		L = t
		N = F
		goto x
	}
	u = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	V = 28
	G = d - V
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(G) <= uint32(o+V) {
		ao = e
		ap = d
		aq = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	W = 4
	*(*int64)(unsafe.Add(a, uint32(o+W))) = 8762034562910912512
	aS = *(*int32)(unsafe.Add(a, uint32(e+W)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = 8
	*(*int64)(unsafe.Add(a, uint32(d-X))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-20))) = e
	*(*int32)(unsafe.Add(a, uint32(d-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	Y = 12
	*(*int32)(unsafe.Add(a, uint32(d-Y))) = o + X
	Z = d - 24
	*(*int32)(unsafe.Add(a, uint32(Z))) = o + Y
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	H = Z
	I = d
	v = u
	goto m
n:
	aV = m.G1
	if aV == 2 {
		goto K
	}
	w = c
L:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto M
	}
	ab = 0
N:
	if base.B2i32(a2 == 0)|base.B2i32(ab == 0) != 0 {
		goto O
	}
	ac = w
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = m.G1
	if bn == 1 {
		h = H
		i = I
		j = v
		k = 0
		goto a
	}
	x = ae
	goto o
K:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	w = a1
	goto L
R:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ad
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ad
	ae = 0
	goto b
M:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = a9
	goto N
O:
	p = 0
	m.StepsLeft = b - 1
	ba = Fn9052(m, w, p, -1, p, p, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto R
	}
	ac = ba
	goto P
Q:
	ae = ac
	goto b
p:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = base.B2i32(bq&(br^-1) == 0)
	q = bp
	goto q
r:
	if y != 0 {
		J = y
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+28)))
	z = bt
	goto s
t:
	m.StepsLeft = b - 1
	bv = Fn8013(m, z, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bw = m.G1
	if bw == af {
		h = z
		i = x
		j = q
		k = af
		goto a
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q + 28
	B = J
	g = x
	C = q
	goto A
y:
	bz = m.G1
	if bz == 2 {
		goto S
	}
	A = c
T:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto U
	}
	ag = 0
V:
	if base.B2i32(bG == 0)|base.B2i32(ag == 0) != 0 {
		goto W
	}
	ah = A
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		h = K
		i = L
		j = N
		k = 2
		goto a
	}
	ak = aj
	goto z
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	A = bF
	goto T
Z:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = r
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ai
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = A
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ai
	aj = 0
	goto c
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ag = bN
	goto V
W:
	r = 0
	m.StepsLeft = b - 1
	bO = Fn9052(m, A, r, -1, r, r, r)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto Z
	}
	ah = bO
	goto X
Y:
	aj = ah
	goto c
B:
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	D = n
	P = 3553
	Q = g
ab:
	cb = m.G1
	if cb == 2 {
		goto ac
	}
	R = 0
ad:
	ci = m.G1
	al = 0
	if base.B2i32(ci == al)|base.B2i32(R == al) != 0 {
		goto ae
	}
af:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(R == 1) != 0 {
		goto ag
	}
ah:
	cn = m.G1
	if cn == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		h = B
		i = g
		j = C
		k = 3
		goto a
	}
	goto C
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+8))
	D = b8
	P = b9
	Q = ca
	goto ab
e:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = an
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(S))) = D
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	goto d
ac:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	R = ch
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8498(m, D)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		an = 0
		goto e
	}
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn8501(m, D, P, Q)
	a = m.M
	b = m.StepsLeft
	am = 1
	cm = m.G1
	if cm == am {
		an = am
		goto e
	}
	goto ah
D:
	m.StepsLeft = b - 1
	cz = Fn4029(m, n, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = B
		i = g
		j = C
		k = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return n
H:
	ar = 0
	cD = m.G1
	if cD == 2 {
		goto ai
	}
	as = ar
aj:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	at = ar
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	T = as
an:
	cT = m.G1
	aw = 0
	if base.B2i32(cT == aw)|base.B2i32(at == aw) != 0 {
		goto ao
	}
ap:
	cV = m.G1
	if cV == 0 {
		goto aq
	}
ar:
	c6 = m.G1
	if c6 == 1 {
		h = ao
		i = ap
		j = aq
		k = 5
		goto a
	}
	goto I
ai:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	as = cJ
	goto aj
as:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + ay
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = T
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + ay
	goto ar
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	at = cQ
	goto al
am:
	cS = m.G0
	au = cS - 16
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	T = av
	goto an
ao:
	ax = 1
	m.StepsLeft = b - 1
	Fn8597(m, T, ax)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == ax {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, as, at, au, av, aw, c, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, h, S, b, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, aN, aO, aP, aQ, aR, aS, aT, y, aU int32
	var aV, i, aW, aX, z, A, T, U, V, aY, W, X, aZ, j, B, a0 int32
	var Y, Z, a1, a2, g, C, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, bi, bj, aa, bk, ab, bl, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, bm, bn, bo, bp, bq, br, d int32
	var bs, bt, bu int32
	e = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	h = l0
	S = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
	u = e
	v = e
	w = e
	x = e
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	y = e
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	i = S
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	j = h
	B = i
j:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(y == Y) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	g = j
	C = B
a:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	D = C
	E = b
	F = l
	G = n
	H = o
	I = p
	J = q
	K = r
	L = s
	N = t
	O = u
	P = v
	Q = w
	R = x
o:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(y == 1) != 0 {
		goto p
	}
	ab = g
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + -64
	aw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = ax
	S = ay
	b = az
	k = aA
	l = aM
	n = aB
	o = aC
	p = aD
	q = aE
	r = aF
	s = aG
	t = aH
	u = aI
	v = aJ
	w = aK
	x = aL
	goto d
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ar
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = af
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - -64
	m.StepsLeft = f
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	y = aT
	goto f
g:
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	i = aV
	goto h
i:
	if i != 0 {
		g = h
		C = i
		goto a
	}
	aX = m.G0
	z = 16
	A = aX - z
	m.G0 = A
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T+28)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(U+z)))
	W = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	m.G0 = A + z
	X = base.B2i32(W == V)
	if W == V {
		g = h
		C = X
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[79]))
	j = aZ
	B = X
	goto j
k:
	Z = 0
	m.StepsLeft = f - 1
	Fn3993(m, j, 16820765, Z)
	a = m.M
	f = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		ac = j
		ad = B
		ae = b
		af = l
		ag = n
		ah = o
		ai = p
		aj = q
		ak = r
		al = s
		am = t
		an = u
		ao = v
		ap = w
		aq = x
		ar = Z
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+36)))
	be = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+52)))
	D = a4
	E = bh
	F = bg
	G = a5
	H = a6
	I = a7
	J = a8
	K = a9
	L = ba
	N = bb
	O = bc
	P = bd
	Q = be
	R = bf
	goto o
p:
	m.StepsLeft = f - 1
	bj = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, D, G, H, I, J, K, L, N, O, P, Q, R, F, E)
	a = m.M
	f = m.StepsLeft
	aa = 1
	bk = m.G1
	if bk == aa {
		ac = g
		ad = D
		ae = E
		af = F
		ag = G
		ah = H
		ai = I
		aj = J
		ak = K
		al = L
		am = N
		an = O
		ao = P
		ap = Q
		aq = R
		ar = aa
		goto b
	}
	ab = bj
	goto q
r:
	m.StepsLeft = f
	return ab
}
func Fn9106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, at, au, av, aw, ax, f, ay, az, aA, aB, aC, c, ab, g, ac int32
	var h, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, N, d, j, aM, aN int32
	var ad, ae, O, r, s, aO, t, P, Q, aP, af, aQ, aR, ag, aS, ah int32
	var aT, R, ai, u, e, k, aU, aV, l, aW, aj, aX, aY, n, aZ, v int32
	var ak, al, am, w, a0, x, y, a1, a2, z, A, S, T, a3, an, a4 int32
	var a5, a6, a7, a8, B, a9, ba, bb, bc, C, U, V, W, bd, be, bf int32
	var bg, bh, bi, bj, bk, ao, ap, bl, bm, aq, bn, bo, bp, bq, br, bs int32
	var bt, D, bu, bv, bw, ar, bx, as, X, Y, Z, aa, by, o, E, F int32
	var G, bz, bA, bB, H, I, J, K, L, bC, bD, bE, bF, bG, bH, p int32
	var bI, bJ, bK int32
	q = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	c = l0
	ab = l1
	g = q
	ac = q
	h = q
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	i = q
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	d = ab
	j = ac
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	O = d
	r = g
	s = h
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	Q = O
o:
	aP = m.G1
	af = 0
	if base.B2i32(aP == af)|base.B2i32(i == af) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	ag = Q
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	u = ag
	e = r
	k = s
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	l = u
w:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	aY = m.G1
	if aY == 0 {
		X = c
		Y = l
		Z = e
		aa = k
		goto c
	}
	n = l
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	z = c
	A = n
	S = e
	T = k
B:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	as = z
D:
	X = as
	Y = A
	Z = S
	aa = T
c:
	by = m.G1
	if by == 0 {
		goto E
	}
	o = X
	E = Y
	F = Z
	G = aa
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ay
	ab = aC
	g = az
	ac = aA
	h = aB
	goto g
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto i
j:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	d = base.B2i32(c == 0)
	j = N
	goto k
l:
	if d != 0 {
		o = c
		E = d
		F = g
		G = h
		goto b
	}
	if c&3 != 0 {
		o = c
		E = d
		F = g
		G = h
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		o = c
		E = d
		F = g
		G = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	O = ae
	r = ae
	s = ad
	goto m
n:
	t = O
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091472 {
		ag = t
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if P != 0 {
		t = P
		goto I
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, r, 18091472)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		H = c
		I = Q
		J = r
		K = s
		L = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ah = c + 20
	if s&1 == 0 {
		goto J
	}
	R = ah
K:
	ai = *(*int32)(unsafe.Add(a, uint32(R+16)))
	u = R
	e = base.B2i32(ai == 0)
	k = ai
	goto u
J:
	aT = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = aT
	goto K
v:
	if e != 0 {
		n = u
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u+20)))
	l = aV
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aX = m.G1
	if aX == aj {
		H = c
		I = l
		J = e
		K = k
		L = aj
		goto a
	}
	goto y
A:
	v = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	if ak != 0 {
		x = ak
		y = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al
	am = 0
	w = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if w == am {
		x = am
		y = w
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = a0
	y = w
d:
	a1 = base.B2i32(x != v)
	if x != v {
		X = a1
		Y = n
		Z = y
		aa = v
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	z = a2
	A = j + 8
	S = y
	T = v
	goto B
C:
	an = 2
	a4 = m.G1
	if a4 == an {
		goto L
	}
	C = z
	U = 1
	V = A
	W = an
M:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto N
	}
	ao = 0
O:
	if base.B2i32(bd == 0)|base.B2i32(ao == 0) != 0 {
		goto P
	}
	aq = C
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = m.G1
	if bx == 1 {
		H = z
		I = A
		J = S
		K = T
		L = 2
		goto a
	}
	as = ar
	goto D
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = a9
	U = ba
	V = bb
	W = bc
	goto M
S:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ap
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = W
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	ar = 0
	goto e
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = bk
	goto O
P:
	ap = 0
	m.StepsLeft = b - 1
	bl = Fn6421(m, C, U, V, W, ap)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto S
	}
	aq = bl
	goto Q
R:
	ar = aq
	goto e
E:
	m.G0 = j + 16
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16789107)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		H = o
		I = E
		J = F
		K = G
		L = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Q, R, S, T, U, q, V, W, X, Y, Z, d, c, f, r int32
	var F, aa, ab, ac, ad, ae, af, ag, g, ah, i, ai, aj, G, H, I int32
	var h, e, ak, D, J, al, K, am, an, ao, L, ap, N, aq, B, O int32
	var ar, s, j, as, at, P, au, av, aw, ax, C, ay, az, aA, aB, t int32
	var u, v, aC, aD, aE, w, x, y, aF, aG, E, aH, aI, aJ, k, l int32
	var n, o, p, aK, aL, aM, aN, aO, aP, z, aQ, aR, aS int32
	_ = at
	A = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	d = l0
	c = l1
	f = l2
	r = A
	F = A
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = A
h:
	ah = m.G1
	if ah != 0 {
		goto i
	}
	i = base.B2i32(d == 0)
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	I = A
	h = r
	e = i
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
n:
	al = m.G1
	K = 0
	if base.B2i32(al == K)|base.B2i32(g == K) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	s = h
	j = e
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ax = m.G1
	if ax != 0 {
		goto y
	}
	C = base.B2i32(f == 0)
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
B:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
c:
	aB = m.G1
	if aB == 0 {
		goto D
	}
	t = C
	u = s
	v = j
d:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	w = t
	x = u
	y = v
b:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	E = d
I:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	aJ = m.G1
	if aJ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = V
	c = W
	f = X
	r = Z
	F = Y
	goto f
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	i = F
	goto j
k:
	if i != 0 {
		t = c
		u = r
		v = i
		goto d
	}
	if d&3 != 0 {
		t = c
		u = r
		v = i
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&31 != 12 {
		t = c
		u = r
		v = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	H = G & -2
	I = H
	h = G
	e = H
	goto l
m:
	D = I
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 18091676 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if J != 0 {
		D = J
		goto M
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, e, 18091676)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		k = d
		l = c
		n = h
		o = e
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = d + 20
	if h&1 == 0 {
		goto N
	}
	N = L
O:
	if c&255 == 14 {
		w = c
		x = h
		y = e
		goto b
	}
	if c == 0 {
		w = c
		x = h
		y = e
		goto b
	}
	if c&3 != 0 {
		w = c
		x = h
		y = e
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aq & 31
	if int32(1)<<(uint(B)%32)&1049616 != 0 {
		goto P
	}
	O = 0
Q:
	if O != 0 {
		w = c
		x = B
		y = e
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	s = B
	j = ar
	goto t
N:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap
	goto O
P:
	O = base.B2i32(uint32(B) <= 20)
	goto Q
u:
	m.StepsLeft = b - 1
	at = Fn7467(m, j, c, f)
	a = m.M
	b = m.StepsLeft
	P = 1
	au = m.G1
	if au == P {
		k = d
		l = c
		n = s
		o = j
		p = P
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = d
		l = c
		n = s
		o = j
		p = 2
		goto a
	}
	goto x
y:
	C = c
	goto z
A:
	if C != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4467(m, d, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		k = d
		l = C
		n = s
		o = j
		p = 3
		goto a
	}
	goto c
D:
	m.StepsLeft = b
	return f
E:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16834271)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		k = d
		l = t
		n = u
		o = v
		p = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	E = aG
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16880416, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = E
		l = w
		n = x
		o = y
		p = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9375(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aF, aG, aH, aI, aJ, c, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, i, v, X, Y, Z, aa, w, x, y, z, aU, aV, aW, aX, aY int32
	var aZ, a0, A, a1, a2, ab, ac, ad, a3, B, p, g, q, a4, ae, af int32
	var ag, j, k, l, C, D, h, n, a5, a6, f, r, ah, ai, E, F int32
	var a7, a8, a9, ba, bb, s, t, bc, aj, bd, be, ak, u, G, al, am int32
	var an, ao, ap, aq, H, I, J, K, L, N, O, bf, P, Q, R, S int32
	var T, U, V, bg, ar, bh, bi, bj, bk, bl, bm, bn, as, bo, bp, bq int32
	var br, bs, bt, bu, at, bv, bw, o, W, bx, au, by, bz, bA, bB, bC int32
	var bD, bE, bF, av, bG, bH, bI, bJ, bK, aw, bL, bM, ax, ay, az, aA int32
	var aB, aC, aD, aE, bN, bO, bP, bQ, bR, bS, d, bT, bU, bV int32
	var bW int64
	_ = by
	e = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	i = l0
	v = l1
	X = e
	Y = e
	Z = e
	aa = e
	w = e
	x = e
	y = e
	z = e
f:
	aU = m.G1
	if aU == 2 {
		goto g
	}
	A = e
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	B = X
	p = Y
	g = Z
	q = aa
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	af = p
	ag = w
	j = x
	k = y
	l = z
l:
	C = i
	D = B
	h = af
	n = ag
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	s = C
	t = D
o:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(A == aj) != 0 {
		goto p
	}
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	an = s
	ao = t
	ap = h
	aq = n
s:
	H = an
	I = ao
	J = ap
	K = aq
	L = j
	N = k
	O = l
a:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 40
	aJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aK
	v = aT
	X = aL
	Y = aM
	Z = aN
	aa = aO
	w = aP
	x = aQ
	y = aR
	z = aS
	goto f
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aE
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 40
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	A = a0
	goto h
i:
	a2 = m.G0
	ab = a2 - 16
	m.G0 = ab
	ac = i + 460
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = ad
	p = base.B2i32(a3 == 0)
	g = ab
	q = ac
	goto j
k:
	if p != 0 {
		H = i
		I = B
		J = p
		K = w
		L = x
		N = y
		O = z
		goto a
	}
	ae = 0
	af = ae
	ag = ae
	j = i + 276
	k = i + 4
	l = i + 172
	goto l
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	f = *(*int32)(unsafe.Add(a, uint32(h+a6)))
	if f == 0 {
		H = C
		I = f
		J = h
		K = n
		L = j
		N = k
		O = l
		goto a
	}
	r = 24
	ah = 20
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch ai - 107 {
	case 0:
		E = r
		F = ah
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		P = r
		Q = f
		R = h
		S = n
		T = j
		U = k
		V = l
		goto b
	case 18:
		goto x
	default:
	}
	if ai != 17 {
		P = r
		Q = f
		R = h
		S = n
		T = j
		U = k
		V = l
		goto b
	}
	E = r
	F = ah
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(E+f)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(F+f)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a8 + a9
	ba = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = bW
	s = ba
	t = bb
	goto o
x:
	E = 12
	F = 8
	goto d
p:
	m.StepsLeft = b - 1
	Fn9231(m, k, j, t, s, 144, g)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ax = s
		ay = t
		az = h
		aA = n
		aB = j
		aC = k
		aD = l
		aE = 0
		goto c
	}
	goto q
r:
	ak = h + 4
	u = n + 1
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = base.B2i32(uint32(u) < uint32(al))
	if uint32(u) < uint32(al) {
		C = am
		D = G
		h = ak
		n = u
		goto m
	}
	an = am
	ao = G
	ap = ak
	aq = u
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	m.G0 = g + 16
	m.StepsLeft = b
	return
u:
	ar = 0
	bh = m.G1
	if bh == 2 {
		goto y
	}
	as = ar
z:
	bo = m.G1
	if bo == 2 {
		goto A
	}
	at = ar
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	W = as
D:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(at == au) != 0 {
		goto E
	}
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
H:
	aw = 1
	bL = m.G1
	if bL == aw {
		ax = P
		ay = Q
		az = R
		aA = S
		aB = T
		aC = U
		aD = V
		aE = aw
		goto c
	}
	goto v
y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	as = bn
	goto z
I:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + av
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + av
	goto H
A:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	at = bu
	goto B
C:
	bw = m.G0
	o = bw - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 14045
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16801644
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(o))) = 16983047
	W = o
	goto D
E:
	m.StepsLeft = b - 1
	by = Fn9809(m, 18694048, 17011899, W)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto I
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, av, aw, D int32
	var h, i, q, y, E, F, G, ax, ay, az, aA, aB, aC, aD, d, aE int32
	var T, aF, aG, r, aH, aI, aJ, s, t, aK, aL, U, aM, e, aN, aO int32
	var aP, aQ, aR, z, aS, V, W, c, H, I, J, aT, aU, aV, x, aW int32
	var aX, K, X, L, Y, Z, N, aa, O, ab, P, ac, ad, Q, ae, af int32
	var R, ag, ah, S, ai, aY, aZ, u, v, a0, a1, a2, f, a3, a4, a5 int32
	var a6, a7, A, a8, aj, a9, B, C, ba, j, k, l, n, o, bb, bc int32
	var bd, be, bf, bg, p, bh, bi, bj int32
	w = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	D = l0
	h = l1
	i = l2
	q = l3
	y = w
	E = w
	F = w
	G = w
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = w
f:
	aE = m.G1
	T = 0
	if base.B2i32(aE == T)|base.B2i32(d == T) != 0 {
		goto g
	}
	r = F
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	s = E
	t = G
j:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
	e = y
l:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 2) != 0 {
		goto m
	}
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 3) != 0 {
		goto o
	}
	z = s
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	W = r
r:
	c = e
	H = z
	I = W
	J = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 4) != 0 {
		goto t
	}
	x = I
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	u = H
	v = J
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 5) != 0 {
		goto x
	}
	f = c
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 6) != 0 {
		goto z
	}
A:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 7) != 0 {
		goto B
	}
	A = u
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
E:
	B = f
	C = A
b:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 32
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	av = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = ap
	h = aw
	i = aq
	q = ar
	y = as
	E = at
	F = au
	G = av
	goto d
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = o
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = n
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	m.StepsLeft = b
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = aD
	goto f
g:
	m.StepsLeft = b - 1
	aF = Fn9578(m, i, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		j = y
		k = E
		l = F
		n = G
		o = 0
		goto a
	}
	r = aF
	goto h
i:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	s = aI
	t = aJ
	goto j
k:
	m.StepsLeft = b - 1
	aL = Fn4592(m, 576)
	a = m.M
	b = m.StepsLeft
	U = 1
	aM = m.G1
	if aM == U {
		j = y
		k = s
		l = r
		n = t
		o = U
		goto a
	}
	e = aL
	goto l
m:
	m.StepsLeft = b - 1
	Fn9363(m, h, e, s, t, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		j = e
		k = s
		l = r
		n = t
		o = 2
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	aQ = Fn9370(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = e
		k = s
		l = r
		n = t
		o = 3
		goto a
	}
	z = aQ
	goto p
q:
	if r != 0 {
		B = e
		C = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if V != 0 {
		B = e
		C = z
		goto b
	}
	W = V
	goto r
t:
	m.StepsLeft = b - 1
	aU = Fn9578(m, i, q)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		j = c
		k = H
		l = I
		n = J
		o = 4
		goto a
	}
	x = aU
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(c+432)))
	m.StepsLeft = b - 1
	Fn4615(m, aX)
	a = m.M
	b = m.StepsLeft
	K = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if X != 0 {
		goto G
	}
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Z != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	O = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if ab != 0 {
		goto K
	}
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ad != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af != 0 {
		goto O
	}
P:
	ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ah != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	u = aY
	v = aZ
	goto w
G:
	L = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4615(m, L)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		L = Y
		goto S
	}
	goto H
I:
	N = Z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4615(m, N)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		N = aa
		goto T
	}
	goto J
K:
	P = ab
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4615(m, P)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		P = ac
		goto U
	}
	goto L
M:
	Q = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4615(m, Q)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		Q = ae
		goto V
	}
	goto N
O:
	R = af
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4615(m, R)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		R = ag
		goto W
	}
	goto P
Q:
	S = ah
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn4615(m, S)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		S = ai
		goto X
	}
	goto R
x:
	m.StepsLeft = b - 1
	a1 = Fn4592(m, 576)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		j = c
		k = u
		l = x
		n = v
		o = 5
		goto a
	}
	f = a1
	goto y
z:
	m.StepsLeft = b - 1
	Fn9363(m, h, f, u, v, q)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		j = f
		k = u
		l = x
		n = v
		o = 6
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	a6 = Fn9370(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		j = f
		k = u
		l = x
		n = v
		o = 7
		goto a
	}
	A = a6
	goto C
D:
	if x != 0 {
		B = f
		C = A
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+260))
	a9 = base.B2i32(aj == 0)
	if aj == 0 {
		c = f
		H = A
		I = a9
		J = v
		goto s
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	m.StepsLeft = b
	return C
}
func Fn9454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, l, c, z, j, d, n, U, A, B, C, D, o, E, V int32
	var p, q, F, e, G, H, I, r, f, J, k, g, s, W, K, t int32
	var L, N, O, u, P, X, v, w, Q, h, R, S, T, i int32
	var Y, Z, aa, ab int64
	x = 1
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch y - 89 {
	case 0, 8:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		i = x
		goto a
	case 18, 36:
		goto b
	default:
	}
	if y == 17 {
		goto b
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return i
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1+288)))
	f = *(*int32)(unsafe.Add(b, uint32(r+16)))
	if f != 0 {
		goto d
	}
e:
	i = 0
	goto a
b:
	l = *(*int32)(unsafe.Add(b, uint32(l1+460)))
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l+8)))
	j = z
	d = 0
	n = c + 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	if l0 == U {
		goto h
	}
	I = d + 1
	if c != I {
		j = j + 4
		d = I
		n = n + 3
		goto g
	}
	i = x
	goto a
f:
	m.StepsLeft = a
	return 1
h:
	A = c - 1
	*(*int32)(unsafe.Add(b, uint32(l))) = A
	if uint32(A) <= uint32(d) {
		goto i
	}
	B = c - d
	if (B-1)&3 != 0 {
		goto j
	}
	q = d
k:
	if uint32(B-2) < 3 {
		goto l
	}
	F = q ^ -1 + c
	e = z + q<<2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	Y = *(*int64)(unsafe.Add(b, uint32(e+G)))
	*(*int64)(unsafe.Add(b, uint32(e))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(e+12)))
	*(*int64)(unsafe.Add(b, uint32(e+8))) = Z
	H = F - G
	if H != 0 {
		F = H
		e = e + 16
		goto m
	}
	m.StepsLeft = a
	return 1
i:
	m.StepsLeft = a
	return 1
j:
	C = 0
	D = C
	o = j
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = o + 4
	V = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(o))) = V
	p = D - 1
	if C-n&3 != p {
		D = p
		o = E
		goto n
	}
	q = d - p
	goto k
l:
	m.StepsLeft = a
	return 1
d:
	J = *(*int32)(unsafe.Add(b, uint32(r+24)))
	k = J
	g = 0
	s = f + 3
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(k)))
	if l0 == W {
		goto p
	}
	T = g + 1
	if f != T {
		k = k + 4
		g = T
		s = s + 3
		goto o
	}
	goto e
p:
	K = f - 1
	*(*int32)(unsafe.Add(b, uint32(r+16))) = K
	t = 0
	if uint32(K) <= uint32(g) {
		i = t
		goto a
	}
	L = f - g
	if (L-1)&3 != 0 {
		goto q
	}
	w = g
r:
	if uint32(L-2) < 3 {
		i = t
		goto a
	}
	Q = w ^ -1 + f
	h = J + w<<2
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 4
	aa = *(*int64)(unsafe.Add(b, uint32(h+R)))
	*(*int64)(unsafe.Add(b, uint32(h))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(h+12)))
	*(*int64)(unsafe.Add(b, uint32(h+8))) = ab
	S = Q - R
	if S != 0 {
		Q = S
		h = h + 16
		goto s
	}
	i = t
	goto a
q:
	N = 0
	O = N
	u = k
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = u + 4
	X = *(*int32)(unsafe.Add(b, uint32(P)))
	*(*int32)(unsafe.Add(b, uint32(u))) = X
	v = O - 1
	if N-s&3 != v {
		O = v
		u = P
		goto t
	}
	w = g - v
	goto r
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, aZ, a0, w, x int32
	var ac, I, J, C, y, a1, a2, a3, a4, a5, a6, a7, h, a8, a9, ad int32
	var f, ba, ae, af, bb, bc, bd, be, bf, bg, bh, K, bi, bj, bk, bl int32
	var bm, bn, bo, bp, ag, ah, bq, br, D, bs, bt, bu, bv, bw, bx, ai int32
	var by, bz, bA, bB, bC, aj, bD, c, bE, E, bF, bG, ak, bH, d, bI int32
	var bJ, bK, bL, u, z, r, bM, al, bN, bO, bP, bQ, bR, am, bS, bT int32
	var F, an, bU, L, bV, bW, bX, bY, bZ, b0, b1, b2, ao, b3, b4, N int32
	var b5, ap, b6, b7, O, b8, b9, ca, cb, cc, cd, aq, ce, cf, cg, ar int32
	var ch, s, ci, as, cj, ck, cl, cm, cn, co, cp, P, cq, cr, cs, ct int32
	var cu, cv, cw, cx, at, au, cy, cz, av, cA, cB, cC, cD, cE, cF, aw int32
	var cG, cH, cI, cJ, cK, ax, cL, e, cM, ay, cN, cO, cP, cQ, cR, A int32
	var cS, cT, cU, cV, cW, Q, R, S, T, U, cX, cY, cZ, c0, c1, c2 int32
	var c3, V, c4, az, c5, c6, G, c7, aA, c8, c9, aB, aC, da, db, dc int32
	var dd, de, df, B, dg, dh, di, aD, dj, g, dk, dl, dm, aE, dn, H int32
	var do, dp, dq, aF, W, aG, aH, X, aI, dr, ds, dt, aJ, aK, du, Y int32
	var aL, dv, dw, aM, dx, dy, dz, Z, dA, dB, aa, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, ab, dK, dL, dM, dN, dO, dP, dQ, dR, aN, dS, dT, dU int32
	var dV, dW, dX, dY, aO, dZ, d0, d1, d2, d3, d4, d5, d6, i, j, k int32
	var l, n, o, p, d7, d8, d9, ea, eb, ec, t, ed, ee, ef int32
	v = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	w = l0
	x = l1
	ac = l2
	I = v
	J = v
	C = v
	y = v
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	h = v
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	f = ac
n:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(h == ae) != 0 {
		goto o
	}
	c = J
p:
	bE = m.G1
	if bE != 0 {
		goto q
	}
	E = f + 12
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	d = x
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	u = w
	z = E
	r = C
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	s = y
x:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	e = z
z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	g = u
B:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	aE = r
D:
	dn = m.G1
	if dn != 0 {
		goto E
	}
	H = f + 4
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	Z = g
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	aa = Z
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 7) != 0 {
		goto M
	}
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = aU
	x = a0
	ac = aV
	I = aW
	J = aY
	C = aX
	y = aZ
	goto j
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = p
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto l
m:
	a9 = m.G0
	ad = a9 - 16
	m.G0 = ad
	f = ad
	goto n
o:
	af = 0
	bb = m.G1
	if bb == 2 {
		goto R
	}
	K = af
S:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto T
	}
	ag = af
U:
	if base.B2i32(bi == 0)|base.B2i32(ag == 0) != 0 {
		goto V
	}
	D = K
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = m.G1
	if bD == 1 {
		i = w
		j = x
		k = I
		l = J
		n = C
		o = y
		p = 0
		goto a
	}
	c = aj
	goto p
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	K = bh
	goto S
Y:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + ai
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ai
	aj = 0
	goto b
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ag = bp
	goto U
V:
	ah = 1
	m.StepsLeft = b - 1
	bq = Fn4475(m, ah, 52)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == ah {
		goto Y
	}
	D = bq
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	aj = D
	goto b
q:
	E = I
	goto r
s:
	m.StepsLeft = b - 1
	bG = Fn9620(m, w, x, c, E)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bH = m.G1
	if bH == ak {
		i = w
		j = x
		k = E
		l = c
		n = C
		o = y
		p = ak
		goto a
	}
	d = bG
	goto t
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = bJ
	z = bL
	r = bK
	goto v
w:
	al = 0
	bN = m.G1
	if bN == 2 {
		goto Z
	}
	F = z
	an = al
aa:
	bU = m.G1
	if bU != 0 {
		goto ab
	}
	L = 0
ac:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto ad
	}
	ao = al
ae:
	if base.B2i32(bV == 0)|base.B2i32(ao == 0) != 0 {
		goto af
	}
	N = F
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		i = u
		j = d
		k = z
		l = c
		n = r
		o = y
		p = 2
		goto a
	}
	s = ar
	goto x
ai:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = L
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ar = 0
	goto c
Z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	bT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bS
	an = bT
	goto aa
ab:
	L = an
	goto ac
ad:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ao = b2
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn3568(m, F)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ai
	}
	N = b3
	goto ag
ah:
	if N < 0 {
		O = L
		goto d
	}
	ap = N & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b6 <= ap {
		O = 0
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[16])))
	O = b7
d:
	ar = O
	goto c
y:
	as = 0
	cj = m.G1
	if cj == 2 {
		goto aj
	}
	P = as
ak:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto al
	}
	at = as
am:
	if base.B2i32(cq == 0)|base.B2i32(at == 0) != 0 {
		goto an
	}
	av = P
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		i = u
		j = d
		k = z
		l = c
		n = r
		o = s
		p = 3
		goto a
	}
	e = ax
	goto z
aj:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	P = cp
	goto ak
aq:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aw
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = P
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aw
	ax = 0
	goto e
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	at = cx
	goto am
an:
	au = 1
	m.StepsLeft = b - 1
	cy = Fn4475(m, au, 12)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == au {
		goto aq
	}
	av = cy
	goto ao
ap:
	ax = av
	goto e
A:
	ay = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = e
	R = u
	S = r
	T = c
	U = ay
as:
	cX = m.G1
	if cX == 2 {
		goto at
	}
	V = ay
au:
	c4 = m.G1
	az = 0
	if base.B2i32(c4 == az)|base.B2i32(V == az) != 0 {
		goto av
	}
	G = U
aw:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(V == 1) != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
		i = u
		j = d
		k = e
		l = c
		n = r
		o = s
		p = 4
		goto a
	}
	g = aD
	goto B
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Q = cS
	R = cT
	S = cU
	T = cV
	U = cW
	goto as
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aC
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aB
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	aD = 0
	goto f
at:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	V = c3
	goto au
av:
	m.StepsLeft = b - 1
	c5 = Fn4592(m, 576)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aB = U
		aC = 0
		goto g
	}
	G = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn9363(m, Q, G, R, S, T)
	a = m.M
	b = m.StepsLeft
	aA = 1
	c8 = m.G1
	if c8 == aA {
		aB = G
		aC = aA
		goto g
	}
	goto ay
az:
	aD = G
	goto f
C:
	m.StepsLeft = b - 1
	dl = Fn9370(m, g)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = g
		j = d
		k = e
		l = c
		n = r
		o = s
		p = 5
		goto a
	}
	aE = dl
	goto D
E:
	H = aE
	goto F
G:
	m.StepsLeft = b - 1
	Fn9622(m, H, g, c, s)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = g
		j = d
		k = e
		l = c
		n = H
		o = s
		p = 6
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn9204(m, g+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9184(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9184(m, g+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, g)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF != 0 {
		goto aA
	}
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aH != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch dr - 2 {
	case 0:
		goto aE
	default:
	case 2:
		goto aF
	}
h:
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	aK = c + 32
	du = *(*int32)(unsafe.Add(a, uint32(aK)))
	if du != 0 {
		goto aG
	}
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, dy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = base.B2i32(dz == 0)
	goto J
aA:
	W = aF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn4615(m, W)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		W = aG
		goto aI
	}
	goto aB
aC:
	X = aH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn4615(m, X)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		X = aI
		goto aJ
	}
	goto aD
aF:
	dt = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn9205(m, dt)
	a = m.M
	b = m.StepsLeft
	goto h
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4615(m, ds)
	a = m.M
	b = m.StepsLeft
	goto h
aG:
	Y = aJ
	aL = aJ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+36)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+Y+4)))
	m.StepsLeft = b - 1
	Fn4615(m, dw)
	a = m.M
	b = m.StepsLeft
	aM = aL + 1
	dx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(aM) < uint32(dx) {
		Y = Y + 12
		aL = aM
		goto aK
	}
	goto aH
K:
	if Z != 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = dB
	goto L
M:
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	ab = aa
aM:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aN
	}
	aN = 0
aO:
	if base.B2i32(dK == 0)|base.B2i32(aN == 0) != 0 {
		goto aP
	}
aQ:
	dT = m.G1
	if dT == 0 {
		goto aR
	}
aS:
	d4 = m.G1
	if d4 == 1 {
		i = aa
		j = d
		k = e
		l = c
		n = H
		o = s
		p = 7
		goto a
	}
	goto N
aL:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	ab = dJ
	goto aM
aT:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + aO
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ab
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + aO
	goto aS
aN:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aN = dR
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4134(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn9728(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bN, bO, bP, bQ, bR, q, bS, bT, bU, bV, bW, x, as, Q, at int32
	var au, bX, bY, bZ, b0, b1, b2, b3, R, b4, b5, S, y, j, z, b6 int32
	var av, aw, b7, b8, r, b9, T, ca, cb, U, V, k, cc, cd, ax, ce int32
	var ay, cf, cg, d, ch, A, ci, B, cj, az, C, ck, W, l, aA, aB int32
	var aC, aD, X, aE, aF, aG, Y, aH, aI, cl, s, D, c, cm, cn, aJ int32
	var aK, aL, aM, co, aN, aO, cp, E, cq, F, cr, aP, G, cs, Z, n int32
	var aQ, aR, aS, aT, aa, aU, aV, aW, ab, aX, aY, ct, t, aZ, a0, a1 int32
	var ac, a2, a3, e, cu, u, cv, a4, a5, ad, a6, a7, ae, a8, a9, ba int32
	var af, bb, g, o, H, bc, bd, be, ag, bf, bg, ah, I, bh, ai, J int32
	var K, aj, bi, bj, bk, bl, cw, f, cx, bm, bn, bo, ak, bp, bq, br int32
	var al, bs, am, bt, an, bu, bv, h, p, L, bw, bx, by, ao, bz, bA int32
	var ap, N, bB, aq, O, P, ar, bC, bD, bE, bF, cy, cz, cA, cB, bG int32
	var v, cC, bH, bI, bJ, bK, bL, cD, cE, cF, cG, cH, cI, w, cJ, cK int32
	var cL, bM int32
	_ = cy
	i = 0
	bN = m.G1
	if bN == 2 {
		goto n
	}
	x = l0
	as = i
	Q = i
	at = i
	au = i
o:
	bX = m.G1
	if bX == 2 {
		goto p
	}
	R = i
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	y = as
	j = at
	z = au
s:
	b6 = m.G1
	av = 0
	if base.B2i32(b6 == av)|base.B2i32(R == av) != 0 {
		goto t
	}
	r = x
u:
	b9 = m.G1
	if b9 != 0 {
		goto v
	}
	T = base.B2i32(r == -1)
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	U = T
	V = Q
	k = z
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(R == 1) != 0 {
		goto z
	}
	ay = r
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	bG = k
C:
	v = bG
c:
	cC = m.G1
	if cC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = bS
	as = bW
	Q = bT
	at = bU
	au = bV
	goto o
j:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bL
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bK
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = b
	return 0
p:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	R = b3
	goto q
r:
	b5 = m.G0
	S = b5 - 160
	m.G0 = S
	y = S + 156
	j = S
	z = -1
	goto s
t:
	aw = 1
	m.StepsLeft = b - 1
	b7 = Fn9729(m, x, y, 18890488, 18890492, aw)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aw {
		bH = x
		bI = y
		bJ = Q
		bK = z
		bL = 0
		goto j
	}
	r = b7
	goto u
v:
	T = y
	goto w
x:
	if T != 0 {
		v = z
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, _consts[80]))
	U = cb
	V = j + 8
	k = -1
	goto y
z:
	m.StepsLeft = b - 1
	cd = Fn9727(m, r, U, V, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ce = m.G1
	if ce == ax {
		bH = r
		bI = U
		bJ = V
		bK = k
		bL = ax
		goto j
	}
	ay = cd
	goto A
B:
	if ay == -1 {
		v = k
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if cg&61440 != 16384 {
		goto E
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if d&3 == 0 {
		l = d
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ch == 0 {
		goto F
	}
	A = d + 1
	if A&3 == 0 {
		l = A
		goto d
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ci == 0 {
		s = A
		goto e
	}
	B = d + 2
	if B&3 == 0 {
		l = B
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cj == 0 {
		s = B
		goto e
	}
	az = 3
	C = d + az
	if C&az == 0 {
		l = C
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ck == 0 {
		s = C
		goto e
	}
	W = d + 4
	if W&3 != 0 {
		s = W
		goto e
	}
	l = W
d:
	aA = l - 5
	aB = l - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 4
	aD = aA + aC
	X = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = X
		goto G
	}
	aG = aD
	Y = X
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	aI = aG + aH
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cl != 0 {
		aG = aI
		Y = Y + aH
		goto H
	}
	s = aI
e:
	D = s - d
I:
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cm != 46 {
		goto k
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn != 0 {
		goto k
	}
	aJ = 1
	aK = 0
	aL = D + aJ
	a0 = aL
	a1 = aL
	ac = aK
	a2 = aJ
	a3 = aK
J:
	m.StepsLeft = b - 1
	e = Fn9848(m, a0+a3+1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto K
	}
	cu = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cu)
	u = e + 1
	if (d^u)&3 != 0 {
		goto L
	}
	if d&3 == 0 {
		g = d
		o = u
		goto f
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a4)
	if a4 == 0 {
		goto a
	}
	a5 = e + 2
	ad = d + 1
	if ad&3 == 0 {
		goto M
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	if a6 == 0 {
		goto a
	}
	bM = 3
	a7 = e + bM
	ae = d + 2
	if ae&bM == 0 {
		goto N
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto a
	}
	a9 = 3
	ba = e + 4
	af = d + a9
	if af&a9 == 0 {
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if bb == 0 {
		goto a
	}
	g = d + 4
	o = e + 5
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = -2139062144
	if (16843008-H|H)&bc != bc {
		ai = g
		J = H
		K = o
		goto l
	}
	bd = g
	be = H
	ag = o
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	bf = 4
	bg = ag + bf
	ah = bd + bf
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = -2139062144
	if (16843008-I|I)&bh == bh {
		bd = ah
		be = I
		ag = bg
		goto P
	}
	ai = ah
	J = I
	K = bg
l:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	if J&255 == 0 {
		goto a
	}
	aj = ai + 1
	bi = K
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 1
	bk = bi + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	if bl != 0 {
		aj = aj + bj
		bi = bk
		goto Q
	}
a:
	if ac != 0 {
		goto R
	}
S:
	if a2 == 0 {
		goto T
	}
U:
	cy = 18694036
	cz = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = e
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if cA != 0 {
		goto V
	}
W:
	cB = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(cB)
	bG = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 54
	v = k
	goto c
F:
	D = 0
	goto I
k:
	aM = D + 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aN = 0
	aO = base.B2i32(co != aN)
	if c&3 == aN {
		n = c
		goto g
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cp == 0 {
		goto X
	}
	E = c + 1
	if E&3 == 0 {
		n = E
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cq == 0 {
		t = E
		goto h
	}
	F = c + 2
	if F&3 == 0 {
		n = F
		goto g
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cr == 0 {
		t = F
		goto h
	}
	aP = 3
	G = c + aP
	if G&aP == 0 {
		n = G
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cs == 0 {
		t = G
		goto h
	}
	Z = c + 4
	if Z&3 != 0 {
		t = Z
		goto h
	}
	n = Z
g:
	aQ = n - 5
	aR = n - 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	aa = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = aa
		goto Y
	}
	aW = aT
	ab = aa
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ct != 0 {
		aW = aY
		ab = ab + aX
		goto Z
	}
	t = aY
h:
	aZ = t - c
aa:
	a0 = aM + aO
	a1 = aM
	ac = aO
	a2 = i
	a3 = aZ
	goto J
X:
	aZ = 0
	goto aa
K:
	*(*int32)(unsafe.Add(a, _consts[5])) = 48
	v = k
	goto c
L:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = d
	J = cv
	K = u
	goto l
M:
	g = ad
	o = a5
	goto f
N:
	g = ae
	o = a7
	goto f
O:
	g = af
	o = ba
	goto f
R:
	cw = 47
	*(*uint8)(unsafe.Add(a, uint32(e+a1))) = uint8(cw)
	goto S
T:
	f = ac + (D + u)
	if (c^f)&3 != 0 {
		goto ab
	}
	if c&3 == 0 {
		h = c
		p = f
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bm)
	if bm == 0 {
		goto b
	}
	bn = 1
	bo = f + bn
	ak = c + bn
	if ak&3 == 0 {
		goto ac
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bp)
	if bp == 0 {
		goto b
	}
	bq = 2
	br = f + bq
	al = c + bq
	if al&3 == 0 {
		goto ad
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(bs)
	if bs == 0 {
		goto b
	}
	am = 3
	bt = f + am
	an = c + am
	if an&am == 0 {
		goto ae
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bu)
	if bu == 0 {
		goto b
	}
	bv = 4
	h = c + bv
	p = f + bv
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = -2139062144
	if (16843008-L|L)&bw != bw {
		aq = h
		O = L
		P = p
		goto m
	}
	bx = h
	by = L
	ao = p
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by
	bz = 4
	bA = ao + bz
	ap = bx + bz
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	bB = -2139062144
	if (16843008-N|N)&bB == bB {
		bx = ap
		by = N
		ao = bA
		goto af
	}
	aq = ap
	O = N
	P = bA
m:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(O)
	if O&255 == 0 {
		goto b
	}
	ar = aq + 1
	bC = P
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = bC + bD
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	if bF != 0 {
		ar = ar + bD
		bC = bE
		goto ag
	}
b:
	goto U
ab:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aq = c
	O = cx
	P = f
	goto m
ac:
	h = ak
	p = bo
	goto i
ad:
	h = al
	p = br
	goto i
ae:
	h = an
	p = bt
	goto i
V:
	m.StepsLeft = b - 1
	Fn9849(m, cz)
	a = m.M
	b = m.StepsLeft
	goto W
D:
	m.G0 = j + 160
	m.StepsLeft = b
	return v
}
