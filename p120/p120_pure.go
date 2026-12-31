package p120

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p110"
	"math"
	"unsafe"
)

func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ax, ay, az, aA, aB, x, aC, aD, aE, aF, f, j, d, aa, aG int32
	var aH, aI, aJ, aK, aL, aM, i, aN, aO, ab, c, ac, aP, aQ, ad, aR int32
	var ae, y, aS, af, aT, aU, ag, z, g, aV, ah, A, q, aW, ai, aX int32
	var aY, aZ, O, a0, a1, B, C, P, a2, aj, a3, a4, D, r, k, a5 int32
	var ak, a6, a7, a8, a9, ba, bb, bc, Q, bd, be, bf, bg, bh, bi, bj int32
	var bk, al, bl, bm, am, bn, bo, bp, bq, br, bs, an, bt, bu, bv, bw int32
	var bx, ao, by, E, bz, bA, bB, R, bC, bD, F, G, bE, bF, bG, e int32
	var s, H, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, h, bR, I, S int32
	var bS, bT, bU, t, u, v, bV, T, U, J, bW, ap, bX, bY, bZ, b0 int32
	var b1, V, b2, b3, b4, w, W, aq, b5, b6, b7, b8, b9, ca, cb, X int32
	var cc, cd, K, ar, ce, as, at, cf, cg, ch, ci, Y, cj, au, ck, cl int32
	var av, aw, cm, cn, co, cp, cq, cr, Z, cs, ct, cu, cv, cw, l, n int32
	var o, p, cx, cy, cz, cA, cB, cC, L, cD, cE, cF int32
	N = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	f = l0
	j = l1
	d = l2
	aa = N
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	i = N
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	c = aa
	ac = N
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = j
o:
	aS = m.G1
	af = 0
	if base.B2i32(aS == af)|base.B2i32(i == af) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	z = y
	g = d
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	A = f
	q = z
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	B = A
	C = q
	P = g
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	D = B
	r = C
	k = P
d:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	E = D
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	R = E
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	F = R
	G = r
F:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	e = F
	s = G
	H = k
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	I = e
	S = H
L:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	t = I
	u = s
	v = S
c:
	bV = m.G1
	if bV == 0 {
		goto P
	}
	T = t
	U = u
	J = v
e:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
R:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	m.StepsLeft = b
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f = aC
	j = aD
	d = aE
	aa = aF
	goto i
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = p
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	m.StepsLeft = b
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	i = aM
	goto k
l:
	aO = m.G0
	ab = aO - 48
	m.G0 = ab
	c = ab
	ac = base.B2i32(d&-3 == 0)
	goto m
n:
	if ac != 0 {
		t = f
		u = j
		v = d
		goto c
	}
	if d&3 != 0 {
		T = f
		U = j
		J = d
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&31 != 8 {
		T = f
		U = j
		J = d
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad&32768 == 0 {
		goto T
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ae = aR
U:
	if ae == 0 {
		t = f
		u = j
		v = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	y = c + 36
	goto o
T:
	ae = int32(uint32(ad)>>16) & 15
	goto U
p:
	m.StepsLeft = b - 1
	Fn5976(m, d, 197, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = f
		n = y
		o = d
		p = 0
		goto a
	}
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	z = base.B2i32(ag == 0)
	g = ag
	goto s
t:
	if z != 0 {
		e = f
		s = z
		H = g
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	A = ah
	q = ah & 8192
	goto u
v:
	if q == 0 {
		goto V
	}
	aZ = base.B2i32(A&4161536 != 32768)
	if A&4161536 != 32768 {
		D = aZ
		r = q
		k = g
		goto d
	}
	O = g + 12
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = a1
	C = c + 16
	P = O
	goto w
V:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = base.B2i32(ai != 1)
	if ai != 1 {
		D = aX
		r = q
		k = g
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = aY
	goto W
x:
	m.StepsLeft = b - 1
	Fn5068(m, B, 25387873, C)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a3 = m.G1
	if a3 == aj {
		l = B
		n = C
		o = P
		p = aj
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ak = 0
	a6 = m.G1
	if a6 == 2 {
		goto X
	}
	Q = ak
Y:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto Z
	}
	al = ak
aa:
	if base.B2i32(bd == 0)|base.B2i32(al == 0) != 0 {
		goto ab
	}
	am = Q
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = m.G1
	if by == 1 {
		l = D
		n = r
		o = k
		p = 2
		goto a
	}
	E = ao
	goto B
X:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Q = bc
	goto Y
ae:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + an
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Q
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + an
	ao = 0
	goto f
Z:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = bk
	goto aa
ab:
	m.StepsLeft = b - 1
	bl = Fn9541(m, 25384745, 2)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto ae
	}
	am = bl
	goto ac
ad:
	ao = am
	goto f
C:
	m.StepsLeft = b - 1
	bA = Fn4046(m, k, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		l = E
		n = r
		o = k
		p = 3
		goto a
	}
	R = bA
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	F = bD
	G = c + 32
	goto F
G:
	m.StepsLeft = b - 1
	Fn5068(m, F, 25387173, G)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		l = F
		n = G
		o = k
		p = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if bI != 1 {
		t = e
		u = s
		v = H
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ != 0 {
		h = 25182150
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bK != 0 {
		h = 25281084
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL != 0 {
		h = 25264313
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bM != 0 {
		h = 25239127
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bN != 0 {
		h = 25239118
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	if bO != 0 {
		h = 25168669
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	if bP != 0 {
		h = 25275069
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	if bQ != 1 {
		t = e
		u = s
		v = H
		goto c
	}
	h = 25236853
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	I = bR
	S = h
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, I, 25337862, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = I
		n = s
		o = S
		p = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = c + 48
	m.StepsLeft = b
	return
Q:
	ap = 0
	bX = m.G1
	if bX == 2 {
		goto af
	}
	w = J
	W = 8
	aq = ap
ag:
	b5 = m.G1
	if b5 == 2 {
		goto ah
	}
	X = ap
ai:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto aj
	}
	K = base.B2i32(w != 10)
ak:
	if K != 0 {
		goto al
	}
	ar = 1
am:
	if ar != 0 {
		goto an
	}
ao:
	ch = m.G1
	if ch == 0 {
		goto ap
	}
	Y = K
aq:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(X == 1) != 0 {
		goto ar
	}
as:
	cl = m.G1
	if cl == 0 {
		goto at
	}
au:
	cv = m.G1
	if cv == 1 {
		l = T
		n = U
		o = J
		p = 6
		goto a
	}
	goto R
af:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	w = b2
	W = b3
	aq = b4
	goto ag
g:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aw
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = av
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	goto au
ah:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	X = cb
	goto ai
aj:
	K = aq
	goto ak
al:
	ar = cc
	goto am
an:
	ce = m.G1
	as = 0
	if base.B2i32(ce == as)|base.B2i32(X == as) != 0 {
		goto av
	}
aw:
	cg = m.G1
	if cg == 0 {
		goto ax
	}
	goto ao
av:
	at = 0
	m.StepsLeft = b - 1
	Fn5098(m, 25280938, at)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		av = K
		aw = at
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	ci = Fn5112(m, w)
	a = m.M
	b = m.StepsLeft
	Y = ci
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5111(m, w, Y, W)
	a = m.M
	b = m.StepsLeft
	au = 1
	ck = m.G1
	if ck == au {
		av = Y
		aw = au
		goto g
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn338(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	y = bp
	goto af
ag:
	m.StepsLeft = b - 1
	br = Fn5634(m, y, 8, 40)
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
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	A = base.B2i32(bH&4 == 0)
	goto u
v:
	if A != 0 {
		p = A
		q = l
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = b1
	goto at
au:
	m.StepsLeft = b - 1
	b3 = Fn5634(m, B, 8, 40)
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
	*(*int32)(unsafe.Add(a, _consts[4])) = R
	as = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = as
	*(*int32)(unsafe.Add(a, _consts[6])) = as
	goto an
B:
	au = *(*int32)(unsafe.Add(a, _consts[7]))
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
	T = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn5976(m, n, 254, D)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = aw
	ax = aw
	goto I
J:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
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
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ay) <= uint32(az) {
		p = U
		q = o
		goto c
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.B2i32(cr&-3 != aA)
	F = c + 4
	G = o
	goto K
aA:
	ay = int32(uint32(U)>>16) & 15
	goto aB
L:
	m.StepsLeft = b - 1
	Fn5976(m, G, 254, F)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = cv
	goto O
P:
	m.StepsLeft = b - 1
	Fn5976(m, x, 255, d)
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
	cU = Fn7634(m, e)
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
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = da
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, Z, 25291634, 0)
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
func Fn504(m *base.Module, l0 int32) int32 {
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
	d5 = Fn509(m, d)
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
	Fn507(m, Z, bt, h+12, h+8, h+aL)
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
	d6 = Fn506(m, b)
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
	d8 = Fn509(m, e)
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
	Fn507(m, af, bC, i+12, i+8, i+bl)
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
	dE = *(*int32)(unsafe.Add(a, _consts[10]))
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
	dG = Fn10868(m, f, R, bo, g)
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
	dL = Fn511(m, b)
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
	Fn545(m, f, o, ao, T)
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
func Fn576(m *base.Module, l0 int32, l1 int32) int32 {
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
	ez = Fn9624(m, ay, az, ax)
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
	eD = *(*int32)(unsafe.Add(a, _consts[11]))
	bL = eD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5068(m, bL, 25300375, 0)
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
	fh = Fn9624(m, aD, aE, aC)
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
	fl = *(*int32)(unsafe.Add(a, _consts[11]))
	bV = fl
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5068(m, bV, 25300375, 0)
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
	fZ = Fn9624(m, aI, aJ, aH)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[11]))
	b5 = f3
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5068(m, b5, 25300375, 0)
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
	gj = *(*int32)(unsafe.Add(a, _consts[12]))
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
	gm = Fn9980(m, 25221074, 6)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = b6
	goto bx
M:
	m.StepsLeft = b - 1
	gr = Fn9988(m, b7)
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
	gO = Fn9602(m, aQ)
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
	Fn9607(m, aR)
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
	gZ = Fn4240(m, aT, aS, aU, 0, T, 7)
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
	Fn4247(m, aV)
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
	hj = Fn6022(m, ad, ag, a2)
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
	hm = *(*int32)(unsafe.Add(a, _consts[13]))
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
	hp = Fn9980(m, 25242763, 5)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = cb
	goto b5
Z:
	m.StepsLeft = b - 1
	ht = Fn9988(m, cc)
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
	hQ = Fn9602(m, a8)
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
	Fn9607(m, a9)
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
	h1 = Fn4240(m, bb, ba, bc, 0, W, 7)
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
	Fn4247(m, bd)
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
	im = Fn6022(m, ad, al, Y)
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
	iq = *(*int32)(unsafe.Add(a, _consts[14]))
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
	it = Fn9980(m, 25170117, 5)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = ch
	goto cD
an:
	m.StepsLeft = b - 1
	ix = Fn9988(m, ci)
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
	iU = Fn9602(m, bp)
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
	Fn9607(m, bq)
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
	i5 = Fn4240(m, bs, br, bt, 0, aa, 7)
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
	Fn4247(m, bu)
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
	jp = Fn6022(m, ad, bk, cm)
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
func Fn640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b2, b3, b4, b5, b6, u, b7, b8, b9, ca, cb, cc, d, an, aW int32
	var aX, o, p, cd, ce, cf, cg, ch, ci, cj, f, ck, aY, N, O, c int32
	var q, cl, aZ, ao, cm, cn, co, cp, cq, a0, cr, cs, P, a1, ct, cu int32
	var cv, cw, cx, cy, cz, a2, cA, a3, r, a4, cB, cC, cD, a5, cE, cF int32
	var ap, cG, a6, cH, cI, cJ, cK, cL, cM, cN, a7, cO, cP, cQ, a8, cR int32
	var a9, cS, cT, Q, cU, aq, cV, cW, cX, cY, cZ, ar, c0, c1, c2, v int32
	var R, as, c3, c4, c5, c6, c7, c8, c9, S, da, ba, db, dc, T, dd int32
	var de, df, bb, bc, U, bd, be, dg, dh, bf, di, bg, at, dj, dk, au int32
	var dl, bh, dm, dn, bi, do, av, aw, ax, dp, dq, dr, ds, dt, du, ay int32
	var dv, dw, dx, bj, bk, dy, az, dz, w, dA, dB, bl, bm, aA, s, t int32
	var dC, B, bn, aB, aC, aD, dD, dE, dF, aE, V, dG, bo, dH, bp, aF int32
	var g, W, dI, aG, dJ, dK, dL, dM, dN, C, dO, dP, dQ, dR, D, e int32
	var bq, br, dS, dT, dU, dV, dW, dX, dY, X, dZ, d0, bs, d1, Y, x int32
	var d2, bt, bu, d3, d4, Z, d5, d6, E, d7, d8, bv, d9, aa, ea, bw int32
	var bx, by, eb, ec, bz, bA, ed, aH, ee, ef, aI, aJ, aK, eg, eh, ei int32
	var ej, ek, el, F, em, en, eo, ep, eq, bB, ab, G, er, bC, bD, ac int32
	var aL, es, ad, et, eu, ev, H, ae, ew, af, ex, ey, ez, bE, aM, aN int32
	var bF, eA, eB, bG, aO, bH, bI, bJ, ag, ah, ai, eC, eD, eE, eF, eG int32
	var eH, bK, eI, eJ, aj, ak, eK, eL, eM, eN, eO, eP, eQ, bL, eR, eS int32
	var eT, bM, eU, eV, eW, eX, eY, eZ, e0, bN, e1, e2, e3, e4, e5, aP int32
	var bO, aQ, aR, aS, al, e6, y, I, J, K, L, e7, e8, e9, bP, bQ int32
	var bR, bS, bT, fa, bU, fb, fc, fd, fe, ff, fg, fh, bV, fi, fj, fk int32
	var fl, fm, fn, fo, bW, fp, fq, aT, fr, bX, bY, fs, ft, fu, fv, fw int32
	var fx, fy, bZ, fz, fA, fB, fC, fD, fE, fF, h, i, j, k, l, n int32
	var fG, fH, fI, fJ, fK, fL, z, fM, fN, fO int32
	var fP, aU, fQ, fR, am, fS, aV, b0, fT, fU, b1 int64
	A = 0
	b2 = m.G1
	if b2 == 2 {
		goto l
	}
	d = l0
	an = l1
	aW = A
	aX = A
	o = A
	p = A
m:
	cd = m.G1
	if cd == 2 {
		goto n
	}
	f = A
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	O = an
	c = aW
	q = aX
q:
	cl = m.G1
	aZ = 0
	if base.B2i32(cl == aZ)|base.B2i32(f == aZ) != 0 {
		goto r
	}
	a9 = O
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	Q = a9
u:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	az = Q
w:
	dz = m.G1
	if dz == 0 {
		goto x
	}
	w = az
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	aA = w
	s = q
	t = o
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	aC = aA
	aD = p
C:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	aE = aC
	V = aD
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	g = d
	W = aE
I:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	ab = W
	G = V
M:
	er = m.G1
	if ab != 0 {
		goto N
	}
	bC = 1
O:
	if bC == 0 {
		aQ = ab
		aR = s
		aS = t
		al = G
		goto g
	}
	bD = ab
	ac = s
	aL = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto Q
	}
	ad = bD
R:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	ag = ad
	ah = ac
	ai = aL
V:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	bO = ag
Z:
	aQ = bO
	aR = ah
	aS = ai
	al = G
g:
	e6 = m.G1
	if e6 == 0 {
		goto aa
	}
	y = g
	I = aQ
	J = aR
	K = aS
	L = al
c:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
ac:
	e9 = m.G1
	if e9 == 0 {
		goto ad
	}
	bP = y
	bQ = I
	bR = J
	bS = K
	bT = L
ae:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
ag:
	fF = m.G1
	if fF == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = b7
	an = cc
	aW = b8
	aX = b9
	o = ca
	p = cb
	goto m
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = n
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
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
	f = cj
	goto o
p:
	aY = m.G0
	N = aY - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = an
	O = N + 28
	c = N
	q = aY
	goto q
r:
	ao = 0
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	P = O
	a1 = ao
aj:
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	a2 = ao
al:
	cA = m.G1
	if cA == 0 {
		goto am
	}
	r = a1
	a4 = ao
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
ap:
	cD = m.G1
	a5 = 0
	if base.B2i32(cD == a5)|base.B2i32(a2 == a5) != 0 {
		goto aq
	}
	ap = r
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
at:
	a6 = ap
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		h = d
		i = O
		j = q
		k = o
		l = p
		n = 0
		goto a
	}
	a9 = a8
	goto s
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	P = cr
	a1 = cs
	goto aj
aw:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = P
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = r
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	a8 = 0
	goto h
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a2 = cz
	goto al
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	r = a3
	a4 = base.B2i32(a3 == 0)
	goto an
ao:
	if a4 != 0 {
		goto i
	}
	if r&3 != 0 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if cC&31 == 5 {
		a6 = r
		goto au
	}
i:
	goto ap
aq:
	m.StepsLeft = b - 1
	cE = Fn7654(m, r, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aw
	}
	ap = cE
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	goto at
av:
	a8 = a6
	goto h
t:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = cT
	goto u
v:
	aq = 0
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	v = Q
	R = aq
	as = aq
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	S = aq
aA:
	da = m.G1
	ba = 0
	if base.B2i32(da == ba)|base.B2i32(S == ba) != 0 {
		goto aB
	}
	T = as
aC:
	dd = m.G1
	de = m.G1
	if de != 0 {
		goto aD
	}
	df = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = 127
	bc = int32(uint32(df)>>22) & bb
	U = bc
	bd = base.B2i32(bc != bb)
aE:
	if bd != 0 {
		goto aF
	}
	be = 1
aG:
	if be != 0 {
		goto aH
	}
	at = U
aI:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	au = at
aK:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(S == 2) != 0 {
		goto aL
	}
	bi = v
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = 1
	dy = m.G1
	if dy == bk {
		h = d
		i = Q
		j = q
		k = o
		l = p
		n = bk
		goto a
	}
	az = bj
	goto w
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	v = c0
	R = c2
	as = c1
	goto ay
d:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ax
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	bj = 0
	goto j
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	S = c9
	goto aA
aB:
	m.StepsLeft = b - 1
	db = Fn4651(m)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		av = R
		aw = as
		ax = 0
		goto d
	}
	T = db
	goto aC
aD:
	U = R
	bd = R
	goto aE
aF:
	be = dd
	goto aG
aH:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(S == 1) != 0 {
		goto aO
	}
	bg = U
aP:
	at = bg
	goto aI
aO:
	m.StepsLeft = b - 1
	dh = Fn4593(m, v)
	a = m.M
	b = m.StepsLeft
	bf = 1
	di = m.G1
	if di == bf {
		av = U
		aw = T
		ax = bf
		goto d
	}
	bg = dh
	goto aP
aJ:
	m.StepsLeft = b - 1
	dk = Fn4600(m, at)
	a = m.M
	b = m.StepsLeft
	au = dk
	goto aK
aL:
	bh = 2
	m.StepsLeft = b - 1
	dm = Fn9543(m, v, au, T, 0, bh)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		av = au
		aw = T
		ax = bh
		goto d
	}
	bi = dm
	goto aM
aN:
	bj = bi
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	w = base.B2i32(d == 0)
	goto y
z:
	if w != 0 {
		y = d
		I = w
		J = q
		K = o
		L = p
		goto c
	}
	if d&3 != 0 {
		y = d
		I = w
		J = q
		K = o
		L = p
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if dB&31 != 12 {
		y = d
		I = w
		J = q
		K = o
		L = p
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = bl & -2
	aA = bm
	s = bm
	t = bl
	goto A
B:
	B = aA
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = base.B2i32(B == 25614836)
	if B == 25614836 {
		aE = B
		V = bn
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if aB != 0 {
		B = aB
		goto aQ
	}
	aC = aB
	aD = bn
	goto C
D:
	m.StepsLeft = b - 1
	Fn5108(m, s, 25614836)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		h = d
		i = aC
		j = s
		k = t
		l = aD
		n = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bo = d + 20
	if t&1 != 0 {
		goto aR
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dH
aS:
	aF = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if aF == 0 {
		bP = aF
		bQ = aE
		bR = s
		bS = t
		bT = V
		goto ae
	}
	g = aF
	W = c + 8
	goto I
aR:
	bp = bo
	goto aS
J:
	aG = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	D = W
	e = g
	bq = aG
	br = aG
	aU = 0
aU:
	dS = m.G1
	if dS == 2 {
		goto aV
	}
	X = aG
aW:
	dZ = m.G1
	if dZ == 0 {
		goto aX
	}
	Y = bq
	x = br
aY:
	d2 = m.G1
	bt = 0
	if base.B2i32(d2 == bt)|base.B2i32(X == bt) != 0 {
		goto aZ
	}
	am = aU
a0:
	d4 = m.G1
	if d4 != 0 {
		goto a1
	}
	Z = base.B2i32(am < 0)
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	E = Z
a4:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(X == 1) != 0 {
		goto a5
	}
	aa = x
a6:
	ea = m.G1
	bw = 0
	if base.B2i32(ea == bw)&base.B2i32(bw <= aa) != 0 {
		bz = E
		bA = aa
		goto a7
	}
	bx = E
	by = aa
a8:
	eb = m.G1
	if eb == 0 {
		goto a9
	}
	bz = bx
	bA = by
a7:
	ed = m.G1
	if ed == 0 {
		goto ba
	}
bb:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(X == 2) != 0 {
		goto bc
	}
b:
	ep = m.G1
	if ep == 1 {
		h = g
		i = W
		j = s
		k = t
		l = V
		n = 3
		goto a
	}
	goto K
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	dP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fP = *(*int64)(unsafe.Add(a, uint32(C)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = dO
	e = dR
	bq = dP
	br = dQ
	aU = fP
	goto aU
e:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aK
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = aV
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	goto b
aV:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	X = dY
	goto aW
aX:
	if e != 0 {
		bs = e + 44
		base.MemoryFill(m, bs, int32(0), int32(1024))
		d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Y = d1
		x = bs
		goto aY
	}
	m.StepsLeft = b - 1
	d0 = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d0))) = 28
	fQ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(D))) = fQ
	goto b
aZ:
	bu = 0
	m.StepsLeft = b - 1
	fR = Fn12470(m, Y, 0, bu)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		aI = Y
		aJ = x
		aV = aU
		aK = bu
		goto e
	}
	am = fR
	goto a0
a1:
	Z = Y
	goto a2
a3:
	if Z != 0 {
		bx = Z
		by = x
		goto a8
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = d6
	goto a4
a5:
	m.StepsLeft = b - 1
	d8 = Fn12473(m, E, x, 1024)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d9 = m.G1
	if d9 == bv {
		aI = E
		aJ = x
		aV = am
		aK = bv
		goto e
	}
	aa = d8
	goto a6
a9:
	fS = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(D))) = fS
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec | 2
	goto b
ba:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn260(m, D, e)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aI = bz
		aJ = bA
		aV = am
		aK = 2
		goto e
	}
	goto b
L:
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b0
	bB = 0
	ab = base.B2i32(base.I32_wrap_i64(b0) == bB)
	G = bB
	goto M
N:
	bC = er
	goto O
Q:
	fT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = fT
	ad = c + 8
	goto R
S:
	m.StepsLeft = b - 1
	Fn255(m, ad, g, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		h = g
		i = ad
		j = ac
		k = aL
		l = G
		n = 4
		goto a
	}
	goto T
U:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if H != ew {
		bJ = ac
		goto k
	}
	af = ae + 16
	ex = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if ey&32 != 0 {
		goto bd
	}
	bE = af
be:
	if H != 0 {
		goto bf
	}
bg:
	bI = 0
bh:
	if bI != 0 {
		bJ = af
		goto k
	}
	aQ = ae
	aR = af
	aS = H
	al = 6
	goto g
k:
	ag = c + 8
	ah = bJ
	ai = H
	goto V
bd:
	ez = *(*int32)(unsafe.Add(a, uint32(af)))
	bE = ez
	goto be
bf:
	aM = ex
	aN = bE
	bF = H
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bG = eA - eB
	if bG != 0 {
		bI = bG
		goto bh
	}
	aO = 1
	bH = bF - aO
	if bH != 0 {
		aM = aM + aO
		aN = aN + aO
		bF = bH
		goto bi
	}
	goto bg
W:
	eD = m.G1
	if eD == 2 {
		goto bj
	}
	aj = ag
	ak = g
bk:
	eK = m.G1
	if eK == 2 {
		goto bl
	}
	bL = 0
bm:
	eR = m.G1
	if eR|ak == 0 {
		goto bn
	}
	eT = m.G1
	bM = 0
	if base.B2i32(eT == bM)|base.B2i32(bL == bM) != 0 {
		goto bo
	}
f:
	e4 = m.G1
	if e4 == 1 {
		h = g
		i = ag
		j = ah
		k = ai
		l = G
		n = 5
		goto a
	}
	goto X
bj:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 8
	eH = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bK)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aj = eI
	ak = eJ
	goto bk
bp:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ak
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 8
	goto f
bl:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bL = eQ
	goto bm
bn:
	m.StepsLeft = b - 1
	eS = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eS))) = 28
	fU = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(aj))) = fU
	goto f
bo:
	m.StepsLeft = b - 1
	Fn260(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bp
	}
	goto f
Y:
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b1
	aP = base.I32_wrap_i64(b1)
	if aP != 0 {
		bD = aP
		ac = ah
		aL = ai
		goto P
	}
	bO = aP
	goto Z
aa:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
ab:
	m.StepsLeft = b - 1
	Fn5109(m, y, 25238042)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = y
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
af:
	bU = 0
	fb = m.G1
	if fb == 2 {
		goto bq
	}
	bV = bU
br:
	fi = m.G1
	if fi == 2 {
		goto bs
	}
	bW = bU
bt:
	fp = m.G1
	if fp == 0 {
		goto bu
	}
	aT = bV
bv:
	fr = m.G1
	bX = 0
	if base.B2i32(fr == bX)|base.B2i32(bW == bX) != 0 {
		goto bw
	}
bx:
	ft = m.G1
	if ft == 0 {
		goto by
	}
bz:
	fE = m.G1
	if fE == 1 {
		h = bP
		i = bQ
		j = bR
		k = bS
		l = bT
		n = 7
		goto a
	}
	goto ag
bq:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bV = fh
	goto br
bA:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bY
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + bZ
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aT
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + bZ
	goto bz
bs:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bW = fo
	goto bt
bu:
	fq = *(*int32)(unsafe.Add(a, _consts[16]))
	aT = fq
	goto bv
bw:
	bY = 0
	m.StepsLeft = b - 1
	Fn5068(m, aT, 25270018, bY)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bA
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn708(m *base.Module, l0 int32) int32 {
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
	Fn649(m, g, y, ae, af)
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
	aS = Fn650(m, A)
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
	if C == 25614912 {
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
	Fn5108(m, h, 25614912)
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
	a7 = Fn740(m, c)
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
	Fn5109(m, G, 25242086)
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
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aK = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aK
	bO = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.G0 = ap + aJ
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ca = Fn5113(m, P, 27874448)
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
	cg = Fn10022(m, aR, Q, w+12)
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
	aV = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aV
	cv = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = au + aU
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cU = Fn5113(m, f, 27874448)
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
	cZ = Fn10025(m, k, z)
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
	c2 = Fn10017(m, 0)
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
	c7 = Fn10023(m, U, z, j)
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
	Fn5211(m, D, 25196519, 0)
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
	dF = Fn7465(m, ad, a7)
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
	d2 = Fn655(m, g, bm)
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
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a7 = Fn1773(m, b)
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
	bl = Fn1773(m, b)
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
func Fn888(m *base.Module) {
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
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	i = W
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn9980(m, 25238567, 5)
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
	ab = Fn4428(m, i, j)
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
	k = 25342057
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
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	q = au
	goto Z
aa:
	A = 0
	m.StepsLeft = b - 1
	aw = Fn9538(m, q, k, p, A)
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
	Fn10770(m, c, 25314698, h)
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
	Fn10770(m, c, 25326920, 3)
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
	Fn10770(m, c, 25326912, D)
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
	Fn10770(m, c, 25316583, 7)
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
	Fn10770(m, c, 25316575, 9)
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
	Fn10770(m, c, 25328187, 3)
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
	Fn10770(m, c, 25308012, 8193)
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
	Fn10770(m, c, 25316683, 32769)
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
	Fn10770(m, c, 25303736, E)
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
	Fn10770(m, c, 25327732, 65537)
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
	Fn10770(m, c, 25326065, 3)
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
	Fn10770(m, c, 25317468, 9)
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
	Fn10770(m, c, 25304205, 134217729)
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
	Fn10770(m, c, 25310785, 671088641)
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
	Fn10770(m, c, 25304196, 536870913)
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
	Fn10770(m, c, 25325496, 1006632961)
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
func Fn1124(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bm, bn, bo, bp, bq, t, br, bs, bt, bu, bv, c, u, an, v int32
	var ao, bw, bx, by, bz, bA, bB, bC, d, bD, bE, ap, n, k, bF, bG int32
	var aq, ar, F, X, o, bH, G, Y, Z, bI, as, bJ, bK, at, bL, au int32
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
	u = s
	an = s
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
	F = u
	X = n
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
	w = F
	x = at
w:
	bP = m.G1
	if x != 0 {
		goto x
	}
	aw = 1
y:
	if aw != 0 {
		goto z
	}
	H = x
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
	y = w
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
	U = B
	V = l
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
	bs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = br
	u = bv
	an = bs
	v = bt
	ao = bu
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
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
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
		U = u
		V = n
		W = v
		goto b
	}
	if c&3 != 0 {
		D = c
		U = u
		V = n
		W = v
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		D = c
		U = u
		V = n
		W = v
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = aq & -2
	F = aq
	X = ar
	o = ar
	goto o
p:
	G = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25647096 {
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
	Fn5108(m, o, 25647096)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = F
		h = Z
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
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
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
	aa = x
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
	bR = Fn9980(m, 25242472, 4)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = aa
	goto aj
B:
	bV = m.G1
	if bV == 2 {
		goto ak
	}
	I = w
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
		g = w
		h = H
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
	ca = Fn10745(m, I, ab, aA, ac, ac)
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
		g = y
		h = l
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
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	L = cF
	goto ax
ay:
	ad = 1
	m.StepsLeft = b - 1
	cH = Fn4206(m, L, ad, ad)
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
		g = z
		h = l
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
	dd = *(*int32)(unsafe.Add(a, _consts[22]))
	P = dd
	goto aJ
aK:
	af = 1
	m.StepsLeft = b - 1
	df = Fn4206(m, P, af, af)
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
		g = B
		h = l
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
	dL = *(*int32)(unsafe.Add(a, _consts[22]))
	R = dL
	goto aV
aW:
	ag = 1
	m.StepsLeft = b - 1
	dN = Fn4206(m, R, ag, ag)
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
		g = B
		h = l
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
	ej = Fn7644(m, T, aj, ak, bj)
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
	Fn5109(m, D, 25217287)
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
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aA = int32(*(*int16)(unsafe.Add(a, uint32(x<<(uint(Q)%32))+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = aA
	d = C
	D = P + -16
	goto h
i:
	m.StepsLeft = b - 1
	Fn7787(m, g, 25399164, D)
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
	S = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))))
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
	Fn7787(m, g, 25379284, E)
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
	L = int32(*(*int16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[25]))))
	if L < 162 {
		goto M
	}
	ac = 25237333
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	aK = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	F = d + 16
	n = L
	goto u
M:
	ac = 25236618
	goto N
v:
	m.StepsLeft = b - 1
	Fn7787(m, g, 25367415, F)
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
	Fn7787(m, g, 25295083, d)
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
	Fn7787(m, g, 25384523, 0)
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
	Fn1316(m, n, i, g)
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
	Fn7787(m, g, 25367383, 0)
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
	Fn7787(m, g, 25404476, 0)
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
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bs = Fn1369(m, s)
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
	C = 25238910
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
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	Z = bT
	goto V
W:
	m.StepsLeft = b - 1
	bV = Fn9507(m, Z, C, X, Y)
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
	ca = *(*int32)(unsafe.Add(a, _consts[27]))
	E = ca
	q = b9
	goto v
w:
	aJ = 1
	m.StepsLeft = b - 1
	cc = Fn10868(m, q, E, aJ, t)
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
	cA = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	cB = Fn4589(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = cB
	af = cA
	goto ah
ai:
	m.StepsLeft = b - 1
	cD = Fn9538(m, af, H, ac, ae)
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
	dc = Fn9699(m, L, an, K)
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
	di = Fn9527(m, w)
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
	dy = Fn7398(m, O, 101, 28, 4)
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
	dE = Fn7783(m, c, N)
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
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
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
	Fn1787(m, b)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 3 <= uint32(r) {
		goto i
	}
	E = r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = E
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
	af = Fn1774(m, ae, l1, l2)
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
	Fn1787(m, b)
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
func Fn1832(m *base.Module, l0 int32, l1 int32) int32 {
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
	if O == 27709624 {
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
	Fn5108(m, h, 27709624)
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
	bQ = Fn5787(m, ae)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, _consts[19]))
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
	aH = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aH
	U = aH
	goto ao
ap:
	m.StepsLeft = b - 1
	bU = Fn5633(m, U, T, 5, C)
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
	aL = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aL
	V = aL
	goto au
av:
	m.StepsLeft = b - 1
	bZ = Fn5633(m, V, T, 8197, 24)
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
	b3 = Fn5835(m, W, r, W, W)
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
	Fn9606(m, G, e)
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
	Fn5109(m, t, 25238270)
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
	cz = *(*int32)(unsafe.Add(a, _consts[29]))
	Y = cz
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, Y, 25169620, 0)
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
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cE
	goto R
S:
	m.StepsLeft = b - 1
	Fn5068(m, Z, 25254650, 0)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[30]))
	as = cJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5068(m, as, 25191701, 0)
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
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a8, a9, ba, bb, bc, e, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var c, h, d, aE, aF, al, am, an, ao, bm, bn, bo, bp, bq, br, bs int32
	var l, bt, aG, X, Y, bu, ap, bv, t, n, bw, o, u, bx, p, q int32
	var aH, by, v, i, r, w, bz, aI, aJ, bA, aK, aL, aq, aM, Z, aa int32
	var x, y, j, k, bB, z, aN, ar, as, at, bC, aO, bD, bE, aP, aQ int32
	var bF, aR, bG, au, aS, aT, aU, aV, s, A, ab, B, C, D, bH, bI int32
	var aW, bJ, ac, bK, bL, E, ad, ae, af, ag, ah, ai, aj, bM, aX, bN int32
	var bO, bP, bQ, bR, av, bS, bT, bU, ak, aw, ax, bV, bW, bX, bY, bZ int32
	var b0, b1, ay, b2, aY, b3, b4, az, b5, aZ, b6, b7, a0, a1, b8, b9 int32
	var ca, cb, cc, cd, aA, ce, cf, cg, ch, ci, F, G, H, I, J, K int32
	var L, N, cj, ck, cl, aB, a2, aC, a3, a4, a5, a6, a7, cm, cn, aD int32
	var co, cp, cq, O, P, Q, R, S, T, U, V, W, cr, cs, ct, cu int32
	var cv, cw, f, cx, cy, cz int32
	g = 0
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	c = l0
	h = l1
	d = l2
	aE = g
	aF = g
	al = g
	am = g
	an = g
	ao = g
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	l = g
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	X = aE
	Y = aF
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	aq = c
	aM = h
	Z = X
	aa = Y
	x = al
	y = am
	j = an
	k = ao
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	as = aq
	at = aM
n:
	bC = m.G1
	aO = 0
	if base.B2i32(bC == aO)|base.B2i32(l == aO) != 0 {
		goto o
	}
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	aP = as
	aQ = at
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	s = aP
	A = aQ
	ab = Z
	B = aa
	C = x
	D = y
t:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	ac = ab
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	E = s
	ad = A
	ae = ac
	af = B
	ag = C
	ah = D
	ai = j
	aj = k
c:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	F = E
	G = ad
	H = ae
	I = af
	J = ag
	K = ah
	L = ai
	N = aj
b:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	aB = F
	a2 = G
	aC = H
	a3 = I
	a4 = J
	a5 = K
	a6 = L
	a7 = N
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	aD = aB
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 4) != 0 {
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
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bd
	h = bl
	d = be
	aE = bf
	aF = bg
	al = bh
	am = bi
	an = bj
	ao = bk
	goto f
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = W
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 36
	m.StepsLeft = b
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	l = bs
	goto h
i:
	aG = 0
	X = aG
	Y = base.B2i32(c < aG)
	goto j
k:
	if Y != 0 {
		E = c
		ad = h
		ae = X
		af = Y
		ag = al
		ah = am
		ai = an
		aj = ao
		goto c
	}
	ap = 2
	if c != 0 {
		goto J
	}
	t = X
	n = ap
K:
	if uint32(c) <= uint32(t) {
		o = ap
		u = t
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t<<2+h)))
	o = bw
	u = t + 1
L:
	if uint32(c) <= uint32(u) {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u<<2+h)))
	p = bx
	q = u + 1
N:
	if uint32(c) <= uint32(q) {
		goto O
	}
	aH = q << 2
	by = *(*int32)(unsafe.Add(a, uint32(aH+h)))
	v = aH
	i = q + 1
	r = by
P:
	w = base.B2i32(c != i)
	if c != i {
		E = c
		ad = w
		ae = v
		af = i
		ag = n
		ah = o
		ai = r
		aj = p
		goto c
	}
	bz = base.B2i32(d == 0)
	if d == 0 {
		F = bz
		G = w
		H = v
		I = i
		J = n
		K = o
		L = r
		N = p
		goto b
	}
	aI = d & 3
	if aI != 0 {
		F = aI
		G = w
		H = v
		I = i
		J = n
		K = o
		L = r
		N = p
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = base.B2i32(aJ&31 != 12)
	if aJ&31 != 12 {
		F = bA
		G = w
		H = v
		I = i
		J = n
		K = o
		L = r
		N = p
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = aK & -2
	aq = aL
	aM = w
	Z = aK
	aa = aL
	x = n
	y = o
	j = r
	k = p
	goto l
J:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	t = 1
	n = bv
	goto K
M:
	p = 2
	q = u
	goto N
O:
	v = q
	i = q
	r = ap
	goto P
m:
	z = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = base.B2i32(z == 27709624)
	if z == 27709624 {
		aP = z
		aQ = aN
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if ar != 0 {
		z = ar
		goto Q
	}
	as = ar
	at = aN
	goto n
o:
	m.StepsLeft = b - 1
	Fn5108(m, aa, 27709624)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = as
		P = at
		Q = Z
		R = aa
		S = x
		T = y
		U = j
		V = k
		W = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aR = d + 20
	if Z&1 == 0 {
		goto R
	}
	au = aR
S:
	if x == 2 {
		goto T
	}
	aS = x >> 1
U:
	if y == 2 {
		goto V
	}
	aT = y >> 1
W:
	if k == 2 {
		goto X
	}
	aU = k >> 1
Y:
	if j != 2 {
		goto Z
	}
	aV = 0
aa:
	s = au
	A = au + 20
	ab = aT
	B = aS
	C = aV
	D = aU
	goto t
R:
	bG = *(*int32)(unsafe.Add(a, uint32(aR)))
	au = bG
	goto S
T:
	aS = -1
	goto U
V:
	aT = 15
	goto W
X:
	aU = 8
	goto Y
Z:
	aV = j >> 1
	goto aa
u:
	m.StepsLeft = b - 1
	bI = Fn1782(m, A, B, 8, ab, D, C, 25340429, 56)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bJ = m.G1
	if bJ == aW {
		O = s
		P = A
		Q = ab
		R = B
		S = C
		T = D
		U = j
		V = k
		W = aW
		goto a
	}
	ac = bI
	goto v
w:
	if ac != 0 {
		aB = s
		a2 = A
		aC = ac
		a3 = B
		a4 = C
		a5 = D
		a6 = j
		a7 = k
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bL | 1
	m.StepsLeft = b
	return d
x:
	aX = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	ak = E
	aw = aX
	ax = 4
ac:
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	ay = aX
ae:
	b2 = m.G1
	aY = 0
	if base.B2i32(b2 == aY)|base.B2i32(ay == aY) != 0 {
		goto af
	}
	az = ak
ag:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(ay == 1) != 0 {
		goto ah
	}
ai:
	b7 = m.G1
	if b7 == 0 {
		goto aj
	}
ak:
	ch = m.G1
	if ch == 1 {
		O = E
		P = ad
		Q = ae
		R = af
		S = ag
		T = ah
		U = ai
		V = aj
		W = 2
		goto a
	}
	goto y
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	bT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ak = bS
	aw = bT
	ax = bU
	goto ac
d:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a1
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	goto ak
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ay = b1
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn10834(m, ak, aw, ax)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		a0 = ak
		a1 = 0
		goto d
	}
	az = b3
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5242(m, az)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	b6 = m.G1
	if b6 == aZ {
		a0 = az
		a1 = aZ
		goto d
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5109(m, d, 25238270)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		O = F
		P = G
		Q = H
		R = I
		S = J
		T = K
		U = L
		V = N
		W = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cn = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	aD = cn
	goto F
G:
	m.StepsLeft = b - 1
	Fn1915(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		O = aD
		P = a2
		Q = aC
		R = a3
		S = a4
		T = a5
		U = a6
		V = a7
		W = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1857(m *base.Module, l0 int32, l1 int32) int32 {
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
	fZ = *(*int32)(unsafe.Add(a, _consts[31]))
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
	gg = Fn10676(m, ae, az, 2)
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
	gw = *(*int32)(unsafe.Add(a, _consts[32]))
	ag = gw
	goto D
E:
	m.StepsLeft = b - 1
	gy = Fn7630(m, l, ag)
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
	gC = *(*int32)(unsafe.Add(a, _consts[33]))
	ai = gC
	P = g + 16
	goto J
K:
	bP = 1
	m.StepsLeft = b - 1
	gE = Fn10868(m, l, ai, bP, P)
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
	g1 = Fn7654(m, u, 5, 25250711, 3377)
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
	h2 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	h4 = Fn10868(m, l, ap, dE, g)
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
	it = Fn7654(m, w, 5, 25250711, 3377)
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
		jK = *(*int32)(unsafe.Add(a, _consts[22]))
		aw = jK
		goto bQ
	}
	fz = 1
	bD = N<<(uint(fz)%32) | fz
	goto e
bR:
	bC = 1
	m.StepsLeft = b - 1
	jM = Fn4206(m, aw, bC, bC)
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
	j1 = Fn6022(m, k, bE, l)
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
func Fn1929(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25404479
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
	ay = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	bW = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bX = Fn10815(m, bW)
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
	R = 1213
	S = x
	T = 1214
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
	aG = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aG
	V = aG
	W = U
	goto ag
ah:
	m.StepsLeft = b - 1
	cl = Fn5285(m, V, R, S, T, z)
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
	Fn5098(m, 25295674, q)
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
	cV = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	aa = cV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5277(m, aa, p)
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
	du = Fn7654(m, f, 5, 25250711, 3377)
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
	be = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = be
	dN = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	dO = Fn10815(m, dN)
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
	ag = 1213
	ah = E
	ai = 1214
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
	bl = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bl
	ak = bl
	al = aj
	goto a3
a4:
	m.StepsLeft = b - 1
	ec = Fn5285(m, ak, ag, ah, ai, F)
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
	es = *(*int32)(unsafe.Add(a, _consts[30]))
	I = es
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, I, 25191701, 0)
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
	ex = *(*int32)(unsafe.Add(a, _consts[30]))
	J = ex
	goto R
S:
	m.StepsLeft = b - 1
	Fn5068(m, J, 25191701, 0)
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
	Fn5098(m, 25295674, u)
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
	eX = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	as = eX
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5277(m, as, t)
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
func Fn1974(m *base.Module, l0 int32) int32 {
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
	cE = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	cF = *(*int32)(unsafe.Add(a, _consts[35]))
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
	aC = 1235
	aD = R
	aE = 1236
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
	c2 = Fn5282(m, aC, aD, aE, aF, S)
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
	dF = Fn5787(m, aK)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, _consts[19]))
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
	bN = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bN
	aq = bN
	goto ay
az:
	m.StepsLeft = b - 1
	dJ = Fn5633(m, aq, ap, 5, X)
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
	bR = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bR
	ar = bR
	goto aE
aF:
	m.StepsLeft = b - 1
	dO = Fn5633(m, ar, ap, 8197, 24)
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
	dS = Fn5835(m, as, A, as, as)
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
	d9 = Fn9552(m, C, i, q)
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
	ed = Fn9552(m, ab, i, au)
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
	ei = *(*int32)(unsafe.Add(a, _consts[36]))
	av = ei
	goto H
I:
	m.StepsLeft = b - 1
	Fn5068(m, av, 25250210, 0)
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
	en = *(*int32)(unsafe.Add(a, _consts[36]))
	aY = en
	goto N
O:
	m.StepsLeft = b - 1
	Fn5068(m, aY, 25269943, 0)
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
func Fn2090(m *base.Module, l0 int32) {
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
	aZ = Fn9980(m, 25167277, 7)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bk = Fn4423(m, Q, R, y)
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
	Fn11105(m, z)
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
	*(*int32)(unsafe.Add(a, _consts[37])) = l
	goto v
w:
	aq = 0
	bB = m.G1
	if bB == 2 {
		goto at
	}
	i = l
	A = 1317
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
	Fn4392(m, i, 5022, A)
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
	Fn5071(m, i, 2)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	U = bZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5068(m, U, 25192859, 0)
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
	ce = *(*int32)(unsafe.Add(a, _consts[37]))
	o = ce
	goto z
A:
	m.StepsLeft = b - 1
	cg = Fn9980(m, 25255240, 10)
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
	Fn4470(m, o, p, 1318, -1)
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
	cl = *(*int32)(unsafe.Add(a, _consts[37]))
	q = cl
	goto F
G:
	m.StepsLeft = b - 1
	cn = Fn9980(m, 25222003, 3)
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
	Fn4470(m, q, r, 1319, 0)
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
	cs = *(*int32)(unsafe.Add(a, _consts[37]))
	s = cs
	goto L
M:
	m.StepsLeft = b - 1
	cu = Fn9980(m, 25255324, 6)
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
	Fn4470(m, s, t, 1320, 0)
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
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
	u = cz
	goto R
S:
	m.StepsLeft = b - 1
	cB = Fn9980(m, 25217911, 6)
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
	Fn4470(m, u, v, 1321, -1)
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
	cG = *(*int32)(unsafe.Add(a, _consts[37]))
	w = cG
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn9980(m, 25217852, 8)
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
	Fn4470(m, w, x, 1322, -1)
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
	cN = *(*int32)(unsafe.Add(a, _consts[37]))
	D = cN
	goto ad
ae:
	aA = 0
	cP = m.G1
	if cP == 2 {
		goto aR
	}
	X = D
	F = 25241601
	Y = 1323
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
	c6 = Fn9981(m, F)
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
	Fn10948(m, X, ab, Y, Z, 2)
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
	dl = *(*int32)(unsafe.Add(a, _consts[37]))
	ac = dl
	goto ah
ai:
	dn = m.G1
	if dn == 2 {
		goto aY
	}
	ad = ac
	I = 25241679
	ae = 1324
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
	dE = Fn9981(m, I)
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
	Fn10948(m, ad, ah, ae, af, 2)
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
func Fn2253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bv, bw, bx, by, bz, s, bA, bB, bC, bD, bE, bF, c, aK, B int32
	var C, D, n, bG, bH, bI, bJ, bK, bL, bM, d, bN, t, bO, bP, aL int32
	var aM, af, N, u, bQ, E, aN, ag, ah, ai, bR, aO, bS, bT, aj, v int32
	var bU, aP, bV, w, bW, bX, aQ, x, aR, bY, aS, ak, O, o, e, bZ int32
	var aT, b0, b1, b2, b3, b4, aU, b5, b6, P, aV, b7, b8, b9, ca, cb int32
	var cc, cd, aW, ce, cf, al, cg, aX, ch, ci, aY, cj, ck, cl, cm, cn int32
	var co, cp, aZ, cq, cr, cs, a0, a1, ct, p, cu, Q, cv, a2, am, a3 int32
	var a4, cw, a5, a6, an, cx, ao, ap, cy, cz, a7, aq, q, y, R, cA int32
	var a8, cB, cC, S, F, cD, a9, cE, cF, cG, cH, cI, ar, cJ, cK, cL int32
	var G, as, ba, cM, cN, cO, cP, cQ, cR, cS, bb, cT, cU, at, cV, bc int32
	var cW, cX, bd, cY, cZ, c0, c1, c2, c3, c4, au, c5, c6, c7, be, c8 int32
	var T, c9, da, db, av, U, dc, bf, bg, aw, ax, ay, dd, de, df, az int32
	var dg, z, H, I, J, K, L, dh, di, dj, aA, V, W, X, Y, Z int32
	var dk, dl, dm, dn, do, dp, dq, dr, aa, ds, dt, du, dv, dw, dx, dy int32
	var aB, dz, bh, dA, dB, ab, dC, dD, bi, dE, bj, dF, bk, bl, dG, dH int32
	var dI, dJ, dK, bm, dL, dM, dN, dO, dP, bn, dQ, ac, dR, dS, dT, aC int32
	var aD, aE, aF, aG, aH, dU, dV, dW, dX, dY, dZ, d0, d1, ad, d2, d3 int32
	var d4, d5, d6, d7, d8, aI, d9, bo, ea, eb, ae, ec, ed, bp, ee, bq int32
	var ef, br, bs, eg, eh, ei, ej, ek, bt, el, em, en, eo, ep, bu, eq int32
	var aJ, er, es, et, f, g, h, i, j, k, l, eu, ev, ew, ex, ey int32
	var ez, A, eA, eB, eC int32
	_ = da
	r = 0
	bv = m.G1
	if bv == 2 {
		goto k
	}
	c = l0
	aK = r
	B = r
	C = r
	D = r
	n = r
l:
	bG = m.G1
	if bG == 2 {
		goto m
	}
	d = r
n:
	bN = m.G1
	if bN != 0 {
		goto o
	}
	t = base.B2i32(c == 0)
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	af = t
	N = B
	u = C
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	ah = af
	ai = D
t:
	bR = m.G1
	aO = 0
	if base.B2i32(bR == aO)|base.B2i32(d == aO) != 0 {
		goto u
	}
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	aj = ah
	v = ai
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	ak = c
	O = aj
	o = N
	e = u
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	p = n
B:
	cu = m.G1
	if cu != 0 {
		goto C
	}
	Q = base.B2i32(e <= 0)
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	a2 = Q
F:
	am = a2
	a3 = O
	a4 = v
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto H
	}
	q = am
	y = a3
	R = a4
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	S = y
	F = R
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	T = S
M:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
O:
	av = T
	U = F
c:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	bg = av
Q:
	aw = q
	ax = bg
	ay = U
R:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	az = aw
T:
	dg = m.G1
	if dg == 0 {
		goto U
	}
	z = az
	H = ax
	I = o
	J = e
	K = ay
	L = p
b:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	aA = z
	V = H
	W = I
	X = J
	Y = K
	Z = L
Y:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	ac = aA
aa:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	aC = ac
	aD = V
	aE = W
	aF = X
	aG = Y
	aH = Z
ae:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 8) != 0 {
		goto af
	}
	aJ = aC
ag:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 9) != 0 {
		goto ah
	}
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bA
	aK = bF
	B = bB
	C = bC
	D = bD
	n = bE
	goto l
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = l
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 24
	m.StepsLeft = b
	return 0
m:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	d = bM
	goto n
o:
	t = aK
	goto p
q:
	if t != 0 {
		z = c
		H = t
		I = B
		J = C
		K = D
		L = n
		goto b
	}
	if c&3 != 0 {
		z = c
		H = t
		I = B
		J = C
		K = D
		L = n
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP&31 != 12 {
		z = c
		H = t
		I = B
		J = C
		K = D
		L = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = aL & -2
	af = aM
	N = aM
	u = aL
	goto r
s:
	E = af
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = base.B2i32(E == 27710360)
	if E == 27710360 {
		aj = E
		v = aN
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if ag != 0 {
		E = ag
		goto ak
	}
	ah = ag
	ai = aN
	goto t
u:
	m.StepsLeft = b - 1
	Fn5108(m, N, 27710360)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = c
		g = ah
		h = N
		i = u
		j = ai
		k = n
		l = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aP = c + 20
	if u&1 == 0 {
		goto al
	}
	w = aP
am:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+52)))
	aQ = bX & 2
	if aQ != 0 {
		aA = aQ
		V = aj
		W = w
		X = u
		Y = v
		Z = n
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = base.B2i32(x == 0)
	if x == 0 {
		aC = x
		aD = aR
		aE = w
		aF = u
		aG = v
		aH = n
		goto ae
	}
	if x == 0 {
		goto an
	}
	bY = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	aS = bY
ao:
	ak = x
	O = aR
	o = w
	e = aS
	goto z
al:
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	w = bV
	goto am
an:
	aS = 0
	goto ao
A:
	aT = 0
	b0 = m.G1
	if b0 == 2 {
		goto ap
	}
	P = e
	aV = aT
aq:
	b7 = m.G1
	if b7 == 2 {
		goto ar
	}
	aW = aT
as:
	ce = m.G1
	if ce == 0 {
		goto at
	}
	al = aV
au:
	cg = m.G1
	aX = 0
	if base.B2i32(cg == aX)|base.B2i32(aW == aX) != 0 {
		goto av
	}
	aY = P
aw:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = 1
	ct = m.G1
	if ct == a1 {
		f = ak
		g = O
		h = o
		i = e
		j = v
		k = n
		l = a1
		goto a
	}
	p = a0
	goto B
ap:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	P = b5
	aV = b6
	goto aq
ay:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	a0 = 0
	goto d
ar:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aW = cd
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, _consts[38]))
	al = cf
	goto au
av:
	m.StepsLeft = b - 1
	ch = Fn3996(m, al, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ay
	}
	aY = ch
	goto aw
ax:
	a0 = aY
	goto d
C:
	Q = ak
	goto D
E:
	if Q != 0 {
		aw = Q
		ax = O
		ay = v
		goto R
	}
	a2 = 0
	goto F
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = am + 1
	if a5 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if an == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = an + ao<<2
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a6 == cy {
		goto aA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	a7 = cz + ao
	if a7 < cx {
		ao = a7
		goto az
	}
e:
	aq = 0
aB:
	q = a6
	y = aq
	R = base.B2i32(aq == 0)
	goto I
aA:
	aq = ap + 8
	goto aB
J:
	if R != 0 {
		av = y
		U = R
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cB = base.B2i32(a8 == 63)
	if a8 == 63 {
		av = y
		U = cB
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, _consts[39]))
	S = cC
	F = y + 1
	goto K
L:
	a9 = 0
	cE = m.G1
	if cE == 2 {
		goto aC
	}
	G = F
	as = S
	ba = a9
aD:
	cM = m.G1
	if cM == 2 {
		goto aE
	}
	bb = a9
aF:
	cT = m.G1
	if cT == 0 {
		goto aG
	}
	at = ba
aH:
	cV = m.G1
	bc = 0
	if base.B2i32(cV == bc)|base.B2i32(bb == bc) != 0 {
		goto aI
	}
	bd = G
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		f = q
		g = S
		h = o
		i = e
		j = F
		k = p
		l = 2
		goto a
	}
	T = be
	goto M
aC:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	G = cJ
	as = cK
	ba = cL
	goto aD
aL:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = G
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	be = 0
	goto f
aE:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bb = cS
	goto aF
aG:
	m.StepsLeft = b - 1
	cU = Fn12711(m, G)
	a = m.M
	b = m.StepsLeft
	at = cU
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn9698(m, G, at, as)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aL
	}
	bd = cW
	goto aJ
aK:
	be = bd
	goto f
N:
	m.StepsLeft = b - 1
	da = Fn4016(m, p, T)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = q
		g = T
		h = o
		i = e
		j = F
		k = p
		l = 3
		goto a
	}
	goto O
P:
	bf = base.B2i32(q != e)
	if q != e {
		am = q
		a3 = bf
		a4 = U
		goto G
	}
	bg = bf
	goto Q
S:
	m.StepsLeft = b - 1
	de = Fn7634(m, p)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		f = aw
		g = ax
		h = o
		i = e
		j = ay
		k = p
		l = 4
		goto a
	}
	az = de
	goto T
U:
	m.StepsLeft = b
	return az
V:
	m.StepsLeft = b - 1
	Fn5109(m, z, 25181773)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = z
		g = H
		h = I
		i = J
		j = K
		k = L
		l = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dl = m.G1
	if dl == 2 {
		goto aM
	}
	aa = 25229163
aN:
	ds = m.G1
	if ds == 2 {
		goto aO
	}
	aB = 0
aP:
	dz = m.G1
	bh = 0
	if base.B2i32(dz == bh)|base.B2i32(aB == bh) != 0 {
		goto aQ
	}
	ab = aa
aR:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aB == 1) != 0 {
		goto aS
	}
	bj = ab
aT:
	dF = m.G1
	if dF == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		f = aA
		g = V
		h = W
		i = X
		j = Y
		k = Z
		l = 6
		goto a
	}
	ac = bn
	goto aa
aM:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aa = dr
	goto aN
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bl
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bm
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bk
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bm
	bn = 0
	goto g
aO:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aB = dy
	goto aP
aQ:
	m.StepsLeft = b - 1
	dA = Fn9533(m, aa)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bk = aa
		bl = 0
		goto h
	}
	ab = dA
	goto aR
aS:
	m.StepsLeft = b - 1
	dD = Fn10600(m, ab)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dE = m.G1
	if dE == bi {
		bk = ab
		bl = bi
		goto h
	}
	bj = dD
	goto aT
aU:
	bn = bj
	goto g
ab:
	m.StepsLeft = b - 1
	Fn5068(m, ac, 25263774, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		f = ac
		g = V
		h = W
		i = X
		j = Y
		k = Z
		l = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	ad = 25229163
aW:
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	aI = 0
aY:
	d9 = m.G1
	bo = 0
	if base.B2i32(d9 == bo)|base.B2i32(aI == bo) != 0 {
		goto aZ
	}
	ae = ad
a0:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aI == 1) != 0 {
		goto a1
	}
	bq = ae
a2:
	ef = m.G1
	if ef == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		f = aC
		g = aD
		h = aE
		i = aF
		j = aG
		k = aH
		l = 8
		goto a
	}
	aJ = bu
	goto ag
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ad = d1
	goto aW
j:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bs
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bt
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = br
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bt
	bu = 0
	goto i
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aI = d8
	goto aY
aZ:
	m.StepsLeft = b - 1
	ea = Fn9533(m, ad)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		br = ad
		bs = 0
		goto j
	}
	ae = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ed = Fn10600(m, ae)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ee = m.G1
	if ee == bp {
		br = ae
		bs = bp
		goto j
	}
	bq = ed
	goto a2
a3:
	bu = bq
	goto i
ah:
	m.StepsLeft = b - 1
	Fn5068(m, aJ, 25180827, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = aJ
		g = aD
		h = aE
		i = aF
		j = aG
		k = aH
		l = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2398(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, d, T, l, U int32
	var D, aG, aH, aI, aJ, aK, aL, aM, i, aN, V, W, aO, n, c, aP int32
	var aQ, aR, aS, X, aT, aU, Y, E, aV, Z, aW, aa, F, o, aX, ab int32
	var e, ac, f, aY, aZ, p, a0, G, a1, a2, q, a3, a4, r, a5, ad int32
	var a6, a7, H, a8, a9, ba, bb, bc, ae, af, ag, bd, be, s, bf, ah int32
	var bg, ai, I, bh, bi, aj, J, K, t, bj, ak, al, am, an, bk, bl int32
	var bm, L, ao, ap, N, O, bn, bo, aq, P, Q, u, bp, ar, as, at int32
	var R, v, S, bq, br, bs, w, bt, au, av, bu, j, x, bv, bw, bx int32
	var by, bz, bA, y, z, A, B, C, bB, bC, bD, bE, bF, bG, k, bH int32
	var bI, bJ int32
	var bK int64
	_, _ = a9, bb
	g = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	d = l0
	T = g
	l = g
	U = g
	D = g
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	i = g
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	n = T
	c = U
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	F = n
	o = D
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	ab = o
n:
	e = F
	ac = l
	f = ab
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto p
	}
	p = ac
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	q = p
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	r = q
u:
	a5 = m.G1
	ad = 0
	if base.B2i32(a5 == ad)|base.B2i32(i == ad) != 0 {
		goto v
	}
	H = r
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	af = H
y:
	ag = af
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	s = ag
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	ai = s
	I = f
E:
	bh = m.G1
	if bh != 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = bi
G:
	J = ai
	K = I
	t = aj
H:
	bj = m.G1
	if t != 0 {
		goto I
	}
	ak = 1
J:
	if ak == 0 {
		e = t
		ac = J
		f = K
		goto o
	}
	al = t
	am = J
	an = K
K:
	bk = m.G1
	if bk == 0 {
		goto L
	}
	ar = al
	as = am
	at = an
M:
	R = ar
	v = as
	S = at
c:
	bq = m.G1
	if bq == 0 {
		goto N
	}
	w = d
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	j = R
	x = S
Q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
S:
	bx = m.G1
	if bx == 0 {
		goto T
	}
U:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
a:
	m.StepsLeft = b
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aB
	T = aF
	l = aC
	U = aD
	D = aE
	goto f
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = C
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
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
	i = aM
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+19)) = uint8(W)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	n = base.B2i32(aO == W)
	c = V
	goto j
k:
	if n != 0 {
		R = n
		v = l
		S = D
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+212))
	if !(2 <= aR) {
		aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
		F = aa
		o = base.B2i32(aa == 0)
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aS != d {
		goto d
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	aU = aT & 65343
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aU)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Y == X {
		goto d
	}
	E = Y
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(aV)
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z != 0 {
		E = Z
		goto W
	}
d:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aW)
	m.StepsLeft = b
	return
m:
	if o != 0 {
		al = F
		am = l
		an = o
		goto K
	}
	ab = c + 76
	goto n
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	p = base.B2i32(aZ == d)
	goto q
r:
	if p == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a1 == 1 {
		J = G
		K = f
		t = G
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[40]))
	q = base.B2i32(a2 == 0)
	goto s
X:
	ai = p
	I = e + 12
	goto E
t:
	if q != 0 {
		ag = q
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[41]))
	r = a4
	goto u
v:
	m.StepsLeft = b - 1
	a6 = m.T0[r].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = d
		z = e
		A = r
		B = f
		C = 0
		goto b
	}
	H = a6
	goto w
x:
	a9 = 28484600
	ba = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = ba - H
	bb = 28484636
	bc = *(*int32)(unsafe.Add(a, _consts[43]))
	ae = bc - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = ae
	af = ae
	goto y
A:
	be = *(*int32)(unsafe.Add(a, _consts[44]))
	s = be
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bg = m.G1
	if bg == ah {
		y = d
		z = e
		A = s
		B = f
		C = ah
		goto b
	}
	goto D
F:
	aj = e
	goto G
I:
	ak = bj
	goto J
L:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d == bl {
		goto Y
	}
	L = 2
	ao = 65407
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ap != L {
		aq = ap
		P = ao
		Q = L
		goto Z
	}
	N = ao
	O = L
aa:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	bo = N & bn
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bo)
	aq = O
	P = N
	Q = O
Z:
	u = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	if u != 0 {
		R = u
		v = P
		S = Q
		goto c
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bp)
	ar = u
	as = P
	at = Q
	goto M
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	N = 65343
	O = bm
	goto aa
N:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	w = bs
	goto O
P:
	if w != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(au)+72))
	bu = *(*int32)(unsafe.Add(a, uint32(av)+20))
	j = bu
	x = av
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2336(m, x)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		y = w
		z = j
		A = v
		B = x
		C = 2
		goto b
	}
	goto S
T:
	by = *(*int32)(unsafe.Add(a, uint32(j)+228))
	bK = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if bK != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn2405(m, j)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		y = w
		z = j
		A = v
		B = x
		C = 3
		goto b
	}
	goto a
	goto a
}
func Fn2794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var D, a7, a8, a9, ba, bb, r, bc, bd, be, bf, bg, bh, E, h, P int32
	var ak, Q, R, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, al, c, br int32
	var am, bs, bt, F, S, bu, bv, T, an, ao, ap, aq, U, t, k, bw int32
	var bx, G, by, bz, ar, bA, H, bB, bC, as, f, at, bD, au, V, av int32
	var bE, W, bF, aw, ax, ay, az, aA, aB, aC, X, bG, Y, I, i, bH int32
	var aD, bI, bJ, g, aE, Z, aF, bK, aa, bL, aG, aH, aI, aJ, aK, aL int32
	var aM, ab, bM, j, w, x, bN, bO, b, d, aN, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, aO, bZ, aP, b0, b1, b2, b3, aQ, aR, aS, b4 int32
	var ac, b5, ad, b6, J, K, ae, af, b7, b8, b9, u, o, p, q, ca int32
	var cb, L, cc, N, cd, ce, aT, cf, ag, cg, ch, O, ci, y, z, A int32
	var B, C, cj, ck, cl, cm, cn, co, v, cp, cq, cr int32
	var aU, ah, aV, aW, aX, aY, aZ, cs, l, a0, ai, a1, a2, a3, a4, a5 int64
	var ct, n, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, aj, a6, cP int64
	D = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	E = l0
	h = l1
	P = l2
	ak = D
	Q = D
	R = D
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	s = D
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	c = ak
n:
	br = m.G1
	am = 0
	if base.B2i32(br == am)|base.B2i32(s == am) != 0 {
		goto o
	}
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	U = E
	t = Q
	k = R
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	G = U
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	H = h
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	as = G
x:
	f = as
	at = H
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	I = f
	i = at
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
	J = I
	K = i
	ae = t
	af = k
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 2) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		O = K
		goto f
	}
	u = J
	o = K
	p = ae
	q = af
d:
	ca = m.G1
	if ca == 0 {
		goto F
	}
	L = u
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	N = L
I:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(s == 3) != 0 {
		goto J
	}
K:
	aT = N
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	ag = o
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(s == 4) != 0 {
		goto O
	}
P:
	O = ag
f:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = bc
	h = bh
	P = bd
	ak = be
	Q = bf
	R = bg
	goto j
e:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = C
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = B
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = e
	return 0
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto l
m:
	bq = m.G0
	al = bq - 112
	m.G0 = al
	c = al
	goto n
o:
	m.StepsLeft = e - 1
	Fn2452(m, h)
	a = m.M
	e = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		y = E
		z = h
		A = Q
		B = R
		C = 0
		goto e
	}
	goto p
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(F)
	S = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	bu = *(*int32)(unsafe.Add(a, uint32(h)+116))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+60))
	T = bv - S
	if F < T {
		goto R
	}
	an = F
S:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(h)+48)))
	if T < ao {
		goto T
	}
	ap = ao
U:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	U = S
	t = base.B2i32(uint32(ap) < uint32(aq))
	k = aq
	goto r
R:
	an = T
	goto S
T:
	ap = an
	goto U
s:
	if t != 0 {
		G = c - -64
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	bx = 16400
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(bx)
	f = U
	at = h
	goto y
u:
	m.StepsLeft = e - 1
	bz = Fn2453(m, h, 0, k, G)
	a = m.M
	e = m.StepsLeft
	ar = 1
	bA = m.G1
	if bA == ar {
		y = G
		z = h
		A = t
		B = k
		C = ar
		goto e
	}
	H = bz
	goto v
w:
	if H != 0 {
		O = H
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	as = bC
	goto x
z:
	au = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= au {
		goto V
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	av = V & 255
	if 0 <= V {
		goto W
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= W {
		goto X
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aU = base.I64_extend_i32_u(aw) & 255
	if 0 <= aw {
		l = aU
		goto b
	}
	ah = 255
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aV = base.I64_extend_i32_u(V)&ah<<14 ^ base.I64_extend_i32_u(W)&ah<<7 ^ aU<<21 ^ base.I64_extend_i32_u(ax)&ah ^ 270548992
	if 0 <= ax {
		l = aV
		goto b
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	aW = base.I64_extend_i32_u(ay)&255 ^ aV<<7 ^ 16384
	if 0 <= ay {
		l = aW
		goto b
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aX = base.I64_extend_i32_u(az)&255 ^ aW<<7 ^ 16384
	if 0 <= az {
		l = aX
		goto b
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	aY = base.I64_extend_i32_u(aA)&255 ^ aX<<7 ^ 16384
	if 0 <= aA {
		l = aY
		goto b
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	aZ = base.I64_extend_i32_u(aB)&255 ^ aY<<7 ^ 16384
	if 0 <= aB {
		l = aZ
		goto b
	}
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	l = cs | aZ<<8 ^ 32768
b:
	if 4294967296 <= uint64(l) {
		goto Y
	}
	aC = base.I32_wrap_i64(l)
Z:
	X = aC
g:
	*(*int32)(unsafe.Add(a, uint32(c+108))) = X
	bG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Y = bG
aa:
	I = base.B2i32(uint32(Y) < 3)
	i = Y
	goto A
V:
	Y = au & 255
	goto aa
W:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	X = bE&127<<7 | av
	goto g
X:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	X = W&255 | (av<<7&16256 | bF&127<<14)
	goto g
Y:
	aC = -1
	goto Z
B:
	if I != 0 {
		u = I
		o = i
		p = t
		q = k
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = base.B2i32(uint32(aD) < uint32(i))
	if uint32(aD) < uint32(i) {
		u = bI
		o = i
		p = t
		q = k
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g = i + bJ - 1
	aE = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= aE {
		goto ab
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aF = Z & 255
	if 0 <= Z {
		goto ac
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= aa {
		goto ad
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	a0 = base.I64_extend_i32_u(aG) & 255
	if 0 <= aG {
		n = a0
		goto c
	}
	ai = 255
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	a1 = base.I64_extend_i32_u(Z)&ai<<14 ^ base.I64_extend_i32_u(aa)&ai<<7 ^ a0<<21 ^ base.I64_extend_i32_u(aH)&ai ^ 270548992
	if 0 <= aH {
		n = a1
		goto c
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	a2 = base.I64_extend_i32_u(aI)&255 ^ a1<<7 ^ 16384
	if 0 <= aI {
		n = a2
		goto c
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	a3 = base.I64_extend_i32_u(aJ)&255 ^ a2<<7 ^ 16384
	if 0 <= aJ {
		n = a3
		goto c
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	a4 = base.I64_extend_i32_u(aK)&255 ^ a3<<7 ^ 16384
	if 0 <= aK {
		n = a4
		goto c
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	a5 = base.I64_extend_i32_u(aL)&255 ^ a4<<7 ^ 16384
	if 0 <= aL {
		n = a5
		goto c
	}
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	n = ct | a5<<8 ^ 32768
c:
	if 4294967296 <= uint64(n) {
		goto ae
	}
	aM = base.I32_wrap_i64(n)
af:
	ab = aM
h:
	*(*int32)(unsafe.Add(a, uint32(c+104))) = ab
	bM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = bM
ag:
	if j == 7 {
		u = j
		o = i
		p = g
		q = k
		goto d
	}
	if uint32(j-10) < 4294967287 {
		u = j
		o = i
		p = g
		q = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+76))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))))
	bN = base.B2i32(uint32(w) < uint32(x+i))
	if uint32(w) < uint32(x+i) {
		u = j
		o = bN
		p = w
		q = x
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b = bO + (w - x)
	d = c + 24
	switch j {
	case 0, 11:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8, 9:
		goto ap
	case 10:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32(j-12) >> (uint(ac) % 32))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(j&ac<<(uint(ac)%32))+uint32(_consts[46]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(b5)
a:
	cP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(P))) = cP
	ad = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b6 == ad {
		O = ad
		goto f
	}
	J = c - -64
	K = ad
	ae = w
	af = x
	goto C
ab:
	j = aE & 255
	goto ag
ac:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ab = bK&127<<7 | aF
	goto h
ad:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ab = aa&255 | (aF<<7&16256 | bL&127<<14)
	goto h
ae:
	aM = -1
	goto af
ap:
	b4 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j - 8)
	goto a
ao:
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aj = cH + (cI<<48 | cJ<<56 | cK<<40 | cL<<32 | cM<<24 | cN<<16 | cO<<8)
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	aQ = 8
	if aj&4503599627370495 != 0 {
		goto ar
	}
	aR = aQ
as:
	a6 = 9218868437227405312
	if aj&a6 != a6 {
		goto at
	}
	aS = aR
au:
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aS)
	goto a
an:
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	b3 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(d))) = cz + (cF<<48 | cG<<56 | cE<<40 | cD<<32 | cC<<24 | cB<<16 | cA<<8)
	goto a
am:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b2 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(d))) = cv | (cx<<16 | cy<<24 | cw<<8) | base.I64_extend_i32_u(b0|b1<<8)<<32
	goto a
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bZ)
	aP = 16711935
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(base.I32_rotr(aO, int32(24))&aP | base.I32_rotr(aO&aP, int32(8)))
	goto a
ak:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bY = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bY)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(bV | (bW<<8 | bX<<16))
	goto a
aj:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bU = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bU)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(bS | bT<<8)
	goto a
ai:
	cu = int64(*(*int8)(unsafe.Add(a, uint32(b))))
	bR = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bR)
	*(*int64)(unsafe.Add(a, uint32(d))) = cu
	goto a
ah:
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bQ)
	goto a
aq:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	bP = 1025
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	goto a
ar:
	aR = 1
	goto as
at:
	aS = aQ
	goto au
D:
	m.StepsLeft = e - 1
	Fn2416(m, J)
	a = m.M
	e = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		y = J
		z = K
		A = ae
		B = af
		C = 2
		goto e
	}
	goto E
F:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	L = base.B2i32(cb == 0)
	goto G
H:
	if L != 0 {
		aT = L
		goto L
	}
	N = c - -64
	goto I
J:
	m.StepsLeft = e - 1
	Fn2416(m, N)
	a = m.M
	e = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		y = N
		z = o
		A = p
		B = q
		C = 3
		goto e
	}
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337797
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 94242
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228066
	ag = 11
	goto N
O:
	m.StepsLeft = e - 1
	Fn2268(m, 11, 25303359, c)
	a = m.M
	e = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		y = aT
		z = ag
		A = p
		B = q
		C = 4
		goto e
	}
	goto P
Q:
	m.G0 = c + 112
	m.StepsLeft = e
	return O
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn3293(m, k, d, O, P, Q)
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
	bP = Fn2514(m, h, U, V, W, X)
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
	ck = Fn2514(m, c, l, f, v, d)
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
	Fn3218(m, s, u)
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
	Fn3218(m, s, u)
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
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aJ = Fn2363(m, h)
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
	Fn3277(m, b, d, e, u, 25171519)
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
	Fn3277(m, b, d, e, B, 25240688)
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
	Fn3278(m, b, r, s, e, w, v)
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
	a7 = Fn2499(m, b)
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
	bf = Fn2514(m, i, 155, d, aj, aj)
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
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	az = Fn2299(m, v, L)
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
	Fn2274(m, l, c)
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
	aO = *(*int32)(unsafe.Add(a, _consts[40]))
	y = base.B2i32(aO == 0)
	goto r
s:
	if y != 0 {
		V = y
		G = l
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aV = 28484600
	aW = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = aW - F
	aX = 28484636
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	T = aY - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = T
	U = T
	goto x
z:
	a0 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	a7 = Fn3077(m, k, J, H, D, E, g, -14)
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
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bW = Fn3315(m, aT, D, h, o)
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
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1457
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1458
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
	b3 = Fn2498(m, q, H)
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
func Fn3451(m *base.Module, l0 int32, l1 int32) {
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
	Fn2411(m, u)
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
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	y = base.B2i32(aP == 0)
	goto y
z:
	if y != 0 {
		ad = y
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aW = 28484600
	aX = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = aX - I
	aY = 28484636
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	ab = aZ - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = ab
	ac = ab
	goto E
G:
	a1 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Fn2274(m, d, c)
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
	bg = *(*int32)(unsafe.Add(a, _consts[40]))
	D = base.B2i32(bg == 0)
	goto W
X:
	if D != 0 {
		ak = D
		al = p
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bn = 28484600
	bo = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = bo - K
	bp = 28484636
	bq = *(*int32)(unsafe.Add(a, _consts[43]))
	ai = bq - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = ai
	aj = ai
	goto ac
ae:
	bs = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aW = *(*int32)(unsafe.Add(a, _consts[47]))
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
	a0 = Fn2279(m)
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
	a4 = Fn2286(m, o, l)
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
	Fn3866(m, i, j, c, 1600)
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
	Fn3866(m, i, j, G, 1601)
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
	Fn3866(m, i, j, Y, 1602)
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
func Fn4124(m *base.Module, l0 int32) int32 {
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
	aT = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aT
	cw = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	cx = Fn10815(m, cw)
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
	aU = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aU
	cA = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	aV = Fn10839(m, cA)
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
	cD = Fn9988(m, S)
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
	ay = 1933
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
	cY = Fn5279(m)
	a = m.M
	b = m.StepsLeft
	az = cY
	goto aj
ak:
	m.StepsLeft = b - 1
	c0 = Fn4902(m, V, av, aw, ax, ay, az)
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
	df = *(*int32)(unsafe.Add(a, _consts[38]))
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
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	bd = Fn11127(m)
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
	dG = Fn5631(m, J, v, Y, bg, Z, aC)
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
	Fn5632(m, f)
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
	bz = *(*int32)(unsafe.Add(a, _consts[49]))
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
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	eq = Fn5631(m, ag, ad, ae, bE, af, aL)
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
	Fn5632(m, g)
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
	eL = Fn5731(m, 0, 4)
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
	eV = Fn11067(m, l)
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
	e0 = Fn4016(m, j, l)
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
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b3 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	aT = Fn11127(m)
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
	cu = Fn5631(m, N, t, T, aW, U, aq)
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
	Fn5632(m, e)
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
	be = *(*int32)(unsafe.Add(a, _consts[49]))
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
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	de = Fn5631(m, ac, Z, aa, bj, ab, az)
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
	Fn5632(m, f)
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
	dz = Fn5731(m, 0, 4)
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
	dE = *(*int32)(unsafe.Add(a, _consts[38]))
	ai = dE
	O = bC
	goto I
aS:
	bC = l + 12
	goto aT
J:
	m.StepsLeft = b - 1
	dG = Fn3996(m, ai, c)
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
	Fn4000(m, d, 0, c, ak, d)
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
	Fn4069(m, l, z, c, aD, aD, aD)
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
func Fn4491(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, N, O, P, Q, R, z, S, T, A, x, U, V, W, X, Y int32
	var Z, aa, c, ab, ac, h, ad, B, ae, af, i, ag, ah, C, ai, g int32
	var aj, ak, D, al, am, j, an, E, ao, ap, aq, k, ar, F, as, at int32
	var l, au, G, av, aw, ax, n, ay, az, aA, o, aB, H, aC, aD, aE int32
	var p, aF, I, aG, aH, q, aI, J, aJ, aK, aL, r, aM, aN, aO, s int32
	var aP, K, aQ, aR, aS, t, aT, aU, aV, u, aW, aX, aY, aZ, v, a0 int32
	var a1, a2, y, a3, a4, d, e, f, a5, a6, a7, a8, a9, ba, L, bb int32
	var bc, bd int32
	w = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	A = w
	x = w
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	c = w
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	h = A
h:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(c == B) != 0 {
		goto i
	}
	i = x
j:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(c == 1) != 0 {
		goto k
	}
	g = h
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(c == 2) != 0 {
		goto o
	}
	j = i
p:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(c == 3) != 0 {
		goto q
	}
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	k = g
t:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(c == 4) != 0 {
		goto u
	}
	l = j
v:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(c == 5) != 0 {
		goto w
	}
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	n = k
z:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(c == 6) != 0 {
		goto A
	}
	o = l
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(c == 7) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	p = n
F:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(c == 8) != 0 {
		goto G
	}
	q = o
H:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(c == 9) != 0 {
		goto I
	}
J:
	aK = m.G1
	if aK == 0 {
		goto K
	}
	r = p
L:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(c == 10) != 0 {
		goto M
	}
	s = q
N:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(c == 11) != 0 {
		goto O
	}
P:
	aR = m.G1
	if aR == 0 {
		goto Q
	}
	t = r
R:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(c == 12) != 0 {
		goto S
	}
	u = s
T:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(c == 13) != 0 {
		goto U
	}
V:
	aY = m.G1
	if aY == 0 {
		goto W
	}
	v = t
X:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(c == 14) != 0 {
		goto Y
	}
	y = u
Z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(c == 15) != 0 {
		goto aa
	}
b:
	m.StepsLeft = b
	return
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = S
	x = T
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	h = ac
	goto h
i:
	m.StepsLeft = b - 1
	ae = Fn9980(m, 25271422, 10)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		d = h
		e = x
		f = 0
		goto a
	}
	i = ae
	goto j
k:
	m.StepsLeft = b - 1
	ah = Fn4428(m, h, i)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		d = h
		e = i
		f = C
		goto a
	}
	g = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[50])) = g
	goto n
o:
	D = 2
	m.StepsLeft = b - 1
	al = Fn9980(m, 25333322, D)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		d = g
		e = i
		f = D
		goto a
	}
	j = al
	goto p
q:
	E = 1
	m.StepsLeft = b - 1
	Fn4470(m, g, j, 2132, E)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == E {
		d = g
		e = j
		f = 3
		goto a
	}
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	k = aq
	goto t
u:
	F = 1
	m.StepsLeft = b - 1
	as = Fn9980(m, 25332496, F)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == F {
		d = k
		e = j
		f = 4
		goto a
	}
	l = as
	goto v
w:
	G = 1
	m.StepsLeft = b - 1
	Fn4470(m, k, l, 2133, G)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == G {
		d = k
		e = l
		f = 5
		goto a
	}
	goto x
y:
	ax = *(*int32)(unsafe.Add(a, _consts[50]))
	n = ax
	goto z
A:
	m.StepsLeft = b - 1
	az = Fn9980(m, 25333224, 2)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		d = n
		e = l
		f = 6
		goto a
	}
	o = az
	goto B
C:
	H = 1
	m.StepsLeft = b - 1
	Fn4470(m, n, o, 2134, H)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == H {
		d = n
		e = o
		f = 7
		goto a
	}
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, _consts[50]))
	p = aE
	goto F
G:
	I = 1
	m.StepsLeft = b - 1
	aG = Fn9980(m, 25333480, I)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == I {
		d = p
		e = o
		f = 8
		goto a
	}
	q = aG
	goto H
I:
	J = 1
	m.StepsLeft = b - 1
	Fn4470(m, p, q, 2135, J)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == J {
		d = p
		e = q
		f = 9
		goto a
	}
	goto J
K:
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	r = aL
	goto L
M:
	m.StepsLeft = b - 1
	aN = Fn9980(m, 25333325, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		d = r
		e = q
		f = 10
		goto a
	}
	s = aN
	goto N
O:
	K = 1
	m.StepsLeft = b - 1
	Fn4470(m, r, s, 2136, K)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == K {
		d = r
		e = s
		f = 11
		goto a
	}
	goto P
Q:
	aS = *(*int32)(unsafe.Add(a, _consts[50]))
	t = aS
	goto R
S:
	m.StepsLeft = b - 1
	aU = Fn9980(m, 25329558, 8)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		d = t
		e = s
		f = 12
		goto a
	}
	u = aU
	goto T
U:
	m.StepsLeft = b - 1
	Fn4470(m, t, u, 2137, 2)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		d = t
		e = u
		f = 13
		goto a
	}
	goto V
W:
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	v = aZ
	goto X
Y:
	m.StepsLeft = b - 1
	a1 = Fn9980(m, 25222860, 5)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		d = v
		e = u
		f = 14
		goto a
	}
	y = a1
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4470(m, v, y, 2138, -1)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		d = v
		e = y
		f = 15
		goto a
	}
	goto b
	goto b
}
func Fn4596(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bX, bY, bZ, b0, b1, h, b2, b3, b4, b5, b6, b7, b8, n, aG int32
	var V, W, aH, X, Y, b9, ca, cb, cc, cd, ce, cf, i, cg, aI, Z int32
	var aa, d, ch, aJ, D, ci, cj, ck, cl, cm, w, cn, co, cp, cq, cr int32
	var ab, E, aK, ac, aL, cs, ct, cu, cv, cw, cx, cy, ad, cz, aM, ae int32
	var af, ag, cA, aN, cB, cC, o, cD, aO, cE, cF, aP, ah, cG, aQ, cH int32
	var cI, aR, aS, aT, cJ, cK, cL, cM, cN, cO, x, cP, cQ, cR, aU, cS int32
	var c, cT, aV, aW, cU, aX, aY, aZ, a0, cV, ai, cW, a1, a2, y, cX int32
	var cY, aj, a3, F, a4, z, a5, a6, a7, ak, a8, a9, ba, al, am, G int32
	var j, cZ, c0, bb, c1, H, c2, c3, bc, bd, be, bf, c4, an, c5, bg int32
	var ao, bh, c6, A, c7, c8, c9, B, da, db, bi, bj, bk, bl, dc, ap int32
	var bm, I, dd, aq, de, df, dg, dh, di, ar, dj, dk, dl, k, bn, bo int32
	var dm, dn, do, dp, dq, dr, ds, as, dt, du, bp, at, J, dv, dw, K int32
	var dx, bq, dy, dz, au, dA, dB, L, dC, br, dD, dE, av, dF, bs, bt int32
	var bu, bv, dG, dH, dI, dJ, dK, dL, aw, dM, dN, dO, dP, dQ, dR, N int32
	var dS, O, dT, C, dU, dV, dW, dX, dY, P, dZ, d0, d1, d2, Q, bw int32
	var bx, by, d3, d4, d5, d6, d7, d8, d9, bz, ea, eb, ax, bA, bB, bC int32
	var bD, bE, ec, R, ed, bF, S, bG, T, ee, bH, ef, bI, bJ, bK, bL int32
	var bM, eg, ay, az, eh, bN, aA, ei, ej, ek, el, em, en, eo, ep, U int32
	var eq, er, es, et, bO, eu, aB, e, ev, bP, bQ, aC, aD, ew, ex, ey int32
	var bR, ez, aE, bS, eA, eB, eC, bT, bU, p, eD, eE, f, eF, bV, eG int32
	var eH, aF, eI, bW, eJ, q, r, s, t, u, v, eK, eL, eM, eN, eO int32
	var eP, l, eQ, eR, eS int32
	g = 0
	bX = m.G1
	if bX == 2 {
		goto p
	}
	n = l0
	aG = g
	V = g
	W = g
	aH = g
	X = g
	Y = g
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	i = g
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	aa = aG
	d = aH
u:
	ch = m.G1
	aJ = 0
	if base.B2i32(ch == aJ)|base.B2i32(i == aJ) != 0 {
		goto v
	}
	c = X
w:
	cT = m.G1
	if cT == 0 {
		goto x
	}
	al = aa
	am = V
	G = W
	j = Y
y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	H = am
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	A = al
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	B = G
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	I = H
G:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	N = A
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	O = N
M:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	bO = O
P:
	eu = m.G1
	if eu == 0 {
		goto Q
	}
	aB = bO
	e = I
R:
	ev = m.G1
	if ev == 0 {
		goto S
	}
	aC = aB
	aD = B
T:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	bR = n
V:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	bU = e
X:
	p = bU
b:
	eD = m.G1
	if eD == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = b2
	aG = b8
	V = b7
	W = b3
	aH = b4
	X = b5
	Y = b6
	goto q
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = v
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 28
	m.StepsLeft = b
	return 0
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	i = cf
	goto s
t:
	aI = m.G0
	Z = aI - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	aa = aI
	d = Z
	goto u
v:
	D = 0
	ci = m.G1
	if ci == 2 {
		goto Z
	}
	ab = 25224822
	E = d
	aK = D
	ac = D
	aL = D
aa:
	cs = m.G1
	if cs == 2 {
		goto ab
	}
	ad = D
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	af = aK
	ag = aL
ae:
	cA = m.G1
	aN = 0
	if base.B2i32(cA == aN)|base.B2i32(ad == aN) != 0 {
		goto af
	}
	o = af
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	ah = ac
ai:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(ad == 1) != 0 {
		goto aj
	}
ak:
	cI = m.G1
	if cI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G1
	if cS == 1 {
		q = aa
		r = V
		s = W
		t = X
		u = Y
		v = 0
		goto a
	}
	c = aU
	goto w
Z:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	co = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cn
	E = cr
	aK = co
	ac = cp
	aL = cq
	goto aa
d:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aT
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ag
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aU = 0
	goto c
ab:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	ad = cy
	goto ac
ad:
	aM = m.G0
	ae = aM - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = E
	af = aM
	ag = ae
	goto ae
af:
	m.StepsLeft = b - 1
	cB = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aR = af
		aS = ac
		aT = 0
		goto d
	}
	o = cB
	goto ag
ah:
	aO = o + 16
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cE&32 != 0 {
		goto am
	}
	aP = aO
an:
	ah = aP
	goto ai
am:
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cF
	goto an
aj:
	m.StepsLeft = b - 1
	Fn9396(m, o, ah, ab, E)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cH = m.G1
	if cH == aQ {
		aR = o
		aS = ah
		aT = aQ
		goto d
	}
	goto ak
al:
	m.G0 = ag + 16
	aU = o
	goto c
x:
	aV = 16
	aW = c + aV
	cU = m.G0
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	if aX != 0 {
		ai = aX
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(cU-aV)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		ai = aZ
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	ai = cV
e:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cW&32 != 0 {
		goto ao
	}
	a2 = aW
	y = c + 20
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(ai+316)))
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = cY + a2
	a3 = base.B2i32(uint32(aj-3) <= uint32(y))
	if a3 == 0 {
		goto aq
	}
	a8 = aj
	a9 = y
	ba = a3
ar:
	al = a8
	am = a9
	G = ba
	j = cX
	goto y
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	a2 = a1
	y = a1 + 4
	goto ap
aq:
	F = y
	a4 = aj - y - 3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(z&-33-91) <= 4294967269 {
		goto at
	}
au:
	if uint32(z-91) < 4294967270 {
		goto av
	}
	a5 = z | 32
aw:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a5)
av:
	a6 = 1
	a7 = F + a6
	ak = a4 - a6
	if ak != 0 {
		F = a7
		a4 = ak
		goto as
	}
	a8 = z
	a9 = a7
	ba = ak
	goto ar
at:
	if uint32(z-58) < 4294967286 {
		a5 = 95
		goto aw
	}
	goto au
z:
	m.StepsLeft = b - 1
	c0 = Fn9506(m, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c1 = m.G1
	if c1 == bb {
		q = al
		r = am
		s = G
		t = c
		u = j
		v = bb
		goto a
	}
	H = c0
	goto A
B:
	c3 = m.G0
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	if bc != 0 {
		an = bc
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c3-16)+12)) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	if bf == be {
		an = be
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	an = c4
f:
	*(*int32)(unsafe.Add(a, uint32(an+316))) = 0
	c5 = m.G0
	bg = 16
	ao = c5 - bg
	m.G0 = ao
	m.StepsLeft = b - 1
	bh = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bh
	c6 = *(*int32)(unsafe.Add(a, uint32(bh+76)))
	m.G0 = ao + bg
	A = c6
	goto C
D:
	m.StepsLeft = b - 1
	c8 = Fn7254(m, H)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = A
		r = H
		s = G
		t = c
		u = j
		v = 2
		goto a
	}
	B = c8
	goto E
F:
	db = m.G0
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	if bi != 0 {
		ap = bi
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(db-16)+12)) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if bl == bk {
		ap = bk
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	ap = dc
g:
	bm = ap + 316
	*(*int32)(unsafe.Add(a, uint32(bm))) = j
	I = bm
	goto G
H:
	aq = 0
	de = m.G1
	if de == 2 {
		goto ax
	}
	k = A
	bn = aq
	bo = aq
ay:
	dm = m.G1
	if dm == 2 {
		goto az
	}
	as = aq
aA:
	dt = m.G1
	if dt == 0 {
		goto aB
	}
	at = bn
	J = bo
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	K = at
aE:
	dx = m.G1
	bq = 0
	if base.B2i32(dx == bq)|base.B2i32(as == bq) != 0 {
		goto aF
	}
	au = K
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	L = k
aI:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(as == 1) != 0 {
		goto aJ
	}
aK:
	dE = m.G1
	if dE == 0 {
		goto aL
	}
	av = L
h:
	dF = m.G1
	if dF == 0 {
		goto aM
	}
i:
	dP = m.G1
	if dP == 1 {
		q = A
		r = I
		s = B
		t = c
		u = j
		v = 3
		goto a
	}
	goto I
ax:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)))
	dk = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	k = dj
	bn = dl
	bo = dk
	goto ay
j:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bv
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = J
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto i
az:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	as = ds
	goto aA
aB:
	du = m.G0
	bp = du - 16
	m.G0 = bp
	at = base.B2i32(k == 2)
	J = bp
	goto aC
aD:
	if at != 0 {
		av = k
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, _consts[52]))
	K = dw
	goto aE
aF:
	m.StepsLeft = b - 1
	dy = Fn7630(m, k, K)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bt = k
		bu = K
		bv = 0
		goto j
	}
	au = dy
	goto aG
aH:
	if au != 0 {
		av = k
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, _consts[11]))
	L = dB
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5068(m, L, 25377541, 0)
	a = m.M
	b = m.StepsLeft
	br = 1
	dD = m.G1
	if dD == br {
		bt = L
		bu = au
		bv = br
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	bs = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs+76))) = av
	m.G0 = J + 16
	goto i
J:
	dR = *(*int32)(unsafe.Add(a, _consts[51]))
	N = dR
	goto K
L:
	if N != 0 {
		bO = N
		goto P
	}
	O = d + 8
	goto M
N:
	C = 0
	dU = m.G1
	if dU == 2 {
		goto aN
	}
	Q = O
	bw = C
	bx = C
	by = C
aO:
	d3 = m.G1
	if d3 == 2 {
		goto aP
	}
	bz = C
aQ:
	ea = m.G1
	if ea == 0 {
		goto aR
	}
	bF = C
	S = bw
	bG = bx
	T = by
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
	az = bG
aU:
	eh = m.G1
	bN = 0
	if base.B2i32(eh == bN)|base.B2i32(bz == bN) != 0 {
		goto aV
	}
k:
	ej = m.G1
	if ej == 0 {
		goto aW
	}
l:
	et = m.G1
	if et == 1 {
		q = O
		r = I
		s = B
		t = c
		u = j
		v = 4
		goto a
	}
	goto O
aN:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = dZ
	bw = d2
	bx = d0
	by = d1
	goto aO
aX:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aA
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	goto l
aP:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bz = d9
	goto aQ
aR:
	eb = m.G0
	ax = eb - 16
	m.G0 = ax
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*int32)(unsafe.Add(a, _consts[51]))
	if bB != 0 {
		R = bB
		goto m
	}
	m.StepsLeft = b - 1
	bC = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		R = bD
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	R = ec
m:
	ed = *(*int32)(unsafe.Add(a, uint32(bA+44)))
	bF = base.B2i32(R != ed)
	S = ax
	bG = R
	T = bA
	goto aS
aT:
	if bF == 0 {
		goto aY
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if bJ != 0 {
		ay = bJ
		goto n
	}
	m.StepsLeft = b - 1
	bK = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bK
	bL = 0
	bM = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	if bM == bL {
		ay = bL
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	ay = eg
n:
	az = ay
	goto aU
aY:
	bH = T + 48
	ef = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = ef + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	*(*int32)(unsafe.Add(a, uint32(Q))) = bI
	goto k
aV:
	aA = 0
	m.StepsLeft = b - 1
	Fn11471(m, az, T, aA, aA, Q)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aX
	}
	goto k
aW:
	m.G0 = S + 16
	goto l
Q:
	aB = base.B2i32(1 < uint32(B))
	e = -1
	goto R
S:
	if aB != 0 {
		p = e
		goto b
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bP
	if n == bP {
		p = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if bQ == 0 {
		p = e
		goto b
	}
	aC = bQ
	aD = d + 12
	goto T
U:
	m.StepsLeft = b - 1
	ex = Fn9417(m, aC, n, aD)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		q = aC
		r = e
		s = aD
		t = c
		u = j
		v = 5
		goto a
	}
	bR = ex
	goto V
W:
	if bR == 0 {
		p = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE < 0 {
		p = e
		goto b
	}
	bS = 4
	eA = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(bS)%32))+uint32(_consts[54])))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+68)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB&16777215<<(uint(bS)%32))+uint32(_consts[55])))
	if eC != 0 {
		goto aZ
	}
	bT = -1
a0:
	bU = bT
	goto X
aZ:
	bT = aE
	goto a0
Y:
	eE = *(*int32)(unsafe.Add(a, _consts[51]))
	if eE == 0 {
		goto a1
	}
a2:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
a1:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	eF = *(*int32)(unsafe.Add(a, uint32(f+184)))
	bV = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if eF != bV {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f+188)))
	eH = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if eG != eH {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10086(m, f, bV)
	a = m.M
	b = m.StepsLeft
o:
	aF = f + 48
	eI = *(*int32)(unsafe.Add(a, uint32(aF)))
	bW = eI - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bW
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if eJ == 0 {
		goto a3
	}
a4:
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10068(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto a4
}
func Fn4612(m *base.Module, l0 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, _consts[51]))
	if ao != 0 {
		A = ao
		goto e
	}
	m.StepsLeft = b - 1
	ap = Fn11127(m)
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
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	if aw != 0 {
		V = aw
		goto f
	}
	m.StepsLeft = b - 1
	ax = Fn11127(m)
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
	Fn11471(m, W, C, X, X, z)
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
	bO = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[53]))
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
	bR = Fn9417(m, H, e, G)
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
	bV = Fn4609(m, 28498764, e, r, s)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b0 == 0 {
		goto at
	}
au:
	u = d + 3
	I = aK
	goto D
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(d<<4)+uint32(_consts[54])))
	aI = bY + 68
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bZ | 16777216
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = aJ
	goto as
at:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn10086(m, g, aL)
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
	Fn10068(m, g+40)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[57]))
	J = b7
	goto F
G:
	m.StepsLeft = b - 1
	Fn5068(m, J, 25360705, c)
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
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	K = cc
	L = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, K, 25289901, L)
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
	ci = *(*int32)(unsafe.Add(a, _consts[58]))
	if ac < ci {
		goto ax
	}
	aO = P
ay:
	R = aO
	ad = ac
	goto T
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[54])))
	aO = cj
	goto ay
U:
	m.StepsLeft = b - 1
	Fn4603(m, N, R)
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
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = co
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5068(m, ae, 25251986, 0)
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
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if Y == 27751384 {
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
	Fn5108(m, w, 27751384)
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
	cD = *(*int32)(unsafe.Add(a, _consts[38]))
	au = cD
	goto ar
as:
	m.StepsLeft = b - 1
	cF = Fn3996(m, au, aa)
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
	cT = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ac = 27751764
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
	m.StepsLeft = b - 1
	bi = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bi
	de = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	df = *(*int32)(unsafe.Add(a, uint32(de+12)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+328)))
	az = dg
	aA = ay
	goto aB
aC:
	m.StepsLeft = b - 1
	di = Fn5645(m, az, aw, ax, ac)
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
	ad = 2470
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
	dP = *(*int32)(unsafe.Add(a, _consts[60]))
	aG = dP
	goto aN
aO:
	aH = 0
	m.StepsLeft = b - 1
	dR = Fn11073(m, aG, 3185, aH, aH, ad, aF)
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
	if aJ == 27751764 {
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
	Fn5108(m, K, 27751764)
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
	Fn5638(m, e, y)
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
	Fn5109(m, e, 25219185)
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
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = eC
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5068(m, aL, 25219173, 0)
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
	eR = Fn4016(m, h, an)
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
	fg = Fn4017(m, i, Q)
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
	Fn4000(m, i, ao, Q, aN, aQ)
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
	m.StepsLeft = b - 1
	bU = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bU
	fy = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	m.StepsLeft = b - 1
	fz = Fn10814(m, fy)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + bT
	ap = base.B2i32(fz != 0)
	aq = fw
	goto X
Y:
	m.StepsLeft = b - 1
	fB = Fn8088(m, aq, h, ap)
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
	Fn5109(m, B, 25212647)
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
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = fI
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5068(m, a0, 25212611, 0)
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
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a9
	cK = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	cL = Fn10814(m, cK)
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
	c5 = Fn5988(m, p, J)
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
	db = Fn5988(m, u, aq)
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
	dH = *(*int32)(unsafe.Add(a, _consts[38]))
	R = dH
	goto aI
aJ:
	m.StepsLeft = b - 1
	dJ = Fn3996(m, R, n)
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
	Fn4000(m, j, 0, n, Q, j)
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
	en = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	eo = Fn5787(m, 24)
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
	er = Fn5634(m, w, 8199, 24)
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
	bM = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bM
	Y = bM
	goto a4
a5:
	m.StepsLeft = b - 1
	ew = Fn5633(m, Y, X, 7, 24)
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
	eA = Fn5731(m, 0, 4)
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
	bX = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bX
	eQ = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	eR = Fn10815(m, eQ)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = e9
	goto bo
bp:
	b3 = 0
	m.StepsLeft = b - 1
	fb = Fn8085(m, ab, b3)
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
	fr = *(*int32)(unsafe.Add(a, _consts[62]))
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
	ad = 27751956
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
	cc = Fn11127(m)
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
	fQ = Fn5645(m, aR, aO, aP, ad)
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
	f7 = Fn4974(m, c, s, o)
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
	gb = Fn5011(m, B, l)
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
	gw = Fn10834(m, ag, aY, aZ)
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
	Fn5242(m, a1)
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
	gN = Fn6033(m, C)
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
	gQ = Fn4483(m, 25227029, aj)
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
	Fn5266(m, a5, 6, 10)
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
func Fn5166(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[63]))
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
		D = 28510356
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
	av = 28511836
ag:
	D = av
	goto c
ae:
	D = 28510352
	goto c
ad:
	D = 28510348
	goto c
af:
	av = 28510284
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
	if U == 27752496 {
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
	Fn5108(m, l, 27752496)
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
	if W == 27752496 {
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
	Fn5108(m, V, 27752496)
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
	bp = Fn5187(m, G, X)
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
	bv = Fn5187(m, y, Z)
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
	bB = Fn5187(m, ac, ab)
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
	Fn5109(m, A, 25248325)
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
	Fn5109(m, S, 25248325)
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
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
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
	var bF, bG, aH, gH, gI, gJ, bH, bI, aI, gK, Y, gL, gM, gN, G, Z int64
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
	ce = Fn7439(m, q)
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
	Fn9551(m, o)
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
	Fn5212(m, o)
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
		da = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn5068(m, K, 25238387, a5)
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
	Fn10180(m)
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
	dh = *(*int32)(unsafe.Add(a, _consts[64]))
	ag = dh
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5068(m, ag, 27754448, 0)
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
	dB = Fn6309(m, e, 0)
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
	ak = 2811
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
	dV = Fn10195(m, O, ak, al, bc)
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
	bh = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Q = 25242894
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
	ev = Fn5204(m, Q, aq, ar)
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
	Fn5242(m, at)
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
	bI = aH
	aI = aH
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
	gH = *(*int64)(unsafe.Add(a, uint32(D)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(D)+16))
	gJ = *(*int64)(unsafe.Add(a, uint32(D)+24))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	R = eS
	bo = eT
	bH = gH
	bI = gI
	aI = gJ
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
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bQ
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bR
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
	m.StepsLeft = b - 1
	bp = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = bp
	gK = *(*int64)(unsafe.Add(a, uint32(R)))
	Y = 0
	m.StepsLeft = b - 1
	Fn12749(m, u+16, gK, Y, 1000000000, Y)
	a = m.M
	b = m.StepsLeft
	gL = *(*int64)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = b - 1
	Fn12749(m, u, gL, Y, 1000, Y)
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
	gO = Fn10134(m)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bP = G
		bQ = Z
		bR = aI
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
	e8 = Fn10178(m, aw, aL, 2)
	a = m.M
	b = m.StepsLeft
	br = 1
	e9 = m.G1
	if e9 == br {
		bP = aL
		bQ = bO
		bR = aa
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
		fD = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn5068(m, U, 25238387, bx)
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
	Fn10180(m)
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
	fK = *(*int32)(unsafe.Add(a, _consts[64]))
	ay = fK
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5068(m, ay, 27754448, 0)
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
	aC = 2811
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
	gh = Fn10195(m, X, aC, aD, bC)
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
func Fn5713(m *base.Module, l0 int32, l1 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[51]))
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
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	p = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
	if bf == 0 {
		goto Q
	}
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bh + 616
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bi != 0 {
		ap = ao
		goto N
	}
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	Fn5698(m, q, g)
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
func Fn5739(m *base.Module, l0 int32, l1 int32) {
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
func Fn5820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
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
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	R = *(*int32)(unsafe.Add(a, _consts[49]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a1 == 0 {
		goto U
	}
	goto N
O:
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = a3 + 616
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a4 != 0 {
		aj = ai
		goto R
	}
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bc = Fn5821(m, j, e, b)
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
	Fn5822(m, j, e, b, E)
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
	bn = Fn12683(m, b, H, G, 4, 2824)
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
	W = 25224074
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4452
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
	bV = Fn9394(m, Y, W, J)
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
	cd = Fn5821(m, j, s, b)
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
	Fn5822(m, j, s, b, ac)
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
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, al, am, an, ao, ap, c, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, d, r, s, C, D, E, F, G, H, I, J int32
	var K, L, N, aE, aF, aG, aH, aI, aJ, aK, O, aL, P, aM, j, Q int32
	var k, l, n, t, u, v, w, x, o, p, aN, aO, g, R, S, T int32
	var U, aP, aQ, aR, aS, V, aT, W, i, X, aU, aV, h, aW, Y, aX int32
	var aY, y, z, aZ, Z, q, a0, a1, aa, a2, ab, a3, ac, ad, a4, ae int32
	var af, a5, A, B, ag, ah, a6, a7, ai, aj, ak, a8, a9, ba, bb, bc int32
	var bd, be, e, bf, bg, bh int32
	var bi int64
	f = 0
	al = m.G1
	if al == 2 {
		goto b
	}
	d = l0
	r = l1
	s = l2
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
	I = f
	J = f
	K = f
	L = f
	N = f
c:
	aE = m.G1
	if aE == 2 {
		goto d
	}
	O = f
e:
	aL = m.G1
	if aL == 0 {
		goto f
	}
	j = D
	Q = E
	k = F
	l = G
	n = H
	t = I
	u = J
	v = K
	w = L
	x = N
g:
	o = C
	p = Q
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto h
	}
	h = o
i:
	aW = m.G1
	Y = 0
	if base.B2i32(aW == Y)|base.B2i32(O == Y) != 0 {
		goto j
	}
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	aa = h
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	ac = aa
o:
	ad = ac
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	aj = ad
r:
	ak = aj
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 56
	ap = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aq
	r = aD
	s = ar
	C = as
	D = at
	E = au
	F = av
	G = aw
	H = ax
	I = ay
	J = az
	K = aA
	L = aB
	N = aC
	goto c
u:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = x
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 56
	m.StepsLeft = b
	return 0
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto e
f:
	P = d + 504
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	j = d + 488
	Q = 0
	k = d + 480
	l = d + 484
	n = d + 496
	t = d + 776
	u = P
	v = aM
	w = d + 492
	x = d + 780
	goto g
h:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	g = aO
	R = o
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		ad = R
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S == 1 {
		goto w
	}
	V = S - 1
	aT = *(*int32)(unsafe.Add(a, uint32(V<<2+g)))
	W = g
	i = aT
	X = V
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if i == 10 {
		g = W
		R = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aV = int32(uint32(aU)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aV)
	h = i
	goto i
w:
	T = g + 2000
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aP
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	W = U
	i = aQ
	X = aS
	goto x
j:
	m.StepsLeft = b - 1
	Fn5809(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto u
	}
	goto k
l:
	y = p + 1
	if r == 0 {
		o = h
		p = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bi = *(*int64)(unsafe.Add(a, uint32(z+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	Z = base.I32_wrap_i64(int64(uint64(bi*base.I64_extend_i32_u(h-aZ)) >> 48))
	q = z + int32(uint32(Z)>>3)&8188 + 828
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 & base.I32_rotl(int32(-2), Z)
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a1+(y-v)) <= uint32(s) {
		o = q
		p = y
		goto a
	}
	aa = q
	goto m
n:
	ab = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if a3 != 0 {
		ak = ab
		goto s
	}
	ac = ab
	goto o
q:
	ae = 1
	af = d + 500
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	A = d + 496
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(int32(uint32(B)>>(uint(ae)%32))) < uint32(a5) {
		goto y
	}
	ai = B
z:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	aj = ae
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = B - 1
	ag = d + 484
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah+2000)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	m.StepsLeft = b - 1
	Fn12728(m, ah)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = a7
	goto z
t:
	m.StepsLeft = b
	return ak
}
func Fn6127(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var r, B, S, an, C, ao, D, E, F, a7, a8, a9, ba, bb, bc, bd int32
	var n, be, bf, T, ap, bg, U, aq, bh, bi, G, g, bj, bk, V, ar int32
	var bl, as, bm, bn, H, at, au, av, bo, aw, ax, I, W, bp, ay, J int32
	var bq, br, bs, bt, bu, o, bv, bw, bx, by, bz, bA, K, X, Y, Z int32
	var aa, az, bB, bC, bD, bE, bF, bG, bH, aA, bI, bJ, ab, bK, aB, bL int32
	var bM, aC, bN, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW, aD, bX, ac int32
	var bY, aE, ad, ae, bZ, af, b0, b1, aF, b2, c, b3, ag, aG, j, aH int32
	var l, d, aI, k, aJ, h, b4, L, b5, b6, b7, b8, aK, aL, aM, b9 int32
	var N, ah, ca, cb, cc, q, cd, O, ce, cf, cg, aN, aO, P, ch, ci int32
	var cj, Q, ck, cl, cm, aP, cn, aQ, co, R, ai, cp, cq, cr, aR, cs int32
	var aS, aj, ak, al, ct, am, cu, s, t, u, v, w, x, y, z, A int32
	var cv, cw, cx, cy, cz, cA, i, cB, cC, cD int32
	e = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	r = l0
	B = e
	S = e
	an = e
	C = e
	ao = e
	D = e
	E = e
	F = e
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	n = e
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	G = an
	g = ao
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	I = S
	W = G
m:
	bp = m.G1
	ay = 0
	if base.B2i32(bp == ay)|base.B2i32(n == ay) != 0 {
		goto n
	}
	ac = r
o:
	bY = m.G1
	if bY == 0 {
		am = ac
		goto b
	}
	aE = ac
	ad = I
	ae = W
p:
	bZ = m.G1
	if bZ != 0 {
		goto q
	}
	af = 0
r:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	c = D
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	aG = ad
	j = ae
	aH = E
	l = F
v:
	d = af
	aI = B
	k = aG
	aJ = C
	h = aH
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	N = aI
	ah = aJ
y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	q = N
A:
	cd = m.G1
	if cd != 0 {
		goto B
	}
	O = base.B2i32(q == 2)
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	P = O
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	Q = q
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	R = Q
	ai = P
I:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
	aR = R
K:
	cs = m.G1
	if cs != 0 {
		goto L
	}
	aS = h + 1
M:
	aj = aR
	ak = ai
	al = aS
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	am = d
b:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 36
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = aY
	B = a6
	S = a0
	an = aZ
	C = a1
	ao = a2
	D = a3
	E = a4
	F = a5
	goto g
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 36
	m.StepsLeft = b
	return 0
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto i
j:
	bf = m.G0
	T = 16
	ap = bf - T
	m.G0 = ap
	bg = m.G0
	U = bg - T
	m.G0 = U
	m.StepsLeft = b - 1
	aq = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aq
	bh = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	bi = Fn10815(m, bh)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + T
	G = base.B2i32(bi != 0)
	g = ap
	goto k
l:
	if G != 0 {
		aE = r
		ad = S
		ae = G
		goto p
	}
	bk = m.G0
	V = bk - 16
	m.G0 = V
	m.StepsLeft = b - 1
	ar = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ar
	bl = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	as = Fn10839(m, bl)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto P
	}
	H = 0
Q:
	m.G0 = V + 16
	at = 0
	au = base.B2i32(H&1 == at)
	if au == at {
		goto R
	}
	m.StepsLeft = b - 1
	bo = Fn9988(m, H)
	a = m.M
	b = m.StepsLeft
	aw = au
	ax = bo
S:
	I = ax
	W = aw
	goto m
P:
	bm = *(*int32)(unsafe.Add(a, uint32(as+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+32)))
	H = bn
	goto Q
R:
	av = H << 8
	aw = av
	ax = av | 14
	goto S
n:
	J = 0
	bq = m.G1
	if bq == 2 {
		goto T
	}
	K = r
	X = I
	Y = J
	Z = J
	aa = 3066
	az = J
U:
	bB = m.G1
	if bB == 2 {
		goto V
	}
	aA = J
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	ab = az
Y:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(aA == aB) != 0 {
		goto Z
	}
	aC = K
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		s = r
		t = B
		u = I
		v = W
		w = C
		x = D
		y = E
		z = F
		A = 0
		goto a
	}
	ac = aD
	goto o
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = bv
	X = bw
	Y = bx
	Z = by
	aa = bz
	az = bA
	goto U
ac:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	aD = 0
	goto d
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aA = bH
	goto W
X:
	m.StepsLeft = b - 1
	bJ = Fn5279(m)
	a = m.M
	b = m.StepsLeft
	ab = bJ
	goto Y
Z:
	m.StepsLeft = b - 1
	bL = Fn4902(m, K, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ac
	}
	aC = bL
	goto aa
ab:
	aD = aC
	goto d
q:
	af = aE
	goto r
s:
	m.StepsLeft = b - 1
	b1 = Fn6056(m, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b2 = m.G1
	if b2 == aF {
		s = af
		t = B
		u = ad
		v = ae
		w = C
		x = D
		y = E
		z = F
		A = aF
		goto a
	}
	c = b1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ag
	aG = ag
	j = c + 12
	aH = ag
	l = c + 20
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		goto ad
	}
	b7 = base.B2i32(uint32(k) < uint32(int32(uint32(L)>>15)&127))
	if uint32(k) < uint32(int32(uint32(L)>>15)&127) {
		aL = j
		aM = b7
		goto e
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	b8 = *(*int32)(unsafe.Add(a, _consts[69]))
	if h != 0 {
		goto af
	}
	aK = 2
ag:
	am = aK
	goto b
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(d+aL)))
	N = b9
	ah = aM
	goto y
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b5 <= k {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = b6
	aM = L
	goto e
af:
	aK = b8
	goto ag
z:
	m.StepsLeft = b - 1
	cb = Fn6113(m, d, N)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		s = d
		t = N
		u = k
		v = j
		w = ah
		x = c
		y = h
		z = l
		A = 2
		goto a
	}
	q = cb
	goto A
B:
	O = ah
	goto C
D:
	if O != 0 {
		aj = q
		ak = O
		al = h
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cf&32 != 0 {
		goto ah
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = cg
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+d)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	P = aO
	goto E
ah:
	aN = j
	goto ai
F:
	m.StepsLeft = b - 1
	ci = Fn11069(m, 2, g)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		s = d
		t = q
		u = k
		v = j
		w = P
		x = c
		y = h
		z = l
		A = 3
		goto a
	}
	Q = ci
	goto G
H:
	cl = base.B2i32(Q&-3 == 0)
	if Q&-3 == 0 {
		aj = cl
		ak = P
		al = h
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aP = cm & 32
	if aP != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = cn
ak:
	co = *(*int32)(unsafe.Add(a, uint32(aQ+d)))
	R = co
	ai = aP
	goto I
aj:
	aQ = j
	goto ak
J:
	m.StepsLeft = b - 1
	cq = Fn6187(m, R)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		s = d
		t = R
		u = k
		v = j
		w = ai
		x = c
		y = h
		z = l
		A = 4
		goto a
	}
	aR = cq
	goto K
L:
	aS = h
	goto M
N:
	d = d + 4
	aI = aj
	k = k + 1
	aJ = ak
	h = al
	goto w
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return am
}
func Fn6128(m *base.Module, l0 int32) int32 {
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
	aH = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	bT = Fn10815(m, bS)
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
	aI = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aI
	bW = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aJ = Fn10839(m, bW)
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
	bZ = Fn9988(m, S)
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
	ap = 3066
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
	ck = Fn5279(m)
	a = m.M
	b = m.StepsLeft
	aq = ck
	goto ad
ae:
	m.StepsLeft = b - 1
	cm = Fn4902(m, V, am, an, ao, ap, aq)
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
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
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
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	aZ = Fn11127(m)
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
	c1 = Fn5631(m, L, r, aa, a2, ab, au)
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
	Fn5632(m, j)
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
	dm = Fn6056(m, 0)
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
	dv = Fn6113(m, i, e)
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
	dA = Fn11069(m, 2, g)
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
	dE = Fn6022(m, h, e, n)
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
func Fn6129(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var r, B, R, an, C, ao, D, E, F, a8, a9, ba, bb, bc, bd, be int32
	var n, bf, bg, S, ap, bh, T, aq, bi, bj, G, g, bk, bl, U, ar int32
	var bm, as, bn, bo, H, at, au, av, bp, aw, ax, I, V, bq, ay, J int32
	var br, bs, bt, bu, bv, o, bw, bx, by, bz, bA, bB, K, W, X, Y int32
	var Z, az, bC, bD, bE, bF, bG, bH, bI, aA, bJ, bK, aa, bL, aB, bM int32
	var bN, aC, bO, bP, bQ, bR, bS, bT, bU, p, bV, bW, bX, aD, bY, ab int32
	var bZ, aE, ac, ad, b0, ae, b1, b2, aF, b3, c, b4, af, aG, j, aH int32
	var l, d, aI, k, aJ, h, b5, L, b6, b7, b8, b9, aK, aL, aM, ca int32
	var N, ag, cb, cc, cd, q, ce, O, cf, cg, ch, aN, aO, P, ci, cj int32
	var ck, ah, cl, aP, cm, aQ, cn, aR, co, Q, ai, cp, cq, cr, aS, cs int32
	var aT, aj, ak, al, ct, am, cu, s, t, u, v, w, x, y, z, A int32
	var cv, cw, cx, cy, cz, cA, i, cB, cC, cD int32
	e = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	r = l0
	B = e
	R = e
	an = e
	C = e
	ao = e
	D = e
	E = e
	F = e
g:
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	n = e
i:
	bf = m.G1
	if bf == 0 {
		goto j
	}
	G = an
	g = ao
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	I = R
	V = G
m:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(n == ay) != 0 {
		goto n
	}
	ab = r
o:
	bZ = m.G1
	if bZ == 0 {
		am = ab
		goto b
	}
	aE = ab
	ac = I
	ad = V
p:
	b0 = m.G1
	if b0 != 0 {
		goto q
	}
	ae = 0
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	c = D
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	aG = ac
	j = ad
	aH = E
	l = F
v:
	d = ae
	aI = B
	k = aG
	aJ = C
	h = aH
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	N = aI
	ag = aJ
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	q = N
A:
	ce = m.G1
	if ce != 0 {
		goto B
	}
	O = base.B2i32(q == 2)
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	P = O
E:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	ah = q
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	Q = ah
	ai = P
I:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
	aS = Q
K:
	cs = m.G1
	if cs != 0 {
		goto L
	}
	aT = h + 1
M:
	aj = aS
	ak = ai
	al = aT
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	am = d
b:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = aZ
	B = a7
	R = a1
	an = a0
	C = a2
	ao = a3
	D = a4
	E = a5
	F = a6
	goto g
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 36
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
	n = be
	goto i
j:
	bg = m.G0
	S = 16
	ap = bg - S
	m.G0 = ap
	bh = m.G0
	T = bh - S
	m.G0 = T
	m.StepsLeft = b - 1
	aq = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	bj = Fn10815(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + S
	G = base.B2i32(bj != 0)
	g = ap
	goto k
l:
	if G != 0 {
		aE = r
		ac = R
		ad = G
		goto p
	}
	bl = m.G0
	U = bl - 16
	m.G0 = U
	m.StepsLeft = b - 1
	ar = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	bm = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	as = Fn10839(m, bm)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto P
	}
	H = 0
Q:
	m.G0 = U + 16
	at = 0
	au = base.B2i32(H&1 == at)
	if au == at {
		goto R
	}
	m.StepsLeft = b - 1
	bp = Fn9988(m, H)
	a = m.M
	b = m.StepsLeft
	aw = au
	ax = bp
S:
	I = ax
	V = aw
	goto m
P:
	bn = *(*int32)(unsafe.Add(a, uint32(as+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	H = bo
	goto Q
R:
	av = H << 8
	aw = av
	ax = av | 14
	goto S
n:
	J = 0
	br = m.G1
	if br == 2 {
		goto T
	}
	K = r
	W = I
	X = J
	Y = J
	Z = 3066
	az = J
U:
	bC = m.G1
	if bC == 2 {
		goto V
	}
	aA = J
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	aa = az
Y:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(aA == aB) != 0 {
		goto Z
	}
	aC = K
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		s = r
		t = B
		u = I
		v = V
		w = C
		x = D
		y = E
		z = F
		A = 0
		goto a
	}
	ab = aD
	goto o
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = bw
	W = bx
	X = by
	Y = bz
	Z = bA
	az = bB
	goto U
ac:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aa
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aD = 0
	goto d
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aA = bI
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn5279(m)
	a = m.M
	b = m.StepsLeft
	aa = bK
	goto Y
Z:
	m.StepsLeft = b - 1
	bM = Fn4902(m, K, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ac
	}
	aC = bM
	goto aa
ab:
	aD = aC
	goto d
q:
	ae = aE
	goto r
s:
	m.StepsLeft = b - 1
	b2 = Fn6056(m, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		s = ae
		t = B
		u = ac
		v = ad
		w = C
		x = D
		y = E
		z = F
		A = aF
		goto a
	}
	c = b2
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = af
	aG = af
	j = c + 12
	aH = af
	l = c + 20
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		goto ad
	}
	b8 = base.B2i32(uint32(k) < uint32(int32(uint32(L)>>15)&127))
	if uint32(k) < uint32(int32(uint32(L)>>15)&127) {
		aL = j
		aM = b8
		goto e
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	b9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if h != 0 {
		goto af
	}
	aK = 2
ag:
	am = aK
	goto b
e:
	ca = *(*int32)(unsafe.Add(a, uint32(d+aL)))
	N = ca
	ag = aM
	goto y
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b6 <= k {
		goto ae
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = b7
	aM = L
	goto e
af:
	aK = b9
	goto ag
z:
	m.StepsLeft = b - 1
	cc = Fn6113(m, d, N)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		s = d
		t = N
		u = k
		v = j
		w = ag
		x = c
		y = h
		z = l
		A = 2
		goto a
	}
	q = cc
	goto A
B:
	O = ag
	goto C
D:
	if O != 0 {
		aj = q
		ak = O
		al = h
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cg&32 != 0 {
		goto ah
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = ch
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+d)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	P = aO
	goto E
ah:
	aN = j
	goto ai
F:
	m.StepsLeft = b - 1
	cj = Fn11069(m, 2, g)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		s = d
		t = q
		u = k
		v = j
		w = P
		x = c
		y = h
		z = l
		A = 3
		goto a
	}
	ah = cj
	goto G
H:
	aP = ah & -3
	if aP != 0 {
		aj = aP
		ak = P
		al = h
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aQ = cm & 32
	if aQ != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = cn
ak:
	co = *(*int32)(unsafe.Add(a, uint32(aR+d)))
	Q = co
	ai = aQ
	goto I
aj:
	aR = j
	goto ak
J:
	m.StepsLeft = b - 1
	cq = Fn6187(m, Q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		s = d
		t = Q
		u = k
		v = j
		w = ai
		x = c
		y = h
		z = l
		A = 4
		goto a
	}
	aS = cq
	goto K
L:
	aT = h
	goto M
N:
	d = d + 4
	aI = aj
	k = k + 1
	aJ = ak
	h = al
	goto w
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return am
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dB = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aN = 25221192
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
	dW = Fn5432(m, H)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	bO = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bO
	ab = dZ
	ac = bO
	goto aF
aG:
	m.StepsLeft = b - 1
	d1 = Fn5630(m, ac, ab, 11, 1610612736, 0, 16)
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
	d6 = Fn6354(m, I, aR, aN)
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
	ek = *(*int32)(unsafe.Add(a, _consts[71]))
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
	en = Fn9980(m, 25251350, 12)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = aV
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
	eJ = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	aX = Fn4026(m, eJ, aW)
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
	Fn5098(m, 25184023, K)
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
	af = 25349219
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
	ff = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = ff
	goto bc
bd:
	b8 = 0
	m.StepsLeft = b - 1
	fh = Fn9538(m, a2, af, a1, b8)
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
	fw = Fn10868(m, c, A, 2, z)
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
	fO = Fn8007(m)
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
	fR = Fn5644(m, 0, 16, 27866044)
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
	if bd == 27866044 {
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
	Fn5108(m, aj, 27866044)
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
	gz = Fn8008(m, gy, ba, bb)
	a = m.M
	b = m.StepsLeft
	cw = r
	goto p
bL:
	cr = cq
	goto bM
bH:
	m.StepsLeft = b - 1
	Fn5109(m, r, 25217350)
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
	if bf == 27866044 {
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
	Fn5108(m, R, 27866044)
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
	Fn8009(m, ap)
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
	Fn5109(m, S, 25217350)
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
	if bn == 27866044 {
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
	Fn5108(m, au, 27866044)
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
	Fn8010(m, hW)
	a = m.M
	b = m.StepsLeft
	goto s
cy:
	cP = cO
	goto cz
cu:
	m.StepsLeft = b - 1
	Fn5109(m, u, 25217350)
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
	if bq == 27866044 {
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
	Fn5108(m, W, 27866044)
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
	Fn8011(m, az)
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
	Fn5109(m, X, 25217350)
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
	iU = Fn9128(m, q, 2, c, c5)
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
	jg = Fn6340(m, aF)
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
	Fn8222(m)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = bA
	bC = jl
	bD = aG + 12
	goto db
dc:
	m.StepsLeft = b - 1
	jn = Fn8225(m, bC, bD, 0)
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
	jC = Fn6229(m, aC)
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
func Fn6269(m *base.Module, l0 int32, l1 int32) int32 {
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
	cG = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	cH = Fn5787(m, 24)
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
	cK = Fn5634(m, K, 8199, 24)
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
	ba = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ba
	Y = ba
	goto am
an:
	m.StepsLeft = b - 1
	cP = Fn5633(m, Y, X, 7, 24)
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
	cT = Fn5731(m, 0, 4)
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
	dc = *(*int32)(unsafe.Add(a, _consts[73]))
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
	ab = 27753900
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
	bt = Fn11127(m)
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
	dB = Fn5645(m, aJ, aG, aH, ab)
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
	if ae == 27753900 {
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
	Fn5108(m, ac, 27753900)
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
	dX = Fn4016(m, g, ag)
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
	aW = 25297000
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
	Fn5096(m, aW, am)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aW
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5099(m)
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
	Fn5109(m, Q, 25275377)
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
func Fn6311(m *base.Module, l0 int32) int32 {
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
	Fn9551(m, e)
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
	Fn6293(m, c)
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
	be = Fn6312(m, c)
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
	bj = Fn6313(m, c, 262144)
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
	Fn5212(m, o)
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
	br = *(*int32)(unsafe.Add(a, _consts[64]))
	z = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5068(m, z, 25238387, 0)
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
	az = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = az
	U = az
	V = T
	goto au
av:
	m.StepsLeft = b - 1
	Fn10179(m, U)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
	C = b0
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5068(m, C, 27754448, 0)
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
	aG = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aG
	Z = aG
	aa = Y
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn10179(m, Z)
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
	cz = *(*int32)(unsafe.Add(a, _consts[64]))
	F = cz
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5068(m, F, 27754448, 0)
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
	Fn5266(m, ac, 6, 10)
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
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bD, bE, bF, bG, bH, s, bI, bJ, bK, bL, bM, bN, y, c, d int32
	var aU, Z, I, bO, bP, bQ, bR, bS, bT, bU, e, bV, aa, bW, aV, bX int32
	var bY, bZ, aW, ab, aX, b0, b1, J, K, b2, aY, L, b3, b4, b5, b6 int32
	var b7, n, b8, b9, ca, cb, cc, cd, ce, cf, ac, ad, ae, af, ag, aZ int32
	var a0, a1, cg, ch, ci, cj, ck, cl, cm, a2, cn, co, ah, ai, cp, cq int32
	var a3, N, aj, ak, al, cr, a4, cs, ct, a5, cu, cv, cw, cx, cy, cz int32
	var cA, o, cB, cC, cD, a6, cE, am, cF, p, a7, an, cG, O, cH, cI int32
	var cJ, a8, ao, a9, cK, cL, z, A, P, cM, cN, ap, cO, cP, cQ, cR int32
	var cS, ba, cT, cU, t, bb, cV, cW, cX, cY, cZ, c0, c1, aq, c2, bc int32
	var Q, bd, c3, R, c4, be, c5, c6, ar, c7, B, bf, c8, c9, as, da int32
	var db, bg, dc, bh, dd, bi, bj, bk, de, df, dg, dh, di, dj, bl, dk int32
	var dl, dm, at, bm, dn, S, do, bn, u, f, dp, T, dq, U, bo, au int32
	var dr, V, q, v, r, ds, bp, dt, du, dv, C, dw, W, dx, dy, dz int32
	var w, D, E, F, G, dA, bq, dB, dC, dD, dE, dF, av, dG, dH, dI int32
	var X, aw, ax, dJ, dK, dL, dM, dN, dO, dP, ay, dQ, br, dR, dS, az int32
	var dT, bs, dU, dV, bt, bu, dW, dX, dY, dZ, d0, d1, aA, d2, d3, d4 int32
	var d5, d6, aB, aC, aD, aE, aF, d7, d8, d9, bv, aG, aH, aI, aJ, ea int32
	var eb, Y, ec, ed, ee, aK, aL, aM, aN, aO, ef, aP, eg, eh, ei, ej int32
	var ek, bw, el, em, bx, by, en, eo, ep, eq, er, es, et, bz, eu, ev int32
	var aQ, bA, aR, aS, ew, bB, ex, ey, ez, eA, eB, eC, eD, eE, bC, eF int32
	var eG, eH, eI, eJ, eK, aT, eL, eM, eN, g, h, i, j, k, l, eO int32
	var eP, eQ, eR, eS, eT, x, eU, eV, eW int32
	H = 0
	bD = m.G1
	if bD == 2 {
		goto j
	}
	y = l0
	c = l1
	d = l2
	aU = H
	Z = H
	I = H
k:
	bO = m.G1
	if bO == 2 {
		goto l
	}
	e = H
m:
	bV = m.G1
	if bV != 0 {
		goto n
	}
	aa = base.B2i32(d == 0)
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	J = aa
	K = Z
q:
	b2 = m.G1
	aY = 0
	if base.B2i32(b2 == aY)|base.B2i32(e == aY) != 0 {
		goto r
	}
	am = y
s:
	cF = m.G1
	if cF == 0 {
		goto t
	}
	p = am
	a7 = J
	an = K
u:
	cG = m.G1
	if cG != 0 {
		goto v
	}
	O = base.B2i32(p <= 0)
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	z = O
	A = an
	P = I
y:
	cM = m.G1
	if cM|P == 0 {
		goto z
	}
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	S = P
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	u = p
	f = S
d:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	V = u
	q = c
	v = z
	r = A
E:
	ds = m.G1
	if V != 0 {
		goto F
	}
	bp = 1
G:
	if bp != 0 {
		goto H
	}
I:
	dv = m.G1
	if dv == 0 {
		goto J
	}
	W = V
K:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	dz = m.G1
	if dz == 0 {
		goto N
	}
	w = W
	D = q
	E = v
	F = r
	G = f
b:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	aB = w
	aC = D
	aD = E
	aE = F
	aF = G
R:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	bv = aB
	aG = aC
	aH = aD
	aI = aE
	aJ = aF
V:
	ea = m.G1
	if ea == 0 {
		goto W
	}
	Y = bv
X:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	aK = Y
	aL = aG
	aM = aH
	aN = aI
	aO = aJ
ab:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	eJ = m.G1
	if eJ == 0 {
		goto ae
	}
	aT = aK
af:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	eN = m.G1
	if eN == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = bI
	c = bN
	d = bJ
	aU = bK
	Z = bL
	I = bM
	goto k
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = l
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = k
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 24
	m.StepsLeft = b
	return 0
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto m
n:
	aa = aU
	goto o
p:
	if aa != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(aV&31 == 11)
	if aV&31 == 11 {
		p = y
		a7 = bX
		an = Z
		goto u
	}
e:
	bY = *(*int32)(unsafe.Add(a, _consts[74]))
	bZ = m.G0
	aW = 16
	ab = bZ - aW
	m.G0 = ab
	m.StepsLeft = b - 1
	aX = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aX
	b0 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	b1 = Fn10814(m, b0)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aW
	J = bY
	K = base.B2i32(b1 != 0)
	goto q
r:
	L = 0
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	ac = d
	ad = J
	ae = y
	af = c
	ag = K
	aZ = L
	a0 = L
	a1 = L
ak:
	cg = m.G1
	if cg == 2 {
		goto al
	}
	a2 = L
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	N = ag
	aj = aZ
	ak = a0
	al = a1
ao:
	cr = m.G1
	a4 = 0
	if base.B2i32(cr == a4)|base.B2i32(a2 == a4) != 0 {
		goto ap
	}
	a5 = N
aq:
	cu = m.G1
	if cu == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cE = m.G1
	if cE == 1 {
		g = y
		h = c
		i = J
		j = K
		k = I
		l = 0
		goto a
	}
	am = a6
	goto s
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 32
	b7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ac = b8
	ad = b9
	ae = ca
	af = cb
	ag = cc
	aZ = cf
	a0 = cd
	a1 = ce
	goto ak
as:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aj
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 32
	a6 = 0
	goto f
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a2 = cm
	goto am
an:
	co = m.G0
	ah = co - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	cp = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	if ag != 0 {
		goto at
	}
	a3 = 1
au:
	N = a3
	aj = cq
	ak = ah
	al = ai
	goto ao
at:
	a3 = 4
	goto au
ap:
	m.StepsLeft = b - 1
	cs = Fn11055(m, al, ac, ad, ae, af, N, aj)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto as
	}
	a5 = cs
	goto aq
ar:
	m.G0 = ak + 16
	a6 = a5
	goto f
t:
	m.StepsLeft = b
	return am
v:
	O = a7
	goto w
x:
	if O != 0 {
		w = p
		D = c
		E = O
		F = an
		G = I
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p<<2+c-4)))
	cJ = m.G0
	a8 = 16
	ao = cJ - a8
	m.G0 = ao
	m.StepsLeft = b - 1
	a9 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a9
	cK = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	cL = Fn10814(m, cK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + a8
	z = cI
	A = 2
	P = cL
	goto y
z:
	u = p
	f = 2
	goto d
A:
	ap = 0
	cO = m.G1
	if cO == 2 {
		goto av
	}
	t = z
	bb = ap
aw:
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	aq = ap
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	Q = bb
	bd = ap
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	R = Q
aC:
	c4 = m.G1
	be = 0
	if base.B2i32(c4 == be)|base.B2i32(aq == be) != 0 {
		goto aD
	}
	ar = t
aE:
	c7 = m.G1
	if c7 == 0 {
		goto aF
	}
	B = ar
	bf = R
aG:
	c8 = m.G1
	if c8 == 0 {
		goto aH
	}
	as = bf
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aq == 1) != 0 {
		goto aJ
	}
	bh = B
aK:
	dd = m.G1
	if dd == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = 1
	dn = m.G1
	if dn == bm {
		g = p
		h = c
		i = z
		j = A
		k = P
		l = bm
		goto a
	}
	S = at
	goto B
av:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	t = cT
	bb = cU
	goto aw
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bk
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	at = 0
	goto c
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aq = c1
	goto ay
az:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = bc
	bd = bc & 32768
	goto aA
aB:
	if bd != 0 {
		B = t
		bf = Q
		goto aG
	}
	R = int32(uint32(Q)>>16) & 15
	goto aC
aD:
	m.StepsLeft = b - 1
	c5 = Fn5988(m, t, R)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bi = t
		bj = R
		bk = 0
		goto g
	}
	ar = c5
	goto aE
aF:
	at = ar
	goto c
aH:
	c9 = *(*int32)(unsafe.Add(a, uint32(B+28)))
	as = c9
	goto aI
aJ:
	m.StepsLeft = b - 1
	db = Fn5988(m, B, as)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dc = m.G1
	if dc == bg {
		bi = B
		bj = as
		bk = bg
		goto g
	}
	bh = db
	goto aK
aL:
	at = bh
	goto c
C:
	bn = p - 1
	if bn != 0 {
		u = bn
		f = S
		goto d
	}
	w = 0
	D = c
	E = z
	F = A
	G = S
	goto b
D:
	T = 1
	if 2 <= uint32(u) {
		goto aM
	}
	U = A
	bo = T
aN:
	if bo != u {
		w = u
		D = c
		E = T
		F = U
		G = f
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au&2048 != 0 {
		aB = au
		aC = c
		aD = T
		aE = U
		aF = f
		goto R
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	V = base.B2i32(au&16415 != 16389)
	q = dr
	v = T
	r = U
	goto E
aM:
	dq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = dq
	bo = 2
	goto aN
F:
	bp = ds
	goto G
H:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 2) != 0 {
		goto aO
	}
aP:
	goto I
aO:
	m.StepsLeft = b - 1
	Fn9551(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = V
		h = q
		i = v
		j = r
		k = f
		l = 2
		goto a
	}
	goto aP
J:
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if C == 0 {
		bv = C
		aG = q
		aH = v
		aI = r
		aJ = f
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dw < 0 {
		aK = C
		aL = q
		aM = v
		aN = r
		aO = f
		goto ab
	}
	W = C
	goto K
L:
	m.StepsLeft = b - 1
	Fn6393(m, W, q, r, f)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = W
		h = q
		i = v
		j = r
		k = f
		l = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return d
O:
	bq = 2
	dB = m.G1
	if dB == bq {
		goto aQ
	}
	X = w
	aw = 1
	ax = bq
aR:
	dJ = m.G1
	if dJ == 2 {
		goto aS
	}
	ay = 0
aT:
	dQ = m.G1
	br = 0
	if base.B2i32(dQ == br)|base.B2i32(ay == br) != 0 {
		goto aU
	}
	az = X
aV:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ay == 1) != 0 {
		goto aW
	}
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
aZ:
	d5 = m.G1
	if d5 == 1 {
		g = w
		h = D
		i = E
		j = F
		k = G
		l = 4
		goto a
	}
	goto P
aQ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	dH = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(av)+8))
	X = dG
	aw = dH
	ax = dI
	goto aR
h:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bu
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto aZ
aS:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ay = dP
	goto aT
aU:
	m.StepsLeft = b - 1
	dR = Fn10834(m, X, aw, ax)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bt = X
		bu = 0
		goto h
	}
	az = dR
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5242(m, az)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dU = m.G1
	if dU == bs {
		bt = az
		bu = bs
		goto h
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5212(m, d)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = aB
		h = aC
		i = aD
		j = aE
		k = aF
		l = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eb = *(*int32)(unsafe.Add(a, _consts[64]))
	Y = eb
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5068(m, Y, 25238387, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		g = Y
		h = aG
		i = aH
		j = aI
		k = aJ
		l = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aP = 0
	eg = m.G1
	if eg == 2 {
		goto a0
	}
	bx = aP
	by = aP
a1:
	en = m.G1
	if en == 2 {
		goto a2
	}
	bz = aP
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	aR = bx
	aS = by
a5:
	ew = m.G1
	bB = 0
	if base.B2i32(ew == bB)|base.B2i32(bz == bB) != 0 {
		goto a6
	}
a7:
	ey = m.G1
	if ey == 0 {
		goto a8
	}
i:
	eI = m.G1
	if eI == 1 {
		g = aK
		h = aL
		i = aM
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto ad
a0:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bw)))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = em
	by = el
	goto a1
a9:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aS
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aR
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	goto i
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bz = et
	goto a3
a4:
	ev = m.G0
	aQ = ev - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	bA = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bA
	aR = bA
	aS = aQ
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn10179(m, aR)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto a9
	}
	goto a7
a8:
	m.G0 = aS + 16
	goto i
ae:
	eK = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = eK
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5068(m, aT, 27754448, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		g = aT
		h = aL
		i = aM
		j = aN
		k = aO
		l = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6471(m *base.Module, l0 int32) int32 {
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
		v = 28510356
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
	aS = 28511836
aB:
	v = aS
	goto b
az:
	v = 28510352
	goto b
ay:
	v = 28510348
	goto b
aA:
	aS = 28510284
	goto aB
ar:
	m.StepsLeft = b - 1
	cz = Fn10604(m, C)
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
	cD = Fn9400(m, 25331579, q)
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
	D = 25333363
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
	c8 = *(*int32)(unsafe.Add(a, _consts[19]))
	af = c8
	goto aH
aI:
	a4 = 0
	m.StepsLeft = b - 1
	da = Fn9538(m, af, D, ae, a4)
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
		r = 28510356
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
	a8 = 28511836
aP:
	r = a8
	goto c
aN:
	r = 28510352
	goto c
aM:
	r = 28510348
	goto c
aO:
	a8 = 28510284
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
	dI = Fn7610(m, ah)
	a = m.M
	b = m.StepsLeft
	H = dI
	I = 2
	ak = aj
	J = aj + 15
	goto aV
aW:
	m.StepsLeft = b - 1
	dK = Fn10593(m, H, J, 4945)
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
	dP = Fn9547(m, K)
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
	en = Fn7654(m, j, 5, 25250711, 3377)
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
	er = Fn9641(m, an, P)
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
	eF = Fn9552(m, c, 25336310, bt)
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
	eL = Fn9552(m, c, 27754489, 8)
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
	aw = 25296250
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
	e9 = Fn9391(m, av, aw, x)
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
	fI = Fn7654(m, k, 5, 25250711, 3377)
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
	fM = Fn9641(m, aC, W)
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
	f1 = Fn9552(m, c, 27754488, 9)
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
	f4 = Fn9552(m, c, 25332496, bR)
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
func Fn6474(m *base.Module, l0 int32) int32 {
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
	Fn9551(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[56]))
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
	a0 = Fn6573(m, n)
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
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	F = Fn4026(m, bn, E)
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
	Fn5098(m, 25184023, o)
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
	Fn5212(m, j)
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
	bH = *(*int32)(unsafe.Add(a, _consts[64]))
	u = bH
	goto I
J:
	m.StepsLeft = b - 1
	Fn5068(m, u, 25238387, 0)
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
	au = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = au
	O = au
	P = N
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn10179(m, O)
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
	cg = *(*int32)(unsafe.Add(a, _consts[64]))
	w = cg
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5068(m, w, 27754448, 0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	x = cl
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, x, 25275591, 0)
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
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	y = cq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5068(m, y, 25184990, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	T = cx
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5068(m, T, 25169590, l)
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
func Fn6586(m *base.Module, l0 int32, l1 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bU = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	ag = bT
	ah = bU
	goto V
W:
	m.StepsLeft = b - 1
	bW = Fn9507(m, ag, L, af, ah)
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
	Fn6332(m, B, c, n)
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
	Fn5266(m, al, 6, 10)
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
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cR = Fn5731(m, p, aS)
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
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	if cY != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn12727(m, q)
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
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
	if aV == 0 {
		goto az
	}
	F = aV
aA:
	if F == 0 {
		W = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[67]))
	if c0 != 0 {
		W = F
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn5732(m, c1, q)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	c2 = Fn5614(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5732(m, c2, q)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	m.StepsLeft = b - 1
	ar = Fn11127(m)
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
	Fn5266(m, at, 6, 10)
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
	dy = *(*int32)(unsafe.Add(a, _consts[64]))
	au = dy
	goto M
N:
	m.StepsLeft = b - 1
	Fn5068(m, au, 25273441, 0)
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
func Fn6685(m *base.Module, l0 int32, l1 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, _consts[22]))
	R = cc
	goto ah
ai:
	af = 1
	m.StepsLeft = b - 1
	ce = Fn4206(m, R, af, af)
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
	Fn5098(m, 25280938, bf)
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
	cT = Fn5112(m, C)
	a = m.M
	b = m.StepsLeft
	an = cT
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5111(m, C, an, al)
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
	c9 = Fn9970(m, d)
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
	dd = Fn6711(m, V)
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
	dj = Fn9970(m, c)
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
	dm = Fn6711(m, Z)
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
	Fn5098(m, 25280938, bs)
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
	dL = Fn5112(m, J)
	a = m.M
	b = m.StepsLeft
	aJ = dL
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5111(m, J, aJ, aH)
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
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aJ = Fn6768(m, g, C, D, 16, aa, E)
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
	aP = Fn6768(m, g, G, F, 16, O, u)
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
	Fn6813(m, g, l, h, 0, A)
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
	Fn6813(m, g, H, h, 0, A)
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
	a3 = Fn6832(m, g, I, J, 161, 7, ac, ad, ac)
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
	ba = Fn6765(m, g, R, S, 9, af, af)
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
func Fn7552(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7418(m, G, z, aK)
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
	ct = Fn10868(m, A, 37, ab, d)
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
	eB = Fn4266(m, I)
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
	Fn5086(m, 25273691, 0)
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
	bb = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb
	c5 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	dv = Fn5631(m, T, Q, R, bg, S, ar)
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
	Fn5632(m, k)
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
	Fn10594(m, e)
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
	d9 = *(*int32)(unsafe.Add(a, _consts[76]))
	at = d9
	goto bl
bm:
	bB = 0
	m.StepsLeft = b - 1
	Fn5068(m, at, 25342190, bB)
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
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aA = int32(*(*int16)(unsafe.Add(a, uint32(x<<(uint(Q)%32))+uint32(_consts[77]))))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = aA
	d = C
	D = P + -16
	goto h
i:
	m.StepsLeft = b - 1
	Fn7787(m, g, 25399164, D)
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
	S = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[78]))))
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
	Fn7787(m, g, 25379284, E)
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
	L = int32(*(*int16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[79]))))
	if L < 162 {
		goto M
	}
	ac = 25237333
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	aK = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	F = d + 16
	n = L
	goto u
M:
	ac = 25236618
	goto N
v:
	m.StepsLeft = b - 1
	Fn7787(m, g, 25367415, F)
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
	Fn7787(m, g, 25295083, d)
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
	Fn7787(m, g, 25384523, 0)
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
	Fn7960(m, n, i, g)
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
	Fn7787(m, g, 25367383, 0)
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
	Fn7787(m, g, 25404476, 0)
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
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	z = 25295626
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
	bB = Fn11010(m)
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
	bF = Fn5076(m, au, x, y, z, p)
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
	bI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bJ = *(*int32)(unsafe.Add(a, _consts[82]))
	J = bJ
	K = j + 12
	L = bI
	goto aj
ak:
	N = 1
	m.StepsLeft = b - 1
	bL = Fn10987(m, L, J, N, K)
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
func Fn7952(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7806(m, b, c, 27858176)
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
	Fn7806(m, b, c, 27858224)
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
	Fn7806(m, b, c, 27858272)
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
	Fn7806(m, b, c, 27858320)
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
	Fn7806(m, b, c, 25272042)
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
	aR = Fn7954(m, b, r)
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
func Fn8265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b0, b1, b2, b3, b4, v, b5, b6, b7, b8, b9, aS, aT, w, h int32
	var f, ca, cb, cc, cd, ce, cf, cg, g, ch, ci, ao, x, D, cj, aU int32
	var ck, cl, cm, cn, co, aV, cp, d, cq, cr, cs, ct, cu, cv, cw, aW int32
	var cx, aX, cy, cz, aY, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var aZ, cL, cM, cN, E, cO, F, cP, G, cQ, a0, cR, cS, cT, cU, cV int32
	var a1, cW, e, cX, cY, cZ, c0, c1, c2, c3, a2, c4, a3, c5, c6, a4 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, a5, di, dj, dk, H int32
	var a6, dl, I, dm, a7, a8, ap, dn, do, J, dp, dq, dr, ds, dt, du int32
	var a9, dv, dw, K, aq, dx, dy, dz, dA, dB, dC, dD, ar, dE, ba, dF int32
	var dG, as, dH, bb, dI, dJ, bc, bd, dK, dL, dM, dN, dO, dP, be, dQ int32
	var dR, dS, dT, dU, c, L, dV, dW, N, dX, dY, dZ, d0, d1, O, d2 int32
	var d3, d4, bf, bg, bh, d5, d6, d7, d8, d9, ea, eb, at, ec, ed, au int32
	var bi, ee, P, Q, av, ef, bj, eg, eh, i, ei, aw, ej, ek, el, bk int32
	var em, en, bl, bm, bn, eo, ep, eq, er, es, et, R, eu, ev, ew, bo int32
	var ex, j, ey, ez, S, eA, eB, eC, eD, eE, T, eF, eG, eH, bp, bq int32
	var br, eI, eJ, eK, eL, eM, eN, eO, ax, eP, eQ, ay, bs, eR, U, V int32
	var az, eS, bt, eT, eU, k, eV, aA, eW, eX, eY, bu, eZ, e0, bv, bw int32
	var bx, e1, e2, e3, e4, e5, e6, W, e7, e8, e9, by, fa, y, fb, fc int32
	var X, fd, fe, ff, fg, fh, Y, fi, fj, fk, bz, bA, bB, fl, fm, fn int32
	var fo, fp, fq, fr, aB, fs, ft, aC, bC, fu, Z, aa, aD, fv, bD, fw int32
	var fx, l, fy, aE, fz, fA, fB, bE, fC, fD, bF, bG, bH, fE, fF, fG int32
	var fH, fI, fJ, ab, fK, fL, fM, bI, fN, B, fO, fP, ac, fQ, fR, fS int32
	var fT, fU, ad, fV, fW, fX, bJ, bK, bL, fY, fZ, f0, f1, f2, f3, f4 int32
	var aF, f5, f6, aG, bM, f7, ae, af, aH, f8, bN, f9, ga, n, gb, aI int32
	var gc, gd, ge, bO, gf, gg, bP, bQ, bR, gh, gi, gj, gk, gl, gm, ag int32
	var gn, gp, gq, bS, gr, ah, gs, gt, aJ, gu, gv, gw, bT, gx, o, p int32
	var q, r, s, t, gy, gz, gA, gB, gC, gD, z, gE, gF, gG int32
	var gH, C, ai, gI, aK, aj, gJ, aL, ak, gK, aM, al, gL, aN, u float64
	var gM, aO, gN, aP, bU, bV, bW, am, gO, aQ, gP, aR, bX, bY, bZ, an int64
	var gQ, gR, gS, gT, gU, gV, gW, gX int64
	A = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	aS = l0
	aT = A
	C = float64(0)
	w = A
	h = A
	f = A
r:
	ca = m.G1
	if ca == 2 {
		goto s
	}
	g = A
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	x = aS
	D = aT
v:
	cj = m.G1
	aU = 0
	if base.B2i32(cj == aU)|base.B2i32(g == aU) != 0 {
		goto w
	}
	F = D
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	G = F
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	I = G
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	a8 = I
D:
	ap = a8
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	J = x
G:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	dU = m.G1
	if dU == 0 {
		goto J
	}
	c = J
	L = ap
K:
	dV = m.G1
	if dV == 0 {
		goto L
	}
	ai = C
M:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	j = w
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	aj = ai
Q:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	y = L
S:
	fb = m.G1
	if fb == 0 {
		goto T
	}
	ak = aj
U:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	B = h
W:
	fO = m.G1
	if fO == 0 {
		goto X
	}
	al = ak
Y:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	ah = f
aa:
	gs = m.G1
	if gs == 0 {
		goto ab
	}
	aJ = y
ac:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	bT = j
ae:
	gx = m.G1
	if gx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 28
	b4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	gH = *(*float64)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aS = b5
	aT = b9
	C = gH
	w = b6
	h = b7
	f = b8
	goto r
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = t
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = s
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 28
	m.StepsLeft = b
	return 0
s:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	g = cg
	goto t
u:
	ci = m.G0
	ao = ci - 112
	m.G0 = ao
	x = ao
	D = ao - -64
	goto v
w:
	ck = m.G1
	if ck == 2 {
		goto ag
	}
	d = D
	aO = 0
ah:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	aW = 0
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	aX = 0
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
an:
	cz = m.G1
	aY = 0
	if base.B2i32(cz == aY)|base.B2i32(aW == aY) != 0 {
		goto ao
	}
	aP = aO
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
at:
	cE = m.G1
	if cE == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cO = m.G1
	if cO == 1 {
		o = x
		p = D
		u = C
		q = w
		r = h
		s = f
		t = 0
		goto a
	}
	F = E
	goto x
ag:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	gM = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	d = cp
	aO = gM
	goto ah
av:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = aO
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	E = 0
	goto b
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aW = cw
	goto aj
ak:
	aX = 1
	goto al
am:
	switch aX {
	case 0:
	case 1:
		goto ar
	default:
		goto at
	}
	goto an
ao:
	m.StepsLeft = b - 1
	gN = Fn12426(m)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto av
	}
	aP = gN
	goto ap
aq:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bU
	bV = 1000000000
	bW = base.I64_div_u_s(aP, bV)
	*(*int64)(unsafe.Add(a, uint32(d))) = bW
	cC = base.I32_div_u_s(base.I32_wrap_i64(aP-bW*bV), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(cC)
	E = 0
	goto b
as:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	E = 0
	goto b
au:
	*(*int32)(unsafe.Add(a, _consts[65])) = 28
	E = -1
	goto b
y:
	if F != 0 {
		ap = F
		goto E
	}
	G = x + 32
	goto z
A:
	a0 = 2
	cR = m.G1
	if cR == a0 {
		goto aw
	}
	e = G
	aQ = 0
ax:
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	a2 = 0
az:
	c4 = m.G1
	if c4 != 0 {
		goto aA
	}
	a3 = 1
aB:
	c5 = m.G1
	if c5 == 0 {
		goto aC
	}
aD:
	c6 = m.G1
	a4 = 0
	if base.B2i32(c6 == a4)|base.B2i32(a2 == a4) != 0 {
		goto aE
	}
	aR = aQ
aF:
	c8 = m.G1
	if c8 == 0 {
		goto aG
	}
aH:
	da = m.G1
	if da == 0 {
		goto aI
	}
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = 1
	dl = m.G1
	if dl == a6 {
		o = x
		p = G
		u = C
		q = w
		r = h
		s = f
		t = a6
		goto a
	}
	I = H
	goto B
aw:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a1)))
	gO = *(*int64)(unsafe.Add(a, uint32(a1)+4))
	e = cW
	aQ = gO
	goto ax
aL:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = e
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = aQ
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	H = 0
	goto c
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a2 = c3
	goto az
aA:
	a3 = a0
	goto aB
aC:
	switch a3 {
	case 0:
	case 1:
		goto aH
	default:
		goto aJ
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	gP = Fn12426(m)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aL
	}
	aR = gP
	goto aF
aG:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bX
	bY = 1000000000
	bZ = base.I64_div_u_s(aR, bY)
	*(*int64)(unsafe.Add(a, uint32(e))) = bZ
	c9 = base.I32_div_u_s(base.I32_wrap_i64(aR-bZ*bY), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(c9)
	H = 0
	goto c
aI:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(e))) = an
	H = 0
	goto c
aK:
	*(*int32)(unsafe.Add(a, _consts[65])) = 28
	H = -1
	goto c
C:
	a7 = base.B2i32(I == 0)
	if I == 0 {
		c = x
		L = a7
		goto K
	}
	a8 = a7
	goto D
F:
	do = *(*int32)(unsafe.Add(a, _consts[65]))
	J = do
	goto G
H:
	dq = m.G1
	if dq == 2 {
		goto aM
	}
	K = J
	aq = 25274766
aN:
	dx = m.G1
	if dx == 2 {
		goto aO
	}
	ar = 0
aP:
	dE = m.G1
	ba = 0
	if base.B2i32(dE == ba)|base.B2i32(ar == ba) != 0 {
		goto aQ
	}
	as = K
aR:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
aV:
	dT = m.G1
	if dT == 1 {
		o = J
		p = ap
		u = C
		q = w
		r = h
		s = f
		t = 2
		goto a
	}
	goto I
aM:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a9)))
	dw = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	K = dv
	aq = dw
	goto aN
h:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bd
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aq
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto aV
aO:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ar = dD
	goto aP
aQ:
	m.StepsLeft = b - 1
	dF = Fn5194(m, K, aq)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bc = K
		bd = 0
		goto h
	}
	as = dF
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5242(m, as)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dI = m.G1
	if dI == bb {
		bc = as
		bd = bb
		goto h
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	gR = *(*int64)(unsafe.Add(a, uint32(c)+64))
	ai = base.F64_add(base.F64_div(base.F64_convert_i64_s(gQ), float64(1e+06)), base.F64_convert_i64_s(gR))
	goto M
N:
	N = 0
	dX = m.G1
	if dX == 2 {
		goto aW
	}
	aK = ai
	bf = N
	bg = N
	bh = N
aX:
	d5 = m.G1
	if d5 == 2 {
		goto aY
	}
	at = N
aZ:
	ec = m.G1
	if ec == 0 {
		goto a0
	}
	P = bf
	Q = bg
	av = bh
a1:
	ef = m.G1
	bj = 0
	if base.B2i32(ef == bj)|base.B2i32(at == bj) != 0 {
		goto a2
	}
	i = P
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	aw = Q
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
a7:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto a8
	}
d:
	en = m.G1
	if en == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ex = m.G1
	if ex == 1 {
		o = c
		p = L
		u = ai
		q = w
		r = h
		s = f
		t = 3
		goto a
	}
	j = bo
	goto O
aW:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d1)))
	gI = *(*float64)(unsafe.Add(a, uint32(O)))
	d2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aK = gI
	bf = d4
	bg = d2
	bh = d3
	goto aX
j:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bn
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*float64)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = av
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	bo = 0
	goto i
aY:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	at = eb
	goto aZ
a0:
	ed = m.G0
	au = ed - 16
	m.G0 = au
	m.StepsLeft = b - 1
	bi = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bi
	ee = *(*int32)(unsafe.Add(a, _consts[75]))
	P = bi
	Q = ee
	av = au
	goto a1
a2:
	m.StepsLeft = b - 1
	eg = Fn5633(m, P, Q, 4, 20)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bl = P
		bm = Q
		bn = 0
		goto j
	}
	i = eg
	goto a3
a4:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aK
	aw = base.B2i32(i == 0)
	goto a5
a6:
	if aw != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ek&8 != 0 {
		goto d
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn10594(m, i)
	a = m.M
	b = m.StepsLeft
	bk = 1
	em = m.G1
	if em == bk {
		bl = i
		bm = aw
		bn = bk
		goto j
	}
	goto d
a9:
	m.G0 = av + 16
	bo = i
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
	gS = *(*int64)(unsafe.Add(a, uint32(c)+88))
	gT = *(*int64)(unsafe.Add(a, uint32(c)+80))
	aj = base.F64_add(base.F64_div(base.F64_convert_i64_s(gS), float64(1e+06)), base.F64_convert_i64_s(gT))
	goto Q
R:
	S = 0
	eA = m.G1
	if eA == 2 {
		goto ba
	}
	aL = aj
	bp = S
	bq = S
	br = S
bb:
	eI = m.G1
	if eI == 2 {
		goto bc
	}
	ax = S
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
	U = bp
	V = bq
	az = br
bf:
	eS = m.G1
	bt = 0
	if base.B2i32(eS == bt)|base.B2i32(ax == bt) != 0 {
		goto bg
	}
	k = U
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	aA = V
bj:
	eW = m.G1
	if eW == 0 {
		goto bk
	}
bl:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ax == 1) != 0 {
		goto bm
	}
e:
	e0 = m.G1
	if e0 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		o = c
		p = L
		u = aj
		q = j
		r = h
		s = f
		t = 4
		goto a
	}
	y = by
	goto S
ba:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 20
	eE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eE)))
	gJ = *(*float64)(unsafe.Add(a, uint32(T)))
	eF = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aL = gJ
	bp = eH
	bq = eF
	br = eG
	goto bb
l:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = bx
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*float64)(unsafe.Add(a, uint32(W))) = aL
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = az
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	by = 0
	goto k
bc:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ax = eO
	goto bd
be:
	eQ = m.G0
	ay = eQ - 16
	m.G0 = ay
	m.StepsLeft = b - 1
	bs = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bs
	eR = *(*int32)(unsafe.Add(a, _consts[75]))
	U = bs
	V = eR
	az = ay
	goto bf
bg:
	m.StepsLeft = b - 1
	eT = Fn5633(m, U, V, 4, 20)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bv = U
		bw = V
		bx = 0
		goto l
	}
	k = eT
	goto bh
bi:
	*(*float64)(unsafe.Add(a, uint32(k+12))) = aL
	aA = base.B2i32(k == 0)
	goto bj
bk:
	if aA != 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if eX&8 != 0 {
		goto e
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn10594(m, k)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eZ = m.G1
	if eZ == bu {
		bv = k
		bw = aA
		bx = bu
		goto l
	}
	goto e
bn:
	m.G0 = az + 16
	by = k
	goto k
T:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = y
	gU = *(*int64)(unsafe.Add(a, uint32(c)+40))
	gV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ak = base.F64_add(base.F64_div(base.F64_convert_i64_s(gU), float64(1e+06)), base.F64_convert_i64_s(gV))
	goto U
V:
	X = 0
	fd = m.G1
	if fd == 2 {
		goto bo
	}
	aM = ak
	bz = X
	bA = X
	bB = X
bp:
	fl = m.G1
	if fl == 2 {
		goto bq
	}
	aB = X
br:
	fs = m.G1
	if fs == 0 {
		goto bs
	}
	Z = bz
	aa = bA
	aD = bB
bt:
	fv = m.G1
	bD = 0
	if base.B2i32(fv == bD)|base.B2i32(aB == bD) != 0 {
		goto bu
	}
	l = Z
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	aE = aa
bx:
	fz = m.G1
	if fz == 0 {
		goto by
	}
bz:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aB == 1) != 0 {
		goto bA
	}
f:
	fD = m.G1
	if fD == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fN = m.G1
	if fN == 1 {
		o = c
		p = y
		u = ak
		q = j
		r = h
		s = f
		t = 5
		goto a
	}
	B = bI
	goto W
bo:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 20
	fh = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fh)))
	gK = *(*float64)(unsafe.Add(a, uint32(Y)))
	fi = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aM = gK
	bz = fk
	bA = fi
	bB = fj
	goto bp
n:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = bH
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = aM
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aD
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 20
	bI = 0
	goto m
bq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aB = fr
	goto br
bs:
	ft = m.G0
	aC = ft - 16
	m.G0 = aC
	m.StepsLeft = b - 1
	bC = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bC
	fu = *(*int32)(unsafe.Add(a, _consts[75]))
	Z = bC
	aa = fu
	aD = aC
	goto bt
bu:
	m.StepsLeft = b - 1
	fw = Fn5633(m, Z, aa, 4, 20)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		bF = Z
		bG = aa
		bH = 0
		goto n
	}
	l = fw
	goto bv
bw:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = aM
	aE = base.B2i32(l == 0)
	goto bx
by:
	if aE != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fA&8 != 0 {
		goto f
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn10594(m, l)
	a = m.M
	b = m.StepsLeft
	bE = 1
	fC = m.G1
	if fC == bE {
		bF = l
		bG = aE
		bH = bE
		goto n
	}
	goto f
bB:
	m.G0 = aD + 16
	bI = l
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = B
	gW = *(*int64)(unsafe.Add(a, uint32(c)+56))
	gX = *(*int64)(unsafe.Add(a, uint32(c)+48))
	al = base.F64_add(base.F64_div(base.F64_convert_i64_s(gW), float64(1e+06)), base.F64_convert_i64_s(gX))
	goto Y
Z:
	ac = 0
	fQ = m.G1
	if fQ == 2 {
		goto bC
	}
	aN = al
	bJ = ac
	bK = ac
	bL = ac
bD:
	fY = m.G1
	if fY == 2 {
		goto bE
	}
	aF = ac
bF:
	f5 = m.G1
	if f5 == 0 {
		goto bG
	}
	ae = bJ
	af = bK
	aH = bL
bH:
	f8 = m.G1
	bN = 0
	if base.B2i32(f8 == bN)|base.B2i32(aF == bN) != 0 {
		goto bI
	}
	n = ae
bJ:
	gb = m.G1
	if gb == 0 {
		goto bK
	}
	aI = af
bL:
	gc = m.G1
	if gc == 0 {
		goto bM
	}
bN:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aF == 1) != 0 {
		goto bO
	}
g:
	gg = m.G1
	if gg == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gr = m.G1
	if gr == 1 {
		o = c
		p = y
		u = al
		q = j
		r = B
		s = f
		t = 6
		goto a
	}
	ah = bS
	goto aa
bC:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 20
	fU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fU)))
	gL = *(*float64)(unsafe.Add(a, uint32(ad)))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aN = gL
	bJ = fX
	bK = fV
	bL = fW
	goto bD
p:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bR
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = aN
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aH
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 20
	bS = 0
	goto o
bE:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	aF = f4
	goto bF
bG:
	f6 = m.G0
	aG = f6 - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bM = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bM
	f7 = *(*int32)(unsafe.Add(a, _consts[75]))
	ae = bM
	af = f7
	aH = aG
	goto bH
bI:
	m.StepsLeft = b - 1
	f9 = Fn5633(m, ae, af, 4, 20)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		bP = ae
		bQ = af
		bR = 0
		goto p
	}
	n = f9
	goto bJ
bK:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = aN
	aI = base.B2i32(n == 0)
	goto bL
bM:
	if aI != 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if gd&8 != 0 {
		goto g
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn10594(m, n)
	a = m.M
	b = m.StepsLeft
	bO = 1
	gf = m.G1
	if gf == bO {
		bP = n
		bQ = aI
		bR = bO
		goto p
	}
	goto g
bP:
	m.G0 = aH + 16
	bS = n
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	gt = *(*int32)(unsafe.Add(a, _consts[83]))
	aJ = gt
	goto ac
ad:
	m.StepsLeft = b - 1
	gv = Fn9920(m, aJ, c)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		o = c
		p = aJ
		u = al
		q = j
		r = B
		s = ah
		t = 7
		goto a
	}
	bT = gv
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 96
	m.G0 = c + 112
	m.StepsLeft = b
	return bT
}
func Fn8287(m *base.Module, l0 int32, l1 int32) int32 {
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
	if Y == 27859948 {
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
	Fn5108(m, X, 27859948)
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
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = ca
	aa = aT ^ J - aT
	goto ab
ac:
	au = 1
	m.StepsLeft = b - 1
	cc = Fn4206(m, Z, au, au)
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
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
		ct = *(*int32)(unsafe.Add(a, _consts[19]))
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
	cx = Fn9650(m, c, e)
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
	cH = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[49]))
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
	c3 = Fn10867(m, ah, E, 140, ai)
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
	if c8 != 3703 {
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
	da = Fn10868(m, E, 140, aF, N)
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
	Fn5109(m, Q, 25188992)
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
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS, aT, ab, b, t, ac int32
	var u, aU, aV, aW, aX, aY, aZ, a0, d, a1, a2, ad, a3, v, j, a4 int32
	var ae, w, a5, a6, a7, a8, a9, p, ba, bb, bc, bd, be, H, I, q int32
	var af, ag, bf, bg, bh, bi, bj, bk, bl, J, bm, bn, K, ah, bo, L int32
	var ai, x, bp, bq, y, br, aj, ak, bs, bt, N, bu, bv, bw, bx, O int32
	var by, bz, al, bA, am, bB, an, ao, ap, bC, bD, bE, bF, bG, bH, r int32
	var bI, bJ, bK, aq, bL, k, bM, bN, ar, bO, bP, z, A, P, Q, R int32
	var bQ, bR, bS, e, bT, bU, as, S, bV, T, bW, bX, bY, bZ, b0, at int32
	var b1, b2, U, V, b3, b4, b5, b6, b7, b8, b9, W, ca, au, cb, cc int32
	var X, cd, ce, av, cf, l, cg, aw, ax, ch, ci, cj, ck, cl, cm, ay int32
	var cn, co, cp, az, cq, Y, cr, aA, aB, B, n, cs, aC, ct, cu, cv int32
	var cw, cx, aD, cy, cz, C, Z, cA, cB, cC, cD, cE, cF, cG, cH, aE int32
	var cI, cJ, aF, cK, cL, cM, cN, cO, cP, cQ, aG, cR, cS, cT, aH, cU int32
	var aI, cV, aJ, D, aa, cW, cX, cY, cZ, E, c0, c1, c2, F, c3, c4 int32
	var c5, c6, f, g, h, i, c7, c8, c9, da, db, dc, s, dd, de, df int32
	G = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	ab = l0
	b = l1
	t = l2
	ac = G
	u = G
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	d = G
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	v = ab
	j = ac
l:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(d == ae) != 0 {
		goto m
	}
	k = v
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
p:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	Q = k
	R = u
t:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	e = Q
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	S = R
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
	Y = e
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	B = Y
	n = S
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	aI = B
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	aa = aI
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	E = aa
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 6) != 0 {
		goto K
	}
	F = b
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
P:
	c6 = m.G1
	if c6 == 0 {
		goto Q
	}
R:
	m.StepsLeft = c
	return
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = aP
	b = aT
	t = aQ
	ac = aR
	u = aS
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = i
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	m.StepsLeft = c
	return
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d = a0
	goto j
k:
	a2 = m.G0
	ad = a2 - 16
	m.G0 = ad
	a3 = *(*int32)(unsafe.Add(a, _consts[86]))
	v = a3
	j = ad
	goto l
m:
	w = 0
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	H = v
	I = b
	q = 27860344
	af = w
	ag = w
T:
	bf = m.G1
	if bf == 2 {
		goto U
	}
	J = w
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	L = af
	ai = w
	x = ag
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	y = H
Z:
	br = m.G1
	aj = 0
	if base.B2i32(br == aj)|base.B2i32(J == aj) != 0 {
		goto aa
	}
ab:
	bt = m.G1
	if bt == 0 {
		goto ac
	}
	N = y
ad:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
	O = x
af:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(J == 1) != 0 {
		goto ag
	}
	am = q
ah:
	bB = m.G1
	if bB == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		f = v
		g = b
		h = u
		i = 0
		goto a
	}
	k = aq
	goto n
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = ba
	I = bb
	q = bc
	af = be
	ag = bd
	goto T
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	aq = 0
	goto b
U:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	J = bl
	goto V
W:
	bn = m.G0
	K = bn - 16
	m.G0 = K
	m.StepsLeft = c - 1
	ah = Fn11127(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q+60))))
	L = K
	ai = base.B2i32(bo&2 == 0)
	x = ah
	goto X
Y:
	if ai != 0 {
		N = H
		goto ad
	}
	bq = *(*int32)(unsafe.Add(a, _consts[11]))
	y = bq
	goto Z
aa:
	ak = 0
	m.StepsLeft = c - 1
	Fn5068(m, y, 25300399, ak)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		an = y
		ao = x
		ap = ak
		goto c
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(x+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	O = bx
	goto af
ag:
	m.StepsLeft = c - 1
	bz = Fn5642(m, O, N, 0, I, q, 24)
	a = m.M
	c = m.StepsLeft
	al = 1
	bA = m.G1
	if bA == al {
		an = N
		ao = O
		ap = al
		goto c
	}
	am = bz
	goto ah
ai:
	m.G0 = L + 16
	aq = am
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	goto p
q:
	m.StepsLeft = c - 1
	Fn8350(m, k)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bO = m.G1
	if bO == ar {
		f = k
		g = b
		h = u
		i = ar
		goto a
	}
	goto r
s:
	z = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+112))) = z
	A = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+104))) = A
	P = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+76))) = P
	*(*int32)(unsafe.Add(a, uint32(A))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	*(*int32)(unsafe.Add(a, uint32(P))) = P
	Q = z
	R = A
	goto t
u:
	m.StepsLeft = c - 1
	bR = Fn5807(m, 12)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Q
		g = b
		h = R
		i = 2
		goto a
	}
	e = bR
	goto v
w:
	bU = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bU)
	as = b + 68
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	S = as
	goto x
y:
	T = 0
	bW = m.G1
	if bW == 2 {
		goto aj
	}
	U = T
	V = T
ak:
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	W = T
am:
	ca = m.G1
	au = 0
	if base.B2i32(ca == au)|base.B2i32(W == au) != 0 {
		goto an
	}
	X = V
ao:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(W == 1) != 0 {
		goto ap
	}
	l = U
aq:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		f = e
		g = b
		h = S
		i = 3
		goto a
	}
	Y = az
	goto z
aj:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(at)))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	U = b1
	V = b2
	goto ak
e:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ax
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = U
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	az = 0
	goto d
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	W = b9
	goto am
an:
	m.StepsLeft = c - 1
	cb = Fn5807(m, 48)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aw = V
		ax = 0
		goto e
	}
	X = cb
	goto ao
ap:
	m.StepsLeft = c - 1
	ce = Fn5807(m, 24)
	a = m.M
	c = m.StepsLeft
	av = 1
	cf = m.G1
	if cf == av {
		aw = X
		ax = av
		goto e
	}
	l = ce
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 27867856
	*(*int64)(unsafe.Add(a, uint32(l))) = 770
	az = l
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 10
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = aA
	aB = b + 80
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	*(*int32)(unsafe.Add(a, uint32(b+84))) = Y
	B = b + 36
	n = aB
	goto B
C:
	aC = 0
	ct = m.G1
	if ct == 2 {
		goto as
	}
	C = B
	Z = aC
at:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto au
	}
	aE = aC
av:
	if base.B2i32(cA == 0)|base.B2i32(aE == 0) != 0 {
		goto aw
	}
	aF = C
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		f = B
		g = b
		h = n
		i = 4
		goto a
	}
	aI = aH
	goto D
as:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aD)))
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	C = cy
	Z = cz
	goto at
az:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = C
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = Z
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aH = 0
	goto f
au:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aE = cH
	goto av
aw:
	m.StepsLeft = c - 1
	cI = Fn9401(m, C, 27867856, Z)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto az
	}
	aF = cI
	goto ax
ay:
	aH = aF
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b+240))) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(b+168))) = 0
	D = b + 160
	*(*int32)(unsafe.Add(a, uint32(b+164))) = D
	*(*int32)(unsafe.Add(a, uint32(b+236))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b+256))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b+232))) = t
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	aa = D
	goto F
G:
	m.StepsLeft = c - 1
	Fn8356(m, b, t)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = aa
		g = b
		h = n
		i = 5
		goto a
	}
	goto H
I:
	cZ = *(*int32)(unsafe.Add(a, _consts[87]))
	E = cZ
	goto J
K:
	m.StepsLeft = c - 1
	c1 = Fn8349(m, E, b)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		f = E
		g = b
		h = n
		i = 6
		goto a
	}
	F = c1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	goto N
O:
	m.StepsLeft = c - 1
	Fn8350(m, F)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = E
		g = F
		h = n
		i = 7
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	goto R
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b2 = Fn5807(m, 24)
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
	b9 = Fn5807(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = 0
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
	cu = Fn12392(m, O)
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
	Fn11478(m, D, ah, ai)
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
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	if dm != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn12727(m, f)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ak + 16
	S = bh
	goto G
aw:
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	if bi == 0 {
		goto ax
	}
	F = bi
ay:
	if F == 0 {
		R = F
		goto b
	}
	do = *(*int32)(unsafe.Add(a, _consts[67]))
	if do != 0 {
		R = F
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn5732(m, dp, f)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dq = Fn5614(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5732(m, dq, f)
	a = m.M
	b = m.StepsLeft
	goto d
ax:
	m.StepsLeft = b - 1
	al = Fn11127(m)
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
	Fn8347(m, as)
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
	Fn5832(m, o, 24)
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
	Fn12393(m, av, bw)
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
	Fn8412(m, c, aw, W)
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
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	if eA != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn12727(m, U)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ay + 16
	m.G0 = A + 32
	m.StepsLeft = b
	return c
aX:
	bA = *(*int32)(unsafe.Add(a, _consts[51]))
	if bA == 0 {
		goto aY
	}
	G = bA
aZ:
	if G == 0 {
		V = G
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, _consts[67]))
	if eC != 0 {
		V = G
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn5732(m, eD, U)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	eE = Fn5614(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5732(m, eE, U)
	a = m.M
	b = m.StepsLeft
	goto f
aY:
	m.StepsLeft = b - 1
	az = Fn11127(m)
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
func Fn8803(m *base.Module, l0 int32, l1 int32) int32 {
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
	br = Fn4593(m, c)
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
	by = Fn4593(m, b)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bJ
	goto A
B:
	m.StepsLeft = d - 1
	Fn5068(m, Q, 25221647, 0)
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
	bO = *(*int32)(unsafe.Add(a, _consts[11]))
	am = bO
	goto F
G:
	m.StepsLeft = d - 1
	Fn5068(m, am, 25221647, 0)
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
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = Fn8930(m, p, j, o, B)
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
	f = Fn12724(m, 44)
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
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = 27866108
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
	aK = Fn11127(m)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = b6
	goto af
ag:
	aN = 0
	m.StepsLeft = b - 1
	Fn5068(m, Q, 25300399, aN)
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
	cf = Fn5642(m, ah, ag, 0, ac, G, 24)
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
	if R == 27866044 {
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
	Fn5108(m, g, 27866044)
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
	cS = Fn12711(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn4650(m)
	a = m.M
	b = m.StepsLeft
	an = cS
	ao = cT
	goto ax
ay:
	m.StepsLeft = b - 1
	cV = Fn9554(m, I, an, ao)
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
	dp = Fn4593(m, T)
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
	ds = *(*int32)(unsafe.Add(a, _consts[58]))
	if ds <= a9 {
		as = 0
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[54])))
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
	dZ = Fn7611(m, x)
	a = m.M
	b = m.StepsLeft
	au = dZ
	goto aT
aU:
	bh = 1
	m.StepsLeft = b - 1
	d1 = Fn9514(m, au, x, bh)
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
	eh = Fn9130(m, U, 4323, n, W, X)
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
	Fn5109(m, D, 25217350)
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
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = eo
	goto U
V:
	m.StepsLeft = b - 1
	Fn5068(m, aD, 25252151, 0)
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
func Fn9237(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9551(m, c)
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
	at = base.B2i32(x == 27866300)
	if x == 27866300 {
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
	Fn5108(m, I, 27866300)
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
	bb = Fn9469(m, J, p)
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
	if N == 27866300 {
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
	Fn5108(m, y, 27866300)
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
	Fn9477(m, O)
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
	Fn5212(m, r)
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
	Fn5109(m, Q, 25185291)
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
	Fn5109(m, ak, 25185291)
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
func Fn9255(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9551(m, c)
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
	ap = base.B2i32(v == 27866300)
	if v == 27866300 {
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
	Fn5108(m, G, 27866300)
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
	a7 = Fn9469(m, H, o)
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
	if K == 27866300 {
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
	Fn5108(m, w, 27866300)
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
	Fn9477(m, L)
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
	Fn5212(m, c)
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
	Fn5109(m, c, 25185291)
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
	Fn5109(m, c, 25185291)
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
func Fn9564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	bK = Fn5631(m, u, r, s, ao, t, R)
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
	Fn5632(m, g)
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
	cb = Fn4593(m, c)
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
	ce = *(*int32)(unsafe.Add(a, _consts[58]))
	if ce <= aP {
		U = 0
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP<<4)+uint32(_consts[54])))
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
	Fn5638(m, c, b)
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
	cr = *(*int32)(unsafe.Add(a, _consts[51]))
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
	cs = Fn11127(m)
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
func Fn9772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bl = Fn8778(m, i, g)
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
	bs = Fn7654(m, j, 5, 25250711, 3377)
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
	bw = Fn4630(m, g, f)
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
	bD = Fn8943(m, v, r, k, w)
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
func Fn9871(m *base.Module, l0 int32, l1 int32) int32 {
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
	bc = Fn7654(m, e, 5, 25250711, 3377)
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
	bk = Fn4593(m, d)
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
	bn = *(*int32)(unsafe.Add(a, _consts[58]))
	if bn <= aw {
		U = 0
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[54])))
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
	bt = Fn9526(m, J, L, K)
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
	bB = Fn4630(m, c, j)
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
	bL = Fn8950(m, Y, ah, O, ag)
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
func Fn10038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, w, x, y, e, z, A, B, C, c, h, l, n, D int32
	var E, F, G, H, I, J, o, K, L, p, i, q, N, O, r, s int32
	var j, k, d, P, t, Q, R, S, T, U, V, W, X, f, Y, Z int32
	var aa int32
	g = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	h = l2
	l = g
	n = g
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = g
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	j = c
	k = l
	d = n
f:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(o == t) != 0 {
		goto g
	}
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = z
	h = A
	l = C
	n = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 16
	m.StepsLeft = b
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	o = J
	goto d
e:
	L = m.G0
	p = 16
	i = L - p
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	q = c + 20
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
	if N&1 == 0 {
		goto k
	}
	r = q
l:
	if 174 < uint32(l1) {
		goto m
	}
	s = l1
n:
	j = s
	k = r
	d = i
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O
	goto l
m:
	s = int32(uint32(l1) >> 4)
	goto n
g:
	m.StepsLeft = b - 1
	Fn10024(m, k, j, h)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
}
func Fn10587(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aZ, a0, a1, a2, a3, e, a4, a5, a6, a7, a8, a9, ba, bb, b int32
	var v, w, ai, o, i, aj, p, bc, bd, be, bf, bg, bh, bi, q, bj int32
	var bk, ak, al, bl, V, h, bm, am, W, bn, an, X, bo, bp, bq, br int32
	var bs, ao, bt, bu, ap, aq, bv, bw, bx, by, bz, bA, bB, ar, bC, bD int32
	var as, bE, x, y, bF, bG, at, z, bH, au, bI, bJ, av, Y, bK, bL int32
	var bM, bN, bO, bP, bQ, aw, bR, bS, bT, ax, bU, d, bV, bW, bX, bY int32
	var ay, j, A, bZ, B, b0, b1, C, r, s, b2, b3, az, b4, D, b5 int32
	var aA, b6, aB, aC, E, k, F, G, b7, aD, aE, aF, aG, Z, H, I int32
	var J, b8, b9, t, ca, cb, aa, cc, aH, ab, cd, ac, ce, cf, cg, ch int32
	var ci, aI, cj, ck, aJ, aK, cl, cm, cn, co, cp, cq, cr, aL, cs, ct int32
	var aM, cu, K, L, cv, cw, aN, N, cx, aO, cy, cz, aP, ad, cA, cB int32
	var cC, cD, cE, cF, cG, aQ, cH, cI, cJ, aR, cK, l, cL, cM, cN, cO int32
	var aS, n, ae, cP, aT, cQ, O, af, ag, cR, cS, cT, aU, cU, cV, aV int32
	var u, aW, cW, aX, ah, cX, cY, cZ, aY, c0, P, Q, R, S, T, U int32
	var c1, c2, c3, c4, c5, c6, f, c7, c8, c9 int32
	g = 0
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	b = l0
	v = l1
	w = g
	ai = g
	o = g
	i = g
	aj = g
	p = g
m:
	bc = m.G1
	if bc == 2 {
		goto n
	}
	q = g
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	V = ai
	h = aj
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	W = V
s:
	bn = m.G1
	an = 0
	if base.B2i32(bn == an)|base.B2i32(q == an) != 0 {
		goto t
	}
	d = w
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	j = W
	A = o
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	C = d
	r = A
	s = i
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	D = C
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	aB = D
	aC = j
C:
	E = aB
	k = aC
	F = r
	G = s
b:
	b7 = m.G1
	if b7 != 0 {
		goto D
	}
	aD = b + 16
	if k != 0 {
		goto E
	}
	aE = aD
F:
	aF = aD
	aG = aE
G:
	Z = aF
	H = F
	I = G
	J = aG
d:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	t = J
I:
	ca = m.G1
	if ca == 0 {
		goto J
	}
	aa = Z
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	ab = aa
M:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	l = H
O:
	cL = m.G1
	if cL == 0 {
		goto P
	}
	n = ab
	ae = I
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	O = l
	af = ae
	ag = p
S:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(q == 3) != 0 {
		goto T
	}
	aU = O
U:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	aV = n
W:
	u = aV
c:
	if u != 0 {
		goto X
	}
	aW = b + 16
Y:
	cW = m.G1
	if cW != 0 {
		goto Z
	}
	aX = aW
aa:
	ah = aX
e:
	cX = m.G1
	if cX == 0 {
		goto ab
	}
ac:
	aY = t
ad:
	c0 = m.G1
	if c0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a4
	v = bb
	w = a5
	ai = a6
	o = a7
	i = a8
	aj = a9
	p = ba
	goto m
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = U
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 32
	m.StepsLeft = c
	return 0
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = bi
	goto o
p:
	bk = m.G0
	ak = bk - 16
	m.G0 = ak
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(al)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	V = base.B2i32(bl&1 == al)
	h = ak
	goto q
r:
	if V == 0 {
		goto af
	}
ag:
	Z = w
	H = o
	I = i
	J = b + 16
	goto d
ah:
	W = am
	goto s
af:
	am = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if am != 0 {
		goto ah
	}
	goto ag
t:
	X = 0
	bo = m.G1
	if bo == 2 {
		goto ai
	}
	ap = X
	aq = X
aj:
	bv = m.G1
	if bv == 2 {
		goto ak
	}
	ar = X
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
	x = ap
	y = aq
an:
	bF = m.G1
	if bF == 0 {
		goto ao
	}
	z = x
ap:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(ar == au) != 0 {
		goto aq
	}
	av = z
ar:
	Y = av
f:
	bK = m.G1
	if bK == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G1
	if bU == 1 {
		P = w
		Q = W
		R = o
		S = i
		T = p
		U = 0
		goto a
	}
	d = ax
	goto u
ai:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bt
	aq = bu
	goto aj
at:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = y
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ax = 0
	goto g
ak:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ar = bB
	goto al
am:
	bD = m.G0
	as = bD - 16
	m.G0 = as
	bE = *(*int32)(unsafe.Add(a, _consts[89]))
	x = bE
	y = as
	goto an
ao:
	if x == 0 {
		goto au
	}
	bG = *(*int32)(unsafe.Add(a, _consts[90]))
	if bG == 0 {
		Y = x
		goto f
	}
	m.StepsLeft = c - 1
	at = Fn11127(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = at
	z = at
	goto ap
au:
	Y = 28494480
	goto f
aq:
	m.StepsLeft = c - 1
	bI = Fn11181(m, z)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto at
	}
	av = bI
	goto ar
as:
	m.G0 = y + 16
	ax = Y
	goto g
v:
	if d == 0 {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bW != 0 {
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bX == 0 {
		Z = d
		H = o
		I = i
		J = b + 16
		goto d
	}
h:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ay = 0
	j = ay
	A = base.B2i32(bY&1 == ay)
	goto w
x:
	if A != 0 {
		E = d
		k = j
		F = A
		G = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+96)))
	b0 = base.B2i32(B == 0)
	if B == 0 {
		E = d
		k = j
		F = B
		G = b0
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = b1
	r = B
	s = h + 8
	goto y
z:
	m.StepsLeft = c - 1
	b3 = Fn9417(m, r, C, s)
	a = m.M
	c = m.StepsLeft
	az = 1
	b4 = m.G1
	if b4 == az {
		P = C
		Q = j
		R = r
		S = s
		T = p
		U = az
		goto a
	}
	D = b3
	goto A
B:
	aA = base.B2i32(D == 0)
	if D == 0 {
		E = aA
		k = j
		F = r
		G = s
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = aA
	aC = b6
	goto C
D:
	aF = E
	aG = k
	goto G
E:
	aE = k
	goto F
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(J+56)))
	t = b9
	goto I
J:
	if t != 0 {
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		aa = base.B2i32(cb&1 == 0)
		goto K
	}
	aY = 2
	goto ad
L:
	if aa == 0 {
		goto av
	}
aw:
	ah = b + 16
	goto e
ax:
	ab = aH
	goto M
av:
	aH = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aH != 0 {
		goto ax
	}
	goto aw
N:
	ac = 0
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	aJ = ac
	aK = ac
az:
	cl = m.G1
	if cl == 2 {
		goto aA
	}
	aL = ac
aB:
	cs = m.G1
	if cs == 0 {
		goto aC
	}
	K = aJ
	L = aK
aD:
	cv = m.G1
	if cv == 0 {
		goto aE
	}
	N = K
aF:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(aL == aO) != 0 {
		goto aG
	}
	aP = N
aH:
	ad = aP
i:
	cA = m.G1
	if cA == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cK = m.G1
	if cK == 1 {
		P = ab
		Q = t
		R = H
		S = I
		T = p
		U = 2
		goto a
	}
	l = aR
	goto O
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = cj
	aK = ck
	goto az
aJ:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = L
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 8
	aR = 0
	goto j
aA:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aL = cr
	goto aB
aC:
	ct = m.G0
	aM = ct - 16
	m.G0 = aM
	cu = *(*int32)(unsafe.Add(a, _consts[89]))
	K = cu
	L = aM
	goto aD
aE:
	if K == 0 {
		goto aK
	}
	cw = *(*int32)(unsafe.Add(a, _consts[90]))
	if cw == 0 {
		ad = K
		goto i
	}
	m.StepsLeft = c - 1
	aN = Fn11127(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aN
	N = aN
	goto aF
aK:
	ad = 28494480
	goto i
aG:
	m.StepsLeft = c - 1
	cy = Fn11181(m, N)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aJ
	}
	aP = cy
	goto aH
aI:
	m.G0 = L + 16
	aR = ad
	goto j
P:
	if l == 0 {
		goto k
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if cM != 0 {
		goto k
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if cN == 0 {
		ah = b + 16
		goto e
	}
k:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aS = 0
	n = aS
	ae = base.B2i32(cO&1 == aS)
	goto Q
R:
	if ae != 0 {
		u = n
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aT == 0 {
		u = n
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	O = cQ
	af = aT
	ag = h + 12
	goto S
T:
	m.StepsLeft = c - 1
	cS = Fn9417(m, af, O, ag)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		P = n
		Q = t
		R = O
		S = af
		T = ag
		U = 3
		goto a
	}
	aU = cS
	goto U
V:
	if aU == 0 {
		u = n
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = cV
	goto W
X:
	aW = u
	goto Y
Z:
	aX = b
	goto aa
ab:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ah+78))))
	cZ = cY & 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cZ)
	goto ac
ae:
	m.G0 = h + 16
	m.StepsLeft = c
	return aY
}
func Fn10773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var fp, V, fq, fr, cb, fs, ft, fu, fv, fw, fx, fy, cc, cd, ce, fz int32
	var fA, fB, fC, fD, fE, W, fF, fG, fH, fI, fJ, cf, a3, a4, a5, fK int32
	var fL, cg, aB, fM, fN, fO, fP, fQ, fR, ch, fS, fT, a6, a7, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, ci, f2, f3, f4, f5, f6, f7, f8, f9, cj int32
	var ga, gb, gc, gd, ge, aC, aD, aE, aF, aG, aH, gf, gg, a8, ck, gh int32
	var cl, gi, cm, aI, gj, cn, gk, gl, gm, gn, gp, co, gq, gr, a9, ba int32
	var gs, gt, gu, gv, gw, gx, gy, bb, gz, gA, I, gB, cp, gC, gD, bc int32
	var gE, cq, gF, gG, cr, gH, cs, ct, gI, cu, cv, gJ, gK, gL, gM, gN int32
	var gO, cw, gP, gQ, gR, cx, gS, aJ, gT, gU, aK, gV, gW, gX, gY, gZ int32
	var X, g0, g1, g2, g3, g4, Y, J, cy, cz, bd, g5, g6, g7, g8, g9 int32
	var ha, hb, aL, hc, hd, cA, he, hf, be, x, hg, aM, hh, cB, hi, hj int32
	var aN, hk, hl, aO, hm, hn, cC, ho, bf, hp, hq, hr, bg, bh, bi, hs int32
	var cD, ht, hu, hv, bj, bk, bl, bm, bn, hw, hx, hy, hz, hA, hB, Z int32
	var hC, hD, hE, hF, bo, bp, bq, br, bs, bt, bu, hG, bv, cE, cF, cG int32
	var cH, cI, cJ, hH, hI, bw, hJ, hK, hL, hM, hN, hO, cK, hP, hQ, bx int32
	var by, hR, hS, hT, hU, hV, hW, hX, hY, cL, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, cM, h7, h8, h9, ia, ib, l, n, o, p, q, r, s, t int32
	var ic, id, ie, ig, ih, ii, u, ij, ik, il int32
	var im, in, io, ip, iq int64
	_, _, _, _, _, _ = fo, fp, fr, fu, fw, ht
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
	fJ = m.G1
	if fJ == 0 {
		goto Y
	}
	a4 = F
	a5 = G
Z:
	fK = m.G1
	if fK == 0 {
		goto aa
	}
	aB = w
ab:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	ge = m.G1
	if ge == 0 {
		goto ae
	}
	aC = aB
	aD = i
	aE = a4
	aF = c
	aG = a5
	aH = e
af:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
	aI = d
ah:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	aJ = aI
aj:
	gT = m.G1
	if gT == 0 {
		goto ak
	}
al:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 7) != 0 {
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
	hG = m.G1
	if hG == 0 {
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
	hH = m.G1
	if hH == 0 {
		goto aq
	}
	bw = cE
ar:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	ib = m.G1
	if ib == 0 {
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
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = t
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 36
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
	Fn5212(m, ac)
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
	Fn4395(m, ad)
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
	Fn5071(m, ae, bI)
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
	dS = Fn10003(m, ag)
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
	dW = Fn10727(m, d, c)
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
	el = Fn10727(m, al, am)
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
	es = Fn5113(m, k, 27873768)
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
	ex = Fn5113(m, ap, 27873832)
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
	im = *(*int64)(unsafe.Add(a, uint32(B+8)))
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	in = *(*int64)(unsafe.Add(a, uint32(eA+192)))
	if im == in {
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
	eC = Fn10105(m, aq)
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
	ft = m.G1
	if ft == 0 {
		goto bz
	}
d:
	fx = m.G1
	if fx == 0 {
		goto bA
	}
l:
	fI = m.G1
	if fI == 1 {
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
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = ce
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = U
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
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
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	fg = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn11470(m, az)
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
	fm = Fn10022(m, ca, H, D+12)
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
	fo = 28513360
	io = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[91])) = io + 1
	m.StepsLeft = b - 1
	fp = Fn10025(m, aA, H)
	a = m.M
	b = m.StepsLeft
	goto d
bx:
	m.StepsLeft = b - 1
	fr = Fn9473(m, V, 5013, 0)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fs = m.G1
	if fs == cb {
		cc = V
		cd = aA
		ce = cb
		goto m
	}
	goto by
bz:
	fu = 28513360
	ip = *(*int64)(unsafe.Add(a, _consts[91]))
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(V+12))))
	*(*int64)(unsafe.Add(a, _consts[91])) = ip + iq
	fv = *(*int32)(unsafe.Add(a, uint32(U+736)))
	if fv == H {
		goto d
	}
	m.StepsLeft = b - 1
	fw = Fn10025(m, aA, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9462(m, V)
	a = m.M
	b = m.StepsLeft
	goto d
bA:
	fy = *(*int32)(unsafe.Add(a, _consts[51]))
	if fy == 0 {
		goto bB
	}
bC:
	m.G0 = D + 16
	goto l
bB:
	m.StepsLeft = b - 1
	Fn11474(m, D+8)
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
	fL = Fn9988(m, c)
	a = m.M
	b = m.StepsLeft
	cg = fL
bE:
	aB = cg
	goto ab
bD:
	cg = c<<8 | 14
	goto bE
ac:
	fN = m.G1
	if fN == 2 {
		goto bF
	}
	a6 = d
	a7 = aB
bG:
	fU = m.G1
	fV = m.G1
	if fV == 2 {
		goto bH
	}
	ci = 0
bI:
	if base.B2i32(fU == 0)|base.B2i32(ci == 0) != 0 {
		goto bJ
	}
bK:
	f3 = m.G1
	if f3 == 0 {
		goto bL
	}
bM:
	gd = m.G1
	if gd == 1 {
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
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ch)))
	fT = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	a6 = fS
	a7 = fT
	goto bG
bN:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = a6
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = a7
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	goto bM
bH:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ci = f1
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn10721(m, 25290856, a6, a7)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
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
	gg = m.G0
	a8 = gg - 16
	m.G0 = a8
	m.StepsLeft = b - 1
	ck = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ck
	gh = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	m.StepsLeft = b - 1
	cl = Fn10839(m, gh)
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
	gi = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	cm = gi
	goto bP
ai:
	cn = 0
	gk = m.G1
	if gk == 2 {
		goto bQ
	}
	a9 = aI
	ba = cn
bR:
	gs = m.G1
	if gs == 2 {
		goto bS
	}
	bb = cn
bT:
	gz = m.G1
	if gz == 0 {
		goto bU
	}
	I = a9
bV:
	gB = m.G1
	cp = 0
	if base.B2i32(gB == cp)|base.B2i32(bb == cp) != 0 {
		goto bW
	}
	bc = ba
bX:
	gE = m.G1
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
	gI = m.G1
	if gI == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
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
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(co)))
	gr = *(*int32)(unsafe.Add(a, uint32(co)+4))
	a9 = gq
	ba = gr
	goto bR
o:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cv
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = I
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = cu
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cx = 0
	goto n
bS:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bb = gy
	goto bT
bU:
	m.StepsLeft = b - 1
	gA = Fn9967(m, a9)
	a = m.M
	b = m.StepsLeft
	I = gA
	goto bV
bW:
	m.StepsLeft = b - 1
	gC = Fn9689(m, I)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cu = ba
		cv = 0
		goto o
	}
	bc = gC
	goto bX
bY:
	cq = gE
	goto bZ
b0:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bb == 1) != 0 {
		goto b3
	}
	cs = I
b4:
	ct = cs
	goto b1
b3:
	m.StepsLeft = b - 1
	gG = Fn9674(m, I)
	a = m.M
	b = m.StepsLeft
	cr = 1
	gH = m.G1
	if gH == cr {
		cu = bc
		cv = cr
		goto o
	}
	cs = gG
	goto b4
b2:
	cx = ct
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	goto al
am:
	aK = 0
	gV = m.G1
	if gV == 2 {
		goto b5
	}
	Y = 25289285
	J = g
	cy = aK
	cz = aK
	bd = aK
b6:
	g5 = m.G1
	if g5 == 2 {
		goto b7
	}
	aL = aK
b8:
	hc = m.G1
	if hc == 0 {
		goto b9
	}
	be = cy
	x = cz
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
	aM = be
cc:
	hh = m.G1
	cB = 0
	if base.B2i32(hh == cB)|base.B2i32(aL == cB) != 0 {
		goto cd
	}
	aN = aM
ce:
	hk = m.G1
	if hk == 0 {
		goto cf
	}
	aO = bd
cg:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(aL == 1) != 0 {
		goto ch
	}
	bf = J
ci:
	hp = m.G1
	if hp == 0 {
		goto cj
	}
	bg = Y
	bh = bf
	bi = aN
ck:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(aL == 2) != 0 {
		goto cl
	}
p:
	hv = m.G1
	if hv == 0 {
		goto cm
	}
q:
	hF = m.G1
	if hF == 1 {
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
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	g1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = g0
	J = g4
	cy = g1
	cz = g2
	bd = g3
	goto b6
f:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bn
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bj
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bm
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 20
	goto q
b7:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	aL = hb
	goto b8
b9:
	hd = m.G0
	cA = hd - 16
	m.G0 = cA
	m.StepsLeft = b - 1
	he = Fn11010(m)
	a = m.M
	b = m.StepsLeft
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	be = base.B2i32(hf&-3 == 0)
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
	hi = Fn11132(m, aM)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bj = Y
		bk = J
		bl = aM
		bm = bd
		bn = 0
		goto f
	}
	aN = hi
	goto ce
cf:
	hl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = hl
	goto cg
ch:
	m.StepsLeft = b - 1
	hn = Fn5076(m, 0, aN, aO, Y, J)
	a = m.M
	b = m.StepsLeft
	cC = 1
	ho = m.G1
	if ho == cC {
		bj = Y
		bk = J
		bl = aN
		bm = aO
		bn = cC
		goto f
	}
	bf = hn
	goto ci
cj:
	hq = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bf
	hr = *(*int32)(unsafe.Add(a, _consts[82]))
	bg = hq
	bh = hr
	bi = x + 12
	goto ck
cl:
	cD = 1
	m.StepsLeft = b - 1
	ht = Fn10987(m, bg, bh, cD, bi)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == cD {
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
	hI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bw = hI
	goto ar
as:
	hK = m.G1
	if hK == 2 {
		goto cn
	}
	bx = bv
	by = bw
co:
	hR = m.G1
	hS = m.G1
	if hS == 2 {
		goto cp
	}
	cL = 0
cq:
	if base.B2i32(hR == 0)|base.B2i32(cL == 0) != 0 {
		goto cr
	}
cs:
	h0 = m.G1
	if h0 == 0 {
		goto ct
	}
cu:
	ia = m.G1
	if ia == 1 {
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
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(cK)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	bx = hP
	by = hQ
	goto co
cv:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bx
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = by
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 8
	goto cu
cp:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	cL = hY
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn10721(m, 25290856, bx, by)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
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
func Fn11039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9551(m, c)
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
	cx = Fn4393(m, bL)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		goto g
	}
h:
	m.G0 = ao + 16
	goto e
g:
	cy = *(*int32)(unsafe.Add(a, _consts[92]))
	X = ao
	ap = cy
	goto at
aB:
	cv = *(*int32)(unsafe.Add(a, _consts[51]))
	if cv != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cw = Fn8363(m)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto h
	}
	goto g
au:
	m.StepsLeft = b - 1
	cA = Fn4396(m, F)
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
	Fn5068(m, ap, 25209963, X)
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
	aY = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	cS = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	aZ = Fn10839(m, cS)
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
	da = Fn9967(m, at)
	a = m.M
	b = m.StepsLeft
	z = da
	goto aJ
aK:
	m.StepsLeft = b - 1
	dc = Fn9689(m, z)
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
	dg = Fn9674(m, z)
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
	H = 25289285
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
	dO = Fn11010(m)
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
	dS = Fn11132(m, ac)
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
	dX = Fn5076(m, 0, ad, ae, H, A)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	d1 = *(*int32)(unsafe.Add(a, _consts[82]))
	aA = d0
	aB = d1
	aC = o + 12
	goto a8
a9:
	bh = 1
	m.StepsLeft = b - 1
	d3 = Fn10987(m, aA, aB, bh, aC)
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
	eC = Fn7657(m, p, 7, 25170098, 3361)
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
	Fn11402(m, B, L, T)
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
	Fn5212(m, D)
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
	Fn11402(m, aI, aj, T)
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
func Fn11405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c9 = Fn8395(m, C, 4013, ay, ay)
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
	dg = Fn8395(m, R, 4013, aB, 0)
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
	dw = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(dw) <= uint32(E) {
		aH = S
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[94]))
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
		F = 28510356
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
	bA = 28511836
aX:
	F = bA
	goto c
aV:
	F = 28510352
	goto c
aU:
	F = 28510348
	goto c
aW:
	bA = 28510284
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
	dZ = Fn7610(m, aJ)
	a = m.M
	b = m.StepsLeft
	Y = dZ
	Z = 2
	aM = aL
	aa = aL + 15
	goto a4
a5:
	m.StepsLeft = b - 1
	d1 = Fn10593(m, Y, aa, 4945)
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
	d6 = Fn9547(m, ab)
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
	aO = 25378224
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
	eE = Fn9545(m, 120)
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
	Fn9396(m, x, aU, aO, af)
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
	aW = 25371340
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
	fi = Fn9391(m, aV, aW, ai)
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
	fM = Fn8388(m, ak, aZ)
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
	Fn8392(m, r, 25385743, I)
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
	f4 = Fn9552(m, i, 25271995, 17)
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
	gn = Fn8388(m, al, a1)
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
	Fn8392(m, r, 25385700, f)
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
	gF = *(*int32)(unsafe.Add(a, _consts[92]))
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
	gY = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gY
	aq = J + 8
	ar = J
	goto b0
b1:
	m.StepsLeft = b - 1
	g0 = Fn9602(m, aq)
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
	g4 = Fn7645(m, a8, as, a5)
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
func Fn11446(m *base.Module, l0 int32) int32 {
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
	if J == 27876088 {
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
	Fn5108(m, H, 27876088)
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
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aF == 0 {
		goto ab
	}
	ae = 27876217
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
	bP = Fn11456(m, P, O)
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
	Fn5109(m, t, 25226831)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(bZ) <= uint32(D) {
		aq = Q
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[94]))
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
	if b4&1 == 0 {
		goto ai
	}
	a3 = a2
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
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = b5
	goto aj
ak:
	ar = 0
	goto al
am:
	a4 = ar
	goto an
L:
	m.StepsLeft = b - 1
	b8 = Fn11412(m, h, as)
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
func Fn11502(m *base.Module, l0 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	I = cb
	an = am
	goto y
z:
	a1 = 0
	m.StepsLeft = b - 1
	Fn5068(m, I, 25178335, a1)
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
	cn = Fn7170(m, O, N)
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
	c0 = Fn10931(m, U, V, W, bl)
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
	c7 = Fn10992(m, 2, k, W)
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
	dJ = Fn10931(m, ad, ae, af, by)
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
	dQ = Fn10992(m, 2, l, af)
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
	eq = Fn8095(m, ah, aO)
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
	eF = Fn8105(m, aR)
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
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, i, f, O, aL, aM, q, r, s, t, C, D, bz, bA, bB int32
	var bC, bD, bE, bF, P, bG, aN, j, Q, bH, aO, ah, bI, aP, k, R int32
	var bJ, bK, u, E, F, g, ai, aQ, aR, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, bL, aS, aT, bM, bN, aU, aV, aW, aX, aY, aZ, a0, S int32
	var bO, v, w, a1, a2, a3, a4, at, bP, x, a5, T, G, h, H, au int32
	var a6, bQ, a7, U, V, W, X, Y, Z, aa, bR, a8, bS, bT, bU, bV int32
	var bW, bX, bY, a9, bZ, b0, b1, b2, b3, b4, b5, ba, b6, b7, av, b8 int32
	var bb, bc, b9, ca, cb, cc, cd, ce, cf, cg, bd, ch, ci, cj, ck, cl int32
	var be, cm, cn, I, aw, y, z, l, A, ab, n, o, co, p, ac, B int32
	var J, K, ad, L, N, ae, af, ag, cp, cq, cr, bf, bg, bh, ax, ay int32
	var cs, ct, bi, az, aA, cu, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var cv, cw, cx, cy, cz, cA, d, cB, cC, cD int32
	_ = b9
	e = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	i = l0
	f = l1
	O = l2
	aL = e
	aM = e
	q = e
	r = e
	s = e
	t = e
	C = e
	D = e
g:
	bz = m.G1
	if bz == 2 {
		goto h
	}
	P = e
i:
	bG = m.G1
	if bG == 0 {
		goto j
	}
	j = aL
	Q = aM
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	ah = Q
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	k = j
	R = ah
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	ao = R
	ap = q
	aq = r
	ar = s
	as = t
q:
	bL = m.G1
	aS = 0
	if base.B2i32(bL == aS)|base.B2i32(P == aS) != 0 {
		goto r
	}
	aU = k
s:
	aV = i
	aW = ao
	aX = ap
	aY = aq
	aZ = ar
	a0 = as
	S = aU
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	v = aV
	w = S
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	at = a0
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	U = v
	V = w
	W = a1
	X = a2
	Y = a3
	Z = a4
	aa = at
d:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(P == 1) != 0 {
		goto x
	}
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	I = U
	aw = V
	y = W
	z = X
	l = Y
	A = Z
	ab = aa
	n = C
	o = D
e:
	co = m.G1
	if co == 0 {
		goto A
	}
	B = I
	J = aw
	K = y
	ad = z
	L = l
	N = A
	ae = ab
	af = n
	ag = o
a:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(P == 2) != 0 {
		goto B
	}
	bf = B
C:
	bg = J
	bh = K
	ax = N
	ay = bf
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	bi = bg
F:
	az = ay
	aA = bi
G:
	cu = m.G1
	if cu == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bo
	f = by
	O = bp
	aL = bq
	aM = br
	q = bs
	r = bt
	s = bu
	t = bv
	C = bw
	D = bx
	goto g
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aJ
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 44
	m.StepsLeft = b
	return
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	P = bF
	goto i
j:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	j = aN
	Q = base.B2i32(aN == -1)
	goto k
l:
	if Q != 0 {
		U = i
		V = j
		W = Q
		X = q
		Y = r
		Z = s
		aa = t
		goto d
	}
	aO = base.B2i32(1073741823 <= uint32(j))
	if 1073741823 <= uint32(j) {
		U = i
		V = j
		W = aO
		X = q
		Y = r
		Z = s
		aa = t
		goto d
	}
	ah = aO
	goto m
n:
	if j != 0 {
		v = i
		w = j
		a1 = ah
		a2 = q
		a3 = r
		a4 = s
		at = t
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	k = aP
	R = base.B2i32(aP == 0)
	goto o
p:
	if R != 0 {
		aj = R
		ak = q
		al = r
		am = s
		an = t
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	u = *(*int32)(unsafe.Add(a, uint32(k+8)))
	E = bK - u
	F = k + u
	g = (-12 - F) & 3
	ai = base.B2i32(uint32(E) < uint32(g))
	if uint32(E) < uint32(g) {
		aj = F
		ak = g
		al = E
		am = u
		an = ai
		goto c
	}
	aQ = base.B2i32(uint32(E-g) < 4)
	if uint32(E-g) < 4 {
		aj = F
		ak = g
		al = aQ
		am = u
		an = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = g + u + 4
	aR = F + 12
	aV = aR
	aW = F
	aX = g
	aY = aQ
	aZ = u
	a0 = ai
	S = g + aR
	goto t
c:
	ao = aj
	ap = ak
	aq = al
	ar = am
	as = an
	goto q
r:
	aT = 4
	m.StepsLeft = b - 1
	bM = Fn11599(m, i, aT, aT)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aB = i
		aC = k
		aD = ao
		aE = ap
		aF = aq
		aG = ar
		aH = as
		aI = C
		aJ = D
		aK = 0
		goto b
	}
	aU = bM
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	m.StepsLeft = b
	return
w:
	x = w << 2
	a5 = 4
	T = x + a5
	G = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		B = v
		J = w
		K = G
		ad = h
		L = T
		N = x
		ae = at
		af = C
		ag = D
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+8)))
	au = H + h + 12
	if au != G+x {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(a7+(x-H)) < uint32(T) {
		I = v
		aw = w
		y = G
		z = h
		l = T
		A = x
		ab = a7
		n = H
		o = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = H + 4
	az = G
	aA = w
	goto G
J:
	a6 = h + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	I = v
	aw = a6
	y = G
	z = h
	l = T
	A = x
	ab = bQ
	n = H
	o = au
	goto e
x:
	a8 = 0
	bS = m.G1
	if bS == 2 {
		goto K
	}
	a9 = a8
L:
	bZ = m.G1
	if bZ == 2 {
		goto M
	}
	ba = a8
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	av = a9
P:
	b8 = m.G1
	bb = 0
	if base.B2i32(b8 == bb)|base.B2i32(ba == bb) != 0 {
		goto Q
	}
R:
	cb = m.G1
	if cb == 0 {
		goto S
	}
T:
	be = 1
	cm = m.G1
	if cm == be {
		aB = U
		aC = V
		aD = W
		aE = X
		aF = Y
		aG = Z
		aH = aa
		aI = C
		aJ = D
		aK = be
		goto b
	}
	goto y
K:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	a9 = bY
	goto L
U:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + bd
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = av
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + bd
	goto T
M:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ba = b5
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
	av = b7
	goto P
Q:
	bc = 1
	m.StepsLeft = b - 1
	b9 = Fn12669(m, 25393623, 33, bc, av)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == bc {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn12516(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	p = (0 - o) & 3
	ac = ab - n
	if uint32(ac) < uint32(p) {
		B = I
		J = p
		K = y
		ad = z
		L = l
		N = A
		ae = ac
		af = n
		ag = o
		goto a
	}
	if uint32(ac-p) < uint32(l) {
		B = I
		J = p
		K = y
		ad = z
		L = l
		N = A
		ae = ac
		af = n
		ag = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+8))) = l + n + p
	bg = p
	bh = y
	ax = A
	ay = p + o
	goto D
B:
	m.StepsLeft = b - 1
	cq = Fn11599(m, B, L, 4)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aB = B
		aC = J
		aD = K
		aE = ad
		aF = L
		aG = N
		aH = ae
		aI = af
		aJ = ag
		aK = 2
		goto b
	}
	bf = cq
	goto C
E:
	if ax != 0 {
		goto V
	}
W:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = ct
	goto F
V:
	base.MemoryCopy(m, ay, bh, ax)
	goto W
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = az
	*(*int32)(unsafe.Add(a, uint32(aA<<2+az))) = O
	goto I
}
func Fn12166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11708(m, A, q, d)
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
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25259582
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25299136
	*(*int32)(unsafe.Add(a, uint32(s))) = 25363008
	L = s
	goto I
J:
	m.StepsLeft = c - 1
	bU = Fn12663(m, 28479184, 25402502, L)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto N
	}
	goto K
L:
	m.StepsLeft = c - 1
	Fn12516(m)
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
	cG = Fn11599(m, F, 44, 4)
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
func Fn12750(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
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
