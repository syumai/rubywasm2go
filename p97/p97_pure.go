package p97

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p87"
	"unsafe"
)

func Fn192(m *base.Module, l0 int32, l1 int32) {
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
	bc = Fn4774(m, t, K, L, N, Y)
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
	bL = Fn4410(m, g)
	a = m.M
	b = m.StepsLeft
	Q = bL
	goto ac
ad:
	ah = 1
	m.StepsLeft = b - 1
	bN = Fn5886(m, Q, g, ah)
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
	Fn186(m, d, e)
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
	Fn2348(m, o, 5)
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
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, c, E, Y int32
	var F, Z, G, aN, aO, aP, aQ, aR, aS, aT, f, aU, aV, aa, ab, w int32
	var g, ac, aW, ad, aX, o, H, aY, I, p, aZ, J, ae, q, h, i int32
	var a0, a1, af, ag, a2, a3, a4, a5, a6, K, a7, a8, a9, x, L, ah int32
	var ba, bb, bc, bd, be, bf, bg, ai, bh, bi, N, bj, aj, ak, bk, bl int32
	var al, bm, bn, bo, bp, bq, br, bs, O, bt, bu, bv, am, bw, an, y int32
	var bx, z, by, ao, ap, bz, bA, bB, bC, bD, P, bE, bF, bG, A, Q int32
	var aq, bH, bI, bJ, bK, bL, bM, bN, ar, bO, bP, R, bQ, as, at, bR int32
	var bS, au, bT, bU, bV, bW, bX, bY, bZ, S, b0, b1, b2, av, aw, b3 int32
	var T, b4, ax, ay, az, b5, aA, j, k, l, b6, B, b7, aB, b8, b9 int32
	var C, ca, cb, cc, U, cd, D, V, W, X, ce, cf, cg, r, s, t int32
	var u, v, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	d = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	c = l0
	E = l2
	Y = d
	F = d
	Z = d
	G = d
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	f = d
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	w = Y
	g = Z
	ac = d
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	q = w
	h = F
	i = G
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
o:
	a1 = m.G1
	af = 0
	if base.B2i32(a1 == af)|base.B2i32(f == af) != 0 {
		goto p
	}
	an = h
q:
	y = an
r:
	bx = m.G1
	if bx != 0 {
		goto s
	}
	z = 4598323
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	T = i
v:
	b4 = m.G1
	if b4 == 0 {
		j = z
		k = y
		l = T
		goto b
	}
	ax = z
	ay = y
	az = T
w:
	b5 = m.G1
	if b5 != 0 {
		goto x
	}
	aA = 4598323
y:
	j = aA
	k = ay
	l = az
b:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	B = c
A:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	C = B
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	U = C
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	D = U
	V = j
	W = k
	X = l
c:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aH
	E = aI
	Y = aJ
	F = aM
	Z = aK
	G = aL
	goto g
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = v
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	f = aT
	goto i
j:
	aV = m.G0
	aa = aV - 16
	m.G0 = aa
	ab = 0
	w = ab
	g = aa
	ac = base.B2i32(c < ab)
	goto k
l:
	if ac != 0 {
		D = c
		V = w
		W = F
		X = G
		goto c
	}
	ad = 2
	if c != 0 {
		goto J
	}
	o = w
	H = ad
K:
	if uint32(c) <= uint32(o) {
		I = ad
		p = o
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	I = aY
	p = o + 1
L:
	if uint32(c) <= uint32(p) {
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p<<2+l1)))
	J = aZ
	ae = p + 1
N:
	if ae != c {
		D = c
		V = J
		W = H
		X = I
		goto c
	}
	q = J
	h = H
	i = I
	goto m
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	H = aX
	goto K
M:
	J = 2
	ae = p
	goto N
n:
	switch c {
	case 0:
	case 1:
		y = h
		goto r
	case 2:
		ax = q
		ay = h
		az = i
		goto w
	default:
		j = q
		k = h
		l = i
		goto b
	}
	goto o
p:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto O
	}
	x = 16921315
	L = 11
	ah = ag
P:
	ba = m.G1
	if ba == 2 {
		goto Q
	}
	ai = ag
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	N = ah
T:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(ai == aj) != 0 {
		goto U
	}
	al = x
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		r = c
		s = q
		t = h
		u = i
		v = 0
		goto a
	}
	an = am
	goto q
O:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	x = a7
	L = a8
	ah = a9
	goto P
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ak
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	am = 0
	goto d
Q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto R
S:
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bi
	goto T
U:
	ak = 0
	m.StepsLeft = b - 1
	bk = Fn5906(m, N, x, L, ak)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto X
	}
	al = bk
	goto V
W:
	am = al
	goto d
s:
	z = q
	goto t
u:
	ao = 2
	ap = 0
	bz = m.G1
	if bz == ao {
		goto Y
	}
	A = 16902936
	Q = ao
	aq = ap
Z:
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	ar = ap
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	R = aq
ad:
	bQ = m.G1
	as = 0
	if base.B2i32(bQ == as)|base.B2i32(ar == as) != 0 {
		goto ae
	}
	au = A
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	b3 = m.G1
	if b3 == aw {
		r = c
		s = z
		t = y
		u = i
		v = aw
		goto a
	}
	T = av
	goto v
Y:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bE
	Q = bF
	aq = bG
	goto Z
ah:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = at
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	av = 0
	goto e
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ar = bN
	goto ab
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bP
	goto ad
ae:
	at = 0
	m.StepsLeft = b - 1
	bR = Fn5906(m, R, A, Q, at)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ah
	}
	au = bR
	goto af
ag:
	av = au
	goto e
x:
	aA = ax
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = g + 8
	goto A
B:
	aB = 2
	m.StepsLeft = b - 1
	b8 = Fn350(m, aB, B, 16902936)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = B
		s = j
		t = k
		u = l
		v = aB
		goto a
	}
	C = b8
	goto C
D:
	m.StepsLeft = b - 1
	cb = Fn351(m, E, C, j)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = C
		s = j
		t = k
		u = l
		v = 3
		goto a
	}
	U = cb
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return U
G:
	m.StepsLeft = b - 1
	Fn6954(m, D, 0, 3)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = D
		s = V
		t = W
		u = X
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, c, E, Y int32
	var F, Z, G, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aa, ab, w int32
	var g, ac, aV, ad, aW, o, H, aX, I, p, aY, J, ae, q, h, i int32
	var aZ, a0, af, ag, a1, a2, a3, a4, a5, K, a6, a7, a8, x, L, ah int32
	var a9, ba, bb, bc, bd, be, bf, ai, bg, bh, N, bi, aj, ak, bj, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, O, bs, bt, bu, am, bv, an, y int32
	var bw, z, bx, ao, by, bz, bA, bB, bC, P, bD, bE, bF, A, Q, ap int32
	var bG, bH, bI, bJ, bK, bL, bM, aq, bN, bO, R, bP, ar, as, bQ, bR int32
	var at, bS, bT, bU, bV, bW, bX, bY, S, bZ, b0, b1, au, av, b2, T int32
	var b3, aw, ax, ay, b4, az, j, k, l, b5, B, b6, aA, b7, b8, C int32
	var b9, ca, cb, U, cc, D, V, W, X, cd, ce, cf, r, s, t, u int32
	var v, cg, ch, ci, cj, ck, cl, n, cm, cn, co int32
	d = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	E = l2
	Y = d
	F = d
	Z = d
	G = d
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = d
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	w = Y
	g = Z
	ac = d
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	q = w
	h = F
	i = G
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
o:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(f == af) != 0 {
		goto p
	}
	an = h
q:
	y = an
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	z = 4598323
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	T = i
v:
	b3 = m.G1
	if b3 == 0 {
		j = z
		k = y
		l = T
		goto b
	}
	aw = z
	ax = y
	ay = T
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	az = 4598323
y:
	j = az
	k = ax
	l = ay
b:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	B = c
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	C = B
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	U = C
E:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	D = U
	V = j
	W = k
	X = l
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aG
	E = aH
	Y = aI
	F = aL
	Z = aJ
	G = aK
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto i
j:
	aU = m.G0
	aa = aU - 16
	m.G0 = aa
	ab = 0
	w = ab
	g = aa
	ac = base.B2i32(c < ab)
	goto k
l:
	if ac != 0 {
		D = c
		V = w
		W = F
		X = G
		goto c
	}
	ad = 2
	if c != 0 {
		goto J
	}
	o = w
	H = ad
K:
	if uint32(c) <= uint32(o) {
		I = ad
		p = o
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	I = aX
	p = o + 1
L:
	if uint32(c) <= uint32(p) {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p<<2+l1)))
	J = aY
	ae = p + 1
N:
	if ae != c {
		D = c
		V = J
		W = H
		X = I
		goto c
	}
	q = J
	h = H
	i = I
	goto m
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	H = aW
	goto K
M:
	J = 2
	ae = p
	goto N
n:
	switch c {
	case 0:
	case 1:
		y = h
		goto r
	case 2:
		aw = q
		ax = h
		ay = i
		goto w
	default:
		j = q
		k = h
		l = i
		goto b
	}
	goto o
p:
	ag = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	x = 16921844
	L = 26
	ah = ag
P:
	a9 = m.G1
	if a9 == 2 {
		goto Q
	}
	ai = ag
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	N = ah
T:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ai == aj) != 0 {
		goto U
	}
	al = x
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		r = c
		s = q
		t = h
		u = i
		v = 0
		goto a
	}
	an = am
	goto q
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	x = a6
	L = a7
	ah = a8
	goto P
X:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	am = 0
	goto d
Q:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto R
S:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bh
	goto T
U:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn5906(m, N, x, L, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto X
	}
	al = bj
	goto V
W:
	am = al
	goto d
s:
	z = q
	goto t
u:
	ao = 0
	by = m.G1
	if by == 2 {
		goto Y
	}
	A = 16777452
	Q = 7
	ap = ao
Z:
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	aq = ao
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	R = ap
ad:
	bP = m.G1
	ar = 0
	if base.B2i32(bP == ar)|base.B2i32(aq == ar) != 0 {
		goto ae
	}
	at = A
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	b2 = m.G1
	if b2 == av {
		r = c
		s = z
		t = y
		u = i
		v = av
		goto a
	}
	T = au
	goto v
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bD
	Q = bE
	ap = bF
	goto Z
ah:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = as
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	au = 0
	goto e
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aq = bM
	goto ab
ac:
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bO
	goto ad
ae:
	as = 0
	m.StepsLeft = b - 1
	bQ = Fn5906(m, R, A, Q, as)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ah
	}
	at = bQ
	goto af
ag:
	au = at
	goto e
x:
	az = aw
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = g + 8
	goto A
B:
	aA = 2
	m.StepsLeft = b - 1
	b7 = Fn350(m, aA, B, 16902936)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		r = B
		s = j
		t = k
		u = l
		v = aA
		goto a
	}
	C = b7
	goto C
D:
	m.StepsLeft = b - 1
	ca = Fn379(m, E, C, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		r = C
		s = j
		t = k
		u = l
		v = 3
		goto a
	}
	U = ca
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return U
G:
	m.StepsLeft = b - 1
	Fn6954(m, D, 0, 3)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		r = D
		s = V
		t = W
		u = X
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn327(m *base.Module, l0 int32) int32 {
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
	if x == 17163796 {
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
	Fn2371(m, d, 17163796)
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
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	N = ba
	goto V
W:
	m.StepsLeft = b - 1
	bc = Fn5224(m, N, z, L)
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
	br = *(*int32)(unsafe.Add(a, _consts[3]))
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
	bu = Fn6292(m, 16824192, 3)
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
	*(*int32)(unsafe.Add(a, _consts[3])) = Q
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2000000001
	goto I
J:
	an = 1
	m.StepsLeft = b - 1
	bz = Fn6978(m, o, A, an, l)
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
	Fn2372(m, q, 16855314)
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
func Fn329(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM, c, Z, aa, l int32
	var n, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, ab, h, d, aW, aX int32
	var ac, ad, G, e, f, aY, x, H, I, aZ, ae, a0, a1, af, a2, ag int32
	var a3, J, a4, y, i, a5, ah, a6, ai, a7, a8, a9, ba, bb, K, bc int32
	var bd, be, z, L, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, N int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, O, by, bz, bA int32
	var an, ao, bB, P, bC, o, bD, bE, bF, bG, Q, ap, aq, ar, as, R int32
	var at, S, A, T, bH, au, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ int32
	var U, V, p, av, bR, bS, bT, bU, bV, bW, bX, aw, bY, bZ, W, X int32
	var b0, ax, b1, b2, ay, b3, b4, b5, b6, b7, b8, b9, C, ca, cb, cc int32
	var az, cd, aA, Y, aB, aC, ce, q, D, E, F, cf, cg, ch, r, s int32
	var t, u, v, ci, cj, ck, cl, cm, cn, w, co, cp, cq int32
	j = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	Z = j
	aa = j
	l = j
	n = j
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	g = j
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	h = Z
	d = aa
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	G = h
	e = l
	f = n
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	I = G
n:
	aZ = m.G1
	ae = 0
	if base.B2i32(aZ == ae)|base.B2i32(g == ae) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	af = I
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	y = c
	i = af
t:
	a5 = m.G1
	if i != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	o = y
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	S = o
	A = i
	T = e
B:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	aA = S
D:
	Y = aA
	aB = A
	aC = T
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	q = Y
	D = aB
	E = aC
	F = f
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	ch = m.G1
	if ch == 0 {
		goto I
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
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aI
	Z = aM
	aa = aJ
	l = aK
	n = aL
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = v
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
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
	g = aT
	goto h
i:
	aV = m.G0
	ab = aV - 16
	m.G0 = ab
	h = base.B2i32(c == 0)
	d = ab
	goto j
k:
	if h != 0 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	if c&3 != 0 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	G = ad
	e = ac
	f = ad
	goto l
m:
	x = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17163796 {
		af = x
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if H != 0 {
		x = H
		goto J
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17163796)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		r = c
		s = I
		t = e
		u = f
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = c + 20
	if e&1 == 0 {
		goto K
	}
	J = ag
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	y = J
	i = a4 & 128
	goto t
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = a3
	goto L
u:
	ah = a5
	goto v
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	P = y
N:
	bC = m.G1
	if bC == 0 {
		Y = P
		aB = i
		aC = e
		goto E
	}
	o = P
	goto x
M:
	ai = 0
	a7 = m.G1
	if a7 == 2 {
		goto O
	}
	z = 16921864
	L = 6
	aj = ai
P:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	ak = ai
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	N = aj
T:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto U
	}
	am = z
V:
	br = m.G1
	if br == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bB = m.G1
	if bB == ao {
		r = y
		s = i
		t = e
		u = f
		v = ao
		goto a
	}
	P = an
	goto N
O:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	z = bc
	L = bd
	aj = be
	goto P
X:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	an = 0
	goto c
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bn
	goto T
U:
	m.StepsLeft = b - 1
	bp = Fn5906(m, N, z, L, 2)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	am = bp
	goto V
W:
	an = am
	goto c
y:
	m.StepsLeft = b - 1
	Fn365(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		r = o
		s = i
		t = e
		u = f
		v = 2
		goto a
	}
	goto z
A:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if Q < 0 {
		goto Y
	}
	ap = 43
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = Q >> 31
	ar = aq ^ Q - aq
	as = 3600
	R = base.I32_div_u_s(ar, as)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	at = base.I32_div_u_s((ar-R*as)&65535, int32(60))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	S = at
	A = bG
	T = R
	goto B
Y:
	ap = 45
	goto Z
C:
	au = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	U = A
	V = 16882855
	p = d
	av = au
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aw = au
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	X = av
af:
	b0 = m.G1
	ax = 0
	if base.B2i32(b0 == ax)|base.B2i32(aw == ax) != 0 {
		goto ag
	}
	ay = p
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
		r = S
		s = A
		t = T
		u = f
		v = 3
		goto a
	}
	aA = az
	goto D
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	U = bN
	V = bO
	p = bP
	av = bQ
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
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	az = 0
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aw = bX
	goto ad
ae:
	bZ = m.G0
	W = bZ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	X = W
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn5793(m, U, V, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	ay = b1
	goto ah
ai:
	m.G0 = X + 16
	az = ay
	goto d
F:
	m.G0 = d + 16
	m.StepsLeft = b
	return Y
G:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16855314)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		r = q
		s = D
		t = E
		u = F
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, v, w, z int32
	var ak, al, x, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, am, A, d int32
	var a7, B, C, a8, D, an, Q, E, R, a9, ao, ba, bb, ap, F, G int32
	var f, bc, bd, aq, be, j, bf, bg, k, l, bh, bi, S, bj, bk, bl int32
	var bm, bn, n, bo, bp, bq, br, bs, bt, h, H, T, I, ar, as, bu int32
	var bv, bw, bx, by, bz, bA, at, bB, bC, au, J, c, bD, av, aw, bE int32
	var ax, U, V, W, bF, ay, bG, bH, X, bI, bJ, bK, Y, bL, bM, bN int32
	var bO, bP, bQ, bR, o, bS, bT, bU, az, bV, Z, bW, aA, aa, K, bX int32
	var L, bY, bZ, b0, N, b1, ab, b2, b3, b4, b5, b6, ac, b7, b8, b9 int32
	var ad, e, aB, ca, cb, cc, cd, ce, cf, cg, ae, ch, ci, af, aC, O int32
	var cj, ck, cl, aD, cm, cn, ag, co, P, cp, cq, aE, cr, aF, cs, aG int32
	var aH, ct, cu, cv, cw, cx, cy, ah, cz, cA, cB, aI, cC, ai, cD, aj int32
	var aJ, aK, aL, cE, aM, cF, cG, p, q, r, s, t, cH, cI, cJ, cK int32
	var cL, cM, u, cN, cO, cP int32
	var cQ int64
	y = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	v = l0
	w = l1
	z = l2
	ak = y
	al = y
	x = y
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	g = y
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	A = ak
	d = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	B = v
	C = A
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	E = B
	R = w
q:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(g == ao) != 0 {
		goto r
	}
	ap = C
s:
	F = E
	G = R
	f = ap
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	j = G
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	k = F
	l = x
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	Z = f
A:
	bW = m.G1
	if bW != 0 {
		goto B
	}
	aA = k + Z
C:
	aa = aA
	K = Z
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	L = aa
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	N = L
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	ai = N
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aj = ai
	aJ = j
	aK = K
	aL = l
L:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = aS
	w = aX
	z = aT
	ak = aU
	al = aV
	x = aW
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto k
l:
	a6 = m.G0
	am = a6 - 48
	m.G0 = am
	A = base.B2i32(2 <= uint32(v))
	d = am
	goto m
n:
	if A != 0 {
		aj = v
		aJ = w
		aK = A
		aL = x
		goto L
	}
	B = base.B2i32(v != 1)
	C = 0
	goto o
p:
	if B != 0 {
		F = B
		G = w
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	an = 0
	Q = base.B2i32(D&1 == an)
	if Q != an {
		E = D
		R = Q
		goto q
	}
	F = D
	G = Q
	f = D >> 1
	goto b
r:
	m.StepsLeft = b - 1
	ba = Fn4254(m, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = E
		q = R
		r = C
		s = x
		t = 0
		goto a
	}
	ap = ba
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn371(m, 16883330, z)
	a = m.M
	b = m.StepsLeft
	aq = 1
	be = m.G1
	if be == aq {
		p = F
		q = G
		r = f
		s = x
		t = aq
		goto a
	}
	j = bd
	goto u
v:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bg)
	cQ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cQ
	k = d + 16 | 9
	l = base.B2i32(f <= 0)
	goto w
x:
	if l != 0 {
		aa = k
		K = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto y
z:
	S = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	h = k
	H = 18
	T = 16898599
	I = d
	ar = S
	as = S
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	at = S
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	J = ar
	c = as
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	V = H
	W = J
W:
	bF = m.G1
	ay = 0
	if base.B2i32(bF == ay)|base.B2i32(at == ay) != 0 {
		goto X
	}
	X = W
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	Y = X
c:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		p = k
		q = j
		r = f
		s = l
		t = 2
		goto a
	}
	Z = az
	goto A
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h = bo
	H = bp
	T = bq
	I = br
	ar = bt
	as = bs
	goto Q
ac:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	az = 0
	goto d
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	at = bA
	goto S
T:
	bC = m.G0
	au = bC - 32
	m.G0 = au
	J = base.B2i32(h == 0)
	c = au
	goto U
V:
	if J == 0 {
		goto ad
	}
	aw = J
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	bE = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3467
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	if h != 0 {
		goto af
	}
	U = ax
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = c + 4
	W = aw
	goto W
ad:
	av = -1
	if H <= 0 {
		Y = av
		goto c
	}
	aw = av
	goto ae
af:
	U = H - 1
	goto ag
X:
	m.StepsLeft = b - 1
	bG = Fn5797(m, V, T, I)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ac
	}
	X = bG
	goto Y
Z:
	if h == 0 {
		Y = X
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(bK)
	goto aa
ab:
	m.G0 = c + 32
	az = Y
	goto d
B:
	aA = k
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8010277
	L = d + 16
	goto F
G:
	m.StepsLeft = b - 1
	bZ = Fn371(m, L, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		p = L
		q = j
		r = K
		s = l
		t = 3
		goto a
	}
	N = bZ
	goto H
I:
	ab = 0
	b2 = m.G1
	if b2 == 2 {
		goto ah
	}
	ad = j
	e = N
	aB = ab
ai:
	ca = m.G1
	if ca == 2 {
		goto aj
	}
	ae = ab
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	aC = ab
	O = aB
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(ae == aD) != 0 {
		goto ap
	}
	ag = e
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
as:
	P = ag
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
	aF = P
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		p = N
		q = j
		r = K
		s = l
		t = 4
		goto a
	}
	ai = aI
	goto J
ah:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = b7
	e = b8
	aB = b9
	goto ai
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aH
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aI = 0
	goto e
aj:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto ak
al:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = e
	aC = base.B2i32(e == 0)
	O = af
	goto am
an:
	if aC != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		P = e
		goto at
	}
g:
	goto ao
ap:
	m.StepsLeft = b - 1
	cm = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aG = e
		aH = 0
		goto f
	}
	ag = cm
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	goto as
au:
	m.StepsLeft = b - 1
	cq = Fn5987(m, ad, P)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cr = m.G1
	if cr == aE {
		aG = P
		aH = aE
		goto f
	}
	aF = cq
	goto av
aw:
	m.G0 = O + 16
	aI = aF
	goto e
K:
	m.G0 = d + 48
	m.StepsLeft = b
	return ai
M:
	aM = 1
	m.StepsLeft = b - 1
	Fn6954(m, aj, 0, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aM {
		p = aj
		q = aJ
		r = aK
		s = aL
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, v, w, z int32
	var ak, al, x, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, am, A, d int32
	var a7, B, C, a8, D, an, Q, E, R, a9, ao, ba, bb, ap, F, G int32
	var f, bc, bd, aq, be, j, bf, bg, k, l, bh, bi, S, bj, bk, bl int32
	var bm, bn, n, bo, bp, bq, br, bs, bt, h, H, T, I, ar, as, bu int32
	var bv, bw, bx, by, bz, bA, at, bB, bC, au, J, c, bD, av, aw, bE int32
	var ax, U, V, W, bF, ay, bG, bH, X, bI, bJ, bK, Y, bL, bM, bN int32
	var bO, bP, bQ, bR, o, bS, bT, bU, az, bV, Z, bW, aA, aa, K, bX int32
	var L, bY, bZ, b0, N, b1, ab, b2, b3, b4, b5, b6, ac, b7, b8, b9 int32
	var ad, e, aB, ca, cb, cc, cd, ce, cf, cg, ae, ch, ci, af, aC, O int32
	var cj, ck, cl, aD, cm, cn, ag, co, P, cp, cq, aE, cr, aF, cs, aG int32
	var aH, ct, cu, cv, cw, cx, cy, ah, cz, cA, cB, aI, cC, ai, cD, aj int32
	var aJ, aK, aL, cE, aM, cF, cG, p, q, r, s, t, cH, cI, cJ, cK int32
	var cL, cM, u, cN, cO, cP int32
	var cQ int64
	y = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	v = l0
	w = l1
	z = l2
	ak = y
	al = y
	x = y
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	g = y
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	A = ak
	d = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	B = v
	C = A
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	E = B
	R = w
q:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(g == ao) != 0 {
		goto r
	}
	ap = C
s:
	F = E
	G = R
	f = ap
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	j = G
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	k = F
	l = x
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	Z = f
A:
	bW = m.G1
	if bW != 0 {
		goto B
	}
	aA = k + Z
C:
	aa = aA
	K = Z
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	L = aa
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	N = L
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	ai = N
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aj = ai
	aJ = j
	aK = K
	aL = l
L:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = aS
	w = aX
	z = aT
	ak = aU
	al = aV
	x = aW
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto k
l:
	a6 = m.G0
	am = a6 - 48
	m.G0 = am
	A = base.B2i32(2 <= uint32(v))
	d = am
	goto m
n:
	if A != 0 {
		aj = v
		aJ = w
		aK = A
		aL = x
		goto L
	}
	B = base.B2i32(v != 1)
	C = 0
	goto o
p:
	if B != 0 {
		F = B
		G = w
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	an = 0
	Q = base.B2i32(D&1 == an)
	if Q != an {
		E = D
		R = Q
		goto q
	}
	F = D
	G = Q
	f = D >> 1
	goto b
r:
	m.StepsLeft = b - 1
	ba = Fn4254(m, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = E
		q = R
		r = C
		s = x
		t = 0
		goto a
	}
	ap = ba
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn304(m, z)
	a = m.M
	b = m.StepsLeft
	aq = 1
	be = m.G1
	if be == aq {
		p = F
		q = G
		r = f
		s = x
		t = aq
		goto a
	}
	j = bd
	goto u
v:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bg)
	cQ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cQ
	k = d + 16 | 9
	l = base.B2i32(f <= 0)
	goto w
x:
	if l != 0 {
		aa = k
		K = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto y
z:
	S = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	h = k
	H = 18
	T = 16898599
	I = d
	ar = S
	as = S
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	at = S
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	J = ar
	c = as
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	V = H
	W = J
W:
	bF = m.G1
	ay = 0
	if base.B2i32(bF == ay)|base.B2i32(at == ay) != 0 {
		goto X
	}
	X = W
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	Y = X
c:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		p = k
		q = j
		r = f
		s = l
		t = 2
		goto a
	}
	Z = az
	goto A
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h = bo
	H = bp
	T = bq
	I = br
	ar = bt
	as = bs
	goto Q
ac:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	az = 0
	goto d
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	at = bA
	goto S
T:
	bC = m.G0
	au = bC - 32
	m.G0 = au
	J = base.B2i32(h == 0)
	c = au
	goto U
V:
	if J == 0 {
		goto ad
	}
	aw = J
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	bE = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3467
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	if h != 0 {
		goto af
	}
	U = ax
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = c + 4
	W = aw
	goto W
ad:
	av = -1
	if H <= 0 {
		Y = av
		goto c
	}
	aw = av
	goto ae
af:
	U = H - 1
	goto ag
X:
	m.StepsLeft = b - 1
	bG = Fn5797(m, V, T, I)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ac
	}
	X = bG
	goto Y
Z:
	if h == 0 {
		Y = X
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(bK)
	goto aa
ab:
	m.G0 = c + 32
	az = Y
	goto d
B:
	aA = k
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8010277
	L = d + 16
	goto F
G:
	m.StepsLeft = b - 1
	bZ = Fn371(m, L, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		p = L
		q = j
		r = K
		s = l
		t = 3
		goto a
	}
	N = bZ
	goto H
I:
	ab = 0
	b2 = m.G1
	if b2 == 2 {
		goto ah
	}
	ad = j
	e = N
	aB = ab
ai:
	ca = m.G1
	if ca == 2 {
		goto aj
	}
	ae = ab
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	aC = ab
	O = aB
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(ae == aD) != 0 {
		goto ap
	}
	ag = e
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
as:
	P = ag
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
	aF = P
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		p = N
		q = j
		r = K
		s = l
		t = 4
		goto a
	}
	ai = aI
	goto J
ah:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = b7
	e = b8
	aB = b9
	goto ai
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aH
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aI = 0
	goto e
aj:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto ak
al:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = e
	aC = base.B2i32(e == 0)
	O = af
	goto am
an:
	if aC != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		P = e
		goto at
	}
g:
	goto ao
ap:
	m.StepsLeft = b - 1
	cm = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aG = e
		aH = 0
		goto f
	}
	ag = cm
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	goto as
au:
	m.StepsLeft = b - 1
	cq = Fn5987(m, ad, P)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cr = m.G1
	if cr == aE {
		aG = P
		aH = aE
		goto f
	}
	aF = cq
	goto av
aw:
	m.G0 = O + 16
	aI = aF
	goto e
K:
	m.G0 = d + 48
	m.StepsLeft = b
	return ai
M:
	aM = 1
	m.StepsLeft = b - 1
	Fn6954(m, aj, 0, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aM {
		p = aj
		q = aJ
		r = aK
		s = aL
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn393(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, b, e, v int32
	var H, I, h, am, an, ao, ap, aq, ar, as, l, at, au, J, w, d int32
	var av, aw, K, L, N, x, O, ax, ay, n, i, az, P, Q, aA, aB int32
	var o, aC, aD, R, S, aE, aF, T, p, j, aG, U, q, r, aH, y int32
	var aI, aJ, s, aK, V, W, z, aL, X, aM, aN, A, aO, t, u, Y int32
	var aP, Z, aa, aQ, B, C, D, E, F, aR, aS, aT, aU, aV, aW, g int32
	var aX, aY, aZ int32
	var a0, G float64
	k = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	b = l0
	e = l1
	G = l2
	v = l3
	H = k
	I = k
	h = k
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	l = k
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	w = H
	d = I
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	n = w
	i = h
l:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(l == P) != 0 {
		goto m
	}
	o = n
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	R = o
	S = i
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	T = R
r:
	p = T
	j = S
a:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	q = b
	r = p
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	s = q
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	z = e
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	A = s
z:
	aO = m.G1
	if aO == 0 {
		aa = A
		goto A
	}
	t = A
	u = z
b:
	Y = 1
	aP = m.G1
	if aP != 0 {
		goto B
	}
	Z = u<<(uint(Y)%32) | Y
C:
	aa = Z
A:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+28))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ag
	e = al
	G = a0
	v = ah
	H = ai
	I = aj
	h = ak
	goto f
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = F
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 32
	m.StepsLeft = c
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	l = as
	goto h
i:
	au = m.G0
	J = au - 48
	m.G0 = J
	w = base.B2i32(b == 0)
	d = J
	goto j
k:
	if w != 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aw & 31
F:
	x = N - 10
	switch x {
	case 0:
		p = x
		j = h
		goto a
	default:
	case 5:
		goto G
	case 11:
		R = x
		S = h
		goto p
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	n = ay
	i = d + 32
	goto l
G:
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ax = base.B2i32(O == 1)
	if O == 1 {
		t = b
		u = e
		goto b
	}
	p = ax
	j = h
	goto a
d:
	K = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(K)%32)&43 != 0 {
		goto I
	}
	L = 0
J:
	if L != 0 {
		goto H
	}
	N = b&1 | 20
	goto F
I:
	L = base.B2i32(uint32(K) <= 5)
	goto J
m:
	Q = 1
	m.StepsLeft = c - 1
	aA = Fn6978(m, b, n, Q, i)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == Q {
		B = b
		C = e
		D = n
		E = i
		F = 0
		goto c
	}
	o = aA
	goto n
o:
	aD = base.B2i32(o == 0)
	if o == 0 {
		p = aD
		j = i
		goto a
	}
	t = b
	u = e
	goto b
q:
	aF = base.B2i32(uint32(b) < 2)
	if uint32(b) < 2 {
		t = b
		u = e
		goto b
	}
	T = aF
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	if base.F64_lt(G, float64(0)) != 0 {
		goto K
	}
	U = 1168777
L:
	q = U
	r = d + 16
	goto t
K:
	U = 1168801
	goto L
u:
	y = 1
	m.StepsLeft = c - 1
	aI = Fn6978(m, q, 42, y, r)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == y {
		B = q
		C = e
		D = r
		E = j
		F = y
		goto c
	}
	s = aI
	goto v
w:
	V = 1
	W = e<<(uint(V)%32) | V
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	z = W
	goto x
y:
	X = 1
	m.StepsLeft = c - 1
	aM = Fn6978(m, s, 43, X, d)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == X {
		B = s
		C = z
		D = r
		E = j
		F = 2
		goto c
	}
	A = aM
	goto z
B:
	Z = t
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	m.G0 = d + 48
	goto E
}
func Fn450(m *base.Module, l0 int32, l1 int32) int32 {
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
	cv = Fn4447(m, j, 5, 16845851, 3377)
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
	c4 = Fn1919(m, U)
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
		da = *(*int32)(unsafe.Add(a, _consts[8]))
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
	X = Fn1926(m, x)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if c8 != 1 {
		Z = X
		goto h
	}
	m.StepsLeft = b - 1
	c9 = Fn1916(m, X)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		Z = X
		goto h
	}
	goto aJ
aA:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16795006, 0)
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
	dg = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = dg
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 16808549, w)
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
	dW = Fn5976(m, ag, aJ, ah)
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
	Fn5962(m, ai, ag)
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
	ey = Fn4447(m, k, 5, 16845851, 3377)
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
	eD = Fn5968(m, al, J)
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
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
	eG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eG != 0 {
		aQ = bL
		goto bo
	}
	an = bL
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16852035, 0)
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
	Fn2345(m, aQ, 16821241, 0)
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
	Fn510(m, F, ar, 0, bN)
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
	e3 = Fn511(m, c)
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
func Fn461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, n, T, U, x int32
	var V, aK, aL, aM, aN, aO, aP, aQ, y, aR, aS, z, o, p, c, aT int32
	var W, X, Y, aU, aV, A, aW, aX, Z, B, e, C, aY, aa, h, D int32
	var q, aZ, ab, r, ac, E, ad, ae, a0, af, F, G, s, H, ag, I int32
	var J, t, a1, i, u, K, ah, L, N, ai, aj, a2, O, a3, a4, a5 int32
	var a6, a7, P, a8, a9, ba, j, ak, al, bb, bc, bd, be, bf, bg, bh int32
	var am, bi, an, bj, v, w, bk, ao, Q, bl, bm, d, bn, R, ap, bo int32
	var aq, ar, bp, bq, br, bs, bt, bu, S, bv, bw, bx, as, at, by, au int32
	var k, bz, av, aw, ax, ay, az, bA, bB, bC, bD, bE, bF, l, bG, bH int32
	var bI int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	n = l0
	T = f
	U = f
	x = f
	V = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	y = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	o = T
	p = U
	c = V
j:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(y == W) != 0 {
		goto k
	}
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	B = n
	e = p
	C = x
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	L = B
	N = o
	ai = e
	aj = C
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
	au = N
r:
	k = au
a:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = aF
	T = aG
	U = aJ
	x = aH
	V = aI
	goto f
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = az
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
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
	y = aQ
	goto h
i:
	aS = m.G0
	z = aS - 16
	m.G0 = z
	o = 1
	p = z + 8
	c = z
	goto j
k:
	X = 0
	Y = 1
	m.StepsLeft = b - 1
	Fn514(m, p, n, X, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == Y {
		av = n
		aw = o
		ax = p
		ay = x
		az = X
		goto c
	}
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+12)))
	Z = aX + 3
	B = Z
	e = A
	C = base.B2i32(6 < uint32(Z&65535))
	goto n
o:
	if base.B2i32(C == 0)&(int32(base.Ui32(int32(93))>>(uint(B)%32))&1) != 0 {
		k = o
		goto a
	}
	aa = 1
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < h {
		goto t
	}
	if h == 0 {
		k = aa
		goto a
	}
	r = h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac == 0 {
		goto v
	}
	E = ac
	ad = 9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad - 1
	a0 = base.I32_div_u_s(E, int32(10))
	if 9 < uint32(E) {
		E = a0
		ad = ae
		goto w
	}
	af = ae
x:
	F = *(*int32)(unsafe.Add(a, uint32(e+12+r<<2)))
	G = base.I32_rem_u_s(F, int32(10))
	s = 0
	if F == s {
		i = s
		u = G
		goto b
	}
	if G != 0 {
		i = s
		u = G
		goto b
	}
	H = F
	ag = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ag - 1
	J = 10
	t = base.I32_div_u_s(H, J)
	a1 = base.I32_rem_u_s(t, J)
	if uint32(H) < uint32(J) {
		i = I
		u = t
		goto b
	}
	if a1 == 0 {
		H = t
		ag = I
		goto y
	}
	i = I
	u = t
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	K = i + (r*9 - af)
	if 0 <= K+1073741824 {
		goto z
	}
	L = K
	N = i
	ai = u
	aj = r
	goto p
t:
	D = e + h<<2 + 12
	q = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aZ != 0 {
		r = q
		goto u
	}
	ab = 1
	if ab < q {
		D = D - 4
		q = q - ab
		goto A
	}
	k = aa
	goto a
v:
	af = 9
	goto x
z:
	ah = 1
	k = K<<(uint(ah)%32) | ah
	goto a
q:
	O = 0
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	j = L
	ak = O
	al = O
C:
	bb = m.G1
	if bb == 2 {
		goto D
	}
	am = O
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	v = ak
	w = al
G:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(am == ao) != 0 {
		goto H
	}
	d = v
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	by = m.G1
	if by == at {
		av = L
		aw = N
		ax = ai
		ay = aj
		az = at
		goto c
	}
	au = as
	goto r
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j = a8
	ak = a9
	al = ba
	goto C
K:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = w
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	as = 0
	goto d
D:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	am = bh
	goto E
F:
	an = j >> 31
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	v = bj
	w = an ^ j - an
	goto G
H:
	Q = 1
	m.StepsLeft = b - 1
	bl = Fn1604(m, v, Q, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == Q {
		goto K
	}
	d = bl
	goto I
J:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&16384 != 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = w
	aq = R
	ar = 1
M:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ar
	if j < 0 {
		goto N
	}
O:
	as = d
	goto d
L:
	ap = R&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	ar = w
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq & -8193
	goto O
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn539(m, b, g, q, p)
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
	aA = Fn540(m, b, 0)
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
func Fn585(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, g, ae, af, ag, ah, b, v, w, x, ai int32
	var aj, ak, al, am, an, ao, n, ap, y, z, A, aq, o, d, ar, h int32
	var as, at, B, au, e, p, av, C, aw, D, ax, ay, i, az, q, aA int32
	var aB, E, aC, F, G, H, aD, I, J, K, j, L, aE, aF, N, O int32
	var r, aG, aH, aI, P, k, Q, R, aJ, aK, S, aL, s, aM, aN, T int32
	var t, aO, U, V, aP, aQ, u, aR, aS, W, X, Y, aT, aU, aV, aW int32
	var aX, aY, l, aZ, a0, a1 int32
	f = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	b = l0
	v = f
	w = f
	x = f
h:
	ai = m.G1
	if ai == 2 {
		goto i
	}
	n = f
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	o = v
	d = w
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	e = o
	p = x
n:
	av = m.G1
	if e != 0 {
		goto o
	}
	C = 1
p:
	if C == 0 {
		q = e
		goto b
	}
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(n == D) != 0 {
		goto q
	}
	i = e
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	q = i
b:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	J = q
	K = p
u:
	j = J
	L = K
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	N = j
x:
	O = N
	r = L
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = P
	Q = base.B2i32(uint32(P+5) < uint32(aI))
A:
	if Q != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
	t = k
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
a:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ae
	v = ah
	w = af
	x = ag
	goto h
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = c
	return 0
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	z = 0
	if z < y {
		goto H
	}
	A = z
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	o = base.B2i32(aq == 0)
	d = A
	goto l
H:
	A = y
	goto I
m:
	if o != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d < h {
		goto d
	}
	as = base.B2i32(h != d)
	if h != d {
		j = h
		L = as
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if at != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = base.B2i32(uint32(au+5) < uint32(B))
	p = B
	goto n
o:
	C = av
	goto p
q:
	m.StepsLeft = c - 1
	ax = Fn1221(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		W = e
		X = p
		Y = 0
		goto c
	}
	i = ax
	goto r
s:
	if i != 0 {
		q = i
		goto b
	}
	m.StepsLeft = c
	return 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch aB - 1 {
	case 0:
		F = 13
		goto e
	case 1:
		goto f
	case 2:
		goto J
	default:
	}
K:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	aD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	J = H
	K = I
	goto u
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	goto K
f:
	F = 10
	goto e
J:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 1
	aC = 13
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aC)
	goto f
w:
	aF = base.B2i32(d <= j)
	if d <= j {
		goto a
	}
	N = aF
	goto x
z:
	k = O
	Q = r
	goto A
B:
	R = aG
	goto C
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	s = k
M:
	aM = m.G1
	if aM != 0 {
		goto N
	}
	if s == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = aN
P:
	t = T
	goto E
L:
	m.StepsLeft = c - 1
	aK = Fn1221(m, b)
	a = m.M
	c = m.StepsLeft
	S = 1
	aL = m.G1
	if aL == S {
		W = k
		X = r
		Y = S
		goto c
	}
	s = aK
	goto M
N:
	T = s
	goto P
O:
	m.StepsLeft = c
	return 0
F:
	U = 1
	V = t + U
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	aP = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u = aQ + U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	aR = base.B2i32(u < d)
	if u < d {
		O = aR
		r = V
		goto y
	}
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 4294967297
	m.StepsLeft = c
	return 1
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, d, K, L, N, O, P, Q, R, c, g int32
	var h, q, r, s, t, S, T, U, V, W, X, Y, u, Z, v, n int32
	var w, x, o, y, aa, z, ab, p, j, i, k, A, ac, B, ad, C int32
	var ae, af, D, l, ag, E, ah, ai, aj, ak, al, am, e, an, ao, ap int32
	f = 0
	F = m.G1
	if F == 2 {
		goto a
	}
	c = l1
	g = l2
	h = l3
	q = f
	r = f
	s = f
	t = f
b:
	S = m.G1
	if S == 2 {
		goto c
	}
	u = f
d:
	Z = m.G1
	if Z != 0 {
		goto e
	}
	if uint32(c) <= uint32(l0) {
		goto f
	}
	if uint32(g) <= uint32(c) {
		goto g
	}
	v = -1
	n = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1
	x = v + w
	o = n - w
	y = c + n
	if uint32(y) <= uint32(l0) {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((aa+95)&255) < 94 {
		v = x
		n = o
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = x
	j = z
	i = c + o + 1
	k = o
	A = base.B2i32(z != ab)
j:
	ac = m.G1
	if A|ac == 0 {
		goto k
	}
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(u == C) != 0 {
		goto l
	}
	D = j
m:
	l = D
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 28
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = K
	g = L
	h = N
	q = R
	r = O
	s = P
	t = Q
	goto b
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 28
	m.StepsLeft = b
	return 0
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	u = Y
	goto d
e:
	p = q
	j = r
	i = s
	k = t
	A = l0
	goto j
f:
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b
	return c
k:
	if uint32(i) < uint32(g) {
		goto q
	}
	B = 0
r:
	l = B
	goto n
q:
	B = j
	goto r
l:
	m.StepsLeft = b - 1
	ae = Fn5456(m, i, g, h)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto p
	}
	D = ae
	goto m
o:
	if uint32(k+(c+l)+1) <= uint32(c) {
		goto s
	}
	E = i
t:
	m.StepsLeft = b
	return E
s:
	E = k + (c + (l + (p-l)&-2)) + 1
	goto t
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	y = bs
	goto O
P:
	K = 1
	m.StepsLeft = b - 1
	bu = Fn1604(m, y, K, K)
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
	bK = Fn6978(m, n, j, L, e)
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
	b7 = Fn4447(m, h, 5, 16845851, 3377)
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
	cG = Fn1919(m, F)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	if cJ <= aK {
		W = 0
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[14])))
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
	cX = Fn5463(m, X, f, Y, G)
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
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = 16856317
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
	ab = 16850792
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
	A = 16807773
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
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = co
	goto ay
az:
	m.StepsLeft = b - 1
	cq = Fn5906(m, ap, A, ao, 2)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = c2
	goto aM
aN:
	m.StepsLeft = b - 1
	c4 = Fn5881(m, aw, G, au, av)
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
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = dG
	goto a0
a1:
	m.StepsLeft = b - 1
	dI = Fn5881(m, aC, Q, aA, aB)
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
	dW = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = dW
	goto F
G:
	bH = 3
	m.StepsLeft = b - 1
	dY = Fn6978(m, al, aE, bH, h)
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
func Fn987(m *base.Module, l0 int32, l1 int32) int32 {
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
					b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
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
				ak = 17275952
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
			b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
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
		aG = 17275952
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
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bg, bh, bi, bj, bk, B, bl, bm, bn, bo, c, C, Y, j, bp int32
	var bq, br, bs, bt, bu, bv, i, bw, av, bx, by, d, bz, k, bA, Z int32
	var aa, v, D, bB, aw, bC, ax, bD, bE, E, bF, bG, bH, bI, bJ, F int32
	var bK, bL, bM, bN, g, l, w, ay, bO, bP, bQ, bR, bS, bT, bU, ab int32
	var bV, n, bW, bX, az, aA, aB, G, H, bY, ac, aC, bZ, aD, b0, b1 int32
	var b2, aE, b3, aF, I, J, b4, b5, ad, b6, aG, b7, b8, aH, aI, aJ int32
	var aK, b9, ca, cb, cc, cd, ce, K, cf, cg, ch, aL, ci, e, cj, aM int32
	var ae, ck, L, cl, cm, cn, co, cp, N, cq, cr, cs, ct, h, o, x int32
	var aN, cu, cv, cw, cx, cy, cz, cA, af, cB, p, cC, cD, aO, aP, aQ int32
	var O, P, cE, ag, aR, cF, aS, cG, cH, cI, aT, cJ, aU, Q, R, cK int32
	var cL, ah, cM, aV, cN, cO, aW, aX, aY, aZ, cP, cQ, cR, cS, cT, cU int32
	var S, cV, cW, cX, a0, cY, f, cZ, a1, a2, c0, ai, c1, a3, aj, ak int32
	var a4, c2, y, c3, c4, T, c5, al, c6, am, a5, an, a6, c7, U, c8 int32
	var ao, c9, da, a7, ap, db, aq, a8, ar, a9, dc, V, dd, as, de, df int32
	var ba, dg, at, dh, di, bb, bc, bd, dj, z, A, dk, dl, dm, be, bf int32
	var dn, do, au, dp, dq, dr, q, r, s, t, u, ds, dt, du, dv, dw int32
	var dx, W, dy, dz, dA int32
	X = 0
	bg = m.G1
	if bg == 2 {
		goto n
	}
	c = l0
	C = l1
	Y = X
	j = X
o:
	bp = m.G1
	if bp == 2 {
		goto p
	}
	i = X
q:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(i == av) != 0 {
		goto r
	}
	d = C
s:
	bz = m.G1
	if bz != 0 {
		goto t
	}
	k = base.B2i32(c == d)
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	v = k
	D = j
w:
	bB = m.G1
	if v != 0 {
		goto x
	}
	aw = 1
y:
	if aw != 0 {
		goto z
	}
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	e = v
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	ae = D
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	f = ae
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	bb = f
I:
	bc = e
	bd = bb
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	z = bc
	A = bd
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	dm = m.G1
	if dm == 0 {
		goto N
	}
	be = z
	bf = A
O:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	au = c
Q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = bl
	C = bo
	Y = bm
	j = bn
	goto o
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = u
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = t
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	m.StepsLeft = b
	return 0
p:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	i = bv
	goto q
r:
	m.StepsLeft = b - 1
	bx = Fn4445(m, C, 12, 16897952, 16825409)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		q = c
		r = C
		s = Y
		t = j
		u = 0
		goto a
	}
	d = bx
	goto s
t:
	k = Y
	goto u
v:
	if k != 0 {
		bc = k
		bd = j
		goto J
	}
	if c == 0 {
		z = k
		A = j
		goto c
	}
	if c&3 != 0 {
		z = k
		A = j
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = Z & 2048
	if aa != 0 {
		z = Z
		A = aa
		goto c
	}
	v = base.B2i32(Z&16415 != 16389)
	D = aa
	goto w
x:
	aw = bB
	goto y
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 1) != 0 {
		goto U
	}
V:
	goto A
U:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bD = m.G1
	if bD == ax {
		q = c
		r = d
		s = v
		t = D
		u = ax
		goto a
	}
	goto V
B:
	E = 0
	bF = m.G1
	if bF == 2 {
		goto W
	}
	g = d
	l = 17279996
	w = E
	ay = E
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	ab = E
Z:
	bV = m.G1
	if bV != 0 {
		goto aa
	}
	n = base.B2i32(g == 0)
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	aB = E
	G = w
	H = n
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
af:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(ab == aD) != 0 {
		goto ag
	}
ah:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	I = G
	J = H
d:
	b4 = m.G1
	if b4 == 0 {
		goto al
	}
	ad = l
am:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ab == 1) != 0 {
		goto an
	}
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		q = c
		r = d
		s = v
		t = D
		u = 2
		goto a
	}
	e = aL
	goto C
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g = bK
	l = bL
	w = bN
	ay = bM
	goto X
h:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aK
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aI
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aL = 0
	goto g
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ab = bU
	goto Z
aa:
	n = ay
	goto ab
ac:
	if n != 0 {
		I = w
		J = n
		goto d
	}
	if g&3 != 0 {
		I = w
		J = n
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if bX&31 != 12 {
		I = w
		J = n
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aA = az & -2
	aB = aA
	G = az
	H = aA
	goto ad
ae:
	ac = aB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == ac {
		goto aj
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aC != 0 {
		ac = aC
		goto aq
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2371(m, H, l)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aH = l
		aI = G
		aJ = H
		aK = 0
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aE = g + 20
	if G&1 != 0 {
		goto ar
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b3
as:
	aL = aF
	goto g
ar:
	aF = aE
	goto as
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = b5
	goto am
an:
	m.StepsLeft = b - 1
	Fn2372(m, g, ad)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b7 = m.G1
	if b7 == aG {
		aH = ad
		aI = I
		aJ = J
		aK = aG
		goto h
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aM = base.B2i32(e == 0)
	if e == 0 {
		be = e
		bf = aM
		goto O
	}
	ae = aM
	goto E
F:
	L = 0
	cl = m.G1
	if cl == 2 {
		goto at
	}
	h = c
	o = 17279996
	x = L
	aN = L
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	af = L
aw:
	cB = m.G1
	if cB != 0 {
		goto ax
	}
	p = base.B2i32(h == 0)
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
	aQ = L
	O = x
	P = p
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
aC:
	cF = m.G1
	aS = 0
	if base.B2i32(cF == aS)|base.B2i32(af == aS) != 0 {
		goto aD
	}
aE:
	cH = m.G1
	if cH == 0 {
		goto aF
	}
aG:
	cI = m.G1
	if cI == 0 {
		goto aH
	}
	Q = O
	R = P
e:
	cK = m.G1
	if cK == 0 {
		goto aI
	}
	ah = o
aJ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(af == 1) != 0 {
		goto aK
	}
aL:
	cO = m.G1
	if cO == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cY = m.G1
	if cY == 1 {
		q = c
		r = d
		s = e
		t = ae
		u = 3
		goto a
	}
	f = a0
	goto G
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = cq
	o = cr
	x = ct
	aN = cs
	goto au
j:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aZ
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aX
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	a0 = 0
	goto i
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	af = cA
	goto aw
ax:
	p = aN
	goto ay
az:
	if p != 0 {
		Q = x
		R = p
		goto e
	}
	if h&3 != 0 {
		Q = x
		R = p
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD&31 != 12 {
		Q = x
		R = p
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aP = aO & -2
	aQ = aP
	O = aO
	P = aP
	goto aA
aB:
	ag = aQ
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == ag {
		goto aG
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aR != 0 {
		ag = aR
		goto aN
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2371(m, P, o)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aW = o
		aX = O
		aY = P
		aZ = 0
		goto j
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aT = h + 20
	if O&1 != 0 {
		goto aO
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cJ
aP:
	a0 = aU
	goto i
aO:
	aU = aT
	goto aP
aI:
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = cL
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2372(m, h, ah)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cN = m.G1
	if cN == aV {
		aW = ah
		aX = Q
		aY = R
		aZ = aV
		goto j
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if f == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a1 - a2
	if a1 != a2 {
		goto k
	}
	c0 = m.G0
	ai = c0 - 16
	m.G0 = ai
	if f == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	if c1 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn8210(m, f)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ai + 16
k:
	al = 0
	c6 = m.G0
	am = c6 - 16
	m.G0 = am
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a5 == al {
		goto aR
	}
	U = a5
aS:
	if U != 0 {
		goto aT
	}
aU:
	ao = U
l:
	m.StepsLeft = b - 1
	c9 = Fn2800(m, ao)
	a = m.M
	b = m.StepsLeft
	a7 = c9
aV:
	m.StepsLeft = b - 1
	Fn2895(m, a7, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + 16
	ap = 0
	db = m.G0
	aq = db - 16
	m.G0 = aq
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a8 == ap {
		goto aW
	}
	V = a8
aX:
	if V != 0 {
		goto aY
	}
aZ:
	as = V
m:
	m.StepsLeft = b - 1
	de = Fn2800(m, as)
	a = m.M
	b = m.StepsLeft
	ba = de
a0:
	m.StepsLeft = b - 1
	Fn2895(m, ba, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + 16
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	at = dg & -196609
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at | dh&196608
	di = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = di + 1
	bb = at
	goto I
aQ:
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a3 == 0 {
		goto a1
	}
	y = a3
a2:
	if y == 0 {
		T = y
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c3 != 0 {
		T = y
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn2890(m, c4, f)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	c5 = Fn2800(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, c5, f)
	a = m.M
	b = m.StepsLeft
	goto f
a1:
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	ak = 0
	if aj == ak {
		T = ak
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a4 == 0 {
		T = ak
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	y = c2
	goto a2
a3:
	da = *(*int32)(unsafe.Add(a, uint32(U+328)))
	a7 = da
	goto aV
aR:
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	if an == 0 {
		ao = al
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if a6 == 0 {
		ao = al
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	U = c7
	goto aS
aT:
	c8 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c8 == 0 {
		goto a3
	}
	goto aU
a4:
	df = *(*int32)(unsafe.Add(a, uint32(V+328)))
	ba = df
	goto a0
aW:
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	if ar == 0 {
		as = ap
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if a9 == 0 {
		as = ap
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	V = dc
	goto aX
aY:
	dd = *(*int32)(unsafe.Add(a, _consts[19]))
	if dd == 0 {
		goto a4
	}
	goto aZ
K:
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		q = c
		r = d
		s = z
		t = A
		u = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	do = *(*int32)(unsafe.Add(a, _consts[21]))
	au = do
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		q = au
		r = d
		s = be
		t = bf
		u = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1017(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, e)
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
	Fn2455(m, e)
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
	b2 = Fn4447(m, g, 5, 16845851, 3377)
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
	Fn5918(m, c)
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
	r = 17279996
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
	Fn2371(m, F, r)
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
	Fn2372(m, f, Z)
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
	Fn2819(m, c, i)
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
	Fn2455(m, c)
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
	dc = *(*int32)(unsafe.Add(a, _consts[21]))
	aa = dc
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 16834645, 0)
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
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5963(m, d, o)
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
	Fn5915(m, d, v)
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
	Fn5963(m, d, f)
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
	Fn5915(m, d, i)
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
func Fn1103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, C, d, Z int32
	var aa, w, e, bx, by, bz, bA, bB, bC, bD, g, bE, aw, D, bF, bG int32
	var bH, bI, bJ, E, bK, bL, bM, bN, f, k, x, ax, bO, bP, bQ, bR int32
	var bS, bT, bU, ab, bV, l, bW, bX, ay, az, aA, F, G, bY, ac, aB int32
	var bZ, aC, b0, b1, b2, aD, b3, aE, H, I, b4, b5, ad, b6, aF, b7 int32
	var b8, aG, aH, aI, aJ, b9, ca, cb, cc, cd, ce, J, cf, cg, ch, aK int32
	var ci, c, cj, aL, y, K, ck, L, cl, cm, cn, aM, co, aN, cp, cq int32
	var aO, h, z, cr, cs, aP, aQ, A, i, aR, aS, ct, N, cu, cv, cw int32
	var cx, cy, O, cz, cA, cB, cC, P, ae, aT, aU, cD, cE, cF, cG, cH int32
	var cI, cJ, aV, cK, cL, cM, af, ag, cN, aW, cO, cP, aX, cQ, cR, cS int32
	var cT, cU, cV, cW, Q, cX, cY, cZ, aY, c0, ah, c1, R, c2, ai, c3 int32
	var aZ, a0, a1, c4, c5, a2, S, aj, T, ak, c6, al, c7, c8, c9, da int32
	var db, U, dc, dd, de, df, V, am, a3, a4, dg, dh, di, dj, dk, dl int32
	var dm, a5, dn, do, dp, an, ao, dq, a6, dr, ds, a7, dt, du, dv, dw int32
	var dx, dy, dz, W, dA, dB, dC, a8, dD, a9, ap, B, aq, ar, dE, dF int32
	var X, dG, dH, dI, dJ, dK, dL, ba, dM, dN, as, Y, dO, dP, dQ, dR int32
	var dS, dT, dU, at, dV, bb, dW, dX, au, dY, dZ, bc, d0, bd, be, d1 int32
	var d2, d3, d4, d5, d6, bf, d7, d8, d9, ea, eb, bg, bh, bi, bj, bk int32
	var bl, ec, ed, av, ee, ef, eg, n, o, p, q, r, s, t, eh, ei int32
	var ej, ek, el, em, u, en, eo, ep int32
	_ = dZ
	v = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	C = l0
	d = l1
	Z = v
	aa = v
	w = v
	e = v
j:
	bx = m.G1
	if bx == 2 {
		goto k
	}
	g = v
l:
	bE = m.G1
	aw = 0
	if base.B2i32(bE == aw)|base.B2i32(g == aw) != 0 {
		goto m
	}
	c = C
n:
	cj = m.G1
	if cj == 0 {
		goto o
	}
	y = Z
	K = aa
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	L = K
r:
	cl = m.G1
	if cl|L == 0 {
		goto s
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	aN = d
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aO = y
w:
	h = aN
	z = aO
x:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aP
	i = aQ
	aR = base.B2i32(aQ < aP)
z:
	if aR != 0 {
		goto A
	}
	aS = 1
B:
	if aS != 0 {
		goto C
	}
	R = z
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	S = h
	aj = R
	T = A
	ak = e
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a9 = aj
H:
	ap = S
	B = a9
	aq = T
	ar = ak
I:
	dE = m.G1
	if dE == 0 {
		goto J
	}
	X = c
K:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	bg = X
	bh = ap
	bi = B
	bj = aq
	bk = i
	bl = ar
O:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	av = bg
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = br
	d = bw
	Z = bs
	aa = bt
	w = bu
	e = bv
	goto j
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = t
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return 0
k:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	g = bD
	goto l
m:
	D = 0
	bF = m.G1
	if bF == 2 {
		goto U
	}
	f = C
	k = 17280060
	x = D
	ax = D
V:
	bO = m.G1
	if bO == 2 {
		goto W
	}
	ab = D
X:
	bV = m.G1
	if bV != 0 {
		goto Y
	}
	l = base.B2i32(f == 0)
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	aA = D
	F = x
	G = l
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
ad:
	bZ = m.G1
	aC = 0
	if base.B2i32(bZ == aC)|base.B2i32(ab == aC) != 0 {
		goto ae
	}
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	H = F
	I = G
b:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	ad = k
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ab == 1) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		n = C
		o = d
		p = Z
		q = aa
		r = w
		s = e
		t = 0
		goto a
	}
	c = aK
	goto n
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f = bK
	k = bL
	x = bN
	ax = bM
	goto V
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aJ
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aK = 0
	goto c
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ab = bU
	goto X
Y:
	l = ax
	goto Z
aa:
	if l != 0 {
		H = x
		I = l
		goto b
	}
	if f&3 != 0 {
		H = x
		I = l
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if bX&31 != 12 {
		H = x
		I = l
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = ay & -2
	aA = az
	F = ay
	G = az
	goto ab
ac:
	ac = aA
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ac {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aB != 0 {
		ac = aB
		goto ao
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2371(m, G, k)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aG = k
		aH = F
		aI = G
		aJ = 0
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aD = f + 20
	if F&1 != 0 {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = b3
aq:
	aK = aE
	goto c
ap:
	aE = aD
	goto aq
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2372(m, f, ad)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aG = ad
		aH = H
		aI = I
		aJ = aF
		goto d
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = aL
	K = base.B2i32(aL == 2)
	goto p
q:
	if K != 0 {
		bg = c
		bh = d
		bi = y
		bj = K
		bk = w
		bl = e
		goto O
	}
	L = base.B2i32(d&1 == 0)
	goto r
s:
	h = d >> 1
	z = y
	goto x
t:
	m.StepsLeft = b - 1
	cn = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		n = c
		o = d
		p = y
		q = L
		r = w
		s = e
		t = aM
		goto a
	}
	aN = cn
	goto u
v:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = cq
	goto w
y:
	A = L
	i = w
	aR = e
	goto z
A:
	aS = cr
	goto B
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 2) != 0 {
		goto ar
	}
	ah = z
as:
	c1 = m.G1
	if c1 == 0 {
		ap = h
		B = ah
		aq = A
		ar = e
		goto I
	}
	R = ah
	goto D
ar:
	N = 0
	cu = m.G1
	if cu == 2 {
		goto at
	}
	P = 16976656
	ae = N
	aT = N
	aU = N
au:
	cD = m.G1
	if cD == 2 {
		goto av
	}
	aV = N
aw:
	cK = m.G1
	if cK == 0 {
		goto ax
	}
	af = aT
	ag = aU
ay:
	cN = m.G1
	aW = 0
	if base.B2i32(cN == aW)|base.B2i32(aV == aW) != 0 {
		goto az
	}
	aX = P
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c0 = m.G1
	if c0 == 1 {
		n = c
		o = h
		p = z
		q = A
		r = i
		s = e
		t = 2
		goto a
	}
	ah = aY
	goto as
at:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cz
	ae = cA
	aT = cC
	aU = cB
	goto au
aC:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	aY = 0
	goto e
av:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aV = cJ
	goto aw
ax:
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	af = cM
	ag = cL
	goto ay
az:
	m.StepsLeft = b - 1
	cO = Fn5881(m, af, P, ae, ag)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aC
	}
	aX = cO
	goto aA
aB:
	aY = aX
	goto e
E:
	ai = A - i
	c3 = base.B2i32(h < ai)
	if h < ai {
		goto aD
	}
	aZ = ai
aE:
	a0 = R + 16
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	c4 = base.B2i32(a1&32 == 0)
	if a1&32 == 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = c5
aG:
	S = a2 + i
	aj = c4
	T = aZ
	ak = c3
	goto F
aD:
	aZ = h
	goto aE
aF:
	a2 = a0
	goto aG
G:
	al = 0
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	V = S
	am = T
	a3 = al
	a4 = al
aI:
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	a5 = al
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	an = a3
	ao = a4
aM:
	dq = m.G1
	a6 = 0
	if base.B2i32(dq == a6)|base.B2i32(a5 == a6) != 0 {
		goto aN
	}
	a7 = V
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		n = c
		o = S
		p = aj
		q = T
		r = i
		s = ak
		t = 3
		goto a
	}
	a9 = a8
	goto H
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	dd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(U)+8))
	df = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dc
	am = dd
	a3 = df
	a4 = de
	goto aI
aQ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = an
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	a8 = 0
	goto f
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a5 = dm
	goto aK
aL:
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	an = dp
	ao = do
	goto aM
aN:
	m.StepsLeft = b - 1
	dr = Fn5881(m, an, V, am, ao)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aQ
	}
	a7 = dr
	goto aO
aP:
	a8 = a7
	goto f
J:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dF
	goto K
L:
	dH = m.G1
	if dH == 2 {
		goto aR
	}
	as = B
	Y = X
aS:
	dO = m.G1
	if dO == 2 {
		goto aT
	}
	at = 0
aU:
	dV = m.G1
	bb = 0
	if base.B2i32(dV == bb)|base.B2i32(at == bb) != 0 {
		goto aV
	}
	au = Y
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(at == 1) != 0 {
		goto aX
	}
g:
	ea = m.G1
	if ea == 1 {
		n = X
		o = ap
		p = B
		q = aq
		r = i
		s = ar
		t = 4
		goto a
	}
	goto M
aR:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ba)))
	dN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	as = dM
	Y = dN
	goto aS
h:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = be
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = as
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	goto g
aT:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto aU
aV:
	m.StepsLeft = b - 1
	dW = Fn1919(m, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bd = Y
		be = 0
		goto h
	}
	au = dW
	goto aW
aX:
	m.StepsLeft = b - 1
	dZ = Fn1948(m, as, au)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d0 = m.G1
	if d0 == bc {
		bd = au
		be = bc
		goto h
	}
	goto g
N:
	m.StepsLeft = b
	return B
P:
	ed = *(*int32)(unsafe.Add(a, _consts[10]))
	av = ed
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		n = av
		o = bh
		p = bi
		q = bj
		r = bk
		s = bl
		t = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bt, bu, bv, bw, bx, p, by, bz, bA, bB, bC, d, c, ar, q int32
	var as, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, at, r, C, bM, D int32
	var bN, au, av, aw, E, ax, s, F, bO, ay, G, bP, bQ, bR, bS, bT int32
	var h, bU, bV, bW, bX, bY, bZ, i, H, I, az, aA, aB, b0, b1, b2 int32
	var b3, b4, b5, b6, Z, b7, b8, J, aC, aD, b9, ca, cb, K, t, aa int32
	var cc, aE, aF, cd, ce, e, cf, cg, aG, j, ab, L, ac, ch, aH, aI int32
	var aJ, aK, ci, aL, aM, aN, aO, aP, cj, aQ, ck, cl, aR, aS, aT, aU int32
	var aV, cm, cn, co, cp, cq, cr, k, cs, ct, cu, aW, cv, ad, cw, u int32
	var ae, N, cx, aX, O, cy, af, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, cJ, ag, P, Q, R, aY, aZ, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, cS, ai, a0, cT, cU, cV, S, T, aj, cW, a1, a2, cX, cY int32
	var f, cZ, c0, a3, U, V, ak, c1, a4, a5, a6, c2, a7, a8, a9, ba int32
	var c3, bb, c4, c5, bc, bd, be, bf, c6, c7, c8, c9, da, db, n, dc int32
	var dd, de, bg, bh, df, o, dg, bi, bj, bk, W, X, dh, di, dj, al int32
	var dk, am, bl, bm, bn, dl, bo, an, ao, ap, dm, dn, Y, do, dp, dq int32
	var bp, bq, br, bs, dr, ds, aq, dt, du, dv, v, w, x, y, z, dw int32
	var dx, dy, dz, dA, dB, A, dC, dD, dE int32
	B = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	d = l0
	c = l1
	ar = B
	q = B
	as = B
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	g = B
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	r = ar
	C = as
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	D = r
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	s = D
	F = q
r:
	bO = m.G1
	ay = 0
	if base.B2i32(bO == ay)|base.B2i32(g == ay) != 0 {
		goto s
	}
	ad = d
t:
	cw = m.G1
	if cw == 0 {
		am = ad
		bl = c
		bm = s
		bn = F
		goto u
	}
	u = ad
	ae = s
	N = F
d:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	O = ae
w:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	o = u
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	W = O
	X = N
A:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	al = c
C:
	dk = m.G1
	if dk == 0 {
		goto D
	}
E:
	am = o
	bl = al
	bm = W
	bn = X
u:
	dl = m.G1
	if dl == 0 {
		goto F
	}
	bo = am
	an = bl
	ao = bm
	ap = bn
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	Y = bo
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	bp = Y
	bq = an
	br = ao
	bs = ap
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	aq = bp
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = by
	c = bC
	ar = bz
	q = bA
	as = bB
	goto j
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = z
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = C
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	m.StepsLeft = b
	return 0
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto l
m:
	bL = m.G0
	at = bL - 16
	m.G0 = at
	r = base.B2i32(c < 0)
	C = at
	goto n
o:
	if r != 0 {
		bo = d
		an = c
		ao = r
		ap = q
		goto G
	}
	if 536870912 <= uint32(c) {
		bp = d
		bq = c
		br = r
		bs = q
		goto M
	}
	D = base.B2i32(127 < uint32(c))
	goto p
q:
	if D != 0 {
		u = d
		ae = D
		N = q
		goto d
	}
	au = c << 2
	av = 12
	if uint32(av) < uint32(au) {
		goto S
	}
	aw = av
T:
	E = aw + 12
	ax = base.B2i32(base.B2i32(uint32(E) < 513) == 0)
	if base.B2i32(uint32(E) < 513) == 0 {
		u = d
		ae = E
		N = ax
		goto d
	}
	s = E
	F = ax
	goto r
S:
	aw = au
	goto T
s:
	G = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	i = d
	H = 8199
	I = s
	az = G
	aA = G
	aB = G
V:
	b0 = m.G1
	if b0 == 2 {
		goto W
	}
	Z = G
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	K = az
	t = aA
	aa = aB
Z:
	cc = m.G1
	aE = 0
	if base.B2i32(cc == aE)|base.B2i32(Z == aE) != 0 {
		goto aa
	}
	e = I
ab:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if e&3 != 0 {
		ab = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j&31 != 26 {
		ab = j
		goto b
	}
	if j&127002 == 53274 {
		ab = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j & -131078
	aI = j
	aJ = aG
	aK = t
ad:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aL = aI
	aM = aJ
	aN = aK
	aO = base.B2i32(ci&64 == 0)
ae:
	if aO != 0 {
		goto af
	}
	aP = 1
ag:
	if aP != 0 {
		goto ah
	}
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		v = d
		w = c
		x = s
		y = F
		z = 0
		goto a
	}
	ad = aW
	goto t
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bU
	H = bZ
	I = bV
	az = bW
	aA = bX
	aB = bY
	goto V
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aV
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	aW = 0
	goto e
W:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	Z = b6
	goto X
Y:
	b8 = m.G0
	J = b8 - 16
	m.G0 = J
	aC = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aC
	aD = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+aD)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+328)))
	K = J
	t = cb
	aa = J + aD
	goto Z
aa:
	aF = 1
	m.StepsLeft = b - 1
	cd = Fn2812(m, t, i, H, aF, I, aa)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aF {
		aR = i
		aS = H
		aT = I
		aU = t
		aV = 0
		goto f
	}
	e = cd
	goto ab
ac:
	aL = i
	aM = H
	aN = t
	aO = i
	goto ae
b:
	L = int32(uint32(aG-12) >> 2)
	ac = 127
	ch = base.B2i32(uint32(L) < uint32(ac))
	if uint32(L) < uint32(ac) {
		goto ak
	}
	aH = ac
al:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aH<<19 | 1610612736
	aI = ab
	aJ = L
	aK = ch
	goto ad
ak:
	aH = L
	goto al
af:
	aP = cf
	goto ag
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(Z == 1) != 0 {
		goto am
	}
an:
	goto ai
am:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ck = m.G1
	if ck == aQ {
		aR = aL
		aS = aM
		aT = e
		aU = aN
		aV = aQ
		goto f
	}
	goto an
aj:
	m.G0 = K + 16
	aW = e
	goto e
v:
	aX = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aX
	O = aX
	goto w
x:
	af = 0
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	ag = O
	P = u
	Q = 7
	R = 24
	aY = af
	aZ = af
ap:
	cK = m.G1
	if cK == 2 {
		goto aq
	}
	ah = af
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	S = ag
	T = aY
	aj = aZ
at:
	cW = m.G1
	a1 = 0
	if base.B2i32(cW == a1)|base.B2i32(ah == a1) != 0 {
		goto au
	}
	f = S
av:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if f&3 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U&31 != 26 {
		goto c
	}
	if U&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U & -131078
	a5 = U
	a6 = a3
ax:
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	a7 = a5
	a8 = a6
	a9 = base.B2i32(c2&64 == 0)
ay:
	if a9 != 0 {
		goto az
	}
	ba = 1
aA:
	if ba != 0 {
		goto aB
	}
aC:
	c5 = m.G1
	if c5 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = 1
	df = m.G1
	if df == bh {
		v = u
		w = c
		x = O
		y = N
		z = bh
		goto a
	}
	o = bg
	goto y
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = cE
	P = cJ
	Q = cF
	R = cG
	aY = cH
	aZ = cI
	goto ap
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bf
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aj
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	bg = 0
	goto g
aq:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto ar
as:
	cS = m.G0
	ai = cS - 16
	m.G0 = ai
	a0 = 12
	cT = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+a0)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+328)))
	S = cV
	T = ai
	aj = ai + a0
	goto at
au:
	a2 = 1
	m.StepsLeft = b - 1
	cX = Fn2812(m, S, P, Q, a2, R, aj)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a2 {
		bc = S
		bd = Q
		be = R
		bf = 0
		goto h
	}
	f = cX
	goto av
aw:
	a7 = Q
	a8 = R
	a9 = P
	goto ay
c:
	V = int32(uint32(a3-12) >> 2)
	ak = 127
	c1 = base.B2i32(uint32(V) < uint32(ak))
	if uint32(V) < uint32(ak) {
		goto aE
	}
	a4 = ak
aF:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a4<<19 | 1610612736
	a5 = c1
	a6 = V
	goto ax
aE:
	a4 = V
	goto aF
az:
	ba = cZ
	goto aA
aB:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ah == 1) != 0 {
		goto aG
	}
aH:
	goto aC
aG:
	m.StepsLeft = b - 1
	Fn2813(m, f)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c4 = m.G1
	if c4 == bb {
		bc = f
		bd = a7
		be = a8
		bf = bb
		goto h
	}
	goto aH
aD:
	m.G0 = T + 16
	bg = f
	goto g
z:
	bi = o + 20
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = o + 12
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	*(*int32)(unsafe.Add(a, uint32(o+16))) = c
	W = bi
	X = bk
	goto A
B:
	m.StepsLeft = b - 1
	di = Fn2889(m, c, 4)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		v = o
		w = c
		x = W
		y = X
		z = 2
		goto a
	}
	al = di
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = al
	goto E
F:
	m.G0 = C + 16
	m.StepsLeft = b
	return am
H:
	dn = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = dn
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16936124, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		v = Y
		w = an
		x = ao
		y = ap
		z = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = ds
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16847519, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		v = aq
		w = bq
		x = br
		y = bs
		z = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH, aI, aJ, c, f int32
	var d, h, o, O, P, aK, aL, aM, aN, aO, aP, aQ, p, aR, aS, Q int32
	var j, e, aT, R, aU, S, aV, aW, aX, aY, q, y, aZ, a0, a1, T int32
	var r, s, a2, U, V, l, t, n, W, a3, z, k, u, a4, A, B int32
	var a5, X, a6, v, a7, Y, Z, aa, C, ab, ac, ad, ae, af, ag, ah int32
	var ai, a8, aj, ak, al, am, an, a9, ao, ap, D, aq, ar, ba, as, bb int32
	var bc, bd, be, bf, at, bg, bh, E, au, bi, bj, bk, bl, bm, bn, bo int32
	var av, bp, bq, w, br, F, G, bs, aw, bt, bu, bv, bw, bx, by, bz int32
	var bA, ax, bB, bC, bD, bE, bF, H, I, J, K, L, N, bG, bH, bI int32
	var bJ, bK, bL, i, bM, bN, bO int32
	x = 0
	ay = m.G1
	if ay == 2 {
		goto c
	}
	c = l0
	f = l1
	d = l2
	h = l3
	o = l4
	O = x
	P = x
d:
	aK = m.G1
	if aK == 2 {
		goto e
	}
	p = x
f:
	aR = m.G1
	if aR == 0 {
		goto g
	}
	j = O
	e = P
h:
	aT = m.G1
	if j != 0 {
		goto i
	}
	R = 1
j:
	if R != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	r = c
	s = j
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	U = f
p:
	V = r
	l = U
	t = d
	n = h
	W = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	k = V
	u = W
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	B = u
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	v = B
b:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	ab = l
	ac = t
	ad = n
y:
	ae = k
	af = ab
	ag = ac
	ah = ad
	ai = v
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
B:
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
C:
	a9 = m.G1
	if a9 == 0 {
		goto D
	}
	ao = aj
	ap = ak
	D = al
	aq = am
	ar = an
E:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	m.StepsLeft = b
	return
c:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c = aD
	f = aE
	d = aF
	h = aG
	o = aH
	O = aJ
	P = aI
	goto d
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = N
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto f
g:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	j = base.B2i32(d < 33)
	e = Q
	goto h
i:
	R = aT
	goto j
k:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(p == S) != 0 {
		goto I
	}
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	goto l
I:
	m.StepsLeft = b - 1
	Fn2896(m, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		H = c
		I = f
		J = d
		K = h
		L = j
		N = 0
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aX&32 != 0 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = aY
M:
	if 1073741824 <= uint32(d) {
		ao = q
		ap = f
		D = d
		aq = h
		ar = j
		goto E
	}
	y = d << 2
	if y != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	aj = q
	ak = f
	al = y
	am = h
	an = j
	goto C
L:
	q = c + 12
	goto M
N:
	base.MemoryCopy(m, f<<2+q, h, y)
	goto O
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a0&32 != 0 {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	T = a1
Q:
	r = T
	s = base.B2i32(d <= 0)
	goto n
P:
	T = c + 12
	goto Q
o:
	if s != 0 {
		ae = r
		af = f
		ag = d
		ah = h
		ai = s
		goto z
	}
	U = f<<2 + r
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	k = z
	u = base.B2i32(z == 0)
	goto s
t:
	if u != 0 {
		v = u
		goto b
	}
	A = k & 3
	if A != 0 {
		v = A
		goto b
	}
	B = A
	goto u
v:
	m.StepsLeft = b - 1
	Fn2819(m, o, k)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		H = k
		I = l
		J = t
		K = n
		L = B
		N = X
		goto a
	}
	goto w
x:
	Y = 4
	Z = l + Y
	aa = n + Y
	C = t - 1
	if C != 0 {
		V = k
		l = Z
		t = C
		n = aa
		W = v
		goto q
	}
	ab = Z
	ac = C
	ad = aa
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	goto B
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return
F:
	as = 0
	bb = m.G1
	if bb == 2 {
		goto R
	}
	E = 4
	au = as
S:
	bi = m.G1
	if bi == 2 {
		goto T
	}
	av = as
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	F = E
	G = au
W:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(av == aw) != 0 {
		goto X
	}
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 1 {
		H = ao
		I = ap
		J = D
		K = aq
		L = ar
		N = 2
		goto a
	}
	goto G
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	E = bg
	au = bh
	goto S
ab:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = G
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	goto aa
T:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	av = bo
	goto U
V:
	bq = m.G0
	w = bq - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = E
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = D
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	F = br
	G = w
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16929902, G)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1482(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = 16780924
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
	bp = Fn7115(m, u, w, I, I)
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
	bu = Fn6300(m, w)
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
	bt = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[24])))
	J = q
	K = bt
	goto h
W:
	m.StepsLeft = b - 1
	Fn2392(m, u, F, L, d)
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
	bQ = Fn1474(m, y, z)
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
func Fn1524(m *base.Module, l0 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ag
	a1 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	a2 = Fn6941(m, a1)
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
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	ai = Fn6958(m, a5)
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
	a8 = Fn6298(m, w)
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
	L = 949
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
	bt = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	N = bt
	goto ab
ac:
	m.StepsLeft = b - 1
	bv = Fn2194(m, z, I, J, K, L, N)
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
	Fn5918(m, c)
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
	Fn1409(m, c)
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
	bT = *(*int32)(unsafe.Add(a, _consts[25]))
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
	bW = Fn6292(m, 16780628, 7)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = Q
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
	s = 1057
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
	cm = Fn4766(m, s, T, az, -1)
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
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aA
	Z = t + 8
	aa = aA
	goto aB
aC:
	m.StepsLeft = b - 1
	cq = Fn7136(m, 4055, Z, Y, aa)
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
	cE = Fn1476(m, c, E)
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
	Fn2455(m, u)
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
func Fn1923(m *base.Module, l0 int32) int32 {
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
	av = base.B2i32(x&-2 != 17888848)
	if x&-2 != 17888848 {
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
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA&16777215<<4)+uint32(_consts[26])))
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
	az = *(*int32)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[14])))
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
	aD = Fn1918(m, l)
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
	aK = Fn1924(m, b)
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
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	if aN <= A {
		u = A
		v = i
		n = 0
		goto b
	}
	V = A << 4
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	W = V + 18641364
	X = aO
	goto z
A:
	m.G0 = k + 16
	m.StepsLeft = c
	return n
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	C = aR
	goto D
E:
	m.StepsLeft = c - 1
	Fn2345(m, C, 16960365, k)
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
func Fn1948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, c, q, O int32
	var y, d, e, al, am, an, ao, ap, aq, ar, f, as, r, at, F, G int32
	var s, z, au, P, H, av, Q, aw, ax, ay, R, az, h, aA, aB, t int32
	var S, aC, aD, aE, A, aF, I, J, K, aG, L, T, N, U, aH, V int32
	var u, v, w, x, aI, aJ, aK, aL, aM, W, X, Y, Z, aN, B, C int32
	var D, E, aO, aP, aQ, i, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	q = l1
	O = p
	y = p
	d = p
	e = p
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	f = p
h:
	as = m.G1
	if as != 0 {
		goto i
	}
	r = base.B2i32(c == 0)
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	s = r
	z = y
l:
	au = m.G1
	if s != 0 {
		goto m
	}
	P = 1
n:
	H = 0
	av = m.G1
	if base.B2i32(av == H)|base.B2i32(f == H) != 0 {
		goto o
	}
	Q = H
p:
	if Q != 0 {
		goto q
	}
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	h = z
t:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto u
	}
	t = base.B2i32(q == h)
v:
	if t != 0 {
		goto w
	}
	S = 1
x:
	if S != 0 {
		goto y
	}
	W = t
	X = h
	Y = d
	Z = e
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	B = W
	C = X
	D = Y
	E = Z
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 5) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = af
	q = ak
	O = ag
	y = ah
	d = ai
	e = aj
	goto f
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 24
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
	f = ar
	goto h
i:
	r = O
	goto j
k:
	if r != 0 {
		B = r
		C = y
		D = d
		E = e
		goto b
	}
	if c&3 != 0 {
		B = r
		C = y
		D = d
		E = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 2048
	if G != 0 {
		B = F
		C = G
		D = d
		E = e
		goto b
	}
	s = base.B2i32(F&16415 != 16389)
	z = G
	goto l
m:
	P = au
	goto n
o:
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		i = s
		j = z
		k = d
		l = e
		n = 0
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	ay = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	az = m.G1
	if az == R {
		i = s
		j = z
		k = d
		l = e
		n = R
		goto a
	}
	h = ay
	goto t
u:
	t = s
	goto v
w:
	S = aA
	goto x
y:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	A = d
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	u = t
	v = h
	w = A
	x = e
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
J:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	W = u
	X = v
	Y = w
	Z = x
	goto z
E:
	m.StepsLeft = b - 1
	aD = Fn1941(m, q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		i = t
		j = h
		k = d
		l = e
		n = 2
		goto a
	}
	A = aD
	goto F
G:
	I = *(*int32)(unsafe.Add(a, uint32(A+12)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&3145728 != 1048576 {
		L = I
		goto d
	}
	if I != 1 {
		L = I
		goto d
	}
	K = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+71))))
	if aG&K != 0 {
		L = K
		goto d
	}
	N = K
	U = J
N:
	aH = *(*int32)(unsafe.Add(a, uint32(h&16777215<<4)+uint32(_consts[14])))
	V = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	u = N
	v = V
	w = base.B2i32(V == N)
	x = U
	goto H
d:
	T = J & -3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	N = L
	U = T
	goto N
I:
	if w != 0 {
		goto c
	}
	if x&31 != 5 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5966(m, c, v, u)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 3
		goto a
	}
	goto c
L:
	m.StepsLeft = b - 1
	Fn1947(m, c, q)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 4
		goto a
	}
	goto M
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = B
		j = C
		k = D
		l = E
		n = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, Y, Z, aa, ab, ac, i, ad, ae, af, ag, ah, K, c, d, q int32
	var L, ai, aj, ak, al, am, an, ao, j, ap, aq, N, D, k, ar, l int32
	var as, E, at, r, n, au, s, O, av, aw, F, G, H, t, ax, P int32
	var ay, az, o, aA, aB, Q, aC, g, aD, aE, aF, u, aG, aH, f, v int32
	var R, aI, aJ, S, w, I, T, U, aK, h, V, W, J, aL, aM, aN int32
	var x, aO, X, e, aP, y, z, A, B, aQ, aR, aS, aT, aU, aV, p int32
	var aW, aX, aY int32
	C = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	K = l0
	c = l1
	d = l2
	q = C
	L = C
j:
	ai = m.G1
	if ai == 2 {
		goto k
	}
	j = C
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	D = K
	k = L
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	H = D
	t = q
p:
	ax = m.G1
	P = 0
	if base.B2i32(ax == P)|base.B2i32(j == P) != 0 {
		goto q
	}
	o = H
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	g = t
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	u = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	W = u
	J = g
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	x = J
c:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	X = 2
C:
	e = X
a:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = ad
	c = ah
	d = ae
	q = af
	L = ag
	goto j
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = B
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = b
	return 0
k:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	j = ao
	goto l
m:
	aq = m.G0
	N = aq - 16
	m.G0 = N
	D = base.B2i32(c == 0)
	k = N
	goto n
o:
	if D != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	l = 2
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as & 31
	if 20 < uint32(E) {
		e = l
		goto a
	}
	if int32(1)<<(uint(E)%32)&1050720 != 0 {
		r = l
		goto f
	}
	if E != 12 {
		e = l
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if at&-2 != 17888848 {
		e = l
		goto a
	}
	r = l
f:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	n = 2
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	s = au & 31
	if 20 < uint32(s) {
		e = n
		goto a
	}
	if int32(1)<<(uint(s)%32)&1050720 != 0 {
		F = s
		G = n
		goto h
	}
	if s != 12 {
		e = n
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = base.B2i32(O&-2 != 17888848)
	if O&-2 != 17888848 {
		e = n
		goto a
	}
	F = av
	G = n
h:
	H = F
	t = G
	goto p
e:
	if c&255 != 14 {
		x = q
		goto c
	}
	r = q
	goto f
g:
	aw = base.B2i32(d&255 != 14)
	if d&255 != 14 {
		x = r
		goto c
	}
	F = aw
	G = r
	goto h
q:
	m.StepsLeft = b - 1
	ay = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		y = H
		z = c
		A = t
		B = 0
		goto b
	}
	o = ay
	goto r
s:
	m.StepsLeft = b - 1
	aB = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aC = m.G1
	if aC == Q {
		y = o
		z = c
		A = t
		B = Q
		goto b
	}
	g = aB
	goto t
u:
	m.StepsLeft = b - 1
	aE = Fn1952(m, c, d, o, g)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		y = o
		z = c
		A = g
		B = 2
		goto b
	}
	u = aE
	goto v
w:
	if u == 0 {
		x = g
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u+68)))
	f = aH & 16777215
	if uint32(f) <= 255 {
		goto E
	}
	V = g
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	W = f
	J = V
	goto x
E:
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R&8192 != 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+20)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	S = aI
	w = aJ
H:
	I = 2
	if w == 0 {
		h = I
		goto d
	}
	if f < 0 {
		goto I
	}
	if w <= f {
		h = I
		goto d
	}
	U = f
J:
	aK = *(*int32)(unsafe.Add(a, uint32(S+U<<2)))
	h = aK
d:
	if h != 2 {
		e = h
		goto a
	}
	V = h
	goto F
G:
	S = v + 12
	w = int32(uint32(R)>>15) & 127
	goto H
I:
	T = w + f
	if 0 <= T {
		U = T
		goto J
	}
	h = I
	goto d
y:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, k)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = o
		z = W
		A = J
		B = 3
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	X = x
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return e
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	bY = Fn6941(m, bX)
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
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
	b1 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn6958(m, b1)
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
	b4 = Fn6298(m, B)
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
	ag = 1288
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
	cp = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ah = cp
	goto T
U:
	m.StepsLeft = b - 1
	cr = Fn2194(m, D, ad, ae, af, ag, ah)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	c0 = Fn2931(m, 24)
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
	c3 = Fn2815(m, u, 8199, 24)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a8
	K = a8
	goto aj
ak:
	m.StepsLeft = b - 1
	c8 = Fn2814(m, K, J, 7, 24)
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
	dc = Fn2889(m, 0, 4)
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
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bh
	ds = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	m.StepsLeft = b - 1
	dt = Fn6940(m, ds)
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
	x = 1285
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
	dR = Fn4766(m, x, au, bn, -1)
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
	bo = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bo
	aA = y + 8
	aB = bo
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn7136(m, 4055, aA, az, aB)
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
	ef = Fn7129(m, aI)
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
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bu = Fn6941(m, bt)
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
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	x = bw
	goto r
s:
	m.StepsLeft = b - 1
	by = Fn4421(m, x)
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
	bB = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	y = bS
	goto ae
af:
	aE = 0
	m.StepsLeft = b - 1
	bU = Fn4769(m, y, aE)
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
	Fn6851(m, z)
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
	cr = Fn6854(m, z, T, A)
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
	cH = *(*int32)(unsafe.Add(a, _consts[29]))
	C = cH
	t = cG
	X = aO
	goto D
E:
	m.StepsLeft = b - 1
	cJ = Fn4421(m, C)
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
	cM = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn6851(m, F)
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
	c6 = Fn6854(m, F, Z, G)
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
	dk = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn6851(m, I)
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
	dE = Fn6854(m, I, ad, ae)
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
	L = 1348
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
	ee = Fn4766(m, L, aj, a1, -1)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = a2
	ap = v + 8
	aq = a2
	goto aW
aX:
	m.StepsLeft = b - 1
	ei = Fn7136(m, 4055, ap, ao, aq)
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
	Fn6954(m, O, a8, a8)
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
	Fn6954(m, at, au, au)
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
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
	N = cf
	goto ab
ac:
	m.StepsLeft = b - 1
	ch = Fn1414(m, N, q)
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
	Fn1418(m, f, 0, q, L, f)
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
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn6967(m, 16832027, 2, a8)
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
	c1 = Fn7128(m, al, T, U, ar, as, as, as, U)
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
	di = Fn7129(m, E)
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
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn6967(m, 16832027, 2, bt)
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
	dM = Fn7128(m, aB, Z, aw, ax, aa, aa, aa, aa)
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
	d0 = Fn3112(m, J, h)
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
	d6 = Fn1416(m, bA, A)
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
	d9 = Fn3127(m, J, h, ab)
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
	ed = Fn1428(m, i, aI)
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
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, c, x, G, U int32
	var V, aU, aV, aW, aX, aY, aZ, a0, i, a1, a2, H, W, a3, I, X int32
	var a4, a5, d, j, a6, a7, Y, a8, e, n, Z, aa, ab, y, J, a9 int32
	var ac, K, ba, bb, bc, bd, be, ad, bf, bg, k, ae, bh, bi, bj, bk int32
	var bl, bm, bn, L, bo, af, z, ag, bp, A, bq, ah, br, bs, N, bt int32
	var o, ai, bu, bv, O, bw, bx, aj, by, ak, bz, al, am, an, bA, bB int32
	var bC, bD, bE, bF, ao, bG, bH, bI, P, bJ, B, bK, C, ap, aq, ar int32
	var bL, as, at, au, av, Q, D, R, bM, bN, aw, bO, ax, bP, ay, bQ int32
	var az, aA, p, S, q, bR, aB, bS, bT, bU, bV, bW, bX, bY, aC, bZ int32
	var b0, b1, b2, b3, b4, b5, aD, b6, b7, E, b8, aE, aF, b9, ca, aG int32
	var cb, cc, cd, ce, cf, cg, aH, ch, ci, cj, ck, cl, aI, cm, F, cn int32
	var co, cp, T, cq, f, g, h, cr, aJ, cs, ct, r, s, t, u, cu int32
	var cv, cw, cx, cy, cz, v, cA, cB, cC int32
	var cD int64
	w = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	x = l1
	G = l2
	U = w
	V = w
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	i = w
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	d = U
	j = V
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	Y = w
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	y = x
	J = j
o:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(i == ac) != 0 {
		goto p
	}
	B = y
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	aq = B
	ar = J
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	au = aq
	av = ar
u:
	Q = c
	D = au
	R = av
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	ax = Q
x:
	bP = m.G1
	if bP != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = base.B2i32(ay != 10) & base.B2i32(ay&-3 != 0)
	aA = bQ
z:
	p = az
	S = R
	q = aA
A:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	F = S
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	T = q
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	f = T
	g = p
	h = F
a:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = aP
	x = aQ
	G = aR
	U = aT
	V = aS
	goto g
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = u
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto i
j:
	a2 = m.G0
	H = 16
	W = a2 - H
	m.G0 = W
	a3 = m.G0
	I = a3 - H
	m.G0 = I
	X = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = X
	a4 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	a5 = Fn6940(m, a4)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + H
	d = W
	j = a5
	goto k
l:
	if j != 0 {
		a7 = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
		cD = *(*int64)(unsafe.Add(a, _consts[35]))
		*(*int64)(unsafe.Add(a, uint32(d))) = cD
		Y = base.B2i32(c <= 0)
		goto m
	}
	p = 0
	S = j
	q = 10
	goto A
n:
	if Y != 0 {
		aq = x
		ar = j
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(c<<2+x-4)))
	n = j - 1
	switch n {
	case 0:
		ab = n
	default:
		f = c
		g = e
		h = n
		goto a
	case 2:
		goto J
	}
K:
	y = e
	J = ab
	goto o
J:
	if e == 0 {
		f = c
		g = e
		h = n
		goto a
	}
	if e&3 != 0 {
		f = c
		g = e
		h = n
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = base.B2i32(Z&31 != 8)
	if Z&31 != 8 {
		f = c
		g = e
		h = aa
		goto a
	}
	ab = aa
	goto K
p:
	K = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	k = y
	ae = K
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	L = K
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	z = ae
	ag = K
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	A = z
S:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(L == ah) != 0 {
		goto T
	}
	N = k
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	o = N
	ai = A
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	O = ai
Y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(L == 1) != 0 {
		goto Z
	}
	ak = o
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		r = c
		s = y
		t = J
		u = 0
		goto b
	}
	B = P
	goto q
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	k = bf
	ae = bg
	goto M
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	P = 0
	goto c
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	L = bn
	goto O
P:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	z = af
	ag = af & 32768
	goto Q
R:
	if ag != 0 {
		o = k
		ai = z
		goto W
	}
	A = int32(uint32(z)>>16) & 15
	goto S
T:
	m.StepsLeft = b - 1
	br = Fn3097(m, k, A)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		al = k
		am = A
		an = 0
		goto d
	}
	N = br
	goto U
V:
	P = N
	goto c
X:
	bv = *(*int32)(unsafe.Add(a, uint32(o+28)))
	O = bv
	goto Y
Z:
	m.StepsLeft = b - 1
	bx = Fn3097(m, o, O)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		al = o
		am = O
		an = aj
		goto d
	}
	ak = bx
	goto aa
ab:
	P = ak
	goto c
r:
	C = c - 1
	ap = base.B2i32(C == 0)
	if C == 0 {
		Q = C
		D = B
		R = ap
		goto v
	}
	f = C
	g = B
	h = ap
	goto a
t:
	as = 2
	at = base.B2i32(c < 0)
	if c < 0 {
		f = c
		g = as
		h = at
		goto a
	}
	au = as
	av = at
	goto u
w:
	m.StepsLeft = b - 1
	bN = Fn1828(m, D, 18645656, 3, d)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		r = Q
		s = D
		t = R
		u = aw
		goto b
	}
	ax = bN
	goto x
y:
	az = D
	aA = ax
	goto z
B:
	aB = 0
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aC = aB
ad:
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	aD = aB
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	E = aC
ah:
	b8 = m.G1
	aE = 0
	if base.B2i32(b8 == aE)|base.B2i32(aD == aE) != 0 {
		goto ai
	}
	aG = E
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		r = q
		s = p
		t = S
		u = 2
		goto b
	}
	F = aI
	goto C
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aC = bY
	goto ad
al:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aF
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aH
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = E
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aH
	aI = 0
	goto e
ae:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aD = b5
	goto af
ag:
	b7 = *(*int32)(unsafe.Add(a, _consts[31]))
	E = b7
	goto ah
ai:
	aF = 0
	m.StepsLeft = b - 1
	b9 = Fn4769(m, E, aF)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto al
	}
	aG = b9
	goto aj
ak:
	aI = aG
	goto e
D:
	m.StepsLeft = b - 1
	co = Fn2149(m, G, F, p, q)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		r = q
		s = p
		t = F
		u = 3
		goto b
	}
	T = co
	goto E
F:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
G:
	aJ = 0
	m.StepsLeft = b - 1
	Fn6954(m, f, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = f
		s = g
		t = h
		u = 4
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aw, ax, ay, az, aA, i, aB, aC, aD, aE, aF, aG, c, d, e int32
	var f, V, p, aH, aI, aJ, aK, aL, aM, aN, j, aO, k, aP, aQ, W int32
	var X, Y, B, g, aR, L, Z, aS, aa, aT, aU, aV, ab, aW, ac, ad int32
	var aX, aY, ae, C, N, af, ag, aZ, q, a0, O, r, D, a1, a2, a3 int32
	var ah, a4, ai, l, a5, s, a6, E, n, aj, a7, a8, P, a9, ba, bb int32
	var bc, bd, Q, be, bf, bg, t, ak, al, bh, bi, bj, bk, bl, bm, bn int32
	var am, bo, an, bp, F, G, bq, ao, R, br, bs, h, bt, S, ap, bu int32
	var aq, ar, bv, bw, bx, by, bz, bA, T, bB, bC, bD, as, bE, at, H int32
	var bF, bG, bH, au, av, U, bI, u, I, J, K, bJ, bK, bL, v, w int32
	var x, y, z, bM, bN, bO, bP, bQ, bR, o, bS, bT, bU int32
	A = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	d = l1
	e = l2
	f = l3
	V = A
	p = A
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	j = A
h:
	aO = m.G1
	if aO != 0 {
		goto i
	}
	k = base.B2i32(c == 0)
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	Y = A
	B = k
	g = p
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
n:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(j == aa) != 0 {
		goto o
	}
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	r = c
	D = B
t:
	a1 = m.G1
	if a1|D == 0 {
		l = r >> 1
		goto u
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	ai = r
w:
	l = ai
u:
	a5 = m.G1
	if a5 != 0 {
		goto x
	}
	s = base.B2i32(l <= 0)
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	E = l
	n = d
A:
	aj = 1
	a7 = m.G1
	if a7|E == 0 {
		H = n<<(uint(aj)%32) | aj
		goto B
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	at = E
D:
	H = at
B:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	bH = m.G1
	if bH != 0 {
		goto G
	}
	au = 0
H:
	av = H
	U = au
I:
	bI = m.G1
	if bI == 0 {
		goto J
	}
	u = av
	I = U
	J = s
	K = g
b:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
L:
	bL = m.G1
	if bL == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = aB
	d = aC
	e = aD
	f = aE
	V = aF
	p = aG
	goto f
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	j = aN
	goto h
i:
	k = V
	goto j
k:
	if k != 0 {
		u = c
		I = d
		J = k
		K = p
		goto b
	}
	if c&3 != 0 {
		u = c
		I = d
		J = k
		K = p
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		u = c
		I = d
		J = k
		K = p
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	Y = X
	B = X
	g = W
	goto l
m:
	L = Y
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17889304 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if Z != 0 {
		L = Z
		goto N
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17889304)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = c
		w = d
		x = B
		y = g
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = c + 20
	if g&1 == 0 {
		goto O
	}
	ac = ab
P:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad&8192 != 0 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ae = aX
	C = aY
R:
	N = 2
	if C == 0 {
		q = N
		goto c
	}
	if f < 0 {
		goto S
	}
	if C <= f {
		q = N
		goto c
	}
	ag = f
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae+ag<<2)))
	q = aZ
c:
	if q == 2 {
		goto U
	}
	O = q
V:
	r = O
	D = base.B2i32(O&1 == 0)
	goto t
O:
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aW
	goto P
Q:
	ae = e + 12
	C = int32(uint32(ad)>>15) & 127
	goto R
S:
	af = C + f
	if 0 <= af {
		ag = af
		goto T
	}
	q = N
	goto c
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	O = a0
	goto V
v:
	m.StepsLeft = b - 1
	a3 = Fn4254(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a4 = m.G1
	if a4 == ah {
		v = r
		w = d
		x = D
		y = g
		z = ah
		goto a
	}
	ai = a3
	goto w
x:
	s = D
	goto y
z:
	if s != 0 {
		av = l
		U = d
		goto I
	}
	E = base.B2i32(1073741824 < uint32(l))
	n = l - 1
	goto A
C:
	P = 0
	a9 = m.G1
	if a9 == 2 {
		goto W
	}
	t = n
	ak = P
	al = P
X:
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	am = P
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	F = ak
	G = al
ab:
	bq = m.G1
	ao = 0
	if base.B2i32(bq == ao)|base.B2i32(am == ao) != 0 {
		goto ac
	}
	h = F
ad:
	bt = m.G1
	if bt == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		v = E
		w = n
		x = s
		y = g
		z = 2
		goto a
	}
	at = as
	goto D
W:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	t = be
	ak = bf
	al = bg
	goto X
af:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(T))) = t
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = G
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	as = 0
	goto d
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	am = bn
	goto Z
aa:
	an = t >> 31
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	F = bp
	G = an ^ t - an
	goto ab
ac:
	R = 1
	m.StepsLeft = b - 1
	br = Fn1604(m, F, R, R)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == R {
		goto af
	}
	h = br
	goto ad
ae:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S&16384 != 0 {
		goto ag
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = G
	aq = S
	ar = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ar
	if t < 0 {
		goto ai
	}
aj:
	as = h
	goto d
ag:
	ap = S&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	aq = ap
	ar = G
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = aq & -8193
	goto aj
E:
	m.StepsLeft = b - 1
	Fn1426(m, e, f, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		v = H
		w = n
		x = s
		y = g
		z = 3
		goto a
	}
	goto F
G:
	au = n
	goto H
J:
	m.StepsLeft = b
	return U
K:
	m.StepsLeft = b - 1
	Fn2372(m, u, 16778228)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = u
		w = I
		x = J
		y = K
		z = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2354(m *base.Module, l0 int32, l1 int32) {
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
	bW = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cd = Fn1784(m, z, aO, 10)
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
	cs = *(*int32)(unsafe.Add(a, _consts[37]))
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
	cJ = Fn7022(m, ab, B, ac, ac)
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
	dj = Fn4779(m, D, ah)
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
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	dA = *(*int32)(unsafe.Add(a, _consts[37]))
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
	dT = Fn7002(m, K, ak, al, am, bb)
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
	er = *(*int32)(unsafe.Add(a, _consts[38]))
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
	et = Fn2815(m, S, 8, T)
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
	bi = 17891680
bc:
	V = e + 16
	W = bi
	goto aX
bb:
	bi = 17891568
	goto bc
aY:
	m.StepsLeft = b - 1
	ez = Fn5804(m, V, W, c)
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
	eF = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = eF
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16936201, 0)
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
	eU = *(*int32)(unsafe.Add(a, _consts[39]))
	Y = eU
	goto N
O:
	m.StepsLeft = b - 1
	eW = Fn3127(m, v, Y, t)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[37]))
	e0 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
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
	fr = Fn7121(m, aI, ay, az, aA, aB, aF, aG)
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
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var c, g, h, ac, L, t, ad, ae, k, aU, aV, aW, aX, aY, aZ, a0 int32
	var r, a1, a2, af, ag, a3, N, l, n, a4, ah, ai, a5, a6, a7, a8 int32
	var a9, aj, ba, bb, u, ak, bc, O, bd, be, bf, bg, bh, bi, bj, bk int32
	var al, bl, bm, P, bn, am, bo, bp, Q, bq, br, bs, bt, bu, bv, an int32
	var bw, bx, by, ao, bz, o, bA, v, bB, p, bC, bD, ap, bE, bF, aq int32
	var i, R, w, bG, bH, ar, bI, x, bJ, bK, y, bL, z, bM, as, A int32
	var bN, S, q, at, au, av, aw, T, ax, ay, az, U, aA, aB, bO, s int32
	var V, B, C, D, bP, bQ, bR, W, bS, bT, X, Y, Z, aa, bU, aC int32
	var bV, bW, aD, bX, ab, E, bY, bZ, b0, aE, b1, aF, j, b2, F, G int32
	var H, I, J, K, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	c = l0
	g = l1
	h = l2
	ac = f
	L = f
	t = f
	ad = f
	ae = f
	k = f
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	r = f
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	N = ac
	l = ad
	n = ae
m:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(r == ah) != 0 {
		goto n
	}
	o = L
o:
	bA = m.G1
	if bA != 0 {
		goto p
	}
	v = base.B2i32(h == o)
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	i = v
	R = o
	w = t
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	x = R
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	B = x
	C = w
	D = k
w:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	W = C
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
A:
	X = i
	Y = B
	Z = W
	aa = D
e:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	ab = g
	E = X
C:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 3) != 0 {
		goto D
	}
	aE = c
E:
	b1 = m.G1
	if b1 != 0 {
		goto F
	}
	aF = aE ^ 1
G:
	j = aF
a:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 36
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aL
	g = aT
	h = aM
	ac = aN
	L = aO
	t = aQ
	ad = aP
	ae = aR
	k = aS
	goto i
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 36
	m.StepsLeft = b
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	r = a0
	goto k
l:
	a2 = m.G0
	af = a2 - 16
	m.G0 = af
	ag = g + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	N = ag
	l = a3
	n = af
	goto m
n:
	ai = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	u = l
	ak = ai
J:
	bc = m.G1
	if bc != 0 {
		goto K
	}
	O = 0
L:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto M
	}
	al = ai
N:
	if base.B2i32(bd == 0)|base.B2i32(al == 0) != 0 {
		goto O
	}
	P = u
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = m.G1
	if bz == 1 {
		F = g
		G = N
		H = L
		I = t
		J = k
		K = 0
		goto b
	}
	o = ao
	goto o
R:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	ao = 0
	goto f
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = ba
	ak = bb
	goto J
K:
	O = ak
	goto L
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = bk
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn1919(m, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto R
	}
	P = bl
	goto P
Q:
	if P < 0 {
		Q = O
		goto g
	}
	am = P & 16777215
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
	if bo <= am {
		Q = 0
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[14])))
	Q = bp
g:
	ao = Q
	goto f
p:
	v = N
	goto q
r:
	if v != 0 {
		X = v
		Y = o
		Z = t
		aa = k
		goto e
	}
	p = 1
	bC = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bC != p {
		j = p
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	if bD&1 != 0 {
		j = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bE = base.B2i32(ap != 1)
	if ap != 1 {
		j = p
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	aq = bF & 1
	if aq != 0 {
		j = p
		goto a
	}
	i = p
	R = aq
	w = bE
	goto s
t:
	m.StepsLeft = b - 1
	bH = Fn5896(m, l)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bI = m.G1
	if bI == ar {
		F = g
		G = i
		H = R
		I = w
		J = k
		K = ar
		goto b
	}
	x = bH
	goto u
v:
	if x != 0 {
		X = i
		Y = x
		Z = w
		aa = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1048576
	if c&3 == 0 {
		q = c
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bK == 0 {
		goto S
	}
	y = c + 1
	if y&3 == 0 {
		q = y
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bL == 0 {
		s = y
		goto d
	}
	z = c + 2
	if z&3 == 0 {
		q = z
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bM == 0 {
		s = z
		goto d
	}
	as = 3
	A = c + as
	if A&as == 0 {
		q = A
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bN == 0 {
		s = A
		goto d
	}
	S = c + 4
	if S&3 != 0 {
		s = S
		goto d
	}
	q = S
c:
	at = q - 5
	au = q - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	T = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = T
		goto T
	}
	az = aw
	U = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bO != 0 {
		az = aB
		U = U + aA
		goto U
	}
	s = aB
d:
	V = s - c
V:
	B = V
	C = V + c
	D = n + 12
	goto w
S:
	V = 0
	goto V
x:
	m.StepsLeft = b - 1
	bQ = Fn5893(m, c, C, h, D)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		F = g
		G = i
		H = B
		I = C
		J = D
		K = 2
		goto b
	}
	W = bQ
	goto y
z:
	if B != W {
		j = i
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bT != 1048576 {
		j = i
		goto a
	}
	goto A
B:
	aC = l + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bV&32 != 0 {
		goto W
	}
	aD = aC
X:
	bX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ab = bX
	E = aD
	goto C
W:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bW
	goto X
D:
	m.StepsLeft = b - 1
	bZ = Fn2593(m, c, h, E, ab)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		F = ab
		G = E
		H = Y
		I = Z
		J = aa
		K = 3
		goto b
	}
	aE = bZ
	goto E
F:
	aF = E
	goto G
H:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
}
func Fn2726(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, e)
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
	Fn2455(m, e)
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
		cb = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn2345(m, y, 16834645, aB)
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
	Fn6441(m)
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
	ci = *(*int32)(unsafe.Add(a, _consts[21]))
	N = ci
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, N, 17892304, 0)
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
	cC = Fn6445(m, 1816, z, -1, 0, 4)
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
	cG = *(*int32)(unsafe.Add(a, _consts[40]))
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
	C = 17890920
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
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aM
	c1 = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+328)))
	V = c3
	W = U
	goto aG
aH:
	m.StepsLeft = b - 1
	c5 = Fn2826(m, V, S, T, C)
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
	dp = *(*int32)(unsafe.Add(a, _consts[41]))
	aa = dp
	ab = do
	goto K
L:
	dr = m.G1
	if dr == 2 {
		goto aN
	}
	E = 16795501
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
	dH = Fn2451(m, E, ad, ae)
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
	Fn2474(m, ag)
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
func Fn2733(m *base.Module, l0 int32, l1 int32) int32 {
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
	dL = Fn4281(m, l)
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
	Fn5918(m, f)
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
	Fn2455(m, f)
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
		bX = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn2345(m, t, 16834645, aq)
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
	Fn6441(m)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[21]))
	F = b4
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2345(m, F, 17892304, 0)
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
	cn = Fn3383(m, d, 0)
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
	K = 1826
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
	cH = Fn6455(m, u, K, L, ay)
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
	cX = *(*int32)(unsafe.Add(a, _consts[21]))
	w = cX
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16844360, 0)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[41]))
	O = c3
	P = c2
	goto N
O:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	x = 16855062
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
	dl = Fn2451(m, x, R, S)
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
	Fn2474(m, U)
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
func Fn2786(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aA, aB, aC, aD, aE, E, aF, aG, l, Y, aH, aI, aJ, aK, aL int32
	var aM, aN, Z, aO, aP, aa, F, G, aQ, ab, aR, aS, aT, aU, aV, n int32
	var aW, aX, aY, o, ac, H, aZ, e, a0, a1, a2, a3, a4, a5, a6, f int32
	var a7, ad, p, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, h, I int32
	var ae, af, q, bi, bj, bk, bl, bm, bn, bo, r, bp, bq, ag, s, i int32
	var br, j, bs, ah, ai, bt, bu, J, bv, t, aj, bw, bx, u, v, by int32
	var bz, ak, bA, al, w, am, an, bB, ao, K, L, bC, bD, x, bE, bF int32
	var bG, ap, aq, bH, N, O, P, Q, bI, bJ, bK, bL, bM, bN, k, bO int32
	var bP, bQ, ar, bR, c, bS, bT, as, at, bU, bV, au, bW, R, bX, y int32
	var bY, bZ, z, b0, b1, b2, av, b3, S, T, b4, b5, b6, aw, ax, b7 int32
	var A, B, C, b8, b9, ca, cb, cc, cd, D, ce, cf, cg, U, ch, ay int32
	var ci, cj, ck, cl, cm, cn, co, V, cp, cq, cr int32
	var cs, az, ct, W, cu, X int64
	d = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	l = l0
	Y = d
	az = 0
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	Z = d
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	F = l
	G = Y
	W = az
j:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(Z == ab) != 0 {
		goto k
	}
	ay = F
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	cs = *(*int64)(unsafe.Add(a, uint32(E)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = aF
	Y = aG
	az = cs
	goto f
n:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(V))) = F
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Z = aN
	goto h
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = l + 8
	ct = *(*int64)(unsafe.Add(a, uint32(aa)))
	F = aa
	G = aP
	W = ct
	goto j
k:
	aR = m.G1
	if aR == 2 {
		goto o
	}
	o = G
	ac = d
	H = d
	X = W
p:
	aZ = m.G1
	if aZ != 0 {
		goto q
	}
	e = -1
r:
	a0 = m.G1
	if a0 == 2 {
		goto s
	}
	f = d
t:
	a7 = m.G1
	ad = 0
	if base.B2i32(a7 == ad)|base.B2i32(f == ad) != 0 {
		goto u
	}
	c = o
v:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto w
	}
	as = base.B2i32(c < 0)
x:
	if as != 0 {
		goto y
	}
	at = 1
z:
	if at != 0 {
		goto A
	}
	ax = e
B:
	b7 = m.G1
	if b7 == 0 {
		U = ax
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ch = m.G1
	if ch == 1 {
		goto n
	}
	ay = U
	goto l
o:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cu = *(*int64)(unsafe.Add(a, uint32(n)+4))
	o = aW
	ac = aX
	H = aY
	X = cu
	goto p
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = C
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = H
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	U = 0
	goto b
q:
	e = ac
	goto r
s:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto t
u:
	p = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	h = o
	I = 268435456
	ae = p
	af = p
	q = p
D:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	r = p
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	s = ae
	i = af
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	j = s
J:
	bs = m.G1
	ah = 0
	if base.B2i32(bs == ah)|base.B2i32(r == ah) != 0 {
		goto K
	}
	J = h
L:
	bv = m.G1
	if bv == 0 {
		w = J
		am = j
		an = q
		goto M
	}
	t = J
	aj = j
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	u = aj
	v = q
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto Q
	}
	al = t
R:
	w = al
	am = u
	an = v
M:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	K = am
	L = an
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	x = K
V:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(r == 2) != 0 {
		goto W
	}
	ap = x
X:
	aq = ap
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		A = o
		B = e
		C = 0
		goto a
	}
	c = ar
	goto v
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bd
	I = bh
	ae = be
	af = bf
	q = bg
	goto D
c:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ar = 0
	goto d
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = bo
	goto F
G:
	bq = m.G0
	ag = bq - 16
	m.G0 = ag
	s = 0
	i = ag
	goto H
I:
	if s != 0 {
		t = h
		aj = s
		goto N
	}
	j = i + 12
	goto J
K:
	ai = 1
	m.StepsLeft = b - 1
	bt = Fn8078(m, h, j, 18818324, 18818328, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == ai {
		N = h
		O = j
		P = q
		Q = 0
		goto c
	}
	J = bt
	goto L
O:
	bx = *(*int32)(unsafe.Add(a, _consts[42]))
	u = i + 12
	v = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = Fn8095(m, t, u, 18818324, v)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bA = m.G1
	if bA == ak {
		N = t
		O = u
		P = v
		Q = ak
		goto c
	}
	al = bz
	goto R
S:
	ao = -1
	K = ao
	L = base.B2i32(w != ao)
	goto T
U:
	if L != 0 {
		bD = *(*int32)(unsafe.Add(a, _consts[43]))
		x = bD
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 44
	aq = K
	goto Y
W:
	m.StepsLeft = b - 1
	bF = Fn8068(m, w, x, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		N = w
		O = x
		P = L
		Q = 2
		goto c
	}
	ap = bF
	goto X
Z:
	m.G0 = i + 16
	ar = aq
	goto d
w:
	as = H
	goto x
y:
	at = bS
	goto z
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto aa
	}
	R = e
ab:
	bX = m.G1
	if bX != 0 {
		goto ac
	}
	y = base.B2i32(R == 0)
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	z = y
af:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
	av = c
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	S = av
	T = z
aj:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 3) != 0 {
		goto ak
	}
	aw = T
al:
	ax = aw
	goto B
aa:
	m.StepsLeft = b - 1
	bV = Fn8049(m, c, X)
	a = m.M
	b = m.StepsLeft
	au = 1
	bW = m.G1
	if bW == au {
		A = c
		B = e
		C = au
		goto a
	}
	R = bV
	goto ab
ac:
	y = R
	goto ad
ae:
	if y != 0 {
		S = c
		T = y
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
	z = bZ
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn8058(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		A = c
		B = z
		C = 2
		goto a
	}
	av = b1
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	U = -1
	goto b
ak:
	m.StepsLeft = b - 1
	b5 = Fn8058(m, S)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		A = S
		B = T
		C = 3
		goto a
	}
	aw = b5
	goto al
m:
	m.StepsLeft = b
	return ay
}
func Fn2791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bf, bg, bh, bi, bj, s, bk, bl, bm, bn, bo, k, l, t, az int32
	var aA, bp, bq, br, bs, bt, bu, bv, n, bw, bx, aB, aC, g, u, by int32
	var aD, h, aE, aF, d, bz, aG, e, af, bA, bB, Q, bC, bD, v, bE int32
	var aH, bF, aI, bG, bH, ag, bI, w, bJ, ah, bK, bL, bM, bN, bO, x int32
	var bP, bQ, bR, bS, bT, R, ai, aj, ak, al, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, aJ, aK, b2, b3, aL, b4, b5, b6, b7, b8, b9, ca, y, cb int32
	var cc, cd, aM, aN, ce, am, cf, S, cg, an, ch, ci, cj, ck, cl, aO int32
	var cm, cn, T, aP, co, cp, cq, cr, cs, ct, cu, aQ, cv, aR, i, aS int32
	var cw, cx, cy, aT, cz, cA, ao, cB, aU, cC, cD, cE, cF, cG, cH, cI int32
	var aV, cJ, cK, cL, aW, cM, aX, cN, cO, aY, U, ap, cP, V, cQ, cR int32
	var cS, cT, cU, W, cV, cW, cX, cY, c, aZ, a0, z, cZ, c0, c1, c2 int32
	var c3, c4, c5, o, c6, c7, a1, a2, X, aq, c8, a3, ar, c9, a4, da int32
	var db, f, dc, Y, dd, Z, a5, a6, A, as, de, df, a7, dg, B, dh int32
	var di, dj, aa, ab, dk, dl, dm, a8, j, p, q, r, dn, do, dp, ac int32
	var dq, dr, ds, a9, dt, C, D, E, F, G, du, dv, dw, dx, dy, dz int32
	var ad, dA, dB, dC, ba, dD, at, dE, bb, au, av, dF, bc, aw, bd, be int32
	var dG, ax, ae, ay, H, dH, dI, dJ, I, J, K, L, N, dK, dL, dM int32
	var dN, dO, dP, O, dQ, dR, dS int32
	P = 0
	bf = m.G1
	if bf == 2 {
		goto j
	}
	k = l0
	l = l1
	t = l2
	az = P
	aA = P
k:
	bp = m.G1
	if bp == 2 {
		goto l
	}
	n = P
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	aC = P
	g = az
	u = aA
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	aD = u
q:
	h = k
	aE = l
	aF = t
	d = aD
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto s
	}
	e = aE
	af = aF
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	v = af
v:
	bE = m.G1
	if v != 0 {
		goto w
	}
	aH = 1
x:
	if aH != 0 {
		goto y
	}
	w = v
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	am = e
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	S = am
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	aX = S
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	aY = aX
H:
	U = aY
	ap = w
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	at = U
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	bb = ap
M:
	au = at
	av = bb
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	bd = h
	be = d
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	ax = bd
	ae = au
	ay = av
	H = be
d:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(n == 4) != 0 {
		goto R
	}
S:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	m.StepsLeft = b
	return
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+16))
	k = bk
	l = bl
	t = bm
	az = bo
	aA = bn
	goto k
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(O))) = I
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	m.StepsLeft = b
	return
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	n = bv
	goto m
n:
	bx = m.G0
	aB = bx - 16
	m.G0 = aB
	aC = base.B2i32(l <= k)
	g = aB
	u = k + 1
	goto o
p:
	if aC != 0 {
		ax = k
		ae = l
		ay = t
		H = u
		goto d
	}
	if uint32(u) < uint32(l) {
		ax = k
		ae = l
		ay = t
		H = u
		goto d
	}
	aD = t + 4
	goto q
s:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aG
	af = base.B2i32(aG == 0)
	goto t
u:
	if af != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bB & 31
	if Q == 11 {
		au = e
		av = Q
		goto N
	}
	bC = base.B2i32(Q == 5)
	if Q == 5 {
		U = e
		ap = bC
		goto I
	}
e:
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	v = bD
	goto v
w:
	aH = bE
	goto x
y:
	bF = m.G1
	aI = 0
	if base.B2i32(bF == aI)|base.B2i32(n == aI) != 0 {
		goto U
	}
	ag = v
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
X:
	w = ag
	goto z
U:
	m.StepsLeft = b - 1
	bG = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		I = h
		J = e
		K = v
		L = d
		N = 0
		goto a
	}
	ag = bG
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[44])) = ag
	goto X
A:
	ah = 0
	bK = m.G1
	if bK == 2 {
		goto Y
	}
	R = e
	ai = w
	aj = ah
	ak = ah
	al = e
Z:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	aJ = ah
ab:
	if base.B2i32(bU == 0)|base.B2i32(aJ == 0) != 0 {
		goto ac
	}
	aL = R
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	ce = m.G1
	if ce == aN {
		I = h
		J = e
		K = w
		L = d
		N = aN
		goto a
	}
	am = aM
	goto B
Y:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = bP
	ai = bQ
	aj = bR
	ak = bS
	al = bT
	goto Z
af:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aK
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = al
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aM = 0
	goto f
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aJ = b1
	goto ab
ac:
	aK = 0
	m.StepsLeft = b - 1
	b2 = Fn6990(m, R, ai, aj, ak, al, aK)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto af
	}
	aL = b2
	goto ad
ae:
	aM = aL
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	S = g + 12
	goto D
E:
	an = 0
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	T = S
	aP = an
ah:
	co = m.G1
	if co == 2 {
		goto ai
	}
	aQ = an
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	i = aP
	aS = an
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
an:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(aQ == aT) != 0 {
		goto ao
	}
	ao = i
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
ar:
	aU = ao
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cM = m.G1
	if cM == 1 {
		I = h
		J = S
		K = w
		L = d
		N = 2
		goto a
	}
	aX = aW
	goto F
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	T = cm
	aP = cn
	goto ah
au:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = i
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto g
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aQ = cu
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	i = aR
	aS = base.B2i32(aR == 0)
	goto al
am:
	if aS != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if cx&31 == 5 {
		aU = i
		goto as
	}
h:
	goto an
ao:
	m.StepsLeft = b - 1
	cz = Fn4447(m, i, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto au
	}
	ao = cz
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(T))) = ao
	goto ar
at:
	aW = aU
	goto g
G:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = cO
	goto H
J:
	V = 0
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	c = U
	aZ = V
	a0 = V
	z = V
aw:
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	o = V
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	X = aZ
	aq = a0
aA:
	c8 = m.G1
	if X != 0 {
		goto aB
	}
	a3 = 1
aC:
	ar = 0
	c9 = m.G1
	if base.B2i32(c9 == ar)|base.B2i32(o == ar) != 0 {
		goto aD
	}
	a4 = ar
aE:
	if a4 != 0 {
		goto aF
	}
	f = aq
aG:
	dc = m.G1
	if dc != 0 {
		goto aH
	}
	Y = base.B2i32(f&-3 == 0)
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	A = Y
	as = z
aK:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(o == 1) != 0 {
		goto aL
	}
	B = as
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	aa = A
	ab = f
aO:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(o == 2) != 0 {
		goto aP
	}
	a8 = c
aQ:
	j = a8
	p = aa
	q = ab
	r = B
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(o == 3) != 0 {
		goto aR
	}
	ac = j
aS:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 4) != 0 {
		goto aT
	}
	a9 = ac
aU:
	dt = m.G1
	if dt == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dD = m.G1
	if dD == 1 {
		I = h
		J = U
		K = ap
		L = d
		N = 3
		goto a
	}
	at = ba
	goto K
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	cW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c = cV
	aZ = cW
	a0 = cY
	z = cX
	goto aw
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = F
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	ba = 0
	goto i
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	o = c5
	goto ay
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = 127
	a2 = int32(uint32(c7)>>22) & a1
	X = base.B2i32(a2 != a1)
	aq = a2
	goto aA
aB:
	a3 = c8
	goto aC
aD:
	a4 = a3
	goto aE
aF:
	m.StepsLeft = b - 1
	da = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		C = c
		D = X
		E = aq
		F = z
		G = 0
		goto b
	}
	f = da
	goto aG
aH:
	Y = X
	goto aI
aJ:
	if Y != 0 {
		j = c
		p = Y
		q = f
		r = z
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[45]))
	if Z == f {
		j = c
		p = Z
		q = f
		r = z
		goto c
	}
	m.StepsLeft = b - 1
	a5 = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	a6 = base.B2i32(a5 == 0)
	if a5 == 0 {
		j = c
		p = Z
		q = f
		r = a6
		goto c
	}
	A = Z
	as = a6
	goto aK
aL:
	m.StepsLeft = b - 1
	df = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dg = m.G1
	if dg == a7 {
		C = c
		D = A
		E = f
		F = as
		G = a7
		goto b
	}
	B = df
	goto aM
aN:
	if B != 0 {
		j = c
		p = A
		q = f
		r = B
		goto c
	}
	m.StepsLeft = b - 1
	di = Fn1926(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn1926(m, A)
	a = m.M
	b = m.StepsLeft
	aa = dj
	ab = di
	goto aO
aP:
	m.StepsLeft = b - 1
	dl = Fn5920(m, c, ab, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		C = c
		D = aa
		E = ab
		F = B
		G = 2
		goto b
	}
	a8 = dl
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn2636(m, j)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		C = j
		D = p
		E = q
		F = r
		G = 3
		goto b
	}
	ac = do
	goto aS
aT:
	m.StepsLeft = b - 1
	dr = Fn5926(m, ac)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		C = ac
		D = p
		E = q
		F = r
		G = 4
		goto b
	}
	a9 = dr
	goto aU
aV:
	ba = a9
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	bb = d
	goto M
O:
	bc = d + 4
	aw = h - 1
	if aw != 0 {
		h = aw
		aE = au
		aF = av
		d = bc
		goto r
	}
	bd = aw
	be = bc
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	Fn6954(m, ae, H, H)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		I = ax
		J = ae
		K = ay
		L = H
		N = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2872(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, f, D, E int32
	var F, G, H, ao, ap, aq, ar, as, at, au, p, av, aw, I, J, q int32
	var r, k, ax, s, K, t, L, N, ay, i, O, az, l, u, aA, aB int32
	var P, aC, aD, aE, aF, Q, aG, R, aH, v, S, w, aI, c, g, x int32
	var n, aJ, y, T, U, aK, aL, aM, aN, V, z, A, aO, W, aP, aQ int32
	var o, j, aR, aS, aT, B, C, aU, X, aV, aW, aX, Y, Z, aa, ab int32
	var ac, aY, aZ, a0, a1, a2, a3, h, a4, a5, a6 int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = l0
	D = d
	E = d
	F = d
	G = d
	H = d
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	p = d
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	q = D
	r = E
	k = F
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	c = q
	g = r
	x = G
	n = H
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	z = x
	A = n
n:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(p == W) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto a
	}
	o = z
	j = A
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	B = f
	C = g
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
a:
	aX = m.G1
	if aX == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ai
	D = aj
	E = ak
	F = an
	G = al
	H = am
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ac
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = b
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto h
i:
	aw = m.G0
	I = aw - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	q = J
	r = base.B2i32(J == 0)
	k = I
	goto j
k:
	if r != 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	s = 0
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	if K == s {
		goto y
	}
	i = K
z:
	O = i + 156
	if i != 0 {
		goto A
	}
B:
	l = i
	u = O
c:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aA == 1 {
		goto C
	}
D:
	if l == 0 {
		goto E
	}
	Q = l + 328
F:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aG
G:
	v = u
	S = R
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto a
	}
	if w&3 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	g = S
	x = v
	n = aI
	goto l
I:
	aH = *(*int32)(unsafe.Add(a, uint32(i+328)))
	v = O
	S = aH
	goto H
y:
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	L = 156
	if t == 0 {
		l = s
		u = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if N == 0 {
		l = s
		u = L
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N+12)))
	i = ay
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[19]))
	if az == 0 {
		goto I
	}
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	P = aB + 616
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if aC != 0 {
		Q = P
		goto F
	}
	goto D
E:
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+328)))
	R = aF
	goto G
m:
	if n != 0 {
		o = x
		j = n
		goto q
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	T = 0
	U = base.B2i32(y&1024 == T)
	if U != T {
		z = y
		A = U
		goto n
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aK == 0 {
		goto d
	}
	if y&128 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+36)))
	if aM != g {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 30 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c == V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto a
o:
	m.StepsLeft = b - 1
	Fn2864(m, g, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		Y = f
		Z = g
		aa = z
		ab = A
		ac = 0
		goto b
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	B = aT
	C = aS
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, C)
	a = m.M
	b = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		Y = B
		Z = C
		aa = o
		ab = j
		ac = X
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	goto a
w:
	m.G0 = k + 16
	goto x
}
func Fn2906(m *base.Module, l0 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aM = Fn8183(m, b, r, q, 4, 1840)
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
func Fn3116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aB, aC, aD, aE, aF, w, aG, aH, aI, i, x, y, aJ, aK, aL int32
	var aM, aN, aO, aP, z, aQ, Z, aR, aS, aT, aU, aV, j, aW, aX, aY int32
	var aZ, e, aa, A, B, a0, a1, a2, a3, a4, a5, a6, d, a7, a8, k int32
	var a9, ab, ba, bb, c, bc, bd, be, bf, bg, bh, C, bi, bj, bk, l int32
	var D, n, bl, bm, bn, bo, bp, bq, br, E, bs, ac, bt, bu, bv, ad int32
	var bw, bx, ae, by, bz, bA, bB, bC, bD, F, bE, bF, bG, af, ag, bH int32
	var G, bI, ah, bJ, bK, bL, bM, bN, H, bO, bP, bQ, o, I, p, bR int32
	var bS, bT, bU, bV, bW, bX, J, bY, ai, bZ, b0, b1, aj, b2, b3, ak int32
	var b4, b5, b6, b7, b8, b9, K, ca, cb, cc, al, cd, am, ce, cf, q int32
	var cg, ch, ci, cj, ck, cl, L, cm, cn, co, r, N, s, cp, cq, cr int32
	var cs, ct, cu, cv, O, cw, an, cx, cy, cz, ao, cA, cB, ap, cC, cD int32
	var cE, cF, cG, cH, P, cI, cJ, cK, aq, cL, ar, cM, cN, Q, cO, cP int32
	var cQ, cR, cS, cT, R, cU, cV, cW, t, S, T, cX, cY, cZ, c0, c1 int32
	var c2, c3, U, c4, as, c5, c6, c7, at, c8, c9, au, da, db, dc, dd int32
	var de, df, V, dg, dh, di, dj, dk, f, g, h, dl, dm, dn, do, dp int32
	var dq, u, dr, ds, dt, av, du, W, dv, dw, dx, dy, dz, dA, dB, dC int32
	var X, dD, dE, dF, dG, dH, dI, dJ, dK, aw, dL, dM, dN, dO, dP, dQ int32
	var dR, ax, dS, dT, dU, dV, dW, ay, dX, dY, az, aA, dZ, d0, d1, d2 int32
	var d3, d4, Y, d5, d6, d7 int32
	_, _, _, _ = bv, b1, cz, c7
	v = 0
	aB = m.G1
	if aB == 2 {
		goto l
	}
	i = l0
	x = l1
	y = l2
m:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	z = v
o:
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(z == Z) != 0 {
		goto p
	}
	W = i
q:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(z == 1) != 0 {
		goto r
	}
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	m.StepsLeft = b
	return
l:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aG
	x = aH
	y = aI
	goto m
b:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aA
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = y
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	m.StepsLeft = b
	return
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	z = aP
	goto o
p:
	aR = m.G1
	if aR == 2 {
		goto u
	}
	e = i
	aa = v
	A = y
	B = x
v:
	a0 = m.G1
	if a0 == 2 {
		goto w
	}
	d = v
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	k = aa
z:
	a9 = m.G1
	ab = 0
	if base.B2i32(a9 == ab)|base.B2i32(d == ab) != 0 {
		goto A
	}
	c = k
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	G = e
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	am = G
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	q = am
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	ar = q
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	Q = ar
L:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	dk = m.G1
	if dk == 0 {
		av = c
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	du = m.G1
	if du == 1 {
		az = i
		aA = 0
		goto b
	}
	W = av
	goto q
u:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = aW
	aa = aX
	A = aZ
	B = aY
	goto v
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	av = 0
	goto c
w:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d = a6
	goto x
y:
	a8 = *(*int32)(unsafe.Add(a, _consts[48]))
	k = a8
	goto z
A:
	m.StepsLeft = b - 1
	ba = Fn4421(m, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = e
		g = k
		h = 0
		goto a
	}
	c = ba
	goto B
C:
	bd = m.G1
	if bd == 2 {
		goto O
	}
	l = c
	D = 3601
	n = e
P:
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	E = 0
R:
	bs = m.G1
	ac = 0
	if base.B2i32(bs == ac)|base.B2i32(E == ac) != 0 {
		goto S
	}
T:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(E == 1) != 0 {
		goto U
	}
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bH = m.G1
	if bH == ag {
		f = e
		g = c
		h = ag
		goto a
	}
	G = af
	goto D
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	bj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = bi
	D = bj
	n = bk
	goto P
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ae
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	af = 0
	goto d
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	E = br
	goto R
S:
	m.StepsLeft = b - 1
	Fn6851(m, l)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ae = 0
		goto e
	}
	goto T
U:
	m.StepsLeft = b - 1
	bv = Fn6854(m, l, D, n)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bw = m.G1
	if bw == ad {
		ae = ad
		goto e
	}
	goto V
W:
	af = n
	goto d
E:
	ah = 2
	bJ = m.G1
	if bJ == ah {
		goto X
	}
	o = c
	I = 3537
	p = ah
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	J = 0
aa:
	bY = m.G1
	ai = 0
	if base.B2i32(bY == ai)|base.B2i32(J == ai) != 0 {
		goto ab
	}
ac:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(J == 1) != 0 {
		goto ad
	}
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		f = G
		g = c
		h = 2
		goto a
	}
	am = al
	goto F
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	o = bO
	I = bP
	p = bQ
	goto Y
g:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ak
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	al = 0
	goto f
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	J = bX
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6851(m, o)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ak = 0
		goto g
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn6854(m, o, I, p)
	a = m.M
	b = m.StepsLeft
	aj = 1
	b2 = m.G1
	if b2 == aj {
		ak = aj
		goto g
	}
	goto ae
af:
	al = p
	goto f
G:
	cf = *(*int32)(unsafe.Add(a, _consts[49]))
	q = cf
	goto H
I:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	r = c
	N = q
	s = A
ah:
	cp = m.G1
	if cp == 2 {
		goto ai
	}
	O = 0
aj:
	cw = m.G1
	an = 0
	if base.B2i32(cw == an)|base.B2i32(O == an) != 0 {
		goto ak
	}
al:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(O == 1) != 0 {
		goto am
	}
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cL = m.G1
	if cL == 1 {
		f = q
		g = c
		h = 3
		goto a
	}
	ar = aq
	goto J
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	co = *(*int32)(unsafe.Add(a, uint32(L)+8))
	r = cm
	N = cn
	s = co
	goto ah
i:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ap
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	aq = 0
	goto h
ai:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	O = cv
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn6851(m, r)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ap = 0
		goto i
	}
	goto al
am:
	m.StepsLeft = b - 1
	cz = Fn6854(m, r, N, s)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cA = m.G1
	if cA == ao {
		ap = ao
		goto i
	}
	goto an
ao:
	aq = s
	goto h
K:
	cN = *(*int32)(unsafe.Add(a, _consts[50]))
	Q = cN
	goto L
M:
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	t = c
	S = Q
	T = B
aq:
	cX = m.G1
	if cX == 2 {
		goto ar
	}
	U = 0
as:
	c4 = m.G1
	as = 0
	if base.B2i32(c4 == as)|base.B2i32(U == as) != 0 {
		goto at
	}
au:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(U == 1) != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		f = Q
		g = c
		h = 4
		goto a
	}
	goto N
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	cV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = cU
	S = cV
	T = cW
	goto aq
k:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = au
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto j
ar:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	U = c3
	goto as
at:
	m.StepsLeft = b - 1
	Fn6851(m, t)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		au = 0
		goto k
	}
	goto au
av:
	m.StepsLeft = b - 1
	c7 = Fn6854(m, t, S, T)
	a = m.M
	b = m.StepsLeft
	at = 1
	c8 = m.G1
	if c8 == at {
		au = at
		goto k
	}
	goto aw
r:
	dw = m.G1
	if dw == 2 {
		goto ax
	}
	X = W
ay:
	dD = m.G1
	dE = m.G1
	if dE == 2 {
		goto az
	}
	aw = 0
aA:
	if base.B2i32(dD == 0)|base.B2i32(aw == 0) != 0 {
		goto aB
	}
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
aE:
	ay = 1
	dX = m.G1
	if dX == ay {
		az = W
		aA = ay
		goto b
	}
	goto s
ax:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	X = dC
	goto ay
aF:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + ax
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = X
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + ax
	goto aE
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aw = dK
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2486(m, X, 6, 10)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3186(m *base.Module, l0 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn6941(m, bi)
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
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn6958(m, bm)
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
	bp = Fn6298(m, v)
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
	T = 1934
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
	bK = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn2194(m, y, Q, R, S, T, U)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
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
	cs = Fn2812(m, p, j, D, aB, E, X)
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
	Fn2813(m, e)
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
	cP = Fn3098(m, d, c)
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
	Fn3086(m, n, 2068, n)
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
	Fn5845(m, ab)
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
func Fn3188(m *base.Module, l0 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn6941(m, bi)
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
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn6958(m, bm)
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
	bp = Fn6298(m, v)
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
	T = 1934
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
	bK = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn2194(m, y, Q, R, S, T, U)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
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
	cs = Fn2812(m, p, j, D, aB, E, X)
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
	Fn2813(m, e)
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
	cP = Fn3098(m, d, c)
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
	Fn3086(m, n, 1935, n)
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
	Fn5845(m, ab)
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
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bi = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	an = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bK = Fn2812(m, t, l, A, aq, B, R)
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
	Fn2813(m, e)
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
	b7 = Fn3098(m, c, d)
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
	ce = Fn3119(m, u, H, w)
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
	Fn5845(m, Y)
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
func Fn3283(m *base.Module, l0 int32) int32 {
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
	cB = Fn4447(m, k, 5, 16845851, 3377)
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
	p = 16861111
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
	dc = Fn1921(m, c)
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
	dh = Fn1916(m, q)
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
	ap = Fn8192(m, a9, 0, dk)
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
	dm = Fn5971(m, c)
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
	dr = *(*int32)(unsafe.Add(a, _consts[10]))
	L = dr
	N = f + 16
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16808520, N)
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
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	au = dw
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16852090, f)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = bh
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(bh)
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
	d4 = Fn1965(m)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d7 <= bl {
		aB = 0
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[14])))
	aB = d8
k:
	bn = aB
	goto j
H:
	ek = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[17]))
	bt = *(*int32)(unsafe.Add(a, _consts[18]))
	if bt != 0 {
		Y = bt
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[18]))
	if bB != 0 {
		aD = bB
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn7437(m, aE, aa, X)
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
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bn
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	bH = Fn8196(m, n, 61)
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
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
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
	fg = Fn8204(m, n, aI, aG)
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
	fM = *(*int32)(unsafe.Add(a, _consts[10]))
	af = fM
	goto bA
bB:
	bN = 0
	m.StepsLeft = b - 1
	Fn2345(m, af, 16831967, bN)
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
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fS = Fn8202(m, B)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, _consts[22]))
	aP = fS
	aQ = fT
	aR = fR
	goto bG
bH:
	m.StepsLeft = b - 1
	fV = Fn5881(m, aR, B, aP, aQ)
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
	f9 = *(*int32)(unsafe.Add(a, _consts[18]))
	if f9 == 0 {
		goto bK
	}
bL:
	goto T
bK:
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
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
	gf = Fn3158(m, C, l)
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
	Fn3155(m, d, 0)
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
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bt = Fn3673(m, v, s, ai)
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
	bx = Fn2502(m, 3355, d, 3356, w)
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
	*(*int32)(unsafe.Add(a, _consts[41])) = 0 - e>>1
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
	b1 = Fn4279(m, x, ar)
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
	Fn6581(m, n, V, aF)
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
	cU = Fn6455(m, f, 2135, X, aG)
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
func Fn3559(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, q, aE, aF, aG, aH, aI, h, B, C, D int32
	var E, aJ, aK, aL, aM, aN, aO, aP, g, aQ, ac, aR, aS, F, aT, c int32
	var ad, ae, w, aU, aV, af, G, d, aW, ag, aX, aY, r, aZ, ah, a0 int32
	var a1, ai, a2, H, a3, s, a4, a5, aj, I, ak, a6, a7, t, a8, i int32
	var a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, J, K int32
	var L, N, O, al, am, an, bm, bn, bo, bp, bq, br, bs, ao, bt, bu int32
	var P, Q, bv, bw, ap, x, R, S, T, bx, aq, by, bz, ar, bA, bB int32
	var bC, bD, bE, bF, bG, f, bH, bI, bJ, as, bK, U, bL, V, y, W int32
	var bM, bN, bO, at, au, z, A, bP, X, bQ, av, bR, aw, bS, Y, u int32
	var bT, bU, bV, bW, ax, bX, Z, bY, bZ, b0, aa, b1, ay, ab, b2, j int32
	var k, l, n, o, b3, b4, b5, b6, b7, b8, v, b9, ca, cb int32
	p = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	h = l0
	B = p
	C = p
	D = p
	E = p
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	g = p
h:
	aQ = m.G1
	ac = 0
	if base.B2i32(aQ == ac)|base.B2i32(g == ac) != 0 {
		goto i
	}
	F = C
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	c = D
l:
	ad = B
	ae = F
	w = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = m.G1
	if aU == 0 {
		goto n
	}
	G = ad
	d = ae
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	r = G
q:
	aZ = m.G1
	if r != 0 {
		goto r
	}
	ah = 1
s:
	if ah != 0 {
		goto t
	}
	s = r
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	t = w
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	U = d
y:
	bL = m.G1
	if bL == 0 {
		au = s
		z = U
		A = t
		goto z
	}
	V = s
	y = U
	W = t
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	at = y
C:
	au = V
	z = at
	A = W
z:
	bP = m.G1
	if bP != 0 {
		goto D
	}
	X = base.B2i32(z != 2)
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	Y = X
	u = z
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	Z = Y
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	aa = Z
M:
	b1 = m.G1
	if aa != 0 {
		goto N
	}
	ay = 1
O:
	if ay == 0 {
		ad = aa
		ae = u
		w = A
		goto m
	}
	ab = u
b:
	b2 = m.G1
	if b2 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h = aE
	B = aF
	C = aI
	D = aG
	E = aH
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = o
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto h
i:
	m.StepsLeft = b - 1
	aR = Fn3446(m, h)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = B
		k = C
		l = D
		n = E
		o = 0
		goto a
	}
	F = aR
	goto j
k:
	if F != 0 {
		c = h + 20
		goto l
	}
	m.StepsLeft = b
	return 2
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	G = base.B2i32(af == 0)
	d = af
	goto o
p:
	if G != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = base.B2i32(ag&31 == 11)
	if ag&31 == 11 {
		V = aX
		y = d
		W = w
		goto A
	}
c:
	aY = *(*int32)(unsafe.Add(a, _consts[54]))
	r = aY
	goto q
r:
	ah = aZ
	goto s
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	H = r
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
T:
	s = H
	goto u
Q:
	m.StepsLeft = b - 1
	a1 = Fn6292(m, 16884899, 4)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a2 = m.G1
	if a2 == ai {
		j = r
		k = d
		l = c
		n = w
		o = ai
		goto a
	}
	H = a1
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[54])) = H
	goto T
v:
	a5 = m.G0
	aj = 16
	I = a5 - aj
	m.G0 = I
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	a7 = Fn6940(m, a6)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + aj
	t = base.B2i32(a7 != 0)
	goto w
x:
	i = 0
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	J = d
	K = s
	L = i
	N = i
	O = t
	al = i
	am = i
	an = i
V:
	bm = m.G1
	if bm == 2 {
		goto W
	}
	ao = i
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	x = O
	R = al
	S = am
	T = an
Z:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(ao == aq) != 0 {
		goto aa
	}
	ar = x
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		j = s
		k = d
		l = c
		n = t
		o = 2
		goto a
	}
	U = as
	goto y
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = be
	K = bf
	L = bg
	N = bh
	O = bi
	al = bl
	am = bj
	an = bk
	goto V
ad:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	as = 0
	goto d
W:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = bs
	goto X
Y:
	bu = m.G0
	P = bu - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	bv = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	if O != 0 {
		goto ae
	}
	ap = 0
af:
	x = ap
	R = bw
	S = P
	T = Q
	goto Z
ae:
	ap = 3
	goto af
aa:
	m.StepsLeft = b - 1
	by = Fn7121(m, T, J, K, L, N, x, R)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ad
	}
	ar = by
	goto ab
ac:
	m.G0 = S + 16
	as = ar
	goto d
B:
	m.StepsLeft = b - 1
	bN = Fn3506(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = V
		k = y
		l = c
		n = W
		o = 3
		goto a
	}
	at = bN
	goto C
D:
	X = au
	goto E
F:
	if X != 0 {
		ab = z
		goto b
	}
	av = 2
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bR+41))))
	bS = base.B2i32(aw == 255)
	if aw == 255 {
		ab = av
		goto b
	}
	Y = bS
	u = av
	goto G
H:
	m.StepsLeft = b - 1
	Fn3449(m, h)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = Y
		k = u
		l = c
		n = A
		o = 4
		goto a
	}
	goto I
J:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bW + 41
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bX)
	Z = ax
	goto K
L:
	m.StepsLeft = b - 1
	bZ = Fn3446(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = Z
		k = u
		l = c
		n = A
		o = 5
		goto a
	}
	aa = bZ
	goto M
N:
	ay = b1
	goto O
P:
	m.StepsLeft = b
	return ab
}
func Fn3560(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aV, aW, aX, aY, aZ, v, a0, a1, a2, a3, a4, j, J, K, L int32
	var N, a5, a6, a7, a8, a9, ba, bb, h, bc, ap, bd, be, O, bf, d int32
	var aq, ar, C, bg, bh, as, P, e, bi, at, bj, bk, w, bl, au, bm int32
	var bn, av, bo, Q, bp, x, bq, br, aw, R, ax, bs, bt, y, bu, k int32
	var bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, S, T int32
	var U, V, W, ay, az, aA, bI, bJ, bK, bL, bM, bN, bO, aB, bP, bQ int32
	var X, Y, bR, bS, aC, D, Z, aa, ab, bT, aD, bU, bV, aE, bW, bX int32
	var bY, bZ, b0, b1, b2, g, b3, b4, b5, aF, b6, ac, b7, ad, E, ae int32
	var b8, aG, b9, ca, cb, cc, cd, ce, cf, c, cg, ch, ci, cj, ck, cl int32
	var cm, i, cn, af, co, cp, aH, aI, aJ, ag, cq, aK, cr, cs, z, ct int32
	var F, cu, cv, aL, cw, ah, cx, l, cy, cz, cA, aM, cB, cC, G, cD int32
	var cE, cF, ai, cG, cH, cI, cJ, aj, cK, cL, cM, n, o, cN, cO, cP int32
	var cQ, cR, aN, cS, cT, cU, cV, cW, aO, cX, aP, aQ, H, I, cY, ak int32
	var cZ, aR, c0, aS, c1, al, A, c2, c3, c4, c5, aT, c6, am, c7, c8 int32
	var c9, an, da, aU, ao, db, p, q, r, s, t, dc, dd, de, df, dg int32
	var dh, B, di, dj, dk int32
	u = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	j = l0
	J = u
	K = u
	L = u
	N = u
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	h = u
k:
	bc = m.G1
	ap = 0
	if base.B2i32(bc == ap)|base.B2i32(h == ap) != 0 {
		goto l
	}
	O = K
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	d = L
o:
	aq = J
	ar = O
	C = N
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto q
	}
	P = aq
	e = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	w = P
t:
	bl = m.G1
	if w != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
	x = w
x:
	bq = m.G1
	if bq == 0 {
		goto y
	}
	y = C
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	ac = e
B:
	b7 = m.G1
	if b7 == 0 {
		aQ = x
		H = ac
		I = y
		goto C
	}
	ad = x
	E = ac
	ae = y
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	aP = E
F:
	aQ = ad
	H = aP
	I = ae
C:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	ak = base.B2i32(H != 2)
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	al = ak
	A = H
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	am = al
N:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	an = am
P:
	da = m.G1
	if an != 0 {
		goto Q
	}
	aU = 1
R:
	if aU == 0 {
		aq = an
		ar = A
		C = I
		goto p
	}
	ao = A
d:
	db = m.G1
	if db == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = a0
	J = a1
	K = a4
	L = a2
	N = a3
	goto i
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = t
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = bb
	goto k
l:
	m.StepsLeft = b - 1
	bd = Fn3446(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		p = J
		q = K
		r = L
		s = N
		t = 0
		goto a
	}
	O = bd
	goto m
n:
	if O != 0 {
		d = j + 20
		goto o
	}
	m.StepsLeft = b
	return 2
q:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	P = base.B2i32(as == 0)
	e = as
	goto r
s:
	if P != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = base.B2i32(at&31 == 11)
	if at&31 == 11 {
		ad = bj
		E = e
		ae = C
		goto D
	}
e:
	bk = *(*int32)(unsafe.Add(a, _consts[55]))
	w = bk
	goto t
u:
	au = bl
	goto v
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	Q = w
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
W:
	x = Q
	goto x
T:
	m.StepsLeft = b - 1
	bn = Fn6292(m, 16851931, 7)
	a = m.M
	b = m.StepsLeft
	av = 1
	bo = m.G1
	if bo == av {
		p = w
		q = e
		r = d
		s = C
		t = av
		goto a
	}
	Q = bn
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[55])) = Q
	goto W
y:
	br = m.G0
	aw = 16
	R = br - aw
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bt = Fn6940(m, bs)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + aw
	y = base.B2i32(bt != 0)
	goto z
A:
	k = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	S = e
	T = x
	U = k
	V = k
	W = y
	ay = k
	az = k
	aA = k
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	aB = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	D = W
	Z = ay
	aa = az
	ab = aA
ac:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(aB == aD) != 0 {
		goto ad
	}
	aE = D
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		p = x
		q = e
		r = d
		s = y
		t = 2
		goto a
	}
	ac = aF
	goto B
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 32
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	S = bA
	T = bB
	U = bC
	V = bD
	W = bE
	ay = bH
	az = bF
	aA = bG
	goto Y
ag:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	aF = 0
	goto f
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto aa
ab:
	bQ = m.G0
	X = bQ - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	bR = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	if W != 0 {
		goto ah
	}
	aC = 0
ai:
	D = aC
	Z = bS
	aa = X
	ab = Y
	goto ac
ah:
	aC = 3
	goto ai
ad:
	m.StepsLeft = b - 1
	bU = Fn7121(m, ab, S, T, U, V, D, Z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ag
	}
	aE = bU
	goto ae
af:
	m.G0 = aa + 16
	aF = aE
	goto f
E:
	aG = 0
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	c = E
ak:
	cg = m.G1
	if cg == 2 {
		goto al
	}
	i = aG
am:
	cn = m.G1
	if cn != 0 {
		goto an
	}
	af = base.B2i32(c == 0)
ao:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ap
	}
	if af != 0 {
		l = c
		goto c
	}
	if c&3 != 0 {
		l = c
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&2048 != 0 {
		l = c
		goto c
	}
	aI = base.B2i32(aH&16415 != 16389)
aq:
	if aI != 0 {
		goto ar
	}
	aJ = 1
as:
	ag = 0
	cq = m.G1
	if base.B2i32(cq == ag)|base.B2i32(i == ag) != 0 {
		goto at
	}
	aK = ag
au:
	if aK != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	F = c
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 1) != 0 {
		goto az
	}
	ah = F
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	l = ah
c:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 2) != 0 {
		goto aC
	}
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aM = l
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	G = aM
aH:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 3) != 0 {
		goto aI
	}
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
	ai = G
aL:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 4) != 0 {
		goto aM
	}
aN:
	cI = m.G1
	if cI == 0 {
		goto aO
	}
	aj = ai
aP:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 5) != 0 {
		goto aQ
	}
aR:
	cM = m.G1
	if cM == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		p = ad
		q = E
		r = d
		s = ae
		t = 3
		goto a
	}
	aP = aO
	goto F
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	c = cf
	goto ak
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = o
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aN
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = n
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aN
	aO = 0
	goto g
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	i = cm
	goto am
an:
	af = aG
	goto ao
ap:
	aI = af
	goto aq
ar:
	aJ = co
	goto as
at:
	aK = aJ
	goto au
av:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = c
		o = 0
		goto b
	}
	goto aw
ax:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if z == 0 {
		aM = z
		goto aF
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ct < 0 {
		ai = z
		goto aL
	}
	F = z
	goto ay
az:
	m.StepsLeft = b - 1
	cv = Fn3401(m, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cw = m.G1
	if cw == aL {
		n = F
		o = aL
		goto b
	}
	ah = cv
	goto aA
aB:
	aO = ah
	goto g
aC:
	m.StepsLeft = b - 1
	Fn2455(m, l)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = l
		o = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cC = *(*int32)(unsafe.Add(a, _consts[21]))
	G = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = G
		o = 3
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		n = ai
		o = 4
		goto b
	}
	goto aN
aO:
	cJ = *(*int32)(unsafe.Add(a, _consts[21]))
	aj = cJ
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		n = aj
		o = 5
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ak = aQ
	goto H
I:
	if ak != 0 {
		ao = H
		goto d
	}
	aR = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c0+41))))
	c1 = base.B2i32(aS == 255)
	if aS == 255 {
		ao = aR
		goto d
	}
	al = c1
	A = aR
	goto J
K:
	m.StepsLeft = b - 1
	Fn3449(m, j)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		p = al
		q = A
		r = d
		s = I
		t = 4
		goto a
	}
	goto L
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = c5 + 41
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(c6)
	am = aT
	goto N
O:
	m.StepsLeft = b - 1
	c8 = Fn3446(m, j)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = am
		q = A
		r = d
		s = I
		t = 5
		goto a
	}
	an = c8
	goto P
Q:
	aU = da
	goto R
S:
	m.StepsLeft = b
	return ao
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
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
	br = Fn3673(m, v, s, 128)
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
	bv = Fn2502(m, 3357, d, 3356, w)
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
	*(*int32)(unsafe.Add(a, _consts[41])) = 0 - e>>1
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
	bZ = Fn4279(m, x, aq)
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
	Fn6581(m, n, V, aE)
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
	cS = Fn6455(m, f, 2328, X, 2)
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
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, g, h, e int32
	var i, j, F, aj, ak, al, am, an, ao, ap, o, aq, ar, G, as, x int32
	var c, at, au, H, k, I, J, av, K, L, aw, ax, y, N, O, P int32
	var ay, az, aA, aB, p, q, r, aC, z, aD, aE, l, aF, Q, R, S int32
	var s, T, aG, aH, aI, t, u, A, aJ, U, aK, aL, v, aM, V, W int32
	var X, n, aN, B, C, D, E, aO, aP, aQ, aR, aS, aT, f, aU, aV int32
	var aW int32
	w = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	g = l0
	h = l1
	e = l2
	i = l3
	j = l4
	F = w
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	o = w
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	x = w
	c = F
h:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto i
	}
	if x != 0 {
		S = h
		s = e
		T = j
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+16)))
	k = H
	I = base.B2i32(H == 0)
k:
	if I != 0 {
		goto l
	}
	J = 1
m:
	if J != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	p = k
	q = e
	r = j
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	l = p
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	S = l
	s = q
	T = r
j:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	t = S
	u = s
	A = T
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	v = t
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	X = u
z:
	n = X
a:
	aN = m.G1
	if aN == 0 {
		goto A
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
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = ad
	h = ae
	e = af
	i = ag
	j = ah
	F = ai
	goto d
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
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
	o = ap
	goto f
g:
	ar = m.G0
	G = ar - 32
	m.G0 = G
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	x = base.B2i32(as != 37)
	c = G
	goto h
i:
	k = h
	I = x
	goto k
l:
	J = at
	goto m
n:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(o == K) != 0 {
		goto B
	}
C:
	ax = m.G1
	if ax == 0 {
		goto D
	}
	goto o
B:
	L = 0
	m.StepsLeft = b - 1
	Fn3797(m, g, k, i, L, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		B = k
		C = e
		D = j
		E = L
		goto b
	}
	goto C
D:
	y = k
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 8
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if O != 37 {
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if P != 0 {
		y = P
		goto E
	}
	n = N
	goto a
F:
	if O == 42 {
		n = N
		goto a
	}
	n = 40
	goto a
p:
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	p = az
	q = 8
	r = aA
	goto q
r:
	z = 1
	m.StepsLeft = b - 1
	aD = Fn3770(m, g, r, p, 7, z, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == z {
		B = p
		C = q
		D = r
		E = z
		goto b
	}
	l = aD
	goto s
t:
	Q = i + 12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = R
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(R+4))) = l
	n = q
	goto a
u:
	aH = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	t = aH
	u = aI
	A = c + 16
	goto v
w:
	U = 1
	m.StepsLeft = b - 1
	aK = Fn3770(m, g, u, t, 16, U, A)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == U {
		B = t
		C = u
		D = A
		E = 2
		goto b
	}
	v = aK
	goto x
y:
	V = i + 12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(W+4))) = v
	X = 0
	goto z
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	N = 16884118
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
	bR = Fn4020(m, p)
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
	bT = Fn2344(m, S, T, w, -1, aA, N, q)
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
	Fn2819(m, p, h)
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
	Fn2513(m, h)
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
	Fn3776(m, g, C, D, ae, af)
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
func Fn3999(m *base.Module, l0 int32) int32 {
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
	aH = Fn2944(m, 40)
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
	aP = Fn2944(m, 24)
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
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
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
	if a4&-2 != 17888848 {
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
	a7 = Fn1919(m, c)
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
	ba = *(*int32)(unsafe.Add(a, _consts[13]))
	if ba <= al {
		A = 0
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[14])))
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
	bg = Fn5818(m, p, j, q)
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
	bA = Fn5804(m, F, 18005720, U)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	L = b9
	goto aj
ak:
	ay = 0
	m.StepsLeft = b - 1
	Fn2345(m, L, 16831967, ay)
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
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	cf = Fn8202(m, r)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = cf
	ab = cg
	ac = ce
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn5881(m, ac, r, aa, ab)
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
	cy = Fn5821(m, ae, ad, s)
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
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, av, aw, ax, ay, az, q, aA, aB, aC, aD, z, r, f, g, aE int32
	var aF, aG, aH, aI, aJ, aK, d, aL, R, aM, aN, c, aO, A, aP, aQ int32
	var B, S, C, T, aR, U, V, aS, W, h, i, j, aT, aU, X, Y int32
	var D, Z, E, aa, ab, F, s, G, aV, ac, aW, aX, aY, aZ, a0, ad int32
	var a1, a2, t, ae, a3, a4, a5, a6, a7, a8, a9, af, ba, bb, u, bc int32
	var ag, H, bd, be, e, bf, ah, bg, ai, bh, bi, bj, bk, bl, bm, aj int32
	var bn, bo, bp, ak, al, bq, I, br, J, v, K, bs, bt, bu, am, an int32
	var ao, ap, L, bv, aq, N, O, P, bw, bx, w, by, bz, bA, ar, as int32
	var at, au, bB, bC, Q, bD, bE, bF, k, l, n, o, p, bG, bH, bI int32
	var bJ, bK, bL, x, bM, bN, bO int32
	y = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	z = l0
	r = l1
	f = y
	g = y
d:
	aE = m.G1
	if aE == 2 {
		goto e
	}
	d = y
f:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(d == R) != 0 {
		goto g
	}
	c = r
h:
	aO = m.G1
	if aO != 0 {
		goto i
	}
	A = base.B2i32(c&1 == 0)
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	h = A
	i = f
	j = g
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	F = h
	s = c
	G = i
n:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	I = F
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	J = I
	v = s
	K = G
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	am = j
t:
	an = J
	ao = v
	ap = K
	L = am
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	aq = an
	N = ao
	O = ap
	P = L
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	w = aq
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	ar = w
	as = N
	at = O
	au = P
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	Q = ar
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = aA
	r = aD
	f = aB
	g = aC
	goto d
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = p
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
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
	d = aK
	goto f
g:
	m.StepsLeft = b - 1
	aM = Fn4451(m, r)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		k = z
		l = r
		n = f
		o = g
		p = 0
		goto a
	}
	c = aM
	goto h
i:
	A = z
	goto j
k:
	if A == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(int32(uint32(T)>>13)&1 == 0)
	if int32(uint32(T)>>13)&1 == 0 {
		ar = aR
		as = c
		at = f
		au = g
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = U & 16384
	if V == 0 {
		goto J
	}
	W = int32(uint32(U)>>15) & 511
K:
	h = W
	i = V
	j = 1
	goto l
I:
	aQ = base.B2i32(c < 0)
	if c < 0 {
		aq = aQ
		N = c
		O = f
		P = g
		goto w
	}
	B = 1
	S = int32(uint32(c) >> (uint(B) % 32))
	C = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(S)))
	m.StepsLeft = b
	return (C-base.B2i32(uint32(S) < uint32(C*C)))<<(uint(B)%32) | B
J:
	aS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = aS
	goto K
m:
	switch h {
	case 0:
		an = h
		ao = c
		ap = i
		L = j
		goto u
	case 1:
	default:
		J = h
		v = c
		K = i
		goto r
	}
	if i != 0 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = aU
M:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	D = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(Y)))
	Z = D * D
	E = D - base.B2i32(uint32(Y) < uint32(Z))
	aa = base.B2i32(1073741823 < uint32(E))
	if aa == 0 {
		goto N
	}
	F = aa
	s = E
	G = Z
	goto n
L:
	X = c + 12
	goto M
N:
	ab = 1
	m.StepsLeft = b
	return E<<(uint(ab)%32) | ab
o:
	ac = 0
	aW = m.G1
	if aW == 2 {
		goto O
	}
	t = s
	ae = ac
P:
	a3 = m.G1
	if a3 == 2 {
		goto Q
	}
	af = ac
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	u = ae
T:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(af == ag) != 0 {
		goto U
	}
	e = u
V:
	bf = m.G1
	if bf == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 1
	bq = m.G1
	if bq == al {
		k = F
		l = s
		n = G
		o = j
		p = al
		goto a
	}
	I = ak
	goto p
O:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	t = a1
	ae = a2
	goto P
X:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = u
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ak = 0
	goto b
Q:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	af = a9
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	u = bb
	goto T
U:
	H = 1
	m.StepsLeft = b - 1
	bd = Fn1604(m, u, H, H)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == H {
		goto X
	}
	e = bd
	goto V
W:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah&16384 != 0 {
		goto Y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = t
	ai = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ai
	ak = e
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah&-16744449 | 32768
	ai = t
	goto Z
q:
	m.StepsLeft = b
	return I
s:
	m.StepsLeft = b - 1
	bt = Fn1696(m, v)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = J
		l = v
		n = K
		o = j
		p = 2
		goto a
	}
	am = bt
	goto t
v:
	m.StepsLeft = b
	return L
x:
	bx = *(*int32)(unsafe.Add(a, _consts[57]))
	w = bx
	goto y
z:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16945953, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = w
		l = N
		n = O
		o = P
		p = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bC = *(*int32)(unsafe.Add(a, _consts[57]))
	Q = bC
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16945953, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = Q
		l = as
		n = at
		o = au
		p = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4535(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, t, u, v, w, x, y, z, c, A, B, C, D, E, F, G int32
	var l, H, I, J, n, o, K, L, N, i, j, O, P, Q, R, g int32
	var h, S, T, U, V, W, e, f, X, Y, p, Z, aa, ab, ac, ad int32
	var k, ae, q, r, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap int32
	var aq int32
	b = l1
	t = m.G1
	if t == 2 {
		goto a
	}
	c = l0
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	k = c
f:
	ae = m.G1
	q = 0
	if base.B2i32(ae == q)|base.B2i32(l == q) != 0 {
		goto g
	}
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = z
	goto b
j:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + s
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + s
	m.StepsLeft = d
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	if uint32(b) <= 127 {
		goto k
	}
	if uint32(b) <= 2047 {
		goto l
	}
	if uint32(b) <= 65535 {
		goto m
	}
	if uint32(b) <= 2097151 {
		goto n
	}
	if uint32(b) <= 67108863 {
		goto o
	}
	if 0 <= b {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	k = ad
	goto f
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	m.StepsLeft = d
	return 1
l:
	I = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(I)
	J = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(J)
	m.StepsLeft = d
	return 2
m:
	n = 63
	o = 128
	K = b&n | o
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(K)
	L = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	N = int32(uint32(b)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(N)
	m.StepsLeft = d
	return 3
n:
	i = 63
	j = 128
	O = b&i | j
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(O)
	P = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	Q = int32(uint32(b)>>6)&i | j
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(Q)
	R = int32(uint32(b)>>12)&i | j
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(R)
	m.StepsLeft = d
	return 4
o:
	g = 63
	h = 128
	S = b&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(S)
	T = int32(uint32(b)>>24) | 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	U = int32(uint32(b)>>6)&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(U)
	V = int32(uint32(b)>>12)&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(V)
	W = int32(uint32(b)>>18)&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(W)
	m.StepsLeft = d
	return 5
p:
	e = 63
	f = 128
	X = b&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(X)
	Y = int32(uint32(b)>>30) | 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	p = 6
	Z = int32(uint32(b)>>(uint(p)%32))&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(Z)
	aa = int32(uint32(b)>>12)&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(aa)
	ab = int32(uint32(b)>>18)&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(ab)
	ac = int32(uint32(b)>>24)&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ac)
	m.StepsLeft = d
	return p
g:
	r = 0
	m.StepsLeft = d - 1
	Fn2345(m, k, 16865514, r)
	a = m.M
	d = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, S, T, A, B, U, V, g, j, C, W, k, D, E int64
	var X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, h, q, r, l int32
	var s, t, ai, aj, ak, al, am, an, ao, u, ap, i, aq, F, G, ar int32
	var n, v, o, as, H, at, au, b, av, w, I, aw, J, ax, p, x int32
	var y, ay, az, K, aA, c, aB, L, aC, N, O, P, Q, R, aD, aE int32
	var aF, aG, aH, aI, f, aJ, aK, aL int32
	z = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	h = l0
	q = l1
	r = l2
	l = l3
	s = l4
	t = l5
	A = z
	B = z
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	u = 0
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	n = r
	v = s
	o = t
	g = A
	j = B
h:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(u == H) != 0 {
		goto i
	}
	b = n
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	p = h
	x = l
	y = o
	k = g
l:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(u == 1) != 0 {
		goto m
	}
	c = y
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 40
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = *(*int64)(unsafe.Add(a, uint32(e)+24))
	T = *(*int64)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ac
	q = ah
	r = ad
	l = ae
	s = af
	t = ag
	A = S
	B = T
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 40
	m.StepsLeft = d
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = ao
	goto f
g:
	U = *(*int64)(unsafe.Add(a, uint32(t+8)))
	V = *(*int64)(unsafe.Add(a, uint32(s)))
	i = r
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if i == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq&32512 != 4608 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if F != 0 {
		i = F
		goto p
	}
b:
	G = h + 204
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	n = ar
	v = G
	o = i
	g = V
	j = U
	goto h
i:
	m.StepsLeft = d - 1
	at = Fn4221(m, n, 20, 40)
	a = m.M
	d = m.StepsLeft
	au = m.G1
	if au == 1 {
		N = h
		O = n
		P = l
		Q = o
		E = g
		R = 0
		goto a
	}
	b = at
	goto j
k:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	*(*int64)(unsafe.Add(a, uint32(b+12))) = j
	*(*int64)(unsafe.Add(a, uint32(b+4))) = g
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	w = h + 208
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw&32767 | base.I32_wrap_i64(g)<<15
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	W = *(*int64)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	p = w
	x = ax
	y = J
	k = W
	goto l
m:
	m.StepsLeft = d - 1
	az = Fn4221(m, x, 19, 36)
	a = m.M
	d = m.StepsLeft
	K = 1
	aA = m.G1
	if aA == K {
		N = p
		O = b
		P = x
		Q = y
		E = k
		R = K
		goto a
	}
	c = az
	goto n
o:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = D
	*(*int64)(unsafe.Add(a, uint32(c+12))) = D
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4864
	*(*int64)(unsafe.Add(a, uint32(c+12))) = j
	*(*int64)(unsafe.Add(a, uint32(c+4))) = k
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = L
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC&32767 | base.I32_wrap_i64(k)<<15
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	m.StepsLeft = d
	return c
}
func Fn4704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bW, bX, bY, bZ, b0, l, b1, b2, b3, b4, b5, b6, b7, n, i int32
	var o, ab, aQ, ac, aR, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, aS int32
	var ch, aT, ad, aU, ci, k, ae, cj, aV, ck, cl, C, cm, H, cn, aW int32
	var co, aX, I, af, cp, p, cq, cr, cs, ct, cu, e, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, c, D, ag, J, ah, aY, aZ, a0, ai, cE, cF int32
	var cG, cH, cI, cJ, cK, aj, cL, cM, a1, cN, cO, cP, a2, a3, cQ, cR int32
	var K, L, ak, al, cS, a4, cT, cU, a5, cV, a6, cW, cX, a7, cY, cZ int32
	var c0, N, am, an, ao, c1, c2, a8, c3, a9, c4, ba, bb, bc, bd, be int32
	var c5, c6, c7, c8, c9, da, f, db, dc, dd, bf, de, ap, aq, df, ar int32
	var dg, dh, di, dj, dk, as, dl, dm, dn, E, bg, bh, do, dp, dq, dr int32
	var ds, dt, du, at, dv, dw, dx, dy, O, P, au, dz, bi, dA, dB, F int32
	var dC, dD, dE, bj, bk, dF, dG, bl, dH, dI, bm, bn, dJ, dK, dL, dM int32
	var dN, dO, av, dP, dQ, dR, bo, dS, Q, dT, dU, dV, y, z, A, dW int32
	var dX, dY, aw, dZ, ax, d0, d1, bp, ay, bq, d2, R, d3, d4, d5, d6 int32
	var d7, d8, br, d9, ea, S, az, eb, ec, ed, ee, ef, eg, eh, ei, bs int32
	var ej, ek, bt, el, em, en, eo, ep, eq, er, bu, es, et, eu, bv, ev int32
	var T, ew, aA, ex, ey, ez, eA, eB, aB, eC, eD, eE, q, bw, bx, eF int32
	var eG, eH, eI, eJ, eK, eL, aC, eM, eN, by, aD, U, eO, eP, V, eQ int32
	var bz, eR, eS, aE, eT, eU, W, eV, bA, eW, eX, aF, eY, bB, bC, bD int32
	var bE, eZ, e0, e1, e2, e3, e4, aG, e5, e6, e7, e8, e9, fa, r, fb int32
	var fc, fd, fe, ff, g, fg, fh, fi, fj, fk, fl, fm, fn, fo, d, G int32
	var aH, X, aI, bF, bG, bH, aJ, fp, fq, fr, fs, ft, fu, fv, aK, fw int32
	var fx, bI, fy, fz, fA, bJ, bK, fB, fC, Y, Z, aL, aM, fD, bL, fE int32
	var fF, bM, fG, bN, fH, fI, bO, fJ, fK, fL, aa, aN, aO, aP, fM, fN int32
	var bP, fO, bQ, fP, bR, bS, bT, bU, bV, fQ, fR, fS, fT, fU, fV, h int32
	var fW, fX, fY, fZ, f0, s, t, u, v, w, f1, f2, f3, f4, f5, f6 int32
	var x, f7, f8, f9 int32
	_ = dG
	B = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	n = l0
	i = l1
	o = l2
	ab = B
	aQ = B
	ac = B
	aR = B
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	j = B
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	k = aQ
	ae = aR
r:
	cj = m.G1
	aV = 0
	if base.B2i32(cj == aV)|base.B2i32(j == aV) != 0 {
		goto s
	}
	C = ab
t:
	cm = m.G1
	if cm != 0 {
		goto u
	}
	H = base.B2i32(C == 0)
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	I = C
	af = H
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	ap = I
	aq = af
A:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	Q = i
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	y = o
	z = ap
	A = aq
E:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	aw = Q
G:
	dZ = m.G1
	if dZ != 0 {
		goto H
	}
	ax = base.B2i32(aw != 2)
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	R = ax
K:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	T = R
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
Q:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
b:
	f0 = m.G1
	if f0 == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 28
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = b1
	i = b7
	o = b2
	ab = b3
	aQ = b4
	ac = b5
	aR = b6
	goto n
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = w
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ae
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto p
q:
	cg = m.G0
	aS = cg - 32
	m.G0 = aS
	ch = m.G0
	aT = 16
	ad = ch - aT
	m.G0 = ad
	aU = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aU
	ci = *(*int32)(unsafe.Add(a, uint32(aU+76)))
	m.G0 = ad + aT
	k = aS
	ae = ci
	goto r
s:
	m.StepsLeft = b - 1
	ck = Fn4710(m, n, i, o)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		s = i
		t = o
		u = ab
		v = ac
		w = 0
		goto a
	}
	C = ck
	goto t
u:
	H = ac
	goto v
w:
	if H != 0 {
		ap = C
		aq = H
		goto A
	}
	aW = 4
	co = *(*int32)(unsafe.Add(a, uint32(i+aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(co+aW)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	I = k + 16
	af = aX
	goto x
y:
	p = 0
	cq = m.G1
	if cq == 2 {
		goto U
	}
	c = n
	D = p
	ag = 16943611
	J = I
	ah = p
	aY = p
	aZ = p
	a0 = p
	ai = p
V:
	cE = m.G1
	if cE == 2 {
		goto W
	}
	aj = p
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	K = D
	L = aY
	ak = aZ
	al = a0
Z:
	cS = m.G1
	a4 = 0
	if base.B2i32(cS == a4)|base.B2i32(aj == a4) != 0 {
		goto aa
	}
	a5 = K
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	N = c
	am = a5
	an = ah
	ao = ai
ad:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(aj == 1) != 0 {
		goto ae
	}
	a9 = N
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
c:
	bf = 1
	de = m.G1
	if de == bf {
		s = i
		t = o
		u = I
		v = af
		w = bf
		goto a
	}
	goto z
U:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 36
	cu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cv
	D = cD
	ag = cw
	J = cx
	ah = cy
	aY = cz
	aZ = cA
	a0 = cB
	ai = cC
	goto V
d:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = be
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bd
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 36
	goto c
W:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aj = cK
	goto X
Y:
	cM = m.G0
	a1 = cM - 16
	m.G0 = a1
	if D != 0 {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cP = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a2 = cO - cP
	a3 = c + 144
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	cR = *(*int32)(unsafe.Add(a, uint32(c+180)))
	K = cR
	L = a1
	ak = a2
	al = cQ
	goto Z
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a2 = cN
	a3 = D + 8
	goto ai
aa:
	m.StepsLeft = b - 1
	cT = Fn3384(m, K)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ba = c
		bb = K
		bc = ah
		bd = ai
		be = 0
		goto d
	}
	a5 = cT
	goto ab
ac:
	a6 = c + 240
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cX = cW | 4096
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	a7 = c + 260
	cY = *(*int32)(unsafe.Add(a, uint32(a7)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+152)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	N = c0
	am = a7
	an = cY
	ao = cZ
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn2344(m, an, ao, al, ak, N, ag, J)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c3 = m.G1
	if c3 == a8 {
		ba = N
		bb = am
		bc = an
		bd = ao
		be = a8
		goto d
	}
	a9 = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9
	m.G0 = L + 16
	goto c
B:
	ar = 0
	dg = m.G1
	if dg == 2 {
		goto aj
	}
	E = i
	bg = ar
	bh = ar
ak:
	do = m.G1
	if do == 2 {
		goto al
	}
	at = ar
am:
	dv = m.G1
	if dv == 0 {
		goto an
	}
	O = E
	P = bg
	au = bh
ao:
	dz = m.G1
	bi = 0
	if base.B2i32(dz == bi)|base.B2i32(at == bi) != 0 {
		goto ap
	}
	F = O
aq:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto ar
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	bj = dE & 48
as:
	if bj != 0 {
		goto at
	}
	bk = 1
au:
	if bk != 0 {
		goto av
	}
aw:
	dI = m.G1
	if dI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dS = m.G1
	if dS == 1 {
		s = i
		t = o
		u = ap
		v = aq
		w = 2
		goto a
	}
	Q = bo
	goto C
aj:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = dl
	bg = dn
	bh = dm
	goto ak
f:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bn
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bo = 0
	goto e
al:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = du
	goto am
an:
	dw = *(*int32)(unsafe.Add(a, uint32(E+12)))
	dx = *(*int32)(unsafe.Add(a, uint32(E+8)))
	dy = *(*int32)(unsafe.Add(a, uint32(E+4)))
	O = dy
	P = dw
	au = dx
	goto ao
ap:
	m.StepsLeft = b - 1
	dA = Fn6036(m, P, au, O)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bm = O
		bn = 0
		goto f
	}
	F = dA
	goto aq
ar:
	bj = P
	goto as
at:
	bk = dC
	goto au
av:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(at == 1) != 0 {
		goto ay
	}
az:
	goto aw
ay:
	m.StepsLeft = b - 1
	dG = Fn5895(m, F)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dH = m.G1
	if dH == bl {
		bm = F
		bn = bl
		goto f
	}
	goto az
ax:
	bo = F
	goto e
D:
	dU = *(*int32)(unsafe.Add(a, uint32(n+148)))
	dV = *(*int32)(unsafe.Add(a, uint32(n+144)))
	y = o & 255
	z = dU
	A = dV
	goto E
F:
	m.StepsLeft = b - 1
	dX = Fn5328(m, Q, y, z, A)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		s = Q
		t = y
		u = z
		v = A
		w = 3
		goto a
	}
	aw = dX
	goto G
H:
	ax = aw
	goto I
J:
	if ax != 0 {
		goto b
	}
	d1 = m.G0
	bp = 16
	ay = d1 - bp
	m.G0 = ay
	bq = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bq
	d2 = *(*int32)(unsafe.Add(a, uint32(bq+76)))
	m.G0 = ay + bp
	R = d2
	goto K
L:
	d4 = m.G1
	if d4 == 2 {
		goto aA
	}
	S = R
	az = 3601
aB:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto aC
	}
	bs = 0
aD:
	if base.B2i32(eb == 0)|base.B2i32(bs == 0) != 0 {
		goto aE
	}
	bt = S
aF:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		s = R
		t = y
		u = z
		v = A
		w = 4
		goto a
	}
	T = bv
	goto M
aA:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(br)))
	ea = *(*int32)(unsafe.Add(a, uint32(br)+4))
	S = d9
	az = ea
	goto aB
aH:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = az
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bv = 0
	goto g
aC:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bs = ei
	goto aD
aE:
	m.StepsLeft = b - 1
	ej = Fn6838(m, S, az, 2)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aH
	}
	bt = ej
	goto aF
aG:
	bv = bt
	goto g
N:
	aA = 0
	ex = m.G1
	if ex == 2 {
		goto aI
	}
	q = ae
	bw = aA
	bx = aA
aJ:
	eF = m.G1
	if eF == 2 {
		goto aK
	}
	aC = aA
aL:
	eM = m.G1
	if eM == 0 {
		goto aM
	}
	aD = bw
	U = bx
aN:
	eO = m.G1
	if eO == 0 {
		goto aO
	}
	V = aD
aP:
	eQ = m.G1
	bz = 0
	if base.B2i32(eQ == bz)|base.B2i32(aC == bz) != 0 {
		goto aQ
	}
	aE = V
aR:
	eT = m.G1
	if eT == 0 {
		goto aS
	}
	W = q
aT:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aC == 1) != 0 {
		goto aU
	}
aV:
	eX = m.G1
	if eX == 0 {
		goto aW
	}
	aF = W
h:
	eY = m.G1
	if eY == 0 {
		goto aX
	}
i:
	e8 = m.G1
	if e8 == 1 {
		s = T
		t = y
		u = z
		v = A
		w = 5
		goto a
	}
	goto O
aI:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aB)))
	eD = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	q = eC
	bw = eE
	bx = eD
	goto aJ
j:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bE
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = U
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto i
aK:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aC = eL
	goto aL
aM:
	eN = m.G0
	by = eN - 16
	m.G0 = by
	aD = base.B2i32(q == 2)
	U = by
	goto aN
aO:
	if aD != 0 {
		aF = q
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, _consts[59]))
	V = eP
	goto aP
aQ:
	m.StepsLeft = b - 1
	eR = Fn4428(m, q, V)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bC = q
		bD = V
		bE = 0
		goto j
	}
	aE = eR
	goto aR
aS:
	if aE != 0 {
		aF = q
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, _consts[8]))
	W = eU
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eW = m.G1
	if eW == bA {
		bC = W
		bD = aE
		bE = bA
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bB = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB+76))) = aF
	m.G0 = U + 16
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	goto Q
R:
	r = 0
	fb = m.G1
	if fb == 2 {
		goto aY
	}
	d = n
	G = r
	aH = 16960550
	X = k
	aI = r
	bF = r
	bG = r
	bH = r
	aJ = r
aZ:
	fp = m.G1
	if fp == 2 {
		goto a0
	}
	aK = r
a1:
	fw = m.G1
	if fw == 0 {
		goto a2
	}
	Y = G
	Z = bF
	aL = bG
	aM = bH
a3:
	fD = m.G1
	bL = 0
	if base.B2i32(fD == bL)|base.B2i32(aK == bL) != 0 {
		goto a4
	}
	bM = Y
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	aa = d
	aN = bM
	aO = aI
	aP = aJ
a7:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aK == 1) != 0 {
		goto a8
	}
	bQ = aa
a9:
	fP = m.G1
	if fP == 0 {
		goto ba
	}
k:
	fZ = m.G1
	if fZ == 1 {
		s = T
		t = y
		u = z
		v = A
		w = 6
		goto a
	}
	goto b
aY:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 36
	ff = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	fh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = fg
	G = fo
	aH = fh
	X = fi
	aI = fj
	bF = fk
	bG = fl
	bH = fm
	aJ = fn
	goto aZ
l:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bV
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bU
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	goto k
a0:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aK = fv
	goto a1
a2:
	fx = m.G0
	bI = fx - 16
	m.G0 = bI
	if G != 0 {
		goto bb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d+40)))
	fA = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bJ = fz - fA
	bK = d + 144
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(bK)))
	fC = *(*int32)(unsafe.Add(a, uint32(d+180)))
	Y = fC
	Z = bI
	aL = bJ
	aM = fB
	goto a3
bb:
	fy = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bJ = fy
	bK = G + 8
	goto bc
a4:
	m.StepsLeft = b - 1
	fE = Fn3384(m, Y)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bR = d
		bS = Y
		bT = aI
		bU = aJ
		bV = 0
		goto l
	}
	bM = fE
	goto a5
a6:
	bN = d + 240
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	fI = fH | 4096
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	bO = d + 260
	fJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	fK = *(*int32)(unsafe.Add(a, uint32(d+152)))
	fL = *(*int32)(unsafe.Add(a, uint32(d+156)))
	aa = fL
	aN = bO
	aO = fJ
	aP = fK
	goto a7
a8:
	m.StepsLeft = b - 1
	fN = Fn2344(m, aO, aP, aM, aL, aa, aH, X)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fO = m.G1
	if fO == bP {
		bR = aa
		bS = aN
		bT = aO
		bU = aP
		bV = bP
		goto l
	}
	bQ = fN
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bQ
	m.G0 = Z + 16
	goto k
S:
	m.G0 = k + 32
	goto T
}
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bD = Fn4710(m, j, k, x)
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
	V = 16943611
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
	cc = Fn3384(m, J)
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
	cl = Fn2344(m, ac, ad, aa, Z, L, V, I)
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
	cF = Fn4710(m, j, v, x)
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
	ah = 16943611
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
	dd = Fn3384(m, P)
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
	dm = Fn2344(m, ao, ap, am, al, R, ah, O)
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
	Fn4705(m, j, S, x)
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
func Fn4781(m *base.Module) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aQ = Fn4777(m, e, t)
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
	aY = Fn4777(m, u, v)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	H = a4
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16832027, 0)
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
func Fn5014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3033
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
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if ag != 0 {
		t = ag
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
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
	am = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	bl = Fn5017(m, f, h)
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
	Fn1409(m, d)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn2843(m, e)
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
	bV = Fn5754(m, l)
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
	bY = *(*int32)(unsafe.Add(a, _consts[60]))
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
	b1 = Fn2833(m, e)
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
	Fn4984(m, d)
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
func Fn5103(m *base.Module, l0 int32) {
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
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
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
	aY = Fn2800(m, H)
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
	F = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn2867(m, d, t)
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
	Fn2867(m, d, u)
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
	Fn2867(m, d, v)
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
	Fn4970(m, d, c)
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
	Fn2876(m, an, p)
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
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bq = Fn2800(m, N)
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
	L = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	if bp == 0 {
		goto am
	}
	goto ak
F:
	au = 1
	m.StepsLeft = b - 1
	Fn2876(m, au, x)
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
	av = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bA = Fn2800(m, S)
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
	R = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[19]))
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
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	if bE == q {
		goto av
	}
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(U+584)))
	if bG != 0 {
		l = q
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[61]))
	if bH != 0 {
		l = q
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	Fn2867(m, d, W)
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
func Fn5258(m *base.Module, l0 int32, l1 int32) {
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
	bg = Fn5222(m, D, E)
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
	bE = Fn4265(m, l, v, 3697)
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
	bL = Fn1671(m, d, v)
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
	bP = Fn4296(m, n, v)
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
	b5 = Fn6978(m, o, 3697, aF, L)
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
	ct = Fn4265(m, p, x, 3697)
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
	cA = Fn1671(m, f, x)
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
	cE = Fn4296(m, q, x)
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
	cU = Fn6978(m, r, 3697, aQ, i)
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
func Fn5394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aW, aX, aY, aZ, a0, l, a1, a2, a3, a4, a5, d, c, ai, aj int32
	var ak, a6, a7, a8, a9, ba, bb, bc, n, bd, J, K, be, g, bf, bg int32
	var bh, al, bi, bj, v, j, h, bk, am, w, bl, bm, bn, bo, bp, o int32
	var bq, br, bs, bt, bu, i, e, an, ao, x, bv, bw, bx, by, bz, bA int32
	var bB, y, bC, L, p, bD, z, bE, ap, aq, ar, N, O, bF, as, bG int32
	var bH, A, bI, bJ, bK, at, bL, P, bM, k, au, bN, av, aw, Q, ax int32
	var bO, B, R, S, bP, bQ, bR, ay, bS, az, bT, bU, T, aA, bV, bW int32
	var U, bX, aB, aC, q, bY, V, W, X, Y, Z, bZ, b0, b1, b2, b3 int32
	var b4, r, b5, b6, b7, C, b8, D, b9, ca, aa, cb, cc, aD, cd, s int32
	var ce, cf, cg, ab, ch, ci, cj, aE, ck, aF, E, cl, cm, aG, cn, aH int32
	var co, aI, cp, aJ, F, ac, ad, aK, cq, cr, aL, ae, aM, aN, cs, aO int32
	var ct, aP, af, ag, aQ, cu, cv, aR, ah, aS, aT, aU, aV, f, cw, G int32
	var H, I, cx, cy, cz, cA, cB, cC, t, cD, cE, cF int32
	u = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	d = l0
	c = l1
	ai = u
	aj = u
	ak = u
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	n = u
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	J = ai
	K = ak
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	v = J
	j = aj
	h = K
n:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(n == am) != 0 {
		goto o
	}
	D = v
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	aa = D
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	s = aa
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ab = j
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	aE = s
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	aV = h
z:
	f = aV
a:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = a1
	c = a5
	ai = a2
	aj = a3
	ak = a4
	goto h
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = I
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	m.StepsLeft = b
	return 0
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = bc
	goto j
k:
	J = base.B2i32(d == c)
	K = 6
	goto l
m:
	if J != 0 {
		f = K
		goto a
	}
	g = 0
	if c == g {
		f = g
		goto a
	}
	if c&3 != 0 {
		f = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 13 {
		f = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bg == 0 {
		f = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bh == 0 {
		f = g
		goto a
	}
	al = 12
	bi = *(*int32)(unsafe.Add(a, uint32(c+al)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+al)))
	v = bj
	j = bi
	h = g
	goto n
o:
	w = 0
	bl = m.G1
	if bl == 2 {
		goto B
	}
	i = v
	e = j
	an = w
	ao = w
	x = w
C:
	bv = m.G1
	if bv == 2 {
		goto D
	}
	y = w
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	L = an
	p = ao
G:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	z = L
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	O = z
K:
	bF = m.G1
	as = 0
	if base.B2i32(bF == as)|base.B2i32(y == as) != 0 {
		goto L
	}
	A = O
M:
	bI = m.G1
	if bI|A == 0 {
		goto N
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	P = i
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	k = P
	au = A
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	B = au
	R = p
	S = x
T:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(y == 2) != 0 {
		goto U
	}
	ay = R
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	aC = B
X:
	q = aC
c:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		G = v
		H = j
		I = 0
		goto b
	}
	D = C
	goto p
B:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = bq
	e = bu
	an = br
	ao = bs
	x = bt
	goto C
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = Z
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	C = 0
	goto d
D:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto E
F:
	L = 6
	p = base.B2i32(i == e)
	goto G
H:
	if p != 0 {
		q = L
		goto c
	}
	z = base.B2i32(e == 0)
	goto I
J:
	if z != 0 {
		N = z
		goto f
	}
	ap = e & 3
	if ap != 0 {
		N = ap
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = base.B2i32(aq&31 == 5)
	if aq&31 == 5 {
		k = i
		au = ar
		goto R
	}
	N = ar
f:
	O = N
	goto K
L:
	m.StepsLeft = b - 1
	bG = Fn7087(m, e, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		V = i
		W = O
		X = p
		Y = x
		Z = 0
		goto e
	}
	A = bG
	goto M
N:
	C = 0
	goto d
O:
	m.StepsLeft = b - 1
	bK = Fn1474(m, e, i)
	a = m.M
	b = m.StepsLeft
	at = 1
	bL = m.G1
	if bL == at {
		V = i
		W = A
		X = p
		Y = x
		Z = at
		goto e
	}
	P = bK
	goto P
Q:
	C = P
	goto d
S:
	av = 0
	aw = 12
	Q = *(*int32)(unsafe.Add(a, uint32(k+aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(e+aw)))
	bO = base.B2i32(Q != ax)
	if Q != ax {
		q = av
		goto c
	}
	B = av
	R = bO
	S = Q
	goto T
U:
	m.StepsLeft = b - 1
	bQ = Fn5993(m, k, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		V = k
		W = B
		X = R
		Y = S
		Z = 2
		goto e
	}
	ay = bQ
	goto V
W:
	if ay == 0 {
		q = B
		goto c
	}
	az = k + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bT&32 != 0 {
		goto Z
	}
	T = az
aa:
	aA = e + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bV&32 != 0 {
		goto ab
	}
	U = aA
ac:
	if U == T {
		q = 6
		goto c
	}
	m.StepsLeft = b - 1
	bX = Fn8008(m, T, U, S)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto ad
	}
	aB = 6
ae:
	aC = aB
	goto X
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	T = bU
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	U = bW
	goto ac
ad:
	aB = 0
	goto ae
Y:
	C = q
	goto d
q:
	ca = base.B2i32(D == 0)
	if D == 0 {
		f = h
		goto a
	}
	aa = ca
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn5373(m, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cd = m.G1
	if cd == aD {
		G = aa
		H = j
		I = aD
		goto b
	}
	s = cc
	goto t
u:
	m.StepsLeft = b - 1
	cf = Fn5373(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		G = s
		H = j
		I = 2
		goto b
	}
	ab = cf
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn5331(m, s, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		G = s
		H = ab
		I = 3
		goto b
	}
	aE = ci
	goto x
y:
	if aE == 0 {
		f = h
		goto a
	}
	aF = 28
	E = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	cl = *(*int32)(unsafe.Add(a, uint32(c+aF)))
	if E != cl {
		f = h
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = cm & 8192
	if aG != 0 {
		goto af
	}
	aH = d + 36
ag:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = co & 8192
	if aI != 0 {
		goto ah
	}
	aJ = c + 36
ai:
	F = E << 2
	if F != 0 {
		goto aj
	}
ak:
	aN = 0
al:
	if aN != 0 {
		f = h
		goto a
	}
	if aG != 0 {
		goto am
	}
	aO = E<<2 + d + 36
an:
	if aI != 0 {
		goto ao
	}
	aP = c + E<<2 + 36
ap:
	if F != 0 {
		goto aq
	}
ar:
	aT = 0
as:
	if aT != 0 {
		goto at
	}
	aU = 6
au:
	aV = aU
	goto z
af:
	cn = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aH = cn
	goto ag
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aJ = cp
	goto ai
aj:
	ac = aH
	ad = aJ
	aK = F
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aL = cq - cr
	if aL != 0 {
		aN = aL
		goto al
	}
	ae = 1
	aM = aK - ae
	if aM != 0 {
		ac = ac + ae
		ad = ad + ae
		aK = aM
		goto av
	}
	goto ak
am:
	cs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aO = cs
	goto an
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aP = ct
	goto ap
aq:
	af = aO
	ag = aP
	aQ = F
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aR = cu - cv
	if aR != 0 {
		aT = aR
		goto as
	}
	ah = 1
	aS = aQ - ah
	if aS != 0 {
		af = af + ah
		ag = ag + ah
		aQ = aS
		goto aw
	}
	goto ar
at:
	aU = 0
	goto au
A:
	m.StepsLeft = b
	return f
}
func Fn5573(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Q = Fn8196(m, c, P)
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
	Fn5574(m, 16837421, v, c, T)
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
	Fn5574(m, 16837421, x, c, y)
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
	W = Fn8196(m, I, V)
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
	Fn5574(m, 16837473, A, e, 0)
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
	Fn5574(m, 16837473, D, e, E)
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
	aS = *(*int32)(unsafe.Add(a, _consts[63]))
	K = aS
	aa = J
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16807747, j)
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
func Fn5594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, K, u, L, ab, ac, N, g, h, aK, aL, aM, aN, aO, aP, aQ int32
	var l, aR, ad, O, P, n, aS, ae, i, aT, aU, aV, aW, aX, o, aY int32
	var aZ, a0, a1, a2, Q, R, p, af, ag, a3, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, T, ah, bc, U, ai, v, bd, be, w, bf, aj, ak, bg int32
	var bh, V, bi, bj, bk, bl, W, bm, bn, al, bo, am, bp, an, ao, ap int32
	var bq, br, bs, bt, bu, bv, q, bw, bx, by, aq, bz, j, bA, k, bB int32
	var bC, ar, as, X, r, s, bD, x, Y, Z, bE, at, bF, bG, au, bH int32
	var av, bI, y, bJ, z, A, bK, bL, bM, aa, bN, t, B, C, D, bO int32
	var bP, bQ, E, F, G, H, I, J, bR, bS, bT, bU, bV, bW, e, bX int32
	var bY, bZ int32
	f = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	K = l1
	u = l2
	L = l3
	ab = f
	ac = f
	N = f
	g = f
	h = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	l = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	P = ab
	n = ac
j:
	aS = m.G1
	ae = 0
	if base.B2i32(aS == ae)|base.B2i32(l == ae) != 0 {
		goto k
	}
	j = N
l:
	bA = m.G1
	if bA != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	X = k
	r = g
	s = h
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	Z = X
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	au = Z
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	z = c
	A = au
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = z
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	t = aa
	B = A
	C = r
	D = s
b:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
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
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	K = aJ
	u = aC
	L = aD
	ab = aE
	ac = aF
	N = aG
	g = aH
	h = aI
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 36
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
	l = aQ
	goto h
i:
	ad = m.G0
	O = ad - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	P = ad
	n = O
	goto j
k:
	i = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	Q = i
	R = i
	p = 18003964
	af = i
	ag = i
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	S = i
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	U = af
	ai = i
	v = ag
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	w = Q
L:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(S == aj) != 0 {
		goto M
	}
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	V = w
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	W = v
R:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
	am = p
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		E = c
		F = P
		G = N
		H = g
		I = h
		J = 0
		goto a
	}
	j = aq
	goto l
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = aY
	R = aZ
	p = a0
	af = a2
	ag = a1
	goto F
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ap
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	aq = 0
	goto c
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = a9
	goto H
I:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ah
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(p+60))))
	U = T
	ai = base.B2i32(bc&2 == 0)
	v = ah
	goto J
K:
	if ai != 0 {
		V = Q
		goto P
	}
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	w = be
	goto L
M:
	ak = 0
	m.StepsLeft = b - 1
	Fn2345(m, w, 16887556, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		an = w
		ao = v
		ap = ak
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	W = bl
	goto R
S:
	m.StepsLeft = b - 1
	bn = Fn2823(m, W, V, 0, R, p, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bo = m.G1
	if bo == al {
		an = V
		ao = W
		ap = al
		goto d
	}
	am = bn
	goto T
U:
	m.G0 = U + 16
	aq = am
	goto c
m:
	k = P
	goto n
o:
	if k != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	if c&3 != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&31 != 12 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	X = as
	r = ar
	s = as
	goto p
q:
	x = X
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 18003900 {
		au = x
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto V
	}
	Z = Y
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, s, 18003900)
	a = m.M
	b = m.StepsLeft
	at = 1
	bF = m.G1
	if bF == at {
		E = c
		F = Z
		G = j
		H = r
		I = s
		J = at
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = c + 20
	if r&1 == 0 {
		goto W
	}
	y = av
X:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = u
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bJ
	A = j + 20
	goto x
W:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	y = bI
	goto X
y:
	m.StepsLeft = b - 1
	bL = Fn5596(m, z, 3336, K, u, L)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		E = z
		F = A
		G = j
		H = r
		I = s
		J = 2
		goto a
	}
	aa = bL
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn2372(m, t, 16818208)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = t
		F = B
		G = j
		H = C
		I = D
		J = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, n, u int32
	var J, o, p, X, Y, a9, ba, bb, bc, bd, be, bf, i, bg, bh, Z int32
	var bi, c, v, bj, aa, K, bk, bl, bm, bn, bo, w, bp, bq, br, bs int32
	var L, x, ab, ac, bt, bu, bv, bw, bx, by, bz, ad, bA, bB, N, ae int32
	var O, P, bC, af, ag, bD, bE, ah, bF, bG, bH, bI, bJ, bK, bL, y int32
	var bM, bN, bO, ai, bP, j, bQ, z, bR, bS, aj, bT, bU, bV, bW, bX int32
	var Q, bY, ak, bZ, b0, b1, b2, b3, b4, b5, al, b6, am, b7, A, b8 int32
	var an, ao, b9, ca, d, cb, ap, aq, ar, cc, as, cd, ce, cf, cg, ch int32
	var ci, cj, R, ck, cl, cm, S, at, cn, au, av, T, co, B, cp, cq int32
	var aw, cr, cs, ct, cu, cv, ax, cw, cx, C, ay, cy, cz, cA, cB, cC int32
	var cD, cE, az, cF, cG, D, cH, aA, U, cI, cJ, k, cK, aB, cL, aC int32
	var cM, cN, cO, cP, cQ, cR, aD, cS, cT, cU, aE, cV, aF, aG, V, cW int32
	var E, cX, cY, aH, cZ, c0, c1, c2, c3, aI, c4, c5, F, aJ, c6, c7 int32
	var c8, c9, da, db, dc, aK, dd, de, G, df, aL, W, dg, dh, l, di int32
	var aM, dj, aN, dk, dl, dm, dn, do, dp, aO, dq, dr, ds, aP, dt, aQ int32
	var aR, H, du, dv, aS, dw, dx, aT, aU, dy, q, r, s, dz, dA, dB int32
	var dC, dD, dE, f, dF, dG, dH int32
	var dI, t, dJ, dK, h, aV, aW, g int64
	I = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	n = l0
	u = l1
	t = l2
	J = l3
	o = l4
	p = l5
	X = I
	Y = I
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	i = I
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	c = X
	v = Y
k:
	bj = m.G1
	aa = 0
	if base.B2i32(bj == aa)|base.B2i32(i == aa) != 0 {
		goto l
	}
	j = v
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	z = n
o:
	bR = m.G1
	if bR|z != 0 {
		goto p
	}
	av = 1
	T = base.I32_wrap_i64(t)<<(uint(av)%32) | av
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	B = T
s:
	cp = m.G1
	if cp|B != 0 {
		goto t
	}
	aG = 1
	V = o<<(uint(aG)%32) | aG
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	E = V
w:
	cX = m.G1
	if cX|E != 0 {
		goto x
	}
	aR = 1
	H = p<<(uint(aR)%32) | aR
y:
	du = m.G1
	if du == 0 {
		goto z
	}
A:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aT = H
C:
	aU = aT
D:
	dy = m.G1
	if dy == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 36
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	dI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = a2
	u = a8
	t = dI
	J = a3
	o = a4
	p = a5
	X = a6
	Y = a7
	goto g
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = s
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 36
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
	i = bf
	goto i
j:
	bh = m.G0
	Z = bh - 32
	m.G0 = Z
	bi = *(*int32)(unsafe.Add(a, _consts[64]))
	c = Z
	v = bi
	goto k
l:
	K = 0
	bk = m.G1
	if bk == 2 {
		goto F
	}
	L = n
	x = v
	ab = K
	ac = K
G:
	bt = m.G1
	if bt == 2 {
		goto H
	}
	ad = K
I:
	bA = m.G1
	if bA == 0 {
		goto J
	}
	O = ab
	P = ac
K:
	bC = m.G1
	af = 0
	if base.B2i32(bC == af)|base.B2i32(ad == af) != 0 {
		goto L
	}
	ah = x
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		q = n
		r = v
		s = 0
		goto a
	}
	j = ai
	goto m
F:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bp
	x = bq
	ab = bs
	ac = br
	goto G
O:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ag
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	ai = 0
	goto c
H:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ad = bz
	goto I
J:
	bB = m.G0
	N = bB - 16
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	O = ae
	P = N
	goto K
L:
	ag = 0
	m.StepsLeft = b - 1
	bD = Fn6988(m, O, L, x, ag)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto O
	}
	ah = bD
	goto M
N:
	m.G0 = P + 16
	ai = ah
	goto c
n:
	if j == 0 {
		aU = 10
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	z = base.B2i32(2147483647 < uint64(t+1073741824))
	goto o
p:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	au = z
Q:
	T = au
	goto q
P:
	aj = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	h = t
	ak = aj
	aV = 0
S:
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	al = aj
U:
	b6 = m.G1
	if b6 == 0 {
		goto V
	}
	A = ak
	g = aV
W:
	b8 = m.G1
	an = 0
	if base.B2i32(b8 == an)|base.B2i32(al == an) != 0 {
		goto X
	}
	d = A
Y:
	cb = m.G1
	if cb == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	cn = m.G1
	if cn == at {
		q = z
		r = j
		s = at
		goto a
	}
	au = S
	goto Q
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bX)))
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	dK = *(*int64)(unsafe.Add(a, uint32(Q)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h = dJ
	ak = bY
	aV = dK
	goto S
aa:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = g
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	S = 0
	goto b
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	al = b5
	goto U
V:
	if !(uint64(h+1073741824) <= 2147483647) {
		aW = h >> 63
		b7 = *(*int32)(unsafe.Add(a, _consts[11]))
		A = b7
		g = aW ^ h - aW
		goto W
	}
	am = 1
	S = base.I32_wrap_i64(h)<<(uint(am)%32) | am
	goto b
X:
	ao = 1
	m.StepsLeft = b - 1
	b9 = Fn1604(m, A, 2, ao)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == ao {
		goto aa
	}
	d = b9
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&16384 != 0 {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cc))) = g
	if 4294967296 <= uint64(g) {
		goto ac
	}
	as = base.B2i32(base.I32_wrap_i64(g) != 0)
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = as
ae:
	if h < 0 {
		goto af
	}
ag:
	S = d
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = g
	if base.I32_wrap_i64(g) != 0 {
		goto ah
	}
	aq = 0
ai:
	if 4294967296 <= uint64(g) {
		goto aj
	}
	ar = aq
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap&-16744449 | ar
	goto ae
ah:
	aq = 32768
	goto ai
aj:
	ar = 65536
	goto ak
ac:
	as = 2
	goto ad
af:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd & -8193
	goto ag
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	B = base.B2i32(1073741823 < uint32(o))
	goto s
t:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
	aF = B
am:
	V = aF
	goto u
al:
	aw = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	C = o
	ay = aw
ao:
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	az = aw
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	D = ay
as:
	cH = m.G1
	aA = 0
	if base.B2i32(cH == aA)|base.B2i32(az == aA) != 0 {
		goto at
	}
	k = D
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		q = B
		r = j
		s = 2
		goto a
	}
	aF = aE
	goto am
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)))
	cx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C = cw
	ay = cx
	goto ao
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = D
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	aE = 0
	goto d
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	az = cE
	goto aq
ar:
	cG = *(*int32)(unsafe.Add(a, _consts[11]))
	D = cG
	goto as
at:
	U = 1
	m.StepsLeft = b - 1
	cI = Fn1604(m, D, U, U)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == U {
		goto aw
	}
	k = cI
	goto au
av:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if aB&16384 != 0 {
		goto ax
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = C
	aC = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aC
	aE = k
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB&-16744449 | 32768
	aC = C
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	E = base.B2i32(1073741823 < uint32(p))
	goto w
x:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto az
	}
	aQ = E
aA:
	H = aQ
	goto y
az:
	aH = 0
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	F = p
	aJ = aH
aC:
	c6 = m.G1
	if c6 == 2 {
		goto aD
	}
	aK = aH
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	G = aJ
aG:
	df = m.G1
	aL = 0
	if base.B2i32(df == aL)|base.B2i32(aK == aL) != 0 {
		goto aH
	}
	l = G
aI:
	di = m.G1
	if di == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		q = E
		r = j
		s = 3
		goto a
	}
	aQ = aP
	goto aA
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	F = c4
	aJ = c5
	goto aC
aK:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = G
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	aP = 0
	goto e
aD:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aK = dc
	goto aE
aF:
	de = *(*int32)(unsafe.Add(a, _consts[11]))
	G = de
	goto aG
aH:
	W = 1
	m.StepsLeft = b - 1
	dg = Fn1604(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == W {
		goto aK
	}
	l = dg
	goto aI
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if aM&16384 != 0 {
		goto aL
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = F
	aN = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aN
	aP = l
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM&-16744449 | 32768
	aN = F
	goto aM
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	goto A
B:
	aS = 1
	m.StepsLeft = b - 1
	dw = Fn6450(m, u, 3352, c, aS)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == aS {
		q = H
		r = j
		s = 4
		goto a
	}
	aT = dw
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return aU
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, n, u int32
	var J, o, p, X, Y, a8, a9, ba, bb, bc, bd, be, i, bf, bg, Z int32
	var bh, c, v, bi, aa, K, bj, bk, bl, bm, bn, w, bo, bp, bq, br int32
	var L, x, ab, ac, bs, bt, bu, bv, bw, bx, by, ad, bz, bA, N, ae int32
	var O, P, bB, af, ag, bC, bD, ah, bE, bF, bG, bH, bI, bJ, bK, y int32
	var bL, bM, bN, ai, bO, j, bP, z, bQ, bR, aj, bS, bT, bU, bV, bW int32
	var Q, bX, ak, bY, bZ, b0, b1, b2, b3, b4, al, b5, am, b6, A, b7 int32
	var an, ao, b8, b9, d, ca, ap, aq, ar, cb, as, cc, cd, ce, cf, cg int32
	var ch, ci, R, cj, ck, cl, S, at, cm, au, av, T, cn, B, co, cp int32
	var aw, cq, cr, cs, ct, cu, ax, cv, cw, C, ay, cx, cy, cz, cA, cB int32
	var cC, cD, az, cE, cF, D, cG, aA, U, cH, cI, k, cJ, aB, cK, aC int32
	var cL, cM, cN, cO, cP, cQ, aD, cR, cS, cT, aE, cU, aF, aG, V, cV int32
	var E, cW, cX, aH, cY, cZ, c0, c1, c2, aI, c3, c4, F, aJ, c5, c6 int32
	var c7, c8, c9, da, db, aK, dc, dd, G, de, aL, W, df, dg, l, dh int32
	var aM, di, aN, dj, dk, dl, dm, dn, do, aO, dp, dq, dr, aP, ds, aQ int32
	var aR, H, dt, du, dv, dw, aS, aT, dx, q, r, s, dy, dz, dA, dB int32
	var dC, dD, f, dE, dF, dG int32
	var dH, t, dI, dJ, h, aU, aV, g int64
	I = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	n = l0
	u = l1
	t = l2
	J = l3
	o = l4
	p = l5
	X = I
	Y = I
g:
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	i = I
i:
	bf = m.G1
	if bf == 0 {
		goto j
	}
	c = X
	v = Y
k:
	bi = m.G1
	aa = 0
	if base.B2i32(bi == aa)|base.B2i32(i == aa) != 0 {
		goto l
	}
	j = v
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	z = n
o:
	bQ = m.G1
	if bQ|z != 0 {
		goto p
	}
	av = 1
	T = base.I32_wrap_i64(t)<<(uint(av)%32) | av
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	B = T
s:
	co = m.G1
	if co|B != 0 {
		goto t
	}
	aG = 1
	V = o<<(uint(aG)%32) | aG
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	E = V
w:
	cW = m.G1
	if cW|E != 0 {
		goto x
	}
	aR = 1
	H = p<<(uint(aR)%32) | aR
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
A:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aS = H
C:
	aT = aS
D:
	dx = m.G1
	if dx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	dH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = a1
	u = a7
	t = dH
	J = a2
	o = a3
	p = a4
	X = a5
	Y = a6
	goto g
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = s
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 36
	m.StepsLeft = b
	return 0
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto i
j:
	bg = m.G0
	Z = bg - 32
	m.G0 = Z
	bh = *(*int32)(unsafe.Add(a, _consts[65]))
	c = Z
	v = bh
	goto k
l:
	K = 0
	bj = m.G1
	if bj == 2 {
		goto F
	}
	L = n
	x = v
	ab = K
	ac = K
G:
	bs = m.G1
	if bs == 2 {
		goto H
	}
	ad = K
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	O = ab
	P = ac
K:
	bB = m.G1
	af = 0
	if base.B2i32(bB == af)|base.B2i32(ad == af) != 0 {
		goto L
	}
	ah = x
M:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bO = m.G1
	if bO == 1 {
		q = n
		r = v
		s = 0
		goto a
	}
	j = ai
	goto m
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	br = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bo
	x = bp
	ab = br
	ac = bq
	goto G
O:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ag
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	ai = 0
	goto c
H:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ad = by
	goto I
J:
	bA = m.G0
	N = bA - 16
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	O = ae
	P = N
	goto K
L:
	ag = 0
	m.StepsLeft = b - 1
	bC = Fn6988(m, O, L, x, ag)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto O
	}
	ah = bC
	goto M
N:
	m.G0 = P + 16
	ai = ah
	goto c
n:
	if j == 0 {
		aT = 10
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	z = base.B2i32(2147483647 < uint64(t+1073741824))
	goto o
p:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	au = z
Q:
	T = au
	goto q
P:
	aj = 0
	bS = m.G1
	if bS == 2 {
		goto R
	}
	h = t
	ak = aj
	aU = 0
S:
	bY = m.G1
	if bY == 2 {
		goto T
	}
	al = aj
U:
	b5 = m.G1
	if b5 == 0 {
		goto V
	}
	A = ak
	g = aU
W:
	b7 = m.G1
	an = 0
	if base.B2i32(b7 == an)|base.B2i32(al == an) != 0 {
		goto X
	}
	d = A
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	cm = m.G1
	if cm == at {
		q = z
		r = j
		s = at
		goto a
	}
	au = S
	goto Q
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bW)))
	dI = *(*int64)(unsafe.Add(a, uint32(Q)))
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h = dI
	ak = bX
	aU = dJ
	goto S
aa:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = g
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	S = 0
	goto b
T:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	al = b4
	goto U
V:
	if !(uint64(h+1073741824) <= 2147483647) {
		aV = h >> 63
		b6 = *(*int32)(unsafe.Add(a, _consts[11]))
		A = b6
		g = aV ^ h - aV
		goto W
	}
	am = 1
	S = base.I32_wrap_i64(h)<<(uint(am)%32) | am
	goto b
X:
	ao = 1
	m.StepsLeft = b - 1
	b8 = Fn1604(m, A, 2, ao)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == ao {
		goto aa
	}
	d = b8
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&16384 != 0 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = g
	if 4294967296 <= uint64(g) {
		goto ac
	}
	as = base.B2i32(base.I32_wrap_i64(g) != 0)
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = as
ae:
	if h < 0 {
		goto af
	}
ag:
	S = d
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = g
	if base.I32_wrap_i64(g) != 0 {
		goto ah
	}
	aq = 0
ai:
	if 4294967296 <= uint64(g) {
		goto aj
	}
	ar = aq
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap&-16744449 | ar
	goto ae
ah:
	aq = 32768
	goto ai
aj:
	ar = 65536
	goto ak
ac:
	as = 2
	goto ad
af:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cc & -8193
	goto ag
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	B = base.B2i32(1073741823 < uint32(o))
	goto s
t:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
	aF = B
am:
	V = aF
	goto u
al:
	aw = 0
	cq = m.G1
	if cq == 2 {
		goto an
	}
	C = o
	ay = aw
ao:
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	az = aw
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	D = ay
as:
	cG = m.G1
	aA = 0
	if base.B2i32(cG == aA)|base.B2i32(az == aA) != 0 {
		goto at
	}
	k = D
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		q = B
		r = j
		s = 2
		goto a
	}
	aF = aE
	goto am
an:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C = cv
	ay = cw
	goto ao
aw:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = D
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aE = 0
	goto d
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	az = cD
	goto aq
ar:
	cF = *(*int32)(unsafe.Add(a, _consts[11]))
	D = cF
	goto as
at:
	U = 1
	m.StepsLeft = b - 1
	cH = Fn1604(m, D, U, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == U {
		goto aw
	}
	k = cH
	goto au
av:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if aB&16384 != 0 {
		goto ax
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = C
	aC = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aC
	aE = k
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB&-16744449 | 32768
	aC = C
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	E = base.B2i32(1073741823 < uint32(p))
	goto w
x:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto az
	}
	aQ = E
aA:
	H = aQ
	goto y
az:
	aH = 0
	cY = m.G1
	if cY == 2 {
		goto aB
	}
	F = p
	aJ = aH
aC:
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	aK = aH
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	G = aJ
aG:
	de = m.G1
	aL = 0
	if base.B2i32(de == aL)|base.B2i32(aK == aL) != 0 {
		goto aH
	}
	l = G
aI:
	dh = m.G1
	if dh == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		q = E
		r = j
		s = 3
		goto a
	}
	aQ = aP
	goto aA
aB:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	F = c3
	aJ = c4
	goto aC
aK:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = G
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	aP = 0
	goto e
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aK = db
	goto aE
aF:
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	G = dd
	goto aG
aH:
	W = 1
	m.StepsLeft = b - 1
	df = Fn1604(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == W {
		goto aK
	}
	l = df
	goto aI
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if aM&16384 != 0 {
		goto aL
	}
	di = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(di))) = F
	aN = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aN
	aP = l
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM&-16744449 | 32768
	aN = F
	goto aM
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	goto A
B:
	m.StepsLeft = b - 1
	dv = Fn6450(m, u, 3354, c, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		q = H
		r = j
		s = 4
		goto a
	}
	aS = dv
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return aT
}
func Fn5682(m *base.Module, l0 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	ba = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	m.StepsLeft = b - 1
	bb = Fn6941(m, ba)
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
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	ak = Fn6958(m, be)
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
	bh = Fn6298(m, z)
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
	T = 3423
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
	bC = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto V
W:
	m.StepsLeft = b - 1
	bE = Fn2194(m, C, Q, R, S, T, U)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[38]))
	D = b8
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn2815(m, D, 8, 40)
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
		p = 18652948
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
	aD = 18654428
ar:
	p = aD
	goto b
ap:
	p = 18652944
	goto b
ao:
	p = 18652940
	goto b
aq:
	aD = 18652876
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
	if G == 18004156 {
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
	Fn2371(m, F, 18004156)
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
	if cy == 18004220 {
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
	Fn5658(m, c, 3424, H)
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
	Fn2372(m, r, 16793575)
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
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
	y = ak
	p = G
	g = aj
	goto h
i:
	m.StepsLeft = b - 1
	am = Fn4428(m, e, y)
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
	ar = Fn2833(m, e)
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
	aw = Fn3112(m, c, d)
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
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	z = az
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16794077, 0)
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
	aE = Fn3127(m, c, d, 6)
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
	Fn5658(m, r, 3428, x)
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
	aK = Fn3127(m, c, d, 0)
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
	aO = Fn5681(m, C, B)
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
func Fn5734(m *base.Module, l0 int32, l1 int32) int32 {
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
	ay = Fn7129(m, p)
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
	Fn5918(m, c)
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
	if C == 18004156 {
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
	Fn2371(m, r, 18004156)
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
	aP = Fn5856(m, D, E)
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
	Fn2455(m, h)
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
	Fn2372(m, K, 16793575)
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
func Fn5873(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, c, J, K int32
	var s, t, u, aK, aL, aM, aN, aO, aP, aQ, v, aR, L, j, d, aS int32
	var aT, w, k, l, n, aU, N, O, o, x, aV, P, y, aW, Q, aX int32
	var aY, p, aZ, R, S, a0, a1, z, T, a2, U, V, W, A, X, a3 int32
	var Y, Z, aa, g, ab, h, ac, ad, ae, a4, B, a5, a6, C, D, E int32
	var F, a7, af, ag, q, r, a8, ah, a9, ba, ai, bb, aj, G, bc, ak int32
	var al, bd, be, H, bf, am, I, bg, an, ao, ap, aq, ar, bh, as, at int32
	var au, av, aw, ax, ay, bi, bj, bk, bl, bm, bn, i, bo, bp, bq int32
	e = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	J = e
	K = e
	s = e
	t = e
	u = e
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	v = e
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	j = J
	d = K
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	w = j
	k = s
	l = t
	n = u
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	o = w
	x = d
n:
	aV = m.G1
	if o != 0 {
		goto o
	}
	P = 1
p:
	y = 0
	aW = m.G1
	if base.B2i32(aW == y)|base.B2i32(v == y) != 0 {
		goto q
	}
	Q = y
r:
	if Q != 0 {
		goto s
	}
	p = x
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	U = c
	V = o
v:
	W = U
	A = V
	X = p
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	g = W
	ab = A
	h = X
	ac = k
	ad = l
	ae = n
y:
	a4 = m.G1
	if a4 != 0 {
		goto z
	}
	B = base.B2i32(g == 0)
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	C = B
	D = ac
	E = ad
	F = ae
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	q = C
	r = h
E:
	a8 = m.G1
	if q != 0 {
		goto F
	}
	ah = 1
G:
	if ah != 0 {
		goto H
	}
	G = r
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	am = q
K:
	I = am
L:
	bg = m.G1
	if bg != 0 {
		goto M
	}
	an = I + (D + E) + 16
	ao = 24
	if uint32(ao) < uint32(an) {
		goto N
	}
	ap = ao
O:
	aq = ap
P:
	ar = aq
Q:
	bh = m.G1
	if bh == 0 {
		goto R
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
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = aE
	J = aF
	K = aJ
	s = aG
	t = aH
	u = aI
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ax
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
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
	v = aQ
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = L & 8192
	d = L
	goto j
k:
	if j != 0 {
		g = c
		ab = j
		h = d
		ac = s
		ad = t
		ae = u
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = 1
	k = int32(uint32(d)>>14) & 4
	l = aT
	n = base.B2i32(uint32(d&532676608) < 12582912)
	goto l
m:
	if n != 0 {
		W = c
		A = w
		X = d
		goto w
	}
	N = 127
	O = int32(uint32(d)>>22) & N
	o = base.B2i32(O != N)
	x = O
	goto n
o:
	P = aV
	goto p
q:
	Q = P
	goto r
s:
	m.StepsLeft = b - 1
	aX = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		as = c
		at = o
		au = x
		av = k
		aw = l
		ax = n
		ay = 0
		goto a
	}
	p = aX
	goto t
u:
	R = 0
	if p < R {
		z = R
		goto b
	}
	S = p & 16777215
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a0 <= S {
		z = 0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[14])))
	z = a1
b:
	T = z + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = a2
	goto v
x:
	Y = A + (k + l) + 16
	Z = 24
	if uint32(Z) < uint32(Y) {
		goto S
	}
	aa = Z
T:
	m.StepsLeft = b
	return aa
S:
	aa = Y
	goto T
z:
	B = ab
	goto A
B:
	if B != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if h&1073876992 != 0 {
		ar = 24
		goto Q
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	C = 1
	D = int32(uint32(h)>>14) & 4
	E = a6
	F = base.B2i32(uint32(h&532676608) < 12582912)
	goto C
D:
	if F != 0 {
		I = C
		goto L
	}
	af = 127
	ag = int32(uint32(h)>>22) & af
	q = base.B2i32(ag != af)
	r = ag
	goto E
F:
	ah = a8
	goto G
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	aj = r
V:
	G = aj
	goto I
U:
	m.StepsLeft = b - 1
	ba = Fn1919(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bb = m.G1
	if bb == ai {
		as = g
		at = q
		au = r
		av = D
		aw = E
		ax = F
		ay = ai
		goto a
	}
	aj = ba
	goto V
J:
	ak = 0
	if G < ak {
		H = ak
		goto d
	}
	al = G & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	if bd <= al {
		H = 0
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[14])))
	H = be
d:
	bf = *(*int32)(unsafe.Add(a, uint32(H+12)))
	am = bf
	goto K
M:
	aq = I
	goto P
N:
	ap = an
	goto O
R:
	m.StepsLeft = b
	return ar
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn6184(m, x, r, 24576)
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
	Fn5885(m, c)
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
	bt = Fn1919(m, c)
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
	bw = Fn1926(m, T)
	a = m.M
	b = m.StepsLeft
	ap = bw + 12
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	ar = bx
	goto an
ap:
	m.StepsLeft = b - 1
	Fn5875(m, c, E, 0, V)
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
	bR = Fn1919(m, d)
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
	bU = *(*int32)(unsafe.Add(a, _consts[13]))
	if bU <= aA {
		K = 0
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[14])))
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
	Fn6185(m, d, d, v, h)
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
	b4 = Fn6186(m, d, N, h)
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
	Fn5938(m, d, O)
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
	cc = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = cc
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16807987, e)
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
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bJ = *(*int32)(unsafe.Add(a, _consts[56]))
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
	do = Fn4447(m, ae, 5, 16845851, 3377)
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
	dW = Fn5965(m, aj)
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
	d1 = Fn1921(m, al)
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
	d4 = Fn6288(m, ak, am, an, 0)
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
	eE = Fn6285(m, d)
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
	eK = Fn4449(m, q, 5, 16845851, 3377)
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
	eO = Fn6294(m, ar)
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
	eS = *(*int32)(unsafe.Add(a, _consts[8]))
	a8 = eS
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn2345(m, a8, 16845794, I)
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
	fs = Fn6901(m, r, L, O)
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
	fz = Fn6882(m, r, L, 0)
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
	fD = Fn6880(m, r, L)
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
	S = 16957616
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
	ge = Fn7081(m)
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
	gi = Fn7181(m, aD)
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
	gn = Fn2352(m, 0, aE, aF, S, A)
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
	gr = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bj
	gs = *(*int32)(unsafe.Add(a, _consts[37]))
	bk = gr
	bl = gs
	bm = l + 12
	goto bI
bJ:
	ct = 1
	m.StepsLeft = b - 1
	gu = Fn7065(m, bk, bl, ct, bm)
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
	gI = Fn6298(m, e)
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
	g4 = Fn6310(m, aJ)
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
	g9 = Fn6304(m, n)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		aM = n
		goto p
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	hb = Fn6886(m, V, n)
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
	hf = Fn6317(m, o)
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
	Fn6899(m, V, aL)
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
	ho = Fn5890(m, 16860296, 49)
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
	Fn2473(m, bw, V, o)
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
	Fn6786(m, ac, k, c)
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
	Fn6876(m, aP, u, aQ)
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
	h1 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	h4 = Fn6298(m, u)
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
	h6 = Fn7039(m, aP, 2929, bz)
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
	aS = 16791218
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
	iC = Fn5892(m, aS)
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
	Fn2473(m, bE, bB, bC)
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
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = Fn1915(m, E)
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
	S = 16976656
	if p == 0 {
		H = S
		goto d
	}
	G = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6784(m, d)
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
	a8 = Fn5867(m, 18620560, C, 0)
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
	Fn2365(m, 16833444, 0)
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
	Fn2365(m, 16833444, 0)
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
	bl = Fn6285(m, s)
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
func Fn6333(m *base.Module, l0 int32, l1 int32) {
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
	t = 1901
	u = 1900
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
func Fn6345(m *base.Module, l0 int32, l1 int32) {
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
func Fn6394(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 18008192 {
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
	Fn2371(m, h, 18008192)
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
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aK = Fn6395(m, c, y, i)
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
	Fn2372(m, j, 16851771)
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
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	L = aR
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16876178, q)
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
func Fn6431(m *base.Module, l0 int32, l1 int32) int32 {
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
	Z = base.B2i32(r == 18008384)
	if r == 18008384 {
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
	Fn2371(m, f, 18008384)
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
	if C == 18007488 {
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
	Fn2371(m, A, 18007488)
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
	Fn2372(m, j, 16811070)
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
	Fn2372(m, x, 16782005)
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
func Fn6453(m *base.Module, l0 int32) int32 {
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
	a5 = Fn5638(m, e, q, r)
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
	g = 18012304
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
	Fn2371(m, w, g)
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
	Fn2372(m, d, Q)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[67]))
	S = b1
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16882543, 0)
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
func Fn6470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a9, ba, bb, bc, bd, k, be, bf, bg, bh, bi, c, ar, R, y int32
	var as, bj, bk, bl, bm, bn, bo, bp, f, bq, at, au, S, z, br, av int32
	var A, bs, bt, bu, bv, bw, B, bx, by, bz, bA, e, g, l, aw, bB int32
	var bC, bD, bE, bF, bG, bH, T, bI, h, bJ, bK, ax, ay, az, C, D int32
	var bL, U, aA, bM, aB, bN, bO, bP, aC, bQ, aD, E, F, bR, bS, V int32
	var bT, aE, bU, bV, aF, aG, aH, aI, bW, bX, bY, bZ, b0, b1, G, b2 int32
	var b3, b4, aJ, b5, d, b6, b7, aK, H, b8, b9, aL, ca, aM, I, J int32
	var cb, cc, K, cd, aN, ce, n, cf, aO, W, aP, aQ, X, aR, Y, Z int32
	var cg, i, ch, ci, cj, ck, cl, o, cm, cn, co, cp, cq, aa, aS, ab int32
	var aT, ac, cr, cs, ct, cu, cv, cw, cx, aU, cy, cz, ad, aV, aW, ae int32
	var p, aX, cA, af, ag, ah, cB, ai, aY, L, aZ, cC, a0, aj, a1, cD int32
	var a2, a3, q, ak, al, am, cE, a4, cF, cG, cH, cI, a5, a6, cJ, cK int32
	var cL, a7, cM, cN, cO, cP, cQ, cR, cS, cT, r, cU, cV, cW, cX, cY int32
	var N, cZ, c0, O, P, c1, c2, Q, c3, c4, c5, a8, c6, an, ao, ap int32
	var c7, c8, aq, c9, da, db, s, t, u, v, w, dc, dd, de, df, dg int32
	var dh, x, di, dj, dk int32
	_, _ = cF, c4
	j = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	c = l0
	ar = j
	R = j
	y = j
	as = j
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	f = j
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	S = ar
	z = as
n:
	br = m.G1
	av = 0
	if base.B2i32(br == av)|base.B2i32(f == av) != 0 {
		goto o
	}
	d = S
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	H = R
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	I = H
	J = y
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	K = J
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	n = K
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	Y = d
	Z = I
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	O = Y
	P = Z
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	Q = O
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	a8 = Q
J:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	an = a8
	ao = P
	ap = n
d:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	aq = c
M:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	db = m.G1
	if db == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = be
	ar = bi
	R = bf
	y = bg
	as = bh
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
	x = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = z
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto l
m:
	at = m.G0
	au = at - 16
	m.G0 = au
	S = at
	z = au
	goto n
o:
	A = 0
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	e = c
	g = 18012304
	l = A
	aw = A
R:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	T = A
T:
	bI = m.G1
	if bI != 0 {
		goto U
	}
	h = base.B2i32(e == 0)
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	az = A
	C = l
	D = h
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
Z:
	bM = m.G1
	aB = 0
	if base.B2i32(bM == aB)|base.B2i32(T == aB) != 0 {
		goto aa
	}
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	E = C
	F = D
c:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	V = g
ag:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(T == 1) != 0 {
		goto ah
	}
ai:
	bV = m.G1
	if bV == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		s = c
		t = S
		u = R
		v = y
		w = 0
		goto a
	}
	d = aJ
	goto p
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e = bx
	g = by
	l = bA
	aw = bz
	goto R
f:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aI
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	aJ = 0
	goto e
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	T = bH
	goto T
U:
	h = aw
	goto V
W:
	if h != 0 {
		E = l
		F = h
		goto c
	}
	if e&3 != 0 {
		E = l
		F = h
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK&31 != 12 {
		E = l
		F = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ay = ax & -2
	az = ay
	C = ax
	D = ay
	goto X
Y:
	U = az
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == U {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aA != 0 {
		U = aA
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2371(m, D, g)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aF = g
		aG = C
		aH = D
		aI = 0
		goto f
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aC = e + 20
	if C&1 != 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bQ
am:
	aJ = aD
	goto e
al:
	aD = aC
	goto am
af:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	V = bS
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2372(m, e, V)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bU = m.G1
	if bU == aE {
		aF = V
		aG = E
		aH = F
		aI = aE
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	aK = 3
	H = base.B2i32(b7&aK == aK)
	goto r
s:
	if H != 0 {
		an = d
		ao = H
		ap = y
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aL = b9 + 16
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca | 2
	aM = *(*int32)(unsafe.Add(a, uint32(d+192)))
	I = aM
	J = base.B2i32(aM == 0)
	goto t
u:
	if J != 0 {
		n = J
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+196)))
	K = cc
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ce = m.G1
	if ce == aN {
		s = c
		t = d
		u = I
		v = K
		w = aN
		goto a
	}
	goto x
z:
	aO = d + 160
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 1
	if uint32(W&3-aP) <= uint32(aP) {
		goto an
	}
	X = W
ao:
	aR = base.B2i32(c&-3 == 0)
	if c&-3 == 0 {
		an = aR
		ao = X
		ap = n
		goto d
	}
	Y = aR
	Z = X
	goto A
an:
	aQ = W & 252
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aQ)
	X = aQ
	goto ao
B:
	i = 0
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	aa = i
	aS = i
	ab = i
	aT = i
	ac = i
aq:
	cr = m.G1
	if cr == 2 {
		goto ar
	}
	aU = i
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	ai = aS
	aY = ab
	L = aT
	aZ = ac
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	q = aa
	ak = ai
	al = aY
	am = aZ
aw:
	cE = m.G1
	a4 = 0
	if base.B2i32(cE == a4)|base.B2i32(aU == a4) != 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
b:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
g:
	cX = m.G1
	if cX == 1 {
		s = c
		t = Y
		u = Z
		v = n
		w = 2
		goto a
	}
	goto C
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aa = cm
	aS = cn
	ab = cq
	aT = co
	ac = cp
	goto aq
aB:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = al
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto g
ar:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aU = cx
	goto as
at:
	cz = m.G0
	ad = cz - 16
	m.G0 = ad
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	if aV != 0 {
		af = aV
		ag = ab
		ah = ac
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aW
	ae = 0
	p = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	aX = base.B2i32(p == ae)
	if p == ae {
		af = ae
		ag = p
		ah = aX
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	af = cA
	ag = p
	ah = aX
h:
	m.StepsLeft = b - 1
	cB = Fn4993(m, af)
	a = m.M
	b = m.StepsLeft
	ai = base.B2i32(cB == 1)
	aY = ag
	L = ad
	aZ = ah
	goto au
av:
	if ai != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	aj = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	a1 = aj + 164
	cD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(cD) < uint32(aa) {
		goto b
	}
	a2 = aj + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[68]))) = 0
	q = a2
	ak = aj
	al = a1
	am = a3 + 112
	goto aw
ax:
	m.StepsLeft = b - 1
	cF = Fn8013(m, am)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aB
	}
	goto ay
az:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn6444(m, cI+104)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(a6+228))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a6+244)))
	if cK == a5 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = cL + 16
	cM = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cM | 4
	goto b
aA:
	m.G0 = L + 16
	goto g
D:
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	cZ = *(*int32)(unsafe.Add(a, uint32(N+20)))
	c0 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	O = N
	P = base.B2i32((cZ^-1)&c0 == 0)
	goto E
F:
	if P != 0 {
		a8 = O
		goto J
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	Q = c2
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn6366(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		s = c
		t = Q
		u = P
		v = n
		w = 3
		goto a
	}
	goto I
K:
	m.G0 = z + 16
	m.StepsLeft = b
	return c
L:
	c8 = *(*int32)(unsafe.Add(a, _consts[67]))
	aq = c8
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16882543, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		s = aq
		t = an
		u = ao
		v = ap
		w = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, c, t, j int32
	var aW, x, y, b3, b4, b5, b6, b7, b8, b9, g, ca, A, cb, cc, ar int32
	var as, cd, aX, at, ce, cf, cg, ch, ci, au, cj, ck, cl, d, aY, aZ int32
	var cm, cn, co, cp, cq, cr, cs, J, ct, cu, a0, K, B, cv, L, cw int32
	var av, cx, a1, cy, aw, ax, cz, a2, cA, cB, N, cC, O, cD, cE, a3 int32
	var cF, a4, P, ay, cG, az, a5, cH, cI, aA, cJ, cK, cL, aB, aC, aD int32
	var cM, cN, cO, cP, cQ, cR, aE, cS, cT, cU, a6, cV, f, cW, cX, a7 int32
	var u, e, h, cY, a8, Q, cZ, a9, c0, c1, c2, c3, c4, ba, c5, c6 int32
	var k, bb, c7, c8, c9, da, db, dc, dd, R, de, df, C, dg, bc, dh int32
	var bd, di, dj, S, dk, dl, be, dm, dn, do, bf, dp, dq, dr, bg, ds int32
	var aF, aG, dt, du, dv, dw, dx, dy, bh, dz, dA, dB, bi, bj, dC, T int32
	var dD, aH, dE, dF, dG, dH, dI, U, dJ, dK, dL, dM, aI, aJ, bk, bl int32
	var dN, dO, dP, dQ, dR, dS, dT, bm, dU, dV, D, V, W, aK, dW, bn int32
	var dX, dY, bo, dZ, d0, aL, bp, d1, d2, d3, d4, d5, d6, X, d7, d8 int32
	var d9, bq, ea, br, eb, i, v, ec, bs, ed, bt, ee, ef, eg, eh, ei int32
	var ej, ek, bu, el, em, en, eo, ep, eq, er, bv, es, et, Y, eu, bw int32
	var ev, ew, aM, ex, ey, ez, eA, eB, eC, bx, eD, eE, eF, eG, eH, by int32
	var eI, Z, eJ, eK, eL, eM, eN, eO, aN, eP, eQ, eR, aa, aO, ab, eS int32
	var eT, eU, eV, eW, eX, eY, aP, eZ, bz, e0, e1, e2, bA, e3, e4, bB int32
	var e5, e6, e7, e8, e9, fa, aQ, fb, fc, fd, bC, fe, bD, ff, fg, bE int32
	var bF, ac, fh, fi, fj, fk, fl, fm, bG, fn, fo, ad, aR, fp, fq, fr int32
	var fs, ft, fu, fv, fw, bH, fx, fy, bI, fz, fA, fB, fC, fD, fE, fF int32
	var bJ, fG, fH, fI, bK, fJ, ae, fK, fL, fM, bL, bM, aS, bN, fN, E int32
	var af, ag, ah, ai, aj, fO, bO, fP, fQ, fR, fS, fT, aT, fU, fV, fW int32
	var aU, F, ak, fX, fY, fZ, f0, f1, f2, f3, G, f4, f5, bP, f6, bQ int32
	var f7, f8, al, f9, ga, am, gb, gc, bR, gd, H, ge, gf, an, gg, gh int32
	var gi, gj, gk, gl, ao, ap, aq, gm, gn, gp, gq, gr, gs, aV, gt, gu int32
	var gv, gw, gx, l, n, o, p, q, r, s, gy, gz, gA, gB, gC, gD int32
	var z, gE, gF, gG int32
	_, _, _ = dl, e2, gh
	I = 0
	bS = m.G1
	if bS == 2 {
		goto o
	}
	c = l0
	t = l1
	j = l2
	aW = I
	x = I
	y = I
p:
	b3 = m.G1
	if b3 == 2 {
		goto q
	}
	g = I
r:
	ca = m.G1
	if ca != 0 {
		goto s
	}
	A = base.B2i32(c == 0)
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	as = A
v:
	cd = m.G1
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(g == aX) != 0 {
		goto w
	}
	f = as
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	u = t
	e = x
	h = y
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	Q = j
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	T = c
D:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	br = T
F:
	eb = m.G1
	if eb == 0 {
		goto G
	}
	i = br
	v = Q
H:
	ec = m.G1
	if e != 0 {
		goto I
	}
	bs = 1
J:
	if bs != 0 {
		goto K
	}
	ac = u
L:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	ae = i
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
	bL = ac
P:
	bM = ae
	aS = bL
	bN = v
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	E = bM
	af = aS
	ag = bN
	ah = f
	ai = e
	aj = h
c:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	gx = m.G1
	if gx == 0 {
		goto U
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
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bX
	t = b2
	j = bY
	aW = bZ
	x = b0
	y = b1
	goto p
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = s
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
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
	g = b9
	goto r
s:
	A = aW
	goto t
u:
	if A != 0 {
		E = c
		af = t
		ag = j
		ah = A
		ai = x
		aj = y
		goto c
	}
	if c&3 != 0 {
		E = c
		af = t
		ag = j
		ah = A
		ai = x
		aj = y
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = cc & 8
	if ar != 0 {
		E = c
		af = t
		ag = j
		ah = ar
		ai = x
		aj = y
		goto c
	}
	as = ar
	goto v
w:
	at = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	d = t
	aY = at
	aZ = at
W:
	cm = m.G1
	if cm == 2 {
		goto X
	}
	J = at
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	K = aY
	B = aZ
aa:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	L = K
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	ax = L
ae:
	cz = m.G1
	a2 = 0
	if base.B2i32(cz == a2)|base.B2i32(J == a2) != 0 {
		goto af
	}
	N = ax
ag:
	cC = m.G1
	if base.B2i32(cC == 0)&base.B2i32(N == 2) != 0 {
		az = d
		a5 = N
		goto ah
	}
	O = N
ai:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(J == 1) != 0 {
		goto aj
	}
	a4 = d
ak:
	P = a4
	ay = O
g:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	az = P
	a5 = ay
ah:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	aA = az
an:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	cL = m.G1
	if cL == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cV = m.G1
	if cV == 1 {
		l = c
		n = t
		o = j
		p = as
		q = x
		r = y
		s = 0
		goto a
	}
	f = a6
	goto x
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(au)))
	ck = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = cj
	aY = cl
	aZ = ck
	goto W
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aD
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	a6 = 0
	goto h
X:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	J = cs
	goto Y
Z:
	cu = m.G0
	a0 = cu - 16
	m.G0 = a0
	K = base.B2i32(d&255 == 14)
	B = a0
	goto aa
ab:
	if K != 0 {
		P = d
		ay = K
		goto g
	}
	L = base.B2i32(d == 0)
	goto ac
ad:
	if L != 0 {
		aw = L
		goto e
	}
	av = d & 3
	if av != 0 {
		aw = av
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx&31 == 20 {
		P = d
		ay = av
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		aw = cy
		goto e
	}
	O = d
	goto ai
e:
	ax = aw
	goto ae
af:
	m.StepsLeft = b - 1
	cA = Fn4449(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aB = d
		aC = ax
		aD = 0
		goto d
	}
	N = cA
	goto ag
aj:
	m.StepsLeft = b - 1
	cE = Fn6297(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cF = m.G1
	if cF == a3 {
		aB = d
		aC = O
		aD = a3
		goto d
	}
	a4 = cE
	goto ak
al:
	m.G0 = B + 16
	a6 = P
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = cI
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, aA, 16845794, B)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aB = aA
		aC = a5
		aD = 2
		goto d
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = 2
	u = a7
	e = cX & 33554432
	h = base.B2i32(j != a7)
	goto z
A:
	if h != 0 {
		i = c
		v = j
		goto H
	}
	a8 = base.B2i32(e == 0)
	if e == 0 {
		bM = c
		aS = u
		bN = a8
		goto Q
	}
	Q = a8
	goto B
C:
	a9 = 0
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	k = c
	bb = a9
as:
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	R = a9
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	C = bb
aw:
	dg = m.G1
	if C != 0 {
		goto ax
	}
	bc = 1
ay:
	if bc != 0 {
		goto az
	}
	bf = C
aA:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
	bg = k
aC:
	ds = m.G1
	if ds == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = 1
	dC = m.G1
	if dC == bj {
		l = c
		n = u
		o = Q
		p = f
		q = e
		r = h
		s = bj
		goto a
	}
	T = bi
	goto D
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	k = c5
	bb = c6
	goto as
f:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aG
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aF
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	bi = 0
	goto i
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	R = dd
	goto au
av:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	C = df & 2
	goto aw
ax:
	bc = dg
	goto ay
az:
	dh = m.G1
	bd = 0
	if base.B2i32(dh == bd)|base.B2i32(R == bd) != 0 {
		goto aE
	}
	S = C
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(R == 1) != 0 {
		goto aG
	}
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
aJ:
	bf = S
	goto aA
aE:
	m.StepsLeft = b - 1
	di = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aF = C
		aG = 0
		goto f
	}
	S = di
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn6853(m, k, 3633, S)
	a = m.M
	b = m.StepsLeft
	be = 1
	dm = m.G1
	if dm == be {
		aF = S
		aG = be
		goto f
	}
	goto aH
aI:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = do | 33554432
	goto aJ
aB:
	m.StepsLeft = b - 1
	dq = Fn6840(m, k, 3633)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aF = bf
		aG = 2
		goto f
	}
	bg = dq
	goto aC
aD:
	bi = bg
	goto i
E:
	aH = 0
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	aI = T
	aJ = f
	bk = aH
	bl = aH
aL:
	dN = m.G1
	if dN == 2 {
		goto aM
	}
	bm = aH
aN:
	dU = m.G1
	if dU == 0 {
		goto aO
	}
	V = aJ
	W = bk
	aK = bl
aP:
	dW = m.G1
	bn = 0
	if base.B2i32(dW == bn)|base.B2i32(bm == bn) != 0 {
		goto aQ
	}
	bo = V
aR:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		l = T
		n = u
		o = Q
		p = f
		q = e
		r = h
		s = 2
		goto a
	}
	br = bq
	goto F
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	dK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aI = dJ
	aJ = dK
	bk = dL
	bl = dM
	goto aL
aT:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aK
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bq = 0
	goto j
aM:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bm = dT
	goto aN
aO:
	dV = m.G0
	D = dV - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aJ
	V = D + 12
	W = D
	aK = D + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	dX = Fn3119(m, aI, V, aK)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aT
	}
	bo = dX
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.G0 = W + 16
	if bo != 0 {
		goto aU
	}
	aL = 10
aV:
	if aL == 10 {
		goto aW
	}
	bp = aL
aX:
	bq = bp
	goto j
aU:
	aL = d0
	goto aV
aW:
	bp = 2
	goto aX
G:
	m.StepsLeft = b
	return 2
I:
	bs = ec
	goto J
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 3) != 0 {
		goto aY
	}
	Z = u
aZ:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 4) != 0 {
		goto a0
	}
	bD = Z
a1:
	ff = m.G1
	if ff == 0 {
		goto a2
	}
	bF = bD
a3:
	ac = bF
	goto L
aY:
	bt = 0
	ee = m.G1
	if ee == 2 {
		goto a4
	}
	bu = bt
a5:
	el = m.G1
	if el == 2 {
		goto a6
	}
	bv = bt
a7:
	es = m.G1
	if es == 0 {
		goto a8
	}
	Y = bu
a9:
	eu = m.G1
	bw = 0
	if base.B2i32(eu == bw)|base.B2i32(bv == bw) != 0 {
		goto ba
	}
	aM = Y
bb:
	ex = m.G1
	if ex == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		l = i
		n = u
		o = v
		p = f
		q = e
		r = h
		s = 3
		goto a
	}
	Z = by
	goto aZ
a4:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bu = ek
	goto a5
bd:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bx
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = Y
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bx
	by = 0
	goto k
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bv = er
	goto a7
a8:
	et = *(*int32)(unsafe.Add(a, _consts[38]))
	Y = et
	goto a9
ba:
	m.StepsLeft = b - 1
	ev = Fn2815(m, Y, 8, 40)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bd
	}
	aM = ev
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(aM+12))) = 2
	by = aM
	goto k
a0:
	eK = m.G1
	if eK == 2 {
		goto be
	}
	aa = i
	aO = 3633
	ab = Z
bf:
	eS = m.G1
	if eS == 2 {
		goto bg
	}
	aP = 0
bh:
	eZ = m.G1
	bz = 0
	if base.B2i32(eZ == bz)|base.B2i32(aP == bz) != 0 {
		goto bi
	}
bj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aP == 1) != 0 {
		goto bk
	}
bl:
	e4 = m.G1
	if e4 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fe = m.G1
	if fe == 1 {
		l = i
		n = Z
		o = v
		p = f
		q = e
		r = h
		s = 4
		goto a
	}
	bD = bC
	goto a1
be:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aa = eP
	aO = eQ
	ab = eR
	goto bf
m:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bB
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aa
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = ab
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bC = 0
	goto l
bg:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aP = eY
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn6851(m, aa)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bB = 0
		goto m
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	e2 = Fn6854(m, aa, aO, ab)
	a = m.M
	b = m.StepsLeft
	bA = 1
	e3 = m.G1
	if e3 == bA {
		bB = bA
		goto m
	}
	goto bl
bm:
	bC = ab
	goto l
a2:
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = fg | 33554432
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	bF = bE
	goto a3
M:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	ad = i
	aR = 3633
bo:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bp
	}
	bH = 0
bq:
	if base.B2i32(fp == 0)|base.B2i32(bH == 0) != 0 {
		goto br
	}
	bI = ad
bs:
	fz = m.G1
	if fz == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		l = i
		n = ac
		o = v
		p = f
		q = e
		r = h
		s = 5
		goto a
	}
	ae = bK
	goto N
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bG)))
	fo = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ad = fn
	aR = fo
	goto bo
bu:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aR
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 8
	bK = 0
	goto n
bp:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bH = fw
	goto bq
br:
	m.StepsLeft = b - 1
	fx = Fn6838(m, ad, aR, 2)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bu
	}
	bI = fx
	goto bs
bt:
	bK = bI
	goto n
O:
	m.StepsLeft = b - 1
	fL = Fn3127(m, ae, f, v)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		l = ae
		n = ac
		o = v
		p = f
		q = e
		r = h
		s = 6
		goto a
	}
	bL = fL
	goto P
R:
	m.StepsLeft = b
	return aS
S:
	bO = 0
	fP = m.G1
	if fP == 2 {
		goto bv
	}
	aU = E
	F = bO
	ak = 16802190
bw:
	fX = m.G1
	if fX == 2 {
		goto bx
	}
	G = bO
by:
	f4 = m.G1
	if f4 == 0 {
		goto bz
	}
bA:
	f6 = m.G1
	bQ = 0
	if base.B2i32(f6 == bQ)|base.B2i32(G == bQ) != 0 {
		goto bB
	}
	al = F
bC:
	f9 = m.G1
	if f9 == 0 {
		goto bD
	}
	am = ak
bE:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(G == 1) != 0 {
		goto bF
	}
	H = al
bG:
	ge = m.G1
	if ge == 0 {
		goto bH
	}
	an = am
bI:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(G == 2) != 0 {
		goto bJ
	}
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(G == 3) != 0 {
		goto bL
	}
bM:
	gl = m.G1
	if gl == 0 {
		goto bN
	}
bO:
	gw = m.G1
	if gw == 1 {
		l = E
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = 7
		goto a
	}
	goto T
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	fV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = fU
	F = fW
	ak = fV
	goto bw
b:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aq
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ao
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto bO
bx:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	G = f3
	goto by
bz:
	f5 = m.G0
	bP = f5 - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = F
	goto bA
bB:
	m.StepsLeft = b - 1
	f7 = Fn5802(m, ak, F)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		ao = F
		ap = ak
		aq = 0
		goto b
	}
	al = f7
	goto bC
bD:
	ga = *(*int32)(unsafe.Add(a, _consts[69]))
	am = ga
	goto bE
bF:
	m.StepsLeft = b - 1
	gc = Fn2349(m, am, al)
	a = m.M
	b = m.StepsLeft
	bR = 1
	gd = m.G1
	if gd == bR {
		ao = al
		ap = am
		aq = bR
		goto b
	}
	H = gc
	goto bG
bH:
	gf = *(*int32)(unsafe.Add(a, _consts[70]))
	an = gf
	goto bI
bJ:
	m.StepsLeft = b - 1
	gh = Fn6853(m, H, an, aU)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		ao = H
		ap = an
		aq = 2
		goto b
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn2474(m, H)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ao = H
		ap = an
		aq = 3
		goto b
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, aO, e, f int32
	var ab, D, E, ac, F, aP, aQ, aR, aS, aT, aU, aV, i, aW, ad, ae int32
	var G, x, aX, af, H, aY, aZ, a0, a1, a2, ag, a3, a4, ah, I, a5 int32
	var a6, a7, a8, a9, ba, bb, J, bc, bd, y, be, ai, bf, bg, d, bh int32
	var bi, K, bj, bk, aj, bl, bm, bn, ak, al, am, bo, bp, bq, br, bs int32
	var bt, an, bu, bv, bw, ao, bx, c, by, ap, bz, bA, bB, z, g, j int32
	var bC, bD, aq, bE, ar, bF, A, bG, as, bH, L, N, bI, bJ, B, bK int32
	var bL, w, bM, bN, bO, O, bP, at, P, bQ, bR, bS, bT, bU, n, bV int32
	var bW, bX, bY, bZ, b0, Q, R, S, C, au, av, b1, b2, b3, b4, b5 int32
	var b6, b7, aw, b8, b9, T, ax, U, V, ca, ay, cb, cc, az, cd, ce int32
	var cf, cg, ch, ci, cj, o, ck, cl, cm, aA, cn, W, co, X, aB, cp int32
	var Y, Z, aC, cq, cr, aa, cs, ct, cu, cv, p, q, r, s, t, u int32
	var v, cw, cx, cy, cz, cA, cB, k, cC, cD, cE int32
	_, _ = bk, ct
	l = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	e = l0
	f = l1
	ab = l
	D = l
	E = l
	ac = l
	F = l
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	i = l
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	G = ab
	x = ac
l:
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(i == af) != 0 {
		goto m
	}
	c = G
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	z = D
	g = E
	j = F
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	ar = z
r:
	bF = m.G1
	if bF != 0 {
		goto s
	}
	A = base.B2i32(c == 0)
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	N = A
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	B = N
b:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	w = B
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	O = c
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
	W = f
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	Y = e
	Z = O
	aC = g
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	aa = Y
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto I
	}
c:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aI
	f = aO
	ab = aJ
	D = aK
	E = aL
	ac = aM
	F = aN
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = v
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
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
	i = aV
	goto j
k:
	ad = m.G0
	ae = ad - 16
	m.G0 = ae
	G = ad
	x = ae
	goto l
m:
	H = 0
	aY = m.G1
	if aY == 2 {
		goto K
	}
	ah = H
	I = H
L:
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	J = H
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	y = ah
P:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(J == ai) != 0 {
		goto Q
	}
	d = y
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	K = I
T:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(J == 1) != 0 {
		goto U
	}
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		p = e
		q = f
		r = G
		s = D
		t = E
		u = F
		v = 0
		goto a
	}
	c = ao
	goto n
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = a3
	I = a4
	goto L
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = am
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	ao = 0
	goto d
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	J = bb
	goto N
O:
	bd = *(*int32)(unsafe.Add(a, _consts[38]))
	y = bd
	goto P
Q:
	m.StepsLeft = b - 1
	bf = Fn2815(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ak = y
		al = I
		am = 0
		goto e
	}
	d = bf
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi | 16777216
	K = d + 16
	goto T
U:
	m.StepsLeft = b - 1
	bk = Fn5804(m, K, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bl = m.G1
	if bl == aj {
		ak = d
		al = K
		am = aj
		goto e
	}
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bn | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	ao = d
	goto d
o:
	ap = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ap
	bz = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bA = *(*int32)(unsafe.Add(a, _consts[71]))
	bB = *(*int32)(unsafe.Add(a, _consts[56]))
	z = bB
	g = bz
	j = bA
	goto p
q:
	m.StepsLeft = b - 1
	bD = Fn3127(m, c, z, j)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bE = m.G1
	if bE == aq {
		p = e
		q = f
		r = c
		s = z
		t = g
		u = j
		v = aq
		goto a
	}
	ar = bD
	goto r
s:
	A = ar
	goto t
u:
	if A != 0 {
		B = A
		goto b
	}
	as = c & 3
	if as != 0 {
		B = as
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	L = bH & 8
	if L != 0 {
		B = L
		goto b
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		p = e
		q = f
		r = c
		s = N
		t = g
		u = j
		v = 2
		goto a
	}
	goto x
y:
	bL = *(*int32)(unsafe.Add(a, uint32(g+184)))
	w = bL
	goto z
A:
	m.StepsLeft = b - 1
	bN = Fn1428(m, w, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		p = e
		q = f
		r = c
		s = w
		t = g
		u = j
		v = 3
		goto a
	}
	O = bN
	goto B
C:
	at = 2
	P = 0
	bQ = m.G1
	if bQ == at {
		goto X
	}
	Q = e
	R = f
	S = 3802
	C = at
	au = P
	av = P
Y:
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	aw = P
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	U = au
	V = av
ac:
	ca = m.G1
	ay = 0
	if base.B2i32(ca == ay)|base.B2i32(aw == ay) != 0 {
		goto ad
	}
	az = C
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cn = m.G1
	if cn == 1 {
		p = e
		q = f
		r = O
		s = w
		t = g
		u = j
		v = 4
		goto a
	}
	W = aA
	goto D
X:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Q = bV
	R = bW
	S = bX
	C = bY
	au = b0
	av = bZ
	goto Y
ag:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	aA = 0
	goto f
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aw = b7
	goto aa
ab:
	b9 = m.G0
	T = b9 - 16
	m.G0 = T
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ax
	U = ax
	V = T
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = Fn2501(m, U, Q, R, S, C)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ag
	}
	az = cb
	goto ae
af:
	m.G0 = V + 16
	aA = az
	goto f
E:
	X = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(X+20)))
	cp = *(*int32)(unsafe.Add(a, uint32(X+16)))
	Y = base.B2i32(cp&(aB^-1) == 0)
	Z = X
	aC = aB
	goto F
G:
	if Y != 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	aa = cr
	goto H
I:
	m.StepsLeft = b - 1
	ct = Fn6366(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		p = aa
		q = W
		r = Z
		s = w
		t = aC
		u = j
		v = 5
		goto a
	}
	goto c
J:
	m.G0 = x + 16
	m.StepsLeft = b
	return W
}
func Fn6685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, aL, n, o, S, T int32
	var H, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, U, aV, u, c, aW int32
	var v, aX, V, p, aY, aZ, a0, a1, a2, w, a3, a4, a5, a6, x, W int32
	var X, Y, a7, a8, a9, ba, bb, bc, bd, Z, be, bf, I, aa, ab, ac int32
	var ad, ae, bg, y, bh, af, z, ag, A, bi, ah, bj, ai, aj, ak, al int32
	var am, bk, J, K, bl, an, bm, bn, bo, bp, bq, br, bs, bt, B, bu int32
	var bv, bw, bx, ao, by, bz, C, i, bA, bB, ap, bC, q, bD, aq, bE int32
	var L, bF, bG, bH, bI, bJ, ar, bK, bL, N, O, bM, bN, bO, bP, bQ int32
	var bR, bS, P, bT, as, bU, bV, Q, bW, bX, at, bY, j, bZ, au, av int32
	var b0, b1, b2, b3, b4, b5, aw, b6, b7, b8, ax, b9, r, ca, cb, D int32
	var cc, cd, ay, az, ce, cf, E, k, cg, ch, ci, F, cj, aA, ck, cl int32
	var cm, e, cn, co, cp, cq, cr, G, cs, ct, R, cu, aB, cv, cw, f int32
	var g, h, cx, cy, cz, cA, cB, cC, s, cD, cE, cF int32
	t = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	n = l0
	o = l1
	S = t
	T = t
	H = t
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	d = t
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	u = S
	c = T
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	v = u
o:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(d == V) != 0 {
		goto p
	}
q:
	ao = v
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	C = ao
	i = H
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	q = C
v:
	bD = m.G1
	if q != 0 {
		goto w
	}
	aq = 1
x:
	if aq != 0 {
		goto y
	}
	ay = q
	az = i
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	E = ay
	k = az
B:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	F = E
D:
	cj = m.G1
	if F != 0 {
		goto E
	}
	aA = 1
F:
	if aA != 0 {
		goto G
	}
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aH
	o = aL
	S = aI
	T = aJ
	H = aK
	goto i
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = h
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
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
	d = aS
	goto k
l:
	aU = m.G0
	U = aU - 16
	m.G0 = U
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	u = aV
	c = U
	goto m
n:
	if u != 0 {
		ao = u
		goto r
	}
	v = c + 8
	goto o
p:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto J
	}
	x = v
	W = p
	X = p
	Y = p
K:
	a7 = m.G1
	if a7 == 2 {
		goto L
	}
	Z = p
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	af = p
	z = W
	ag = X
	A = Y
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	K = ag
Q:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(Z == an) != 0 {
		goto R
	}
b:
	bn = m.G1
	if bn == 0 {
		goto S
	}
c:
	bx = m.G1
	if bx == 1 {
		f = v
		g = H
		h = 0
		goto a
	}
	goto q
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = a3
	W = a6
	X = a4
	Y = a5
	goto K
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	goto c
L:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = bd
	goto M
N:
	bf = m.G0
	I = bf - 16
	m.G0 = I
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	if ab != 0 {
		y = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		y = ad
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	y = bg
d:
	bh = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	af = base.B2i32(y != bh)
	z = I
	ag = y
	A = aa
	goto O
P:
	if af == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	if aj != 0 {
		J = aj
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if am == al {
		J = al
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am+12)))
	J = bk
e:
	K = J
	goto Q
U:
	ah = A + 48
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bj + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	goto b
R:
	m.StepsLeft = b - 1
	Fn7437(m, K, A, x)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto T
	}
	goto b
S:
	m.G0 = z + 16
	goto c
s:
	bz = *(*int32)(unsafe.Add(a, _consts[72]))
	C = bz
	i = c + 12
	goto t
u:
	m.StepsLeft = b - 1
	bB = Fn5818(m, C, n, i)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bC = m.G1
	if bC == ap {
		f = C
		g = i
		h = ap
		goto a
	}
	q = bB
	goto v
w:
	aq = bD
	goto x
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	r = q
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	D = i
Y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
aa:
	ay = r
	az = D
	goto z
V:
	L = 0
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	N = L
	O = L
ac:
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	P = L
ae:
	bT = m.G1
	as = 0
	if base.B2i32(bT == as)|base.B2i32(P == as) != 0 {
		goto af
	}
	Q = O
ag:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 1) != 0 {
		goto ah
	}
	j = N
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b9 = m.G1
	if b9 == 1 {
		f = q
		g = i
		h = 2
		goto a
	}
	r = ax
	goto W
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	N = bK
	O = bL
	goto ac
g:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	ax = 0
	goto f
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	P = bS
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		au = O
		av = 0
		goto g
	}
	Q = bU
	goto ag
ah:
	m.StepsLeft = b - 1
	bX = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	at = 1
	bY = m.G1
	if bY == at {
		au = Q
		av = at
		goto g
	}
	j = bX
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 18005728
	*(*int64)(unsafe.Add(a, uint32(j))) = 770
	ax = j
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	cb = *(*int32)(unsafe.Add(a, _consts[72]))
	D = cb
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5825(m, D, n, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		f = r
		g = D
		h = 3
		goto a
	}
	goto aa
A:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = c + 12
	k = cf
	goto B
C:
	m.StepsLeft = b - 1
	ch = Fn5818(m, k, o, E)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		f = E
		g = k
		h = 4
		goto a
	}
	F = ch
	goto D
E:
	aA = cj
	goto F
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	e = F
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
an:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
ap:
	goto H
ak:
	m.StepsLeft = b - 1
	cl = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		f = F
		g = k
		h = 5
		goto a
	}
	e = cl
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5825(m, k, o, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = e
		g = k
		h = 6
		goto a
	}
	goto ap
I:
	cr = *(*int32)(unsafe.Add(a, _consts[18]))
	if cr == 0 {
		goto aq
	}
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return cw
aq:
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	cs = *(*int32)(unsafe.Add(a, uint32(G+184)))
	ct = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if cs == ct {
	}
	R = G + 48
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = cu - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if cv == 0 {
		goto as
	}
at:
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(G+44))) = 0
	goto at
}
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, T int32
	var h, E, F, U, V, W, X, aJ, aK, aL, aM, aN, aO, aP, l, aQ int32
	var Y, aR, aS, G, i, aT, aU, p, aV, d, aW, aX, q, aY, r, aZ int32
	var Z, s, a0, H, j, aa, ab, ac, ad, I, ae, af, ag, J, ah, ai int32
	var a1, n, K, L, o, t, N, a2, aj, u, a3, a4, a5, a6, a7, v int32
	var a8, a9, ba, bb, w, O, ak, al, bc, bd, be, bf, bg, bh, bi, am int32
	var bj, bk, bl, P, Q, bm, an, bn, bo, ao, bp, bq, br, bs, bt, bu int32
	var bv, x, bw, bx, by, ap, bz, c, bA, aq, bB, bC, k, bD, ar, R int32
	var S, bE, as, bF, bG, y, bH, bI, bJ, bK, bL, bM, bN, at, bO, au int32
	var z, bP, bQ, bR, av, A, bS, B, C, D, bT, bU, bV, bW, bX, bY int32
	var f, bZ, b0, b1 int32
	var b2 int64
	g = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	T = l0
	h = l1
	E = l2
	F = g
	U = g
	V = g
	W = g
	X = g
j:
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	l = g
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	G = T
	i = U
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	p = G
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	L = p
	o = V
	t = W
	N = X
r:
	a2 = m.G1
	aj = 0
	if base.B2i32(a2 == aj)|base.B2i32(l == aj) != 0 {
		goto s
	}
	c = L
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	S = F
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG != 0 {
		goto y
	}
	y = base.B2i32(c == 0)
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
a:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	at = c
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	z = at
f:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	av = i
H:
	A = av
e:
	bS = m.G1
	if bS == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 32
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = aB
	h = aI
	E = aC
	F = aD
	U = aE
	V = aF
	W = aG
	X = aH
	goto j
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = D
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 32
	m.StepsLeft = b
	return 0
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto l
m:
	Y = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	G = base.B2i32(aS == Y)
	i = Y
	goto n
o:
	if G != 0 {
		A = i
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+12)))
	p = aU
	goto p
q:
	if p != 0 {
		z = p
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aW = base.B2i32(d == 0)
	if d == 0 {
		A = i
		goto e
	}
	if d&3 == 0 {
		j = d
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aX == 0 {
		goto J
	}
	q = d + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aY == 0 {
		n = q
		goto d
	}
	r = d + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aZ == 0 {
		n = r
		goto d
	}
	Z = 3
	s = d + Z
	if s&Z == 0 {
		j = s
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		n = s
		goto d
	}
	H = d + 4
	if H&3 != 0 {
		n = H
		goto d
	}
	j = H
c:
	aa = j - 5
	ab = j - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	I = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = I
		goto K
	}
	ag = ad
	J = I
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a1 != 0 {
		ag = ai
		J = J + ah
		goto L
	}
	n = ai
d:
	K = n - d
M:
	L = aW
	o = K
	t = K + 10
	N = d
	goto r
J:
	K = 0
	goto M
s:
	u = 0
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	w = u
	O = t
	ak = u
	al = u
O:
	bc = m.G1
	if bc == 2 {
		goto P
	}
	am = u
Q:
	bj = m.G1
	if bj == 0 {
		goto R
	}
	P = ak
	Q = al
S:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(am == an) != 0 {
		goto T
	}
	ao = w
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G1
	if bz == 1 {
		B = L
		C = F
		D = 0
		goto b
	}
	c = ap
	goto t
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a8
	O = a9
	ak = bb
	al = ba
	goto O
W:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	ap = 0
	goto g
P:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	am = bi
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	P = bl
	Q = bk
	goto S
T:
	m.StepsLeft = b - 1
	bn = Fn5881(m, P, w, O, Q)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto W
	}
	ao = bn
	goto U
V:
	ap = ao
	goto g
u:
	aq = c + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&32 != 0 {
		goto X
	}
	k = aq
Y:
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bD)
	b2 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(k))) = b2
	if o == 0 {
		R = k
		goto h
	}
	if o == 0 {
		R = k
		goto h
	}
	ar = k + 10
	base.MemoryCopy(m, ar, N, o)
	R = ar
h:
	S = R
	goto v
X:
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = bC
	goto Y
w:
	m.StepsLeft = b - 1
	Fn5915(m, c, t)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		B = c
		C = S
		D = as
		goto b
	}
	goto x
y:
	y = S
	goto z
A:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bI&8 != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		B = c
		C = y
		D = 2
		goto b
	}
	goto a
D:
	m.StepsLeft = b - 1
	bM = Fn4098(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		B = c
		C = y
		D = 3
		goto b
	}
	at = bM
	goto E
F:
	au = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if au != 0 {
		z = au
		goto f
	}
	m.StepsLeft = b
	return 0
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if bQ != 1 {
		A = i
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	av = 1
	goto H
I:
	m.StepsLeft = b
	return A
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[75]))
	k = a5
	goto p
q:
	m.StepsLeft = b - 1
	a7 = Fn3112(m, c, k)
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
	ba = Fn6687(m, h, d, i)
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
	bv = Fn1919(m, J)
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
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	if by <= am {
		R = 0
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[14])))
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
	bQ = Fn6710(m, f, y, z, K)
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
	Fn2967(m, ce)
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
	Fn6694(m, Z)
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
	Fn2967(m, cp)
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
	Fn2967(m, cs)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(g+48)))
	m.StepsLeft = b - 1
	Fn2967(m, ct)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
J:
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b - 1
	Fn2365(m, 16842467, 0)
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
	cJ = Fn6687(m, N, ab, ac)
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
func Fn6832(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, c, V, F int32
	var W, l, h, aL, aM, aN, aO, aP, aQ, aR, r, aS, aT, X, aU, s int32
	var d, aV, G, Y, H, aW, Z, I, aX, aY, aZ, a0, a1, aa, a2, a3 int32
	var ab, ac, a4, a5, a6, a7, a8, a9, ba, ad, bb, bc, ae, bd, t, u int32
	var be, bf, af, v, bg, ag, bh, bi, ah, J, bj, bk, bl, bm, bn, bo int32
	var bp, ai, bq, br, bs, aj, bt, e, bu, bv, ak, bw, al, i, w, bx int32
	var x, by, bz, y, n, o, bA, bB, am, bC, z, bD, an, bE, ao, ap int32
	var j, A, B, C, aq, bF, ar, K, L, N, p, bG, as, bH, D, O int32
	var bI, at, au, av, bJ, E, P, bK, bL, bM, aw, bN, ax, bO, q, bP int32
	var ay, az, bQ, Q, R, S, T, U, bR, bS, bT, bU, bV, bW, k, bX int32
	var bY, bZ int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	c = l0
	V = f
	F = f
	W = f
	l = f
	h = f
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	r = f
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	s = V
	d = W
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	H = s
n:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(r == Z) != 0 {
		goto o
	}
	e = F
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	i = H
	w = l
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	y = e
	n = w
	o = h
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	z = y
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	ao = i
	ap = z
x:
	j = ao
	A = ap
	B = n
	C = o
a:
	if j != 0 {
		goto y
	}
	aq = c + 16
z:
	bF = m.G1
	if bF != 0 {
		goto A
	}
	ar = aq
B:
	K = j
	L = B
	N = C
	p = ar
c:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	D = K
	O = L
D:
	bI = m.G1
	if D != 0 {
		goto E
	}
	at = 1
F:
	if at != 0 {
		goto G
	}
	az = D
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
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
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = aF
	V = aG
	F = aK
	W = aH
	l = aI
	h = aJ
	goto h
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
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
	r = aR
	goto j
k:
	aT = m.G0
	X = aT - 16
	m.G0 = X
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = base.B2i32(aU&1 == 0)
	d = X
	goto l
m:
	if s == 0 {
		goto J
	}
	Y = s
K:
	K = Y
	L = l
	N = h
	p = c + 16
	goto c
L:
	H = G
	goto n
J:
	G = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if G != 0 {
		goto L
	}
	Y = G
	goto K
o:
	I = 0
	aX = m.G1
	if aX == 2 {
		goto M
	}
	ab = I
	ac = I
N:
	a4 = m.G1
	if a4 == 2 {
		goto O
	}
	ad = I
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	t = ab
	u = ac
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	v = t
T:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(ad == ag) != 0 {
		goto U
	}
	ah = v
V:
	J = ah
d:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		Q = H
		R = F
		S = l
		T = h
		U = 0
		goto b
	}
	e = aj
	goto p
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a2
	ac = a3
	goto N
X:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	aj = 0
	goto e
O:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto P
Q:
	bc = m.G0
	ae = bc - 16
	m.G0 = ae
	bd = *(*int32)(unsafe.Add(a, _consts[76]))
	t = bd
	u = ae
	goto R
S:
	if t == 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, _consts[77]))
	if bf == 0 {
		J = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	v = af
	goto T
Y:
	J = 18637072
	goto d
U:
	m.StepsLeft = b - 1
	bh = Fn7216(m, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto X
	}
	ah = bh
	goto V
W:
	m.G0 = u + 16
	aj = J
	goto e
q:
	if e == 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if bv != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if ak == 0 {
		K = ak
		L = l
		N = h
		p = c + 16
		goto c
	}
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	al = 0
	i = al
	w = base.B2i32(bw&1 == al)
	goto r
s:
	if w != 0 {
		j = i
		A = e
		B = w
		C = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+96)))
	by = base.B2i32(x == 0)
	if x == 0 {
		j = i
		A = e
		B = x
		C = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	y = bz
	n = x
	o = d + 12
	goto t
u:
	m.StepsLeft = b - 1
	bB = Fn5818(m, n, y, o)
	a = m.M
	b = m.StepsLeft
	am = 1
	bC = m.G1
	if bC == am {
		Q = i
		R = y
		S = n
		T = o
		U = am
		goto b
	}
	z = bB
	goto v
w:
	an = base.B2i32(z == 0)
	if z == 0 {
		j = i
		A = an
		B = n
		C = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = bE
	ap = an
	goto x
y:
	aq = j
	goto z
A:
	ar = A
	goto B
C:
	as = p + 12
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bH
	O = as
	goto D
E:
	at = bI
	goto F
G:
	au = D
	av = N
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	E = au
	P = av
ab:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(r == 2) != 0 {
		goto ac
	}
	aw = E
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	ay = aw
af:
	az = ay
	goto H
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	E = d + 8
	P = d + 4
	goto ab
ac:
	m.StepsLeft = b - 1
	bL = Fn5064(m, c, p, 0, E, P)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		Q = E
		R = p
		S = O
		T = P
		U = 2
		goto b
	}
	aw = bL
	goto ad
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 10 {
		goto ag
	}
	q = ax
ah:
	bP = base.B2i32(q == 0)
	if q == 0 {
		au = q
		av = bP
		goto Z
	}
	ay = q
	goto af
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	q = bO
	goto ah
I:
	m.G0 = d + 16
	m.StepsLeft = b
	return az
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, F int32
	var G, k, ae, af, l, ag, g, aT, aU, aV, aW, aX, aY, aZ, s, a0 int32
	var a1, ah, ai, c, H, n, a2, I, a3, J, t, a4, aj, K, a5, ak int32
	var L, a6, a7, a8, a9, ba, al, bb, bc, am, an, bd, be, bf, bg, bh int32
	var bi, bj, ao, bk, bl, ap, bm, u, v, bn, bo, aq, w, bp, ar, bq int32
	var br, as, N, bs, bt, bu, bv, bw, bx, by, at, bz, bA, bB, au, bC int32
	var d, bD, bE, bF, av, bG, i, x, bH, O, bI, y, o, p, bJ, bK int32
	var aw, bL, z, bM, bN, ax, j, A, B, C, ay, bO, az, P, Q, R int32
	var D, bP, bQ, bR, aA, bS, bT, bU, bV, bW, q, bX, bY, bZ, b0, b1 int32
	var S, T, E, U, V, b2, b3, b4, b5, b6, b7, b8, W, b9, aB, ca int32
	var cb, X, cc, cd, Y, ce, cf, aC, cg, ch, aD, aE, aF, ci, cj, ck int32
	var cl, cm, cn, r, co, cp, cq, cr, cs, Z, aa, ab, ac, ad, ct, cu int32
	var cv, cw, cx, cy, f, cz, cA, cB int32
	_ = cf
	h = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	F = l0
	G = l1
	k = l2
	ae = h
	af = h
	l = h
	ag = h
	g = h
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	s = h
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	c = G
	H = ae
	n = ag
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	J = H
	t = af
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	K = J
s:
	a5 = m.G1
	ak = 0
	if base.B2i32(a5 == ak)|base.B2i32(s == ak) != 0 {
		goto t
	}
	d = t
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	i = K
	x = l
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	y = d
	o = x
	p = g
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	z = y
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	ax = i
C:
	j = ax
	A = z
	B = o
	C = p
b:
	if j != 0 {
		goto D
	}
	ay = c + 16
E:
	bO = m.G1
	if bO != 0 {
		goto F
	}
	az = ay
G:
	P = A
	Q = B
	R = C
	D = az
d:
	bP = m.G1
	if bP == 0 {
		goto H
	}
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(s == 2) != 0 {
		goto J
	}
a:
	cs = m.G1
	if cs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = aL
	G = aS
	k = aM
	ae = aN
	af = aO
	l = aQ
	ag = aP
	g = aR
	goto k
c:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 32
	m.StepsLeft = b
	return 0
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto m
n:
	a1 = m.G0
	ah = a1 - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(G+8)))
	c = ai
	H = base.B2i32(ai == 0)
	n = ah
	goto o
p:
	if H != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = base.B2i32(I&30 != 2)
	if I&30 != 2 {
		goto a
	}
	J = base.B2i32(I&65536 == 0)
	t = a3
	goto q
r:
	if J == 0 {
		goto L
	}
M:
	P = t
	Q = l
	R = g
	D = c + 16
	goto d
N:
	K = aj
	goto s
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj != 0 {
		goto N
	}
	goto M
t:
	L = 0
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	am = L
	an = L
P:
	bd = m.G1
	if bd == 2 {
		goto Q
	}
	ao = L
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	u = am
	v = an
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	w = u
V:
	bp = m.G1
	ar = 0
	if base.B2i32(bp == ar)|base.B2i32(ao == ar) != 0 {
		goto W
	}
	as = w
X:
	N = as
e:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G1
	if bC == 1 {
		Z = K
		aa = t
		ab = l
		ac = g
		ad = 0
		goto c
	}
	d = au
	goto u
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = bb
	an = bc
	goto P
Z:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	au = 0
	goto f
Q:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ao = bj
	goto R
S:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, _consts[76]))
	u = bm
	v = ap
	goto T
U:
	if u == 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, _consts[77]))
	if bo == 0 {
		N = u
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	w = aq
	goto V
aa:
	N = 18637072
	goto e
W:
	m.StepsLeft = b - 1
	bq = Fn7216(m, w)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Z
	}
	as = bq
	goto X
Y:
	m.G0 = v + 16
	au = N
	goto f
v:
	if d == 0 {
		goto g
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bE != 0 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bF == 0 {
		P = d
		Q = l
		R = g
		D = c + 16
		goto d
	}
g:
	av = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = av
	x = base.B2i32(bG&1 == av)
	goto w
x:
	if x != 0 {
		j = i
		A = d
		B = x
		C = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if O == 0 {
		j = i
		A = d
		B = O
		C = g
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	y = bI
	o = O
	p = n + 12
	goto y
z:
	m.StepsLeft = b - 1
	bK = Fn5818(m, o, y, p)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bL = m.G1
	if bL == aw {
		Z = i
		aa = y
		ab = o
		ac = p
		ad = aw
		goto c
	}
	z = bK
	goto A
B:
	if z == 0 {
		j = i
		A = z
		B = o
		C = p
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = bN
	goto C
D:
	ay = j
	goto E
F:
	az = j
	goto G
H:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+78))))
	if bQ&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = F
	goto I
J:
	aA = 0
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	S = 3998
	T = c
	E = k
	U = k
	V = aA
ac:
	b2 = m.G1
	if b2 == 2 {
		goto ad
	}
	W = aA
ae:
	b9 = m.G1
	aB = 0
	if base.B2i32(b9 == aB)|base.B2i32(W == aB) != 0 {
		goto af
	}
	X = E
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	Y = V
ai:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(W == 1) != 0 {
		goto aj
	}
ak:
	ch = m.G1
	if ch == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cr = m.G1
	if cr == 1 {
		Z = D
		aa = P
		ab = Q
		ac = R
		ad = 2
		goto c
	}
	goto a
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = bX
	T = b1
	E = bY
	U = bZ
	V = b0
	goto ac
i:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aE
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	goto h
ad:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	W = b8
	goto ae
af:
	m.StepsLeft = b - 1
	ca = Fn2852(m, E)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aD = E
		aE = V
		aF = 0
		goto i
	}
	X = ca
	goto ag
ah:
	m.StepsLeft = b - 1
	cd = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	Y = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	cf = Fn6480(m, S, T, X, U, 0, Y)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cg = m.G1
	if cg == aC {
		aD = X
		aE = Y
		aF = aC
		goto i
	}
	goto ak
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
}
func Fn6996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4007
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
	bk = Fn1420(m, D)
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
	bp = Fn1430(m, i, s, u)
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
	bu = Fn1431(m, i)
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
	bA = Fn3094(m)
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
	bT = Fn7053(m, x, X, K)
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
func Fn7044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, aB, p, d int32
	var k, f, P, Q, R, aC, aD, aE, aF, aG, aH, aI, q, aJ, aK, S int32
	var aL, r, s, l, aM, aN, v, T, aO, U, V, aP, W, b, w, aQ int32
	var X, aR, aS, Y, aT, Z, t, n, aU, aV, aa, x, aW, aX, ab, y int32
	var z, aY, aZ, a0, a1, a2, a3, A, a4, a5, a6, B, C, D, a7, a8 int32
	var a9, ba, bb, bc, bd, ac, be, u, bf, ad, bg, bh, ae, bi, bj, bk int32
	var bl, bm, bn, bo, E, bp, bq, br, af, ag, bs, e, bt, bu, F, bv int32
	var bw, bx, by, bz, i, ah, G, g, ai, bA, aj, ak, al, H, am, an int32
	var ao, bB, ap, bC, bD, bE, I, J, K, L, N, O, bF, bG, bH, bI int32
	var bJ, bK, j, bL, bM, bN int32
	o = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	p = l0
	d = l1
	k = l2
	f = l3
	P = o
	Q = o
	R = o
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	q = o
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	r = P
	s = Q
	l = R
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	w = p
n:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(q == X) != 0 {
		goto o
	}
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	Y = w
r:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	Z = 0
t:
	t = Y
	n = Z
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	z = r
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	e = z
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	H = t
	am = d
	an = k
	ao = n
A:
	bB = m.G1
	if H != 0 {
		goto B
	}
	ap = 1
C:
	if ap != 0 {
		goto D
	}
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = av
	d = aB
	k = aw
	f = ax
	P = ay
	Q = az
	R = aA
	goto h
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = O
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = c
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	q = aI
	goto j
k:
	aK = m.G0
	S = aK - 16
	m.G0 = S
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aL&31 - 2
	s = d
	l = S
	goto l
m:
	switch r {
	case 0:
		t = p
		n = s
		goto u
	case 1:
		Y = p
		goto r
	default:
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aN & 31
G:
	switch T {
	case 0:
		W = 16903930
		goto d
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
		goto S
	case 13:
		goto T
	case 14:
		goto U
	case 15:
		goto V
	default:
	case 17:
		goto W
	case 18:
		goto X
	case 19:
		goto Y
	case 20:
		goto Z
	case 21:
		goto aa
	case 22:
		goto ab
	case 26:
		goto ac
	case 28:
		goto ad
	case 29:
		goto ae
	case 30:
		goto af
	}
	b = 16825688
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	w = b
	goto n
d:
	b = W
	goto a
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[78])))
	W = aP
	goto d
c:
	v = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(v) <= 5)&(int32(base.Ui32(int32(43))>>(uint(v)%32))&1) != 0 {
		goto ag
	}
	T = d&1 | 20
	goto G
S:
	if d == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = *(*int32)(unsafe.Add(a, uint32(aO&-2)))
	if U != 0 {
		goto ai
	}
	V = 16911187
aj:
	b = V
	goto a
ae:
	b = 16904763
	goto a
af:
	b = 16910090
	goto a
ad:
	b = 16894462
	goto a
ac:
	b = 16897944
	goto a
ab:
	b = 16902827
	goto a
aa:
	b = 16899945
	goto a
Z:
	b = 16900127
	goto a
Y:
	b = 16903633
	goto a
X:
	b = 16903338
	goto a
W:
	b = 16900328
	goto a
V:
	b = 16900966
	goto a
U:
	b = 16891335
	goto a
T:
	b = 16901692
	goto a
R:
	b = 16904471
	goto a
Q:
	b = 16899954
	goto a
P:
	b = 16893795
	goto a
O:
	b = 16901660
	goto a
N:
	b = 16891077
	goto a
M:
	b = 16897654
	goto a
L:
	b = 16902059
	goto a
K:
	b = 16893873
	goto a
J:
	b = 16904394
	goto a
I:
	b = 16894406
	goto a
H:
	b = 16893857
	goto a
ah:
	b = 16911187
	goto a
ai:
	V = U
	goto aj
o:
	m.StepsLeft = c - 1
	Fn2365(m, 16807532, l)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		I = w
		J = d
		K = k
		L = r
		N = s
		O = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = s
	goto t
v:
	aV = base.B2i32(f == 0)
	if f == 0 {
		y = aV
		goto e
	}
	aa = f + 4
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x + 1
	aW = base.B2i32(x == 0)
	if x == 0 {
		y = aW
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ab = aX | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ab)
	y = ab
e:
	z = y
	goto w
x:
	aZ = m.G1
	if aZ == 2 {
		goto ak
	}
	B = 6
	C = n
	D = 20
al:
	a7 = m.G1
	if a7 == 2 {
		goto am
	}
	ac = 0
an:
	be = m.G1
	if be == 0 {
		goto ao
	}
	u = B
ap:
	bf = m.G1
	ad = 0
	if base.B2i32(bf == ad)|base.B2i32(ac == ad) != 0 {
		goto aq
	}
	ae = u
ar:
	bi = m.G1
	if bi == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 1
	bs = m.G1
	if bs == ag {
		I = t
		J = d
		K = k
		L = z
		N = n
		O = ag
		goto b
	}
	e = af
	goto y
ak:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = a4
	C = a5
	D = a6
	goto al
at:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	af = 0
	goto f
am:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto an
ao:
	u = B<<12 | 256 | 26
	goto ap
aq:
	m.StepsLeft = c - 1
	bg = Fn2815(m, C, u, D)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto at
	}
	ae = bg
	goto ar
as:
	af = ae
	goto f
z:
	bu = m.G0
	F = bu - 16
	m.G0 = F
	bv = *(*int32)(unsafe.Add(a, _consts[18]))
	if bv == 0 {
		goto au
	}
av:
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = t
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, _consts[17]))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+200))))
	i = bx
	ah = n
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = i&-1835009 | ((bz^-1)&1<<20 | k<<18)
	if i != G {
		goto ax
	}
	aj = i
	ak = G
	al = ah
ay:
	H = base.B2i32(f == 0)
	am = aj
	an = ak
	ao = al
	goto A
au:
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bw
	goto av
ax:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == i {
		goto az
	}
	ai = g
aA:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	bA = base.B2i32(i != g)
	if i != g {
		i = g
		ah = g
		goto aw
	}
	aj = g
	ak = bA
	al = g
	goto ay
az:
	ai = G
	goto aA
B:
	ap = bB
	goto C
D:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(q == 2) != 0 {
		goto aB
	}
aC:
	goto E
aB:
	m.StepsLeft = c - 1
	Fn7045(m, e)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		I = H
		J = am
		K = an
		L = e
		N = ao
		O = 2
		goto b
	}
	goto aC
F:
	m.G0 = l + 16
	m.StepsLeft = c
	return e
}
func Fn7068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = Fn7022(m, C, D, c, al)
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
	K = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bl = Fn7069(m, p, g, c)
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
	Fn2365(m, 16864058, 0)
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
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aQ
	bO = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn6958(m, bO)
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
	bS = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(bS) <= uint32(u) {
		h = H
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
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
	w = 16795339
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
	cl = Fn7081(m)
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
	cp = Fn7181(m, L)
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
	cu = Fn2352(m, 0, N, O, w, l)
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
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	cy = *(*int32)(unsafe.Add(a, _consts[37]))
	as = cx
	at = cy
	au = e + 12
	goto al
am:
	a3 = 1
	m.StepsLeft = b - 1
	cA = Fn7065(m, as, at, a3, au)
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
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn7107(m, q, j, f, C)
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
	dq = *(*int32)(unsafe.Add(a, _consts[28]))
	U = dq
	goto aF
aG:
	m.StepsLeft = b - 1
	ds = Fn1414(m, U, k)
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
	Fn1418(m, d, 0, k, T, d)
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
	Fn2365(m, 16864058, 0)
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
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ai, aj, ak, al, am, k, an, ao, ap, aq, ar, l, g, n, T int32
	var U, as, at, au, av, aw, ax, ay, h, az, V, W, c, d, J, aA int32
	var X, Y, aB, aC, K, o, Z, L, B, C, p, aD, aa, aE, aF, N int32
	var aG, D, O, i, P, aH, aI, ab, aJ, Q, aK, aL, ac, ad, E, q int32
	var F, e, j, aM, aN, aO, ae, af, aP, aQ, aR, ag, R, aS, aT, aU int32
	var r, G, H, s, I, aV, aW, aX, ah, S, aY, f, aZ, t, u, v int32
	var w, x, y, a0, a1, a2, a3, a4, a5, z, a6, a7, a8 int32
	A = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	l = l0
	g = l1
	n = l2
	T = A
	U = A
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	h = A
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	c = T
	d = U
	J = A
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	Y = J
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	B = l
	C = g
	p = n
m:
	aD = m.G1
	aa = 0
	if base.B2i32(aD == aa)|base.B2i32(h == aa) != 0 {
		goto n
	}
	N = c
o:
	aG = m.G1
	if aG == 0 {
		E = B
		q = C
		F = p
		e = N
		j = d
		goto p
	}
	D = B
	O = C
	i = p
	P = N
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	Q = P
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	ac = O
	ad = d
u:
	E = D
	q = ac
	F = i
	e = Q
	j = ad
p:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto v
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ae = base.B2i32(aO&1 == 0)
w:
	if ae != 0 {
		goto x
	}
	af = 1
y:
	if af != 0 {
		goto z
	}
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	R = E
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	r = R
	G = q
	H = F
	s = e
	I = j
c:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	ah = r
	S = s
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
L:
	f = S
a:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = an
	g = ar
	n = ao
	T = ap
	U = aq
	goto e
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto g
h:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = 0
	c = W
	d = V
	J = base.B2i32(V == W)
	goto i
j:
	if J != 0 {
		f = c
		goto a
	}
	if d&3 != 0 {
		f = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&31 != 26 {
		f = c
		goto a
	}
	Y = int32(uint32(X)>>12)&31 - 1
	goto k
l:
	switch Y {
	case 0:
		D = l
		O = g
		i = n
		P = c
		goto q
	case 1:
	default:
		f = c
		goto a
	case 5:
		r = l
		G = g
		H = n
		s = c
		I = d
		goto c
	}
	aC = base.B2i32(g == 0)
	if g == 0 {
		r = aC
		G = g
		H = n
		s = c
		I = d
		goto c
	}
	K = d + 4
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	if o == 0 {
		f = c
		goto a
	}
	if o&3 != 0 {
		f = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z&31 != 26 {
		f = c
		goto a
	}
	L = int32(uint32(Z)>>12)&31 - 1
	switch L {
	case 0:
	case 1, 5:
		r = K
		G = L
		H = o
		s = c
		I = d
		goto c
	default:
		f = c
		goto a
	}
	B = K
	C = L
	p = o
	goto m
n:
	m.StepsLeft = b - 1
	aE = Fn6942(m, p)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = B
		u = C
		v = p
		w = c
		x = d
		y = 0
		goto b
	}
	N = aE
	goto o
r:
	m.StepsLeft = b - 1
	aI = Fn6942(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aJ = m.G1
	if aJ == ab {
		t = D
		u = O
		v = i
		w = P
		x = d
		y = ab
		goto b
	}
	Q = aI
	goto s
t:
	aL = base.B2i32(i == 0)
	if i == 0 {
		ah = D
		S = Q
		goto J
	}
	ac = aL
	ad = i
	goto u
v:
	ae = q
	goto w
x:
	af = aM
	goto y
z:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	goto A
N:
	m.StepsLeft = b - 1
	Fn6946(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		t = E
		u = q
		v = F
		w = e
		x = j
		y = 2
		goto b
	}
	goto O
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	if e == 0 {
		f = e
		goto a
	}
	ag = e & 3
	if ag != 0 {
		f = e
		goto a
	}
	R = ag
	goto C
D:
	m.StepsLeft = b - 1
	Fn2819(m, j, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		t = R
		u = q
		v = F
		w = e
		x = j
		y = 3
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return e
G:
	m.StepsLeft = b - 1
	Fn2365(m, 16864121, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		t = r
		u = G
		v = H
		w = s
		x = I
		y = 4
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(ah))) = S
	goto L
M:
	m.StepsLeft = b
	return f
}
func Fn7399(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, t, aq, ar, as, at, c, i, U, j, au int32
	var av, aw, ax, ay, az, aA, e, aB, f, aC, aD, V, W, J, u, v int32
	var aE, w, K, L, aF, X, aG, aH, Y, aI, Z, aJ, aa, ab, ac, d int32
	var x, y, z, aK, A, B, ad, aL, aM, ae, C, g, h, aN, k, aO int32
	var aP, aQ, aR, aS, aT, af, aU, aV, N, O, aW, P, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, ag, a5, a6, a7, a8, a9, ba, bb, bc, bd, ah, be int32
	var bf, bg, ai, bh, bi, aj, bj, Q, bk, bl, bm, D, bn, bo, bp, ak int32
	var R, E, S, T, bq, l, F, G, H, br, bs, bt, n, o, p, q int32
	var r, bu, bv, bw, bx, by, bz, I, bA, bB, bC int32
	_, _ = a5, bl
	s = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	c = l0
	i = s
	U = s
	j = s
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	e = s
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	f = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	J = i
	u = f
	v = j
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	L = J
n:
	aF = m.G1
	X = 0
	if base.B2i32(aF == X)|base.B2i32(e == X) != 0 {
		goto o
	}
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	Y = L
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	d = c
	x = Y
	y = u
	z = v
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	C = x
	g = y
	h = z
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	k = C
x:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	aj = k
B:
	bj = m.G1
	if bj != 0 {
		goto C
	}
	Q = 0
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	D = Q
G:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	ak = D
I:
	R = d
	E = ak
	S = g
	T = h
c:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	l = R
	F = E
	G = S
	H = T
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aq
	i = at
	U = ar
	j = as
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	e = aA
	goto h
i:
	f = U
	goto j
k:
	if f != 0 {
		l = c
		F = i
		G = f
		H = j
		goto b
	}
	if c&3 != 0 {
		l = c
		F = i
		G = f
		H = j
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		l = c
		F = i
		G = f
		H = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	J = W
	u = W
	v = V
	goto l
m:
	w = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18013944 {
		Y = w
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if K != 0 {
		w = K
		goto N
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, u, 18013944)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		n = c
		o = L
		p = u
		q = v
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = c + 20
	if v&1 != 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aJ
P:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	d = ac
	x = -1
	y = base.B2i32(ac == 0)
	z = ab
	goto t
O:
	aa = Z
	goto P
u:
	if y != 0 {
		R = d
		E = x
		S = y
		T = z
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if B != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(A)))
		C = ae
		g = base.B2i32(B == ae)
		h = B
		goto v
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A+84))))
	aL = base.B2i32(ad&31 == 0)
	if ad&31 == 0 {
		R = aL
		E = x
		S = A
		T = B
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A+40)))
	m.StepsLeft = b
	return aM
w:
	if g != 0 {
		aj = C
		goto B
	}
	k = (h - C) >> 2
	goto x
y:
	aP = m.G1
	if aP == 2 {
		goto Q
	}
	N = d
	O = k
R:
	aW = m.G1
	if aW != 0 {
		goto S
	}
	P = O - 1
T:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto U
	}
	ag = 0
V:
	if base.B2i32(aX == 0)|base.B2i32(ag == 0) != 0 {
		goto W
	}
X:
	a7 = m.G1
	if a7 == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	bh = m.G1
	if bh == ai {
		n = d
		o = k
		p = g
		q = h
		r = ai
		goto a
	}
	goto z
Y:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	goto d
Q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	aV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	N = aU
	O = aV
	goto R
S:
	P = O
	goto T
U:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ag = a4
	goto V
W:
	m.StepsLeft = b - 1
	a5 = Fn4027(m, N, P)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto Y
	}
	goto X
A:
	D = k - 1
	goto G
C:
	Q = aj
	goto D
E:
	m.StepsLeft = b - 1
	bl = Fn4027(m, d, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = d
		o = Q
		p = g
		q = h
		r = 2
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	bo = Fn4029(m, d, D)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = d
		o = D
		p = g
		q = h
		r = 3
		goto a
	}
	ak = bo
	goto I
J:
	m.StepsLeft = b
	return E
K:
	m.StepsLeft = b - 1
	Fn2372(m, l, 16825521)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = l
		o = F
		p = G
		q = H
		r = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7405(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, aG, c, V, l int32
	var n, W, o, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, N, h, p int32
	var aQ, aR, X, Y, O, A, q, aS, r, Z, P, Q, R, aT, aa, aU int32
	var aV, B, C, aW, ab, aX, S, aY, D, d, aZ, ac, a0, a1, a2, a3 int32
	var a4, ad, a5, a6, E, ae, a7, a8, a9, ba, bb, bc, bd, af, be, bf int32
	var T, bg, ag, bh, bi, ah, bj, bk, bl, bm, bn, bo, bp, ai, bq, br int32
	var bs, aj, ak, bt, i, bu, bv, F, bw, al, am, j, s, U, bx, by int32
	var bz, G, bA, bB, bC, bD, an, H, ao, ap, aq, ar, as, at, au, av int32
	var bE, t, I, J, K, L, bF, bG, bH, u, v, w, x, y, z, bI int32
	var bJ, bK, bL, bM, bN, k, bO, bP, bQ int32
	_ = bB
	e = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	c = l0
	V = e
	l = e
	n = e
	W = e
	o = e
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	g = e
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	h = V
	p = W
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	O = h
	A = l
	q = n
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	Q = O
	R = o
m:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	B = Q
	C = R
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	D = c
	d = A
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	i = q
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	F = D
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	al = F
	am = B
y:
	j = al
	s = am
	U = C
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = U
B:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	aq = j
	ar = s
	as = G
F:
	at = aq
	au = ar
	av = as
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	t = at
	I = au
	J = d
	K = i
	L = av
b:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = aB
	V = aC
	l = aD
	n = aG
	W = aE
	o = aF
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = z
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return 0
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto g
h:
	aP = m.G0
	N = aP - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	h = base.B2i32(c == 0)
	p = N
	goto i
j:
	if h != 0 {
		t = c
		I = h
		J = l
		K = n
		L = o
		goto b
	}
	if c&3 != 0 {
		t = c
		I = h
		J = l
		K = n
		L = o
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 != 12 {
		t = c
		I = h
		J = l
		K = n
		L = o
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	O = Y
	A = Y
	q = X
	goto k
l:
	r = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.B2i32(r == 18014008)
	if r == 18014008 {
		B = r
		C = Z
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if P != 0 {
		r = P
		goto L
	}
	Q = P
	R = Z
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, A, 18014008)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		u = c
		v = Q
		w = A
		x = q
		y = R
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = c + 20
	if q&1 == 0 {
		goto M
	}
	S = ab
N:
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	D = aY
	d = S
	goto s
M:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	S = aX
	goto N
t:
	ac = 0
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	E = D
	ae = ac
P:
	a7 = m.G1
	if a7 == 2 {
		goto Q
	}
	af = ac
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	T = ae
T:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(af == ag) != 0 {
		goto U
	}
	ah = E
V:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bt = m.G1
	if bt == ak {
		u = D
		v = B
		w = d
		x = q
		y = C
		z = ak
		goto a
	}
	i = aj
	goto u
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	E = a5
	ae = a6
	goto P
X:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = T
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	aj = 0
	goto c
Q:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = bd
	goto R
S:
	bf = *(*int32)(unsafe.Add(a, _consts[28]))
	T = bf
	goto T
U:
	m.StepsLeft = b - 1
	bh = Fn1414(m, T, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto X
	}
	ah = bh
	goto V
W:
	aj = ah
	goto c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.B2i32(bv <= 0)
	goto w
x:
	if F != 0 {
		at = F
		au = B
		av = C
		goto G
	}
	al = d + 12
	am = 0
	goto y
A:
	m.StepsLeft = b - 1
	by = Fn7406(m, j)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		u = j
		v = s
		w = d
		x = i
		y = U
		z = 2
		goto a
	}
	G = by
	goto B
C:
	m.StepsLeft = b - 1
	bB = Fn1428(m, i, G)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		u = j
		v = s
		w = d
		x = i
		y = G
		z = 3
		goto a
	}
	goto D
E:
	an = j + 12
	H = s + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = base.B2i32(H < ao)
	if H < ao {
		j = an
		s = H
		U = ap
		goto z
	}
	aq = an
	ar = H
	as = ap
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	m.G0 = p + 16
	m.StepsLeft = b
	return i
I:
	m.StepsLeft = b - 1
	Fn2372(m, t, 16871413)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		u = t
		v = I
		w = J
		x = K
		y = L
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7457(m *base.Module, l0 int32, l1 int32) {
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
	if t == 18014448 {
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
	Fn2371(m, r, 18014448)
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
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	if ak != 0 {
		x = ak
		y = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bl = Fn4774(m, C, U, V, W, ap)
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
	Fn2372(m, o, 16787214)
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
func Fn7470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, au, av, aw, ax, s, ay, az, aA, aB, U, c, n, o, aC int32
	var aD, aE, aF, aG, aH, aI, e, aJ, t, aK, V, W, aL, X, Y, C int32
	var u, v, aM, w, D, E, aN, Z, aO, aP, aa, aQ, ab, aR, F, aS int32
	var aT, ac, G, ad, aU, aV, x, d, f, aW, H, I, aX, aY, ae, aZ int32
	var af, ag, a0, y, a1, J, a2, a3, a4, a5, a6, g, a7, a8, a9, ba int32
	var bb, bc, K, L, N, z, ah, ai, bd, be, bf, bg, bh, bi, bj, aj int32
	var bk, bl, O, ak, P, Q, bm, al, bn, bo, am, bp, bq, br, bs, bt int32
	var bu, bv, h, bw, bx, by, an, bz, R, bA, S, bB, bC, bD, ao, bE int32
	var ap, p, q, r, bF, bG, bH, aq, ar, as, bI, bJ, T, bK, bL, bM int32
	var i, j, k, l, bN, bO, bP, bQ, bR, bS, A, bT, bU, bV int32
	B = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	U = l0
	c = l1
	n = B
	o = B
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = B
g:
	aJ = m.G1
	if aJ != 0 {
		goto h
	}
	t = base.B2i32(c == 0)
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	C = t
	u = n
	v = o
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	E = C
m:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(e == Z) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	aa = E
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	x = aa
	d = u
	f = v
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	I = x
u:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	af = I
w:
	if d != 0 {
		goto x
	}
	ag = 4248
y:
	a0 = m.G1
	if a0 != 0 {
		goto z
	}
	y = ag
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	R = y
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	S = R
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	ao = S
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	p = ao
	q = d
	r = f
b:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	aq = p
	ar = q
	as = r
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	T = aq
N:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	U = ay
	c = aB
	n = az
	o = aA
	goto e
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = l
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	e = aI
	goto g
h:
	t = U
	goto i
j:
	if t != 0 {
		p = t
		q = n
		r = o
		goto b
	}
	V = c & 3
	if V != 0 {
		p = V
		q = n
		r = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = base.B2i32(W&31 != 12)
	if W&31 != 12 {
		p = aL
		q = n
		r = o
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	C = Y
	u = X
	v = Y
	goto k
l:
	w = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18014448 {
		aa = w
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if D != 0 {
		w = D
		goto R
	}
	E = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, v, 18014448)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = E
		j = u
		k = v
		l = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = c + 20
	if u&1 == 0 {
		goto S
	}
	F = ab
T:
	aS = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aT = m.G0
	ac = 16
	G = aT - ac
	m.G0 = G
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	aU = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	aV = Fn6941(m, aU)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + ac
	x = F
	d = aS
	f = base.B2i32(base.B2i32(aV != 0) == 0)
	goto s
S:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = aR
	goto T
t:
	if f != 0 {
		S = x
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if H != 0 {
		aq = H
		ar = d
		as = f
		goto L
	}
	I = H
	goto u
v:
	m.StepsLeft = b - 1
	aY = Fn7458(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aZ = m.G1
	if aZ == ae {
		i = I
		j = d
		k = f
		l = ae
		goto a
	}
	af = aY
	goto w
x:
	ag = 4247
	goto y
z:
	y = af
	goto A
B:
	J = 0
	a2 = m.G1
	if a2 == 2 {
		goto U
	}
	K = 369
	L = 10
	N = y
	z = c
	ah = J
	ai = J
V:
	bd = m.G1
	if bd == 2 {
		goto W
	}
	aj = J
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	P = ah
	Q = ai
Z:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(aj == al) != 0 {
		goto aa
	}
	am = z
ab:
	bp = m.G1
	if bp == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		i = y
		j = d
		k = f
		l = 2
		goto a
	}
	R = an
	goto C
U:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = a7
	L = a8
	N = a9
	z = ba
	ah = bc
	ai = bb
	goto V
ad:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	an = 0
	goto c
W:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto X
Y:
	bl = m.G0
	O = bl - 16
	m.G0 = O
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ak
	P = ak
	Q = O
	goto Z
aa:
	m.StepsLeft = b - 1
	bn = Fn2501(m, P, K, L, N, z)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto ad
	}
	am = bn
	goto ab
ac:
	m.G0 = Q + 16
	an = am
	goto c
D:
	m.StepsLeft = b
	return R
F:
	m.StepsLeft = b - 1
	bC = Fn7458(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = S
		j = d
		k = f
		l = 3
		goto a
	}
	ao = bC
	goto G
H:
	if d != 0 {
		goto ae
	}
	ap = 0
af:
	m.StepsLeft = b
	return ap
ae:
	ap = 6
	goto af
I:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16787214)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = p
		j = q
		k = r
		l = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bJ = *(*int32)(unsafe.Add(a, _consts[10]))
	T = bJ
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16840307, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = T
		j = ar
		k = as
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if D == 18014652 {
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
	Fn2371(m, e, 18014652)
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
	at = Fn5821(m, j, c, f)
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
	Fn2819(m, d, c)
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
	Fn2819(m, d, f)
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
	Fn2372(m, d, 16823129)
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
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	E = aG
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16862585, 0)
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
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, p int32
	var f, z, A, k, H, q, r, au, av, aw, ax, ay, az, aA, l, aB int32
	var s, aC, t, aD, aE, aF, I, g, J, n, o, aG, aH, B, K, L int32
	var u, aI, N, aJ, aK, O, c, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var P, aU, Q, R, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, a4, T int32
	var a5, a6, C, D, E, a7, U, a8, a9, ba, bb, bc, bd, be, V, bf int32
	var bg, bh, bi, bj, bk, bl, W, bm, bn, h, F, bo, X, bp, bq, br int32
	var bs, bt, bu, bv, bw, Y, bx, by, bz, bA, bB, bC, bD, Z, aa, ab int32
	var bE, ac, bF, bG, bH, bI, bJ, bK, bL, ad, bM, bN, bO, bP, bQ, bR int32
	var bS, ae, bT, bU, i, G, bV, af, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var ag, b4, b5, b6, b7, b8, b9, ca, v, w, x, y, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	_, _ = bp, bW
	j = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	p = l0
	f = l1
	z = l2
	A = l3
	k = l4
	H = j
	q = j
	r = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB != 0 {
		goto h
	}
	s = base.B2i32(331 <= uint32(k))
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	g = s
	J = j
	n = q
	o = r
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
m:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(l == N) != 0 {
		goto n
	}
	O = g
o:
	c = O
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
r:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	C = c
	D = n
	E = o
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	Z = C
	aa = D
	ab = E
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	m.StepsLeft = b
	return
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 32
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = am
	f = at
	z = an
	A = ao
	k = ap
	H = aq
	q = ar
	r = as
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = y
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
	m.StepsLeft = b
	return
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto g
h:
	s = H
	goto i
j:
	if s != 0 {
		C = s
		D = q
		E = r
		goto v
	}
	t = k * 12
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[81]))))
	if aD != 0 {
		Z = t
		aa = q
		ab = r
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[82]))))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	g = I
	J = base.B2i32(I == 0)
	n = aE
	o = aF
	goto k
l:
	if J != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = *(*int32)(unsafe.Add(a, uint32(g+8)))
	K = aH - B
	L = g + B
	u = (-12 - L) & 3
	if uint32(K) < uint32(u) {
		goto b
	}
	if !(uint32(K-u) < 24) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = u + B + 24
		c = u + (L + 12)
		goto p
	}
b:
	goto m
n:
	m.StepsLeft = b - 1
	aJ = Fn7533(m, p, 24, 4)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		v = g
		w = n
		x = o
		y = 0
		goto a
	}
	O = aJ
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto r
s:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	P = 0
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
G:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(P == S) != 0 {
		goto H
	}
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
c:
	T = 1
	a5 = m.G1
	if a5 == T {
		v = c
		w = n
		x = o
		y = T
		goto a
	}
	goto t
K:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = aT
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == -1 {
		goto G
	}
	R = f + 4
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if aV == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = c
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	goto M
H:
	m.StepsLeft = b - 1
	Fn7532(m)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return
w:
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	V = U
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	W = U
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	F = V
S:
	bo = m.G1
	X = 0
	if base.B2i32(bo == X)|base.B2i32(W == X) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
W:
	bC = m.G1
	if bC == 1 {
		v = C
		w = D
		x = E
		y = 2
		goto a
	}
	goto x
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	V = be
	goto O
X:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + Y
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Y
	goto W
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	W = bl
	goto Q
R:
	bn = m.G0
	h = bn - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(h))) = 16921212
	F = h
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn8169(m, 18622928, 16974679, F)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	ad = ac
Z:
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	ae = ac
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	G = ad
ad:
	bV = m.G1
	af = 0
	if base.B2i32(bV == af)|base.B2i32(ae == af) != 0 {
		goto ae
	}
af:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
ah:
	b9 = m.G1
	if b9 == 1 {
		v = Z
		w = aa
		x = ab
		y = 3
		goto a
	}
	goto B
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ad = bL
	goto Z
ai:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + ag
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = G
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + ag
	goto ah
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ae = bS
	goto ab
ac:
	bU = m.G0
	i = bU - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(i))) = 16856721
	G = i
	goto ad
ae:
	m.StepsLeft = b - 1
	bW = Fn8169(m, 18622928, 16974679, G)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, j, ar, as, at, au, av, p, d, f, q int32
	var A, aw, ax, ay, az, aA, aB, aC, t, aD, B, u, c, aE, C, k int32
	var g, D, aF, aG, v, E, F, r, aH, G, aI, aJ, H, aK, aL, I int32
	var l, n, aM, w, J, s, K, x, L, N, O, e, h, P, aN, Q int32
	var R, y, S, aO, T, U, V, W, X, aP, Y, Z, aa, aQ, ab, aR int32
	var aS, aT, aU, aV, aW, aX, ac, aY, aZ, a0, a1, a2, a3, a4, ad, a5 int32
	var a6, z, a7, ae, af, a8, a9, ba, bb, bc, bd, be, bf, ag, bg, bh int32
	var bi, bj, bk, ah, bl, bm, ai, aj, ak, al, bn, bo, bp, bq, br, bs int32
	var o, bt, bu, bv int32
	var bw, bx, by int64
	_ = a8
	i = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	p = l0
	d = l1
	f = l2
	q = i
	A = i
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	t = i
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	u = i
	c = A
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	k = u
	g = q
	D = i
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
l:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(t == G) != 0 {
		goto m
	}
	H = g
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	I = c
p:
	l = H
	n = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	T = d
	U = n
s:
	V = T
	W = l
	X = U
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	Y = V
	Z = W
	aa = X
v:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	m.StepsLeft = b
	return
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = ar
	d = as
	f = at
	q = av
	A = au
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = al
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	u = base.B2i32(B == 0)
	c = B
	goto h
i:
	if u != 0 {
		V = d
		W = q
		X = c
		goto t
	}
	if 1073741824 <= uint32(c) {
		Y = d
		Z = q
		aa = c
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
	g = c << 2
	D = base.B2i32(C == 0)
	goto j
k:
	if D != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	v = *(*int32)(unsafe.Add(a, uint32(k+8)))
	E = aG - v
	F = k + v
	r = (-12 - F) & 3
	if uint32(E) < uint32(r) {
		goto b
	}
	if !(uint32(E-r) < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = r + (g + v)
		l = r + (F + 12)
		n = c
		goto q
	}
b:
	goto l
m:
	m.StepsLeft = b - 1
	aI = Fn7533(m, d, g, 4)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		ai = d
		aj = g
		ak = c
		al = 0
		goto a
	}
	H = aI
	goto n
o:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	I = aL
	goto p
r:
	w = 4
	J = *(*int32)(unsafe.Add(a, uint32(f+w)))
	s = (J - w) & -32
	K = s | w
	x = J - K
	L = x >> 2
	if x != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		goto B
	}
	y = s
	S = n
C:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l
	T = y
	U = S
	goto s
z:
	base.MemoryCopy(m, l+(n-L)<<2, K, x)
	goto A
B:
	O = 2
	e = N
	h = l + (n<<(uint(O)%32) - L<<(uint(O)%32)) - 28
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 28
	aN = *(*int32)(unsafe.Add(a, uint32(e+P)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aN
	bw = *(*int64)(unsafe.Add(a, uint32(e+20)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(h))) = by
	Q = h - P
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 0 {
		e = R
		h = Q
		goto D
	}
	y = e
	S = Q
	goto C
u:
	m.StepsLeft = b
	return
w:
	ab = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	ac = ab
F:
	aY = m.G1
	if aY == 2 {
		goto G
	}
	ad = ab
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	z = ac
J:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	ah = 1
	bl = m.G1
	if bl == ah {
		ai = Y
		aj = Z
		ak = aa
		al = ah
		goto a
	}
	goto x
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ac = aX
	goto F
O:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + ag
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	goto N
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ad = a4
	goto H
I:
	a6 = *(*int32)(unsafe.Add(a, _consts[84]))
	z = a6
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	a8 = Fn8174(m, 16965872, 33, af, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == af {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, j, u int32
	var c, n, J, p, k, al, am, an, ao, ap, aq, ar, v, as, at, b int32
	var au, av, aw, o, q, K, g, ax, w, x, y, z, A, B, ay, L int32
	var az, aA, C, aB, D, h, e, N, aC, r, aD, l, E, aE, O, aF int32
	var s, aG, P, F, G, H, Q, aH, aI, R, aJ, S, I, aK, T, U int32
	var V, W, X, Y, aL, aM, aN, aO, aP, aQ, i, aR, aS, aT int32
	t = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	j = l0
	u = l1
	c = l2
	n = l3
	J = t
	p = t
	k = 4
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	v = t
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	b = J
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	z = u
	A = n
	B = p
k:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(v == L) != 0 {
		goto l
	}
	C = j
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	D = C
	h = z
	e = A
	N = B
o:
	aC = m.G1
	if aC != 0 {
		goto p
	}
	r = base.B2i32(b == 0)
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	H = b
	Q = r
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	S = H
u:
	I = S
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ae
	u = ak
	c = af
	n = ag
	J = ai
	p = aj
	k = ah
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = X
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 28
	m.StepsLeft = d
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto g
h:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	b = at
	goto i
j:
	if n != 0 {
		D = j
		h = u
		e = n
		N = p
		goto o
	}
	av = base.B2i32(b == 0)
	if b == 0 {
		w = av
		x = n
		y = p
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = aw - o
	K = o + b
	g = (k - 1) & (-12 - K)
	if uint32(q) < uint32(g) {
		w = o
		x = g
		y = q
		goto a
	}
	ax = base.B2i32(uint32(q-g) < uint32(c))
	if uint32(q-g) < uint32(c) {
		w = o
		x = g
		y = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g + (o + c)
	m.StepsLeft = d
	return g + (K + 12)
a:
	z = w
	A = x
	B = y
	goto k
l:
	m.StepsLeft = d - 1
	az = Fn7533(m, j, c, k)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		T = j
		U = z
		V = A
		W = b
		X = B
		Y = 0
		goto c
	}
	C = az
	goto m
n:
	m.StepsLeft = d
	return C
p:
	r = N
	goto q
r:
	if r == 0 {
		goto x
	}
	aF = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		F = aF
		G = r
		goto b
	}
	m.StepsLeft = d
	return h
b:
	H = F
	Q = G
	goto s
y:
	s = (k - 1) & (0 - E)
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = aG - l
	if uint32(P) < uint32(s) {
		F = b
		G = l
		goto b
	}
	if uint32(P-s) < uint32(c) {
		F = b
		G = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s + (c + l)
	I = s + E
	goto v
x:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = l + b + 12
	if E != h+e {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = l - e
	if !(uint32(aE-O) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = c + O
		m.StepsLeft = d
		return h
	}
z:
	if uint32(e) < uint32(c) {
		goto y
	}
	m.StepsLeft = d
	return h
t:
	m.StepsLeft = d - 1
	aI = Fn7533(m, D, c, k)
	a = m.M
	d = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		T = D
		U = h
		V = e
		W = H
		X = Q
		Y = R
		goto c
	}
	S = aI
	goto u
w:
	if e != 0 {
		goto A
	}
B:
	m.StepsLeft = d
	return I
A:
	base.MemoryCopy(m, I, h, e)
	goto B
}
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, v, K, L, N, O, P, k, Q, R, S, T, f, l, i, w int32
	var U, V, W, X, Y, Z, aa, x, ab, ac, b, ad, ae, af, n, y int32
	var ag, z, A, B, C, r, D, o, d, ah, ai, E, g, aj, s, F int32
	var G, p, t, u, ak, H, al, am, I, c, an, J, ao, ap, aq, ar int32
	var as, at, au, q, av, aw, ax int32
	var h, ay, az, aA, aB int64
	j = l2
	v = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	f = l0
	l = l1
	i = l3
	w = v
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	x = v
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	r = l
	D = j
	o = i
	d = w
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	t = r
	u = o
j:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(x == H) != 0 {
		goto k
	}
	I = u
l:
	c = I
b:
	an = m.G1
	if an == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = Q
	l = R
	i = S
	w = T
	goto d
o:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = e
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto f
g:
	ac = m.G0
	b = ac - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(j)
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = h
	ae = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(af)
	if i != 0 {
		goto p
	}
	n = 3
q:
	y = b + 25
	if l != 0 {
		goto r
	}
	z = n
s:
	if j != 0 {
		goto t
	}
u:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f+456))) = A
	B = f + 152
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	r = base.B2i32(C == A)
	D = B
	o = C
	d = b
	goto h
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(i)
	n = 4
	goto q
r:
	ag = 35
	*(*uint8)(unsafe.Add(a, uint32(n+y))) = uint8(ag)
	z = n + 1
	goto s
t:
	*(*uint8)(unsafe.Add(a, uint32(z+y))) = uint8(j)
	goto u
i:
	if r == 0 {
		goto v
	}
	E = f + 16
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = *(*int32)(unsafe.Add(a, uint32(g+8)))
	F = aj - s
	G = g + s
	p = (-12 - G) & 3
	if uint32(F) < uint32(p) {
		goto a
	}
	if uint32(F-p) < 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = p + s + 36
	c = p + (G + 12)
	goto b
v:
	ai = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	c = o
	goto b
a:
	t = E
	u = g
	goto j
k:
	m.StepsLeft = e - 1
	al = Fn7533(m, t, 36, 4)
	a = m.M
	e = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto o
	}
	I = al
	goto l
m:
	J = f + 112
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	m.G0 = d + 48
	goto n
}
func Fn7805(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq int32
	var b, h, i, I, J, K, L, N, O, ar, as, at, au, av, aw, ax int32
	var j, ay, az, P, Q, C, f, q, aA, aB, aC, aD, R, aE, aF, aG int32
	var D, k, r, s, aH, S, T, aI, aJ, aK, aL, aM, U, aN, aO, t int32
	var u, aP, aQ, aR, aS, aT, aU, aV, V, aW, aX, W, X, aY, Y, aZ int32
	var a0, a1, Z, a2, aa, a3, a4, a5, a6, a7, a8, ab, a9, ba, bb, bc int32
	var bd, l, n, o, p, be, ac, bf, bg, bh, bi, bj, bk, E, F, G int32
	var H, bl, bm, bn, v, w, x, y, z, A, B, bo, bp, bq, br, bs int32
	var bt, e, bu, bv, bw int32
	var bx int64
	g = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	b = l0
	h = l1
	i = l2
	I = g
	J = g
	K = g
	L = g
	N = g
	O = g
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	j = g
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	C = J
	f = K
	q = L
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	D = I
	k = C
	r = N
	s = O
l:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(j == S) != 0 {
		goto m
	}
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	l = k
	n = q
	o = r
	p = s
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = h
	F = i
	G = l
	H = n
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
b:
	bn = m.G1
	if bn == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b = ai
	h = aj
	i = ak
	I = aq
	J = al
	K = am
	L = an
	N = ao
	O = ap
	goto f
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = B
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
	m.StepsLeft = c
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto h
i:
	az = m.G0
	P = az - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(b+196)))
	C = base.B2i32(Q != 11)
	f = P
	q = Q
	goto j
k:
	if C != 0 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+328))))
	if aB&64 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+320)))
	R = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)))
	if R == 6 {
		goto b
	}
	if R == 33 {
		goto b
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+200)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+204)))
	D = aG
	k = aF
	r = aE
	s = f + 8
	goto l
m:
	T = 0
	aI = m.G1
	if aI == 2 {
		goto z
	}
	t = s
	u = q
A:
	aP = m.G1
	if aP == 2 {
		goto B
	}
	V = T
C:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto D
	}
	W = base.B2i32(4294967125 < uint32(u-171))
E:
	if W != 0 {
		goto F
	}
	X = 1
G:
	if X != 0 {
		goto H
	}
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
d:
	bc = m.G1
	if bc == 1 {
		v = h
		w = i
		x = k
		y = q
		z = r
		A = s
		B = 0
		goto a
	}
	goto n
z:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = aN
	u = aO
	goto A
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = u
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto d
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = aV
	goto C
D:
	W = T
	goto E
F:
	X = aW
	goto G
H:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(V == Y) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	goto I
L:
	m.StepsLeft = c - 1
	Fn8100(m, 16946753, 16886188, 723, 16844620)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto K
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Z = u << 1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[87]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[88]))))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a2 - aa
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 18030448
	goto d
o:
	bx = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bx
	l = D - k
	n = b + 4
	o = k - r
	p = b + 276
	goto p
q:
	m.StepsLeft = c - 1
	Fn7582(m, n, p, o, l, 91, f)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bf = m.G1
	if bf == ac {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = p
		B = ac
		goto a
	}
	goto r
s:
	m.StepsLeft = c - 1
	Fn7722(m, b)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = p
		B = 2
		goto a
	}
	goto t
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj*12)+uint32(_consts[89])))
	E = h & 4
	F = (i + 1) & 65535
	G = f + 8
	H = bk
	goto v
w:
	m.StepsLeft = c - 1
	Fn7757(m, G, b, H, E, 97, F)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = E
		w = F
		x = G
		y = H
		z = o
		A = p
		B = 3
		goto a
	}
	goto b
x:
	m.G0 = f + 16
	goto y
}
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, I, b, j, r, J, K, L, k, N, s, O, P, Q, R, l int32
	var S, T, U, V, W, X, Y, t, Z, aa, ab, ac, ad, ae, af, u int32
	var ag, v, d, n, ah, ai, w, aj, ak, al, x, y, am, an, ao, ap int32
	var aq, ar, as, z, at, au, av, aw, ax, ay, az, A, aA, aB, g, o int32
	var aC, B, aD, aE, aF, aG, aH, aI, aJ, aK, C, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, D, a0, a1, a2, a3, a4 int32
	var h, E, p, e, F, G, a5, a6, a7, a8, H, a9, ba, i, q, bb int32
	var bc, bd, be, bf, bg int32
	_ = aD
	f = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = f
	r = f
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	L = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	k = L
i:
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	if N == 0 {
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = s
	m.G1 = s
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(R) < uint32(P) {
		goto j
	}
	l = 0
	S = m.G1
	if S == 2 {
		goto k
	}
	t = l
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	u = l
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	d = t
	n = l
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	w = n
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
t:
	al = m.G1
	x = 0
	if base.B2i32(al == x)|base.B2i32(u == x) != 0 {
		goto u
	}
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
d:
	aU = m.G1
	if aU == 0 {
		h = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = b + 16
	m.StepsLeft = c
	return k
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, J, K)
	a = m.M
	c = m.StepsLeft
	k = r
	goto i
c:
	goto z
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	j = bg
	r = k
	goto g
A:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if bf == 0 {
		goto c
	}
	goto e
b:
	m.G1 = 2
	m.G2 = q
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if uint32(be) < uint32(bc) {
		goto B
	}
	goto e
a:
	if h != 0 {
		q = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[92]))
	if E != 0 {
		q = E
		goto b
	}
	p = b + 15
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if e == 0 {
		goto C
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))))
	if a8 == G {
		goto D
	}
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = uint8(a9)
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ba)
	i = e + 12
f:
	if i == 0 {
		goto A
	}
	q = i
	goto b
k:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	t = Y
	goto l
E:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + D
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = d
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + D
	h = 0
	goto a
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = af
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	d = v
	n = base.B2i32(v == 0)
	goto p
q:
	if n != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	w = ai - 1
	goto r
s:
	switch w {
	case 0:
		goto x
	default:
	case 2:
		goto F
	}
	goto t
F:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	h = d
	goto a
u:
	y = 0
	am = m.G1
	if am == 2 {
		goto G
	}
	z = y
H:
	at = m.G1
	if at == 2 {
		goto I
	}
	A = y
J:
	aA = m.G1
	if aA == 0 {
		goto K
	}
	o = z
L:
	aC = m.G1
	B = 0
	if base.B2i32(aC == B)|base.B2i32(A == B) != 0 {
		goto M
	}
N:
	aF = m.G1
	if aF == 0 {
		goto O
	}
P:
	aQ = m.G1
	if aQ == 1 {
		goto E
	}
	goto v
G:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto H
Q:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + C
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + C
	goto P
I:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	A = az
	goto J
K:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16873179
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16886370
	*(*int32)(unsafe.Add(a, uint32(g))) = 16946646
	o = g
	goto L
M:
	m.StepsLeft = c - 1
	aD = Fn8169(m, 18622928, 16974679, o)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))) = aT
	goto d
C:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(F)
	i = F
	goto f
D:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	i = 0
	goto f
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8077(m *base.Module, l0 int32) int32 {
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
	b7 = Fn8078(m, x, y, 18818296, 18818300, aw)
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
	cb = *(*int32)(unsafe.Add(a, _consts[98]))
	U = cb
	V = j + 8
	k = -1
	goto y
z:
	m.StepsLeft = b - 1
	cd = Fn8076(m, r, U, V, 0)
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
	c = *(*int32)(unsafe.Add(a, _consts[98]))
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
	e = Fn8209(m, a0+a3+1)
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
	cy = 18622916
	cz = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = e
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if cA != 0 {
		goto V
	}
W:
	cB = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(cB)
	bG = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, _consts[41])) = 54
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
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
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
	Fn8210(m, cz)
	a = m.M
	b = m.StepsLeft
	goto W
D:
	m.G0 = j + 160
	m.StepsLeft = b
	return v
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, b, I int32
	var g, ac, ad, ae, J, a2, a3, a4, a5, a6, a7, a8, K, a9, ba, h int32
	var af, bb, ag, bc, v, w, n, L, bd, ah, ai, x, be, bf, bg, bh int32
	var bi, o, bj, bk, bl, bm, bn, N, O, p, aj, ak, bo, bp, bq, br int32
	var bs, bt, bu, al, bv, bw, am, i, an, P, bx, y, by, ao, bz, bA int32
	var Q, bB, bC, ap, R, bD, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aq, bN, z, bO, ar, S, as, bP, at, d, j, A, T, bQ, au, bR int32
	var bS, r, bT, av, U, bU, aw, ax, ay, az, bV, bW, B, C, D, E int32
	var bX, F, bY, bZ, b0, b1, b2, s, b3, b4, b5, b6, b7, V, W, t int32
	var aA, aB, b8, b9, ca, cb, cc, cd, ce, aC, cf, cg, aD, k, aE, X int32
	var ch, G, ci, aF, cj, ck, Y, cl, cm, aG, Z, cn, co, cp, cq, cr int32
	var cs, ct, u, cu, cv, cw, aH, aI, cx, H, cy, aJ, cz, aa, cA, aK int32
	var ab, cB, aL, aM, aN, aO, aP, cC, cD, cE, cF, cG, cH, f, cI, cJ int32
	var cK int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	b = l0
	I = l1
	g = l2
	ac = l
	ad = l
	ae = l
	J = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	K = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = I
	w = ac
	n = ad
	L = ae
l:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(K == ah) != 0 {
		goto m
	}
	z = v
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	S = w
	as = J
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	at = S
r:
	d = z
	j = at
	A = L
	T = as
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	B = d
	C = j
	D = A
	E = T
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(K == 1) != 0 {
		goto v
	}
	H = B
w:
	cy = m.G1
	if base.B2i32(cy == 0)&base.B2i32(H != E) != 0 {
		d = H
		j = C
		A = D
		T = E
		goto s
	}
	aJ = H
x:
	cz = m.G1
	if cz != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	cA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + aa
	aK = g
z:
	ab = aK
a:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aV
	I = a1
	g = aW
	ac = aX
	ad = aY
	ae = aZ
	J = a0
	goto h
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aO
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = c
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	K = a8
	goto j
k:
	ba = m.G0
	h = ba - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = bb - af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = bc
	w = ag
	n = h
	L = 2
	goto l
m:
	ai = 2
	x = 0
	be = m.G1
	if be == ai {
		goto B
	}
	N = v
	O = n
	p = ai
	aj = x
	ak = x
C:
	bo = m.G1
	if bo == 2 {
		goto D
	}
	al = x
E:
	bv = m.G1
	if bv == 0 {
		goto F
	}
	i = aj
	an = x
	P = ak
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	y = P
I:
	by = m.G1
	ao = 0
	if base.B2i32(by == ao)|base.B2i32(al == ao) != 0 {
		goto J
	}
	Q = p
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	ap = y
M:
	R = ap
c:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		aL = v
		aM = w
		aN = L
		aO = J
		aP = 0
		goto b
	}
	z = aq
	goto n
B:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = bj
	O = bk
	p = bl
	aj = bn
	ak = bm
	goto C
O:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	aq = 0
	goto d
D:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	al = bu
	goto E
F:
	bw = m.G0
	am = bw - 16
	m.G0 = am
	i = am
	an = base.B2i32(0 <= p)
	P = -1
	goto G
H:
	if an != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
		y = i + 12
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	R = P
	goto c
J:
	m.StepsLeft = c - 1
	bz = Fn8064(m, N, O, p, y)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto O
	}
	Q = bz
	goto K
L:
	if Q == 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
		ap = bC
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = Q
	R = -1
	goto c
N:
	m.G0 = i + 16
	aq = R
	goto d
o:
	ar = g + w
	S = base.B2i32(ar == z)
	as = ar
	goto p
q:
	if S != 0 {
		aJ = z
		goto x
	}
	at = n
	goto r
t:
	if d < 0 {
		goto P
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = base.B2i32(uint32(r) < uint32(d))
	if uint32(r) < uint32(d) {
		goto Q
	}
	av = 0
R:
	U = av + j
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(r) < uint32(d) {
		goto S
	}
	aw = 0
T:
	ax = d - aw
	*(*int32)(unsafe.Add(a, uint32(U))) = bU + ax
	if uint32(r) < uint32(d) {
		goto U
	}
	ay = 4
V:
	az = ay + j
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bV - ax
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = bW
	C = U
	D = A - bT
	E = T - d
	goto u
P:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR | 32
	if A == 2 {
		ab = au
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = g - bS
	goto a
Q:
	av = 8
	goto R
S:
	aw = r
	goto T
U:
	ay = 12
	goto V
v:
	F = 0
	bY = m.G1
	if bY == 2 {
		goto W
	}
	V = B
	W = C
	t = D
	aA = F
	aB = F
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	aC = F
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	k = aA
	aE = F
	X = aB
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	G = X
ad:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(aC == aF) != 0 {
		goto ae
	}
	Y = t
af:
	cl = m.G1
	if cl == 0 {
		goto ag
	}
	aG = G
ah:
	Z = aG
e:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	cx = m.G1
	if cx == aI {
		aL = B
		aM = C
		aN = D
		aO = E
		aP = aI
		goto b
	}
	H = aH
	goto w
W:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	V = b3
	W = b4
	t = b5
	aA = b7
	aB = b6
	goto X
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aH = 0
	goto f
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = ce
	goto Z
aa:
	cg = m.G0
	aD = cg - 16
	m.G0 = aD
	k = aD
	aE = base.B2i32(0 <= t)
	X = -1
	goto ab
ac:
	if aE != 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
		G = k + 12
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	Z = X
	goto e
ae:
	m.StepsLeft = c - 1
	cj = Fn8064(m, V, W, t, G)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	Y = cj
	goto af
ag:
	if Y == 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(k)+12))
		aG = cm
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = Y
	Z = -1
	goto e
ai:
	m.G0 = k + 16
	aH = Z
	goto f
y:
	aK = aJ
	goto z
A:
	m.G0 = n + 16
	m.StepsLeft = c
	return ab
}
