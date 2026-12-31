package p133

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p123"
	"unsafe"
)

func Fn250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, d, K, aa int32
	var ab, i, L, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, q, a8, r int32
	var s, f, a9, ac, ad, ba, bb, bc, bd, be, t, bf, bg, bh, bi, u int32
	var N, O, P, bj, bk, bl, bm, bn, bo, bp, bq, ae, af, br, bs, ag int32
	var bt, bu, bv, bw, bx, by, bz, v, bA, bB, bC, ah, bD, c, bE, n int32
	var bF, Q, bG, w, x, bH, ai, bI, aj, bJ, bK, bL, bM, bN, ak, bO int32
	var bP, g, al, bQ, bR, bS, bT, bU, bV, bW, am, bX, bY, R, bZ, b0 int32
	var S, b1, an, ao, b2, b3, ap, aq, b4, b5, b6, b7, b8, b9, ca, ar int32
	var cb, cc, cd, as, at, ce, y, cf, cg, au, z, T, ch, av, ci, aw int32
	var ax, e, A, B, cj, ck, cl, ay, C, az, aA, cm, cn, co, cp, aB int32
	var U, cq, cr, cs, aC, aD, aE, aF, ct, o, D, E, cu, aG, cv, cw int32
	var cx, cy, cz, V, cA, cB, cC, p, W, aH, cD, cE, cF, cG, cH, cI int32
	var cJ, X, cK, cL, F, aI, cM, aJ, aK, cN, cO, cP, cQ, Y, cR, aL int32
	var cS, cT, aM, aN, cU, cV, cW, cX, cY, cZ, Z, c0, c1, c2, c3, c4 int32
	var G, H, I, J, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	k = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	d = l0
	K = l1
	aa = k
	ab = k
	i = k
	L = k
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	l = k
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	r = K
	s = aa
	f = ab
k:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(l == ac) != 0 {
		goto l
	}
	c = r
m:
	bE = m.G1
	if bE != 0 {
		goto n
	}
	n = base.B2i32(c == 0)
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	w = n
	x = i
q:
	bH = m.G1
	if x != 0 {
		goto r
	}
	ai = 1
s:
	if ai != 0 {
		goto t
	}
	z = c
	T = w
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	e = z
	A = T
	B = x
w:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto x
	}
	if A != 0 {
		aE = e
		aF = A
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = ay
	az = base.B2i32(uint32(e) <= uint32(cl-ay))
z:
	if az != 0 {
		goto A
	}
	aA = 1
B:
	if aA != 0 {
		goto C
	}
	U = C
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aD = e
F:
	aE = aD
	aF = U
y:
	ct = m.G1
	if ct == 0 {
		goto G
	}
	o = aE
	D = aF
	E = B
b:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aT
	K = aY
	aa = aU
	ab = aV
	i = aW
	L = aX
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	m.StepsLeft = b
	return
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto i
j:
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = a8
	s = q + 4
	f = q
	goto k
l:
	ad = 2
	ba = m.G1
	if ba == ad {
		goto K
	}
	u = r
	N = 1
	O = s
	P = ad
L:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto M
	}
	ae = 0
N:
	if base.B2i32(bj == 0)|base.B2i32(ae == 0) != 0 {
		goto O
	}
	ag = u
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		G = r
		H = s
		I = i
		J = 0
		goto a
	}
	c = ah
	goto m
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bf
	N = bg
	O = bh
	P = bi
	goto L
R:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ah = 0
	goto c
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = bq
	goto N
O:
	af = 0
	m.StepsLeft = b - 1
	br = Fn8135(m, u, N, O, P, af)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto R
	}
	ag = br
	goto P
Q:
	ah = ag
	goto c
n:
	n = s
	goto o
p:
	if n != 0 {
		o = c
		D = n
		E = i
		goto b
	}
	if c&3 != 0 {
		o = c
		D = n
		E = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 5 {
		o = c
		D = Q
		E = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = Q
	x = base.B2i32(bG == 0)
	goto q
r:
	ai = bH
	goto s
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 1) != 0 {
		goto S
	}
	y = c
T:
	cf = m.G1
	if cf != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	au = cg
V:
	z = y
	T = au
	goto u
S:
	aj = 0
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	g = c
	al = aj
X:
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	am = aj
Z:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
	R = al
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	S = R
ad:
	b1 = m.G1
	an = 0
	if base.B2i32(b1 == an)|base.B2i32(am == an) != 0 {
		goto ae
	}
	ap = g
af:
	aq = ap
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	ce = m.G1
	if ce == at {
		G = c
		H = w
		I = x
		J = at
		goto a
	}
	y = as
	goto T
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	bP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = bO
	al = bP
	goto X
ai:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = S
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	as = 0
	goto d
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	am = bW
	goto Z
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	R = base.B2i32(bY&18432 == 2048)
	goto ab
ac:
	if R != 0 {
		aq = g
		goto ag
	}
	m.StepsLeft = b - 1
	b0 = Fn7656(m, g)
	a = m.M
	b = m.StepsLeft
	S = b0
	goto ad
ae:
	ao = 1
	m.StepsLeft = b - 1
	b2 = Fn9561(m, S, g, ao)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == ao {
		goto ai
	}
	ap = b2
	goto af
ah:
	as = aq
	goto d
U:
	au = w
	goto V
v:
	av = z + 16
	if T&8192 != 0 {
		goto aj
	}
	aw = av
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = ax
	A = base.B2i32(ax == 0)
	B = aw
	goto w
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = ci
	goto ak
x:
	C = A
	az = L
	goto z
A:
	aA = cj
	goto B
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto al
	}
am:
	co = m.G1
	if co != 0 {
		goto an
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = cp
ao:
	U = aB
	goto D
al:
	m.StepsLeft = b - 1
	Fn237(m, d, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		G = e
		H = C
		I = B
		J = 2
		goto a
	}
	goto am
an:
	aB = C
	goto ao
E:
	if e != 0 {
		goto ap
	}
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = cs + e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	aD = aC
	goto F
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cr+U, B, e)
	goto aq
G:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return
H:
	aG = 0
	cv = m.G1
	if cv == 2 {
		goto ar
	}
	p = o
	W = 5
	aH = aG
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	X = aG
au:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto av
	}
	F = base.B2i32(p != 10)
aw:
	if F != 0 {
		goto ax
	}
	aI = 1
ay:
	if aI != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	Y = F
aC:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
aG:
	c3 = m.G1
	if c3 == 1 {
		G = o
		H = D
		I = E
		J = 3
		goto a
	}
	goto I
ar:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	p = cA
	W = cB
	aH = cC
	goto as
e:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aN
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aM
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto aG
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	X = cJ
	goto au
av:
	F = aH
	goto aw
ax:
	aI = cK
	goto ay
az:
	cM = m.G1
	aJ = 0
	if base.B2i32(cM == aJ)|base.B2i32(X == aJ) != 0 {
		goto aH
	}
aI:
	cO = m.G1
	if cO == 0 {
		goto aJ
	}
	goto aA
aH:
	aK = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, aK)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aM = F
		aN = aK
		goto e
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cQ = Fn5143(m, p)
	a = m.M
	b = m.StepsLeft
	Y = cQ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5142(m, p, Y, W)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cS = m.G1
	if cS == aL {
		aM = Y
		aN = aL
		goto e
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	al = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ao = Fn10027(m, 25172716, 3)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = B
	goto J
o:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 426895435
	f = d + 32
	goto p
q:
	C = 1
	m.StepsLeft = b - 1
	at = Fn10915(m, e, n, C, f)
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
	az = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aB = Fn10915(m, c, q, N, r)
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
	aG = Fn10915(m, e, 37, P, d)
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
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	K = float64(0)
	s = g
	t = g
	u = g
	v = g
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
	K = ce
	s = aL
	t = aM
	u = aN
	v = aO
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
	a1 = Fn7484(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = h
		B = k
		C = i
		D = l
		E = O
		N = K
		F = s
		G = t
		H = u
		I = v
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
	a6 = Fn7484(m, i)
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
		N = K
		F = s
		G = t
		H = u
		I = v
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
		N = K
		F = s
		G = t
		H = u
		I = v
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
	cf = *(*float64)(unsafe.Add(a, uint32(X)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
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
	Fn5161(m, c, 25187920)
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
	ch = Fn4295(m, c)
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
	ci = Fn7722(m, c)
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
	Fn5161(m, c, 25187920)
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
	bG = Fn7699(m, c, aw, 25187920, 3505)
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
	bV = Fn502(m, h, o, x, W, P, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		A = h
		B = o
		C = x
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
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
	Fn514(m, ac, V, ad)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = ac
		B = V
		C = ad
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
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
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	K = float64(0)
	s = g
	t = g
	u = g
	v = g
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
	K = ce
	s = aL
	t = aM
	u = aN
	v = aO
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
	a1 = Fn7484(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = h
		B = k
		C = i
		D = l
		E = O
		N = K
		F = s
		G = t
		H = u
		I = v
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
	a6 = Fn7484(m, i)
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
		N = K
		F = s
		G = t
		H = u
		I = v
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
		N = K
		F = s
		G = t
		H = u
		I = v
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
	cf = *(*float64)(unsafe.Add(a, uint32(X)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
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
	Fn5161(m, c, 25187920)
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
	ch = Fn4295(m, c)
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
	ci = Fn7722(m, c)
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
	Fn5161(m, c, 25187920)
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
	bG = Fn7699(m, c, aw, 25187920, 3505)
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
	bV = Fn503(m, h, o, x, W, P, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		A = h
		B = o
		C = x
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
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
	Fn514(m, ac, V, ad)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = ac
		B = V
		C = ad
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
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
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a3, a4, a5, a6, a7, g, a8, a9, ba, bb, bc, bd, d, c, u int32
	var aq, ar, as, be, bf, bg, bh, bi, bj, bk, e, bl, bm, at, bn, z int32
	var bo, A, bp, au, B, bq, U, h, av, aw, ax, ay, V, az, aA, aB int32
	var W, aC, aD, br, v, X, aE, Y, C, i, bs, bt, D, bu, aF, bv int32
	var bw, bx, by, bz, E, bA, bB, bC, bD, F, Z, aa, ab, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, aG, bM, bN, aH, bO, bP, bQ, bR, bS, bT, bU int32
	var G, bV, bW, bX, aI, bY, H, bZ, b0, aJ, aK, b1, aL, ac, I, b2 int32
	var b3, aM, b4, j, b5, b6, b7, b8, b9, ca, cb, cc, J, cd, ce, cf int32
	var cg, K, ad, ae, af, ch, ci, cj, ck, cl, cm, cn, co, aN, cp, cq int32
	var aO, cr, cs, ct, cu, cv, cw, cx, L, cy, cz, cA, aP, cB, N, cC int32
	var k, aQ, l, cD, O, cE, ag, cF, aR, ah, ai, aS, cG, w, cH, cI int32
	var P, cJ, aT, aj, f, cK, cL, cM, n, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, Q, cV, cW, cX, cY, R, ak, al, am, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, aU, c7, c8, aV, c9, da, db, dc, dd, de, df, S, dg, dh int32
	var di, aW, dj, x, dk, an, aX, dl, dm, dn, do, dp, dq, dr, ds, T int32
	var dt, du, dv, dw, dx, dy, dz, ao, dA, aY, dB, dC, ap, dD, aZ, dE int32
	var dF, a0, a1, dG, dH, dI, dJ, dK, a2, dL, dM, dN, dO, dP, dQ, dR int32
	var o, dS, p, q, r, s, dT, dU, dV, dW, dX, dY, t, dZ, d0, d1 int32
	y = 0
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	d = l0
	c = l1
	u = l2
	aq = y
	ar = y
	as = y
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	e = y
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	Y = aq
	C = ar
	i = as
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	D = Y
r:
	bu = m.G1
	aF = 0
	if base.B2i32(bu == aF)|base.B2i32(e == aF) != 0 {
		goto s
	}
	H = D
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	ac = H
	I = C
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	j = ac
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	N = j
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	k = i
D:
	aQ = N
	l = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto F
	}
	aj = aQ
	f = l
G:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	n = aj
I:
	cN = m.G1
	if cN == 0 {
		goto J
	}
K:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	x = n
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	an = x
	aX = f
O:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	o = an
b:
	dS = m.G1
	if dS == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = a8
	c = bd
	u = a9
	aq = ba
	ar = bb
	as = bc
	goto l
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = s
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = b
	return 0
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	e = bk
	goto n
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(at)
	if c&3 == at {
		h = c
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bn == 0 {
		goto T
	}
	z = c + 1
	if z&3 == 0 {
		h = z
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bo == 0 {
		v = z
		goto d
	}
	A = c + 2
	if A&3 == 0 {
		h = A
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp == 0 {
		v = A
		goto d
	}
	au = 3
	B = c + au
	if B&au == 0 {
		h = B
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bq == 0 {
		v = B
		goto d
	}
	U = c + 4
	if U&3 != 0 {
		v = U
		goto d
	}
	h = U
c:
	av = h - 5
	aw = h - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	V = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = V
		goto U
	}
	aB = ay
	W = V
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if br != 0 {
		aB = aD
		W = W + aC
		goto V
	}
	v = aD
d:
	X = v - c
W:
	aE = 0
	Y = aE
	C = base.B2i32(X == aE)
	i = X
	goto p
T:
	X = 0
	goto W
q:
	if C != 0 {
		o = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bt
	goto r
s:
	bv = m.G1
	if bv == 2 {
		goto X
	}
	F = D
	Z = 100
	aa = c
	ab = u
Y:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	aG = 0
aa:
	if base.B2i32(bE == 0)|base.B2i32(aG == 0) != 0 {
		goto ab
	}
	aH = F
ac:
	bO = m.G1
	if bO == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bY = m.G1
	if bY == 1 {
		p = D
		q = C
		r = i
		s = 0
		goto a
	}
	H = aI
	goto t
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bA
	Z = bB
	aa = bC
	ab = bD
	goto Y
ae:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	aI = 0
	goto g
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aG = bL
	goto aa
ab:
	m.StepsLeft = b - 1
	bM = Fn617(m, F, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ae
	}
	aH = bM
	goto ac
ad:
	aI = aH
	goto g
u:
	if H != 0 {
		o = H
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if aJ == 0 {
		goto af
	}
	aL = aJ
ag:
	ac = aL
	I = 1024
	goto v
af:
	aK = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b1 != 68 {
		o = aK
		goto b
	}
	aL = aK
	goto ag
w:
	m.StepsLeft = b - 1
	b3 = Fn5838(m, 1024)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b4 = m.G1
	if b4 == aM {
		p = ac
		q = I
		r = i
		s = aM
		goto a
	}
	j = b3
	goto x
y:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto z
A:
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	K = j
	ad = 1024
	ae = c
	af = u
ai:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto aj
	}
	aN = 0
ak:
	if base.B2i32(ch == 0)|base.B2i32(aN == 0) != 0 {
		goto al
	}
	aO = K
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
		p = j
		q = I
		r = i
		s = 2
		goto a
	}
	N = aP
	goto B
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cd
	ad = ce
	ae = cf
	af = cg
	goto ai
ao:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aP = 0
	goto h
aj:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aN = co
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn617(m, K, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ao
	}
	aO = cp
	goto am
an:
	aP = aO
	goto h
C:
	if N != 0 {
		o = N
		goto b
	}
	k = i << 10
	goto D
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = m.G0
	ag = cE - 16
	m.G0 = ag
	if O == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	if cF != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn12770(m, O)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ag + 16
	aT = base.B2i32(uint32(k) <= uint32(l))
	if uint32(k) <= uint32(l) {
		an = aT
		aX = l
		goto O
	}
	aj = aT
	f = l << 1
	goto G
ap:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	if aR == 0 {
		goto aq
	}
	w = aR
ar:
	if w == 0 {
		P = w
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	if cH != 0 {
		P = w
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5763(m, cI, O)
	a = m.M
	b = m.StepsLeft
	goto f
e:
	m.StepsLeft = b - 1
	cJ = Fn5645(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, cJ, O)
	a = m.M
	b = m.StepsLeft
	goto f
aq:
	m.StepsLeft = b - 1
	ah = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	ai = 0
	if ah == ai {
		P = ai
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aS == 0 {
		P = ai
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	w = cG
	goto ar
H:
	m.StepsLeft = b - 1
	cL = Fn5838(m, f)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = aj
		q = f
		r = k
		s = 3
		goto a
	}
	n = cL
	goto I
J:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	goto K
L:
	cQ = m.G1
	if cQ == 2 {
		goto as
	}
	R = n
	ak = f
	al = c
	am = u
at:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	aU = 0
av:
	if base.B2i32(cZ == 0)|base.B2i32(aU == 0) != 0 {
		goto aw
	}
	aV = R
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dj = m.G1
	if dj == 1 {
		p = n
		q = f
		r = k
		s = 4
		goto a
	}
	x = aW
	goto M
as:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cV
	ak = cW
	al = cX
	am = cY
	goto at
az:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	aW = 0
	goto i
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aU = c6
	goto av
aw:
	m.StepsLeft = b - 1
	c7 = Fn617(m, R, ak, al, am)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto az
	}
	aV = c7
	goto ax
ay:
	aW = aV
	goto i
N:
	if x != 0 {
		o = x
		goto b
	}
	aQ = x
	l = f
	goto E
P:
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	T = c
aB:
	dt = m.G1
	if dt == 2 {
		goto aC
	}
	ao = 0
aD:
	dA = m.G1
	aY = 0
	if base.B2i32(dA == aY)|base.B2i32(ao == aY) != 0 {
		goto aE
	}
	ap = T
aF:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ao == 1) != 0 {
		goto aG
	}
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
aJ:
	dQ = m.G1
	if dQ == 1 {
		p = an
		q = aX
		r = k
		s = 5
		goto a
	}
	goto Q
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	T = ds
	goto aB
j:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a1
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + a2
	goto aJ
aC:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	ao = dz
	goto aD
aE:
	m.StepsLeft = b - 1
	dB = Fn5231(m, T)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		a0 = T
		a1 = 0
		goto j
	}
	ap = dB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5273(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dE = m.G1
	if dE == aZ {
		a0 = ap
		a1 = aZ
		goto j
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b
	return o
}
func Fn1113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, c, O, s, P int32
	var t, aq, ar, as, at, au, av, aw, f, ax, ay, Q, i, g, az, aA int32
	var R, S, y, F, e, aB, z, G, H, aC, T, aD, aE, U, aF, V int32
	var aG, W, A, h, aH, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	var aS, aT, aU, aV, X, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, aa, a6, a7, a8, a9, ba, ab, ac, bb, B, bc, C, bd, be, bf int32
	var D, bg, u, v, w, bh, bi, bj, I, J, K, bk, bl, E, bm, bn int32
	var bo, ad, ae, L, af, bp, bq, br, N, bs, bt, bu, j, k, l, n int32
	var o, bv, bw, bx, by, bz, bA, x, bB, bC, bD int32
	var p int64
	q = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	O = q
	s = q
	P = q
	t = q
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = q
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	i = O
	g = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = i
	F = s
	e = t
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	H = F
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	U = H
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	A = y
	h = U
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	B = A
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	D = C
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	u = D
	v = h
	w = e
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	I = u
	J = v
	K = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	E = c
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	ad = E
	ae = I
	L = J
	af = K
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	N = ad
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = al
	O = ap
	s = am
	P = an
	t = ao
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto g
h:
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	i = base.B2i32(c == 0)
	g = Q
	goto i
j:
	if i != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	if c&3 != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		u = i
		v = s
		w = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	y = S
	F = S
	e = R
	goto k
l:
	z = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 25647448 {
		U = z
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if G != 0 {
		z = G
		goto P
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, y, 25647448)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = c
		k = y
		l = H
		n = e
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	if e&1 == 0 {
		goto Q
	}
	W = V
R:
	A = g + 8
	h = W
	goto s
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aG
	goto R
t:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	d = A
T:
	aP = m.G1
	if aP == 2 {
		goto U
	}
	X = 0
V:
	aW = m.G1
	if d != 0 {
		goto W
	}
	Y = 1
X:
	if Y != 0 {
		goto Y
	}
Z:
	a0 = m.G1
	if a0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bb = m.G1
	if bb == ac {
		j = c
		k = A
		l = h
		n = e
		o = ac
		goto a
	}
	B = ab
	goto u
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto T
ab:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + aa
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + aa
	ab = 0
	goto c
U:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto V
W:
	Y = aW
	goto X
Y:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(X == Z) != 0 {
		goto ac
	}
ad:
	aZ = m.G1
	if aZ == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn12616(m, 25178690, 25299534, 690, 25255378)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	ab = 1
	goto c
v:
	if B == 0 {
		I = B
		J = h
		K = e
		goto D
	}
	C = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn829(m, h, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = C
		l = h
		n = e
		o = 2
		goto a
	}
	D = be
	goto y
z:
	if D == 0 {
		ad = c
		ae = D
		L = h
		af = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25215435)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	E = bl
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25178579, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = E
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	N = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, N, 25209015, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = N
		k = ae
		l = L
		n = af
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1118(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, c, O, s, P int32
	var t, aq, ar, as, at, au, av, aw, f, ax, ay, Q, i, g, az, aA int32
	var R, S, y, F, e, aB, z, G, H, aC, T, aD, aE, U, aF, V int32
	var aG, W, A, h, aH, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	var aS, aT, aU, aV, X, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, aa, a6, a7, a8, a9, ba, ab, ac, bb, B, bc, C, bd, be, bf int32
	var D, bg, u, v, w, bh, bi, bj, I, J, K, bk, bl, E, bm, bn int32
	var bo, ad, ae, L, af, bp, bq, br, N, bs, bt, bu, j, k, l, n int32
	var o, bv, bw, bx, by, bz, bA, x, bB, bC, bD int32
	var p int64
	q = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	O = q
	s = q
	P = q
	t = q
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = q
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	i = O
	g = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = i
	F = s
	e = t
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	H = F
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	U = H
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	A = y
	h = U
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	B = A
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	D = C
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	u = D
	v = h
	w = e
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	I = u
	J = v
	K = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	E = c
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	ad = E
	ae = I
	L = J
	af = K
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	N = ad
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = al
	O = ap
	s = am
	P = an
	t = ao
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto g
h:
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	i = base.B2i32(c == 0)
	g = Q
	goto i
j:
	if i != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	if c&3 != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		u = i
		v = s
		w = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	y = S
	F = S
	e = R
	goto k
l:
	z = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 25647448 {
		U = z
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if G != 0 {
		z = G
		goto P
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, y, 25647448)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = c
		k = y
		l = H
		n = e
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	if e&1 == 0 {
		goto Q
	}
	W = V
R:
	A = g + 8
	h = W
	goto s
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aG
	goto R
t:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	d = A
T:
	aP = m.G1
	if aP == 2 {
		goto U
	}
	X = 0
V:
	aW = m.G1
	if d != 0 {
		goto W
	}
	Y = 1
X:
	if Y != 0 {
		goto Y
	}
Z:
	a0 = m.G1
	if a0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bb = m.G1
	if bb == ac {
		j = c
		k = A
		l = h
		n = e
		o = ac
		goto a
	}
	B = ab
	goto u
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto T
ab:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + aa
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + aa
	ab = 0
	goto c
U:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto V
W:
	Y = aW
	goto X
Y:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(X == Z) != 0 {
		goto ac
	}
ad:
	aZ = m.G1
	if aZ == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn12616(m, 25178690, 25299534, 918, 25255445)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	ab = 1
	goto c
v:
	if B == 0 {
		I = B
		J = h
		K = e
		goto D
	}
	C = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn829(m, h, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = C
		l = h
		n = e
		o = 2
		goto a
	}
	D = be
	goto y
z:
	if D == 0 {
		ad = c
		ae = D
		L = h
		af = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25215435)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	E = bl
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25178656, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = E
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	N = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, N, 25209015, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = N
		k = ae
		l = L
		n = af
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1120(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, c, O, s, P int32
	var t, aq, ar, as, at, au, av, aw, f, ax, ay, Q, i, g, az, aA int32
	var R, S, y, F, e, aB, z, G, H, aC, T, aD, aE, U, aF, V int32
	var aG, W, A, h, aH, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	var aS, aT, aU, aV, X, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, aa, a6, a7, a8, a9, ba, ab, ac, bb, B, bc, C, bd, be, bf int32
	var D, bg, u, v, w, bh, bi, bj, I, J, K, bk, bl, E, bm, bn int32
	var bo, ad, ae, L, af, bp, bq, br, N, bs, bt, bu, j, k, l, n int32
	var o, bv, bw, bx, by, bz, bA, x, bB, bC, bD int32
	var p int64
	q = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	O = q
	s = q
	P = q
	t = q
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = q
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	i = O
	g = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = i
	F = s
	e = t
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	H = F
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	U = H
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	A = y
	h = U
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	B = A
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	D = C
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	u = D
	v = h
	w = e
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	I = u
	J = v
	K = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	E = c
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	ad = E
	ae = I
	L = J
	af = K
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	N = ad
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = al
	O = ap
	s = am
	P = an
	t = ao
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto g
h:
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	i = base.B2i32(c == 0)
	g = Q
	goto i
j:
	if i != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	if c&3 != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		u = i
		v = s
		w = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	y = S
	F = S
	e = R
	goto k
l:
	z = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 25647448 {
		U = z
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if G != 0 {
		z = G
		goto P
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, y, 25647448)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = c
		k = y
		l = H
		n = e
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	if e&1 == 0 {
		goto Q
	}
	W = V
R:
	A = g + 8
	h = W
	goto s
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aG
	goto R
t:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	d = A
T:
	aP = m.G1
	if aP == 2 {
		goto U
	}
	X = 0
V:
	aW = m.G1
	if d != 0 {
		goto W
	}
	Y = 1
X:
	if Y != 0 {
		goto Y
	}
Z:
	a0 = m.G1
	if a0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bb = m.G1
	if bb == ac {
		j = c
		k = A
		l = h
		n = e
		o = ac
		goto a
	}
	B = ab
	goto u
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto T
ab:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + aa
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + aa
	ab = 0
	goto c
U:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto V
W:
	Y = aW
	goto X
Y:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(X == Z) != 0 {
		goto ac
	}
ad:
	aZ = m.G1
	if aZ == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn12616(m, 25178690, 25299534, 973, 25255411)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	ab = 1
	goto c
v:
	if B == 0 {
		I = B
		J = h
		K = e
		goto D
	}
	C = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn829(m, h, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = C
		l = h
		n = e
		o = 2
		goto a
	}
	D = be
	goto y
z:
	if D == 0 {
		ad = c
		ae = D
		L = h
		af = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25215435)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	E = bl
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25178617, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = E
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	N = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, N, 25209015, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = N
		k = ae
		l = L
		n = af
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, g, j int32
	var h, i, n, k, z, ai, aj, ak, al, am, an, ao, v, ap, o, A int32
	var aq, B, ar, p, as, C, at, au, b, av, w, aw, ax, D, E, F int32
	var G, H, q, ay, az, r, aA, aB, I, aC, c, aD, J, aE, aF, l int32
	var aG, aH, aI, K, L, N, O, aJ, aK, aL, aM, aN, aO, e, aP, aQ int32
	var aR int32
	var P, aS, aT, x, y, aU, aV, s, t, Q, R, S, T, aW, aX, U int64
	var V int64
	u = 0
	P = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	g = l0
	j = l1
	h = l2
	i = l3
	n = l4
	k = l5
	z = u
	x = P
	y = P
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	v = u
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	o = z
	A = u
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	p = o
	s = x
	t = y
j:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	b = p
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	E = h
	F = i
n:
	G = E
	H = F
	q = b
	R = s
	S = t
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	r = G
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	c = r
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
u:
	l = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 44
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aS = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aT = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ab
	j = ah
	h = ac
	i = ad
	n = ae
	k = af
	z = ag
	x = aS
	y = aT
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = V
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 44
	m.StepsLeft = f
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	v = ao
	goto f
g:
	o = j
	A = base.B2i32(h == 0)
	goto h
i:
	if A != 0 {
		G = h
		H = i
		q = o
		R = x
		S = y
		goto o
	}
	if i != 0 {
		goto x
	}
	B = h
y:
	aU = *(*int64)(unsafe.Add(a, uint32(B)+12))
	aV = *(*int64)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+204))
	p = ar
	s = aU
	t = aV
	goto j
x:
	B = i
	goto y
k:
	m.StepsLeft = f - 1
	at = Fn7443(m, p, 19, 36, 4)
	a = m.M
	f = m.StepsLeft
	au = m.G1
	if au == 1 {
		K = h
		L = i
		N = p
		U = s
		V = t
		O = 0
		goto a
	}
	b = at
	goto l
m:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = w + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = aw&32767 | ax<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = D
	F = w
	goto n
p:
	if n != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(g)+204))
		r = az
		goto q
	}
	l = q
	goto v
r:
	m.StepsLeft = f - 1
	aB = Fn7443(m, r, 21, 32, 4)
	a = m.M
	f = m.StepsLeft
	I = 1
	aC = m.G1
	if aC == I {
		K = r
		L = H
		N = q
		U = R
		V = S
		O = I
		goto a
	}
	c = aB
	goto s
t:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = T
	*(*int64)(unsafe.Add(a, uint32(c+12))) = T
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 5376
	aW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	J = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = J + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE&32767 | aF<<15
	goto u
w:
	if j == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aH&32767 | aI&-32768
b:
	m.StepsLeft = f
	return l
}
func Fn1233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, c, C int32
	var K, L, D, v, N, aH, aI, aJ, aK, aL, aM, aN, E, aO, aP, O int32
	var P, w, g, o, aQ, Q, aR, h, p, aS, R, l, aT, x, q, d int32
	var aU, S, aV, aW, aX, aY, aZ, T, a0, a1, y, z, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, U, ba, bb, V, bc, bd, be, bf, bg, bh, bi, W int32
	var bj, bk, bl, X, bm, F, bn, e, G, Y, H, bo, Z, r, bp, aa int32
	var n, bq, A, br, ab, bs, bt, ac, ad, ae, af, ag, i, s, t, u int32
	var bu, bv, ah, I, ai, aj, bw, bx, by, bz, bA, bB, bC, ak, bD, bE int32
	var J, B, bF, bG, bH, bI, bJ, bK, bL, al, bM, bN, am, bO, an, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, ao, bX, bY, bZ, ap, b0, b1, aq, ar int32
	var as, at, au, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	k = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	C = l1
	K = k
	L = k
	D = k
	v = k
	N = k
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	E = k
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	w = K
	g = L
	o = N
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	h = w
	p = D
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	x = h
	q = p
	d = v
m:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(E == S) != 0 {
		goto n
	}
	F = x
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	ae = F
	af = g
	ag = q
q:
	i = ae
	s = af
	t = ag
	u = d
a:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	ah = i
	I = s
	ai = t
	aj = u
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(E == 1) != 0 {
		goto v
	}
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	C = aG
	K = aB
	L = aC
	D = aD
	v = aE
	N = aF
	goto e
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = au
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = o
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 28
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
	E = aN
	goto g
h:
	aP = m.G0
	O = aP - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	w = base.B2i32(P != 3)
	g = P
	o = O
	goto i
j:
	if w != 0 {
		ah = w
		I = g
		ai = D
		aj = v
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Q
	p = base.B2i32(Q != aR)
	goto k
l:
	if p != 0 {
		i = h
		s = g
		t = p
		u = v
		goto a
	}
	R = 1
	if h != 0 {
		goto y
	}
	l = R
z:
	if l <= h {
		i = h
		s = g
		t = p
		u = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aT
	q = l << 2
	d = l
	goto m
y:
	l = h << (uint(R) % 32)
	goto z
n:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	y = x
	z = q
B:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto C
	}
	U = 0
D:
	if base.B2i32(a2 == 0)|base.B2i32(U == 0) != 0 {
		goto E
	}
	V = y
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		aq = x
		ar = g
		as = q
		at = d
		au = 0
		goto b
	}
	F = X
	goto o
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	y = a0
	z = a1
	goto B
H:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	X = 0
	goto c
C:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	U = a9
	goto D
E:
	m.StepsLeft = b - 1
	ba = Fn5858(m, y, z, z)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto H
	}
	V = ba
	goto F
G:
	X = V
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d <= e {
		i = e
		s = g
		t = q
		u = d
		goto a
	}
	G = (d - e) & 3
	if G != 0 {
		goto I
	}
	r = e
J:
	bp = base.B2i32(4294967292 < uint32(e-d))
	if 4294967292 < uint32(e-d) {
		i = e
		s = bp
		t = r
		u = d
		goto a
	}
	aa = d - r
	n = r << 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n+bq))) = A
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(n+br+ab))) = A
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n+bs+8))) = A
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n+bt+12))) = A
	ac = n + 16
	ad = aa - ab
	if ad != 0 {
		aa = ad
		n = ac
		goto K
	}
	ae = e
	af = ac
	ag = r
	goto q
I:
	Y = G
	H = e << 2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bo+H))) = 0
	Z = Y - 1
	if Z != 0 {
		Y = Z
		H = H + 4
		goto L
	}
	r = G + e
	goto J
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+i<<2))) = C
	m.G0 = o + 16
	m.StepsLeft = b
	return c
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	goto u
v:
	by = m.G1
	if by == 2 {
		goto M
	}
	J = 25297350
	B = o
N:
	bF = m.G1
	if bF == 2 {
		goto O
	}
	al = 0
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
R:
	bO = m.G1
	an = 0
	if base.B2i32(bO == an)|base.B2i32(al == an) != 0 {
		goto S
	}
T:
	bQ = m.G1
	if bQ == 0 {
		goto U
	}
V:
	ap = 1
	b0 = m.G1
	if b0 == ap {
		aq = ah
		ar = I
		as = ai
		at = aj
		au = ap
		goto b
	}
	goto w
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	J = bD
	B = bE
	goto N
W:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	goto V
O:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	al = bL
	goto P
Q:
	bN = m.G0
	am = bN - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = B
	goto R
S:
	m.StepsLeft = b - 1
	Fn5127(m, J, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, N, O, P, Q, R, f, S, T, U, V, W, X, i, d, j int32
	var k, l, w, Y, Z, aa, ab, ac, ad, ae, q, af, n, ag, ah, r int32
	var ai, o, s, aj, x, ak, al, b, am, y, z, A, an, B, C, ao int32
	var ap, t, g, u, aq, ar, p, as, at, D, au, c, av, E, aw, ax int32
	var F, G, ay, H, I, J, az, aA, aB, aC, aD, aE, h, aF, aG, aH int32
	var K, aI, aJ, L, aK, aL, aM, aN, aO, aP int64
	v = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	i = l0
	d = l1
	j = l2
	k = l3
	l = l4
	w = v
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	q = v
f:
	af = m.G1
	if af != 0 {
		goto g
	}
	n = base.B2i32(d == 0)
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	o = i
	s = n
j:
	aj = m.G1
	x = 0
	if base.B2i32(aj == x)|base.B2i32(q == x) != 0 {
		goto k
	}
	b = s
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	g = o
	u = b
a:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	p = u
o:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	c = p
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	F = d
s:
	G = F
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = S
	d = T
	j = U
	k = V
	l = W
	w = X
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = e
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	q = ae
	goto f
g:
	n = w
	goto h
i:
	if n != 0 {
		g = i
		u = n
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(uint32(ah)>>8)&127 - 63
	switch r {
	case 0:
	default:
		g = i
		u = r
		goto a
	case 4:
		G = d
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+204))
	o = ai
	s = r
	goto j
k:
	m.StepsLeft = e - 1
	ak = Fn7443(m, o, 64, 36, 4)
	a = m.M
	e = m.StepsLeft
	al = m.G1
	if al == 1 {
		H = o
		I = s
		J = 0
		goto b
	}
	b = ak
	goto l
m:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = K
	*(*int64)(unsafe.Add(a, uint32(b+12))) = K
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B&32767 | C&-32768
	aI = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aJ
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	m.StepsLeft = e
	return b
v:
	A = y | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	B = A
	C = an
	goto w
n:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+204))
	p = ar
	goto o
p:
	m.StepsLeft = e - 1
	at = Fn7443(m, p, 67, 60, 4)
	a = m.M
	e = m.StepsLeft
	D = 1
	au = m.G1
	if au == D {
		H = g
		I = p
		J = D
		goto b
	}
	c = at
	goto q
r:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = L
	*(*int64)(unsafe.Add(a, uint32(c+12))) = L
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 17152
	aK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	E = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = E + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw&32767 | ax<<15
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aP
	F = c
	goto s
u:
	m.StepsLeft = e
	return G
}
func Fn1541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.StepsLeft = b - 1
	aE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aE
	bD = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bE = Fn10862(m, bD)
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
	m.StepsLeft = b - 1
	aF = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aF
	bH = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn10886(m, bH)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto aa
	}
	aH = 0
ab:
	m.G0 = ac + 16
	m.StepsLeft = b - 1
	bK = Fn10035(m, aH)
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
	b5 = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	ai = b5
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn4933(m, T, ae, af, ag, ah, ai)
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
	cn = Fn1573(m, e, f, o, g)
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
	Fn9598(m, c)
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
	cM = Fn5144(m, c, 25746460)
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
	Fn5243(m, c)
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
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	U = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25238697, 0)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25252640, 0)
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
	dg = Fn1574(m, z, V)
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
	dk = Fn11114(m, H)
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
	Fn9598(m, d)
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
	dI = Fn5144(m, d, 25746460)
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
	Fn5243(m, d)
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
	dS = *(*int32)(unsafe.Add(a, _consts[8]))
	W = dS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5099(m, W, 25238697, 0)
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
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = dX
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25252640, 0)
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
	ec = Fn1574(m, I, X)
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
	eh = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = eh
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, aA, 25266829, 0)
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
func Fn1578(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9653(m, d, o)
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
	Fn9595(m, d, v)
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
	Fn9653(m, d, f)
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
	Fn9595(m, d, i)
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
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, i, j, ar int32
	var ab, y, as, bp, bq, br, bs, bt, bu, bv, g, bw, at, ac, F, z int32
	var bx, au, G, by, bz, bA, bB, bC, H, bD, bE, bF, bG, e, k, A int32
	var av, bH, bI, bJ, bK, bL, bM, bN, ad, bO, l, bP, bQ, aw, ax, ay int32
	var I, J, bR, ae, az, bS, aA, bT, bU, bV, aB, bW, aC, K, L, bX int32
	var bY, af, bZ, aD, b0, b1, aE, aF, aG, aH, b2, b3, b4, b5, b6, b7 int32
	var N, b8, b9, ca, aI, cb, c, cc, O, cd, ce, cf, cg, ch, P, ci int32
	var cj, ck, cl, f, n, B, aJ, cm, cn, co, cp, cq, cr, cs, ag, ct int32
	var o, cu, cv, aK, aL, aM, Q, R, cw, ah, aN, cx, aO, cy, cz, cA int32
	var aP, cB, aQ, S, T, cC, cD, ai, cE, aR, cF, cG, aS, aT, aU, aV int32
	var cH, cI, cJ, cK, cL, cM, U, cN, cO, cP, aW, aX, cQ, d, cR, V int32
	var cS, cT, aj, C, W, cU, ak, al, cV, cW, am, cX, an, D, p, cY int32
	var cZ, c0, c1, c2, aY, X, E, c3, ao, c4, c5, c6, c7, c8, ap, c9 int32
	var da, db, q, Y, aZ, dc, dd, de, df, dg, dh, di, a0, dj, dk, Z int32
	var a1, dl, a2, dm, a3, dn, do, dp, a4, a5, a6, dq, dr, ds, dt, du int32
	var dv, dw, aq, dx, dy, dz, a7, dA, aa, dB, a8, a9, ba, dC, bb, bc int32
	var bd, dD, dE, dF, r, s, t, u, v, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	var dP int64
	x = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	i = l0
	j = l1
	ar = x
	ab = x
	y = x
	as = x
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	g = x
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	F = ar
	z = as
p:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(g == au) != 0 {
		goto q
	}
	c = ab
r:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	d = j
t:
	cR = m.G1
	if cR != 0 {
		goto u
	}
	V = base.B2i32(d == c)
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	C = V
	W = y
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	al = W
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	am = al
e:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	D = C
	p = am
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
b:
	c1 = m.G1
	if c1 == 0 {
		goto H
	}
	X = d
	E = D
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	aa = X
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
M:
	a8 = aa
	a9 = E
	ba = p
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	bb = a8
	bc = a9
	bd = ba
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bj
	j = bo
	ar = bk
	ab = bl
	y = bm
	as = bn
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	m.StepsLeft = b
	return 0
m:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	g = bv
	goto n
o:
	at = m.G0
	ac = at - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = j
	F = at
	z = ac
	goto p
q:
	G = 0
	by = m.G1
	if by == 2 {
		goto T
	}
	e = i
	k = 25746524
	A = G
	av = G
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	ad = G
W:
	bO = m.G1
	if bO != 0 {
		goto X
	}
	l = base.B2i32(e == 0)
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
	ay = G
	I = A
	J = l
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
ac:
	bS = m.G1
	aA = 0
	if base.B2i32(bS == aA)|base.B2i32(ad == aA) != 0 {
		goto ad
	}
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	K = I
	L = J
c:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	af = k
aj:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(ad == 1) != 0 {
		goto ak
	}
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G1
	if cb == 1 {
		r = j
		s = F
		t = ab
		u = y
		v = 0
		goto a
	}
	c = aI
	goto r
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e = bD
	k = bE
	A = bG
	av = bF
	goto U
g:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aH
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aI = 0
	goto f
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ad = bN
	goto W
X:
	l = av
	goto Y
Z:
	if l != 0 {
		K = A
		L = l
		goto c
	}
	if e&3 != 0 {
		K = A
		L = l
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ&31 != 12 {
		K = A
		L = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ax = aw & -2
	ay = ax
	I = aw
	J = ax
	goto aa
ab:
	ae = ay
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ae {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if az != 0 {
		ae = az
		goto an
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5139(m, J, k)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aE = k
		aF = I
		aG = J
		aH = 0
		goto g
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aB = e + 20
	if I&1 != 0 {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW
ap:
	aI = aC
	goto f
ao:
	aC = aB
	goto ap
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	af = bY
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5140(m, e, af)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b0 = m.G1
	if b0 == aD {
		aE = af
		aF = K
		aG = L
		aH = aD
		goto g
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = 0
	cd = m.G1
	if cd == 2 {
		goto aq
	}
	f = j
	n = 25746524
	B = O
	aJ = O
ar:
	cm = m.G1
	if cm == 2 {
		goto as
	}
	ag = O
at:
	ct = m.G1
	if ct != 0 {
		goto au
	}
	o = base.B2i32(f == 0)
av:
	cu = m.G1
	if cu == 0 {
		goto aw
	}
	aM = O
	Q = B
	R = o
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
az:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(ag == aO) != 0 {
		goto aA
	}
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	S = Q
	T = R
d:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	ai = n
aG:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ag == 1) != 0 {
		goto aH
	}
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = 1
	cQ = m.G1
	if cQ == aX {
		r = j
		s = F
		t = c
		u = y
		v = aX
		goto a
	}
	d = aW
	goto t
aq:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f = ci
	n = cj
	B = cl
	aJ = ck
	goto ar
i:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aV
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aT
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	aW = 0
	goto h
as:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ag = cs
	goto at
au:
	o = aJ
	goto av
aw:
	if o != 0 {
		S = B
		T = o
		goto d
	}
	if f&3 != 0 {
		S = B
		T = o
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv&31 != 12 {
		S = B
		T = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aL = aK & -2
	aM = aL
	Q = aK
	R = aL
	goto ax
ay:
	ah = aM
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == ah {
		goto aD
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aN != 0 {
		ah = aN
		goto aK
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5139(m, R, n)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aS = n
		aT = Q
		aU = R
		aV = 0
		goto i
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aP = f + 20
	if Q&1 != 0 {
		goto aL
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cB
aM:
	aW = aQ
	goto h
aL:
	aQ = aP
	goto aM
aF:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = cD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5140(m, f, ai)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cF = m.G1
	if cF == aR {
		aS = ai
		aT = S
		aU = T
		aV = aR
		goto i
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = F
	goto v
w:
	if V != 0 {
		a8 = d
		a9 = V
		ba = y
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	C = aj
	W = base.B2i32(aj == 0)
	goto x
y:
	if W != 0 {
		am = W
		goto e
	}
	ak = C & 3
	if ak != 0 {
		am = ak
		goto e
	}
	al = ak
	goto z
A:
	m.StepsLeft = b - 1
	Fn5669(m, i, C)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		r = d
		s = C
		t = c
		u = al
		v = 2
		goto a
	}
	goto B
C:
	dP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dP
	D = an
	p = base.B2i32(an == 0)
	goto D
E:
	if p != 0 {
		goto b
	}
	if D&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5669(m, i, D)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		r = d
		s = D
		t = c
		u = p
		v = 3
		goto a
	}
	goto b
H:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(c2)
	aY = 16
	X = d + aY
	E = c + aY
	goto I
J:
	ao = 0
	c4 = m.G1
	if c4 == 2 {
		goto aN
	}
	q = E
	Y = X
	aZ = ao
aO:
	dc = m.G1
	if dc == 2 {
		goto aP
	}
	a0 = ao
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
	Z = aZ
	a1 = ao
aS:
	dl = m.G1
	if a1 != 0 {
		goto aT
	}
	a2 = 1
aU:
	if a2 != 0 {
		goto aV
	}
	a6 = Z
aW:
	dq = m.G1
	if dq == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		r = X
		s = E
		t = c
		u = p
		v = 4
		goto a
	}
	aa = a7
	goto K
aN:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	da = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	q = c9
	Y = da
	aZ = db
	goto aO
aY:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = q
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = Z
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	a7 = 0
	goto j
aP:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a0 = di
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn9035(m, q, Y)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = 0
	a1 = dk
	goto aS
aT:
	a2 = dl
	goto aU
aV:
	dm = m.G1
	a3 = 0
	if base.B2i32(dm == a3)|base.B2i32(a0 == a3) != 0 {
		goto aZ
	}
a0:
	do = m.G1
	if do != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn9035(m, q, Y)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if dp != 0 {
		goto a2
	}
	a4 = -5
a3:
	a5 = a4
a4:
	a6 = a5
	goto aW
aZ:
	m.StepsLeft = b - 1
	Fn5820(m)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aY
	}
	goto a0
a1:
	a5 = Z
	goto a4
a2:
	a4 = 0
	goto a3
aX:
	a7 = a6
	goto j
L:
	if aa != 0 {
		bb = aa
		bc = E
		bd = p
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	goto M
O:
	m.G0 = z + 16
	m.StepsLeft = b
	return i
Q:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		r = bb
		s = bc
		t = c
		u = bd
		v = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2151(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, as, at, au, av, aw, q, ax, ay, az, aA, aB, c, T, r, U int32
	var s, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, V, g, t, aL, aM int32
	var W, X, u, H, d, aN, C, I, J, aO, Y, aP, aQ, D, aR, Z int32
	var K, aa, v, f, aS, aT, ab, aU, w, aV, ac, x, ad, aW, ae, aX int32
	var af, aY, aZ, a0, a1, a2, ag, a3, a4, E, ah, a5, a6, a7, a8, a9 int32
	var ba, bb, ai, bc, bd, F, be, aj, L, bf, bg, h, bh, ak, bi, al int32
	var bj, bk, bl, bm, bn, bo, am, bp, bq, br, an, bs, ao, N, bt, i int32
	var y, z, A, bu, bv, bw, ap, O, P, Q, bx, by, G, bz, bA, bB int32
	var R, aq, S, ar, bC, bD, bE, j, k, l, n, o, bF, bG, bH, bI int32
	var bJ, bK, B, bL, bM, bN int32
	p = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	c = l0
	T = p
	r = p
	U = p
	s = p
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = p
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = T
	t = U
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	u = g
	H = r
	d = s
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	J = H
m:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(e == Y) != 0 {
		goto n
	}
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	D = J
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	v = c
	f = u
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	w = D
u:
	aV = m.G1
	if aV != 0 {
		goto v
	}
	if w < 0 {
		R = v
		aq = f
		S = w
		ar = d
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	x = ac
	ad = base.B2i32(1073741823 < uint32(ac))
x:
	aW = m.G1
	if ad|aW == 0 {
		goto y
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	ao = x
A:
	N = ao
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	i = N
	y = f
	z = w
	A = d
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	ap = i
	O = y
	P = z
	Q = A
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	G = ap
I:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	R = G
	aq = O
	S = P
	ar = Q
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 5) != 0 {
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
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ax
	T = aB
	r = aA
	U = ay
	s = az
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = o
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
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
	aK = m.G0
	V = aK - 16
	m.G0 = V
	g = base.B2i32(c == 0)
	t = V
	goto i
j:
	if g != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	if c&3 != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 != 12 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	u = X
	H = X
	d = W
	goto k
l:
	C = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27717988 {
		D = C
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto P
	}
	J = I
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, u, 27717988)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = c
		k = u
		l = J
		n = d
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = c + 20
	if d&1 == 0 {
		goto Q
	}
	aa = Z
R:
	v = aa
	f = t + 12
	goto s
Q:
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	if K == 0 {
		ap = K
		O = u
		P = D
		Q = d
		goto G
	}
	aa = K
	goto R
t:
	m.StepsLeft = b - 1
	aT = Fn2126(m, v, f)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aU = m.G1
	if aU == ab {
		j = v
		k = f
		l = D
		n = d
		o = ab
		goto a
	}
	w = aT
	goto u
v:
	x = v
	ad = f
	goto x
y:
	ae = 1
	N = x<<(uint(ae)%32) | ae
	goto B
z:
	af = 0
	aY = m.G1
	if aY == 2 {
		goto S
	}
	E = x
	ah = af
T:
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	ai = af
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	F = ah
X:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(ai == aj) != 0 {
		goto Y
	}
	h = F
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		j = x
		k = f
		l = w
		n = d
		o = 2
		goto a
	}
	ao = an
	goto A
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	E = a3
	ah = a4
	goto T
ab:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = F
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	an = 0
	goto c
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	F = bd
	goto X
Y:
	L = 1
	m.StepsLeft = b - 1
	bf = Fn4236(m, F, L, L)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == L {
		goto ab
	}
	h = bf
	goto Z
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&16384 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	al = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = al
	an = h
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = ak&-16744449 | 32768
	al = E
	goto ad
C:
	m.G0 = t + 16
	m.StepsLeft = b
	return N
D:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25218094)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = i
		k = y
		l = z
		n = A
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	G = by
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25186842, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2160(m, R, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = R
		k = aq
		l = S
		n = ar
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2152(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, as, at, au, av, aw, q, ax, ay, az, aA, aB, c, T, r, U int32
	var s, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, V, g, t, aL, aM int32
	var W, X, u, H, d, aN, C, I, J, aO, Y, aP, aQ, D, aR, Z int32
	var K, aa, v, f, aS, aT, ab, aU, w, aV, ac, x, ad, aW, ae, aX int32
	var af, aY, aZ, a0, a1, a2, ag, a3, a4, E, ah, a5, a6, a7, a8, a9 int32
	var ba, bb, ai, bc, bd, F, be, aj, L, bf, bg, h, bh, ak, bi, al int32
	var bj, bk, bl, bm, bn, bo, am, bp, bq, br, an, bs, ao, N, bt, i int32
	var y, z, A, bu, bv, bw, ap, O, P, Q, bx, by, G, bz, bA, bB int32
	var R, aq, S, ar, bC, bD, bE, j, k, l, n, o, bF, bG, bH, bI int32
	var bJ, bK, B, bL, bM, bN int32
	p = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	c = l0
	T = p
	r = p
	U = p
	s = p
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = p
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = T
	t = U
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	u = g
	H = r
	d = s
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	J = H
m:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(e == Y) != 0 {
		goto n
	}
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	D = J
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	v = c
	f = u
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	w = D
u:
	aV = m.G1
	if aV != 0 {
		goto v
	}
	if w < 0 {
		R = v
		aq = f
		S = w
		ar = d
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	x = ac
	ad = base.B2i32(1073741823 < uint32(ac))
x:
	aW = m.G1
	if ad|aW == 0 {
		goto y
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	ao = x
A:
	N = ao
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	i = N
	y = f
	z = w
	A = d
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	ap = i
	O = y
	P = z
	Q = A
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	G = ap
I:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	R = G
	aq = O
	S = P
	ar = Q
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 5) != 0 {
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
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ax
	T = aB
	r = aA
	U = ay
	s = az
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = o
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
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
	aK = m.G0
	V = aK - 16
	m.G0 = V
	g = base.B2i32(c == 0)
	t = V
	goto i
j:
	if g != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	if c&3 != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 != 12 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	u = X
	H = X
	d = W
	goto k
l:
	C = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27717988 {
		D = C
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto P
	}
	J = I
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, u, 27717988)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = c
		k = u
		l = J
		n = d
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = c + 20
	if d&1 == 0 {
		goto Q
	}
	aa = Z
R:
	v = aa
	f = t + 12
	goto s
Q:
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	if K == 0 {
		ap = K
		O = u
		P = D
		Q = d
		goto G
	}
	aa = K
	goto R
t:
	m.StepsLeft = b - 1
	aT = Fn2128(m, v, f)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aU = m.G1
	if aU == ab {
		j = v
		k = f
		l = D
		n = d
		o = ab
		goto a
	}
	w = aT
	goto u
v:
	x = v
	ad = f
	goto x
y:
	ae = 1
	N = x<<(uint(ae)%32) | ae
	goto B
z:
	af = 0
	aY = m.G1
	if aY == 2 {
		goto S
	}
	E = x
	ah = af
T:
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	ai = af
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	F = ah
X:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(ai == aj) != 0 {
		goto Y
	}
	h = F
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		j = x
		k = f
		l = w
		n = d
		o = 2
		goto a
	}
	ao = an
	goto A
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	E = a3
	ah = a4
	goto T
ab:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = F
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	an = 0
	goto c
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	F = bd
	goto X
Y:
	L = 1
	m.StepsLeft = b - 1
	bf = Fn4236(m, F, L, L)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == L {
		goto ab
	}
	h = bf
	goto Z
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&16384 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	al = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = al
	an = h
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = ak&-16744449 | 32768
	al = E
	goto ad
C:
	m.G0 = t + 16
	m.StepsLeft = b
	return N
D:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25218094)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = i
		k = y
		l = z
		n = A
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	G = by
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25186842, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2160(m, R, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = R
		k = aq
		l = S
		n = ar
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2157(m *base.Module, l0 int32) int32 {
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
	aa = base.B2i32(q == 27717988)
	if q == 27717988 {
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
	Fn5139(m, J, 27717988)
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
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	L = bp
	goto ab
ac:
	m.StepsLeft = b - 1
	br = Fn5665(m, L, 8, 40)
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
	bM = Fn6067(m, t, v, w)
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
	Fn5140(m, k, 25218094)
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
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	W = bU
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5099(m, W, 25186842, 0)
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
func Fn2161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aj, ak, al, am, an, w, ao, ap, aq, ar, c, S, o, p, as int32
	var at, au, av, aw, ax, ay, f, az, l, aA, aB, T, U, x, H, d int32
	var aC, y, I, J, aD, V, aE, aF, z, aG, W, X, A, Y, Z, aa int32
	var e, K, aH, aI, ab, aJ, B, aK, aL, C, ac, ad, D, aM, aN, q int32
	var aO, aP, aQ, aR, aS, aT, r, aU, ae, af, L, E, aV, n, s, t int32
	var u, aW, aX, aY, ag, N, O, P, aZ, a0, F, a1, a2, a3, Q, ah int32
	var R, ai, a4, a5, a6, g, h, i, j, k, a7, a8, a9, ba, bb, bc int32
	var G, bd, be, bf int32
	_ = aP
	v = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	c = l0
	S = v
	o = v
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
	x = l
	H = o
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
	L = C
	E = B
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	n = e
	s = L
	t = E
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
	ah = N
	R = O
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
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ao
	S = ar
	o = aq
	p = ap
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
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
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
		s = l
		t = o
		u = p
		goto b
	}
	if c&3 != 0 {
		n = c
		s = l
		t = o
		u = p
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		n = c
		s = l
		t = o
		u = p
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	x = U
	H = U
	d = T
	goto j
k:
	y = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27717988 {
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
	Fn5139(m, x, 27717988)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		g = c
		h = x
		i = J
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
		N = Y
		O = z
		P = d
		goto E
	}
	Z = A
	aa = Y
	goto Q
s:
	m.StepsLeft = b - 1
	aI = Fn2129(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aJ = m.G1
	if aJ == ab {
		g = e
		h = K
		i = z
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
	ad = C
	D = B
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
	L = af
	E = r
	goto z
S:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+356))
	q = aN
	goto T
U:
	m.StepsLeft = b - 1
	aP = Fn11114(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = e
		h = q
		i = D
		j = d
		k = 2
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	aS = Fn2129(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = e
		h = q
		i = D
		j = d
		k = 3
		goto a
	}
	r = aS
	goto X
Y:
	ae = base.B2i32(0 <= r)
	if 0 <= r {
		ad = ae
		D = r
		goto R
	}
	af = ae
	goto Z
A:
	if E != -1 {
		Q = e
		ah = L
		R = E
		ai = d
		goto K
	}
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn5140(m, n, 25218094)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	F = a0
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25186842, 0)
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
	Fn2160(m, Q, R)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = Q
		h = ah
		i = R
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
func Fn2273(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a1, a2, a3, a4, a5, O, a6, a7, a8, c, r, aj, a9, ba, bb int32
	var bc, bd, be, bf, d, bg, l, bh, bi, ak, al, am, e, f, bj, P int32
	var an, bk, ao, bl, bm, bn, ap, bo, x, bp, bq, Q, y, br, z, bs int32
	var bt, bu, bv, bw, A, bx, by, bz, bA, s, B, R, aq, bB, bC, bD int32
	var bE, bF, bG, bH, ar, bI, bJ, as, n, at, bK, C, bL, au, o, S int32
	var bM, av, bN, bO, bP, bQ, T, aw, bR, ax, ay, az, U, bS, bT, bU int32
	var bV, bW, bX, bY, D, bZ, b0, b1, aA, aB, b2, p, b3, aC, aD, b4 int32
	var V, b5, b6, b7, b8, b9, W, ca, cb, cc, t, aE, aF, cd, ce, cf int32
	var cg, ch, ci, cj, aG, ck, aH, cl, E, F, cm, aI, X, cn, co, k int32
	var cp, Y, aJ, cq, aK, aL, cr, cs, ct, cu, cv, cw, Z, cx, cy, cz int32
	var aM, cA, aa, cB, q, u, v, cC, cD, cE, ab, G, H, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, I, cN, cO, cP, cQ, cR, cS, cT, ac, cU, aN int32
	var cV, cW, J, cX, cY, aO, cZ, aP, c0, aQ, aR, c1, c2, c3, c4, c5 int32
	var aS, c6, c7, c8, c9, da, aT, db, K, dc, dd, de, ad, ae, af, df int32
	var dg, dh, di, dj, dk, dl, dm, L, dn, do, dp, dq, dr, ds, dt, ag int32
	var du, aU, dv, dw, N, dx, dy, aV, dz, aW, dA, aX, aY, dB, dC, dD int32
	var dE, dF, aZ, dG, dH, dI, dJ, dK, a0, dL, ah, dM, dN, dO, g, h int32
	var i, j, dP, dQ, dR, dS, dT, dU, ai, dV, dW, dX int32
	w = 0
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	c = l0
	r = w
	aj = w
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	d = w
m:
	bg = m.G1
	if bg != 0 {
		goto n
	}
	l = base.B2i32(c == 0)
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	am = w
	e = r
	f = l
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
s:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(d == ao) != 0 {
		goto t
	}
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	y = c
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	p = y
A:
	b3 = m.G1
	aC = 0
	if base.B2i32(b3 == aC)&base.B2i32(aC <= p+1073741824) != 0 {
		goto B
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aa = p
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	q = aa
	u = e
	v = f
b:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	ab = q
	G = u
	H = v
I:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	K = ab
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	ad = K
	ae = G
	af = H
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	ah = ad
Q:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c = a6
	r = a8
	aj = a7
	goto k
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = h
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	m.StepsLeft = b
	return 0
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	d = bf
	goto m
n:
	l = aj
	goto o
p:
	if l != 0 {
		q = c
		u = r
		v = l
		goto b
	}
	if c&3 != 0 {
		q = c
		u = r
		v = l
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi&31 != 12 {
		q = c
		u = r
		v = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = ak & -2
	am = al
	e = ak
	f = al
	goto q
r:
	P = am
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27718248 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if an != 0 {
		P = an
		goto U
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27718248)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = c
		h = e
		i = f
		j = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ap = c + 20
	if e&1 == 0 {
		goto V
	}
	x = ap
W:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+52)))
	if bq&2 != 0 {
		ab = x
		G = e
		H = f
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		ad = Q
		ae = e
		af = f
		goto O
	}
	y = Q
	goto y
V:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	x = bo
	goto W
z:
	z = 0
	bs = m.G1
	if bs == 2 {
		goto X
	}
	s = y
	B = 99
	R = z
	aq = z
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	ar = z
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	n = aq
	at = z
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	o = B
	S = R
ae:
	bM = m.G1
	av = 0
	if base.B2i32(bM == av)|base.B2i32(ar == av) != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
	T = o
	aw = S
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	az = T
ak:
	U = az
c:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	b2 = m.G1
	if b2 == aB {
		g = y
		h = e
		i = f
		j = aB
		goto a
	}
	p = aA
	goto A
X:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	by = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = bx
	B = by
	R = bz
	aq = bA
	goto Y
am:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aA = 0
	goto d
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = bH
	goto aa
ab:
	bJ = m.G0
	as = bJ - 16
	m.G0 = as
	n = as
	at = base.B2i32(B != 99)
	goto ac
ad:
	if at != 0 {
		T = B
		aw = R
		goto ai
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+376))
	*(*int32)(unsafe.Add(a, uint32(C)+380)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	au = n + 12
	*(*int32)(unsafe.Add(a, uint32(C)+552)) = au
	o = C
	S = au
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2288(m, s)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto am
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+552)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(o)+384))
	*(*int32)(unsafe.Add(a, uint32(o)+380)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	U = bQ
	goto c
aj:
	ax = T<<2 + s + 164
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aw == 0 {
		U = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = ay
	goto ak
al:
	m.G0 = n + 16
	aA = U
	goto d
B:
	aD = 1
	m.StepsLeft = b
	return p<<(uint(aD)%32) | aD
C:
	V = 0
	b5 = m.G1
	if b5 == 2 {
		goto an
	}
	t = p
	aE = V
	aF = V
ao:
	cd = m.G1
	if cd == 2 {
		goto ap
	}
	aG = V
aq:
	ck = m.G1
	if ck == 0 {
		goto ar
	}
	E = aE
	F = aF
as:
	cm = m.G1
	aI = 0
	if base.B2i32(cm == aI)|base.B2i32(aG == aI) != 0 {
		goto at
	}
	k = E
au:
	cp = m.G1
	if cp == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		g = p
		h = e
		i = f
		j = 2
		goto a
	}
	aa = aM
	goto D
an:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	t = ca
	aE = cb
	aF = cc
	goto ao
aw:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = F
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	aM = 0
	goto e
ap:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aG = cj
	goto aq
ar:
	aH = t >> 31
	cl = *(*int32)(unsafe.Add(a, _consts[10]))
	E = cl
	F = aH ^ t - aH
	goto as
at:
	X = 1
	m.StepsLeft = b - 1
	cn = Fn4236(m, E, X, X)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == X {
		goto aw
	}
	k = cn
	goto au
av:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y&16384 != 0 {
		goto ax
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = F
	aK = Y
	aL = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aL
	if t < 0 {
		goto az
	}
aA:
	aM = k
	goto e
ax:
	aJ = Y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	aK = aJ
	aL = F
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(k))) = aK & -8193
	goto aA
E:
	m.StepsLeft = b
	return aa
F:
	m.StepsLeft = b - 1
	Fn5140(m, q, 25181882)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = q
		h = u
		i = v
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	I = 25229473
aC:
	cN = m.G1
	if cN == 2 {
		goto aD
	}
	ac = 0
aE:
	cU = m.G1
	aN = 0
	if base.B2i32(cU == aN)|base.B2i32(ac == aN) != 0 {
		goto aF
	}
	J = I
aG:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ac == 1) != 0 {
		goto aH
	}
	aP = J
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		g = ab
		h = G
		i = H
		j = 4
		goto a
	}
	K = aT
	goto K
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	I = cM
	goto aC
g:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aS
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aS
	aT = 0
	goto f
aD:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ac = cT
	goto aE
aF:
	m.StepsLeft = b - 1
	cV = Fn9580(m, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aQ = I
		aR = 0
		goto g
	}
	J = cV
	goto aG
aH:
	m.StepsLeft = b - 1
	cY = Fn10647(m, J)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cZ = m.G1
	if cZ == aO {
		aQ = J
		aR = aO
		goto g
	}
	aP = cY
	goto aI
aJ:
	aT = aP
	goto f
L:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25264084, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = K
		h = G
		i = H
		j = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	L = 25229473
aL:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	ag = 0
aN:
	du = m.G1
	aU = 0
	if base.B2i32(du == aU)|base.B2i32(ag == aU) != 0 {
		goto aO
	}
	N = L
aP:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ag == 1) != 0 {
		goto aQ
	}
	aW = N
aR:
	dA = m.G1
	if dA == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = m.G1
	if dL == 1 {
		g = ad
		h = ae
		i = af
		j = 6
		goto a
	}
	ah = a0
	goto Q
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	L = dm
	goto aL
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aY
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aZ
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aX
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + aZ
	a0 = 0
	goto h
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	ag = dt
	goto aN
aO:
	m.StepsLeft = b - 1
	dv = Fn9580(m, L)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aX = L
		aY = 0
		goto i
	}
	N = dv
	goto aP
aQ:
	m.StepsLeft = b - 1
	dy = Fn10647(m, N)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dz = m.G1
	if dz == aV {
		aX = N
		aY = aV
		goto i
	}
	aW = dy
	goto aR
aS:
	a0 = aW
	goto h
R:
	m.StepsLeft = b - 1
	Fn5099(m, ah, 25180936, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		g = ah
		h = ae
		i = af
		j = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2277(m *base.Module, l0 int32) int32 {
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
	if y == 27718248 {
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
	Fn5139(m, e, 27718248)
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
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	A = bh
	goto ab
ac:
	m.StepsLeft = b - 1
	bj = Fn5665(m, A, 8, 40)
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
	bA = Fn2281(m, s, B)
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
	Fn5140(m, o, 25181882)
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
	F = 25229473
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
	bW = Fn9580(m, F)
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
	bZ = Fn10647(m, G)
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
	Fn5099(m, H, 25264084, 0)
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
	I = 25229473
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
	cw = Fn9580(m, I)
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
	cz = Fn10647(m, J)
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
	Fn5099(m, X, 25180936, 0)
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
func Fn2474(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		B = int32(*(*uint16)(unsafe.Add(a, uint32(l1&b<<(uint(b)%32))+uint32(_consts[12]))))
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(B)
		return
	}
}
func Fn2750(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, e, E, F, G, H, I, J, K, L, N, O, aL, aM, aN int32
	var aO, aP, aQ, aR, t, aS, P, Q, aT, R, n, h, aU, aV, S, aW int32
	var T, U, V, W, X, Y, Z, u, v, w, x, g, aa, ab, i, o int32
	var aX, ac, aY, aZ, j, a0, k, p, l, a1, ad, a2, a3, q, a4, ae int32
	var r, af, ag, ah, ai, aj, a5, ak, al, am, a6, an, y, z, s, A int32
	var B, a7, a8, C, a9, ao, ba, D, bb, ap, aq, ar, as, at, au, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	c = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	e = l0
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	t = c
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	R = E
	n = F
	h = H
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	X = R
	Y = n
	Z = I
	u = J
	v = K
	w = L
	x = N
k:
	g = X
	aa = Y
	ab = G
	i = Z
	o = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto m
	}
	k = aa
	p = ab
	l = o
n:
	a1 = m.G1
	ad = 0
	if base.B2i32(a1 == ad)|base.B2i32(t == ad) != 0 {
		goto o
	}
	q = p
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	ah = g
	ai = k
	aj = i
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	ak = ah
	al = ai
	am = aj
t:
	a6 = m.G1
	if a6 != 0 {
		goto u
	}
	an = 76366
v:
	y = ak
	z = al
	s = an
	A = am
	B = l
a:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	C = y
x:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
z:
	D = C
b:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 44
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aA
	E = aK
	F = aB
	G = aJ
	H = aC
	I = aD
	J = aE
	K = aF
	L = aG
	N = aH
	O = aI
	goto e
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = au
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = at
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 44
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
	t = aR
	goto g
h:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	R = P
	n = aT
	h = Q
	goto i
j:
	if n == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+52))
	S = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aW != 0 {
		goto C
	}
	T = -5
D:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+56))
	W = n << 1
	X = U + V
	Y = W
	Z = 0
	u = S
	v = S + T
	w = V
	x = U + W
	goto k
B:
	D = 0
	goto b
C:
	T = -4
	goto D
m:
	ac = 76360
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = aY | aZ<<8
	if uint32(j) < uint32(x) {
		y = g
		z = j
		s = ac
		A = i
		B = o
		goto a
	}
	if v < j {
		y = g
		z = j
		s = ac
		A = i
		B = o
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	k = j
	p = j + w
	l = a0
	goto n
o:
	m.StepsLeft = b - 1
	a2 = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, p)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ap = g
		aq = k
		ar = p
		as = i
		at = l
		au = 0
		goto c
	}
	q = a2
	goto p
q:
	if u < k+q {
		ak = g
		al = k
		am = i
		goto t
	}
	ae = g + 2
	r = i + 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	ag = base.B2i32(uint32(r) < uint32(af))
	if uint32(r) < uint32(af) {
		g = ae
		aa = ag
		ab = q
		i = r
		o = l
		goto l
	}
	ah = ae
	ai = ag
	aj = r
	goto r
s:
	D = 0
	goto b
u:
	an = q
	goto v
w:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25338190
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = 25228376
	C = 11
	goto x
y:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, h)
	a = m.M
	b = m.StepsLeft
	ao = 1
	ba = m.G1
	if ba == ao {
		ap = C
		aq = z
		ar = s
		as = A
		at = B
		au = ao
		goto c
	}
	goto z
A:
	m.G0 = h + 16
	m.StepsLeft = b
	return D
}
func Fn2857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, ar, as, at int32
	var i, g, H, I, J, K, L, N, O, au, av, aw, ax, ay, az, aA int32
	var j, aB, aC, P, Q, R, S, T, U, c, h, n, o, k, B, C int32
	var aD, V, W, X, Y, p, D, aE, Z, aF, aG, q, aa, aH, aI, aJ int32
	var aK, ab, l, ac, ad, aL, aM, ae, aN, E, aO, F, aP, r, aQ, s int32
	var t, aR, aS, aT, u, G, aU, aV, aW, af, v, aX, w, x, y, z int32
	var A, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	f = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	i = l0
	g = l1
	H = f
	I = f
	J = f
	K = f
	L = f
	N = f
	O = f
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	j = f
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	c = H
	h = I
	n = J
	o = K
	k = L
	B = N
	C = O
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	p = i
	D = n
j:
	aE = m.G1
	Z = 0
	if base.B2i32(aE == Z)|base.B2i32(j == Z) != 0 {
		goto k
	}
l:
	aG = m.G1
	if aG == 0 {
		v = p
		goto b
	}
	q = p
	aa = D
m:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ab = aJ + aK
	l = ab
	ac = base.B2i32(o != ab)
o:
	if ac != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	F = q
s:
	aP = m.G1
	if aP != 0 {
		goto t
	}
	r = base.B2i32(uint32(B+4) <= uint32(C))
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	s = F
	t = g
w:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aT = m.G1
	if aT == 0 {
		v = s
		goto b
	}
	u = s
	G = t
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	af = u
B:
	v = af
b:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 36
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = al
	g = at
	H = am
	I = an
	J = ao
	K = ap
	L = aq
	N = ar
	O = as
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = A
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 36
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
	j = aA
	goto f
g:
	aC = m.G0
	P = aC - 32
	m.G0 = P
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+48)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+40))
	S = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(i)+116))
	U = *(*int32)(unsafe.Add(a, uint32(T)+60))
	c = P
	h = T
	n = base.B2i32(uint32(U) < uint32(S))
	o = Q
	k = R
	B = S
	C = U
	goto h
i:
	if n == 0 {
		goto D
	}
	Y = n
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338190
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83550
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228376
	p = 11
	D = Y
	goto j
D:
	V = *(*int32)(unsafe.Add(a, uint32(h)+56))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(h)+18)))
	X = base.B2i32(uint32(V+W) <= uint32(k))
	if uint32(V+W) <= uint32(k) {
		q = i
		aa = X
		goto m
	}
	Y = X
	goto E
k:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		w = p
		x = g
		y = h
		z = D
		A = 0
		goto a
	}
	goto l
n:
	l = aa
	ac = o
	goto o
p:
	ad = aH
	goto q
r:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	E = q
G:
	aO = m.G1
	if aO == 0 {
		v = E
		goto b
	}
	F = E
	goto s
F:
	m.StepsLeft = b - 1
	aM = Fn2889(m, h, k, g, 0, l)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aN = m.G1
	if aN == ae {
		w = q
		x = g
		y = h
		z = l
		A = ae
		goto a
	}
	E = aM
	goto G
t:
	r = h
	goto u
v:
	if r != 0 {
		u = F
		G = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25338190
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 83560
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25228376
	s = 11
	t = c + 16
	goto w
x:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, t)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = s
		x = t
		y = r
		z = l
		A = 2
		goto a
	}
	goto y
A:
	m.StepsLeft = b - 1
	aV = Fn2890(m, u, G)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		w = u
		x = G
		y = r
		z = l
		A = 3
		goto a
	}
	af = aV
	goto B
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return v
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aT = Fn2302(m, v)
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
func Fn2952(m *base.Module, l0 int32) int32 {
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
func Fn2965(m *base.Module, l0 int32, l1 int32) int32 {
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
	bb = Fn2951(m, h, ae)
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[14]))))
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
	by = Fn2366(m, J, 25314632, -1, T, -1)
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
	Fn2367(m, x)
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
	Fn2362(m, ab, 25167818, 0)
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
	ct = Fn2366(m, L, 25314632, -1, aN, -1)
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
	Fn2953(m, h)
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
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, d, e, g, f, G, H, s, t, u, v, I, J, l, w int32
	var K, x, L, k, h, N, O, n, o, P, p, y, z, A, Q, R int32
	var q, B, S, C, T, i, j, U, V, X, D, E, r, Y, Z, F int32
	W = m.G0
	b = W - 16
	m.G0 = b
	d = l0
	e = l1
	g = l3
	f = l4
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto g
	}
	H = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l2 == H)&base.B2i32(s == 92) == H {
		goto h
	}
	m.StepsLeft = c - 1
	O = Fn2975(m, d, e, b+12)
	a = m.M
	c = m.StepsLeft
	n = d + O
	o = e - O
c:
	if f != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = base.B2i32(Z == 0)
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
j:
	F = 1
	goto d
g:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	n = d
	o = G
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if !(192 <= uint32(s)) {
		N = 1
		n = d + N
		o = e - N
		goto c
	}
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(u) < 192 {
		k = u
		h = t
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))))
	if e < 2 {
		k = v
		h = t
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if I&192 != 128 {
		k = v
		h = t
		goto a
	}
	J = 4
	if J <= e {
		goto k
	}
	l = e
l:
	w = I&63 | v<<6
	if e == 2 {
		k = w
		h = l
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if K&192 != 128 {
		goto m
	}
	x = K&63 | w<<6
	if e == 3 {
		k = x
		h = l
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if L&192 != 128 {
		goto n
	}
	k = L&63 | x<<6
	h = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	n = d + h
	o = e - h
	goto c
k:
	l = J
	goto l
m:
	k = w
	h = 2
	goto a
n:
	k = x
	h = 3
	goto a
o:
	if r != 0 {
		d = n
		e = o
		g = D
		f = E
		goto f
	}
	goto j
i:
	P = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(l5 == P)&base.B2i32(p == 92) == P {
		goto p
	}
	m.StepsLeft = c - 1
	V = Fn2975(m, g, f, b+8)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = g + V
	E = f - V
	r = X
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y == r {
		goto o
	}
	F = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if !(192 <= uint32(p)) {
		U = 1
		D = g + U
		E = f - U
		r = p
		goto e
	}
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(z) < 192 {
		i = z
		j = y
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))))
	if f < 2 {
		i = A
		j = y
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Q&192 != 128 {
		i = A
		j = y
		goto b
	}
	R = 4
	if R <= f {
		goto q
	}
	q = f
r:
	B = Q&63 | A<<6
	if f == 2 {
		i = B
		j = q
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if S&192 != 128 {
		goto s
	}
	C = S&63 | B<<6
	if f == 3 {
		i = C
		j = q
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if T&192 != 128 {
		goto t
	}
	i = T&63 | C<<6
	j = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	D = g + j
	E = f - j
	r = i
	goto e
q:
	q = R
	goto r
s:
	i = B
	j = 2
	goto b
t:
	i = C
	j = 3
	goto b
}
func Fn3057(m *base.Module, l0 int32, l1 int32) {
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
	Fn2362(m, j, 25360992, d)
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
func Fn3237(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, O, P, Q, R, S, j, T, U, V, W, f, k, D, w, X int32
	var Y, Z, aa, ab, ac, ad, g, ae, af, h, ag, E, ah, ai, b, aj int32
	var x, ak, F, al, y, i, am, an, ao, G, d, ap, aq, ar, as, at int32
	var au, l, e, av, H, aw, I, ax, ay, az, aA, n, aB, aC, o, aD int32
	var aE, aF, z, aG, aH, aI, aJ, aK, J, K, L, A, aL, aM, B, aN int32
	var aO, aP, C, aQ, aR, aS, N, aT, p, q, r, s, t, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	_, _ = aH, aJ
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	f = l0
	k = l1
	D = v
	w = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	g = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	h = D
h:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(g == E) != 0 {
		goto i
	}
	b = f
j:
	aj = m.G1
	if aj != 0 {
		goto k
	}
	x = base.B2i32(b == 0)
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	y = x
	i = w
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	l = y
	e = h
p:
	av = m.G1
	if l != 0 {
		goto q
	}
	H = 1
r:
	if H != 0 {
		goto s
	}
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	n = l
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	o = n
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	z = e
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	K = o
B:
	L = K
	A = z
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	B = L
E:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	C = A
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
a:
	m.StepsLeft = c
	return
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = T
	k = W
	D = U
	w = V
	goto d
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = af
	goto h
i:
	m.StepsLeft = c - 1
	ah = Fn3210(m, f, k)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = f
		q = k
		r = h
		s = w
		t = 0
		goto b
	}
	b = ah
	goto j
k:
	x = k
	goto l
m:
	if x != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+83)))
	y = F
	i = base.B2i32(al == 0)
	goto n
o:
	if i != 0 {
		C = h
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+552))
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ap) <= uint32(b) {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aq) <= uint32(b) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = at
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
K:
	au = *(*int32)(unsafe.Add(a, uint32(d)+552))
	l = base.B2i32(au == 0)
	e = d
	goto p
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
q:
	H = av
	goto r
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
N:
	ay = m.G1
	if ay == 0 {
		goto O
	}
	goto t
M:
	m.StepsLeft = c - 1
	Fn2290(m, e, b)
	a = m.M
	c = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		p = b
		q = l
		r = e
		s = i
		t = I
		goto b
	}
	goto N
O:
	m.StepsLeft = c
	return
u:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	n = base.B2i32(aA == 0)
	goto v
w:
	if n != 0 {
		L = n
		A = e
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	o = aC
	goto x
y:
	m.StepsLeft = c - 1
	aE = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		p = b
		q = o
		r = e
		s = i
		t = 2
		goto b
	}
	z = aE
	goto z
A:
	aH = 28492568
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aI - z
	aJ = 28492604
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	J = aK - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = J
	K = J
	goto B
D:
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	B = aM
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = b
		q = B
		r = A
		s = i
		t = 3
		goto b
	}
	goto G
H:
	m.StepsLeft = c
	return
J:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+108))
	N = aR + aS*20
	*(*int32)(unsafe.Add(a, uint32(N-4))) = b
	aT = 247
	*(*uint8)(unsafe.Add(a, uint32(N-19))) = uint8(aT)
	goto a
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, an, ao, ap, aq, ar, h, as, at, au, av, aw, ax, d, c, e int32
	var g, U, O, ay, az, aA, aB, aC, aD, aE, k, aF, x, aG, V, aH int32
	var W, l, aI, X, aJ, aK, aL, n, P, aM, aN, f, i, aO, Y, aP int32
	var aQ, o, aR, Z, aS, p, y, aT, aa, aU, aV, ab, aW, ac, aX, Q int32
	var aY, aZ, q, z, R, A, ad, S, a0, a1, a2, ae, af, r, s, B int32
	var ag, a3, a4, t, a5, a6, a7, ah, ai, aj, T, ak, al, am, a8, u int32
	var v, w, C, D, E, a9, ba, F, G, H, I, J, K, L, bb, bc int32
	var bd, be, bf, bg, j, bh, bi, bj int32
	N = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	d = l0
	c = l1
	e = l2
	g = l3
	U = N
	O = N
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	k = N
g:
	aF = m.G1
	if aF != 0 {
		goto h
	}
	x = base.B2i32(c == 0)
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	n = x
	P = O
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	f = g
	i = P
m:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(k == Y) != 0 {
		goto n
	}
	o = d
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	p = c
	y = n
q:
	aT = m.G1
	if y != 0 {
		goto r
	}
	aa = 1
s:
	if aa != 0 {
		goto t
	}
	Q = o
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	z = Q
	R = p
	A = f
	ad = y
	S = i
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	ae = R
	af = ad
y:
	r = ae
	s = e
	B = A
	ag = af
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	t = ag
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	a7 = m.G1
	if a7 == 0 {
		goto E
	}
	ak = r
	al = s
	am = B
F:
	a8 = m.G1
	if a8 == 0 {
		goto a
	}
	u = z
	v = ak
	w = al
	C = am
	D = t
	E = S
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
a:
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = as
	c = ax
	e = at
	g = au
	U = av
	O = aw
	goto e
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 24
	m.StepsLeft = b
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = aE
	goto g
h:
	x = U
	goto i
j:
	if x != 0 {
		u = d
		v = c
		w = e
		C = g
		D = x
		E = O
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 176 {
		goto H
	}
	W = V
I:
	l = W & 255
	if l != 177 {
		goto J
	}
	X = c
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK < 2 {
		u = d
		v = c
		w = e
		C = g
		D = c
		E = l
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	n = base.B2i32(aL&16 == 0)
	P = l
	goto k
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	W = aH
	goto I
J:
	if l != 139 {
		u = d
		v = c
		w = e
		C = g
		D = c
		E = l
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = aI
	goto K
l:
	if n != 0 {
		z = d
		R = c
		A = g
		ad = n
		S = P
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aN
	i = g - 1
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn3320(m, d, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		F = d
		G = c
		H = e
		I = f
		J = n
		K = i
		L = 0
		goto b
	}
	o = aP
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+112))
	p = Z
	y = base.B2i32(Z < aS)
	goto q
r:
	aa = aT
	goto s
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(k == 1) != 0 {
		goto L
	}
	ac = o
M:
	aX = m.G1
	if aX == 0 {
		goto N
	}
	Q = ac
	goto u
L:
	m.StepsLeft = b - 1
	aV = Fn2533(m, f, 81, o, e, i)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		F = o
		G = p
		H = e
		I = f
		J = y
		K = i
		L = ab
		goto b
	}
	ac = aV
	goto M
N:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = p + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	q = aZ + p*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = 81
	m.StepsLeft = b
	return
x:
	a1 = base.B2i32(A == 0)
	if A == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ae = a2 + 8
	af = a1
	goto y
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	t = a4
	goto B
C:
	m.StepsLeft = b - 1
	Fn3098(m, z, t, s)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		F = z
		G = r
		H = s
		I = B
		J = t
		K = S
		L = 2
		goto b
	}
	goto D
E:
	ah = r + 16
	ai = 1
	aj = s + ai
	T = B - ai
	if T != 0 {
		r = ah
		s = aj
		B = T
		ag = t
		goto z
	}
	ak = ah
	al = aj
	am = T
	goto F
G:
	m.StepsLeft = b - 1
	Fn3098(m, u, v, w)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = u
		G = v
		H = w
		I = C
		J = D
		K = E
		L = 3
		goto b
	}
	goto a
	goto a
}
func Fn3967(m *base.Module, l0 int32) int32 {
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
	aa = 0
	H = h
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
	aa = a3
	H = aj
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
	aE = *(*int32)(unsafe.Add(a, _consts[21]))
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
	aI = Fn2296(m)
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
	aN = Fn2305(m, o, t)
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
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, _consts[22]))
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
	E = 27757348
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
	m.StepsLeft = b - 1
	az = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	bE = *(*int32)(unsafe.Add(a, uint32(az+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+328)))
	V = bG
	W = U
	goto O
P:
	m.StepsLeft = b - 1
	bI = Fn5676(m, V, S, T, E)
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
	bZ = Fn4005(m, l, h, O, i, j)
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
	Fn4006(m, c, Y, Y, 0)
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
	t = 1944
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
	cv = Fn8127(m, t, ab, aI, -1)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aJ
	ah = u + 8
	ai = aJ
	goto ai
aj:
	m.StepsLeft = b - 1
	cz = Fn11122(m, 5071, ah, ag, ai)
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
	cP = *(*int32)(unsafe.Add(a, _consts[9]))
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
	cR = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(cR) <= uint32(v) {
		p = L
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[25]))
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
	if cW&1 == 0 {
		goto aq
	}
	aV = aU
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
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cX
	goto ar
E:
	m.StepsLeft = b - 1
	Fn5099(m, ar, 25236970, e)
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
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, c, d int32
	var f, v, R, S, T, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, U int32
	var F, V, aM, W, k, j, G, aN, X, aO, aP, aQ, w, aR, H, Y int32
	var aS, Z, l, x, aT, aa, aU, aV, aW, aX, y, z, aY, aZ, a0, ab int32
	var A, I, ac, a1, J, ad, a2, ae, B, C, af, a3, a4, K, a5, a6 int32
	var a7, a8, a9, L, ba, bb, bc, n, ag, ah, bd, be, bf, bg, bh, bi int32
	var bj, ai, bk, aj, bl, D, E, bm, ak, N, bn, bo, g, bp, O, al int32
	var bq, am, an, br, bs, bt, bu, bv, bw, P, bx, by, bz, ao, bA, ap int32
	var aq, Q, bB, bC, bD, o, p, q, r, s, t, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	var bN int64
	u = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	c = l0
	d = l1
	f = l2
	v = l3
	R = u
	S = u
	T = u
d:
	aD = m.G1
	if aD == 2 {
		goto e
	}
	i = u
f:
	aK = m.G1
	if aK == 0 {
		goto g
	}
	k = R
	j = S
	G = T
h:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(i == X) != 0 {
		goto i
	}
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	w = v
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	l = w
	x = k
n:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = f
	z = x
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	ab = y
t:
	A = ab
	I = l
	ac = z
u:
	a1 = m.G1
	if a1 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if ad&8192 != 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ae = a2
x:
	B = J
	C = ae
	af = base.B2i32(1073741823 < uint32(d))
y:
	a3 = m.G1
	if af|a3 != 0 {
		goto z
	}
	aq = 1
	Q = d<<(uint(aq)%32) | aq
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aw
	d = aC
	f = ax
	v = ay
	R = az
	S = aA
	T = aB
	goto d
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = t
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto f
g:
	aL = m.G0
	U = aL - 16
	m.G0 = U
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if V&8192 != 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	W = aM
G:
	k = F
	j = U
	G = W
	goto h
F:
	W = int32(uint32(V)>>15) & 127
	goto G
i:
	m.StepsLeft = b - 1
	Fn4043(m, k, G, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		o = c
		p = d
		q = f
		r = v
		s = k
		t = 0
		goto a
	}
	goto j
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	w = base.B2i32(aQ == 0)
	goto l
m:
	if w != 0 {
		A = f
		I = w
		ac = k
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if Y&8192 != 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Z = aS
I:
	l = Z
	x = H
	goto n
H:
	Z = int32(uint32(Y)>>15) & 127
	goto I
o:
	m.StepsLeft = b - 1
	Fn4043(m, x, l, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aU = m.G1
	if aU == aa {
		o = c
		p = d
		q = f
		r = l
		s = x
		t = aa
		goto a
	}
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = base.I64_rotl(bN, int64(32))
	aX = *(*int32)(unsafe.Add(a, _consts[26]))
	y = aX
	z = aW
	goto r
s:
	m.StepsLeft = b - 1
	aZ = Fn10915(m, z, y, 3, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = c
		p = d
		q = y
		r = l
		s = z
		t = 2
		goto a
	}
	ab = aZ
	goto t
v:
	B = c
	C = ac
	af = A
	goto y
w:
	ae = int32(uint32(ad)>>15) & 127
	goto x
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	ap = d
K:
	Q = ap
	goto A
J:
	K = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	n = d
	ag = K
	ah = K
M:
	bd = m.G1
	if bd == 2 {
		goto N
	}
	ai = K
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	D = ag
	E = ah
Q:
	bm = m.G1
	ak = 0
	if base.B2i32(bm == ak)|base.B2i32(ai == ak) != 0 {
		goto R
	}
	g = D
S:
	bp = m.G1
	if bp == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		o = B
		p = d
		q = A
		r = I
		s = C
		t = 3
		goto a
	}
	ap = ao
	goto K
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	n = ba
	ag = bb
	ah = bc
	goto M
U:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = E
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	ao = 0
	goto b
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ai = bj
	goto O
P:
	aj = n >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	D = bl
	E = aj ^ n - aj
	goto Q
R:
	N = 1
	m.StepsLeft = b - 1
	bn = Fn4236(m, D, N, N)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == N {
		goto U
	}
	g = bn
	goto S
T:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O&16384 != 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = E
	am = O
	an = 1
W:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = an
	if n < 0 {
		goto X
	}
Y:
	ao = g
	goto b
V:
	al = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = al
	an = E
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = am & -8193
	goto Y
B:
	m.StepsLeft = b - 1
	Fn4043(m, B, C, Q)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = B
		p = Q
		q = A
		r = I
		s = C
		t = 4
		goto a
	}
	goto C
D:
	m.G0 = j + 16
	goto E
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = 25170190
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
	bp = Fn11095(m, u, w, I, I)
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
	bu = Fn10037(m, w)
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
	bt = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[27])))
	J = q
	K = bt
	goto h
W:
	m.StepsLeft = b - 1
	Fn5165(m, u, F, L, d)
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
	bQ = Fn4093(m, y, z)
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
func Fn4131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9598(m, c)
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
	bg = Fn4051(m, c, ae)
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
	Fn9598(m, c)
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
	bJ = Fn7484(m, x)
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
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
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
	bP = Fn4058(m, u, N, K, L)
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
	Fn10880(m, O, 0, aG)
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
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	al = bW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25254783, 0)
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
	cd = Fn4051(m, c, T)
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
	Fn5243(m, c)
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
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, G, H, I, J, K, L, o, p, P, N, al, am, an, ao, ap int32
	var aq, ar, q, as, at, b, r, s, t, u, v, w, f, au, Q, av int32
	var aw, O, ax, ay, az, aA, aB, R, aC, g, h, i, j, k, l, n int32
	var aD, S, aE, T, aF, aG, aH, aI, aJ, U, V, aK, aL, aM, aN, aO int32
	var aP, x, y, z, A, B, C, D, E, aQ, aR, aS, aT, aU, aV, e int32
	var aW, aX, aY int32
	F = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	G = l0
	H = l1
	I = l2
	J = l3
	K = l4
	L = l5
	o = l6
	p = l7
	P = F
	N = F
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	q = F
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	r = G
	s = H
	t = I
	u = J
	v = K
	w = L
	f = P
h:
	au = m.G1
	Q = 0
	if base.B2i32(au == Q)|base.B2i32(q == Q) != 0 {
		goto i
	}
	O = r
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	g = O
	h = s
	i = t
	j = u
	k = v
	l = w
	n = N
l:
	aD = m.G1
	S = 0
	if n&base.B2i32(aD == S) == S {
		goto m
	}
n:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto o
	}
	aJ = base.I32_div_u_s(h+2, int32(3))
	U = base.B2i32(uint32(aJ<<1) < uint32(g))
p:
	if U != 0 {
		goto q
	}
	V = 1
r:
	if V != 0 {
		goto s
	}
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 3) != 0 {
		goto u
	}
a:
	aP = m.G1
	if aP == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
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
	G = ab
	H = ak
	I = ac
	J = ad
	K = ae
	L = af
	o = ag
	p = ah
	P = ai
	N = aj
	goto d
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = E
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
	m.StepsLeft = c
	return
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto f
g:
	at = m.G0
	b = at - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	r = b + 28
	s = b + 24
	t = b + 20
	u = b + 16
	v = b + 12
	w = b + 8
	f = b
	goto h
i:
	m.StepsLeft = c - 1
	av = Fn4241(m, r, s, t, u, v, w)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		x = r
		y = s
		z = t
		A = u
		B = v
		C = w
		D = N
		E = 0
		goto b
	}
	O = av
	goto j
k:
	if O != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = R
	h = aC
	i = ay
	j = az
	k = aA
	l = aB
	n = base.B2i32(149 < uint32(R))
	goto l
m:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
y:
	aG = m.G1
	if aG == 0 {
		goto a
	}
	goto n
x:
	m.StepsLeft = c - 1
	Fn4242(m, l, k, j, g, i, h, o, p)
	a = m.M
	c = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		D = n
		E = T
		goto b
	}
	goto y
o:
	U = n
	goto p
q:
	V = aH
	goto r
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	goto t
z:
	m.StepsLeft = c - 1
	Fn4239(m, l, k, j, g, i, h, o, p, 2092)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		D = n
		E = 2
		goto b
	}
	goto A
u:
	m.StepsLeft = c - 1
	Fn4243(m, l, k, j, g, i, h, o, p)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		D = n
		E = 3
		goto b
	}
	goto a
v:
	m.G0 = f + 32
	goto w
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, aB, aC, aD, aE, aF, p, aG, aH, aI, aJ, b, z, A, X, aK int32
	var aL, aM, aN, aO, aP, aQ, q, aR, aS, Y, Z, h, aT, B, aU, aa int32
	var ab, ac, d, r, C, s, aV, j, ad, k, aW, ae, af, ag, D, t int32
	var ah, aX, ai, aj, E, ak, al, u, l, aY, am, an, aZ, a0, F, a1 int32
	var G, H, a2, I, a3, a4, J, a5, ao, ap, f, g, e, a6, aq, K int32
	var L, a7, N, a8, a9, ba, bb, bc, n, bd, be, bf, bg, bh, v, w int32
	var O, ar, P, bi, bj, bk, bl, bm, bn, bo, Q, bp, bq, as, i, br int32
	var at, bs, bt, R, bu, bv, au, av, S, bw, aw, bx, by, ax, ay, az int32
	var aA, bz, bA, bB, bC, bD, bE, o, bF, bG, bH, bI, bJ, T, U, V int32
	var W, bK, bL, bM, bN, bO, bP, x, bQ, bR, bS int32
	y = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	b = l0
	z = l1
	A = l2
	X = y
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	q = y
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	Z = y
	h = X
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	B = z
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	u = B
	l = A
o:
	aY = m.G1
	am = 0
	if base.B2i32(aY == am)|base.B2i32(q == am) != 0 {
		goto p
	}
	F = u
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	H = F
s:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	J = b
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	ap = l
w:
	f = J
	g = H
	e = ap
a:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	aq = f
	K = g
	L = e
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = aG
	z = aH
	A = aI
	X = aJ
	goto g
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = W
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	m.StepsLeft = c
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto i
j:
	aS = m.G0
	Y = aS - 32
	m.G0 = Y
	Z = base.B2i32(b == 2)
	h = Y
	goto k
l:
	if Z != 0 {
		aq = b
		K = z
		L = A
		goto y
	}
	B = base.B2i32(b&1 == 0)
	goto m
n:
	if B == 0 {
		goto C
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
		goto D
	}
	j = 0
	ad = d & 16744448
	if ad == j {
		f = b
		g = d
		e = j
		goto a
	}
	k = b + 12
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 0 {
		E = k
		goto d
	}
	if ad == 32768 {
		f = k
		g = d
		e = j
		goto a
	}
	ae = int32(uint32(d)>>15) & 511
	if ae == 0 {
		f = k
		g = d
		e = j
		goto a
	}
	af = k
	ag = j
	D = ae
E:
	t = D<<2 + af - 4
	ah = D
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX != 0 {
		E = t
		goto d
	}
	ai = t - 4
	aj = ah - 1
	if aj != 0 {
		t = ai
		ah = aj
		goto F
	}
	f = ai
	g = d
	e = ag
	goto a
C:
	aa = 1
	ab = b >> 31
	if aa < b {
		goto G
	}
	ac = ab
H:
	f = b
	g = ab
	e = ac
	goto a
G:
	ac = aa
	goto H
c:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = al
	u = h + 16
	l = al
	goto o
d:
	if d&8192 != 0 {
		goto I
	}
	ak = -1
J:
	f = E
	g = d
	e = ak
	goto a
D:
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C == r {
		f = b
		g = d
		e = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if aV != 0 {
		E = s
		goto d
	}
	if C != 1 {
		af = s
		ag = r
		D = C
		goto E
	}
	f = s
	g = d
	e = r
	goto a
I:
	ak = 1
	goto J
p:
	an = 1
	m.StepsLeft = c - 1
	aZ = Fn10915(m, b, 62, an, u)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == an {
		T = b
		U = u
		V = l
		W = 0
		goto b
	}
	F = aZ
	goto q
r:
	G = F & -3
	if G != 0 {
		f = b
		g = G
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	H = G
	goto s
t:
	I = 1
	m.StepsLeft = c - 1
	a3 = Fn10915(m, b, 60, I, h)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == I {
		T = b
		U = H
		V = l
		W = I
		goto b
	}
	J = a3
	goto u
v:
	if J&-3 != 0 {
		goto K
	}
	ao = 0
L:
	ap = ao
	goto w
K:
	ao = -1
	goto L
x:
	m.G0 = h + 32
	m.StepsLeft = c
	return e
z:
	N = 0
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	v = K
	w = L
	O = 25240472
	ar = N
	P = N
N:
	bi = m.G1
	if bi == 2 {
		goto O
	}
	Q = N
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	i = ar
R:
	br = m.G1
	at = 0
	if base.B2i32(br == at)|base.B2i32(Q == at) != 0 {
		goto S
	}
	R = w
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	av = v
	S = P
V:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(Q == 1) != 0 {
		goto W
	}
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	bI = m.G1
	if bI == 1 {
		T = aq
		U = K
		V = L
		W = 2
		goto b
	}
	goto A
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = bd
	w = bh
	O = be
	ar = bf
	P = bg
	goto N
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = az
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	goto Z
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Q = bo
	goto P
Q:
	bq = m.G0
	as = bq - 16
	m.G0 = as
	i = as
	goto R
S:
	m.StepsLeft = c - 1
	bs = Fn4517(m, w)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ax = v
		ay = w
		az = P
		aA = 0
		goto e
	}
	R = bs
	goto T
U:
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	au = Fn7656(m, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	av = au
	S = bv
	goto V
W:
	m.StepsLeft = c - 1
	Fn5099(m, S, 25208123, i)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bx = m.G1
	if bx == aw {
		ax = av
		ay = R
		az = S
		aA = aw
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4553(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, aD, aE, aF, aG, aH, W, aI, aJ, b, X, aK, aL, aM, aN, aO int32
	var aP, aQ, g, aR, E, aS, s, aT, Y, aU, aV, p, aW, aX, Z, F int32
	var aY, aZ, a0, a1, a2, aa, a3, a4, G, ab, a5, a6, a7, a8, a9, ba int32
	var bb, ac, bc, d, ad, bd, be, bf, h, t, ae, bg, i, af, bh, bi int32
	var H, I, bj, ag, ah, bk, bl, ai, bm, aj, J, bn, bo, bp, bq, br int32
	var bs, bt, ak, bu, bv, bw, q, bx, u, by, bz, bA, K, bB, bC, v int32
	var bD, bE, al, bF, w, bG, bH, L, N, bI, bJ, x, bK, bL, bM, y int32
	var bN, am, an, ao, bO, bP, z, bQ, ap, bR, bS, A, bT, O, bU, P int32
	var bV, bW, bX, bY, bZ, aq, b0, b1, Q, ar, b2, b3, b4, b5, b6, b7 int32
	var b8, as, b9, e, at, ca, cb, cc, j, B, au, cd, k, av, ce, cf int32
	var R, S, cg, aw, ax, ch, ci, ay, cj, az, T, ck, cl, cm, cn, co int32
	var cp, cq, aA, cr, cs, ct, r, cu, U, cv, aB, C, cw, cx, D, cy int32
	var cz, cA, f, cB, l, n, o, cC, cD, cE, cF, cG, cH, aC, cI, cJ int32
	var cK int32
	var cL, cM float64
	V = 0
	aD = m.G1
	if aD == 2 {
		goto p
	}
	b = l0
	X = V
q:
	aK = m.G1
	if aK == 2 {
		goto r
	}
	g = V
s:
	aR = m.G1
	if aR != 0 {
		goto t
	}
	E = b & 1
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	s = E
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	p = s
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
A:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(g == Z) != 0 {
		goto B
	}
	u = p
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	K = u
f:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	v = K
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	w = v
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	N = w
g:
	bI = m.G1
	if bI == 0 {
		goto J
	}
	x = N
K:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	y = x
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	an = y
O:
	ao = an
P:
	bO = m.G1
	if bO == 0 {
		goto Q
	}
	z = ao
R:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	A = z
T:
	bT = m.G1
	if bT == 0 {
		goto U
	}
	O = A
V:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	U = O
X:
	cv = m.G1
	if U != 0 {
		goto Y
	}
	aB = 1
Z:
	if aB == 0 {
		f = b
		goto a
	}
	C = U
e:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
	D = b
ab:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	cA = m.G1
	if cA == 0 {
		goto ae
	}
	f = D
a:
	cB = m.G1
	if cB == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b = aI
	X = aJ
	goto q
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = o
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = l
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	m.StepsLeft = c
	return 0
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto s
t:
	E = X
	goto u
v:
	if E != 0 {
		f = b
		goto a
	}
	s = base.B2i32(b == 0)
	goto w
x:
	if s != 0 {
		N = s
		goto g
	}
	Y = b & 2
	if Y != 0 {
		N = Y
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU&31 == 10 {
		f = b
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	p = aV&31 - 4
	goto y
z:
	switch p {
	case 0, 11:
		f = b
		goto a
	default:
		K = p
		goto f
	case 10:
	}
	goto A
B:
	F = 0
	aY = m.G1
	if aY == 2 {
		goto ag
	}
	G = b
	ab = F
ah:
	a5 = m.G1
	if a5 == 2 {
		goto ai
	}
	ac = F
aj:
	bc = m.G1
	if bc == 0 {
		goto ak
	}
	h = G
	t = ab
	ae = F
al:
	bg = m.G1
	if bg == 0 {
		goto am
	}
	I = t
an:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(ac == ag) != 0 {
		goto ao
	}
	ai = h
ap:
	bm = m.G1
	if bm != 0 {
		goto aq
	}
	aj = base.B2i32(ai != 0)
ar:
	J = aj
h:
	bn = m.G1
	if bn == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		l = b
		n = p
		o = 0
		goto b
	}
	u = q
	goto C
ag:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	G = a3
	ab = a4
	goto ah
at:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	q = 0
	goto c
ai:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = bb
	goto aj
ak:
	d = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if d&1 != 0 {
		goto i
	}
	ad = d & 2
	if d == 0 {
		goto j
	}
	if ad != 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bd&31 - 4 {
	case 0:
		goto au
	default:
	case 6:
		goto i
	case 11:
		goto av
	}
j:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	h = d
	t = bf & 32
	ae = ad
	goto al
av:
	be = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = base.B2i32(be == 1)
	goto c
au:
	cL = *(*float64)(unsafe.Add(a, uint32(d+12)))
	q = base.F64_eq(cL, float64(0))
	goto c
i:
	q = base.B2i32(d == 1)
	goto c
am:
	if t != 0 {
		H = t
		goto k
	}
	i = 0
	if base.B2i32(ae == i) == base.B2i32(h == i) {
		J = i
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	if af == bh {
		H = i
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	if bi == af {
		J = i
		goto h
	}
	H = i
k:
	I = H
	goto an
ao:
	ah = 1
	m.StepsLeft = c - 1
	bk = Fn10913(m, h, ah)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == ah {
		goto at
	}
	ai = bk
	goto ap
aq:
	aj = I
	goto ar
as:
	q = J
	goto c
D:
	bz = base.B2i32(u == 0)
	if u == 0 {
		K = bz
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = bA
	goto a
E:
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	v = bC
	goto F
G:
	m.StepsLeft = c - 1
	bE = Fn7675(m, b, v)
	a = m.M
	c = m.StepsLeft
	al = 1
	bF = m.G1
	if bF == al {
		l = b
		n = v
		o = al
		goto b
	}
	w = bE
	goto H
I:
	if w == 0 {
		C = w
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	L = bH&31 - 4
	switch L {
	case 0, 6, 11:
		f = b
		goto a
	default:
		ao = L
		goto P
	case 10:
		O = L
		goto V
	}
J:
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
	x = bJ
	goto K
L:
	m.StepsLeft = c - 1
	bL = Fn7675(m, b, x)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		l = b
		n = x
		o = 2
		goto b
	}
	y = bL
	goto M
N:
	am = base.B2i32(y == 0)
	if y == 0 {
		C = am
		goto e
	}
	an = am
	goto O
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	z = bP
	goto R
S:
	ap = 0
	m.StepsLeft = c - 1
	bR = Fn10915(m, b, z, ap, ap)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = b
		n = z
		o = 3
		goto b
	}
	A = bR
	goto T
U:
	if A != 0 {
		f = b
		goto a
	}
	C = A
	goto e
W:
	P = 0
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	Q = b
	ar = P
ax:
	b2 = m.G1
	if b2 == 2 {
		goto ay
	}
	as = P
az:
	b9 = m.G1
	if b9 == 0 {
		goto aA
	}
	j = Q
	B = ar
	au = P
aB:
	cd = m.G1
	if cd == 0 {
		goto aC
	}
	S = B
aD:
	cg = m.G1
	aw = 0
	if base.B2i32(cg == aw)|base.B2i32(as == aw) != 0 {
		goto aE
	}
	ay = j
aF:
	cj = m.G1
	if cj != 0 {
		goto aG
	}
	az = base.B2i32(ay != 0)
aH:
	T = az
l:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		l = b
		n = O
		o = 4
		goto b
	}
	U = r
	goto X
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = b0
	ar = b1
	goto ax
aJ:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = j
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = S
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	r = 0
	goto d
ay:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	as = b8
	goto az
aA:
	e = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	if e&1 != 0 {
		goto m
	}
	at = e & 2
	if e == 0 {
		goto n
	}
	if at != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ca&31 - 4 {
	case 0:
		goto aK
	default:
	case 6:
		goto m
	case 11:
		goto aL
	}
n:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	j = e
	B = cc & 32
	au = at
	goto aB
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	r = base.B2i32(cb == 1)
	goto d
aK:
	cM = *(*float64)(unsafe.Add(a, uint32(e+12)))
	r = base.F64_eq(cM, float64(0))
	goto d
m:
	r = base.B2i32(e == 1)
	goto d
aC:
	if B != 0 {
		R = B
		goto o
	}
	k = 0
	if base.B2i32(au == k) == base.B2i32(j == k) {
		T = k
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ce = *(*int32)(unsafe.Add(a, _consts[32]))
	if av == ce {
		R = k
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, _consts[33]))
	if cf == av {
		T = k
		goto l
	}
	R = k
o:
	S = R
	goto aD
aE:
	ax = 1
	m.StepsLeft = c - 1
	ch = Fn10913(m, j, ax)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == ax {
		goto aJ
	}
	ay = ch
	goto aF
aG:
	az = S
	goto aH
aI:
	r = T
	goto d
Y:
	aB = cv
	goto Z
aa:
	cx = *(*int32)(unsafe.Add(a, _consts[30]))
	D = cx
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5099(m, D, 25242507, 0)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		l = D
		n = C
		o = 5
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = c
	return f
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bl, bm, bn, bo, bp, v, bq, br, bs, bt, bu, f, e, az, ac int32
	var w, bv, bw, bx, by, bz, bA, bB, x, bC, G, bD, bE, bF, aA, ad int32
	var aB, bG, bH, y, H, bI, bJ, aC, ae, bK, bL, bM, bN, bO, aD, bP int32
	var bQ, l, aE, bR, bS, bT, bU, bV, bW, bX, af, bY, aF, I, aG, bZ int32
	var J, b0, aH, b1, b2, ag, b3, z, aI, b4, b5, ah, b6, b7, aJ, b8 int32
	var aK, b9, aL, aM, aN, ca, cb, cc, cd, ce, cf, aO, cg, ch, ci, ai int32
	var cj, K, ck, aP, i, c, cl, aQ, cm, cn, aR, L, N, d, n, co int32
	var aS, cp, aj, cq, cr, cs, ct, cu, O, cv, cw, cx, cy, P, Q, aT int32
	var aU, cz, cA, cB, cC, cD, cE, cF, ak, cG, cH, al, j, am, cI, aV int32
	var aW, aX, cJ, cK, an, cL, ao, cM, cN, R, S, cO, cP, ap, cQ, aY int32
	var cR, cS, cT, aZ, aq, cU, a0, a1, a2, cV, cW, cX, cY, cZ, c0, T int32
	var c1, c2, c3, a3, a4, c4, a5, A, c5, c6, a6, o, B, C, D, E int32
	var c7, a7, c8, c9, da, db, dc, ar, dd, de, df, U, as, at, dg, dh int32
	var di, dj, dk, dl, dm, au, dn, a8, do, dp, av, dq, a9, dr, ds, ba int32
	var bb, dt, du, dv, dw, dx, dy, aw, dz, dA, dB, dC, dD, ax, p, g int32
	var q, r, dE, bc, bd, s, t, h, u, k, dF, be, bf, ay, bg, bh int32
	var dG, bi, dH, dI, dJ, bj, bk, dK, V, W, X, Y, Z, aa, dL, dM int32
	var dN, dO, dP, dQ, F, dR, dS, dT int32
	ab = 0
	bl = m.G1
	if bl == 2 {
		goto l
	}
	f = l0
	e = l1
	az = l2
	ac = ab
	w = ab
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	x = ab
o:
	bC = m.G1
	if bC != 0 {
		goto p
	}
	G = base.B2i32(f <= 0)
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	y = G
	H = ac
s:
	bI = m.G1
	if bI|H == 0 {
		goto t
	}
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(x == aC) != 0 {
		goto u
	}
	K = H
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	i = f
	c = K
e:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	L = i
	N = e
	d = y
	n = w
y:
	co = m.G1
	if L != 0 {
		goto z
	}
	aS = 1
A:
	if aS != 0 {
		goto B
	}
	A = N
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	o = L
	B = A
	C = d
	D = c
	E = n
c:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(x == 2) != 0 {
		goto E
	}
F:
	dD = m.G1
	if dD == 0 {
		goto G
	}
	ax = o
	p = B
	g = C
	q = D
	r = E
f:
	dE = m.G1
	if dE == 0 {
		goto H
	}
	bd = ax
I:
	s = bd
	t = p
	h = g
	u = q
	k = r
a:
	dF = m.G1
	if dF != 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	ay = bf
	bg = be
	bh = base.B2i32(be != bf)
K:
	dG = m.G1
	bi = 0
	if base.B2i32(bh|dG == bi)&base.B2i32(k == 10) == bi {
		goto L
	}
	bk = h
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	br = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bq
	e = bu
	az = br
	ac = bs
	w = bt
	goto m
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aa
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Z
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	x = bB
	goto o
p:
	G = az
	goto q
r:
	if G != 0 {
		o = f
		B = e
		C = G
		D = ac
		E = w
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f<<2+e-4)))
	bF = m.G0
	aA = 16
	ad = bF - aA
	m.G0 = ad
	m.StepsLeft = b - 1
	aB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aB
	bG = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	bH = Fn10861(m, bG)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + aA
	y = bE
	H = bH
	goto s
t:
	i = f
	c = 2
	goto e
u:
	ae = 0
	bK = m.G1
	if bK == 2 {
		goto O
	}
	l = y
	aE = ae
P:
	bR = m.G1
	if bR == 2 {
		goto Q
	}
	af = ae
R:
	bY = m.G1
	if bY == 0 {
		goto S
	}
	I = aE
	aG = ae
T:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
	J = I
V:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(af == aH) != 0 {
		goto W
	}
	ag = l
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	z = ag
	aI = J
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
	ah = aI
ab:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(af == 1) != 0 {
		goto ac
	}
	aK = z
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		V = f
		W = e
		X = y
		Y = H
		Z = w
		aa = 0
		goto b
	}
	K = ai
	goto v
O:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	l = bP
	aE = bQ
	goto P
g:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	ai = 0
	goto d
Q:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	af = bX
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	I = aF
	aG = aF & 32768
	goto T
U:
	if aG != 0 {
		z = l
		aI = I
		goto Z
	}
	J = int32(uint32(I)>>16) & 15
	goto V
W:
	m.StepsLeft = b - 1
	b1 = Fn6033(m, l, J)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aL = l
		aM = J
		aN = 0
		goto g
	}
	ag = b1
	goto X
Y:
	ai = ag
	goto d
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ah = b5
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn6033(m, z, ah)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	b8 = m.G1
	if b8 == aJ {
		aL = z
		aM = ah
		aN = aJ
		goto g
	}
	aK = b7
	goto ad
ae:
	ai = aK
	goto d
w:
	aP = f - 1
	if aP != 0 {
		i = aP
		c = K
		goto e
	}
	o = 0
	B = e
	C = y
	D = K
	E = w
	goto c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(i) {
		goto af
	}
	aR = 10
ag:
	L = base.B2i32(c == 2)
	N = 1
	d = aQ
	n = aR
	goto y
af:
	cm = base.B2i32(i != 2)
	if i != 2 {
		o = i
		B = e
		C = aQ
		D = c
		E = cm
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aR = cn
	goto ag
z:
	aS = co
	goto A
B:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(x == 1) != 0 {
		goto ah
	}
	a5 = N
ai:
	A = a5
	goto C
ah:
	aj = 0
	cq = m.G1
	if cq == 2 {
		goto aj
	}
	P = c
	Q = 1
	aT = aj
	aU = aj
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	ak = aj
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	j = aT
	am = aU
ao:
	cI = m.G1
	aV = 0
	if base.B2i32(cI == aV)|base.B2i32(ak == aV) != 0 {
		goto ap
	}
	an = P
aq:
	cL = m.G1
	if cL != 0 {
		goto ar
	}
	ao = base.B2i32(an == 0)
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	R = ao
	S = Q
au:
	cO = m.G1
	if cO == 0 {
		goto av
	}
	ap = R
aw:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ak == 1) != 0 {
		goto ax
	}
ay:
	cS = m.G1
	if cS == 0 {
		goto az
	}
aA:
	cT = m.G1
	if cT != 0 {
		goto aB
	}
	aZ = 0
aC:
	aq = aZ
h:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = 1
	c4 = m.G1
	if c4 == a4 {
		V = L
		W = N
		X = d
		Y = c
		Z = n
		aa = a4
		goto b
	}
	a5 = a3
	goto ai
aj:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = cv
	Q = cy
	aT = cw
	aU = cx
	goto ak
j:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a2
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = am
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a3 = 0
	goto i
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ak = cF
	goto am
an:
	cH = m.G0
	al = cH - 16
	m.G0 = al
	j = al
	am = al + 12
	goto ao
ap:
	aW = 0
	aX = 1
	m.StepsLeft = b - 1
	cJ = Fn4514(m, P, 27770484, aW, aX, am)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == aX {
		a0 = P
		a1 = Q
		a2 = aW
		goto j
	}
	an = cJ
	goto aq
ar:
	ao = an
	goto as
at:
	if ao != 0 {
		aq = Q
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = cN
	S = 1
	goto au
av:
	switch R {
	case 0:
		goto aA
	default:
	case 6:
		aq = S
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25228762
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	cP = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = cP
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 27770448, j)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cR = m.G1
	if cR == aY {
		a0 = ap
		a1 = S
		a2 = aY
		goto j
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aZ = S
	goto aC
aD:
	m.G0 = j + 16
	a3 = aq
	goto i
D:
	c6 = base.B2i32(d == 0)
	if d == 0 {
		ax = c6
		p = A
		g = d
		q = c
		r = n
		goto f
	}
	a6 = d & 3
	if a6 != 0 {
		ax = a6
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
E:
	a7 = 2
	c8 = m.G1
	if c8 == a7 {
		goto aE
	}
	U = o
	as = 1
	at = a7
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	au = 0
aH:
	dn = m.G1
	a8 = 0
	if base.B2i32(dn == a8)|base.B2i32(au == a8) != 0 {
		goto aI
	}
	av = U
aJ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(au == 1) != 0 {
		goto aK
	}
aL:
	ds = m.G1
	if ds == 0 {
		goto aM
	}
aN:
	dC = m.G1
	if dC == 1 {
		V = o
		W = B
		X = C
		Y = D
		Z = E
		aa = 2
		goto b
	}
	goto F
aE:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	U = dd
	as = de
	at = df
	goto aF
k:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bb
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	goto aN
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
	m.StepsLeft = b - 1
	do = Fn10881(m, U, as, at)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ba = U
		bb = 0
		goto k
	}
	av = do
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5273(m, av)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dr = m.G1
	if dr == a9 {
		ba = av
		bb = a9
		goto k
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch g {
	case 0:
		s = 28518452
		t = p
		h = g
		u = q
		k = r
		goto a
	default:
	case 2:
		goto aO
	case 6:
		goto aP
	}
	if g&1 != 0 {
		goto aQ
	}
	bc = 28520028
aR:
	bd = bc
	goto I
aP:
	s = 28518448
	t = p
	h = g
	u = q
	k = r
	goto a
aO:
	s = 28518444
	t = p
	h = g
	u = q
	k = r
	goto a
aQ:
	bc = 28518380
	goto aR
J:
	ay = s
	bg = u
	bh = u
	goto K
L:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(x == 3) != 0 {
		goto aS
	}
	bj = h
aT:
	bk = bj
	goto M
aS:
	m.StepsLeft = b - 1
	dI = Fn4567(m, ay, h, k, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		V = ay
		W = t
		X = h
		Y = bg
		Z = k
		aa = 3
		goto b
	}
	bj = dI
	goto aT
N:
	m.StepsLeft = b
	return bk
}
func Fn4627(m *base.Module, l0 int32) int32 {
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
	av = base.B2i32(x&-2 != 27758880)
	if x&-2 != 27758880 {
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
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA&16777215<<4)+uint32(_consts[37])))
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
	az = *(*int32)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[38])))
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
	aD = Fn4622(m, l)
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
	aK = Fn4628(m, b)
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
	aN = *(*int32)(unsafe.Add(a, _consts[36]))
	if aN <= A {
		u = A
		v = i
		n = 0
		goto b
	}
	V = A << 4
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	W = V + 28506836
	X = aO
	goto z
A:
	m.G0 = k + 16
	m.StepsLeft = c
	return n
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	C = aR
	goto D
E:
	m.StepsLeft = c - 1
	Fn5099(m, C, 25388496, k)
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
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bt, bu, bv, bw, bx, w, by, bz, bA, bB, bC, x, C, d, aJ int32
	var n, bD, bE, bF, bG, bH, bI, bJ, e, bK, bL, aK, W, aL, bM, bN int32
	var q, bO, aM, D, E, bP, aN, aO, bQ, bR, bS, bT, bU, bV, bW, aP int32
	var bX, bY, bZ, b0, b1, b2, b3, aQ, b4, b5, F, b6, aR, aS, b7, b8 int32
	var aT, b9, ca, cb, cc, cd, ce, aU, cf, cg, ch, ci, cj, aV, ck, X int32
	var cl, r, y, G, cm, cn, aW, aX, aY, s, f, co, cp, H, cq, cr int32
	var aZ, cs, c, ct, cu, o, cv, cw, cx, cy, cz, cA, Y, cB, cC, cD int32
	var I, Z, J, cE, cF, cG, cH, cI, cJ, cK, aa, cL, a0, cM, cN, cO int32
	var a1, cP, cQ, a2, cR, cS, cT, cU, cV, cW, ab, cX, cY, cZ, a3, c0 int32
	var a4, c1, c2, t, c3, c4, c5, c6, c7, c8, ac, c9, da, db, K, ad int32
	var L, dc, dd, de, df, dg, dh, di, ae, dj, a5, dk, dl, dm, a6, dn int32
	var do, a7, dp, dq, dr, ds, dt, du, af, dv, dw, dx, a8, dy, a9, dz int32
	var dA, z, dB, dC, dD, dE, dF, dG, ag, dH, dI, dJ, N, ah, ai, dK int32
	var dL, dM, dN, dO, dP, dQ, aj, dR, ba, dS, dT, dU, bb, dV, dW, bc int32
	var dX, dY, dZ, d0, d1, d2, ak, d3, d4, d5, d6, d7, O, d8, d9, ea int32
	var eb, ec, u, ed, ee, ef, eg, eh, ei, al, P, am, Q, an, bd, ej int32
	var ek, el, em, en, eo, ep, ao, eq, er, p, ap, R, aq, A, es, be int32
	var ar, et, bf, bg, eu, ev, as, ew, bh, at, au, ex, ey, bi, ez, eA int32
	var bj, bk, bl, bm, eB, eC, eD, eE, eF, eG, v, eH, eI, eJ, eK, eL int32
	var bn, av, aw, ax, ay, eM, eN, S, eO, eP, eQ, T, az, aA, aB, aC int32
	var eR, bo, eS, eT, eU, eV, eW, aD, eX, eY, eZ, U, aE, aF, e0, e1 int32
	var e2, e3, e4, e5, e6, aG, e7, bp, e8, e9, aH, fa, bq, fb, fc, br int32
	var bs, fd, fe, ff, fg, fh, fi, aI, fj, fk, fl, fm, fn, g, h, i int32
	var j, k, l, fo, fp, fq, fr, fs, ft, B, fu, fv, fw int32
	_, _, _, _ = cO, dm, dU, ey
	V = 0
	bt = m.G1
	if bt == 2 {
		goto m
	}
	x = l0
	C = l1
	d = l2
	aJ = V
	n = V
n:
	bD = m.G1
	if bD == 2 {
		goto o
	}
	e = V
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	q = aJ
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	D = x
	E = C
t:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(e == aN) != 0 {
		goto u
	}
	X = q
v:
	cl = m.G1
	if cl == 0 {
		aY = D
		s = E
		f = X
		goto w
	}
	r = D
	y = E
	G = X
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	aW = y
	aX = G
z:
	aY = r
	s = aW
	f = aX
w:
	co = m.G1
	if co == 0 {
		goto A
	}
	H = aY
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	c = H
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	o = n
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	a4 = d
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	t = a4
J:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	a9 = s
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	z = a9
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	bn = c
	av = z
	aw = t
	ax = f
	ay = o
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	S = bn
V:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	T = S
	az = av
	aA = aw
	aB = ax
	aC = ay
b:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	fn = m.G1
	if fn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = by
	C = bC
	d = bz
	aJ = bA
	n = bB
	goto n
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = l
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	m.StepsLeft = b
	return 0
o:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	e = bJ
	goto p
q:
	bL = m.G0
	aK = 16
	W = bL - aK
	m.G0 = W
	m.StepsLeft = b - 1
	aL = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aL
	bM = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bN = Fn10862(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aK
	q = base.B2i32(base.B2i32(bN != 0) == 0)
	goto r
s:
	if q != 0 {
		r = x
		y = C
		G = q
		goto x
	}
	aM = base.B2i32(0 < x)
	if 0 < x {
		bn = aM
		av = C
		aw = d
		ax = q
		ay = n
		goto T
	}
	D = aM
	E = 2
	goto t
u:
	aO = 0
	bQ = m.G1
	if bQ == 2 {
		goto ac
	}
	aP = aO
ad:
	bX = m.G1
	if bX == 2 {
		goto ae
	}
	aQ = aO
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	F = aP
ah:
	b6 = m.G1
	aR = 0
	if base.B2i32(b6 == aR)|base.B2i32(aQ == aR) != 0 {
		goto ai
	}
	aT = F
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		g = D
		h = E
		i = d
		j = q
		k = n
		l = 0
		goto a
	}
	X = aV
	goto v
ac:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aP = bW
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aS
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aU
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = F
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aU
	aV = 0
	goto c
ae:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aQ = b3
	goto af
ag:
	b5 = *(*int32)(unsafe.Add(a, _consts[39]))
	F = b5
	goto ah
ai:
	aS = 0
	m.StepsLeft = b - 1
	b7 = Fn8130(m, F, aS)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto al
	}
	aT = b7
	goto aj
ak:
	aV = aT
	goto c
y:
	if r <= 0 {
		T = r
		az = y
		aA = d
		aB = G
		aC = n
		goto b
	}
	if r != 1 {
		T = r
		az = y
		aA = d
		aB = G
		aC = n
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	aW = cn
	aX = 2
	goto z
A:
	cp = *(*int32)(unsafe.Add(a, _consts[40]))
	H = cp
	goto B
C:
	m.StepsLeft = b - 1
	cr = Fn7668(m, H)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cs = m.G1
	if cs == aZ {
		g = H
		h = s
		i = d
		j = f
		k = n
		l = aZ
		goto a
	}
	c = cr
	goto D
E:
	cu = *(*int32)(unsafe.Add(a, _consts[41]))
	o = cu
	goto F
G:
	cw = m.G1
	if cw == 2 {
		goto am
	}
	I = c
	Z = o
	J = d
an:
	cE = m.G1
	if cE == 2 {
		goto ao
	}
	aa = 0
ap:
	cL = m.G1
	a0 = 0
	if base.B2i32(cL == a0)|base.B2i32(aa == a0) != 0 {
		goto aq
	}
ar:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(aa == 1) != 0 {
		goto as
	}
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		g = c
		h = s
		i = d
		j = f
		k = o
		l = 2
		goto a
	}
	a4 = a3
	goto H
am:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	I = cB
	Z = cC
	J = cD
	goto an
e:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = I
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	a3 = 0
	goto d
ao:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aa = cK
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10739(m, I)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		a2 = 0
		goto e
	}
	goto ar
as:
	m.StepsLeft = b - 1
	cO = Fn10743(m, I, Z, J)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cP = m.G1
	if cP == a1 {
		a2 = a1
		goto e
	}
	goto at
au:
	a3 = J
	goto d
I:
	c2 = *(*int32)(unsafe.Add(a, _consts[42]))
	t = c2
	goto J
K:
	c4 = m.G1
	if c4 == 2 {
		goto av
	}
	K = c
	ad = t
	L = s
aw:
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	ae = 0
ay:
	dj = m.G1
	a5 = 0
	if base.B2i32(dj == a5)|base.B2i32(ae == a5) != 0 {
		goto az
	}
aA:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ae == 1) != 0 {
		goto aB
	}
aC:
	do = m.G1
	if do == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dy = m.G1
	if dy == 1 {
		g = c
		h = s
		i = t
		j = f
		k = o
		l = 3
		goto a
	}
	a9 = a8
	goto L
av:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = c9
	ad = da
	L = db
	goto aw
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a7
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	a8 = 0
	goto f
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ae = di
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10739(m, K)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a7 = 0
		goto g
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	dm = Fn10743(m, K, ad, L)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dn = m.G1
	if dn == a6 {
		a7 = a6
		goto g
	}
	goto aC
aD:
	a8 = L
	goto f
M:
	dA = *(*int32)(unsafe.Add(a, _consts[43]))
	z = dA
	goto N
O:
	dC = m.G1
	if dC == 2 {
		goto aE
	}
	N = c
	ah = z
	ai = f
aF:
	dK = m.G1
	if dK == 2 {
		goto aG
	}
	aj = 0
aH:
	dR = m.G1
	ba = 0
	if base.B2i32(dR == ba)|base.B2i32(aj == ba) != 0 {
		goto aI
	}
aJ:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aj == 1) != 0 {
		goto aK
	}
aL:
	dW = m.G1
	if dW == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = z
		i = t
		j = f
		k = o
		l = 4
		goto a
	}
	goto P
aE:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ag)))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	N = dH
	ah = dI
	ai = dJ
	goto aF
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bc
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto h
aG:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aj = dQ
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10739(m, N)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bc = 0
		goto i
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	dU = Fn10743(m, N, ah, ai)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dV = m.G1
	if dV == bb {
		bc = bb
		goto i
	}
	goto aL
Q:
	O = 0
	d8 = m.G1
	if d8 == 2 {
		goto aM
	}
	al = c
	P = 3281
	am = O
	Q = 2348
	an = c
	bd = O
aN:
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	ao = O
aP:
	eq = m.G1
	if eq == 0 {
		goto aQ
	}
	R = al
	aq = am
	A = bd
aR:
	es = m.G1
	if R != 0 {
		goto aS
	}
	be = 1
aT:
	ar = 0
	et = m.G1
	if base.B2i32(et == ar)|base.B2i32(ao == ar) != 0 {
		goto aU
	}
	bf = ar
aV:
	if bf != 0 {
		goto aW
	}
	as = aq
aX:
	ew = m.G1
	if ew == 0 {
		goto aY
	}
	at = R
	au = P
aZ:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(ao == 1) != 0 {
		goto a0
	}
a1:
	eA = m.G1
	if eA == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		g = c
		h = z
		i = t
		j = f
		k = o
		l = 5
		goto a
	}
	goto R
aM:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+20))
	al = ed
	P = ee
	am = ef
	Q = eg
	an = eh
	bd = ei
	goto aN
k:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bm
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = A
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 24
	goto j
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	ao = ep
	goto aP
aQ:
	er = m.G0
	p = er - 32
	m.G0 = p
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	R = base.B2i32(Q == ap)
	aq = ap
	A = p
	goto aR
aS:
	be = es
	goto aT
aU:
	bf = be
	goto aV
aW:
	bg = 0
	m.StepsLeft = b - 1
	eu = Fn8127(m, Q, an, bg, -1)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bj = R
		bk = P
		bl = aq
		bm = bg
		goto k
	}
	as = eu
	goto aX
aY:
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bh
	at = A + 8
	au = bh
	goto aZ
a0:
	m.StepsLeft = b - 1
	ey = Fn11122(m, 5071, at, as, au)
	a = m.M
	b = m.StepsLeft
	bi = 1
	ez = m.G1
	if ez == bi {
		bj = at
		bk = au
		bl = as
		bm = bi
		goto k
	}
	goto a1
a2:
	m.G0 = A + 32
	goto j
S:
	m.StepsLeft = b
	return c
U:
	eN = *(*int32)(unsafe.Add(a, _consts[9]))
	S = eN
	goto V
W:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25235829, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = S
		h = av
		i = aw
		j = ax
		k = ay
		l = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bo = 1
	eS = m.G1
	if eS == 2 {
		goto a3
	}
	U = T
	aE = bo
	aF = bo
a4:
	e0 = m.G1
	if e0 == 2 {
		goto a5
	}
	aG = 0
a6:
	e7 = m.G1
	bp = 0
	if base.B2i32(e7 == bp)|base.B2i32(aG == bp) != 0 {
		goto a7
	}
	aH = U
a8:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aG == 1) != 0 {
		goto a9
	}
ba:
	fc = m.G1
	if fc == 0 {
		goto bb
	}
bc:
	fm = m.G1
	if fm == 1 {
		g = T
		h = az
		i = aA
		j = aB
		k = aC
		l = 7
		goto a
	}
	goto aa
a3:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	U = eX
	aE = eY
	aF = eZ
	goto a4
l:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bs
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = br
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto bc
a5:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aG = e6
	goto a6
a7:
	m.StepsLeft = b - 1
	e8 = Fn10881(m, U, aE, aF)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		br = U
		bs = 0
		goto l
	}
	aH = e8
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5273(m, aH)
	a = m.M
	b = m.StepsLeft
	bq = 1
	fb = m.G1
	if fb == bq {
		br = aH
		bs = bq
		goto l
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5020(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9598(m, c)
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
	if B == 27759272 {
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
	Fn5139(m, q, 27759272)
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
	Fn5669(m, c, f)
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
	Fn5243(m, c)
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
	Fn5140(m, c, 25212897)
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
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	K = aO
	goto M
N:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25212885, 0)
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
func Fn5035(m *base.Module, l0 int32) int32 {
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
	if C == 27759716 {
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
	Fn5139(m, B, 27759716)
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
	aJ = Fn11114(m, f)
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
	aO = Fn10915(m, i, 3569, ad, A)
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
	aR = Fn11114(m, v)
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
	Fn5140(m, k, 25219640)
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
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	P = aY
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, P, 25219605, 0)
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
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, a4, ak, c int32
	var N, O, n, al, o, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, am int32
	var A, p, be, an, ao, bf, ap, aq, P, e, f, bg, B, Q, R, bh int32
	var ar, bi, bj, as, bk, at, bl, h, bm, au, av, S, q, bn, T, bo int32
	var bp, bq, br, bs, C, bt, bu, bv, bw, i, D, aw, U, bx, by, bz int32
	var bA, bB, bC, bD, V, bE, bF, E, bG, ax, bH, bI, d, bJ, W, bK int32
	var bL, ay, bM, bN, az, bO, aA, aB, aC, bP, bQ, bR, bS, bT, bU, F int32
	var bV, bW, bX, X, aD, bY, Y, bZ, G, b0, Z, b1, b2, b3, b4, b5 int32
	var H, b6, b7, b8, b9, aa, ab, aE, aF, ca, cb, cc, cd, ce, cf, cg int32
	var ac, ch, ci, aG, cj, ad, r, ck, cl, I, cm, aH, aI, cn, co, J int32
	var cp, aJ, cq, aK, ae, cr, cs, aL, ct, aM, aN, cu, cv, cw, cx, cy int32
	var cz, K, cA, cB, cC, aO, cD, aP, cE, aQ, aR, aS, s, l, t, u int32
	var cF, cG, cH, af, ag, ah, ai, cI, cJ, aj, cK, cL, cM, v, w, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, j, cT, cU, cV int32
	L = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	ak = l0
	c = l1
	N = l2
	O = l3
	n = l4
	al = L
	o = L
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	k = L
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	A = ak
	p = al
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	P = A
	e = n
	f = o
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	R = P
r:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(k == ar) != 0 {
		goto s
	}
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	as = R
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	S = as
	q = c
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	Y = S
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	G = Y
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aP = G
D:
	cE = m.G1
	if cE == 0 {
		goto E
	}
	s = aP
	l = q
	t = e
	u = f
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	af = s
	ag = l
	ah = t
	ai = u
e:
	cI = m.G1
	if cI == 0 {
		goto I
	}
	aj = af
J:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	cM = m.G1
	if cM == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	ak = aY
	c = a4
	N = aZ
	O = a0
	n = a1
	al = a2
	o = a3
	goto j
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	m.StepsLeft = b
	return 0
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto l
m:
	bd = m.G0
	am = bd - 16
	m.G0 = am
	A = base.B2i32(c == 0)
	p = am
	goto n
o:
	if A != 0 {
		s = A
		l = c
		t = n
		u = o
		goto b
	}
	an = c & 3
	if an != 0 {
		s = an
		l = c
		t = n
		u = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(ao&31 != 12)
	if ao&31 != 12 {
		s = bf
		l = c
		t = n
		u = o
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aq = ap & -2
	P = aq
	e = aq
	f = ap
	goto p
q:
	B = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27759040 {
		as = B
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if Q != 0 {
		B = Q
		goto N
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27759040)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		v = R
		w = c
		x = e
		y = f
		z = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	at = c + 20
	if f&1 == 0 {
		goto O
	}
	h = at
P:
	bm = base.B2i32(h == 0)
	if h == 0 {
		af = bm
		ag = h
		ah = e
		ai = f
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = base.B2i32(au == 10)
	if au == 10 {
		af = av
		ag = h
		ah = e
		ai = f
		goto e
	}
	S = av
	q = h
	goto x
O:
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	h = bl
	goto P
y:
	T = 0
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	i = N
	D = O
	aw = T
	U = T
R:
	bx = m.G1
	if bx == 2 {
		goto S
	}
	V = T
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	E = aw
V:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(V == ax) != 0 {
		goto W
	}
	d = E
X:
	bJ = m.G1
	if bJ != 0 {
		goto Y
	}
	W = base.B2i32(i <= 0)
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
ab:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(V == 1) != 0 {
		goto ac
	}
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
c:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	bY = m.G1
	if bY == aD {
		v = S
		w = q
		x = e
		y = f
		z = aD
		goto a
	}
	Y = X
	goto z
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = bt
	D = bw
	aw = bu
	U = bv
	goto R
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aC
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aB
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	X = 0
	goto d
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	V = bD
	goto T
U:
	bF = *(*int32)(unsafe.Add(a, _consts[28]))
	E = bF
	goto V
W:
	m.StepsLeft = b - 1
	bH = Fn4026(m, E, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aA = E
		aB = U
		aC = 0
		goto f
	}
	d = bH
	goto X
Y:
	W = U
	goto Z
aa:
	if W != 0 {
		goto c
	}
	if D == 0 {
		goto c
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4030(m, d, 0, i, D, d)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bM = m.G1
	if bM == ay {
		aA = d
		aB = W
		aC = ay
		goto f
	}
	goto ad
ae:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az&-4161537 | i<<15
	X = d
	goto d
af:
	X = d
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	G = p + 12
	goto B
C:
	Z = 0
	b1 = m.G1
	if b1 == 2 {
		goto ag
	}
	aa = 1
	ab = G
	aE = Z
	aF = Z
ah:
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	ac = Z
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	ad = aE
	r = aF
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	I = aa
an:
	cm = m.G1
	aH = 0
	if base.B2i32(cm == aH)|base.B2i32(ac == aH) != 0 {
		goto ao
	}
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	J = I
ar:
	cp = m.G1
	if cp == 0 {
		goto as
	}
at:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(ac == 1) != 0 {
		goto au
	}
	aL = J
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		v = G
		w = q
		x = e
		y = f
		z = 2
		goto a
	}
	aP = aO
	goto D
ag:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aa = b6
	ab = b7
	aE = b9
	aF = b8
	goto ah
h:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aN
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ad
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aO = 0
	goto g
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ac = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	ci = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	ad = aG + 196828
	r = cj
	goto al
am:
	if r != 0 {
		J = aa
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, _consts[45]))
	I = cl
	goto an
ao:
	aI = 0
	m.StepsLeft = b - 1
	Fn5099(m, I, 25220572, aI)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aM = I
		aN = aI
		goto h
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	goto at
au:
	aK = 0
	ae = 1
	m.StepsLeft = b - 1
	cr = Fn4883(m, r, J, ab, aK, aK, ae)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == ae {
		aM = J
		aN = ae
		goto h
	}
	aL = cr
	goto av
aw:
	aO = aL
	goto g
E:
	aQ = q + 24
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 10 {
		goto ax
	}
	aS = 2
ay:
	m.G0 = p + 16
	m.StepsLeft = b
	return aS
ax:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 10
	aS = aR
	goto ay
F:
	m.StepsLeft = b - 1
	Fn5140(m, l, 25212954)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		v = s
		w = l
		x = t
		y = u
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = cJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25212917, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		v = aj
		w = ag
		x = ah
		y = ai
		z = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5112(m *base.Module, l0 int32, l1 int32) {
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
	cd = Fn4464(m, z, aO, 10)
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
	cJ = Fn10978(m, ab, B, ac, ac)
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
	dj = Fn8140(m, D, ah)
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
	dT = Fn10948(m, K, ak, al, am, bb)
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
	er = *(*int32)(unsafe.Add(a, _consts[11]))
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
	et = Fn5665(m, S, 8, T)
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
	bi = 27761712
bc:
	V = e + 16
	W = bi
	goto aX
bb:
	bi = 27761600
	goto bc
aY:
	m.StepsLeft = b - 1
	ez = Fn9448(m, V, W, c)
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
	eF = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = eF
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25357497, 0)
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
	eW = Fn6067(m, v, Y, t)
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
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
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
	fr = Fn11102(m, aI, ay, az, aA, aB, aF, aG)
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
func Fn5572(m *base.Module, l0 int32, l1 int32) int32 {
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
	aB = Fn7670(m, d, c)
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
	if A == 27760952 {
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
	Fn5139(m, g, 27760952)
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
	if E == 27760952 {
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
	Fn5139(m, C, 27760952)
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
	Fn5140(m, j, 25187777)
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
	Fn5140(m, d, 25187777)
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
func Fn5698(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aD, aE, aF, aG, aH, v, aI, aJ, aK, d, R, S, aL, aM, aN int32
	var aO, aP, aQ, aR, g, aS, T, U, c, i, V, aT, aU, W, aV, X int32
	var w, Y, aW, Z, x, aa, y, z, aX, ab, aY, aZ, a0, ac, e, j int32
	var a1, h, a2, a3, A, a4, ad, a5, a6, a7, a8, a9, ae, ba, bb, f int32
	var af, bc, bd, be, bf, bg, bh, bi, ag, bj, bk, B, bl, ah, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, ai, bw, bx, by, aj, bz, bA, C int32
	var bB, D, bC, bD, bE, bF, bG, E, bH, bI, bJ, q, ak, al, bK, bL int32
	var bM, bN, bO, bP, bQ, am, bR, an, bS, bT, F, G, bU, ao, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, b7, b8, I, b9, r int32
	var ca, cb, ap, cc, cd, ce, cf, cg, aq, ch, ci, s, ar, cj, ck, cl int32
	var cm, cn, co, cp, as, cq, cr, J, cs, at, ct, cu, cv, cw, cx, cy int32
	var cz, cA, au, cB, cC, cD, cE, cF, cG, t, cH, cI, cJ, cK, cL, K int32
	var cM, cN, cO, u, av, aw, cP, cQ, cR, cS, cT, cU, cV, ax, cW, cX int32
	var ay, az, L, k, aA, cY, cZ, c0, N, O, c1, aB, aC, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, P, db, dc, dd, de, l, n, o, df, dg int32
	var dh, di, dj, dk, Q, dl, dm, dn int32
	_, _, _, _ = bm, bV, ct, c2
	p = 0
	aD = m.G1
	if aD == 2 {
		goto l
	}
	d = l0
	R = p
	S = p
m:
	aL = m.G1
	if aL == 2 {
		goto n
	}
	g = p
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	c = R
	i = S
	V = p
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	z = i
s:
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(g == ab) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	ac = c
w:
	e = ac
	j = z
b:
	a1 = m.G1
	if a1 != 0 {
		goto x
	}
	h = e&31 - 5
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	A = e
A:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	C = A
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	I = C
I:
	b9 = m.G1
	if b9 == 0 {
		goto J
	}
	r = I
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
M:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
c:
	m.StepsLeft = b
	return
l:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d = aI
	R = aJ
	S = aK
	goto m
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = o
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	m.StepsLeft = b
	return
n:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = T & 31
	c = T
	i = U
	V = base.B2i32(uint32(U) < 4)
	goto q
r:
	if V != 0 {
		e = c
		j = i
		goto b
	}
	aU = base.B2i32(i != 26)
	if aU == 0 {
		goto S
	}
	if i != 26 {
		goto g
	}
	if c&127002 == 53274 {
		goto g
	}
	if c&131072 != 0 {
		goto T
	}
	Y = 1610612736
U:
	Z = Y
V:
	x = Z & 67633151
	if x != 0 {
		y = x
		goto d
	}
	e = c
	j = x
	goto b
d:
	z = y
	goto s
W:
	aa = base.B2i32(c&131072 == 0)
	if c&131072 == 0 {
		e = c
		j = aa
		goto b
	}
	y = aa
	goto d
S:
	if c&127007 == 53274 {
		goto W
	}
	if c&127002 != 53274 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = aV
Y:
	w = X & 67633151
	if w != 0 {
		y = w
		goto d
	}
	e = c
	j = w
	goto b
X:
	if c&131072 != 0 {
		goto Z
	}
	W = 1610612736
aa:
	X = W
	goto Y
Z:
	W = 1879048193
	goto aa
g:
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Z = aW
	goto V
T:
	Y = 1879048193
	goto U
t:
	m.StepsLeft = b - 1
	Fn10712(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = c
		n = z
		o = 0
		goto a
	}
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = a0
	goto w
x:
	h = j
	goto y
z:
	switch h {
	case 0:
	default:
		goto c
	case 15:
		C = e
		goto E
	case 21:
		I = e
		goto I
	}
	a3 = base.B2i32(e&536870912 == 0)
	if e&536870912 == 0 {
		goto c
	}
	A = a3
	goto A
B:
	ad = 0
	a5 = m.G1
	if a5 == 2 {
		goto ab
	}
	f = d
	af = ad
ac:
	bc = m.G1
	if bc == 2 {
		goto ad
	}
	ag = ad
ae:
	bj = m.G1
	if bj == 0 {
		goto af
	}
	B = af
ag:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(ag == ah) != 0 {
		goto ah
	}
ai:
	bo = m.G1
	if bo == 0 {
		goto aj
	}
h:
	aj = 1
	bz = m.G1
	if bz == aj {
		l = A
		n = h
		o = aj
		goto a
	}
	goto C
ab:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f = ba
	af = bb
	goto ac
ak:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = B
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto h
ad:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ag = bi
	goto ae
af:
	bk = *(*int32)(unsafe.Add(a, _consts[50]))
	B = bk
	goto ag
ah:
	m.StepsLeft = b - 1
	bm = Fn9534(m, B, f)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ak
	}
	goto ai
aj:
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bp & -536870913
i:
	goto h
D:
	m.StepsLeft = b
	return
F:
	D = 0
	bC = m.G1
	if bC == 2 {
		goto al
	}
	q = d
	ak = D
	al = D
am:
	bK = m.G1
	if bK == 2 {
		goto an
	}
	am = D
ao:
	bR = m.G1
	if bR == 0 {
		goto ap
	}
	F = ak
	G = al
aq:
	bU = m.G1
	ao = 0
	if base.B2i32(bU == ao)|base.B2i32(am == ao) != 0 {
		goto ar
	}
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
e:
	b7 = m.G1
	if b7 == 1 {
		l = C
		n = h
		o = 2
		goto a
	}
	goto G
al:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	q = bH
	ak = bJ
	al = bI
	goto am
au:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	goto e
an:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	am = bQ
	goto ao
ap:
	an = q + 16
	bS = *(*int32)(unsafe.Add(a, uint32(an)))
	if bS == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, _consts[51]))
	F = an
	G = bT
	goto aq
ar:
	m.StepsLeft = b - 1
	bV = Fn9534(m, G, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto au
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto e
H:
	m.StepsLeft = b
	return
J:
	r = int32(uint32(I)>>12)&31 - 6
	goto K
L:
	switch r {
	case 0:
		goto Q
	default:
		goto c
	case 4:
	}
	goto M
N:
	ap = 0
	cc = m.G1
	if cc == 2 {
		goto av
	}
	s = d
	ar = ap
aw:
	cj = m.G1
	if cj == 2 {
		goto ax
	}
	as = ap
ay:
	cq = m.G1
	if cq == 0 {
		goto az
	}
	J = ar
aA:
	cs = m.G1
	at = 0
	if base.B2i32(cs == at)|base.B2i32(as == at) != 0 {
		goto aB
	}
j:
	cE = m.G1
	if cE == 1 {
		l = r
		n = h
		o = 3
		goto a
	}
	goto O
av:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	ci = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	s = ch
	ar = ci
	goto aw
aC:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = J
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	goto j
ax:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	as = cp
	goto ay
az:
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	J = cr + 628
	goto aA
aB:
	m.StepsLeft = b - 1
	ct = Fn9481(m, J, s, 5047, s)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aC
	}
	goto j
P:
	m.StepsLeft = b
	return
R:
	t = 0
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	u = d
	av = t
	aw = t
aE:
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	ax = t
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	L = av
	k = aw
	aA = t
aI:
	cY = m.G1
	if cY == 0 {
		goto aJ
	}
	N = u
	O = L
aK:
	c1 = m.G1
	aB = 0
	if base.B2i32(c1 == aB)|base.B2i32(ax == aB) != 0 {
		goto aL
	}
f:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
k:
	de = m.G1
	if de == 1 {
		l = r
		n = h
		o = 4
		goto a
	}
	goto c
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	cN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	u = cM
	av = cO
	aw = cN
	goto aE
aN:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aC
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto k
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ax = cV
	goto aG
aH:
	cX = m.G0
	ay = cX - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(u+8)))
	L = az
	k = ay
	aA = base.B2i32(az == 0)
	goto aI
aJ:
	if aA != 0 {
		goto f
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cZ&16 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
	N = c0 + 668
	O = k + 12
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	c2 = Fn9477(m, N, O, aC)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aN
	}
	goto f
aM:
	m.G0 = k + 16
	goto k
}
func Fn5785(m *base.Module, l0 int32) int32 {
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
	x = J
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	S = w
	T = I
	y = K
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
	J = ar
	K = as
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
	O = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aM = Fn12726(m, b, r, q, 4, 2839)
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
func Fn5861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a3, a4, a5, a6, a7, e, a8, a9, ba, bb, bc, Q, f, g, ao int32
	var u, bd, be, bf, bg, bh, bi, bj, i, bk, bl, ap, c, aq, bm, ar int32
	var R, bn, S, bo, as, T, at, bp, v, bq, U, br, bs, au, bt, av int32
	var w, bu, aw, ax, bv, bw, bx, by, bz, x, bA, bB, bC, bD, V, y int32
	var z, ay, bE, bF, bG, bH, bI, bJ, bK, A, bL, bM, d, bN, j, B int32
	var bO, az, bP, aA, bQ, bR, aB, bS, W, bT, bU, k, bV, X, bW, bX int32
	var aC, bY, bZ, Y, b0, b1, b2, b3, Z, aa, ab, b4, b5, b6, b7, b8 int32
	var b9, C, ca, cb, cc, cd, ce, l, cf, aD, ac, ad, aE, cg, n, ch int32
	var ci, o, cj, ck, aF, cl, cm, cn, co, aG, cp, aH, aI, aJ, ae, af int32
	var aK, aL, aM, cq, D, p, E, q, cr, cs, aN, ct, r, cu, ag, ah int32
	var ai, aj, cv, cw, cx, aO, aP, aQ, aR, cy, aS, cz, cA, cB, cC, cD int32
	var cE, cF, aT, cG, cH, cI, cJ, cK, cL, cM, s, cN, cO, F, cP, cQ int32
	var t, cR, aU, cS, aV, aW, cT, cU, ak, cV, aX, cW, cX, G, cY, al int32
	var cZ, c0, am, c1, aY, c2, c3, aZ, c4, c5, c6, H, I, c7, c8, c9 int32
	var da, db, a0, dc, dd, de, df, dg, dh, di, J, K, L, N, O, dj int32
	var dk, dl, dm, dn, do, h, dp, dq, dr int32
	var ds, a1, a2, an int64
	_, _ = b1, cZ
	P = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	Q = l0
	f = l1
	g = l2
	ao = l3
	u = P
	a1 = 0
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	i = P
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	c = ao
	aq = P
	an = a1
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	w = Q
n:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(i == aw) != 0 {
		goto o
	}
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	l = w
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	p = f
	E = g
	q = u
t:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	r = E
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	ag = l
	ah = p
	ai = r
	aj = q
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Q = a8
	f = a9
	g = ba
	ao = bb
	u = bc
	a1 = ds
	goto h
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = O
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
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
	i = bj
	goto j
k:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	a2 = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(g)
	c = ap
	aq = base.B2i32(int64(uint64(a2)>>32) == 0)
	an = a2
	goto l
m:
	if aq != 0 {
		l = Q
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	R = 0
	bn = m.G0
	S = bn - 16
	m.G0 = S
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	if bo != 0 {
		goto F
	}
	av = R
G:
	m.G0 = S + 16
	if av != 0 {
		ag = ar
		ah = f
		ai = g
		aj = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	w = ar
	goto n
F:
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	if as == 0 {
		goto H
	}
	v = as
I:
	if v != 0 {
		goto J
	}
K:
	U = v
f:
	m.StepsLeft = b - 1
	br = Fn5645(m, U)
	a = m.M
	b = m.StepsLeft
	au = br
L:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(au+16))))
	av = int32(uint32(bt)>>6) & 1
	goto G
M:
	bs = *(*int32)(unsafe.Add(a, uint32(v+328)))
	au = bs
	goto L
H:
	m.StepsLeft = b - 1
	T = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	if T == 0 {
		U = R
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if at == 0 {
		U = R
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(at+12)))
	v = bp
	goto I
J:
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	if bq == 0 {
		goto M
	}
	goto K
o:
	ax = 0
	bv = m.G1
	if bv == 2 {
		goto N
	}
	V = w
	y = 25172962
	z = c
	ay = ax
O:
	bE = m.G1
	if bE == 2 {
		goto P
	}
	A = ax
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	j = V
	B = ay
S:
	bO = m.G1
	if j != 0 {
		goto T
	}
	az = 1
U:
	if az != 0 {
		goto V
	}
	W = j
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	k = z
Y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
	aC = W
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	Y = aC
ac:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
ag:
	cd = m.G1
	if cd == 1 {
		J = w
		K = f
		L = g
		N = u
		O = 0
		goto a
	}
	goto p
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = bA
	y = bD
	z = bB
	ay = bC
	goto O
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ab
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	goto ag
P:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	A = bK
	goto Q
R:
	bM = m.G0
	d = bM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	bN = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(bN == 0)
	B = d
	goto S
T:
	az = bO
	goto U
V:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(A == aA) != 0 {
		goto ah
	}
	aB = j
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	W = aB
	goto W
ah:
	m.StepsLeft = b - 1
	bQ = Fn10246(m, 2832, B)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Z = j
		aa = z
		ab = 0
		goto d
	}
	aB = bQ
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	k = bU
	goto Y
Z:
	X = 1
	m.StepsLeft = b - 1
	bW = Fn12712(m, 25379149, 8, X, k)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == X {
		Z = W
		aa = k
		ab = X
		goto d
	}
	aC = bW
	goto aa
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Y = bZ
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn12472(m, k, y, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		Z = Y
		aa = k
		ab = 2
		goto d
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if aD == 0 {
		goto ak
	}
	n = aD
al:
	if n == 0 {
		o = n
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	if ch != 0 {
		o = n
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n+328)))
	aI = ci
am:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aJ == 0 {
		goto an
	}
	aM = aJ
ao:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aM+320))))
	D = cq ^ 1
e:
	p = aI
	E = D & 1
	q = base.I32_wrap_i64(an)
	goto t
b:
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if cj == 1 {
		goto ap
	}
aq:
	if o == 0 {
		goto ar
	}
	aG = o + 328
as:
	cp = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cp
at:
	aI = aH
	goto am
ak:
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	ad = 0
	if ac == ad {
		o = ad
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aE == 0 {
		o = ad
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	n = cg
	goto al
ap:
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = ck + 616
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cl != 0 {
		aG = aF
		goto as
	}
	goto aq
ar:
	cm = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+32)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+328)))
	aH = co
	goto at
an:
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = 1
	if ae == 0 {
		D = af
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aK == 0 {
		D = af
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if aL == 0 {
		D = af
		goto e
	}
	aM = aL
	goto ao
u:
	m.StepsLeft = b - 1
	cs = Fn5859(m, p, l, q, E)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ct = m.G1
	if ct == aN {
		J = l
		K = p
		L = E
		N = q
		O = aN
		goto a
	}
	r = cs
	goto v
w:
	if r == 0 {
		aO = l
		aP = p
		aQ = r
		aR = q
		goto B
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return r
y:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		J = ag
		K = ah
		L = ai
		N = aj
		O = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aS = 0
	cz = m.G1
	if cz == 2 {
		goto au
	}
	aT = aS
av:
	cG = m.G1
	if cG == 2 {
		goto aw
	}
	s = aS
ax:
	cN = m.G1
	if cN == 0 {
		goto ay
	}
	F = aT
az:
	cP = m.G1
	if cP == 0 {
		goto aA
	}
	t = F
aB:
	cR = m.G1
	if t != 0 {
		goto aC
	}
	aU = 1
aD:
	if aU != 0 {
		goto aE
	}
	aX = t
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
	G = aX
aH:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 1) != 0 {
		goto aI
	}
aJ:
	am = G
aK:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(s == 2) != 0 {
		goto aL
	}
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	aZ = am
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(s == 3) != 0 {
		goto aP
	}
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
aS:
	dh = m.G1
	if dh == 1 {
		J = aO
		K = aP
		L = aQ
		N = aR
		O = 3
		goto a
	}
	goto D
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aT = cF
	goto av
c:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = I
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a0
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = H
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + a0
	goto aS
aw:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	s = cM
	goto ax
ay:
	m.StepsLeft = b - 1
	cO = Fn10247(m)
	a = m.M
	b = m.StepsLeft
	F = cO
	goto az
aA:
	if F != 0 {
		aZ = F
		goto aO
	}
	m.StepsLeft = b - 1
	cQ = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(cQ == 0)
	goto aB
aC:
	aU = cR
	goto aD
aE:
	cS = m.G1
	aV = 0
	if base.B2i32(cS == aV)|base.B2i32(s == aV) != 0 {
		goto aT
	}
	ak = t
aU:
	cV = m.G1
	if cV == 0 {
		am = ak
		goto aK
	}
	aX = ak
	goto aF
aT:
	aW = 0
	m.StepsLeft = b - 1
	cT = Fn10246(m, 2850, aW)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		H = t
		I = aW
		goto c
	}
	ak = cT
	goto aU
aG:
	cX = *(*int32)(unsafe.Add(a, _consts[53]))
	G = cX
	goto aH
aI:
	al = 1
	m.StepsLeft = b - 1
	cZ = Fn12712(m, 25389356, 34, al, G)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == al {
		H = G
		I = al
		goto c
	}
	goto aJ
aL:
	aY = 1
	m.StepsLeft = b - 1
	Fn12618(m, aY)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aY {
		H = am
		I = 2
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		H = aZ
		I = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	m.StepsLeft = b - 1
	an = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	bK = Fn5662(m, t, l, A, aq, B, R)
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
	Fn5663(m, e)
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
	b7 = Fn6034(m, c, d)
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
	ce = Fn6058(m, u, H, w)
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
	Fn9502(m, Y)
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
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS, aT, h, K, c, al int32
	var am, aU, aV, aW, aX, aY, aZ, a0, g, a1, a2, L, w, e, a3, an int32
	var a4, ao, x, a5, ap, a6, aq, N, ar, a7, a8, y, d, a9, z, ba int32
	var as, O, bb, at, p, bc, bd, be, bf, bg, q, bh, bi, bj, bk, bl int32
	var r, i, au, av, P, bm, bn, bo, bp, bq, br, bs, A, bt, bu, aw int32
	var bv, bw, Q, f, bx, B, by, ax, bz, bA, C, bB, bC, D, bD, bE int32
	var ay, bF, R, bG, bH, bI, S, T, U, bJ, az, bK, bL, bM, V, W int32
	var X, Y, Z, bN, bO, bP, bQ, bR, bS, s, bT, bU, bV, bW, bX, bY int32
	var t, bZ, aA, b0, b1, E, b2, b3, b4, b5, aa, b6, F, b7, u, b8 int32
	var b9, ca, aB, cb, G, cc, cd, ab, ce, cf, aC, ac, ad, H, cg, ae int32
	var aD, aE, ch, aF, ci, cj, ck, cl, cm, af, cn, co, cp, I, ag, ah int32
	var cq, cr, cs, ct, cu, cv, cw, ai, cx, aG, cy, cz, aj, cA, aH, cB int32
	var cC, aI, aJ, cD, cE, cF, cG, cH, cI, ak, cJ, cK, cL, cM, cN, j int32
	var k, l, n, cO, cP, cQ, cR, cS, cT, v, cU, cV, cW int32
	_ = bK
	J = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	h = l0
	K = l1
	c = l2
	al = J
	am = J
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	g = J
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	w = al
	e = am
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	x = w
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	y = h
	d = x
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	z = y
s:
	ba = m.G1
	if z != 0 {
		goto t
	}
	as = 1
u:
	O = 0
	bb = m.G1
	if base.B2i32(bb == O)|base.B2i32(g == O) != 0 {
		goto v
	}
	at = O
w:
	if at != 0 {
		goto x
	}
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	t = z
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	b1 = m.G1
	if b1 == 0 {
		ab = t
		goto c
	}
	E = t
D:
	b2 = m.G1
	if b2|d == 0 {
		ac = E
		ad = d
		H = 6
		goto d
	}
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	aa = E
F:
	b6 = m.G1
	if b6 != 0 {
		goto G
	}
	F = base.B2i32(aa == 0)
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	u = F
J:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	ca = m.G1
	if ca == 0 {
		ab = u
		goto c
	}
	aB = u
M:
	cb = m.G1
	if cb != 0 {
		goto N
	}
	G = e + 8
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	ab = G
c:
	ce = m.G1
	if ce != 0 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = cf
S:
	ac = ab
	ad = d
	H = aC
d:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	ae = ac
	aD = H
	aE = ad
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	cN = m.G1
	if cN == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	h = aP
	K = aT
	c = aQ
	al = aR
	am = aS
	goto i
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = n
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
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
	g = a0
	goto k
l:
	a2 = m.G0
	L = a2 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	w = base.B2i32(2 <= uint32(h))
	e = L
	goto m
n:
	if w != 0 {
		ae = h
		aD = c
		aE = w
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&32768 == 0 {
		goto Y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ao = a4
Z:
	x = ao
	goto o
Y:
	ao = int32(uint32(an)>>16) & 15
	goto Z
p:
	ap = 0
	if x == ap {
		ac = h
		ad = x
		H = ap
		goto d
	}
	a6 = m.G0
	aq = 16
	N = a6 - aq
	m.G0 = N
	m.StepsLeft = b - 1
	ar = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ar
	a7 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	a8 = Fn10862(m, a7)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aq
	y = base.B2i32(h == 0)
	d = base.B2i32(a8 != 0)
	goto q
r:
	if y != 0 {
		E = y
		goto D
	}
	z = base.B2i32(d == 0)
	goto s
t:
	as = ba
	goto u
v:
	at = as
	goto w
x:
	p = 0
	bc = m.G1
	if bc == 2 {
		goto aa
	}
	r = 25289323
	i = p
	au = p
	av = p
	P = p
ab:
	bm = m.G1
	if bm == 2 {
		goto ac
	}
	A = p
ad:
	bt = m.G1
	if bt == 0 {
		goto ae
	}
	Q = au
	f = av
af:
	bx = m.G1
	if bx == 0 {
		goto ag
	}
	B = Q
ah:
	by = m.G1
	ax = 0
	if base.B2i32(by == ax)|base.B2i32(A == ax) != 0 {
		goto ai
	}
	C = B
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
	D = P
al:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(A == 1) != 0 {
		goto am
	}
	R = i
an:
	bG = m.G1
	if bG == 0 {
		goto ao
	}
	S = r
	T = R
	U = C
ap:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto aq
	}
e:
	bM = m.G1
	if bM == 0 {
		goto ar
	}
f:
	bW = m.G1
	if bW == 1 {
		j = z
		k = c
		l = d
		n = 0
		goto a
	}
	goto y
aa:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bh
	i = bl
	au = bi
	av = bj
	P = bk
	goto ab
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = Z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto f
ac:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	A = bs
	goto ad
ae:
	bu = m.G0
	aw = bu - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bv = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Q = base.B2i32(bw == 2)
	f = aw
	goto af
ag:
	if Q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	B = f + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	bz = Fn11179(m, B)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		V = r
		W = i
		X = B
		Y = P
		Z = 0
		goto b
	}
	C = bz
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = bC
	goto al
am:
	m.StepsLeft = b - 1
	bE = Fn5107(m, 0, C, D, r, i)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bF = m.G1
	if bF == ay {
		V = r
		W = i
		X = C
		Y = D
		Z = ay
		goto b
	}
	R = bE
	goto an
ao:
	bH = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	bI = *(*int32)(unsafe.Add(a, _consts[48]))
	S = bH
	T = bI
	U = f + 12
	goto ap
aq:
	az = 1
	m.StepsLeft = b - 1
	bK = Fn11034(m, S, T, az, U)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == az {
		V = S
		W = T
		X = U
		Y = D
		Z = 2
		goto b
	}
	goto e
ar:
	m.G0 = f + 16
	goto f
z:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bY
	t = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3088, t)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b0 = m.G1
	if b0 == aA {
		j = t
		k = c
		l = d
		n = aA
		goto a
	}
	goto C
E:
	m.StepsLeft = b - 1
	b4 = Fn8141(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = E
		k = c
		l = d
		n = 2
		goto a
	}
	aa = b4
	goto F
G:
	F = aa
	goto H
I:
	if F != 0 {
		aB = F
		goto M
	}
	u = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3089, u)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = u
		k = c
		l = d
		n = 3
		goto a
	}
	goto L
N:
	G = aB
	goto O
P:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3090, G)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = G
		k = c
		l = d
		n = 4
		goto a
	}
	goto Q
R:
	aC = c
	goto S
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
V:
	aF = 0
	ci = m.G1
	if ci == 2 {
		goto as
	}
	I = ae
	ag = aF
	ah = 1
at:
	cq = m.G1
	if cq == 2 {
		goto au
	}
	ai = aF
av:
	cx = m.G1
	aG = 0
	if base.B2i32(cx == aG)|base.B2i32(ai == aG) != 0 {
		goto aw
	}
	aj = I
ax:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ai == 1) != 0 {
		goto ay
	}
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
aB:
	cM = m.G1
	if cM == 1 {
		j = ae
		k = aD
		l = aE
		n = 5
		goto a
	}
	goto W
as:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	co = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	I = cn
	ag = co
	ah = cp
	goto at
g:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	goto aB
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
	cy = Fn10881(m, I, ag, ah)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aI = I
		aJ = 0
		goto g
	}
	aj = cy
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5273(m, aj)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cB = m.G1
	if cB == aH {
		aI = aj
		aJ = aH
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, c, d int32
	var at, T, U, V, A, be, bf, bg, bh, bi, bj, bk, j, bl, bm, B int32
	var bn, bo, bp, au, bq, av, C, o, f, br, aw, bs, bt, D, W, bu int32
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
	bp = *(*int32)(unsafe.Add(a, uint32(c+80)))
	au = c + 72
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	av = au
	C = bq
	o = bp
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
	aw = 25404859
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
	bL = *(*int32)(unsafe.Add(a, _consts[55]))
	E = bL
	goto V
W:
	if E != 0 {
		G = E
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	if !(0 <= Z) {
		ab = Z
		F = 0
		goto X
	}
	aD = Z & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[36]))
	if aD < bN {
		goto ae
	}
	aa = 0
af:
	*(*int32)(unsafe.Add(a, _consts[55])) = aa
	ad = aa
	goto d
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[38])))
	aa = bO
	goto af
Y:
	m.StepsLeft = b - 1
	bQ = Fn4678(m)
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
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	if bT <= aF {
		G = 0
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[38])))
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
	ca = Fn10561(m, p, q, f, o)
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
	cf = Fn5762(m, I, aL)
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
	cB = Fn9584(m, 25367803, 26)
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
	Fn10557(m, n, ao, ap, g)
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
	cG = Fn9599(m, g, 25367763, aW)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[57]))
	O = cJ
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn5103(m, O, g)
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
	Fn5297(m, as, 6, 10)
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
func Fn6388(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, ak, al, am, an, u, ao, ap, aq, ar, c, R, d, v, as int32
	var at, au, av, aw, ax, ay, e, az, o, aA, B, C, w, p, aB, S int32
	var D, aC, T, aD, aE, l, aF, U, f, n, x, aG, V, aH, W, aI int32
	var aJ, aK, X, y, Y, Z, aL, aM, aN, aa, aO, ab, aP, q, r, s int32
	var aQ, aR, aS, E, F, G, aT, aU, z, aV, aW, aX, H, I, J, K int32
	var aY, L, aZ, a0, a1, a2, a3, ac, a4, a5, ad, ae, a6, a7, a8, a9 int32
	var ba, bb, bc, af, bd, be, N, ag, O, P, bf, ah, bg, bh, bi, bj int32
	var bk, bl, bm, bn, ai, bo, bp, bq, br, bs, bt, Q, bu, bv, bw, g int32
	var h, i, j, k, bx, by, bz, bA, bB, bC, A, bD, bE, bF int32
	t = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	R = t
	d = t
	v = t
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	e = t
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	o = base.B2i32(c == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	w = o
	p = v
k:
	aB = m.G1
	if w != 0 {
		goto l
	}
	S = 1
m:
	D = 0
	aC = m.G1
	if base.B2i32(aC == D)|base.B2i32(e == D) != 0 {
		goto n
	}
	T = D
o:
	if T != 0 {
		goto p
	}
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	f = w
	n = d
	x = p
s:
	aG = m.G1
	if n != 0 {
		goto t
	}
	V = 1
u:
	if V != 0 {
		goto v
	}
w:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+104)))
	y = X
	Y = base.B2i32(X == 0)
y:
	if Y != 0 {
		goto z
	}
	Z = 1
A:
	if Z != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	q = f
	r = n
	s = y
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	E = q
	F = r
	G = s
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	z = c
J:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	H = z
	I = E
	J = F
	K = G
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bs = m.G1
	if bs == 0 {
		goto Q
	}
	Q = H
R:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = ao
	R = ap
	d = ar
	v = aq
	goto e
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = k
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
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
	e = ay
	goto g
h:
	o = R
	goto i
j:
	if o != 0 {
		q = o
		r = d
		s = v
		goto b
	}
	if c&3 != 0 {
		q = o
		r = d
		s = v
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B & 2048
	if C != 0 {
		q = B
		r = d
		s = C
		goto b
	}
	w = base.B2i32(B&16415 != 16389)
	p = C
	goto k
l:
	S = aB
	goto m
n:
	T = S
	goto o
p:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = c
		h = w
		i = d
		j = p
		k = 0
		goto a
	}
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l == 0 {
		E = l
		F = d
		G = p
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aF < 0 {
		H = c
		I = l
		J = d
		K = p
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(l+84)))
	f = l
	n = base.B2i32(U == 0)
	x = U
	goto s
t:
	V = aG
	goto u
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
W:
	goto w
V:
	m.StepsLeft = b - 1
	Fn10555(m, x)
	a = m.M
	b = m.StepsLeft
	W = 1
	aI = m.G1
	if aI == W {
		g = c
		h = f
		i = n
		j = x
		k = W
		goto a
	}
	goto W
x:
	y = x
	Y = n
	goto y
z:
	Z = aJ
	goto A
B:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
Y:
	goto C
X:
	m.StepsLeft = b - 1
	Fn10555(m, y)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		g = c
		h = f
		i = n
		j = y
		k = 2
		goto a
	}
	goto Y
D:
	aa = f + 116
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO & -32513
	ab = f + 12
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP&-4101 | 4
	m.StepsLeft = b
	return c
E:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		g = c
		h = q
		i = r
		j = s
		k = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	z = aU
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, z, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = z
		h = E
		i = F
		j = G
		k = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	L = 0
	aZ = m.G1
	if aZ == 2 {
		goto Z
	}
	ad = L
	ae = L
aa:
	a6 = m.G1
	if a6 == 2 {
		goto ab
	}
	af = L
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
	O = ad
	P = ae
ae:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(af == ah) != 0 {
		goto af
	}
ag:
	bh = m.G1
	if bh == 0 {
		goto ah
	}
c:
	br = m.G1
	if br == 1 {
		g = H
		h = I
		i = J
		j = K
		k = 5
		goto a
	}
	goto P
Z:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = a5
	ae = a4
	goto aa
ai:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = O
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto c
ab:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto ac
ad:
	be = m.G0
	N = be - 16
	m.G0 = N
	m.StepsLeft = b - 1
	ag = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	O = ag
	P = N
	goto ae
af:
	m.StepsLeft = b - 1
	Fn10226(m, O)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ai
	}
	goto ag
ah:
	m.G0 = P + 16
	goto c
Q:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, Q, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = Q
		h = I
		i = J
		j = K
		k = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aw, ax, ay, az, aA, q, aB, aC, aD, aE, aF, g, c, d, D int32
	var S, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, T, e, aP, U, aQ int32
	var aR, aS, aT, aU, aV, aW, h, aX, aY, aZ, a0, a1, a2, a3, V, a4 int32
	var W, a5, E, a6, X, Y, a7, a8, a9, ba, bb, bc, bd, Z, be, bf int32
	var bg, bh, bi, F, bj, t, bk, u, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, v, bu, bv, bw, bx, by, bz, bA, bB, aa, ab, bC, bD, ac, bE int32
	var bF, bG, bH, bI, bJ, ad, bK, bL, bM, bN, bO, ae, af, bP, ag, G int32
	var bQ, w, x, bR, bS, bT, bU, bV, o, p, y, bW, bX, ah, ai, bY int32
	var H, I, bZ, aj, b0, b1, b2, b3, b4, J, b5, b6, b7, r, K, ak int32
	var b8, b9, ca, cb, cc, cd, ce, L, cf, cg, z, al, ch, am, an, ci int32
	var cj, ck, cl, N, cm, ao, cn, co, ap, aq, cp, cq, cr, cs, ct, cu int32
	var O, cv, cw, cx, cy, cz, P, cA, cB, cC, ar, A, cD, B, cE, cF int32
	var cG, Q, cH, as, at, au, av, cI, cJ, R, cK, cL, cM, i, j, k int32
	var l, n, cN, cO, cP, cQ, cR, cS, s, cT, cU, cV int32
	C = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	g = l0
	c = l1
	d = l2
	D = C
	S = C
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	f = C
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	e = S
l:
	aP = m.G1
	U = 0
	if base.B2i32(aP == U)|base.B2i32(f == U) != 0 {
		goto m
	}
	t = D
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	u = t
p:
	bl = m.G1
	if bl|u != 0 {
		goto q
	}
	G = d >> 1
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	w = G
	x = u
t:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	o = g
	p = w
	y = x
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	I = y
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	P = I
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	ar = P
F:
	A = ar
G:
	cD = m.G1
	if cD != 0 {
		goto H
	}
	B = e + 4
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	Q = B
K:
	cH = m.G1
	if cH == 0 {
		goto L
	}
	as = o
	at = Q
	au = p
	av = A
M:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	R = as
O:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	cM = m.G1
	if cM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = aB
	c = aF
	d = aC
	D = aD
	S = aE
	goto h
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = n
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	m.StepsLeft = b
	return 0
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	f = aM
	goto j
k:
	aO = m.G0
	T = aO - 16
	m.G0 = T
	e = T
	goto l
m:
	aQ = m.G1
	if aQ == 2 {
		goto S
	}
	h = d
T:
	aX = m.G1
	if aX == 2 {
		goto U
	}
	V = 0
V:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
	E = h
X:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(V == X) != 0 {
		goto Y
	}
Z:
	a8 = m.G1
	if a8 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bj = m.G1
	if bj == 1 {
		i = g
		j = c
		k = d
		l = D
		n = 0
		goto a
	}
	t = F
	goto n
S:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	h = aW
	goto T
ab:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + Z
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = E
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + Z
	F = 0
	goto b
U:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto V
W:
	if h&1 != 0 {
		goto ac
	}
	if h == 0 {
		goto c
	}
	if h&2 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&31 != 10 {
		goto c
	}
	F = base.B2i32(W&8192 == 0)
	goto b
ac:
	F = int32(uint32(h) >> 31)
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, _consts[30]))
	E = a5
	goto X
Y:
	Y = 0
	m.StepsLeft = b - 1
	Fn5099(m, E, 25219037, Y)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto ab
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if t != 0 {
		as = g
		at = c
		au = d
		av = t
		goto M
	}
	u = base.B2i32(d&1 == 0)
	goto p
q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 1) != 0 {
		goto ad
	}
	ag = d
ae:
	G = ag
	goto r
ad:
	bn = m.G1
	if bn == 2 {
		goto af
	}
	v = d
ag:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto ah
	}
	aa = 0
ai:
	if base.B2i32(bu == 0)|base.B2i32(aa == 0) != 0 {
		goto aj
	}
	ac = v
ak:
	bE = m.G1
	if bE == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	bP = m.G1
	if bP == af {
		i = g
		j = c
		k = d
		l = u
		n = af
		goto a
	}
	ag = ae
	goto ae
af:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = bt
	goto ag
am:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ab
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + ad
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = v
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ad
	ae = 0
	goto d
ah:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aa = bB
	goto ai
aj:
	ab = 0
	m.StepsLeft = b - 1
	bC = Fn7510(m, v, ab)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto am
	}
	ac = bC
	goto ak
al:
	ae = ac
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	w = e + 12
	x = e + 8
	goto t
u:
	m.StepsLeft = b - 1
	Fn6676(m, g, w, x)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = g
		j = c
		k = w
		l = x
		n = 2
		goto a
	}
	goto v
w:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = bV
	p = bU
	y = base.B2i32(c&255 == 14)
	goto x
y:
	if y != 0 {
		P = y
		goto D
	}
	bX = base.B2i32(c == 0)
	if c == 0 {
		H = bX
		goto e
	}
	ah = c & 3
	if ah != 0 {
		H = ah
		goto e
	}
	ai = 0
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY&31 == 20 {
		A = ai
		goto G
	}
	H = ai
e:
	I = H
	goto z
A:
	aj = 0
	b0 = m.G1
	if b0 == 2 {
		goto an
	}
	r = c
	K = 20
	ak = aj
ao:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	L = aj
aq:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto ar
	}
	z = base.B2i32(r != 10)
as:
	if z != 0 {
		goto at
	}
	al = 1
au:
	if al != 0 {
		goto av
	}
aw:
	ck = m.G1
	if ck == 0 {
		goto ax
	}
	N = z
ay:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(L == 1) != 0 {
		goto az
	}
aA:
	co = m.G1
	if co == 0 {
		goto aB
	}
aC:
	cy = m.G1
	if cy == 1 {
		i = o
		j = c
		k = p
		l = I
		n = 3
		goto a
	}
	goto B
an:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	r = b5
	K = b6
	ak = b7
	goto ao
f:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aq
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(O))) = r
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ap
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	goto aC
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	L = ce
	goto aq
ar:
	z = ak
	goto as
at:
	al = cf
	goto au
av:
	ch = m.G1
	am = 0
	if base.B2i32(ch == am)|base.B2i32(L == am) != 0 {
		goto aD
	}
aE:
	cj = m.G1
	if cj == 0 {
		goto aF
	}
	goto aw
aD:
	an = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, an)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		ap = z
		aq = an
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	cl = Fn5143(m, r)
	a = m.M
	b = m.StepsLeft
	N = cl
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5142(m, r, N, K)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cn = m.G1
	if cn == ao {
		ap = N
		aq = ao
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	cB = Fn10017(m, c)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = o
		j = c
		k = p
		l = P
		n = 4
		goto a
	}
	ar = cB
	goto F
H:
	B = c
	goto I
J:
	m.StepsLeft = b - 1
	cF = Fn6757(m, o, p, A, B)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		i = o
		j = B
		k = p
		l = A
		n = 5
		goto a
	}
	Q = cF
	goto K
L:
	m.G0 = e + 16
	m.StepsLeft = b
	return Q
N:
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	R = cJ
	goto O
P:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25376823, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		i = R
		j = at
		k = au
		l = av
		n = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6857(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, R, S, T, U, V, j, W, X, Y, Z, e, d, B, C, aa int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, f, aj, ak, D, b, h, E int32
	var al, am, F, t, k, an, G, H, ao, ap, I, u, aq, ar, J, v int32
	var w, as, K, x, at, l, au, L, av, y, n, aw, o, ax, ay, az int32
	var z, aA, N, A, aB, aC, aD, O, P, aE, p, q, r, aF, aG, aH int32
	var aI, aJ, aK, s, aL, aM, aN int32
	var Q int64
	i = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	e = l0
	d = l1
	B = i
	C = i
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	g = i
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	b = B
	h = C
	E = i
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	k = h
k:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(g == G) != 0 {
		goto l
	}
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	x = k
b:
	at = m.G1
	if at != 0 {
		goto o
	}
	l = b + 32
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	y = d
	n = l
c:
	aw = m.G1
	if aw != 0 {
		goto s
	}
	o = b + 32
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	z = o
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	A = z
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	O = e
z:
	P = O
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = W
	d = X
	B = Y
	C = Z
	goto e
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	m.StepsLeft = c
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto g
h:
	ai = m.G0
	f = ai - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = f + 32
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+84))))
	D = ak & 31
	b = f
	h = D
	E = base.B2i32(7 < uint32(D))
	goto i
j:
	if E != 0 {
		x = h
		goto b
	}
	am = base.B2i32(int32(1)<<(uint(h)%32)&193 == 0)
	if int32(1)<<(uint(h)%32)&193 == 0 {
		x = am
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	t = b + 16
	*(*int32)(unsafe.Add(a, uint32(d+108))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	k = t
	goto k
l:
	H = 0
	m.StepsLeft = c - 1
	Fn6858(m, e, d, b, H, d)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = d
		q = k
		r = H
		goto a
	}
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I != 0 {
		goto C
	}
	J = k
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		y = v
		n = J
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(w+4))) = v
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = w
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	y = K
	n = w
	goto c
C:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(u+4))) = I
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = u
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	J = u
	goto D
o:
	l = x
	goto p
q:
	m.StepsLeft = c - 1
	Fn6858(m, e, d, l, 0, d)
	a = m.M
	c = m.StepsLeft
	L = 1
	av = m.G1
	if av == L {
		p = d
		q = l
		r = L
		goto a
	}
	goto r
s:
	o = y
	goto t
u:
	m.StepsLeft = c - 1
	ay = Fn6811(m, e, o)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = o
		q = n
		r = 2
		goto a
	}
	z = ay
	goto v
w:
	N = 0
	if z == N {
		P = N
		goto A
	}
	A = b + 32
	goto x
y:
	m.StepsLeft = c - 1
	aC = Fn6812(m, e, A)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = A
		q = n
		r = 3
		goto a
	}
	O = aC
	goto z
B:
	m.G0 = b + 48
	m.StepsLeft = c
	return P
}
func Fn6988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	N = 25297030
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
	bR = Fn7186(m, p)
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
	bT = Fn5098(m, S, T, w, -1, aA, N, q)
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
	Fn5669(m, p, h)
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
	Fn5331(m, h)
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
	Fn6822(m, g, C, D, ae, af)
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
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aS = Fn6840(m, d, y)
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
	aX = Fn6840(m, d, h)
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
	bj = *(*int32)(unsafe.Add(a, _consts[59]))
	D = bj
	goto U
V:
	m.StepsLeft = b - 1
	bl = Fn7668(m, D)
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
	Fn8634(m, E, J, K, N)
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
	Fn10641(m, c)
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
	Fn8395(m, P)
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
	cd = *(*int32)(unsafe.Add(a, _consts[58]))
	R = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25281646, t)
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
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF, f, c, E, S int32
	var T, aG, aH, aI, aJ, aK, aL, aM, g, aN, aO, U, V, W, X, aP int32
	var u, Y, o, v, aQ, aR, Z, aS, w, x, aT, aa, aU, aV, d, aW int32
	var aX, y, aY, aZ, ab, a0, p, a1, a2, q, a3, ac, a4, ad, a5, a6 int32
	var a7, a8, a9, F, ba, bb, bc, z, G, ae, bd, be, bf, bg, bh, bi int32
	var bj, af, bk, bl, H, bm, ag, bn, bo, ah, bp, bq, br, bs, bt, bu int32
	var bv, I, bw, bx, by, ai, bz, J, bA, A, bB, aj, bC, bD, bE, bF int32
	var bG, K, bH, bI, bJ, B, L, ak, bK, bL, bM, bN, bO, bP, bQ, al int32
	var bR, bS, N, bT, am, bU, bV, an, bW, bX, bY, bZ, b0, b1, b2, O int32
	var b3, b4, b5, ao, b6, ap, e, b7, aq, b8, P, r, C, b9, ar, ca int32
	var cb, cc, D, cd, ce, cf, as, cg, at, au, Q, av, ch, ci, R, cj int32
	var ck, cl, h, i, j, k, l, cm, cn, co, cp, cq, cr, s, cs, ct int32
	var cu int32
	_ = ce
	t = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	f = l0
	c = l1
	E = l2
	S = t
	T = t
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	g = t
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	u = E
	Y = t
	o = S
	v = T
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	w = u
	x = v
l:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto m
	}
	d = x
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	y = w
p:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	p = f
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	q = y
t:
	a3 = m.G1
	if q != 0 {
		goto u
	}
	ac = 1
v:
	if ac != 0 {
		goto w
	}
	A = p
x:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	ap = A
z:
	e = ap
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	r = c
	C = q
C:
	b9 = m.G1
	if r != 0 {
		goto D
	}
	ar = 1
E:
	if ar != 0 {
		goto F
	}
	as = r
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	at = e
	au = as
	Q = C
	av = d
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	R = at
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 6) != 0 {
		goto L
	}
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = aB
	c = aC
	E = aD
	S = aF
	T = aE
	goto f
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = l
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = b
	return 0
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = aM
	goto h
i:
	aO = m.G0
	U = aO - 16
	m.G0 = U
	V = 4
	W = (E-1)&-4 + V
	X = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	aP = *(*int32)(unsafe.Add(a, uint32(X+V)))
	u = W
	Y = base.B2i32(uint32(aP) <= uint32(W))
	o = U
	v = X
	goto j
k:
	if Y != 0 {
		at = f
		au = c
		Q = u
		av = v
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = aR + u
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = Z
	x = aS
	goto l
m:
	m.StepsLeft = b - 1
	aU = Fn6840(m, f, x)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		h = f
		i = c
		j = w
		k = x
		l = 0
		goto a
	}
	d = aU
	goto n
o:
	aX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	y = aX
	goto p
q:
	m.StepsLeft = b - 1
	aZ = Fn6840(m, f, y)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		h = f
		i = c
		j = y
		k = d
		l = ab
		goto a
	}
	p = aZ
	goto r
s:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = base.B2i32(a2&31 != 14)
	goto t
u:
	ac = a3
	goto v
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	J = p
P:
	bA = m.G1
	if bA == 0 {
		e = J
		goto A
	}
	A = J
	goto x
O:
	ad = 0
	a5 = m.G1
	if a5 == 2 {
		goto Q
	}
	z = d
	G = p
	ae = ad
R:
	bd = m.G1
	if bd == 2 {
		goto S
	}
	af = ad
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
	H = ae
V:
	bm = m.G1
	ag = 0
	if base.B2i32(bm == ag)|base.B2i32(af == ag) != 0 {
		goto W
	}
	ah = z
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bz = m.G1
	if bz == 1 {
		h = p
		i = c
		j = q
		k = d
		l = 2
		goto a
	}
	J = ai
	goto P
Q:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	z = ba
	G = bb
	ae = bc
	goto R
Z:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(I))) = z
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ai = 0
	goto b
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = bj
	goto T
U:
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	H = bl
	goto V
W:
	m.StepsLeft = b - 1
	bn = Fn4531(m, H, z, G)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto Z
	}
	ah = bn
	goto X
Y:
	ai = ah
	goto b
y:
	aj = 0
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	B = d
	L = A
	ak = aj
ab:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	al = aj
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	N = ak
af:
	bT = m.G1
	am = 0
	if base.B2i32(bT == am)|base.B2i32(al == am) != 0 {
		goto ag
	}
	an = B
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		h = A
		i = c
		j = q
		k = d
		l = 3
		goto a
	}
	ap = ao
	goto z
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	B = bH
	L = bI
	ak = bJ
	goto ab
aj:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	ao = 0
	goto c
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	al = bQ
	goto ad
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	N = bS
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn8698(m, N, B, L)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto aj
	}
	an = bU
	goto ah
ai:
	ao = an
	goto c
B:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aq < 0 {
		goto ak
	}
	P = aq
al:
	r = base.B2i32(P&64 == 0)
	C = P
	goto C
ak:
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
d:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = b8
	goto al
D:
	ar = b9
	goto E
F:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 4) != 0 {
		goto am
	}
	D = r
an:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto ao
	}
ap:
	as = D
	goto G
am:
	m.StepsLeft = b - 1
	cb = Fn7679(m, e)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		h = e
		i = r
		j = C
		k = d
		l = 4
		goto a
	}
	D = cb
	goto an
ao:
	m.StepsLeft = b - 1
	ce = Fn8440(m, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		h = e
		i = D
		j = C
		k = d
		l = 5
		goto a
	}
	goto ap
H:
	m.G0 = o + 16
	m.StepsLeft = b
	return e
J:
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	ci = *(*int32)(unsafe.Add(a, _consts[58]))
	R = ci
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25281646, o)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		h = R
		i = au
		j = Q
		k = av
		l = 6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7100(m *base.Module, l0 int32, l1 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = cK
	a9 = cO
	ba = cL
	ad = cN
	B = cM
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
	cY = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	cZ = Fn5818(m, 24)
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
	c2 = Fn5665(m, q, 8199, 24)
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
	m.StepsLeft = b - 1
	be = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = be
	G = be
	goto ab
ac:
	m.StepsLeft = b - 1
	c7 = Fn5664(m, G, F, 7, 24)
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
	db = Fn5762(m, 0, 4)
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
	dt = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(dt) <= uint32(t) {
		aq = H
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[25]))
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
	if dy&1 == 0 {
		goto as
	}
	bq = bp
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
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dz
	goto at
au:
	br = 0
	goto av
x:
	m.StepsLeft = b - 1
	dC = Fn4046(m, c, J)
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
	dV = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(dV) <= uint32(v) {
		aD = P
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[25]))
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
	if d0&1 == 0 {
		goto aI
	}
	bI = bH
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
	dK = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(dK) <= uint32(u) {
		ax = N
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[25]))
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
	if dP&1 == 0 {
		goto aQ
	}
	bC = bB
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dQ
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
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = d1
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
	em = Fn4053(m, bO, T, aF)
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
	eC = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(eC) <= 154 {
		bX = aM
		goto a4
	}
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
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
	if eH&1 == 0 {
		goto a7
	}
	bW = bV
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
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eI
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
	V = 25348661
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
	e1 = *(*int32)(unsafe.Add(a, _consts[32]))
	aV = e1
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	e3 = Fn9585(m, aV, V, aU, b3)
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
	fz = Fn4053(m, cb, X, aY)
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
	Y = 25336297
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
	f3 = *(*int32)(unsafe.Add(a, _consts[32]))
	a5 = f3
	goto bA
bB:
	cj = 0
	m.StepsLeft = b - 1
	f5 = Fn9585(m, a5, Y, a4, cj)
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
	gj = Fn4076(m, c, Z)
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
func Fn7177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, g, A, h, B, o, C, D, p, I, q, J, ao, ap, aq int32
	var ar, as, at, au, k, av, aw, K, ax, ay, b, r, az, aA, l, L int32
	var E, f, aB, N, aC, aD, aE, aF, aG, O, aH, aI, s, F, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, P, Q, aR, aS, R, aT, S, aU, aV, aW int32
	var aX, aY, aZ, T, a0, a1, a2, U, a3, t, a4, a5, a6, G, a7, a8 int32
	var V, u, a9, ba, W, bb, v, bc, bd, be, i, j, bf, H, bg, bh int32
	var bi, bj, bk, bl, X, w, x, y, z, bm, bn, bo, bp, bq, br, e int32
	var bs, bt, bu int32
	_, _ = bd, bh
	n = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	g = l0
	A = l1
	h = l2
	B = l3
	o = l4
	C = l5
	D = l6
	p = l7
	I = n
	q = n
	J = n
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	k = n
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	b = I
	r = J
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	E = q
	f = r
k:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(k == N) != 0 {
		goto l
	}
	t = E
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	u = t
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	v = u
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
s:
	i = v
	j = f
a:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	H = g
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto v
	}
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 44
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = *(*int32)(unsafe.Add(a, uint32(d)+40))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ad
	A = an
	h = ae
	B = af
	o = ag
	C = ah
	D = ai
	p = aj
	I = ak
	q = al
	J = am
	goto e
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 44
	m.StepsLeft = c
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto g
h:
	aw = m.G0
	K = aw - 48
	m.G0 = K
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+572)))
	b = K
	r = base.B2i32(ay&16 == 0)
	goto i
j:
	if r != 0 {
		i = q
		j = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(aA+560)))
	if h&-3 == 0 {
		i = q
		j = l
		goto a
	}
	L = base.B2i32(l&-3 == 0)
	if l&-3 == 0 {
		i = L
		j = l
		goto a
	}
	E = L
	f = l
	goto k
l:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	s = f
	F = h
z:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto A
	}
	P = 0
B:
	if base.B2i32(aJ == 0)|base.B2i32(P == 0) != 0 {
		goto C
	}
	R = s
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		w = g
		x = E
		y = f
		z = 0
		goto b
	}
	t = U
	goto m
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = aH
	F = aI
	goto z
F:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = F
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = aQ
	goto B
C:
	Q = 0
	m.StepsLeft = c - 1
	aR = Fn6050(m, s, F, Q)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto F
	}
	R = aR
	goto D
E:
	if R != 0 {
		goto G
	}
	S = 0
H:
	U = S
	goto c
G:
	S = 6
	goto H
n:
	if t&-3 != 0 {
		i = t
		j = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+380)))
	G = a6 + o - 2
	if G < 0 {
		i = G
		j = f
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+572)))
	if a8&8 != 0 {
		goto I
	}
	V = G
J:
	u = V
	goto o
I:
	V = 0
	goto J
p:
	m.StepsLeft = c - 1
	ba = Fn10368(m, u)
	a = m.M
	c = m.StepsLeft
	W = 1
	bb = m.G1
	if bb == W {
		w = g
		x = u
		y = f
		z = W
		goto b
	}
	v = ba
	goto q
r:
	m.StepsLeft = c - 1
	bd = Fn6067(m, f, h, v)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = g
		x = v
		y = f
		z = 2
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 28484320
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	H = b + 8
	goto u
v:
	m.StepsLeft = c - 1
	bh = Fn5315(m, 3487, H, p)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = H
		x = i
		y = j
		z = 3
		goto b
	}
	goto w
x:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 48
	if bk != 0 {
		goto K
	}
	X = bl
L:
	m.StepsLeft = c
	return X
K:
	X = 0
	goto L
}
func Fn7232(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bG, bH, bI, bJ, bK, g, bL, bM, bN, bO, bP, bQ, d, Z, aF int32
	var aa, E, F, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aG, c, b0 int32
	var aH, b1, b2, ab, b3, aI, b4, aJ, q, G, b5, aK, ac, b6, aL, aM int32
	var H, r, i, b7, I, b8, b9, ca, cb, cc, J, cd, ce, cf, cg, ad int32
	var aN, aO, aP, ch, ci, cj, ck, cl, cm, cn, ae, co, cp, af, cq, K int32
	var L, ag, N, cr, aQ, cs, ct, O, cu, cv, aR, aS, cw, cx, aT, cy int32
	var aU, aV, cz, aW, aX, cA, cB, cC, cD, cE, cF, P, cG, cH, cI, aY int32
	var aZ, cJ, j, cK, a0, cL, Q, k, cM, cN, R, cO, cP, cQ, cR, cS int32
	var s, cT, cU, cV, cW, cX, ah, S, a1, ai, a2, cY, cZ, c0, c1, c2 int32
	var c3, c4, aj, c5, a3, ak, al, am, c6, a4, c7, c8, l, c9, a5, da int32
	var db, a6, an, dc, a7, dd, de, a8, a9, ba, df, dg, dh, di, dj, dk int32
	var t, dl, dm, dn, bb, do, ao, dp, bc, dq, dr, ap, n, bd, ds, be int32
	var dt, bf, bg, T, u, aq, bh, bi, du, ar, dv, dw, dx, dy, dz, as int32
	var dA, dB, dC, v, bj, bk, dD, dE, dF, dG, dH, dI, dJ, bl, dK, bm int32
	var dL, U, V, dM, bn, at, dN, dO, e, dP, au, bo, dQ, bp, bq, dR int32
	var dS, dT, dU, dV, dW, av, dX, dY, dZ, br, d0, aw, d1, bs, ax, d2 int32
	var W, d3, X, d4, d5, d6, d7, d8, w, d9, ea, eb, ec, ed, ay, Y int32
	var bt, az, bu, ee, ef, eg, eh, ei, ej, ek, aA, el, bv, aB, aC, aD int32
	var em, bw, en, eo, o, ep, bx, eq, er, by, aE, es, bz, et, eu, bA int32
	var bB, bC, ev, ew, ex, ey, ez, eA, x, eB, eC, eD, bD, eE, bE, bF int32
	var eF, y, z, A, B, C, D, eG, eH, eI, eJ, eK, eL, p, eM, eN int32
	var eO int32
	f = 0
	bG = m.G1
	if bG == 2 {
		goto l
	}
	d = l0
	Z = f
	aF = f
	aa = f
	E = f
	F = f
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	h = f
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	c = aF
q:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(h == aH) != 0 {
		goto r
	}
	ab = Z
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	H = d
	r = ab
	i = aa
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	j = F
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	Q = H
	k = E
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	ao = Q
C:
	dp = m.G1
	if dp == 0 {
		bF = ao
		goto D
	}
	bc = ao
E:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if n == 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	if bd&31 == 5 {
		bf = n
		goto G
	}
c:
	if bd&8192 != 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n+20)))
	be = ds
I:
	dt = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = dt
G:
	bg = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	T = bf
	u = bg
	aq = ap
	bh = base.B2i32(0 <= bg+1073741824)
J:
	if bh != 0 {
		goto K
	}
	bi = 1
L:
	if bi != 0 {
		goto M
	}
	ax = u
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	W = T
P:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bE = W
R:
	bF = bE
D:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bL
	Z = bQ
	aF = bM
	aa = bN
	E = bO
	F = bP
	goto m
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = D
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = C
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 24
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto o
p:
	bZ = m.G0
	aG = bZ - 32
	m.G0 = aG
	c = aG
	goto q
r:
	m.StepsLeft = b - 1
	b1 = Fn7180(m, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		y = d
		z = Z
		A = aa
		B = E
		C = F
		D = 0
		goto a
	}
	ab = b1
	goto s
t:
	aI = ab + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	q = d + 4
b:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == 0 {
		goto T
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if b5&8220 != 0 {
		goto U
	}
	aL = G
V:
	aM = aL
W:
	H = aM
	r = b4
	i = aI
	goto u
d:
	switch d {
	case 0:
		q = 28518452
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if d&1 != 0 {
		goto Z
	}
	aJ = 28520028
aa:
	q = aJ
	goto b
Y:
	q = 28518448
	goto b
X:
	q = 28518444
	goto b
Z:
	aJ = 28518380
	goto aa
T:
	aM = 0
	goto W
U:
	aK = G
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aK+20)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if b6&8220 != 0 {
		aK = ac
		goto ab
	}
	aL = ac
	goto V
v:
	I = 0
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	ad = H
	aN = I
	aO = I
	aP = I
ad:
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	ae = I
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	K = ad
	L = aN
	ag = aO
	N = aP
ah:
	cr = m.G1
	aQ = 0
	if base.B2i32(cr == aQ)|base.B2i32(ae == aQ) != 0 {
		goto ai
	}
	O = K
aj:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto ak
	}
	aR = base.B2i32(O == 2)
al:
	if aR != 0 {
		goto am
	}
	aS = 1
an:
	if aS != 0 {
		goto ao
	}
	aV = L
ap:
	cz = m.G1
	if cz == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = 1
	cJ = m.G1
	if cJ == aZ {
		y = H
		z = r
		A = i
		B = E
		C = F
		D = aZ
		goto a
	}
	j = aY
	goto w
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = cd
	aN = cf
	aO = cg
	aP = ce
	goto ad
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aX
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aY = 0
	goto e
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ae = cn
	goto af
ag:
	cp = m.G0
	af = cp - 16
	m.G0 = af
	m.StepsLeft = b - 1
	cq = Fn7655(m, ad)
	a = m.M
	b = m.StepsLeft
	K = cq
	L = 2
	ag = af
	N = af + 15
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn10640(m, K, N, 4972)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aW = K
		aX = 0
		goto f
	}
	O = cs
	goto aj
ak:
	aR = N
	goto al
am:
	aS = cu
	goto an
ao:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
		goto ar
	}
	aU = L
as:
	aV = aU
	goto ap
ar:
	m.StepsLeft = b - 1
	cx = Fn9594(m, O)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cy = m.G1
	if cy == aT {
		aW = O
		aX = aT
		goto f
	}
	aU = cx
	goto as
aq:
	m.G0 = ag + 16
	aY = aV
	goto e
x:
	a0 = r + 32
	cL = *(*int32)(unsafe.Add(a, uint32(a0)))
	Q = a0
	k = cL
	goto y
z:
	if k != 0 {
		bc = Q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto A
B:
	R = 0
	cO = m.G1
	if cO == 2 {
		goto at
	}
	ah = 25332185
	S = c
	a1 = R
	ai = R
	a2 = R
au:
	cY = m.G1
	if cY == 2 {
		goto av
	}
	aj = R
aw:
	c5 = m.G1
	if c5 == 0 {
		goto ax
	}
	al = a1
	am = a2
ay:
	c6 = m.G1
	a4 = 0
	if base.B2i32(c6 == a4)|base.B2i32(aj == a4) != 0 {
		goto az
	}
	l = al
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	an = ai
aC:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aj == 1) != 0 {
		goto aD
	}
aE:
	de = m.G1
	if de == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		y = Q
		z = r
		A = i
		B = k
		C = j
		D = 2
		goto a
	}
	ao = bb
	goto C
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 20
	cS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = cT
	S = cX
	a1 = cU
	ai = cV
	a2 = cW
	goto au
h:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ba
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = am
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bb = 0
	goto g
av:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aj = c4
	goto aw
ax:
	a3 = m.G0
	ak = a3 - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = S
	al = a3
	am = ak
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		a8 = al
		a9 = ai
		ba = 0
		goto h
	}
	l = c7
	goto aA
aB:
	a5 = l + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if da&32 != 0 {
		goto aG
	}
	a6 = a5
aH:
	an = a6
	goto aC
aG:
	db = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = db
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn9443(m, l, an, ah, S)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dd = m.G1
	if dd == a7 {
		a8 = l
		a9 = an
		ba = a7
		goto h
	}
	goto aE
aF:
	m.G0 = am + 16
	bb = l
	goto g
F:
	T = bc
	u = r
	aq = i
	bh = i
	goto J
H:
	be = n + 12
	goto I
K:
	bi = dq
	goto L
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 3) != 0 {
		goto aI
	}
	aw = u
aJ:
	d1 = m.G1
	if d1 != 0 {
		goto aK
	}
	bs = aw >> 1
aL:
	ax = bs
	goto N
aI:
	ar = 0
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	v = u
	bj = ar
	bk = ar
aN:
	dD = m.G1
	if dD == 2 {
		goto aO
	}
	bl = ar
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
	U = bj
	V = bk
aR:
	dM = m.G1
	bn = 0
	if base.B2i32(dM == bn)|base.B2i32(bl == bn) != 0 {
		goto aS
	}
	e = U
aT:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		y = T
		z = u
		A = aq
		B = k
		C = j
		D = 3
		goto a
	}
	aw = br
	goto aJ
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	dB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(as)+8))
	v = dA
	bj = dB
	bk = dC
	goto aN
aV:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	br = 0
	goto i
aO:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bl = dJ
	goto aP
aQ:
	bm = v >> 31
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	U = dL
	V = bm ^ v - bm
	goto aR
aS:
	at = 1
	m.StepsLeft = b - 1
	dN = Fn4236(m, U, at, at)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == at {
		goto aV
	}
	e = dN
	goto aT
aU:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au&16384 != 0 {
		goto aW
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = V
	bp = au
	bq = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bq
	if v < 0 {
		goto aY
	}
aZ:
	br = e
	goto i
aW:
	bo = au&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	bp = bo
	bq = V
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp & -8193
	goto aZ
aK:
	bs = aw
	goto aL
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	W = c + 16
	goto P
Q:
	X = 0
	d4 = m.G1
	if d4 == 2 {
		goto a0
	}
	ay = 25332295
	Y = W
	bt = X
	az = X
	bu = X
a1:
	ee = m.G1
	if ee == 2 {
		goto a2
	}
	aA = X
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	aC = bt
	aD = bu
a5:
	em = m.G1
	bw = 0
	if base.B2i32(em == bw)|base.B2i32(aA == bw) != 0 {
		goto a6
	}
	o = aC
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	aE = az
a9:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aA == 1) != 0 {
		goto ba
	}
bb:
	eu = m.G1
	if eu == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		y = W
		z = ax
		A = aq
		B = k
		C = j
		D = 4
		goto a
	}
	bE = bD
	goto R
a0:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ea = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ay = d9
	Y = ed
	bt = ea
	az = eb
	bu = ec
	goto a1
k:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bC
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aD
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	bD = 0
	goto j
a2:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aA = ek
	goto a3
a4:
	bv = m.G0
	aB = bv - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = Y
	aC = bv
	aD = aB
	goto a5
a6:
	m.StepsLeft = b - 1
	en = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bA = aC
		bB = az
		bC = 0
		goto k
	}
	o = en
	goto a7
a8:
	bx = o + 16
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eq&32 != 0 {
		goto bd
	}
	by = bx
be:
	aE = by
	goto a9
bd:
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = er
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9443(m, o, aE, ay, Y)
	a = m.M
	b = m.StepsLeft
	bz = 1
	et = m.G1
	if et == bz {
		bA = o
		bB = aE
		bC = bz
		goto k
	}
	goto bb
bc:
	m.G0 = aD + 16
	bD = o
	goto j
S:
	m.G0 = c + 32
	m.StepsLeft = b
	return bF
}
func Fn7513(m *base.Module, l0 int32) int64 {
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
	az = 0
	X = E
	Y = E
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
	e = az
	d = Y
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
		B = U
		N = J
		goto b
	}
	i = s
	u = I
	l = U
	j = J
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
	B = aE
	N = j
b:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	as = K
	at = L
	aF = B
	au = N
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
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = aL
	W = aO
	az = cS
	X = aM
	Y = aN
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
		aF = e
		au = d
		goto L
	}
	if c&1 == 0 {
		o = base.B2i32(c == 0)
		goto p
	}
	K = c
	L = F
	B = base.I64_extend_i32_s(c >> 1)
	N = d
	goto b
q:
	if o != 0 {
		i = c
		u = o
		l = e
		j = d
		goto c
	}
	if c&2 != 0 {
		i = c
		u = o
		l = e
		j = d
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
		l = e
		j = d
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
	B = aA
	N = d
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, _consts[61]))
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
		C = e
		x = q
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
	bl = Fn9442(m, r, 24, 25253393, G)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto aa
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	ag = Fn12745(m, r, 32)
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
	Fn5099(m, p, 25249165, g)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bB = m.G1
	if bB == aj {
		v = H
		w = p
		C = e
		x = q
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
		C = e
		x = J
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
	cU = Fn4291(m, t, 25249232)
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
	bV = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = bV
	goto ak
ao:
	aB = A
	goto aq
al:
	m.StepsLeft = b - 1
	Fn5099(m, Q, 25249209, 0)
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
	cb = Fn7704(m, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = i
		w = u
		C = l
		x = j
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
		e = l
		d = j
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
	S = 25219080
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
		C = aF
		x = au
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
	Fn5162(m, R, S, 25253605)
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
func Fn7799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = 27771238
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bf == c&255 {
		goto Q
	}
	bg = 27771239
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bh == c&255 {
		s = bg
		t = 10
		goto c
	}
	aj = 9
	ak = 27771240
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 27771238
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn5099(m, w, 25202309, e)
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
	bq = 27771238
	br = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if br == c&255 {
		goto X
	}
	bs = 27771239
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bt == c&255 {
		z = bs
		A = 10
		goto d
	}
	au = 9
	av = 27771240
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 27771238
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bB
	H = e + 16
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25202309, H)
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
	bG = *(*int32)(unsafe.Add(a, _consts[61]))
	W = bG
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, W, 25370259, 0)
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
func Fn7924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, T, U, V, W, X, h, Y, Z, aa, ab, ac, f, e, g, j int32
	var v, ad, ae, af, ag, ah, ai, aj, r, ak, w, x, al, y, z, d int32
	var A, am, k, an, B, s, ao, ap, aq, C, D, ar, as, l, n, at int32
	var E, au, av, b, aw, t, F, G, H, I, J, K, u, ax, L, ay int32
	var az, o, p, aA, aB, N, aC, O, aD, P, Q, R, aE, aF, aG, aH int32
	var aI, aJ, i, aK, aL, aM int32
	var S, aN, aO, aP int64
	q = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	f = l0
	e = l1
	g = l2
	j = l3
	v = q
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	r = q
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	d = v
	A = q
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	l = e
	n = j
k:
	at = m.G1
	E = 0
	if base.B2i32(at == E)|base.B2i32(r == E) != 0 {
		goto l
	}
	b = l
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	o = b
	p = n
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	O = f
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = Y
	e = Z
	g = aa
	j = ab
	v = ac
	goto e
b:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = R
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = aj
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w&32512 == 19968 {
		goto r
	}
	y = e
	z = w
s:
	d = y
	A = base.B2i32(z&32512 != 11008)
	goto i
r:
	x = *(*int32)(unsafe.Add(a, uint32(e+24)))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	y = x
	z = al
	goto s
j:
	if A != 0 {
		o = e
		p = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k != 0 {
		goto t
	}
	B = d
u:
	s = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao&32512 != 11520 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if ap == 0 {
		o = e
		p = j
		goto a
	}
c:
	if k != 0 {
		goto v
	}
	C = d
w:
	D = d + 28
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(f+204)))
	l = as
	n = C
	goto k
t:
	an = *(*int32)(unsafe.Add(a, uint32(k+28)))
	B = an
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(k+28)))
	C = aq
	goto w
l:
	m.StepsLeft = c - 1
	au = Fn7443(m, l, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		P = l
		Q = n
		R = 0
		goto b
	}
	b = au
	goto m
n:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = S
	*(*int64)(unsafe.Add(a, uint32(b+12))) = S
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	t = 12
	F = g + t
	aN = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b+t))) = aN
	G = 4
	H = g + G
	aO = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = aO
	I = f + 208
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J + K
	u = 32
	*(*int32)(unsafe.Add(a, uint32(b+u))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	L = 28
	*(*int32)(unsafe.Add(a, uint32(b+L))) = K
	*(*int32)(unsafe.Add(a, uint32(n+u))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	*(*int32)(unsafe.Add(a, uint32(b+20))) = J
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay&32767 | ax<<15
	az = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(az+L))) = b
	aP = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(d+t))) = aP
	m.StepsLeft = c
	return d
o:
	m.StepsLeft = c - 1
	aB = Fn7917(m, f, o, g, p)
	a = m.M
	c = m.StepsLeft
	N = 1
	aC = m.G1
	if aC == N {
		P = o
		Q = p
		R = N
		goto b
	}
	O = aB
	goto p
q:
	m.StepsLeft = c
	return O
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, j, Y, Z, aa, ab, ac, e, f, g, n int32
	var x, ad, ae, af, ag, ah, ai, aj, q, ak, y, al, r, c, am, z int32
	var an, A, B, C, s, ao, ap, aq, ar, D, as, at, t, au, h, av int32
	var E, F, aw, d, G, o, ax, H, u, ay, az, aA, I, v, aB, J int32
	var aC, w, aD, K, aE, L, N, i, p, aF, aG, O, aH, P, aI, Q int32
	var R, S, aJ, aK, aL, aM, aN, aO, k, aP, aQ, aR int32
	var aS int64
	l = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	e = l0
	f = l1
	g = l2
	n = l3
	x = l
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	q = l
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	r = l
	c = x
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	C = r
	s = l
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(q == D) != 0 {
		goto o
	}
	t = e
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	h = t
a:
	av = m.G1
	if av == 0 {
		goto r
	}
	i = h
	p = g
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	P = i
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = Y
	f = Z
	g = aa
	n = ab
	x = ac
	goto f
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = S
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	m.StepsLeft = b
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = aj
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(g+24)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	r = base.B2i32(al&32512 != 11008)
	c = y
	goto j
k:
	if r != 0 {
		i = e
		p = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if z != 0 {
		goto v
	}
	A = c
w:
	B = *(*int32)(unsafe.Add(a, uint32(A+24)))
	C = base.B2i32(B == 0)
	s = B
	goto l
v:
	an = *(*int32)(unsafe.Add(a, uint32(z+28)))
	A = an
	goto w
m:
	if C != 0 {
		h = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap&32512 != 11520 {
		h = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if aq != 0 {
		h = e
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn8018(m, e, f, g, n)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		Q = e
		R = g
		S = 0
		goto c
	}
	t = as
	goto p
q:
	m.StepsLeft = b
	return t
r:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E&32512 == 19968 {
		goto x
	}
	d = f
	G = E
y:
	if G&32512 != 11008 {
		i = h
		p = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if o != 0 {
		goto z
	}
	H = d
A:
	u = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if u == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if ay&32512 != 11520 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if az == 0 {
		i = h
		p = d
		goto b
	}
d:
	if o != 0 {
		goto B
	}
	I = d
C:
	v = 28
	aB = *(*int32)(unsafe.Add(a, uint32(c+v)))
	J = d + v
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + aC
	w = 32
	*(*int32)(unsafe.Add(a, uint32(I+w))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(d+w)))
	K = *(*int32)(unsafe.Add(a, uint32(c+w)))
	if K != 0 {
		goto D
	}
	L = c
E:
	*(*int32)(unsafe.Add(a, uint32(aD+v))) = L
	N = 12
	aS = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(d+N))) = aS
	m.StepsLeft = b
	return d
x:
	F = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	d = F
	G = aw
	goto y
z:
	ax = *(*int32)(unsafe.Add(a, uint32(o+28)))
	H = ax
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(o+28)))
	I = aA
	goto C
D:
	aE = *(*int32)(unsafe.Add(a, uint32(K+28)))
	L = aE
	goto E
s:
	m.StepsLeft = b - 1
	aG = Fn8018(m, i, f, c, n)
	a = m.M
	b = m.StepsLeft
	O = 1
	aH = m.G1
	if aH == O {
		Q = i
		R = p
		S = O
		goto c
	}
	P = aG
	goto t
u:
	m.StepsLeft = b
	return P
}
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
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
	if aF != 3868 {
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
	if D == 27867632 {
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
	Fn5139(m, g, 27867632)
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
	Fn5140(m, n, 25282722)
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
func Fn8170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, c, n, Z int32
	var aa, h, i, aC, aD, aE, aF, aG, aH, aI, o, aJ, e, d, aK, aL int32
	var aM, x, ab, ac, ad, ae, j, p, y, af, aN, z, aO, q, ag, Q int32
	var R, S, aP, ah, aQ, aR, T, A, aS, U, V, aT, ai, aj, aU, ak int32
	var aV, W, aW, al, am, r, s, t, k, u, v, aX, B, X, C, D int32
	var E, F, aY, aZ, an, a0, G, a1, a2, w, a3, ao, a4, a5, a6, Y int32
	var a7, H, a8, ap, a9, ba, aq, bb, I, J, K, L, N, O, P, bc int32
	var bd, be, bf, bg, bh, l, bi, bj, bk int32
	f = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	c = l0
	n = f
	Z = f
	aa = f
	h = f
	i = f
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	o = f
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	e = Z
	d = aa
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	ae = n
	j = e
	p = i
j:
	y = ae
	af = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN != 0 {
		goto l
	}
	z = base.B2i32(y != 27867632)
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	R = y
	S = z
o:
	aP = m.G1
	ah = 0
	if base.B2i32(aP == ah)|base.B2i32(o == ah) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	T = R
	A = S
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	V = T
u:
	aT = m.G1
	if aT == 0 {
		r = c
		s = V
		t = j
		k = d
		u = A
		v = p
		goto a
	}
	ai = V
	aj = A
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	al = c
	am = d
x:
	r = al
	s = ai
	t = j
	k = am
	u = aj
	v = p
a:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	B = r
	X = s
	C = t
	D = k
	E = u
	F = v
z:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
	G = X
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
	w = B
D:
	a3 = m.G1
	if w != 0 {
		goto E
	}
	ao = 1
F:
	if ao != 0 {
		goto G
	}
	H = w
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aq = H
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aw
	n = aB
	Z = ax
	aa = ay
	h = az
	i = aA
	goto d
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	m.StepsLeft = b
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	o = aI
	goto f
g:
	e = base.B2i32(c == 0)
	d = 10
	goto h
i:
	if e != 0 {
		r = c
		s = n
		t = e
		k = d
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		r = c
		s = n
		t = e
		k = d
		u = h
		v = i
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		r = c
		s = n
		t = e
		k = d
		u = h
		v = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = aM & -2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27867504 {
		B = c
		X = x
		C = e
		D = d
		E = h
		F = i
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if ab != 0 {
		x = ab
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	ae = ad
	j = ad
	p = ac
	goto j
l:
	z = af
	goto m
n:
	if z != 0 {
		T = y
		A = z
		goto s
	}
	q = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = base.B2i32(q == 27867632)
	if q == 27867632 {
		ai = q
		aj = ag
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if Q != 0 {
		q = Q
		goto M
	}
	R = Q
	S = ag
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, j, 27867632)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		I = c
		J = R
		K = j
		L = d
		N = S
		O = p
		P = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if U != 0 {
		y = U
		af = A
		goto k
	}
	V = U
	goto u
w:
	ak = c + 20
	if p&1 == 0 {
		goto N
	}
	W = ak
O:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	al = W
	am = aW
	goto x
N:
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	W = aV
	goto O
y:
	m.StepsLeft = b
	return k
A:
	m.StepsLeft = b - 1
	aZ = Fn8171(m, B)
	a = m.M
	b = m.StepsLeft
	an = 1
	a0 = m.G1
	if a0 == an {
		I = B
		J = X
		K = C
		L = D
		N = E
		O = F
		P = an
		goto b
	}
	G = aZ
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	w = a2
	goto D
E:
	ao = a3
	goto F
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	Y = w
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	H = Y
	goto H
P:
	m.StepsLeft = b - 1
	a5 = Fn10027(m, 25215346, 8)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		I = w
		J = G
		K = C
		L = D
		N = E
		O = F
		P = 2
		goto b
	}
	Y = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[65])) = Y
	goto S
I:
	ap = 0
	m.StepsLeft = b - 1
	a9 = Fn10915(m, G, H, ap, ap)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		I = H
		J = G
		K = C
		L = D
		N = E
		O = F
		P = 3
		goto b
	}
	aq = a9
	goto J
K:
	m.StepsLeft = b
	return aq
}
func Fn8580(m *base.Module, l0 int32, l1 int32) int32 {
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
	if B == 27868304 {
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
	Fn5139(m, A, 27868304)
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
	V = *(*int32)(unsafe.Add(a, _consts[23]))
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
	aE = Fn4028(m, 2, c)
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
	aI = Fn8408(m, i, q, 0)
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
	Fn8403(m, r, C, 0)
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
	Fn5140(m, s, 25264715)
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
func Fn8620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, aZ, g, h, aj int32
	var ak, K, al, a0, a1, a2, a3, a4, a5, a6, o, a7, a8, L, a9, am int32
	var an, q, c, ao, i, N, ba, d, ap, bb, aq, A, bc, ar, r, bd int32
	var be, bf, bg, bh, j, bi, bj, bk, bl, bm, bn, bo, O, s, P, as int32
	var at, B, C, bp, bq, br, bs, bt, bu, bv, D, bw, bx, au, E, F int32
	var by, bz, G, bA, av, aw, bB, bC, t, bD, ax, H, bE, ay, bF, az int32
	var bG, k, bH, aA, bI, aB, Q, R, bJ, bK, bL, S, bM, T, U, V int32
	var W, X, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV, aC, bW, aD, e int32
	var bX, bY, aE, bZ, b0, b1, I, b2, b3, b4, Y, b5, aF, aG, aH, Z int32
	var aa, J, b6, b7, b8, ab, b9, ac, ca, ad, aI, cb, aJ, cc, ae, af int32
	var aK, ag, aL, cd, aM, ce, ah, ai, cf, cg, ch, aN, aO, ci, u, v int32
	var w, x, y, z, cj, ck, cl, cm, cn, co, p, cp, cq, cr int32
	_ = bY
	f = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	g = l0
	h = l1
	aj = f
	ak = f
	K = f
	al = f
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	o = f
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	q = aj
	c = ak
	ao = f
	i = al
	N = f
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	d = K
	ap = N
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	A = q
n:
	bc = m.G1
	ar = 0
	if base.B2i32(bc == ar)|base.B2i32(o == ar) != 0 {
		goto o
	}
	aD = A
p:
	e = aD
q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	I = g
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	Z = I
	aa = h
	J = c
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
	ab = J
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ae = Z
	af = aa
	aK = e
	ag = ab
	aL = d
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	ah = ae
	ai = aK
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(o == 4) != 0 {
		goto F
	}
G:
	ch = m.G1
	if ch != 0 {
		goto H
	}
	aN = 1
I:
	aO = aN
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	g = aU
	h = aV
	aj = aW
	ak = aX
	K = aZ
	al = aY
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = z
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	o = a6
	goto h
i:
	a8 = m.G0
	L = a8 - 16
	m.G0 = L
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	am = a9 + 31
	an = int32(uint32(am) >> 5)
	q = L
	c = an
	ao = am
	i = L
	N = base.B2i32(an == 0)
	goto j
k:
	if N != 0 {
		ae = g
		af = h
		aK = q
		ag = c
		aL = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	d = c << 2
	ap = base.B2i32(8191 < uint32(ao))
	goto l
m:
	if ap != 0 {
		A = i + 12
		goto n
	}
	aq = q - (d+15)&1073741808
	m.G0 = aq
	e = aq
	goto q
o:
	r = 0
	bd = m.G1
	if bd == 2 {
		goto L
	}
	O = A
	s = d
	P = 1
	as = r
	at = r
	B = r
	C = r
M:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	D = r
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	E = as
	F = at
Q:
	by = m.G1
	if by == 0 {
		goto R
	}
	G = O
S:
	bA = m.G1
	av = 0
	if base.B2i32(bA == av)|base.B2i32(D == av) != 0 {
		goto T
	}
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	t = G
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	H = E
Y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(D == 1) != 0 {
		goto Z
	}
	k = H
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	Q = B
	R = C
ac:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(D == 2) != 0 {
		goto ad
	}
	S = t
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		u = g
		v = h
		w = A
		x = c
		y = d
		z = 0
		goto a
	}
	aD = aC
	goto p
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = bi
	s = bo
	P = bj
	as = bk
	at = bl
	B = bm
	C = bn
	goto M
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = X
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = W
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 28
	aC = 0
	goto c
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	D = bv
	goto O
P:
	bx = m.G0
	au = bx - 16
	m.G0 = au
	E = base.B2i32(0 <= s)
	F = au
	goto Q
R:
	if E != 0 {
		t = O
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bz
	goto S
T:
	aw = 0
	m.StepsLeft = b - 1
	Fn5099(m, G, 25357458, aw)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		T = G
		U = E
		V = B
		W = C
		X = aw
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	ax = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ax
	H = ax
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	bF = Fn5661(m, H, ay, 32794, 1610612736, ay, 16)
	a = m.M
	b = m.StepsLeft
	az = 1
	bG = m.G1
	if bG == az {
		T = t
		U = H
		V = B
		W = C
		X = az
		goto b
	}
	k = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5671(m, k)
	a = m.M
	b = m.StepsLeft
	aA = k + 12
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bI)
	aB = k + 4
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	Q = aA
	R = aB
	goto ac
ad:
	m.StepsLeft = b - 1
	bK = Fn5838(m, s)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		T = t
		U = k
		V = Q
		W = R
		X = 2
		goto b
	}
	S = bK
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = s
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(P)
	m.G0 = F + 16
	aC = S
	goto c
r:
	m.StepsLeft = b - 1
	bY = Fn8584(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bZ = m.G1
	if bZ == aE {
		u = g
		v = h
		w = e
		x = c
		y = d
		z = aE
		goto a
	}
	goto s
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	I = b1
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, h, e, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		u = I
		v = h
		w = e
		x = c
		y = d
		z = 2
		goto a
	}
	goto w
x:
	Y = e + c<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	aF = base.B2i32(1 < uint32(b5))
	if aF == 0 {
		goto ag
	}
	aH = c
ah:
	Z = Y
	aa = aF
	J = aH
	goto y
ag:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	aH = c + aG
	goto ah
z:
	m.StepsLeft = b - 1
	b7 = Fn4262(m, e, J, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		u = Z
		v = aa
		w = e
		x = J
		y = d
		z = 3
		goto a
	}
	ab = b7
	goto A
B:
	if d != 0 {
		goto ai
	}
aj:
	ac = i + 12
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ca == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI
	if ad == aI {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aJ = ad + 4
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, cc, cb)
	a = m.M
	b = m.StepsLeft
d:
	aO = ab
	goto J
ai:
	base.MemoryFill(m, e, int32(0), d)
	goto aj
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	aM = 8
	ce = *(*int32)(unsafe.Add(a, uint32(ae+aM)))
	ah = ce
	ai = i + aM
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, af, ai, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		u = ah
		v = af
		w = ai
		x = ag
		y = aL
		z = 4
		goto a
	}
	goto G
H:
	aN = ag
	goto I
K:
	m.G0 = i + 16
	m.StepsLeft = b
	return aO
}
func Fn8691(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, av, aw, ax, ay, az, n, aA, aB, aC, aD, e, b, ac, ad, aE int32
	var aF, aG, aH, aI, aJ, aK, h, aL, aM, E, F, i, aN, aO, ae, o int32
	var aP, af, aQ, j, aR, f, aS, aT, ag, aU, aV, G, H, aW, ah, aX int32
	var aY, I, aZ, ai, a0, a1, aj, ak, a2, a3, J, K, a4, L, a5, a6 int32
	var a7, a8, a9, p, ba, bb, bc, bd, k, q, N, O, be, bf, bg, bh int32
	var bi, bj, bk, r, bl, al, bm, bn, g, bo, s, bp, am, an, P, bq int32
	var br, ao, bs, Q, bt, R, bu, bv, bw, S, T, U, V, bx, by, bz int32
	var bA, bB, bC, t, bD, bE, bF, W, ap, bG, X, bH, d, bI, u, bJ int32
	var bK, bL, bM, bN, bO, v, bP, bQ, bR, bS, w, Y, Z, aa, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, aq, ar, b1, b2, as, b3, b4, b5, b6, b7 int32
	var b8, b9, x, ca, cb, cc, at, cd, ab, ce, cf, y, cg, ch, ci, au int32
	var l, cj, z, A, B, ck, cl, cm, cn, co, cp, C, cq, cr, cs int32
	D = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	e = l0
	b = l1
	ac = D
	ad = D
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	h = D
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	F = ac
	i = ad
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	o = F
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	j = o
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	H = j
s:
	aW = m.G1
	ah = 0
	if base.B2i32(aW == ah)|base.B2i32(h == ah) != 0 {
		goto t
	}
	I = H
u:
	aZ = m.G1
	if aZ == 0 {
		l = I
		goto b
	}
	ai = I
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	K = ai
x:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	X = K
z:
	bH = m.G1
	if bH == 0 {
		l = X
		goto b
	}
	d = X
a:
	bI = m.G1
	if bI != 0 {
		goto A
	}
	u = i + 12
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	ab = u
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	y = d
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	au = y
H:
	l = au
b:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aA
	b = aD
	ac = aB
	ad = aC
	goto i
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = B
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = c
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = aK
	goto k
l:
	aM = m.G0
	E = aM - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b
	F = base.B2i32(e&b&1 == 0)
	i = E
	goto m
n:
	if F != 0 {
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aO&1 != 0 {
		goto f
	}
	if b < e {
		l = 1
		goto b
	}
	if e < b {
		goto J
	}
	ae = 0
K:
	l = ae
	goto b
f:
	o = base.B2i32(e == 0)
	goto o
J:
	ae = -1
	goto K
p:
	if o != 0 {
		d = o
		goto a
	}
	af = e & 3
	if af != 0 {
		d = af
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	j = aQ&31 - 4
	goto q
r:
	switch j {
	case 0:
		ai = j
		goto v
	case 1:
	default:
		d = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aS = *(*int32)(unsafe.Add(a, _consts[32]))
	if f != aS {
		d = f
		goto a
	}
	if b == 0 {
		d = f
		goto a
	}
	if b&3 != 0 {
		d = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT&31 != 5 {
		d = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aU = base.B2i32(ag != f)
	if ag != f {
		d = aU
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	G = aV & 4
	if G != 0 {
		d = G
		goto a
	}
	H = G
	goto s
t:
	m.StepsLeft = c - 1
	aX = Fn9698(m, e, b)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		z = b
		A = H
		B = 0
		goto c
	}
	I = aX
	goto u
w:
	a1 = base.B2i32(b == 0)
	if b == 0 {
		d = a1
		goto a
	}
	aj = b & 3
	if aj != 0 {
		d = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = base.B2i32(ak&31 != 4)
	if ak&31 != 4 {
		d = a2
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	J = a3 & 2
	if J != 0 {
		d = J
		goto a
	}
	K = J
	goto x
y:
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	k = e
	q = b
	N = L
	O = L
M:
	be = m.G1
	if be == 2 {
		goto N
	}
	r = L
O:
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(r == al) != 0 {
		goto P
	}
	g = N
Q:
	bo = m.G1
	if bo != 0 {
		goto R
	}
	s = base.B2i32(g == 2)
S:
	bp = m.G1
	if bp == 0 {
		goto T
	}
	P = k
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 1) != 0 {
		goto V
	}
	Q = P
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	R = Q
Y:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 2) != 0 {
		goto Z
	}
aa:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	bG = m.G1
	if bG == ap {
		z = b
		A = K
		B = ap
		goto c
	}
	X = W
	goto z
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = ba
	q = bd
	N = bb
	O = bc
	goto M
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = V
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = U
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	W = 0
	goto d
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	r = bk
	goto O
P:
	m.StepsLeft = c - 1
	bm = Fn7483(m, k, q)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		S = k
		T = N
		U = O
		V = 0
		goto e
	}
	g = bm
	goto Q
R:
	s = O
	goto S
T:
	if s != 0 {
		R = k
		goto Y
	}
	am = 0
	an = base.B2i32(g&1 == am)
	if an != am {
		P = an
		goto U
	}
	W = g >> 1
	goto d
V:
	m.StepsLeft = c - 1
	br = Fn7484(m, g)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bs = m.G1
	if bs == ao {
		S = P
		T = g
		U = s
		V = ao
		goto e
	}
	Q = br
	goto W
X:
	W = Q
	goto d
Z:
	m.StepsLeft = c - 1
	Fn4518(m, R, q, 25240472)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		S = R
		T = g
		U = s
		V = 2
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = b
	goto B
C:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	w = e
	Y = 135
	Z = 1
	aa = u
ad:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ae
	}
	aq = 0
af:
	if base.B2i32(bT == 0)|base.B2i32(aq == 0) != 0 {
		goto ag
	}
	as = w
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		z = u
		A = d
		B = 2
		goto c
	}
	ab = at
	goto D
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bP
	Y = bQ
	Z = bR
	aa = bS
	goto ad
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	at = 0
	goto g
ae:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto af
ag:
	ar = 1
	m.StepsLeft = c - 1
	b1 = Fn10948(m, w, Y, Z, aa, ar)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == ar {
		goto aj
	}
	as = b1
	goto ah
ai:
	at = as
	goto g
E:
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = cf
	goto F
G:
	m.StepsLeft = c - 1
	ch = Fn4251(m, ab, e, y)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		z = ab
		A = y
		B = 3
		goto c
	}
	au = ch
	goto H
I:
	m.G0 = i + 16
	m.StepsLeft = c
	return l
}
func Fn8740(m *base.Module, l0 int32, l1 int32) {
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
	bg = Fn8696(m, D, E)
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
	bE = Fn7495(m, l, v, 3697)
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
	bL = Fn4322(m, d, v)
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
	bP = Fn7528(m, n, v)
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
	b5 = Fn10915(m, o, 3697, aF, L)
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
	ct = Fn7495(m, p, x, 3697)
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
	cA = Fn4322(m, f, x)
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
	cE = Fn7528(m, q, x)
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
	cU = Fn10915(m, r, 3697, aQ, i)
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
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, c, r, s int32
	var t, u, G, ai, aj, ak, al, am, an, ao, H, ap, aq, I, k, ar int32
	var J, K, e, v, w, as, L, at, au, l, av, aw, N, ax, ay, O int32
	var az, x, y, P, f, n, o, Q, aA, z, aB, A, aC, aD, B, C int32
	var R, S, aE, aF, h, aG, aH, aI, aJ, i, aK, D, aL, T, E, F int32
	var U, aM, j, aN, aO, p, aP, aQ, aR, aS, aT, aU, aV, g, aW, aX int32
	var aY int32
	var V, W int64
	q = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	c = l0
	r = l1
	s = l2
	t = l4
	u = q
	G = q
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	H = q
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	e = r
	v = s
	w = G
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(H == L) != 0 {
		goto k
	}
	l = u
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = ac
	r = ad
	s = ae
	t = af
	u = ah
	G = ag
	goto f
n:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	I = c + 28
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	J = 1
	if k != 0 {
		goto o
	}
	K = J
p:
	e = k
	v = K
	w = I
	goto j
o:
	K = k << (uint(J) % 32)
	goto p
k:
	m.StepsLeft = b - 1
	at = Fn5762(m, v, 4)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto n
	}
	l = at
	goto l
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aw & 8192
	if N != 0 {
		goto q
	}
	O = c + 36
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	x = O
	y = O + az<<2
r:
	if e <= 0 {
		goto c
	}
	P = 0
	if e != 1 {
		goto s
	}
	C = P
t:
	R = l + C<<3
	S = C << 2
	aE = *(*int32)(unsafe.Add(a, uint32(x+S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(S+y)))
	*(*int32)(unsafe.Add(a, uint32(R+4))) = aF
c:
	if t == 0 {
		goto d
	}
	if N != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if i == 0 {
		goto d
	}
	aK = m.G0
	D = aK - 16
	m.G0 = D
	if i == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	if aL != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn12770(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = D + 16
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
d:
	m.StepsLeft = b
	return l
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+48)))
	x = ax
	y = ay
	goto r
s:
	f = l
	n = x
	o = y
	Q = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	z = 4
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f+z))) = aB
	A = 8
	aC = *(*int32)(unsafe.Add(a, uint32(n+z)))
	*(*int32)(unsafe.Add(a, uint32(f+A))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o+z)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aD
	B = Q + 2
	if e&2147483646 != B {
		f = f + 16
		n = n + A
		o = o + A
		Q = B
		goto x
	}
	if e&1 == 0 {
		goto c
	}
	C = B
	goto t
u:
	h = c + 36
	if h != 0 {
		goto y
	}
z:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c+44))) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ & -8193
	goto v
y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aG {
		goto A
	}
B:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	Fn12770(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn12770(m, aI)
	a = m.M
	b = m.StepsLeft
	goto B
w:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T == 0 {
		goto C
	}
	j = T
D:
	if j == 0 {
		p = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	if aN != 0 {
		p = j
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+328)))
	m.StepsLeft = b - 1
	Fn5763(m, aO, i)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	aP = Fn5645(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, aP, i)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	m.StepsLeft = b - 1
	E = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	F = 0
	if E == F {
		p = F
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+28)))
	if U == 0 {
		p = F
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U+12)))
	j = aM
	goto D
}
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Q = Fn12746(m, c, P)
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
	Fn9152(m, 25241819, v, c, T)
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
	Fn9152(m, 25241819, x, c, y)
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
	W = Fn12746(m, I, V)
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
	Fn9152(m, 25241871, A, e, 0)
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
	Fn9152(m, 25241871, D, e, E)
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
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	K = aS
	aa = J
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25205276, j)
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
func Fn9298(m *base.Module, l0 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aV
	L = aZ
	af = aY
	ag = aW
	d = aX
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
	m.StepsLeft = b - 1
	ai = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	ba = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	m.StepsLeft = b - 1
	bb = Fn10862(m, ba)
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
	m.StepsLeft = b - 1
	aj = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	ak = Fn10886(m, be)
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
	bh = Fn10035(m, z)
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
	T = 4435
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
	bC = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto V
W:
	m.StepsLeft = b - 1
	bE = Fn4933(m, C, Q, R, S, T, U)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	D = b8
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn5665(m, D, 8, 40)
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
		p = 28518452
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
	aD = 28520028
ar:
	p = aD
	goto b
ap:
	p = 28518448
	goto b
ao:
	p = 28518444
	goto b
aq:
	aD = 28518380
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
	if G == 27874188 {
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
	Fn5139(m, F, 27874188)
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
	if cy == 27874252 {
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
	Fn9270(m, c, 4436, H)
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
	Fn5140(m, r, 25185429)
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
func Fn9347(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	y = ak
	p = G
	g = aj
	goto h
i:
	m.StepsLeft = b - 1
	am = Fn7675(m, e, y)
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
	ar = Fn5689(m, e)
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
	aw = Fn6051(m, c, d)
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
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	z = az
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, z, 25185973, 0)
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
	aE = Fn6067(m, c, d, 6)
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
	Fn9270(m, r, 4440, x)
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
	aK = Fn6067(m, c, d, 0)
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
	aO = Fn9297(m, C, B)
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
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, f, x, g, k, I, J, U, V, aE, aF, aG, aH, aI, aJ, aK int32
	var j, aL, aM, W, X, Y, u, l, aN, Z, y, h, aO, z, aP, aa int32
	var A, B, aQ, ab, ac, aR, aS, K, aT, i, n, o, aU, ad, aV, aW int32
	var ae, aX, aY, aZ, a0, a1, af, a2, a3, C, ag, a4, L, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, ah, bd, be, N, bf, ai, bg, bh, O, bi, bj int32
	var bk, bl, bm, bn, aj, bo, bp, bq, ak, br, D, bs, bt, bu, al, E int32
	var P, Q, R, bv, S, v, F, G, bw, bx, H, by, bz, bA, am, an int32
	var ao, ap, bB, bC, T, bD, bE, bF, p, q, r, s, t, bG, bH, bI int32
	var bJ, bK, bL, e, bM, bN, bO int32
	w = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	c = l0
	f = l1
	x = l2
	g = l3
	k = l4
	I = l5
	J = l6
	U = w
	V = w
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	j = w
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	Y = w
	u = U
	l = V
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	y = f
	h = l
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	A = y
	B = k
o:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(j == ab) != 0 {
		goto p
	}
	K = c
q:
	aT = m.G1
	if aT == 0 {
		E = K
		P = A
		Q = B
		R = h
		goto b
	}
	i = K
	n = A
	o = B
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	D = h
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
	al = i
x:
	E = al
	P = n
	Q = o
	R = D
b:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	S = E
	v = P
	F = Q
	G = R
c:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	H = S
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 4) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	am = H
	an = v
	ao = F
	ap = G
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	T = am
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 5) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = av
	f = aw
	x = ax
	g = ay
	k = az
	I = aA
	J = aB
	U = aD
	V = aC
	goto g
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 36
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
	j = aK
	goto i
j:
	aM = m.G0
	W = aM - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = base.B2i32(f < 0-X)
	u = W
	l = X
	goto k
l:
	if Y != 0 {
		S = c
		v = f
		F = k
		G = l
		goto c
	}
	if l < f {
		S = c
		v = f
		F = k
		G = l
		goto c
	}
	Z = f >> 31 & l
	y = Z + f
	h = Z
	goto m
n:
	if k != 0 {
		i = c
		n = y
		o = k
		goto r
	}
	z = c + 12
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	aP = base.B2i32(g == 0)
	if g == 0 {
		E = c
		P = aP
		Q = z
		R = h
		goto b
	}
	aa = base.B2i32(g < 0)
	if g < 0 {
		am = c
		an = aa
		ao = z
		ap = h
		goto E
	}
	A = aa
	B = z
	goto o
p:
	ac = 0
	m.StepsLeft = b - 1
	aR = Fn9597(m, c, x, g, ac)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		p = c
		q = A
		r = B
		s = h
		t = ac
		goto a
	}
	K = aR
	goto q
s:
	m.StepsLeft = b - 1
	Fn9598(m, i)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		p = i
		q = n
		r = o
		s = h
		t = ad
		goto a
	}
	goto t
u:
	ae = 0
	aX = m.G1
	if aX == 2 {
		goto K
	}
	C = i
	ag = ae
L:
	a4 = m.G1
	if a4 != 0 {
		goto M
	}
	L = 0
N:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	ah = ae
P:
	if base.B2i32(a5 == 0)|base.B2i32(ah == 0) != 0 {
		goto Q
	}
	N = C
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G1
	if br == 1 {
		p = i
		q = n
		r = o
		s = h
		t = 2
		goto a
	}
	D = ak
	goto v
T:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	ak = 0
	goto d
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	C = a2
	ag = a3
	goto L
M:
	L = ag
	goto N
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto P
Q:
	m.StepsLeft = b - 1
	bd = Fn4623(m, C)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto T
	}
	N = bd
	goto R
S:
	if N < 0 {
		O = L
		goto e
	}
	ai = N & 16777215
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	if bg <= ai {
		O = 0
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[38])))
	O = bh
e:
	ak = O
	goto d
w:
	m.StepsLeft = b - 1
	bt = Fn9593(m, i, n, x, g, o, D, I, J)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = i
		q = n
		r = o
		s = D
		t = 3
		goto a
	}
	al = bt
	goto x
y:
	m.G0 = u + 16
	m.StepsLeft = b
	return E
z:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	bx = *(*int32)(unsafe.Add(a, _consts[58]))
	H = bx
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, H, 25250352, u)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		p = H
		q = v
		r = F
		s = G
		t = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	T = bC
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25357534, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		p = T
		q = an
		r = ao
		s = ap
		t = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bg, bh, bi, bj, bk, w, bl, bm, bn, bo, d, s, l, aw, bp int32
	var bq, br, bs, bt, bu, bv, f, bw, bx, ax, n, ay, by, bz, az, U int32
	var bA, bB, bC, bD, bE, V, bF, bG, bH, t, aA, aB, bI, bJ, bK, bL int32
	var bM, bN, bO, aC, bP, aD, bQ, x, y, bR, aE, W, bS, bT, g, bU int32
	var X, aF, bV, aG, aH, bW, bX, bY, bZ, b0, b1, Y, b2, b3, b4, aI int32
	var b5, aJ, aK, z, b6, b7, b8, aL, b9, o, ca, cb, A, cc, aM, u int32
	var B, cd, aN, Z, ce, aO, aP, C, cf, cg, ch, aQ, c, aa, ci, p int32
	var cj, ck, cl, cm, cn, q, co, cp, cq, cr, cs, ct, e, aR, aS, D int32
	var ab, E, cu, cv, cw, cx, cy, cz, cA, ac, cB, ad, cC, aT, aU, F int32
	var ae, cD, af, ag, ah, aV, cE, v, G, H, I, J, cF, aW, cG, cH int32
	var ai, cI, aj, ak, al, am, an, cJ, cK, aX, cL, aY, K, cM, aZ, a0 int32
	var a1, a2, a3, a4, cN, cO, cP, cQ, cR, cS, r, cT, cU, cV, a5, cW int32
	var L, cX, cY, cZ, c0, c1, c2, ao, c3, c4, c5, N, ap, O, c6, c7 int32
	var c8, c9, da, db, dc, aq, dd, a6, de, df, dg, a7, dh, di, a8, dj int32
	var dk, dl, dm, dn, do, ar, dp, dq, dr, a9, ds, ba, dt, bb, as, bc int32
	var bd, be, at, au, P, du, dv, Q, dw, dx, dy, R, dz, dA, dB, bf int32
	var av, dC, h, i, j, k, dD, dE, dF, dG, dH, dI, S, dJ, dK, dL int32
	_ = dg
	T = 0
	bg = m.G1
	if bg == 2 {
		goto l
	}
	d = l0
	s = l1
	l = l2
	aw = T
m:
	bp = m.G1
	if bp == 2 {
		goto n
	}
	f = T
o:
	bw = m.G1
	if bw != 0 {
		goto p
	}
	bx = m.G0
	ax = bx - 16
	m.G0 = ax
	n = ax
	ay = base.B2i32(l+1073741824 < 0)
q:
	by = m.G1
	if ay|by != 0 {
		goto r
	}
	aK = 1
	z = l<<(uint(aK)%32) | aK
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	o = z
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	A = s
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	C = A
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aQ = d
C:
	c = aQ
	aa = C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	L = aa
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	ba = L
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	au = ba
	P = o
J:
	du = m.G1
	if du == 0 {
		goto K
	}
	Q = au
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	R = c
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	bf = R
P:
	av = bf
d:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d = bl
	s = bm
	l = bn
	aw = bo
	goto m
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = k
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	m.StepsLeft = b
	return 0
n:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	f = bv
	goto o
p:
	n = aw
	ay = T
	goto q
r:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(f == az) != 0 {
		goto R
	}
	aJ = l
S:
	z = aJ
	goto s
R:
	U = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	t = l
	aA = U
	aB = U
U:
	bI = m.G1
	if bI == 2 {
		goto V
	}
	aC = U
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	x = aA
	y = aB
Y:
	bR = m.G1
	aE = 0
	if base.B2i32(bR == aE)|base.B2i32(aC == aE) != 0 {
		goto Z
	}
	g = x
aa:
	bU = m.G1
	if bU == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		h = d
		i = s
		j = l
		k = 0
		goto a
	}
	aJ = aI
	goto S
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	t = bF
	aA = bG
	aB = bH
	goto U
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	aI = 0
	goto e
V:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto W
X:
	aD = t >> 31
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bQ
	y = aD ^ t - aD
	goto Y
Z:
	W = 1
	m.StepsLeft = b - 1
	bS = Fn4236(m, x, W, W)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == W {
		goto ac
	}
	g = bS
	goto aa
ab:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&16384 != 0 {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = y
	aG = X
	aH = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aH
	if t < 0 {
		goto af
	}
ag:
	aI = g
	goto e
ad:
	aF = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	aG = aF
	aH = y
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = aG & -8193
	goto ag
t:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	goto u
v:
	m.StepsLeft = b - 1
	b8 = Fn4028(m, 2, n)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		h = d
		i = s
		j = z
		k = aL
		goto a
	}
	o = b8
	goto w
x:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = base.B2i32(cb&8 == 0)
	goto y
z:
	if A != 0 {
		c = d
		aa = A
		goto D
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	u = d + 4
b:
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B == 0 {
		goto ah
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if cd&8220 != 0 {
		goto ai
	}
	aO = B
aj:
	aP = aO
ak:
	C = aP
	goto A
f:
	switch d {
	case 0:
		u = 28518452
		goto b
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	aM = 28520028
ao:
	u = aM
	goto b
am:
	u = 28518448
	goto b
al:
	u = 28518444
	goto b
an:
	aM = 28518380
	goto ao
ah:
	aP = 0
	goto ak
ai:
	aN = B
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if ce&8220 != 0 {
		aN = Z
		goto ap
	}
	aO = Z
	goto aj
B:
	m.StepsLeft = b - 1
	cg = Fn9591(m, C, d)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = d
		i = C
		j = o
		k = 2
		goto a
	}
	aQ = cg
	goto C
E:
	p = 0
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	e = o
	aR = p
	aS = p
	D = p
	ab = p
	E = p
ar:
	cu = m.G1
	if cu == 2 {
		goto as
	}
	ac = p
at:
	cB = m.G1
	if cB != 0 {
		goto au
	}
	ad = base.B2i32(e == 0)
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	F = ad
	ae = aS
ax:
	cD = m.G1
	if cD == 0 {
		goto ay
	}
	v = F
	G = ae
	H = D
	I = ab
	J = E
az:
	cF = m.G1
	aW = 0
	if base.B2i32(cF == aW)|base.B2i32(ac == aW) != 0 {
		goto aA
	}
	ai = G
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
aD:
	aj = v
	ak = ai
	al = H
	am = I
	an = J
g:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ac == 1) != 0 {
		goto aE
	}
	aY = e
aF:
	K = aY
c:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		h = c
		i = aa
		j = o
		k = 3
		goto a
	}
	L = a5
	goto F
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = co
	aR = ct
	aS = cs
	D = cp
	ab = cq
	E = cr
	goto ar
i:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = a4
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a3
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	a5 = 0
	goto h
as:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ac = cA
	goto at
au:
	ad = aR
	goto av
aw:
	if ad != 0 {
		K = e
		goto c
	}
	if e&3 != 0 {
		K = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = aT & 2048
	if aU != 0 {
		K = e
		goto c
	}
	F = aT & 16789504
	ae = aU
	goto ax
ay:
	if F != 0 {
		aj = F
		ak = ae
		al = D
		am = ab
		an = E
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ag = e + 16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah <= af {
		aj = af
		ak = ah
		al = D
		am = ag
		an = E
		goto g
	}
	aV = e + 20
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	v = af
	G = ah
	H = cE
	I = ag
	J = aV
	goto az
aA:
	m.StepsLeft = b - 1
	cG = Fn5861(m, H, v, 4, G)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aZ = v
		a0 = G
		a1 = H
		a2 = I
		a3 = J
		a4 = 0
		goto i
	}
	ai = cG
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	goto aD
aE:
	m.StepsLeft = b - 1
	cK = Fn7679(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cL = m.G1
	if cL == aX {
		aZ = aj
		a0 = ak
		a1 = al
		a2 = am
		a3 = an
		a4 = aX
		goto i
	}
	aY = cK
	goto aF
aG:
	a5 = K
	goto h
G:
	cY = m.G1
	if cY == 2 {
		goto aH
	}
	N = c
	ap = 174
	O = L
aI:
	c6 = m.G1
	if c6 == 2 {
		goto aJ
	}
	aq = 0
aK:
	dd = m.G1
	a6 = 0
	if base.B2i32(dd == a6)|base.B2i32(aq == a6) != 0 {
		goto aL
	}
aM:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aq == 1) != 0 {
		goto aN
	}
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		h = c
		i = L
		j = o
		k = 4
		goto a
	}
	ba = a9
	goto H
aH:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	N = c3
	ap = c4
	O = c5
	goto aI
k:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = a8
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = N
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	a9 = 0
	goto j
aJ:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aq = dc
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn10739(m, N)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		a8 = 0
		goto k
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dg = Fn10743(m, N, ap, O)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dh = m.G1
	if dh == a7 {
		a8 = a7
		goto k
	}
	goto aO
aP:
	a9 = O
	goto j
I:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bb | 16384
	if as&16415 == 16389 {
		goto aQ
	}
	bc = as
aR:
	bd = 0
	be = base.B2i32(c&3 == bd) & base.B2i32(c != bd)
	if be != 0 {
		goto aS
	}
	at = as
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	au = base.B2i32(be != 1)
	P = at
	goto J
aQ:
	bc = bb & -16411
	goto aR
aS:
	at = bc
	goto aT
K:
	if au != 0 {
		av = c
		goto d
	}
	if P&2048 != 0 {
		av = c
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Q = dv
	goto L
M:
	m.StepsLeft = b - 1
	dx = Fn9557(m, c, Q)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		h = c
		i = Q
		j = P
		k = 5
		goto a
	}
	R = dx
	goto N
O:
	m.StepsLeft = b - 1
	dA = Fn7679(m, R)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		h = R
		i = Q
		j = P
		k = 6
		goto a
	}
	bf = dA
	goto P
Q:
	m.G0 = n + 16
	m.StepsLeft = b
	return av
}
func Fn9635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bO, bP, bQ, bR, bS, h, bT, bU, bV, bW, bX, bY, f, i, z int32
	var aF, aG, aH, bZ, b0, b1, b2, b3, b4, b5, r, b6, b7, aI, af, ag int32
	var aJ, aK, A, j, s, B, b8, b9, aL, ca, cb, ah, cc, aM, cd, aN int32
	var aO, aP, t, ce, aQ, aR, ai, C, u, cf, aS, D, cg, aj, ch, ci int32
	var cj, ck, cl, k, cm, cn, co, cp, cq, cr, ak, E, F, G, aT, aU int32
	var cs, ct, cu, cv, cw, cx, cy, al, cz, cA, am, aV, cB, cC, cD, H int32
	var I, an, cE, aW, aX, cF, cG, d, cH, cI, aY, J, K, ao, cJ, aZ int32
	var a0, a1, cK, a2, a3, a4, a5, cL, a6, cM, cN, a7, a8, a9, ba, cO int32
	var cP, cQ, cR, cS, cT, l, cU, cV, cW, bb, bc, cX, v, cY, bd, be int32
	var ap, cZ, bf, L, c0, aq, c1, c2, c3, c4, c5, n, c6, c7, c8, c9 int32
	var da, db, ar, N, O, P, bg, bh, dc, dd, de, df, dg, dh, di, as int32
	var dj, dk, at, bi, dl, dm, dn, Q, R, au, do, bj, bk, dp, dq, e int32
	var dr, ds, bl, S, T, av, dt, bm, bn, bo, du, bp, bq, br, bs, dv int32
	var bt, dw, dx, bu, bv, bw, bx, dy, dz, dA, dB, dC, dD, o, dE, dF int32
	var dG, by, dH, p, dI, aw, dJ, w, x, dK, dL, dM, dN, dO, U, dP int32
	var dQ, dR, dS, g, bz, bA, V, dT, dU, dV, dW, dX, dY, dZ, W, d0 int32
	var d1, bB, d2, ax, c, bC, d3, bD, ay, X, d4, az, d5, bE, d6, d7 int32
	var Y, d8, d9, bF, ea, aA, eb, bG, bH, ec, ed, ee, aB, aC, aD, ef int32
	var eg, eh, ei, ej, ek, Z, el, em, en, bI, eo, aE, ep, eq, bJ, er int32
	var aa, ab, ac, ad, ae, es, et, eu, ev, ew, ex, q, ey, ez, eA int32
	var bK, bL, bM, bN int64
	y = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	f = l0
	i = l1
	z = l2
	aF = y
	aG = y
	aH = y
l:
	bZ = m.G1
	if bZ == 2 {
		goto m
	}
	r = y
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	A = z
	j = aF
	s = aG
	B = aH
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
r:
	b9 = m.G1
	aL = 0
	if base.B2i32(b9 == aL)|base.B2i32(r == aL) != 0 {
		goto s
	}
	ah = i
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	aN = ah
	aO = B
v:
	aP = aN
	t = aO
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	C = aP
	u = A
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	D = C
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	v = u
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	be = D
	ap = v
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	L = be
G:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
	p = ap
I:
	dI = m.G1
	if dI == 0 {
		goto J
	}
	aw = f
K:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
	aE = j
M:
	ep = m.G1
	if ep == 0 {
		goto N
	}
O:
	bJ = p
P:
	er = m.G1
	if er == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bT
	i = bY
	z = bU
	aF = bV
	aG = bW
	aH = bX
	goto l
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ae
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ad
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
m:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	r = b5
	goto n
o:
	b7 = m.G0
	aI = b7 - 16
	m.G0 = aI
	af = 1
	ag = 0
	aJ = z >> (uint(af) % 32)
	if ag < aJ {
		goto R
	}
	aK = ag
S:
	A = i - 2
	j = (ag - z&af) & aK
	s = aI
	B = af
	goto p
R:
	aK = aJ
	goto S
q:
	switch A {
	case 0, 8:
		aP = i
		t = B
		goto w
	default:
	}
	goto r
s:
	m.StepsLeft = b - 1
	ca = Fn4627(m, i)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aa = f
		ab = i
		ac = A
		ad = B
		ae = 0
		goto a
	}
	ah = ca
	goto t
u:
	aM = ah + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = cd
	goto v
x:
	aQ = j + t + 16
	aR = 24
	if uint32(aR) < uint32(aQ) {
		goto T
	}
	ai = aR
U:
	C = base.B2i32(base.B2i32(uint32(ai) < 513) == 0)
	u = ai
	goto y
T:
	ai = aQ
	goto U
z:
	if C != 0 {
		be = C
		ap = u
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aS
	D = aS
	goto A
B:
	aj = 0
	ch = m.G1
	if ch == 2 {
		goto V
	}
	ak = D
	E = f
	F = 5
	G = u
	aT = aj
	aU = aj
W:
	cs = m.G1
	if cs == 2 {
		goto X
	}
	al = aj
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	H = ak
	I = aT
	an = aU
aa:
	cE = m.G1
	aW = 0
	if base.B2i32(cE == aW)|base.B2i32(al == aW) != 0 {
		goto ab
	}
	d = H
ac:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto ad
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if d&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&31 != 26 {
		goto b
	}
	if J&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -131078
	a0 = J
	a1 = aY
ae:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	a2 = a0
	a3 = a1
	a4 = base.B2i32(cK&64 == 0)
af:
	if a4 != 0 {
		goto ag
	}
	a5 = 1
ah:
	if a5 != 0 {
		goto ai
	}
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = 1
	cX = m.G1
	if cX == bc {
		aa = f
		ab = D
		ac = u
		ad = t
		ae = bc
		goto a
	}
	v = bb
	goto C
V:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = cm
	E = cr
	F = cn
	G = co
	aT = cp
	aU = cq
	goto W
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ba
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	bb = 0
	goto e
X:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	al = cy
	goto Y
Z:
	cA = m.G0
	am = cA - 16
	m.G0 = am
	aV = 12
	cB = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+aV)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+328)))
	H = cD
	I = am
	an = am + aV
	goto aa
ab:
	aX = 1
	m.StepsLeft = b - 1
	cF = Fn5662(m, H, E, F, aX, G, an)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aX {
		a7 = H
		a8 = F
		a9 = G
		ba = 0
		goto f
	}
	d = cF
	goto ac
ad:
	a2 = F
	a3 = G
	a4 = E
	goto af
b:
	K = int32(uint32(aY-12) >> 2)
	ao = 127
	cJ = base.B2i32(uint32(K) < uint32(ao))
	if uint32(K) < uint32(ao) {
		goto al
	}
	aZ = ao
am:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aZ<<19 | 1610612736
	a0 = cJ
	a1 = K
	goto ae
al:
	aZ = K
	goto am
ag:
	a5 = cH
	goto ah
ai:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(al == 1) != 0 {
		goto an
	}
ao:
	goto aj
an:
	m.StepsLeft = b - 1
	Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cM = m.G1
	if cM == a6 {
		a7 = d
		a8 = a2
		a9 = a3
		ba = a6
		goto f
	}
	goto ao
ak:
	m.G0 = I + 16
	bb = d
	goto e
D:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bd
	bJ = v
	goto P
F:
	bf = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bf
	L = bf
	goto G
H:
	aq = 0
	c1 = m.G1
	if c1 == 2 {
		goto ap
	}
	ar = L
	N = f
	O = 8197
	P = 24
	bg = aq
	bh = aq
aq:
	dc = m.G1
	if dc == 2 {
		goto ar
	}
	as = aq
as:
	dj = m.G1
	if dj == 0 {
		goto at
	}
	Q = ar
	R = bg
	au = bh
au:
	do = m.G1
	bj = 0
	if base.B2i32(do == bj)|base.B2i32(as == bj) != 0 {
		goto av
	}
	e = Q
aw:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto ax
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if e&3 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if S&31 != 26 {
		goto c
	}
	if S&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S & -131078
	bn = S
	bo = bl
ay:
	du = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	bp = bn
	bq = bo
	br = base.B2i32(du&64 == 0)
az:
	if br != 0 {
		goto aA
	}
	bs = 1
aB:
	if bs != 0 {
		goto aC
	}
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dH = m.G1
	if dH == 1 {
		aa = f
		ab = L
		ac = ap
		ad = t
		ae = 2
		goto a
	}
	p = by
	goto I
ap:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 24
	c5 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	da = *(*int32)(unsafe.Add(a, uint32(n)+20))
	db = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = c6
	N = db
	O = c7
	P = c8
	bg = c9
	bh = da
	goto aq
h:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bx
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = au
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	by = 0
	goto g
ar:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	as = di
	goto as
at:
	dk = m.G0
	at = dk - 16
	m.G0 = at
	bi = 12
	dl = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+bi)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+328)))
	Q = dn
	R = at
	au = at + bi
	goto au
av:
	bk = 1
	m.StepsLeft = b - 1
	dp = Fn5662(m, Q, N, O, bk, P, au)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bk {
		bu = Q
		bv = O
		bw = P
		bx = 0
		goto h
	}
	e = dp
	goto aw
ax:
	bp = O
	bq = P
	br = N
	goto az
c:
	T = int32(uint32(bl-12) >> 2)
	av = 127
	dt = base.B2i32(uint32(T) < uint32(av))
	if uint32(T) < uint32(av) {
		goto aF
	}
	bm = av
aG:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bm<<19 | 1610612736
	bn = dt
	bo = T
	goto ay
aF:
	bm = T
	goto aG
aA:
	bs = dr
	goto aB
aC:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(as == 1) != 0 {
		goto aH
	}
aI:
	goto aD
aH:
	m.StepsLeft = b - 1
	Fn5663(m, e)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dw = m.G1
	if dw == bt {
		bu = e
		bv = bp
		bw = bq
		bx = bt
		goto h
	}
	goto aI
aE:
	m.G0 = R + 16
	by = e
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = j
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aw = p + 16
	goto K
L:
	w = 1
	x = 0
	dK = m.G1
	if dK == 2 {
		goto aJ
	}
	g = j
	bz = x
	bA = x
	V = x
aK:
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	W = x
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	ax = bz
	c = bA
	bC = x
	bL = 0
aO:
	d3 = m.G1
	if d3 == 0 {
		goto aP
	}
	az = V
aQ:
	d5 = m.G1
	bE = 0
	if base.B2i32(d5 == bE)|base.B2i32(W == bE) != 0 {
		goto aR
	}
aS:
	d7 = m.G1
	if d7 == 0 {
		goto aT
	}
	Y = az
aU:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(W == 1) != 0 {
		goto aV
	}
	aA = g
aW:
	eb = m.G1
	if eb == 0 {
		goto aX
	}
	bG = aA
	bH = Y
aY:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(W == 2) != 0 {
		goto aZ
	}
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		aa = aw
		ab = L
		ac = p
		ad = t
		ae = 3
		goto a
	}
	aE = bI
	goto M
aJ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g = dP
	bz = dS
	bA = dQ
	V = dR
	goto aK
d:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aD
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bI = 0
	goto i
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	W = dZ
	goto aM
aN:
	d1 = m.G0
	bB = d1 - 32
	m.G0 = bB
	bK = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(w)
	d2 = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = d2
	c = bB
	bC = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	bL = bK
	goto aO
aP:
	if bC != 0 {
		X = V
		goto j
	}
	bM = base.I64_extend_i32_u(w)
	bN = bM * bM
	if base.I32_wrap_i64(int64(uint64(bN)>>32)) != 0 {
		X = V
		goto j
	}
	bD = base.I32_wrap_i64(bL)
	ay = bD + base.I32_wrap_i64(bN)
	if uint32(bD) <= uint32(ay) {
		Y = ay
		goto aU
	}
	X = ay
j:
	m.StepsLeft = b - 1
	d4 = Fn5648(m)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		bG = g
		bH = X
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	az = X
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5649(m, ax, 25281600, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aB = g
		aC = az
		aD = 0
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	d9 = Fn5838(m, Y)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ea = m.G1
	if ea == bF {
		aB = g
		aC = Y
		aD = bF
		goto d
	}
	aA = d9
	goto aW
aX:
	m.G0 = c + 32
	bI = aA
	goto i
aZ:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aB = bG
		aC = bH
		aD = 2
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(aw))) = aE
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(eq)
	goto O
Q:
	m.G0 = s + 16
	m.StepsLeft = b
	return bJ
}
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, l, d, c, U int32
	var V, aK, aL, aM, aN, aO, aP, aQ, e, aR, W, f, x, aS, y, aT int32
	var X, Y, Z, H, I, aU, aa, aV, o, p, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, s, a4, a5, a6, a7, a8, a9, ba, ab, bb, bc, bd, J, be int32
	var ac, ad, bf, bg, bh, bi, bj, bk, bl, ae, bm, bn, bo, bp, bq, af int32
	var br, bs, ag, bt, bu, bv, bw, bx, by, bz, n, bA, bB, bC, bD, bE int32
	var bF, bG, K, bH, L, bI, bJ, ah, ai, aj, N, bK, ak, bL, bM, bN int32
	var al, bO, bP, am, bQ, bR, bS, bT, bU, an, bV, bW, bX, bY, bZ, b0 int32
	var ao, t, b1, z, b2, b3, A, b4, b5, b6, ap, b7, u, b8, O, b9 int32
	var ca, B, cb, P, cc, cd, q, ce, cf, cg, ch, ci, cj, aq, ck, cl int32
	var Q, C, cm, cn, co, cp, cq, cr, cs, R, ct, ar, cu, cv, S, cw int32
	var cx, as, cy, at, au, cz, cA, cB, cC, cD, cE, av, cF, cG, cH, cI int32
	var D, v, aw, cJ, cK, E, cL, cM, cN, F, cO, ax, T, ay, az, cP int32
	var cQ, cR, cS, g, h, i, j, k, cT, cU, cV, cW, cX, cY, w, cZ int32
	var c0, c1 int32
	_, _ = cx, cQ
	G = 0
	aA = m.G1
	if aA == 2 {
		goto j
	}
	l = l0
	d = l1
	c = l2
	U = G
	V = G
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	e = G
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	f = U
	x = V
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	y = x
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	H = f
	I = y
s:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(e == aa) != 0 {
		goto t
	}
u:
	o = H
	p = I
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	ao = o
	t = p
z:
	b1 = m.G1
	if b1 != 0 {
		goto A
	}
	z = base.B2i32(l != 1)
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	A = l
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	ap = A
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	u = ap
H:
	b8 = m.G1
	if b8 != 0 {
		goto I
	}
	O = base.B2i32(u < 2)
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	B = O
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	q = B
N:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	D = u
	v = d
	aw = t
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	E = aw
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	F = E
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
	ay = D
	az = v
W:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
e:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = aF
	d = aJ
	c = aG
	U = aH
	V = aI
	goto k
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = k
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	m.StepsLeft = b
	return 0
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = aQ
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	f = W
	x = base.B2i32(W&542720 == 0)
	goto o
p:
	if x != 0 {
		ao = f
		t = x
		goto z
	}
	y = base.B2i32(c == 0)
	goto q
r:
	if y != 0 {
		o = f
		p = y
		goto c
	}
	X = c & 3
	if X != 0 {
		o = f
		p = X
		goto c
	}
	Y = base.B2i32(f&16415 != 16389)
	if f&16415 != 16389 {
		o = f
		p = Y
		goto c
	}
	Z = f & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	H = Z
	I = Y
	goto s
t:
	m.StepsLeft = b - 1
	Fn5245(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = l
		h = d
		i = H
		j = I
		k = 0
		goto a
	}
	goto u
v:
	aX = m.G1
	if aX == 2 {
		goto Z
	}
	s = c
aa:
	a4 = m.G1
	if a4 == 2 {
		goto ab
	}
	ab = 0
ac:
	bb = m.G1
	if bb == 0 {
		goto ad
	}
	J = s
ae:
	be = m.G1
	ac = 0
	if base.B2i32(be == ac)|base.B2i32(ab == ac) != 0 {
		goto af
	}
ag:
	bg = m.G1
	if bg == 0 {
		goto ah
	}
b:
	af = 1
	br = m.G1
	if br == af {
		g = l
		h = d
		i = o
		j = p
		k = af
		goto a
	}
	goto w
Z:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = a3
	goto aa
ai:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ae
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ae
	goto b
ab:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = ba
	goto ac
ad:
	if s == 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if bc&8 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	J = bd
	goto ae
af:
	ad = 0
	m.StepsLeft = b - 1
	Fn5099(m, J, 25292027, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ai
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ag = 0
	bt = m.G1
	if bt == 2 {
		goto aj
	}
	n = c
ak:
	bA = m.G1
	if bA == 2 {
		goto al
	}
	K = ag
am:
	bH = m.G1
	if bH != 0 {
		goto an
	}
	L = base.B2i32(n == 0)
ao:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto ap
	}
	if L != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah&2048 != 0 {
		goto d
	}
	ai = base.B2i32(ah&16415 != 16389)
aq:
	if ai != 0 {
		goto ar
	}
	aj = 1
as:
	N = 0
	bK = m.G1
	if base.B2i32(bK == N)|base.B2i32(K == N) != 0 {
		goto at
	}
	ak = N
au:
	if ak != 0 {
		goto av
	}
aw:
	bM = m.G1
	if bM == 0 {
		goto f
	}
d:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(K == 1) != 0 {
		goto ax
	}
ay:
	bP = m.G1
	if bP == 0 {
		goto az
	}
f:
	b0 = m.G1
	if b0 == 1 {
		g = l
		h = d
		i = o
		j = p
		k = 2
		goto a
	}
	goto y
aj:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto ak
g:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = am
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + an
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = n
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + an
	goto f
al:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto am
an:
	L = ag
	goto ao
ap:
	ai = L
	goto aq
ar:
	aj = bI
	goto as
at:
	ak = aj
	goto au
av:
	m.StepsLeft = b - 1
	Fn9598(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		am = 0
		goto g
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5243(m, n)
	a = m.M
	b = m.StepsLeft
	al = 1
	bO = m.G1
	if bO == al {
		am = al
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = ao
	goto B
C:
	if z != 0 {
		u = l
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	A = b3
	goto D
E:
	m.StepsLeft = b - 1
	b5 = Fn9693(m, c, A)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = A
		h = d
		i = z
		j = t
		k = 3
		goto a
	}
	ap = b5
	goto F
G:
	m.StepsLeft = b
	return c
I:
	O = z
	goto J
K:
	if O != 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[68]))
	B = ca
	goto L
M:
	P = 0
	m.StepsLeft = b - 1
	cc = Fn9554(m, P, P, P, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		g = u
		h = d
		i = B
		j = t
		k = 4
		goto a
	}
	q = cc
	goto N
O:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	Q = q
	C = c
aB:
	cm = m.G1
	if cm == 2 {
		goto aC
	}
	R = 0
aD:
	ct = m.G1
	ar = 0
	if base.B2i32(ct == ar)|base.B2i32(R == ar) != 0 {
		goto aE
	}
	S = C
aF:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(R == 1) != 0 {
		goto aG
	}
h:
	cI = m.G1
	if cI == 1 {
		g = u
		h = d
		i = q
		j = t
		k = 5
		goto a
	}
	goto P
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = ck
	C = cl
	goto aB
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = au
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	goto h
aC:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	R = cs
	goto aD
aE:
	m.StepsLeft = b - 1
	cu = Fn4623(m, C)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		at = C
		au = 0
		goto i
	}
	S = cu
	goto aF
aG:
	m.StepsLeft = b - 1
	cx = Fn4656(m, Q, S)
	a = m.M
	b = m.StepsLeft
	as = 1
	cy = m.G1
	if cy == as {
		at = S
		au = as
		goto i
	}
	goto h
R:
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	E = cK
	goto S
T:
	m.StepsLeft = b - 1
	cM = Fn9693(m, q, E)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = D
		h = v
		i = q
		j = E
		k = 6
		goto a
	}
	F = cM
	goto U
V:
	ax = v + 4
	T = D - 1
	if T != 0 {
		D = T
		v = ax
		aw = F
		goto Q
	}
	ay = T
	az = ax
	goto W
X:
	m.StepsLeft = b - 1
	cQ = Fn9688(m, c, F)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = ay
		h = az
		i = q
		j = F
		k = 7
		goto a
	}
	goto e
Y:
	m.StepsLeft = b
	return c
}
func Fn9954(m *base.Module, l0 int32) int32 {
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
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	x = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	bu = Fn5665(m, x, 8, 40)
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
	bz = Fn9448(m, N, 27761600, 0)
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
	Fn5671(m, d)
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
	b6 = Fn12754(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b7 = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	S = b6
	T = b7
	goto al
am:
	m.StepsLeft = b - 1
	b9 = Fn10055(m, v, S, T)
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
	cC = Fn6050(m, A, V, aF)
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
	cR = Fn6067(m, c, h, 6)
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
	cV = Fn6078(m, c)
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
	Fn10641(m, e)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = c4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5099(m, ae, 25205495, u)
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
func Fn10051(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aQ, aR, aS, aT, aU, o, aV, aW, aX, aY, aZ, c, aa, ab, ac int32
	var J, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, p, ad, w, x, f int32
	var a9, ae, ba, bb, g, bc, j, bd, y, be, z, af, K, L, bf, ag int32
	var bg, bh, bi, bj, bk, ah, bl, bm, N, A, bn, bo, bp, bq, br, bs int32
	var bt, ai, bu, bv, aj, bw, ak, bx, by, bz, bA, bB, bC, bD, bE, al int32
	var bF, bG, bH, am, bI, bJ, k, O, bK, an, ao, ap, e, aq, bL, ar int32
	var as, bM, P, at, au, av, aw, ax, Q, R, B, bN, l, h, C, bO int32
	var S, bP, bQ, bR, bS, bT, ay, bU, bV, d, az, bW, bX, bY, bZ, b0 int32
	var b1, b2, aA, b3, D, aB, b4, b5, T, U, b6, aC, b7, b8, aD, E int32
	var b9, ca, cb, cc, cd, ce, cf, aE, cg, ch, ci, F, cj, G, ck, cl int32
	var cm, cn, co, cp, cq, aF, cr, cs, V, H, ct, cu, cv, cw, cx, cy int32
	var cz, aG, cA, cB, aH, cC, aI, cD, cE, cF, cG, cH, cI, cJ, cK, aJ int32
	var cL, cM, cN, cO, cP, W, X, Y, cQ, aK, cR, cS, cT, cU, cV, aL int32
	var cW, cX, Z, I, cY, cZ, c0, c1, c2, c3, c4, aM, c5, c6, aN, c7 int32
	var aO, c8, c9, da, db, dc, dd, de, df, aP, dg, dh, di, dj, dk, q int32
	var r, s, t, u, dl, dm, dn, do, dp, dq, v, dr, ds, dt int32
	n = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	c = l0
	aa = n
	ab = n
	ac = n
	J = n
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	i = n
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	w = aa
	x = ab
	f = ac
m:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(i == ae) != 0 {
		goto n
	}
	g = w
o:
	bc = m.G1
	if bc != 0 {
		goto p
	}
	j = base.B2i32(g == 0)
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	y = x
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	K = g
	L = y
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	k = K
	O = L
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	ap = O
A:
	e = k
	aq = ap
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	av = c
	aw = e
	ax = aq
D:
	Q = av
	R = aw
	B = ax
d:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	l = Q
	h = R
	C = B
e:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	G = C
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
I:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	cP = m.G1
	if cP == 0 {
		goto L
	}
	W = l
	X = h
	Y = G
f:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	dk = m.G1
	if dk == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aV
	aa = aZ
	ab = aW
	ac = aX
	J = aY
	goto i
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = u
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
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
	i = a6
	goto k
l:
	a8 = m.G0
	p = a8 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	w = p + 24 | 1
	x = ad
	f = p
	goto m
n:
	m.StepsLeft = b - 1
	ba = Fn9531(m, 28484712, w)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		q = c
		r = w
		s = x
		t = J
		u = 0
		goto a
	}
	g = ba
	goto o
p:
	j = J
	goto q
r:
	if j != 0 {
		Q = c
		R = g
		B = x
		goto d
	}
	y = base.B2i32(g&1 == 0)
	goto s
t:
	if y != 0 {
		k = g
		O = y
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	af = base.B2i32(z&255 == 14)
	if z&255 == 14 {
		e = z
		aq = af
		goto B
	}
	K = z
	L = af
	goto u
v:
	ag = 0
	bg = m.G1
	if bg == 2 {
		goto P
	}
	N = 25237308
	A = ag
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	ai = ag
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
U:
	bw = m.G1
	ak = 0
	if base.B2i32(bw == ak)|base.B2i32(ai == ak) != 0 {
		goto V
	}
W:
	by = m.G1
	if by == 0 {
		goto X
	}
Y:
	am = 1
	bI = m.G1
	if bI == am {
		q = c
		r = K
		s = L
		t = j
		u = am
		goto a
	}
	goto w
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	N = bl
	A = bm
	goto Q
Z:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(al))) = N
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = A
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	goto Y
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ai = bt
	goto S
T:
	bv = m.G0
	aj = bv - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	goto U
V:
	m.StepsLeft = b - 1
	Fn5127(m, N, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto Z
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if k&2 != 0 {
		W = c
		X = k
		Y = O
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = base.B2i32(an&31 != 20)
	if an&31 != 20 {
		W = c
		X = k
		Y = ao
		goto f
	}
	ap = ao
	goto A
C:
	if e&255 == 14 {
		goto aa
	}
	ar = e & 3
	if ar != 0 {
		l = c
		h = e
		C = ar
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = base.B2i32(as&31 != 20)
	if as&31 != 20 {
		l = c
		h = e
		C = bM
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+20)))
	at = P & -15
	if at != 0 {
		goto ab
	}
	au = 0
ac:
	av = at
	aw = P
	ax = au
	goto D
aa:
	Q = c
	R = e
	B = int32(uint32(e) >> 8)
	goto d
ab:
	au = P
	goto ac
E:
	m.G0 = f + 32
	m.StepsLeft = b
	return B
F:
	S = 0
	bP = m.G1
	if bP == 2 {
		goto ad
	}
	d = h
	az = S
ae:
	bW = m.G1
	if bW == 2 {
		goto af
	}
	aA = S
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	D = az
	aB = S
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	U = D
ak:
	b6 = m.G1
	aC = 0
	if base.B2i32(b6 == aC)|base.B2i32(aA == aC) != 0 {
		goto al
	}
	aD = U
am:
	E = aD
c:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cj = m.G1
	if cj == 1 {
		q = l
		r = h
		s = C
		t = j
		u = 2
		goto a
	}
	G = F
	goto G
ad:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = bU
	az = bV
	goto ae
ao:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = d
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = U
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	F = 0
	goto b
af:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aA = b2
	goto ag
ah:
	if d == 2 {
		goto ap
	}
	if d&1 != 0 {
		goto aq
	}
	D = 25239421
	aB = base.B2i32(d&254 == 14)
	goto ai
ap:
	F = 25240492
	goto b
aq:
	F = 25219080
	goto b
aj:
	if aB != 0 {
		E = D
		goto c
	}
	if d == 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 20 {
		E = D
		goto c
	}
g:
	if d == 6 {
		goto ar
	}
	T = 25263229
as:
	switch d {
	case 0, 6:
		E = T
		goto c
	default:
	}
	U = T
	goto ak
ar:
	T = 25257037
	goto as
al:
	m.StepsLeft = b - 1
	b7 = Fn10653(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ao
	}
	aD = b7
	goto am
an:
	F = E
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	goto I
J:
	cm = m.G1
	if cm == 2 {
		goto at
	}
	V = 25271196
	H = f
au:
	ct = m.G1
	if ct == 2 {
		goto av
	}
	aG = 0
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
ay:
	cC = m.G1
	aI = 0
	if base.B2i32(cC == aI)|base.B2i32(aG == aI) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
aC:
	cO = m.G1
	if cO == 1 {
		q = l
		r = h
		s = G
		t = j
		u = 3
		goto a
	}
	goto K
at:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	cs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	V = cr
	H = cs
	goto au
aD:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = V
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = H
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	goto aC
av:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aG = cz
	goto aw
ax:
	cB = m.G0
	aH = cB - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5127(m, V, H)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aK = 0
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	Z = 25237308
	I = aK
aF:
	cY = m.G1
	if cY == 2 {
		goto aG
	}
	aM = aK
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
aJ:
	c7 = m.G1
	aO = 0
	if base.B2i32(c7 == aO)|base.B2i32(aM == aO) != 0 {
		goto aK
	}
aL:
	c9 = m.G1
	if c9 == 0 {
		goto aM
	}
aN:
	dj = m.G1
	if dj == 1 {
		q = W
		r = X
		s = Y
		t = j
		u = 4
		goto a
	}
	goto N
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aL)))
	cX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Z = cW
	I = cX
	goto aF
aO:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = I
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto aN
aG:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aM = c4
	goto aH
aI:
	c6 = m.G0
	aN = c6 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = I
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5127(m, Z, I)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10080(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, e, R, D int32
	var S, T, E, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, U, F, V int32
	var aT, j, o, k, aU, W, p, aV, aW, aX, aY, aZ, l, a0, a1, a2 int32
	var a3, a4, G, H, q, X, Y, a5, a6, a7, a8, a9, ba, bb, Z, bc int32
	var bd, I, aa, be, bf, bg, J, K, bh, ab, bi, bj, ac, bk, bl, bm int32
	var bn, bo, bp, bq, n, br, bs, bt, ad, bu, d, bv, ae, bw, af, bx int32
	var ag, L, c, by, bz, bA, bB, bC, bD, bE, bF, r, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, ah, bO, bP, bQ, bR, bS, bT, bU, ai, bV, bW, bX int32
	var bY, bZ, aj, ak, b0, al, b1, am, b2, b3, N, an, s, t, u, b4 int32
	var O, P, ao, ap, aq, ar, as, at, au, v, w, b5, av, b6, b7, Q int32
	var b8, aw, ax, b9, ca, cb, x, y, z, A, B, C, cc, cd, ce, cf int32
	var cg, ch, h, ci, cj, ck int32
	var ay int64
	f = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	e = l0
	R = f
	D = f
	S = f
	T = f
	E = f
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	i = f
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	j = R
	o = S
	k = T
i:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(i == W) != 0 {
		goto j
	}
	d = E
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	L = D
	c = o
m:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	al = L
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	s = e
	t = j
	u = al
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	v = t
	w = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	Q = v
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
w:
	aw = Q
	ax = w
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aE
	R = aJ
	D = aF
	S = aG
	T = aH
	E = aI
	goto e
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = C
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto g
h:
	aS = m.G0
	U = 16
	F = aS - U
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	V = e + U
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	j = V
	o = aT & -2
	k = F
	goto i
j:
	p = 0
	aV = m.G1
	if aV == 2 {
		goto B
	}
	G = p
	H = 16
	q = o
	X = p
	Y = p
C:
	a5 = m.G1
	if a5 == 2 {
		goto D
	}
	Z = p
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	J = X
	K = Y
G:
	bh = m.G1
	ab = 0
	if base.B2i32(bh == ab)|base.B2i32(Z == ab) != 0 {
		goto H
	}
	ac = q
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		x = e
		y = j
		z = D
		A = o
		B = E
		C = 0
		goto a
	}
	d = ad
	goto k
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	G = a0
	H = a1
	q = a2
	X = a4
	Y = a3
	goto C
K:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	ad = 0
	goto b
D:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Z = bb
	goto E
F:
	bd = m.G0
	I = bd - 16
	m.G0 = I
	m.StepsLeft = b - 1
	aa = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	be = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+328)))
	J = bg
	K = I
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn5676(m, J, G, H, q)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto K
	}
	ac = bi
	goto I
J:
	m.G0 = K + 16
	ad = ac
	goto b
l:
	ae = d + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	af = bw & 1
	if af != 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = bx
M:
	L = af
	c = ag
	goto m
L:
	ag = ae
	goto M
n:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	r = d
O:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto P
	}
	ah = 0
Q:
	if base.B2i32(bG == 0)|base.B2i32(ah == 0) != 0 {
		goto R
	}
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	b0 = m.G1
	if b0 == ak {
		x = e
		y = j
		z = L
		A = c
		B = d
		C = ak
		goto a
	}
	al = aj
	goto o
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	r = bF
	goto O
U:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ai
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = r
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ai
	aj = 0
	goto c
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ah = bN
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8395(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto U
	}
	goto S
T:
	aj = r
	goto c
p:
	am = e + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b2&1 == 0 {
		goto V
	}
	N = am
W:
	an = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	s = N
	t = an
	u = base.B2i32(2147483646 < uint32(an))
	goto q
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(am)))
	N = b3
	goto W
r:
	if u != 0 {
		aw = t
		ax = u
		goto x
	}
	O = t + 1
	P = 2
	ao = 3
	ap = int32(uint32(O) >> (uint(ao) % 32))
	aq = ap | int32(uint32(O|int32(uint32(O)>>(uint(P)%32))|ap)>>(uint(P)%32))
	ar = 4
	as = aq | int32(uint32(aq)>>(uint(ar)%32))
	at = as | int32(uint32(as)>>8)
	au = (at|int32(uint32(at)>>16))<<(uint(P)%32) + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	v = au << (uint(ao) % 32)
	w = c + 12
	goto s
t:
	av = 1
	m.StepsLeft = b - 1
	b6 = Fn5677(m, av, v)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == av {
		x = s
		y = v
		z = w
		A = c
		B = d
		C = 2
		goto a
	}
	Q = b6
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	goto w
y:
	m.StepsLeft = b - 1
	Fn10073(m, s, 4706, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		x = s
		y = aw
		z = ax
		A = c
		B = d
		C = 3
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.G0 = k + 16
	m.StepsLeft = b
	return d
}
func Fn10088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, i, t, u, B, C, D, E, F, G, H, as, at, au, av, aw int32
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
	u = l2
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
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
	u = aj
	B = ak
	C = al
	D = am
	E = an
	F = ao
	G = ap
	H = aq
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
func Fn10167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if u == 27878224 {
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
	Fn5139(m, i, 27878224)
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
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aH = Fn10168(m, g, c, w, D, E)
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
	Fn5140(m, j, 25258124)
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
	aO = *(*int32)(unsafe.Add(a, _consts[30]))
	L = aO
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, L, 25286533, p)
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
func Fn10174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, T, c, U, i int32
	var j, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, V, u, l, aP, W int32
	var X, aQ, Y, Z, G, v, f, aR, w, H, I, aS, aa, aT, aU, ab int32
	var aV, ac, aW, d, aX, x, aY, ad, y, n, J, aZ, ae, af, a0, K int32
	var a1, a2, a3, a4, a5, L, a6, a7, a8, o, ag, ah, a9, ba, bb, bc int32
	var bd, be, bf, ai, bg, aj, bh, z, A, bi, ak, N, bj, bk, e, bl int32
	var O, al, bm, am, an, bn, bo, bp, bq, br, bs, P, bt, bu, bv, ao int32
	var ap, bw, aq, ar, Q, bx, p, g, q, r, by, bz, bA, as, R, at int32
	var au, bB, bC, S, bD, bE, bF, B, C, D, E, F, bG, bH, bI, bJ int32
	var bK, bL, s, bM, bN, bO int32
	var av, bP int64
	t = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	T = l0
	c = l1
	U = t
	i = t
	j = t
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	k = t
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	u = T
	l = U
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	I = G
m:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(k == aa) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ab = I
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	y = ab
	n = c
	J = v
s:
	aZ = m.G1
	if aZ|y == 0 {
		goto t
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	aq = n
v:
	ar = y
	Q = aq
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	p = ar
	g = Q
	q = J
	r = f
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	as = p
	R = g
	at = q
	au = r
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	S = as
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	T = aB
	c = aF
	U = aC
	i = aD
	j = aE
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = F
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	k = aM
	goto g
h:
	aO = m.G0
	V = aO - 16
	m.G0 = V
	u = base.B2i32(c == 0)
	l = V
	goto i
j:
	if u != 0 {
		p = u
		g = c
		q = i
		r = j
		goto b
	}
	W = c & 3
	if W != 0 {
		p = W
		g = c
		q = i
		r = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(X&31 != 12)
	if X&31 != 12 {
		p = aQ
		g = c
		q = i
		r = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	G = Z
	v = Y
	f = Z
	goto k
l:
	w = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27878224 {
		ab = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto H
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27878224)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		B = I
		C = c
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	if v&1 == 0 {
		goto I
	}
	d = ac
J:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	av = *(*int64)(unsafe.Add(a, uint32(aX+192)))
	x = d + 8
	bP = *(*int64)(unsafe.Add(a, uint32(x)))
	if av != bP {
		goto K
	}
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aY == 0 {
		as = d
		R = c
		at = x
		au = f
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+20)))
	y = base.B2i32(ad+1073741824 < 0)
	n = ad
	J = x
	goto s
I:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = aW
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto L
t:
	ae = 1
	af = n << (uint(ae) % 32)
	ar = af
	Q = af | ae
	goto w
u:
	K = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	o = n
	ag = K
	ah = K
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ai = K
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	z = ag
	A = ah
R:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(ai == ak) != 0 {
		goto S
	}
	e = z
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	bw = m.G1
	if bw == ap {
		B = y
		C = n
		D = J
		E = f
		F = ap
		goto a
	}
	aq = ao
	goto v
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	o = a6
	ag = a7
	ah = a8
	goto N
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = A
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ao = 0
	goto c
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto P
Q:
	aj = o >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	z = bh
	A = aj ^ o - aj
	goto R
S:
	N = 1
	m.StepsLeft = b - 1
	bj = Fn4236(m, z, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == N {
		goto V
	}
	e = bj
	goto T
U:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = A
	am = O
	an = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if o < 0 {
		goto Y
	}
Z:
	ao = e
	goto c
W:
	al = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = A
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto Z
x:
	m.G0 = l + 16
	m.StepsLeft = b
	return Q
y:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25258124)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	S = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25286533, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		B = S
		C = R
		D = at
		E = au
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, T, c, U, i int32
	var j, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, V, u, l, aP, W int32
	var X, aQ, Y, Z, G, v, f, aR, w, H, I, aS, aa, aT, aU, ab int32
	var aV, ac, aW, d, aX, x, aY, ad, y, n, J, aZ, ae, af, a0, K int32
	var a1, a2, a3, a4, a5, L, a6, a7, a8, o, ag, ah, a9, ba, bb, bc int32
	var bd, be, bf, ai, bg, aj, bh, z, A, bi, ak, N, bj, bk, e, bl int32
	var O, al, bm, am, an, bn, bo, bp, bq, br, bs, P, bt, bu, bv, ao int32
	var ap, bw, aq, ar, Q, bx, p, g, q, r, by, bz, bA, as, R, at int32
	var au, bB, bC, S, bD, bE, bF, B, C, D, E, F, bG, bH, bI, bJ int32
	var bK, bL, s, bM, bN, bO int32
	var av, bP int64
	t = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	T = l0
	c = l1
	U = t
	i = t
	j = t
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	k = t
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	u = T
	l = U
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	I = G
m:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(k == aa) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ab = I
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	y = ab
	n = c
	J = v
s:
	aZ = m.G1
	if aZ|y == 0 {
		goto t
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	aq = n
v:
	ar = y
	Q = aq
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	p = ar
	g = Q
	q = J
	r = f
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	as = p
	R = g
	at = q
	au = r
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	S = as
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	T = aB
	c = aF
	U = aC
	i = aD
	j = aE
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = F
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	k = aM
	goto g
h:
	aO = m.G0
	V = aO - 16
	m.G0 = V
	u = base.B2i32(c == 0)
	l = V
	goto i
j:
	if u != 0 {
		p = u
		g = c
		q = i
		r = j
		goto b
	}
	W = c & 3
	if W != 0 {
		p = W
		g = c
		q = i
		r = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(X&31 != 12)
	if X&31 != 12 {
		p = aQ
		g = c
		q = i
		r = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	G = Z
	v = Y
	f = Z
	goto k
l:
	w = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27878224 {
		ab = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto H
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27878224)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		B = I
		C = c
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	if v&1 == 0 {
		goto I
	}
	d = ac
J:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	av = *(*int64)(unsafe.Add(a, uint32(aX+192)))
	x = d + 8
	bP = *(*int64)(unsafe.Add(a, uint32(x)))
	if av != bP {
		goto K
	}
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aY == 0 {
		as = d
		R = c
		at = x
		au = f
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+32)))
	y = base.B2i32(ad+1073741824 < 0)
	n = ad
	J = x
	goto s
I:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = aW
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto L
t:
	ae = 1
	af = n << (uint(ae) % 32)
	ar = af
	Q = af | ae
	goto w
u:
	K = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	o = n
	ag = K
	ah = K
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ai = K
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	z = ag
	A = ah
R:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(ai == ak) != 0 {
		goto S
	}
	e = z
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	bw = m.G1
	if bw == ap {
		B = y
		C = n
		D = J
		E = f
		F = ap
		goto a
	}
	aq = ao
	goto v
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	o = a6
	ag = a7
	ah = a8
	goto N
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = A
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ao = 0
	goto c
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto P
Q:
	aj = o >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	z = bh
	A = aj ^ o - aj
	goto R
S:
	N = 1
	m.StepsLeft = b - 1
	bj = Fn4236(m, z, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == N {
		goto V
	}
	e = bj
	goto T
U:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = A
	am = O
	an = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if o < 0 {
		goto Y
	}
Z:
	ao = e
	goto c
W:
	al = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = A
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto Z
x:
	m.G0 = l + 16
	m.StepsLeft = b
	return Q
y:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25258124)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	S = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25286533, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		B = S
		C = R
		D = at
		E = au
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, G, d, g, h int32
	var H, ah, ai, aj, ak, al, am, an, i, ao, ap, I, q, j, aq, J int32
	var K, ar, L, N, z, e, r, as, s, A, B, at, O, au, av, P int32
	var aw, Q, ax, c, ay, C, t, R, D, az, u, E, aA, S, aB, aC int32
	var k, l, n, aD, aE, aF, T, U, V, aG, aH, F, aI, aJ, aK, v int32
	var w, x, y, aL, aM, aN, aO, aP, aQ, o, aR, aS, aT int32
	var W, aU int64
	p = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	G = l0
	d = l1
	g = p
	h = p
	H = p
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	i = p
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	q = G
	j = H
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	z = q
	e = g
	r = h
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	B = z
l:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(i == O) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	P = B
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	u = P
	E = r
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	k = u
	l = e
	n = E
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	T = k
	U = l
	V = n
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	F = T
A:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = ac
	d = ad
	g = ag
	h = ae
	H = af
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = b
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto f
g:
	ap = m.G0
	I = ap - 16
	m.G0 = I
	q = base.B2i32(d == 0)
	j = I
	goto h
i:
	if q != 0 {
		k = q
		l = g
		n = h
		goto b
	}
	J = d & 3
	if J != 0 {
		k = J
		l = g
		n = h
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = base.B2i32(K&31 != 12)
	if K&31 != 12 {
		k = ar
		l = g
		n = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = L & -2
	z = N
	e = N
	r = L
	goto j
k:
	s = z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27878288 {
		P = s
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if A != 0 {
		s = A
		goto E
	}
	B = A
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27878288)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = B
		w = e
		x = r
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = d + 20
	if r&1 == 0 {
		goto F
	}
	c = Q
G:
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int64)(unsafe.Add(a, uint32(ay+192)))
	C = c + 8
	aU = *(*int64)(unsafe.Add(a, uint32(C)))
	if W != aU {
		goto H
	}
	D = C
I:
	az = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if az == 0 {
		T = c
		U = e
		V = D
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	u = c + 44
	E = D
	goto r
F:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = ax
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(C))) = W
	t = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = t
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = R
	*(*int32)(unsafe.Add(a, uint32(c+40))) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = t
	D = t
	goto I
s:
	m.StepsLeft = b - 1
	Fn10172(m, u, 2147483647)
	a = m.M
	b = m.StepsLeft
	S = 1
	aB = m.G1
	if aB == S {
		v = u
		w = e
		x = E
		y = S
		goto a
	}
	goto t
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
v:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25258105)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = k
		w = l
		x = n
		y = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	aH = *(*int32)(unsafe.Add(a, _consts[30]))
	F = aH
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25286533, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = F
		w = U
		x = V
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10240(m *base.Module, l0 int32) int32 {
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
	a5 = Fn9235(m, e, q, r)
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
	g = 27882336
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
	Fn5139(m, w, g)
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
	Fn5140(m, d, Q)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[69]))
	S = b1
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25294435, 0)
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
func Fn10250(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, C, D, E, F, c, G, H, I, J, K, L, N, d int32
	var O, j, P, Q, R, S, T, U, V, e, W, X, Y, Z, aa, ab int32
	var ac, k, ad, ae, f, af, l, ag, ah, ai, aj, ak, al, am, n, an int32
	var ao, ap, aq, ar, as, at, o, au, av, p, g, aw, ax, ay, az, aA int32
	var aB, aC, aD, h, aE, aF, aG, aH, aI, aJ, aK, q, aL, r, aM, i int32
	var aN, s, t, aO, aP, aQ, aR, aS, aT, aU, u, aV, aW, aX, aY, aZ int32
	var v, a0, a1, w, x, a2, a3, a4, a5, a6, y, a7, a8, a9, ba, bb int32
	_ = ag
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	d = 0
f:
	O = m.G1
	j = 0
	if base.B2i32(O == j)|base.B2i32(d == j) != 0 {
		goto g
	}
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	g = c
j:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + y
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + y
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto f
g:
	P = m.G1
	if P == 2 {
		goto n
	}
	e = c
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	k = 0
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	f = e
s:
	af = m.G1
	l = 0
	if base.B2i32(af == l)|base.B2i32(k == l) != 0 {
		goto t
	}
b:
	as = m.G1
	if as == 1 {
		w = c
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto o
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + n
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + n
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	k = ac
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(e+180)))
	f = ae
	goto s
t:
	m.StepsLeft = b - 1
	ag = Fn4096(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto u
	}
	goto b
i:
	o = c + 160
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	av = au&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(av)
	p = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(p+76))) = 17
	g = p
	goto j
k:
	ax = m.G1
	if ax == 2 {
		goto v
	}
	h = g
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	q = 0
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	i = h
A:
	aN = m.G1
	s = 0
	if base.B2i32(aN == s)|base.B2i32(q == s) != 0 {
		goto B
	}
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
E:
	v = 1
	a0 = m.G1
	if a0 == v {
		w = g
		x = v
		goto a
	}
	goto l
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto w
F:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + u
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = i
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + u
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	q = aK
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 8
	aM = *(*int32)(unsafe.Add(a, uint32(r+8)))
	i = aM
	goto A
B:
	t = 1
	m.StepsLeft = b - 1
	Fn12436(m, i, t)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == t {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, bc, bd, be, bf, u, bg, bh, bi, bj, bk, d, W, as, X int32
	var at, bl, bm, bn, bo, bp, bq, br, h, bs, au, av, Y, C, bt, aw int32
	var D, bu, bv, bw, bx, by, E, bz, bA, bB, bC, f, j, v, ax, bD int32
	var bE, bF, bG, bH, bI, bJ, Z, bK, k, bL, bM, ay, az, aA, F, G int32
	var bN, aa, aB, bO, aC, bP, bQ, bR, aD, bS, aE, H, I, bT, bU, ab int32
	var bV, aF, bW, bX, aG, aH, aI, aJ, bY, bZ, b0, b1, b2, b3, J, b4 int32
	var b5, b6, aK, b7, c, b8, aL, i, e, b9, aM, ca, cb, aN, cc, ac int32
	var K, cd, ad, ce, cf, aO, cg, aP, ch, ci, cj, aQ, ck, ae, af, cl int32
	var L, N, ag, cm, cn, O, P, Q, co, ah, ai, aj, cp, R, cq, cr int32
	var cs, ct, cu, aR, cv, cw, w, aS, cx, cy, cz, cA, cB, cC, cD, l int32
	var cE, cF, ak, aT, cG, g, aU, cH, aV, cI, aW, cJ, cK, S, cL, cM int32
	var cN, aX, cO, al, cP, cQ, T, x, cR, aY, cS, cT, U, cU, cV, cW int32
	var am, aZ, cX, cY, cZ, y, z, A, c0, c1, c2, c3, c4, c5, a0, c6 int32
	var c7, c8, c9, da, V, an, ao, db, dc, dd, de, df, dg, dh, di, n int32
	var dj, dk, dl, dm, dn, do, dp, ap, dq, a1, dr, ds, a2, dt, du, a3 int32
	var aq, dv, a4, dw, dx, a5, a6, dy, dz, dA, dB, dC, a7, dD, dE, dF int32
	var dG, dH, dI, dJ, a8, a9, ba, dK, dL, ar, dM, dN, dO, o, p, q int32
	var r, s, dP, dQ, dR, dS, dT, dU, B, dV, dW, dX int32
	t = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	d = l0
	W = t
	as = t
	X = t
	at = t
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	h = t
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	Y = as
	C = at
m:
	bt = m.G1
	aw = 0
	if base.B2i32(bt == aw)|base.B2i32(h == aw) != 0 {
		goto n
	}
	c = W
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	i = Y
	e = X
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	K = i
s:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	aO = K
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	L = c
	N = aO
	ag = e
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	O = L
	P = N
	Q = ag
c:
	co = m.G1
	if co == 0 {
		goto z
	}
	ah = O
	ai = P
	aj = Q
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	da = m.G1
	if da == 0 {
		goto D
	}
	V = ah
	an = ai
	ao = aj
E:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	a8 = V
	a9 = an
	ba = ao
I:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	ar = d
K:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = bg
	W = bk
	as = bh
	X = bi
	at = bj
	goto i
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = s
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = C
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto k
l:
	au = m.G0
	av = au - 16
	m.G0 = av
	Y = au
	C = av
	goto m
n:
	D = 0
	bu = m.G1
	if bu == 2 {
		goto O
	}
	f = d
	j = 27882336
	v = D
	ax = D
P:
	bD = m.G1
	if bD == 2 {
		goto Q
	}
	Z = D
R:
	bK = m.G1
	if bK != 0 {
		goto S
	}
	k = base.B2i32(f == 0)
T:
	bL = m.G1
	if bL == 0 {
		goto U
	}
	aA = D
	F = v
	G = k
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
X:
	bO = m.G1
	aC = 0
	if base.B2i32(bO == aC)|base.B2i32(Z == aC) != 0 {
		goto Y
	}
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	H = F
	I = G
d:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	ab = j
ae:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(Z == 1) != 0 {
		goto af
	}
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b7 = m.G1
	if b7 == 1 {
		o = d
		p = W
		q = Y
		r = X
		s = 0
		goto a
	}
	c = aK
	goto o
O:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f = bz
	j = bA
	v = bC
	ax = bB
	goto P
f:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aJ
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aK = 0
	goto e
Q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	Z = bJ
	goto R
S:
	k = ax
	goto T
U:
	if k != 0 {
		H = v
		I = k
		goto d
	}
	if f&3 != 0 {
		H = v
		I = k
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM&31 != 12 {
		H = v
		I = k
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = ay & -2
	aA = az
	F = ay
	G = az
	goto V
W:
	aa = aA
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aa {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aB != 0 {
		aa = aB
		goto ai
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5139(m, G, j)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		aG = j
		aH = F
		aI = G
		aJ = 0
		goto f
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aD = f + 20
	if F&1 != 0 {
		goto aj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bS
ak:
	aK = aE
	goto e
aj:
	aE = aD
	goto ak
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = bU
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5140(m, f, ab)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bW = m.G1
	if bW == aF {
		aG = ab
		aH = H
		aI = I
		aJ = aF
		goto f
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	i = aL
	e = aL & 16
	goto q
r:
	if e != 0 {
		O = c
		P = i
		Q = e
		goto c
	}
	aM = 3
	if i&aM == aM {
		O = c
		P = i
		Q = e
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+36)))
	if c == cb {
		ah = c
		ai = i
		aj = e
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	cc = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if c == cc {
		V = c
		an = i
		ao = e
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+180)))
	if ac == 0 {
		a8 = c
		a9 = ac
		ba = e
		goto I
	}
	K = ac
	goto s
t:
	ad = 1
	m.StepsLeft = b - 1
	ce = Fn4046(m, K, ad)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ad {
		o = d
		p = c
		q = K
		r = e
		s = ad
		goto a
	}
	aO = ce
	goto u
v:
	aP = c + 160
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ci = ch & 127
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aQ = cj + 16
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ae = ck | 2
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c+192)))
	if af == 0 {
		O = c
		P = af
		Q = ae
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+196)))
	L = cl
	N = af
	ag = ae
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		o = d
		p = L
		q = N
		r = ag
		s = 2
		goto a
	}
	goto y
z:
	m.G0 = C + 16
	m.StepsLeft = b
	return d
B:
	R = 0
	cq = m.G1
	if cq == 2 {
		goto al
	}
	w = R
	aS = R
am:
	cx = m.G1
	if cx == 2 {
		goto an
	}
	l = R
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	g = aS
	aU = R
aq:
	cH = m.G1
	aV = 0
	if aU&base.B2i32(cH == aV) == aV {
		goto ar
	}
	am = w
	aZ = g
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 4) != 0 {
		goto at
	}
au:
	cZ = m.G1
	if cZ == 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 1 {
		o = d
		p = ah
		q = ai
		r = aj
		s = 3
		goto a
	}
	goto C
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aR)))
	cw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	w = cv
	aS = cw
	goto am
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = A
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = y
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = z
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	goto aw
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	l = cD
	goto ao
ap:
	cF = m.G0
	ak = cF - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aT
	cG = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	g = ak
	aU = base.B2i32(cG == 0)
	goto aq
ar:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(l == aW) != 0 {
		goto ax
	}
	S = w
ay:
	cL = m.G1
	if cL == 0 {
		goto az
	}
aA:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 1) != 0 {
		goto aB
	}
	al = S
aC:
	cP = m.G1
	if cP == 0 {
		goto aD
	}
	T = al
	x = g
aE:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 2) != 0 {
		goto aF
	}
	U = T
aG:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 3) != 0 {
		goto aH
	}
aI:
	cW = m.G1
	if cW == 0 {
		goto aJ
	}
	am = U
	aZ = x
	goto as
ax:
	m.StepsLeft = b - 1
	cJ = Fn8272(m, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		y = w
		z = g
		A = 0
		goto b
	}
	S = cJ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	goto aA
aB:
	m.StepsLeft = b - 1
	cN = Fn8305(m, 25183113)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cO = m.G1
	if cO == aX {
		y = S
		z = g
		A = aX
		goto b
	}
	al = cN
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	cQ = *(*int32)(unsafe.Add(a, _consts[70]))
	T = g + 4
	x = cQ
	goto aE
aF:
	aY = 2
	m.StepsLeft = b - 1
	cS = Fn7690(m, aY, T, x)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		y = T
		z = x
		A = aY
		goto b
	}
	U = cS
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5273(m, U)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		y = U
		z = x
		A = 3
		goto b
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn5290(m, am)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		y = am
		z = aZ
		A = 4
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dc = m.G1
	if dc == 2 {
		goto aK
	}
	n = V
aL:
	dj = m.G1
	if dj == 2 {
		goto aM
	}
	ap = 0
aN:
	dq = m.G1
	a1 = 0
	if base.B2i32(dq == a1)|base.B2i32(ap == a1) != 0 {
		goto aO
	}
aP:
	ds = m.G1
	if ds == 0 {
		goto aQ
	}
	aq = n
aR:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(ap == 1) != 0 {
		goto aS
	}
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
aV:
	dI = m.G1
	if dI == 1 {
		o = d
		p = V
		q = an
		r = ao
		s = 4
		goto a
	}
	goto G
aK:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	n = di
	goto aL
g:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = a6
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + a7
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a5
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + a7
	goto aV
aM:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	ap = dp
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10248(m, n)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		a5 = n
		a6 = 0
		goto g
	}
	goto aP
aQ:
	a2 = n + 160
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	du = dt&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(du)
	a3 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(a3+76))) = 17
	aq = a3
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10220(m, aq, 8)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dw = m.G1
	if dw == a4 {
		a5 = aq
		a6 = a4
		goto g
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dL = *(*int32)(unsafe.Add(a, _consts[69]))
	ar = dL
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, ar, 25294387, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = ar
		p = a8
		q = a9
		r = ba
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, I, J, K, L, N, k, O, P, Q, p, q, r, R, S, T int32
	var U, V, W, X, s, Y, Z, t, aa, ab, l, ac, u, v, d, c int32
	var e, ad, w, ae, af, x, y, f, i, z, ag, ah, ai, aj, ak, A int32
	var al, B, am, an, ao, ap, aq, C, g, D, E, j, n, F, ar, as int32
	var G, H, at, au, av, aw, ax, ay, o, az, aA, aB int32
	_ = am
	h = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	p = h
	q = h
	r = h
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	s = h
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	v = l0
	d = p
	c = q
	e = r
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(s == B) != 0 {
		goto l
	}
a:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = O
	q = Q
	r = P
	goto e
n:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	s = X
	goto g
h:
	Z = m.G0
	t = Z - 16
	m.G0 = t
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aa&32 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	l = ab
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(u == 0)
	d = u
	c = t
	e = ac
	goto i
o:
	l = l1 + 12
	goto p
j:
	if v != 0 {
		goto a
	}
	w = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+572))))
	if af&8 != w {
		goto k
	}
	x = d + 12
	y = d + 20
	f = w
	i = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&8192 == 0 {
		goto r
	}
	if uint32(int32(uint32(z)>>15)&127) <= uint32(i) {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+d+12)))
	if ak == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = x
s:
	*(*int32)(unsafe.Add(a, uint32(A+f))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
c:
	f = f + 4
	i = i + 1
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if ag <= i {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	if ai == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	A = aj
	goto s
l:
	m.StepsLeft = b - 1
	am = Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto n
	}
	goto a
m:
	if e == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ap&32 != 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+20)))
	C = aq
u:
	g = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = g + 12
	E = 0
	j = E
	n = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&8192 == 0 {
		goto w
	}
	if uint32(int32(uint32(F)>>15)&127) <= uint32(j) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	G = D
x:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(G+n))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	j = j + H
	n = n + 4
	goto v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
t:
	C = e + 12
	goto u
w:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar <= j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	as = *(*int32)(unsafe.Add(a, uint32(g+20)))
	G = as
	goto x
}
func Fn10433(m *base.Module, l0 int32, l1 int32) int32 {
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
	aq = 0
	a3 = av
	aw = av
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
		a0 = Y
		s = aS
		goto i
	}
	bK = ak
	aZ = Y
	bL = aS
H:
	eE = m.G1
	if eE != 0 {
		goto I
	}
	bM = base.I32_wrap_i64(aZ)
J:
	aT = bK
	a0 = aZ
	s = bM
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
	aq = fS
	a3 = ci
	aw = cj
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
		aa = aq
		U = c
		V = aw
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
	if ad == 27878784 {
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
	Fn5139(m, A, 27878784)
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
	Fn5140(m, e, 25267674)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	c1 = Fn7656(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	aA = c0
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5099(m, aA, 25387114, y)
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
	if af == 27878784 {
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
		aa = aq
		U = c
		V = p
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
	if ah == 27878784 {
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
	Fn5139(m, L, 27878784)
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
	Fn5140(m, f, 25267674)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	dR = Fn7656(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	aK = dQ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25387114, J)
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
		aZ = ar
		bL = c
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
	a0 = as
	s = bz | by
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
		aa = Y
		U = c
		V = p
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
		em = *(*int32)(unsafe.Add(a, _consts[10]))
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
	eo = Fn4236(m, al, 2, bF)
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
		aa = Z
		U = s
		V = p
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
		eW = *(*int32)(unsafe.Add(a, _consts[10]))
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
	eY = Fn4236(m, an, 2, bT)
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
		aa = a2
		U = s
		V = p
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
	fv = Fn7650(m, ap, aY)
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
func Fn10549(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bU, bV, bW, bX, bY, D, bZ, b0, b1, b2, j, aK, aL, ae, b3 int32
	var b4, b5, b6, b7, b8, b9, f, ca, cb, af, cc, E, c, cd, F, ce int32
	var aM, s, cf, cg, ch, ci, cj, G, ck, cl, cm, cn, H, aN, aO, aP int32
	var co, cp, cq, cr, cs, ct, cu, aQ, cv, cw, ag, aR, aS, aT, aU, aV int32
	var cx, I, cy, aW, J, aX, K, cz, aY, cA, aZ, a0, a1, a2, a3, cB int32
	var ah, ai, cC, a4, aj, cD, cE, cF, cG, cH, cI, cJ, cK, L, cL, cM int32
	var cN, cO, a5, cP, cQ, N, g, cR, cS, a6, cT, ak, cU, al, cV, a7 int32
	var cW, cX, t, u, cY, a8, cZ, v, c0, c1, c2, c3, c4, w, c5, c6 int32
	var c7, c8, c9, h, a9, ba, bb, bc, da, db, dc, dd, de, df, dg, am int32
	var dh, di, x, dj, O, bd, be, bf, bg, an, k, l, ao, dk, bh, dl int32
	var dm, P, dn, do, bi, dp, n, dq, dr, ds, bj, bk, dt, du, dv, dw int32
	var dx, dy, y, dz, dA, dB, bl, dC, i, dD, dE, d, dF, bm, dG, dH int32
	var ap, dI, bn, dJ, Q, dK, bo, dL, dM, dN, dO, dP, R, dQ, dR, dS int32
	var dT, aq, ar, S, bp, dU, dV, dW, dX, dY, dZ, d0, bq, d1, d2, z int32
	var as, at, d3, br, au, d4, d5, bs, d6, d7, d8, d9, ea, eb, ec, T int32
	var ed, ee, ef, bt, eg, av, eh, ei, aw, ej, bu, ek, U, el, A, em int32
	var en, eo, ep, eq, V, er, es, et, eu, W, bv, bw, bx, ev, ew, ex int32
	var ey, ez, eA, eB, by, eC, eD, ax, bz, bA, bB, bC, bD, eE, X, eF int32
	var bE, Y, bF, Z, eG, bG, eH, bH, bI, bJ, bK, bL, eI, ay, az, eJ int32
	var bM, aA, eK, eL, eM, eN, eO, eP, eQ, eR, aa, eS, eT, eU, eV, eW int32
	var bN, aB, eX, aC, eY, bO, eZ, e0, e1, e2, e3, ab, e4, e5, e6, e7 int32
	var aD, aE, aF, bP, e8, e9, fa, fb, fc, fd, fe, bQ, ff, fg, B, aG int32
	var aH, fh, bR, aI, fi, fj, fk, fl, fm, fn, fo, fp, fq, ac, fr, fs int32
	var ft, fu, fv, fw, e, fx, bS, fy, fz, aJ, fA, bT, fB, fC, fD, o int32
	var p, q, r, fE, fF, fG, fH, fI, fJ, ad, fK, fL, fM int32
	var fN, fO, fP, fQ int64
	_ = fi
	C = 0
	bU = m.G1
	if bU == 2 {
		goto s
	}
	j = l0
	aK = C
	aL = C
	ae = C
t:
	b3 = m.G1
	if b3 == 2 {
		goto u
	}
	f = C
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	E = aK
	c = aL
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	F = E
z:
	ce = m.G1
	aM = 0
	if base.B2i32(ce == aM)|base.B2i32(f == aM) != 0 {
		goto A
	}
B:
	a5 = F
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	N = a5
	g = ae
E:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	ak = N
G:
	cU = m.G1
	if cU != 0 {
		goto H
	}
	al = base.B2i32(ak == 0)
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	t = j
	u = al
K:
	cY = m.G1
	if t != 0 {
		goto L
	}
	a8 = 1
M:
	if a8 != 0 {
		goto N
	}
	bN = t
	aB = u
O:
	eX = m.G1
	if eX != 0 {
		goto P
	}
	aC = c + 16
Q:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
b:
	fv = m.G1
	if fv == 0 {
		goto S
	}
c:
	fC = m.G1
	if fC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = bZ
	aK = b2
	aL = b0
	ae = b1
	goto t
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = r
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = q
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 16
	m.StepsLeft = b
	return 0
u:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	f = b9
	goto v
w:
	cb = m.G0
	af = cb - 32
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 0
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	E = cc
	c = af
	goto x
y:
	if E != 0 {
		a5 = E
		goto C
	}
	F = c + 12
	goto z
A:
	s = 0
	cf = m.G1
	if cf == 2 {
		goto U
	}
	H = F
	aN = s
	aO = s
	aP = s
V:
	co = m.G1
	if co == 2 {
		goto W
	}
	aQ = s
X:
	cv = m.G1
	if cv == 0 {
		goto Y
	}
	aW = s
	J = aN
	aX = aO
	K = aP
Z:
	cz = m.G1
	if cz == 0 {
		goto aa
	}
	ai = aX
ab:
	cC = m.G1
	a4 = 0
	if base.B2i32(cC == a4)|base.B2i32(aQ == a4) != 0 {
		goto ac
	}
d:
	cE = m.G1
	if cE == 0 {
		goto ad
	}
e:
	cO = m.G1
	if cO == 1 {
		o = j
		p = F
		q = ae
		r = 0
		goto a
	}
	goto B
U:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = ck
	aN = cn
	aO = cl
	aP = cm
	goto V
ae:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aj
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto e
W:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aQ = cu
	goto X
Y:
	cw = m.G0
	ag = cw - 16
	m.G0 = ag
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	if aS != 0 {
		I = aS
		goto f
	}
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if aV == aU {
		I = aU
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	I = cx
f:
	cy = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	aW = base.B2i32(I != cy)
	J = ag
	aX = I
	K = aR
	goto Z
aa:
	if aW == 0 {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a0 != 0 {
		ah = a0
		goto g
	}
	m.StepsLeft = b - 1
	a1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		ah = a2
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	ah = cB
g:
	ai = ah
	goto ab
af:
	aY = K + 48
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cA + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	goto d
ac:
	aj = 0
	m.StepsLeft = b - 1
	Fn11518(m, ai, K, aj, aj, H)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ae
	}
	goto d
ad:
	m.G0 = J + 16
	goto e
D:
	cQ = *(*int32)(unsafe.Add(a, _consts[71]))
	N = cQ
	g = c + 28
	goto E
F:
	m.StepsLeft = b - 1
	cS = Fn9464(m, N, j, g)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cT = m.G1
	if cT == a6 {
		o = j
		p = N
		q = g
		r = a6
		goto a
	}
	ak = cS
	goto G
H:
	al = ak
	goto I
J:
	if al != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	if cW != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	t = cX
	u = a7
	goto K
L:
	a8 = cY
	goto M
N:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
	i = t
ah:
	dD = m.G1
	if dD == 0 {
		goto ai
	}
	Q = u
aj:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 3) != 0 {
		goto ak
	}
	av = Q
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
	U = i
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto ao
	}
ap:
	eW = m.G1
	if eW == 0 {
		goto b
	}
	bN = U
	aB = av
	goto O
ag:
	v = 0
	c0 = m.G1
	if c0 == 2 {
		goto aq
	}
	h = u
	a9 = v
	ba = v
	bb = v
	bc = v
ar:
	da = m.G1
	if da == 2 {
		goto as
	}
	am = v
at:
	dh = m.G1
	if dh == 0 {
		goto au
	}
	an = a9
	k = ba
	l = bb
	ao = bc
av:
	dk = m.G1
	bh = 0
	if base.B2i32(dk == bh)|base.B2i32(am == bh) != 0 {
		goto aw
	}
	P = ao
ax:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(am == 1) != 0 {
		goto ay
	}
	n = an
az:
	dq = m.G1
	if dq == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dC = m.G1
	if dC == 1 {
		o = t
		p = u
		q = g
		r = 2
		goto a
	}
	i = bl
	goto ah
aq:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = c5
	a9 = c9
	ba = c6
	bb = c7
	bc = c8
	goto ar
i:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bk
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bj
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	bl = 0
	goto h
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	am = dg
	goto at
au:
	di = m.G0
	x = di - 32
	m.G0 = x
	dj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dj
	fN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fO
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bd = int32(12) << (uint(O) % 32)
	if 5 <= uint32(O) {
		goto aB
	}
	bf = O
	bg = 0
aC:
	an = bf
	k = x
	l = int32(int64(bg) + int64(bd))
	ao = bd
	goto av
aB:
	be = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[72])))
	bf = be
	bg = be << 2
	goto aC
aw:
	m.StepsLeft = b - 1
	dl = Fn5838(m, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		bj = ao
		bk = 0
		goto i
	}
	P = dl
	goto ax
ay:
	m.StepsLeft = b - 1
	do = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dp = m.G1
	if dp == bi {
		bj = P
		bk = bi
		goto i
	}
	n = do
	goto az
aA:
	if l == 0 {
		goto j
	}
	if l == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h+20)))
	base.MemoryCopy(m, P, dr, l)
j:
	ds = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ds
	fP = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = fQ
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	m.G0 = k + 32
	bl = n
	goto h
ai:
	dE = *(*int32)(unsafe.Add(a, _consts[5]))
	if dE == 0 {
		goto aD
	}
aE:
	Q = c + 16
	goto aj
aD:
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	dF = *(*int32)(unsafe.Add(a, uint32(d+184)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if dF != bm {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+188)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dG != dH {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10133(m, d, bm)
	a = m.M
	b = m.StepsLeft
k:
	ap = d + 48
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = dI - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dJ == 0 {
		goto aF
	}
aG:
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto aG
ak:
	bo = 0
	dL = m.G1
	if dL == 2 {
		goto aH
	}
	aq = i
	ar = 4934
	S = Q
	bp = bo
aI:
	dU = m.G1
	if dU == 2 {
		goto aJ
	}
	bq = bo
aK:
	d1 = m.G1
	if d1 == 0 {
		goto aL
	}
	as = ar
	at = bp
aM:
	d3 = m.G1
	br = 0
	if base.B2i32(d3 == br)|base.B2i32(bq == br) != 0 {
		goto aN
	}
	bs = S
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eg = m.G1
	if eg == 1 {
		o = i
		p = Q
		q = g
		r = 3
		goto a
	}
	av = bt
	goto al
aH:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(R)))
	dR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aq = dQ
	ar = dR
	S = dS
	bp = dT
	goto aI
aQ:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = au
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bt = 0
	goto l
aJ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bq = d0
	goto aK
aL:
	d2 = m.G0
	z = d2 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ar
	as = z + 8
	at = z
	goto aM
aN:
	au = 0
	m.StepsLeft = b - 1
	d4 = Fn9484(m, aq, 4482, au, as, au)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aQ
	}
	bs = d4
	goto aO
aP:
	m.G0 = at + 16
	bt = bs
	goto l
am:
	ei = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(aw) {
		goto aR
	}
	bu = 0
aS:
	m.StepsLeft = b - 1
	Fn5863(m, ei, int32(int64(bu)+int64(int32(12)<<(uint(aw)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, i, 24)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, _consts[5]))
	if ek != 0 {
		goto c
	}
	U = c + 12
	goto an
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(aw<<3)+uint32(_consts[72])))
	bu = ej << 2
	goto aS
ao:
	A = 0
	em = m.G1
	if em == 2 {
		goto aT
	}
	W = U
	bv = A
	bw = A
	bx = A
aU:
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	by = A
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	bE = A
	Y = bv
	bF = bw
	Z = bx
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	az = bF
a0:
	eJ = m.G1
	bM = 0
	if base.B2i32(eJ == bM)|base.B2i32(by == bM) != 0 {
		goto a1
	}
m:
	eL = m.G1
	if eL == 0 {
		goto a2
	}
n:
	eV = m.G1
	if eV == 1 {
		o = U
		p = av
		q = g
		r = 4
		goto a
	}
	goto ap
aT:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	es = *(*int32)(unsafe.Add(a, uint32(V)+4))
	et = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = er
	bv = eu
	bw = es
	bx = et
	goto aU
a3:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = aA
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	goto n
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	by = eB
	goto aW
aX:
	eD = m.G0
	ax = eD - 16
	m.G0 = ax
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	if bA != 0 {
		X = bA
		goto o
	}
	m.StepsLeft = b - 1
	bB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		X = bC
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	X = eE
o:
	eF = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	bE = base.B2i32(X != eF)
	Y = ax
	bF = X
	Z = bz
	goto aY
aZ:
	if bE == 0 {
		goto a4
	}
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	if bI != 0 {
		ay = bI
		goto p
	}
	m.StepsLeft = b - 1
	bJ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		ay = bK
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	ay = eI
p:
	az = ay
	goto a0
a4:
	bG = Z + 48
	eH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = eH + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	goto m
a1:
	aA = 0
	m.StepsLeft = b - 1
	Fn11518(m, az, Z, aA, aA, W)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto a3
	}
	goto m
a2:
	m.G0 = Y + 16
	goto n
P:
	aC = bN
	goto Q
R:
	bO = 0
	eZ = m.G1
	if eZ == 2 {
		goto a5
	}
	aD = aB
	aE = 4934
	aF = aC
	bP = bO
a6:
	e8 = m.G1
	if e8 == 2 {
		goto a7
	}
	bQ = bO
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	aG = aE
	aH = bP
ba:
	fh = m.G1
	bR = 0
	if base.B2i32(fh == bR)|base.B2i32(bQ == bR) != 0 {
		goto bb
	}
bc:
	fk = m.G1
	if fk == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fu = m.G1
	if fu == 1 {
		o = aC
		p = aB
		q = g
		r = 5
		goto a
	}
	goto b
a5:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aD = e4
	aE = e5
	aF = e6
	bP = e7
	goto a6
be:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aI
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto q
a7:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bQ = fe
	goto a8
a9:
	fg = m.G0
	B = fg - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	aG = B + 8
	aH = B
	goto ba
bb:
	aI = 0
	m.StepsLeft = b - 1
	fi = Fn9484(m, aD, 4482, aI, aG, aI)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto be
	}
	goto bc
bd:
	m.G0 = aH + 16
	goto q
S:
	fw = *(*int32)(unsafe.Add(a, _consts[5]))
	if fw != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	fx = *(*int32)(unsafe.Add(a, uint32(e+184)))
	bS = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if fx != bS {
		goto r
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e+188)))
	fz = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if fy != fz {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10133(m, e, bS)
	a = m.M
	b = m.StepsLeft
r:
	aJ = e + 48
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bT = fA - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bT
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bT
	fB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fB == 0 {
		goto bf
	}
bg:
	goto c
bf:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto bg
T:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return fD
}
func Fn10723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, aO, c, g, d int32
	var U, V, n, aP, aQ, aR, aS, aT, aU, aV, r, aW, aX, W, A, e int32
	var aY, aZ, s, a0, X, a1, B, C, Y, Z, aa, a2, ab, ac, a3, D int32
	var ad, ae, a4, a5, af, ag, t, E, a6, ah, a7, a8, f, a9, F, ai int32
	var ba, G, H, u, bb, aj, v, w, bc, bd, ak, be, I, bf, bg, al int32
	var J, K, bh, h, x, o, y, am, bi, an, ao, p, ap, aq, ar, bj int32
	var as, at, au, av, L, bk, aw, ax, ay, az, aA, bl, bm, aB, bn, i int32
	var bo, bp, z, N, O, bq, br, bs, aC, j, bt, P, Q, R, S, bu int32
	var bv, bw, bx, by, bz, l, bA, bB, bC int32
	var T, aD int64
	q = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	c = l0
	g = l1
	d = l2
	U = q
	V = q
	n = q
j:
	aP = m.G1
	if aP == 2 {
		goto k
	}
	r = q
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	A = U
	e = V
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	s = A
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	E = s
r:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(r == ah) != 0 {
		goto s
	}
	f = c
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	H = E
	u = n
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	v = f
	w = H
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	I = v
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	J = I
	K = w
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	z = J
	N = K
	O = u
f:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	aC = d
E:
	j = aC
a:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	g = aO
	d = aK
	U = aL
	V = aM
	n = aN
	goto j
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
	m.StepsLeft = b
	return 0
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	r = aV
	goto l
m:
	aX = m.G0
	W = aX - 16
	m.G0 = W
	A = base.B2i32(c == 0)
	e = W
	goto n
o:
	if A != 0 {
		j = d
		goto a
	}
	if c&3 != 0 {
		j = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	s = base.B2i32(aZ&30 != 2)
	goto p
q:
	if s != 0 {
		t = s
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if T == 0 {
		goto G
	}
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad == 0 {
		goto H
	}
	af = ad
I:
	aD = *(*int64)(unsafe.Add(a, uint32(af+8)))
	m.G0 = D + 16
	ag = base.B2i32(base.B2i32(T == aD) == 0)
	if base.B2i32(T == aD) == 0 {
		z = c
		N = ag
		O = n
		goto f
	}
	t = ag
d:
	E = t
	goto r
G:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if X != 0 {
		t = X
		goto d
	}
	a1 = m.G0
	B = 16
	C = a1 - B
	m.G0 = C
	m.StepsLeft = b - 1
	Y = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z+B)))
	ab = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	m.G0 = C + B
	ac = base.B2i32(ab == aa)
	if ab == aa {
		t = ac
		goto d
	}
	z = c
	N = ac
	O = n
	goto f
H:
	m.StepsLeft = b - 1
	ae = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ae
	a4 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	af = a5
	goto I
s:
	m.StepsLeft = b - 1
	a7 = Fn10710(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		P = c
		Q = E
		R = n
		S = 0
		goto c
	}
	f = a7
	goto t
u:
	if f == 0 {
		j = d
		goto a
	}
	if f&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F&31 != 26 {
		goto e
	}
	if F&127002 == 53274 {
		goto e
	}
	if F&131072 != 0 {
		goto J
	}
	ai = 1610612736
K:
	G = ai
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	H = G
	u = base.B2i32(G&67108864 == 0)
	goto v
e:
	ba = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = ba
	goto L
J:
	ai = 1879048193
	goto K
w:
	if u != 0 {
		J = f
		K = H
		goto B
	}
	aj = 12
	v = f + aj
	w = e + aj
	goto x
y:
	m.StepsLeft = b - 1
	bd = Fn9464(m, v, g, w)
	a = m.M
	b = m.StepsLeft
	ak = 1
	be = m.G1
	if be == ak {
		P = v
		Q = w
		R = u
		S = ak
		goto c
	}
	I = bd
	goto z
A:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != 0 {
		goto M
	}
	al = d
N:
	j = al
	goto a
M:
	al = bg
	goto N
C:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(h)
	if 174 < uint32(g) {
		goto O
	}
	x = g
P:
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	y = o + K&524287*20
	am = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if am == 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if uint32(bi) < 10 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[74]))
	ao = an + am<<4 - 16
	if ao == 0 {
		i = h
		goto b
	}
	p = ao
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != ap {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p+4)))
	az = o + bj&524287*20
S:
	aA = 20
	bl = base.I32_div_s(az-o, aA)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o+bl&524287*aA+16))))
	aB = 1
	bn = bm - aB
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(bn)
	i = aB
b:
	if i == 0 {
		j = d
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2+J+12)))
	j = bp
	goto a
O:
	x = int32(uint32(g) >> 4)
	goto P
g:
	au = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if au == 524287 {
		i = h
		goto b
	}
	av = au
	L = y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bk == x {
		az = L
		goto S
	}
	aw = 524287
	ax = o + av&aw*20
	ay = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if ay != aw {
		av = ay
		L = ax
		goto T
	}
	i = h
	goto b
U:
	i = h
	goto b
h:
	at = an + as<<4 - 16
	if at != 0 {
		p = at
		goto Q
	}
	goto U
R:
	if uint32(x) < uint32(ap) {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ar != 0 {
		as = ar
		goto h
	}
	i = h
	goto b
V:
	aq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aq == 0 {
		i = h
		goto b
	}
	as = aq
	goto h
D:
	m.StepsLeft = b - 1
	br = Fn10724(m, z, g, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		P = z
		Q = N
		R = O
		S = 2
		goto c
	}
	aC = br
	goto E
F:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
}
func Fn10990(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aJ, aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var i, ab, ac, ad, F, G, H, I, J, aX, aY, aZ, a0, a1, a2, a3 int32
	var p, a4, a5, ae, a6, a7, q, r, f, a8, s, a9, af, j, ba, bb int32
	var bc, bd, be, t, bf, bg, bh, bi, u, ag, ah, ai, bj, bk, bl, bm int32
	var bn, bo, bp, aj, bq, br, K, ak, al, am, an, ao, bs, v, bt, ap int32
	var w, aq, x, bu, ar, bv, as, at, au, av, aw, bw, L, N, bx, ax int32
	var O, by, bz, bA, bB, bC, bD, bE, bF, y, bG, bH, bI, bJ, ay, bK int32
	var z, az, bL, bM, k, bN, aA, aB, aC, bO, h, A, B, l, C, n int32
	var D, bP, aD, o, bQ, bR, aE, bS, P, bT, bU, aF, E, aG, Q, bV int32
	var R, bW, bX, bY, bZ, b0, g, b1, aH, b2, b3, S, b4, aI, b5, T int32
	var U, V, W, X, Y, Z, aa, b6, b7, b8, b9, ca, cb, e, cc, cd int32
	var ce int32
	c = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	i = l0
	ab = c
	ac = c
	ad = c
	F = c
	G = c
	H = c
	I = c
	J = c
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	p = c
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	q = ab
	r = ac
	f = ad
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	s = q
o:
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(p == af) != 0 {
		goto p
	}
q:
	ay = s
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	h = ay
	A = r
	B = F
	l = G
	C = H
	n = I
	D = J
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	o = B
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	P = l
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aF = h
z:
	E = aF
	aG = o
	Q = P
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	R = A
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
E:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
a:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 36
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aO
	ab = aW
	ac = aP
	ad = aQ
	F = aR
	G = aV
	H = aS
	I = aT
	J = aU
	goto i
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 36
	m.StepsLeft = b
	return
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	p = a3
	goto k
l:
	a5 = m.G0
	ae = a5 - 16
	m.G0 = ae
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	q = a7
	r = a6
	f = ae
	goto m
n:
	if q != 0 {
		ay = q
		goto r
	}
	s = f + 12
	goto o
p:
	j = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	u = s
	ag = j
	ah = j
	ai = j
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	aj = j
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	ap = j
	w = ag
	aq = ah
	x = ai
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	N = aq
P:
	bx = m.G1
	ax = 0
	if base.B2i32(bx == ax)|base.B2i32(aj == ax) != 0 {
		goto Q
	}
c:
	bz = m.G1
	if bz == 0 {
		goto R
	}
d:
	bJ = m.G1
	if bJ == 1 {
		T = s
		U = r
		V = F
		W = G
		X = H
		Y = I
		Z = J
		aa = 0
		goto b
	}
	goto q
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bf
	ag = bi
	ah = bg
	ai = bh
	goto J
S:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = O
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	goto d
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aj = bp
	goto L
M:
	br = m.G0
	K = br - 16
	m.G0 = K
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if al != 0 {
		v = al
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if ao == an {
		v = an
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	v = bs
e:
	bt = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	ap = base.B2i32(v != bt)
	w = K
	aq = v
	x = ak
	goto N
O:
	if ap == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if at != 0 {
		L = at
		goto f
	}
	m.StepsLeft = b - 1
	au = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		L = av
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	L = bw
f:
	N = L
	goto P
T:
	ar = x + 48
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bv + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	goto c
Q:
	O = 0
	m.StepsLeft = b - 1
	Fn11518(m, N, x, O, O, u)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto S
	}
	goto c
R:
	m.G0 = w + 16
	goto d
s:
	z = *(*int32)(unsafe.Add(a, uint32(r+716)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	az = z + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if bL&1 == 0 {
		goto U
	}
	k = az
V:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = k + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = k + 8
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aB
	A = k
	B = base.B2i32(aB != bO)
	l = bN
	C = z
	n = aA
	D = aC
	goto t
U:
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	k = bM
	goto V
u:
	if B != 0 {
		E = h
		aG = B
		Q = l
		goto A
	}
	if h != 0 {
		goto W
	}
	aD = 16
X:
	o = aD
	goto v
W:
	aD = h << 1
	goto X
w:
	m.StepsLeft = b - 1
	bR = Fn5861(m, l, o, 4, h)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bS = m.G1
	if bS == aE {
		T = h
		U = A
		V = o
		W = l
		X = C
		Y = n
		Z = D
		aa = aE
		goto b
	}
	P = bR
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = bU
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(Q+E<<2))) = i
	R = base.B2i32(i == 0)
	goto C
D:
	if R != 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5669(m, C, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		T = E
		U = R
		V = aG
		W = Q
		X = C
		Y = n
		Z = D
		aa = 2
		goto b
	}
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 8
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if b0 == 0 {
		goto Y
	}
Z:
	m.G0 = f + 16
	goto H
Y:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	b1 = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aH = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if b1 != aH {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+188)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if b2 != b3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10133(m, g, aH)
	a = m.M
	b = m.StepsLeft
g:
	S = g + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aI
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aI
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b5 == 0 {
		goto aa
	}
ab:
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn11266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bM, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, bW, aN, c, J int32
	var aO, q, r, bX, bY, bZ, b0, b1, b2, b3, k, b4, b5, aP, K, l int32
	var b6, A, b7, aQ, b8, aR, aS, b9, ca, cb, cc, cd, ce, cf, aT, cg int32
	var ch, ci, cj, ck, cl, cm, aU, cn, co, L, cp, aV, cq, cr, al, cs int32
	var ct, cu, cv, cw, cx, aW, cy, cz, cA, cB, cC, aX, cD, am, cE, an int32
	var cF, N, cG, cH, cI, cJ, cK, O, cL, cM, cN, cO, n, aY, aZ, a0 int32
	var cP, cQ, cR, cS, cT, cU, cV, P, cW, a1, cX, Q, cY, cZ, a2, R int32
	var s, S, c0, a3, c1, c2, o, c3, T, c4, c5, a4, c6, c7, c8, c9 int32
	var da, a5, db, ao, ap, aq, dc, dd, de, df, dg, dh, U, di, dj, dk int32
	var a6, a7, dl, ar, dm, V, dn, a8, as, at, a9, do, ba, d, f, g int32
	var dp, dq, dr, ds, dt, du, dv, dw, W, dx, dy, dz, dA, dB, dC, dD int32
	var dE, bb, dF, dG, bc, dH, dI, dJ, dK, dL, dM, bd, dN, dO, dP, dQ int32
	var dR, be, dS, h, dT, dU, bf, bg, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var X, d3, d4, d5, d6, d7, d8, d9, ea, bh, eb, ec, bi, ed, ee, ef int32
	var eg, eh, ei, bj, ej, ek, el, em, en, bk, eo, e, ep, eq, er, Y int32
	var es, et, eu, ev, ew, B, ex, ey, ez, eA, eB, i, C, au, av, aw int32
	var eC, eD, eE, eF, eG, eH, eI, Z, eJ, aa, eK, eL, bl, eM, bm, bn int32
	var eN, bo, ab, bp, ac, D, E, eO, bq, eP, eQ, j, eR, eS, ad, br int32
	var ax, eT, eU, bs, eV, bt, ae, bu, bv, bw, eW, eX, eY, ay, az, aA int32
	var aB, aC, eZ, e0, e1, e2, e3, e4, F, e5, e6, e7, bx, e8, by, bz int32
	var bA, e9, bB, bC, bD, aD, af, aE, aF, aG, fa, G, ag, ah, ai, aj int32
	var fb, bE, fc, fd, fe, ff, fg, aH, fh, fi, fj, H, aI, bF, fk, fl int32
	var fm, fn, fo, fp, fq, aJ, fr, fs, ak, bG, ft, bH, bI, fu, fv, fw int32
	var fx, aK, fy, bJ, fz, fA, bK, bL, fB, fC, fD, fE, fF, fG, aL, fH int32
	var fI, fJ, fK, fL, t, u, v, w, x, y, fM, fN, fO, fP, fQ, fR int32
	var z, fS, fT, fU int32
	var aM int64
	I = 0
	bM = m.G1
	if bM == 2 {
		goto o
	}
	aN = l0
	c = l1
	J = l2
	aO = I
	q = I
	r = I
p:
	bX = m.G1
	if bX == 2 {
		goto q
	}
	k = I
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	K = aN
	l = aO
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	A = J
v:
	b7 = m.G1
	if A != 0 {
		goto w
	}
	aQ = 1
x:
	if aQ != 0 {
		goto y
	}
	an = A
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	ar = an
B:
	dm = m.G1
	if dm == 0 {
		aD = c
		af = ar
		aE = l
		aF = q
		aG = r
		goto f
	}
	V = ar
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	d = l
	f = q
	g = r
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	h = V
G:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto H
	}
	bf = base.B2i32(c == 2)
I:
	if bf != 0 {
		goto J
	}
	bg = 1
K:
	if bg != 0 {
		goto L
	}
	bz = c
	bA = h
M:
	e9 = m.G1
	if e9 == 0 {
		goto N
	}
	bD = bz
O:
	aD = bD
	af = bA
	aE = d
	aF = f
	aG = g
f:
	fa = m.G1
	if fa == 0 {
		goto P
	}
	G = aD
	ag = af
	ah = aE
	ai = aF
	aj = aG
b:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	fL = m.G1
	if fL == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = bR
	c = bW
	J = bS
	aO = bT
	q = bU
	r = bV
	goto p
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = y
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 24
	m.StepsLeft = b
	return 0
q:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	k = b3
	goto r
s:
	b5 = m.G0
	aP = b5 - 16
	m.G0 = aP
	K = aP
	l = base.B2i32(J != 2)
	goto t
u:
	if l != 0 {
		V = J
		goto C
	}
	A = base.B2i32(c != 2)
	goto v
w:
	aQ = b7
	goto x
y:
	b8 = m.G1
	aR = 0
	if base.B2i32(b8 == aR)|base.B2i32(k == aR) != 0 {
		goto T
	}
	am = A
U:
	cE = m.G1
	if cE == 0 {
		aD = c
		af = am
		aE = l
		aF = q
		aG = r
		goto f
	}
	an = am
	goto z
T:
	aS = 0
	b9 = m.G1
	if b9 == 2 {
		goto V
	}
	aT = aS
W:
	cg = m.G1
	if cg == 2 {
		goto X
	}
	aU = aS
Y:
	cn = m.G1
	if cn == 0 {
		goto Z
	}
	L = aT
aa:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(aU == aV) != 0 {
		goto ab
	}
	al = L
ac:
	cs = m.G1
	if cs == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		t = c
		u = A
		v = l
		w = q
		x = r
		y = 0
		goto a
	}
	am = aX
	goto U
V:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aT = cf
	goto W
ae:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aW
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = L
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aW
	aX = 0
	goto g
X:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aU = cm
	goto Y
Z:
	co = *(*int32)(unsafe.Add(a, _consts[11]))
	L = co
	goto aa
ab:
	m.StepsLeft = b - 1
	cq = Fn5665(m, L, 8, 40)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ae
	}
	al = cq
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(al+12))) = 2
	aX = al
	goto g
A:
	N = 0
	cG = m.G1
	if cG == 2 {
		goto af
	}
	n = c
	aY = N
	aZ = N
	a0 = N
ag:
	cP = m.G1
	if cP == 2 {
		goto ah
	}
	P = N
ai:
	cW = m.G1
	if cW == 0 {
		goto aj
	}
	R = aY
	s = aZ
	S = a0
ak:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(P == a3) != 0 {
		goto al
	}
	o = R
am:
	c3 = m.G1
	if c3 == 0 {
		goto an
	}
	T = S
ao:
	c4 = m.G1
	if c4 == 0 {
		goto ap
	}
aq:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto ar
	}
c:
	c7 = m.G1
	if c7 == 0 {
		goto as
	}
at:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto au
	}
	a5 = n
av:
	db = m.G1
	if db == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = 1
	dl = m.G1
	if dl == a7 {
		t = c
		u = an
		v = l
		w = q
		x = r
		y = a7
		goto a
	}
	ar = a6
	goto B
af:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	cM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = cL
	aY = cO
	aZ = cM
	a0 = cN
	goto ag
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	a6 = 0
	goto h
ah:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	P = cV
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1&32768 == 0 {
		goto ax
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n+28)))
	Q = cX
ay:
	cY = *(*int32)(unsafe.Add(a, _consts[11]))
	cZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if 4 < uint32(Q) {
		goto i
	}
	if uint32(Q) <= 2 {
		goto i
	}
	a2 = Q<<3 + 20
az:
	R = a2
	s = cZ
	S = cY
	goto ak
ax:
	Q = int32(uint32(a1)>>16) & 15
	goto ay
i:
	a2 = 40
	goto az
al:
	m.StepsLeft = b - 1
	c1 = Fn5665(m, S, 8, R)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ao = R
		ap = S
		aq = 0
		goto d
	}
	o = c1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = s
	T = base.B2i32(s == 0)
	goto ao
ap:
	if T != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5669(m, o, s)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	c6 = m.G1
	if c6 == a4 {
		ao = o
		ap = T
		aq = a4
		goto d
	}
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 0
	goto at
au:
	m.StepsLeft = b - 1
	c9 = Fn6034(m, o, n)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ao = o
		ap = T
		aq = 2
		goto d
	}
	a5 = c9
	goto av
aw:
	a6 = a5
	goto h
D:
	a8 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	as = a8 + 8
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 28
	a9 = at + 32
	do = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(at+4)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	d = as
	f = ba
	g = do
	goto E
F:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	W = V
aB:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto aC
	}
	bb = 0
aD:
	if base.B2i32(dx == 0)|base.B2i32(bb == 0) != 0 {
		goto aE
	}
	bc = W
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		t = c
		u = V
		v = d
		w = f
		x = g
		y = 2
		goto a
	}
	h = be
	goto G
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	W = dw
	goto aB
aH:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bd
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = W
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bd
	be = 0
	goto j
aC:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bb = dE
	goto aD
aE:
	m.StepsLeft = b - 1
	dF = Fn7699(m, W, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aH
	}
	bc = dF
	goto aF
aG:
	be = bc
	goto j
H:
	bf = f
	goto I
J:
	bg = dT
	goto K
L:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 3) != 0 {
		goto aI
	}
	e = c
aJ:
	ep = m.G1
	if ep == 0 {
		goto aK
	}
aL:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(k == 4) != 0 {
		goto aM
	}
	by = h
aN:
	bz = e
	bA = by
	goto M
aI:
	dW = m.G1
	if dW == 2 {
		goto aO
	}
	X = c
aP:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	bh = 0
aR:
	if base.B2i32(d3 == 0)|base.B2i32(bh == 0) != 0 {
		goto aS
	}
	bi = X
aT:
	ed = m.G1
	if ed == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		t = c
		u = h
		v = d
		w = f
		x = g
		y = 3
		goto a
	}
	e = bk
	goto aJ
aO:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	X = d2
	goto aP
aV:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bj
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = X
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bj
	bk = 0
	goto k
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bh = ea
	goto aR
aS:
	m.StepsLeft = b - 1
	eb = Fn7699(m, X, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aV
	}
	bi = eb
	goto aT
aU:
	bk = bi
	goto k
aK:
	if e == 0 {
		G = e
		ag = h
		ah = d
		ai = f
		aj = g
		goto b
	}
	if e&3 != 0 {
		G = e
		ag = h
		ah = d
		ai = f
		aj = g
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq&31 != 8 {
		G = e
		ag = h
		ah = d
		ai = f
		aj = g
		goto b
	}
	goto aL
aM:
	Y = 0
	es = m.G1
	if es == 2 {
		goto aW
	}
	i = e
	C = h
	au = Y
	av = Y
	aw = Y
aX:
	eC = m.G1
	if eC == 2 {
		goto aY
	}
	Z = Y
aZ:
	eJ = m.G1
	if eJ != 0 {
		goto a0
	}
	aa = base.B2i32(au == 0)
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
	ac = aa
	D = av
	E = aw
a3:
	eO = m.G1
	bq = 0
	if base.B2i32(eO == bq)|base.B2i32(Z == bq) != 0 {
		goto a4
	}
	j = ac
a5:
	eR = m.G1
	if eR == 0 {
		goto a6
	}
	ax = D
a7:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(Z == 1) != 0 {
		goto a8
	}
	bt = i
a9:
	ae = bt
	bu = j
	bv = ax
	bw = E
ba:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(Z == 2) != 0 {
		goto bb
	}
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e8 = m.G1
	if e8 == 1 {
		t = e
		u = h
		v = d
		w = f
		x = g
		y = 4
		goto a
	}
	by = bx
	goto aN
aW:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	ey = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = ex
	C = eB
	au = ey
	av = ez
	aw = eA
	goto aX
e:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aC
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	bx = 0
	goto l
aY:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	Z = eI
	goto aZ
a0:
	aa = au
	goto a1
a2:
	if aa != 0 {
		ae = i
		bu = aa
		bv = av
		bw = aw
		goto ba
	}
	eL = *(*int32)(unsafe.Add(a, _consts[11]))
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if bl&32768 == 0 {
		goto be
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bm = eM
bf:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if bn&32768 == 0 {
		goto bg
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bo = eN
bh:
	ab = bm + bo
	if 4 < uint32(ab) {
		goto m
	}
	if uint32(ab) <= 2 {
		goto m
	}
	bp = ab<<3 + 20
bi:
	ac = bp
	D = ab
	E = eL
	goto a3
m:
	bp = 40
	goto bi
be:
	bm = int32(uint32(bl)>>16) & 15
	goto bf
bg:
	bo = int32(uint32(bn)>>16) & 15
	goto bh
a4:
	m.StepsLeft = b - 1
	eP = Fn5665(m, E, 8, ac)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		ay = i
		az = ac
		aA = D
		aB = E
		aC = 0
		goto e
	}
	j = eP
	goto a5
a6:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = 2
	if 5 <= uint32(D) {
		goto bj
	}
	br = D
bk:
	ax = br
	goto a7
bj:
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eS | 32768
	ad = j + 16
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(ad))) = aM
	br = ad
	goto bk
a8:
	m.StepsLeft = b - 1
	eU = Fn6034(m, j, i)
	a = m.M
	b = m.StepsLeft
	bs = 1
	eV = m.G1
	if eV == bs {
		ay = i
		az = j
		aA = ax
		aB = E
		aC = bs
		goto e
	}
	bt = eU
	goto a9
bb:
	m.StepsLeft = b - 1
	Fn6021(m, C, 2953, ae)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		ay = ae
		az = bu
		aA = bv
		aB = bw
		aC = 2
		goto e
	}
	goto bc
bd:
	bx = ae
	goto l
N:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bB+4))) = g
	bC = bB - 28
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	bD = bC
	goto O
P:
	m.G0 = K + 16
	m.StepsLeft = b
	return af
Q:
	bE = 0
	fc = m.G1
	if fc == 2 {
		goto bl
	}
	H = G
	aI = 8
	bF = bE
bm:
	fk = m.G1
	if fk == 2 {
		goto bn
	}
	aJ = bE
bo:
	fr = m.G1
	fs = m.G1
	if fs != 0 {
		goto bp
	}
	ak = base.B2i32(H != 10)
bq:
	if ak != 0 {
		goto br
	}
	bG = 1
bs:
	if bG != 0 {
		goto bt
	}
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
	aK = ak
bw:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aJ == 1) != 0 {
		goto bx
	}
by:
	fA = m.G1
	if fA == 0 {
		goto bz
	}
bA:
	fK = m.G1
	if fK == 1 {
		t = G
		u = ag
		v = ah
		w = ai
		x = aj
		y = 5
		goto a
	}
	goto R
bl:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	fi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	H = fh
	aI = fi
	bF = fj
	goto bm
n:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bL
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = H
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bK
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 12
	goto bA
bn:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aJ = fq
	goto bo
bp:
	ak = bF
	goto bq
br:
	bG = fr
	goto bs
bt:
	ft = m.G1
	bH = 0
	if base.B2i32(ft == bH)|base.B2i32(aJ == bH) != 0 {
		goto bB
	}
bC:
	fv = m.G1
	if fv == 0 {
		goto bD
	}
	goto bu
bB:
	bI = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, bI)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		bK = ak
		bL = bI
		goto n
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	fx = Fn5143(m, H)
	a = m.M
	b = m.StepsLeft
	aK = fx
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5142(m, H, aK, aI)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	fz = m.G1
	if fz == bJ {
		bK = aK
		bL = bJ
		goto n
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, u, ag, ah, v, w, x, y, g, z int32
	var ai, e, i, aj, j, A, B, C, k, l, c, D, n, o, f, ak int32
	var al, am, an, p, E, F, G, d, H, q, I, J, r, K, L, s int32
	var N, O, ao, P, Q, ap, aq, ar, as, at, au, av, R, aw, ax, ay int32
	var az, aA, aB, aC, S, aD, aE, T, U, t, aF, V, W, aG, aH, aI int32
	var aJ, aK, aL, aM, X, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY int32
	var Y, h int64
	Z = m.G1
	if Z == 2 {
		goto b
	}
	u = 0
c:
	ag = m.G1
	if ag == 0 {
		goto d
	}
e:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(u == P) != 0 {
		goto f
	}
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	m.StepsLeft = b
	return 0
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = af
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	x = *(*int32)(unsafe.Add(a, uint32(w+v)))
	y = 16
	g = *(*int32)(unsafe.Add(a, uint32(x+y)))
	Y = *(*int64)(unsafe.Add(a, uint32(g+y)))
	z = base.I32_wrap_i64(Y)
	if z&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(Y)>>40)) & 255
k:
	i = 8
	aj = *(*int32)(unsafe.Add(a, uint32(x+i)))
	j = 4
	A = l1 + j
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	k = 2
	l = B - C<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = l - j
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	D = 28
	n = c - D
	o = *(*int32)(unsafe.Add(a, uint32(g+i)))
	f = o<<(uint(k)%32) + l
	ak = *(*int32)(unsafe.Add(a, uint32(g+j)))
	if uint32(f+ak<<(uint(k)%32)+D) < uint32(n) {
		goto l
	}
	goto e
j:
	ai = *(*int32)(unsafe.Add(a, uint32(z+4)))
	e = ai
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	p = o - e
	if p <= 0 {
		goto a
	}
	E = p & 7
	if uint32(e-o) <= 4294967288 {
		goto m
	}
	I = 0
n:
	J = 2
	r = B + (e<<2 + I<<(uint(J)%32) - C<<(uint(J)%32))
	K = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	L = K - 1
	if L != 0 {
		r = r + 4
		K = L
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	s = 8
	N = f + s
	*(*int32)(unsafe.Add(a, uint32(N))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = al
	*(*int64)(unsafe.Add(a, uint32(c-s))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	O = 12
	*(*int32)(unsafe.Add(a, uint32(c-O))) = N
	*(*int32)(unsafe.Add(a, uint32(c-20))) = aj
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + O
	*(*int32)(unsafe.Add(a, uint32(c-16))) = am
	*(*int32)(unsafe.Add(a, uint32(l0+s))) = n
	m.StepsLeft = b
	return 10
m:
	F = 0
	G = F
	d = l + e<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d+H))) = h
	q = G - H
	if F-p&2147483640 != q {
		G = q
		d = d + 32
		goto p
	}
	if E == 0 {
		goto a
	}
	I = 0 - q
	goto n
f:
	Q = 0
	ap = m.G1
	if ap == 2 {
		goto q
	}
	R = Q
r:
	aw = m.G1
	if aw == 2 {
		goto s
	}
	S = Q
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	t = R
v:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(S == V) != 0 {
		goto w
	}
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 1 {
		goto i
	}
	goto g
q:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	R = av
	goto r
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + X
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = t
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + X
	goto z
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	S = aC
	goto t
u:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto v
w:
	W = 1
	m.StepsLeft = b - 1
	Fn10873(m, t, W)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == W {
		goto A
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aT, aU, aV, aW, aX, q, aY, aZ, a0, a1, a2, c, h, r, aj int32
	var R, a3, a4, a5, a6, a7, a8, a9, i, ba, B, bb, C, d, ak, S int32
	var s, al, bc, bd, am, an, ao, T, U, D, be, ap, bf, bg, bh, bi int32
	var bj, bk, bl, E, bm, bn, bo, bp, bq, br, bs, bt, aq, t, bu, bv int32
	var ar, bw, bx, by, bz, bA, bB, as, bC, bD, bE, bF, bG, at, bH, F int32
	var bI, bJ, bK, bL, G, u, bM, bN, H, bO, bP, au, bQ, V, bR, W int32
	var X, Y, bS, bT, bU, bV, bW, bX, bY, bZ, I, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, av, v, b8, b9, aw, ca, cb, cc, cd, ce, cf, ax, cg int32
	var ch, ci, cj, ck, ay, cl, az, J, j, K, cm, cn, co, cp, cq, cr int32
	var Z, cs, ct, cu, L, aa, ab, cv, cw, cx, cy, cz, cA, cB, ac, cC int32
	var aA, cD, cE, cF, aB, cG, cH, aC, cI, cJ, cK, cL, cM, cN, ad, cO int32
	var cP, cQ, cR, cS, ae, cT, cU, cV, cW, cX, N, cY, cZ, c0, c1, e int32
	var f, af, ag, c2, c3, c4, c5, c6, c7, c8, k, c9, aD, da, db, g int32
	var dc, dd, aE, aF, de, df, aG, dg, dh, di, dj, aH, dk, O, dl, dm int32
	var dn, ah, do, dp, dq, dr, w, x, y, z, ds, dt, du, dv, dw, dx int32
	var P, dy, dz, dA, dB, dC, aI, aJ, aK, dD, aL, dE, dF, dG, dH, dI int32
	var dJ, dK, aM, dL, dM, dN, dO, dP, dQ, dR, aN, dS, dT, aO, aP, ai int32
	var dU, aQ, aR, dV, dW, dX, dY, dZ, d0, d1, aS, d2, d3, d4, d5, d6 int32
	var d7, d8, l, n, o, p, d9, ea, eb, ec, ed, ee, A, ef, eg, eh int32
	_, _, _, _ = bP, cF, df, dp
	Q = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	c = l0
	h = l1
	r = l3
	aj = Q
	R = Q
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	i = Q
k:
	ba = m.G1
	if ba != 0 {
		goto l
	}
	B = base.B2i32(h == 0)
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	T = h
	U = B
	D = R
o:
	be = m.G1
	ap = 0
	if base.B2i32(be == ap)|base.B2i32(i == ap) != 0 {
		goto p
	}
	F = U
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	G = T
	u = D
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	H = G
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	V = H
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	W = V
	X = F
	Y = u
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	az = X
B:
	J = W
	j = az
	K = Y
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	aI = J
	aJ = j
	aK = K
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto J
	}
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c = aY
	h = aZ
	r = a0
	aj = a1
	R = a2
	goto i
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = p
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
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
	i = a9
	goto k
l:
	B = aj
	goto m
n:
	if B != 0 {
		W = h
		X = B
		Y = R
		goto z
	}
	C = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = 28
	S = d - ak
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(S) <= uint32(s+ak) {
		aI = h
		aJ = d
		aK = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = l2
	al = 4
	*(*int64)(unsafe.Add(a, uint32(s+al))) = 8762034562910912512
	bc = *(*int32)(unsafe.Add(a, uint32(h+al)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	am = 8
	*(*int64)(unsafe.Add(a, uint32(d-am))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-20))) = h
	*(*int32)(unsafe.Add(a, uint32(d-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	an = 12
	*(*int32)(unsafe.Add(a, uint32(d-an))) = s + am
	ao = d - 24
	*(*int32)(unsafe.Add(a, uint32(ao))) = s + an
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	T = ao
	U = d
	D = C
	goto o
p:
	bf = m.G1
	if bf == 2 {
		goto M
	}
	E = c
N:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto O
	}
	aq = 0
P:
	if base.B2i32(bm == 0)|base.B2i32(aq == 0) != 0 {
		goto Q
	}
	ar = E
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		l = T
		n = U
		o = D
		p = 0
		goto a
	}
	F = at
	goto q
M:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	E = bl
	goto N
T:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = t
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + as
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + as
	at = 0
	goto d
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aq = bt
	goto P
Q:
	t = 0
	m.StepsLeft = b - 1
	bu = Fn11468(m, E, t, -1, t, t, t)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto T
	}
	ar = bu
	goto R
S:
	at = ar
	goto d
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = base.B2i32(bK&(bL^-1) == 0)
	u = bJ
	goto s
t:
	if G != 0 {
		V = G
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	H = bN
	goto u
v:
	m.StepsLeft = b - 1
	bP = Fn10111(m, H, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bQ = m.G1
	if bQ == au {
		l = H
		n = F
		o = u
		p = au
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u + 28
	J = V
	j = F
	K = u
	goto C
A:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	I = c
V:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	av = 0
X:
	if base.B2i32(b0 == 0)|base.B2i32(av == 0) != 0 {
		goto Y
	}
	aw = I
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cl = m.G1
	if cl == 1 {
		l = W
		n = X
		o = Y
		p = 2
		goto a
	}
	az = ay
	goto B
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	I = bZ
	goto V
ab:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + ax
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = I
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + ax
	ay = 0
	goto e
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	av = b7
	goto X
Y:
	v = 0
	m.StepsLeft = b - 1
	b8 = Fn11468(m, I, v, -1, v, v, v)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ab
	}
	aw = b8
	goto Z
aa:
	ay = aw
	goto e
D:
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	L = r
	aa = 3553
	ab = j
ad:
	cv = m.G1
	if cv == 2 {
		goto ae
	}
	ac = 0
af:
	cC = m.G1
	aA = 0
	if base.B2i32(cC == aA)|base.B2i32(ac == aA) != 0 {
		goto ag
	}
ah:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ac == 1) != 0 {
		goto ai
	}
aj:
	cH = m.G1
	if cH == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = J
		n = j
		o = K
		p = 3
		goto a
	}
	goto E
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	L = cs
	aa = ct
	ab = cu
	goto ad
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = L
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	goto f
ae:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ac = cB
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10739(m, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aC = 0
		goto g
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	cF = Fn10743(m, L, aa, ab)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cG = m.G1
	if cG == aB {
		aC = aB
		goto g
	}
	goto aj
F:
	ae = 0
	cT = m.G1
	if cT == 2 {
		goto ak
	}
	e = r
	f = j
	af = ae
	ag = ae
al:
	c2 = m.G1
	if c2 == 2 {
		goto am
	}
	k = ae
an:
	c9 = m.G1
	aD = 0
	if base.B2i32(c9 == aD)|base.B2i32(k == aD) != 0 {
		goto ao
	}
	g = af
ap:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aq
	}
	aE = base.B2i32(g&-3 == 0)
ar:
	if aE != 0 {
		goto as
	}
	aF = 1
at:
	if aF != 0 {
		goto au
	}
	O = e
av:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(k == 3) != 0 {
		goto aw
	}
	ah = f
ax:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(k == 4) != 0 {
		goto ay
	}
az:
	dr = m.G1
	if dr == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dB = m.G1
	if dB == 1 {
		l = J
		n = j
		o = K
		p = 4
		goto a
	}
	goto G
ak:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = cY
	f = c1
	af = cZ
	ag = c0
	goto al
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = z
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(P))) = w
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ag
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	goto c
am:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto an
ao:
	m.StepsLeft = b - 1
	da = Fn11474(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		w = e
		x = f
		y = af
		z = 0
		goto b
	}
	g = da
	goto ap
aq:
	aE = ag
	goto ar
as:
	aF = dc
	goto at
au:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 1) != 0 {
		goto aA
	}
aB:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 2) != 0 {
		goto aC
	}
	aH = e
aD:
	dk = m.G1
	if dk == 0 {
		goto c
	}
	O = aH
	goto av
aA:
	m.StepsLeft = b - 1
	df = Fn10742(m, e, 3537, g)
	a = m.M
	b = m.StepsLeft
	aG = 1
	dg = m.G1
	if dg == aG {
		w = e
		x = f
		y = g
		z = aG
		goto b
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	di = Fn10742(m, e, 3553, g)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		w = e
		x = f
		y = g
		z = 2
		goto b
	}
	aH = di
	goto aD
aw:
	m.StepsLeft = b - 1
	dm = Fn5151(m, f)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		w = O
		x = f
		y = g
		z = 3
		goto b
	}
	ah = dm
	goto ax
ay:
	m.StepsLeft = b - 1
	dp = Fn10742(m, O, 3537, ah)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		w = O
		x = ah
		y = g
		z = 4
		goto b
	}
	goto az
H:
	m.StepsLeft = b
	return r
J:
	aL = 0
	dE = m.G1
	if dE == 2 {
		goto aE
	}
	aM = aL
aF:
	dL = m.G1
	if dL == 2 {
		goto aG
	}
	aN = aL
aH:
	dS = m.G1
	if dS == 0 {
		goto aI
	}
	ai = aM
aJ:
	dU = m.G1
	aQ = 0
	if base.B2i32(dU == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aK
	}
aL:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
aN:
	d7 = m.G1
	if d7 == 1 {
		l = aI
		n = aJ
		o = aK
		p = 5
		goto a
	}
	goto K
aE:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aM = dK
	goto aF
aO:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + aS
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ai
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + aS
	goto aN
aG:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aN = dR
	goto aH
aI:
	dT = m.G0
	aO = dT - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	ai = aP
	goto aJ
aK:
	aR = 1
	m.StepsLeft = b - 1
	Fn10873(m, ai, aR)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == aR {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, aG, c, V, l int32
	var W, n, o, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, N, h, p int32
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
	W = e
	n = e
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
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aB
	V = aG
	l = aC
	W = aD
	n = aF
	o = aE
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
	Z = base.B2i32(r == 27884040)
	if r == 27884040 {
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
	Fn5139(m, A, 27884040)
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
	bh = Fn4026(m, T, E)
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
	by = Fn11471(m, j)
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
	bB = Fn4046(m, i, G)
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
	Fn5140(m, t, 25281075)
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
func Fn12024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, av, aw, J int32
	var h, i, q, y, K, L, N, ax, ay, az, aA, aB, aC, aD, d, aE int32
	var T, aF, aG, r, aH, aI, aJ, s, t, aK, aL, U, aM, e, aN, aO int32
	var aP, aQ, aR, z, aS, V, W, c, O, P, Q, aT, aU, aV, x, aW int32
	var aX, aY, R, X, A, Y, aZ, Z, B, aa, a0, S, ab, C, ac, a1 int32
	var ad, D, ae, a2, af, E, ag, a3, ah, F, ai, a4, a5, a6, u, v int32
	var a7, a8, a9, f, ba, bb, bc, bd, be, G, bf, aj, bg, H, I, bh int32
	var j, k, l, n, o, bi, bj, bk, bl, bm, bn, p, bo, bp, bq int32
	w = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	J = l0
	h = l1
	i = l2
	q = l3
	y = w
	K = w
	L = w
	N = w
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
	r = L
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	s = K
	t = N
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
	O = z
	P = W
	Q = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 4) != 0 {
		goto t
	}
	x = P
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	u = O
	v = Q
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 5) != 0 {
		goto x
	}
	f = c
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 6) != 0 {
		goto z
	}
A:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 7) != 0 {
		goto B
	}
	G = u
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
E:
	H = f
	I = G
b:
	bh = m.G1
	if bh == 0 {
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
	J = ap
	h = aw
	i = aq
	q = ar
	y = as
	K = at
	L = au
	N = av
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = o
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = n
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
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
	aF = Fn12306(m, i, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		j = y
		k = K
		l = L
		n = N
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
	aL = Fn5838(m, 576)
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
	Fn12008(m, h, e, s, t, q)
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
	aQ = Fn12016(m, e)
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
		H = e
		I = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if V != 0 {
		H = e
		I = z
		goto b
	}
	W = V
	goto r
t:
	m.StepsLeft = b - 1
	aU = Fn12306(m, i, q)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		j = c
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	x = aU
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(c+432)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+428)))
	m.StepsLeft = b - 1
	Fn5863(m, aX, aY)
	a = m.M
	b = m.StepsLeft
	R = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if X != 0 {
		goto G
	}
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Z != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	S = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if ab != 0 {
		goto K
	}
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ad != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, c, 576)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	u = a5
	v = a6
	goto w
G:
	A = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.StepsLeft = b - 1
	Fn5863(m, A, aZ+12)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		A = Y
		goto S
	}
	goto H
I:
	B = Z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	m.StepsLeft = b - 1
	Fn5863(m, B, a0+12)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		B = aa
		goto T
	}
	goto J
K:
	C = ab
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	m.StepsLeft = b - 1
	Fn5863(m, C, a1+12)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		C = ac
		goto U
	}
	goto L
M:
	D = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	m.StepsLeft = b - 1
	Fn5863(m, D, a2+12)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		D = ae
		goto V
	}
	goto N
O:
	E = af
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	m.StepsLeft = b - 1
	Fn5863(m, E, a3+12)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		E = ag
		goto W
	}
	goto P
Q:
	F = ah
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	m.StepsLeft = b - 1
	Fn5863(m, F, a4+12)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		F = ai
		goto X
	}
	goto R
x:
	m.StepsLeft = b - 1
	a8 = Fn5838(m, 576)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		j = c
		k = u
		l = x
		n = v
		o = 5
		goto a
	}
	f = a8
	goto y
z:
	m.StepsLeft = b - 1
	Fn12008(m, h, f, u, v, q)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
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
	bd = Fn12016(m, f)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		j = f
		k = u
		l = x
		n = v
		o = 7
		goto a
	}
	G = bd
	goto C
D:
	if x != 0 {
		H = f
		I = G
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+260))
	bg = base.B2i32(aj == 0)
	if aj == 0 {
		c = f
		O = G
		P = bg
		Q = v
		goto s
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	m.StepsLeft = b
	return I
}
func Fn12149(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aS, aT, aU, aV, aW, q, aX, aY, aZ, a0, a1, a2, a3, w, x int32
	var ac, K, L, C, y, a4, a5, a6, a7, a8, a9, ba, h, bb, bc, ad int32
	var f, bd, ae, af, be, bf, bg, bh, bi, bj, bk, N, bl, bm, bn, bo int32
	var bp, bq, br, bs, ag, ah, bt, bu, D, bv, bw, bx, by, bz, bA, ai int32
	var bB, bC, bD, bE, bF, aj, bG, c, bH, E, bI, bJ, ak, bK, d, bL int32
	var bM, bN, bO, u, z, r, bP, al, bQ, bR, bS, bT, bU, am, bV, bW int32
	var F, an, bX, O, bY, bZ, b0, b1, b2, b3, b4, b5, ao, b6, b7, P int32
	var b8, ap, b9, ca, Q, cb, cc, cd, ce, cf, cg, aq, ch, ci, cj, ar int32
	var ck, s, cl, as, cm, cn, co, cp, cq, cr, cs, R, ct, cu, cv, cw int32
	var cx, cy, cz, cA, at, au, cB, cC, av, cD, cE, cF, cG, cH, cI, aw int32
	var cJ, cK, cL, cM, cN, ax, cO, e, cP, ay, cQ, cR, cS, cT, cU, A int32
	var cV, cW, cX, cY, cZ, S, T, U, V, W, c0, c1, c2, c3, c4, c5 int32
	var c6, X, c7, az, c8, c9, G, da, aA, db, dc, aB, aC, dd, de, df int32
	var dg, dh, di, B, dj, dk, dl, aD, dm, g, dn, do, dp, aE, dq, H int32
	var dr, ds, dt, aF, I, aG, du, aH, J, aI, dv, dw, dx, dy, dz, aJ int32
	var aK, dA, Y, aL, dB, aM, dC, dD, aN, aO, aP, dE, dF, Z, dG, dH int32
	var aa, dI, dJ, dK, dL, dM, dN, dO, dP, ab, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, aQ, dY, dZ, d0, d1, d2, d3, d4, aR, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, i, j, k, l, n, o, p, ed, ee, ef, eg, eh, ei int32
	var t, ej, ek, el int32
	v = 0
	aS = m.G1
	if aS == 2 {
		goto i
	}
	w = l0
	x = l1
	ac = l2
	K = v
	L = v
	C = v
	y = v
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	h = v
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	f = ac
n:
	bd = m.G1
	ae = 0
	if base.B2i32(bd == ae)|base.B2i32(h == ae) != 0 {
		goto o
	}
	c = L
p:
	bH = m.G1
	if bH != 0 {
		goto q
	}
	E = f + 12
r:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	d = x
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	u = w
	z = E
	r = C
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	s = y
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	e = z
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	g = u
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	aE = r
D:
	dq = m.G1
	if dq != 0 {
		goto E
	}
	H = f + 4
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	Z = g
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	aa = Z
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 7) != 0 {
		goto M
	}
N:
	eb = m.G1
	if eb == 0 {
		goto O
	}
P:
	ec = m.G1
	if ec == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = aX
	x = a3
	ac = aY
	K = aZ
	L = a1
	C = a0
	y = a2
	goto j
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = p
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 28
	m.StepsLeft = b
	return 0
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto l
m:
	bc = m.G0
	ad = bc - 16
	m.G0 = ad
	f = ad
	goto n
o:
	af = 0
	be = m.G1
	if be == 2 {
		goto R
	}
	N = af
S:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto T
	}
	ag = af
U:
	if base.B2i32(bl == 0)|base.B2i32(ag == 0) != 0 {
		goto V
	}
	D = N
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bG = m.G1
	if bG == 1 {
		i = w
		j = x
		k = K
		l = L
		n = C
		o = y
		p = 0
		goto a
	}
	c = aj
	goto p
R:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	N = bk
	goto S
Y:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ai
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ai
	aj = 0
	goto b
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ag = bs
	goto U
V:
	ah = 1
	m.StepsLeft = b - 1
	bt = Fn5677(m, ah, 52)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == ah {
		goto Y
	}
	D = bt
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	aj = D
	goto b
q:
	E = K
	goto r
s:
	m.StepsLeft = b - 1
	bJ = Fn12361(m, w, x, c, E)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bK = m.G1
	if bK == ak {
		i = w
		j = x
		k = E
		l = c
		n = C
		o = y
		p = ak
		goto a
	}
	d = bJ
	goto t
u:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = bM
	z = bO
	r = bN
	goto v
w:
	al = 0
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	F = z
	an = al
aa:
	bX = m.G1
	if bX != 0 {
		goto ab
	}
	O = 0
ac:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ad
	}
	ao = al
ae:
	if base.B2i32(bY == 0)|base.B2i32(ao == 0) != 0 {
		goto af
	}
	P = F
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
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
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = O
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ar = 0
	goto c
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	bW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bV
	an = bW
	goto aa
ab:
	O = an
	goto ac
ad:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ao = b5
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn4623(m, F)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ai
	}
	P = b6
	goto ag
ah:
	if P < 0 {
		Q = O
		goto d
	}
	ap = P & 16777215
	b9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b9 <= ap {
		Q = 0
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[38])))
	Q = ca
d:
	ar = Q
	goto c
y:
	as = 0
	cm = m.G1
	if cm == 2 {
		goto aj
	}
	R = as
ak:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto al
	}
	at = as
am:
	if base.B2i32(ct == 0)|base.B2i32(at == 0) != 0 {
		goto an
	}
	av = R
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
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
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	R = cs
	goto ak
aq:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aw
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + aw
	ax = 0
	goto e
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	at = cA
	goto am
an:
	au = 1
	m.StepsLeft = b - 1
	cB = Fn5677(m, au, 12)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == au {
		goto aq
	}
	av = cB
	goto ao
ap:
	ax = av
	goto e
A:
	ay = 0
	cQ = m.G1
	if cQ == 2 {
		goto ar
	}
	S = e
	T = u
	U = r
	V = c
	W = ay
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	X = ay
au:
	c7 = m.G1
	az = 0
	if base.B2i32(c7 == az)|base.B2i32(X == az) != 0 {
		goto av
	}
	G = W
aw:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(X == 1) != 0 {
		goto ax
	}
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = m.G1
	if dm == 1 {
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
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	S = cV
	T = cW
	U = cX
	V = cY
	W = cZ
	goto as
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aC
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aB
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	aD = 0
	goto f
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	X = c6
	goto au
av:
	m.StepsLeft = b - 1
	c8 = Fn5838(m, 576)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aB = W
		aC = 0
		goto g
	}
	G = c8
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn12008(m, S, G, T, U, V)
	a = m.M
	b = m.StepsLeft
	aA = 1
	db = m.G1
	if db == aA {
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
	do = Fn12016(m, g)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = g
		j = d
		k = e
		l = c
		n = r
		o = s
		p = 5
		goto a
	}
	aE = do
	goto D
E:
	H = aE
	goto F
G:
	m.StepsLeft = b - 1
	Fn12363(m, H, g, c, s)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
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
	Fn11675(m, g+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11648(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11648(m, g+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, g, 576)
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
	Fn5863(m, e, 12)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch dw - 2 {
	case 0:
		goto aE
	default:
	case 2:
		goto aF
	}
h:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	aK = c + 32
	dA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dA != 0 {
		goto aG
	}
	aP = 0
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, dE, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = base.B2i32(dF == 0)
	goto J
aA:
	I = aF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	du = *(*int32)(unsafe.Add(a, uint32(I+4)))
	m.StepsLeft = b - 1
	Fn5863(m, I, du+12)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		I = aG
		goto aI
	}
	goto aB
aC:
	J = aH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	dv = *(*int32)(unsafe.Add(a, uint32(J+4)))
	m.StepsLeft = b - 1
	Fn5863(m, J, dv+12)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		J = aI
		goto aJ
	}
	goto aD
aF:
	dz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, dz)
	a = m.M
	b = m.StepsLeft
	goto h
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	dy = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, dx, dy)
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
	dB = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aM = dB + Y
	dC = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = b - 1
	Fn5863(m, dC, dD<<3)
	a = m.M
	b = m.StepsLeft
	aN = aL + 1
	aO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(aN) < uint32(aO) {
		Y = Y + 12
		aL = aN
		goto aK
	}
	aP = aO * 12
	goto aH
K:
	if Z != 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = dH
	goto L
M:
	dJ = m.G1
	if dJ == 2 {
		goto aL
	}
	ab = aa
aM:
	dQ = m.G1
	dR = m.G1
	if dR == 2 {
		goto aN
	}
	aQ = 0
aO:
	if base.B2i32(dQ == 0)|base.B2i32(aQ == 0) != 0 {
		goto aP
	}
aQ:
	dZ = m.G1
	if dZ == 0 {
		goto aR
	}
aS:
	ea = m.G1
	if ea == 1 {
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
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ab = dP
	goto aM
aT:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + aR
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ab
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + aR
	goto aS
aN:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aQ = dX
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5297(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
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
func Fn12578(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, s, X, F, Y int32
	var Z, a3, a4, a5, a6, a7, a8, a9, G, ba, bb, H, t, g, u, bc int32
	var aa, ab, bd, be, l, bf, I, bg, bh, J, K, h, bi, ac, bj, bk int32
	var bl, bm, bn, v, bo, bp, bq, br, L, N, e, w, bs, bt, bu, bv int32
	var bw, bx, by, bz, ad, bA, bB, O, bC, P, bD, bE, bF, bG, bH, bI int32
	var x, bJ, bK, bL, ae, af, bM, ag, bN, bO, d, bP, y, bQ, z, bR int32
	var ah, A, bS, Q, i, ai, aj, ak, al, R, am, an, ao, S, ap, aq int32
	var bT, n, B, c, bU, bV, ar, as, at, au, bW, av, aw, bX, C, bY int32
	var D, bZ, ax, E, b0, T, j, ay, az, aA, aB, U, aC, aD, aE, V int32
	var aF, aG, b1, o, aH, aI, aJ, W, aK, aL, p, b2, aM, b3, b4, b5 int32
	var b6, b7, b8, b9, aN, q, ca, aO, aP, aQ, aR, aS, cb, cc, cd, ce int32
	var cf, cg, r, ch, ci, cj int32
	var ck, cl, cm int64
	_, _, _ = b3, b5, b6
	f = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	s = l0
	X = f
	F = f
	Y = f
	Z = f
k:
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	G = f
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	t = X
	g = Y
	u = Z
o:
	bc = m.G1
	aa = 0
	if base.B2i32(bc == aa)|base.B2i32(G == aa) != 0 {
		goto p
	}
	l = s
q:
	bf = m.G1
	if bf != 0 {
		goto r
	}
	I = base.B2i32(l == -1)
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	J = I
	K = F
	h = u
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(G == 1) != 0 {
		goto v
	}
	ag = l
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	aN = h
y:
	q = aN
a:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = aY
	X = a2
	F = aZ
	Y = a0
	Z = a1
	goto k
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aS
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aR
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	G = a9
	goto m
n:
	bb = m.G0
	H = bb - 160
	m.G0 = H
	t = H + 156
	g = H
	u = -1
	goto o
p:
	ab = 1
	m.StepsLeft = b - 1
	bd = Fn12579(m, s, t, 28757624, 28757628, ab)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == ab {
		aO = s
		aP = t
		aQ = F
		aR = u
		aS = 0
		goto g
	}
	l = bd
	goto q
r:
	I = t
	goto s
t:
	if I != 0 {
		q = u
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[75]))
	J = bh
	K = g + 8
	h = -1
	goto u
v:
	ac = 0
	bj = m.G1
	if bj == 2 {
		goto A
	}
	L = l
	N = J
	e = K
	w = ac
B:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto C
	}
	ad = ac
D:
	if base.B2i32(bs == 0)|base.B2i32(ad == 0) != 0 {
		goto E
	}
	O = w
F:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = 1
	bM = m.G1
	if bM == af {
		aO = l
		aP = J
		aQ = K
		aR = h
		aS = af
		goto g
	}
	ag = ae
	goto w
A:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	L = bo
	N = bp
	e = bq
	w = br
	goto B
H:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	ae = 0
	goto h
C:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ad = bz
	goto D
E:
	m.StepsLeft = b - 1
	bA = Fn12574(m, L, N, e, w)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto H
	}
	O = bA
	goto F
G:
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	if P == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(e)))
	if ck != 1 {
		goto b
	}
	cl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int64)(unsafe.Add(a, _consts[77]))
	if uint64(cl) <= uint64(cm) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
b:
	ae = O
	goto h
x:
	if ag == -1 {
		q = h
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bO&61440 != 16384 {
		goto I
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if d&3 == 0 {
		i = d
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bP == 0 {
		goto J
	}
	y = d + 1
	if y&3 == 0 {
		i = y
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bQ == 0 {
		n = y
		goto d
	}
	z = d + 2
	if z&3 == 0 {
		i = z
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bR == 0 {
		n = z
		goto d
	}
	ah = 3
	A = d + ah
	if A&ah == 0 {
		i = A
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bS == 0 {
		n = A
		goto d
	}
	Q = d + 4
	if Q&3 != 0 {
		n = Q
		goto d
	}
	i = Q
c:
	ai = i - 5
	aj = i - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	R = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = R
		goto K
	}
	ao = al
	S = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bT != 0 {
		ao = aq
		S = S + ap
		goto L
	}
	n = aq
d:
	B = n - d
M:
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bU != 46 {
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV != 0 {
		goto i
	}
	ar = 1
	as = 0
	at = B + ar
	aI = at
	aJ = at
	W = as
	aK = ar
	aL = as
N:
	m.StepsLeft = b - 1
	p = Fn12768(m, aI+aL+1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto O
	}
	b2 = 47
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(b2)
	aM = p + 1
	m.StepsLeft = b - 1
	b3 = Fn12748(m, aM, d)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto P
	}
Q:
	if aK == 0 {
		goto R
	}
S:
	b6 = 28487060
	b7 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = p
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if b8 != 0 {
		goto T
	}
U:
	b9 = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(b9)
	aN = 0
	goto y
I:
	*(*int32)(unsafe.Add(a, _consts[3])) = 54
	q = h
	goto a
J:
	B = 0
	goto M
i:
	au = B + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = 0
	aw = base.B2i32(bW != av)
	if c&3 == av {
		j = c
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bX == 0 {
		goto V
	}
	C = c + 1
	if C&3 == 0 {
		j = C
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bY == 0 {
		o = C
		goto f
	}
	D = c + 2
	if D&3 == 0 {
		j = D
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bZ == 0 {
		o = D
		goto f
	}
	ax = 3
	E = c + ax
	if E&ax == 0 {
		j = E
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b0 == 0 {
		o = E
		goto f
	}
	T = c + 4
	if T&3 != 0 {
		o = T
		goto f
	}
	j = T
e:
	ay = j - 5
	az = j - 4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 4
	aB = ay + aA
	U = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = U
		goto W
	}
	aE = aB
	V = U
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	aG = aE + aF
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b1 != 0 {
		aE = aG
		V = V + aF
		goto X
	}
	o = aG
f:
	aH = o - c
Y:
	aI = au + aw
	aJ = au
	W = aw
	aK = f
	aL = aH
	goto N
V:
	aH = 0
	goto Y
O:
	*(*int32)(unsafe.Add(a, _consts[3])) = 48
	q = h
	goto a
P:
	b4 = 47
	*(*uint8)(unsafe.Add(a, uint32(p+aJ))) = uint8(b4)
	goto Q
R:
	m.StepsLeft = b - 1
	b5 = Fn12748(m, W+(B+aM), c)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn12771(m, b7)
	a = m.M
	b = m.StepsLeft
	goto U
z:
	m.G0 = g + 160
	m.StepsLeft = b
	return q
}
